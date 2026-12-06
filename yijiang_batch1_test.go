package main

import (
	"slices"
	"strconv"
	"testing"
)

func TestBizhuanBooksInRoomView(t *testing.T) {
	g := testRoom("caiyong", "zhangfei")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	weapon := testCard("qinggang_sword", spade, 6)
	horse := testCard("dayuan", spade, 13)
	first := testCard("peach", heart, 3)
	second := testCard("jink", diamond, 8)
	g.Players[0].Hand = []card{weapon, horse}
	g.Deck = []card{second, first}
	for _, used := range []card{weapon, horse} {
		testApply(t, &g, 0, move{Action: "play", CardID: used.ID})
		if g.Prompt == nil || g.Prompt.Key != "bizhuan" {
			t.Fatalf("蔡邕使用黑桃牌后应询问辟撰: %+v", g.Prompt)
		}
		testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	}
	want := []pileCardView{
		{ID: first.ID, Kind: first.Kind, Suit: heart, Rank: 3},
		{ID: second.ID, Kind: second.Kind, Suit: diamond, Rank: 8},
	}
	for viewer := range 2 {
		view := g.view(viewer)
		if got := view.Seats[0].ShuCards; !slices.Equal(got, want) {
			t.Errorf("%d 号位应能查看两张书的牌名、花色和点数: %+v", viewer+1, got)
		}
	}
	if owner := g.view(0); !slices.Equal(owner.You.ShuCards, want) || owner.HandLimit != g.Players[0].HP+2 {
		t.Fatalf("蔡邕应保有两张书，手牌上限加二: %+v，手牌上限 %d", owner.You.ShuCards, owner.HandLimit)
	}
	if opponent := g.view(1).Rival; opponent == nil || !slices.Equal(opponent.ShuCards, want) {
		t.Fatalf("对手视图应显示同一组书: %+v", opponent)
	}
}

func TestPojunExilesTargetCardsUntilTurnEnd(t *testing.T) {
	g := testRoom("xusheng", "caocao")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	slash := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash}
	hand := testCard("jink", heart, 5)
	gear := testCard("qinggang_sword", spade, 6)
	g.Players[1].Hand = []card{hand}
	g.Players[1].Weapon = &gear

	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	if !g.Pending || g.PendingKind != promptKind || g.Prompt == nil || g.Prompt.Key != "pojun" {
		t.Fatalf("使用杀指定目标后应询问破军: %+v", g.Prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if g.PendingKind != "area-pick" || g.PendingDeclared != "pojun" {
		t.Fatalf("发动后应从目标区域选牌: %s/%s", g.PendingKind, g.PendingDeclared)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "area-pick", Choice: strconv.Itoa(gear.ID)})
	if g.Players[1].Weapon != nil || len(g.Exiled) != 1 || g.Exiled[0].Card.ID != gear.ID {
		t.Fatalf("装备应被移出游戏: 武器 %+v 移出区 %+v", g.Players[1].Weapon, g.Exiled)
	}
	if g.PendingKind != "area-pick" {
		t.Fatalf("还能继续移出时应再次询问: %s", g.PendingKind)
	}
	testApply(t, &g, 0, move{Action: "accept"})
	if g.PendingKind == "area-pick" || g.Players[0].PojunLeft != 0 {
		t.Fatalf("结束移出后应继续结算杀: %s", g.PendingKind)
	}
	if len(g.Exiled) != 1 {
		t.Fatalf("移出区应保留已移出的牌: %+v", g.Exiled)
	}
	g.afterTurn(0)
	if len(g.Exiled) != 0 || !slices.ContainsFunc(g.Players[1].Hand, func(c card) bool { return c.ID == gear.ID }) {
		t.Fatalf("回合结束应把牌归还给原主: 移出区 %+v 手牌 %+v", g.Exiled, g.Players[1].Hand)
	}
}

