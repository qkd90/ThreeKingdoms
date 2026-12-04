package main

import (
	"slices"
	"testing"
)

var testCardID = 500

func testCard(kind, suit string, rank int) card {
	testCardID++
	return card{ID: testCardID, Kind: kind, Suit: suit, Rank: rank}
}

func testRoom(firstRole, secondRole string) room {
	g := room{Version: roomVersion, Phase: playing, Turn: 0, TurnNumber: 2}
	for i, roleID := range []string{firstRole, secondRole} {
		p := &g.Players[i]
		p.Name = []string{"甲", "乙"}[i]
		p.Role = roleID
		p.HP, p.MaxHP = 4, 4
		if role := roleByID(roleID); role != nil {
			p.HP, p.MaxHP = role.HP, role.HP
		}
	}
	return g
}

func testApply(t *testing.T, g *room, seat int, action move) {
	t.Helper()
	if err := g.apply(seat, action); err != nil {
		t.Fatalf("执行 %+v 失败: %v", action, err)
	}
}

func TestStandardDeckComposition(t *testing.T) {
	if len(standardDeck) != 108 {
		t.Fatalf("标准牌堆为 %d 张，期望 108", len(standardDeck))
	}
	counts := map[string]int{}
	for _, entry := range standardDeck {
		counts[entry.kind]++
		if cardByID(entry.kind).ID != entry.kind {
			t.Fatalf("牌堆引用了未收录的牌: %s", entry.kind)
		}
	}
	want := map[string]int{
		"slash": 30, "jink": 15, "peach": 8,
		"duel": 3, "ex_nihilo": 4, "snatch": 5, "dismantlement": 6,
		"collateral": 2, "nullification": 4, "amazing_grace": 2, "god_salvation": 1,
		"savage_assault": 3, "archery_attack": 1, "indulgence": 3, "lightning": 2,
		"crossbow": 2, "eight_diagram": 2, "ice_sword": 1, "renwang_shield": 1,
	}
	for kind, expected := range want {
		if counts[kind] != expected {
			t.Errorf("%s 数量为 %d，期望 %d", kind, counts[kind], expected)
		}
	}
}

func TestFreePlayAndSlashLimit(t *testing.T) {
	g := testRoom("caoren", "caoren")
	g.Players[0].Hand = []card{
		testCard("slash", spade, 7),
		testCard("slash", spade, 8),
		testCard("ex_nihilo", heart, 7),
		testCard("ex_nihilo", heart, 8),
	}
	g.Deck = []card{
		testCard("slash", club, 2), testCard("slash", club, 3),
		testCard("slash", club, 4), testCard("slash", club, 5),
	}
	findKind := func(kind string) int {
		for _, c := range g.Players[0].Hand {
			if c.Kind == kind {
				return c.ID
			}
		}
		return 0
	}
	// 无中生有可以连续使用，不再受军令限制。
	testApply(t, &g, 0, move{Action: "play", CardID: findKind("ex_nihilo")})
	testApply(t, &g, 0, move{Action: "play", CardID: findKind("ex_nihilo")})
	if g.Pending && g.PendingKind != "strike" {
		t.Fatalf("连续使用无中生有不应产生其他响应: %+v", g)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: findKind("slash")})
	if !g.Pending || g.PendingKind != "strike" {
		t.Fatalf("杀没有进入响应: %+v", g)
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 3 {
		t.Fatalf("杀没有造成伤害: %d", g.Players[1].HP)
	}
	// 同一回合第二次使用杀应被拒绝（除非咆哮/连弩）。
	g.Players[0].Hand = append(g.Players[0].Hand, testCard("slash", spade, 9))
	if err := g.apply(0, move{Action: "play", CardID: g.Players[0].Hand[len(g.Players[0].Hand)-1].ID}); err == nil {
		t.Fatal("杀每回合限一次")
	}
}

func TestZhugeliannuAndPaoxiaoUnlimitedSlash(t *testing.T) {
	g := testRoom("zhangfei", "caoren")
	g.Players[0].Hand = []card{
		testCard("slash", spade, 7),
		testCard("slash", spade, 8),
		testCard("slash", spade, 9),
	}
	for i := 0; i < 3; i++ {
		testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
		testApply(t, &g, 1, move{Action: "accept"})
	}
	if g.Players[1].HP != 1 {
		t.Fatalf("咆哮应允许连续使用杀: HP=%d", g.Players[1].HP)
	}
}

