package main

import (
	"encoding/json"
	"slices"
	"strconv"
	"testing"
)

func TestHeroPilesAreVisibleToEverySeat(t *testing.T) {
	g := room{Version: roomVersion, Phase: playing, TurnNumber: 2, ThreeVThree: &threeVThree{Round: 1}}
	for i, role := range []string{"dengai", "zhonghui", "zhoutai", "caiyong", "chengpu", "liufeng"} {
		g.Players[i] = player{ID: int64(i + 1), Role: role, HP: 4, MaxHP: 4}
	}
	type expectedPile struct {
		seat     int
		id, name string
		cards    []card
	}
	var expected []expectedPile
	for _, pile := range []struct {
		seat     int
		id, name string
		zone     *[]card
	}{
		{0, "fields", "田", &g.Players[0].Fields}, {1, "fields", "权", &g.Players[1].Fields},
		{2, "buqu", "不屈", &g.Players[2].Buqu}, {3, "shu", "书", &g.Players[3].Shu},
		{4, "chun", "醇", &g.Players[4].Chun}, {5, "ni", "逆", &g.Players[5].Ni},
		{3, "kuangbi", "匡弼", &g.Players[3].Kuangbi},
	} {
		*pile.zone = []card{testCard("slash", club, 3), testCard("peach", heart, 4)}
		expected = append(expected, expectedPile{pile.seat, pile.id, pile.name, *pile.zone})
	}
	exiled := testCard("jink", diamond, 2)
	g.Exiled = []exiledCard{{Card: exiled, Owner: 5, By: 0}}
	expected = append(expected, expectedPile{5, "pojun", "破军", []card{exiled}})
	g.Players[5].Hand = []card{testCard("duel", spade, 1)}
	for viewer := range g.seatCount() {
		view := g.view(viewer)
		for _, want := range expected {
			piles := view.Seats[want.seat].Piles
			i := slices.IndexFunc(piles, func(p heroPileView) bool { return p.ID == want.id })
			if i < 0 || piles[i].Name != want.name || !slices.Equal(piles[i].Cards, pileCards(want.cards)) {
				t.Fatalf("席位 %d 查看席位 %d 的「%s」时应收到准确的牌面: %+v", viewer, want.seat, want.name, piles)
			}
		}
		if viewer != 5 && len(view.Hand) != 0 {
			t.Fatalf("席位 %d 只能收到自己的手牌: %+v", viewer, view.Hand)
		}
	}
}

func TestXiansiSlashFromPublicNi(t *testing.T) {
	g := testRoom("caocao", "liufeng")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	first, second, third := testCard("slash", spade, 7), testCard("peach", heart, 4), testCard("duel", diamond, 1)
	g.Players[1].Ni = []card{first, second, third}
	guard := testCard("jink", diamond, 2)
	g.Players[1].Hand = []card{guard}
	start := move{Action: "skill", Skill: "xiansi-slash", Target: 1}
	testApply(t, &g, 0, start)
	if view := g.view(0); !view.Responding || view.PendingDeclared != "xiansi-slash" || !slices.Equal(view.PromptPool, pileCards(g.Players[1].Ni)) {
		t.Fatalf("应打开刘封的「逆」选牌询问: %+v", g.Prompt)
	}
	if len(g.view(1).PromptPool) != 0 || len(g.CombatEvents) != 0 {
		t.Fatal("对手可以查看公开的逆，但发动方确认前不应有出牌事件")
	}
	for _, invalid := range [][]int{{first.ID}, {first.ID, first.ID}, {first.ID, guard.ID}} {
		err := g.apply(0, move{Action: "skill", Skill: promptKind, CardIDs: invalid})
		if err == nil || len(g.Players[1].Ni) != 3 || g.Players[0].SlashUsed != 0 || !g.Pending {
			t.Fatalf("不合规的选牌应保留询问与牌堆: %v，%v", invalid, err)
		}
	}
	testApply(t, &g, 0, move{Action: "accept"})
	if g.Pending || len(g.Players[1].Ni) != 3 || g.Players[0].SlashUsed != 0 {
		t.Fatal("取消陷嗣应保留逆和出杀次数")
	}
	testApply(t, &g, 0, start)
	payload, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(payload, &g); err != nil {
		t.Fatal(err)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: []int{third.ID, first.ID}})
	if !slices.Equal(g.Players[1].Ni, []card{second}) || !slices.Contains(g.Discard, first) || !slices.Contains(g.Discard, third) ||
		g.Players[0].SlashUsed != 1 || !g.Pending || g.PendingKind != "strike" || g.PendingTarget != 1 {
		t.Fatal("确认后应只移去所选两张逆并对刘封使用杀")
	}
	testApply(t, &g, 1, move{Action: "play", CardID: guard.ID})
	if g.Pending || g.Players[1].HP != g.Players[1].MaxHP {
		t.Fatal("刘封应能正常出闪响应")
	}
}

