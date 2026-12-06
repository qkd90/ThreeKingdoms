package main

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
)

type heavenBook struct {
	ID      int
	Creator int
	Holder  int
	Timing  string
	Effect  string
	Uses    int
	Pending bool `json:",omitempty"`
}

var bookTimings = map[string]string{
	"prepare": "准备阶段", "draw-start": "摸牌阶段开始", "play-start": "出牌阶段开始", "end": "结束阶段",
	"use": "使用牌后", "targeted": "成为他人用牌目标后", "dodge": "使用或打出闪后", "equip-lost": "失去装备后",
	"damage": "受到伤害后", "dealt": "造成伤害后", "empty": "失去最后的手牌后", "dying": "有角色进入濒死时",
}

var bookEffects = map[string]string{
	"draw": "摸一张牌", "discard": "弃置一名角色区域里的一张牌", "steal": "获得另一名角色区域里的一张牌",
	"heal": "回复一点体力", "fill": "手牌摸至体力上限，至多五张", "flip": "令一名角色摸两张牌并翻面",
	"give-draw": "令至多两名角色各摸一张", "tricks": "从牌堆获得两张锦囊", "nonbasic": "从牌堆获得两张非基本牌",
	"cost-hp": "失去一点体力，然后摸三张", "increase": "体力上限低于场上最高值时增加一点上限", "slash": "视为使用一张不限距离和次数的杀",
}

