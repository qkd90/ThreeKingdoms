package main

import (
	"encoding/json"
	"slices"
	"strconv"
	"testing"
)

func TestHaoshiDrawCountAndThreshold(t *testing.T) {
	for _, tc := range []struct {
		name               string
		hand, deck, turn   int
		wantHand, wantGive int
	}{
		{"正好五张", 1, 4, 2, 5, 0},
		{"七张给三张", 3, 4, 2, 7, 3},
		{"首回合在一张基础上多摸两张", 3, 4, 1, 6, 3},
		{"牌堆不足时按实际手牌数", 3, 2, 2, 5, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := testRoom("lusu", "zhangfei")
			g.TurnNumber, g.TablePhase = tc.turn, "draw"
			for range tc.hand {
				g.Players[0].Hand = append(g.Players[0].Hand, testCard("peach", heart, 3))
			}
			for range tc.deck {
				g.Deck = append(g.Deck, testCard("slash", spade, 7))
			}
			g.beginDrawStage(0)
			testApply(t, &g, 0, move{Action: "skill", Skill: "haoshi", Choice: "draw"})
			if len(g.Players[0].Hand) != tc.wantHand || g.AwaitingDraw || len(g.Players[1].Hand) != 0 {
				t.Fatalf("应先摸完牌再处理交牌，鲁肃现有 %d 张手牌", len(g.Players[0].Hand))
			}
			if tc.wantGive == 0 {
				if g.Pending || g.TablePhase != "play" {
					t.Fatal("手牌数没有超过 5 时应直接进入出牌阶段")
				}
				return
			}
			if p := g.Prompt; p == nil || p.Key != "haoshi-give" || p.Skip || p.MinCards != tc.wantGive || p.MaxCards != tc.wantGive ||
				!slices.Equal(p.Eligible, []int{1}) || g.TablePhase != "draw" {
				t.Fatalf("单挑时应在进入出牌阶段前选 %d 张交给对手: %+v", tc.wantGive, p)
			}
			ids := []int{g.Players[0].Hand[0].ID, g.Players[0].Hand[3].ID, g.Players[0].Hand[4].ID}
			testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "交牌", CardIDs: ids, Targets: []int{1}})
			if g.Pending || g.TablePhase != "play" || len(g.Players[0].Hand) != tc.wantHand-tc.wantGive || len(g.Players[1].Hand) != tc.wantGive {
				t.Fatal("完成交牌后应只转移选中的手牌并进入出牌阶段")
			}
		})
	}
}

func TestHaoshiRequiresRecipientWithFewestHandCards(t *testing.T) {
	g := teamRoom("lusu", "zhangfei", "caocao", "sunquan")
	g.Players[0].Hand = []card{testCard("peach", heart, 3), testCard("jink", diamond, 2)}
	g.Players[1].Hand = []card{testCard("slash", spade, 7)}
	g.Players[2].Hand = []card{testCard("slash", club, 4), testCard("peach", heart, 6)}
	g.Players[3].Dead = true
	for range 4 {
		g.Deck = append(g.Deck, testCard("jink", diamond, 8))
	}
	g.beginDrawStage(0)
	testApply(t, &g, 0, move{Action: "skill", Skill: "haoshi", Choice: "draw"})
	if g.Prompt == nil || !slices.Equal(g.Prompt.Eligible, []int{1}) {
		t.Fatalf("对手手牌最少时，应只有对手可接收: %+v", g.Prompt)
	}
	hand := g.Players[0].Hand
	give := move{Action: "skill", Skill: promptKind, Choice: "交牌", CardIDs: []int{hand[0].ID, hand[1].ID, hand[2].ID}, Targets: []int{2}}
	if err := g.apply(0, give); err == nil || !g.Pending || len(g.Players[0].Hand) != 6 {
		t.Fatalf("拒绝交牌给手牌更多的队友，同时保留询问: %v", err)
	}
	give.Targets = []int{1}
	testApply(t, &g, 0, give)
	if g.Pending || len(g.Players[1].Hand) != 4 || len(g.Players[2].Hand) != 2 {
		t.Fatal("三张牌应全部交给手牌最少的对手")
	}
}

func TestHaoshiTargetsAndRequiredChoiceAfterReload(t *testing.T) {
	g := teamRoom("lusu", "zhangfei", "caocao", "sunquan")
	g.Players[0].Hand = []card{testCard("jink", heart, 2), testCard("peach", heart, 3), testCard("slash", spade, 7)}
	weapon := testCard("blade", spade, 5)
	g.Players[0].Weapon = &weapon
	g.Players[1].Hand = []card{testCard("slash", club, 4)}
	g.Players[2].Hand = []card{testCard("peach", heart, 6)}
	g.Players[3].Dead = true
	for range 4 {
		g.Deck = append(g.Deck, testCard("jink", diamond, 8))
	}
	g.beginDrawStage(0)
	testApply(t, &g, 0, move{Action: "skill", Skill: "haoshi", Choice: "draw"})
	if g.Prompt == nil || !slices.Equal(g.Prompt.Eligible, []int{1, 2}) {
		t.Fatalf("只有并列手牌最少的存活对手和队友可接收: %+v", g.Prompt)
	}
	saved, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	var reloaded room
	if err := json.Unmarshal(saved, &reloaded); err != nil {
		t.Fatal(err)
	}
	hand := reloaded.Players[0].Hand
	chosen := []card{hand[1], hand[4], hand[6]}
	ids := []int{chosen[0].ID, chosen[1].ID, chosen[2].ID}
	for _, bad := range []move{
		{Action: "accept"},
		{Action: "skill", Skill: promptKind, Choice: "交牌", CardIDs: ids[:2], Targets: []int{1}},
		{Action: "skill", Skill: promptKind, Choice: "交牌", CardIDs: []int{ids[0], ids[1], weapon.ID}, Targets: []int{1}},
		{Action: "skill", Skill: promptKind, Choice: "交牌", CardIDs: ids, Targets: []int{3}},
	} {
		if err := reloaded.apply(0, bad); err == nil || !reloaded.Pending || len(reloaded.Players[0].Hand) != 7 {
			t.Fatalf("不能放弃、少交、交装备或选已阵亡的角色: %+v, %v", bad, err)
		}
	}
	testApply(t, &reloaded, 0, move{Action: "skill", Skill: promptKind, Choice: "交牌", CardIDs: ids, Targets: []int{1}})
	if !slices.Equal(reloaded.Players[1].Hand[1:], chosen) || len(reloaded.Players[2].Hand) != 1 {
		t.Fatal("并列时应把选中的三张牌都交给鲁肃选中的对手")
	}
	event := reloaded.CombatEvents[len(reloaded.CombatEvents)-1]
	if event.Type != "give" || event.Skill != "haoshi" || event.Source != 0 || event.Target != 1 || event.Count != 3 || len(event.Cards) != 0 {
		t.Fatalf("交牌事件应广播双方和张数: %+v", event)
	}
}

