package server

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"
)

const matchAborted = "aborted"

type matchCommand struct {
	Action       string `json:"action"`
	Seat         int    `json:"seat"`
	Input        *move  `json:"input,omitempty"`
	AIDifficulty int    `json:"aiDifficulty,omitempty"`
	Context      string `json:"context,omitempty"`
}

type matchEvent struct {
	Message string       `json:"message,omitempty"`
	Effect  *combatEvent `json:"effect,omitempty"`
	Move    *move        `json:"move,omitempty"`
	Seat    *int         `json:"seat,omitempty"`
}

type matchStep struct {
	Revision   int             `json:"revision"`
	RecordedAt int64           `json:"recordedAt"`
	Command    matchCommand    `json:"command"`
	Events     []matchEvent    `json:"events,omitempty"`
	State      json.RawMessage `json:"state,omitempty"`
}

func (g *room) beginMatchRecord(ctx context.Context, tx *sql.Tx, at int64, partial bool) error {
	mode := "friend"
	switch {
	case g.KingdomWar != nil:
		mode = "kingdom-war"
	case g.Hulao != nil:
		mode = "hulao"
	case g.ThreeVThree != nil:
		mode = "3v3"
	case g.TwoVTwo:
		mode = "team"
	case g.Solo:
		mode = "solo"
	}
	names := make([]string, 0, g.seatCount())
	for _, p := range g.Players[:g.seatCount()] {
		if p.ID != 0 {
			names = append(names, p.Name)
		}
	}
	players, err := json.Marshal(names)
	if err != nil {
		return err
	}
	// 初始状态保留到首步写入成功。之后的所有步骤与房间更新同事务提交。
	return tx.QueryRowContext(ctx, `INSERT INTO match_records(room_code, mode, players, started_at, status, partial)
		VALUES (?, ?, ?, ?, ?, ?) RETURNING id`, g.Code, mode, string(players), at, choosing, partial).Scan(&g.MatchID)
}

