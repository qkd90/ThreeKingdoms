package main

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var testCardID = 500

func testCard(kind, suit string, rank int) card {
	testCardID++
	return card{ID: testCardID, Kind: kind, Suit: suit, Rank: rank}
}

func testRoom(firstRole, secondRole string) room {
	g := room{Version: roomVersion, Phase: playing, Turn: 0, TurnNumber: 2}
	for i, roleID := range []string{firstRole, secondRole} {
		p := &g.Players[i]
		p.Name = []string{"甲", "乙"}[i]
		p.Role = roleID
		p.HP, p.MaxHP = 4, 4
		if role := roleByID(roleID); role != nil {
			p.HP, p.MaxHP = role.HP, role.HP
		}
	}
	return g
}

func testApply(t *testing.T, g *room, seat int, action move) {
	t.Helper()
	if err := g.apply(seat, action); err != nil {
		t.Fatalf("执行 %+v 失败: %v", action, err)
	}
}

func TestCombatDrawAndConvertedResponseViews(t *testing.T) {
	g := testRoom("caocao", "zhenji")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	black := testCard("ex_nihilo", spade, 7)
	g.Deck = []card{black}
	g.draw(1, 2)
	attack := testCard("slash", diamond, 8)
	g.Players[0].Hand = []card{attack}
	testApply(t, &g, 0, move{Action: "play", CardID: attack.ID})
	testApply(t, &g, 1, move{Action: "play", CardID: black.ID})
	if len(g.Log) == 0 || g.Log[0] != "甄姬 从牌堆摸了 1 张牌" ||
		!slices.Contains(g.Log, "曹操 对 甄姬 使用「杀」方块8") ||
		!slices.Contains(g.Log, "甄姬 以「倾国」 打出 「闪」（原牌 「无中生有」黑桃7），响应「杀」（曹操）") {
		t.Fatalf("战报应先只记摸牌张数，再展示公开的出牌和响应: %v", g.Log)
	}
	for seat := range 2 {
		events := g.view(seat).CombatEvents
		if len(events) != 3 {
			t.Fatalf("应按顺序收到摸牌、杀和闪: %+v", events)
		}
		draw, play, reply := events[0], events[1], events[2]
		if draw.Type != "draw" || draw.Count != 1 || draw.Source != -1 || draw.Target != 1^seat ||
			draw.Card != "" || len(draw.Cards) != 0 || draw.Suit != "" || draw.Rank != 0 {
			t.Fatalf("摸牌应只公开实际张数及席位: %+v", draw)
		}
		if draw.DurationMS < 1600 {
			t.Fatalf("应给牌堆飞牌和张数提示留出展示时间: %+v", draw)
		}
		if play.Card != "slash" || play.Source != 0^seat || play.Target != 1^seat || play.DurationMS <= draw.DurationMS || play.VoiceRole != "" || play.VoiceGender != "male" {
			t.Fatalf("杀应显示牌名、席位及出牌停留时间，并使用出牌者的男声: %+v", play)
		}
		if !reply.Response || reply.Card != "jink" || reply.Skill != "qingguo" || reply.Against != "slash" || reply.Source != 1^seat || reply.Target != 0^seat || reply.VoiceRole != "zhenji" || reply.VoiceGender != "female" {
			t.Fatalf("应展示倾国转化后的闪及其响应对象，并保留响应者的性别: %+v", reply)
		}
		if want := []combatCardFace{{Kind: "ex_nihilo", Suit: spade, Rank: 7}}; !slices.Equal(reply.Cards, want) {
			t.Fatalf("倾国应公开实际打出的无中生有牌面: %+v", reply)
		}
	}
}

func TestBattleLogUsesGeneralsForSkillsAndJudgments(t *testing.T) {
	g := teamRoom("manchong", "jie_simayi", "sunquan", "jie_zhangliao")
	for i := range g.seatCount() {
		g.Players[i].ID = int64(i + 1)
	}
	for _, seat := range []int{1, 3} {
		g.Players[seat].ID, g.Players[seat].Name = computerID, computerName
	}
	g.Phase = choosing
	g.record("电脑已入席")
	g.startGame()
	attack := testCard("slash", diamond, 8)
	g.Players[0].Hand = []card{attack, testCard("peach", heart, 3)}
	g.Deck = []card{testCard("jink", diamond, 9)}
	testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Prompt == nil || g.Prompt.Name != "反馈" {
		t.Fatalf("受到伤害后应询问界反馈: %+v", g.Prompt)
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, Choice: jieAlignHandOption})
	if _, ok := g.judge(3, "none"); !ok {
		t.Fatal("界张辽应能完成判定")
	}
	log := g.view(0).Log
	for _, line := range []string{
		"满宠 对 界司马懿 使用「杀」方块8",
		"界司马懿 发动「反馈」，获得 满宠 一张牌",
		"界张辽 的判定牌为 方块9",
	} {
		if !slices.Contains(log, line) {
			t.Fatalf("战报缺少 %q，实际 %v", line, log)
		}
	}
	if slices.ContainsFunc(log, func(line string) bool { return strings.Contains(line, "电脑") }) {
		t.Fatalf("两名同名电脑应各用自己的武将名，实际 %v", log)
	}
}

func TestCombatVoicesUseSkillOwnerAndDefeatedRole(t *testing.T) {
	g := testRoom("sunquan", "zhenji")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	cost := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{cost}
	g.Deck = []card{testCard("jink", heart, 2)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "zhiheng", CardIDs: []int{cost.ID}})
	g.eliminate(0, 1)
	// 即使座位后来换将，已经公开的事件也保留原武将的语音。
	g.Players[1].Role = "caocao"
	for seat := range 2 {
		var voiced []combatEvent
		for _, event := range g.view(seat).CombatEvents {
			if event.VoiceRole != "" {
				voiced = append(voiced, event)
			}
		}
		if len(voiced) != 2 || voiced[0].Type != "skill" || voiced[0].Skill != "zhiheng" || voiced[0].VoiceRole != "sunquan" ||
			voiced[1].Type != "defeat" || voiced[1].Target != 1^seat || voiced[1].VoiceRole != "zhenji" {
			t.Fatalf("应各播放一次制衡和甄姬阵亡语音: %+v", voiced)
		}
	}
}

func TestCombatVoicesFollowActiveIncarnation(t *testing.T) {
	g := testRoom("caocao", "jie_zuoci")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	g.Players[1].IncarnationRole, g.Players[1].IncarnationSkill = "jie_zhenji", "qingguo"
	attack := testCard("slash", diamond, 8)
	black := testCard("ex_nihilo", spade, 7)
	g.Players[0].Hand, g.Players[1].Hand = []card{attack}, []card{black}
	testApply(t, &g, 0, move{Action: "play", CardID: attack.ID})
	testApply(t, &g, 1, move{Action: "play", CardID: black.ID})
	g.Players[1].IncarnationRole, g.Players[1].IncarnationSkill = "caocao", "jianxiong"
	if reply := g.view(0).CombatEvents[1]; reply.VoiceRole != "jie_zhenji" || reply.VoiceGender != "female" {
		t.Fatalf("响应语音应保留出牌时的化身武将和性别: %+v", reply)
	}
}

func TestCombatVoicesFollowAssessmentAndHedao(t *testing.T) {
	g := testRoom("xushao", "nanhualaoxian")
	g.Assessed = []assessedSkill{{Owner: 0, Holder: 0, Skill: "zhiheng"}}
	g.Players[0].AcquiredSkills = []string{"zhiheng"}
	material := testCard("slash", spade, 7)
	g.Players[0].Hand, g.Deck = []card{material}, []card{testCard("jink", heart, 6)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "zhiheng", CardIDs: []int{material.ID}})
	if !slices.ContainsFunc(g.CombatEvents, func(event combatEvent) bool {
		return event.Type == "skill" && event.Skill == "zhiheng" && event.Source == 0 && event.VoiceRole == "sunquan"
	}) {
		t.Fatal("许劭发动评鉴获得的制衡时应播放孙权的原声")
	}
	for range 2 {
		g.Players[1].HP = 0
		peach := testCard("peach", heart, 4)
		g.Players[1].Hand = []card{peach}
		g.setPending(pendingState{Kind: "dying", Source: 0, Target: 1, Aim: 1})
		testApply(t, &g, 1, move{Action: "play", CardID: peach.ID})
	}
	if events := slices.DeleteFunc(slices.Clone(g.CombatEvents), func(event combatEvent) bool { return event.Skill != "hedao" }); len(events) != 1 || events[0].Type != "skill" || events[0].Source != 1 || events[0].VoiceRole != "nanhualaoxian" {
		t.Fatalf("首次救回才应在南华老仙处播放合道的技能语音: %+v", events)
	}
}

func TestStandardDeckComposition(t *testing.T) {
	if len(standardDeck) != 108 {
		t.Fatalf("标准牌堆为 %d 张，期望 108", len(standardDeck))
	}
	counts := map[string]int{}
	for _, entry := range standardDeck {
		counts[entry.kind]++
		if cardByID(entry.kind).ID != entry.kind {
			t.Fatalf("牌堆引用了未收录的牌: %s", entry.kind)
		}
	}
	want := map[string]int{
		"slash": 30, "jink": 15, "peach": 8,
		"duel": 3, "ex_nihilo": 4, "snatch": 5, "dismantlement": 6,
		"collateral": 2, "nullification": 4, "amazing_grace": 2, "god_salvation": 1,
		"savage_assault": 3, "archery_attack": 1, "indulgence": 3, "lightning": 2,
		"crossbow": 2, "eight_diagram": 2, "ice_sword": 1, "renwang_shield": 1,
	}
	for kind, expected := range want {
		if counts[kind] != expected {
			t.Errorf("%s 数量为 %d，期望 %d", kind, counts[kind], expected)
		}
	}
}

func TestFreePlayAndSlashLimit(t *testing.T) {
	g := testRoom("caoren", "caoren")
	g.Players[0].Hand = []card{
		testCard("slash", spade, 7),
		testCard("slash", spade, 8),
		testCard("ex_nihilo", heart, 7),
		testCard("ex_nihilo", heart, 8),
	}
	g.Deck = []card{
		testCard("slash", club, 2), testCard("slash", club, 3),
		testCard("slash", club, 4), testCard("slash", club, 5),
	}
	findKind := func(kind string) int {
		for _, c := range g.Players[0].Hand {
			if c.Kind == kind {
				return c.ID
			}
		}
		return 0
	}
	// 无中生有可以连续使用，不再受军令限制。
	testApply(t, &g, 0, move{Action: "play", CardID: findKind("ex_nihilo")})
	testApply(t, &g, 0, move{Action: "play", CardID: findKind("ex_nihilo")})
	if g.Pending && g.PendingKind != "strike" {
		t.Fatalf("连续使用无中生有不应产生其他响应: %+v", g)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: findKind("slash")})
	if !g.Pending || g.PendingKind != "strike" {
		t.Fatalf("杀没有进入响应: %+v", g)
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 3 {
		t.Fatalf("杀没有造成伤害: %d", g.Players[1].HP)
	}
	// 同一回合第二次使用杀应被拒绝（除非咆哮/连弩）。
	g.Players[0].Hand = append(g.Players[0].Hand, testCard("slash", spade, 9))
	if err := g.apply(0, move{Action: "play", CardID: g.Players[0].Hand[len(g.Players[0].Hand)-1].ID}); err == nil {
		t.Fatal("杀每回合限一次")
	}
}

