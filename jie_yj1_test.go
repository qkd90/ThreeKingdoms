package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestJieYj1Roster(t *testing.T) {
	for id, want := range map[string]struct {
		name            string
		kingdom, gender string
		hp              int
		skills          []string
	}{
		"jie_lingtong":     {"界凌统", "wu", "male", 4, []string{"xuanfeng_jie"}},
		"jie_chengong":     {"界陈宫", "qun", "male", 3, []string{"zhichi", "mingce_jie"}},
		"jie_caozhang":     {"界曹彰", "wei", "male", 4, []string{"jiangchi_jie"}},
		"jie_jianyong":     {"界简雍", "shu", "male", 3, []string{"zongshi_jianyong", "qiaoshuo_jie"}},
		"jie_yufan":        {"界虞翻", "wu", "male", 3, []string{"zongxuan_jie", "zhiyan_jie"}},
		"jie_gaoshun":      {"界高顺", "qun", "male", 4, []string{"xianzhen_jie", "jinjiu_jie"}},
		"jie_fazheng":      {"界法正", "shu", "male", 3, []string{"xuanhuo_jie", "enyuan_jie"}},
		"jie_chengpu":      {"界程普", "wu", "male", 4, []string{"lihuo_jie", "chunlao_jie"}},
		"jie_wangyi":       {"界王异", "wei", "female", 3, []string{"zhenlie_jie", "miji_jie"}},
		"jie_zhangchunhua": {"界张春华", "wei", "female", 3, []string{"jueqing", "shangshi", "jianmie_jie"}},
		"jie_liubiao":      {"界刘表", "qun", "male", 3, []string{"zishou_jie", "zongshi_jie"}},
		"jie_caifuren":     {"界蔡夫人", "qun", "female", 3, []string{"xianzhou_jie", "qieting_jie"}},
		"jie_caochong":     {"界曹冲", "wei", "male", 3, []string{"chengxiang_jie", "renxin_jie"}},
		"jie_caozhi":       {"界曹植", "wei", "male", 3, []string{"luoying", "jiushi_jie"}},
		"jie_wuguotai":     {"界吴国太", "wu", "female", 3, []string{"ganlu_jie", "buyi_jie"}},
		"jie_liaohua":      {"界廖化", "shu", "male", 4, []string{"dangxian_jie", "fuli_jie"}},
	} {
		role := roleByID(id)
		if role == nil || role.Name != want.name || role.Pack != packJie || role.Kingdom != want.kingdom || role.Gender != want.gender || role.HP != want.hp {
			t.Fatalf("%s 应按官网资料登记为界限突破武将: %+v", id, role)
		}
		if len(role.Skills) != len(want.skills) {
			t.Fatalf("%s 的技能顺序应为 %v: %+v", id, want.skills, role.Skills)
		}
		for i, skill := range want.skills {
			if role.Skills[i].ID != skill {
				t.Fatalf("%s 的技能顺序应为 %v: %+v", id, want.skills, role.Skills)
			}
		}
	}
	for _, id := range []string{"jinjiu_jie", "zongshi_jie", "dangxian_jie"} {
		if !lockedSkills[id] {
			t.Errorf("%s 是锁定技", id)
		}
	}
	for _, id := range []string{"xianzhou_jie", "fuli_jie"} {
		if !incarnationExcluded[id] {
			t.Errorf("%s 是限定技，不可被化身继承", id)
		}
	}
	// 主动技都有按钮、结算与电脑评分；每个询问都有结算。
	for _, id := range []string{"qiaoshuo_jie", "xianzhen_jie", "mingce_jie", "lihuo_jie", "zishou_jie", "jianmie_jie", "xianzhou_jie", "ganlu_jie", "jiushi_jie", "fuli_jie"} {
		if skill := packSkills[id]; skill == nil || skill.Actions == nil || skill.Use == nil || skill.Score == nil {
			t.Errorf("主动技 %s 缺少按钮、结算或评分", id)
		}
	}
	for _, key := range []string{"yj1-shangshi", "xuanfeng_jie-check", "xuanfeng_jie", "jiangchi_jie", "zongxuan_jie", "zhiyan_jie",
		"mingce_jie-choice", "mingce_jie-aim", "mingce_jie-after", "xuanhuo_jie", "xuanhuo_jie-choice", "xuanhuo_jie-slash",
		"xuanhuo_jie-aim", "xuanhuo_jie-take", "enyuan_jie", "enyuan_jie-reply", "enyuan_jie-draw", "lihuo_jie-after", "lihuo_jie-cost",
		"chunlao_jie", "zhenlie_jie", "zhenlie_jie-choice", "zhenlie_jie-take", "miji_jie", "miji_jie-give", "jianmie_jie-color",
		"zishou_jie-discard", "zongshi_jie", "xianzhou_jie-choice", "qieting_jie", "chengxiang_jie", "chengxiang_jie-pick", "renxin_jie",
		"jiushi_jie-flip", "ganlu_jie-cost", "buyi_jie", "dangxian_jie", "dangxian_jie-pick"} {
		if _, ok := promptHandlers[key]; !ok {
			t.Errorf("询问 %s 没有登记结算", key)
		}
	}
	if _, ok := pindianHandlers["qiaoshuo_jie"]; !ok {
		t.Error("巧说没有登记拼点结算")
	}
	if _, ok := pindianHandlers["xianzhen_jie"]; !ok {
		t.Error("陷阵没有登记拼点结算")
	}
}

func yj1TestExpectPrompt(t *testing.T, g *room, seat int, key string) *promptSpec {
	t.Helper()
	if !g.Pending || g.PendingKind != promptKind || g.Prompt == nil {
		t.Fatalf("应处于技能询问 %s，实际 pending=%v kind=%q", key, g.Pending, g.PendingKind)
	}
	if g.Prompt.Key != key || g.Prompt.Seat != seat {
		t.Fatalf("应询问 %d 席的 %s，实际为 %d 席的 %s", seat, key, g.Prompt.Seat, g.Prompt.Key)
	}
	return g.Prompt
}

// yj1TestPassStrike 让一名没有响应牌的角色放弃对杀或决斗的响应。
func yj1TestPassStrike(t *testing.T, g *room, seat int) {
	t.Helper()
	if g.Pending && g.PendingTarget == seat && (g.PendingKind == "strike" || g.PendingKind == "duel") {
		testApply(t, g, seat, move{Action: "accept"})
	}
}

func yj1TestCards(cards ...card) []int {
	ids := make([]int, 0, len(cards))
	for _, c := range cards {
		ids = append(ids, c.ID)
	}
	return ids
}

func yj1TestDeck(g *room, kinds ...string) []card {
	g.Deck = nil
	var cards []card
	for i, kind := range kinds {
		c := testCard(kind, []string{spade, heart, club, diamond}[i%4], i%13+1)
		cards = append(cards, c)
	}
	g.Deck = cards
	return cards
}

func TestJieYj1LingtongXuanfeng(t *testing.T) {
	// 失去装备区里的牌：弃置一名其他角色一张牌。
	g := testRoom("jie_lingtong", "caoren")
	old, fresh := testCard("crossbow", club, 1), testCard("spear", spade, 2)
	victim := testCard("jink", diamond, 3)
	g.Players[0].Weapon = &old
	g.Players[0].Hand = []card{fresh}
	g.Players[1].Hand = []card{victim}
	testApply(t, &g, 0, move{Action: "play", CardID: fresh.ID})
	yj1TestExpectPrompt(t, &g, 0, "xuanfeng_jie")
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Targets: []int{1}})
	if !g.Pending || g.PendingKind != "area-pick" || g.PendingAim != 1 {
		t.Fatalf("旋风应进入选择目标区域牌的窗口: %s %d", g.PendingKind, g.PendingAim)
	}
	if last := g.CombatEvents[len(g.CombatEvents)-1]; last.Type != "skill" || last.Skill != "xuanfeng_jie" || last.VoiceRole != "jie_lingtong" {
		t.Fatalf("进入选牌前应播报界凌统发动旋风: %+v", last)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "area-pick", Choice: "hand"})
	if g.Pending || len(g.Players[1].Hand) != 0 || !slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == victim.ID }) {
		t.Fatalf("旋风应弃置目标一张手牌: pending=%v hand=%v", g.Pending, g.Players[1].Hand)
	}

	// 一次性弃置两张牌也触发；只弃一张不触发。
	h := testRoom("jie_lingtong", "caoren")
	a, b, c := testCard("slash", spade, 4), testCard("jink", heart, 5), testCard("peach", club, 6)
	kept := testCard("slash", diamond, 7)
	h.Players[0].Hand = []card{a, b, c}
	h.Players[1].Hand = []card{kept}
	h.takeSkillCards(0, []card{c})
	h.advancePending()
	if h.Pending {
		t.Fatalf("只失去一张牌不应发动旋风: %+v", h.Prompt)
	}
	h.takeSkillCards(0, []card{a, b})
	h.advancePending()
	yj1TestExpectPrompt(t, &h, 0, "xuanfeng_jie")
	testApply(t, &h, 0, move{Action: "accept"})
	if h.Pending || len(h.Players[1].Hand) != 1 {
		t.Fatal("放弃旋风后目标不应失去牌")
	}

	// 两名有牌的敌人可以依次各弃一张。
	k := teamRoom("jie_lingtong", "caoren", "zhangliao", "diaochan")
	d, e := testCard("slash", spade, 8), testCard("jink", heart, 9)
	k.Players[0].Hand = []card{d, e}
	k.Players[2].Hand = []card{testCard("peach", heart, 10)}
	k.Players[3].Hand = []card{testCard("peach", diamond, 11)}
	k.takeSkillCards(0, []card{d, e})
	k.advancePending()
	if prompt := yj1TestExpectPrompt(t, &k, 0, "xuanfeng_jie"); prompt.MaxTargets != 2 {
		t.Fatalf("旋风应可指定两名角色: %+v", prompt)
	}
	testApply(t, &k, 0, move{Action: "skill", Skill: promptKind, Targets: []int{2, 3}})
	testApply(t, &k, 0, move{Action: "skill", Skill: "area-pick", Choice: "hand"})
	testApply(t, &k, 0, move{Action: "skill", Skill: "area-pick", Choice: "hand"})
	if k.Pending || len(k.Players[2].Hand) != 0 || len(k.Players[3].Hand) != 0 || len(k.Players[1].Hand) != 0 {
		t.Fatal("旋风应依次弃置两名敌人各一张牌")
	}
}

