package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestHulaoLobbyAndOpening(t *testing.T) {
	g := &room{Version: roomVersion, Players: [seatLimit]player{{ID: 1, Name: "房主"}}}
	g.resetHulaoLobby()
	if view := g.view(0); view.Hulao == nil || view.Hulao.BossSeat != hulaoLobbyBossSeat || len(view.Seats) != 2 || view.Seats[1].Role != hulaoBossRole || view.Rival != nil {
		t.Fatal("虎牢关应保留专属吕布席位")
	}
	if err := g.apply(0, move{Action: "remove-ai", Target: hulaoLobbyBossSeat}); err == nil {
		t.Fatal("房主不能移除守将")
	}
	if err := g.apply(0, move{Action: "add-ai", Target: 2}); err != nil {
		t.Fatal(err)
	}
	if g.Phase != waiting || g.Players[1].ID != 0 || !g.isComputer(2) {
		t.Fatal("应允许仅补齐指定的联军席位")
	}
	if err := g.apply(0, move{Action: "add-ai"}); err != nil {
		t.Fatal(err)
	}
	if g.Phase != waiting {
		t.Fatal("补齐联军后应等待房主开始")
	}
	if err := g.apply(0, move{Action: moveRoomSeat, Target: hulaoLobbyBossSeat}); err == nil {
		t.Fatal("守将席不能换座")
	}
	if err := g.apply(0, move{Action: startRoomAction}); err != nil {
		t.Fatal(err)
	}
	const bossSeat = hulaoBattleBossSeat
	if g.Phase != choosing || g.view(g.seatOf(1)).Hulao.BossSeat != bossSeat || len(g.Choices[bossSeat]) != 0 {
		t.Fatal("三席齐备后仅联军进入选将")
	}
	seen := map[string]bool{hulaoBossRole: true}
	for i := range g.seatCount() {
		if i == bossSeat {
			continue
		}
		if len(g.Choices[i]) != maxHeroChoices {
			t.Fatalf("联军席位 %d 的候选数为 %d", i, len(g.Choices[i]))
		}
		for _, role := range g.Choices[i] {
			if seen[role] {
				t.Fatalf("联军候选出现重复武将 %s", role)
			}
			seen[role] = true
		}
	}
	// 联军随机分座，吕布排在先手的下一席。
	host := g.seatOf(1)
	if g.Dice != [2]int{} || g.First != 0 || g.ownerID() != 1 || !g.isComputer(bossSeat) {
		t.Fatalf("虎牢关不掷骰，分座后应保留房主和守将: %+v", g.Players)
	}
	if err := g.apply(host, move{Action: "choose", Role: hulaoBossRole}); err == nil {
		t.Fatal("联军不能锁定守将武将")
	}
	// 一号位固定为普通摸牌的武将，检查每席实际发牌数。
	if host == 0 {
		g.Choices[0] = []string{"zhangfei"}
	} else {
		g.Players[0].Role, g.Players[0].HP, g.Players[0].MaxHP = "zhangfei", 4, 4
		g.Choices[0] = nil
	}
	if err := g.chooseAI(); err != nil {
		t.Fatal(err)
	}
	if draft := g.view(host); draft.Phase != choosing || slices.ContainsFunc(draft.Seats, func(s seatView) bool {
		return s.IsAlly && (!s.Ready || s.Role == "")
	}) || draft.Seats[bossSeat].Role != hulaoBossRole {
		t.Fatalf("联军选将时应看到已锁将的队友和固定守将: %+v", draft.Seats)
	}
	g.Choices[host] = []string{"guanyu"}
	if err := g.apply(host, move{Action: "choose", Role: "guanyu"}); err != nil {
		t.Fatal(err)
	}
	if g.Phase != playing || g.Turn != 0 || g.Hulao.Stage != 1 || g.Players[bossSeat].HP != hulaoGuardHP ||
		len(g.Players[0].Hand) != 6 || len(g.Players[2].Hand) != 4 || len(g.Players[3].Hand) != 4 || len(g.Players[bossSeat].Hand) != 7 {
		t.Fatal("守关阶段的起始体力、手牌或先手错误")
	}
	if g.distance(3, bossSeat) != 1 || !g.sameTeam(0, 2) || !g.sameTeam(0, 3) || g.sameTeam(0, bossSeat) {
		t.Fatal("应使用三名联军与单独守将的阵营和距离")
	}
	if len(g.CombatEvents) < g.seatCount()+2 {
		t.Fatal("开战时应显示发牌、回合开始和正常摸牌")
	}
	for seat, count := range []int{4, 7, 4, 4} {
		event := g.CombatEvents[seat]
		if event.Type != "opening-draw" || event.Source != -1 || event.Target != seat || event.Count != count || len(event.Cards) != 0 {
			t.Fatalf("席位 %d 应收到来自牌堆的起手发牌事件，收到 %+v", seat, event)
		}
	}
	turn := slices.IndexFunc(g.CombatEvents, func(e combatEvent) bool { return e.Type == "turn" })
	draw := slices.IndexFunc(g.CombatEvents, func(e combatEvent) bool { return e.Type == "draw" && e.Target == 0 && e.Count == 2 })
	if turn < g.seatCount() || draw <= turn {
		t.Fatal("应先展示各席起手牌，再标出先手回合并展示正常摸牌")
	}
	if err := g.apply(host, move{Action: "surrender"}); err != nil {
		t.Fatal(err)
	}
	if err := g.apply(host, move{Action: "rematch"}); err != nil {
		t.Fatal(err)
	}
	if g.Phase != waiting || g.Hulao.Stage != 0 || g.Hulao.bossSeat() != hulaoLobbyBossSeat || !g.isComputer(hulaoLobbyBossSeat) || g.seatOf(1) < 0 || g.Players[g.seatOf(1)].Role != "" {
		t.Fatal("再战应保留席位并重置进度")
	}
}