func TestJiangchiDrawBlocksSlashAndDiscardAddsSlash(t *testing.T) {
	g := testRoom("caozhang", "caocao")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	g.Turn, g.TurnNumber = 0, 3
	slash := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash}
	g.Deck = []card{testCard("peach", heart, 3), testCard("jink", club, 8), testCard("slash", diamond, 9)}
	g.DrawCount = 2
	g.normalDraw(0)
	if !g.Pending || g.Prompt == nil || g.Prompt.Key != "jiangchi" {
		t.Fatalf("摸牌阶段结束时应询问将驰: %+v", g.Prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "摸牌"})
	if !g.Players[0].NoSlash || g.canStrike(0) {
		t.Fatal("选择摸牌后本回合不能使用或打出杀")
	}
	if len(g.Players[0].Hand) != 4 {
		t.Fatalf("应摸两张牌再摸一张牌: %+v", g.Players[0].Hand)
	}
	if err := g.apply(0, move{Action: "play", CardID: slash.ID, Target: 1}); err == nil {
		t.Fatal("将驰后不应能使用杀")
	}
	limit := g.handLimitFor(0)
	if limit != g.Players[0].HP+2 {
		t.Fatalf("两张杀都不应计入手牌上限: 上限 %d 体力 %d", limit, g.Players[0].HP)
	}

	h := testRoom("caozhang", "caocao")
	h.Players[0].ID, h.Players[1].ID = 1, 2
	h.Turn, h.TurnNumber = 0, 3
	discard := testCard("jink", heart, 4)
	h.Players[0].Hand = []card{discard}
	h.Deck = []card{testCard("peach", heart, 3), testCard("slash", club, 8)}
	h.DrawCount = 2
	h.normalDraw(0)
	testApply(t, &h, 0, move{Action: "skill", Skill: promptKind, Choice: "弃牌", CardIDs: []int{discard.ID}})
	if len(h.Players[0].Hand) != 2 || !h.Players[0].SlashNoDistance || h.Players[0].ExtraSlash != 1 {
		t.Fatalf("弃牌后应多一次杀且无距离限制: %+v", h.Players[0])
	}
}

func TestYaomingPromptsAfterDamage(t *testing.T) {
	g := testRoom("quancong", "caocao")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	g.Turn, g.TurnNumber = 0, 3
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	g.Players[1].Hand = []card{testCard("jink", heart, 5), testCard("peach", heart, 6)}
	g.damage(0, 1, 1, "strike")
	if !g.Pending || g.Prompt == nil || g.Prompt.Key != "yaoming" {
		t.Fatalf("造成伤害后应询问邀名: %+v", g.Prompt)
	}
	if err := g.apply(0, move{Action: "skill", Skill: promptKind, Choice: "摸牌", Targets: []int{1}}); err == nil {
		t.Fatal("对方手牌更多时不应能选摸牌")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "弃牌", Targets: []int{1}})
	if len(g.Players[1].Hand) != 1 {
		t.Fatalf("应弃置目标一张手牌: %+v", g.Players[1].Hand)
	}
	if g.Players[0].YaomingTurn != g.TurnNumber {
		t.Fatal("发动后本回合不应再次询问邀名")
	}
}