func TestNiepanCanBeDeclinedAndUsedInALaterRescue(t *testing.T) {
	g := testRoom("caoren", "pangtong")
	p := &g.Players[1]
	p.HP, p.FaceDown, p.Chained = 1, true, true
	peach := testCard("peach", heart, 2)
	hand, weapon, delayed := testCard("jink", heart, 3), testCard("blade", spade, 5), testCard("indulgence", club, 6)
	g.Players[0].Hand = []card{peach}
	p.Hand, p.Weapon, p.Delayed = []card{hand}, &weapon, []card{delayed}
	g.Deck = []card{testCard("slash", spade, 7), testCard("slash", club, 8), testCard("slash", diamond, 9)}
	g.dealDamage(0, 1, 1, "duel", true)
	if g.PendingKind != "dying" || g.PendingTarget != 1 || p.HP != 0 || len(p.LimitedSkills) != 0 {
		t.Fatal("庞统濒死时应留下发动涅槃的选择")
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if g.PendingKind != "dying" || g.PendingTarget != 0 || len(p.LimitedSkills) != 0 {
		t.Fatal("放弃自救应继续询问其他席，保留涅槃次数")
	}
	testApply(t, &g, 0, move{Action: "play", CardID: peach.ID})
	if g.Pending || p.HP != 1 || len(p.Hand) != 1 || p.Weapon == nil || len(p.Delayed) != 1 || !p.FaceDown || !p.Chained {
		t.Fatal("其他角色可用桃救援，放弃涅槃时不清理庞统的牌或状态")
	}
	g.dealDamage(0, 1, 2, "duel", true)
	if g.PendingKind != "dying" || g.PendingTarget != 1 || p.HP != -1 {
		t.Fatal("再次濒死时即使全场没有救援牌也应可选涅槃")
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: "niepan"})
	if g.Pending || p.HP != 3 || len(p.Hand) != 3 || p.Weapon != nil || len(p.Delayed) != 0 || p.FaceDown || p.Chained || !slices.Equal(p.LimitedSkills, []string{"niepan"}) {
		t.Fatal("涅槃应弃牌、复原、回复并摸牌，随后退出濒死结算")
	}
	g.dealDamage(0, 1, 3, "duel", true)
	if g.Pending || !p.Dead || g.Phase != finished {
		t.Fatal("涅槃用过后再次濒死，无其他救援应阵亡")
	}
}

func TestAINiepanCanKeepItForWhenCardsCannotSave(t *testing.T) {
	g := testRoom("caoren", "pangtong")
	p := &g.Players[1]
	p.HP = 1
	p.Hand = []card{testCard("peach", heart, 2), testCard("jink", heart, 3), testCard("slash", spade, 4), testCard("dismantlement", club, 5)}
	g.Deck = []card{testCard("slash", spade, 7), testCard("slash", club, 8), testCard("jink", diamond, 9)}
	g.dealDamage(0, 1, 1, "duel", true)
	if err := g.stepAI(1, aiHell); err != nil {
		t.Fatal(err)
	}
	if g.Pending || p.HP != 1 || len(p.Hand) != 3 || len(p.LimitedSkills) != 0 {
		t.Fatal("电脑能自救且手牌充足时应使用桃，保留涅槃")
	}
	g.dealDamage(0, 1, 1, "duel", true)
	if err := g.stepAI(1, aiHell); err != nil {
		t.Fatal(err)
	}
	if g.Pending || p.HP != 3 || !slices.Equal(p.LimitedSkills, []string{"niepan"}) {
		t.Fatal("电脑无法用牌自救时可以发动涅槃")
	}
}

