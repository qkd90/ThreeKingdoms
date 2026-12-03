package main

import (
	"slices"
	"testing"
)

func TestSkillsRoleCatalog(t *testing.T) {
	if len(roles) != 57 {
		t.Fatalf("武将数量为 %d，期望 57（标准包 25 + 风林火山 32）", len(roles))
	}
	ids := make(map[string]bool, len(roles))
	packs := make(map[string]int)
	for _, role := range roles {
		if role.ID == "" || ids[role.ID] {
			t.Fatalf("武将 ID 为空或重复: %q", role.ID)
		}
		ids[role.ID] = true
		packs[role.Pack]++
		if roleByID(role.ID) == nil {
			t.Errorf("roleByID 找不到武将 %q", role.ID)
		}
		if len(role.Skills) == 0 {
			t.Errorf("武将 %s 没有技能", role.ID)
		}
		for _, skill := range role.Skills {
			info, ok := skillCatalog[skill.ID]
			if !ok || info.ID != skill.ID || info.Name == "" || info.Text == "" {
				t.Errorf("武将 %s 引用了不完整的技能 %q", role.ID, skill.ID)
			}
		}
	}
	if packs["standard"] != 25 {
		t.Errorf("标准包包含 %d 名武将，期望 25 名", packs["standard"])
	}
	for _, pack := range []string{"wind", "woods", "fire", "mountain"} {
		if packs[pack] != 8 {
			t.Errorf("%s 包含 %d 名武将，期望 8 名", pack, packs[pack])
		}
	}
	if len(packs) != 5 {
		t.Errorf("武将包种类为 %d，期望 5", len(packs))
	}
	if role := roleByID("wolong"); role == nil || role.Name != "卧龙诸葛亮" {
		t.Errorf("火包诸葛亮应与 QSanguosha-v2 一致命名为卧龙诸葛亮")
	}
	for _, id := range []string{"caocao", "simayi", "liubei", "sunquan", "lvbu", "diaochan", "huatuo"} {
		if roleByID(id) == nil {
			t.Errorf("缺少标准包武将 %s", id)
		}
	}
}

func TestLuoyiBoostsSlashDamage(t *testing.T) {
	g := testRoom("xuchu", "caoren")
	g.Turn = 0
	g.AwaitingDraw = true
	g.DrawCount = 2
	g.Deck = []card{
		testCard("slash", club, 2), testCard("axe", diamond, 5), testCard("peach", heart, 3),
	}
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	actions := g.drawSkillActions(0)
	found := false
	for _, action := range actions {
		if action.ID == "luoyi" {
			found = true
		}
	}
	if !found {
		t.Fatalf("许褚应能发动裸衣: %+v", actions)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "luoyi", Choice: "draw"})
	if !g.Players[0].Luoyi {
		t.Fatal("裸衣状态未生效")
	}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[len(g.Players[0].Hand)-1].ID})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 2 {
		t.Fatalf("裸衣后的杀应造成 2 点伤害: %d", g.Players[1].HP)
	}
}

func TestWushengPlaysRedCardAsSlash(t *testing.T) {
	g := testRoom("guanyu", "caoren")
	g.Players[0].Hand = []card{testCard("peach", heart, 3)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "wusheng", Choice: "slash", CardIDs: []int{g.Players[0].Hand[0].ID}, Target: 1})
	if !g.Pending || g.PendingKind != "strike" {
		t.Fatalf("武圣应把红牌当杀使用: %+v", g)
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 3 {
		t.Fatalf("武圣的杀没有造成伤害: %d", g.Players[1].HP)
	}
}