func TestDrawTricksCannotRecycleTheirOwnCards(t *testing.T) {
	t.Run("无中生有", func(t *testing.T) {
		g := testRoom("caoren", "caoren")
		trick, draw := testCard("ex_nihilo", heart, 7), testCard("jink", diamond, 2)
		g.Players[0].Hand, g.Discard = []card{trick}, []card{draw}
		testApply(t, &g, 0, move{Action: "play", CardID: trick.ID})
		if g.Pending || !slices.Equal(g.Players[0].Hand, []card{draw}) || !slices.Equal(g.Discard, []card{trick}) {
			t.Fatalf("无中生有应只摸到可重洗的牌，结算完才弃置自身: 手牌=%v 弃牌=%v", g.Players[0].Hand, g.Discard)
		}
	})
	t.Run("五谷丰登", func(t *testing.T) {
		g := testRoom("caoren", "caoren")
		trick, draw := testCard("amazing_grace", heart, 3), testCard("jink", diamond, 2)
		g.Players[0].Hand, g.Discard = []card{trick}, []card{draw}
		testApply(t, &g, 0, move{Action: "play", CardID: trick.ID})
		if g.PendingKind != "grace" || !slices.Equal(g.GracePool, []card{draw}) {
			t.Fatalf("五谷丰登只应亮出可重洗的牌: %v", g.GracePool)
		}
		testApply(t, &g, 0, move{Action: "accept"})
		if g.Pending || !slices.Equal(g.Discard, []card{trick}) {
			t.Fatalf("最后一张亮牌被选走后应结束结算并弃置五谷丰登: 弃牌=%v", g.Discard)
		}
	})
	t.Run("奇策", func(t *testing.T) {
		g := testRoom("xunyou", "caoren")
		a, b := testCard("slash", spade, 6), testCard("jink", club, 6)
		g.Players[0].Hand = []card{a, b}
		testApply(t, &g, 0, move{Action: "skill", Skill: "qice", Choice: "ex_nihilo"})
		if g.Pending || len(g.Players[0].Hand) != 0 || !slices.Equal(g.Discard, []card{a, b}) {
			t.Fatalf("奇策转化所用实体牌应在结算后弃置: 手牌=%v 弃牌=%v", g.Players[0].Hand, g.Discard)
		}
	})
	t.Run("蛊惑", func(t *testing.T) {
		g := testRoom("yuji", "caoren")
		c := testCard("slash", heart, 7)
		g.Players[0].Hand = []card{c}
		testApply(t, &g, 0, move{Action: "skill", Skill: "guhuo", Choice: "ex_nihilo", CardIDs: []int{c.ID}})
		testApply(t, &g, 1, move{Action: "accept"})
		if g.Pending || len(g.Players[0].Hand) != 0 || !slices.Equal(g.Discard, []card{c}) || len(g.PublicDiscards) != 0 {
			t.Fatalf("未质疑的蛊惑牌应在结算后不公开地进入弃牌堆: 手牌=%v 弃牌=%v", g.Players[0].Hand, g.Discard)
		}
	})
}

func TestActiveAnalepticAffectsOnlyNextSlash(t *testing.T) {
	g := testRoom("zhangfei", "caoren")
	wine, spare := testCard("analeptic", club, 3), testCard("analeptic", spade, 9)
	first, second := testCard("fire_slash", heart, 4), testCard("slash", club, 7)
	g.Players[0].Hand = []card{wine, first, second, spare}
	if !g.view(0).Hand[0].Playable {
		t.Fatal("出牌阶段应可主动饮酒")
	}
	testApply(t, &g, 0, move{Action: "play", CardID: wine.ID})
	if !g.view(0).You.Drunk || !slices.Contains(g.Discard, wine) {
		t.Fatal("主动饮酒应消耗实体牌并进入待加伤状态")
	}
	testApply(t, &g, 0, move{Action: "play", CardID: first.ID})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 2 || g.view(0).You.Drunk {
		t.Fatal("饮酒后的第一张火杀应造成两点伤害并消耗加成")
	}
	if h := g.view(0).Hand[1]; h.Playable || h.BlockedReason == "" {
		t.Fatal("本回合再次饮酒应被限制并提示原因")
	}
	if err := g.apply(0, move{Action: "play", CardID: spare.ID}); err == nil || !slices.Contains(g.Players[0].Hand, spare) {
		t.Fatal("再次饮酒失败时应保留手牌")
	}
	testApply(t, &g, 0, move{Action: "play", CardID: second.ID})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 1 {
		t.Fatal("同回合后续的杀应恢复为一点基础伤害")
	}
}

func TestCaishiHealingExplainsWhyAnalepticIsBlocked(t *testing.T) {
	g := testRoom("xinxianying", "caoren")
	g.Players[0].HP--
	wine := testCard("analeptic", club, 3)
	g.Players[0].Hand = []card{wine}
	g.beginDrawStage(0)
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "回复体力"})
	if g.AwaitingDraw {
		testApply(t, &g, 0, move{Action: "draw"})
	}
	if h := g.view(0).Hand[0]; h.Playable || h.BlockedReason != "才识回复体力后，本回合不能对自己使用牌" {
		t.Fatalf("应告知才识回血限制主动用酒: %+v", h)
	}
}

func TestZhugeliannuAndPaoxiaoUnlimitedSlash(t *testing.T) {
	g := testRoom("zhangfei", "caoren")
	g.Players[0].Hand = []card{
		testCard("slash", spade, 7),
		testCard("slash", spade, 8),
		testCard("slash", spade, 9),
	}
	for i := 0; i < 3; i++ {
		testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
		testApply(t, &g, 1, move{Action: "accept"})
	}
	if g.Players[1].HP != 1 {
		t.Fatalf("咆哮应允许连续使用杀: HP=%d", g.Players[1].HP)
	}
}

func TestWeaponRangeAndDistance(t *testing.T) {
	g := teamTestRoom()
	slash := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash, testCard("slash", spade, 8)}
	// 四席均存活时，对座距离为 2，未装备武器时无法攻击对座。
	if target, err := g.cardTarget(0, slash, 2); err != nil || target == 2 {
		t.Fatalf("攻击范围不足时不应能指定座次 2: %d %v", target, err)
	}
	g.Players[0].Weapon = &card{ID: 900, Kind: "blade", Suit: spade, Rank: 5}
	if g.attackRange(0) != 3 || g.distance(0, 2) != 2 {
		t.Fatalf("武器范围或距离计算错误: range=%d dist=%d", g.attackRange(0), g.distance(0, 2))
	}
	if target, err := g.cardTarget(0, slash, 2); err != nil || target != 2 {
		t.Fatalf("长武器应能攻击距离 2 的目标: %d %v", target, err)
	}
	if err := g.apply(0, move{Action: "play", CardID: slash.ID, Target: 2}); err != nil {
		t.Fatalf("长武器应能攻击距离 2 的目标: %v", err)
	}
}

func TestNullifyChainCancelsAndRestores(t *testing.T) {
	g := testRoom("caoren", "caoren")
	trick := testCard("ex_nihilo", heart, 7)
	g.Players[0].Hand = []card{trick}
	g.Players[1].Hand = []card{testCard("nullification", spade, 11), testCard("nullification", club, 12)}
	g.Deck = []card{testCard("slash", spade, 1), testCard("slash", spade, 2)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	if !g.Pending || g.PendingKind != "nullify" || g.PendingTarget != 1 {
		t.Fatalf("对手持有无懈可击时应进入无懈窗口: %+v", g)
	}
	if len(g.Discard) != 0 {
		t.Fatal("等待无懈响应时，无中生有应留在结算区")
	}
	state, err := json.Marshal(&g)
	if err != nil {
		t.Fatal(err)
	}
	g = room{}
	if err := json.Unmarshal(state, &g); err != nil {
		t.Fatal(err)
	}
	normalizeRoom(&g)
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	// 使用者没有无懈可击，无中生有被抵消，不摸牌。
	if g.Pending || len(g.Players[0].Hand) != 0 {
		t.Fatalf("无懈可击应抵消无中生有: pending=%v hand=%d", g.Pending, len(g.Players[0].Hand))
	}
	if len(g.Discard) != 2 || !slices.Contains(g.Discard, trick) {
		t.Fatalf("恢复后，抵消的无中生有应随无懈一并进入弃牌堆: %v", g.Discard)
	}
}

func TestNullifyCanUseAndCounterFromOtherSeats(t *testing.T) {
	g := teamTestRoom()
	trick := testCard("ex_nihilo", heart, 7)
	counter := testCard("nullification", spade, 11)
	answer := testCard("nullification", club, 12)
	g.Players[0].Hand = []card{trick}
	g.Players[1].Hand = []card{answer}
	g.Players[3].Hand = []card{counter}
	g.Deck = []card{testCard("slash", spade, 7), testCard("jink", heart, 2)}
	testApply(t, &g, 0, move{Action: "play", CardID: trick.ID})
	if g.PendingTarget != 1 {
		t.Fatalf("上家以外的持牌角色也应可无懈: %d", g.PendingTarget)
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if !g.Pending || g.PendingTarget != 3 || g.PendingAim != 0 {
		t.Fatal("一名角色放弃后应询问下一名持有无懈的角色")
	}
	testApply(t, &g, 3, move{Action: "play", CardID: counter.ID})
	if !g.Pending || g.PendingTarget != 1 || g.PendingSource != 0 || !g.view(1).PendingTrickBlocked {
		t.Fatal("新的无懈应开启一轮反无懈，保留原锦囊的来源")
	}
	testApply(t, &g, 1, move{Action: "play", CardID: answer.ID})
	if g.Pending || len(g.Players[0].Hand) != 2 {
		t.Fatal("两张无懈相互抵消后应由原使用者摸牌")
	}
}

func TestFireAttackWaitsForChosenRevealAndDiscard(t *testing.T) {
	g := teamRoom("guanyu", "xiaoqiao", "zhangfei", "zhaoyun")
	attack, first := testCard("fire_attack", heart, 2), testCard("slash", heart, 4)
	chosen, other := testCard("peach", heart, 12), testCard("jink", diamond, 8)
	shown, hidden := testCard("jink", spade, 7), testCard("duel", club, 1)
	equip := testCard("crossbow", heart, 1)
	g.Players[0].Hand, g.Players[0].Weapon = []card{attack, first, chosen, other}, &equip
	g.Players[1].Hand = []card{hidden, shown}
	hp := g.Players[1].HP
	testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 1})
	if g.Prompt == nil || g.Prompt.Key != fireAttackShow || g.PendingTarget != 1 || g.Players[1].HP != hp {
		t.Fatal("火攻生效后应等待被指定的角色选择手牌")
	}
	if err := g.apply(1, move{Action: "accept"}); err == nil {
		t.Fatal("目标必须选择一张手牌展示")
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{shown.ID}})
	if !slices.Equal(g.Players[0].Hand, []card{first, chosen, other}) || !slices.Equal(g.Players[1].Hand, []card{hidden, shown}) || g.Players[1].HP != hp {
		t.Fatal("展示只公开牌面，使用者确认弃置之前不得移除手牌或扣血")
	}
	for _, seat := range []int{0, 2} {
		view := g.view(seat)
		if view.Responding != (seat == 0) {
			t.Fatal("只有火攻使用者可以选择弃牌")
		}
		if seat == 0 && (len(view.Skills) != 1 || !slices.Equal(view.Skills[0].AllowedCards, []int{first.ID, chosen.ID})) {
			t.Fatalf("红颜将亮出的黑桃按红桃匹配，只能选两张红桃手牌：%+v", view.Skills)
		}
		last := view.CombatEvents[len(view.CombatEvents)-1]
		if last.Type != "reveal" || last.Source != 1 || last.Suit != heart || last.Rank != shown.Rank || last.Card != shown.Kind {
			t.Fatalf("公开事件应显示实际展示的牌和结算花色：%+v", last)
		}
	}
	state, err := json.Marshal(&g)
	if err != nil {
		t.Fatal(err)
	}
	g = room{}
	if err := json.Unmarshal(state, &g); err != nil {
		t.Fatal(err)
	}
	normalizeRoom(&g)
	for _, id := range []int{other.ID, equip.ID, shown.ID} {
		if err := g.apply(0, move{Action: "skill", Skill: promptKind, CardIDs: []int{id}}); err == nil || g.Players[1].HP != hp {
			t.Fatalf("不能弃置非同花色牌、装备区的牌或其他人的手牌：%d", id)
		}
	}
	before := len(g.CombatEvents)
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: []int{chosen.ID}})
	if g.PendingKind == "tianxiang" {
		testApply(t, &g, 1, move{Action: "accept"})
	}
	if g.Pending || !slices.Equal(g.Players[0].Hand, []card{first, other}) || g.Players[1].HP != hp-1 || !slices.Contains(g.Discard, chosen) {
		t.Fatalf("应弃置玩家选中的第二张红桃牌，再对原目标造成 1 点伤害：待响应=%s，目标体力=%d，剩余手牌数=%d", g.PendingKind, g.Players[1].HP, len(g.Players[0].Hand))
	}
	effects := g.CombatEvents[before:]
	discard := slices.IndexFunc(effects, func(e combatEvent) bool {
		return e.Type == "discard" && e.Source == 0 && slices.Contains(e.Cards, combatCardFace{Kind: chosen.Kind, Suit: heart, Rank: chosen.Rank})
	})
	damage := slices.IndexFunc(effects, func(e combatEvent) bool {
		return e.Type == "damage" && e.Source == 0 && e.Target == 1 && e.Card == "fire"
	})
	if discard < 0 || damage <= discard {
		t.Fatalf("弃牌效果应先于对目标造成的火焰伤害：%+v", effects)
	}
}