func hulaoTestBattle() *room {
	g := &room{Version: roomVersion, Phase: playing, TurnNumber: 1, Hulao: &hulaoBattle{Stage: 1, BossSeat: hulaoBattleBossSeat}}
	for i := range g.seatCount() {
		if i != hulaoBattleBossSeat {
			g.Players[i] = player{ID: int64(i + 1), Name: fmt.Sprintf("联军%d", i+1), Role: "zhangfei", HP: 4, MaxHP: 4}
		}
	}
	g.Players[hulaoBattleBossSeat] = player{ID: computerID, Name: "吕布", Role: hulaoBossRole, HP: hulaoGuardHP, MaxHP: hulaoGuardHP}
	for i := range 24 {
		g.Deck = append(g.Deck, card{ID: 100 + i, Kind: "jink"})
	}
	return g
}

func TestHulaoTurnOrderAndHealthShift(t *testing.T) {
	g := hulaoTestBattle()
	bossSeat := g.Hulao.bossSeat()
	g.Players[3].Dead = true
	g.ExtraTurnTarget = 3
	for step, want := range []int{2, bossSeat, 2, 0} {
		if err := g.apply(g.Turn, move{Action: "end", DiscardID: g.autoDiscardIDs(g.Turn)}); err != nil {
			t.Fatal(err)
		}
		if g.Turn != want || g.Pending {
			t.Fatalf("应轮到席位 %d，当前为 %d，等待 %s", want, g.Turn, g.PendingKind)
		}
		if step == 1 && len(g.Players[bossSeat].Hand) != 1 {
			t.Fatal("守关阶段的吕布单回合基础摸一张牌")
		}
	}
	boss := &g.Players[bossSeat]
	boss.HP, boss.FaceDown, boss.Chained = 5, true, true
	boss.Hand = []card{{ID: 20, Kind: "jink"}}
	boss.Delayed = []card{{ID: 21, Kind: "lightning"}}
	boss.Armor = &card{ID: 22, Kind: "renwang_shield"}
	ally := &g.Players[0]
	ally.Hand = []card{{ID: 1, Kind: "slash", Suit: heart}}
	ally.Weapon = &card{ID: 2, Kind: "halberd"}
	if err := g.apply(0, move{Action: "play", CardID: 1, Targets: []int{bossSeat, 2}}); err != nil {
		t.Fatal(err)
	}
	if err := g.apply(bossSeat, move{Action: "accept"}); err != nil {
		t.Fatal(err)
	}
	if g.Hulao.Stage != 1 || boss.HP != 4 || !g.Pending || g.PendingTarget != 2 {
		t.Fatal("吕布达到阈值后应继续结算同一张杀的剩余目标")
	}
	if err := g.apply(2, move{Action: "accept"}); err != nil {
		t.Fatal(err)
	}
	if g.Hulao.Stage != 2 || g.Turn != 0 || boss.HP != hulaoFinaleHP || boss.MaxHP != hulaoFinaleHP ||
		boss.FaceDown || boss.Chained || len(boss.Delayed) != 0 || len(boss.Hand) != 4 || boss.Armor == nil || g.Players[2].HP != 3 {
		t.Fatal("决战应重置吕布并由首位存活联军行动，保留联军结算结果")
	}
	if !slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == 20 }) {
		t.Fatal("吕布的旧手牌应进入弃牌堆")
	}
	boss.HP = 1
	g.damage(0, bossSeat, 1, "skill")
	if v := g.view(3); v.Phase != finished || !v.Won || v.Winner != "联军" || g.view(bossSeat).Won {
		t.Fatal("决战击败吕布后，包括阵亡成员在内的联军获胜")
	}
}

