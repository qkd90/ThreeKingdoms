package main

import (
	"slices"
	"strings"
	"testing"
)

func TestAIFireAttackJianxiongKeepsPhysicalMaterial(t *testing.T) {
	g := testRoom("wolong", "jie_caocao")
	material := testCard("peach", heart, 7)
	cost := testCard("jink", diamond, 2)
	shown := testCard("zhuque_fan", diamond, 1)
	g.Players[0].Hand = []card{material, cost}
	g.Players[1].Hand = []card{shown}
	g.Deck = []card{testCard("slash", club, 9)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "huoji", CardIDs: []int{material.ID}, Target: 1})
	if g.Prompt == nil || g.Prompt.Key != fireAttackShow {
		t.Fatalf("火计应等目标亮牌，当前为 %v", g.Prompt)
	}
	for i, steps := 0, 3; i < steps; i++ {
		if !g.Pending {
			t.Fatalf("第 %d 次响应前火攻或奸雄的询问提前结束", i+1)
		}
		if err := g.stepAI(g.PendingTarget, aiStandard); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Contains(g.Players[1].Hand, material) || slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == material.ID }) {
		t.Fatalf("奸雄应获得原始材料牌，界曹操手牌 %v、弃牌堆 %v", g.Players[1].Hand, g.Discard)
	}
}

func TestPojunExilesPhysicalDelayedMaterial(t *testing.T) {
	g := testRoom("xusheng", "wuxian")
	material := testCard("slash", club, 4)
	converted := material
	converted.DelayedAs = "supply_shortage"
	g.Players[1].Delayed = []card{converted}
	if !g.exileCard(1, 0, converted) || len(g.Exiled) != 1 || g.Exiled[0].Card != material {
		t.Fatalf("破军应移走转化后的判定牌，并在移出区保留原始牌：%v", g.Exiled)
	}
	g.returnExiled(0)
	if len(g.Exiled) != 0 || !slices.Equal(g.Players[1].Hand, []card{material}) {
		t.Fatal("破军到期后应把原始牌只归还一次")
	}
}

func TestAIQingjianMayGiveCardBlockedByQianxi(t *testing.T) {
	g := teamRoom("jie_madai", "xiahoudun", "guanyu", "caoren")
	p := &g.Players[1]
	c := testCard("slash", club, 4)
	p.Hand = []card{c}
	p.mark("qianxi-jie:black", g.TurnNumber+1)
	g.setPending(pendingState{Kind: "qingjian", Source: 1, Target: 1, Aim: 1, Declared: "qingjian"})
	if err := g.stepAI(1, aiExpert); err != nil {
		t.Fatalf("潜袭只限制使用和打出。清俭交牌应合法：%v", err)
	}
	if g.PendingKind == "qingjian" {
		t.Fatal("清俭回答后应结束这次询问")
	}
}

func TestSPGuanyuConvertedTrickSlashDoesNotSpendQuota(t *testing.T) {
	g := testRoom("sp_guanyu", "caoren")
	redTrick := testCard("duel", heart, 1)
	actualSlash := testCard("slash", spade, 5)
	g.Players[0].Hand = []card{redTrick, actualSlash}
	g.Players[0].AcquiredSkills = []string{"sp_nuzhan"}
	testApply(t, &g, 0, move{Action: "skill", Skill: "wusheng", Choice: "slash", CardIDs: []int{redTrick.ID}, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[0].SlashUsed != 0 || !g.canPlay(0, actualSlash) {
		t.Fatal("怒斩用锦囊当杀后，应仍允许用一张普通杀")
	}
}

func TestJieYuanshaoCanOmitOnlyTarget(t *testing.T) {
	g := testRoom("jie_yuanshao", "caoren")
	arrows := testCard("archery_attack", heart, 1)
	g.Players[0].Hand = []card{arrows}
	testApply(t, &g, 0, move{Action: "play", CardID: arrows.ID})
	if g.Prompt == nil || g.Prompt.Key != "luanji_jie-omit" {
		t.Fatal("使用万箭齐发应询问是否移除一个目标")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Targets: []int{1}})
	if g.Pending || g.Players[1].HP != 4 || !slices.Contains(g.Discard, arrows) {
		t.Fatal("移除唯一目标后仍应使用该牌，且不要求对手响应万箭")
	}
}

func TestJieYujiWaitsForEveryChallengeBeforeRevealing(t *testing.T) {
	g := teamRoom("jie_yuji", "caoren", "caocao", "guanyu")
	material := testCard("jink", spade, 3)
	g.Players[0].Hand = []card{material}
	g.Deck = []card{testCard("slash", club, 2), testCard("peach", heart, 4), testCard("jink", heart, 7)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "guhuo_jie", Choice: "ex_nihilo", CardIDs: []int{material.ID}})
	for seat := 1; seat <= 3; seat++ {
		if g.Prompt == nil || g.Prompt.Key != "guhuo_jie-question" || g.PendingTarget != seat || len(g.Discard) != 0 {
			t.Fatalf("应先收集所有席位的质疑，再翻开扣置的牌。当前席位 %d，询问 %+v", g.PendingTarget, g.Prompt)
		}
		if seat == 2 {
			testApply(t, &g, seat, move{Action: "accept"})
		} else {
			testApply(t, &g, seat, move{Action: "skill", Skill: promptKind, Choice: "质疑"})
		}
	}
	if g.Pending || g.JieGuhuo != nil || !slices.Equal(g.Discard, []card{material}) {
		t.Fatalf("质疑假牌后原牌应只进弃牌堆一次：%v", g.Discard)
	}
	if len(g.Players[0].Hand) != 0 || len(g.Players[1].Hand) != 1 || len(g.Players[2].Hand) != 0 || len(g.Players[3].Hand) != 1 {
		t.Fatal("仅提出质疑的席位摸一张，声明的无中生有不生效")
	}
}