func TestQingguoBlackCardAsJink(t *testing.T) {
	g := testRoom("caoren", "zhenji")
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	g.Players[1].Hand = []card{testCard("slash", club, 2)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	if !g.Pending || !g.canPlay(1, g.Players[1].Hand[0]) {
		t.Fatal("倾国应允许黑色手牌当闪响应")
	}
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if g.Pending || g.Players[1].HP != 3 {
		t.Fatalf("倾国没有抵消杀: HP=%d pending=%v", g.Players[1].HP, g.Pending)
	}
}

func TestKurouZhaxiang(t *testing.T) {
	g := testRoom("huanggai", "caoren")
	g.Players[0].Hand = []card{testCard("jink", diamond, 2), testCard("slash", spade, 7)}
	g.Deck = []card{testCard("jink", heart, 2), testCard("slash", club, 2), testCard("peach", heart, 3)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "kurou", CardIDs: []int{g.Players[0].Hand[0].ID}})
	p := g.Players[0]
	if p.HP != 3 || !p.Zhaxiang || p.ExtraSlash != 1 {
		t.Fatalf("苦肉/诈降结算错误: HP=%d zhaxiang=%v extra=%d", p.HP, p.Zhaxiang, p.ExtraSlash)
	}
	if len(p.Hand) != 1+3 {
		t.Fatalf("诈降应摸三张牌: %d", len(p.Hand))
	}
}

func TestZhihengDiscardAndDraw(t *testing.T) {
	g := testRoom("sunquan", "caoren")
	g.Players[0].Hand = []card{
		testCard("jink", diamond, 2), testCard("jink", diamond, 3),
		testCard("slash", spade, 7), testCard("slash", spade, 8),
	}
	g.Deck = []card{testCard("peach", heart, 3), testCard("peach", heart, 4)}
	ids := []int{g.Players[0].Hand[0].ID, g.Players[0].Hand[1].ID}
	testApply(t, &g, 0, move{Action: "skill", Skill: "zhiheng", CardIDs: ids})
	if len(g.Players[0].Hand) != 4 {
		t.Fatalf("制衡后手牌数错误: %d", len(g.Players[0].Hand))
	}
	if err := g.apply(0, move{Action: "skill", Skill: "zhiheng", CardIDs: []int{g.Players[0].Hand[0].ID}}); err == nil {
		t.Fatal("制衡每阶段限一次")
	}
}

func TestTuxiStealsInsteadOfDraw(t *testing.T) {
	g := testRoom("zhangliao", "caoren")
	g.Turn = 0
	g.AwaitingDraw = true
	g.DrawCount = 2
	g.Players[1].Hand = []card{testCard("peach", heart, 3)}
	g.Deck = []card{testCard("jink", diamond, 2)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "tuxi", Choice: "draw"})
	if g.AwaitingDraw || len(g.Players[0].Hand) != 2 || len(g.Players[1].Hand) != 0 {
		t.Fatalf("突袭应获得一张手牌并少摸一张: 甲方 %d 张，乙方 %d 张", len(g.Players[0].Hand), len(g.Players[1].Hand))
	}
}

func TestYingziDrawsExtraAndRaisesHandLimit(t *testing.T) {
	g := testRoom("zhouyu", "caoren")
	g.Players[0].HP = 2
	g.Players[0].MaxHP = 3
	if limit := g.handLimitFor(0); limit != 3 {
		t.Fatalf("英姿手牌上限应等于体力上限: %d", limit)
	}
	g.Turn = 1
	g.Deck = []card{testCard("jink", diamond, 2), testCard("jink", diamond, 3), testCard("jink", diamond, 4)}
	g.endTurn(1, nil)
	if g.Turn != 0 || g.Players[0].HP != 2 {
		t.Fatalf("回合交接错误: %+v", g)
	}
	if len(g.Players[0].Hand) != 3 {
		t.Fatalf("英姿应摸三张牌（2+1）: %d", len(g.Players[0].Hand))
	}
}

func TestKongchengForbidsSlashTarget(t *testing.T) {
	g := testRoom("caoren", "zhugeliang")
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	if g.canPlay(0, g.Players[0].Hand[0]) {
		t.Fatal("空城诸葛亮不应成为杀的目标")
	}
	if err := g.apply(0, move{Action: "play", CardID: g.Players[0].Hand[0].ID}); err == nil {
		t.Fatal("空城时应拒绝出杀")
	}
}

