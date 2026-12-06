package main

import (
	"bytes"
	"crypto/sha256"
	"image/jpeg"
	"slices"
	"strings"
	"testing"
)

func TestYijiangRosterInPoolsWithDistinctPortraits(t *testing.T) {
	if len(yijiangRoster) != 72 || len(yijiangReworked) != len(yijiangRoster) {
		t.Fatalf("一将成名的名单与技能表必须覆盖全部 72 名武将，当前为 %d/%d", len(yijiangRoster), len(yijiangReworked))
	}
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
	portraits := map[[sha256.Size]byte]string{}
	for _, hero := range yijiangRoster {
		role := roleByID(hero.id)
		ids := yijiangReworked[hero.id]
		if role == nil || role.Pack != yijiangPack || len(ids) == 0 ||
			!slices.EqualFunc(role.Skills, ids, func(skill skillInfo, id string) bool { return skill.ID == id }) {
			t.Errorf("%s 的可选武将和技能表不一致", hero.name)
		}
		for _, id := range ids {
			if skillCatalog[id].Name == "" || skillCatalog[id].Text == "" {
				t.Errorf("%s 缺少技能资料 %s", hero.name, id)
			}
		}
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
	for _, id := range []string{"huaxiong"} {
		if role := roleByID(id); role == nil || role.Pack != "standard" {
			t.Errorf("%s 应保留原有标准包版本", id)
		}
	}
}

func TestYijiangReworkedSkills(t *testing.T) {
	t.Run("绝情把伤害改为失去体力且不触发伤害技能", func(t *testing.T) {
		g := testRoom("zhangchunhua", "caocao")
		g.Players[1].HP = 4
		g.damage(0, 1, 1, "strike")
		if g.Players[1].HP != 3 {
			t.Fatalf("绝情应让目标失去 1 点体力: %d", g.Players[1].HP)
		}
		if len(g.Players[1].Hand) != 0 {
			t.Fatal("绝情改为失去体力后不应触发奸雄")
		}
	})

	t.Run("伤逝在手牌少于已损失体力时补牌", func(t *testing.T) {
		g := testRoom("zhangchunhua", "simayi")
		g.Players[0].HP = 1
		g.Players[0].Hand = []card{testCard("slash", spade, 7)}
		g.Deck = []card{testCard("peach", heart, 3), testCard("jink", diamond, 4), testCard("slash", club, 5)}
		g.afterHandLost(0)
		if len(g.Players[0].Hand) != 2 {
			t.Fatalf("伤逝应将手牌补至已损失体力 2 张: %d", len(g.Players[0].Hand))
		}
	})

	t.Run("旋风在失去装备后弃置敌方牌", func(t *testing.T) {
		g := testRoom("lingtong", "simayi")
		gear := testCard("axe", diamond, 5)
		g.Players[0].Hand = []card{gear}
		g.Players[1].Hand = []card{testCard("peach", heart, 3)}
		testApply(t, &g, 0, move{Action: "play", CardID: gear.ID})
		if !g.takeSlot(0, gear) {
			t.Fatal("装备应已置入装备区")
		}
		if len(g.Players[1].Hand) != 0 {
			t.Fatal("旋风应在失去装备区里的牌后弃置敌方牌")
		}
	})

	t.Run("旋风在弃牌阶段弃置至少两张牌后触发", func(t *testing.T) {
		g := testRoom("lingtong", "simayi")
		g.Players[0].HP, g.Players[0].MaxHP = 1, 1
		first, second := testCard("slash", spade, 7), testCard("jink", diamond, 2)
		g.Players[0].Hand = []card{first, second, testCard("peach", heart, 4)}
		g.Players[1].Hand = []card{testCard("peach", heart, 3)}
		if err := g.endTurn(0, []int{first.ID, second.ID}); err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(g.Log, func(line string) bool { return strings.Contains(line, "发动「旋风」") }) {
			t.Fatalf("旋风应在弃牌阶段弃置两张牌后触发: %v", g.Log)
		}
	})

	t.Run("落英获得其他角色弃置的梅花牌", func(t *testing.T) {
		g := testRoom("caozhi", "simayi")
		club := testCard("slash", club, 7)
		heart := testCard("peach", heart, 3)
		g.Players[1].Hand = []card{club, heart}
		g.randomDiscard(0, 1)
		g.randomDiscard(0, 1)
		if len(g.Players[0].Hand) != 1 || g.Players[0].Hand[0].Kind != "slash" {
			t.Fatalf("落英应只获得梅花牌: %+v", g.Players[0].Hand)
		}
	})

	t.Run("酒诗翻面视为使用酒并在受伤后翻回正面", func(t *testing.T) {
		g := testRoom("caozhi", "simayi")
		testApply(t, &g, 0, move{Action: "skill", Skill: "jiushi"})
		if !g.Players[0].FaceDown || !g.Players[0].Drunk {
			t.Fatal("酒诗应翻至背面并视为使用一张酒")
		}
		g.damage(1, 0, 1, "strike")
		if g.Players[0].FaceDown {
			t.Fatal("酒诗应在受到伤害后翻至正面")
		}
	})

	t.Run("潜袭限制距离为1的角色使用同色手牌", func(t *testing.T) {
		g := testRoom("madai", "simayi")
		g.Deck = []card{testCard("jink", diamond, 2)}
		g.Players[0].Hand = []card{testCard("slash", spade, 7), testCard("peach", heart, 3)}
		g.qianxi(0)
		victim := &g.Players[1]
		if victim.QianxiTurn != g.TurnNumber+1 {
			t.Fatal("潜袭应标记距离为 1 的敌方角色")
		}
		same, other := testCard("slash", "spade", 9), testCard("slash", "heart", 9)
		victim.Hand = []card{same, other}
		blocked, allowed := same, other
		if victim.QianxiRed {
			blocked, allowed = other, same
		}
		if g.playableAs(1, blocked) != "" {
			t.Fatal("被潜袭的角色本回合不能使用同色手牌")
		}
		if g.playableAs(1, allowed) == "" {
			t.Fatal("被潜袭的角色仍可使用异色手牌")
		}
	})
	t.Run("无言防止锦囊牌造成的伤害", func(t *testing.T) {
		g := testRoom("xushu", "simayi")
		savage := testCard("savage_assault", spade, 7)
		g.Players[0].Hand = []card{savage}
		g.Players[1].Hand = nil
		foeHP := g.Players[1].HP
		testApply(t, &g, 0, move{Action: "play", CardID: savage.ID})
		testApply(t, &g, 1, move{Action: "accept"})
		if g.Players[1].HP != foeHP {
			t.Fatalf("无言应防止徐庶使用的南蛮入侵造成的伤害: %d", g.Players[1].HP)
		}
		attack := testCard("savage_assault", club, 5)
		g.Players[1].Hand = []card{attack}
		g.Turn = 1
		selfHP := g.Players[0].HP
		testApply(t, &g, 1, move{Action: "play", CardID: attack.ID})
		testApply(t, &g, 0, move{Action: "accept"})
		if g.Players[0].HP != selfHP {
			t.Fatalf("无言应防止徐庶受到的锦囊牌伤害: %d", g.Players[0].HP)
		}
	})

	t.Run("举荐弃置非基本牌并令队友获益", func(t *testing.T) {
		g := teamRoom("xushu", "caocao", "simayi", "zhangliao")
		g.Players[2].HP = 2
		trick := testCard("ex_nihilo", heart, 7)
		g.Players[0].Hand = []card{trick}
		g.jujian(0)
		if len(g.Players[0].Hand) != 0 || g.Players[2].HP != 3 {
			t.Fatalf("举荐应弃置非基本牌并令受伤队友回复 1 点体力: 手牌 %d 队友体力 %d",
				len(g.Players[0].Hand), g.Players[2].HP)
		}
	})

	t.Run("恃勇在受到红色杀伤害后减少体力上限", func(t *testing.T) {
		g := testRoom("simayi", "jianghuaxiong")
		attack := testCard("slash", heart, 9)
		g.Players[0].Hand = []card{attack}
		testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 1})
		testApply(t, &g, 1, move{Action: "accept"})
		if g.Players[1].MaxHP != 5 {
			t.Fatalf("恃勇应在受到红色杀伤害后减少 1 点体力上限: %d", g.Players[1].MaxHP)
		}
		black := testCard("slash", spade, 9)
		g.Players[0].Hand = []card{black}
		g.Players[0].SlashUsed = 0
		testApply(t, &g, 0, move{Action: "play", CardID: black.ID, Target: 1})
		testApply(t, &g, 1, move{Action: "accept"})
		if g.Players[1].MaxHP != 5 {
			t.Fatalf("黑色杀不应触发恃勇: %d", g.Players[1].MaxHP)
		}
	})

	t.Run("恃勇在酒杀伤害后减少体力上限", func(t *testing.T) {
		g := testRoom("simayi", "jianghuaxiong")
		g.Players[0].Drunk = true
		attack := testCard("slash", spade, 9)
		g.Players[0].Hand = []card{attack}
		testApply(t, &g, 0, move{Action: "play", CardID: attack.ID, Target: 1})
		testApply(t, &g, 1, move{Action: "accept"})
		if g.Players[1].MaxHP != 5 {
			t.Fatalf("恃勇应在酒杀造成伤害后减少 1 点体力上限: %d", g.Players[1].MaxHP)
		}
	})
}
