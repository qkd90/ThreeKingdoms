package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"image/jpeg"
	"slices"
	"testing"
)

func TestYijiangRosterInPoolsWithDistinctPortraits(t *testing.T) {
	games := []room{
		{Solo: true},
		{},
		{TwoVTwo: true},
		{ThreeVThree: &threeVThree{}},
		{Hulao: &hulaoBattle{}},
	}
	for _, game := range games {
		pool := game.availableHeroes()
		for _, hero := range yijiangRoster {
			if !slices.Contains(pool, hero.id) {
				t.Errorf("模式 %+v 的候选池缺少 %s", game, hero.name)
			}
		}
	}

	rules := map[yijiangRule]string{}
	portraits := map[[sha256.Size]byte]string{}
	for _, hero := range yijiangRoster {
		rule := hero.rule
		rule.name = ""
		if previous, exists := rules[rule]; exists {
			t.Errorf("%s 与 %s 的技能触发和效果相同", hero.name, previous)
		}
		rules[rule] = hero.name

		portrait, err := webFiles.ReadFile("web/assets/generals/" + hero.id + ".jpg")
		if err != nil {
			t.Errorf("%s 缺少内嵌卡面: %v", hero.name, err)
			continue
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(portrait))
		if err != nil || cfg.Width != 600 || cfg.Height != 760 {
			t.Errorf("%s 卡面应为 600×760 JPEG，实际尺寸 %d×%d，错误 %v", hero.name, cfg.Width, cfg.Height, err)
		}
		hash := sha256.Sum256(portrait)
		if previous, exists := portraits[hash]; exists {
			t.Errorf("%s 与 %s 使用了相同卡面", hero.name, previous)
		}
		portraits[hash] = hero.name
	}
	for _, id := range []string{"xushu", "huaxiong"} {
		if role := roleByID(id); role == nil || role.Pack != "standard" {
			t.Errorf("%s 应保留原有标准包版本", id)
		}
	}
}

