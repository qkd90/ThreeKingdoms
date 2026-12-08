package server

import (
	"fmt"
	"slices"
)

func init() {
	registerPackSkills(map[string]skillInfo{
		"hunzi_jie":   {ID: "hunzi_jie", Name: "魂姿", Text: "觉醒技。准备阶段若体力为一点，减一点体力上限，获得英姿和英魂。此回合结束阶段，可回复一点体力或摸两张。"},
		"jiang_jie":   {ID: "jiang_jie", Name: "激昂", Text: "使用或成为红色杀、决斗的目标时摸一张牌。每回合首次有决斗或红色杀因弃置进入弃牌堆，可失去一点体力获得该牌。"},
		"yizhong_jie": {ID: "yizhong_jie", Name: "毅重", Text: "锁定技。来自体力不低于你的角色的黑色杀对你无效。手牌数不多于你的角色无法响应你的黑色杀。"},
		"zhenjun_jie": {ID: "zhenjun_jie", Name: "镇军", Text: "准备阶段可选一名角色，弃置其手牌数减体力值张的牌，至少弃一张。再自行弃掉与其中非装备牌等量的牌，或在本回合结束阶段令目标摸等量牌。"},
		"fuhun_jie":   {ID: "fuhun_jie", Name: "父魂", Text: "可以用两张牌当杀使用或打出。目标只能用同色手牌响应转化的杀。你在出牌阶段用杀造成伤害后，本回合获得武圣和咆哮。"},
		"luanji_jie":  {ID: "luanji_jie", Name: "乱击", Text: "可以把两张同花色手牌当万箭齐发使用。使用万箭齐发时可少指定一名目标。"},
	})
	for _, r := range []packRole{
		{role: general("jie_sunce", "界孙策", packJie, "wu", "male", 4, "zhiba", "jiang_jie", "hunzi_jie"), noClone: []string{"hunzi_jie"}},
		{role: general("jie_yujin", "界于禁", packJie, "wei", "male", 4, "zhenjun_jie", "yizhong_jie"), locked: []string{"yizhong_jie"}},
		{role: general("jie_guanxingzhangbao", "界关兴张苞", packJie, "shu", "male", 4, "fuhun_jie")},
		{role: general("jie_yuanshao", "界袁绍", packJie, "qun", "male", 4, "luanji_jie", "xueyi")},
	} {
		r.registerWithPortrait(draftHeroKey(r.role.ID))
	}

	packOnAwaken(func(g *room, seat int) {
		p := &g.Players[seat]
		if !g.hasSkill(seat, "hunzi_jie") || p.HP != 1 || p.Counters["hunzi-jie-awakened"] > 0 {
			return
		}
		p.mark("hunzi-jie-awakened", 1)
		packMarkTurn(g, seat, "hunzi-jie-end")
		p.MaxHP = max(1, p.MaxHP-1)
		p.AcquiredSkills = append(p.AcquiredSkills, "yingzi", "yinghun")
		g.announceSkill(seat, "hunzi_jie")
	})
	packOn("end", "hunzi_jie", func(g *room, seat int) []promptSpec {
		if !packTurnMark(g, seat, "hunzi-jie-end") {
			return nil
		}
		return []promptSpec{{Key: "hunzi_jie", Name: "魂姿", Text: "选择回复一点体力或摸两张牌", Seat: seat, Source: seat, Options: []string{"回复体力", "摸两张牌"}}}
	})
	registerPrompt("hunzi_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		if a.Option == "回复体力" {
			g.heal(a.Seat, 1)
		} else {
			g.draw(a.Seat, 2)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		option := "摸两张牌"
		if g.Players[s.Seat].HP <= 2 && g.Players[s.Seat].HP < g.Players[s.Seat].MaxHP {
			option = "回复体力"
		}
		return promptAnswer{Option: option}.base(s), true
	}})
	packOnDiscard(func(g *room, _ int, cards []card) {
		index := slices.IndexFunc(cards, func(c card) bool {
			return c.Kind == "duel" || isSlashKind(c.Kind) && (c.suit() == heart || c.suit() == diamond)
		})
		if index < 0 {
			return
		}
		c := cards[index]
		for _, seat := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "jiang_jie") }) {
			if packMarkTurn(g, seat, "jiang-jie-first") {
				g.queuePrompt(promptSpec{Key: "jiang_jie", Name: "激昂", Text: "可失去一点体力以获得刚弃置的牌",
					Seat: seat, Source: seat, Pool: []card{c}, Skip: true})
			}
		}
	})
	registerPrompt("jiang_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || len(a.Pool) == 0 || !slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == a.Pool[0].ID }) {
			return
		}
		g.announceSkill(a.Seat, a.Key)
		g.queuePrompt(promptSpec{Key: "jiang_jie-take", Seat: a.Seat, Source: a.Seat, Pool: a.Pool, Automatic: true})
		g.loseHP(a.Seat, 1)
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		p := &g.Players[s.Seat]
		return promptAnswer{Declined: p.HP < 3 || len(p.Hand) > 1}.base(s), true
	}})
	registerPrompt("jiang_jie-take", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && len(a.Pool) > 0 {
			g.collectPlayed(a.Seat, &a.Pool[0])
		}
	}})

	packOnSlashNoCancel(func(g *room, source, target int, used *card) bool {
		if used != nil && g.hasSkill(source, "yizhong_jie") && g.isBlack(source, *used) &&
			len(g.Players[target].Hand) <= len(g.Players[source].Hand) {
			g.announceSkill(source, "yizhong_jie")
			g.record(fmt.Sprintf("%s 的「毅重」令 %s 无法响应这张黑色「杀」", g.battleLogName(source), g.battleLogName(target)))
			return true
		}
		return false
	})
	packOn("end", "zhenjun_jie", func(g *room, seat int) []promptSpec {
		for _, i := range g.livingTargets(func(i int) bool { return packTurnMark(g, i, "zhenjun-jie-draw-turn") }) {
			p := &g.Players[i]
			g.draw(i, p.Counters["zhenjun-jie-draw"])
			delete(p.Counters, "zhenjun-jie-draw-turn")
			delete(p.Counters, "zhenjun-jie-draw")
		}
		return nil
	})

	registerPackSkill("fuhun_jie", packSkill{
		Keep: true, Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "fuhun_jie") || g.Players[seat].NoSlash {
				return nil
			}
			cards := skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return !g.qianxiBlocked(seat, c) })
			if len(cards) < 2 {
				return nil
			}
			a := actionFor("fuhun_jie", "slash", 2, "")
			a.AllowedCards, a.Equipment = cards, true
			if g.Pending {
				if slices.Contains([]string{"savage", "duel", "collateral", "tiaoxin", "luanwu"}, g.PendingKind) {
					return []skillAction{a}
				}
				return nil
			}
			a.Aim = "eligible"
			a.EligibleTargets = g.livingTargets(func(i int) bool {
				resolved, err := g.cardTarget(seat, card{Kind: "slash"}, i)
				return err == nil && resolved == i
			})
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{a}
		},
		Use: func(g *room, seat int, m move, _ skillAction, cards []card, targets []int) error {
			c := card{Kind: "slash", ConvertedBy: "fuhun_jie", Material: &cards}
			if color := g.colorOf(seat, cards[0]); color == g.colorOf(seat, cards[1]) {
				c.Suit = color
			}
			if g.Pending {
				g.takeSkillCards(seat, cards, true)
				return g.resolveSkillSlashResponse(seat, m, c, cards...)
			}
			m.Target = targets[0]
			return g.playEffectiveCard(seat, m, c, cards)
		},
		Score: func(g *room, t aiTactics, _ skillAction, cards []card, m *move) (float64, bool) {
			return t.slashValue(nil, m.Target, 1) + 2.0 - .45*float64(aiCardValue(cards[0])+aiCardValue(cards[1])), !g.sameTeam(t.seat, m.Target)
		},
	})

	registerPackSkill("luanji_jie", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "luanji_jie") || g.Players[seat].QiaoshuoLost || !g.hasSameSuitPair(seat) || len(g.enemies(seat)) == 0 {
				return nil
			}
			return []skillAction{actionFor("luanji_jie", "", 2, "")}
		},
		Valid: func(g *room, seat int, _ skillAction, cards []card) bool {
			return g.effectiveSuit(seat, cards[0]) == g.effectiveSuit(seat, cards[1])
		},
		Cards: func(g *room, seat int, a skillAction) []int {
			hand := jieHillCheapest(g.Players[seat].Hand, len(g.Players[seat].Hand))
			for i, c := range hand {
				for _, d := range hand[i+1:] {
					if g.effectiveSuit(seat, c) == g.effectiveSuit(seat, d) && !g.qianxiBlocked(seat, c) && !g.qianxiBlocked(seat, d) {
						return []int{c.ID, d.ID}
					}
				}
			}
			return nil
		},
		Use: func(g *room, seat int, m move, _ skillAction, cards []card, _ []int) error {
			c := card{Kind: "archery_attack", Suit: g.effectiveSuit(seat, cards[0]), ConvertedBy: "luanji_jie", Material: &cards}
			return g.playEffectiveCard(seat, m, c, cards)
		},
		Score: func(g *room, t aiTactics, _ skillAction, cards []card, _ *move) (float64, bool) {
			return t.areaValue("archery_attack", g.isBlack(t.seat, cards[0]), false) - .35*float64(aiCardValue(cards[0])+aiCardValue(cards[1])), true
		},
	})
	registerPrompt("luanji_jie-omit", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if g.DeferredPlay == nil {
				return
			}
			if !a.Declined {
				target := a.Targets[0]
				g.DeferredPlay.Targets = slices.DeleteFunc(g.DeferredPlay.Targets, func(i int) bool { return i == target })
				g.announceSkill(a.Seat, "luanji_jie")
			}
			g.resumeChangedPlay(a.Seat)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, i := range s.Eligible {
				if g.sameTeam(s.Seat, i) {
					return promptAnswer{Targets: []int{i}}.base(s), true
				}
			}
			return promptAnswer{}, false
		},
	})
}

func (g *room) fuhunJieBlocked(seat int, c card) bool {
	if !g.Pending || g.PendingKind != "strike" || g.LastSlashCard == nil || g.LastSlashCard.ConvertedBy != "fuhun_jie" {
		return false
	}
	if !slices.ContainsFunc(g.Players[seat].Hand, func(hand card) bool { return hand.ID == c.ID }) {
		return false
	}
	return g.colorOf(g.PendingSource, *g.LastSlashCard) != g.colorOf(seat, c)
}