func TestWeaponRangeAndDistance(t *testing.T) {
	g := room{Version: roomVersion, Phase: playing, Turn: 0, TurnNumber: 2, TwoVTwo: true}
	for i := range 4 {
		g.Players[i] = player{ID: int64(i + 1), Name: []string{"甲", "乙", "丙", "丁"}[i], Role: "caoren", HP: 4, MaxHP: 4}
	}
	g.Players[3].Dead = true
	slash := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash, testCard("slash", spade, 8)}
	// 仅剩的敌方座次 2 相隔 2，默认攻击范围 1 无法指定；同队的座次 1 在范围内。
	if target, err := g.cardTarget(0, slash, 2); err != nil || target == 2 {
		t.Fatalf("攻击范围不足时不应能指定座次 2: %d %v", target, err)
	}
	g.Players[0].Weapon = &card{ID: 900, Kind: "blade", Suit: spade, Rank: 5}
	if g.attackRange(0) != 3 || g.distance(0, 2) != 2 {
		t.Fatalf("武器范围或距离计算错误: range=%d dist=%d", g.attackRange(0), g.distance(0, 2))
	}
	if target, err := g.cardTarget(0, slash, 2); err != nil || target != 2 {
		t.Fatalf("长武器应能攻击距离 2 的目标: %d %v", target, err)
	}
	if err := g.apply(0, move{Action: "play", CardID: slash.ID, Target: 2}); err != nil {
		t.Fatalf("长武器应能攻击距离 2 的目标: %v", err)
	}
}

