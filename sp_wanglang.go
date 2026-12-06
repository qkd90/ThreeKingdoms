package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

type gusheComparison struct {
	Source  int
	Targets []int
	Picked  [seatLimit]int
	Rank    int
}

func init() {
	registerPackSkills(map[string]skillInfo{
		"jieyong": {ID: "jieyong", Name: "竭勇", Text: "可以将手牌中仅剩的一张红色牌当杀使用或打出。"},
		"gushe":   {ID: "gushe", Name: "鼓舌", Text: "出牌阶段限一次，用同一张牌与至多三名角色拼点。逐个结算，每场未赢者弃一张牌或令你摸一张。你每输或平一场获得一枚饶舌，达到七枚时阵亡。"},
		"jici":    {ID: "jici", Name: "激词", Text: "鼓舌亮牌后，若你的点数不大于饶舌数，可以增加等同于饶舌数的点数，并重置本阶段鼓舌的发动限制。"},
	})
	packRole{role: general("jie_guanping", "界关平", packJie, "shu", "male", 4, "longyin", "jieyong"), mediaPending: true}.registerWithPortrait("guanping")
	packRole{role: general("wanglang", "王朗", packSP, "wei", "male", 3, "gushe", "jici"), mediaPending: true}.register()

	registerPackSkill("jieyong", packSkill{
		Keep: true, Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "jieyong") {
				return nil
			}
			var red card
			for _, c := range g.Players[seat].Hand {
				if !g.isRed(seat, c) {
					continue
				}
				if red.ID != 0 {
					return nil
				}
				red = c
			}
			if red.ID == 0 || g.qianxiBlocked(seat, red) || g.fuhunJieBlocked(seat, red) {
				return nil
			}
			red.OriginalKind, red.Kind, red.ConvertedBy = red.Kind, "slash", "jieyong"
			a, ok := g.declaredCardAction(seat, red, true, 1, []int{red.ID})
			a.Equipment = false
			if ok {
				return []skillAction{a}
			}
			return nil
		},
		Use: func(g *room, seat int, m move, _ skillAction, cards []card, targets []int) error {
			c := cards[0]
			c.OriginalKind, c.Kind, c.ConvertedBy, c.Material = c.Kind, "slash", "jieyong", &cards
			if g.Pending {
				g.takeSkillCards(seat, cards, true)
				return g.resolveDeclaredResponse(seat, m, c, cards...)
			}
			return g.useDeclaredPlaying(seat, m, c, cards, targets)
		},
		Score: func(g *room, t aiTactics, _ skillAction, cards []card, m *move) (float64, bool) {
			c := cards[0]
			if c.Kind == "peach" || isSlashKind(c.Kind) {
				return 0, false
			}
			c.OriginalKind, c.Kind, c.ConvertedBy = c.Kind, "slash", "jieyong"
			return t.slashValue(&c, m.Target, 1) - .5*float64(aiCardValue(cards[0])), !g.sameTeam(t.seat, m.Target)
		},
	})
	registerPackSkill("gushe", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "gushe") || p.Counters["gushe-phase"] == g.PhaseNumber+1 || g.Gushe != nil || len(p.Hand) == 0 {
				return nil
			}
			a := actionFor("gushe", "", 1, "eligible")
			a.EligibleTargets = g.livingTargets(func(i int) bool { return i != seat && len(g.Players[i].Hand) > 0 })
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			a.MinTargets, a.Targets = 1, min(3, len(a.EligibleTargets))
			return []skillAction{a}
		},
		Cards: func(g *room, seat int, _ skillAction) []int {
			hand := g.Players[seat].Hand
			if len(hand) == 0 {
				return nil
			}
			best := slices.MaxFunc(hand, func(a, b card) int { return g.pindianRank(seat, a) - g.pindianRank(seat, b) })
			return []int{best.ID}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, cards []card, targets []int) error {
			g.Players[seat].mark("gushe-phase", g.PhaseNumber+1)
			ordered := slices.Clone(targets)
			slices.SortFunc(ordered, func(a, b int) int {
				return (a-seat+g.seatCount())%g.seatCount() - (b-seat+g.seatCount())%g.seatCount()
			})
			comparison := &gusheComparison{Source: seat, Targets: ordered}
			comparison.Picked[seat] = cards[0].ID
			g.Gushe = comparison
			asks := make([]promptSpec, 0, len(ordered)+1)
			for _, target := range ordered {
				if g.hasSkill(target, "hanzhan_jie") {
					asks = append(asks, promptSpec{Key: "gushe-hanzhan", Name: "酣战", Text: "可使王朗随机选择拼点手牌", Seat: target, Source: seat, Skip: true})
				}
				ask := promptSpec{Key: "gushe-pick", Name: "鼓舌", Text: "选择拼点牌，所有人选毕后统一亮出", Seat: target, Source: seat, MinCards: 1, MaxCards: 1}
				if g.hasSkill(target, "tianbian") && len(g.Deck)+len(g.Discard) >= len(ordered) {
					ask.Options, ask.MinCards = []string{"手牌", "牌堆顶"}, 0
					ask.OptionCards = map[string]int{"手牌": 1, "牌堆顶": 0}
				}
				asks = append(asks, ask)
			}
			asks = append(asks, promptSpec{Key: "gushe-reveal", Seat: seat, Automatic: true})
			g.startPromptChain(asks)
			return nil
		},
		Score: func(g *room, t aiTactics, a skillAction, cards []card, m *move) (float64, bool) {
			if g.pindianRank(t.seat, cards[0]) < 10 || g.Players[t.seat].Counters["raoshe"] >= 6 || g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			m.Targets = []int{m.Target}
			for _, other := range a.EligibleTargets {
				if other != m.Target && !g.sameTeam(t.seat, other) && len(m.Targets) < a.Targets {
					m.Targets = append(m.Targets, other)
				}
			}
			return 3.0 + float64(len(m.Targets)), true
		},
	})
	registerPrompt("gushe-hanzhan", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || g.Gushe == nil {
			return
		}
		hand := g.Players[a.Source].Hand
		if len(hand) > 0 {
			g.Gushe.Picked[a.Source] = hand[rand.IntN(len(hand))].ID
			g.announceSkill(a.Seat, "hanzhan_jie")
		}
	}})
	registerPrompt("gushe-pick", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && len(a.Cards) > 0 && g.Gushe != nil {
				g.Gushe.Picked[a.Seat] = a.Cards[0].ID
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			hand := g.Players[s.Seat].Hand
			if len(hand) == 0 {
				return promptAnswer{}, false
			}
			c := slices.MaxFunc(hand, func(a, b card) int { return g.pindianRank(s.Seat, a) - g.pindianRank(s.Seat, b) })
			a := promptAnswer{Cards: []card{c}}.base(s)
			if len(s.Options) > 0 {
				a.Option = s.Options[0]
			}
			return a, true
		},
	})
	registerPrompt("gushe-reveal", promptHandler{Resolve: func(g *room, _ promptAnswer) {
		comparison := g.Gushe
		if comparison == nil {
			return
		}
		var revealed [seatLimit]card
		participants := append([]int{comparison.Source}, comparison.Targets...)
		for _, seat := range participants {
			hand := g.Players[seat].Hand
			id := comparison.Picked[seat]
			if index := slices.IndexFunc(hand, func(c card) bool { return c.ID == id }); index >= 0 {
				revealed[seat] = hand[index]
				g.Players[seat].Hand = slices.Delete(hand, index, index+1)
			} else if id == 0 && g.alive(seat) {
				revealed[seat], _ = g.takeTop()
			}
		}
		for _, seat := range participants {
			c := revealed[seat]
			if c.ID == 0 {
				continue
			}
			g.putInDiscard(c)
			g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: comparison.Source, Skill: "gushe", Detail: "拼点"}, c)
			if comparison.Picked[seat] != 0 {
				g.onCardLost(seat, c)
				g.afterHandLost(seat)
			}
		}
		comparison.Rank = g.pindianRank(comparison.Source, revealed[comparison.Source])
		var followups []promptSpec
		if g.hasSkill(comparison.Source, "jici") && comparison.Rank <= g.Players[comparison.Source].Counters["raoshe"] {
			followups = append(followups, promptSpec{Key: "jici", Name: "激词", Text: "可增加拼点点数并重置鼓舌", Seat: comparison.Source, Source: comparison.Source, Skip: true})
		}
		for _, seat := range comparison.Targets {
			if c := revealed[seat]; c.ID != 0 {
				followups = append(followups, promptSpec{Key: "gushe-compare", Seat: comparison.Source, Source: comparison.Source,
					Aim: seat, Amount: g.pindianRank(seat, c), Automatic: true})
			}
		}
		followups = append(followups, promptSpec{Key: "gushe-finish", Seat: comparison.Source, Automatic: true})
		g.startPromptChain(followups)
	}})
	registerPrompt("jici", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.Gushe != nil {
			g.announceSkill(a.Seat, "jici")
			g.Gushe.Rank = min(13, g.Gushe.Rank+g.Players[a.Seat].Counters["raoshe"])
			delete(g.Players[a.Seat].Counters, "gushe-phase")
		}
	}})
	registerPrompt("gushe-compare", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || g.Gushe == nil || !g.alive(a.Aim) {
			return
		}
		rank := g.Gushe.Rank
		g.record(fmt.Sprintf("「鼓舌」%s 为 %d，%s 为 %d", g.battleLogName(a.Source), rank, g.battleLogName(a.Aim), a.Amount))
		var penalties []promptSpec
		for _, result := range []struct{ seat, own, other int }{{a.Aim, a.Amount, rank}, {a.Source, rank, a.Amount}} {
			if result.own > result.other {
				continue
			}
			if result.seat == a.Source {
				p := &g.Players[a.Source]
				p.mark("raoshe", p.Counters["raoshe"]+1)
				g.record(fmt.Sprintf("%s 获得第 %d 枚饶舌", p.battleLogName(), p.Counters["raoshe"]))
				if p.Counters["raoshe"] >= 7 {
					g.Gushe = nil
					g.eliminate(-1, a.Source)
					return
				}
			}
			ask := promptSpec{Key: "gushe-lose", Name: "鼓舌", Text: "弃一张牌，或令王朗摸一张", Seat: result.seat,
				Source: a.Source, Options: []string{"令其摸牌"}, Equipment: true}
			if len(g.Players[result.seat].handAndGear()) > 0 {
				ask.Options = append(ask.Options, "弃一张牌")
				ask.MaxCards, ask.OptionCards = 1, map[string]int{"令其摸牌": 0, "弃一张牌": 1}
			}
			penalties = append(penalties, ask)
		}
		g.startPromptChain(penalties)
	}})
	registerPrompt("gushe-lose", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && len(a.Cards) == 1 {
				g.takeSkillCards(a.Seat, a.Cards)
			} else if !a.Declined {
				g.draw(a.Source, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Option: "令其摸牌"}.base(s)
			if !g.sameTeam(s.Seat, s.Source) && len(s.Options) > 1 {
				low := jieHillCheapest(g.Players[s.Seat].handAndGear(), 1)
				if len(low) > 0 && aiCardValue(low[0]) <= 5 {
					a.Option, a.Cards = "弃一张牌", low
				}
			}
			return a, true
		},
	})
	registerPrompt("gushe-finish", promptHandler{Resolve: func(g *room, _ promptAnswer) { g.Gushe = nil }})
	packOnDeathCleanup(func(g *room, target int) {
		if g.Gushe != nil && g.Gushe.Source == target {
			g.Gushe = nil
		}
	})
}