func TestHulaoRecastAndSupplyDepletion(t *testing.T) {
	g := hulaoTestBattle()
	bossSeat := g.Hulao.bossSeat()
	g.Deck, g.Discard = nil, g.Deck
	g.Players[0].Hand = []card{{ID: 1, Kind: "crossbow"}, {ID: 2, Kind: "slash"}}
	if err := g.apply(0, move{Action: "skill", Skill: hulaoRecast, CardIDs: []int{2}}); err == nil {
		t.Fatal("重铸只接受手牌中的武器")
	}
	if err := g.apply(0, move{Action: "skill", Skill: hulaoRecast, CardIDs: []int{1}}); err != nil {
		t.Fatal(err)
	}
	boss := &g.Players[bossSeat]
	if g.Hulao.Stage != 2 || g.Hulao.Reshuffles != 1 || g.Turn != 0 || len(boss.Hand) != 4 || len(g.Players[0].Hand) != 4 {
		t.Fatal("重铸触发首次洗牌后，应从一号位开始决战")
	}
	testApply(t, g, 0, move{Action: "end", DiscardID: g.autoDiscardIDs(0)})
	if g.Turn != bossSeat || len(boss.Hand) != 8 || boss.ExtraSlash != 1 {
		t.Fatal("决战吕布应在二号位回合获得额外摸牌和杀次数")
	}
	g.Deck, g.Discard = nil, g.Deck
	if _, ok := g.takeTop(); !ok || g.Hulao.Reshuffles != 2 || g.Phase != playing {
		t.Fatal("第二次洗牌应允许当前角色完成回合")
	}
	if err := g.apply(bossSeat, move{Action: "end", DiscardID: g.autoDiscardIDs(bossSeat)}); err != nil {
		t.Fatal(err)
	}
	if g.Phase != finished || g.Winner != bossSeat || !g.Hulao.SupplyEnded {
		t.Fatal("第二次洗牌后的回合结束时应判吕布获胜")
	}
}

