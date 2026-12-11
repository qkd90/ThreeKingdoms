package server

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

const roomAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
const lobbyAvatarCount = 6

var validRoomCode = regexp.MustCompile(`^[` + roomAlphabet + `]{6}$`)

type roomResponse struct {
	Room    *roomView `json:"room"`
	MatchID int64     `json:"matchId,omitempty"`
}

func (g *room) assignLobbyAvatars() {
	if g.Phase != waiting {
		return
	}
	// 头像跟随玩家，给新入席的玩家和旧房间补齐头像。
	var used [seatLimit + 1]bool
	for i := range g.seatCount() {
		p := &g.Players[i]
		if p.ID == 0 {
			continue
		}
		avatar := p.LobbyAvatar
		if avatar < 1 || avatar > lobbyAvatarCount || used[avatar] {
			p.LobbyAvatar = 0
			continue
		}
		used[avatar] = true
	}
	next := 1
	for i := range g.seatCount() {
		p := &g.Players[i]
		if p.ID == 0 || p.LobbyAvatar != 0 {
			continue
		}
		for next <= lobbyAvatarCount && used[next] {
			next++
		}
		if next > lobbyAvatarCount {
			continue
		}
		p.LobbyAvatar = next
		next++
	}
}

// moveLobbySeat 在等待房间里换阵营。房间不指定位次，同队成员不区分位置，
// 座位在开局时随机分配，因此只能换到另一方的空位，或与另一方的真人互换。
func (g *room) moveLobbySeat(seat int, action move) error {
	conflict := func(message string) error { return requestError{http.StatusConflict, message} }
	if g.Phase != waiting || g.Players[seat].ID <= 0 {
		return conflict("只能在等待房间换阵营")
	}
	target := action.Target
	swap := g.SeatSwap
	switch action.Choice {
	case "":
		if target < 0 || target >= g.seatCount() || target == seat {
			return requestError{http.StatusBadRequest, "请选择另一方的席位"}
		}
		if g.Hulao != nil && target == g.Hulao.bossSeat() || g.TwoVTwo && g.teamIndex(target) != 0 {
			return conflict("该席位只安排电脑")
		}
		if g.teamIndex(target) == g.teamIndex(seat) {
			return conflict("同队不区分位置，座位在开局时随机分配")
		}
		if g.Players[target].ID > 0 {
			if swap != nil {
				return conflict("请先处理当前的换队请求")
			}
			g.SeatSwap = &lobbySeatSwap{From: seat, To: target}
			return nil
		}
		if swap != nil && (swap.From == seat || swap.To == seat) {
			g.SeatSwap = nil
		}
	case "accept", "decline":
		if swap == nil || swap.To != seat {
			return conflict("当前没有需要你确认的换队请求")
		}
		g.SeatSwap = nil
		if action.Choice == "decline" {
			return nil
		}
		target = swap.From
	case "cancel":
		if swap == nil || swap.From != seat {
			return conflict("当前没有你发起的换队请求")
		}
		g.SeatSwap = nil
		return nil
	default:
		return requestError{http.StatusBadRequest, "未知的换队操作"}
	}
	g.OwnerID = g.ownerID()
	g.Players[target], g.Players[seat] = g.Players[seat], g.Players[target]
	g.record(fmt.Sprintf("%s 加入%s", g.Players[target].Name, teamNames[g.teamIndex(target)]))
	return nil
}