func TestSkillsRoleCatalog(t *testing.T) {
	if len(roles) != 249 {
		t.Fatalf("武将数量为 %d，期望 249", len(roles))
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
	if packs["standard"] != 28 {
		t.Errorf("标准包包含 %d 名武将，期望 28 名", packs["standard"])
	}
	if packs["jie"] != 91 || packs["sp"] != 25 {
		t.Errorf("界限突破 %d 名、SP %d 名，期望 91 名与 25 名", packs["jie"], packs["sp"])
	}
	for pack, want := range map[string]int{"wind": 9, "woods": 8, "fire": 8, "mountain": 8} {
		if packs[pack] != want {
			t.Errorf("%s 包含 %d 名武将，期望 %d 名", pack, packs[pack], want)
		}
	}
	if packs[yijiangPack] != 72 || len(packs) != 8 {
		t.Errorf("一将成名包含 %d 名武将，共有 %d 个武将包，期望 72 名与 8 个包", packs[yijiangPack], len(packs))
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

func TestGuzhengOnlyRetrievesCardsStillInDiscard(t *testing.T) {
	g := testRoom("diaochan", "erzhang")
	alreadyMoved := testCard("jink", heart, 2)
	returned := testCard("slash", club, 7)
	obtained := testCard("peach", heart, 3)
	g.Players[0].Hand = []card{alreadyMoved}
	g.Discard = []card{returned, obtained}
	g.TurnDiscards = []card{alreadyMoved, returned, obtained}
	g.resolveGuzheng(0)
	if !slices.Equal(g.Players[0].Hand, []card{alreadyMoved, returned}) || !slices.Equal(g.Players[1].Hand, []card{obtained}) || len(g.Discard) != 0 {
		t.Fatal("固政应忽略已离开弃牌堆的牌")
	}
}

func TestGudingBladeBoostsDirectSlashDamage(t *testing.T) {
	for _, tc := range []struct {
		name, slash, armor string
		keepsHand          bool
		wantDamage         int
	}{
		{name: "普通杀", slash: "slash", wantDamage: 2},
		{name: "火杀", slash: "fire_slash", wantDamage: 2},
		{name: "雷杀", slash: "thunder_slash", wantDamage: 2},
		{name: "目标有手牌", slash: "thunder_slash", keepsHand: true, wantDamage: 1},
		{name: "白银狮子限制伤害", slash: "thunder_slash", armor: "silver_lion", wantDamage: 1},
		{name: "藤甲叠加火焰伤害", slash: "fire_slash", armor: "vine", wantDamage: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := testRoom("sunquan", "xuchu")
			blade, attack := testCard("guding_blade", spade, 1), testCard(tc.slash, spade, 8)
			g.Players[0].Weapon, g.Players[0].Hand = &blade, []card{attack}
			if tc.keepsHand {
				g.Players[1].Hand = []card{testCard("peach", heart, 3)}
			}
			if tc.armor != "" {
				armor := testCard(tc.armor, club, 2)
				g.Players[1].Armor = &armor
			}
			hp := g.Players[1].HP
			testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 1})
			if g.PendingKind == "strike" {
				testApply(t, &g, 1, move{Action: "accept"})
			}
			if got := hp - g.Players[1].HP; got != tc.wantDamage {
				t.Fatalf("伤害 = %d，预期 %d，战报 %v", got, tc.wantDamage, g.Log)
			}
		})
	}
	t.Run("技能雷电伤害", func(t *testing.T) {
		g := testRoom("sunquan", "xuchu")
		blade := testCard("guding_blade", spade, 1)
		g.Players[0].Weapon = &blade
		hp := g.Players[1].HP
		g.damage(0, 1, 1, "thunder")
		if g.Players[1].HP != hp-1 {
			t.Fatalf("技能造成的雷电伤害应为 1 点，战报 %v", g.Log)
		}
	})
}

func TestGudingBladeChainUsesFinalDamageOnce(t *testing.T) {
	for _, tc := range []struct {
		name       string
		silverLion bool
		shield     int
		wantDamage int
	}{
		{name: "命中空手角色后传导两点", wantDamage: 2},
		{name: "白银狮子限制后传导一点", silverLion: true, wantDamage: 1},
		{name: "护甲全挡下时保持连环", shield: 2, wantDamage: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := teamRoom("sunquan", "xuchu", "zhangliao", "zhangfei")
			blade, attack := testCard("guding_blade", spade, 1), testCard("thunder_slash", spade, 8)
			g.Players[0].Weapon, g.Players[0].Hand = &blade, []card{attack}
			g.Players[1].Chained, g.Players[2].Chained = true, true
			g.Players[1].Shield = tc.shield
			if tc.silverLion {
				armor := testCard("silver_lion", club, 1)
				g.Players[1].Armor = &armor
			}
			hp1, hp2 := g.Players[1].HP, g.Players[2].HP
			testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 1})
			if g.PendingKind == "strike" {
				testApply(t, &g, 1, move{Action: "accept"})
			}
			if hit, chain := hp1-g.Players[1].HP, hp2-g.Players[2].HP; hit != tc.wantDamage || chain != tc.wantDamage {
				t.Fatalf("直接伤害 %d，传导伤害 %d，两者预期均为 %d，战报 %v", hit, chain, tc.wantDamage, g.Log)
			}
			stayChained := tc.wantDamage == 0
			if g.Players[1].Chained != stayChained || g.Players[2].Chained != stayChained {
				t.Fatalf("连环保留应为 %t，战报 %v", stayChained, g.Log)
			}
		})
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
	weapon := testCard("blade", spade, 5)
	g.Players[1].Weapon = &weapon
	g.Deck = []card{testCard("jink", diamond, 2)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "tuxi", Choice: "draw", Target: 1})
	if g.AwaitingDraw || len(g.Players[0].Hand) != 2 || len(g.Players[1].Hand) != 0 || len(g.Deck) != 0 || g.Players[1].Weapon == nil {
		t.Fatal("突袭应少摸一张牌并取得目标一张手牌")
	}
}

