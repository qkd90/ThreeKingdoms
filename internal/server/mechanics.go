package server

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// exiledCard 记录被移出游戏的牌：到移出者的回合结束时归还给原主。
type exiledCard struct {
	Card   card
	Owner  int
	By     int
	Hidden bool `json:",omitempty"`
}

func (g *room) exileCard(owner, by int, c card) bool {
	if !g.removeAreaCard(owner, c) {
		return false
	}
	g.Exiled = append(g.Exiled, exiledCard{Card: c.physical(), Owner: owner, By: by})
	g.record(fmt.Sprintf("%s 的「%s」被移出游戏", g.battleLogName(owner), cardByID(c.delayedKind()).Name))
	g.recordCombat(combatEvent{Type: "move", Source: by, Target: owner, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Count: 1, Detail: "移出游戏"})
	g.onCardLost(owner, c)
	return true
}

func (g *room) returnExiled(by int) {
	if len(g.Exiled) == 0 {
		return
	}
	kept := make([]exiledCard, 0, len(g.Exiled))
	for _, entry := range g.Exiled {
		if entry.By != by {
			kept = append(kept, entry)
			continue
		}
		g.receiveCards(entry.Owner, entry.Card)
		if entry.Hidden {
			g.record(g.battleLogName(entry.Owner) + " 收回一张被移出游戏的手牌")
		} else {
			g.record(fmt.Sprintf("%s 收回被移出游戏的「%s」", g.battleLogName(entry.Owner), cardByID(entry.Card.Kind).Name))
		}
	}
	g.Exiled = kept
}

// releaseExiled 在角色阵亡时回收与他相关的移出游戏牌，避免牌永久脱离牌局。
func (g *room) releaseExiled(seat int) {
	if len(g.Exiled) == 0 {
		return
	}
	kept := make([]exiledCard, 0, len(g.Exiled))
	for _, entry := range g.Exiled {
		if entry.By != seat && entry.Owner != seat {
			kept = append(kept, entry)
			continue
		}
		if g.alive(entry.Owner) {
			g.receiveCards(entry.Owner, entry.Card)
		} else {
			g.discardPublic(entry.Card)
		}
	}
	g.Exiled = kept
}

// pindianHandlers 按技能登记拼点结束后的结算，key 为发起拼点的技能。
var pindianHandlers = map[string]func(g *room, source, target int, ca, cb card, win bool){}

func registerPindian(key string, handler func(g *room, source, target int, ca, cb card, win bool)) {
	pindianHandlers[key] = handler
}

func (g *room) clearPindian() {
	if g.PindianFromTop && g.PindianCard != nil {
		g.discardPublic(*g.PindianCard)
	}
	g.PindianKey, g.PindianSource, g.PindianTarget, g.PindianCard = "", 0, 0, nil
	g.PindianFromTop, g.PindianRandom = false, 0
}

// startPindian 让双方分别选牌。发起技能已经提交拼点牌时，直接询问另一方。
func (g *room) startPindian(key string, source, target int, chosen ...card) bool {
	if !g.alive(source) || !g.alive(target) || len(g.Players[source].Hand) == 0 || len(g.Players[target].Hand) == 0 {
		return false
	}
	g.PindianKey, g.PindianSource, g.PindianTarget, g.PindianCard = key, source, target, nil
	if len(chosen) > 0 {
		g.PindianCard = &chosen[0]
	}
	var offers []promptSpec
	for _, pair := range [][2]int{{source, target}, {target, source}} {
		if g.hasSkill(pair[0], "hanzhan_jie") {
			offers = append(offers, promptSpec{Key: "hanzhan_jie", Name: "酣战", Text: "可令拼点对方随机出一张手牌",
				Seat: pair[0], Source: pair[0], Aim: pair[1], Skip: true})
		}
	}
	if len(offers) > 0 {
		offers = append(offers, promptSpec{Key: "hanzhan_jie-start", Seat: source, Source: source, Aim: target, Automatic: true})
		g.startPromptChain(offers)
	} else if len(chosen) > 0 {
		g.askPindian(target)
	} else {
		g.askPindian(source)
	}
	return true
}