func TestFireAttackEndsWithoutPayment(t *testing.T) {
	for _, tc := range []struct {
		name string
		suit string
	}{
		{"没有同花色", diamond},
		{"主动放弃", heart},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := testRoom("guanyu", "zhangfei")
			attack, kept := testCard("fire_attack", heart, 2), testCard("slash", tc.suit, 8)
			shown := testCard("jink", heart, 3)
			g.Players[0].Hand, g.Players[1].Hand = []card{attack, kept}, []card{shown}
			hp := g.Players[1].HP
			testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 1})
			testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{shown.ID}})
			if tc.suit == heart {
				if g.Prompt == nil || g.Prompt.Key != fireAttackDiscard || !g.Prompt.Skip {
					t.Fatal("有同花色时可以自行选择放弃")
				}
				testApply(t, &g, 0, move{Action: "accept"})
			}
			if g.Pending || g.LastDamageCard != nil || g.Players[1].HP != hp || !slices.Equal(g.Players[0].Hand, []card{kept}) {
				t.Fatal("未弃置同花色手牌时应继续出牌阶段，保留手牌且不造成伤害")
			}
		})
	}
}

func TestHuojiCanBeNullifiedBeforeFireAttackReveal(t *testing.T) {
	g := testRoom("wolong", "zhangfei")
	material, kept := testCard("jink", heart, 2), testCard("slash", diamond, 8)
	counter := testCard("nullification", spade, 11)
	g.Players[0].Hand, g.Players[1].Hand = []card{material, kept}, []card{counter}
	hp := g.Players[1].HP
	testApply(t, &g, 0, move{Action: "skill", Skill: "huoji", CardIDs: []int{material.ID}, Target: 1})
	if g.PendingKind != "nullify" || g.PendingDeclared != "fire_attack" || g.PendingTarget != 1 {
		t.Fatal("火计转化的火攻也应先进入无懈询问")
	}
	testApply(t, &g, 1, move{Action: "play", CardID: counter.ID})
	if g.Pending || g.Players[1].HP != hp || !slices.Equal(g.Players[0].Hand, []card{kept}) ||
		slices.ContainsFunc(g.CombatEvents, func(e combatEvent) bool { return e.Type == "reveal" }) {
		t.Fatal("火攻被无懈后不展示手牌，也不弃置其他牌或造成伤害")
	}
}

func TestGroupNullifySkipLastsOnlyForThisCard(t *testing.T) {
	g := teamRoom("caoren", "zhangfei", "caoren", "zhangfei")
	savage, nextSavage := testCard("savage_assault", spade, 7), testCard("savage_assault", club, 7)
	kept := testCard("nullification", spade, 11)
	used, later := testCard("nullification", club, 12), testCard("nullification", heart, 13)
	g.Players[0].Hand = []card{savage, nextSavage}
	g.Players[1].Hand = []card{kept}
	g.Players[2].Hand = []card{used, later}
	testApply(t, &g, 0, move{Action: "play", CardID: savage.ID})
	if !g.view(1).CanSkipGroupNullify || g.view(2).CanSkipGroupNullify {
		t.Fatal("跳过按钮只应显示给当前被询问的玩家")
	}
	if err := g.apply(2, move{Action: "skip-trick-nullify"}); err == nil {
		t.Fatal("未被询问的玩家不能代替当前响应者放弃无懈")
	}
	testApply(t, &g, 1, move{Action: "skip-trick-nullify"})
	state, err := json.Marshal(&g)
	if err != nil {
		t.Fatal(err)
	}
	var restored room
	if err := json.Unmarshal(state, &restored); err != nil {
		t.Fatal(err)
	}
	normalizeRoom(&restored)
	if restored.PendingKind != "nullify" || restored.PendingTarget != 2 || restored.PendingAim != 1 {
		t.Fatalf("另一名玩家重连后仍可响应当前目标: %+v", restored.currentSpec())
	}
	if restored.view(1).CanSkipGroupNullify || !restored.view(2).CanSkipGroupNullify {
		t.Fatal("放弃后应轮到其他玩家选择是否跳过")
	}
	testApply(t, &restored, 2, move{Action: "play", CardID: used.ID})
	if restored.PendingKind != "nullify" || restored.PendingTarget != 2 || restored.PendingAim != 2 {
		t.Fatalf("应跳过已选择本轮放弃的玩家，直接询问下一目标: %+v", restored.currentSpec())
	}
	testApply(t, &restored, 2, move{Action: "accept"})
	testApply(t, &restored, 2, move{Action: "accept"})
	if restored.PendingKind != "nullify" || restored.PendingTarget != 2 || restored.PendingAim != 3 {
		t.Fatalf("只放弃一次的玩家应继续收到询问: %+v", restored.currentSpec())
	}
	testApply(t, &restored, 2, move{Action: "accept"})
	testApply(t, &restored, 3, move{Action: "accept"})
	if restored.Pending || !slices.Equal(restored.Players[1].Hand, []card{kept}) || restored.Players[1].HP != 4 {
		t.Fatal("选择本轮不使用无懈不应消耗手牌，另一玩家仍能抵消当前目标")
	}
	testApply(t, &restored, 0, move{Action: "play", CardID: nextSavage.ID})
	if restored.PendingKind != "nullify" || restored.PendingTarget != 1 || restored.PendingAim != 1 {
		t.Fatalf("同回合再使用一张同名锦囊时，应重新询问已放弃的玩家: %+v", restored.currentSpec())
	}
}

func TestSingleTargetTrickRejectsGroupNullifySkip(t *testing.T) {
	g := testRoom("caoren", "zhangfei")
	duel, guard := testCard("duel", spade, 1), testCard("nullification", club, 12)
	g.Players[0].Hand, g.Players[1].Hand = []card{duel}, []card{guard}
	testApply(t, &g, 0, move{Action: "play", CardID: duel.ID, Target: 1})
	if err := g.apply(1, move{Action: "skip-trick-nullify"}); err == nil || g.view(1).CanSkipGroupNullify ||
		g.PendingKind != "nullify" || g.PendingTarget != 1 {
		t.Fatal("单体锦囊应保留原无懈询问")
	}
	testApply(t, &g, 1, move{Action: "play", CardID: guard.ID})
	if g.Pending || g.Players[1].HP != g.Players[1].MaxHP {
		t.Fatal("无效操作后仍应能用无懈抵消决斗")
	}
}

func TestDelayedNullifyAtJudgment(t *testing.T) {
	g := teamTestRoom()
	delay := testCard("indulgence", spade, 6)
	counter := testCard("nullification", spade, 11)
	firstDraw := testCard("slash", spade, 7)
	secondDraw := testCard("jink", heart, 2)
	g.Players[0].Hand = []card{delay}
	g.Players[3].Hand = []card{counter}
	g.Deck = []card{secondDraw, firstDraw}
	testApply(t, &g, 0, move{Action: "play", CardID: delay.ID, Target: 2})
	if g.Pending || !g.Players[2].hasDelayed("indulgence") {
		t.Fatal("放置延时锦囊时应直接进入判定区")
	}
	g.startTurn(2)
	if !g.Pending || g.PendingTarget != 3 || g.PendingAim != 2 || len(g.Deck) != 2 {
		t.Fatal("判定前应允许队友对延时锦囊使用无懈")
	}
	testApply(t, &g, 3, move{Action: "play", CardID: counter.ID})
	if g.Pending || g.Players[2].SkipPlay || !slices.Equal(g.Players[2].Hand, []card{firstDraw, secondDraw}) || !slices.Contains(g.Discard, delay) {
		t.Fatal("抵消乐不思蜀后应正常摸牌、出牌，且不能消耗判定牌")
	}
}

func TestNullifiedLightningPassesWithoutJudgingAgain(t *testing.T) {
	g := testRoom("sunquan", "caocao")
	lightning := testCard("lightning", spade, 1)
	otherLightning := testCard("lightning", heart, 12)
	counter := testCard("nullification", spade, 11)
	draw := testCard("slash", spade, 7)
	g.Players[0].Delayed = []card{lightning}
	g.Players[1].Delayed = []card{otherLightning}
	g.Players[0].Hand = []card{counter}
	g.Deck = []card{testCard("jink", heart, 2), draw}
	g.startTurn(0)
	testApply(t, &g, 0, move{Action: "play", CardID: counter.ID})
	if !slices.Equal(g.Players[0].Delayed, []card{lightning}) || !slices.Equal(g.Players[1].Delayed, []card{otherLightning}) ||
		g.Players[0].HP != 4 || !slices.Contains(g.Players[0].Hand, draw) {
		t.Fatal("闪电应跳过同名牌，回到原席也不能重复执行该阶段")
	}
}

func TestConvertedDelayedCardsResolveAndKeepPhysicalIdentity(t *testing.T) {
	for _, tc := range []struct{ role, skill, choice, delay, kind, suit string }{
		{"daqiao", "guose", "indulgence", "indulgence", "slash", diamond},
		{"xuhuang", "duanliang", "", "supply_shortage", "eight_diagram", club},
	} {
		t.Run(tc.skill, func(t *testing.T) {
			g := testRoom(tc.role, "zhaoyun")
			printed := testCard(tc.kind, tc.suit, 6)
			duplicate := testCard(tc.kind, tc.suit, 7)
			g.Players[0].Hand = []card{printed, duplicate}
			g.Deck = []card{testCard("peach", heart, 3), testCard("jink", diamond, 2), testCard("slash", spade, 7)}
			testApply(t, &g, 0, move{Action: "skill", Skill: tc.skill, Choice: tc.choice, CardIDs: []int{printed.ID}, Target: 1})
			if !g.Players[1].hasDelayed(tc.delay) || !slices.Equal(g.view(1).You.Delayed, []string{tc.delay}) {
				t.Fatal("转化牌应按延时锦囊显示")
			}
			if err := g.apply(0, move{Action: "skill", Skill: tc.skill, Choice: tc.choice, CardIDs: []int{duplicate.ID}, Target: 1}); err == nil || len(g.Players[0].Hand) != 1 {
				t.Fatal("同名延时锦囊应在扣除实体牌前被拒绝")
			}
			g.startTurn(1)
			if len(g.Players[1].Delayed) != 0 || !slices.Contains(g.Discard, printed) ||
				tc.delay == "indulgence" && !g.Players[1].SkipPlay || tc.delay == "supply_shortage" && len(g.Players[1].Hand) != 0 {
				t.Fatal("转化牌应结算判定，离开判定区后恢复实体牌")
			}
		})
	}
}

