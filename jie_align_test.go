package main

import (
	"slices"
	"testing"
)

/* ---------- 工具 ---------- */

func jieAlignExpectPrompt(t *testing.T, g *room, seat int, key string) *promptSpec {
	t.Helper()
	if !g.Pending || g.PendingKind != promptKind || g.Prompt == nil || g.Prompt.Key != key || g.PendingTarget != seat {
		t.Fatalf("应向 %d 席发起「%s」询问，实际 pending=%v kind=%q prompt=%+v", seat, key, g.Pending, g.PendingKind, g.Prompt)
	}
	return g.Prompt
}

// jieAlignAnswer 以「发动」回答当前询问；放弃用 move{Action: "accept"}。
func jieAlignAnswer(t *testing.T, g *room, seat int, action move) {
	t.Helper()
	action.Action, action.Skill = "skill", promptKind
	testApply(t, g, seat, action)
}

func jieAlignInDiscard(g *room, id int) bool {
	return slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == id })
}

func jieAlignSkillIDs(role *roleInfo) []string {
	ids := make([]string, 0, len(role.Skills))
	for _, skill := range role.Skills {
		ids = append(ids, skill.ID)
	}
	return ids
}

func jieAlignHand(g *room, kinds ...string) []card {
	hand := make([]card, 0, len(kinds))
	for i, kind := range kinds {
		hand = append(hand, testCard(kind, spade, i+1))
	}
	return hand
}

// jieAlignEvent 在本局战斗事件里找第一条满足条件的事件（座次是房间里的实际座次）。
func jieAlignEvent(g *room, match func(combatEvent) bool) (combatEvent, bool) {
	for _, event := range g.CombatEvents {
		if match(event) {
			return event, true
		}
	}
	return combatEvent{}, false
}

/* ---------- 名册 ---------- */

func TestJieAlignRoster(t *testing.T) {
	want := []struct {
		role, pack string
		skills     []string
	}{
		{"jie_zhaoyun", "jie", []string{"yajiao_jie", "longdan_jie"}},
		{"jie_caocao", "jie", []string{"jianxiong_jie2", "hujia_jie"}},
		{"jie_simayi", "jie", []string{"fankui_jie2", "guicai_jie"}},
		{"jie_zhangliao", "jie", []string{"tuxi_jie"}},
		{"jie_zhenji", "jie", []string{"qingguo", "luoshen_jie2"}},
		{"jie_zhangfei", "jie", []string{"tishen_jie", "paoxiao_jie2"}},
		{"jie_sunquan", "jie", []string{"zhiheng_jie", "jiuyuan_jie"}},
		{"jie_lvmeng", "jie", []string{"keji_jie", "qinxue_jie", "botu"}},
		{"jie_diaochan", "jie", []string{"lijian", "biyue_jie2"}},
		{"jie_huaxiong", "jie", []string{"yaowu_jie", "shizhan"}},
		{"sp_zhaoyun", "sp", []string{"longdan", "sp_chongzhen"}},
	}
	previous := -1
	for _, entry := range want {
		role := roleByID(entry.role)
		if role == nil || role.Pack != entry.pack {
			t.Fatalf("%s 应为 %s 包武将: %+v", entry.role, entry.pack, role)
		}
		if got := jieAlignSkillIDs(role); !slices.Equal(got, entry.skills) {
			t.Fatalf("%s 的技能应为 %v，实际 %v", entry.role, entry.skills, got)
		}
		for _, skill := range role.Skills {
			if skill.Name == "" || skill.Text == "" || skillCatalog[skill.ID] != skill {
				t.Fatalf("%s 的技能 %s 没有登记名称与描述: %+v", entry.role, skill.ID, skill)
			}
		}
		index := slices.IndexFunc(roles, func(r roleInfo) bool { return r.ID == entry.role })
		if index < 0 || index < previous {
			t.Fatalf("%s 应留在名册原有位置: %d", entry.role, index)
		}
		previous = index
	}
	// 旧技能 ID 仍登记在技能表里，但不再挂在这些武将上。
	for role, stale := range map[string][]string{
		"jie_zhaoyun":  {"longdan", "yajiao"},
		"jie_caocao":   {"jianxiong_jie", "hujia"},
		"jie_simayi":   {"fankui_jie"},
		"jie_zhenji":   {"luoshen_jie"},
		"jie_zhangfei": {"paoxiao_jie"},
		"jie_sunquan":  {"jiuyuan"},
		"jie_lvmeng":   {"keji", "qinxue"},
		"jie_diaochan": {"biyue_jie"},
		"sp_zhaoyun":   {"chongzhen"},
	} {
		g := testRoom(role, "caoren")
		for _, id := range stale {
			if g.hasSkill(0, id) {
				t.Fatalf("%s 不应再带有旧技能 %s", role, id)
			}
		}
	}
	if !lockedSkills["paoxiao_jie2"] || lockedSkills["tishen_jie"] || lockedSkills["keji_jie"] {
		t.Fatal("只有界咆哮是锁定技")
	}
	for _, id := range []string{"hujia_jie", "jiuyuan_jie", "qinxue_jie", "tishen_jie"} {
		if !incarnationExcluded[id] {
			t.Fatalf("%s 是主公技 / 觉醒技 / 限定技，不应被化身继承", id)
		}
	}
	for _, id := range []string{"yajiao_jie", "longdan_jie", "jianxiong_jie2", "fankui_jie2", "luoshen_jie2", "keji_jie", "biyue_jie2", "sp_chongzhen"} {
		if incarnationExcluded[id] {
			t.Fatalf("%s 是普通技能，不应排除在化身之外", id)
		}
	}
}

// 本批次新写的技能一律用官网文本；主公技另加停用说明。
func TestJieAlignSkillTextsFollowOfficialWording(t *testing.T) {
	official := map[string]string{
		"yajiao_jie":     "当你于回合外使用或打出手牌时，你可以展示牌堆顶一张牌，若这两张牌类型：•相同，你可以令一名角色获得展示牌；•不同，你可以弃置攻击范围内包含你的一名角色区域里的一张牌。",
		"longdan_jie":    "你可以将一张【杀】当【闪】、【闪】当【杀】、【酒】当【桃】、【桃】当【酒】使用或打出。",
		"jianxiong_jie2": "当你受到伤害后，你可以摸一张牌，并获得造成此伤害的牌。",
		"fankui_jie2":    "当你受到1点伤害后，你可以获得伤害来源的一张牌。",
		"luoshen_jie2":   "准备阶段，你可以判定，若结果为黑色，你获得此牌，然后你可以重复此流程。以此法获得的牌本回合不计入手牌上限。",
		"paoxiao_jie2":   "锁定技，你使用【杀】无次数限制。当你使用的【杀】被抵消后，你本回合下一次【杀】造成的伤害+1。",
		"keji_jie":       "若你未于本回合出牌阶段使用或打出过【杀】，你可以跳过弃牌阶段。",
		"qinxue_jie":     "觉醒技，准备阶段或结束阶段，若你的手牌数比体力值多2或更多，你减少1点体力上限，回复1点体力或摸两张牌，然后获得“攻心”。",
		"biyue_jie2":     "结束阶段，若你没有手牌，你可以摸两张牌，否则你可以摸一张牌。",
		"sp_chongzhen":   "当你发动“龙胆”时，你可以获得对方的一张手牌。",
		"hujia_jie":      "主公技，其他魏势力角色可以在你需要时代替你使用或打出【闪】（然后视为由你使用或打出）。每回合限一次，当其他魏势力角色于其回合外使用或打出【闪】时，其可以令你摸一张牌。",
		"jiuyuan_jie":    "主公技，其他吴势力角色于其回合内回复体力时，若其体力值大于等于你，则其可以改为令你回复1点体力，然后其摸一张牌。",
	}
	const lordNote = "（本作不设置主公，此主公技不启用。）"
	if len(official) != len(jieAlignNewSkills) {
		t.Fatalf("新技能数应为 %d", len(jieAlignNewSkills))
	}
	for id, text := range official {
		got := skillCatalog[id].Text
		want := text
		if id == "hujia_jie" || id == "jiuyuan_jie" {
			want += lordNote
		}
		if got != want || skillCatalog[id].Name == "" {
			t.Fatalf("%s 的描述应与官网一致:\n官网 %q\n本作 %q", id, want, got)
		}
	}
}