func TestJieLuxunExileIsPrivateAndReturnsOriginalHand(t *testing.T) {
	g := testRoom("caoren", "jie_luxun")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	trick := testCard("dismantlement", club, 1)
	first, second := testCard("jink", diamond, 3), testCard("peach", heart, 4)
	g.Players[0].Hand = []card{trick}
	g.Players[1].Hand = []card{first, second}
	testApply(t, &g, 0, move{Action: "play", CardID: trick.ID, Target: 1})
	if g.Prompt == nil || g.Prompt.Key != "qianxun_jie" {
		t.Fatal("对单一目标生效时应询问谦逊")
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind})
	if g.Prompt == nil || g.Prompt.Key != "lianying_jie" || g.Prompt.MaxTargets != 2 {
		t.Fatal("谦逊一次移出两张手牌后，连营应至多选择两名角色")
	}
	for _, pile := range g.view(0).Seats[1].Piles {
		if pile.ID == "qianxun_jie" {
			t.Fatal("其他席位不能查看谦逊暗置牌")
		}
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if len(g.Discard) != 1 || len(g.Players[1].Hand) != 0 {
		t.Fatal("跳过连营后，过拆没有手牌可拆")
	}
	g.returnExiled(0)
	if len(g.Exiled) != 0 || !slices.Equal(g.Players[1].Hand, []card{first, second}) {
		t.Fatal("到期应收回全部原始手牌")
	}
}

func TestAIZhujiuDuringQianxiChoosesAllowedMaterial(t *testing.T) {
	g := teamRoom("jie_madai", "caoren", "sp_liubei", "guanyu")
	blocked := testCard("jink", club, 3)
	allowed := testCard("duel", heart, 9)
	p := &g.Players[2]
	p.HP, p.Hand = 0, []card{blocked, allowed}
	p.mark("qianxi-jie:black", g.TurnNumber+1)
	g.setPending(pendingState{Kind: "dying", Source: -1, Target: 2, Aim: 2})
	if err := g.stepAI(2, aiHell); err != nil {
		t.Fatal(err)
	}
	if p.HP != 1 || !slices.Equal(p.Hand, []card{blocked}) || !slices.Contains(g.Discard, allowed) {
		t.Fatal("煮酒自救应只支付潜袭允许的材料")
	}
}

func TestAIJieJiaozhaoUsesLegalMaterialAgainstWeimu(t *testing.T) {
	g := testRoom("jie_guohuanghou", "jiaxu")
	p := &g.Players[0]
	black := testCard("analeptic", club, 3)
	red := testCard("analeptic", heart, 9)
	p.Hand = []card{black, red}
	p.mark("used:analeptic", g.TurnNumber+1)
	g.UsedRoundKinds = map[string]bool{}
	for _, c := range cards {
		if c.ID != "duel" {
			g.UsedRoundKinds[cardNameKey(c.ID)] = true
		}
	}
	if err := g.stepAI(0, aiHell); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.Hand, []card{black}) || !slices.Contains(g.Discard, red) ||
		g.PendingKind != "duel" || g.PendingTarget != 1 ||
		!slices.ContainsFunc(g.Log, func(line string) bool { return strings.Contains(line, "以「矫诏」") }) {
		t.Fatalf("矫诏应支付红色实体牌并对贾诩结算: 手牌 %v，弃牌 %v，待响应 %s，战报 %v", p.Hand, g.Discard, g.PendingKind, g.Log)
	}
}

func TestJieJushouShieldAbsorptionDoesNotCountAsDamage(t *testing.T) {
	g := testRoom("caoren", "jie_jushou")
	g.packGameStart()
	g.damage(0, 1, 2, "skill")
	p := &g.Players[1]
	if p.Shield != 1 || p.HP != p.MaxHP || p.Counters["shibei-turn"] != 0 {
		t.Fatal("护甲全额抵挡时不应触发矢北的受伤后效果")
	}
	g.damage(0, 1, 2, "skill")
	if p.Shield != 0 || p.HP != p.MaxHP || p.Counters["shibei-turn"] != g.TurnNumber+1 {
		t.Fatal("护甲用尽后首次扣体力应触发矢北并回复一点")
	}
}