func init() {
	registerPackSkills(map[string]skillInfo{
		"qingshu": {ID: "qingshu", Name: "青书", Text: "开局、准备阶段和结束阶段各书写一册天书，从三种随机时机与三种随机效果中分别选择。天书在首次发动前仅持有者可见，自己书写的天书发动两次后移除。"},
		"shoushu": {ID: "shoushu", Name: "授术", Text: "出牌阶段限一次，将一册尚未发动的天书交给另一名角色。该角色发动一次后移除该书。"},
		"hedao":   {ID: "hedao", Name: "合道", Text: "其他角色至多持有一册天书，你初始至多持有两册。首次脱离濒死后，上限增加至三册。"},
	})
	packRole{role: general("nanhualaoxian", "南华老仙", packSP, "qun", "male", 3, "qingshu", "shoushu", "hedao"),
		locked: []string{"qingshu", "hedao"}, mediaPending: true}.register()
	packOn("turn-start", "qingshu-opening", func(g *room, _ int) []promptSpec {
		if g.TurnNumber != 1 {
			return nil
		}
		var specs []promptSpec
		for _, seat := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "qingshu") }) {
			specs = append(specs, promptSpec{Key: "qingshu-write", Seat: seat, Source: seat, Automatic: true})
		}
		return specs
	})
	for _, timing := range []string{"prepare", "draw-start", "play-start", "end"} {
		packOn(timing, "tianshu-"+timing, func(g *room, seat int) []promptSpec {
			specs := g.bookOffers(seat, timing)
			if (timing == "prepare" || timing == "end") && g.hasSkill(seat, "qingshu") {
				specs = append(specs, promptSpec{Key: "qingshu-write", Seat: seat, Source: seat, Automatic: true})
			}
			return specs
		})
	}
	registerPrompt("qingshu-write", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, "qingshu")
			g.askPrompt(promptSpec{Key: "qingshu-time", Name: "青书", Text: "选择天书的触发时机", Seat: a.Seat, Source: a.Seat, Options: bookChoices(bookTimings)})
		}
	}})
	registerPrompt("qingshu-time", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.askPrompt(promptSpec{Key: "qingshu-effect", Tag: a.Option, Name: "青书", Text: "选择天书的效果",
				Seat: a.Seat, Source: a.Seat, Options: bookChoices(bookEffects)})
		}
	}})
	registerPrompt("qingshu-effect", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		g.BookSerial++
		book := heavenBook{ID: g.BookSerial, Creator: a.Seat, Holder: a.Seat}
		for key, text := range bookTimings {
			if text == a.Tag {
				book.Timing = key
			}
		}
		for key, text := range bookEffects {
			if text == a.Option {
				book.Effect = key
			}
		}
		g.addBook(book)
		g.record(g.battleLogName(a.Seat) + " 写成一册天书")
	}})
	registerPackSkill("shoushu", packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "shoushu") {
				return nil
			}
			targets := g.livingTargets(func(i int) bool { return i != seat })
			var actions []skillAction
			for _, book := range g.Books {
				if book.Creator == seat && book.Holder == seat && book.Uses == 0 && len(targets) > 0 {
					a := actionFor("shoushu", strconv.Itoa(book.ID), 0, "eligible")
					a.Name, a.EligibleTargets = "授术 · "+bookTimings[book.Timing], targets
					a.Text = bookEffects[book.Effect]
					actions = append(actions, a)
				}
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, targets []int) error {
			id, _ := strconv.Atoi(m.Choice)
			for i, book := range g.Books {
				if book.ID == id && book.Holder == seat {
					g.Books = slices.Delete(g.Books, i, i+1)
					book.Holder = targets[0]
					g.addBook(book)
					g.record(g.battleLogName(seat) + " 以「授术」交给 " + g.battleLogName(book.Holder) + " 一册天书")
					return nil
				}
			}
			return promptError("这卷天书已不在你的武将牌上")
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			return 3, g.sameTeam(t.seat, m.Target) && !slices.ContainsFunc(g.Books, func(b heavenBook) bool { return b.Holder == m.Target })
		},
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		return slices.Concat(g.bookOffers(step.Source, "dealt"), g.bookOffers(step.Target, "damage"))
	})
	packOnDying(func(g *room, _, _ int) []pendingState {
		var steps []pendingState
		for _, seat := range g.livingTargets(func(int) bool { return true }) {
			for _, spec := range g.bookOffers(seat, "dying") {
				steps = append(steps, pendingState{Kind: "skill-prompt", SkillPrompt: &spec})
			}
		}
		return steps
	})
	packOnHandLost(func(g *room, seat int) {
		if len(g.Players[seat].Hand) == 0 {
			for _, spec := range g.bookOffers(seat, "empty") {
				g.queuePrompt(spec)
			}
		}
	})
	packOnDeathCleanup(func(g *room, seat int) {
		g.Books = slices.DeleteFunc(g.Books, func(book heavenBook) bool { return book.Creator == seat || book.Holder == seat })
	})
	registerPrompt("tianshu", promptHandler{Resolve: func(g *room, a promptAnswer) {
		index := slices.IndexFunc(g.Books, func(book heavenBook) bool { return a.CardID == book.ID && a.Seat == book.Holder })
		if index < 0 {
			return
		}
		book := &g.Books[index]
		book.Pending = false
		if a.Declined {
			return
		}
		effect := book.Effect
		book.Uses++
		if book.Uses >= 2 || book.Holder != book.Creator {
			g.Books = slices.Delete(g.Books, index, index+1)
		}
		g.announceSkill(a.Seat, "qingshu")
		g.record(g.battleLogName(a.Seat) + " 翻开天书 · " + bookEffects[effect])
		p := &g.Players[a.Seat]
		switch effect {
		case "draw":
			g.draw(a.Seat, 1)
		case "discard":
			g.dismantle(a.Seat, a.Targets[0])
		case "steal":
			g.steal(a.Seat, a.Targets[0])
		case "heal":
			g.heal(a.Seat, 1)
		case "fill":
			g.draw(a.Seat, min(5, p.MaxHP-len(p.Hand)))
		case "flip":
			g.draw(a.Targets[0], 2)
			g.flip(a.Targets[0])
		case "give-draw":
			for _, target := range a.Targets {
				g.draw(target, 1)
			}
		case "tricks", "nonbasic":
			var picked []card
			g.Deck = slices.DeleteFunc(g.Deck, func(c card) bool {
				if len(picked) == 2 || effect == "tricks" && cardType(c.Kind) != "trick" || effect == "nonbasic" && isBasicKind(c.Kind) {
					return false
				}
				picked = append(picked, c)
				return true
			})
			g.receiveCards(a.Seat, picked...)
		case "cost-hp":
			g.queuePrompt(promptSpec{Key: "tianshu-draw", Seat: a.Seat, Source: a.Seat, Automatic: true})
			g.loseHP(a.Seat, 1)
		case "increase":
			p.MaxHP++
		case "slash":
			victim := a.Targets[0]
			c := card{Kind: "slash", ConvertedBy: "qingshu"}
			g.recordCombat(combatEvent{Source: a.Seat, Target: victim, Card: "slash", Skill: "qingshu"})
			g.startAttack(a.Seat, victim, &c)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		a := promptAnswer{}.base(s)
		if s.Tag == "cost-hp" && g.Players[s.Seat].HP <= 1 {
			return a.withDecline(), true
		}
		for _, seat := range s.Eligible {
			if g.sameTeam(seat, s.Seat) != (s.Tag == "discard" || s.Tag == "steal" || s.Tag == "slash" || s.Tag == "flip") {
				a.Targets = append(a.Targets, seat)
				if len(a.Targets) == s.MaxTargets {
					break
				}
			}
		}
		return a, len(a.Targets) >= s.MinTargets
	}})
	registerPrompt("tianshu-draw", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.draw(a.Seat, 3)
		}
	}})
}