func TestZhuikongPindianBeforeTurnPhases(t *testing.T) {
	for _, tc := range []struct {
		name string
		rank int
		win  bool
	}{
		{"拼赢限制目标", 12, true},
		{"平点缩短距离", 7, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := teamRoom("zhaoyun", "zhangfei", "caocao", "fuhuanghou")
			queenCard, turnCard := testCard("dismantlement", heart, tc.rank), testCard("slash", spade, 7)
			g.Players[3].HP, g.Players[3].MaxHP = 2, 3
			g.Players[3].Hand, g.Players[1].Hand = []card{queenCard}, []card{turnCard}
			g.Players[0].AcquiredSkills = []string{"zhuikong"}
			g.Players[0].HP--
			g.Players[0].Hand = []card{testCard("jink", diamond, 10)}
			g.Deck = []card{testCard("peach", heart, 3), testCard("slash", club, 5)}
			g.startTurn(1)
			// 先放弃首个询问，验证另一名持有者仍能选牌。
			testApply(t, &g, 0, move{Action: "accept"})
			owner := g.view(3)
			if g.TablePhase != "round" || !owner.Responding || !owner.PromptSkip || owner.PromptName != "惴恐" ||
				len(owner.Skills) != 1 || owner.Skills[0].Cards != 1 || g.view(1).CanDraw {
				t.Fatalf("应在摸牌和准备阶段前直接询问伏皇后选一张拼点牌: %+v", g.Prompt)
			}
			testApply(t, &g, 3, move{Action: "skill", Skill: promptKind, CardIDs: []int{queenCard.ID}})
			if g.Prompt == nil || g.Prompt.Seat != 1 || g.Prompt.Key != "pindian" || g.Prompt.Skip ||
				len(g.Discard) != 0 || !slices.Contains(g.Players[3].Hand, queenCard) {
				t.Fatal("伏皇后确认后，应等待回合角色选牌，再一起展示并弃置")
			}
			testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{turnCard.ID}})
			if g.TablePhase != "play" || !g.view(1).YourTurn || !slices.Equal(g.Discard, []card{queenCard, turnCard}) {
				t.Fatal("拼点完成后应继续当前回合，并将两张实体牌放入弃牌堆")
			}
			if tc.win && g.Players[1].SelfOnlyTurn != g.TurnNumber+1 || !tc.win && g.distance(1, 3) != 1 {
				t.Fatal("惴恐应按拼点结果限制用牌目标，或令当前角色到伏皇后的距离为一")
			}
		})
	}
}

func TestZhuikongChecksEligibilityBeforeAsking(t *testing.T) {
	for _, condition := range []string{"伏皇后满体力", "伏皇后无手牌", "当前角色无手牌", "上一次拼点用尽当前角色手牌"} {
		t.Run(condition, func(t *testing.T) {
			g := teamRoom("zhaoyun", "zhangfei", "caocao", "fuhuanghou")
			first, active, later := testCard("peach", heart, 12), testCard("slash", spade, 7), testCard("jink", diamond, 5)
			g.Players[3].HP, g.Players[3].MaxHP = 2, 3
			g.Players[3].Hand, g.Players[1].Hand = []card{later}, []card{active}
			g.Deck = []card{testCard("peach", heart, 3), testCard("slash", club, 5)}
			switch condition {
			case "伏皇后满体力":
				g.Players[3].HP = g.Players[3].MaxHP
			case "伏皇后无手牌":
				g.Players[3].Hand = nil
			case "当前角色无手牌":
				g.Players[1].Hand = nil
			case "上一次拼点用尽当前角色手牌":
				g.Players[0].AcquiredSkills = []string{"zhuikong"}
				g.Players[0].HP--
				g.Players[0].Hand = []card{first}
			}
			g.startTurn(1)
			if condition == "上一次拼点用尽当前角色手牌" {
				testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: []int{first.ID}})
				testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{active.ID}})
			}
			if g.Pending || g.TablePhase != "play" || !g.view(1).YourTurn {
				t.Fatalf("应跳过不再符合条件的惴恐并继续当前回合: %+v", g.Prompt)
			}
		})
	}
}