func TestNullifyChainCancelsAndRestores(t *testing.T) {
	g := testRoom("caoren", "caoren")
	g.Players[0].Hand = []card{testCard("ex_nihilo", heart, 7)}
	g.Players[1].Hand = []card{testCard("nullification", spade, 11), testCard("nullification", club, 12)}
	g.Deck = []card{testCard("slash", spade, 1), testCard("slash", spade, 2)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	if !g.Pending || g.PendingKind != "nullify" || g.PendingTarget != 1 {
		t.Fatalf("对手持有无懈可击时应进入无懈窗口: %+v", g)
	}
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	// 使用者没有无懈可击，无中生有被抵消，不摸牌。
	if g.Pending || len(g.Players[0].Hand) != 0 {
		t.Fatalf("无懈可击应抵消无中生有: pending=%v hand=%d", g.Pending, len(g.Players[0].Hand))
	}
}

func TestDyingNeedsPeach(t *testing.T) {
	g := testRoom("caoren", "caoren")
	g.Players[1].HP = 1
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	g.Players[1].Hand = []card{testCard("peach", heart, 3)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	testApply(t, &g, 1, move{Action: "accept"})
	if !g.Pending || g.PendingKind != "dying" || g.PendingTarget != 1 {
		t.Fatalf("体力归零后应进入濒死求桃: %+v", g)
	}
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if g.Pending || g.Players[1].Dead || g.Players[1].HP != 1 {
		t.Fatalf("桃应救回濒死角色: %+v", g.Players[1])
	}

	g2 := testRoom("caoren", "caoren")
	g2.Players[1].HP = 1
	g2.Players[0].Hand = []card{testCard("slash", spade, 7)}
	g2.Players[1].Hand = []card{testCard("peach", heart, 4)}
	testApply(t, &g2, 0, move{Action: "play", CardID: g2.Players[0].Hand[0].ID})
	testApply(t, &g2, 1, move{Action: "accept"})
	if !g2.Pending || g2.PendingKind != "dying" {
		t.Fatalf("有桃时应进入濒死求桃: %+v", g2)
	}
	testApply(t, &g2, 1, move{Action: "accept"})
	if !g2.Pending || g2.PendingKind != "dying" || g2.PendingTarget != 0 || g2.PendingAim != 1 {
		t.Fatalf("濒死者放弃后应询问其他角色: %+v", g2.currentSpec())
	}
	testApply(t, &g2, 0, move{Action: "accept"})
	if g2.Phase != finished || !g2.Players[1].Dead {
		t.Fatalf("无人救援应阵亡: phase=%s dead=%v", g2.Phase, g2.Players[1].Dead)
	}
}

func TestTeammateCanSaveDyingAlly(t *testing.T) {
	g := teamRoom("caocao", "zhangliao", "lvbu", "diaochan")
	g.Players[1].HP = 1
	slash := testCard("slash", spade, 7)
	peach := testCard("peach", heart, 3)
	g.Players[0].Hand = []card{slash, peach}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	for range 6 {
		if !g.Pending || g.PendingKind != "dying" || g.PendingTarget == 0 {
			break
		}
		testApply(t, &g, g.PendingTarget, move{Action: "accept"})
	}
	if !g.Pending || g.PendingTarget != 0 || g.PendingAim != 1 {
		t.Fatalf("应轮到队友响应: %+v", g.currentSpec())
	}
	testApply(t, &g, 0, move{Action: "play", CardID: peach.ID})
	if g.Players[1].Dead || g.Players[1].HP != 1 || g.Pending {
		t.Fatalf("队友的桃应救回濒死角色: %+v", g.Players[1])
	}
}

func TestDelayedIndulgenceSkipsPlayPhase(t *testing.T) {
	g := testRoom("caoren", "caoren")
	g.Turn = 0
	g.Players[1].Delayed = []card{testCard("indulgence", spade, 6)}
	// 判定牌为方块（非红桃），乐不思蜀生效。
	g.Deck = []card{testCard("slash", spade, 1), testCard("jink", diamond, 2)}
	g.startTurn(1)
	if !g.Players[1].SkipPlay {
		t.Fatalf("乐不思蜀应跳过出牌阶段: %+v", g.Players[1])
	}
	if g.AwaitingDraw || g.Players[1].SkipDraw {
		t.Fatal("乐不思蜀不应影响摸牌")
	}
}

func TestJuedouAlternatesSlash(t *testing.T) {
	g := testRoom("caoren", "caoren")
	g.Players[0].Hand = []card{testCard("duel", spade, 1)}
	g.Players[1].Hand = []card{testCard("slash", club, 2), testCard("slash", club, 3)}
	g.Players[0].Hand = append(g.Players[0].Hand, testCard("slash", spade, 4))
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	if !g.Pending || g.PendingKind != "duel" || g.PendingTarget != 1 {
		t.Fatalf("决斗应由目标先响应: %+v", g)
	}
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if g.PendingTarget != 0 || g.PendingKind != "duel" {
		t.Fatalf("决斗应轮换到使用者响应: %+v", g)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[len(g.Players[0].Hand)-1].ID})
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if !g.Pending || g.PendingTarget != 0 {
		t.Fatalf("再次轮换错误: %+v", g)
	}
	testApply(t, &g, 0, move{Action: "accept"})
	if g.Players[0].HP != 3 || g.Players[1].HP != 4 {
		t.Fatalf("决斗未打出杀的一方应受伤: %d/%d", g.Players[0].HP, g.Players[1].HP)
	}
}

func TestNormalizeLegacyRoomResetsToChoosing(t *testing.T) {
	legacy := room{Phase: playing, Players: [seatLimit]player{{ID: 1, Name: "甲", Role: "warden", HP: 5}, {ID: -1, Name: "电脑对手"}}}
	normalizeRoom(&legacy)
	if legacy.Version != roomVersion {
		t.Fatal("旧牌局未标记版本")
	}
	if legacy.Phase != choosing {
		t.Fatalf("双方席位齐全的旧牌局应重置为选将: %s", legacy.Phase)
	}
	if legacy.Players[0].Role != "" || len(legacy.Players[0].Hand) != 0 {
		t.Fatal("旧牌局应清空选将与手牌")
	}
}

func TestDealChoicesSevenPerSeat(t *testing.T) {
	g := room{Version: roomVersion, Phase: choosing, Players: [seatLimit]player{{ID: 1, Name: "甲"}, {ID: -1, Name: "电脑对手"}}}
	g.dealChoices()
	if len(g.Choices[0]) != 7 || len(g.Choices[1]) != 7 {
		t.Fatalf("每人应分发 7 名候选: %+v", g.Choices)
	}
	seen := map[string]bool{}
	for _, id := range append(append([]string{}, g.Choices[0]...), g.Choices[1]...) {
		if seen[id] {
			t.Fatalf("候选武将重复: %s", id)
		}
		seen[id] = true
	}
	var outsider string
	for i := range roles {
		if !seen[roles[i].ID] {
			outsider = roles[i].ID
			break
		}
	}
	if outsider == "" {
		t.Fatal("找不到候选之外的武将")
	}
	if err := g.apply(0, move{Action: "choose", Role: outsider}); err == nil {
		t.Fatal("候选之外的武将不应能被选择")
	}
	if err := g.apply(0, move{Action: "choose", Role: g.Choices[0][0]}); err != nil {
		t.Fatalf("候选武将选择失败: %v", err)
	}
}

func TestOnlyCrossbowGrantsUnlimitedSlash(t *testing.T) {
	g := testRoom("caoren", "caoren")
	axe := testCard("axe", diamond, 5)
	g.Players[0].Weapon = &axe
	g.Players[0].Hand = []card{testCard("slash", spade, 7), testCard("slash", spade, 8)}
	g.Deck = []card{testCard("jink", club, 2), testCard("jink", club, 3)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if err := g.apply(0, move{Action: "play", CardID: g.Players[0].Hand[0].ID, Target: 1}); err == nil {
		t.Fatal("装备其他武器时杀仍应每回合限一次")
	}
	crossbow := testCard("crossbow", club, 1)
	g.Players[0].Weapon = &crossbow
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 2 {
		t.Fatalf("诸葛连弩应允许继续使用杀: %d", g.Players[1].HP)
	}
}

func teamRoom(roles ...string) room {
	g := room{Version: roomVersion, Phase: playing, Turn: 0, TurnNumber: 2, TwoVTwo: true}
	for i, id := range roles {
		p := &g.Players[i]
		p.Name = []string{"甲", "乙", "丙", "丁"}[i]
		p.Role = id
		p.HP, p.MaxHP = 4, 4
	}
	return g
}

func TestSnatchCanTargetTeammate(t *testing.T) {
	g := teamRoom("caocao", "zhangliao", "lvbu", "diaochan")
	snatch := testCard("snatch", spade, 3)
	g.Players[0].Hand = []card{snatch}
	g.Players[1].Hand = []card{testCard("peach", heart, 2)}
	if !g.canPlay(0, snatch) {
		t.Fatal("距离 1 且队友有牌时应能使用顺手牵羊")
	}
	target, err := g.cardTarget(0, snatch, 1)
	if err != nil || target != 1 {
		t.Fatalf("应能指定队友为目标: %d %v", target, err)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: snatch.ID, Target: 1})
	if len(g.Players[1].Hand) != 0 || len(g.Players[0].Hand) != 1 || g.Players[0].Hand[0].Kind != "peach" {
		t.Fatalf("应获得队友的一张牌: 我方 %+v 队友 %+v", g.Players[0].Hand, g.Players[1].Hand)
	}
}

func TestSnatchAndDismantleReachJudgementArea(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	g.Turn = 0
	indulgence := testCard("indulgence", spade, 6)
	g.Players[1].Delayed = []card{indulgence}
	snatch := testCard("snatch", spade, 3)
	g.Players[0].Hand = []card{snatch}
	if !g.canPlay(0, snatch) {
		t.Fatal("对方只有判定区有牌时也应能使用顺手牵羊")
	}
	testApply(t, &g, 0, move{Action: "play", CardID: snatch.ID, Target: 1})
	if len(g.Players[1].Delayed) != 0 {
		t.Fatalf("判定区的牌应被牵走: %+v", g.Players[1].Delayed)
	}
	if len(g.Players[0].Hand) != 1 || g.Players[0].Hand[0].ID != indulgence.ID {
		t.Fatalf("牵走的牌应进入手牌: %+v", g.Players[0].Hand)
	}

	lightning := testCard("lightning", spade, 1)
	g.Players[1].Delayed = []card{lightning}
	dismantle := testCard("dismantlement", club, 4)
	g.Players[0].Hand = []card{dismantle}
	testApply(t, &g, 0, move{Action: "play", CardID: dismantle.ID, Target: 1})
	if len(g.Players[1].Delayed) != 0 {
		t.Fatalf("过河拆桥应能弃置判定区的牌: %+v", g.Players[1].Delayed)
	}
	if !slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == lightning.ID }) {
		t.Fatalf("被拆的判定牌应进入弃牌堆: %+v", g.Discard)
	}
}