func TestYijueRevealsBlackAndRedHandCards(t *testing.T) {
	t.Run("黑牌封锁", func(t *testing.T) {
		g := testRoom("guanyu", "zhenji")
		cost := testCard("jink", diamond, 2)
		slash := testCard("slash", heart, 10)
		shown := testCard("jink", club, 8)
		g.Players[0].Hand = []card{cost, slash}
		g.Players[1].Hand = []card{shown}
		testApply(t, &g, 0, move{Action: "skill", Skill: "yijue", Target: 1, CardIDs: []int{cost.ID}})
		testApply(t, &g, 1, move{Action: "play", CardID: shown.ID})
		if len(g.Players[1].Hand) != 1 || g.hasSkill(1, "qingguo") {
			t.Fatal("目标保留展示牌，非锁定技在本回合失效")
		}
		testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
		if g.canPlay(1, shown) || g.PendingDamage != 2 {
			t.Fatal("目标不能以手牌出闪，红桃杀伤害应加一")
		}
		testApply(t, &g, 1, move{Action: "accept"})
		g.startTurn(1)
		if !g.hasSkill(1, "qingguo") {
			t.Fatal("义绝封锁应随回合结束")
		}
	})
	t.Run("红牌转移与回复", func(t *testing.T) {
		g := testRoom("guanyu", "caocao")
		cost := testCard("blade", spade, 5)
		shown := testCard("peach", heart, 3)
		g.Players[0].Weapon = &cost
		g.Players[1].Hand = []card{shown}
		g.Players[1].HP = 2
		testApply(t, &g, 0, move{Action: "skill", Skill: "yijue", Target: 1, CardIDs: []int{cost.ID}})
		testApply(t, &g, 1, move{Action: "play", CardID: shown.ID})
		if g.PendingKind != "yijue-heal" || len(g.Players[1].Hand) != 0 ||
			len(g.Players[0].Hand) != 1 || g.Players[0].Hand[0].ID != shown.ID || g.Players[0].Weapon != nil {
			t.Fatal("红色展示牌应归技能拥有者，并允许用自己的装备支付")
		}
		testApply(t, &g, 0, move{Action: "skill", Skill: "yijue", Choice: "heal"})
		if g.Pending || g.Players[1].HP != 3 {
			t.Fatal("应回复 1 点体力并结束义绝")
		}
	})
}

func TestFenweiCancelsOnlySelectedOriginalTargets(t *testing.T) {
	g := teamRoom("caocao", "ganning", "luxun", "sunquan")
	archery := testCard("archery_attack", heart, 1)
	g.Players[0].Hand = []card{archery}
	testApply(t, &g, 0, move{Action: "play", CardID: archery.ID})
	if g.PendingKind != "fenwei" {
		t.Fatalf("群体锦囊应先询问奋威，当前为 %s", g.PendingKind)
	}
	if err := g.apply(1, move{Action: "skill", Skill: "fenwei", Targets: []int{0}}); err == nil {
		t.Fatal("不能选择锦囊的原目标以外的角色")
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: "fenwei", Targets: []int{1, 2}})
	if g.PendingTarget != 3 || g.PendingKind != "archery" {
		t.Fatal("其余目标应继续结算万箭齐发")
	}
	testApply(t, &g, 3, move{Action: "accept"})
	if g.Players[1].HP != g.Players[1].MaxHP || g.Players[2].HP != g.Players[2].MaxHP || g.Players[3].HP != g.Players[3].MaxHP-1 {
		t.Fatal("奋威只应保护选中的目标")
	}
	g.startAreaTrick(0, "archery_attack", []int{1, 2, 3})
	if g.PendingKind == "fenwei" {
		t.Fatal("奋威每局只能发动一次")
	}
}

func TestFenweiKeepsAmazingGracePayment(t *testing.T) {
	g := testRoom("caocao", "ganning")
	trick := testCard("amazing_grace", heart, 3)
	first, second := testCard("slash", spade, 3), testCard("jink", heart, 2)
	g.Players[0].Hand, g.Deck = []card{trick}, []card{second, first}
	testApply(t, &g, 0, move{Action: "play", CardID: trick.ID})
	testApply(t, &g, 1, move{Action: "skill", Skill: "fenwei", Targets: []int{0}})
	if g.PendingKind != "grace" || g.PendingTarget != 1 || len(g.Discard) != 0 {
		t.Fatal("奋威只应跳过选中角色，锦囊仍在结算")
	}
	testApply(t, &g, 1, move{Action: "grace", CardID: first.ID})
	if g.Pending || !slices.Contains(g.Discard, trick) || !slices.Contains(g.Discard, second) || len(g.Discard) != 2 {
		t.Fatalf("选牌结束后应弃置原锦囊及未选牌: %v", g.Discard)
	}
	take := slices.IndexFunc(g.CombatEvents, func(e combatEvent) bool { return e.Type == "take" && e.Against == "amazing_grace" })
	clear := slices.IndexFunc(g.CombatEvents, func(e combatEvent) bool { return e.Type == "grace-clear" })
	if take < 0 || clear <= take || g.CombatEvents[clear].Count != 1 {
		t.Fatal("跳过一名角色时，应在其他角色选牌完成后广播弃置剩余一张")
	}
}

func TestTianyiSlashResolvesTwoTargetsInOrder(t *testing.T) {
	g := teamRoom("taishici", "luxun", "sunquan", "caocao")
	high := testCard("jink", spade, 13)
	low := testCard("jink", diamond, 2)
	slash := testCard("slash", heart, 10)
	jink := testCard("jink", club, 8)
	g.Players[0].Hand = []card{high, slash}
	g.Players[2].Hand = []card{low}
	testApply(t, &g, 0, move{Action: "skill", Skill: "tianyi", CardIDs: []int{high.ID}, Target: 2})
	g.Players[2].Hand = []card{jink}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Targets: []int{2, 3}})
	testApply(t, &g, 2, move{Action: "play", CardID: jink.ID})
	if g.PendingKind != "strike" || g.PendingTarget != 3 || g.Players[0].SlashUsed != 1 {
		t.Fatal("第一名目标出闪后应继续结算同一张杀的第二目标")
	}
	testApply(t, &g, 3, move{Action: "accept"})
	if g.Players[2].HP != g.Players[2].MaxHP || g.Players[3].HP != g.Players[3].MaxHP-1 {
		t.Fatal("两名目标应独立结算闪与伤害")
	}
}

func TestRendeTransfersWithoutDuplicatingCards(t *testing.T) {
	g := testRoom("liubei", "caocao")
	gifts := []card{testCard("jink", diamond, 2), testCard("slash", spade, 7), testCard("peach", heart, 3)}
	g.Players[0].HP = 1
	g.Players[0].Hand = slices.Clone(gifts)
	for _, gift := range gifts {
		testApply(t, &g, 0, move{Action: "skill", Skill: "rende", Target: 1, CardIDs: []int{gift.ID}})
	}
	if len(g.Players[0].Hand) != 0 || len(g.Players[1].Hand) != 3 || len(g.Discard) != 0 || g.Players[0].HP != 2 {
		t.Fatal("仁德应转移原牌，并仅在本阶段累计第二张时回复一次")
	}
}