func TestYijiangChengxiangAfterRescueAndReload(t *testing.T) {
	g := teamRoom("zhangfei", "caochong", "guanyu", "zhaoyun")
	peach := testCard("peach", heart, 3)
	g.Players[1].HP = 1
	g.Players[1].Hand = []card{peach}
	low, high := testCard("jink", heart, 5), testCard("slash", spade, 8)
	other, last := testCard("duel", spade, 11), testCard("peach", heart, 12)
	g.Deck = []card{low, high, other, last}
	g.damage(0, 1, 1, "skill")
	if g.PendingKind != "dying" || g.PendingTarget != 1 || len(g.Deck) != 4 {
		t.Fatal("称象须等曹冲脱离濒死后才亮牌")
	}
	testApply(t, &g, 1, move{Action: "play", CardID: peach.ID})
	if g.Prompt == nil || g.Prompt.Key != "chengxiang" {
		t.Fatal("濒死救回后应继续询问称象")
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind})
	if g.Prompt == nil || g.Prompt.Key != "chengxiang-pick" || len(g.Prompt.Pool) != 4 {
		t.Fatal("称象应从牌堆亮出四张牌")
	}
	if err := g.apply(1, move{Action: "skill", Skill: promptKind, CardIDs: []int{high.ID, other.ID}}); err == nil {
		t.Fatal("不能选取点数之和超过 13 的牌")
	}
	data, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	var saved room
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	normalizeRoom(&saved)
	testApply(t, &saved, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{high.ID, low.ID}})
	if !slices.Equal(saved.Players[1].Hand, []card{high, low}) || !slices.Contains(saved.Discard, other) || !slices.Contains(saved.Discard, last) {
		t.Fatalf("重载后应获得点数和为 13 的两张牌，其余入弃牌堆，实际手牌 %+v", saved.Players[1].Hand)
	}
}

func TestYijiangShifeiResumesDodgeAfterZongxuan(t *testing.T) {
	g := teamRoom("caocao", "guotufengji", "yufan", "zhangfei")
	slash := testCard("slash", spade, 7)
	g.Players[0].Hand = []card{slash}
	g.Players[2].Hand = []card{testCard("jink", diamond, 2), testCard("peach", heart, 3)}
	g.Deck = []card{testCard("slash", club, 8)}
	testApply(t, &g, 0, move{Action: "play", CardID: slash.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "skill", Skill: "shifei"})
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, Target: 2})
	testApply(t, &g, 1, move{Action: "skill", Skill: "area-pick", Choice: "hand:1"})
	if g.Prompt == nil || g.Prompt.Key != "zongxuan" || g.Prompt.Seat != 2 || len(g.Prompt.Pool) != 1 {
		t.Fatal("饰非弃置虞翻的牌后应询问纵玄")
	}
	discarded := g.Prompt.Pool[0]
	data, err := json.Marshal(&g)
	if err != nil {
		t.Fatal(err)
	}
	g = room{}
	if err := json.Unmarshal(data, &g); err != nil {
		t.Fatal(err)
	}
	normalizeRoom(&g)
	testApply(t, &g, 2, move{Action: "skill", Skill: promptKind, CardIDs: []int{discarded.ID}})
	if g.Pending || g.Players[1].HP != g.Players[1].MaxHP || !slices.Equal(g.Deck, []card{discarded}) {
		t.Fatal("纵玄将该牌置顶后，饰非应按一张闪完成原来的杀响应")
	}
}

func TestYijiangFenchengUsesPreviousSeatActualDiscard(t *testing.T) {
	g := teamRoom("liru", "zhaoyun", "guanyu", "zhangfei")
	first, second := testCard("jink", heart, 2), testCard("slash", spade, 6)
	g.Players[1].Hand = []card{first, second}
	testApply(t, &g, 0, move{Action: "skill", Skill: "fencheng"})
	if g.Prompt == nil || g.Prompt.Seat != 1 || g.Prompt.Amount != 1 {
		t.Fatal("焚城应从下一席开始，首席的弃牌下限为一张")
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, Choice: "弃置牌", CardIDs: []int{first.ID, second.ID}})
	if g.Prompt == nil || g.Prompt.Seat != 2 || g.Prompt.Amount != 3 {
		t.Fatal("上一席实际弃两张时，下一席的弃牌下限应为三张")
	}
	testApply(t, &g, 2, move{Action: "skill", Skill: promptKind, Choice: "受到火焰伤害"})
	if g.Players[2].HP != 2 || g.Prompt == nil || g.Prompt.Seat != 3 || g.Prompt.Amount != 1 {
		t.Fatal("受到焚城伤害后，下一席的弃牌下限应回到一张")
	}
}

func TestYijiangFaenBeforeAdvancingSkippedTurn(t *testing.T) {
	g := testRoom("caocao", "chenqun")
	g.Players[0].FaceDown = true
	bonus := testCard("jink", heart, 3)
	g.Deck = []card{testCard("slash", spade, 5), bonus}
	g.startTurn(0)
	if g.Prompt == nil || g.Prompt.Tag != "faen" || g.Turn != 0 || g.Players[0].FaceDown {
		t.Fatal("翻至正面应先询问陈群法恩，再跳过当前回合")
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind})
	if g.Turn != 1 || !slices.Contains(g.Players[0].Hand, bonus) {
		t.Fatal("法恩应先令翻面的角色摸牌，再轮到下一席")
	}
}

