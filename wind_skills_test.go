package main

import (
	"slices"
	"testing"
)

func TestYongsiDrawsAndDiscardsByKingdomCount(t *testing.T) {
	g := testRoom("yuanshu", "simayi")
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	g.Deck = []card{
		testCard("jink", diamond, 2), testCard("peach", heart, 3), testCard("slash", club, 4),
		testCard("jink", heart, 5), testCard("slash", diamond, 6),
	}
	g.finishPreparation(0)
	if len(g.Players[0].Hand) != 5 {
		t.Fatalf("庸肆应按全场势力数多摸牌，两势力时 1 张起手加 4 张: %d", len(g.Players[0].Hand))
	}
	g.Players[0].HP, g.Players[0].MaxHP = 4, 4
	testApply(t, &g, 0, move{Action: "end"})
	if g.Prompt == nil || g.Prompt.Key != "yongsi" || g.Prompt.MinCards != 2 || g.Prompt.MaxCards != 2 || !g.Prompt.Equipment {
		t.Fatalf("庸肆应先要求从手牌及装备弃置势力数张牌: %+v", g.Prompt)
	}
}

func TestYongsiDiscardsHandAndEquipmentTogether(t *testing.T) {
	for _, tc := range []struct {
		name string
		hand int
		gear int
		want int
	}{
		{name: "手牌与装备各一张", hand: 1, gear: 1, want: 2},
		{name: "没有手牌", gear: 2, want: 2},
		{name: "两区合计不足", gear: 1, want: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := testRoom("yuanshu", "simayi")
			p := &g.Players[0]
			p.HP, p.MaxHP = 3, 4
			armor := testCard("silver_lion", club, 1)
			p.Armor = &armor
			if tc.gear == 2 {
				weapon := testCard("blade", spade, 5)
				p.Weapon = &weapon
			}
			if tc.hand > 0 {
				p.Hand = []card{testCard("slash", spade, 7)}
			}
			delayed := testCard("indulgence", heart, 6)
			p.Delayed = []card{delayed}
			testApply(t, &g, 0, move{Action: "end"})
			if g.Prompt == nil || g.Prompt.Key != "yongsi" || g.Prompt.MinCards != tc.want || g.Prompt.MaxCards != tc.want {
				t.Fatalf("应按手牌和装备合计计数: %+v", g.Prompt)
			}
			if err := g.apply(0, move{Action: "accept"}); err == nil {
				t.Fatal("庸肆弃牌不可跳过")
			}
			if err := g.apply(0, move{Action: "skill", Skill: promptKind, CardIDs: []int{armor.ID, delayed.ID}}); err == nil {
				t.Fatal("庸肆不能弃置判定区的牌或多弃")
			}
			answer, ok := g.aiPromptAnswer(0)
			if !ok || answer.Action != "skill" || len(answer.CardIDs) != tc.want {
				t.Fatalf("电脑应能选出手牌和装备: %+v", answer)
			}
			testApply(t, &g, 0, answer)
			if len(p.Hand) != 0 || len(p.equipment()) != 0 || p.HP != 4 || g.Pending || g.Turn != 1 {
				t.Fatalf("应弃完选中的牌并结算白银狮子: 手牌 %d，装备 %d，体力 %d，当前席 %d", len(p.Hand), len(p.equipment()), p.HP, g.Turn)
			}
		})
	}
}