func TestDyingNeedsPeach(t *testing.T) {
	g := testRoom("caoren", "caoren")
	g.Players[1].HP = 1
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	g.Players[1].Hand = []card{testCard("peach", heart, 3)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	testApply(t, &g, 1, move{Action: "accept"})
	if !g.Pending || g.PendingKind != "dying" || g.PendingTarget != 1 {
		t.Fatalf("体力归零后应进入濒死求桃: %+v", g)
	}
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if g.Pending || g.Players[1].Dead || g.Players[1].HP != 1 {
		t.Fatalf("桃应救回濒死角色: %+v", g.Players[1])
	}

	g2 := testRoom("caoren", "caoren")
	g2.Players[1].HP = 1
	g2.Players[0].Hand = []card{testCard("slash", spade, 7)}
	g2.Players[1].Hand = []card{testCard("peach", heart, 4)}
	testApply(t, &g2, 0, move{Action: "play", CardID: g2.Players[0].Hand[0].ID})
	testApply(t, &g2, 1, move{Action: "accept"})
	if !g2.Pending || g2.PendingKind != "dying" {
		t.Fatalf("有桃时应进入濒死求桃: %+v", g2)
	}
	testApply(t, &g2, 1, move{Action: "accept"})
	if !g2.Pending || g2.PendingKind != "dying" || g2.PendingTarget != 0 || g2.PendingAim != 1 {
		t.Fatalf("濒死者放弃后应询问其他角色: %+v", g2.currentSpec())
	}
	testApply(t, &g2, 0, move{Action: "accept"})
	if g2.Phase != finished || !g2.Players[1].Dead {
		t.Fatalf("无人救援应阵亡: phase=%s dead=%v", g2.Phase, g2.Players[1].Dead)
	}
}

func TestTeammateCanSaveDyingAlly(t *testing.T) {
	g := teamRoom("caocao", "zhangliao", "lvbu", "diaochan")
	g.Players[1].HP = 1
	slash := testCard("slash", spade, 7)
	peach := testCard("peach", heart, 3)
	g.Players[0].Hand = []card{slash, peach}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	for range 6 {
		if !g.Pending || g.PendingKind != "dying" || g.PendingTarget == 0 {
			break
		}
		testApply(t, &g, g.PendingTarget, move{Action: "accept"})
	}
	if !g.Pending || g.PendingTarget != 0 || g.PendingAim != 1 {
		t.Fatalf("应轮到队友响应: %+v", g.currentSpec())
	}
	testApply(t, &g, 0, move{Action: "play", CardID: peach.ID})
	if g.Players[1].Dead || g.Players[1].HP != 1 || g.Pending {
		t.Fatalf("队友的桃应救回濒死角色: %+v", g.Players[1])
	}
}

func TestDyingResolvesBeforeDamageSkills(t *testing.T) {
	t.Run("遗计等待救活并在重连后继续", func(t *testing.T) {
		g := teamRoom("guojia", "caoren", "caoren", "caoren")
		g.Turn, g.Players[0].HP = 3, 1
		first, second := testCard("peach", heart, 3), testCard("peach", heart, 4)
		g.Players[1].Hand = []card{first, second}
		g.Deck = []card{testCard("jink", club, 2), testCard("slash", spade, 3), testCard("duel", diamond, 4), testCard("peach", heart, 5)}
		g.startPending("savage", 3, 0, 2)
		g.PendingQueue = []pendingState{{Kind: "savage", Source: 3, Target: 2, Aim: 2, Damage: 1, Guard: 1}}
		testApply(t, &g, 0, move{Action: "accept"})
		if g.PendingKind != "dying" || g.Players[0].HP != -1 || len(g.Players[0].Hand) != 0 || len(g.Deck) != 4 {
			t.Fatal("濒死时不应摸遗计牌，包括牌堆顶可能用于救援的桃")
		}
		testApply(t, &g, 0, move{Action: "accept"})
		testApply(t, &g, 1, move{Action: "play", CardID: first.ID})
		if g.PendingKind != "dying" || g.Players[0].HP != 0 || len(g.Players[0].Hand) != 0 {
			t.Fatal("第一张桃只回到 0 点，必须继续救援")
		}
		data, err := json.Marshal(&g)
		if err != nil {
			t.Fatal(err)
		}
		var restored room
		if err := json.Unmarshal(data, &restored); err != nil {
			t.Fatal(err)
		}
		normalizeRoom(&restored)
		testApply(t, &restored, 1, move{Action: "play", CardID: second.ID})
		if restored.Players[0].HP != 1 || len(restored.Players[0].Hand) != 4 || restored.PendingKind != "savage" || restored.PendingTarget != 2 {
			t.Fatalf("救活后应按伤害点数摸牌，再结算下一席：%+v", restored.currentSpec())
		}
		heal := slices.IndexFunc(restored.CombatEvents, func(e combatEvent) bool { return e.Type == "heal" && e.HP != nil && *e.HP == 1 })
		draw := slices.IndexFunc(restored.CombatEvents, func(e combatEvent) bool { return e.Type == "draw" && e.Target == 0 })
		if heal < 0 || draw <= heal {
			t.Fatal("牌桌应先播放恢复到 1 点体力，再播放摸牌")
		}
	})

	t.Run("救援失败不结算阵亡者的遗计", func(t *testing.T) {
		g := teamRoom("guojia", "caoren", "caoren", "caoren")
		g.Turn, g.Players[0].HP = 3, 1
		g.Players[1].Hand = []card{testCard("peach", heart, 3)}
		g.Deck = []card{testCard("slash", spade, 9), testCard("peach", heart, 5)}
		g.damage(3, 0, 1, "savage")
		for seat := range 4 {
			testApply(t, &g, seat, move{Action: "accept"})
		}
		if !g.Players[0].Dead || g.Phase != playing || len(g.Deck) != 2 || g.Pending {
			t.Fatal("救援失败后应阵亡，牌堆保留，队友继续游戏")
		}
	})

	t.Run("奸雄在获救后取得原伤害牌", func(t *testing.T) {
		g := testRoom("caoren", "caocao")
		g.Players[1].HP = 1
		slash, peach := testCard("slash", spade, 7), testCard("peach", heart, 3)
		g.Players[0].Hand, g.Players[1].Hand = []card{slash}, []card{peach}
		testApply(t, &g, 0, move{Action: "play", CardID: slash.ID})
		testApply(t, &g, 1, move{Action: "accept"})
		if !slices.Equal(g.Players[1].Hand, []card{peach}) {
			t.Fatal("濒死时不可提前获得伤害牌")
		}
		testApply(t, &g, 1, move{Action: "play", CardID: peach.ID})
		if !slices.Equal(g.Players[1].Hand, []card{slash}) || slices.Contains(g.Discard, slash) {
			t.Fatal("救活后奸雄应从弃牌堆取得原伤害牌")
		}
	})

	t.Run("刚烈造成新的濒死时先救援", func(t *testing.T) {
		g := teamRoom("xiahoudun", "caoren", "caoren", "caoren")
		g.Turn, g.Players[0].HP, g.Players[3].HP = 3, 1, 1
		g.Players[0].AcquiredSkills = []string{"yiji"}
		first, second := testCard("peach", heart, 3), testCard("peach", heart, 4)
		g.Players[1].Hand = []card{first, second}
		g.Deck = []card{testCard("slash", club, 2), testCard("jink", spade, 3), testCard("duel", heart, 4)}
		g.damage(3, 0, 1, "strike")
		testApply(t, &g, 0, move{Action: "accept"})
		testApply(t, &g, 1, move{Action: "play", CardID: first.ID})
		if g.PendingKind != "dying" || g.PendingAim != 3 || len(g.Players[0].Hand) != 0 || len(g.Deck) != 2 {
			t.Fatal("刚烈导致另一角色濒死时，应暂停还未结算的受伤后技能")
		}
		for _, seat := range []int{3, 0} {
			testApply(t, &g, seat, move{Action: "accept"})
		}
		testApply(t, &g, 1, move{Action: "play", CardID: second.ID})
		if g.PendingKind != "qingjian" || g.Players[3].HP != 1 || len(g.Players[0].Hand) != 2 || len(g.Deck) != 0 {
			t.Fatalf("反伤救援结束后应继续剩余技能，刚烈不可再次判定：体力=%d，手牌=%d，牌堆=%d，响应=%q，战报=%v",
				g.Players[3].HP, len(g.Players[0].Hand), len(g.Deck), g.PendingKind, g.Log)
		}
	})

	t.Run("诈降在失去体力并救活后才摸牌", func(t *testing.T) {
		g := testRoom("huanggai", "caoren")
		g.Players[0].HP = 1
		cost, wine := testCard("jink", diamond, 2), testCard("analeptic", spade, 3)
		g.Players[0].Hand = []card{cost, wine}
		g.Deck = []card{testCard("jink", heart, 2), testCard("slash", club, 2), testCard("peach", heart, 3)}
		testApply(t, &g, 0, move{Action: "skill", Skill: "kurou", CardIDs: []int{cost.ID}})
		if g.PendingKind != "dying" || g.Players[0].Zhaxiang || len(g.Players[0].Hand) != 1 || len(g.Deck) != 3 {
			t.Fatal("苦肉应先打开酒的救援窗口，诈降牌暂留在牌堆")
		}
		testApply(t, &g, 0, move{Action: "play", CardID: wine.ID})
		if g.Pending || g.Players[0].HP != 1 || !g.Players[0].Zhaxiang || len(g.Players[0].Hand) != 3 {
			t.Fatal("自救结束后应结算诈降并摸三张")
		}
	})
}

func TestDelayedIndulgenceSkipsPlayPhase(t *testing.T) {
	g := testRoom("caoren", "caoren")
	g.Turn = 0
	g.Players[1].Delayed = []card{testCard("indulgence", spade, 6)}
	// 判定牌为方块（非红桃），乐不思蜀生效。
	g.Deck = []card{testCard("slash", spade, 1), testCard("jink", diamond, 2)}
	g.startTurn(1)
	if !g.Players[1].SkipPlay {
		t.Fatalf("乐不思蜀应跳过出牌阶段: %+v", g.Players[1])
	}
	if g.AwaitingDraw || g.Players[1].SkipDraw {
		t.Fatal("乐不思蜀不应影响摸牌")
	}
}

func TestJuedouAlternatesSlash(t *testing.T) {
	g := testRoom("caoren", "caoren")
	g.Players[0].Hand = []card{testCard("duel", spade, 1)}
	g.Players[1].Hand = []card{testCard("slash", club, 2), testCard("slash", club, 3)}
	g.Players[0].Hand = append(g.Players[0].Hand, testCard("slash", spade, 4))
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	if !g.Pending || g.PendingKind != "duel" || g.PendingTarget != 1 {
		t.Fatalf("决斗应由目标先响应: %+v", g)
	}
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if g.PendingTarget != 0 || g.PendingKind != "duel" {
		t.Fatalf("决斗应轮换到使用者响应: %+v", g)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[len(g.Players[0].Hand)-1].ID})
	testApply(t, &g, 1, move{Action: "play", CardID: g.Players[1].Hand[0].ID})
	if !g.Pending || g.PendingTarget != 0 {
		t.Fatalf("再次轮换错误: %+v", g)
	}
	testApply(t, &g, 0, move{Action: "accept"})
	if g.Players[0].HP != 3 || g.Players[1].HP != 4 {
		t.Fatalf("决斗未打出杀的一方应受伤: %d/%d", g.Players[0].HP, g.Players[1].HP)
	}
}

func TestNormalizeLegacyRoomResetsToChoosing(t *testing.T) {
	legacy := room{Phase: playing, Players: [seatLimit]player{{ID: 1, Name: "甲", Role: "warden", HP: 5}, {ID: -1, Name: "电脑对手"}}}
	normalizeRoom(&legacy)
	if legacy.Version != roomVersion {
		t.Fatal("旧牌局未标记版本")
	}
	if legacy.Phase != choosing {
		t.Fatalf("双方席位齐全的旧牌局应重置为选将: %s", legacy.Phase)
	}
	if legacy.Players[0].Role != "" || len(legacy.Players[0].Hand) != 0 {
		t.Fatal("旧牌局应清空选将与手牌")
	}
}