func TestJieLingtongDoesNotAnnounceStaleXuanfeng(t *testing.T) {
	g := testRoom("jie_lingtong", "jie_huangyueying")
	armor := testCard("eight_diagram", spade, 2)
	g.Players[1].Armor, g.Players[1].Hand = &armor, []card{testCard("jink", heart, 3)}
	g.askPrompt(promptSpec{Key: "xuanfeng_jie-check", Tag: "equip", Seat: 0, Source: 0, Automatic: true})
	yj1TestExpectPrompt(t, &g, 0, "xuanfeng_jie")
	g.Players[1].Hand = nil
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Targets: []int{1}})
	if g.Pending || g.Players[1].Armor == nil || slices.ContainsFunc(g.CombatEvents, func(e combatEvent) bool { return e.Skill == "xuanfeng_jie" }) {
		t.Fatal("只剩奇才保护的防具时，应继续对局且不播放旋风发动特效")
	}
}

func TestJieYj1ChengongZhichiAndMingce(t *testing.T) {
	// 智迟：回合外受到伤害后，本回合杀与普通锦囊对其无效。
	g := testRoom("jie_chengong", "caoren")
	g.Turn = 1
	slash := testCard("slash", spade, 7)
	g.Players[1].Hand = []card{slash}
	g.damage(1, 0, 1, "skill")
	if g.Players[0].ZhichiTurn != g.TurnNumber+1 || !g.zhichiBlocks(1, 0, "slash") || !g.zhichiBlocks(1, 0, "ex_nihilo") {
		t.Fatal("界陈宫回合外受伤后本回合应免疫杀与普通锦囊")
	}
	if g.zhichiBlocks(1, 0, "indulgence") {
		t.Fatal("智迟不影响延时锦囊")
	}
	testApply(t, &g, 1, move{Action: "play", CardID: slash.ID, Target: 0})
	if g.Pending || g.Players[0].HP != 2 {
		t.Fatalf("智迟生效时本回合的杀对界陈宫无效: pending=%v hp=%d", g.Pending, g.Players[0].HP)
	}

	// 明策：交给队友一张杀，其选择双方各摸一张牌。
	h := teamRoom("jie_chengong", "caoren", "zhangliao", "diaochan")
	yj1TestDeck(&h, "slash", "slash", "slash", "slash")
	given := testCard("slash", club, 5)
	other := testCard("jink", heart, 2)
	h.Players[0].Hand = []card{given, other}
	h.Players[1].Hand = []card{testCard("peach", heart, 3)}
	testApply(t, &h, 0, move{Action: "skill", Skill: "mingce_jie", CardIDs: []int{given.ID}, Target: 1})
	if prompt := yj1TestExpectPrompt(t, &h, 1, "mingce_jie-choice"); !slices.Equal(prompt.Options, []string{"视为使用杀", "你与其各摸一张牌"}) {
		t.Fatalf("收到明策牌的角色应有两项选择: %v", prompt.Options)
	}
	testApply(t, &h, 1, move{Action: "skill", Skill: promptKind, Choice: "你与其各摸一张牌"})
	if h.Pending || len(h.Players[0].Hand) != 2 || len(h.Players[1].Hand) != 3 || !slices.ContainsFunc(h.Players[1].Hand, func(c card) bool { return c.ID == given.ID }) {
		t.Fatalf("明策的另一项应令双方各摸一张牌: %d %d", len(h.Players[0].Hand), len(h.Players[1].Hand))
	}
	if !slices.Contains(h.Players[0].UsedSkills, "mingce_jie") {
		t.Fatal("明策出牌阶段限一次")
	}

	// 选择视为使用杀：陈宫指定目标，造成伤害后双方再各摸一张牌。
	k := teamRoom("jie_chengong", "caoren", "zhangliao", "diaochan")
	yj1TestDeck(&k, "slash", "slash", "slash", "slash")
	kSlash := testCard("slash", club, 6)
	k.Players[0].Hand = []card{kSlash, other}
	k.Players[1].Hand = nil
	testApply(t, &k, 0, move{Action: "skill", Skill: "mingce_jie", CardIDs: []int{kSlash.ID}, Target: 1})
	testApply(t, &k, 1, move{Action: "skill", Skill: promptKind, Choice: "视为使用杀"})
	if prompt := yj1TestExpectPrompt(t, &k, 0, "mingce_jie-aim"); !slices.Equal(prompt.Eligible, []int{0, 2, 3}) {
		t.Fatalf("明策的杀应由陈宫指定任意其他角色为目标: %v", prompt.Eligible)
	}
	testApply(t, &k, 0, move{Action: "skill", Skill: promptKind, Targets: []int{2}})
	yj1TestPassStrike(t, &k, 2)
	if k.Pending || k.Players[2].HP != 3 || len(k.Players[0].Hand) != 2 || len(k.Players[1].Hand) != 2 {
		t.Fatalf("明策的杀造成伤害后双方各摸一张牌: hp=%d hands=%d/%d pending=%v", k.Players[2].HP, len(k.Players[0].Hand), len(k.Players[1].Hand), k.Pending)
	}
}

func TestJieYj1CaozhangJiangchi(t *testing.T) {
	// 摸一张牌：本回合使用杀的次数 -1，杀不计入手牌上限。
	g := testRoom("jie_caozhang", "caoren")
	top := yj1TestDeck(&g, "slash", "slash", "peach")[2]
	slash := testCard("slash", club, 9)
	g.Players[0].Hand = []card{slash, testCard("jink", heart, 2)}
	g.DrawCount = 2
	g.enterPlayPhase(0)
	yj1TestExpectPrompt(t, &g, 0, "jiangchi_jie")
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "摸牌"})
	if g.Pending || g.TablePhase != "play" || len(g.Players[0].Hand) != 3 || !slices.ContainsFunc(g.Players[0].Hand, func(c card) bool { return c.ID == top.ID }) {
		t.Fatalf("将驰应摸一张牌并进入出牌阶段: %s %v", g.TablePhase, g.Players[0].Hand)
	}
	if g.canStrike(0) || g.handLimitFor(0) != g.Players[0].HP+1 {
		t.Fatalf("将驰后本回合不能再使用杀，且杀不计入手牌上限: canStrike=%v limit=%d", g.canStrike(0), g.handLimitFor(0))
	}

	// 重铸：弃一张牌再摸一张，本回合杀次数 +1 且无距离限制。
	h := testRoom("jie_caozhang", "caoren")
	hTop := yj1TestDeck(&h, "slash", "slash", "peach")[2]
	jink := testCard("jink", heart, 2)
	h.Players[0].Hand = []card{jink, slash}
	h.DrawCount = 2
	h.enterPlayPhase(0)
	yj1TestExpectPrompt(t, &h, 0, "jiangchi_jie")
	testApply(t, &h, 0, move{Action: "skill", Skill: promptKind, Choice: "重铸", CardIDs: []int{jink.ID}})
	if h.Pending || len(h.Players[0].Hand) != 2 || !slices.ContainsFunc(h.Players[0].Hand, func(c card) bool { return c.ID == hTop.ID }) ||
		!slices.ContainsFunc(h.Discard, func(c card) bool { return c.ID == jink.ID }) {
		t.Fatalf("重铸应弃置所选牌并摸一张牌: %v", h.Players[0].Hand)
	}
	if !h.Players[0].SlashNoDistance || h.Players[0].ExtraSlash != 1 || !h.canStrike(0) {
		t.Fatalf("重铸后本回合杀次数 +1 且无距离限制: %+v", h.Players[0])
	}
}