func TestYongsiRechecksHandLimitAfterDiscardingEquipment(t *testing.T) {
	g := testRoom("yuanshu", "simayi")
	p := &g.Players[0]
	p.HP, p.MaxHP = 3, 4
	armor := testCard("silver_lion", club, 1)
	weapon := testCard("blade", spade, 5)
	horse := testCard("dilu", club, 5)
	p.Armor, p.Weapon, p.HorsePlus = &armor, &weapon, &horse
	for range 6 {
		p.Hand = append(p.Hand, testCard("slash", spade, 7))
	}
	testApply(t, &g, 0, move{Action: "end"})
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: []int{armor.ID, weapon.ID}})
	if g.Prompt == nil || g.Prompt.Key != "hand-discard" || g.Prompt.MinCards != 2 || g.Prompt.Equipment || p.HP != 4 {
		t.Fatalf("先结算失去装备，再按回复后的手牌上限弃两张手牌: %+v", g.Prompt)
	}
	if err := g.apply(0, move{Action: "skill", Skill: promptKind, CardIDs: []int{p.Hand[0].ID, horse.ID}}); err == nil {
		t.Fatal("普通弃牌不能用装备替代超出的手牌")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: []int{p.Hand[0].ID, p.Hand[1].ID}})
	if len(p.Hand) != 4 || p.HorsePlus == nil || g.Pending || g.Turn != 1 {
		t.Fatalf("应保留四张手牌和未选装备后结束回合: %d，当前席 %d", len(p.Hand), g.Turn)
	}
}

func TestJianchuDiscardsTargetCard(t *testing.T) {
	g := testRoom("pangde", "simayi")
	attack := testCard("slash", spade, 7)
	armor := testCard("eight_diagram", spade, 2)
	g.Players[0].Hand = []card{attack}
	g.Players[1].Armor = &armor
	g.Players[1].Hand = nil
	before := g.Players[1].HP
	testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 1})
	if g.Players[1].Armor != nil {
		t.Fatal("鞬出应弃置目标的装备牌")
	}
	if g.Players[1].HP != before-1 {
		t.Fatalf("弃置装备牌后目标不能抵消此杀: %d", g.Players[1].HP)
	}
}

func TestJianchuGivesSlashToTarget(t *testing.T) {
	g := testRoom("pangde", "simayi")
	attack := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{attack}
	g.Players[1].Hand = []card{testCard("jink", heart, 3)}
	testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 1})
	if !slices.ContainsFunc(g.Players[1].Hand, func(c card) bool { return c.ID == attack.ID }) {
		t.Fatal("鞬出弃置非装备牌时目标应获得此杀")
	}
	if slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == attack.ID }) {
		t.Fatal("杀不应同时留在弃牌堆")
	}
}

func TestJiezhiDrawsWhenOtherSkipsDrawPhase(t *testing.T) {
	g := testRoom("xuhuang", "simayi")
	g.Players[1].SkipDraw = true
	g.Deck = []card{testCard("jink", diamond, 2), testCard("peach", heart, 3)}
	before := len(g.Players[0].Hand)
	g.finishPreparation(1)
	if len(g.Players[0].Hand) != before+1 {
		t.Fatalf("截辎应在其他角色跳过摸牌阶段后摸一张牌: %d", len(g.Players[0].Hand))
	}
}

func TestFenjiLosesHpToRefillOtherHand(t *testing.T) {
	g := testRoom("zhoutai", "simayi")
	g.Players[1].Hand = []card{testCard("slash", spade, 7)}
	g.Deck = []card{testCard("jink", diamond, 2), testCard("peach", heart, 3)}
	before := g.Players[0].HP
	g.afterHandLost(1)
	if g.Players[0].HP != before-1 {
		t.Fatalf("奋激应失去 1 点体力: %d", g.Players[0].HP)
	}
	if len(g.Players[1].Hand) != 3 {
		t.Fatalf("奋激应令对方在原有 1 张基础上再摸两张: %d", len(g.Players[1].Hand))
	}
}