func TestDealChoicesTenPerSeat(t *testing.T) {
	g := room{Version: roomVersion, Phase: choosing, Players: [seatLimit]player{{ID: 1, Name: "甲"}, {ID: -1, Name: "电脑对手"}}}
	g.dealChoices()
	if len(g.Choices[0]) != 10 || len(g.Choices[1]) != 10 {
		t.Fatalf("每人应分发 10 名候选: %+v", g.Choices)
	}
	seen := map[string]bool{}
	for _, id := range append(append([]string{}, g.Choices[0]...), g.Choices[1]...) {
		key := draftHeroKey(id)
		if seen[key] {
			t.Fatalf("候选武将重复: %s", id)
		}
		seen[key] = true
	}
	var outsider string
	for i := range roles {
		if !seen[draftHeroKey(roles[i].ID)] {
			outsider = roles[i].ID
			break
		}
	}
	if outsider == "" {
		t.Fatal("找不到候选之外的武将")
	}
	if err := g.apply(0, move{Action: "choose", Role: outsider}); err == nil {
		t.Fatal("候选之外的武将不应能被选择")
	}
	if err := g.apply(0, move{Action: "choose", Role: g.Choices[0][0]}); err != nil {
		t.Fatalf("候选武将选择失败: %v", err)
	}
}

func TestDraftHeroVariants(t *testing.T) {
	for _, variant := range []struct {
		id    string
		hp    int
		skill string
	}{
		{"jie_zhaoyun", 4, "yajiao_jie"},
		{"sp_zhaoyun", 3, "sp_chongzhen"},
	} {
		t.Run(variant.id, func(t *testing.T) {
			g := room{Version: roomVersion, Phase: choosing, Players: [seatLimit]player{{ID: 1}, {ID: 2}},
				Choices: [seatLimit][]string{{"zhaoyun"}, {"caocao"}}}
			if options := g.view(0).ChoiceVariants["zhaoyun"]; !slices.Equal(options, []string{"jie_zhaoyun", "sp_zhaoyun"}) {
				t.Fatalf("赵云的可切换版本为 %v", options)
			}
			if len(g.view(1).ChoiceVariants["zhaoyun"]) != 0 || g.apply(1, move{Action: "choose", Role: variant.id}) == nil {
				t.Fatal("其他席位不应看到或锁定本席的候选版本")
			}
			g.DisabledHeroes = []string{variant.id}
			if slices.Contains(g.view(0).ChoiceVariants["zhaoyun"], variant.id) || g.apply(0, move{Action: "choose", Role: variant.id}) == nil {
				t.Fatal("已停用的版本不应出现在候选中或接受锁定")
			}
			g.DisabledHeroes = nil
			if err := g.apply(0, move{Action: "choose", Role: variant.id}); err != nil {
				t.Fatal(err)
			}
			chosen := g.view(0).You
			if chosen.Role != variant.id || chosen.HP != variant.hp || chosen.MaxHP != variant.hp || !g.hasSkill(0, variant.skill) {
				t.Fatalf("应使用所选版本的体力和技能: %+v", chosen)
			}
		})
	}
	legacy := room{Version: roomVersion, Phase: choosing, Players: [seatLimit]player{{ID: 1}, {ID: 2}},
		Choices: [seatLimit][]string{{"zhaoyun"}, {"sp_zhaoyun"}}}
	if options := legacy.view(0).ChoiceVariants["zhaoyun"]; !slices.Equal(options, []string{"jie_zhaoyun"}) {
		t.Fatalf("已独立发给另一席的 SP 版应保留在该席: %v", options)
	}
	if legacy.apply(0, move{Action: "choose", Role: "sp_zhaoyun"}) == nil {
		t.Fatal("不应允许从另一席的旧候选抢选 SP 版")
	}
	if err := legacy.apply(1, move{Action: "choose", Role: "sp_zhaoyun"}); err != nil {
		t.Fatalf("旧候选的持有席仍应能锁定 SP 版: %v", err)
	}
}

func TestDraftLvmengCanSwitchToJieLvmeng(t *testing.T) {
	g := room{Version: roomVersion, Phase: choosing, Players: [seatLimit]player{{ID: 1}, {ID: 2}},
		Choices: [seatLimit][]string{{"lvmeng"}, {"caocao"}}}
	if got := g.view(0).ChoiceVariants["lvmeng"]; !slices.Equal(got, []string{"jie_lvmeng"}) {
		t.Fatalf("吕蒙应能切换到界吕蒙，实际为 %v", got)
	}
	if g.apply(0, move{Action: "choose", Role: "sp_lvmeng"}) == nil {
		t.Fatal("武将库中没有的版本不能用来锁定")
	}
	testApply(t, &g, 0, move{Action: "choose", Role: "jie_lvmeng"})
	if g.Players[0].Role != "jie_lvmeng" || !g.hasSkill(0, "botu") {
		t.Fatal("锁定后应采用界吕蒙的武将与技能")
	}
}

func TestOnlyCrossbowGrantsUnlimitedSlash(t *testing.T) {
	g := testRoom("caoren", "caoren")
	axe := testCard("axe", diamond, 5)
	g.Players[0].Weapon = &axe
	g.Players[0].Hand = []card{testCard("slash", spade, 7), testCard("slash", spade, 8)}
	g.Deck = []card{testCard("jink", club, 2), testCard("jink", club, 3)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if err := g.apply(0, move{Action: "play", CardID: g.Players[0].Hand[0].ID, Target: 1}); err == nil {
		t.Fatal("装备其他武器时杀仍应每回合限一次")
	}
	crossbow := testCard("crossbow", club, 1)
	g.Players[0].Weapon = &crossbow
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[1].HP != 2 {
		t.Fatalf("诸葛连弩应允许继续使用杀: %d", g.Players[1].HP)
	}
}

func teamRoom(roles ...string) room {
	g := room{Version: roomVersion, Phase: playing, Turn: 0, TurnNumber: 2, TwoVTwo: true}
	for i, id := range roles {
		p := &g.Players[i]
		p.Name = []string{"甲", "乙", "丙", "丁"}[i]
		p.Role = id
		p.HP, p.MaxHP = 4, 4
	}
	return g
}

func TestIncarnationViewShowsSkillsOnlyToOwner(t *testing.T) {
	g := teamRoom("zuoci", "caocao", "guojia", "zhaoyun")
	for i := range g.seatCount() {
		g.Players[i].ID = int64(i + 1)
	}
	p := &g.Players[0]
	p.HP, p.MaxHP = 3, 3
	p.IncarnationSkills = []incarnationSkillCard{{Role: "sunquan", Skill: "zhiheng"}, {Role: "pangtong", Skill: "lianhuan"}}
	p.IncarnationSkill = "zhiheng"
	p.AcquiredSkills = []string{"jixi"}
	p.Hand = []card{testCard("slash", spade, 7)}

	owner := g.view(0)
	if owner.Seats[0].IncarnationCount != 2 || len(owner.You.Incarnations) != 2 || owner.You.IncarnationSkill != "zhiheng" {
		t.Fatalf("左慈应看到两张化身和当前继承技能: %+v", owner.You)
	}
	for i, want := range []string{"zhiheng", "lianhuan"} {
		entry := owner.You.Incarnations[i]
		if entry.Role != p.IncarnationSkills[i].Role || len(entry.Skills) != 1 || entry.Skills[0].ID != want || entry.Choice == "" {
			t.Fatalf("每项化身应列出一项技能和它的来源: %+v", entry)
		}
	}
	for _, id := range []string{"huashen", "xinsheng", "zhiheng", "jixi"} {
		if !slices.ContainsFunc(owner.You.Skills, func(skill skillInfo) bool { return skill.ID == id }) {
			t.Errorf("技能栏缺少 %s: %+v", id, owner.You.Skills)
		}
	}
	for viewer := 1; viewer < g.seatCount(); viewer++ {
		other := g.view(viewer)
		data, err := json.Marshal(other)
		if err != nil || other.Seats[0].IncarnationCount != 2 || strings.Contains(string(data), `"incarnations"`) {
			t.Fatalf("其他席位应看到化身张数，未公开的化身名册应保密: %s (%v)", data, err)
		}
		if !slices.ContainsFunc(other.Seats[0].Skills, func(skill skillInfo) bool { return skill.ID == "zhiheng" }) {
			t.Errorf("其他席位应看到当前继承的制衡: %+v", other.Seats[0].Skills)
		}
	}
	g.damage(1, 0, 1, "skill")
	if g.Prompt == nil || g.Prompt.Key != "xinsheng" || !g.Prompt.Skip || len(p.IncarnationSkills) != 2 {
		t.Fatalf("受到伤害后应先询问是否发动新生: %+v", g.Prompt)
	}
	if err := g.apply(0, move{Action: "skill", Skill: promptKind}); err != nil {
		t.Fatal(err)
	}
	owner = g.view(0)
	if owner.Seats[0].IncarnationCount != 3 || len(owner.You.Incarnations) != 3 {
		t.Fatalf("新生获得化身后应更新标记和列表: %+v", owner.You.Incarnations)
	}
}

func TestRoomViewTracksCurrentHeroSkills(t *testing.T) {
	g := teamRoom("sp_sunshangxiang", "caocao", "guanxingzhangbao", "xuezong")
	for i := range g.seatCount() {
		g.Players[i].ID = int64(i + 1)
	}
	sameSkills := func(got []skillInfo, want ...string) bool {
		return slices.EqualFunc(got, want, func(skill skillInfo, id string) bool { return skill.ID == id })
	}
	if got := g.view(1).Seats[0].Skills; !sameSkills(got, "sp_liangzhu", "sp_fanxiang") {
		t.Fatalf("觉醒前应显示良助和返乡: %+v", got)
	}
	g.Players[0].mark("sp-liangzhu:1", 1)
	g.Players[1].HP = g.Players[1].MaxHP - 1
	g.packAwaken(0)
	for viewer := range g.seatCount() {
		view := g.view(viewer)
		if !sameSkills(view.Seats[0].Skills, "sp_fanxiang", "xiaoji") {
			t.Errorf("席位 %d 应看到觉醒后的返乡和枭姬: %+v", viewer, view.Seats[0].Skills)
		}
		if viewer == 0 && !sameSkills(view.You.Skills, "sp_fanxiang", "xiaoji") {
			t.Errorf("自己的技能栏应更新为返乡和枭姬: %+v", view.You.Skills)
		}
	}
	g.Players[2].mark("fuhun-turn", g.TurnNumber+1)
	if got := g.view(0).Seats[2].Skills; !sameSkills(got, "fuhun", "wusheng", "paoxiao") {
		t.Errorf("父魂生效时应显示武圣和咆哮: %+v", got)
	}
	g.TurnNumber++
	if got := g.view(0).Seats[2].Skills; !sameSkills(got, "fuhun") {
		t.Errorf("父魂结束后应移除临时技能: %+v", got)
	}
	g.Players[3].mark("funan-upgraded", 1)
	if got := g.view(0).Seats[3].Skills; !sameSkills(got, "funan") || got[0].Text == skillCatalog["funan"].Text {
		t.Errorf("复难升级后应显示新效果并移除诫训: %+v", got)
	}
	g.Players[0].Broken = true
	view := g.view(0)
	if view.You.Skills == nil || len(view.You.Skills) != 0 || view.Seats[0].Skills == nil || len(view.Seats[0].Skills) != 0 {
		t.Fatalf("断肠后应返回空技能列表: %+v %+v", view.You.Skills, view.Seats[0].Skills)
	}
	g.Phase = choosing
	if got := g.view(1).Seats[0]; got.Role != "" || got.Skills != nil {
		t.Fatalf("选将期间不应公开对手的技能: role=%s skills=%+v", got.Role, got.Skills)
	}
}

func TestDraftRoleCatalogPreviewsSkillGrants(t *testing.T) {
	catalog := draftRoleCatalog()
	for roleID, want := range map[string][]string{
		"sp_sunshangxiang": {"xiaoji"},
		"jie_dengai":       {"jixi"},
		"jie_pangtong":     {"bazhen", "huoji_jie", "kanpo_jie"},
		"zhouqun":          {"lieshu", "ningwu", "zhouyu_weather", "yanshuang"},
	} {
		at := slices.IndexFunc(catalog, func(role roleInfo) bool { return role.ID == roleID })
		if at < 0 || len(catalog[at].FutureSkills) != 1 {
			t.Fatalf("%s 的选将资料缺少后续技能", roleID)
		}
		preview := catalog[at].FutureSkills[0]
		if preview.Source == "" || preview.When == "" || !slices.EqualFunc(preview.Skills, want, func(skill skillInfo, id string) bool {
			return skill.ID == id && skill.Name != "" && skill.Text != ""
		}) {
			t.Errorf("%s 的后续技能预览不完整: %+v", roleID, preview)
		}
		if role := roleByID(roleID); len(role.FutureSkills) != 0 || len(role.Skills) != len(catalog[at].Skills) {
			t.Errorf("选将预览不应修改 %s 的初始技能", roleID)
		}
	}
}

func TestSnatchCanTargetTeammate(t *testing.T) {
	g := teamRoom("caocao", "zhangliao", "lvbu", "diaochan")
	snatch := testCard("snatch", spade, 3)
	g.Players[0].Hand = []card{snatch}
	g.Players[1].Hand = []card{testCard("peach", heart, 2)}
	if !g.canPlay(0, snatch) {
		t.Fatal("距离 1 且队友有牌时应能使用顺手牵羊")
	}
	target, err := g.cardTarget(0, snatch, 1)
	if err != nil || target != 1 {
		t.Fatalf("应能指定队友为目标: %d %v", target, err)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: snatch.ID, Target: 1})
	testApply(t, &g, 0, move{Action: "skill", Skill: "area-pick", Choice: "hand:1"})
	if len(g.Players[1].Hand) != 0 || len(g.Players[0].Hand) != 1 || g.Players[0].Hand[0].Kind != "peach" {
		t.Fatalf("应获得队友的一张牌: 我方 %+v 队友 %+v", g.Players[0].Hand, g.Players[1].Hand)
	}
}

