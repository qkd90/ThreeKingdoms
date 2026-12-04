package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const roomAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

var validRoomCode = regexp.MustCompile(`^[` + roomAlphabet + `]{6}$`)

type roomResponse struct {
	Room *roomView `json:"room"`
}

// 读房与写房共用同一查询，写入时在事务中读取席位及其牌局。
func findMembership(ctx context.Context, db interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, account user) (*room, int, error) {
	var data []byte
	var seat int
	err := db.QueryRowContext(ctx, `SELECT r.state, s.seat FROM room_seats s
		JOIN rooms r ON r.code = s.room_code WHERE s.user_id = ?`, account.ID).Scan(&data, &seat)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	var game room
	if err := json.Unmarshal(data, &game); err != nil {
		return nil, 0, fmt.Errorf("读取房间牌局: %w", err)
	}
	normalizeRoom(&game)
	if err := loadSeatSkins(ctx, db, &game); err != nil {
		return nil, 0, err
	}
	return &game, seat, nil
}

// 皮肤保存在账号上，读房时按席位叠加，房间状态本身不记录。
func loadSeatSkins(ctx context.Context, db interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, game *room) error {
	rows, err := db.QueryContext(ctx, `SELECT s.seat, k.role_id, k.skin FROM room_seats s
		JOIN user_skins k ON k.user_id = s.user_id WHERE s.room_code = ?`, game.Code)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var seat int
		var role, skin string
		if err := rows.Scan(&seat, &role, &skin); err != nil {
			return err
		}
		if seat >= 0 && seat < seatLimit && game.Players[seat].Role == role && hasSkin(role, skin) {
			game.Players[seat].Skin = skin
		}
	}
	return rows.Err()
}

func (g *room) save(ctx context.Context, tx *sql.Tx) error {
	g.AINextAt = 0
	if g.timedAISeat() >= 0 {
		// 逐步展示电脑选将，再按房主设置的间隔结算对战行动。
		delay := int64(650)
		if g.Phase == playing {
			if err := tx.QueryRowContext(ctx, `SELECT COALESCE(
				(SELECT ai_delay_ms FROM user_settings WHERE user_id = ?), ?)`,
				g.ownerID(), defaultAIDelayMS).Scan(&delay); err != nil {
				return err
			}
		}
		g.AINextAt = time.Now().UnixMilli() + delay
	}
	if n := len(g.Discard); n > 0 {
		g.rememberPublicDiscards(g.Discard[n-1])
	}
	for seat, passes := range g.PublicPasses {
		for kind, pass := range passes {
			if g.TurnNumber-pass.Turn > 1 || len(g.Players[seat].Hand) > pass.HandCount {
				delete(passes, kind)
			}
		}
		if len(passes) == 0 {
			delete(g.PublicPasses, seat)
		}
	}
	g.Revision++
	data, err := json.Marshal(g)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE rooms SET state = ? WHERE code = ?`, data, g.Code)
	return err
}

func (s *server) currentRoom(w http.ResponseWriter, r *http.Request, account user) error {
	ctx := r.Context()
	game, seat, err := findMembership(ctx, s.db, account)
	if err != nil {
		return err
	}
	if game != nil && game.threeVThreeExpired(time.Now()) {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		game, seat, err = findMembership(ctx, tx, account)
		if err != nil {
			return err
		}
		if game != nil && game.threeVThreeExpired(time.Now()) {
			game.finishThreeVThreeOnTime()
			if err := game.save(ctx, tx); err != nil {
				return err
			}
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	var response roomResponse
	if game != nil {
		etag := fmt.Sprintf(`"%s-%d-%d"`, game.Code, game.Revision, seat)
		if skins := game.skinTag(); skins != "" {
			etag = fmt.Sprintf(`"%s-%d-%d-%s"`, game.Code, game.Revision, seat, skins)
		}
		w.Header().Set("ETag", etag)
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return nil
		}
		response.Room = game.view(seat)
	}
	writeJSON(w, http.StatusOK, response)
	return nil
}

func (s *server) createRoom(w http.ResponseWriter, r *http.Request, account user) error {
	var input struct {
		Mode         string `json:"mode"`
		DebugEnabled bool   `json:"debugEnabled"`
	}
	if r.ContentLength != 0 {
		if err := readJSON(w, r, &input); err != nil {
			return err
		}
	}
	if input.Mode != "" && input.Mode != "friend" && input.Mode != "solo" && input.Mode != "team" && input.Mode != "3v3" && input.Mode != "hulao" {
		return requestError{http.StatusBadRequest, "未知的对战模式"}
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	current, seat, err := findMembership(ctx, tx, account)
	if err != nil {
		return err
	}
	if current != nil {
		writeJSON(w, http.StatusOK, roomResponse{Room: current.view(seat)})
		return nil
	}
	solo, team := input.Mode == "solo", input.Mode == "team"
	game := room{Version: roomVersion, Revision: 1, Phase: waiting, Solo: solo, TwoVTwo: team, DebugEnabled: input.DebugEnabled,
		Players: [seatLimit]player{{ID: account.ID, Name: account.Name}}, Log: []string{"房间已创建，等待对手加入"}}
	if solo {
		game.DisabledHeroes, err = loadDisabledHeroes(ctx, tx)
		if err != nil {
			return err
		}
		game.Phase = choosing
		game.Players[1] = player{ID: computerID, Name: computerName}
		game.dealChoices()
		game.Log = []string{"电脑对手已入席，请从五名候选武将中选择"}
	}
	if team {
		game.Log = []string{"2v2 房间已创建，等待好友加入或添加电脑"}
	}
	if input.Mode == "3v3" {
		game.OwnerID = account.ID
		game.ThreeVThree = &threeVThree{}
		game.Log = []string{"3v3 房间已创建，等待好友加入或添加电脑"}
	}
	if input.Mode == "hulao" {
		game.resetHulaoLobby()
		game.Log = []string{"虎牢关房间已创建，等待联军入席"}
	}
	if game.DebugEnabled {
		game.record("房主已开启调试模式")
	}
	for range 5 {
		var random [6]byte
		rand.Read(random[:])
		for i, b := range random {
			random[i] = roomAlphabet[int(b)%len(roomAlphabet)]
		}
		game.Code = string(random[:])
		data, err := json.Marshal(&game)
		if err != nil {
			return err
		}
		var savedCode string
		err = tx.QueryRowContext(ctx, `INSERT INTO rooms(code, state) VALUES (?, ?)
			ON CONFLICT(code) DO NOTHING RETURNING code`, game.Code, data).Scan(&savedCode)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO room_seats(user_id, room_code, seat) VALUES (?, ?, 0)`, account.ID, savedCode); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		writeJSON(w, http.StatusCreated, roomResponse{Room: game.view(0)})
		return nil
	}
	return errors.New("生成唯一的房间号失败")
}

