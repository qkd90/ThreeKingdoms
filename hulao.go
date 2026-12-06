package main

const (
	hulaoBossSeat     = 3
	hulaoBossRole     = "lvbu"
	hulaoGuardHP      = 8
	hulaoFinaleHP     = 7
	hulaoReshuffleCap = 2
	hulaoRally        = "hulao-rally"
	hulaoRecast       = "hulao-recast"
)

type hulaoBattle struct {
	Stage       int
	Reshuffles  int
	Shift       string `json:",omitempty"`
	RegularSeat int
	NextAlly    int
	RallyUsed   bool
	SupplyEnded bool
}

type hulaoView struct {
	Stage       int  `json:"stage"`
	Reshuffles  int  `json:"reshuffles"`
	RallyUsed   bool `json:"rallyUsed"`
	SupplyEnded bool `json:"supplyEnded,omitempty"`
}

func (m *hulaoBattle) shiftPending() bool {
	return m != nil && m.Stage == 1 && m.Shift != "" && m.Reshuffles < hulaoReshuffleCap
}

func (g *room) resetHulaoLobby() {
	g.Phase, g.Hulao = waiting, &hulaoBattle{}
	g.Choices = [seatLimit][]string{}
	for i := range hulaoBossSeat {
		p := g.Players[i]
		g.Players[i] = player{ID: p.ID, Name: p.Name, LobbyAvatar: p.LobbyAvatar}
	}
	g.Players[hulaoBossSeat] = player{ID: computerID, Name: "吕布", Role: hulaoBossRole, HP: hulaoGuardHP, MaxHP: hulaoGuardHP,
		LobbyAvatar: g.Players[hulaoBossSeat].LobbyAvatar}
}

// 守关阶段由吕布在两名联军之间行动，决战阶段按存活座次推进。
func (g *room) nextHulaoTurn() int {
	battle := g.Hulao
	next := hulaoBossSeat
	switch {
	case battle.Stage == 2:
		next = g.nextAliveSeat(battle.RegularSeat)
	case battle.RegularSeat == hulaoBossSeat:
		for offset := range hulaoBossSeat {
			candidate := (battle.NextAlly + offset) % hulaoBossSeat
			if g.alive(candidate) {
				next = candidate
				battle.NextAlly = (candidate + 1) % hulaoBossSeat
				break
			}
		}
	}
	battle.RegularSeat = next
	return next
}

// 在触发效果结算完毕后转阶段，避免将待响应的伤害带入新形态。
func (g *room) startHulaoFinale() bool {
	battle := g.Hulao
	if g.Phase != playing || !battle.shiftPending() || g.Pending || len(g.PendingQueue) != 0 {
		return false
	}
	first := hulaoBossSeat
	if battle.Shift == "health" {
		for i := range hulaoBossSeat {
			if g.alive(i) {
				first = i
				break
			}
		}
	}
	battle.Stage, battle.RegularSeat, battle.Shift = 2, first, ""
	g.ExtraTurnTarget, g.ExtraTurnReturns = 0, nil
	g.LastRegularSeat = 0
	for i := range g.seatCount() {
		g.Players[i].ExtraTurn = false
		delete(g.Players[i].Counters, "botu-uses")
	}
	boss := &g.Players[hulaoBossSeat]
	g.putInDiscard(boss.Hand...)
	g.discardPublic(boss.Delayed...)
	boss.Hand, boss.Delayed = nil, nil
	boss.HP, boss.MaxHP = hulaoFinaleHP, hulaoFinaleHP
	boss.FaceDown, boss.Chained, boss.Broken = false, false, false
	boss.YijueTurn, boss.TiejiTurn = 0, 0
	g.record("进入决战阶段，吕布重置体力与手牌，由 " + g.battleLogName(first) + " 先行动")
	g.recordCombat(combatEvent{Type: "stage", Source: hulaoBossSeat, Target: hulaoBossSeat})
	g.draw(hulaoBossSeat, 4)
	g.startTurn(first)
	return true
}