func TestYijiangMingjianAppliesOnlyOnRecipientsNextTurn(t *testing.T) {
	g := teamRoom("caorui", "zhangfei", "guanyu", "zhaoyun")
	first, second := testCard("jink", heart, 2), testCard("slash", spade, 6)
	g.Players[0].Hand = []card{first, second}
	testApply(t, &g, 0, move{Action: "skill", Skill: "mingjian", Target: 2})
	if len(g.Players[0].Hand) != 0 || !slices.Equal(g.Players[2].Hand, []card{first, second}) || g.Players[2].ExtraSlash != 0 {
		t.Fatal("明鉴应立即交出全部手牌，额外出杀次数留到目标回合")
	}
	g.startTurn(2)
	if g.Players[2].ExtraSlash != 1 || g.handLimitFor(2) != g.Players[2].HP+1 {
		t.Fatal("下一回合应增加一次出杀和一点手牌上限")
	}
	g.startTurn(2)
	if g.Players[2].ExtraSlash != 0 || g.handLimitFor(2) != g.Players[2].HP {
		t.Fatal("明鉴在目标一个回合结束后失效")
	}
}

func TestYijiangJiaozhaoUsesBorrowedSwordPair(t *testing.T) {
	g := teamRoom("guohuanghou", "guanyu", "zhangfei", "zhaoyun")
	cardToConvert, weapon := testCard("slash", heart, 2), testCard("blade", spade, 5)
	g.Players[0].Hand = []card{cardToConvert}
	g.Players[0].mark("jiaozhao-level", 2)
	g.Players[1].Weapon = &weapon
	testApply(t, &g, 0, move{Action: "skill", Skill: "jiaozhao", Target: 0, CardIDs: []int{cardToConvert.ID}})
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "借刀杀人"})
	testApply(t, &g, 0, move{Action: "skill", Skill: "jiaozhao-use", Choice: "collateral", Targets: []int{1, 2}, CardIDs: []int{cardToConvert.ID}})
	if g.PendingKind != "collateral" || g.PendingTarget != 1 || g.PendingAim != 2 {
		t.Fatal("矫诏借刀杀人应由持刀者向指定角色出杀")
	}
}

func TestYijiangTianbianUsesDeckAndHeartRank(t *testing.T) {
	g := testRoom("gaoshun", "qinmi")
	attack := testCard("slash", spade, 12)
	hand := testCard("peach", heart, 2)
	top := testCard("jink", heart, 1)
	g.Players[0].Hand, g.Players[1].Hand, g.Deck = []card{attack}, []card{hand}, []card{top}
	testApply(t, &g, 0, move{Action: "skill", Skill: "xianzhen", Target: 1})
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: []int{attack.ID}})
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, Choice: "牌堆顶"})
	if !g.Players[0].XianzhenLost || !slices.Equal(g.Players[1].Hand, []card{hand}) || !slices.Contains(g.Discard, top) || len(g.Deck) != 0 {
		t.Fatal("天辩应保留手牌并取牌堆顶红桃，以 K 点赢过高顺")
	}
	legacy := testRoom("taishici", "qinmi")
	legacy.Players[0].Hand, legacy.Players[1].Hand, legacy.Deck = []card{attack}, []card{hand}, []card{top}
	testApply(t, &legacy, 0, move{Action: "skill", Skill: "tianyi", Target: 1, CardIDs: []int{attack.ID}})
	if legacy.Prompt == nil || legacy.Prompt.Seat != 1 || !slices.Contains(legacy.Prompt.Options, "牌堆顶") {
		t.Fatal("秦宓成为天义的拼点目标时也应能选牌堆顶")
	}
	testApply(t, &legacy, 1, move{Action: "skill", Skill: promptKind, Choice: "牌堆顶"})
	if !legacy.Players[0].NoStrike || !slices.Equal(legacy.Players[1].Hand, []card{hand}) {
		t.Fatal("天义输给天辩时应按拼点未胜结算")
	}
}

func TestYijiangXianzhenBorrowedSwordKeepsSeparateVictims(t *testing.T) {
	g := teamRoom("gaoshun", "guanyu", "zhaoyun", "zhangfei")
	borrow := testCard("collateral", club, 12)
	first, second := testCard("spear", spade, 12), testCard("blade", spade, 5)
	g.Players[0].Hand, g.Players[0].XianzhenTarget = []card{borrow}, 3
	g.Players[1].Weapon, g.Players[2].Weapon = &first, &second
	testApply(t, &g, 0, move{Action: "play", CardID: borrow.ID, Targets: []int{1, 3}})
	if g.Prompt == nil || g.Prompt.Key != "xianzhen-collateral" {
		t.Fatal("陷阵应允许把拼点获胜角色增加为借刀杀人的持刀者")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if g.Prompt == nil || g.Prompt.Aim != 2 || !slices.Contains(g.Prompt.Eligible, 0) {
		t.Fatal("应为额外持刀者选择其攻击范围内的角色")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Target: 0})
	if g.PendingKind != "collateral" || g.PendingTarget != 1 || g.PendingAim != 3 {
		t.Fatal("首先应结算原有持刀者及其攻击目标")
	}
	testApply(t, &g, 1, move{Action: "accept"})
	if g.PendingKind != "collateral" || g.PendingTarget != 2 || g.PendingAim != 0 {
		t.Fatal("额外持刀者应结算自己选定的攻击目标")
	}
	testApply(t, &g, 2, move{Action: "accept"})
	if !slices.Contains(g.Players[0].Hand, first) || !slices.Contains(g.Players[0].Hand, second) {
		t.Fatal("两名持刀者都不出杀时应分别交出武器")
	}
}