func TestJieYj1JianyongQiaoshuoAndZongshi(t *testing.T) {
	// 拼点赢：纵适获得点数较小的拼点牌，下一张牌可增减目标。
	g := testRoom("jie_jianyong", "caoren")
	yj1TestDeck(&g, "slash", "slash", "slash")
	high, low := testCard("slash", spade, 13), testCard("jink", heart, 5)
	trick := testCard("ex_nihilo", heart, 3)
	g.Players[0].Hand = []card{high, trick}
	g.Players[1].Hand = []card{low}
	testApply(t, &g, 0, move{Action: "skill", Skill: "qiaoshuo_jie", CardIDs: []int{high.ID}, Target: 1})
	yj1TestExpectPrompt(t, &g, 1, "pindian")
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{low.ID}})
	yj1TestExpectPrompt(t, &g, 0, "zongshi-jianyong")
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if !g.Players[0].QiaoshuoReady || g.Players[0].QiaoshuoLost || !slices.ContainsFunc(g.Players[0].Hand, func(c card) bool { return c.ID == low.ID }) {
		t.Fatalf("拼点获胜后应获得较小的拼点牌并等待增减目标: %+v", g.Players[0])
	}
	testApply(t, &g, 0, move{Action: "play", CardID: trick.ID})
	if prompt := yj1TestExpectPrompt(t, &g, 0, "qiaoshuo-targets"); !slices.Contains(prompt.Options, "增加目标") {
		t.Fatalf("巧说获胜后下一张牌应可增加目标: %+v", prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "增加目标", Targets: []int{1}})
	if g.Pending || g.Players[0].QiaoshuoReady || len(g.Players[1].Hand) != 2 {
		t.Fatalf("增加目标后对方也应摸两张牌: %d ready=%v", len(g.Players[1].Hand), g.Players[0].QiaoshuoReady)
	}

	// 拼点没赢：纵适拿回自己的拼点牌，本回合不能使用锦囊牌。
	h := testRoom("jie_jianyong", "caoren")
	mine, theirs := testCard("slash", spade, 2), testCard("peach", spade, 13)
	hTrick := testCard("ex_nihilo", heart, 3)
	hSlash := testCard("slash", diamond, 8)
	h.Players[0].Hand = []card{mine, hTrick, hSlash}
	h.Players[1].Hand = []card{theirs}
	testApply(t, &h, 0, move{Action: "skill", Skill: "qiaoshuo_jie", CardIDs: []int{mine.ID}, Target: 1})
	testApply(t, &h, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{theirs.ID}})
	yj1TestExpectPrompt(t, &h, 0, "zongshi-jianyong")
	testApply(t, &h, 0, move{Action: "skill", Skill: promptKind})
	if !h.Players[0].QiaoshuoLost || h.Players[0].QiaoshuoReady || h.canPlay(0, hTrick) || !h.canPlay(0, hSlash) {
		t.Fatalf("拼点没赢后本回合不能使用锦囊牌: %+v", h.Players[0])
	}
	if !slices.ContainsFunc(h.Players[0].Hand, func(c card) bool { return c.ID == mine.ID }) {
		t.Fatal("纵适应拿回自己的拼点牌")
	}

	// 拼点赢后下一张是装备牌：效果作废。
	k := testRoom("jie_jianyong", "caoren")
	k.Players[0].Hand = []card{high, testCard("crossbow", club, 1)}
	k.Players[1].Hand = []card{testCard("peach", spade, 3)}
	testApply(t, &k, 0, move{Action: "skill", Skill: "qiaoshuo_jie", CardIDs: []int{high.ID}, Target: 1})
	testApply(t, &k, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{k.Players[1].Hand[0].ID}})
	testApply(t, &k, 0, move{Action: "accept"})
	if !k.Players[0].QiaoshuoReady {
		t.Fatal("拼点获胜后应可增减下一张牌的目标")
	}
	testApply(t, &k, 0, move{Action: "play", CardID: k.Players[0].Hand[0].ID})
	if k.Players[0].QiaoshuoReady || k.Players[0].Weapon == nil || k.Pending {
		t.Fatalf("装备牌没有目标，巧说的效果应作废: %+v", k.Players[0])
	}
}

func TestJieYj1YufanZongxuanAndZhiyan(t *testing.T) {
	// 自己弃置的牌可以置于牌堆顶，先选的牌在最上面。
	g := testRoom("jie_yufan", "caoren")
	a, b := testCard("slash", club, 3), testCard("peach", heart, 2)
	g.Players[0].Hand = []card{a, b}
	g.takeSkillCards(0, []card{a, b})
	g.advancePending()
	if prompt := yj1TestExpectPrompt(t, &g, 0, "zongxuan_jie"); prompt.MinCards != 1 || prompt.MaxCards != 2 {
		t.Fatalf("纵玄应可选择任意张弃牌: %+v", prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: []int{a.ID}})
	if g.Pending || len(g.Deck) != 1 || g.Deck[0].ID != a.ID || !slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == b.ID }) {
		t.Fatalf("纵玄应把所选牌置于牌堆顶: %v %v", g.Deck, g.Discard)
	}

	// 上家每回合首次弃置后可以发动，同回合第二次不再询问。
	h := testRoom("jie_yufan", "caoren")
	h.Turn = 1
	x, y := testCard("slash", spade, 4), testCard("jink", diamond, 5)
	h.Players[1].Hand = []card{x, y}
	h.takeSkillCards(1, []card{x})
	h.advancePending()
	if prompt := yj1TestExpectPrompt(t, &h, 0, "zongxuan_jie"); prompt.Aim != 1 {
		t.Fatalf("上家弃置后应询问界虞翻: %+v", prompt)
	}
	testApply(t, &h, 0, move{Action: "accept"})
	h.takeSkillCards(1, []card{y})
	h.advancePending()
	if h.Pending || len(h.Deck) != 0 {
		t.Fatal("每回合只询问一次上家的弃置")
	}

	// 直言：装备牌则使用并回复体力；非装备牌且体力值不同则失去体力。
	k := testRoom("jie_yufan", "caoren")
	crossbow := yj1TestDeck(&k, "crossbow")[0]
	k.Players[1].HP = 3
	k.startPromptChain(k.packPhaseOffers("end", 0))
	if prompt := yj1TestExpectPrompt(t, &k, 0, "zhiyan_jie"); !slices.Contains(prompt.Eligible, 0) || !slices.Contains(prompt.Eligible, 1) {
		t.Fatalf("直言应可指定任意角色: %v", prompt.Eligible)
	}
	testApply(t, &k, 0, move{Action: "skill", Skill: promptKind, Targets: []int{1}})
	if k.Pending || k.Players[1].Weapon == nil || k.Players[1].Weapon.ID != crossbow.ID || k.Players[1].HP != 4 {
		t.Fatalf("直言摸到装备牌应使用并回复 1 点体力: %+v", k.Players[1])
	}
	m := testRoom("jie_yufan", "caoren")
	yj1TestDeck(&m, "slash")
	m.startPromptChain(m.packPhaseOffers("end", 0))
	testApply(t, &m, 0, move{Action: "skill", Skill: promptKind, Targets: []int{1}})
	if m.Pending || len(m.Players[1].Hand) != 1 || m.Players[1].HP != 3 || m.Players[0].HP != 3 {
		t.Fatalf("非装备牌且体力值不等于界虞翻时应失去 1 点体力: %d %d", m.Players[1].HP, m.Players[0].HP)
	}
}