func appendMatchStep(ctx context.Context, tx *sql.Tx, id int64, status, outcome string, step matchStep) error {
	endedAt := int64(0)
	if status == finished || status == matchAborted {
		endedAt = step.RecordedAt
	}
	updated, err := tx.ExecContext(ctx, `UPDATE match_records SET status = ?, result = ?, ended_at = ?, step_count = step_count + 1
		WHERE id = ? AND ended_at = 0`, status, outcome, endedAt, id)
	if err != nil {
		return err
	}
	n, err := updated.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		if endedAt == 0 {
			return fmt.Errorf("进行中的对局 %d 缺少存档", id)
		}
		// 已结算后离席、再战或清理档案，不会重新打开上一局。
		return nil
	}
	var payload bytes.Buffer
	writer := gzip.NewWriter(&payload)
	if err := json.NewEncoder(writer).Encode(step); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO match_steps(match_id, revision, payload) VALUES (?, ?, ?)`,
		id, step.Revision, payload.Bytes())
	return err
}

// matchSnapshot 在保存房间前分配对局 ID，并把此次操作及结算和同一份房间状态存入档案。
func (g *room) matchSnapshot(ctx context.Context, tx *sql.Tx, at int64, command matchCommand) ([]byte, error) {
	if g.MatchID == 0 || g.Phase == waiting {
		var prior []byte
		if err := tx.QueryRowContext(ctx, `SELECT state FROM rooms WHERE code = ?`, g.Code).Scan(&prior); err != nil {
			return nil, err
		}
		var before struct {
			MatchID  int64
			Revision int
			Phase    string
		}
		if err := json.Unmarshal(prior, &before); err != nil {
			return nil, err
		}
		if before.MatchID != 0 && before.Phase != finished {
			// 回到等待或重置选将时，旧档案以重置前的牌局收尾。
			if err := appendMatchStep(ctx, tx, before.MatchID, matchAborted, "牌局已取消", matchStep{
				Revision: g.Revision, RecordedAt: at, Command: command, State: prior,
			}); err != nil {
				return nil, err
			}
		}
		wasActive := before.Phase == choosing || before.Phase == playing
		if g.Phase == waiting {
			g.MatchID = 0
		} else if g.Phase != finished || wasActive {
			partial := wasActive && before.MatchID == 0
			if err := g.beginMatchRecord(ctx, tx, at, partial); err != nil {
				return nil, err
			}
			if partial {
				if err := appendMatchStep(ctx, tx, g.MatchID, before.Phase, "", matchStep{
					Revision: before.Revision, RecordedAt: at, Command: matchCommand{Action: "resume-recording", Seat: -1}, State: prior,
				}); err != nil {
					return nil, err
				}
			}
		}
	}
	state, err := json.Marshal(g)
	if err != nil || g.MatchID == 0 {
		return state, err
	}
	step := matchStep{Revision: g.Revision, RecordedAt: at, Command: command, State: state}
	if g.matchTrace != nil {
		step.Events = *g.matchTrace
	}
	outcome := ""
	if g.Phase == finished {
		switch {
		case g.DebugEnded:
			outcome = "调试结束"
		case g.Hulao != nil && g.Hulao.SupplyEnded:
			outcome = "联军补给耗尽"
		case g.Winner < 0:
			outcome = "平局"
		case g.KingdomWar != nil:
			outcome = kingdomName(g.Players[g.Winner].Faction) + "势力获胜"
			if g.Players[g.Winner].Ambitious {
				outcome = "野心家 " + g.Players[g.Winner].Name + " 获胜"
			}
		case g.ThreeVThree != nil:
			outcome = threeVThreeTeamNames[g.teamIndex(g.Winner)] + "获胜"
		case g.TwoVTwo:
			outcome = g.Players[g.Winner].Name + " 所在队伍获胜"
		default:
			outcome = g.Players[g.Winner].Name + " 获胜"
		}
	}
	if err := appendMatchStep(ctx, tx, g.MatchID, g.Phase, outcome, step); err != nil {
		return nil, err
	}
	if g.Phase == finished && !g.DebugEnded {
		if err := learnFinishedMatch(ctx, tx, g); err != nil {
			log.Printf("学习对局 %d 的真人操作: %v", g.MatchID, err)
		}
	}
	return state, nil
}

func (g *room) archiveDisband(ctx context.Context, tx *sql.Tx, command matchCommand, reason string) error {
	if g.Phase != choosing && g.Phase != playing {
		return nil
	}
	at := time.Now().UnixMilli()
	if g.MatchID == 0 {
		if err := g.beginMatchRecord(ctx, tx, at, true); err != nil {
			return err
		}
	}
	state, err := json.Marshal(g)
	if err != nil {
		return err
	}
	return appendMatchStep(ctx, tx, g.MatchID, matchAborted, reason, matchStep{
		Revision: g.Revision + 1, RecordedAt: at, Command: command, State: state,
	})
}

func cleanExpiredMatches(ctx context.Context, db *sql.DB, now time.Time) (int64, error) {
	local := now.In(time.FixedZone("UTC+8", 8*60*60))
	month := local.Format("2006-01")
	cutoff := time.Date(local.Year(), local.Month()-1, 1, 0, 0, 0, 0, local.Location()).UnixMilli()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	claimed, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO match_retention(month) VALUES (?)`, month)
	if err != nil {
		return 0, err
	}
	n, err := claimed.RowsAffected()
	if err != nil || n == 0 {
		return 0, err
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM match_records WHERE ended_at > 0 AND ended_at < ?`, cutoff)
	if err != nil {
		return 0, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	return count, tx.Commit()
}

func runMatchRetention(ctx context.Context, db *sql.DB) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		count, err := cleanExpiredMatches(ctx, db, time.Now())
		if err != nil && ctx.Err() == nil {
			log.Printf("清理过期对局档案: %v", err)
		} else if count > 0 && err == nil {
			log.Printf("已清理 %d 局过期对局档案", count)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
