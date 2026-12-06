package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"
)

func TestAIFazhengCombinesXuanhuoAndEnyuan(t *testing.T) {
	for _, tc := range []struct {
		name    string
		kill    bool
		armored bool
	}{
		{name: "敌方藤甲时多拿一张", armored: true},
		{name: "普通命中与多摸一张相当时优先拿牌"},
		{name: "对一血敌人优先出杀", kill: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := teamRoom("fazheng", "caoren", "zhangfei", "sunquan")
			g.AwaitingDraw, g.DrawCount, g.TablePhase = true, 2, "draw"
			first, second, bonus := testCard("slash", spade, 7), testCard("jink", diamond, 2), testCard("peach", heart, 3)
			g.Deck = []card{bonus, second, first}
			vine := testCard("vine", club, 2)
			g.Players[3].Armor = &vine
			if tc.kill {
				g.Players[1].HP = 1
			} else if tc.armored {
				armor := testCard("vine", spade, 2)
				g.Players[1].Armor = &armor
			}
			if err := g.stepAI(0, aiStandard); err != nil {
				t.Fatal(err)
			}
			if g.Prompt == nil || g.Prompt.Key != "xuanhuo-aim" || g.Prompt.Aim != 2 || !slices.Equal(g.Players[2].Hand, []card{first, second}) || len(g.Players[0].Hand) != 0 {
				t.Fatalf("应让队友摸两张并指定杀的目标: %v，%+v", g.Log, g.Prompt)
			}
			if err := g.stepAI(0, aiStandard); err != nil {
				t.Fatal(err)
			}
			if g.Prompt == nil || g.Prompt.Key != "xuanhuo-choice" || g.Prompt.Aim != 1 {
				t.Fatalf("应指定可被队友攻击的敌方角色: %+v", g.Prompt)
			}
			if err := g.stepAI(2, aiStandard); err != nil {
				t.Fatal(err)
			}
			if tc.kill {
				if g.PendingKind != "strike" || g.PendingSource != 2 || g.PendingTarget != 1 || len(g.Players[2].Hand) != 2 {
					t.Fatalf("有击杀机会时，队友应出杀并保留摸到的牌: %v", g.Log)
				}
				return
			}
			if g.PendingKind != "area-pick" || g.PendingAim != 2 {
				t.Fatalf("出杀收益不超过额外摸牌时应选交牌: %v", g.Log)
			}
			for range 2 {
				if err := g.stepAI(0, aiStandard); err != nil {
					t.Fatal(err)
				}
			}
			if g.Prompt == nil || g.Prompt.Key != "enyuan-draw" || g.Prompt.Aim != 2 {
				t.Fatalf("法正获得两张牌后应触发恩怨: %+v", g.Prompt)
			}
			if err := g.stepAI(0, aiStandard); err != nil {
				t.Fatal(err)
			}
			if g.Pending || g.TablePhase != "play" || len(g.Players[0].Hand) != 2 || !slices.Equal(g.Players[2].Hand, []card{bonus}) {
				t.Fatalf("眩惑加恩怨应让己方共获得三张牌并进入出牌阶段: %v", g.Log)
			}
		})
	}
}

func TestAIFazhengKeepsOrdinaryDrawAgainstEnemy(t *testing.T) {
	g := testRoom("fazheng", "caocao")
	g.AwaitingDraw, g.DrawCount, g.TablePhase = true, 2, "draw"
	g.Deck = []card{testCard("slash", spade, 7), testCard("jink", diamond, 2)}
	if err := g.stepAI(0, aiExpert); err != nil {
		t.Fatal(err)
	}
	if g.Pending || len(g.Players[0].Hand) != 2 || len(g.Players[1].Hand) != 0 {
		t.Fatalf("对手能反过来攻击法正时应正常摸牌: %v", g.Log)
	}
}

func TestAIDrawPrefersTakingFromEnemy(t *testing.T) {
	for _, enemyHasCards := range []bool{true, false} {
		g := teamRoom("zhangliao", "caocao", "zhaoyun", "sunquan")
		g.AwaitingDraw, g.DrawCount, g.TablePhase = true, 2, "draw"
		g.Deck = []card{testCard("slash", spade, 7), testCard("jink", diamond, 2)}
		friendCard, enemyCard := testCard("peach", heart, 3), testCard("duel", club, 1)
		g.Players[2].Hand = []card{friendCard}
		if enemyHasCards {
			g.Players[1].Hand = []card{enemyCard}
		}
		if err := g.stepAI(0, aiStandard); err != nil {
			t.Fatal(err)
		}
		if len(g.Players[0].Hand) != 2 || !slices.Equal(g.Players[2].Hand, []card{friendCard}) ||
			slices.Contains(g.Players[0].Hand, enemyCard) != enemyHasCards {
			t.Fatalf("突袭应从敌方拿牌，只有队友有牌时正常摸牌: %v", g.Log)
		}
	}
}