func TestJieYj1GaoshunJinjiuAndXianzhen(t *testing.T) {
	// 禁酒：自己的酒视为杀；其他角色在高顺的回合不能使用酒。
	g := testRoom("jie_gaoshun", "caoren")
	wine := testCard("analeptic", spade, 9)
	g.Players[0].Hand = []card{wine}
	g.Players[1].Hand = []card{testCard("jink", diamond, 2)}
	if got := g.playableAs(0, wine); got != "slash" {
		t.Fatalf("界高顺的酒应视为杀: %q", got)
	}
	if got := g.effectiveCard(0, wine); got.Kind != "slash" || got.OriginalKind != "analeptic" || got.rank() != 9 {
		t.Fatalf("禁酒的转化应保留实体牌: %+v", got)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: wine.ID})
	if g.PendingKind != "strike" || g.PendingTarget != 1 {
		t.Fatalf("禁酒转化的杀应正常使用: %s", g.PendingKind)
	}
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	other := testCard("analeptic", heart, 6)
	g.Players[1].Hand = []card{other}
	if g.playableAs(1, other) != "" || g.canPlay(1, other) {
		t.Fatal("高顺的回合其他角色不能使用酒")
	}
	g.Turn = 1
	if g.playableAs(1, other) != "analeptic" {
		t.Fatal("其他角色的回合不受禁酒影响")
	}

	// 陷阵拼点没赢：本回合不能对其使用杀，杀不计入手牌上限。
	h := testRoom("jie_gaoshun", "caoren")
	low, high := testCard("jink", heart, 2), testCard("peach", spade, 13)
	slash := testCard("slash", club, 4)
	h.Players[0].Hand = []card{low, slash}
	h.Players[1].Hand = []card{high}
	testApply(t, &h, 0, move{Action: "skill", Skill: "xianzhen_jie", CardIDs: []int{low.ID}, Target: 1})
	yj1TestExpectPrompt(t, &h, 1, "pindian")
	testApply(t, &h, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{high.ID}})
	if h.Pending || h.canPlay(0, slash) || h.handLimitFor(0) != h.Players[0].HP+1 {
		t.Fatalf("陷阵没赢后不能对其使用杀且杀不计入手牌上限: canPlay=%v limit=%d", h.canPlay(0, slash), h.handLimitFor(0))
	}
	if _, err := h.cardTarget(0, slash, 1); err == nil {
		t.Fatal("陷阵没赢的角色不能成为杀的目标")
	}

	// 拼点赢：对其用牌无距离和次数限制，可多指定一个目标。
	k := testRoom("jie_gaoshun", "caoren")
	k.Players[0].Hand = []card{high, slash}
	k.Players[1].Hand = []card{testCard("peach", spade, 3)}
	testApply(t, &k, 0, move{Action: "skill", Skill: "xianzhen_jie", CardIDs: []int{high.ID}, Target: 1})
	testApply(t, &k, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{k.Players[1].Hand[0].ID}})
	if k.Pending || !k.xianzhenAgainst(0, 1) || k.Players[0].XianzhenTarget != 2 || k.maxSlashTargets(0, "slash") != 2 {
		t.Fatalf("陷阵获胜后应沿用引擎的陷阵效果: %+v", k.Players[0])
	}
}

func TestJieYj1FazhengXuanhuoAndEnyuan(t *testing.T) {
	// 眩惑：队友选择使用杀，法正指定目标。
	g := teamRoom("jie_fazheng", "caoren", "zhangliao", "diaochan")
	yj1TestDeck(&g, "slash", "slash", "slash", "slash")
	first, second := testCard("jink", heart, 2), testCard("peach", club, 3)
	allySlash := testCard("slash", spade, 8)
	g.Players[0].Hand = []card{first, second}
	g.Players[1].Hand = []card{allySlash}
	g.DrawCount = 2
	g.enterPlayPhase(0)
	if prompt := yj1TestExpectPrompt(t, &g, 0, "xuanhuo_jie"); prompt.MinCards != 2 || !prompt.Equipment {
		t.Fatalf("眩惑应要求交给一名其他角色两张牌: %+v", prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: yj1TestCards(first, second), Targets: []int{1}})
	if prompt := yj1TestExpectPrompt(t, &g, 1, "xuanhuo_jie-choice"); !slices.Equal(prompt.Options, []string{"使用杀", "你观看其手牌并获得其两张牌"}) {
		t.Fatalf("有可用的杀时应可以选择使用杀: %v", prompt.Options)
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, Choice: "使用杀"})
	if prompt := yj1TestExpectPrompt(t, &g, 1, "xuanhuo_jie-slash"); !slices.Equal(prompt.AllowedCards, []int{allySlash.ID}) {
		t.Fatalf("应选择一张杀使用: %v", prompt.AllowedCards)
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{allySlash.ID}})
	if prompt := yj1TestExpectPrompt(t, &g, 0, "xuanhuo_jie-aim"); !slices.Equal(prompt.Eligible, []int{0, 2}) {
		t.Fatalf("法正应指定攻击范围内的另一名角色: %v", prompt.Eligible)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Targets: []int{2}})
	yj1TestPassStrike(t, &g, 2)
	if g.Pending || g.Players[2].HP != 3 || len(g.Players[1].Hand) != 2 || len(g.Players[0].Hand) != 0 || g.TablePhase != "play" {
		t.Fatalf("眩惑的杀应由收到牌的角色使用并回到出牌阶段: hp=%d hands=%d/%d phase=%s", g.Players[2].HP, len(g.Players[1].Hand), len(g.Players[0].Hand), g.TablePhase)
	}

	// 队友选择被观看：法正获得两张牌，恩怨令其摸一张。
	h := teamRoom("jie_fazheng", "caoren", "zhangliao", "diaochan")
	hTop := yj1TestDeck(&h, "slash", "slash", "slash", "peach")[3]
	h.Players[0].Hand = []card{first, second}
	h.Players[1].Hand = []card{testCard("slash", spade, 9), testCard("jink", diamond, 10)}
	h.DrawCount = 2
	h.enterPlayPhase(0)
	testApply(t, &h, 0, move{Action: "skill", Skill: promptKind, CardIDs: yj1TestCards(first, second), Targets: []int{1}})
	testApply(t, &h, 1, move{Action: "skill", Skill: promptKind, Choice: "你观看其手牌并获得其两张牌"})
	if prompt := yj1TestExpectPrompt(t, &h, 0, "xuanhuo_jie-take"); prompt.MinCards != 2 || len(prompt.Pool) != 4 {
		t.Fatalf("法正应观看其手牌并获得两张牌: %+v", prompt)
	}
	testApply(t, &h, 0, move{Action: "skill", Skill: promptKind, CardIDs: []int{first.ID, second.ID}})
	if prompt := yj1TestExpectPrompt(t, &h, 0, "enyuan_jie-draw"); prompt.Aim != 1 {
		t.Fatalf("从一名其他角色获得两张牌后应询问恩怨: %+v", prompt)
	}
	testApply(t, &h, 0, move{Action: "skill", Skill: promptKind})
	if h.Pending || len(h.Players[1].Hand) != 3 || !slices.ContainsFunc(h.Players[1].Hand, func(c card) bool { return c.ID == hTop.ID }) {
		t.Fatalf("恩怨应令交出牌的角色摸一张牌: %v", h.Players[1].Hand)
	}

	// 恩怨：受到伤害后令伤害来源交出红色手牌或失去体力。
	k := testRoom("jie_fazheng", "caoren")
	k.Turn = 1
	red := testCard("slash", diamond, 6)
	k.Players[1].Hand = []card{red, testCard("jink", club, 7)}
	k.damage(1, 0, 1, "skill")
	yj1TestExpectPrompt(t, &k, 0, "enyuan_jie")
	testApply(t, &k, 0, move{Action: "skill", Skill: promptKind})
	if prompt := yj1TestExpectPrompt(t, &k, 1, "enyuan_jie-reply"); !slices.Equal(prompt.Options, []string{"交出红色手牌", "失去1点体力"}) {
		t.Fatalf("伤害来源应有两项选择: %v", prompt.Options)
	}
	testApply(t, &k, 1, move{Action: "skill", Skill: promptKind, Choice: "交出红色手牌", CardIDs: []int{red.ID}})
	if k.Pending || k.Players[0].HP != 2 || len(k.Players[0].Hand) != 1 || k.Players[0].Hand[0].ID != red.ID || k.Players[1].HP != 4 {
		t.Fatalf("恩怨应令伤害来源交出一张红色手牌: %+v %+v", k.Players[0], k.Players[1])
	}
	k.damage(1, 0, 1, "skill")
	testApply(t, &k, 0, move{Action: "skill", Skill: promptKind})
	testApply(t, &k, 1, move{Action: "skill", Skill: promptKind, Choice: "失去1点体力"})
	if k.Pending || k.Players[1].HP != 3 || len(k.Players[1].Hand) != 1 {
		t.Fatalf("恩怨也可以令伤害来源失去 1 点体力: %+v", k.Players[1])
	}
}