func TestQimouTradesHpForRangeAndSlashCount(t *testing.T) {
	g := testRoom("weiyan", "simayi")
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	g.Players[0].HP = 4
	if !slices.ContainsFunc(g.skillActions(0), func(a skillAction) bool { return a.ID == "qimou" && a.Choice == "2" }) {
		t.Fatal("奇谋应按可失去的体力值给出选项")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "qimou", Choice: "2"})
	if g.Players[0].HP != 2 || g.Players[0].QimouBonus != 2 || g.Players[0].ExtraSlash != 2 {
		t.Fatalf("奇谋应失去 2 点体力并获得距离与杀次数加成: 体力 %d 距离 %d 次数 %d",
			g.Players[0].HP, g.Players[0].QimouBonus, g.Players[0].ExtraSlash)
	}
	if slices.Contains(g.Players[0].LimitedSkills, "qimou") == false {
		t.Fatal("奇谋是限定技，发动后应记录")
	}
}

func TestJieweiUsesEquipmentAsNullification(t *testing.T) {
	g := testRoom("caoren", "simayi")
	g.Turn = 1
	trick := testCard("snatch", spade, 3)
	armor := testCard("eight_diagram", spade, 2)
	g.Players[1].Hand = []card{trick}
	g.Players[0].Armor = &armor
	handEquip := testCard("silver_lion", club, 1)
	g.Players[0].Hand = []card{handEquip}
	testApply(t, &g, 1, move{Action: "play", CardID: trick.ID, Target: 0})
	if !g.canRespondWithEquipment(0, armor) {
		t.Fatal("解围应允许把装备区的牌当无懈可击使用")
	}
	if g.canPlay(0, handEquip) {
		t.Fatal("手里的装备牌不能通过解围当无懈可击使用")
	}
	testApply(t, &g, 0, move{Action: "play", CardID: armor.ID})
	if g.Players[0].Armor != nil || len(g.Players[0].Hand) != 1 {
		t.Fatal("解围应消耗装备牌并抵消锦囊")
	}
}

func TestAIJieweiSkipsRestrictedEquipment(t *testing.T) {
	for _, difficulty := range []int{aiStandard, aiExpert, aiHell} {
		g := testRoom("zuoci", "simayi")
		g.Players[0].IncarnationSkill = "jiewei"
		armor, handEquip := testCard("eight_diagram", spade, 2), testCard("silver_lion", club, 1)
		trick, counter := testCard("ex_nihilo", heart, 7), testCard("nullification", spade, 11)
		g.Players[0].Armor, g.Players[0].Hand = &armor, []card{trick, handEquip}
		g.Players[0].SidiColor = "black"
		g.Players[1].Hand = []card{counter}
		testApply(t, &g, 0, move{Action: "play", CardID: trick.ID})
		testApply(t, &g, 1, move{Action: "play", CardID: counter.ID})
		if !g.Pending || g.PendingTarget != 0 {
			t.Fatal("应进入左慈的反无懈窗口")
		}
		if err := g.stepAI(0, difficulty); err != nil {
			t.Fatalf("难度 %d 未跳过受限制的装备: %v", difficulty, err)
		}
		if g.Pending || g.Players[0].Armor == nil || !slices.Equal(g.Players[0].Hand, []card{handEquip}) {
			t.Fatalf("难度 %d 应保留装备并让无懈生效", difficulty)
		}
	}
}

func TestIronChainCardTogglesChainState(t *testing.T) {
	g := teamRoom("caocao", "sunquan", "simayi", "zhangliao")
	chain := testCard("iron_chain", spade, 11)
	g.Players[0].Hand = []card{chain}
	hand := g.view(0).Hand[0]
	if !hand.Playable || !hand.CanRecast || hand.MaxTargets != 2 || !slices.Equal(hand.EligibleTargets, []int{0, 1, 2, 3}) {
		t.Fatalf("铁索连环应可重铸或选择至多两名角色，包括自己: %+v", hand)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: chain.ID, Targets: []int{0, 2}})
	if !g.Players[0].Chained || !g.Players[2].Chained {
		t.Fatalf("铁索连环应令指定的两名角色进入连环状态: %v %v", g.Players[0].Chained, g.Players[2].Chained)
	}
	if g.Players[1].Chained || g.Players[3].Chained {
		t.Fatal("未指定的角色不应进入连环状态")
	}
	if !slices.Contains(g.Log, "曹操 对 曹操、司马懿 使用「铁索连环」黑桃J") {
		t.Fatalf("战报应记录实体牌及两名目标: %v", g.Log)
	}
	chain = testCard("iron_chain", club, 12)
	g.Players[0].Hand = []card{chain}
	testApply(t, &g, 0, move{Action: "play", CardID: chain.ID, Targets: []int{2}})
	if !g.Players[0].Chained || g.Players[2].Chained {
		t.Fatal("指定一名已连环角色时，应只解除该角色的连环状态")
	}
}