/* ---------- 界赵云 · 涯角 ---------- */

func TestJieYajiaoAsksAfterOutOfTurnHandCardAndCanBeDeclined(t *testing.T) {
	g := testRoom("caoren", "jie_zhaoyun")
	slash, jink := testCard("slash", spade, 7), testCard("jink", heart, 2)
	g.Players[0].Hand = []card{slash}
	g.Players[1].Hand = []card{jink}
	top := testCard("jink", diamond, 3)
	g.Deck = []card{top}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
	p := jieAlignExpectPrompt(t, &g, 1, "yajiao_jie")
	if p.CardKind != "jink" || !p.Skip || p.Pool != nil || len(g.Deck) != 1 {
		t.Fatalf("作答前不应翻出牌堆顶: %+v deck=%d", p, len(g.Deck))
	}
	if g.Players[1].HP != 4 {
		t.Fatalf("闪应已抵消杀: HP=%d", g.Players[1].HP)
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Pending || len(g.Deck) != 1 || len(g.Players[1].Hand) != 0 || len(g.Players[0].Hand) != 0 {
		t.Fatalf("放弃涯角后不应有任何牌移动: deck=%d hand=%d", len(g.Deck), len(g.Players[1].Hand))
	}
}

func TestJieYajiaoSameTypeLetsAnyCharacterGainRevealedCard(t *testing.T) {
	// 2v2 里 0、2 一队，1、3 一队：界赵云在 1 席，队友是 3 席。
	setup := func(top card) room {
		g := teamRoom("caoren", "jie_zhaoyun", "caocao", "lvbu")
		slash, jink := testCard("slash", spade, 7), testCard("jink", heart, 2)
		g.Players[0].Hand = []card{slash}
		g.Players[1].Hand = []card{jink}
		g.Deck = []card{top}
		testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
		testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
		jieAlignExpectPrompt(t, &g, 1, "yajiao_jie")
		jieAlignAnswer(t, &g, 1, move{})
		return g
	}
	top := testCard("jink", diamond, 3)
	g := setup(top)
	give := jieAlignExpectPrompt(t, &g, 1, "yajiao_jie-give")
	if give.Pool == nil || len(give.Pool) != 1 || give.Pool[0].ID != top.ID || !give.PoolOwned ||
		!slices.Equal(give.Eligible, []int{0, 1, 2, 3}) || give.MinTargets != 1 {
		t.Fatalf("类型相同应展示牌堆顶并令任一角色获得: %+v", give)
	}
	if len(g.Discard) != 2 || jieAlignInDiscard(&g, top.ID) {
		t.Fatalf("弃牌堆里应只有杀与闪，展示牌还在场上: %+v", g.Discard)
	}
	jieAlignAnswer(t, &g, 1, move{Targets: []int{3}})
	if !slices.Equal(g.Players[3].Hand, []card{top}) || len(g.Players[1].Hand) != 0 {
		t.Fatalf("队友应获得展示牌: %+v", g.Players[3].Hand)
	}
	if g.Pending || g.Players[1].HP != 4 {
		t.Fatalf("给出展示牌后响应链应已结束: pending=%v hp=%d", g.Pending, g.Players[1].HP)
	}
	// 自己也可以是获得牌的人；放弃时展示牌置入弃牌堆。
	top = testCard("peach", heart, 3)
	g = setup(top)
	jieAlignExpectPrompt(t, &g, 1, "yajiao_jie-give")
	jieAlignAnswer(t, &g, 1, move{Targets: []int{1}})
	if !slices.Equal(g.Players[1].Hand, []card{top}) {
		t.Fatalf("界赵云可以自己获得展示牌: %+v", g.Players[1].Hand)
	}
	top = testCard("jink", diamond, 3)
	g = setup(top)
	jieAlignExpectPrompt(t, &g, 1, "yajiao_jie-give")
	testApply(t, &g, 1, move{Action: "accept"})
	if !jieAlignInDiscard(&g, top.ID) || len(g.Players[1].Hand) != 0 || g.Pending {
		t.Fatalf("放弃后展示牌应置入弃牌堆: %+v hand=%d", g.Discard, len(g.Players[1].Hand))
	}
}

func TestJieYajiaoDifferentTypeDiscardsCardFromCharacterWhoseRangeIncludesYou(t *testing.T) {
	g := testRoom("caoren", "jie_zhaoyun")
	slash, jink := testCard("slash", spade, 7), testCard("jink", heart, 2)
	blade, top := testCard("blade", club, 5), testCard("duel", spade, 1)
	g.Players[0].Hand = []card{slash, testCard("peach", heart, 3)}
	g.Players[0].Weapon = &blade
	g.Players[1].Hand = []card{jink}
	g.Deck = []card{top}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
	jieAlignExpectPrompt(t, &g, 1, "yajiao_jie")
	jieAlignAnswer(t, &g, 1, move{})
	discard := jieAlignExpectPrompt(t, &g, 1, "yajiao_jie-discard")
	if !slices.Equal(discard.Eligible, []int{0}) || discard.Pool == nil || discard.Pool[0].ID != top.ID {
		t.Fatalf("类型不同时应只列出攻击范围内包含你的角色: %+v", discard)
	}
	jieAlignAnswer(t, &g, 1, move{Targets: []int{0}})
	take := jieAlignExpectPrompt(t, &g, 1, "yajiao_jie-take")
	if take.Aim != 0 || !slices.Equal(take.Options, []string{jieAlignHandOption, "装备区·青龙偃月刀"}) {
		t.Fatalf("应能从对方的手牌、装备区、判定区里选一张: %+v", take)
	}
	jieAlignAnswer(t, &g, 1, move{Choice: "装备区·青龙偃月刀"})
	if g.Players[0].Weapon != nil || !jieAlignInDiscard(&g, blade.ID) || !jieAlignInDiscard(&g, top.ID) {
		t.Fatalf("应弃置选中的装备，展示牌置入弃牌堆: weapon=%v discard=%+v", g.Players[0].Weapon, g.Discard)
	}
	if len(g.Players[0].Hand) != 1 || len(g.Players[1].Hand) != 0 || g.Players[1].HP != 4 || g.Pending {
		t.Fatalf("「弃置」不是「获得」: hand0=%d hand1=%d hp=%d", len(g.Players[0].Hand), len(g.Players[1].Hand), g.Players[1].HP)
	}
	// 放弃「弃置」：展示牌直接进弃牌堆，对方的牌不动。
	g = testRoom("caoren", "jie_zhaoyun")
	slash, jink, top = testCard("slash", spade, 7), testCard("jink", heart, 2), testCard("duel", spade, 1)
	g.Players[0].Hand = []card{slash, testCard("peach", heart, 3)}
	g.Players[1].Hand = []card{jink}
	g.Deck = []card{top}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
	jieAlignAnswer(t, &g, 1, move{})
	jieAlignExpectPrompt(t, &g, 1, "yajiao_jie-discard")
	testApply(t, &g, 1, move{Action: "accept"})
	if !jieAlignInDiscard(&g, top.ID) || len(g.Players[0].Hand) != 1 || g.Pending {
		t.Fatalf("放弃后展示牌应置入弃牌堆且不动对方的牌: %+v hand0=%d", g.Discard, len(g.Players[0].Hand))
	}
	// 官网文本是「一名角色」：自己也在自己的攻击范围内，可以弃掉自己判定区里的牌。
	g = testRoom("caoren", "jie_zhaoyun")
	slash, jink, top = testCard("slash", spade, 7), testCard("jink", heart, 2), testCard("duel", spade, 1)
	indulgence := testCard("indulgence", club, 6)
	g.Players[0].Hand = []card{slash, testCard("peach", heart, 3)}
	g.Players[1].Hand = []card{jink}
	g.Players[1].Delayed = []card{indulgence}
	g.Deck = []card{top}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
	jieAlignAnswer(t, &g, 1, move{})
	if discard := jieAlignExpectPrompt(t, &g, 1, "yajiao_jie-discard"); !slices.Equal(discard.Eligible, []int{0, 1}) {
		t.Fatalf("可弃置的对象应包含攻击范围内包含你的对手与界赵云自己: %+v", discard.Eligible)
	}
	jieAlignAnswer(t, &g, 1, move{Targets: []int{1}})
	if take := jieAlignExpectPrompt(t, &g, 1, "yajiao_jie-take"); take.Aim != 1 || !slices.Equal(take.Options, []string{"判定区·乐不思蜀"}) {
		t.Fatalf("应列出界赵云自己区域里的牌: %+v", take)
	}
	jieAlignAnswer(t, &g, 1, move{Choice: "判定区·乐不思蜀"})
	if len(g.Players[1].Delayed) != 0 || !jieAlignInDiscard(&g, indulgence.ID) || !jieAlignInDiscard(&g, top.ID) || g.Players[1].HP != 4 || g.Pending {
		t.Fatalf("涯角应弃置自己判定区里的乐不思蜀: delayed=%d discard=%+v hp=%d", len(g.Players[1].Delayed), g.Discard, g.Players[1].HP)
	}
}

func TestJieYajiaoNeedsNoTargetWhenNobodyQualifiesAndSkipsOwnTurn(t *testing.T) {
	// 类型不同，但唯一的其他角色攻击范围虽包含你却没有牌：展示牌直接置入弃牌堆。
	g := testRoom("caoren", "jie_zhaoyun")
	slash, jink := testCard("slash", spade, 7), testCard("jink", heart, 2)
	top := testCard("duel", spade, 1)
	g.Players[0].Hand = []card{slash}
	g.Players[1].Hand = []card{jink}
	g.Deck = []card{top}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
	jieAlignExpectPrompt(t, &g, 1, "yajiao_jie")
	jieAlignAnswer(t, &g, 1, move{})
	if g.Pending || !jieAlignInDiscard(&g, top.ID) || g.Players[1].HP != 4 {
		t.Fatalf("没有可弃置的目标时不应再询问: pending=%v hp=%d", g.Pending, g.Players[1].HP)
	}
	// 自己的回合里使用或打出手牌不触发。
	g = testRoom("jie_zhaoyun", "caoren")
	slash, peach := testCard("slash", spade, 7), testCard("peach", heart, 3)
	g.Players[0].Hand = []card{slash, peach}
	g.Players[0].HP = 3
	g.Deck = []card{testCard("jink", diamond, 2)}
	testApply(t, &g, 0, move{Action: "play", CardID: peach.ID})
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Pending || len(g.Deck) != 1 || g.Players[1].HP != 3 {
		t.Fatalf("回合内使用牌不应触发涯角: pending=%v hp=%d", g.Pending, g.Players[1].HP)
	}
}

func TestJieYajiaoAfterNullifyWaitsForTheTrickToResolve(t *testing.T) {
	g := testRoom("caoren", "jie_zhaoyun")
	exNihilo, nullify := testCard("ex_nihilo", spade, 7), testCard("nullification", club, 12)
	g.Players[0].Hand = []card{exNihilo}
	g.Players[1].Hand = []card{nullify}
	top := testCard("slash", spade, 6)
	g.Deck = []card{top}
	testApply(t, &g, 0, move{Action: "play", CardID: exNihilo.ID})
	testApply(t, &g, 1, move{Action: "play", CardID: nullify.ID})
	jieAlignExpectPrompt(t, &g, 1, "yajiao_jie")
	// 无懈已经生效：界赵云的询问排在它之后。
	if _, ok := jieAlignEvent(&g, func(e combatEvent) bool { return e.Response && e.Card == "nullification" }); !ok {
		t.Fatalf("无懈可击应已打出: %+v", g.view(0).CombatEvents)
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Pending || len(g.Players[0].Hand) != 0 || len(g.Deck) != 1 {
		t.Fatalf("被无懈的无中生有不应摸牌: hand0=%d deck=%d", len(g.Players[0].Hand), len(g.Deck))
	}
}

/* ---------- 界赵云 · 龙胆 ---------- */

func TestJieLongdanSlashAsJinkAndJinkAsSlash(t *testing.T) {
	g := testRoom("caoren", "jie_zhaoyun")
	slash, jink := testCard("slash", spade, 7), testCard("jink", heart, 2)
	g.Players[0].Hand = []card{slash}
	g.Players[1].Hand = []card{testCard("slash", club, 8)}
	g.Deck = []card{testCard("jink", diamond, 3)}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	if got := g.playableAs(1, g.Players[1].Hand[0]); got != "jink" {
		t.Fatalf("界龙胆应能把杀当闪: %q", got)
	}
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if g.Players[1].HP != 4 {
		t.Fatalf("杀当闪应抵消杀: HP=%d", g.Players[1].HP)
	}
	if event, ok := jieAlignEvent(&g, func(e combatEvent) bool { return e.Response && e.Card == "jink" && e.Source == 1 }); !ok || event.Skill != "longdan_jie" {
		t.Fatalf("战报应标注以「龙胆」打出: %+v", event)
	}
	jieAlignExpectPrompt(t, &g, 1, "yajiao_jie")
	testApply(t, &g, 1, move{Action: "accept"})

	// 决斗里把闪当杀打出：涯角的询问先于决斗轮到对方。
	g = testRoom("caoren", "jie_zhaoyun")
	duel, jink := testCard("duel", spade, 1), testCard("jink", heart, 2)
	g.Players[0].Hand = []card{duel}
	g.Players[1].Hand = []card{jink}
	g.Deck = []card{testCard("jink", diamond, 3)}
	testApply(t, &g, 0, move{Action: "play", CardID: duel.ID, Target: 1})
	if got := g.playableAs(1, jink); got != "slash" {
		t.Fatalf("界龙胆应能把闪当杀: %q", got)
	}
	testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
	jieAlignExpectPrompt(t, &g, 1, "yajiao_jie")
	if event, ok := jieAlignEvent(&g, func(e combatEvent) bool { return e.Response && e.Card == "slash" && e.Source == 1 }); !ok || event.Skill != "longdan_jie" || event.Against != "duel" {
		t.Fatalf("战报应标注以「龙胆」打出杀响应决斗: %+v", event)
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if !g.Pending || g.PendingKind != "duel" || g.PendingTarget != 0 || g.PendingSource != 1 {
		t.Fatalf("涯角结算后应轮到曹操响应决斗: kind=%q target=%d", g.PendingKind, g.PendingTarget)
	}
	testApply(t, &g, 0, move{Action: "accept"})
	if g.Players[0].HP != 3 || g.Pending {
		t.Fatalf("曹操打不出杀应受到 1 点伤害: HP=%d", g.Players[0].HP)
	}
}

func TestJieLongdanActiveUsesInPlayPhase(t *testing.T) {
	g := testRoom("jie_zhaoyun", "caoren")
	jink, peach, wine := testCard("jink", heart, 2), testCard("peach", heart, 3), testCard("analeptic", spade, 9)
	g.Players[0].Hand = []card{jink, peach, wine}
	g.Deck = []card{testCard("slash", club, 4)}
	choices := map[string]bool{}
	for _, action := range g.skillActions(0) {
		if action.ID == "longdan_jie" {
			choices[action.Choice] = true
		}
	}
	if !choices["slash"] || !choices["wine"] || choices["peach"] {
		t.Fatalf("体力已满时应有「闪当杀」「桃当酒」而没有「酒当桃」: %v", choices)
	}
	// 闪当杀：视为使用杀，占用出杀次数。
	testApply(t, &g, 0, move{Action: "skill", Skill: "longdan_jie", Choice: "slash", CardIDs: []int{jink.ID}, Target: 1})
	if !g.Pending || g.PendingKind != "strike" || g.PendingTarget != 1 {
		t.Fatalf("闪当杀应进入曹操的闪响应: kind=%q target=%d", g.PendingKind, g.PendingTarget)
	}
	if event, ok := jieAlignEvent(&g, func(e combatEvent) bool { return e.Card == "slash" && e.Source == 0 }); !ok || event.Skill != "longdan_jie" {
		t.Fatalf("战报应标注以「龙胆」使用杀: %+v", event)
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 3 || !g.Players[0].SlashPlayed || g.Players[0].SlashUsed != 1 {
		t.Fatalf("闪当杀应造成 1 点伤害并计入出杀次数: hp=%d used=%d", g.Players[1].HP, g.Players[0].SlashUsed)
	}
	if slices.ContainsFunc(g.skillActions(0), func(a skillAction) bool { return a.ID == "longdan_jie" && a.Choice == "slash" }) {
		t.Fatal("本回合已出过杀后不应再把闪当杀")
	}
	// 桃当酒：本回合下一张杀伤害 +1；已经喝过酒后按钮消失。
	testApply(t, &g, 0, move{Action: "skill", Skill: "longdan_jie", Choice: "wine", CardIDs: []int{peach.ID}})
	if !g.Players[0].Drunk || len(g.Players[0].Hand) != 1 {
		t.Fatalf("桃当酒后应处于酒状态: drunk=%v hand=%d", g.Players[0].Drunk, len(g.Players[0].Hand))
	}
	// 酒当桃：回复体力。
	g.Players[0].HP = 2
	testApply(t, &g, 0, move{Action: "skill", Skill: "longdan_jie", Choice: "peach", CardIDs: []int{wine.ID}})
	if g.Players[0].HP != 3 || len(g.Players[0].Hand) != 0 {
		t.Fatalf("酒当桃应回复 1 点体力: HP=%d hand=%d", g.Players[0].HP, len(g.Players[0].Hand))
	}
}

func TestJieLongdanWineAsPeachWhenDying(t *testing.T) {
	g := testRoom("caoren", "jie_zhaoyun")
	wine := testCard("analeptic", spade, 9)
	g.Players[1].HP = 1
	g.Players[1].Hand = []card{wine}
	g.damage(0, 1, 1, "skill")
	if g.PendingKind != "dying" || g.Players[1].Dead {
		t.Fatalf("界赵云应进入濒死: kind=%q dead=%v", g.PendingKind, g.Players[1].Dead)
	}
	g.Deck = []card{testCard("jink", diamond, 3)}
	testApply(t, &g, 1, move{Action: "play", CardID: wine.ID})
	if g.Players[1].HP != 1 || g.Players[1].Dead {
		t.Fatalf("酒当桃应救回界赵云: HP=%d dead=%v", g.Players[1].HP, g.Players[1].Dead)
	}
	jieAlignExpectPrompt(t, &g, 1, "yajiao_jie")
	testApply(t, &g, 1, move{Action: "accept"})
}

/* ---------- 界曹操 · 奸雄 ---------- */

func TestJieJianxiongIsOptional(t *testing.T) {
	g := testRoom("jie_caocao", "caoren")
	g.Turn = 1
	slash := testCard("slash", spade, 7)
	g.Players[1].Hand = []card{slash}
	g.Deck = []card{testCard("peach", heart, 3)}
	testApply(t, &g, 1, move{Action: "play", CardID: slash.ID})
	testApply(t, &g, 0, move{Action: "accept"})
	p := jieAlignExpectPrompt(t, &g, 0, "jianxiong_jie2")
	if !p.Skip || p.Pool == nil || len(p.Pool) != 1 || p.Pool[0].ID != slash.ID {
		t.Fatalf("奸雄的询问应带上造成伤害的牌: %+v", p)
	}
	testApply(t, &g, 0, move{Action: "accept"})
	if len(g.Players[0].Hand) != 0 || len(g.Deck) != 1 || !jieAlignInDiscard(&g, slash.ID) {
		t.Fatalf("放弃奸雄不应摸牌或获得牌: hand=%d deck=%d discard=%+v", len(g.Players[0].Hand), len(g.Deck), g.Discard)
	}
	// 受到多点伤害时只询问一次。
	g = testRoom("jie_caocao", "caoren")
	g.Turn = 1
	slash = testCard("slash", spade, 7)
	g.Players[1].Hand = []card{slash}
	g.Players[1].Drunk = true
	g.Deck = []card{testCard("peach", heart, 3)}
	testApply(t, &g, 1, move{Action: "play", CardID: slash.ID})
	testApply(t, &g, 0, move{Action: "accept"})
	if g.Players[0].HP != 2 {
		t.Fatalf("酒杀应造成 2 点伤害: %d", g.Players[0].HP)
	}
	jieAlignExpectPrompt(t, &g, 0, "jianxiong_jie2")
	jieAlignAnswer(t, &g, 0, move{})
	if len(g.Players[0].Hand) != 2 || g.Pending || len(g.PendingQueue) != 0 {
		t.Fatalf("奸雄应摸一张并获得造成伤害的牌，且不再询问: hand=%d queue=%d", len(g.Players[0].Hand), len(g.PendingQueue))
	}
}

/* ---------- 界司马懿 · 反馈 ---------- */

func TestJieFankuiTakesChosenCardAndCanBeDeclined(t *testing.T) {
	g := testRoom("caoren", "jie_simayi")
	crossbow, slash := testCard("crossbow", club, 1), testCard("slash", spade, 7)
	g.Players[0].Weapon = &crossbow
	g.Players[0].Hand = []card{slash, testCard("peach", heart, 3)}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID})
	testApply(t, &g, 1, move{Action: "accept"})
	p := jieAlignExpectPrompt(t, &g, 1, "fankui_jie2")
	if p.Aim != 0 || !p.Skip || !slices.Equal(p.Options, []string{jieAlignHandOption, "装备区·诸葛连弩"}) {
		t.Fatalf("反馈应列出伤害来源区域里的牌: %+v", p)
	}
	jieAlignAnswer(t, &g, 1, move{Choice: "装备区·诸葛连弩"})
	if g.Players[0].Weapon != nil || len(g.Players[1].Hand) != 1 || g.Players[1].Hand[0].ID != crossbow.ID {
		t.Fatalf("反馈应获得选中的装备: weapon=%v hand=%+v", g.Players[0].Weapon, g.Players[1].Hand)
	}
	if event, ok := jieAlignEvent(&g, func(e combatEvent) bool { return e.Type == "give" && e.Skill == "fankui_jie2" }); !ok || event.Card != "crossbow" {
		t.Fatalf("战报应写明反馈获得的明置牌: %+v", event)
	}
	if g.Pending || len(g.Players[1].Hand) != 1 {
		t.Fatalf("1 点伤害只询问一次反馈: pending=%v hand=%d", g.Pending, len(g.Players[1].Hand))
	}
	// 放弃：不获得牌。
	g = testRoom("caoren", "jie_simayi")
	slash, peach := testCard("slash", spade, 7), testCard("peach", heart, 3)
	g.Players[0].Hand = []card{slash, peach}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID})
	testApply(t, &g, 1, move{Action: "accept"})
	jieAlignExpectPrompt(t, &g, 1, "fankui_jie2")
	testApply(t, &g, 1, move{Action: "accept"})
	if len(g.Players[1].Hand) != 0 || len(g.Players[0].Hand) != 1 || g.Pending {
		t.Fatalf("放弃反馈不应获得牌: hand=%d", len(g.Players[1].Hand))
	}
	// 伤害来源已经没有牌时不询问。
	g = testRoom("caoren", "jie_simayi")
	slash = testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Pending || g.Players[1].HP != 2 {
		t.Fatalf("对方没有牌时不应询问反馈: pending=%v hp=%d", g.Pending, g.Players[1].HP)
	}
	// 手牌按随机一张结算，战报只写「一张牌」。
	g = testRoom("caoren", "jie_simayi")
	g.Players[0].Hand = []card{slash, peach}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID})
	testApply(t, &g, 1, move{Action: "accept"})
	jieAlignAnswer(t, &g, 1, move{Choice: jieAlignHandOption})
	if len(g.Players[0].Hand) != 0 || len(g.Players[1].Hand) != 1 ||
		g.Players[1].Hand[0].ID != slash.ID && g.Players[1].Hand[0].ID != peach.ID {
		t.Fatalf("反馈应从手牌里随机获得一张: %+v", g.Players[1].Hand)
	}
	if event, ok := jieAlignEvent(&g, func(e combatEvent) bool { return e.Type == "give" && e.Skill == "fankui_jie2" }); !ok || event.Card != "" {
		t.Fatalf("获得手牌时战报不应泄露牌面: %+v", event)
	}
}

