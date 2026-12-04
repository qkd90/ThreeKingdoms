package main

import "testing"

func TestJiePaoxiaoBonusAfterOffset(t *testing.T) {
	g := testRoom("jie_zhangfei", "caoren")
	g.Players[0].Hand = []card{testCard("slash", spade, 7), testCard("slash", spade, 8)}
	g.Players[1].Hand = []card{testCard("jink", diamond, 2)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if g.Players[1].HP != 4 || !g.Players[0].PaoxiaoBonus {
		t.Fatalf("杀被抵消后应保留咆哮加成: HP=%d bonus=%v", g.Players[1].HP, g.Players[0].PaoxiaoBonus)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 2 {
		t.Fatalf("咆哮加成应使下一次杀造成 2 点伤害: %d", g.Players[1].HP)
	}
}

func TestJieJianxiongDrawsAndTakesDamageCard(t *testing.T) {
	g := testRoom("jie_caocao", "caoren")
	g.Turn = 1
	g.Players[1].Hand = []card{testCard("slash", spade, 7)}
	g.Deck = []card{testCard("peach", heart, 3)}
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	testApply(t, &g, 0, move{Action: "accept"})
	if g.Players[0].HP != 3 {
		t.Fatalf("界曹操应受到 1 点伤害: %d", g.Players[0].HP)
	}
	if len(g.Players[0].Hand) != 2 {
		t.Fatalf("界奸雄应摸一张并获得造成伤害的牌: %d", len(g.Players[0].Hand))
	}
}

func TestJieBiyueDrawsTwoWithoutHand(t *testing.T) {
	g := testRoom("jie_diaochan", "caoren")
	g.Players[0].Hand = nil
	g.Deck = []card{testCard("jink", diamond, 2), testCard("peach", heart, 3), testCard("slash", spade, 5)}
	g.afterTurn(0)
	if len(g.Players[0].Hand) != 2 {
		t.Fatalf("无手牌时闭月应摸两张: %d", len(g.Players[0].Hand))
	}
	g.afterTurn(0)
	if len(g.Players[0].Hand) != 3 {
		t.Fatalf("有手牌时闭月应摸一张: %d", len(g.Players[0].Hand))
	}
}

func TestJieLuoshenIgnoresHandLimit(t *testing.T) {
	g := testRoom("jie_zhenji", "caoren")
	g.Deck = []card{testCard("slash", spade, 7)}
	g.luoshen(0)
	if !g.Players[0].LuoshenFree || len(g.Players[0].Hand) != 1 {
		t.Fatalf("界洛神应获得黑色判定牌并免除手牌上限: free=%v hand=%d", g.Players[0].LuoshenFree, len(g.Players[0].Hand))
	}
	if g.handLimitFor(0) != len(g.Players[0].Hand) {
		t.Fatalf("界洛神获得的牌不计入手牌上限: %d", g.handLimitFor(0))
	}
}

func TestJieGuicaiReplacesWithEquipment(t *testing.T) {
	g := testRoom("jie_simayi", "caoren")
	g.Deck = []card{testCard("slash", spade, 7)}
	armor := testCard("eight_diagram", heart, 2)
	g.Players[0].Armor = &armor
	judged, ok := g.judge(0, "red")
	if !ok || g.effectiveSuit(0, judged) != heart {
		t.Fatalf("界鬼才应能用装备牌替换判定牌: %+v", judged)
	}
	if g.Players[0].Armor != nil {
		t.Fatal("用于替换的装备应离开装备区")
	}
}

func TestJieYaowuDrawsByDamageCardColor(t *testing.T) {
	g := testRoom("caoren", "jie_huaxiong")
	g.Players[0].Hand = []card{testCard("slash", heart, 7)}
	g.Deck = []card{testCard("peach", heart, 3), testCard("jink", diamond, 2)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 5 {
		t.Fatalf("界华雄应受到 1 点伤害: %d", g.Players[1].HP)
	}
	if len(g.Players[0].Hand) != 1 {
		t.Fatalf("红色杀造成伤害时伤害来源应摸一张: %d", len(g.Players[0].Hand))
	}
}

func TestShizhanStartsDuel(t *testing.T) {
	g := testRoom("jie_huaxiong", "caoren")
	found := false
	for _, action := range g.skillActions(0) {
		if action.ID == "shizhan" {
			found = true
		}
	}
	if !found {
		t.Fatal("出牌阶段应可发动势斩")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "shizhan", Target: 1})
	if !g.Pending || g.PendingKind != "duel" || g.PendingSource != 1 || g.PendingTarget != 0 {
		t.Fatalf("势斩应令目标对界华雄使用决斗: %+v", g.currentSpec())
	}
	if g.Players[0].ShizhanUsed != 1 {
		t.Fatalf("势斩次数应累计: %d", g.Players[0].ShizhanUsed)
	}
}

func TestJieZhihengExtraDrawWhenHandEmptied(t *testing.T) {
	g := testRoom("jie_sunquan", "caoren")
	g.Players[0].Hand = []card{testCard("jink", diamond, 2)}
	g.Deck = []card{testCard("peach", heart, 3), testCard("peach", heart, 4)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "zhiheng_jie", CardIDs: []int{g.Players[0].Hand[0].ID}})
	if len(g.Players[0].Hand) != 2 {
		t.Fatalf("弃光手牌时应额外摸一张: %d", len(g.Players[0].Hand))
	}
}

func TestJieTuxiStealsFromTarget(t *testing.T) {
	g := testRoom("jie_zhangliao", "caoren")
	g.Turn = 0
	g.AwaitingDraw = true
	g.DrawCount = 2
	g.Players[1].Hand = []card{testCard("peach", heart, 3)}
	g.Deck = []card{testCard("jink", diamond, 2)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "tuxi_jie", Choice: "draw", Targets: []int{1}})
	if g.AwaitingDraw || len(g.Players[0].Hand) != 2 || len(g.Players[1].Hand) != 0 {
		t.Fatalf("界突袭应少摸一张并取得目标一张手牌: hand=%d target=%d", len(g.Players[0].Hand), len(g.Players[1].Hand))
	}
}