func TestAIHaoshiKeepsExtraCardsOnItsTeam(t *testing.T) {
	for _, receiver := range []int{1, 2} {
		g := teamRoom("lusu", "caocao", "zhaoyun", "sunquan")
		g.AwaitingDraw, g.DrawCount, g.TablePhase = true, 2, "draw"
		for range 4 {
			g.Players[0].Hand = append(g.Players[0].Hand, testCard("slash", club, 3))
			g.Deck = append(g.Deck, testCard("jink", heart, 4))
		}
		for _, seat := range []int{1, 2, 3} {
			if seat != receiver {
				g.Players[seat].Hand = []card{testCard("slash", spade, 5)}
			}
		}
		if err := g.stepAI(0, aiExpert); err != nil {
			t.Fatal(err)
		}
		if receiver == 1 {
			if g.Pending || len(g.Players[0].Hand) != 6 || len(g.Players[1].Hand) != 0 {
				t.Fatalf("好施只能交给对手时应正常摸两张: %v", g.Log)
			}
			continue
		}
		if g.Prompt == nil || g.Prompt.Key != "haoshi-give" || !slices.Equal(g.Prompt.Eligible, []int{2}) {
			t.Fatalf("额外摸牌可以留在己方时应发动好施: %+v", g.Prompt)
		}
		if err := g.stepAI(0, aiExpert); err != nil {
			t.Fatal(err)
		}
		if len(g.Players[0].Hand) != 4 || len(g.Players[2].Hand) != 4 || g.Pending {
			t.Fatalf("己方应保留好施摸到的四张牌: %v", g.Log)
		}
	}
}

func TestAIBeigeConsidersAttackerAndVictimTeams(t *testing.T) {
	for _, tc := range []struct {
		name           string
		source, target int
		invoke         bool
	}{
		{"队友杀敌", 0, 1, false},
		{"敌方杀队友", 1, 0, true},
		{"敌方内斗", 1, 3, false},
		{"己方内斗", 0, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := teamRoom("manchong", "zhangfei", "caiwenji", "jie_zhangliao")
			owner := &g.Players[2]
			owner.ID, owner.Name = computerID, "电脑队友"
			peach := testCard("peach", heart, 3)
			cost := testCard("slash", diamond, 7)
			judge := testCard("jink", spade, 2)
			owner.Hand = []card{peach, cost}
			g.Deck = []card{judge}

			g.dealDamage(tc.source, tc.target, 1, "strike", true)
			invoked := slices.Contains(g.Log, "蔡文姬 发动「悲歌」")
			if tc.invoke {
				if !invoked || !g.Players[tc.source].FaceDown || !slices.Equal(owner.Hand, []card{peach}) || len(g.Deck) != 0 {
					t.Fatalf("悲歌应优先保留桃，并以黑桃判定令伤害来源翻面，战报 %v", g.Log)
				}
			} else if invoked || g.Players[tc.source].FaceDown || !slices.Equal(owner.Hand, []card{peach, cost}) || !slices.Equal(g.Deck, []card{judge}) {
				t.Fatalf("本次伤害应跳过悲歌，无须弃牌或判定，战报 %v", g.Log)
			}
		})
	}
}

func TestAIStandardChoosesBothCollateralTargets(t *testing.T) {
	g := threeVThreeBattle()
	g.Players[0].Hand = []card{testCard("collateral", club, 12)}
	g.Players[5].HP = 1
	weapon := testCard("spear", spade, 12)
	g.Players[3].Weapon = &weapon
	if err := g.stepAI(0, aiStandard); err != nil {
		t.Fatalf("基础电脑应同时提交合法持刀者和被杀目标: %v", err)
	}
	if g.PendingKind != "collateral" || g.PendingTarget != 3 || !slices.Contains(g.collateralVictims(3), g.PendingAim) {
		t.Fatal("低体力但未装备武器的角色不能成为持刀者")
	}
	if g.sameTeam(0, g.PendingAim) {
		t.Fatalf("被杀目标应是使用者的敌方，实际 %d", g.PendingAim)
	}
}

func TestAIStandardIncludesXianzhenTargetWhenAddingSlashTarget(t *testing.T) {
	g := threeVThreeBattle()
	g.Players[0].Role = "gaoshun"
	g.Players[0].XianzhenTarget = 4
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	weapon := testCard("spear", spade, 12)
	g.Players[0].Weapon = &weapon
	g.Players[1].HP, g.Players[5].HP = 1, 2
	if err := g.stepAI(0, aiStandard); err != nil {
		t.Fatalf("基础电脑应选择合法的陷阵额外目标: %v", err)
	}
	if g.PendingKind != "strike" || g.PendingTarget != 1 {
		t.Fatal("应先结算普通目标")
	}
	testApply(t, g, 1, move{Action: "accept"})
	if g.PendingKind != "strike" || g.PendingTarget != 3 {
		t.Fatal("额外目标须是陷阵拼点获胜指定的角色")
	}
}

