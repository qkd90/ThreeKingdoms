package server

import (
	"math/rand/v2"
	"slices"
)

func init() {
	registerPackSkills(map[string]skillInfo{
		"qiangshi_jie": {ID: "qiangshi_jie", Name: "强识", Text: "出牌阶段开始时，可查看另一名角色的手牌并亮出其中一张。此阶段每使用一张同类别的牌，可摸一张。"},
		"xiantu_jie":   {ID: "xiantu_jie", Name: "献图", Text: "其他角色开始出牌时，可摸一张或两张牌并交给其等量牌。若该阶段其造成的伤害点数少于交牌数，你失去一点体力。"},
		"xiansi_jie":   {ID: "xiansi_jie", Name: "陷嗣", Text: "准备阶段可从至多两名角色处共放置两张手牌或装备为逆。其他角色可移去两张逆，视为对你使用杀。"},
		"qinling_jie":  {ID: "qinling_jie", Name: "侵凌", Text: "每回合限一次，弃一张牌视为使用杀。造成伤害后摸一张；未造成伤害时将弃置的材料置为逆。"},
	})
	packRole{role: general("jie_zhangsong", "界张松", packJie, "shu", "male", 3, "qiangshi_jie", "xiantu_jie")}.registerWithPortrait("zhangsong")
	packRole{role: general("jie_liufeng", "界刘封", packJie, "shu", "male", 4, "xiansi_jie", "qinling_jie")}.registerWithPortrait("liufeng")

	packOn("play-start", "qiangshi_jie", func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, "qiangshi_jie") {
			return nil
		}
		var specs []promptSpec
		targets := g.livingTargets(func(i int) bool { return i != seat && len(g.Players[i].Hand) > 0 })
		if len(targets) > 0 {
			specs = append(specs, promptSpec{Key: "qiangshi_jie", Name: "强识", Text: "可查看一名其他角色的手牌",
				Seat: seat, Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true})
		}
		return specs
	})
	registerPrompt("qiangshi_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			target := a.Targets[0]
			cards := g.Players[target].Hand
			if len(cards) > 0 {
				g.announceSkill(a.Seat, a.Key)
				g.recordHandView(a.Seat, target, a.Key, pileCards(cards))
				g.askPrompt(promptSpec{Key: "qiangshi_jie-reveal", Name: "强识", Text: "选择要公开展示的一张牌",
					Seat: a.Seat, Source: a.Seat, Aim: target, Pool: slices.Clone(cards), MinCards: 1, MaxCards: 1})
			}
		}
	}})
	registerPrompt("qiangshi_jie-reveal", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			c := a.Cards[0]
			p := &g.Players[a.Seat]
			p.ShownType = cardType(c.Kind)
			p.mark("qiangshi-jie-phase", g.PhaseNumber+1)
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Aim, Target: a.Seat, Skill: "qiangshi_jie"}, c)
		}
	}})
	packOnCardUsed(func(g *room, seat int, c card) {
		p := &g.Players[seat]
		if g.Turn == seat && g.TablePhase == "play" && g.hasSkill(seat, "qiangshi_jie") &&
			p.Counters["qiangshi-jie-phase"] == g.PhaseNumber+1 && p.ShownType == cardType(c.Kind) {
			g.queuePrompt(promptSpec{Key: "skill-draw", Tag: "qiangshi_jie", Name: "强识", Text: "使用了同类别的牌，可摸一张",
				Seat: seat, Source: seat, Aim: seat, Amount: 1, Skip: true})
		}
	})
	packOn("play-start", "xiantu_jie", func(g *room, seat int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool { return i != seat && g.hasSkill(i, "xiantu_jie") }) {
			specs = append(specs, promptSpec{Key: "xiantu_jie", Name: "献图", Text: "可摸牌并交给当前角色等量的牌",
				Seat: owner, Source: owner, Aim: seat, Options: []string{"摸一张", "摸两张"}, Skip: true})
		}
		return specs
	})
	registerPrompt("xiantu_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		g.announceSkill(a.Seat, a.Key)
		n := 1
		if a.Option == "摸两张" {
			n = 2
		}
		n = min(n, len(g.Deck)+len(g.Discard))
		g.draw(a.Seat, n)
		n = min(n, len(g.Players[a.Seat].handAndGear()))
		if n > 0 {
			g.askPrompt(promptSpec{Key: "xiantu_jie-give", Name: "献图", Text: "选择与刚才摸牌数相同的牌交给目标",
				Seat: a.Seat, Source: a.Seat, Aim: a.Aim, Equipment: true, MinCards: n, MaxCards: n})
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		p := &g.Players[s.Seat]
		if !g.sameTeam(s.Seat, s.Aim) || p.HP < 2 || len(g.Players[s.Aim].Hand) < 2 {
			return promptAnswer{}, false
		}
		return promptAnswer{Option: "摸一张"}.base(s), true
	}})
	registerPrompt("xiantu_jie-give", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		for _, c := range a.Cards {
			g.removeCard(a.Seat, c)
			g.onCardLost(a.Seat, c)
		}
		g.receiveCards(a.Aim, a.Cards...)
		g.receivedFrom(a.Aim, a.Seat, len(a.Cards))
		g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Skill: "xiantu_jie", Count: len(a.Cards)})
		p := &g.Players[a.Seat]
		p.mark("xiantu-jie-phase", g.PhaseNumber+1)
		p.mark("xiantu-jie-need", g.Players[a.Aim].Counters["phase-damage"]+len(a.Cards))
	}})
	packOnPlayEnd(func(g *room, seat int) {
		for _, i := range g.livingTargets(func(i int) bool {
			return g.Players[i].Counters["xiantu-jie-phase"] == g.PhaseNumber+1 &&
				g.Players[seat].Counters["phase-damage"] < g.Players[i].Counters["xiantu-jie-need"]
		}) {
			g.PendingQueue = append([]pendingState{{Kind: "skill-hp", Target: i, Damage: 1}}, g.PendingQueue...)
		}
	})

	packOn("prepare", "xiansi_jie", func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, "xiansi_jie") {
			return nil
		}
		t := g.livingTargets(func(i int) bool { return len(g.Players[i].handAndGear()) > 0 })
		if len(t) == 0 {
			return nil
		}
		return []promptSpec{{Key: "xiansi_jie", Name: "陷嗣", Text: "选择至多两名角色，将共计至多两张牌置为逆",
			Seat: seat, Source: seat, Eligible: t, MinTargets: 1, MaxTargets: min(2, len(t)), Skip: true}}
	})
	registerPrompt("xiansi_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		g.announceSkill(a.Seat, a.Key)
		if len(a.Targets) == 1 {
			g.queuePrompt(promptSpec{Key: "xiansi_jie-more", Name: "陷嗣", Text: "可再从该角色处放置一张逆",
				Seat: a.Seat, Source: a.Seat, Aim: a.Targets[0], Skip: true})
		}
		for i := len(a.Targets) - 1; i >= 0; i-- {
			g.PendingQueue = append([]pendingState{{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Targets[i],
				Declared: "xiansi", AreaSeed: rand.Uint64()}}, g.PendingQueue...)
		}
	}})
	registerPrompt("xiansi_jie-more", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.alive(a.Aim) && len(g.Players[a.Aim].handAndGear()) > 0 {
			g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Aim, Declared: "xiansi", AreaSeed: rand.Uint64()})
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		take := g.alive(s.Aim) && !g.sameTeam(s.Seat, s.Aim) && len(g.Players[s.Aim].handAndGear()) > 0
		return promptAnswer{Declined: !take}.base(s), true
	}})
	registerPackSkill("qinling_jie", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "qinling_jie") || len(g.Players[seat].handAndGear()) == 0 || packTurnMark(g, seat, "qinling-jie-used") {
				return nil
			}
			targets := g.livingTargets(func(i int) bool {
				t, err := g.cardTarget(seat, card{Kind: "slash", Suit: "none"}, i)
				return err == nil && t == i
			})
			if len(targets) > 0 {
				a := actionFor("qinling_jie", "", 1, "eligible")
				a.Equipment, a.EligibleTargets = true, targets
				return []skillAction{a}
			}
			return nil
		},
		Use: func(g *room, seat int, m move, _ skillAction, cards []card, targets []int) error {
			c := card{Kind: "slash", Suit: "none", ConvertedBy: "qinling_jie", Material: &cards}
			m.Target = targets[0]
			if err := g.playEffectiveCard(seat, m, c, cards); err != nil {
				return err
			}
			packMarkTurn(g, seat, "qinling-jie-used")
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, cards []card, m *move) (float64, bool) {
			return t.slashValue(nil, m.Target, 1) + 1.5 - .55*float64(aiCardValue(cards[0])), !g.sameTeam(t.seat, m.Target)
		},
	})
}
