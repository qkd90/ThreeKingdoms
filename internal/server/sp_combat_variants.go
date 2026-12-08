package server

import (
	"fmt"
	"slices"
	"strconv"
)

func init() {
	registerPackSkills(map[string]skillInfo{
		"sp_manwang": {ID: "sp_manwang", Name: "蛮王", Text: "出牌阶段可弃任意张牌，按张数执行当前仍保留的前几项。依次为获得叛侵、摸一张、回复一点体力、摸两张并失去叛侵。"},
		"sp_panqin":  {ID: "sp_panqin", Name: "叛侵", Text: "出牌和弃牌阶段结束时，可用本阶段弃到弃牌堆且仍在其中的牌转化南蛮入侵。目标数至少等于材料张数时，执行并永久删去蛮王的最后一项。"},
		"sp_liantao": {ID: "sp_liantao", Name: "连讨", Text: "出牌阶段开始时可令另一名角色选红色或黑色。亮出全部手牌，将选中颜色的牌依次当决斗对其使用，任一方濒死即停。按你以此对目标造成的伤害摸牌。未伤及目标时，改为摸一张、本回合手牌上限加一且不能使用杀。"},
	})
	packRole{role: general("sp_menghuo", "SP孟获", packSP, "qun", "male", 4, "sp_manwang")}.registerWithPortrait("menghuo")
	packRole{role: general("sp_sunce", "SP孙策", packSP, "qun", "male", 4, "sp_liantao")}.registerWithPortrait("sunce")

	registerPackSkill("sp_manwang", packSkill{
		Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			n := len(p.handAndGear())
			if !g.hasSkill(seat, "sp_manwang") || n == 0 {
				return nil
			}
			a := actionFor("sp_manwang", "", 0, "")
			a.Min, a.Max, a.Equipment = 1, n, true
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, cards []card, _ []int) error {
			n := min(len(cards), 4-g.Players[seat].Counters["sp-manwang-removed"])
			for step := 1; step <= n; step++ {
				g.spManwangStep(seat, step)
			}
			return nil
		},
		Cards: func(g *room, seat int, _ skillAction) []int {
			p := &g.Players[seat]
			n := 1
			if p.HP < p.MaxHP && p.Counters["sp-manwang-removed"] <= 1 && len(p.Hand) >= 5 {
				n = 3
			}
			return skillCardIDs(jieHillCheapest(p.handAndGear(), n), func(card) bool { return true })
		},
		Score: func(g *room, t aiTactics, _ skillAction, cards []card, _ *move) (float64, bool) {
			p := &g.Players[t.seat]
			usable := p.Counters["sp-manwang-removed"] < 4 && (len(cards) >= 3 || !g.hasSkill(t.seat, "sp_panqin") && aiCardValue(cards[0]) <= 4)
			return 4.2, usable
		},
	})
	packOnDiscard(func(g *room, seat int, cards []card) {
		if !g.hasSkill(seat, "sp_manwang") || g.Turn != seat || g.TablePhase != "play" && g.TablePhase != "discard" {
			return
		}
		p := &g.Players[seat]
		for _, c := range cards {
			p.mark("sp-panqin-discard:"+strconv.Itoa(c.ID), g.PhaseNumber+1)
		}
	})
	packOnPlayEnd(func(g *room, seat int) {
		if s, ok := g.spPanqinOffer(seat); ok {
			g.queuePrompt(s)
		}
	})
	packOn("discard-end", "sp_panqin", func(g *room, seat int) []promptSpec {
		if s, ok := g.spPanqinOffer(seat); ok {
			return []promptSpec{s}
		}
		return nil
	})
	registerPrompt("sp_panqin", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			var materials []card
			for _, c := range a.Pool {
				if g.removeDiscard(c) {
					materials = append(materials, c)
				}
			}
			if len(materials) == 0 {
				return
			}
			g.announceSkill(a.Seat, a.Key)
			cardPlayed := card{Kind: "savage_assault", ConvertedBy: "sp_panqin", Material: &materials}
			targets := g.areaVictims(a.Seat, cardPlayed.Kind, false, false)
			if len(targets) >= len(materials) {
				g.queuePrompt(promptSpec{Key: "sp_panqin-update", Seat: a.Seat, Source: a.Seat, Automatic: true})
			}
			g.LastDamageCard = &cardPlayed
			g.noteUsedCard(a.Seat, cardPlayed)
			g.recordCombat(combatEvent{Type: "area", Source: a.Seat, Target: -1, Targets: targets, Skill: a.Key, Card: cardPlayed.Kind}, materials...)
			g.discardPublic(materials...)
			g.startAreaTrick(a.Seat, cardPlayed.Kind, targets)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			t := g.aiTactics(s.Seat, aiExpert)
			return promptAnswer{}.base(s), t.areaValue("savage_assault", false, false) > 0
		},
	})
	registerPrompt("sp_panqin-update", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		p := &g.Players[a.Seat]
		remaining := 4 - p.Counters["sp-manwang-removed"]
		if remaining > 0 {
			g.spManwangStep(a.Seat, remaining)
			p.mark("sp-manwang-removed", p.Counters["sp-manwang-removed"]+1)
			g.record(fmt.Sprintf("%s 的「蛮王」移除了最后一项", p.battleLogName()))
		}
	}})

	packOn("play-start", "sp_liantao", func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, "sp_liantao") || len(g.Players[seat].Hand) == 0 {
			return nil
		}
		targets := g.livingTargets(func(i int) bool { return i != seat })
		if len(targets) > 0 {
			return []promptSpec{{Key: "sp_liantao", Name: "连讨", Text: "可令一名其他角色选择要转化决斗的颜色",
				Seat: seat, Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true}}
		}
		return nil
	})
	registerPrompt("sp_liantao", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, a.Key)
			g.askPrompt(promptSpec{Key: "sp_liantao-color", Name: "连讨", Text: "选择一种颜色，令孙策使用该色手牌转化决斗",
				Seat: a.Targets[0], Source: a.Seat, Aim: a.Targets[0], Options: []string{"红色", "黑色"}})
		}
	}})
	registerPrompt("sp_liantao-color", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Source) {
				return
			}
			p := &g.Players[a.Source]
			p.mark("sp-liantao-target", a.Aim+1)
			p.mark("sp-liantao-damage", 0)
			delete(p.Counters, "sp-liantao-stop")
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Source, Target: a.Source, Skill: "sp_liantao", Detail: "展示全部手牌"}, p.Hand...)
			color := "red"
			if a.Option == "黑色" {
				color = "black"
			}
			var pool []card
			for _, c := range p.Hand {
				if g.colorOf(a.Source, c) == color {
					pool = append(pool, c)
				}
			}
			g.queuePrompt(promptSpec{Key: "sp_liantao-next", Seat: a.Source, Source: a.Source, Aim: a.Aim, Pool: pool, Automatic: true})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			// 颜色是盲选，根据自己能应付的决斗轮数选择。
			option := "红色"
			if g.Players[s.Seat].HP > 2 {
				option = "黑色"
			}
			return promptAnswer{Option: option}.base(s), true
		},
	})
	registerPrompt("sp_liantao-next", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		p := &g.Players[a.Seat]
		pool := a.Pool
		for len(pool) > 0 && g.alive(a.Aim) && p.Counters["sp-liantao-stop"] == 0 {
			material := pool[0]
			pool = pool[1:]
			if !slices.Contains(p.Hand, material) || g.qianxiBlocked(a.Seat, material) {
				continue
			}
			payment := []card{material}
			duel := material
			duel.Kind, duel.OriginalKind, duel.ConvertedBy, duel.Material = "duel", material.Kind, "sp_liantao", &payment
			if target, err := g.cardTarget(a.Seat, duel, a.Aim); err != nil || target != a.Aim {
				continue
			}
			g.queuePrompt(promptSpec{Key: a.Key, Seat: a.Seat, Source: a.Seat, Aim: a.Aim, Pool: pool, Automatic: true})
			if err := g.playEffectiveCard(a.Seat, move{Action: "play", Target: a.Aim}, duel, payment); err != nil {
				g.record("「连讨」不能使用下一张决斗")
			}
			return
		}
		n := p.Counters["sp-liantao-damage"]
		delete(p.Counters, "sp-liantao-target")
		if n == 0 {
			p.NoStrike = true
			packMarkTurn(g, a.Seat, "sp-liantao-limit")
			n = 1
		}
		g.draw(a.Seat, n)
	}})
	packOnDying(func(g *room, _, target int) []pendingState {
		if g.alive(g.Turn) {
			p := &g.Players[g.Turn]
			aim := p.Counters["sp-liantao-target"] - 1
			if aim >= 0 && (target == g.Turn || target == aim) {
				p.mark("sp-liantao-stop", 1)
			}
		}
		return nil
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if !g.alive(step.Source) || step.DamageCard == nil || step.DamageCard.ConvertedBy != "sp_liantao" {
			return nil
		}
		p := &g.Players[step.Source]
		if p.Counters["sp-liantao-target"] == step.Target+1 {
			p.mark("sp-liantao-damage", p.Counters["sp-liantao-damage"]+step.Damage)
		}
		return nil
	})
	packOnHandLimit(func(g *room, seat int) int {
		if packTurnMark(g, seat, "sp-liantao-limit") {
			return 1
		}
		return 0
	})
}