func TestAIExpertUsesRedSlashAgainstRenwangShield(t *testing.T) {
	for _, difficulty := range []int{aiStandard, aiExpert, aiHell} {
		shield := card{ID: 108, Kind: "renwang_shield", Suit: club}
		g := room{Phase: playing, Solo: true, Turn: 1, Players: [seatLimit]player{
			{ID: 1, Role: "xiahoudun", HP: 4, MaxHP: 4, Armor: &shield},
			{ID: computerID, Role: "zhangfei", HP: 4, MaxHP: 4, Hand: []card{
				{ID: 1, Kind: "slash", Suit: spade}, {ID: 22, Kind: "slash", Suit: heart},
			}},
		}}
		if err := g.stepAI(1, difficulty); err != nil {
			t.Fatal(err)
		}
		want := heart
		if difficulty == aiStandard {
			want = spade
		}
		if len(g.CombatEvents) == 0 || g.CombatEvents[0].Suit != want {
			t.Fatalf("难度 %d 使用的杀不符合预期: %+v", difficulty, g.CombatEvents)
		}
	}
}

func TestAIUsesElementalSlashAgainstVine(t *testing.T) {
	for _, tc := range []struct {
		kind, suit string
		damage     int
	}{{"fire_slash", heart, 2}, {"thunder_slash", spade, 1}} {
		for _, difficulty := range []int{aiStandard, aiExpert, aiHell} {
			g := testRoom("xiahoushi", "menghuo")
			normal, elemental := testCard("slash", club, 6), testCard(tc.kind, tc.suit, 7)
			vine := testCard("vine", club, 2)
			g.Players[0].Hand, g.Players[1].Armor = []card{normal, elemental}, &vine
			if err := g.stepAI(0, difficulty); err != nil {
				t.Fatal(err)
			}
			if g.PendingKind != "strike" || g.LastSlashCard == nil || g.LastSlashCard.ID != elemental.ID {
				t.Fatalf("难度 %d 对藤甲应使用 %s", difficulty, tc.kind)
			}
			testApply(t, &g, 1, move{Action: "accept"})
			if g.Players[1].HP != g.Players[1].MaxHP-tc.damage {
				t.Fatalf("%s 应造成 %d 点伤害", tc.kind, tc.damage)
			}
		}
	}
}

func TestAIFocusesSupportWhenChoosingAnAttack(t *testing.T) {
	for _, tc := range []struct {
		name         string
		other        string
		otherHP      int
		otherSkill   string
		supportHorse bool
		expected     int
	}{
		{"优先压制辅助", "zhangfei", 4, "", false, 3},
		{"避开受伤能补牌的武将", "guojia", 2, "", false, 3},
		{"避开同时有英魂的辅助", "lusu", 2, "yinghun", false, 3},
		{"可击倒时收掉卖血武将", "guojia", 1, "", false, 1},
		{"辅助超出杀的距离时攻击其他对手", "guojia", 3, "", true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, kind := range []string{"slash", "duel", "wusheng"} {
				if tc.supportHorse && kind != "slash" {
					continue
				}
				for difficulty := aiStandard; difficulty <= aiHell; difficulty++ {
					g := teamRoom("zhangfei", tc.other, "zhangfei", "liubei")
					g.Players[1].HP = tc.otherHP
					if tc.otherSkill != "" {
						g.Players[1].AcquiredSkills = []string{tc.otherSkill}
					}
					if tc.supportHorse {
						horse := testCard("dilu", club, 5)
						g.Players[3].HorsePlus = &horse
					}
					if kind == "wusheng" {
						g.Players[0].Role = "guanyu"
						g.Players[0].Hand = []card{testCard("jink", heart, 7)}
					} else {
						g.Players[0].Hand = []card{testCard(kind, spade, 7)}
					}
					if err := g.stepAI(0, difficulty); err != nil {
						t.Fatalf("难度 %d 使用 %s 失败: %v", difficulty, kind, err)
					}
					if !g.Pending || g.PendingTarget != tc.expected {
						t.Fatalf("难度 %d 使用 %s 应攻击 %d 号位，实际结算 %+v", difficulty, kind, tc.expected+1, g.currentSpec())
					}
				}
			}
		})
	}
}

func TestAIWushengSkipsWhenEveryEnemyHasKongcheng(t *testing.T) {
	g := testRoom("guanyu", "zhugeliang")
	material := testCard("jink", diamond, 2)
	g.Players[0].Hand = []card{material}
	if err := g.stepAI(0, aiStandard); err != nil {
		t.Fatal(err)
	}
	if g.Turn != 1 || len(g.Players[0].Hand) != 1 || g.Players[0].Hand[0] != material {
		t.Fatal("没有合法敌方目标时，电脑应保留方块牌并结束回合")
	}
}

func TestAIQiangxiFocusesSupport(t *testing.T) {
	for difficulty := aiStandard; difficulty <= aiHell; difficulty++ {
		g := teamRoom("dianwei", "guojia", "zhangfei", "liubei")
		g.Players[1].HP = 2
		if err := g.stepAI(0, difficulty); err != nil {
			t.Fatal(err)
		}
		if g.Players[1].HP != 2 || g.Players[3].HP != 3 {
			t.Fatalf("难度 %d 的强袭应优先压制刘备", difficulty)
		}
	}
}