func TestYijiangFunanCancelsOnlyCurrentAreaTarget(t *testing.T) {
	g := teamRoom("xuezong", "zhangfei", "guanyu", "zhaoyun")
	savage, guard := testCard("savage_assault", spade, 7), testCard("nullification", club, 12)
	g.Players[0].Hand, g.Players[1].Hand = []card{savage}, []card{guard}
	testApply(t, &g, 0, move{Action: "play", CardID: savage.ID})
	testApply(t, &g, 1, move{Action: "play", CardID: guard.ID})
	if g.Prompt == nil || g.Prompt.Key != "funan" || g.Prompt.Seat != 0 || !slices.Contains(g.Discard, guard) {
		t.Fatal("无懈打出后应先询问是否发动复难")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if !slices.Contains(g.Players[0].Hand, guard) || !slices.Contains(g.Players[1].Hand, savage) {
		t.Fatal("复难应交换南蛮入侵与无懈可击的实体牌")
	}
	if g.PendingKind != "nullify" || g.PendingTarget != 0 || g.PendingAim != 1 {
		t.Fatal("复难后应能用拿到的无懈继续反制当前响应")
	}
	testApply(t, &g, 0, move{Action: "accept"})
	if g.PendingKind != "nullify" || g.PendingTarget != 0 || g.PendingAim != 2 {
		t.Fatal("第一席的南蛮应被抵消，并继续询问下一席的无懈")
	}
	testApply(t, &g, 0, move{Action: "accept"})
	if g.PendingKind != "savage" || g.PendingTarget != 2 || g.Players[1].HP != g.Players[1].MaxHP {
		t.Fatal("无懈应只抵消第一席，第二席仍须响应南蛮")
	}
}

func TestYijiangFunanTransfersResolvingDrawTrick(t *testing.T) {
	g := testRoom("xuezong", "zhangfei")
	trick, guard := testCard("ex_nihilo", heart, 7), testCard("nullification", club, 12)
	g.Players[0].Hand, g.Players[1].Hand = []card{trick}, []card{guard}
	testApply(t, &g, 0, move{Action: "play", CardID: trick.ID})
	testApply(t, &g, 1, move{Action: "play", CardID: guard.ID})
	if g.Prompt == nil || g.Prompt.Key != "funan" {
		t.Fatal("响应正在结算的无中生有时仍应询问复难")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	testApply(t, &g, 0, move{Action: "accept"})
	if g.Pending || len(g.Discard) != 0 || !slices.Equal(g.Players[0].Hand, []card{guard}) ||
		!slices.Equal(g.Players[1].Hand, []card{trick}) || g.playableAs(1, trick) != "" {
		t.Fatal("复难应从结算区交换实体牌，且对方本回合不能使用获赠的牌")
	}
}

func TestYijiangXianzhenAndJinjiu(t *testing.T) {
	for _, win := range []bool{true, false} {
		g := teamRoom("gaoshun", "zhaoyun", "guanyu", "zhangfei")
		high := testCard("jink", heart, 13)
		low := testCard("jink", spade, 2)
		wine := testCard("analeptic", spade, 7)
		follow := testCard("slash", diamond, 7)
		armor := testCard("vine", club, 2)
		if !win {
			high, low = low, high
		}
		g.Players[0].Hand = []card{high, wine, follow}
		g.Players[2].Hand = []card{low}
		g.Players[2].Armor = &armor
		testApply(t, &g, 0, move{Action: "skill", Skill: "xianzhen", Target: 2})
		testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: []int{high.ID}})
		testApply(t, &g, 2, move{Action: "skill", Skill: promptKind, CardIDs: []int{low.ID}})
		if win {
			g.Players[0].SlashUsed = 1
			view := g.view(0)
			if view.Hand[0].Kind != "slash" || !slices.Equal(view.Hand[0].EligibleTargets, []int{2}) {
				t.Fatalf("禁酒与陷阵应只允许这张酒当杀指定胜出的远位目标: %+v", view.Hand[0])
			}
			testApply(t, &g, 0, move{Action: "play", CardID: wine.ID, Target: 2, Targets: []int{2}})
			testApply(t, &g, 2, move{Action: "accept"})
			if g.Players[2].HP != 3 || !slices.Contains(g.Discard, wine) || !g.canPlay(0, follow) {
				t.Fatal("杀应无视藤甲，弃入原牌，且仍可继续对陷阵目标出杀")
			}
		} else if g.canPlay(0, wine) || g.canPlay(0, follow) || !g.discardExempt(0, wine.ID) || g.canSave(0, 0) {
			t.Fatal("陷阵未赢后不能使用杀，酒当杀计算手牌上限，也不能用酒求救")
		}
	}
}