func TestJieShuangxiongBlackMaterialCannotTargetWeimu(t *testing.T) {
	g := teamRoom("jie_yanliangwenchou", "jiaxu", "caoren", "guanyu")
	g.Players[0].mark(jieHillShuangColor, 1)
	cost := testCard("jink", club, 4)
	g.Players[0].Hand = []card{cost}
	for _, option := range g.skillActions(0) {
		if option.ID != "shuangxiong_jie" {
			continue
		}
		if slices.Contains(option.EligibleTargets, 1) {
			t.Fatal("黑色材料转化的决斗不应把帷幕列为合法目标")
		}
		if err := g.apply(0, move{Action: "skill", Skill: option.ID, Choice: option.Choice, CardIDs: []int{cost.ID}, Target: 1}); err == nil {
			t.Fatal("服务端应拒绝使用这张牌指定贾诩")
		}
		if !slices.Equal(g.Players[0].Hand, []card{cost}) || len(g.Discard) != 0 {
			t.Fatal("目标无效时不应移走材料")
		}
		return
	}
	t.Fatal("场上还有其他合法目标时应该能发动双雄")
}

func TestLiuBiaoAICanAttackWithFreshlyDrawnCard(t *testing.T) {
	g := testRoom("liubiao", "caopi")
	g.Players[0].HP, g.Players[1].HP = 3, 3
	g.Players[0].Hand = []card{testCard("jink", club, 4)}
	attack := testCard("slash", spade, 7)
	g.Deck = []card{testCard("jink", heart, 2), attack}
	g.DrawCount = 2
	if !g.zishouOffer(0) {
		t.Fatal("应提供自守的摸牌询问")
	}
	if err := g.stepAI(0, aiStandard); err != nil {
		t.Fatal(err)
	}
	if g.zishouPrevents(0, 1) || !slices.Contains(g.Players[0].Hand, attack) {
		t.Fatal("单挑体力安全时，电脑应保留本回合用刚摸到的进攻牌造成伤害的机会")
	}
}

func TestSPJiangweiFengliangAtOtherSeat(t *testing.T) {
	g := testRoom("caoren", "sp_jiangwei")
	g.Players[1].HP = 1
	g.damage(0, 1, 1, "duel")
	p := g.Players[1]
	if p.Dead || p.HP != 2 || p.MaxHP != 3 || !g.hasSkill(1, "tiaoxin_jie") || g.isDyingWindow() {
		t.Fatalf("二号位 SP 姜维应在濒死时自行觉醒: 体力 %d/%d，待响应 %s", p.HP, p.MaxHP, g.PendingKind)
	}
}

func TestJieGuojiaYijiWaitsForRescue(t *testing.T) {
	g := testRoom("caoren", "jie_guojia")
	peach := testCard("peach", heart, 4)
	g.Players[1].HP, g.Players[1].Hand = 1, []card{peach}
	g.Deck = []card{testCard("jink", club, 5), testCard("slash", spade, 7), testCard("duel", diamond, 1)}
	g.damage(0, 1, 1, "duel")
	if g.PendingKind != "dying" || g.PendingTarget != 1 || len(g.Deck) != 3 {
		t.Fatal("郭嘉应先求桃，遗计还没有摸牌")
	}
	testApply(t, &g, 1, move{Action: "play", CardID: peach.ID})
	if g.Prompt == nil || g.Prompt.Key != "yiji_jie" || g.Players[1].HP != 1 {
		t.Fatal("获救后才应询问遗计")
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind})
	if len(g.Players[1].Hand) != 2 || g.Prompt == nil || g.Prompt.Key != "yiji_jie-give" {
		t.Fatal("发动遗计后先摸两张，再询问是否交牌")
	}
}

func TestJieLiushanFangquanRunsBeforeDiscard(t *testing.T) {
	g := teamRoom("jie_liushan", "caocao", "caoren", "guanyu")
	cost := testCard("jink", heart, 4)
	g.Players[0].Hand = []card{cost}
	ally := g.allies(0)[0]
	for rank := 5; rank <= 9; rank++ {
		g.Deck = append(g.Deck, testCard("jink", club, rank))
	}
	g.enterPlayPhase(0)
	if g.Prompt == nil || g.Prompt.Key != "fangquan_jie" {
		t.Fatal("出牌前应询问是否放权")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if !g.Players[0].SkipPlay {
		t.Fatal("同意放权后应跳过出牌阶段")
	}
	testApply(t, &g, 0, move{Action: "end"})
	if g.Prompt == nil || g.Prompt.Key != "fangquan_jie-give" || g.TablePhase != "discard" {
		t.Fatal("放权的弃牌与选人必须在弃牌阶段开始时询问")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: []int{cost.ID}, Targets: []int{ally}})
	if g.Turn != ally || !slices.Contains(g.Discard, cost) || len(g.ExtraTurnReturns) != 1 {
		t.Fatal("弃牌后应插入所选角色的额外回合")
	}
}
