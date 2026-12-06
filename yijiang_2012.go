package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
)

var qiceTricks = []string{
	"ex_nihilo", "duel", "snatch", "dismantlement", "collateral", "fire_attack",
	"iron_chain", "god_salvation", "amazing_grace", "savage_assault", "archery_attack",
}

func (g *room) qiceCard(seat int, kind string) card {
	material := slices.Clone(g.Players[seat].Hand)
	c := card{Kind: kind, ConvertedBy: "qice", Suit: "none", Material: &material}
	if len(material) == 1 {
		c.Suit, c.Rank = g.effectiveSuit(seat, material[0]), material[0].rank()
	} else if len(material) > 1 {
		switch {
		case !slices.ContainsFunc(material, func(c card) bool { return !g.isRed(seat, c) }):
			c.Suit = "red"
		case !slices.ContainsFunc(material, func(c card) bool { return !g.isBlack(seat, c) }):
			c.Suit = "black"
		}
	}
	return c
}

func (g *room) offerChunlao(seat int) {
	p := &g.Players[seat]
	if !g.hasSkill(seat, "chunlao") || len(p.Chun) > 0 {
		return
	}
	count := 0
	for _, c := range p.Hand {
		if isSlashKind(c.Kind) {
			count++
		}
	}
	if count > 0 {
		g.startPromptChain([]promptSpec{{Key: "chunlao-store", Name: "醇醪", Seat: seat, Source: seat,
			Text: "可选择任意张手牌中的【杀】，置于武将牌上作为「醇」", MinCards: 1, MaxCards: count, Skip: true}})
	}
}

func init() {
	registerPrompt("zhiyu", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			p := &g.Players[a.Seat]
			g.announceSkill(a.Seat, "zhiyu")
			g.draw(a.Seat, 1)
			if len(p.Hand) > 0 {
				g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Skill: "zhiyu", Detail: "展示全部手牌"}, p.Hand...)
			}
			shown := make([]string, 0, len(p.Hand))
			for _, c := range p.Hand {
				suit := g.effectiveSuit(a.Seat, c)
				shown = append(shown, suitName(suit)+rankName(c.rank())+"【"+cardByID(c.Kind).Name+"】")
			}
			g.record(p.Name + " 因「智愚」展示手牌：" + strings.Join(shown, "、"))
			if len(p.Hand) == 0 || !g.alive(a.Aim) || len(g.Players[a.Aim].Hand) == 0 {
				return
			}
			red := g.isRed(a.Seat, p.Hand[0])
			if !slices.ContainsFunc(p.Hand, func(c card) bool { return g.isRed(a.Seat, c) != red }) {
				g.askPrompt(promptSpec{Key: "zhiyu-discard", Name: "智愚", Seat: a.Aim, Source: a.Seat, Aim: a.Aim,
					Text: "展示的手牌颜色相同，请弃置一张手牌", MinCards: 1, MaxCards: 1})
			}
		},
	})
	registerPrompt("zhiyu-discard", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.takeSkillCards(a.Seat, a.Cards)
			g.recordCombat(combatEvent{Type: "discard", Source: a.Seat, Target: a.Seat, Card: a.Cards[0].Kind, Skill: "zhiyu", Count: 1}, a.Cards[0])
		}
	}})

	registerPrompt("zhuiyi", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				target := a.Targets[0]
				g.announceSkill(a.Seat, "zhuiyi")
				g.record(fmt.Sprintf("「追忆」令 %s 摸三张牌并回复 1 点体力", g.Players[target].Name))
				g.draw(target, 3)
				g.heal(target, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})

	registerPrompt("chunlao-store", promptHandler{
		Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
			if slices.ContainsFunc(a.Cards, func(c card) bool { return !isSlashKind(c.Kind) }) {
				return promptError("只能将【杀】置为「醇」")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			p := &g.Players[a.Seat]
			p.Hand = slices.DeleteFunc(p.Hand, func(c card) bool { return slices.Contains(a.Cards, c) })
			p.Chun = append(p.Chun, a.Cards...)
			g.afterHandLost(a.Seat)
			g.announceSkill(a.Seat, "chunlao")
			g.record(fmt.Sprintf("%s 放置了 %d 张「醇」", p.Name, len(a.Cards)))
		},
	})

	registerPrompt("gongqi-discard", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Targets[0],
				Declared: "gongqi", AreaSeed: rand.Uint64()})
		}
	}})
	registerPrompt("jiefan", promptHandler{
		Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
			if a.Option == "弃置武器" && (len(a.Cards) != 1 || cardByID(a.Cards[0].Kind).Type != typeWeapon) ||
				a.Option == "令其摸牌" && len(a.Cards) != 0 {
				return promptError("请选择一张武器牌弃置，或不选牌并令目标摸牌")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			if a.Option == "弃置武器" {
				g.takeSkillCards(a.Seat, a.Cards)
				g.recordCombat(combatEvent{Type: "discard", Source: a.Seat, Target: a.Seat, Card: a.Cards[0].Kind, Skill: "jiefan", Count: 1}, a.Cards[0])
			} else if g.alive(a.Aim) {
				g.draw(a.Aim, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if !g.sameTeam(s.Aim, s.Seat) {
				p := &g.Players[s.Seat]
				for _, c := range append(slices.Clone(p.Hand), p.equipment()...) {
					if cardByID(c.Kind).Type == typeWeapon {
						return promptAnswer{Option: "弃置武器", Cards: []card{c}}.base(s), true
					}
				}
			}
			return promptAnswer{Option: "令其摸牌"}.base(s), true
		},
	})
}