func TestJieYj1ChengpuLihuoAndChunlao(t *testing.T) {
	// 疠火：普通杀当火杀使用，造成伤害后须弃牌或失去体力。
	g := testRoom("jie_chengpu", "caoren")
	slash := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash, testCard("jink", heart, 2)}
	if g.maxSlashTargets(0, "fire_slash") != 2 || g.maxSlashTargets(0, "slash") != 1 {
		t.Fatal("界程普的火杀可以多指定一个目标")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "lihuo_jie", Choice: "fire_slash", CardIDs: []int{slash.ID}, Target: 1, Targets: []int{1}})
	yj1TestPassStrike(t, &g, 1)
	if prompt := yj1TestExpectPrompt(t, &g, 0, "lihuo_jie-cost"); !slices.Equal(prompt.Options, []string{"弃置一张牌", "失去1点体力"}) {
		t.Fatalf("疠火的杀造成伤害后应询问代价: %+v", prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "失去1点体力"})
	if g.Pending || g.Players[0].HP != 3 || g.Players[1].HP != 3 {
		t.Fatalf("疠火造成伤害后弃牌或失去 1 点体力: %d %d", g.Players[0].HP, g.Players[1].HP)
	}
	if !slices.ContainsFunc(g.CombatEvents, func(event combatEvent) bool {
		return event.Type == "damage" && event.Target == 1 && event.Card == "fire"
	}) {
		t.Fatal("疠火的杀应造成火焰伤害")
	}

	// 没有造成伤害时不须支付代价。
	h := testRoom("jie_chengpu", "caoren")
	hSlash := testCard("slash", spade, 7)
	h.Players[0].Hand = []card{hSlash}
	h.Players[1].Hand = []card{testCard("jink", diamond, 2)}
	testApply(t, &h, 0, move{Action: "skill", Skill: "lihuo_jie", Choice: "fire_slash", CardIDs: []int{hSlash.ID}, Target: 1, Targets: []int{1}})
	testApply(t, &h, 1, move{Action: "play", CardID: h.Players[1].Hand[0].ID})
	if h.Pending || h.Players[0].HP != 4 || h.Players[1].HP != 4 {
		t.Fatalf("被抵消时不须支付疠火的代价: %d %d", h.Players[0].HP, h.Players[1].HP)
	}

	// 醇醪：相邻角色的杀因弃置进弃牌堆后收为醇；濒死时移去醇视为使用酒。
	k := testRoom("jie_chengpu", "caoren")
	discarded := testCard("slash", club, 5)
	k.Players[1].Hand = []card{discarded}
	k.takeSkillCards(1, []card{discarded})
	if len(k.Players[0].Chun) != 1 || k.Players[0].Chun[0].ID != discarded.ID || slices.ContainsFunc(k.Discard, func(c card) bool { return c.ID == discarded.ID }) {
		t.Fatalf("醇醪应把弃置的杀置为醇: %v", k.Players[0].Chun)
	}
	k.Players[1].HP = 1
	k.loseHP(1, 1)
	if prompt := yj1TestExpectPrompt(t, &k, 0, "chunlao_jie"); prompt.Amount != 1 || prompt.Aim != 1 {
		t.Fatalf("角色濒死时应询问醇醪: %+v", prompt)
	}
	testApply(t, &k, 0, move{Action: "skill", Skill: promptKind})
	if k.Pending || k.Players[1].HP != 1 || len(k.Players[0].Chun) != 0 || k.Players[0].Counters["yj1-chun"] != 1 {
		t.Fatalf("移去一张醇应视为使用酒: hp=%d chun=%v", k.Players[1].HP, k.Players[0].Chun)
	}
}

func TestJieYj1WangyiZhenlieAndMiji(t *testing.T) {
	// 贞烈：成为杀的目标后失去体力令其无效，并获得使用者一张牌。
	g := testRoom("caoren", "jie_wangyi")
	slash := testCard("slash", spade, 7)
	weapon := testCard("crossbow", club, 1)
	spare := testCard("jink", heart, 2)
	g.Players[0].Hand = []card{slash, spare}
	g.Players[0].Weapon = &weapon
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	if prompt := yj1TestExpectPrompt(t, &g, 1, "zhenlie_jie"); !prompt.Skip || prompt.Source != 0 {
		t.Fatalf("界王异成为杀的目标后应询问贞烈: %+v", prompt)
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind})
	if prompt := yj1TestExpectPrompt(t, &g, 1, "zhenlie_jie-choice"); !slices.Equal(prompt.Options, []string{"获得使用者一张牌", "本回合结束阶段发动秘计"}) {
		t.Fatalf("贞烈后应有两项选择: %v", prompt.Options)
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, Choice: "获得使用者一张牌"})
	if prompt := yj1TestExpectPrompt(t, &g, 1, "zhenlie_jie-take"); !slices.Contains(prompt.Options, "装备·诸葛连弩") || !slices.Contains(prompt.Options, yj1HandOption) {
		t.Fatalf("贞烈应可从使用者的区域选一张牌: %v", prompt.Options)
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, Choice: "装备·诸葛连弩"})
	if g.Pending || g.Players[1].HP != 2 || g.Players[0].Weapon != nil || len(g.Players[1].Hand) != 1 || g.Players[1].Hand[0].ID != weapon.ID {
		t.Fatalf("贞烈应令杀无效、失去 1 点体力并获得使用者一张牌: %+v %+v", g.Players[0], g.Players[1])
	}

	// 普通锦囊同样可以无效；放弃时按原结算继续。
	h := testRoom("caoren", "jie_wangyi")
	snatch := testCard("snatch", spade, 3)
	h.Players[0].Hand = []card{snatch}
	h.Players[1].Hand = []card{testCard("jink", heart, 2)}
	testApply(t, &h, 0, move{Action: "play", CardID: snatch.ID, Target: 1})
	if prompt := yj1TestExpectPrompt(t, &h, 1, "zhenlie_jie"); prompt.CardKind != "snatch" {
		t.Fatalf("成为普通锦囊目标后应询问贞烈: %+v", prompt)
	}
	testApply(t, &h, 1, move{Action: "accept"})
	if !h.Pending || h.PendingKind != "area-pick" {
		t.Fatalf("放弃贞烈后锦囊应继续结算: %s", h.PendingKind)
	}

	// 秘计：结束时摸已损失体力值数量的牌，可以再把牌交给其他角色。
	k := testRoom("jie_wangyi", "caoren")
	kTop := yj1TestDeck(&k, "slash", "peach")[1]
	k.Players[0].HP = 2
	k.Players[1].Hand = []card{testCard("jink", heart, 2)}
	k.startPromptChain(k.packPhaseOffers("end", 0))
	if prompt := yj1TestExpectPrompt(t, &k, 0, "miji_jie"); prompt.Amount != 1 {
		t.Fatalf("秘计应摸已损失体力值数量的牌: %+v", prompt)
	}
	testApply(t, &k, 0, move{Action: "skill", Skill: promptKind})
	if prompt := yj1TestExpectPrompt(t, &k, 0, "miji_jie-give"); prompt.MaxCards != 1 || !slices.Equal(prompt.Eligible, []int{1}) {
		t.Fatalf("秘计摸牌后可交给其他角色至多等量的牌: %+v", prompt)
	}
	testApply(t, &k, 0, move{Action: "skill", Skill: promptKind, Targets: []int{1}, CardIDs: []int{kTop.ID}})
	if k.Pending || len(k.Players[0].Hand) != 0 || len(k.Players[1].Hand) != 2 {
		t.Fatalf("秘计可以把牌交给其他角色: %d %d", len(k.Players[0].Hand), len(k.Players[1].Hand))
	}

	// 贞烈选择发动秘计：本回合结束阶段再发动一次。
	m := testRoom("caoren", "jie_wangyi")
	mSlash := testCard("slash", spade, 7)
	m.Players[0].Hand = []card{mSlash}
	yj1TestDeck(&m, "slash", "slash", "slash")
	testApply(t, &m, 0, move{Action: "play", CardID: mSlash.ID, Target: 1})
	testApply(t, &m, 1, move{Action: "skill", Skill: promptKind})
	testApply(t, &m, 1, move{Action: "skill", Skill: promptKind, Choice: "本回合结束阶段发动秘计"})
	m.startPromptChain(m.packPhaseOffers("end", 0))
	if prompt := yj1TestExpectPrompt(t, &m, 1, "miji_jie"); prompt.Tag != "zhenlie" || prompt.Skip {
		t.Fatalf("贞烈选择的秘计应在本回合结束阶段发动: %+v", prompt)
	}
	testApply(t, &m, 1, move{Action: "skill", Skill: promptKind})
	if len(m.Players[1].Hand) != 1 || len(m.Deck) != 2 {
		t.Fatalf("贞烈选择的秘计应摸已损失体力值数量的牌: %v %d", m.Players[1].Hand, len(m.Deck))
	}
	yj1TestExpectPrompt(t, &m, 1, "miji_jie-give")
	testApply(t, &m, 1, move{Action: "accept"})
	if m.Pending || len(m.Players[0].Hand) != 0 || len(m.Players[1].Hand) != 1 {
		t.Fatalf("放弃分牌后对方不获得牌: %v", m.Players[0].Hand)
	}
}