func TestCombatEventCarriesSuitAndRank(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	g.Turn = 0
	slash := testCard("slash", heart, 12)
	jink := testCard("jink", diamond, 4)
	g.Players[0].Hand = []card{slash}
	g.Players[1].Hand = []card{jink}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	used := g.CombatEvents[len(g.CombatEvents)-1]
	if used.Card != "slash" || used.Suit != heart || used.Rank != 12 || used.Response {
		t.Fatalf("使用事件应带上花色点数: %+v", used)
	}
	testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
	played := g.CombatEvents[len(g.CombatEvents)-1]
	if played.Card != "jink" || played.Suit != diamond || played.Rank != 4 || !played.Response {
		t.Fatalf("打出事件应带上花色点数: %+v", played)
	}
	if played.Source != 1 || played.Target != 0 {
		t.Fatalf("打出事件应指向出杀的一方: %+v", played)
	}
}

func TestSingleTargetCardsCanTargetTeammate(t *testing.T) {
	g := teamRoom("caocao", "zhangliao", "lvbu", "diaochan")
	g.Players[1].Hand = []card{testCard("peach", heart, 2)}
	for _, kind := range []string{"slash", "duel", "indulgence", "supply_shortage"} {
		c := testCard(kind, spade, 7)
		target, err := g.cardTarget(0, c, 1)
		if err != nil || target != 1 {
			t.Fatalf("%s 应能指定队友为目标: %d %v", kind, target, err)
		}
	}
}

