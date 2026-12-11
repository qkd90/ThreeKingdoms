package server

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

func (g *room) xianzhenAgainst(source, target int) bool {
	return g.alive(source) && g.Turn == source && target >= 0 && g.Players[source].XianzhenTarget == target+1
}

func (g *room) canUseXianzhenSlash(seat int) bool {
	p := &g.Players[seat]
	target := p.XianzhenTarget - 1
	return !p.NoSlash && !p.NoStrike && !p.XianzhenLost && g.alive(target) && g.xianzhenAgainst(seat, target)
}

func (g *room) xianzhenExtraTrick(kind string) bool {
	switch kind {
	case "snatch", "dismantlement", "duel", "fire_attack":
		return true
	}
	return false
}

func (g *room) effectiveCard(seat int, c card) card {
	g.jieYj1OnEffectiveCard(seat, &c)
	if g.KingdomWar != nil && g.KingdomWar.Battlefield && c.Kind == "peach" && c.ConvertedBy == "" && c.OriginalKind == "" {
		kind := ""
		if !g.Pending && g.Turn == seat {
			kind = "slash"
		} else if g.Pending {
			switch g.PendingKind {
			case "strike", "archery":
				kind = "jink"
			case "savage", "duel", "luanwu", "tiaoxin", "collateral", "blade":
				kind = "slash"
			}
		}
		if kind != "" {
			c.OriginalKind, c.Kind, c.ConvertedBy = c.Kind, kind, "kw-battlefield"
		}
	}
	if c.Kind == "analeptic" && g.hasSkill(seat, "jinjiu") {
		c.OriginalKind, c.Kind = c.Kind, "slash"
	}
	if c.Kind == "jink" && g.Players[seat].HP == 1 && g.hasSkill(seat, "shizhi") {
		c.OriginalKind, c.Kind, c.ConvertedBy = c.Kind, "slash", "shizhi"
	}
	return c
}

func (g *room) zhichiBlocks(source, target int, kind string) bool {
	if !g.alive(target) || g.Players[target].ZhichiTurn != g.TurnNumber+1 || !(isTrickKind(kind) || isSlashKind(kind)) {
		return false
	}
	g.announceSkill(target, "zhichi")
	g.record(fmt.Sprintf("%s 的「智迟」令【%s】对其无效", g.battleLogName(target), cardByID(kind).Name))
	g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Card: kind, Detail: "智迟"})
	return true
}

func (g *room) canGanlu(seat, first, second int) bool {
	a, b := len(g.Players[first].equipment()), len(g.Players[second].equipment())
	p := &g.Players[seat]
	return first != second && a+b > 0 && max(a-b, b-a) <= p.MaxHP-p.HP
}

func (g *room) sanyaoTargets(choice string) []int {
	var targets []int
	maximum := 0
	for seat := range g.seatCount() {
		if !g.alive(seat) {
			continue
		}
		n := g.Players[seat].HP
		if choice == "hand" {
			n = len(g.Players[seat].Hand)
		}
		if len(targets) == 0 || n > maximum {
			targets, maximum = targets[:0], n
		}
		if n == maximum {
			targets = append(targets, seat)
		}
	}
	return targets
}

func (g *room) revealBuyi(owner, dying int, c card) {
	g.recordCombat(combatEvent{Type: "reveal", Source: dying, Target: dying, Card: c.Kind,
		Skill: "buyi", Suit: g.effectiveSuit(dying, c), Rank: c.rank()})
	g.record(fmt.Sprintf("「补益」展示 %s 的【%s】", g.battleLogName(dying), cardByID(c.Kind).Name))
	if !isBasic(c.Kind) {
		g.takeSkillCards(dying, []card{c})
		g.heal(dying, 1)
		g.record(fmt.Sprintf("%s 因 %s 的「补益」回复 1 点体力", g.battleLogName(dying), g.battleLogName(owner)))
	}
}

func (g *room) offerZhenjun(seat int) bool {
	p := &g.Players[seat]
	skill := "zhenjun"
	if g.hasSkill(seat, "zhenjun_jie") {
		skill = "zhenjun_jie"
	}
	if !g.hasSkill(seat, skill) || slices.Contains(p.UsedSkills, "zhenjun-asked") {
		return false
	}
	var targets []int
	for i := range g.seatCount() {
		other := &g.Players[i]
		if g.alive(i) && slices.ContainsFunc(other.handAndGear(), func(c card) bool { return !g.discardProtected(seat, i, c) }) {
			targets = append(targets, i)
		}
	}
	if len(targets) == 0 {
		return false
	}
	p.UsedSkills = append(p.UsedSkills, "zhenjun-asked")
	g.askPrompt(promptSpec{Key: "zhenjun", Name: "镇军", Tag: skill, Seat: seat, Source: seat,
		Text:     "选择一名角色，弃置其 X 张牌（手牌数减体力值，至少为 1）",
		Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true})
	return true
}