func TestFanjianDiscardChoiceIncludesEquipment(t *testing.T) {
	g := testRoom("zhouyu", "sunquan")
	gift := testCard("slash", spade, 7)
	weapon := testCard("blade", spade, 5)
	g.Players[0].Hand = []card{gift}
	g.Players[1].Weapon = &weapon
	testApply(t, &g, 0, move{Action: "skill", Skill: "fanjian", Choice: spade, Target: 1, CardIDs: []int{gift.ID}})
	if g.PendingKind != "fanjian" || g.PendingTarget != 1 || len(g.Players[1].Hand) != 1 {
		t.Fatal("交牌后应等待目标选择")
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: "fanjian", Choice: "discard-suit"})
	if g.Pending || len(g.Players[1].Hand) != 0 || g.Players[1].Weapon != nil || len(g.Discard) != 2 ||
		g.Players[1].HP != g.Players[1].MaxHP {
		t.Fatal("展示分支应弃置目标手牌与装备区里的同花色牌")
	}
}

func TestLiyuEquipmentLetsVictimChooseDuelTarget(t *testing.T) {
	g := teamRoom("lvbu", "luxun", "sunquan", "caocao")
	slash := testCard("slash", spade, 7)
	weapon := testCard("blade", spade, 5)
	g.Players[0].Hand = []card{slash}
	spear := testCard("spear", spade, 12)
	g.Players[0].Weapon = &spear
	g.Players[2].Weapon = &weapon
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 2})
	testApply(t, &g, 2, move{Action: "accept"})
	testApply(t, &g, 0, move{Action: "skill", Skill: "liyu", Choice: "blade"})
	if g.PendingKind != "liyu-duel" || g.PendingTarget != 2 || g.Players[2].Weapon != nil || len(g.Players[0].Hand) != 1 {
		t.Fatal("获得装备后应由受伤角色指定决斗对象")
	}
	testApply(t, &g, 2, move{Action: "skill", Skill: "liyu", Choice: "duel", Target: 3})
	if g.PendingKind != "duel" || g.PendingSource != 0 || g.PendingTarget != 3 || g.PendingGuard != 2 {
		t.Fatal("应由吕布发起决斗并处理无双")
	}
}

func TestQingjianGiftsDifferentTypesAndExpires(t *testing.T) {
	g := teamRoom("caocao", "jiangwei", "xiahoudun", "sunquan")
	drawn := testCard("jink", diamond, 2)
	blade := testCard("blade", spade, 5)
	g.Players[2].Weapon = &blade
	g.Deck = []card{drawn}
	g.draw(2, 1)
	g.offerQingjian()
	if g.PendingKind != "qingjian" || g.PendingTarget != 2 {
		t.Fatal("摸牌阶段外获得牌后应询问清俭")
	}
	testApply(t, &g, 2, move{Action: "skill", Skill: "qingjian", Target: 3, CardIDs: []int{drawn.ID, blade.ID}})
	if len(g.Players[3].Hand) != 2 || len(g.Discard) != 0 || g.Players[2].Weapon != nil || g.handLimitFor(0) != g.Players[0].HP+2 {
		t.Fatal("转移基本牌和装备后，当前回合手牌上限应加 2")
	}
	g.receiveCards(2, testCard("jink", club, 8))
	g.offerQingjian()
	if g.Pending {
		t.Fatal("清俭每回合只能发动一次")
	}
	g.startTurn(2)
	if g.QingjianBonus != 0 || g.Pending {
		t.Fatal("手牌上限加成应跨回合清除，正常摸牌无需询问清俭")
	}
}

func TestGongxinRevealsOnlyForOwnerAndMayReturnHeart(t *testing.T) {
	g := testRoom("lvmeng", "sunquan")
	g.Players[0].AcquiredSkills = []string{"gongxin"}
	peach := testCard("peach", heart, 3)
	jink := testCard("jink", club, 8)
	g.Players[1].Hand = []card{peach, jink}
	testApply(t, &g, 0, move{Action: "skill", Skill: "gongxin", Target: 1})
	if len(g.view(0).RevealedHand) != 2 || len(g.view(1).RevealedHand) != 0 {
		t.Fatal("仅发动者可看到攻心查看的原手牌")
	}
	var top string
	for _, choice := range g.skillActions(0) {
		if len(choice.Choice) > 4 && choice.Choice[:4] == "top:" {
			top = choice.Choice
		}
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "gongxin", Choice: top})
	if g.Pending || len(g.Players[1].Hand) != 1 || len(g.Deck) != 1 || g.Deck[0].ID != peach.ID {
		t.Fatal("攻心应移走所选红桃并放到牌堆顶")
	}
}

func TestFangquanExtraTurnReturnsToNormalOrder(t *testing.T) {
	g := teamRoom("liushan", "caocao", "sunquan", "lvbu")
	cost := testCard("jink", diamond, 2)
	g.Players[0].Hand = []card{cost}
	normalNext := g.nextSeat(0)
	testApply(t, &g, 0, move{Action: "skill", Skill: "fangquan", Target: 3, CardIDs: []int{cost.ID}})
	if g.Turn != 3 {
		t.Fatal("指定角色应优先进行额外回合")
	}
	testApply(t, &g, 3, move{Action: "end", DiscardID: g.autoDiscardIDs(3)})
	if g.Turn != normalNext {
		t.Fatal("额外回合结束后应恢复原座次")
	}
}