func TestZishouDrawsMoreAndPreventsDamage(t *testing.T) {
	g := testRoom("liubiao", "caocao")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	g.Turn, g.TurnNumber = 0, 3
	g.DrawCount = 2
	g.Deck = []card{
		testCard("peach", heart, 3), testCard("slash", club, 8), testCard("jink", diamond, 9),
		testCard("slash", spade, 4), testCard("peach", heart, 2),
	}
	if !g.zishouOffer(0) {
		t.Fatal("摸牌阶段应询问自守")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if g.DrawCount != 2+g.kingdomCount() {
		t.Fatalf("应多摸全场势力数的牌: %d", g.DrawCount)
	}
	before := g.Players[1].HP
	g.damage(0, 1, 1, "strike")
	if g.Players[1].HP != before {
		t.Fatalf("自守应防止本回合对其他角色造成的伤害: %d → %d", before, g.Players[1].HP)
	}
	if g.handLimitFor(0) != g.Players[0].HP+g.kingdomCount() {
		t.Fatalf("宗室应按势力数提高手牌上限: %d", g.handLimitFor(0))
	}
}

func TestJingceCountsSuitsAndDrawsAtPlayEnd(t *testing.T) {
	g := testRoom("guohuai", "caocao")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	g.Turn, g.TurnNumber = 0, 3
	slash := testCard("slash", spade, 7)
	trick := testCard("dismantlement", heart, 4)
	g.Players[0].Hand = []card{slash, trick}
	g.noteUsedCard(0, slash)
	g.noteUsedCard(0, trick)
	if g.handLimitFor(0) != g.Players[0].HP+2 {
		t.Fatalf("每种花色应使手牌上限 +1: %d", g.handLimitFor(0))
	}
	g.Deck = []card{testCard("peach", heart, 3), testCard("slash", club, 8)}
	if !g.jingceOffer(0) {
		t.Fatal("出牌阶段结束时应询问精策")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if len(g.Players[0].Hand) != 4 {
		t.Fatalf("应按使用过的牌类型数摸牌: %+v", g.Players[0].Hand)
	}
	if g.jingceOffer(0) {
		t.Fatal("每回合只询问一次精策")
	}
}

func TestZhonghuiQuanjiZiliAndPaiyi(t *testing.T) {
	g := testRoom("caocao", "zhonghui")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	g.Turn, g.TurnNumber = 0, 3
	g.Players[1].Hand = []card{testCard("jink", heart, 5)}
	g.Deck = []card{testCard("peach", heart, 3), testCard("slash", club, 8)}
	g.damage(0, 1, 1, "strike")
	if !g.Pending || g.Prompt == nil || g.Prompt.Key != "quanji" {
		t.Fatalf("受到伤害后应询问权计: %+v", g.Prompt)
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind})
	if g.Prompt == nil || g.Prompt.Key != "quanji-place" {
		t.Fatalf("发动后应选择一张手牌置为权: %+v", g.Prompt)
	}
	placed := g.Players[1].Hand[0]
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{placed.ID}})
	if len(g.Players[1].Fields) != 1 || g.Players[1].Fields[0].ID != placed.ID {
		t.Fatalf("所选手牌应置于武将牌上: %+v", g.Players[1].Fields)
	}
	if g.handLimitFor(1) != g.Players[1].HP+1 {
		t.Fatalf("每张权应使手牌上限 +1: %d", g.handLimitFor(1))
	}

	g.Players[1].Fields = append(g.Players[1].Fields, testCard("slash", spade, 2), testCard("jink", diamond, 3))
	maxHP := g.Players[1].MaxHP
	if !g.ziliOffer(1) {
		t.Fatal("权达到三张时应询问自立")
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, Choice: "摸两张牌"})
	if g.Players[1].MaxHP != maxHP-1 || !slices.Contains(g.Players[1].AcquiredSkills, "paiyi") {
		t.Fatalf("自立应减少体力上限并获得排异: %+v", g.Players[1])
	}
	if g.ziliOffer(1) {
		t.Fatal("觉醒后不应再次询问自立")
	}

	g.Turn = 1
	g.Players[1].HP = g.Players[1].MaxHP
	g.Players[0].Hand = nil
	g.Deck = []card{testCard("peach", heart, 11), testCard("slash", club, 12)}
	if !slices.ContainsFunc(g.skillActions(1), func(action skillAction) bool { return action.ID == "paiyi" }) {
		t.Fatal("出牌阶段应可发动排异")
	}
	before := len(g.Players[1].Fields)
	spent := g.Players[1].Fields[before-1]
	testApply(t, &g, 1, move{Action: "skill", Skill: "paiyi", Target: 0})
	if len(g.Players[1].Fields) != before-1 {
		t.Fatalf("排异应移去一张权: %+v", g.Players[1].Fields)
	}
	if !slices.Contains(g.Discard, spent) {
		t.Fatalf("排异移去的权应进入弃牌堆: %+v", g.Discard)
	}
	if len(g.Players[0].Hand) != 2 {
		t.Fatalf("目标应摸两张牌: %+v", g.Players[0].Hand)
	}
}

func TestAIPaiyiRecyclesLastAvailableCard(t *testing.T) {
	for difficulty := aiStandard; difficulty <= aiHell; difficulty++ {
		g := teamTestRoom()
		g.Turn = 3
		g.Players[0].Dead, g.Players[1].Dead = true, true
		p := &g.Players[3]
		power := testCard("slash", club, 8)
		p.ID, p.Role, p.HP, p.MaxHP = computerID, "zhonghui", 3, 3
		p.AcquiredSkills = []string{"paiyi"}
		p.Fields = []card{power}
		if err := g.stepAI(3, difficulty); err != nil {
			t.Fatalf("难度 %d 发动排异: %v", difficulty, err)
		}
		if g.Turn != 3 || len(p.Fields) != 0 || !slices.Equal(p.Hand, []card{power}) {
			t.Errorf("难度 %d 应发动排异，将权洗回并摸到手：行动席 %d，权 %v，手牌 %v", difficulty, g.Turn, p.Fields, p.Hand)
		}
	}
}