func (g *room) startRoom(seat int) error {
	if g.Phase != waiting {
		return requestError{http.StatusConflict, "当前无法开始对战"}
	}
	if g.Players[seat].ID != g.ownerID() {
		return requestError{http.StatusConflict, "只有房主可以开始对战"}
	}
	for i := range g.seatCount() {
		if g.Players[i].ID == 0 {
			return requestError{http.StatusConflict, fmt.Sprintf("%d 席全部入座后才能开始", g.seatCount())}
		}
	}
	needed := g.seatCount()
	if g.Hulao != nil {
		needed--
	}
	if g.KingdomWar != nil {
		needed = kingdomWarSeatCount * kingdomWarChoices
	}
	if len(g.draftPool()) < needed {
		return requestError{http.StatusConflict, fmt.Sprintf("本模式选将至少需要启用 %d 组不同武将", needed)}
	}
	g.OwnerID = g.ownerID()
	g.Phase, g.SeatSwap = choosing, nil
	// 开局才确定先手和座位号。
	g.record("所有席位已就座")
	g.seatMembers()
	g.dealChoices()
	if g.KingdomWar != nil {
		for i := range g.seatCount() {
			if len(g.Choices[i]) != kingdomWarChoices || !kingdomWarHasPair(g.Choices[i]) {
				return requestError{http.StatusConflict, "当前国战将池无法为每席发放同势力双将候选，请调整启用武将"}
			}
		}
	}
	g.record("请各自选择武将")
	return nil
}

func (g *room) returnToLobby(message string) {
	lobby := room{Version: roomVersion, Code: g.Code, Revision: g.Revision, Phase: waiting, OwnerID: g.ownerID(),
		Solo: g.Solo, TwoVTwo: g.TwoVTwo, Hulao: g.Hulao, DebugEnabled: g.DebugEnabled, DisabledHeroes: g.DisabledHeroes, matchTrace: g.matchTrace}
	if g.KingdomWar != nil {
		lobby.KingdomWar = &kingdomWar{}
		for i := range g.seatCount() {
			if p := g.Players[i]; p.ID != 0 {
				lobby.Players[i] = player{ID: p.ID, Name: p.Name, LobbyAvatar: p.LobbyAvatar}
			}
		}
	} else if g.Hulao != nil {
		for i := range g.seatCount() {
			if p := g.Players[i]; p.ID > 0 || i == g.Hulao.bossSeat() {
				lobby.Players[i] = player{ID: p.ID, Name: p.Name, LobbyAvatar: p.LobbyAvatar}
			}
		}
		lobby.resetHulaoLobby()
	} else {
		// 分座后下标是座位号。回到房间时按阵营重新排列，下次开始再掷骰分座。
		var filled [2]int
		for i := range g.seatCount() {
			p := g.Players[i]
			if p.ID == 0 {
				continue
			}
			team := g.teamIndex(i)
			lobby.Players[team*g.teamSize()+filled[team]] = player{ID: p.ID, Name: p.Name, LobbyAvatar: p.LobbyAvatar}
			filled[team]++
		}
		if g.ThreeVThree != nil {
			lobby.ThreeVThree = &threeVThree{}
		}
	}
	*g = lobby
	g.record(message)
}