func TestYijiangMingceAndZhichi(t *testing.T) {
	g := teamRoom("chengong", "guanyu", "zhangfei", "zhaoyun")
	weapon := testCard("qinggang_sword", spade, 6)
	g.Players[0].Weapon = &weapon
	testApply(t, &g, 0, move{Action: "skill", Skill: "mingce", CardIDs: []int{weapon.ID}, Target: 1})
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Target: 2})
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, Choice: "使用杀"})
	testApply(t, &g, 2, move{Action: "accept"})
	if !slices.Contains(g.Players[1].Hand, weapon) || g.Players[0].Weapon != nil || g.Players[2].HP != 3 {
		t.Fatal("明策应移交所选装备并由接收者对指定目标出杀")
	}
	g.Turn = 2
	g.damage(2, 0, 1, "skill")
	g.startTrick(2, 0, "duel")
	c := testCard("slash", heart, 7)
	g.startAttack(2, 0, &c)
	if g.Pending || g.Players[0].HP != 3 {
		t.Fatal("智迟应使随后使用的普通锦囊和杀无效")
	}
	g.TurnNumber++
	g.startAttack(2, 0, &c)
	if !g.Pending || g.PendingKind != "strike" {
		t.Fatal("新回合的杀应正常结算")
	}
}

func TestYijiangSanyaoAndZhiman(t *testing.T) {
	g := testRoom("masu", "zhangfei")
	costA, costB := testCard("jink", heart, 2), testCard("slash", spade, 10)
	armor := testCard("vine", club, 2)
	g.Players[0].Hand = []card{costA, costB}
	g.Players[1].Hand = []card{testCard("jink", heart, 5), testCard("slash", spade, 7)}
	g.Players[1].Armor = &armor
	testApply(t, &g, 0, move{Action: "skill", Skill: "sanyao", Choice: "health", Target: 1, CardIDs: []int{costA.ID}})
	if g.Prompt == nil || g.Prompt.Key != "zhiman" || g.Players[1].HP != 4 {
		t.Fatal("制蛮须在实际扣血前询问")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	testApply(t, &g, 0, move{Action: "skill", Skill: "area-pick", Choice: strconv.Itoa(armor.ID)})
	if g.Players[1].HP != 4 || g.Players[1].Armor != nil || !slices.Contains(g.Players[0].Hand, armor) {
		t.Fatal("制蛮应取消伤害并取得所选区域牌")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "sanyao", Choice: "hand", Target: 1, CardIDs: []int{costB.ID}})
	testApply(t, &g, 0, move{Action: "accept"})
	if g.Players[1].HP != 3 {
		t.Fatal("散谣的两个分支应分别可用；不发动制蛮时继续原伤害")
	}
}

func TestYijiangGanluAndBuyi(t *testing.T) {
	g := teamRoom("wuguotai", "guojia", "zhangfei", "zhaoyun")
	blade := testCard("blade", spade, 5)
	armor := testCard("silver_lion", club, 1)
	g.Players[0].Weapon, g.Players[1].Armor = &blade, &armor
	g.Players[1].HP = 3
	testApply(t, &g, 0, move{Action: "skill", Skill: "ganlu", Targets: []int{0, 1}})
	if g.Players[0].Armor == nil || *g.Players[0].Armor != armor || g.Players[1].Weapon == nil || *g.Players[1].Weapon != blade || g.Players[1].HP != 4 {
		t.Fatal("甘露须交换装备区，失去白银狮子时须回复体力")
	}
	trick := testCard("ex_nihilo", heart, 9)
	g.Players[1].HP = 1
	g.Players[1].Hand = []card{trick}
	g.Deck = []card{testCard("jink", heart, 3), testCard("slash", spade, 7)}
	g.damage(2, 1, 1, "skill")
	if g.Prompt == nil || g.Prompt.Key != "buyi" || g.Players[1].HP != 0 || len(g.Deck) != 2 {
		t.Fatal("须在求桃与遗计之前提供补益")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	data, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &g); err != nil {
		t.Fatal(err)
	}
	normalizeRoom(&g)
	testApply(t, &g, 0, move{Action: "skill", Skill: "area-pick", Choice: "hand:1"})
	if g.Pending || g.Players[1].HP != 1 || len(g.Players[1].Hand) != 2 || !slices.Contains(g.Discard, trick) {
		t.Fatal("重载后补益须能救起目标，再结算遗计")
	}
}