func TestSnatchAndDismantleReachJudgementArea(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	g.Turn = 0
	indulgence := testCard("indulgence", spade, 6)
	g.Players[1].Delayed = []card{indulgence}
	snatch := testCard("snatch", spade, 3)
	g.Players[0].Hand = []card{snatch}
	if !g.canPlay(0, snatch) {
		t.Fatal("对方只有判定区有牌时也应能使用顺手牵羊")
	}
	testApply(t, &g, 0, move{Action: "play", CardID: snatch.ID, Target: 1})
	testApply(t, &g, 0, move{Action: "skill", Skill: "area-pick", Choice: strconv.Itoa(indulgence.ID)})
	if len(g.Players[1].Delayed) != 0 {
		t.Fatalf("判定区的牌应被牵走: %+v", g.Players[1].Delayed)
	}
	if len(g.Players[0].Hand) != 1 || g.Players[0].Hand[0].ID != indulgence.ID {
		t.Fatalf("牵走的牌应进入手牌: %+v", g.Players[0].Hand)
	}

	lightning := testCard("lightning", spade, 1)
	g.Players[1].Delayed = []card{lightning}
	dismantle := testCard("dismantlement", club, 4)
	g.Players[0].Hand = []card{dismantle}
	testApply(t, &g, 0, move{Action: "play", CardID: dismantle.ID, Target: 1})
	testApply(t, &g, 0, move{Action: "skill", Skill: "area-pick", Choice: strconv.Itoa(lightning.ID)})
	if len(g.Players[1].Delayed) != 0 {
		t.Fatalf("过河拆桥应能弃置判定区的牌: %+v", g.Players[1].Delayed)
	}
	if !slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == lightning.ID }) {
		t.Fatalf("被拆的判定牌应进入弃牌堆: %+v", g.Discard)
	}
}

func TestAreaTrickCanSelectPublicCardWithoutRevealingHand(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	trick := testCard("dismantlement", heart, 12)
	private := testCard("peach", heart, 3)
	weapon := testCard("blade", spade, 5)
	delay := testCard("slash", club, 6)
	delay.DelayedAs = "supply_shortage"
	g.Players[0].Hand = []card{trick}
	g.Players[1].Hand = []card{private}
	g.Players[1].Weapon, g.Players[1].Delayed = &weapon, []card{delay}
	testApply(t, &g, 0, move{Action: "play", CardID: trick.ID, Target: 1})
	view := g.view(0)
	pick := view.AreaPick
	if view.PendingKind != "area-pick" || pick == nil || pick.HandCount != 1 || len(view.RevealedHand) != 0 || g.view(1).AreaPick != nil {
		t.Fatal("只有锦囊使用者能看到选牌窗口和手牌张数")
	}
	if len(pick.Equipment) != 1 || pick.Equipment[0].ID != weapon.ID || len(pick.Delayed) != 1 ||
		pick.Delayed[0].ID != delay.ID || pick.Delayed[0].Kind != "supply_shortage" || pick.Delayed[0].Rank != 6 {
		t.Fatalf("应公开装备与判定牌，并按转化后的名称显示判定牌: %+v", pick)
	}
	if slices.ContainsFunc(view.Skills, func(a skillAction) bool { return a.Choice == strconv.Itoa(private.ID) }) {
		t.Fatal("不能给对方展示手牌实体 ID")
	}
	for _, choice := range []string{strconv.Itoa(private.ID), "hand:0", "hand:2"} {
		if err := g.apply(0, move{Action: "skill", Skill: "area-pick", Choice: choice}); err == nil {
			t.Fatalf("应拒绝无效选牌 %q", choice)
		}
	}
	if err := g.apply(1, move{Action: "skill", Skill: "area-pick", Choice: "hand:1"}); err == nil {
		t.Fatal("被指定者不能代替用牌者选择")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "area-pick", Choice: strconv.Itoa(delay.ID)})
	discarded := slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == delay.ID && c.Kind == "slash" && c.DelayedAs == "" })
	if g.Pending || len(g.Players[1].Delayed) != 0 || !discarded ||
		!slices.Equal(g.Players[1].Hand, []card{private}) || g.Players[1].Weapon == nil {
		t.Fatal("应只弃置玩家指定的判定牌")
	}
}

func TestSnatchChoosesOneFaceDownCardAfterReload(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	trick := testCard("snatch", spade, 3)
	g.Players[0].Hand = []card{trick}
	g.Players[1].Hand = []card{testCard("peach", heart, 3), testCard("jink", club, 4), testCard("slash", spade, 7)}
	testApply(t, &g, 0, move{Action: "play", CardID: trick.ID, Target: 1})
	if view := g.view(0).AreaPick; view == nil || view.HandCount != 3 || len(view.Equipment) != 0 || len(view.Delayed) != 0 {
		t.Fatalf("只有手牌时也应展示每张牌背: %+v", view)
	}
	order := rand.New(rand.NewPCG(g.PendingAreaSeed, 0)).Perm(3)
	want := g.Players[1].Hand[order[1]]
	data, err := json.Marshal(&g)
	if err != nil {
		t.Fatal(err)
	}
	var reloaded room
	if err := json.Unmarshal(data, &reloaded); err != nil {
		t.Fatal(err)
	}
	normalizeRoom(&reloaded)
	testApply(t, &reloaded, 0, move{Action: "skill", Skill: "area-pick", Choice: "hand:2"})
	if reloaded.Pending || len(reloaded.Players[1].Hand) != 2 || !slices.Equal(reloaded.Players[0].Hand, []card{want}) {
		t.Fatal("重连后应取得与所选牌背对应的那张手牌")
	}
	event := reloaded.CombatEvents[len(reloaded.CombatEvents)-1]
	if event.Type != "give" || event.Card != "" || event.Suit != "" || event.Rank != 0 {
		t.Fatalf("顺走的手牌不应在公开战报中亮牌: %+v", event)
	}
	if !slices.Contains(reloaded.Log, "曹操 获得 张辽 的 1 张牌（「顺手牵羊」）") {
		t.Fatalf("暗取手牌的战报应只显示来源、张数和生效牌名: %v", reloaded.Log)
	}
}

func TestCombatEventCarriesSuitAndRank(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	g.Turn = 0
	slash := testCard("slash", heart, 12)
	jink := testCard("jink", diamond, 4)
	g.Players[0].Hand = []card{slash}
	g.Players[1].Hand = []card{jink}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	used := g.CombatEvents[len(g.CombatEvents)-1]
	if used.Card != "slash" || used.Suit != heart || used.Rank != 12 || used.Response {
		t.Fatalf("使用事件应带上花色点数: %+v", used)
	}
	testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
	played := g.CombatEvents[len(g.CombatEvents)-1]
	if played.Card != "jink" || played.Suit != diamond || played.Rank != 4 || !played.Response {
		t.Fatalf("打出事件应带上花色点数: %+v", played)
	}
	if played.Source != 1 || played.Target != 0 {
		t.Fatalf("打出事件应指向出杀的一方: %+v", played)
	}
}

func TestCombatSpearShowsTwoPeachesAsOneSlash(t *testing.T) {
	g := testRoom("caocao", "xuchu")
	weapon := testCard("spear", heart, 12)
	first, second := testCard("peach", heart, 3), testCard("peach", diamond, 12)
	g.Players[0].Weapon, g.Players[0].Hand, g.Players[0].HP = &weapon, []card{first, second}, 2
	testApply(t, &g, 0, move{Action: "skill", Skill: "spear", Choice: "slash", Target: 1, CardIDs: []int{first.ID, second.ID}})
	if !g.Pending || g.PendingKind != "strike" || g.PendingTarget != 1 || g.PendingGuard != 1 || g.Players[0].SlashUsed != 1 {
		t.Fatal("两张手牌应只发起一次杀，询问目标打出一张闪")
	}
	if len(g.Players[0].Hand) != 0 || g.Players[0].HP != 2 || !slices.Equal(g.Discard, []card{first, second}) {
		t.Fatalf("两张桃应以原牌进入弃牌堆: %+v", g.Discard)
	}
	if !slices.Contains(g.Log, "曹操 以「丈八蛇矛」 对 许褚 使用「杀」（原牌 「桃」红桃3、「桃」方块Q）") {
		t.Fatalf("战报应记录丈八蛇矛当杀使用: %v", g.Log)
	}
	want := []combatCardFace{{Kind: "peach", Suit: heart, Rank: 3}, {Kind: "peach", Suit: diamond, Rank: 12}}
	for seat := range g.seatCount() {
		events := g.view(seat).CombatEvents
		index := slices.IndexFunc(events, func(event combatEvent) bool { return event.Card == "slash" && event.Skill == "spear" })
		if index < 0 || events[index].Count != 2 || !slices.Equal(events[index].Cards, want) {
			t.Fatalf("席位 %d 应看到一次杀和两张原牌: %+v", seat, events)
		}
	}
}

func TestCombatShowsDiscardFaces(t *testing.T) {
	slash, jink := testCard("slash", spade, 7), testCard("jink", heart, 2)
	reserve := testCard("peach", diamond, 12)
	want := []combatCardFace{{Kind: "slash", Suit: spade, Rank: 7}, {Kind: "jink", Suit: heart, Rank: 2}}
	for _, action := range []move{
		{Action: "end", DiscardID: []int{slash.ID, jink.ID}},
		{Action: "skill", Skill: "zhiheng", CardIDs: []int{slash.ID, jink.ID}},
	} {
		g := testRoom("sunquan", "caoren")
		g.Players[0].HP = 1
		g.Players[0].Hand = []card{slash, jink, reserve}
		g.Deck = []card{testCard("duel", spade, 1), testCard("jink", diamond, 4)}
		testApply(t, &g, 0, action)
		var discards []combatEvent
		for _, event := range g.view(1).CombatEvents {
			if event.Type == "discard" {
				discards = append(discards, event)
			}
		}
		if len(discards) != 1 || discards[0].Count != len(want) || !slices.Equal(discards[0].Cards, want) {
			t.Fatalf("%s 应一次展示实际弃置的两张牌: %+v", action.Action, discards)
		}
		if !slices.Contains(g.Players[0].Hand, reserve) {
			t.Fatal("展示弃牌不应影响保留的手牌")
		}
	}
}