func (g *room) askPindian(seat int) {
	if g.PindianRandom&(1<<seat) != 0 {
		hand := g.Players[seat].Hand
		if len(hand) > 0 && g.alive(seat) {
			g.finishPindianSelection(seat, hand[rand.IntN(len(hand))], false)
		} else {
			g.clearPindian()
		}
		return
	}
	spec := promptSpec{Key: "pindian", Tag: g.PindianKey, Name: "拼点", Text: "请选择一张手牌拼点",
		Seat: seat, Source: g.PindianSource, Aim: g.PindianTarget, MinCards: 1, MaxCards: 1}
	if g.hasSkill(seat, "tianbian") && len(g.Deck)+len(g.Discard) > 0 {
		spec.Options = []string{"手牌", "牌堆顶"}
		spec.MinCards = 0
		spec.OptionCards = map[string]int{"手牌": 1, "牌堆顶": 0}
		spec.Text = "请选择一张手牌拼点，或用牌堆顶的牌拼点"
	}
	g.askPrompt(spec)
}

func (g *room) finishPindianSelection(seat int, c card, fromTop bool) {
	if seat == g.PindianSource {
		g.PindianCard, g.PindianFromTop = &c, fromTop
		g.askPindian(g.PindianTarget)
		return
	}
	if g.PindianCard == nil {
		g.clearPindian()
		if fromTop {
			g.discardPublic(c)
		}
		return
	}
	source, target, key := g.PindianSource, g.PindianTarget, g.PindianKey
	ca := *g.PindianCard
	g.PindianFromTop = false
	g.clearPindian()
	win := g.resolvePindian(source, target, ca, c)
	if handler, ok := pindianHandlers[key]; ok {
		handler(g, source, target, ca, c, win)
	}
}

func init() {
	registerPindian("tianyi", func(g *room, source, _ int, _, _ card, won bool) {
		p := &g.Players[source]
		if won {
			p.ExtraSlash++
			p.TianyiWon = true
			g.record("天义拼点获胜，本回合可多用一张杀，且不受距离限制")
		} else {
			p.NoStrike = true
			g.record("天义拼点未获胜，本回合不能使用杀")
		}
	})
	registerPindian("quhu", func(g *room, source, target int, _, _ card, won bool) {
		if won {
			g.setPending(pendingState{Kind: "quhu-damage", Source: target, Target: source, Aim: target, Declared: "quhu"})
			if len(g.skillActions(source)) == 0 {
				g.advancePending()
			}
		} else {
			g.damage(target, source, 1, "skill")
		}
	})
	registerPrompt("lieren-pindian", promptHandler{Resolve: func(g *room, a promptAnswer) {
		g.startPindian("lieren", a.Seat, a.Aim)
	}})
	registerPindian("lieren", func(g *room, source, target int, _, _ card, won bool) {
		if won {
			g.steal(source, target)
		}
	})
	registerPrompt("pindian", promptHandler{
		Validate: func(g *room, spec promptSpec, answer promptAnswer) error {
			if answer.Declined {
				return nil
			}
			if answer.Option == "牌堆顶" {
				if len(answer.Cards) != 0 {
					return promptError("选择牌堆顶拼点时不能同时选牌")
				}
				if len(g.Deck)+len(g.Discard) == 0 {
					return promptError("牌堆已空，不能用牌堆顶的牌拼点")
				}
				return nil
			}
			if len(answer.Cards) != 1 {
				return promptError("请选择一张手牌拼点")
			}
			return nil
		},
		Resolve: func(g *room, answer promptAnswer) {
			if answer.Declined {
				g.clearPindian()
				return
			}
			picked := answer.Cards
			if answer.Option == "牌堆顶" {
				top, ok := g.takeTop()
				if !ok {
					g.clearPindian()
					return
				}
				picked = []card{top}
			}
			g.finishPindianSelection(answer.Seat, picked[0], answer.Option == "牌堆顶")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			seat := spec.Seat
			answer := promptAnswer{}.base(spec)
			if slices.Contains(spec.Options, "牌堆顶") {
				answer.Option = "牌堆顶"
				return answer, true
			}
			hand := slices.Clone(g.Players[seat].Hand)
			slices.SortStableFunc(hand, func(a, b card) int { return cardRank(a) - cardRank(b) })
			// 拼点只需要赢过对方，优先用点数中上的牌。
			if len(hand) == 0 {
				return answer, false
			}
			answer.Cards = []card{hand[len(hand)/2]}
			return answer, true
		},
	})
}