func TestYijiangZhenjun(t *testing.T) {
	g := testRoom("yujin", "zhangfei")
	g.Players[1].HP = 1
	c := testCard("slash", spade, 7)
	d := testCard("jink", heart, 3)
	armor := testCard("eight_diagram", spade, 2)
	g.Players[1].Hand, g.Players[1].Armor = []card{c, d}, &armor
	g.Deck = []card{testCard("slash", spade, 9), testCard("peach", heart, 5), testCard("jink", diamond, 9)}
	g.startTurn(0)
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Target: 1})
	testApply(t, &g, 0, move{Action: "skill", Skill: "area-pick", Choice: "hand:1"})
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "令目标摸牌"})
	if g.Pending || g.Players[1].Armor == nil || len(g.Players[1].Hand) != 2 || len(g.Players[0].Hand) != 2 {
		t.Fatal("镇军只应弃一张、按非装备牌数补牌，随后进入正常摸牌")
	}
}

func TestYijiangQiceAndZhiyu(t *testing.T) {
	g := testRoom("xunyou", "zhangfei")
	a, b := testCard("slash", spade, 6), testCard("jink", club, 6)
	x, y := testCard("slash", heart, 7), testCard("peach", diamond, 12)
	g.Players[0].Hand, g.Deck = []card{a, b}, []card{x, y}
	testApply(t, &g, 0, move{Action: "skill", Skill: "qice", Choice: "ex_nihilo"})
	if !slices.Equal(g.Discard, []card{a, b}) || !slices.Equal(g.Players[0].Hand, []card{y, x}) {
		t.Fatal("奇策应使用全部实体手牌，再走无中生有正常结算")
	}
	used := slices.IndexFunc(g.CombatEvents, func(event combatEvent) bool { return event.Card == "ex_nihilo" && event.Skill == "qice" })
	material := []combatCardFace{{Kind: "slash", Suit: spade, Rank: 6}, {Kind: "jink", Suit: club, Rank: 6}}
	if used < 0 || !slices.Equal(g.CombatEvents[used].Cards, material) {
		t.Fatalf("奇策应展示生效牌名和实际打出的杀、闪: %+v", g.CombatEvents)
	}
	if err := g.apply(0, move{Action: "skill", Skill: "qice", Choice: "ex_nihilo"}); err == nil {
		t.Fatal("同一出牌阶段不能再次发动奇策")
	}
	g.Deck = []card{testCard("jink", heart, 3)}
	g.Players[1].Hand = []card{testCard("slash", club, 7)}
	beforeDamage := len(g.CombatEvents)
	g.damage(1, 0, 1, "skill")
	start := len(g.CombatEvents)
	if slices.ContainsFunc(g.view(1).CombatEvents[beforeDamage:], func(event combatEvent) bool { return len(event.Cards) > 0 }) {
		t.Fatal("公开手牌前，对手不应收到整手牌面")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	testApply(t, &g, 1, move{Action: "skill", Skill: promptKind, CardIDs: []int{g.Players[1].Hand[0].ID}})
	if len(g.Players[1].Hand) != 0 || len(g.Players[0].Hand) != 3 {
		t.Fatal("智愚须先摸牌，再按全手牌颜色要求伤害来源弃一张手牌")
	}
	want := []combatCardFace{{Kind: "peach", Suit: diamond, Rank: 12}, {Kind: "slash", Suit: heart, Rank: 7}, {Kind: "jink", Suit: heart, Rank: 3}}
	for seat := range g.seatCount() {
		drawn, reveals := false, 0
		for _, event := range g.view(seat).CombatEvents[start:] {
			if event.Type == "draw" && event.Target == seat {
				drawn = true
			}
			if event.Type != "reveal" || event.Skill != "zhiyu" {
				continue
			}
			reveals++
			if !drawn || event.Source != seat || !slices.Equal(event.Cards, want) || event.Count != len(want) {
				t.Fatalf("席位 %d 应在摸牌后看到同一批完整牌面，收到 %+v", seat, event)
			}
		}
		if reveals != 1 {
			t.Fatalf("席位 %d 应收到一次整手亮牌，收到 %d 次", seat, reveals)
		}
	}
}

func TestYijiangDangxianAndFuli(t *testing.T) {
	g := testRoom("liaohua", "zhangfei")
	a, b := testCard("slash", spade, 6), testCard("slash", club, 6)
	g.Players[0].Hand = []card{a, b}
	g.Deck = []card{testCard("jink", diamond, 9), testCard("jink", heart, 6)}
	g.startTurn(0)
	if !g.DangxianPlay || len(g.Deck) != 2 {
		t.Fatal("当先须在判定和摸牌之前")
	}
	testApply(t, &g, 0, move{Action: "play", CardID: a.ID, Target: 1})
	testApply(t, &g, 1, move{Action: "accept"})
	testApply(t, &g, 0, move{Action: "end"})
	if g.DangxianPlay || g.Turn != 0 || len(g.Deck) != 0 || !g.canPlay(0, b) {
		t.Fatal("结束当先后应在同一回合走准备、判定、摸牌和常规出牌，杀的次数重新计算")
	}
	g.Players[0].HP = 1
	g.damage(1, 0, 2, "skill")
	testApply(t, &g, 0, move{Action: "skill", Skill: "fuli"})
	if g.Pending || g.Players[0].HP != 1 || !g.Players[0].FaceDown || !slices.Contains(g.Players[0].LimitedSkills, "fuli") {
		t.Fatal("伏枥须将体力回复至存活势力数并翻面，同场只能使用一次")
	}
}

func TestYijiangAnxuAndZhuiyi(t *testing.T) {
	g := teamRoom("bulianshi", "guanyu", "zhaoyun", "caocao")
	g.Players[1].HP = 2
	c := testCard("peach", heart, 4)
	g.Players[2].Hand = []card{c}
	g.Deck = []card{testCard("duel", spade, 1), testCard("slash", spade, 7), testCard("jink", heart, 5), testCard("slash", club, 8)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "anxu", Targets: []int{1, 2}})
	if g.PendingTarget != 1 || g.PendingAim != 2 {
		t.Fatal("安恤须由少手牌的一方选择")
	}
	testApply(t, &g, 1, move{Action: "skill", Skill: "area-pick", Choice: "hand:1"})
	if !slices.Contains(g.Players[1].Hand, c) || len(g.Players[0].Hand) != 1 {
		t.Fatal("安恤获得非黑桃牌时步练师须再摸一张")
	}
	g.Players[1].Hand = nil
	g.Players[2].HP = 2
	g.Players[0].HP = 1
	g.Turn = 1
	g.damage(1, 0, 1, "skill")
	normalizeRoom(&g)
	if !g.Players[0].Dead || g.Prompt == nil || g.Prompt.Key != "zhuiyi" || slices.Contains(g.Prompt.Eligible, 1) {
		t.Fatal("追忆须由阵亡者选择，排除击杀者")
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Target: 2})
	if g.Pending || g.Players[2].HP != 3 || len(g.Players[2].Hand) != 3 || !g.alive(2) {
		t.Fatalf("追忆须令所选角色回复一点体力并摸三张牌，当前体力 %d、手牌 %d、待响应 %t",
			g.Players[2].HP, len(g.Players[2].Hand), g.Pending)
	}
}