func TestBotuCountsDiscardedSuitsAndLimitsExtraTurns(t *testing.T) {
	g := testRoom("jie_lvmeng", "zhaoyun")
	g.startTurn(0)
	endWithFourSuits := func() {
		t.Helper()
		g.putInDiscard(testCard("jink", spade, 2), testCard("jink", heart, 3))
		if !g.reshuffleDeck() {
			t.Fatal("弃牌堆应能重洗，之前入弃牌堆的花色仍计入博图")
		}
		g.discardPublic(testCard("slash", club, 4), testCard("jink", diamond, 5))
		testApply(t, &g, 0, move{Action: "end", DiscardID: g.autoDiscardIDs(0)})
		if g.Prompt != nil && g.Prompt.Name == "克己" {
			testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
		}
		// 弃牌阶段被克己跳过后手牌累积，结束阶段可能觉醒勤学。
		if g.Prompt != nil && g.Prompt.Name == "勤学" {
			testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: g.Prompt.Options[0]})
		}
	}
	for i := 1; i <= 2; i++ {
		endWithFourSuits()
		if g.Prompt == nil || g.Prompt.Key != "botu" || !g.Prompt.Skip {
			t.Fatal("本轮次数可用时应询问是否发动博图")
		}
		testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
		if g.Turn != 0 || g.Players[0].Counters["botu-uses"] != i || len(g.TurnDiscardSuits) != 0 {
			t.Fatal("应进入额外回合，保留本轮发动次数并重新统计弃牌花色")
		}
	}
	endWithFourSuits()
	if g.Turn != 1 || g.Pending {
		t.Fatal("两人对局本轮最多发动两次，随后应按原座次交还回合")
	}
	testApply(t, &g, 1, move{Action: "end", DiscardID: g.autoDiscardIDs(1)})
	if g.Turn != 0 || g.Players[0].Counters["botu-uses"] != 0 {
		t.Fatal("普通轮转开启下一轮时应刷新博图次数")
	}
	endWithFourSuits()
	testApply(t, &g, 0, move{Action: "accept"})
	if g.Turn != 1 || g.Players[0].Counters["botu-uses"] != 0 {
		t.Fatal("放弃博图时应按原座次继续，且不消耗次数")
	}
}

func TestTianxiangCanProtectSelfAndChooseAnotherPlayer(t *testing.T) {
	g := teamRoom("caocao", "luxun", "xiaoqiao", "sunquan")
	cost := testCard("jink", spade, 7)
	g.Players[2].Hand = []card{cost}
	g.damage(0, 2, 2, "strike")
	if g.PendingKind != "tianxiang" || g.Players[2].HP != 4 {
		t.Fatal("天香应在原伤害扣血前询问")
	}
	testApply(t, &g, 2, move{Action: "skill", Skill: "tianxiang", Choice: "transfer-life", Target: 3, CardIDs: []int{cost.ID}})
	if g.Pending || g.Players[2].HP != 4 || g.Players[3].HP != 3 ||
		len(g.Players[3].Hand) != 1 || g.Players[3].Hand[0].ID != cost.ID {
		t.Fatal("红颜允许用黑桃支付，被选者失去 1 点体力并获得该牌")
	}
}

func TestLianhuanSwitchesTargetsAndPassesElementalDamage(t *testing.T) {
	g := teamRoom("pangtong", "jiangwei", "sunquan", "lvbu")
	cost := testCard("jink", club, 8)
	g.Players[0].Hand = []card{cost}
	testApply(t, &g, 0, move{Action: "skill", Skill: "lianhuan", Choice: "iron_chain", Targets: []int{0, 2}, CardIDs: []int{cost.ID}})
	if g.Pending || !g.Players[0].Chained || !g.Players[2].Chained || g.Players[1].Chained {
		t.Fatal("连环应只改变所选角色的状态，包括可选的自己")
	}
	g.damage(3, 2, 1, "strike")
	if !g.Players[0].Chained || !g.Players[2].Chained || g.Players[0].HP != 4 {
		t.Fatal("普通伤害不会解除或传导连环")
	}
	g.damage(3, 2, 1, "fire")
	if g.Pending || g.Players[0].Chained || g.Players[2].Chained ||
		g.Players[0].HP != 3 || g.Players[2].HP != 2 || g.Players[1].HP != 4 {
		t.Fatal("火焰伤害应传导给另一名连环角色，并解除双方连环状态")
	}
}