func TestAITeammatesKeepAttackingTheSameSupport(t *testing.T) {
	g := threeVThreeBattle()
	g.Players[1].Role, g.Players[3].Role, g.Players[5].Role = "guojia", "huatuo", "lusu"
	g.Players[1].HP, g.Players[3].HP, g.Players[5].HP = 2, 3, 3
	for _, seat := range []int{0, 2} {
		weapon := testCard("spear", spade, 12)
		g.Players[seat].Weapon = &weapon
		g.Turn = seat
		g.Players[seat].Hand = []card{testCard("slash", spade, 7)}
		if err := g.stepAI(seat, aiHell); err != nil {
			t.Fatal(err)
		}
		if !g.Pending || g.PendingKind != "strike" || g.PendingTarget != 3 {
			t.Fatalf("%d 号位应集火华佗: %+v", seat+1, g.currentSpec())
		}
		testApply(t, g, 3, move{Action: "accept"})
	}
	if g.Players[3].HP != 1 || g.Players[1].HP != 2 || g.Players[5].HP != 3 {
		t.Fatal("两次攻击应由同一名辅助承受")
	}
}

func TestAIHulaoBossFocusesSupport(t *testing.T) {
	for difficulty := aiStandard; difficulty <= aiHell; difficulty++ {
		g := hulaoTestBattle()
		bossSeat := g.Hulao.bossSeat()
		g.Turn = bossSeat
		g.Players[0].Role, g.Players[0].HP = "guojia", 2
		g.Players[2].Role = "liubei"
		g.Players[bossSeat].Hand = []card{testCard("slash", spade, 7)}
		if err := g.stepAI(bossSeat, difficulty); err != nil {
			t.Fatal(err)
		}
		if !g.Pending || g.PendingKind != "strike" || g.PendingTarget != 2 {
			t.Fatalf("难度 %d 的守将应攻击联军辅助: %+v", difficulty, g.currentSpec())
		}
	}
}

func TestAIExpertProtectsAlliesAndKeepsIncompleteGuards(t *testing.T) {
	// 两方交叉入座：单号位和双号位分属两方。
	g := room{Phase: playing, TwoVTwo: true, Turn: 0, Players: [seatLimit]player{
		{ID: computerID, Role: "yuanshao", HP: 3, MaxHP: 4, Hand: []card{{ID: 75, Kind: "savage_assault", Suit: spade}}},
		{ID: 3, Role: "menghuo", HP: 4, MaxHP: 4},
		{ID: 2, Role: "xiahoudun", HP: 1, MaxHP: 4},
		{ID: 4, Role: "xiahoudun", HP: 4, MaxHP: 4},
	}}
	if got := g.aiTactics(0, aiExpert).play(); got.Action != "end" {
		t.Fatalf("应保留会危及队友的南蛮入侵: %+v", got)
	}
	g.Players[0].Hand = []card{{ID: 31, Kind: "jink", Suit: heart}}
	g.startPending("strike", 1, 0, 1)
	g.PendingGuard = 2
	if got, chosen := g.aiTactics(0, aiExpert).response(); !chosen || got.Action != "accept" {
		t.Fatalf("只有一张闪时应保留手牌: %+v", got)
	}
	g.resetPending()
	g.Players[0] = player{ID: computerID, Role: "sunshangxiang", HP: 3, MaxHP: 3, Hand: []card{
		{ID: 31, Kind: "jink", Suit: heart}, {ID: 32, Kind: "jink", Suit: heart},
	}}
	if err := g.stepAI(0, aiExpert); err != nil {
		t.Fatal(err)
	}
	if g.Players[2].HP != 2 {
		t.Fatal("即使自己满血，高手难度也应优先用结姻救助低体力队友")
	}
}

func TestAIKeepsPeachForRecurringInjurySkills(t *testing.T) {
	for _, tc := range []struct {
		name     string
		role     string
		hp       int
		acquired []string
	}{
		{name: "孙坚三血保留下一回合英魂", role: "sunjian", hp: 3},
		{name: "孙坚两血保留英魂收益", role: "sunjian", hp: 2},
		{name: "觉醒孙策按已获得的英魂判断", role: "sunce", hp: 2, acquired: []string{"yingzi", "yinghun"}},
		{name: "孟获保留再起收益", role: "menghuo", hp: 2},
		{name: "张春华保留伤逝收益", role: "zhangchunhua", hp: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for difficulty := aiStandard; difficulty <= aiHell; difficulty++ {
				g := testRoom(tc.role, "liubei")
				peach := testCard("peach", heart, 3)
				p := &g.Players[0]
				p.ID, p.HP, p.AcquiredSkills = computerID, tc.hp, tc.acquired
				p.Hand = []card{peach, testCard("jink", heart, 2)}
				g.Players[1].ID = 1
				g.Players[1].Hand = []card{testCard("jink", diamond, 2)}
				if err := g.stepAI(0, difficulty); err != nil {
					t.Fatal(err)
				}
				if p.HP != tc.hp || !slices.Contains(p.Hand, peach) || g.Turn != 1 {
					t.Fatalf("难度 %d 应留桃进入对方回合，实际体力 %d、手牌 %+v", difficulty, p.HP, p.Hand)
				}
				if g.hasSkill(0, "yinghun") {
					if err := g.stepAI(1, difficulty); err != nil {
						t.Fatal(err)
					}
					if !slices.ContainsFunc(g.CombatEvents, func(event combatEvent) bool { return event.Skill == "yinghun" }) {
						t.Fatalf("难度 %d 下一回合应实际发动英魂", difficulty)
					}
				}
			}
		})
	}
}