// upgradeRoomRoster 刷新旧选将候选。已开战的牌局若依赖下架武将或其技能状态，保留档案并退回原房间。
func upgradeRoomRoster(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT state FROM rooms WHERE json_extract(CAST(state AS TEXT), '$.Phase') IN (?, ?)`, choosing, playing)
	if err != nil {
		return err
	}
	defer rows.Close()
	var updates []*room
	missingRole := func(id string) bool { return id != "" && roleByID(id) == nil }
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return err
		}
		var saved struct {
			room
			Gushe, WeatherReveals, Assessed, Books, ForgedCards json.RawMessage
		}
		if err := json.Unmarshal(data, &saved); err != nil {
			return err
		}
		game := &saved.room
		// 调试换将后，已生成的装备和临时效果仍可能留在牌局中。
		changed := len(saved.Gushe)+len(saved.WeatherReveals)+len(saved.Assessed)+len(saved.Books)+len(saved.ForgedCards) > 0
		for seat := range game.seatCount() {
			p := &game.Players[seat]
			if game.Phase == choosing {
				if missingRole(p.Role) || missingRole(p.SubRole) {
					p.Role, p.SubRole, p.Skin, p.HP, p.MaxHP = "", "", "", 0, 0
					p.Concealed, p.MainRevealed, p.SubRevealed = false, false, false
					changed = true
				}
				count := len(game.Choices[seat])
				game.Choices[seat] = slices.DeleteFunc(game.Choices[seat], missingRole)
				changed = changed || len(game.Choices[seat]) != count
			} else if missingRole(p.Role) || missingRole(p.SubRole) || missingRole(p.IncarnationRole) || slices.ContainsFunc(p.Incarnations, missingRole) ||
				slices.ContainsFunc(p.IncarnationSkills, func(c incarnationSkillCard) bool { return missingRole(c.Role) }) ||
				slices.ContainsFunc(p.AcquiredSkills, func(id string) bool { return skillCatalog[id].ID == "" }) {
				changed = true
			}
		}
		if changed {
			updates = append(updates, game)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, game := range updates {
		if game.Phase == choosing {
			game.fillChoices()
			game.record("武将名册已更新，请从当前候选中选将")
			for seat := range game.seatCount() {
				if p := &game.Players[seat]; p.ID != 0 && p.Role == "" && (len(game.Choices[seat]) == 0 || game.KingdomWar != nil && !kingdomWarHasPair(game.Choices[seat])) {
					game.returnToLobby("武将名册已更新，可用武将不足，请房主重新开始")
					break
				}
			}
		} else {
			game.returnToLobby("武将名册已更新，请房主重新开始")
		}
		if game.Phase == waiting {
			if err := storeRoomSeats(ctx, tx, game); err != nil {
				return err
			}
		}
		if err := game.save(ctx, tx, matchCommand{Action: "roster-update", Seat: -1}); err != nil {
			return err
		}
	}
	return tx.Commit()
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
	// 开局分座、换队或再战会改写席位下标，账号的席位以房间状态为准。
	if index := game.seatOf(account.ID); index >= 0 {
		seat = index
	}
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

// seatingAction 这些操作会触发开局分座或换队。
func seatingAction(action string) bool {
	return action == moveRoomSeat || action == startRoomAction || action == startThree || action == "start-team"
}

// storeRoomSeats 按房间当前的席位重写座次表。开局分座、换队和回到等待房间都会改写席位下标，
// 这些操作之后调用。SQLite 的席位唯一约束逐行检查，先清除原座次再一起写入新座次。
func storeRoomSeats(ctx context.Context, tx *sql.Tx, game *room) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM room_seats WHERE room_code = ?`, game.Code); err != nil {
		return err
	}
	for i, p := range game.Players[:game.seatCount()] {
		if p.ID > 0 {
			if _, err := tx.ExecContext(ctx, `INSERT INTO room_seats(user_id, room_code, seat) VALUES (?, ?, ?)`, p.ID, game.Code, i); err != nil {
				return err
			}
		}
	}
	return nil
}

func (g *room) actionDelayMS() int {
	if g.ActionDelayMS <= 0 {
		return defaultAIDelayMS
	}
	return g.ActionDelayMS
}