func TestEightDiagramIgnoredByQinggangSword(t *testing.T) {
	g := testRoom("caoren", "wolong")
	g.Deck = []card{testCard("slash", heart, 2)}
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	if g.Pending || g.Players[1].HP != 3 {
		t.Fatalf("八阵判定为红应视为出闪: HP=%d pending=%v", g.Players[1].HP, g.Pending)
	}

	g2 := testRoom("caoren", "wolong")
	g2.Players[0].Weapon = &card{ID: 801, Kind: "qinggang_sword", Suit: spade, Rank: 6}
	g2.Deck = []card{testCard("slash", heart, 2)}
	g2.Players[0].Hand = []card{testCard("slash", spade, 7)}
	testApply(t, &g2, 0, move{Action: "play", CardID: g2.Players[0].Hand[0].ID})
	if !g2.Pending || g2.PendingKind != "strike" {
		t.Fatalf("青釭剑应无视八阵直接进入响应: %+v", g2)
	}
	testApply(t, &g2, 1, move{Action: "accept"})
	if g2.Players[1].HP != 2 {
		t.Fatalf("青釭剑杀应正常造成伤害: %d", g2.Players[1].HP)
	}
}

func TestRenwangShieldBlocksBlackSlash(t *testing.T) {
	g := testRoom("caoren", "caoren")
	g.Players[1].Armor = &card{ID: 810, Kind: "renwang_shield", Suit: club, Rank: 2}
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	if g.Pending || g.Players[1].HP != 4 {
		t.Fatalf("仁王盾应使黑色杀无效: HP=%d pending=%v", g.Players[1].HP, g.Pending)
	}
}