func TestSupplyShortageNeedsDistanceOne(t *testing.T) {
	g := teamRoom("caocao", "zhangliao", "lvbu", "diaochan")
	shortage := testCard("supply_shortage", spade, 10)
	g.Players[0].Hand = []card{shortage}
	if !g.canPlay(0, shortage) {
		t.Fatal("距离 1 的队友应能成为兵粮寸断的目标")
	}
	if target, err := g.cardTarget(0, shortage, 2); err != nil || target == 2 {
		t.Fatalf("兵粮寸断不应能指定距离 2 的角色: %d %v", target, err)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: shortage.ID, Target: 1})
	if len(g.Players[1].Delayed) != 1 || g.Players[1].Delayed[0].Kind != "supply_shortage" {
		t.Fatalf("兵粮寸断应置入目标的判定区: %+v", g.Players[1].Delayed)
	}
}

func TestCollateralAttacksChosenVictim(t *testing.T) {
	g := teamRoom("caocao", "zhangliao", "lvbu", "diaochan")
	weapon := testCard("blade", spade, 5)
	g.Players[1].Weapon = &weapon
	slash := testCard("slash", spade, 7)
	g.Players[1].Hand = []card{slash}
	collateral := testCard("collateral", club, 12)
	g.Players[0].Hand = []card{collateral}
	testApply(t, &g, 0, move{Action: "play", CardID: collateral.ID, Target: 1, Targets: []int{1, 3}})
	if !g.Pending || g.PendingKind != "collateral" || g.PendingAim != 3 {
		t.Fatalf("借刀杀人应记录被攻击者: %+v", g.currentSpec())
	}
	testApply(t, &g, 1, move{Action: "play", CardID: slash.ID})
	if !g.Pending || g.PendingKind != "strike" || g.PendingTarget != 3 {
		t.Fatalf("被借刀者应向指定角色出杀: %+v", g.currentSpec())
	}
}

func TestAmazingGraceRevealsAndEachPicksOne(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	g.Turn = 0
	grace := testCard("amazing_grace", heart, 3)
	g.Players[0].Hand = []card{grace}
	g.Players[1].Hand = nil
	g.Deck = []card{
		testCard("slash", spade, 2), testCard("peach", heart, 3),
		testCard("jink", club, 4), testCard("duel", diamond, 5),
	}
	testApply(t, &g, 0, move{Action: "play", CardID: grace.ID})
	if len(g.GracePool) != 2 {
		t.Fatalf("应亮出等同于目标角色数的牌: %d", len(g.GracePool))
	}
	if !g.Pending || g.PendingKind != "grace" || g.PendingTarget != 0 {
		t.Fatalf("应先由使用者选择: %+v", g.currentSpec())
	}
	pick := g.GracePool[0]
	testApply(t, &g, 0, move{Action: "grace", CardID: pick.ID})
	if !g.Pending || g.PendingTarget != 1 {
		t.Fatalf("应轮到对手选择: %+v", g.currentSpec())
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Pending || len(g.GracePool) != 0 {
		t.Fatalf("选完后不应再有响应: %+v %+v", g.currentSpec(), g.GracePool)
	}
	if len(g.Players[0].Hand) != 1 || g.Players[0].Hand[0].ID != pick.ID || len(g.Players[1].Hand) != 1 {
		t.Fatalf("双方应各获得一张: %+v %+v", g.Players[0].Hand, g.Players[1].Hand)
	}
}

func TestIceSwordPreventsDamageAndDiscards(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	g.Turn = 0
	sword := testCard("ice_sword", spade, 2)
	g.Players[0].Weapon = &sword
	slash := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash}
	g.Players[1].Hand = []card{testCard("peach", heart, 3)}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 4 {
		t.Fatalf("寒冰剑应防止伤害: %d", g.Players[1].HP)
	}
	if len(g.Players[1].Hand) != 0 {
		t.Fatalf("寒冰剑应弃置目标的手牌: %+v", g.Players[1].Hand)
	}
}