func TestAIUsesPeachToSaveKeyCardsOrSurvive(t *testing.T) {
	for _, tc := range []struct {
		name   string
		role   string
		hp     int
		hand   []string
		exempt bool
		heal   bool
	}{
		{name: "避免弃掉闪和无懈", role: "sunjian", hp: 2, hand: []string{"peach", "jink", "jink", "nullification"}, heal: true},
		{name: "只会弃掉多余的杀则留桃", role: "sunjian", hp: 3, hand: []string{"peach", "slash", "jink", "nullification"}},
		{name: "消耗一张桃仅换留一张桃则留桃", role: "sunjian", hp: 3, hand: []string{"peach", "peach", "peach", "peach"}},
		{name: "免弃牌不用吃桃保护", role: "sunjian", hp: 3, hand: []string{"peach", "jink", "jink", "nullification"}, exempt: true},
		{name: "一血优先回复", role: "sunjian", hp: 1, hand: []string{"peach"}, heal: true},
		{name: "遗计需要新伤害仍正常吃桃", role: "guojia", hp: 2, hand: []string{"peach", "jink"}, heal: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for difficulty := aiStandard; difficulty <= aiHell; difficulty++ {
				g := testRoom(tc.role, "liubei")
				p := &g.Players[0]
				p.ID, p.HP, p.SlashUsed = computerID, tc.hp, 1
				g.Players[1].ID = 1
				keyCards := map[string]int{"jink": 0, "nullification": 0}
				for _, kind := range tc.hand {
					p.Hand = append(p.Hand, testCard(kind, heart, 3))
					if _, important := keyCards[kind]; important {
						keyCards[kind]++
					}
				}
				if tc.exempt {
					p.LuoshenCards = []int{p.Hand[len(p.Hand)-1].ID}
				}
				if err := g.stepAI(0, difficulty); err != nil {
					t.Fatal(err)
				}
				wantHP := tc.hp
				if tc.heal {
					wantHP++
				}
				if p.HP != wantHP {
					t.Fatalf("难度 %d 体力应为 %d，实际 %d", difficulty, wantHP, p.HP)
				}
				for _, c := range p.Hand {
					if _, important := keyCards[c.Kind]; important {
						keyCards[c.Kind]--
					}
				}
				for kind, missing := range keyCards {
					if missing > 0 {
						t.Fatalf("难度 %d 未保住关键牌 %s，手牌 %+v", difficulty, kind, p.Hand)
					}
				}
			}
		})
	}
}

func TestAIDelaysPeachUntilAfterOtherCards(t *testing.T) {
	for difficulty := aiStandard; difficulty <= aiHell; difficulty++ {
		g := testRoom("sunjian", "liubei")
		p := &g.Players[0]
		p.ID, p.HP = computerID, 3
		g.Players[1].ID = 1
		peach, armor := testCard("peach", heart, 3), testCard("eight_diagram", spade, 2)
		p.Hand = []card{peach, testCard("nullification", club, 12), testCard("jink", heart, 2), armor}
		if err := g.stepAI(0, difficulty); err != nil {
			t.Fatal(err)
		}
		if p.HP != 3 || p.Armor == nil || p.Armor.ID != armor.ID {
			t.Fatalf("难度 %d 应先用八卦阵腾出手牌空间", difficulty)
		}
		if err := g.stepAI(0, difficulty); err != nil {
			t.Fatal(err)
		}
		if p.HP != 3 || !slices.Contains(p.Hand, peach) || g.Turn != 1 {
			t.Fatalf("难度 %d 装备后无需弃牌，应留桃结束回合", difficulty)
		}
	}
}

