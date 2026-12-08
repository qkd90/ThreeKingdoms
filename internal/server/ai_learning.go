package server

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"math"
	"time"
)

type aiLearningStat struct {
	Samples int
	Chosen  int
}

func (g *room) aiLearningBonus(subject, choice string) float64 {
	if g == nil || len(g.aiKnowledge) == 0 {
		return 0
	}
	stat, ok := g.aiKnowledge[subject+"\x00"+choice]
	if !ok || stat.Samples < 3 {
		return 0
	}
	rate := float64(stat.Chosen) / float64(stat.Samples)
	confidence := math.Min(1, float64(stat.Samples)/20)
	return (rate - 0.5) * 2 * confidence
}

func loadAIKnowledge(ctx context.Context, db *sql.Tx, g *room) error {
	g.aiKnowledge = make(map[string]aiLearningStat)
	rows, err := db.QueryContext(ctx, `SELECT subject, choice, samples, chosen FROM ai_learning`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var subject, choice string
		var stat aiLearningStat
		if err := rows.Scan(&subject, &choice, &stat.Samples, &stat.Chosen); err != nil {
			return err
		}
		g.aiKnowledge[subject+"\x00"+choice] = stat
	}
	return rows.Err()
}

func cardKindInState(state json.RawMessage, id int) string {
	if id == 0 || len(state) == 0 {
		return ""
	}
	var g room
	if json.Unmarshal(state, &g) != nil {
		return ""
	}
	for _, p := range g.Players {
		zones := [][]card{p.Hand, p.Fields, p.Buqu, p.Delayed, p.equipment()}
		for _, zone := range zones {
			for _, c := range zone {
				if c.ID == id {
					return c.Kind
				}
			}
		}
	}
	for _, zone := range [][]card{g.Deck, g.Discard, g.GracePool, g.TurnDiscards} {
		for _, c := range zone {
			if c.ID == id {
				return c.Kind
			}
		}
	}
	if g.PendingCard != nil && g.PendingCard.ID == id {
		return g.PendingCard.Kind
	}
	return ""
}

func learnFinishedMatch(ctx context.Context, tx *sql.Tx, g *room) error {
	result, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO ai_learning_matches(match_id, learned_at) VALUES (?, ?)`, g.MatchID, time.Now().Unix())
	if err != nil {
		return err
	}
	inserted, err := result.RowsAffected()
	if err != nil || inserted == 0 {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT payload FROM match_steps WHERE match_id = ? ORDER BY revision`, g.MatchID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return err
		}
		reader, err := gzip.NewReader(bytes.NewReader(payload))
		if err != nil {
			return err
		}
		data, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			return err
		}
		var step matchStep
		if json.Unmarshal(data, &step) != nil {
			continue
		}
		seat := step.Command.Seat
		input := step.Command.Input
		if seat < 0 || seat >= g.seatCount() || g.Players[seat].ID <= 0 || input == nil {
			continue
		}
		action := step.Command.Action
		if action == "auto-response" || action == "advance-ai" || action == "add-ai" || action == "remove-ai" {
			continue
		}
		subject, choice := "", ""
		switch action {
		case "play":
			if kind := cardKindInState(step.State, input.CardID); kind != "" {
				subject, choice = "card:"+kind, "play"
			}
		case "recast":
			subject, choice = "card:iron_chain", "recast"
		case "skill":
			if input.Skill == promptKind {
				subject = "prompt:" + step.Command.Context
				choice = input.Choice
				if choice == "" {
					choice = "accept"
				}
			} else {
				subject, choice = "skill:"+input.Skill, "use"
			}
		case "accept":
			subject, choice = "prompt:"+step.Command.Context, "decline"
		case "question":
			subject, choice = "prompt:"+step.Command.Context, "question"
		case "choose":
			subject, choice = "hero:"+input.Role, "choose"
		case "draw":
			subject, choice = "phase:draw", "draw"
		case "grace":
			subject, choice = "prompt:grace", "take"
		default:
			continue
		}
		if subject == "" {
			continue
		}
		chosen := 1
		if choice == "decline" {
			chosen = 0
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO ai_learning(subject, choice, samples, chosen, updated_at)
			VALUES (?, ?, 1, ?, ?)
			ON CONFLICT(subject, choice) DO UPDATE SET
			samples = samples + 1, chosen = chosen + ?, updated_at = excluded.updated_at`,
			subject, choice, chosen, time.Now().Unix(), chosen); err != nil {
			return err
		}
	}
	return rows.Err()
}