func bookChoices(pool map[string]string) []string {
	choices := slices.Collect(maps.Values(pool))
	slices.Sort(choices)
	rand.Shuffle(len(choices), func(i, j int) { choices[i], choices[j] = choices[j], choices[i] })
	return choices[:3]
}

func (g *room) addBook(book heavenBook) {
	limit := 1
	if g.hasSkill(book.Holder, "hedao") {
		limit = 2 + g.Players[book.Holder].Counters["hedao-expanded"]
	}
	var index []int
	for i, existing := range g.Books {
		if existing.Holder == book.Holder {
			index = append(index, i)
		}
	}
	for i := len(index) - limit; i >= 0; i-- {
		g.Books = slices.Delete(g.Books, index[i], index[i]+1)
	}
	g.Books = append(g.Books, book)
}

func (g *room) bookOffers(seat int, timing string) []promptSpec {
	if !g.alive(seat) || len(g.Books) == 0 {
		return nil
	}
	var offers []promptSpec
	for i := range g.Books {
		book := &g.Books[i]
		if book.Holder != seat || book.Timing != timing || book.Pending {
			continue
		}
		p := &g.Players[seat]
		spec := promptSpec{Key: "tianshu", Name: "天书", Text: bookEffects[book.Effect], Tag: book.Effect, Seat: seat, Source: seat, CardID: book.ID, Skip: true}
		switch book.Effect {
		case "heal":
			if p.HP >= p.MaxHP {
				continue
			}
		case "fill":
			if len(p.Hand) >= p.MaxHP {
				continue
			}
		case "increase":
			if !g.hasOtherSeat(seat, func(i int) bool { return g.Players[i].MaxHP > p.MaxHP }) {
				continue
			}
		case "slash", "steal", "discard", "give-draw", "flip":
			spec.Eligible = g.livingTargets(func(i int) bool {
				switch book.Effect {
				case "slash":
					return i != seat && !g.slashProhibited(seat, i) && (!g.hasSkill(i, "kongcheng") || len(g.Players[i].Hand) > 0)
				case "steal", "discard":
					return (i != seat || book.Effect == "discard") && g.areaCardCount(i) > 0
				default:
					return true
				}
			})
			if len(spec.Eligible) == 0 {
				continue
			}
			spec.MinTargets, spec.MaxTargets = 1, 1
			if book.Effect == "give-draw" {
				spec.MaxTargets = min(2, len(spec.Eligible))
			}
		}
		book.Pending = true
		offers = append(offers, spec)
	}
	return offers
}

func (g *room) bookUseEvents(event combatEvent) {
	for _, timing := range []string{"use", "dodge"} {
		if timing == "use" && event.Response || timing == "dodge" && event.Card != "jink" {
			continue
		}
		for _, spec := range g.bookOffers(event.Source, timing) {
			g.queuePrompt(spec)
		}
	}
	if !event.Response {
		targets := event.Targets
		if len(targets) == 0 {
			targets = []int{event.Target}
		}
		for _, target := range targets {
			if target != event.Source {
				for _, spec := range g.bookOffers(target, "targeted") {
					g.queuePrompt(spec)
				}
			}
		}
	}
}

func (book heavenBook) skill() skillInfo {
	return skillInfo{ID: fmt.Sprintf("tianshu-%d", book.ID), Name: "天书", Text: bookTimings[book.Timing] + " · " + bookEffects[book.Effect]}
}