func TestAITradesHealthOnlyWhenItCanBenefit(t *testing.T) {
	for _, tc := range []struct {
		name       string
		role       string
		sourceRole string
		pending    string
		hp         int
		sourceHP   int
		damage     int
		difficulty int
		take       bool
	}{
		{"基础遗计可留闪", "guojia", "liubei", "strike", 3, 4, 1, aiStandard, true},
		{"基础面对还可能连用杀的角色先防御", "guojia", "zhangfei", "strike", 3, 4, 1, aiStandard, false},
		{"高手放弃南蛮响应发动遗计", "guojia", "zhangfei", "savage", 3, 4, 1, aiExpert, true},
		{"无受伤收益时正常出闪", "liubei", "zhangfei", "strike", 3, 4, 1, aiHell, false},
		{"只剩两血时先防御", "guojia", "zhangfei", "strike", 2, 4, 1, aiHell, false},
		{"两点伤害时先防御", "guojia", "zhangfei", "strike", 3, 4, 2, aiExpert, false},
		{"绝情造成体力流失时不为遗计卖血", "guojia", "zhangchunhua", "strike", 3, 3, 1, aiHell, false},
		{"有机会打赢决斗时继续出杀", "guojia", "zhangfei", "duel", 3, 1, 1, aiExpert, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply := testCard("jink", heart, 2)
			if tc.pending != "strike" {
				reply = testCard("slash", spade, 7)
			}
			g := room{Phase: playing, Solo: true, Turn: 0, Players: [seatLimit]player{
				{ID: 1, Role: tc.sourceRole, HP: tc.sourceHP, MaxHP: 4, Hand: []card{testCard("slash", club, 2)}},
				{ID: computerID, Role: tc.role, HP: tc.hp, MaxHP: 4, Hand: []card{reply}},
			}, Deck: []card{testCard("peach", heart, 3), testCard("jink", diamond, 3)}}
			g.startPending(tc.pending, 0, 1, tc.damage)
			if err := g.stepAI(1, tc.difficulty); err != nil {
				t.Fatal(err)
			}
			wantHP := tc.hp
			if tc.take {
				wantHP--
			}
			p := &g.Players[1]
			if p.HP != wantHP || slices.Contains(p.Hand, reply) != tc.take {
				t.Fatalf("响应结算错误，体力 %d，手牌 %+v", p.HP, p.Hand)
			}
			if tc.take && !slices.ContainsFunc(g.CombatEvents, func(event combatEvent) bool { return event.Skill == "yiji" }) {
				t.Fatal("卖血后应实际发动遗计")
			}
		})
	}
}

func TestAIHealthTradeProtectsChainedAlly(t *testing.T) {
	g := room{Phase: playing, TwoVTwo: true, Turn: 2, Players: [seatLimit]player{
		{ID: computerID, Role: "guojia", HP: 3, MaxHP: 3, Chained: true, Hand: []card{testCard("jink", heart, 2)}},
		{ID: 2, Role: "liubei", HP: 1, MaxHP: 4, Chained: true},
		{ID: 3, Role: "zhangfei", HP: 4, MaxHP: 4},
		{ID: 4, Role: "machao", HP: 4, MaxHP: 4},
	}, Deck: []card{testCard("peach", heart, 3), testCard("jink", diamond, 3)}}
	g.startPending("strike", 2, 0, 1)
	g.PendingNature = "fire"
	if err := g.stepAI(0, aiHell); err != nil {
		t.Fatal(err)
	}
	if g.Players[0].HP != 3 || g.Players[1].HP != 1 || len(g.Players[0].Hand) != 0 {
		t.Fatal("火杀会传导给队友时应出闪")
	}
}

func TestAIUsesDamageSkillAfterKeepingItsResponse(t *testing.T) {
	t.Run("绝情造成体力流失时用诈降补牌", func(t *testing.T) {
		jink := testCard("jink", heart, 2)
		g := room{Phase: playing, Solo: true, Turn: 0, Players: [seatLimit]player{
			{ID: 1, Role: "zhangchunhua", HP: 3, MaxHP: 3},
			{ID: computerID, Role: "huanggai", HP: 3, MaxHP: 4, Hand: []card{jink}},
		}, Deck: []card{testCard("peach", heart, 3), testCard("jink", diamond, 3), testCard("slash", spade, 7)}}
		g.startPending("strike", 0, 1, 1)
		if err := g.stepAI(1, aiExpert); err != nil {
			t.Fatal(err)
		}
		p := &g.Players[1]
		if p.HP != 2 || len(p.Hand) != 4 || !slices.Contains(p.Hand, jink) {
			t.Fatal("黄盖应通过失去体力触发诈降并保留闪")
		}
	})
	t.Run("奸雄回收已公开的伤害牌", func(t *testing.T) {
		slash, jink := testCard("slash", club, 2), testCard("jink", heart, 2)
		g := room{Phase: playing, Solo: true, Turn: 0, Players: [seatLimit]player{
			{ID: 1, Role: "liubei", HP: 4, MaxHP: 4, Hand: []card{slash}},
			{ID: computerID, Role: "caocao", HP: 4, MaxHP: 4, Hand: []card{jink}},
		}}
		if err := g.apply(0, move{Action: "play", CardID: slash.ID, Target: 1}); err != nil {
			t.Fatal(err)
		}
		if err := g.stepAI(1, aiExpert); err != nil {
			t.Fatal(err)
		}
		p := &g.Players[1]
		if p.HP != 3 || !slices.Contains(p.Hand, jink) || !slices.ContainsFunc(p.Hand, func(c card) bool { return c.ID == slash.ID }) {
			t.Fatal("曹操应承受一伤，通过奸雄回收已公开的杀")
		}
	})
	t.Run("权计保留闪并置权", func(t *testing.T) {
		jink := testCard("jink", heart, 2)
		g := room{Phase: playing, Solo: true, Turn: 0, Players: [seatLimit]player{
			{ID: 1, Role: "liubei", HP: 4, MaxHP: 4},
			{ID: computerID, Role: "zhonghui", HP: 4, MaxHP: 4, Hand: []card{jink}},
		}, Deck: []card{testCard("slash", club, 2)}}
		g.startPending("strike", 0, 1, 1)
		for range 3 {
			if err := g.stepAI(1, aiExpert); err != nil {
				t.Fatal(err)
			}
		}
		p := &g.Players[1]
		if p.HP != 3 || len(p.Fields) != 1 || !slices.Contains(p.Hand, jink) || g.Pending {
			t.Fatal("钟会应承受一伤，发动权计并把较低价值的牌置为权")
		}
	})
	t.Run("基础节命选择缺牌的队友", func(t *testing.T) {
		g := room{Phase: playing, TwoVTwo: true, Turn: 1, Players: [seatLimit]player{
			{ID: computerID, Role: "xunyu", HP: 3, MaxHP: 3, Hand: []card{testCard("jink", heart, 2)}},
			{ID: 3, Role: "zhangfei", HP: 4, MaxHP: 4},
			{ID: 2, Role: "liubei", HP: 2, MaxHP: 4},
			{ID: 4, Role: "machao", HP: 4, MaxHP: 4},
		}, Deck: []card{testCard("peach", heart, 3), testCard("jink", diamond, 3), testCard("slash", spade, 7), testCard("slash", club, 2)}}
		g.startPending("archery", 1, 0, 1)
		for range 2 {
			if err := g.stepAI(0, aiStandard); err != nil {
				t.Fatal(err)
			}
		}
		if g.Players[0].HP != 2 || len(g.Players[2].Hand) != 4 || len(g.Players[1].Hand) != 0 || len(g.Players[3].Hand) != 0 || g.Pending {
			t.Fatal("荀彧应承受一伤并用节命为缺牌队友补牌")
		}
	})
	t.Run("御策响应优先保全本队", func(t *testing.T) {
		cost := testCard("dismantlement", spade, 3)
		g := room{Phase: playing, Solo: true, Turn: 0, Players: [seatLimit]player{
			{ID: computerID, Role: "liubei", HP: 4, MaxHP: 4, Hand: []card{cost}},
			{ID: computerID, Role: "manchong", HP: 3, MaxHP: 3, Hand: []card{testCard("jink", heart, 2)}},
		}}
		g.damage(0, 1, 1, "strike")
		if err := g.stepAI(1, aiExpert); err != nil {
			t.Fatal(err)
		}
		if err := g.stepAI(0, aiExpert); err != nil {
			t.Fatal(err)
		}
		if g.Players[1].HP != 2 || len(g.Players[0].Hand) != 0 || !slices.Contains(g.Discard, cost) {
			t.Fatal("敌方御策应优先弃置可用牌，避免让对方回血")
		}
	})
}