func TestJieFankuiAsksOncePerDamagePoint(t *testing.T) {
	g := testRoom("caoren", "jie_simayi")
	g.Players[0].Hand = []card{testCard("slash", spade, 7), testCard("peach", heart, 3)}
	g.damage(0, 1, 2, "skill")
	jieAlignExpectPrompt(t, &g, 1, "fankui_jie2")
	jieAlignAnswer(t, &g, 1, move{Choice: jieAlignHandOption})
	if len(g.Players[0].Hand) != 1 {
		t.Fatalf("第一点伤害后应取得一张牌: %+v", g.Players[0].Hand)
	}
	// 第二次询问的选项按当时的区域重新给出。
	jieAlignExpectPrompt(t, &g, 1, "fankui_jie2")
	jieAlignAnswer(t, &g, 1, move{Choice: jieAlignHandOption})
	if len(g.Players[0].Hand) != 0 || len(g.Players[1].Hand) != 2 || g.Pending {
		t.Fatalf("两点伤害应分别取得两张牌: hand0=%d hand1=%d", len(g.Players[0].Hand), len(g.Players[1].Hand))
	}
}

/* ---------- 界甄姬 · 洛神 ---------- */

func TestJieLuoshenIsOptionalAndRepeatsUntilStopped(t *testing.T) {
	// 放弃发动：不判定。
	g := testRoom("jie_zhenji", "caoren")
	black := testCard("slash", spade, 7)
	g.Deck = []card{black}
	g.startTurn(0)
	jieAlignExpectPrompt(t, &g, 0, "luoshen_jie2")
	testApply(t, &g, 0, move{Action: "accept"})
	if len(g.Players[0].LuoshenCards) != 0 || g.Pending {
		t.Fatalf("放弃洛神不应获得判定牌: %v", g.Players[0].LuoshenCards)
	}
	// 黑色获得后可以重复；红色置入弃牌堆并结束，随后照常摸牌。
	g = testRoom("jie_zhenji", "caoren")
	black, red := testCard("slash", spade, 7), testCard("jink", heart, 3)
	g.Deck = append(jieAlignHand(&g, "peach", "peach"), red, black)
	g.startTurn(0)
	jieAlignAnswer(t, &g, 0, move{})
	if !slices.Equal(g.Players[0].LuoshenCards, []int{black.ID}) || len(g.Players[0].Hand) != 1 {
		t.Fatalf("黑色判定牌应由洛神获得: cards=%v hand=%+v", g.Players[0].LuoshenCards, g.Players[0].Hand)
	}
	jieAlignExpectPrompt(t, &g, 0, "luoshen_jie2-again")
	jieAlignAnswer(t, &g, 0, move{})
	if g.Pending || !jieAlignInDiscard(&g, red.ID) || !slices.Equal(g.Players[0].LuoshenCards, []int{black.ID}) {
		t.Fatalf("红色判定牌应置入弃牌堆并结束流程: discard=%+v cards=%v", g.Discard, g.Players[0].LuoshenCards)
	}
	if len(g.Players[0].Hand) != 3 || g.handLimitFor(0) != 4 {
		t.Fatalf("洛神获得的牌不计入手牌上限: hand=%d limit=%d", len(g.Players[0].Hand), g.handLimitFor(0))
	}
	// 也可以在获得一张后主动停下。
	g = testRoom("jie_zhenji", "caoren")
	first, second := testCard("slash", spade, 7), testCard("slash", club, 8)
	g.Deck = append(jieAlignHand(&g, "peach", "peach"), second, first)
	g.startTurn(0)
	jieAlignAnswer(t, &g, 0, move{})
	jieAlignExpectPrompt(t, &g, 0, "luoshen_jie2-again")
	testApply(t, &g, 0, move{Action: "accept"})
	if g.Pending || len(g.Players[0].Hand) != 3 || !slices.Equal(g.Players[0].LuoshenCards, []int{first.ID}) {
		t.Fatalf("停止重复后应只保留第一张洛神牌: hand=%d cards=%v", len(g.Players[0].Hand), g.Players[0].LuoshenCards)
	}
}