func TestWushuangNeedsTwoJinks(t *testing.T) {
	g := testRoom("lvbu", "caoren")
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	g.Players[1].Hand = []card{testCard("jink", diamond, 2), testCard("jink", diamond, 3)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	if !g.Pending || g.PendingGuard != 2 {
		t.Fatalf("无双需要两张闪: %+v", g)
	}
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if !g.Pending || g.PendingGuard != 1 {
		t.Fatalf("第一张闪后仍应等待第二张: %+v", g)
	}
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if g.Pending || g.Players[1].HP != 4 {
		t.Fatalf("两张闪应抵消无双杀: %d", g.Players[1].HP)
	}
}

func TestLianyingDrawsAfterEmptyHand(t *testing.T) {
	g := testRoom("luxun", "caoren")
	g.Players[0].Hand = []card{testCard("ex_nihilo", heart, 7)}
	g.Deck = []card{
		testCard("jink", diamond, 2), testCard("peach", heart, 3), testCard("slash", club, 2),
	}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	if len(g.Players[0].Hand) != 3 {
		t.Fatalf("连营与无中生有共应摸三张牌: %d", len(g.Players[0].Hand))
	}
}

func TestXiaojiDrawsOnEquipmentLoss(t *testing.T) {
	g := testRoom("caoren", "sunshangxiang")
	g.Players[1].Armor = &card{ID: 820, Kind: "eight_diagram", Suit: spade, Rank: 2}
	g.Deck = []card{testCard("jink", diamond, 2), testCard("jink", diamond, 3)}
	g.Players[0].Hand = []card{testCard("dismantlement", spade, 3)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	if len(g.Players[1].Hand) != 2 {
		t.Fatalf("枭姬失去装备应摸两张牌: %d", len(g.Players[1].Hand))
	}
	if g.Players[1].Armor != nil {
		t.Fatal("过河拆桥应移除防具")
	}
}

func TestLeijiStrikesBack(t *testing.T) {
	g := testRoom("caoren", "zhangjiao")
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	g.Players[1].Hand = []card{testCard("jink", heart, 2)}
	g.Deck = []card{testCard("slash", spade, 7)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if g.Players[0].HP != 2 {
		t.Fatalf("雷击应造成 2 点雷电伤害: %d", g.Players[0].HP)
	}
}

func TestGuicaiReplacesJudgement(t *testing.T) {
	g := testRoom("simayi", "caoren")
	g.Deck = []card{testCard("peach", heart, 3), testCard("slash", spade, 1)}
	g.Players[0].Hand = []card{testCard("jink", diamond, 2)}
	judged, ok := g.judge(0, "red")
	if !ok || g.effectiveSuit(0, judged) != diamond {
		t.Fatalf("鬼才应用红桃/方块手牌替换黑桃判定: %+v", judged)
	}
	if len(g.Players[0].Hand) != 0 {
		t.Fatal("鬼才替换所用的手牌应离开手牌")
	}
}

func TestTianduObtainsJudgement(t *testing.T) {
	g := testRoom("guojia", "caoren")
	judged := testCard("peach", heart, 3)
	g.finishJudge(0, judged)
	if !slices.ContainsFunc(g.Players[0].Hand, func(c card) bool { return c.ID == judged.ID }) {
		t.Fatal("天妒应获得判定牌")
	}
}

func TestPileCardsExposedInView(t *testing.T) {
	g := testRoom("caoren", "dengai")
	g.Turn = 0
	g.Deck = []card{testCard("peach", heart, 3), testCard("slash", spade, 7)}
	g.Players[1].Hand = []card{testCard("jink", diamond, 2)}
	g.onCardLost(1, g.Players[1].Hand[0])
	g.Players[0].ID, g.Players[1].ID = 1, 2
	if len(g.Players[1].Fields) != 1 {
		t.Fatalf("屯田应获得一张田: %d", len(g.Players[1].Fields))
	}
	view := g.view(0)
	for _, seat := range view.Seats {
		if seat.Seat == 1 {
			if seat.Fields != 1 || len(seat.FieldCards) != 1 || seat.FieldCards[0].Kind != "slash" {
				t.Fatalf("席位视图应暴露田的明细: %+v", seat)
			}
			return
		}
	}
	t.Fatal("未找到邓艾席位")
}

func TestZaoxianAwakensAtPreparationOnce(t *testing.T) {
	g := testRoom("caoren", "dengai")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	dengai := &g.Players[1]
	dengai.Fields = []card{testCard("slash", spade, 4), testCard("slash", club, 5)}
	dengai.Hand = []card{testCard("jink", diamond, 2)}
	g.Players[0].Hand = []card{testCard("slash", spade, 7), testCard("peach", heart, 3)}
	for range 7 {
		g.Deck = append(g.Deck, testCard("slash", club, 2))
	}
	if seat := g.view(1).Seats[1]; seat.Zaoxian != "" {
		t.Fatalf("两张田时还未满足觉醒条件: %+v", seat)
	}

	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	testApply(t, &g, 1, move{Action: "play", CardID: dengai.Hand[0].ID})
	if seat := g.view(0).Seats[1]; seat.Zaoxian != "ready" || seat.Fields != 3 || seat.MaxHP != 4 || g.hasSkill(1, "jixi") {
		t.Fatalf("屯到第三张田时应等待准备阶段: %+v", seat)
	}

	testApply(t, &g, 0, move{Action: "end"})
	if seat := g.view(1).Seats[1]; seat.Zaoxian != "awakened" || seat.HP != 3 || seat.MaxHP != 3 || !g.hasSkill(1, "jixi") {
		t.Fatalf("进入准备阶段应觉醒，失去体力上限并获得急袭: %+v", seat)
	}
	testApply(t, &g, 1, move{Action: "end"})
	testApply(t, &g, 0, move{Action: "end"})
	if dengai.MaxHP != 3 {
		t.Fatalf("仍有三张田时也只能觉醒一次，体力上限为 %d", dengai.MaxHP)
	}

	testApply(t, &g, 1, move{Action: "skill", Skill: "jixi"})
	if seat := g.view(0).Seats[1]; seat.Zaoxian != "awakened" || seat.Fields != 2 {
		t.Fatalf("急袭用掉一张田后应继续显示已觉醒: %+v", seat)
	}
}
