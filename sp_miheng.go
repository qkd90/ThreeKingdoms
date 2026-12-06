package main

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

const feibianBaseSeconds = 15

func init() {
	registerPackSkills(map[string]skillInfo{
		"kuangjuan": {ID: "kuangjuan", Name: "狂狷", Text: "出牌阶段可发动至多体力上限次。将手牌数调整至与另一角色相同，再摸等同于此次弃牌数的牌。本回合以此获得的牌无使用次数限制。"},
		"feibian":   {ID: "feibian", Name: "飞辩", Text: "你的出牌时间为十五秒。你在自己回合使用牌、或其他角色对你使用牌后，使用者随机弃一张手牌，本轮的出牌时间再减一秒，最低一秒。出牌超时者在其回合结束时失去一点体力。"},
	})
	packRole{role: general("miheng", "祢衡", packSP, "qun", "male", 3, "kuangjuan", "feibian"), locked: []string{"feibian"}, mediaPending: true}.register()
	registerPackSkill("kuangjuan", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "kuangjuan") || p.Counters["kuangjuan-phase"] == g.PhaseNumber+1 && p.Counters["kuangjuan-count"] >= p.MaxHP {
				return nil
			}
			var actions []skillAction
			for _, target := range g.livingTargets(func(i int) bool { return i != seat && len(g.Players[i].Hand) != len(p.Hand) }) {
				difference := len(g.Players[target].Hand) - len(p.Hand)
				if difference > 0 && len(g.Deck)+len(g.Discard) == 0 {
					continue
				}
				a := actionFor("kuangjuan", strconv.Itoa(target), max(0, -difference), "eligible")
				a.Name = "狂狷 · " + g.battleLogName(target)
				a.EligibleTargets = []int{target}
				if a.Cards > 0 {
					a.Min, a.Max = a.Cards, a.Cards
				}
				actions = append(actions, a)
			}
			return actions
		},
		Use: func(g *room, seat int, _ move, _ skillAction, cards []card, targets []int) error {
			p := &g.Players[seat]
			if p.Counters["kuangjuan-phase"] != g.PhaseNumber+1 {
				p.mark("kuangjuan-phase", g.PhaseNumber+1)
				p.mark("kuangjuan-count", 0)
			}
			p.mark("kuangjuan-count", p.Counters["kuangjuan-count"]+1)
			count := max(0, len(g.Players[targets[0]].Hand)-len(p.Hand)) + len(cards)
			g.takeSkillCards(seat, cards)
			before := len(p.Hand)
			g.draw(seat, count)
			for _, c := range p.Hand[before:] {
				p.mark("kuangjuan-card:"+strconv.Itoa(c.ID), g.TurnNumber+1)
			}
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, cards []card, m *move) (float64, bool) {
			if n := len(g.Players[m.Target].Hand) - len(g.Players[t.seat].Hand); n > 0 {
				return 4 + float64(n), true
			}
			return 3, len(cards) >= 2 && !slices.ContainsFunc(cards, func(c card) bool { return aiCardValue(c) >= 7 })
		},
	})
	packOnRoundReset(func(g *room, seat int) { delete(g.Players[seat].Counters, "feibian-penalty") })
	packOnTurnReset(func(g *room, seat int) {
		for key := range g.Players[seat].Counters {
			if strings.HasPrefix(key, "kuangjuan-card:") {
				delete(g.Players[seat].Counters, key)
			}
		}
	})
	registerPrompt("feibian", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Source) || !g.hasSkill(a.Seat, "feibian") {
			return
		}
		g.announceSkill(a.Seat, "feibian")
		p := &g.Players[a.Source]
		p.mark("feibian-penalty", min(feibianBaseSeconds-1, p.Counters["feibian-penalty"]+1))
		if len(p.Hand) > 0 {
			g.takeSkillCards(a.Source, []card{p.Hand[rand.IntN(len(p.Hand))]})
		}
	}})
	packOn("turn-end", "feibian-timeout", func(g *room, seat int) []promptSpec {
		if packTurnMark(g, seat, "feibian-timeout") {
			for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "feibian") }) {
				return []promptSpec{{Key: "feibian-timeout", Seat: seat, Source: owner, Automatic: true}}
			}
		}
		return nil
	})
	registerPrompt("feibian-timeout", promptHandler{Resolve: func(g *room, a promptAnswer) {
		g.announceSkill(a.Source, "feibian")
		g.loseHP(a.Seat, 1)
	}})
}

func (g *room) offerFeibian(event combatEvent) {
	if !g.alive(event.Source) {
		return
	}
	for _, owner := range g.livingTargets(func(i int) bool {
		return g.hasSkill(i, "feibian") && (i == event.Source && g.Turn == i ||
			i != event.Source && (event.Target == i || slices.Contains(event.Targets, i)))
	}) {
		g.queuePrompt(promptSpec{Key: "feibian", Seat: owner, Source: event.Source, Automatic: true})
	}
}

func (g *room) feibianPlaySeconds() int {
	if g.Phase != playing || g.TablePhase != "play" || g.Pending || g.ResumeEnd || g.DebugPausedAt != 0 ||
		g.Players[g.Turn].SkipPlay || !g.alive(g.Turn) || g.isComputer(g.Turn) {
		return 0
	}
	penalty := g.Players[g.Turn].Counters["feibian-penalty"]
	if penalty > 0 || g.hasSkill(g.Turn, "feibian") {
		return max(1, feibianBaseSeconds-penalty)
	}
	return 0
}