func (g *room) spManwangStep(seat, step int) {
	p := &g.Players[seat]
	switch step {
	case 1:
		if !slices.Contains(p.AcquiredSkills, "sp_panqin") {
			p.AcquiredSkills = append(p.AcquiredSkills, "sp_panqin")
		}
	case 2:
		g.draw(seat, 1)
	case 3:
		g.heal(seat, 1)
	case 4:
		g.draw(seat, 2)
		p.AcquiredSkills = slices.DeleteFunc(p.AcquiredSkills, func(id string) bool { return id == "sp_panqin" })
	}
}

func (g *room) spPanqinOffer(seat int) (promptSpec, bool) {
	p := &g.Players[seat]
	if !g.hasSkill(seat, "sp_panqin") || p.QiaoshuoLost || p.SelfOnlyTurn == g.TurnNumber+1 {
		return promptSpec{}, false
	}
	var pool []card
	for _, c := range g.Discard {
		if p.Counters["sp-panqin-discard:"+strconv.Itoa(c.ID)] == g.PhaseNumber+1 {
			pool = append(pool, c)
		}
	}
	return promptSpec{Key: "sp_panqin", Name: "叛侵", Text: "可把本阶段弃置且仍在弃牌堆的牌当南蛮入侵使用",
		Seat: seat, Source: seat, Pool: pool, Skip: true}, len(pool) > 0
}
