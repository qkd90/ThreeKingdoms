package server

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"slices"
	"time"
)

func saveDebugPreference(ctx context.Context, tx *sql.Tx, userID int64, enabled bool) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO user_settings(user_id, ai_delay_ms, debug_enabled)
		VALUES (?, ?, ?) ON CONFLICT(user_id) DO UPDATE SET debug_enabled = excluded.debug_enabled`, userID, defaultAIDelayMS, enabled)
	return err
}

func (g *room) canPlayWhilePaused(seat int) bool {
	return g.DebugEnabled && g.DebugPausedAt != 0 && g.Phase == playing && !g.Closed &&
		g.Players[seat].ID == g.ownerID() && g.alive(seat)
}

func (g *room) canStepAIResponse() bool {
	if g.Phase != playing || g.DebugPausedAt == 0 || !g.Pending {
		return false
	}
	// 联机暂停时也隐藏无懈询问对象，避免用单步按钮判断它是否属于电脑。
	if g.PendingKind == "nullify" && slices.ContainsFunc(g.Players[:], func(p player) bool {
		return p.ID > 0 && p.ID != g.ownerID()
	}) {
		return false
	}
	return g.aiSeat() >= 0
}

func (s *server) debugHeroes(w http.ResponseWriter, r *http.Request, account user) error {
	ctx := r.Context()
	game, seat, err := findMembership(ctx, s.db, account)
	if err != nil {
		return err
	}
	if game == nil {
		return requestError{http.StatusNotFound, "你已不在这个房间"}
	}
	if account.ID != game.ownerID() {
		return requestError{http.StatusForbidden, "只有房主可以操作调试模式"}
	}
	if !game.canPlayWhilePaused(seat) {
		return requestError{http.StatusConflict, "请在暂停期间为自己换将"}
	}
	disabled, err := loadDisabledHeroes(ctx, s.db)
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(roles))
	for _, role := range roles {
		if !slices.Contains(disabled, role.ID) {
			ids = append(ids, role.ID)
		}
	}
	writeJSON(w, http.StatusOK, map[string][]string{"heroes": ids})
	return nil
}

func (g *room) applyDebug(seat int, action move, now time.Time, difficulty int) error {
	if g.Players[seat].ID != g.ownerID() {
		return requestError{http.StatusForbidden, "只有房主可以操作调试模式"}
	}
	if g.Closed {
		return requestError{http.StatusConflict, "房间已关闭"}
	}
	if action.Action == "debug-enable" {
		if !g.DebugEnabled {
			g.DebugEnabled = true
			g.record("房主已开启调试模式")
		}
		return nil
	}
	if !g.DebugEnabled {
		return requestError{http.StatusConflict, "请先开启调试模式"}
	}
	switch action.Action {
	case "debug-pause":
		if g.Phase != playing || g.DebugPausedAt != 0 {
			return requestError{http.StatusConflict, "当前无法暂停对局"}
		}
		g.DebugPausedAt = now.UnixMilli()
		g.record("房主已暂停对局")
	case "debug-resume", "debug-disable":
		if g.DebugPausedAt != 0 {
			g.DebugPausedAt = 0
			g.record("房主已继续对局")
		}
		if action.Action == "debug-disable" {
			g.DebugEnabled = false
			g.record("房主已关闭调试模式")
		}
	case "debug-end":
		if g.Phase != choosing && g.Phase != playing {
			return requestError{http.StatusConflict, "当前没有可结束的对局"}
		}
		g.clearPending()
		g.Phase, g.Winner = finished, -1
		g.DebugEnded, g.DebugPausedAt = true, 0
		g.record("房主已通过调试模式结束对局")
	case "debug-deal":
		if g.Phase != playing {
			return requestError{http.StatusConflict, "开战后才可自定义发牌"}
		}
		if !g.alive(action.Target) {
			return requestError{http.StatusBadRequest, "请选择存活的接收角色"}
		}
		if len(action.CardIDs) == 0 || len(action.CardIDs) > len(g.Deck) {
			return requestError{http.StatusBadRequest, "请选择牌堆中的牌"}
		}
		positions := make(map[int]int, len(action.CardIDs))
		for i, id := range action.CardIDs {
			if _, exists := positions[id]; exists {
				return requestError{http.StatusBadRequest, "同一张牌只能发放一次"}
			}
			positions[id] = i
		}
		dealt := make([]card, len(action.CardIDs))
		remaining := make([]card, 0, len(g.Deck))
		for _, c := range g.Deck {
			if i, selected := positions[c.ID]; selected {
				dealt[i] = c
				delete(positions, c.ID)
			} else {
				remaining = append(remaining, c)
			}
		}
		if len(positions) != 0 {
			return requestError{http.StatusBadRequest, "所选牌已不在牌堆中"}
		}
		g.Deck = remaining
		target := &g.Players[action.Target]
		// 调试发牌只设置手牌，保留当前响应与技能结算。
		target.Hand = append(target.Hand, dealt...)
		g.record(fmt.Sprintf("房主给 %s 发了 %d 张调试用牌", target.battleLogName(), len(dealt)))
		g.recordCombat(combatEvent{Type: "deal", Source: -1, Target: action.Target, Count: len(dealt)})
	case "debug-step-response":
		if !g.canStepAIResponse() {
			return requestError{http.StatusConflict, "当前没有可以单步处理的电脑响应"}
		}
		return g.stepAI(g.PendingTarget, difficulty)
	case "debug-turn", "debug-change-hero":
		if !g.canPlayWhilePaused(seat) {
			return requestError{http.StatusConflict, "请在暂停期间操作自己的存活席位"}
		}
		if g.Pending || len(g.PendingQueue) > 0 {
			return requestError{http.StatusConflict, "请先完成当前响应"}
		}
		if action.Action == "debug-turn" {
			if g.Turn == seat {
				return requestError{http.StatusConflict, "当前已是你的回合"}
			}
			if m := g.Hulao; m.legacyTurns() {
				m.RegularSeat, m.NextAlly = seat, (seat+1)%hulaoAllyCount
			}
			g.ExtraTurnTarget, g.ExtraTurnReturns = 0, nil
			g.record("房主已切换到自己的回合")
			g.startTurn(seat)
			return nil
		}
		if g.KingdomWar != nil {
			return requestError{http.StatusConflict, "国战使用双将，暂不支持单将调试更换"}
		}
		role := roleByID(action.Role)
		if role == nil {
			return requestError{http.StatusBadRequest, "请选择有效武将"}
		}
		if slices.Contains(g.DisabledHeroes, role.ID) {
			return requestError{http.StatusConflict, "该武将已停用，请重新选择"}
		}
		p := &g.Players[seat]
		if p.Role == role.ID {
			return requestError{http.StatusConflict, "当前已使用该武将"}
		}
		previousName := p.battleLogName()
		g.discardPublic(p.Fields...)
		g.discardPublic(p.Buqu...)
		g.discardPublic(p.Xuan...)
		// 保留普通牌区和当前阶段，武将牌及其技能状态按新武将初始化。
		*p = player{ID: p.ID, Name: p.Name, Role: role.ID, HP: role.HP, MaxHP: role.HP,
			Hand: p.Hand, Weapon: p.Weapon, Armor: p.Armor, HorsePlus: p.HorsePlus, HorseMinus: p.HorseMinus,
			Delayed: p.Delayed, FaceDown: p.FaceDown, Chained: p.Chained, SlashUsed: p.SlashUsed,
			SlashPlayed: p.SlashPlayed, DealtDamage: p.DealtDamage, SkipDraw: p.SkipDraw, SkipPlay: p.SkipPlay,
			SkipDiscard: p.SkipDiscard, YijueTurn: p.YijueTurn, TiejiTurn: p.TiejiTurn}
		delete(g.PublicPasses, seat)
		switch {
		case g.hasSkill(seat, "huashen"):
			g.drawHuashenSkills(seat, 2)
		case g.hasSkill(seat, "huashen_jie"):
			g.drawHuashenSkills(seat, 3)
		}
		if spec := g.huashenChoice(seat, "换将后"); spec != nil {
			g.askPrompt(*spec)
		}
		g.record(fmt.Sprintf("%s 将自己的武将更换为 %s", previousName, role.Name))
	default:
		return requestError{http.StatusBadRequest, "未知的调试操作"}
	}
	return nil
}