func TestYijiangAutomaticSkills(t *testing.T) {
	t.Run("准备阶段选牌并按顺序置底", func(t *testing.T) {
		g := testRoom("masu", "simayi")
		bottom := testCard("jink", diamond, 8)
		secondDraw := testCard("peach", heart, 4)
		firstDraw := testCard("slash", club, 7)
		gain := testCard("slash", spade, 12)
		rejected := testCard("peach", heart, 3)
		g.Deck = []card{bottom, secondDraw, firstDraw, gain, rejected}
		g.startTurn(0)
		if !slices.Equal(g.Players[0].Hand, []card{gain, firstDraw, secondDraw}) ||
			!slices.Equal(g.Deck, []card{rejected, bottom}) {
			t.Fatalf("探隘及常规摸牌后手牌 %v，牌堆 %v", g.Players[0].Hand, g.Deck)
		}
	})

	t.Run("化身可发动摸牌阶段的原创技能", func(t *testing.T) {
		g := testRoom("zuoci", "simayi")
		g.Players[0].IncarnationSkill = yijiangSkillPrefix + "caochong"
		gain := testCard("peach", heart, 3)
		rejected := testCard("slash", club, 7)
		first := testCard("jink", diamond, 8)
		second := testCard("slash", spade, 10)
		g.Deck = []card{gain, rejected, second, first}
		g.DrawCount = 2
		g.normalDraw(0)
		if !slices.Equal(g.Players[0].Hand, []card{first, second, gain}) ||
			!slices.Equal(g.Deck, []card{rejected}) {
			t.Fatalf("化身的称筹未在常规摸牌后结算，手牌 %v", g.Players[0].Hand)
		}
	})

	t.Run("同一回合连续装备只增加一次杀次数", func(t *testing.T) {
		g := testRoom("guanxingzhangbao", "simayi")
		first := testCard("axe", diamond, 5)
		second := testCard("blade", spade, 5)
		g.Players[0].Hand = []card{first, second}
		testApply(t, &g, 0, move{Action: "play", CardID: first.ID})
		testApply(t, &g, 0, move{Action: "play", CardID: second.ID})
		g.Players[0].SlashUsed = 1
		if g.Players[0].ExtraSlash != 1 || !g.canStrike(0) {
			t.Fatal("并辕应恰好增加一次杀的使用次数")
		}
	})

	t.Run("回合外打出实体闪时令攻击者弃牌", func(t *testing.T) {
		g := testRoom("simayi", "zhangchunhua")
		attack := testCard("slash", spade, 7)
		spare := testCard("peach", heart, 3)
		dodge := testCard("jink", diamond, 2)
		g.Players[0].Hand = []card{attack, spare}
		g.Players[1].Hand = []card{dodge}
		testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 1})
		testApply(t, &g, 1, move{Action: "play", CardID: dodge.ID})
		if len(g.Players[0].Hand) != 0 || g.Players[1].HP != 3 || !slices.Contains(g.Discard, spare) {
			t.Fatal("掩扉应在方块闪响应敌方杀时弃置敌方的剩余牌")
		}
	})

	t.Run("黑色锦囊正式使用后 先结算灯计", func(t *testing.T) {
		g := testRoom("liru", "simayi")
		duel := testCard("duel", club, 1)
		spare := testCard("slash", spade, 7)
		g.Players[0].Hand = []card{duel}
		g.Players[1].Hand = []card{spare}
		testApply(t, &g, 0, move{Action: "play", CardID: duel.ID, Target: 1})
		if len(g.Players[1].Hand) != 0 || !slices.Contains(g.Discard, spare) {
			t.Fatal("灯计应在决斗结算前使目标弃置剩余牌")
		}
	})

	t.Run("黑杀击中后令目标弃牌", func(t *testing.T) {
		g := testRoom("madai", "simayi")
		attack := testCard("slash", spade, 7)
		spare := testCard("peach", heart, 3)
		g.Players[0].Hand = []card{attack}
		g.Players[1].Hand = []card{spare}
		testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 1})
		testApply(t, &g, 1, move{Action: "accept"})
		if g.Players[1].HP != 2 || len(g.Players[1].Hand) != 0 || !slices.Contains(g.Discard, spare) {
			t.Fatal("越燧应在黑杀造成伤害后使存活目标弃牌")
		}
	})

	t.Run("结束阶段取回本次弃置的装备", func(t *testing.T) {
		g := testRoom("liyan", "simayi")
		weapon := testCard("axe", diamond, 5)
		g.Players[0].Hand = []card{testCard("slash", club, 7), testCard("jink", diamond, 2),
			testCard("peach", heart, 3), weapon}
		if err := g.endTurn(0, []int{weapon.ID}); err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(g.Players[0].Hand, weapon) || slices.Contains(g.Discard, weapon) {
			t.Fatal("勾粮应把符合条件的装备从弃牌堆移回手牌")
		}
	})

	t.Run("回合结束时优先回复存活的受伤队友", func(t *testing.T) {
		g := teamRoom("wuguotai", "guanyu", "simayi", "caocao")
		g.Players[1].HP = 2
		g.Players[2].HP = 1
		if err := g.endTurn(0, nil); err != nil {
			t.Fatal(err)
		}
		if g.Players[1].HP != 3 || g.Players[2].HP != 1 {
			t.Fatal("温灶应只回复己方队友")
		}
	})
}