func TestCombatShowsEquipmentReplacementAsDiscard(t *testing.T) {
	g := testRoom("caoren", "zhangfei")
	oldWeapon := testCard("crossbow", club, 1)
	newWeapon := testCard("spear", spade, 12)
	g.Players[0].Weapon = &oldWeapon
	g.Players[0].Hand = []card{newWeapon}
	testApply(t, &g, 0, move{Action: "play", CardID: newWeapon.ID})
	events := g.view(1).CombatEvents
	if len(events) != 2 || events[0].Card != newWeapon.Kind || events[0].Type == "discard" || events[1].Type != "discard" ||
		!slices.Equal(events[1].Cards, []combatCardFace{{Kind: oldWeapon.Kind, Suit: club, Rank: 1}}) {
		t.Fatalf("应先展示新装备，再展示弃置的旧装备: %+v", events)
	}
}

func TestCombatSkillResponsesShowOnlyTheirPublicFace(t *testing.T) {
	attack := testCard("slash", spade, 7)
	t.Run("矫诏当闪展示原牌", func(t *testing.T) {
		g := testRoom("caocao", "guohuanghou")
		material := testCard("peach", heart, 9)
		g.Players[0].Hand, g.Players[1].Hand = []card{attack}, []card{material}
		g.Players[1].JiaozhaoCard, g.Players[1].JiaozhaoKind = material.ID, "jink"
		testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 1})
		testApply(t, &g, 1, move{Action: "skill", Skill: "jiaozhao-use", Choice: "jink", CardIDs: []int{material.ID}})
		reply := g.CombatEvents[len(g.CombatEvents)-1]
		want := []combatCardFace{{Kind: "peach", Suit: heart, Rank: 9}}
		if reply.Card != "jink" || !reply.Response || !slices.Equal(reply.Cards, want) {
			t.Fatalf("矫诏应以闪结算，并展示红桃 9 的桃: %+v", reply)
		}
	})
	t.Run("八卦阵视为打出的闪不沿用判定牌点数", func(t *testing.T) {
		g := testRoom("caocao", "zhangliao")
		armor, judgment := testCard("eight_diagram", club, 2), testCard("peach", heart, 6)
		g.Players[0].Hand, g.Players[1].Armor, g.Deck = []card{attack}, &armor, []card{judgment}
		testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 1})
		testApply(t, &g, 1, move{Action: "skill", Skill: "eight_diagram"})
		if reply := g.CombatEvents[len(g.CombatEvents)-1]; reply.Card != "jink" || len(reply.Cards) != 0 || reply.Rank != 0 || !reply.Response {
			t.Fatalf("八卦阵应记录一次闪响应，牌面列表为空: %+v", reply)
		}
	})
	t.Run("未翻开的蛊惑保留牌面隐私", func(t *testing.T) {
		for _, revealed := range []bool{false, true} {
			g := testRoom("yuji", "zhangliao")
			c := testCard("slash", heart, 5)
			g.resolveGuhuo(0, 1, c, "slash", revealed)
			event := g.CombatEvents[0]
			var want []combatCardFace
			if revealed {
				want = []combatCardFace{{Kind: "slash", Suit: heart, Rank: 5}}
			}
			if event.Card != "slash" || !slices.Equal(event.Cards, want) || !revealed && (event.Suit != "" || event.Rank != 0) {
				t.Fatalf("蛊惑牌仅在翻开后公开牌面，已翻开 %t: %+v", revealed, event)
			}
		}
	})
}

func TestSingleTargetCardsCanTargetTeammate(t *testing.T) {
	g := teamRoom("caocao", "zhangliao", "lvbu", "diaochan")
	g.Players[1].Hand = []card{testCard("peach", heart, 2)}
	for _, kind := range []string{"slash", "duel", "indulgence", "supply_shortage"} {
		c := testCard(kind, spade, 7)
		target, err := g.cardTarget(0, c, 1)
		if err != nil || target != 1 {
			t.Fatalf("%s 应能指定队友为目标: %d %v", kind, target, err)
		}
	}
}

func TestSupplyShortageNeedsDistanceOne(t *testing.T) {
	g := teamRoom("caocao", "zhangliao", "lvbu", "diaochan")
	shortage := testCard("supply_shortage", spade, 10)
	g.Players[0].Hand = []card{shortage}
	if !g.canPlay(0, shortage) {
		t.Fatal("距离 1 的队友应能成为兵粮寸断的目标")
	}
	if target, err := g.cardTarget(0, shortage, 2); err != nil || target == 2 {
		t.Fatalf("兵粮寸断不应能指定距离 2 的角色: %d %v", target, err)
	}
	testApply(t, &g, 0, move{Action: "play", CardID: shortage.ID, Target: 1})
	if len(g.Players[1].Delayed) != 1 || g.Players[1].Delayed[0].Kind != "supply_shortage" {
		t.Fatalf("兵粮寸断应置入目标的判定区: %+v", g.Players[1].Delayed)
	}
}

func TestCollateralAttacksChosenVictim(t *testing.T) {
	g := teamRoom("caocao", "zhangliao", "lvbu", "diaochan")
	weapon := testCard("blade", spade, 5)
	g.Players[1].Weapon = &weapon
	slash := testCard("slash", spade, 7)
	g.Players[1].Hand = []card{slash}
	collateral := testCard("collateral", club, 12)
	g.Players[0].Hand = []card{collateral}
	testApply(t, &g, 0, move{Action: "play", CardID: collateral.ID, Target: 1, Targets: []int{1, 3}})
	if !g.Pending || g.PendingKind != "collateral" || g.PendingAim != 3 {
		t.Fatalf("借刀杀人应记录被攻击者: %+v", g.currentSpec())
	}
	testApply(t, &g, 1, move{Action: "play", CardID: slash.ID})
	if !g.Pending || g.PendingKind != "strike" || g.PendingTarget != 3 {
		t.Fatalf("被借刀者应向指定角色出杀: %+v", g.currentSpec())
	}
}

func TestAmazingGraceRevealsAndEachPicksOne(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	g.Turn = 0
	grace := testCard("amazing_grace", heart, 3)
	g.Players[0].Hand = []card{grace}
	g.Players[1].Hand = nil
	g.Deck = []card{
		testCard("jink", club, 4), testCard("duel", diamond, 5),
		testCard("slash", spade, 2), testCard("slash", spade, 2),
	}
	testApply(t, &g, 0, move{Action: "play", CardID: grace.ID})
	if len(g.GracePool) != 2 {
		t.Fatalf("应亮出等同于目标角色数的牌: %d", len(g.GracePool))
	}
	if !g.Pending || g.PendingKind != "grace" || g.PendingTarget != 0 {
		t.Fatalf("应先由使用者选择: %+v", g.currentSpec())
	}
	first, pick := g.GracePool[0], g.GracePool[1]
	reveal := slices.IndexFunc(g.CombatEvents, func(e combatEvent) bool { return e.Type == "pool" })
	if reveal < 0 || !slices.Equal(g.CombatEvents[reveal].Cards, []combatCardFace{
		{ID: first.ID, Kind: "slash", Suit: spade, Rank: 2},
		{ID: pick.ID, Kind: "slash", Suit: spade, Rank: 2},
	}) {
		t.Fatal("同牌名、花色和点数的亮牌应有各自的编号，且顺序和牌池一致")
	}
	testApply(t, &g, 0, move{Action: "grace", CardID: pick.ID})
	if !g.Pending || g.PendingTarget != 1 {
		t.Fatalf("应轮到对手选择: %+v", g.currentSpec())
	}
	if len(g.Discard) != 0 {
		t.Fatalf("还有角色未选牌时，五谷丰登应留在结算区: %+v", g.Discard)
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Pending || len(g.GracePool) != 0 {
		t.Fatalf("选完后不应再有响应: %+v %+v", g.currentSpec(), g.GracePool)
	}
	if len(g.Players[0].Hand) != 1 || g.Players[0].Hand[0].ID != pick.ID || len(g.Players[1].Hand) != 1 {
		t.Fatalf("双方应各获得一张: %+v %+v", g.Players[0].Hand, g.Players[1].Hand)
	}
	var takes []int
	for _, e := range g.CombatEvents {
		if e.Type == "take" && e.Against == "amazing_grace" {
			if e.Target != len(takes) {
				t.Fatalf("选牌事件应指向实际拿牌的席位: %+v", e)
			}
			takes = append(takes, e.CardID)
		}
	}
	if !slices.Equal(takes, []int{pick.ID, first.ID}) {
		t.Fatalf("手动与自动选择应各广播被取走的那一张: %v", takes)
	}
	if !slices.Equal(g.Discard, []card{grace}) {
		t.Fatalf("五谷丰登结算后应只弃置一次: %+v", g.Discard)
	}
}

func TestAmazingGraceReshufflesRemainingDeckAndDiscards(t *testing.T) {
	grace, completedGrace := testCard("amazing_grace", heart, 3), testCard("amazing_grace", heart, 4)
	tail := testCard("slash", spade, 5)
	discs := []card{completedGrace}
	for rank := 2; rank <= 9; rank++ {
		discs = append(discs, testCard("jink", diamond, rank))
	}
	// 旧牌堆的尾牌参与重洗后，也可能留在未亮出的新牌堆里。
	for range 32 {
		g := hulaoTestBattle()
		g.Deck, g.Players[0].Hand = []card{tail}, []card{grace}
		g.discardPublic(discs...)
		testApply(t, g, 0, move{Action: "play", CardID: grace.ID})
		if !g.Pending || g.PendingKind != "grace" || len(g.GracePool) != 4 || g.Hulao.Reshuffles != 1 || g.Hulao.Stage != 1 {
			t.Fatalf("应先计一次重洗并亮出四张，等选牌完成再切换阶段: %+v，%+v", g.currentSpec(), g.Hulao)
		}
		available := append(slices.Clone(g.GracePool), g.Deck...)
		if len(available) != len(discs)+1 || !slices.Contains(available, completedGrace) || slices.Contains(available, grace) ||
			len(g.Discard) != 0 || len(g.PublicDiscards) != 0 {
			t.Fatalf("应合洗旧牌和已弃牌，当前使用的五谷丰登仍在结算区: %+v", available)
		}
		if slices.Contains(g.Deck, tail) {
			return
		}
	}
	t.Fatal("旧牌堆尾牌总是先被亮出，未与弃牌合洗")
}

func TestAmazingGraceWithEmptyDeckFinishes(t *testing.T) {
	g := testRoom("caocao", "lvbu")
	grace := testCard("amazing_grace", heart, 3)
	g.Players[0].Hand = []card{grace}
	testApply(t, &g, 0, move{Action: "play", CardID: grace.ID})
	if g.Pending || len(g.GracePool) != 0 || len(g.Players[0].Hand) != 0 || len(g.Deck) != 0 || !slices.Equal(g.Discard, []card{grace}) {
		t.Fatal("没有可亮出的牌时应直接结束结算，当前五谷丰登入弃牌堆")
	}
}

func TestAmazingGraceWithOneCardResumesAfterReload(t *testing.T) {
	g := testRoom("xunyou", "zhangliao")
	material := []card{testCard("slash", spade, 6), testCard("jink", club, 6)}
	last := testCard("peach", heart, 7)
	g.Players[0].Hand = slices.Clone(material)
	g.Deck = []card{last}
	testApply(t, &g, 0, move{Action: "skill", Skill: "qice", Choice: "amazing_grace"})
	data, err := json.Marshal(&g)
	if err != nil {
		t.Fatal(err)
	}
	var reloaded room
	if err := json.Unmarshal(data, &reloaded); err != nil {
		t.Fatal(err)
	}
	normalizeRoom(&reloaded)
	if !reloaded.Pending || reloaded.PendingTarget != 0 || !slices.Equal(reloaded.GracePool, []card{last}) || len(reloaded.Discard) != 0 {
		t.Fatal("恢复对局后只应亮出实际可用的一张，奇策材料仍在结算区")
	}
	testApply(t, &reloaded, 0, move{Action: "grace", CardID: last.ID})
	if reloaded.Pending || len(reloaded.GracePool) != 0 || len(reloaded.Players[1].Hand) != 0 || !slices.Equal(reloaded.Discard, material) {
		t.Fatal("亮牌选完后应直接结束后续选牌，奇策材料各弃置一次")
	}
}

func TestAmazingGraceStartsWithUserAndFollowsSeatNumbers(t *testing.T) {
	for _, tc := range []struct {
		mode         string
		g            room
		source, dead int
		order        []int
	}{
		{"1v1", testRoom("caoren", "caoren"), 1, -1, []int{1, 0}},
		{"2v2", teamTestRoom(), 1, 2, []int{1, 3, 0}},
		{"3v3", *threeVThreeBattle(), 3, 4, []int{3, 5, 0, 1, 2}},
		{"虎牢关", room{Version: roomVersion, Phase: playing, Hulao: &hulaoBattle{Stage: 2}}, 2, 1, []int{2, 3, 0}},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			g := tc.g
			g.Turn = tc.source
			for seat := range g.seatCount() {
				p := &g.Players[seat]
				p.ID, p.Role, p.HP, p.MaxHP = int64(seat+1), "caoren", 4, 4
				p.Dead = seat == tc.dead
			}
			played := testCard("amazing_grace", heart, 3)
			g.Players[tc.source].Hand = []card{played}
			for i := range len(tc.order) {
				g.Deck = append(g.Deck, testCard("jink", club, i+2))
			}
			testApply(t, &g, tc.source, move{Action: "play", CardID: played.ID, Direction: "counterclockwise"})
			if len(g.GracePool) != len(tc.order) || !slices.Equal(g.CombatEvents[0].Targets, tc.order) {
				t.Fatal("亮牌、特效目标和实际选牌应使用相同的席号顺序")
			}
			if err := g.apply(tc.order[1], move{Action: "grace", CardID: g.GracePool[0].ID}); err == nil {
				t.Fatal("不能在出牌者之前选牌")
			}
			for i, seat := range tc.order {
				if g.PendingKind != "grace" || g.PendingTarget != seat || len(g.GracePool) != len(tc.order)-i {
					t.Fatalf("本次应由 %d 号位先选：%+v", seat+1, g.currentSpec())
				}
				testApply(t, &g, seat, move{Action: "grace", CardID: g.GracePool[0].ID})
				if len(g.Players[seat].Hand) != 1 {
					t.Fatalf("%d 号位应获得且仅获得一张牌", seat+1)
				}
			}
			if g.Pending || len(g.GracePool) != 0 {
				t.Fatal("最后一个合法目标选完后应结束五谷结算")
			}
		})
	}
}