func (g *room) save(ctx context.Context, tx *sql.Tx, command matchCommand) error {
	now := time.Now().UnixMilli()
	g.assignLobbyAvatars()
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(
		(SELECT ai_delay_ms FROM user_settings WHERE user_id = ?), ?)`,
		g.ownerID(), defaultAIDelayMS).Scan(&g.ActionDelayMS); err != nil {
		return err
	}
	playbackMS := int64(g.combatPaceMS) * int64(g.ActionDelayMS) / defaultAIDelayMS
	g.AINextAt = 0
	if g.timedAISeat() >= 0 {
		delay := int64(g.ActionDelayMS)
		if playbackMS > 0 {
			// 预留一次房间同步的时间，再推进电脑操作。
			delay = max(delay, playbackMS+500)
		}
		g.AINextAt = now + delay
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
	data, err := g.matchSnapshot(ctx, tx, now, command)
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
	var response roomResponse
	if game != nil {
		etag := fmt.Sprintf(`"%s-%d-%d-%d"`, game.Code, game.Revision, seat, game.actionDelayMS())
		if skins := game.skinTag(seat); skins != "" {
			etag = fmt.Sprintf(`"%s-%d-%d-%d-%s"`, game.Code, game.Revision, seat, game.actionDelayMS(), skins)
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
	if input.Mode != "" && input.Mode != "friend" && input.Mode != "solo" && input.Mode != "team" && input.Mode != "3v3" && input.Mode != "hulao" && input.Mode != "kingdom-war" {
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
	// 兼容旧客户端在建房时显式开启调试，关闭须通过账号设置或房主的关闭操作。
	if input.DebugEnabled {
		if err := saveDebugPreference(ctx, tx, account.ID, true); err != nil {
			return err
		}
		account.DebugEnabled = true
	} else if err := tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT debug_enabled FROM user_settings WHERE user_id = ?), 0)`,
		account.ID).Scan(&account.DebugEnabled); err != nil {
		return err
	}
	solo, team := input.Mode == "solo", input.Mode == "team"
	game := room{Version: roomVersion, Phase: waiting, OwnerID: account.ID, Solo: solo, TwoVTwo: team, DebugEnabled: account.DebugEnabled,
		Players: [seatLimit]player{{ID: account.ID, Name: account.Name}}, Log: []string{"房间已创建，等待对手加入"}}
	if solo {
		game.Players[1] = player{ID: computerID, Name: computerName}
		game.Log = []string{"电脑对手已入席，等待房主开始"}
	}
	if team {
		game.Log = []string{"2v2 房间已创建，等待好友加入或添加电脑"}
	}
	if input.Mode == "3v3" {
		game.ThreeVThree = &threeVThree{}
		game.Log = []string{"3v3 房间已创建，等待好友加入或添加电脑"}
	}
	if input.Mode == "hulao" {
		game.resetHulaoLobby()
		game.Log = []string{"虎牢关房间已创建，等待联军入席"}
	}
	if input.Mode == "kingdom-war" {
		game.KingdomWar = &kingdomWar{}
		game.Log = []string{"8 人国战房间已创建，等待玩家加入或添加电脑"}
	}
	game.matchTrace = new([]matchEvent)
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
		var savedCode string
		err = tx.QueryRowContext(ctx, `INSERT INTO rooms(code, state) VALUES (?, CAST('{}' AS BLOB))
			ON CONFLICT(code) DO NOTHING RETURNING code`, game.Code).Scan(&savedCode)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO room_seats(user_id, room_code, seat) VALUES (?, ?, 0)`, account.ID, savedCode); err != nil {
			return err
		}
		if err := game.save(ctx, tx, matchCommand{Action: "create-room", Seat: 0}); err != nil {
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
	joinSeat := -1
	if game.KingdomWar != nil {
		for candidate := range kingdomWarSeatCount {
			if game.Players[candidate].ID == 0 {
				joinSeat = candidate
				break
			}
		}
	} else if game.ThreeVThree != nil {
		for _, candidate := range [...]int{3, 1, 4, 2, 5, 0} {
			if game.Players[candidate].ID == 0 {
				joinSeat = candidate
				break
			}
		}
	} else {
		joinable := 2
		if game.Hulao != nil {
			joinable = hulaoAllyCount
		}
		for candidate := range joinable {
			if game.Players[candidate].ID == 0 {
				joinSeat = candidate
				break
			}
		}
	}
	if joinSeat < 0 {
		return requestError{http.StatusConflict, "该房间没有可加入的空席"}
	}
	game.matchTrace = new([]matchEvent)
	game.Players[joinSeat] = player{ID: account.ID, Name: account.Name}
	game.record(account.Name + " 已入席")
	if _, err := tx.ExecContext(ctx, `INSERT INTO room_seats(user_id, room_code, seat) VALUES (?, ?, ?)`, account.ID, code, joinSeat); err != nil {
		return err
	}
	if err := game.save(ctx, tx, matchCommand{Action: "join-room", Seat: joinSeat}); err != nil {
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
	var response roomResponse
	if err := s.executeRoomAction(r.Context(), account, action, &response); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, response)
	return nil
}