func TestYijiangLihuoAndChunlao(t *testing.T) {
	g := teamRoom("chengpu", "sunquan", "zhangfei", "zhaoyun")
	s := testCard("slash", spade, 6)
	wine := testCard("thunder_slash", spade, 8)
	g.Players[0].Hand = []card{s, wine}
	testApply(t, &g, 0, move{Action: "skill", Skill: "lihuo", Choice: "fire_slash", CardIDs: []int{s.ID}, Targets: []int{1, 3}})
	testApply(t, &g, 1, move{Action: "accept"})
	if g.Players[0].HP != 4 {
		t.Fatal("须等火杀的所有目标结算后才失去体力")
	}
	testApply(t, &g, 3, move{Action: "accept"})
	if g.Players[0].HP != 3 || g.Players[1].HP != 3 || g.Players[3].HP != 3 {
		t.Fatal("疠火应命中两个目标，且仅失去一点体力")
	}
	testApply(t, &g, 0, move{Action: "end"})
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, CardIDs: []int{wine.ID}})
	g.Players[1].HP = 1
	g.damage(2, 1, 1, "skill")
	for i := 0; g.Pending && g.PendingTarget != 0 && i < g.seatCount(); i++ {
		testApply(t, &g, g.PendingTarget, move{Action: "accept"})
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "chunlao", Choice: strconv.Itoa(wine.ID)})
	if g.Players[1].HP != 1 || len(g.Players[0].Chun) != 0 || g.Pending {
		t.Fatal("无桃时也应能消耗醇救援")
	}
}

func TestYijiangGongqiAndJiefan(t *testing.T) {
	g := teamRoom("handang", "sunquan", "zhangfei", "zhaoyun")
	w := testCard("spear", spade, 12)
	g.Players[0].Weapon = &w
	weapon := testCard("crossbow", club, 1)
	g.Players[2].Weapon = &weapon
	testApply(t, &g, 0, move{Action: "skill", Skill: "gongqi", CardIDs: []int{w.ID}})
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Target: 2})
	testApply(t, &g, 0, move{Action: "skill", Skill: "area-pick", Choice: strconv.Itoa(weapon.ID)})
	if g.attackRange(0) < g.distance(0, 2) || g.Players[2].Weapon != nil {
		t.Fatal("弓骑应扩展攻击范围并能弃目标装备")
	}
	g.Players[2].Hand = []card{weapon}
	g.Deck = []card{testCard("slash", spade, 8), testCard("peach", heart, 9)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "jiefan", Target: 1})
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "令其摸牌"})
	testApply(t, &g, 2, move{Action: "skill", Skill: promptKind, Choice: "弃置武器", CardIDs: []int{weapon.ID}})
	if g.Pending || len(g.Players[1].Hand) != 1 || !slices.Contains(g.Players[0].LimitedSkills, "jiefan") {
		t.Fatal("解烦须让范围内角色依次决策，有人选择弃武器时不会令目标摸牌")
	}
}