/* ---------- 界张飞 · 咆哮 ---------- */

func TestJiePaoxiaoHasNoSlashLimitAndOnlyCountsDodges(t *testing.T) {
	g := testRoom("jie_zhangfei", "caoren")
	g.Players[0].Hand = jieAlignHand(&g, "slash", "slash", "slash")
	for i := range 3 {
		if !g.canStrike(0) {
			t.Fatalf("界咆哮应无出杀次数限制，第 %d 张不能使用", i+1)
		}
		testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
		testApply(t, &g, 1, move{Action: "accept"})
		if g.Players[1].HP != 4-i-1 || g.Players[0].PaoxiaoBonus {
			t.Fatalf("第 %d 张杀应造成 1 点伤害且不记加成: hp=%d bonus=%v", i+1, g.Players[1].HP, g.Players[0].PaoxiaoBonus)
		}
	}
	// 被仁王盾挡下的杀是「无效」，不是「被抵消」。
	g = testRoom("jie_zhangfei", "caoren")
	shield := testCard("renwang_shield", club, 1)
	g.Players[1].Armor = &shield
	g.Players[0].Hand = jieAlignHand(&g, "slash")
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID, Target: 1})
	if g.Pending || g.Players[1].HP != 4 || g.Players[0].PaoxiaoBonus {
		t.Fatalf("被防具挡下的杀不应触发咆哮加成: pending=%v hp=%d bonus=%v", g.Pending, g.Players[1].HP, g.Players[0].PaoxiaoBonus)
	}
}