func TestJieYj1ZhangchunhuaJianmieAndShangshi(t *testing.T) {
	// 翦灭：各选颜色弃牌，弃得较多者视为对另一角色使用决斗（绝情改为失去体力）。
	g := testRoom("jie_zhangchunhua", "caoren")
	g.Players[0].Hand = []card{testCard("slash", heart, 1), testCard("jink", diamond, 2), testCard("peach", heart, 3)}
	g.Players[1].Hand = []card{testCard("slash", spade, 4)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "jianmie_jie", Target: 1})
	yj1TestExpectPrompt(t, &g, 0, "jianmie_jie-color")
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "红色"})
	yj1TestExpectPrompt(t, &g, 1, "jianmie_jie-color")
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, Choice: "黑色"})
	if !g.Pending || g.PendingKind != "duel" || g.PendingTarget != 1 || len(g.Players[0].Hand) != 0 || len(g.Players[1].Hand) != 0 {
		t.Fatalf("弃置牌较多者应视为对另一角色使用决斗: %s %d %d", g.PendingKind, len(g.Players[0].Hand), len(g.Players[1].Hand))
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Pending || g.Players[1].HP != 3 || g.Players[0].DealtDamage {
		t.Fatalf("绝情使决斗的伤害改为失去体力: hp=%d dealt=%v", g.Players[1].HP, g.Players[0].DealtDamage)
	}

	// 伤逝：失去体力后已损失体力值增加，手牌补到新的数值。
	h := testRoom("jie_zhangchunhua", "caoren")
	yj1TestDeck(&h, "slash", "slash", "slash", "slash")
	h.Players[0].HP = 2
	h.loseHP(0, 1)
	if h.Players[0].HP != 1 || len(h.Players[0].Hand) != 2 || h.Pending {
		t.Fatalf("失去体力后伤逝应将手牌摸至已损失的体力值: hp=%d hand=%d", h.Players[0].HP, len(h.Players[0].Hand))
	}

	// 受到伤害后同样补牌。
	k := testRoom("jie_zhangchunhua", "caoren")
	yj1TestDeck(&k, "slash", "slash", "slash", "slash")
	k.Players[0].Hand = []card{testCard("jink", heart, 2)}
	k.damage(1, 0, 2, "skill")
	if k.Players[0].HP != 1 || len(k.Players[0].Hand) != 2 || k.Pending {
		t.Fatalf("受到伤害后伤逝应将手牌摸至已损失的体力值: hp=%d hand=%d", k.Players[0].HP, len(k.Players[0].Hand))
	}
}

func TestJieYj1LiubiaoZishouAndZongshi(t *testing.T) {
	// 自守：摸牌阶段多摸势力数张牌；本回合使用过伤害牌时结束阶段弃置等量的牌。
	g := testRoom("jie_liubiao", "caoren")
	yj1TestDeck(&g, "slash", "slash", "slash", "slash", "slash")
	slash := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash}
	g.Players[1].Hand = []card{testCard("jink", heart, 2)}
	g.beginDrawStage(0)
	if !g.AwaitingDraw || g.DrawCount != 2 {
		t.Fatalf("摸牌阶段应等待选择: %v %d", g.AwaitingDraw, g.DrawCount)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "zishou_jie", Choice: "draw"})
	if g.Pending || g.AwaitingDraw || g.TablePhase != "play" || len(g.Players[0].Hand) != 1+2+2 {
		t.Fatalf("自守应多摸全场势力数（2）张牌并进入出牌阶段: %s %v", g.TablePhase, g.Players[0].Hand)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	g.startPromptChain(g.packPhaseOffers("end", 0))
	if prompt := yj1TestExpectPrompt(t, &g, 0, "zishou_jie-discard"); prompt.MinCards != 2 || prompt.MaxCards != 2 || !prompt.Equipment {
		t.Fatalf("使用过伤害牌时结束阶段应弃置势力数张牌: %+v", prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: yj1TestCards(g.Players[0].Hand[0], g.Players[0].Hand[1])})
	if g.Pending || len(g.Players[0].Hand) != 2 {
		t.Fatalf("自守的结束阶段应弃置 2 张牌: %d", len(g.Players[0].Hand))
	}

	// 没有使用伤害牌时不须弃牌。
	h := testRoom("jie_liubiao", "caoren")
	yj1TestDeck(&h, "slash", "slash", "slash", "slash", "slash")
	h.beginDrawStage(0)
	testApply(t, &h, 0, move{Action: "skill", Skill: "zishou_jie", Choice: "draw"})
	h.startPromptChain(h.packPhaseOffers("end", 0))
	if h.Pending || len(h.Players[0].Hand) != 4 {
		t.Fatalf("未使用伤害牌时自守不须弃牌: %v", h.Players[0].Hand)
	}

	// 宗室：手牌上限加势力数；伤害改为伤害来源获得区域内一张牌，每个势力限一次。
	k := testRoom("jie_liubiao", "caoren")
	k.Turn = 1
	cards := []card{testCard("jink", heart, 2), testCard("peach", heart, 3)}
	k.Players[0].Hand = cards
	if k.handLimitFor(0) != k.Players[0].HP+2 {
		t.Fatalf("宗室应令手牌上限加全场势力数: %d", k.handLimitFor(0))
	}
	k.damage(1, 0, 1, "slash")
	if prompt := yj1TestExpectPrompt(t, &k, 1, "zongshi_jie"); !slices.Contains(prompt.Options, yj1HandOption) {
		t.Fatalf("宗室应令伤害来源选择获得区域内的一张牌: %+v", prompt)
	}
	testApply(t, &k, 1, move{Action: "skill", Skill: promptKind, Choice: yj1HandOption})
	if k.Pending || k.Players[0].HP != 3 || len(k.Players[0].Hand) != 1 || len(k.Players[1].Hand) != 1 {
		t.Fatalf("宗室应防止伤害并令来源获得一张牌: hp=%d hands=%d/%d", k.Players[0].HP, len(k.Players[0].Hand), len(k.Players[1].Hand))
	}
	k.damage(1, 0, 1, "slash")
	if k.Players[0].HP != 2 || k.Pending {
		t.Fatalf("同一势力本局只防止一次伤害: hp=%d", k.Players[0].HP)
	}
}

func TestJieYj1CaifurenXianzhouAndQieting(t *testing.T) {
	// 献州：装备交给一名其他角色，其令蔡夫人回复体力。
	g := teamRoom("jie_caifuren", "caoren", "zhangliao", "diaochan")
	weapon, armor := testCard("crossbow", club, 1), testCard("eight_diagram", spade, 2)
	g.Players[0].Weapon, g.Players[0].Armor = &weapon, &armor
	g.Players[0].HP = 3
	testApply(t, &g, 0, move{Action: "skill", Skill: "xianzhou_jie", Target: 1})
	if prompt := yj1TestExpectPrompt(t, &g, 1, "xianzhou_jie-choice"); !slices.Equal(prompt.Options, []string{"令其回复体力", "对其造成伤害"}) {
		t.Fatalf("收到装备的角色应有两项选择: %v", prompt.Options)
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, Choice: "令其回复体力"})
	if g.Pending || g.Players[0].HP != 4 || g.Players[0].Weapon != nil || g.Players[0].Armor != nil || len(g.Players[1].Hand) != 2 ||
		!slices.ContainsFunc(g.Players[1].Hand, func(c card) bool { return c.ID == weapon.ID }) || !slices.Contains(g.Players[0].LimitedSkills, "xianzhou_jie") {
		t.Fatalf("献州应给出全部装备并回复给出的牌数: %+v %+v", g.Players[0], g.Players[1])
	}

	// 选择造成伤害：对攻击范围内的至多 X 名角色各造成 1 点伤害。
	h := teamRoom("jie_caifuren", "caoren", "zhangliao", "diaochan")
	h.Players[0].Weapon, h.Players[0].Armor = &weapon, &armor
	testApply(t, &h, 0, move{Action: "skill", Skill: "xianzhou_jie", Target: 1})
	yj1TestExpectPrompt(t, &h, 1, "xianzhou_jie-choice")
	testApply(t, &h, 1, move{Action: "skill", Skill: promptKind, Choice: "对其造成伤害", Targets: []int{2}})
	if h.Pending || h.Players[2].HP != 3 || h.Players[0].HP != 4 || h.Players[3].HP != 4 {
		t.Fatalf("献州可以改为对其攻击范围内至多 X 名角色各造成 1 点伤害: %d %d %d", h.Players[2].HP, h.Players[0].HP, h.Players[3].HP)
	}

	// 窃听：队友的回合未造成伤害也未对其他角色使用过牌时，可以摸牌并移动装备。
	k := teamRoom("jie_caifuren", "caoren", "zhangliao", "diaochan")
	k.Turn = 1
	spear := testCard("spear", spade, 2)
	kTop := yj1TestDeck(&k, "peach")[0]
	k.Players[1].Weapon = &spear
	k.startPromptChain(k.packPhaseOffers("turn-end", 1))
	if prompt := yj1TestExpectPrompt(t, &k, 0, "qieting_jie"); !slices.Equal(prompt.Options, []string{"摸一张牌", "摸牌并移动装备"}) {
		t.Fatalf("未对其他角色使用过牌时可以选择两项: %v", prompt.Options)
	}
	testApply(t, &k, 0, move{Action: "skill", Skill: promptKind, Choice: "摸牌并移动装备", CardIDs: []int{spear.ID}})
	if k.Pending || k.Players[0].Weapon == nil || k.Players[0].Weapon.ID != spear.ID || k.Players[1].Weapon != nil ||
		len(k.Players[0].Hand) != 1 || k.Players[0].Hand[0].ID != kTop.ID {
		t.Fatalf("窃听应摸一张牌并将装备移入自己的装备区: %+v %+v", k.Players[0], k.Players[1])
	}
}