func (s *server) joinRoom(w http.ResponseWriter, r *http.Request, account user) error {
	var input struct {
		Code string `json:"code"`
	}
	if err := readJSON(w, r, &input); err != nil {
		return err
	}
	code := strings.ToUpper(strings.TrimSpace(input.Code))
	if !validRoomCode.MatchString(code) {
		return requestError{http.StatusBadRequest, "请输入 6 位房间号"}
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	current, seat, err := findMembership(ctx, tx, account)
	if err != nil {
		return err
	}
	if current != nil {
		if current.Code != code {
			return requestError{http.StatusConflict, "请先退出当前房间"}
		}
		writeJSON(w, http.StatusOK, roomResponse{Room: current.view(seat)})
		return nil
	}
	var data []byte
	err = tx.QueryRowContext(ctx, `SELECT state FROM rooms WHERE code = ?`, code).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return requestError{http.StatusNotFound, "这个房间不存在，请核对房间号"}
	}
	if err != nil {
		return err
	}
	var game room
	if err := json.Unmarshal(data, &game); err != nil {
		return err
	}
	normalizeRoom(&game)
	if game.Phase != waiting {
		return requestError{http.StatusConflict, "该房间已满或已结束"}
	}
	joinSeat := 1
	if game.ThreeVThree != nil {
		joinSeat = -1
		for _, candidate := range [...]int{3, 1, 4, 2, 5, 0} {
			if game.Players[candidate].ID == 0 {
				joinSeat = candidate
				break
			}
		}
	} else if game.Hulao != nil {
		for joinSeat < hulaoBossSeat && game.Players[joinSeat].ID != 0 {
			joinSeat++
		}
	}
	if joinSeat < 0 || game.Players[joinSeat].ID != 0 {
		return requestError{http.StatusConflict, "该房间没有可加入的空席"}
	}
	game.DisabledHeroes, err = loadDisabledHeroes(ctx, tx)
	if err != nil {
		return err
	}
	game.Players[joinSeat] = player{ID: account.ID, Name: account.Name}
	if game.ThreeVThree != nil || game.Hulao != nil {
		game.record(account.Name + " 已入席")
	} else {
		game.record(account.Name + " 已加入，请选择角色")
	}
	if game.seatCount() > 2 {
		game.maybeStartChoosing()
	} else {
		game.Phase = choosing
		game.dealChoices()
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO room_seats(user_id, room_code, seat) VALUES (?, ?, ?)`, account.ID, code, joinSeat); err != nil {
		return err
	}
	if err := game.save(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, roomResponse{Room: game.view(joinSeat)})
	return nil
}

func (s *server) roomAction(w http.ResponseWriter, r *http.Request, account user) error {
	var action move
	if err := readJSON(w, r, &action); err != nil {
		return err
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	game, seat, err := findMembership(ctx, tx, account)
	if err != nil {
		return err
	}
	if game != nil && game.Code == action.Code && game.threeVThreeExpired(time.Now()) {
		game.finishThreeVThreeOnTime()
		if err := game.save(ctx, tx); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, roomResponse{Room: game.view(seat)})
		return nil
	}
	aiStep := action.Action == "advance-ai"
	botSeat := -1
	if aiStep {
		var current *roomView
		if game != nil && game.Code == action.Code && game.Revision == action.Revision &&
			game.AINextAt <= time.Now().UnixMilli() {
			botSeat = game.timedAISeat()
		}
		// 两名玩家可能同时请求推进行动。只结算一次，其他请求同步最新牌局。
		if botSeat < 0 {
			if game != nil {
				current = game.view(seat)
			}
			writeJSON(w, http.StatusOK, roomResponse{Room: current})
			return nil
		}
	} else if game == nil || game.Code != action.Code {
		return requestError{http.StatusNotFound, "你已不在这个房间"}
	} else if game.Revision != action.Revision {
		return requestError{http.StatusConflict, "牌局已更新，请在同步后重试"}
	}
	var response roomResponse
	if action.Action == "end-game" {
		if (game.ThreeVThree != nil || game.Hulao != nil) && account.ID != game.ownerID() {
			return requestError{http.StatusConflict, "只有房主可以解散房间"}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM rooms WHERE code = ?`, game.Code); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, roomResponse{})
		return nil
	}
	if action.Action == "leave" {
		if game.Phase == playing {
			return requestError{http.StatusConflict, "进行中的对战可以稍后重连，也可以认输后离开"}
		}
		if game.Solo || game.Closed || (account.ID == game.ownerID() && game.Phase != finished) {
			if _, err := tx.ExecContext(ctx, `DELETE FROM rooms WHERE code = ?`, game.Code); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, `DELETE FROM room_seats WHERE user_id = ?`, account.ID); err != nil {
				return err
			}
			if game.Hulao != nil && (game.Phase == waiting || game.Phase == choosing) {
				game.Players[seat] = player{}
				game.resetHulaoLobby()
				game.record(account.Name + " 已离席，等待联军补齐")
			} else if game.ThreeVThree != nil && (game.Phase == waiting || game.Phase == choosing) {
				game.Players[seat] = player{}
				game.Phase, game.ThreeVThree = waiting, &threeVThree{}
				game.record(account.Name + " 已离席，等待补齐席位")
			} else if game.Phase == choosing {
				players := [seatLimit]player{}
				players[0] = player{ID: game.Players[0].ID, Name: game.Players[0].Name}
				for i := 2; i < seatLimit; i++ {
					if game.Players[i].ID == computerID {
						players[i] = game.Players[i]
					}
				}
				*game = room{Code: game.Code, Revision: game.Revision, Phase: waiting, TwoVTwo: game.TwoVTwo, DebugEnabled: game.DebugEnabled,
					Players: players, Log: []string{"对手已离开，等待新对手加入"}}
			} else {
				game.Closed = true
				game.record(fmt.Sprintf("%s 已返回大厅", account.Name))
			}
			if err := game.save(ctx, tx); err != nil {
				return err
			}
		}
	} else {
		debugAction := strings.HasPrefix(action.Action, "debug-")
		if (game.Phase != playing && !debugAction) || action.Action == "debug-change-hero" {
			game.DisabledHeroes, err = loadDisabledHeroes(ctx, tx)
			if err != nil {
				return err
			}
		}
		difficulty := aiStandard
		if aiStep || action.Action == "debug-step-response" {
			if err := tx.QueryRowContext(ctx, `SELECT COALESCE(
				(SELECT ai_difficulty FROM user_settings WHERE user_id = ?), ?)`,
				game.ownerID(), aiStandard).Scan(&difficulty); err != nil {
				return err
			}
		}
		if debugAction {
			if err := game.applyDebug(seat, action, time.Now(), difficulty); err != nil {
				return err
			}
			if action.Action == "debug-change-hero" {
				if err := loadSeatSkins(ctx, tx, game); err != nil {
					return err
				}
			}
		} else if aiStep {
			if err := game.stepAI(botSeat, difficulty); err != nil {
				return err
			}
		} else {
			if game.DebugPausedAt != 0 {
				if !game.canPlayWhilePaused(seat) {
					return requestError{http.StatusConflict, "对局已暂停，请等待房主继续"}
				}
				switch action.Action {
				case "play", "skill", "draw", "end", "accept", "grace", "question":
				default:
					return requestError{http.StatusConflict, "暂停期间仅可操作自己的回合或响应"}
				}
			}
			if err := game.apply(seat, action); err != nil {
				return err
			}
			if action.Action == startThree {
				// 整体改写座次，避免交换两个真人席位时撞上唯一约束。
				if _, err := tx.ExecContext(ctx, `DELETE FROM room_seats WHERE room_code = ?`, game.Code); err != nil {
					return err
				}
				for i, p := range game.Players {
					if p.ID <= 0 || game.isComputer(i) {
						continue
					}
					if _, err := tx.ExecContext(ctx, `INSERT INTO room_seats(user_id, room_code, seat) VALUES (?, ?, ?)`,
						p.ID, game.Code, i); err != nil {
						return err
					}
					if p.ID == account.ID {
						seat = i
					}
				}
			}
			if err := game.chooseAI(); err != nil {
				return err
			}
		}
		if err := game.save(ctx, tx); err != nil {
			return err
		}
		response.Room = game.view(seat)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, response)
	return nil
}