func TestAIHellCountsPublicCardsButCannotSeeHiddenCards(t *testing.T) {
	g := room{Phase: playing, Solo: true, Turn: 1, Players: [seatLimit]player{
		{ID: 1, Role: "xiahoudun", HP: 2, MaxHP: 4, Hand: []card{
			{ID: 2, Kind: "slash"}, {ID: 3, Kind: "slash"}, {ID: 4, Kind: "slash"}, {ID: 5, Kind: "slash"}, {ID: 6, Kind: "slash"},
		}},
		{ID: computerID, Role: "xiahoudun", HP: 4, MaxHP: 4, Hand: []card{
			{ID: 22, Kind: "slash", Suit: heart}, {ID: 88, Kind: "dismantlement", Suit: spade},
		}},
	}}
	for i, entry := range fullDeck {
		switch entry.kind {
		case "jink":
			g.discardPublic(card{ID: i + 1, Kind: entry.kind, Suit: entry.suit, Rank: entry.rank})
		case "peach":
			g.Deck = append(g.Deck, card{ID: i + 1, Kind: entry.kind, Suit: entry.suit, Rank: entry.rank})
		}
	}
	expert := g.aiTactics(1, aiExpert)
	hell := g.aiTactics(1, aiHell)
	if expert.responseChance(0, "jink", 1) <= 0 || hell.responseChance(0, "jink", 1) != 0 {
		t.Fatal("地狱难度应记住所有已公开离开牌堆的闪")
	}
	if expert.play().CardID != 88 || hell.play().CardID != 22 {
		t.Fatal("公开记牌应改变出牌选择")
	}
	original := hell.play()
	g.Players[0].Hand[0], g.Deck[0] = g.Deck[0], g.Players[0].Hand[0]
	slices.Reverse(g.Deck)
	g.Discard = slices.Insert(g.Discard, 0, card{ID: 102, Kind: "nullification"})
	if actual := g.aiTactics(1, aiHell); !reflect.DeepEqual(original, actual.play()) ||
		!reflect.DeepEqual(hell.remaining, actual.remaining) {
		t.Fatal("交换隐藏手牌或牌堆顺序不应改变地狱难度的决定")
	}
	g.removeDiscard(g.Discard[1])
	if g.aiTactics(1, aiHell).remaining["jink"] != 1 {
		t.Fatal("取回弃牌应删除对应的公开弃牌记录")
	}
	g.Deck = nil
	if _, ok := g.takeTop(); !ok || len(g.PublicDiscards) != 0 || g.aiTactics(1, aiHell).remaining["jink"] == 0 {
		t.Fatal("重洗后公开弃牌不再是确定无法打出的牌")
	}
}