func TestIronChainRejectsInvalidTargets(t *testing.T) {
	g := teamRoom("caocao", "sunquan", "jiaxu", "zhangliao")
	chain := testCard("iron_chain", club, 10)
	g.Players[0].Hand = []card{chain}
	g.Players[3].Dead = true
	if got := g.view(0).Hand[0].EligibleTargets; !slices.Equal(got, []int{0, 1}) {
		t.Fatalf("帷幕和阵亡角色不应出现在可选目标中: %v", got)
	}
	for _, targets := range [][]int{{0, 1, 2}, {0, 0}, {0, 2}, {0, 3}} {
		if err := g.apply(0, move{Action: "play", CardID: chain.ID, Targets: targets}); err == nil {
			t.Fatalf("应拒绝不合法的目标: %v", targets)
		}
	}
	if !slices.Equal(g.Players[0].Hand, []card{chain}) || len(g.CombatEvents) != 0 {
		t.Fatal("目标不合法时不得消费手牌或记录出牌事件")
	}
}

func TestIronChainRecastDrawsWithoutUsingTrick(t *testing.T) {
	g := testRoom("huangyueying", "sunquan")
	chain := testCard("iron_chain", spade, 12)
	drawn := testCard("peach", heart, 3)
	g.Players[0].Hand = []card{chain}
	g.Players[0].QiaoshuoLost = true
	g.Players[1].Hand = []card{testCard("nullification", club, 13)}
	g.Players[1].Chained = true
	g.Deck = []card{drawn}
	if hand := g.view(0).Hand[0]; hand.Playable || !hand.CanRecast || len(hand.EligibleTargets) != 0 {
		t.Fatalf("受限不能使用锦囊时仍可重铸: %+v", hand)
	}
	bad := move{Action: "recast", CardID: chain.ID, Targets: []int{1}}
	if err := g.apply(0, bad); err == nil || !slices.Equal(g.Players[0].Hand, []card{chain}) {
		t.Fatal("指定目标时应拒绝重铸并保留手牌")
	}
	action := move{Action: "recast", CardID: chain.ID}
	testApply(t, &g, 0, action)
	if g.Pending || g.Players[0].Chained || !g.Players[1].Chained || g.Players[0].Counters["used:iron_chain"] != 0 ||
		!slices.Equal(g.Players[0].Hand, []card{drawn}) || !slices.Equal(g.Discard, []card{chain}) || g.PublicDiscards[chain.ID] != chain.Kind {
		t.Fatal("重铸应公开弃置原牌并摸一张牌，保留连环状态且不触发锦囊响应")
	}
	if events := g.CombatEvents; len(events) != 2 || events[0].Detail != "重铸" || events[0].Card != chain.Kind || events[0].Suit != spade ||
		events[0].Rank != 12 || events[1].Type != "draw" || events[1].Count != 1 || events[1].Card != "" {
		t.Fatalf("战斗事件应依次展示重铸牌面和摸牌张数: %+v", events)
	}
	if !slices.Contains(g.Log, "黄月英 重铸了「铁索连环」黑桃Q") {
		t.Fatalf("战报应记录重铸牌面: %v", g.Log)
	}
	if err := g.apply(0, action); err == nil {
		t.Fatal("已离开手牌的实体牌不能再次重铸")
	}
}
