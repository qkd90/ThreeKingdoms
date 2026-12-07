package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestJieGuanpingConvertsOnlyLastRedHandCard(t *testing.T) {
	g := testRoom("jie_guanping", "caoren")
	first, black := testCard("jink", heart, 5), testCard("duel", spade, 2)
	g.Players[0].Hand = []card{first, black, testCard("peach", diamond, 4)}
	if slices.ContainsFunc(g.skillActions(0), func(a skillAction) bool { return a.ID == "jieyong" }) {
		t.Fatal("仍有两张红牌时不应开放竭勇")
	}
	g.Players[0].Hand = g.Players[0].Hand[:2]
	if !slices.ContainsFunc(g.skillActions(0), func(a skillAction) bool { return a.ID == "jieyong" && slices.Equal(a.AllowedCards, []int{first.ID}) }) {
		t.Fatal("竭勇应仅开放最后一张红色手牌")
	}
}

func TestWanglangCollectsPindianCardsBeforeReveal(t *testing.T) {
	g := teamRoom("wanglang", "caoren", "liubei", "guanyu")
	first, second, third := testCard("slash", heart, 12), testCard("jink", diamond, 4), testCard("slash", club, 5)
	g.Players[0].Hand, g.Players[1].Hand, g.Players[3].Hand = []card{first}, []card{second}, []card{third}
	testApply(t, &g, 0, move{Action: "skill", Skill: "gushe", CardIDs: []int{first.ID}, Targets: []int{3, 1}})
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{second.ID}})
	if len(g.Discard) != 0 || g.PendingTarget != 3 || slices.ContainsFunc(g.CombatEvents, func(event combatEvent) bool { return event.Type == "reveal" }) {
		t.Fatal("最后一名角色选择前不能亮牌或支付材料")
	}
	testApply(t, &g, 3, move{Action: "skill", Skill: promptKind, CardIDs: []int{third.ID}})
	if !slices.Equal(g.Discard, []card{first, second, third}) {
		t.Fatalf("鼓舌的发起牌和两个目标的牌应各弃置一次: %v", g.Discard)
	}
}

func TestTianhouExchangesEqualCardsAndReplacesWeather(t *testing.T) {
	g := testRoom("zhouqun", "caoren")
	top, hand := testCard("slash", club, 3), testCard("jink", heart, 6)
	g.Deck, g.Players[0].Hand = []card{top}, []card{hand}
	g.setWeather(0, 1, "ningwu")
	g.askPrompt(promptSpec{Key: "tianhou-peek", Seat: 0, Automatic: true})
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: []int{top.ID, hand.ID}})
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: []int{hand.ID}, Target: 1})
	if !slices.Equal(g.Deck, []card{hand}) || !slices.Equal(g.Players[0].Hand, []card{top}) ||
		g.hasSkill(1, "ningwu") || !g.hasSkill(1, "lieshu") {
		t.Fatal("天候应依交换后的牌堆顶给技能，并移除上一种天气")
	}
	if !slices.ContainsFunc(g.CombatEvents, func(event combatEvent) bool {
		return event.Type == "skill" && event.Skill == "lieshu" && event.Source == 1 && event.VoiceRole == "zhouqun"
	}) {
		t.Fatal("烈暑应在获得技能的角色处播放周群的原声")
	}
}

func TestHeavenBookTransferExpiresAfterOneUse(t *testing.T) {
	g := testRoom("nanhualaoxian", "guanyu")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	book := heavenBook{ID: 1, Creator: 0, Holder: 0, Timing: "prepare", Effect: "draw"}
	g.addBook(book)
	for _, seat := range []int{0, 1} {
		found := slices.ContainsFunc(g.view(seat).You.Skills, func(info skillInfo) bool { return info.Name == "天书" })
		if found != (seat == 0) {
			t.Fatal("未使用的天书内容只对持有者可见")
		}
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "shoushu", Choice: "1", Target: 1})
	g.Deck = []card{testCard("jink", diamond, 9)}
	g.startPromptChain(g.bookOffers(1, "prepare"))
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind})
	if len(g.Books) != 0 || len(g.Players[1].Hand) != 1 {
		t.Fatal("授术交出的天书应生效一次并移除")
	}
}