func TestAIHellUsesPublicPassAsEvidence(t *testing.T) {
	g := room{Phase: playing, Solo: true, Turn: 1, TurnNumber: 3, Players: [seatLimit]player{
		{ID: 1, Role: "zhangfei", HP: 2, MaxHP: 4, Hand: []card{{ID: 1, Kind: "slash"}, {ID: 2, Kind: "slash"}}},
		{ID: computerID, Role: "zhangfei", HP: 4, MaxHP: 4},
	}}
	g.startPending("strike", 1, 0, 1)
	g.acceptPending(0)
	ordinary := g.aiTactics(1, aiExpert).responseChance(0, "jink", 1)
	remembered := g.aiTactics(1, aiHell).responseChance(0, "jink", 1)
	if remembered <= 0 || remembered >= ordinary {
		t.Fatal("公开放弃闪只应降低估算概率，不能据此断定目标没有闪")
	}
	g.Players[0].Hand = append(g.Players[0].Hand, card{ID: 3, Kind: "slash"})
	ordinary = g.aiTactics(1, aiExpert).responseChance(0, "jink", 1)
	if got := g.aiTactics(1, aiHell).responseChance(0, "jink", 1); got != ordinary {
		t.Fatal("目标手牌增加后不应沿用之前的响应判断")
	}
}

func TestAIDifficultyMigratesAndUsesHostPreference(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := openDatabase(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		ALTER TABLE user_settings DROP COLUMN ai_difficulty;
		INSERT INTO users(id, name, login_name, salt, password_hash) VALUES
			(1, '房主', 'host', X'00', X'00'), (2, '客人', 'guest', X'00', X'00');
		INSERT INTO user_settings(user_id, ai_delay_ms) VALUES (1, 3200), (2, 1200);
	`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = openDatabase(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := &server{db: db}
	save := func(id int64, body string) user {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/settings", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		if err := s.saveSettings(w, req, user{ID: id}); err != nil {
			t.Fatal(err)
		}
		var result struct{ User user }
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result.User
	}
	if result := save(2, `{"aiDelayMs":1400}`); result.AIDifficulty != aiStandard {
		t.Fatalf("旧用户默认难度为基础: %+v", result)
	}
	if result := save(1, `{"aiDifficulty":2}`); result.AIDifficulty != aiExpert || result.AIDelayMS != 3200 {
		t.Fatalf("只改难度时应保留旧用户的行动间隔: %+v", result)
	}
	if result := save(1, `{"aiDelayMs":3000}`); result.AIDifficulty != aiExpert {
		t.Fatalf("旧版仅保存行动间隔时应保留难度: %+v", result)
	}
	for _, body := range []string{`{"aiDifficulty":0}`, `{"aiDifficulty":4}`} {
		req := httptest.NewRequest("POST", "/api/settings", bytes.NewBufferString(body))
		if err := s.saveSettings(httptest.NewRecorder(), req, user{ID: 1}); err == nil {
			t.Fatalf("保存无效难度时应拒绝: %s", body)
		}
	}

	// 电脑坐在 2 号位，交叉入座后 1、3 号位都是它的攻击范围内且装备仁王盾的敌方。
	shield := card{ID: 108, Kind: "renwang_shield", Suit: club}
	state := room{Version: roomVersion, Code: "ABC234", Revision: 1, Phase: playing, TwoVTwo: true, Turn: 2, Players: [seatLimit]player{
		{ID: 1, Role: "xiahoudun", HP: 4, MaxHP: 4},
		{ID: computerID, Role: "xiahoudun", HP: 3, MaxHP: 4, Armor: &shield},
		{ID: computerID, Role: "zhangfei", HP: 4, MaxHP: 4, Hand: []card{
			{ID: 1, Kind: "slash", Suit: spade}, {ID: 22, Kind: "slash", Suit: heart},
		}},
		{ID: 2, Role: "xiahoudun", HP: 3, MaxHP: 4, Armor: &shield},
	}}
	payload, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO rooms(code, state) VALUES (?, ?)", state.Code, payload); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO room_seats(user_id, room_code, seat) VALUES (1, ?, 0), (2, ?, 3)", state.Code, state.Code); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{heart, spade} {
		req := httptest.NewRequest("POST", "/api/room/action", bytes.NewBufferString(`{"action":"advance-ai","code":"ABC234","revision":1}`))
		w := httptest.NewRecorder()
		if err := s.roomAction(w, req, user{ID: 2, AIDifficulty: aiStandard}); err != nil {
			t.Fatal(err)
		}
		var result roomResponse
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Room == nil || len(result.Room.CombatEvents) == 0 || result.Room.CombatEvents[0].Suit != want {
			t.Fatalf("由访客推进时，电脑应使用房主当前的难度: %s", w.Body.String())
		}
		if want == heart {
			save(1, `{"aiDifficulty":1}`)
			if _, err := db.Exec("UPDATE rooms SET state = ? WHERE code = ?", payload, state.Code); err != nil {
				t.Fatal(err)
			}
		}
	}
}