func TestShensuMaySkipThreeDifferentPhaseEntries(t *testing.T) {
	g := testRoom("xiahouyuan", "sunquan")
	weapon := testCard("blade", spade, 5)
	g.Players[0].Weapon = &weapon
	g.Players[0].Delayed = []card{testCard("indulgence", heart, 6)}
	g.Deck = []card{testCard("jink", diamond, 2)}
	g.startTurn(0)
	if g.PendingKind != "shensu-judge" {
		t.Fatal("应在判定阶段开始前询问神速")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "shensu", Choice: "skip-judge", Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.PendingKind != "shensu-play" || len(g.Players[0].Delayed) != 1 || len(g.Deck) != 1 {
		t.Fatal("跳过判定和摸牌后应保留判定牌，并继续询问出牌分支")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "shensu", Choice: "skip-play", Target: 1, CardIDs: []int{weapon.ID}})
	testApply(t, &g, 1, move{Action: "accept"})
	if !g.Players[0].SkipPlay || g.Players[0].Weapon != nil {
		t.Fatal("应该弃置装备并跳过出牌")
	}
	testApply(t, &g, 0, move{Action: "end"})
	testApply(t, &g, 0, move{Action: "skill", Skill: "shensu", Choice: "skip-discard", Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Turn != 1 || !g.Players[0].FaceDown || g.Players[1].HP != 1 {
		t.Fatal("三个阶段的神速应各结算一次杀，末次翻面并转入下家回合")
	}
}

func TestQiaobianSkipsPhasesAndMovesEquipment(t *testing.T) {
	g := teamRoom("zhanghe", "jiangwei", "sunquan", "lvbu")
	cost := []card{testCard("jink", diamond, 2), testCard("slash", spade, 8), testCard("peach", heart, 3), testCard("jink", club, 8)}
	g.Players[0].Hand = slices.Clone(cost)
	g.Players[0].Delayed = []card{testCard("indulgence", heart, 6)}
	g.Players[1].Hand = []card{testCard("jink", heart, 2)}
	g.Players[2].Hand = []card{testCard("slash", spade, 7)}
	weapon := testCard("blade", spade, 5)
	g.Players[1].Weapon = &weapon
	g.Deck = []card{testCard("peach", heart, 4)}
	g.startTurn(0)
	testApply(t, &g, 0, move{Action: "skill", Skill: "qiaobian", Choice: "judge-only", CardIDs: []int{cost[0].ID}})
	if !g.AwaitingDraw || len(g.Players[0].Delayed) != 1 {
		t.Fatal("跳过判定后延时锦囊应留在判定区")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "qiaobian", Choice: "draw", Targets: []int{1, 2}, CardIDs: []int{cost[1].ID}})
	if len(g.Deck) != 1 || len(g.Players[1].Hand) != 0 || len(g.Players[2].Hand) != 0 || g.PendingKind != "qiaobian-play" {
		t.Fatal("巧变应跳过正常摸牌，且仅获得两名目标的手牌")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "qiaobian", Choice: "play-only", CardIDs: []int{cost[2].ID}})
	var option string
	for _, action := range g.skillActions(0) {
		if action.Name == "巧变·移动 乙 的青龙偃月刀" {
			option = action.Choice
		}
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "qiaobian", Choice: option, Target: 2})
	if !g.Players[0].SkipPlay || g.Players[1].Weapon != nil || g.Players[2].Weapon == nil ||
		g.Players[2].Weapon.ID != weapon.ID {
		t.Fatal("巧变应跳过出牌并将装备移到接收者的装备区")
	}
	testApply(t, &g, 0, move{Action: "end"})
	testApply(t, &g, 0, move{Action: "skill", Skill: "qiaobian", Choice: "discard-only", CardIDs: []int{cost[3].ID}})
	if g.Turn == 0 || !g.Players[0].SkipDiscard {
		t.Fatal("跳过弃牌后应结束本回合")
	}
}

func TestJushouWaitsAtEndAndUsesSelectedEquipment(t *testing.T) {
	g := testRoom("caoren", "sunquan")
	weapon := testCard("blade", spade, 5)
	g.Deck = []card{testCard("slash", spade, 7), testCard("jink", diamond, 2), testCard("peach", heart, 3), weapon}
	testApply(t, &g, 0, move{Action: "end"})
	if g.PendingKind != "jushou-offer" || g.Players[0].FaceDown {
		t.Fatal("结束阶段需要先询问据守")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "jushou"})
	if g.PendingKind != "jushou-pick" || !g.Players[0].FaceDown || len(g.Players[0].Hand) != 4 {
		t.Fatal("发动后应翻面摸四张牌，再选牌")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "jushou", Choice: "pick-card", CardIDs: []int{weapon.ID}})
	if g.Turn != 1 || len(g.Players[0].Hand) != 3 || g.Players[0].Weapon == nil ||
		g.Players[0].Weapon.ID != weapon.ID || len(g.Discard) != 0 {
		t.Fatal("选中的装备应直接装备并结束回合")
	}
}

func TestYingziDrawsExtraAndRaisesHandLimit(t *testing.T) {
	g := testRoom("zhouyu", "caocao")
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
	if g.PendingKind != "strike" || len(g.Deck) != 1 {
		t.Fatal("八阵应等被杀者选择后再判定")
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: "bazhen"})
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
	if err := g2.apply(1, move{Action: "skill", Skill: "bazhen"}); err == nil {
		t.Fatal("青釭剑的杀不能发动八阵")
	}
	testApply(t, &g2, 1, move{Action: "accept"})
	if g2.Players[1].HP != 2 {
		t.Fatalf("青釭剑杀应正常造成伤害: %d", g2.Players[1].HP)
	}
}

