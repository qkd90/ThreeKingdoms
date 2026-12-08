package server

const (
	hulaoAllyCount      = 3
	hulaoLobbyBossSeat  = hulaoAllyCount
	hulaoBattleBossSeat = 1
	hulaoBossRole       = "lvbu"
	hulaoGuardHP        = 8
	hulaoFinaleHP       = 7
	hulaoReshuffleCap   = 2
	hulaoRally          = "hulao-rally"
	hulaoRecast         = "hulao-recast"
)

type hulaoBattle struct {
	Stage       int
	Reshuffles  int
	Shift       string `json:",omitempty"`
	BossSeat    int    `json:",omitempty"`
	RegularSeat int
	NextAlly    int
	RallyUsed   bool
	SupplyEnded bool
}

type hulaoView struct {
	Stage       int  `json:"stage"`
	BossSeat    int  `json:"bossSeat"`
	Reshuffles  int  `json:"reshuffles"`
	RallyUsed   bool `json:"rallyUsed"`
	SupplyEnded bool `json:"supplyEnded,omitempty"`
}

func (m *hulaoBattle) shiftPending() bool {
	return m != nil && m.Stage == 1 && m.Shift != "" && m.Reshuffles < hulaoReshuffleCap
}

func (m *hulaoBattle) bossSeat() int {
	if m != nil && m.BossSeat != 0 {
		return m.BossSeat
	}
	return hulaoLobbyBossSeat
}

// 旧局仍使用保存时的吕布席位和穿插顺序，避免改变未结算的回合与响应。
func (m *hulaoBattle) legacyTurns() bool {
	return m != nil && m.BossSeat == 0
}

func (g *room) resetHulaoLobby() {
	if boss := g.Hulao.bossSeat(); boss != hulaoLobbyBossSeat {
		g.Players[boss], g.Players[hulaoLobbyBossSeat] = g.Players[hulaoLobbyBossSeat], g.Players[boss]
	}
	g.Phase, g.Hulao = waiting, &hulaoBattle{}
	g.Choices = [seatLimit][]string{}
	for i := range hulaoAllyCount {
		p := g.Players[i]
		g.Players[i] = player{ID: p.ID, Name: p.Name, LobbyAvatar: p.LobbyAvatar}
	}
	g.Players[hulaoLobbyBossSeat] = player{ID: computerID, Name: "吕布", Role: hulaoBossRole, HP: hulaoGuardHP, MaxHP: hulaoGuardHP,
		LobbyAvatar: g.Players[hulaoLobbyBossSeat].LobbyAvatar}
}

func (g *room) nextLegacyHulaoTurn() int {
	battle := g.Hulao
	next := hulaoLobbyBossSeat
	switch {
	case battle.Stage == 2:
		next = g.nextAliveSeat(battle.RegularSeat)
	case battle.RegularSeat == hulaoLobbyBossSeat:
		for offset := range hulaoAllyCount {
			candidate := (battle.NextAlly + offset) % hulaoAllyCount
			if g.alive(candidate) {
				next = candidate
				battle.NextAlly = (candidate + 1) % hulaoAllyCount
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
	bossSeat := battle.bossSeat()
	first := g.nextAliveSeat(g.seatCount() - 1)
	if battle.legacyTurns() {
		if battle.Shift != "health" {
			first = bossSeat
		}
		battle.RegularSeat = first
	}
	battle.Stage, battle.Shift = 2, ""
	g.ExtraTurnTarget, g.ExtraTurnReturns = 0, nil
	g.LastRegularSeat = 0
	for i := range g.seatCount() {
		g.Players[i].ExtraTurn = false
		delete(g.Players[i].Counters, "botu-uses")
	}
	boss := &g.Players[bossSeat]
	g.putInDiscard(boss.Hand...)
	g.discardPublic(boss.Delayed...)
	boss.Hand, boss.Delayed = nil, nil
	boss.HP, boss.MaxHP = hulaoFinaleHP, hulaoFinaleHP
	boss.FaceDown, boss.Chained, boss.Broken = false, false, false
	boss.YijueTurn, boss.TiejiTurn = 0, 0
	g.record("进入决战阶段，吕布重置体力与手牌，由 " + g.battleLogName(first) + " 先行动")
	g.recordCombat(combatEvent{Type: "stage", Source: bossSeat, Target: bossSeat})
	g.draw(bossSeat, 4)
	g.startTurn(first)
	return true
}
