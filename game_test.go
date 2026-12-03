package main

import (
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
	// 仅剩的敌方座次 2 相隔 2，默认攻击范围 1 无法指定。
	if err := g.apply(0, move{Action: "play", CardID: slash.ID, Target: 2}); err == nil {
		t.Fatal("攻击范围不足时不应能使用杀")
	}
	g.Players[0].Weapon = &card{ID: 900, Kind: "blade", Suit: spade, Rank: 5}
	if g.attackRange(0) != 3 || g.distance(0, 2) != 2 {
		t.Fatalf("武器范围或距离计算错误: range=%d dist=%d", g.attackRange(0), g.distance(0, 2))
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
	if g2.Phase != finished || !g2.Players[1].Dead {
		t.Fatalf("放弃自救应阵亡: phase=%s dead=%v", g2.Phase, g2.Players[1].Dead)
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

func TestDealChoicesFivePerSeat(t *testing.T) {
	g := room{Version: roomVersion, Phase: choosing, Players: [seatLimit]player{{ID: 1, Name: "甲"}, {ID: -1, Name: "电脑对手"}}}
	g.dealChoices()
	if len(g.Choices[0]) != 5 || len(g.Choices[1]) != 5 {
		t.Fatalf("每人应分发 5 名候选: %+v", g.Choices)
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