func TestAxeNeedsTwoCardsBesidesWeapon(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	g.Turn = 0
	axe := testCard("axe", diamond, 5)
	g.Players[0].Weapon = &axe
	slash := testCard("slash", spade, 7)
	jink := testCard("jink", heart, 2)
	g.Players[0].Hand = []card{slash, testCard("peach", heart, 3)}
	g.Players[1].Hand = []card{jink}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
	if g.Players[1].HP != 4 {
		t.Fatalf("只有一张可弃的牌时贯石斧不应发动: %d", g.Players[1].HP)
	}

	g2 := testRoom("caocao", "zhangliao")
	g2.Turn = 0
	g2.Players[0].Weapon = &axe
	slash2 := testCard("slash", spade, 7)
	jink2 := testCard("jink", heart, 2)
	g2.Players[0].Hand = []card{slash2, testCard("peach", heart, 3), testCard("jink", club, 4)}
	g2.Players[1].Hand = []card{jink2}
	testApply(t, &g2, 0, move{Action: "play", CardID: slash2.ID, Target: 1})
	testApply(t, &g2, 1, move{Action: "play", CardID: jink2.ID})
	if g2.Players[1].HP != 3 {
		t.Fatalf("弃两张牌后贯石斧应使杀命中: %d", g2.Players[1].HP)
	}
}

func TestKylinBowDiscardsOneHorse(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	g.Turn = 0
	bow := testCard("kylin_bow", heart, 5)
	g.Players[0].Weapon = &bow
	plus := testCard("jueying", spade, 5)
	minus := testCard("chitu", heart, 5)
	g.Players[1].HorsePlus = &plus
	g.Players[1].HorseMinus = &minus
	slash := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash}
	g.Players[1].Hand = nil
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HorseMinus != nil || g.Players[1].HorsePlus == nil {
		t.Fatalf("麒麟弓应只弃置一张坐骑: +1 %v -1 %v", g.Players[1].HorsePlus, g.Players[1].HorseMinus)
	}
}

func TestHalberdAddsTwoExtraTargets(t *testing.T) {
	g := teamRoom("caocao", "zhangliao", "lvbu", "diaochan")
	halberd := testCard("halberd", diamond, 12)
	g.Players[0].Weapon = &halberd
	slash := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 2})
	if len(g.PendingQueue) != 2 {
		t.Fatalf("方天画戟应追加两个目标: %+v", g.PendingQueue)
	}
	targets := []int{g.PendingQueue[0].Target, g.PendingQueue[1].Target}
	if targets[0] != 1 || targets[1] != 3 {
		t.Fatalf("额外目标应包含队友与另一名敌人: %+v", targets)
	}
}

func TestDoubleSwordTargetChooses(t *testing.T) {
	g := testRoom("zhangfei", "diaochan")
	g.Turn = 0
	sword := testCard("double_sword", spade, 2)
	g.Players[0].Weapon = &sword
	slash := testCard("slash", spade, 7)
	peach := testCard("peach", heart, 3)
	g.Players[0].Hand = []card{slash}
	g.Players[1].Hand = []card{peach}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	if !g.Pending || g.PendingKind != "double_sword" || g.PendingTarget != 1 {
		t.Fatalf("雌雄双股剑应先让目标选择: %+v", g.currentSpec())
	}
	testApply(t, &g, 1, move{Action: "play", CardID: peach.ID})
	if !g.Pending || g.PendingKind != "strike" || len(g.Players[1].Hand) != 0 {
		t.Fatalf("目标弃牌后应继续结算杀: %+v %+v", g.currentSpec(), g.Players[1].Hand)
	}
}