func TestJieYj1CaochongChengxiangAndRenxin(t *testing.T) {
	// 称象：亮出牌堆顶四张牌，获得点数和不超过 13 的牌；恰好 13 时下次多亮一张。
	g := testRoom("jie_caochong", "caoren")
	g.Turn = 1
	six, seven, king, ace := testCard("slash", spade, 6), testCard("jink", heart, 7), testCard("peach", club, 13), testCard("slash", diamond, 1)
	g.Deck = []card{six, seven, king, ace}
	g.damage(1, 0, 1, "skill")
	yj1TestExpectPrompt(t, &g, 0, "chengxiang_jie")
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if prompt := yj1TestExpectPrompt(t, &g, 0, "chengxiang_jie-pick"); len(prompt.Pool) != 4 || !prompt.PoolOwned {
		t.Fatalf("称象应亮出四张牌供选择: %+v", prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: yj1TestCards(six, seven)})
	if g.Pending || len(g.Players[0].Hand) != 2 || g.Players[0].Counters["yj1-cx-bonus"] != 1 || len(g.Deck) != 0 {
		t.Fatalf("称象应获得所选的两张牌并记下额外亮牌: %+v", g.Players[0])
	}
	if slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == six.ID }) || !slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == king.ID }) {
		t.Fatal("未获得的牌应置入弃牌堆")
	}
	g.Deck = []card{testCard("slash", spade, 2), testCard("slash", spade, 3), testCard("slash", spade, 4), testCard("slash", spade, 5), testCard("slash", spade, 9)}
	g.damage(1, 0, 1, "skill")
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if prompt := yj1TestExpectPrompt(t, &g, 0, "chengxiang_jie-pick"); len(prompt.Pool) != 5 {
		t.Fatalf("上次点数和恰好为 13 时应多亮出一张牌: %d", len(prompt.Pool))
	}
	testApply(t, &g, 0, move{Action: "accept"})
	if g.Pending || len(g.Players[0].Hand) != 2 || g.Players[0].Counters["yj1-cx-bonus"] != 0 {
		t.Fatalf("放弃时不获得牌: %+v", g.Players[0])
	}

	// 仁心：其他角色濒死时弃置装备牌并翻面，令其回复至 1 点体力。
	h := teamRoom("caoren", "jie_caochong", "zhangliao", "diaochan")
	armor := testCard("eight_diagram", spade, 2)
	h.Players[1].Hand = []card{armor}
	h.Players[0].HP = 1
	h.loseHP(0, 1)
	if prompt := yj1TestExpectPrompt(t, &h, 1, "renxin_jie"); !slices.Equal(prompt.AllowedCards, []int{armor.ID}) {
		t.Fatalf("仁心应可弃置一张装备牌: %+v", prompt)
	}
	testApply(t, &h, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{armor.ID}})
	if h.Pending || h.Players[0].HP != 1 || !h.Players[1].FaceDown || len(h.Players[1].Hand) != 0 {
		t.Fatalf("仁心应令濒死角色回复至 1 点体力并翻面: hp=%v facedown=%v", h.Players[0].HP, h.Players[1].FaceDown)
	}
}

func TestJieYj1CaozhiLuoyingJiushi(t *testing.T) {
	// 落英：获得其他角色弃置的梅花牌，并记为落英牌。
	g := testRoom("jie_caozhi", "caoren")
	g.Turn = 1
	clubCard := testCard("slash", club, 5)
	g.Players[1].Hand = []card{clubCard}
	g.takeSkillCards(1, []card{clubCard})
	g.luoying(1, clubCard)
	if len(g.Players[0].Hand) != 1 || g.Players[0].Hand[0].ID != clubCard.ID || g.Players[0].Counters["yj1-ly:"+fmt.Sprint(clubCard.ID)] != 1 || g.Players[0].Counters["yj1-ly-n"] != 1 {
		t.Fatalf("落英应获得梅花牌并记为落英牌: %+v", g.Players[0])
	}

	// 回合外累计获得体力值上限数量的落英牌后，背面朝上时可以翻至正面。
	g.Players[0].FaceDown = true
	for _, c := range []card{testCard("jink", club, 6), testCard("peach", club, 7)} {
		g.Discard = append(g.Discard, c)
		g.luoying(1, c)
	}
	g.advancePending()
	yj1TestExpectPrompt(t, &g, 0, "jiushi_jie-flip")
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if g.Players[0].FaceDown || g.Players[0].Counters["yj1-ly-n"] != 0 || g.Pending {
		t.Fatalf("累计获得足够落英牌后应可翻至正面: facedown=%v", g.Players[0].FaceDown)
	}

	// 酒诗：翻至背面视为使用酒；受到伤害后可以翻回正面。
	h := testRoom("jie_caozhi", "caoren")
	h.Players[0].Hand = nil
	if !slices.ContainsFunc(h.skillActions(0), func(action skillAction) bool { return action.ID == "jiushi_jie" }) {
		t.Fatal("出牌阶段应有酒诗按钮")
	}
	testApply(t, &h, 0, move{Action: "skill", Skill: "jiushi_jie"})
	if h.Pending || !h.Players[0].FaceDown || !h.Players[0].Drunk || h.playableAs(0, testCard("analeptic", spade, 9)) != "" {
		t.Fatalf("酒诗应翻至背面并视为使用过酒: %+v", h.Players[0])
	}
	h.damage(1, 0, 1, "skill")
	yj1TestExpectPrompt(t, &h, 0, "jiushi_jie-flip")
	testApply(t, &h, 0, move{Action: "skill", Skill: promptKind})
	if h.Players[0].FaceDown || h.Pending {
		t.Fatal("受到伤害后酒诗可以翻至正面")
	}

	// 背面朝上时使用的落英牌无距离限制且不能被闪响应。
	k := teamRoom("jie_caozhi", "caoren", "zhangliao", "diaochan")
	clubSlash := testCard("slash", club, 5)
	k.Turn = 1
	k.Discard = append(k.Discard, clubSlash)
	k.luoying(2, clubSlash)
	if len(k.Players[0].Hand) != 1 {
		t.Fatalf("落英应获得其他角色弃置的梅花牌: %v", k.Players[0].Hand)
	}
	k.Turn = 0
	k.Players[0].FaceDown = true
	k.Players[2].Hand = []card{testCard("jink", diamond, 2)}
	testApply(t, &k, 0, move{Action: "play", CardID: clubSlash.ID, Target: 2})
	if k.Pending || k.Players[2].HP != 3 || len(k.Players[2].Hand) != 1 {
		t.Fatalf("落英牌应无距离限制且不能被闪响应: hp=%d pending=%v", k.Players[2].HP, k.Pending)
	}

	// 濒死时可以发动酒诗自救。
	m := testRoom("jie_caozhi", "caoren")
	m.Players[0].HP = 1
	m.loseHP(0, 1)
	if !m.Pending || m.PendingKind != "dying" || m.PendingAim != 0 {
		t.Fatalf("酒诗应在濒死时打开救援窗口: %s", m.PendingKind)
	}
	testApply(t, &m, 0, move{Action: "skill", Skill: "jiushi_jie"})
	if m.Pending || m.Players[0].HP != 1 || !m.Players[0].FaceDown {
		t.Fatalf("酒诗濒死时应翻面并回复 1 点体力: %+v", m.Players[0])
	}
}