func TestIceSwordPreventsDamageAndDiscards(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	g.Turn = 0
	sword := testCard("ice_sword", spade, 2)
	g.Players[0].Weapon = &sword
	slash := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash}
	g.Players[1].Hand = []card{testCard("peach", heart, 3), testCard("duel", spade, 1)}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.PendingKind != "ice_sword" || g.PendingTarget != 0 || len(g.Players[1].Hand) != 2 {
		t.Fatalf("应由出杀者选择是否发动寒冰剑: %+v", g.currentSpec())
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "ice_sword"})
	if g.Players[1].HP != 4 {
		t.Fatalf("寒冰剑应防止伤害: %d", g.Players[1].HP)
	}
	if len(g.Players[1].Hand) != 0 {
		t.Fatalf("寒冰剑应弃置目标的手牌: %+v", g.Players[1].Hand)
	}
}

func TestIceSwordDoesNotPreventDamageWithoutTwoCardsOrAtOneHP(t *testing.T) {
	for _, hp := range []int{1, 4} {
		t.Run(strconv.Itoa(hp), func(t *testing.T) {
			g := testRoom("caocao", "zhangliao")
			weapon := testCard("ice_sword", spade, 2)
			slash := testCard("slash", spade, 7)
			g.Players[0].Weapon = &weapon
			g.Players[0].Hand = []card{slash}
			victim := &g.Players[1]
			victim.HP = hp
			victim.Hand = []card{testCard("duel", spade, 1)}
			victim.Delayed = []card{testCard("indulgence", heart, 6)}
			if hp == 1 {
				victim.Hand = append(victim.Hand, testCard("duel", club, 1))
			}
			testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
			testApply(t, &g, 1, move{Action: "accept"})
			if victim.HP != hp-1 {
				t.Fatalf("寒冰剑不应防止这次伤害，目标剩余 %d 点体力", victim.HP)
			}
		})
	}
}

func TestAxeNeedsTwoCardsBesidesWeapon(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	g.Turn = 0
	axe := testCard("axe", diamond, 5)
	g.Players[0].Weapon = &axe
	slash := testCard("slash", spade, 7)
	jink := testCard("jink", heart, 2)
	g.Players[0].Hand = []card{slash, testCard("peach", heart, 3)}
	g.Players[1].Hand = []card{jink}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
	if g.Players[1].HP != 4 {
		t.Fatalf("只有一张可弃的牌时贯石斧不应发动: %d", g.Players[1].HP)
	}

	g2 := testRoom("caocao", "zhangliao")
	g2.Turn = 0
	g2.Players[0].Weapon = &axe
	g2.Players[0].Drunk = true
	slash2 := testCard("slash", spade, 7)
	jink2 := testCard("jink", heart, 2)
	cost := testCard("jink", club, 4)
	horse := testCard("chitu", heart, 5)
	g2.Players[0].HorseMinus = &horse
	g2.Players[0].Hand = []card{slash2, cost}
	g2.Players[1].Hand = []card{jink2}
	testApply(t, &g2, 0, move{Action: "play", CardID: slash2.ID, Target: 1})
	testApply(t, &g2, 1, move{Action: "play", CardID: jink2.ID})
	if g2.PendingKind != "axe" || g2.PendingTarget != 0 || g2.Players[1].HP != 4 {
		t.Fatalf("贯石斧应等待出杀者选牌: %+v", g2.currentSpec())
	}
	if err := g2.apply(0, move{Action: "skill", Skill: "axe", CardIDs: []int{axe.ID, cost.ID}}); err == nil {
		t.Fatal("贯石斧不能作为自己的弃牌代价")
	}
	testApply(t, &g2, 0, move{Action: "skill", Skill: "axe", CardIDs: []int{cost.ID, horse.ID}})
	if g2.Players[1].HP != 2 || g2.Players[0].HorseMinus != nil || len(g2.Players[0].Hand) != 0 {
		t.Fatalf("贯石斧应弃置所选牌并保留酒杀伤害: %d", g2.Players[1].HP)
	}
}

func TestKylinBowDiscardsOneHorse(t *testing.T) {
	g := testRoom("caocao", "zhangliao")
	g.Turn = 0
	bow := testCard("kylin_bow", heart, 5)
	g.Players[0].Weapon = &bow
	plus := testCard("jueying", spade, 5)
	minus := testCard("chitu", heart, 5)
	g.Players[1].HorsePlus = &plus
	g.Players[1].HorseMinus = &minus
	slash := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash}
	g.Players[1].Hand = nil
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.PendingKind != "kylin_bow" || g.Players[1].HorsePlus == nil || g.Players[1].HorseMinus == nil {
		t.Fatal("麒麟弓应等待出杀者选择坐骑")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "kylin_bow", Choice: plus.Kind})
	if g.Players[1].HorseMinus == nil || g.Players[1].HorsePlus != nil || g.Players[1].HP != 3 {
		t.Fatalf("麒麟弓应只弃置一张坐骑: +1 %v -1 %v", g.Players[1].HorsePlus, g.Players[1].HorseMinus)
	}
}

func TestHalberdAddsTwoExtraTargets(t *testing.T) {
	g := teamRoom("caocao", "zhangliao", "lvbu", "diaochan")
	halberd := testCard("halberd", diamond, 12)
	g.Players[0].Weapon = &halberd
	slash := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Targets: []int{2, 1, 3}})
	if len(g.PendingQueue) != 2 {
		t.Fatalf("方天画戟应追加两个目标: %+v", g.PendingQueue)
	}
	targets := []int{g.PendingQueue[0].Target, g.PendingQueue[1].Target}
	if targets[0] != 1 || targets[1] != 3 {
		t.Fatalf("额外目标应包含队友与另一名敌人: %+v", targets)
	}
	g = teamRoom("caocao", "zhangliao", "lvbu", "diaochan")
	g.Players[0].Weapon, g.Players[0].Hand = &halberd, []card{slash}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 2})
	if len(g.PendingQueue) != 0 {
		t.Fatal("只指定一名目标时，不应再由系统攻击其他角色")
	}
}

func TestDoubleSwordTargetChooses(t *testing.T) {
	g := testRoom("zhangfei", "diaochan")
	g.Turn = 0
	sword := testCard("double_sword", spade, 2)
	g.Players[0].Weapon = &sword
	slash := testCard("slash", spade, 7)
	peach := testCard("peach", heart, 3)
	g.Players[0].Hand = []card{slash}
	g.Players[1].Hand = []card{peach}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	if g.PendingKind != "double-sword-invoke" || g.PendingTarget != 0 {
		t.Fatalf("雌雄双股剑应先由出杀者决定是否发动: %+v", g.currentSpec())
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "double_sword"})
	if !g.Pending || g.PendingKind != "double_sword" || g.PendingTarget != 1 {
		t.Fatalf("雌雄双股剑应先让目标选择: %+v", g.currentSpec())
	}
	testApply(t, &g, 1, move{Action: "play", CardID: peach.ID})
	if !g.Pending || g.PendingKind != "strike" || len(g.Players[1].Hand) != 0 {
		t.Fatalf("目标弃牌后应继续结算杀: %+v %+v", g.currentSpec(), g.Players[1].Hand)
	}
}

func TestOptionalWeaponPassResumesSlash(t *testing.T) {
	for _, weapon := range []string{"double_sword", "blade", "axe", "ice_sword", "kylin_bow"} {
		t.Run(weapon, func(t *testing.T) {
			g := testRoom("caocao", "diaochan")
			w := testCard(weapon, spade, 2)
			slash := testCard("slash", spade, 7)
			jink := testCard("jink", heart, 2)
			horse := testCard("chitu", heart, 5)
			g.Players[0].Weapon = &w
			g.Players[0].Hand = []card{slash, testCard("slash", club, 2), testCard("peach", heart, 3)}
			g.Players[1].HorseMinus = &horse
			g.Players[1].Hand = []card{jink}
			testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})

			wantPending, wantHP := weapon, g.Players[1].HP
			switch weapon {
			case "double_sword":
				wantPending = "double-sword-invoke"
			case "blade", "axe":
				testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
			default:
				wantHP--
				testApply(t, &g, 1, move{Action: "accept"})
			}
			if g.PendingKind != wantPending || g.PendingTarget != 0 {
				t.Fatalf("应由出杀者选择: %+v", g.currentSpec())
			}
			if err := g.apply(1, move{Action: "accept"}); err == nil {
				t.Fatal("被杀者不能替出杀者放弃武器效果")
			}
			testApply(t, &g, 0, move{Action: "accept"})
			if weapon == "double_sword" {
				testApply(t, &g, 1, move{Action: "play", CardID: jink.ID})
			}
			if g.Pending || g.Players[1].HP != wantHP || g.Players[1].HorseMinus == nil || len(g.Players[0].Hand) != 2 {
				t.Fatalf("放弃后应正确恢复原结算: %+v", g.currentSpec())
			}
		})
	}
}

func TestBladePlaysChosenSlashAfterConvertedJink(t *testing.T) {
	g := testRoom("caocao", "zhenji")
	blade := testCard("blade", spade, 5)
	slash, first, chosen := testCard("slash", spade, 7), testCard("slash", club, 2), testCard("slash", heart, 10)
	black := testCard("duel", spade, 1)
	g.Players[0].Weapon, g.Players[0].Hand = &blade, []card{slash, first, chosen}
	g.Players[1].Hand = []card{black}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "play", CardID: black.ID})
	if g.PendingKind != "blade" || len(g.Players[0].Hand) != 2 {
		t.Fatalf("倾国打出的闪也应开放青龙偃月刀选择: %+v", g.currentSpec())
	}
	testApply(t, &g, 0, move{Action: "play", CardID: chosen.ID})
	if g.PendingKind != "strike" || g.PendingTarget != 1 || len(g.Players[0].Hand) != 1 || g.Players[0].Hand[0] != first {
		t.Fatalf("追击应只消耗选中的杀: %+v %+v", g.currentSpec(), g.Players[0].Hand)
	}
}