func init() {
	registerPindian("xianzhen", func(g *room, source, target int, _, _ card, win bool) {
		p := &g.Players[source]
		if win {
			p.XianzhenTarget = target + 1
			g.record(fmt.Sprintf("「陷阵」：%s 本回合对 %s 用牌无距离和次数限制并无视其防具", p.battleLogName(), g.battleLogName(target)))
		} else {
			p.XianzhenLost = true
			g.record(fmt.Sprintf("「陷阵」：%s 本回合不能使用【杀】，手牌中的【杀】不计入上限", p.battleLogName()))
		}
	})
	registerPrompt("xianzhen-nihilo", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && g.alive(a.Aim) {
				g.announceSkill(a.Seat, "xianzhen")
				g.startAreaTrick(a.Seat, "ex_nihilo", []int{a.Seat, a.Aim})
			} else {
				g.startTrick(a.Seat, a.Seat, "ex_nihilo")
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !g.sameTeam(s.Seat, s.Aim)}.base(s), true
		},
	})

	registerPrompt("mingce-aim", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		g.askPrompt(promptSpec{Key: "mingce-choice", Name: "明策", Seat: a.Aim, Source: a.Source, Aim: a.Targets[0],
			Text:    fmt.Sprintf("对 %s 视为使用一张【杀】，或摸一张牌", g.Players[a.Targets[0]].Name),
			Options: []string{"使用杀", "摸牌"}})
	}})
	registerPrompt("mingce-choice", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			if a.Option == "使用杀" && g.alive(a.Aim) && !g.Players[a.Seat].NoSlash {
				c := card{Kind: "slash", Suit: "none"}
				g.record(fmt.Sprintf("%s 因「明策」对 %s 使用【杀】", g.battleLogName(a.Seat), g.battleLogName(a.Aim)))
				g.recordCombat(combatEvent{Source: a.Seat, Target: a.Aim, Card: c.Kind, Skill: "mingce"}, c)
				g.startAttack(a.Seat, a.Aim, &c)
			} else {
				g.draw(a.Seat, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Option: "摸牌"}.base(s)
			if !g.sameTeam(s.Seat, s.Aim) && !g.Players[s.Seat].NoSlash {
				a.Option = "使用杀"
			}
			return a, true
		},
	})

	registerPrompt("zhiman", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Aim) {
				return
			}
			if len(g.PendingQueue) == 0 || g.PendingQueue[0].Kind != "damage-apply" {
				return
			}
			g.PendingQueue = g.PendingQueue[1:]
			g.announceSkill(a.Seat, "zhiman")
			g.record(fmt.Sprintf("「制蛮」防止了对 %s 的伤害", g.battleLogName(a.Aim)))
			g.recordCombat(combatEvent{Type: "blocked", Source: a.Seat, Target: a.Aim, Detail: "制蛮防止伤害"})
			if g.areaCardCount(a.Aim) > 0 {
				g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Aim, Declared: "zhiman"})
				g.PendingAreaSeed = rand.Uint64()
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !g.sameTeam(s.Seat, s.Aim)}.base(s), true
		},
	})

	registerPrompt("buyi", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || g.Players[a.Aim].HP > 0 || len(g.Players[a.Aim].Hand) == 0 {
				return
			}
			g.announceSkill(a.Seat, "buyi")
			if a.Seat == a.Aim {
				g.revealBuyi(a.Seat, a.Aim, a.Cards[0])
			} else {
				g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Aim, Declared: "buyi"})
				g.PendingAreaSeed = rand.Uint64()
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if s.Seat == s.Aim {
				for _, c := range g.Players[s.Seat].Hand {
					if !isBasic(c.Kind) {
						return promptAnswer{Cards: []card{c}}.base(s), true
					}
				}
			} else if g.sameTeam(s.Seat, s.Aim) {
				return promptAnswer{}.base(s), true
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})

	registerPrompt("zhenjun", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		target := a.Targets[0]
		p := &g.Players[target]
		count := min(max(1, len(p.Hand)-p.HP), len(skillCardIDs(p.handAndGear(), func(c card) bool { return !g.discardProtected(a.Seat, target, c) })))
		if count <= 0 {
			return
		}
		skill := "zhenjun"
		if a.Tag == "zhenjun_jie" {
			skill = a.Tag
		}
		g.announceSkill(a.Seat, skill)
		g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: target, Declared: skill, Damage: count})
		g.PendingAreaSeed = rand.Uint64()
	}})
	registerPrompt("zhenjun-cost", promptHandler{
		Validate: func(_ *room, s promptSpec, a promptAnswer) error {
			count := 0
			if a.Option == "自己弃牌" {
				count = s.Amount
			}
			if len(a.Cards) != count {
				return promptError("选择自己弃牌时须选中 %d 张牌，令目标摸牌时不选牌", s.Amount)
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			if a.Option == "自己弃牌" {
				g.takeSkillCards(a.Seat, a.Cards)
			} else if a.Tag == "zhenjun_jie" {
				p := &g.Players[a.Aim]
				if !packTurnMark(g, a.Aim, "zhenjun-jie-draw-turn") {
					p.mark("zhenjun-jie-draw", 0)
					packMarkTurn(g, a.Aim, "zhenjun-jie-draw-turn")
				}
				p.mark("zhenjun-jie-draw", p.Counters["zhenjun-jie-draw"]+a.Amount)
			} else if g.alive(a.Aim) {
				g.draw(a.Aim, a.Amount)
			}
		},
	})
}