func TestEightDiagramAllowsHandJinkAfterBlackJudgment(t *testing.T) {
	g := testRoom("caoren", "caocao")
	armor := testCard("eight_diagram", club, 2)
	slash := testCard("slash", spade, 7)
	jink := testCard("jink", heart, 2)
	g.Players[1].Armor, g.Players[1].Hand = &armor, []card{jink}
	g.Players[0].Hand = []card{slash}
	g.Deck = []card{testCard("peach", heart, 3), testCard("slash", club, 2)}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID})
	testApply(t, &g, 1, move{Action: "skill", Skill: "eight_diagram"})
	if g.PendingKind != "strike" || len(g.Deck) != 1 || !g.canPlay(1, jink) {
		t.Fatalf("黑色判定后应继续等待手牌闪: %+v", g.currentSpec())
	}
	if err := g.apply(1, move{Action: "skill", Skill: "eight_diagram"}); err == nil {
		t.Fatal("同一张闪不能重复判定")
	}
	testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
	if g.Pending || g.Players[1].HP != 4 {
		t.Fatalf("手牌闪应抵消原来的杀: %+v", g.currentSpec())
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
	testApply(t, &g, 0, move{Action: "skill", Skill: "area-pick", Choice: strconv.Itoa(g.Players[1].Armor.ID)})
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
	g := testRoom("caocao", "dengai")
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

func TestZhaoyunVariants(t *testing.T) {
	classic, jie, sp := roleByID("zhaoyun"), roleByID("jie_zhaoyun"), roleByID("sp_zhaoyun")
	if classic == nil || len(classic.Skills) != 1 || classic.Skills[0].ID != "longdan" {
		t.Fatalf("赵云应只有龙胆: %+v", classic)
	}
	if jie == nil || jie.Pack != "jie" || len(jie.Skills) != 2 || jie.Skills[0].ID != "yajiao_jie" || jie.Skills[1].ID != "longdan_jie" {
		t.Fatalf("界赵云应为界限突破包的涯角+龙胆: %+v", jie)
	}
	if sp == nil || sp.Pack != "sp" || sp.Kingdom != "qun" || sp.HP != 3 || len(sp.Skills) != 2 || sp.Skills[1].ID != "sp_chongzhen" {
		t.Fatalf("SP赵云应为 SP 包群势力 3 体力、龙胆+冲阵: %+v", sp)
	}
}

func TestChongzhenStealsOnLongdan(t *testing.T) {
	g := testRoom("sp_zhaoyun", "caocao")
	g.Turn = 0
	g.Players[0].Hand = []card{testCard("jink", heart, 5)}
	g.Players[1].Hand = []card{testCard("slash", spade, 7), testCard("peach", heart, 2)}
	g.Deck = []card{testCard("jink", club, 3)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "longdan", Choice: "slash", CardIDs: []int{g.Players[0].Hand[0].ID}, Target: 1})
	if g.Prompt == nil || g.Prompt.Key != "sp_chongzhen" {
		t.Fatalf("发动龙胆后应询问冲阵: %+v", g.Prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if len(g.Players[0].Hand) != 1 || len(g.Players[1].Hand) != 1 {
		t.Fatalf("冲阵应从对手处获得一张手牌: 我方 %d 张，对方 %d 张", len(g.Players[0].Hand), len(g.Players[1].Hand))
	}
}

func TestXunxunTakesTwoOfTopFour(t *testing.T) {
	g := testRoom("lidian", "caocao")
	g.Turn = 0
	g.AwaitingDraw = true
	g.DrawCount = 2
	g.Deck = []card{
		testCard("jink", club, 2), testCard("slash", spade, 7),
		testCard("peach", heart, 3), testCard("peach", diamond, 4),
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "xunxun", Choice: "draw"})
	if len(g.Players[0].Hand) != 2 || g.Players[0].Hand[0].Kind != "peach" || g.Players[0].Hand[1].Kind != "peach" {
		t.Fatalf("恂恂应获得牌堆顶四张中的两张桃: %+v", g.Players[0].Hand)
	}
	if len(g.Deck) != 2 || g.Deck[len(g.Deck)-1].Kind != "slash" {
		t.Fatalf("其余两张应保持顺序置于牌堆底: %+v", g.Deck)
	}
	if g.AwaitingDraw {
		t.Fatal("发动恂恂后不应再处于摸牌阶段")
	}
}

func TestWangxiBothDrawOnDamage(t *testing.T) {
	g := testRoom("lidian", "zhangliao")
	g.Turn = 0
	g.Deck = []card{testCard("slash", spade, 7), testCard("jink", club, 2)}
	g.Players[0].Hand = []card{testCard("slash", spade, 9)}
	g.Players[1].Hand = nil
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if len(g.Players[0].Hand) != 1 || len(g.Players[1].Hand) != 1 {
		t.Fatalf("忘隙应让双方各摸一张牌: 我方 %d 张，对方 %d 张", len(g.Players[0].Hand), len(g.Players[1].Hand))
	}
}

func TestYaowuRewardsRedSlashSource(t *testing.T) {
	g := testRoom("caocao", "huaxiong")
	g.Turn = 0
	g.Players[0].HP = 2
	g.Deck = []card{testCard("jink", club, 2)}
	g.Players[0].Hand = []card{testCard("slash", heart, 9)}
	g.Players[1].Hand = nil
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[0].HP != 3 {
		t.Fatalf("耀武应让已受伤的伤害来源回复 1 点体力: %d", g.Players[0].HP)
	}
}

func TestQiaomengTakesHorseFromTarget(t *testing.T) {
	g := testRoom("gongsunzan", "caocao")
	g.Turn = 0
	horse := testCard("chitu", heart, 5)
	g.Players[1].HorseMinus = &horse
	g.Deck = []card{testCard("jink", club, 2)}
	g.Players[0].Hand = []card{testCard("slash", spade, 9)}
	g.Players[1].Hand = nil
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HorseMinus != nil {
		t.Fatal("趫猛应弃置目标装备区的坐骑")
	}
	if len(g.Players[0].Hand) != 1 || g.Players[0].Hand[0].ID != horse.ID {
		t.Fatalf("被弃置的坐骑应由公孙瓒获得: %+v", g.Players[0].Hand)
	}
}

func TestYicongAdjustsDistance(t *testing.T) {
	g := testRoom("gongsunzan", "caocao")
	if got := g.distance(0, 1); got != 1 {
		t.Fatalf("体力大于 2 时义从应把距离减到 1: %d", got)
	}
	g.Players[0].HP = 2
	if got := g.distance(1, 0); got != 2 {
		t.Fatalf("体力不大于 2 时其他角色与公孙瓒的距离应为 2: %d", got)
	}
}

func TestChongzhenOnLongdanResponse(t *testing.T) {
	g := testRoom("caocao", "sp_zhaoyun")
	g.Turn = 0
	g.Deck = []card{testCard("jink", club, 3)}
	g.Players[0].Hand = []card{testCard("slash", spade, 9), testCard("peach", heart, 2)}
	g.Players[1].Hand = []card{testCard("slash", diamond, 5)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID, Target: 1})
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if g.Prompt == nil || g.Prompt.Key != "sp_chongzhen" {
		t.Fatalf("用杀当闪响应时应询问冲阵: %+v", g.Prompt)
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind})
	if len(g.Players[1].Hand) != 1 || g.Players[1].Hand[0].Kind != "peach" {
		t.Fatalf("用杀当闪响应时冲阵应获得对方一张手牌: %+v", g.Players[1].Hand)
	}
	if len(g.Players[0].Hand) != 0 {
		t.Fatalf("曹操应失去一张手牌: %+v", g.Players[0].Hand)
	}
	if g.Players[1].HP != 3 {
		t.Fatalf("杀应被闪抵消: %d", g.Players[1].HP)
	}
}