func TestJiePaoxiaoBonusAfterEightDiagramDodgeAndOnlyInOwnTurn(t *testing.T) {
	g := testRoom("jie_zhangfei", "caoren")
	armor := testCard("eight_diagram", club, 1)
	g.Players[1].Armor = &armor
	g.Players[0].Hand = jieAlignHand(&g, "slash", "slash")
	g.Deck = []card{testCard("jink", heart, 2)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	testApply(t, &g, 1, move{Action: "skill", Skill: "eight_diagram"})
	if !g.Players[0].PaoxiaoBonus || g.Players[1].HP != 4 || g.Pending {
		t.Fatalf("八卦阵判红视为出闪，应记下咆哮加成: bonus=%v hp=%d", g.Players[0].PaoxiaoBonus, g.Players[1].HP)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 2 || g.Players[0].PaoxiaoBonus {
		t.Fatalf("加成应使下一张杀造成 2 点伤害并随之清空: hp=%d bonus=%v", g.Players[1].HP, g.Players[0].PaoxiaoBonus)
	}
	// 别人的回合里被抵消的杀不记加成：曹仁借刀让界张飞出杀。
	g = teamRoom("caoren", "jie_zhangfei", "caocao", "lvbu")
	collateral, crossbow := testCard("collateral", club, 12), testCard("crossbow", diamond, 1)
	g.Players[0].Hand = []card{collateral}
	g.Players[1].Weapon = &crossbow
	g.Players[1].Hand = jieAlignHand(&g, "slash")
	g.Players[2].Hand = []card{testCard("jink", heart, 2)}
	testApply(t, &g, 0, move{Action: "play", CardID: collateral.ID, Target: 1, Targets: []int{1, 2}})
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	testApply(t, &g, 2, move{Action: "play", CardID: g.Players[2].Hand[0].ID})
	if g.Players[1].PaoxiaoBonus || g.Players[2].HP != 4 {
		t.Fatal("「你本回合」：别人的回合里被抵消的杀不应保留加成")
	}
}

/* ---------- 界吕蒙 · 克己 ---------- */

func TestJieKejiIsOptional(t *testing.T) {
	// 发动：跳过弃牌阶段。
	g := testRoom("jie_lvmeng", "caoren")
	g.Players[0].Hand = jieAlignHand(&g, "slash", "slash", "slash", "slash", "slash")
	testApply(t, &g, 0, move{Action: "end"})
	p := jieAlignExpectPrompt(t, &g, 0, "keji_jie")
	if !p.Skip || len(g.Players[0].Hand) != 5 || len(g.Discard) != 0 {
		t.Fatalf("作答前不应弃牌: %+v", p)
	}
	jieAlignAnswer(t, &g, 0, move{})
	if len(g.Players[0].Hand) != 5 || g.Turn != 1 || g.Pending {
		t.Fatalf("克己应跳过弃牌阶段直接结束回合: hand=%d turn=%d", len(g.Players[0].Hand), g.Turn)
	}
	if !g.Players[0].SkipDiscard {
		t.Fatal("克己发动后本回合应保持跳过弃牌阶段")
	}
	// 放弃：照常弃牌。
	g = testRoom("jie_lvmeng", "caoren")
	g.Players[0].Hand = jieAlignHand(&g, "slash", "slash", "slash", "slash", "slash")
	testApply(t, &g, 0, move{Action: "end", DiscardID: []int{g.Players[0].Hand[0].ID}})
	jieAlignExpectPrompt(t, &g, 0, "keji_jie")
	testApply(t, &g, 0, move{Action: "accept"})
	if len(g.Players[0].Hand) != 4 || g.Turn != 1 {
		t.Fatalf("放弃克己应照常弃牌: hand=%d turn=%d", len(g.Players[0].Hand), g.Turn)
	}
}

func TestJieKejiNeedsNoSlashAndExcessCards(t *testing.T) {
	// 出牌阶段用过杀：不询问。
	g := testRoom("jie_lvmeng", "caoren")
	g.Players[0].Hand = jieAlignHand(&g, "slash", "slash", "slash", "slash", "slash", "slash")
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	testApply(t, &g, 1, move{Action: "accept"})
	testApply(t, &g, 0, move{Action: "end", DiscardID: []int{g.Players[0].Hand[0].ID}})
	if len(g.Players[0].Hand) != 4 || g.Pending || g.Turn != 1 {
		t.Fatalf("出过杀后没有克己，应照常弃牌: hand=%d turn=%d", len(g.Players[0].Hand), g.Turn)
	}
	// 手牌未超过体力值：没有可跳过的弃牌阶段，不询问。
	g = testRoom("jie_lvmeng", "caoren")
	g.Players[0].Hand = jieAlignHand(&g, "slash", "slash")
	testApply(t, &g, 0, move{Action: "end"})
	if g.Pending || g.Turn != 1 {
		t.Fatalf("没有多余手牌时不应询问克己: pending=%v turn=%d", g.Pending, g.Turn)
	}
}

/* ---------- 界吕蒙 · 勤学 ---------- */

func TestJieQinxueAwakensAtPreparation(t *testing.T) {
	// 只损 1 点体力：上限减完正好回满，只能摸牌。
	g := testRoom("jie_lvmeng", "caoren")
	p := &g.Players[0]
	p.HP = 3
	p.Hand = jieAlignHand(&g, "slash", "slash", "slash", "slash", "slash")
	g.Deck = jieAlignHand(&g, "jink", "jink", "jink", "jink", "jink")
	g.startTurn(0)
	offer := jieAlignExpectPrompt(t, &g, 0, "qinxue_jie")
	if offer.Skip || !slices.Equal(offer.Options, []string{jieAlignQinxueDraw}) {
		t.Fatalf("勤学是觉醒技，且此时只能选择摸牌: %+v", offer)
	}
	jieAlignAnswer(t, &g, 0, move{Choice: jieAlignQinxueDraw})
	// 觉醒摸两张（5+2），随后照常摸牌两张进入出牌阶段。
	if p.MaxHP != 3 || p.HP != 3 || len(p.Hand) != 9 || !g.hasSkill(0, "gongxin") || !slices.Contains(p.AcquiredSkills, "gongxin") {
		t.Fatalf("勤学应减 1 点体力上限、摸两张并获得攻心: hp=%d/%d hand=%d skills=%v", p.HP, p.MaxHP, len(p.Hand), p.AcquiredSkills)
	}
	if g.Pending {
		t.Fatalf("觉醒后应继续正常的摸牌阶段并进入出牌阶段: pending=%v phase=%q", g.Pending, g.TablePhase)
	}
	// 觉醒后不再询问。
	g = testRoom("jie_lvmeng", "caoren")
	p = &g.Players[0]
	p.AcquiredSkills = []string{"gongxin"}
	p.HP = 2
	p.Hand = jieAlignHand(&g, "slash", "slash", "slash", "slash", "slash")
	g.Deck = jieAlignHand(&g, "jink", "jink")
	g.startTurn(0)
	if g.Pending || p.MaxHP != 4 {
		t.Fatalf("已有攻心时勤学不再触发: pending=%v maxhp=%d", g.Pending, p.MaxHP)
	}
}

func TestJieQinxueCanHealWhenWoundedEnough(t *testing.T) {
	g := testRoom("jie_lvmeng", "caoren")
	p := &g.Players[0]
	p.HP = 2
	p.Hand = jieAlignHand(&g, "slash", "slash", "slash", "slash")
	g.Deck = jieAlignHand(&g, "jink", "jink")
	g.startTurn(0)
	offer := jieAlignExpectPrompt(t, &g, 0, "qinxue_jie")
	if !slices.Equal(offer.Options, []string{jieAlignQinxueHeal, jieAlignQinxueDraw}) {
		t.Fatalf("减完上限后仍然受伤时应可选择回复体力: %+v", offer.Options)
	}
	jieAlignAnswer(t, &g, 0, move{Choice: jieAlignQinxueHeal})
	if p.MaxHP != 3 || p.HP != 3 || len(p.Hand) != 6 || !g.hasSkill(0, "gongxin") {
		t.Fatalf("勤学应减 1 点体力上限、回复 1 点体力并获得攻心: hp=%d/%d hand=%d", p.HP, p.MaxHP, len(p.Hand))
	}
	// 手牌数不够时不触发。
	g = testRoom("jie_lvmeng", "caoren")
	p = &g.Players[0]
	p.HP = 3
	p.Hand = jieAlignHand(&g, "slash", "slash", "slash", "slash")
	g.Deck = jieAlignHand(&g, "jink", "jink")
	g.startTurn(0)
	if g.Pending || p.MaxHP != 4 {
		t.Fatalf("手牌只比体力多 1 时不应觉醒: pending=%v", g.Pending)
	}
}

func TestJieQinxueAwakensAtEndPhase(t *testing.T) {
	// 克己保留了超过体力值的手牌，结束阶段时手牌比体力值多 2。
	g := testRoom("jie_lvmeng", "caoren")
	p := &g.Players[0]
	p.HP = 2
	p.Hand = jieAlignHand(&g, "slash", "slash", "slash", "slash")
	g.Deck = jieAlignHand(&g, "jink", "jink")
	testApply(t, &g, 0, move{Action: "end"})
	jieAlignAnswer(t, &g, 0, move{}) // 克己
	jieAlignExpectPrompt(t, &g, 0, "qinxue_jie")
	if g.TablePhase != "end" || len(p.Hand) != 4 {
		t.Fatalf("结束阶段的勤学应在弃牌阶段之后询问: phase=%q hand=%d", g.TablePhase, len(p.Hand))
	}
	jieAlignAnswer(t, &g, 0, move{Choice: jieAlignQinxueDraw})
	if p.MaxHP != 3 || p.HP != 2 || len(p.Hand) != 6 || !g.hasSkill(0, "gongxin") || g.Turn != 1 || g.Pending {
		t.Fatalf("结束阶段觉醒后应继续结束回合: hp=%d/%d hand=%d turn=%d", p.HP, p.MaxHP, len(p.Hand), g.Turn)
	}
}

/* ---------- 界貂蝉 · 闭月 ---------- */

func TestJieBiyueIsOptional(t *testing.T) {
	g := testRoom("jie_diaochan", "caoren")
	g.Players[0].Hand = nil
	g.Deck = jieAlignHand(&g, "jink", "jink")
	testApply(t, &g, 0, move{Action: "end"})
	p := jieAlignExpectPrompt(t, &g, 0, "biyue_jie2")
	if !p.Skip || p.Amount != 2 || len(g.Players[0].Hand) != 0 {
		t.Fatalf("没有手牌时应询问是否摸两张: %+v", p)
	}
	testApply(t, &g, 0, move{Action: "accept"})
	if len(g.Players[0].Hand) != 0 || g.Turn != 1 {
		t.Fatalf("放弃闭月不应摸牌: hand=%d turn=%d", len(g.Players[0].Hand), g.Turn)
	}
	// 没有手牌摸两张。
	g = testRoom("jie_diaochan", "caoren")
	g.Players[0].Hand = nil
	g.Deck = jieAlignHand(&g, "jink", "jink", "slash")
	testApply(t, &g, 0, move{Action: "end"})
	jieAlignExpectPrompt(t, &g, 0, "biyue_jie2")
	jieAlignAnswer(t, &g, 0, move{})
	if len(g.Players[0].Hand) != 2 || g.Turn != 1 {
		t.Fatalf("闭月应摸两张: %+v turn=%d", g.Players[0].Hand, g.Turn)
	}
	// 有手牌摸一张。
	g = testRoom("jie_diaochan", "caoren")
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	g.Deck = jieAlignHand(&g, "jink", "slash", "slash", "slash")
	testApply(t, &g, 0, move{Action: "end"})
	if p := jieAlignExpectPrompt(t, &g, 0, "biyue_jie2"); p.Amount != 1 {
		t.Fatalf("有手牌时闭月摸一张: %+v", p)
	}
	jieAlignAnswer(t, &g, 0, move{})
	if len(g.Players[0].Hand) != 2 || g.Turn != 1 {
		t.Fatalf("闭月应摸一张: %+v turn=%d", g.Players[0].Hand, g.Turn)
	}
}

/* ---------- SP 赵云 · 冲阵 ---------- */

func TestSpChongzhenIsOptionalAndOncePerLongdan(t *testing.T) {
	g := testRoom("sp_zhaoyun", "caocao")
	jink := testCard("jink", heart, 5)
	g.Players[0].Hand = []card{jink}
	g.Players[1].Hand = []card{testCard("slash", spade, 7), testCard("peach", heart, 2)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "longdan", Choice: "slash", CardIDs: []int{jink.ID}, Target: 1})
	p := jieAlignExpectPrompt(t, &g, 0, "sp_chongzhen")
	if p.Aim != 1 || !p.Skip || len(g.Players[0].Hand) != 0 || len(g.Players[1].Hand) != 2 {
		t.Fatalf("出牌阶段把闪当杀发动龙胆时应询问冲阵，作答前不取牌: %+v", p)
	}
	testApply(t, &g, 0, move{Action: "accept"})
	if !g.Pending || g.PendingKind != "strike" || len(g.Players[1].Hand) != 2 {
		t.Fatalf("放弃冲阵后应继续杀的结算，不取牌: kind=%q hand=%d", g.PendingKind, len(g.Players[1].Hand))
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 3 || g.Players[1].Dead {
		t.Fatalf("冲阵不改变杀的伤害: hp=%d", g.Players[1].HP)
	}
	// 发动：获得对方一张手牌。
	g = testRoom("caocao", "sp_zhaoyun")
	g.Turn = 0
	slash := testCard("slash", spade, 9)
	g.Players[0].Hand = []card{slash, testCard("peach", heart, 2)}
	g.Players[1].Hand = []card{testCard("slash", diamond, 5)}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID})
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if event, ok := jieAlignEvent(&g, func(e combatEvent) bool { return e.Response && e.Card == "jink" && e.Source == 1 }); !ok || event.Skill != "longdan" {
		t.Fatalf("用杀当闪仍是标准龙胆: %+v", event)
	}
	jieAlignExpectPrompt(t, &g, 1, "sp_chongzhen")
	if len(g.Players[1].Hand) != 0 || len(g.Players[0].Hand) != 1 {
		t.Fatalf("作答前不应取牌: hand1=%d hand0=%d", len(g.Players[1].Hand), len(g.Players[0].Hand))
	}
	jieAlignAnswer(t, &g, 1, move{})
	if len(g.Players[1].Hand) != 1 || len(g.Players[0].Hand) != 0 || g.Players[1].HP != 3 {
		t.Fatalf("冲阵应获得对方一张手牌，且杀已被抵消: hand1=%d hand0=%d hp=%d", len(g.Players[1].Hand), len(g.Players[0].Hand), g.Players[1].HP)
	}
	if event, ok := jieAlignEvent(&g, func(e combatEvent) bool { return e.Type == "give" && e.Skill == "sp_chongzhen" }); !ok || event.Source != 0 || event.Target != 1 {
		t.Fatalf("战报应记冲阵取牌: %+v", event)
	}
	if g.Pending {
		t.Fatalf("冲阵结算完应结束响应: pending=%v", g.Pending)
	}
	// 对方没有手牌时不询问。
	g = testRoom("caocao", "sp_zhaoyun")
	g.Turn = 0
	slash = testCard("slash", spade, 9)
	g.Players[0].Hand = []card{slash}
	g.Players[1].Hand = []card{testCard("slash", diamond, 5)}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID})
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if g.Pending || g.Players[1].HP != 3 {
		t.Fatalf("对方没有手牌时不应询问冲阵: pending=%v hp=%d", g.Pending, g.Players[1].HP)
	}
}