func TestJieYj1WuguotaiGanluAndBuyi(t *testing.T) {
	// 甘露：装备数之差超过已损失体力值时须先弃牌再交换。
	g := teamRoom("jie_wuguotai", "caoren", "zhangliao", "diaochan")
	weapon, armor := testCard("crossbow", club, 1), testCard("eight_diagram", spade, 2)
	first, second := testCard("jink", heart, 3), testCard("peach", heart, 4)
	g.Players[2].Weapon, g.Players[2].Armor = &weapon, &armor
	g.Players[0].Hand = []card{first, second}
	testApply(t, &g, 0, move{Action: "skill", Skill: "ganlu_jie", Targets: []int{1, 2}})
	if prompt := yj1TestExpectPrompt(t, &g, 0, "ganlu_jie-cost"); prompt.MinCards != 2 || prompt.MaxCards != 2 {
		t.Fatalf("装备数之差为 2 时须先弃置 2 张牌: %+v", prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: yj1TestCards(first, second)})
	if g.Pending || g.Players[1].Weapon == nil || g.Players[1].Armor == nil || g.Players[2].Weapon != nil || g.Players[2].Armor != nil || len(g.Players[0].Hand) != 0 {
		t.Fatalf("甘露应令两名角色交换装备区里的牌: %+v %+v", g.Players[1], g.Players[2])
	}

	// 已损失体力值不少于装备数之差时直接交换。
	h := teamRoom("jie_wuguotai", "caoren", "zhangliao", "diaochan")
	h.Players[2].Weapon = &weapon
	h.Players[0].HP = 3
	h.Players[0].Hand = []card{first}
	testApply(t, &h, 0, move{Action: "skill", Skill: "ganlu_jie", Targets: []int{1, 2}})
	if h.Pending || h.Players[1].Weapon == nil || h.Players[2].Weapon != nil || len(h.Players[0].Hand) != 1 {
		t.Fatalf("装备数之差不超过已损失体力值时直接交换: %+v %+v", h.Players[1], h.Players[2])
	}

	// 补益：濒死角色的牌不为基本牌时弃置并回复 1 点体力。
	k := teamRoom("jie_wuguotai", "caoren", "zhangliao", "diaochan")
	kArmor := testCard("eight_diagram", spade, 2)
	k.Players[1].Armor = &kArmor
	k.Players[1].HP = 1
	k.loseHP(1, 1)
	if prompt := yj1TestExpectPrompt(t, &k, 0, "buyi_jie"); !slices.Contains(prompt.Options, "装备·八卦阵") {
		t.Fatalf("补益应可选择濒死角色的一张牌: %v", prompt.Options)
	}
	testApply(t, &k, 0, move{Action: "skill", Skill: promptKind, Choice: "装备·八卦阵"})
	if k.Pending || k.Players[1].HP != 1 || k.Players[1].Armor != nil || !slices.ContainsFunc(k.Discard, func(c card) bool { return c.ID == kArmor.ID }) {
		t.Fatalf("补益弃置非基本牌后应回复 1 点体力: %+v", k.Players[1])
	}
}

func TestJieYj1LiaohuaDangxianAndFuli(t *testing.T) {
	// 当先：回合开始时执行额外的出牌阶段，开始时可以从牌堆获得一张无距离限制的杀。
	g := testRoom("jie_liaohua", "caoren")
	yj1TestDeck(&g, "slash", "slash", "slash", "slash", "slash", "slash")
	g.startTurn(0)
	if !g.DangxianPlay || g.TablePhase != "play" {
		t.Fatalf("当先应在回合开始时执行额外的出牌阶段: %v %s", g.DangxianPlay, g.TablePhase)
	}
	if prompt := yj1TestExpectPrompt(t, &g, 0, "dangxian_jie"); !slices.Contains(prompt.Options, "从牌堆获得") {
		t.Fatalf("当先应可从牌堆获得一张杀: %v", prompt.Options)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "从牌堆获得"})
	gained := g.Players[0].Hand[0]
	if g.Pending || len(g.Players[0].Hand) != 1 || gained.Kind != "slash" || !g.packCardNoRange(0, gained) {
		t.Fatalf("当先获得的杀应无距离限制: %+v", g.Players[0].Hand)
	}
	// 额外阶段未造成伤害：阶段结束时对自己造成 1 点伤害，随后进入正常回合。
	testApply(t, &g, 0, move{Action: "end"})
	if g.Players[0].HP != 3 || g.DangxianPlay || g.Pending || g.Players[1].HP != 4 {
		t.Fatalf("当先的出牌阶段未造成伤害时应对自己造成 1 点伤害: hp=%d enemy=%d", g.Players[0].HP, g.Players[1].HP)
	}

	// 额外阶段造成过伤害时不须受伤。
	h := testRoom("jie_liaohua", "caoren")
	yj1TestDeck(&h, "slash", "slash", "slash", "slash", "slash", "slash")
	h.startTurn(0)
	testApply(t, &h, 0, move{Action: "accept"})
	h.damage(0, 1, 1, "skill")
	testApply(t, &h, 0, move{Action: "end"})
	if h.Players[0].HP != 4 || h.Players[1].HP != 3 || h.Pending {
		t.Fatalf("当先的出牌阶段造成过伤害时不再受伤: %d %d", h.Players[0].HP, h.Players[1].HP)
	}

	// 伏枥：濒死时把体力回复至势力数、手牌摸至势力数；伤害数不足时翻面。
	k := testRoom("jie_liaohua", "caoren")
	yj1TestDeck(&k, "slash", "slash", "slash", "slash", "slash", "slash")
	k.Players[0].HP = 1
	k.loseHP(0, 1)
	if !k.Pending || k.PendingKind != "dying" {
		t.Fatalf("伏枥应在濒死时打开救援窗口: %s", k.PendingKind)
	}
	testApply(t, &k, 0, move{Action: "skill", Skill: "fuli_jie"})
	if k.Pending || k.Players[0].HP != 2 || len(k.Players[0].Hand) != 2 || !k.Players[0].FaceDown || !slices.Contains(k.Players[0].LimitedSkills, "fuli_jie") {
		t.Fatalf("伏枥应回复并摸牌至全场势力数（2），未造成过伤害时翻面: %+v", k.Players[0])
	}

	// 造成的伤害数不少于势力数时不翻面。
	m := testRoom("jie_liaohua", "caoren")
	yj1TestDeck(&m, "slash", "slash", "slash", "slash", "slash", "slash")
	m.Players[0].mark("yj1-dmg-points", 3)
	m.Players[0].HP = 1
	m.loseHP(0, 1)
	testApply(t, &m, 0, move{Action: "skill", Skill: "fuli_jie"})
	if m.Players[0].FaceDown || m.Players[0].HP != 2 {
		t.Fatalf("伤害数不少于势力数时伏枥不翻面: %+v", m.Players[0])
	}
}

func TestJieYj1BatchSimulation(t *testing.T) {
	if testing.Short() {
		t.Skip("本批武将全模式模拟")
	}
	ids := []string{"jie_lingtong", "jie_chengong", "jie_caozhang", "jie_jianyong", "jie_yufan", "jie_gaoshun", "jie_fazheng", "jie_chengpu",
		"jie_wangyi", "jie_zhangchunhua", "jie_liubiao", "jie_caifuren", "jie_caochong", "jie_caozhi", "jie_wuguotai", "jie_liaohua"}
	for _, mode := range []string{"solo", "friend", "team", "3v3", "hulao"} {
		for difficulty := aiStandard; difficulty <= aiHell; difficulty++ {
			t.Run(fmt.Sprintf("%s/AI%d", mode, difficulty), func(t *testing.T) {
				probe := simulationLobby(mode)
				pool := slices.DeleteFunc(slices.Clone(probe.availableHeroes()), func(id string) bool { return !slices.Contains(ids, id) })
				if len(pool) != len(ids) {
					t.Fatalf("将池应包含本批全部武将: %d", len(pool))
				}
				deck := fullDeck
				if probe.ThreeVThree != nil {
					deck = slices.DeleteFunc(slices.Clone(deck), func(entry deckEntry) bool { return entry.kind == "lightning" })
				}
				for trial := range pool {
					g := simulationLobby(mode)
					steps, reason, detail := simulateMatch(g, pool, deck, trial, difficulty)
					if reason != "" {
						lineup := make([]string, g.seatCount())
						for seat := range lineup {
							lineup[seat] = g.Players[seat].Role
						}
						t.Errorf("席位 %v 的对局模拟失败（%d 步）：%s；%s", lineup, steps, reason, detail)
					}
				}
			})
		}
	}
}
