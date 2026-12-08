package server

import "slices"

func init() {
	registerPackSkills(map[string]skillInfo{
		"cangzhuo_jie": {ID: "cangzhuo_jie", Name: "藏拙", Text: "锁定技。弃牌阶段开始时，如果本回合未使用过锦囊，锦囊手牌不计入手牌上限。"},
		"huoji_jie":    {ID: "huoji_jie", Name: "火计", Text: "可以用一张红牌当火攻。你的火攻改为由目标随机亮一张手牌，你弃一张同色手牌即可造成伤害。"},
		"kanpo_jie":    {ID: "kanpo_jie", Name: "看破", Text: "可以用一张黑牌当无懈可击。你使用的无懈可击不能被响应。"},
		"lianhuan_jie": {ID: "lianhuan_jie", Name: "连环", Text: "可以用一张梅花牌当铁索连环使用或重铸。你的铁索连环最多指定三名角色。"},
		"niepan_jie":   {ID: "niepan_jie", Name: "涅槃", Text: "限定技。濒死时可弃掉所有牌，解除横置并翻回正面，摸三张且回复至三点体力，随后获得所选的八阵、火计或看破。"},
	})
	packRole{role: general("jie_wolong", "界卧龙诸葛亮", packJie, "shu", "male", 3, "bazhen", "cangzhuo_jie", "huoji_jie", "kanpo_jie"),
		locked: []string{"cangzhuo_jie"}}.registerWithPortrait("wolong")
	packRole{role: general("jie_pangtong", "界庞统", packJie, "shu", "male", 3, "lianhuan_jie", "niepan_jie"),
		noClone: []string{"niepan_jie"}}.registerWithPortrait("pangtong")

	packOnCardUsed(func(g *room, seat int, c card) {
		if g.Turn == seat && g.hasSkill(seat, "cangzhuo_jie") && cardType(c.Kind) == "trick" {
			packMarkTurn(g, seat, "cangzhuo-jie-trick")
		}
	})
	packOnDiscardExempt(func(g *room, seat, id int) bool {
		return g.hasSkill(seat, "cangzhuo_jie") && !packTurnMark(g, seat, "cangzhuo-jie-trick") &&
			slices.ContainsFunc(g.Players[seat].Hand, func(c card) bool { return c.ID == id && cardType(c.Kind) == "trick" })
	})

	registerPackSkill("huoji_jie", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "huoji_jie") || g.Players[seat].QiaoshuoLost {
				return nil
			}
			targets := g.livingTargets(func(i int) bool {
				resolved, err := g.cardTarget(seat, card{Kind: "fire_attack", Suit: heart}, i)
				return err == nil && i == resolved
			})
			cards := skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return g.isRed(seat, c) })
			if len(targets) == 0 || len(cards) == 0 {
				return nil
			}
			a := actionFor("huoji_jie", "", 1, "eligible")
			a.AllowedCards, a.EligibleTargets, a.Equipment = cards, targets, true
			return []skillAction{a}
		},
		Use: func(g *room, seat int, m move, _ skillAction, cards []card, targets []int) error {
			c := cards[0]
			c.Kind, c.OriginalKind, c.ConvertedBy, c.Material = "fire_attack", cards[0].Kind, "huoji_jie", &cards
			m.Target = targets[0]
			return g.playEffectiveCard(seat, m, c, cards)
		},
		Score: func(g *room, t aiTactics, _ skillAction, cards []card, m *move) (float64, bool) {
			seat := t.seat
			available := slices.ContainsFunc(g.Players[seat].Hand, func(c card) bool { return c.ID != cards[0].ID })
			return 4.5 - .4*float64(aiCardValue(cards[0])), !g.sameTeam(seat, m.Target) && available
		},
	})

	registerPackSkill("lianhuan_jie", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "lianhuan_jie") {
				return nil
			}
			cards := skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return g.effectiveSuit(seat, c) == club })
			if len(cards) == 0 {
				return nil
			}
			recast := actionFor("lianhuan_jie", "重铸", 1, "")
			recast.Name, recast.Equipment, recast.AllowedCards = "连环·重铸", true, cards
			actions := []skillAction{recast}
			targets := g.livingTargets(func(i int) bool {
				resolved, err := g.cardTarget(seat, card{Kind: "iron_chain", Suit: club}, i)
				return err == nil && i == resolved
			})
			if len(targets) > 0 && !g.Players[seat].QiaoshuoLost {
				chain := actionFor("lianhuan_jie", "iron_chain", 1, "eligible")
				chain.Name, chain.Equipment, chain.AllowedCards = "连环·铁索连环", true, cards
				chain.EligibleTargets, chain.MinTargets, chain.Targets = targets, 1, min(3, len(targets))
				actions = append(actions, chain)
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, cards []card, targets []int) error {
			c := cards[0]
			if m.Choice == "重铸" {
				g.removeCard(seat, c)
				g.discardPublic(c)
				g.onCardLost(seat, c)
				g.recordCombat(combatEvent{Type: "discard", Source: seat, Target: seat, Skill: "lianhuan_jie", Detail: "重铸"}, c)
				g.draw(seat, 1)
				return nil
			}
			c.Kind, c.OriginalKind, c.ConvertedBy, c.Material = "iron_chain", cards[0].Kind, "lianhuan_jie", &cards
			m.Target, m.Targets = targets[0], targets
			return g.playEffectiveCard(seat, m, c, cards)
		},
		Score: func(g *room, t aiTactics, a skillAction, cards []card, m *move) (float64, bool) {
			if a.Choice == "重铸" {
				return 2.5 - .25*float64(aiCardValue(cards[0])), aiCardValue(cards[0]) <= 4 && len(g.Deck) > 0
			}
			var targets []int
			for _, target := range a.EligibleTargets {
				if g.Players[target].Chained == g.sameTeam(t.seat, target) {
					targets = append(targets, target)
				}
			}
			if len(targets) == 0 {
				return 0, false
			}
			m.Targets = targets[:min(len(targets), a.Targets)]
			return float64(len(m.Targets))*1.5 - .2*float64(aiCardValue(cards[0])), true
		},
	})

	packOnCanSave(func(g *room, seat, dying int) bool {
		return seat == dying && g.canUseLimitedRescue(seat, "niepan_jie")
	})
	registerPackSkill("niepan_jie", packSkill{
		Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			if g.PendingKind != "dying" || g.PendingAim != seat || !g.canUseLimitedRescue(seat, "niepan_jie") {
				return nil
			}
			var actions []skillAction
			for _, skill := range []string{"bazhen", "huoji_jie", "kanpo_jie"} {
				a := actionFor("niepan_jie", skill, 0, "")
				a.Name = "涅槃·获得" + skillCatalog[skill].Name
				actions = append(actions, a)
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, _ []int) error {
			g.rescueNiepan(seat, "niepan_jie", m.Choice)
			return nil
		},
	})
}

func (g *room) maxChainTargets(seat int) int {
	if g.hasSkill(seat, "lianhuan_jie") {
		return 3
	}
	return 2
}