func TestHulaoJudgmentShiftEndsOldTurn(t *testing.T) {
	g := hulaoTestBattle()
	bossSeat := g.Hulao.bossSeat()
	boss := &g.Players[bossSeat]
	boss.HP = 6
	boss.Delayed = []card{{ID: 1, Kind: "lightning"}, {ID: 2, Kind: "indulgence"}}
	g.Deck = append(g.Deck, card{ID: 200, Kind: "jink", Suit: spade, Rank: 5})
	g.startTurn(bossSeat)
	if g.Hulao.Stage != 2 || g.Turn != 0 || boss.HP != hulaoFinaleHP || len(boss.Delayed) != 0 || len(boss.Hand) != 4 {
		t.Fatal("闪电触发决战后应跳过旧阶段剩余判定和摸牌")
	}
	if slices.Contains(g.Log, "吕布 的「乐不思蜀」生效，跳过出牌阶段") {
		t.Fatal("剩余判定应随旧回合结束")
	}
}

func TestHulaoAllianceRallyAndDefeat(t *testing.T) {
	g := hulaoTestBattle()
	bossSeat := g.Hulao.bossSeat()
	const fallen = 3
	g.Players[0].HP = 2
	g.Players[fallen].HP = 1
	g.Players[fallen].LimitedSkills = []string{"niepan"}
	g.Players[fallen].AcquiredSkills = []string{"jixi"}
	g.damage(bossSeat, fallen, 1, "skill")
	if g.Players[0].HP != 3 || len(g.Players[0].Hand) != 2 || len(g.Players[2].Hand) != 2 || !g.Players[fallen].Dead || g.Phase != playing {
		t.Fatal("一名联军阵亡后，其余存活联军应回复体力并摸牌")
	}
	ids := []int{g.Players[0].Hand[0].ID, g.Players[0].Hand[1].ID}
	if err := g.apply(0, move{Action: "skill", Skill: hulaoRally, CardIDs: ids, Target: bossSeat}); err == nil {
		t.Fatal("只能选择阵亡联军作为救援目标")
	}
	if err := g.apply(0, move{Action: "skill", Skill: hulaoRally, CardIDs: ids, Target: fallen}); err != nil {
		t.Fatal(err)
	}
	revived := g.Players[fallen]
	if revived.Dead || revived.HP != 2 || len(revived.Hand) != 2 || !g.Hulao.RallyUsed || len(g.Players[0].Hand) != 0 ||
		!slices.Contains(revived.LimitedSkills, "niepan") || !slices.Contains(revived.AcquiredSkills, "jixi") {
		t.Fatal("联军救援应消耗一次机会并保留觉醒和限定状态")
	}
	g.damage(bossSeat, fallen, 3, "skill")
	if err := g.apply(0, move{Action: "skill", Skill: hulaoRally, Target: fallen}); err == nil {
		t.Fatal("联军不能再次发动救援")
	}
	g.damage(bossSeat, 2, 4, "skill")
	g.damage(bossSeat, 0, 4, "skill")
	if g.Phase != finished || g.Winner != bossSeat {
		t.Fatal("联军全部阵亡时，吕布应立即获胜")
	}
}

func TestHulaoLegacyMatchFinishesWithSavedSeatOrder(t *testing.T) {
	g := hulaoTestBattle()
	g.Players[hulaoBattleBossSeat], g.Players[hulaoLobbyBossSeat] = g.Players[hulaoLobbyBossSeat], g.Players[hulaoBattleBossSeat]
	g.Hulao = &hulaoBattle{Stage: 1, NextAlly: 1}
	normalizeRoom(g)
	if g.view(0).Hulao.BossSeat != hulaoLobbyBossSeat {
		t.Fatal("旧牌局读回时应沿用四号位守将")
	}
	for _, want := range []int{3, 1, 3, 2, 3, 0} {
		testApply(t, g, g.Turn, move{Action: "end", DiscardID: g.autoDiscardIDs(g.Turn)})
		if g.Turn != want {
			t.Fatalf("旧局下一席应为 %d 号位，实际 %d", want+1, g.Turn+1)
		}
	}
}