func TestSpChongzhenAIReturnsCardsOnlyFromEnemies(t *testing.T) {
	// 2v2 里 0、2 一队。
	g := teamRoom("sp_zhaoyun", "lvbu", "caocao", "caoren")
	ai := promptHandlers["sp_chongzhen"].AI
	if answer, ok := ai(&g, promptSpec{Key: "sp_chongzhen", Seat: 0, Aim: 2}); !ok || !answer.Declined {
		t.Fatalf("对方是队友时电脑不应发动冲阵: %+v", answer)
	}
	if answer, ok := ai(&g, promptSpec{Key: "sp_chongzhen", Seat: 0, Aim: 1}); !ok || answer.Declined {
		t.Fatalf("对方是敌人时电脑应发动冲阵: %+v", answer)
	}
}

/* ---------- 与核心响应链的先后 ---------- */

func TestJieYajiaoWaitsForTheWeaponWindowAfterADodge(t *testing.T) {
	// 贯石斧、青龙偃月刀在杀被抵消后立即结算：先结算使用者的武器，再问涯角。
	// 否则涯角可能先弃掉这件武器，武器窗口再结算时就会出错。
	g := testRoom("caoren", "jie_zhaoyun")
	axe := testCard("axe", diamond, 5)
	g.Players[0].Weapon = &axe
	slash, cost1, cost2 := testCard("slash", spade, 7), testCard("peach", heart, 3), testCard("jink", club, 4)
	g.Players[0].Hand = []card{slash, cost1, cost2}
	jink := testCard("jink", heart, 2)
	g.Players[1].Hand = []card{jink}
	top := testCard("duel", spade, 1)
	g.Deck = []card{top}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
	if !g.Pending || g.PendingKind != "axe" || g.PendingTarget != 0 {
		t.Fatalf("杀被抵消后应先进入使用者的贯石斧窗口: kind=%q target=%d", g.PendingKind, g.PendingTarget)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "axe", CardIDs: []int{cost1.ID, cost2.ID}})
	if g.Players[1].HP != 3 {
		t.Fatalf("贯石斧应令这张杀造成伤害: %d", g.Players[1].HP)
	}
	jieAlignExpectPrompt(t, &g, 1, "yajiao_jie")
	jieAlignAnswer(t, &g, 1, move{})
	if discard := jieAlignExpectPrompt(t, &g, 1, "yajiao_jie-discard"); !slices.Equal(discard.Eligible, []int{0}) {
		t.Fatalf("类型不同时应可弃置装备着贯石斧的曹操区域里的一张牌: %+v", discard.Eligible)
	}
	jieAlignAnswer(t, &g, 1, move{Targets: []int{0}})
	if take := jieAlignExpectPrompt(t, &g, 1, "yajiao_jie-take"); !slices.Equal(take.Options, []string{"装备区·贯石斧"}) {
		t.Fatalf("曹操此时只剩装备区的贯石斧: %+v", take.Options)
	}
	jieAlignAnswer(t, &g, 1, move{Choice: "装备区·贯石斧"})
	if g.Players[0].Weapon != nil || !jieAlignInDiscard(&g, axe.ID) || !jieAlignInDiscard(&g, top.ID) || g.Pending {
		t.Fatalf("涯角应弃置贯石斧，展示牌置入弃牌堆: weapon=%v discard=%+v", g.Players[0].Weapon, g.Discard)
	}

	g = testRoom("caoren", "jie_zhaoyun")
	blade := testCard("blade", spade, 5)
	g.Players[0].Weapon = &blade
	slash, again := testCard("slash", spade, 7), testCard("slash", club, 6)
	g.Players[0].Hand = []card{slash, again}
	jink = testCard("jink", heart, 2)
	g.Players[1].Hand = []card{jink}
	g.Deck = []card{testCard("duel", spade, 1)}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
	if !g.Pending || g.PendingKind != "blade" || g.PendingTarget != 0 {
		t.Fatalf("杀被抵消后应先进入使用者的青龙偃月刀窗口: kind=%q target=%d", g.PendingKind, g.PendingTarget)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: again.ID})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 3 || g.Players[0].Weapon == nil {
		t.Fatalf("青龙偃月刀的追击应正常结算: hp=%d", g.Players[1].HP)
	}
	jieAlignExpectPrompt(t, &g, 1, "yajiao_jie")
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Pending {
		t.Fatalf("武器窗口与追击结算完后才轮到涯角: pending=%v", g.Pending)
	}
}