func TestShengongOverflowMovesTreasureOutOfGame(t *testing.T) {
	g := testRoom("puyuan", "caoren")
	mount := testCard("chitu", heart, 5)
	g.Players[0].Hand = []card{mount}
	testApply(t, &g, 0, move{Action: "skill", Skill: "shengong", Choice: "mount", CardIDs: []int{mount.ID}})
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, Choice: "旁观"})
	if g.Prompt == nil || len(g.Prompt.Options) != 3 {
		t.Fatal("无人妨害时应有三件锻造候选")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "安军印", Target: 1})
	c := g.Players[1].Treasure
	if c == nil || c.ForgedBy != 1 || g.attackRange(1) != 2 {
		t.Fatal("锻造品应装到目标的宝物栏并生效")
	}
	g.takeSlot(1, *c)
	g.discardPublic(*c)
	if slices.Contains(g.Discard, *c) || len(g.ForgedCards) != 0 || g.Players[0].Counters["shengong-draw"] != 1 {
		t.Fatal("锻造品应销毁，并为锻造者记录一次回合结束摸牌")
	}
}

func TestAIEquipsRecoveredForgeTreasure(t *testing.T) {
	g := testRoom("caoren", "puyuan")
	c := card{ID: forgeCardIDBase + 1, Kind: "forge_case", Suit: diamond, Rank: 1, ForgedBy: 2}
	g.ForgeSerial, g.ForgedCards = 1, map[int]card{c.ID: c}
	g.Players[0].Hand = []card{c}
	if err := g.stepAI(0, aiHell); err != nil {
		t.Fatal(err)
	}
	if equipped := g.Players[0].Treasure; equipped == nil || equipped.ID != c.ID {
		t.Fatal("电脑获得锻造宝物后应把它装入空槽")
	}
}

func TestPeixiuDrawsAtMapCity(t *testing.T) {
	g := testRoom("peixiu", "caoren")
	g.Players[0].Atlas = &mapAtlas{Routes: []atlasRoute{{Map: 0, Position: 4}}}
	benefit := testCard("jink", heart, 5)
	g.Deck = []card{benefit}
	g.offerAtlas(0, diamond)
	g.advancePending()
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if g.Players[0].Atlas.Routes[0].Position != 1 || g.Players[0].Atlas.Routes[0].Visited != 1 ||
		!slices.Equal(g.Players[0].Hand, []card{benefit}) {
		t.Fatal("方块尽览向北移动，应绘制江陵并获得摸牌奖励")
	}
}

func TestMihengMayUseAFreeWineAndLosesHPOnTimeout(t *testing.T) {
	g := testRoom("miheng", "caoren")
	g.TablePhase = "play"
	p := &g.Players[0]
	wine := testCard("analeptic", club, 5)
	p.Hand, p.Drunk = []card{wine}, true
	p.mark("used:analeptic", g.TurnNumber+1)
	if g.canPlay(0, wine) || g.feibianPlaySeconds() != 15 {
		t.Fatal("初始出牌限时应为十五秒，普通酒仍受次数限制")
	}
	p.mark(fmt.Sprintf("kuangjuan-card:%d", wine.ID), g.TurnNumber+1)
	testApply(t, &g, 0, move{Action: "play", CardID: wine.ID})
	if p.DrunkBonus != 2 || g.feibianPlaySeconds() != 14 {
		t.Fatal("狂狷的酒可叠加，飞辩应缩短下一次出牌时间")
	}
	p.mark("feibian-timeout", g.TurnNumber+1)
	if err := g.aiEndTurn(0); err != nil {
		t.Fatal(err)
	}
	if p.HP != p.MaxHP-1 {
		t.Fatal("出牌超时者应在回合结束后失去一点体力")
	}
}
