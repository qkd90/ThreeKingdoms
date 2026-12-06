package main

import (
	"slices"
	"testing"
)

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
	if g.Prompt == nil || g.Prompt.Key != "jianxiong_jie2" {
		t.Fatalf("受到伤害后应询问是否发动界奸雄: %+v", g.Prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if len(g.Players[0].Hand) != 2 {
		t.Fatalf("界奸雄应摸一张并获得造成伤害的牌: %d", len(g.Players[0].Hand))
	}
}

func TestJieBiyueDrawsTwoWithoutHand(t *testing.T) {
	// 对手用曹操：没有结束阶段的技能询问，回合可以连续结束。
	g := testRoom("jie_diaochan", "caocao")
	g.Players[0].Hand = nil
	for range 8 {
		g.Deck = append(g.Deck, testCard("jink", diamond, 2))
	}
	testApply(t, &g, 0, move{Action: "end"})
	if g.Prompt == nil || g.Prompt.Key != "biyue_jie2" || g.Prompt.Amount != 2 {
		t.Fatalf("结束阶段应询问无手牌的界闭月（摸两张）: %+v", g.Prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if len(g.Players[0].Hand) != 2 {
		t.Fatalf("无手牌时闭月应摸两张: %d", len(g.Players[0].Hand))
	}
	testApply(t, &g, 1, move{Action: "end"})
	testApply(t, &g, 0, move{Action: "end", DiscardID: g.autoDiscardIDs(0)})
	before := len(g.Players[0].Hand)
	if g.Prompt == nil || g.Prompt.Key != "biyue_jie2" || g.Prompt.Amount != 1 {
		t.Fatalf("有手牌时闭月应只摸一张: %+v", g.Prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if len(g.Players[0].Hand) != before+1 {
		t.Fatalf("有手牌时闭月应摸一张: %d", len(g.Players[0].Hand))
	}
}

func TestJieLuoshenIgnoresHandLimit(t *testing.T) {
	g := testRoom("jie_zhenji", "caoren")
	regular := []card{testCard("jink", diamond, 2), testCard("peach", heart, 3),
		testCard("slash", spade, 8), testCard("slash", spade, 9)}
	g.Players[0].Hand = slices.Clone(regular)
	obtained := testCard("slash", spade, 7)
	g.Deck = []card{obtained}
	g.startTurn(0)
	if g.Prompt == nil || g.Prompt.Key != "luoshen_jie2" {
		t.Fatalf("准备阶段应询问是否发动界洛神: %+v", g.Prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if g.Pending {
		t.Fatalf("牌堆已空时不应再询问重复洛神: %+v", g.Prompt)
	}
	if !slices.Equal(g.Players[0].LuoshenCards, []int{obtained.ID}) || g.handLimitFor(0) != 4 {
		t.Fatal("仅洛神获得的一张牌不计入手牌上限")
	}
	if err := g.endTurn(0, []int{obtained.ID}); err == nil || len(g.Players[0].Hand) != 5 {
		t.Fatal("正常弃牌须从计入上限的手牌中选择")
	}
	ids := g.autoDiscardIDs(0)
	if len(ids) != 1 || ids[0] == obtained.ID {
		t.Fatal("自动弃牌应选择一张普通手牌")
	}
	testApply(t, &g, 0, move{Action: "end", DiscardID: ids})
	if !slices.Contains(g.Players[0].Hand, obtained) || len(g.Players[0].Hand) != 4 {
		t.Fatal("弃牌后应保留洛神牌")
	}
}

func TestJieFankuiTriggersForEachDamagePoint(t *testing.T) {
	g := testRoom("caoren", "jie_simayi")
	g.Players[0].Hand = []card{testCard("slash", spade, 7), testCard("peach", heart, 3)}
	g.damage(0, 1, 2, "skill")
	for range 2 {
		if g.Prompt == nil || g.Prompt.Key != "fankui_jie2" {
			t.Fatalf("每受到 1 点伤害应分别询问界反馈: %+v", g.Prompt)
		}
		testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, Choice: jieAlignHandOption})
	}
	if len(g.Players[0].Hand) != 0 || len(g.Players[1].Hand) != 2 {
		t.Fatal("界反馈受到 2 点伤害应分别取得两张牌")
	}
}

func TestTishenCanBeSavedForALaterPreparation(t *testing.T) {
	for _, tc := range []struct {
		role, skill string
		healedTo    int
	}{{"zhangfei", "tishen", 2}, {"jie_zhangfei", "tishen_jie", 4}} {
		t.Run(tc.role, func(t *testing.T) {
			g := testRoom(tc.role, "caoren")
			p := &g.Players[0]
			p.HP, p.TishenHP = 1, 2
			for i := range 10 {
				g.Deck = append(g.Deck, testCard("slash", spade, i+1))
			}
			g.startTurn(0)
			if g.Prompt == nil || g.Prompt.Key != "tishen" || !g.Prompt.Skip || g.Prompt.Amount != tc.healedTo-1 || p.HP != 1 || len(p.Hand) != 0 || len(p.LimitedSkills) != 0 {
				t.Fatal("准备阶段应先询问，作答前不回复体力或消耗替身次数")
			}
			testApply(t, &g, 0, move{Action: "accept"})
			if g.Pending || p.HP != 1 || len(p.Hand) != 2 || len(p.LimitedSkills) != 0 {
				t.Fatal("放弃替身后应保留次数，并继续正常摸牌")
			}
			g.startTurn(0)
			if g.Prompt == nil || g.Prompt.Key != "tishen" {
				t.Fatal("下一个符合条件的准备阶段应再次询问")
			}
			testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
			if g.Pending || p.HP != tc.healedTo || len(p.Hand) != 4+tc.healedTo-1 || !slices.Contains(p.LimitedSkills, "tishen") ||
				!slices.ContainsFunc(g.CombatEvents, func(event combatEvent) bool { return event.Type == "skill" && event.Skill == tc.skill }) {
				t.Fatal("发动替身后应回复到对应版本的体力，摸等量牌并记录一次用量")
			}
			p.HP = 1
			g.startTurn(0)
			if p.HP != 1 || g.Pending {
				t.Fatal("用过替身后不能再次发动")
			}
		})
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

func TestShizhanAllowsNullification(t *testing.T) {
	g := testRoom("jie_huaxiong", "caoren")
	nullification := testCard("nullification", club, 12)
	g.Players[0].Hand = []card{nullification}

	testApply(t, &g, 0, move{Action: "skill", Skill: "shizhan", Target: 1})
	if !g.Pending || g.PendingKind != "nullify" || g.PendingTarget != 0 {
		t.Fatalf("势斩产生的决斗应允许无懈可击: %+v", g.currentSpec())
	}
	testApply(t, &g, 0, move{Action: "play", CardID: nullification.ID})
	if g.Pending {
		t.Fatalf("无懈可击后不应继续决斗: %+v", g.currentSpec())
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

func TestJieZhihengWithNoHandDoesNotDrawAnExtraCard(t *testing.T) {
	g := testRoom("jie_sunquan", "caoren")
	weapon := testCard("crossbow", club, 1)
	g.Players[0].Weapon = &weapon
	g.Deck = []card{testCard("peach", heart, 3), testCard("peach", heart, 4)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "zhiheng_jie", CardIDs: []int{weapon.ID}})
	if len(g.Players[0].Hand) != 1 || g.Players[0].Weapon != nil {
		t.Fatalf("无手牌时只弃装备应等量摸牌: %d", len(g.Players[0].Hand))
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