func TestJieFankuiRefreshesOptionsForEachDamagePoint(t *testing.T) {
	g := testRoom("caoren", "jie_simayi")
	crossbow, slash, peach := testCard("crossbow", club, 1), testCard("slash", spade, 7), testCard("peach", heart, 3)
	g.Players[0].Weapon = &crossbow
	g.Players[0].Hand = []card{slash, peach}
	g.damage(0, 1, 2, "skill")
	if first := jieAlignExpectPrompt(t, &g, 1, "fankui_jie2"); first.Amount != 2 {
		t.Fatalf("两点伤害都还没结算: %+v", first)
	}
	jieAlignAnswer(t, &g, 1, move{Choice: "装备区·诸葛连弩"})
	second := jieAlignExpectPrompt(t, &g, 1, "fankui_jie2")
	if second.Amount != 1 || !slices.Equal(second.Options, []string{jieAlignHandOption}) {
		t.Fatalf("第二次询问应按对方此时区域里的牌列出选项: %+v", second)
	}
	jieAlignAnswer(t, &g, 1, move{Choice: jieAlignHandOption})
	if g.Players[0].Weapon != nil || len(g.Players[0].Hand) != 1 || len(g.Players[1].Hand) != 2 || g.Pending {
		t.Fatalf("两点伤害应分别取得诸葛连弩与一张手牌: hand0=%d hand1=%d", len(g.Players[0].Hand), len(g.Players[1].Hand))
	}
	// 对方在第一次反馈后已经没有牌：不再询问。
	g = testRoom("caoren", "jie_simayi")
	slash = testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash}
	g.damage(0, 1, 2, "skill")
	jieAlignExpectPrompt(t, &g, 1, "fankui_jie2")
	jieAlignAnswer(t, &g, 1, move{Choice: jieAlignHandOption})
	if g.Pending || len(g.Players[0].Hand) != 0 || len(g.Players[1].Hand) != 1 || len(g.PendingQueue) != 0 {
		t.Fatalf("对方没有牌时不应再询问: pending=%v hand1=%d queue=%d", g.Pending, len(g.Players[1].Hand), len(g.PendingQueue))
	}
}