func TestEveryYijiangSkillTriggersThroughItsBattleEvent(t *testing.T) {
	for _, hero := range yijiangRoster {
		t.Run(hero.id, func(t *testing.T) {
			g := teamRoom(hero.id, "sunquan", "zhangliao", "zhaoyun")
			self, enemy := &g.Players[0], &g.Players[3]
			self.HP, self.MaxHP = hero.hp, hero.hp
			enemyWeapon := testCard("blade", spade, 5)
			enemy.Weapon = &enemyWeapon
			enemy.Hand = []card{testCard("peach", heart, 4)}
			for i := range 8 {
				g.Deck = append(g.Deck, testCard([]string{"peach", "ex_nihilo", "axe", "slash"}[i%4],
					[]string{heart, heart, diamond, spade}[i%4], i+3))
			}
			switch hero.rule.condition {
			case yjInjured:
				self.HP--
			case yjLowHP:
				self.HP = min(2, self.HP)
			case yjCriticalHP:
				self.HP = 1
			case yjHandAtLeastFour:
				self.Hand = []card{testCard("peach", heart, 3), testCard("slash", spade, 8)}
			case yjHasArmor:
				armor := testCard("eight_diagram", spade, 2)
				self.Armor = &armor
			case yjHasWeapon:
				weapon := testCard("axe", diamond, 5)
				self.Weapon = &weapon
			}

			wantTurn := g.TurnNumber + 1
			switch hero.rule.event {
			case yjPrepare:
				wantTurn++
				g.startTurn(0)
			case yjDrawPhase:
				g.DrawCount = 2
				g.normalDraw(0)
			case yjEnd:
				if hero.rule.condition == yjDiscarded {
					for range self.HP {
						self.Hand = append(self.Hand, testCard("jink", diamond, 2))
					}
					gear := testCard("axe", diamond, 5)
					self.Hand = append(self.Hand, gear)
					testApply(t, &g, 0, move{Action: "end", DiscardID: []int{gear.ID}})
				} else {
					testApply(t, &g, 0, move{Action: "end"})
				}
			case yjEquip:
				kind := "eight_diagram"
				if hero.rule.condition == yjWeaponCard {
					kind = "blade"
				} else if hero.rule.condition == yjMountCard {
					kind = "dayuan"
				}
				gear := testCard(kind, spade, 5)
				self.Hand = []card{gear}
				testApply(t, &g, 0, move{Action: "play", CardID: gear.ID})
			case yjDodge:
				g.Turn = 3
				attack, dodge := testCard("slash", spade, 7), testCard("jink", diamond, 2)
				enemy.Hand, self.Hand = append(enemy.Hand, attack), []card{dodge}
				testApply(t, &g, 3, move{Action: "play", CardID: attack.ID, Target: 0})
				testApply(t, &g, 0, move{Action: "play", CardID: dodge.ID})
			case yjTrick:
				trick := testCard("ex_nihilo", heart, 7)
				if hero.rule.condition == yjBlackCard {
					trick = testCard("duel", club, 1)
				}
				self.Hand = []card{trick}
				testApply(t, &g, 0, move{Action: "play", CardID: trick.ID, Target: 3})
			case yjHurt:
				g.Turn = 3
				g.damage(3, 0, 1, "skill")
			case yjBrace:
				g.Turn = 3
				hp := self.HP
				g.damage(3, 0, 2, "skill")
				if self.HP != hp-1 {
					t.Fatal("满足条件的原创减伤技能应抵消 1 点伤害")
				}
			case yjHit:
				attack := testCard("slash", spade, 7)
				self.Hand = []card{attack}
				testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 3})
				testApply(t, &g, 3, move{Action: "accept"})
			default:
				t.Fatalf("未覆盖原创技能事件 %s", hero.rule.event)
			}
			if self.YijiangUsedTurn != wantTurn || !slices.Contains(g.Log, self.Name+" 发动「"+hero.rule.name+"」") {
				t.Fatalf("%s 未在 %s 发动 %s: %v", hero.name, hero.rule.event, hero.rule.name, g.Log)
			}
		})
	}
}

func TestYijiangMitigationLimitPersistsAcrossRoomSave(t *testing.T) {
	g := testRoom("caocao", "yujin")
	g.damage(0, 1, 2, "thunder")
	if g.Players[1].HP != 3 {
		t.Fatal("稳缆应减少 1 点伤害")
	}
	data, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	var restored room
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	restored.damage(0, 1, 2, "thunder")
	if restored.Players[1].HP != 1 {
		t.Fatal("房间恢复后同一回合不得再次减伤")
	}
	restored.TurnNumber++
	restored.Players[1].HP = 3
	restored.damage(0, 1, 2, "thunder")
	if restored.Players[1].HP != 2 {
		t.Fatal("新回合应恢复稳缆的发动资格")
	}
}
