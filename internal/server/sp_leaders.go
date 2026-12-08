package server

import (
	"math/rand/v2"
	"slices"
)

func init() {
	registerPackSkills(map[string]skillInfo{
		"sp_xudai":   {ID: "sp_xudai", Name: "虚待", Text: "限定技。响应牌后或受到伤害后，可令另一名角色获得煮酒。"},
		"sp_zhujiu":  {ID: "sp_zhujiu", Name: "煮酒", Text: "可用至少一张牌当酒。本回合每用过一次酒，所需牌数加一。材料只要有一张不是梅花，此技能本回合失效。"},
		"sp_jinglei": {ID: "sp_jinglei", Name: "惊雷", Text: "每回合限一次。有人使用酒结算后，若无角色濒死，可受一点无来源雷电伤害，再选一名有煮酒的角色，把其手牌调到体力上限，最多摸至五张。其他角色因此弃置的牌交给你。"},
		"sp_xixiang": {ID: "sp_xixiang", Name: "西向", Text: "出牌阶段的杀、决斗各限一次。可用至少 X 张牌转化成无距离和次数限制的杀或决斗，X 为本回合全场已使用的基本牌数加一。结算后，若目标体力大于你的手牌数，你摸一张。若其体力大于你的体力，你回复一点并获得其一张牌。"},
		"sp_aige":    {ID: "sp_aige", Name: "哀歌", Text: "觉醒技。一回合内第二次有人濒死后，失去西向并获得逐北。以此次进入濒死者的体力上限为目标，补足你的手牌并回复体力。"},
		"sp_zhubei":  {ID: "sp_zhubei", Name: "逐北", Text: "出牌阶段的杀、决斗各限一次。令一名其他角色用至少 X 张牌当杀或决斗对你使用，X 为本回合全场已使用基本牌数加一。你因此受伤可获得伤害牌。未受伤则回复一点体力，并可与其交换手牌。"},
	})
	packRole{role: general("sp_liubei", "SP刘备", packSP, "qun", "male", 4, "sp_xudai", "sp_zhujiu", "sp_jinglei"),
		noClone: []string{"sp_xudai"}}.registerWithPortrait("liubei")
	packRole{role: general("sp_caocao", "SP曹操", packSP, "qun", "male", 4, "sp_xixiang", "sp_aige"),
		noClone: []string{"sp_aige"}}.registerWithPortrait("caocao")

	registerPrompt("sp_xudai", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		if a.Declined || slices.Contains(p.LimitedSkills, "sp_xudai") || g.hasSkill(a.Targets[0], "sp_zhujiu") {
			return
		}
		p.LimitedSkills = append(p.LimitedSkills, "sp_xudai")
		target := &g.Players[a.Targets[0]]
		target.AcquiredSkills = append(target.AcquiredSkills, "sp_zhujiu")
		g.announceSkill(a.Seat, a.Key)
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		for _, i := range s.Eligible {
			if g.sameTeam(s.Seat, i) && !g.hasSkill(i, "sp_zhujiu") {
				return promptAnswer{Targets: []int{i}}.base(s), true
			}
		}
		return promptAnswer{}, false
	}})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if g.alive(step.Target) && step.Damage > 0 {
			if spec, ok := g.spXudaiOffer(step.Target); ok {
				return []promptSpec{spec}
			}
		}
		return nil
	})
	registerPackSkill("sp_zhujiu", packSkill{
		Keep: true, Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "sp_zhujiu") || packTurnMark(g, seat, "sp-zhujiu-disabled") ||
				g.Pending && (g.PendingKind != "dying" || g.PendingAim != seat) {
				return nil
			}
			if !g.Pending {
				if reason := g.wineBlockReason(seat); reason != "" && reason != "本回合已使用过酒" {
					return nil
				}
			}
			count := g.Players[seat].Counters["sp-wine-count"]
			if !packTurnMark(g, seat, "sp-wine-turn") {
				count = 0
			}
			cards := skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return !g.qianxiBlocked(seat, c) })
			if len(cards) <= count {
				return nil
			}
			a := actionFor("sp_zhujiu", "", 0, "")
			a.Min, a.Max, a.Equipment, a.AllowedCards = count+1, len(cards), true, cards
			return []skillAction{a}
		},
		Use: func(g *room, seat int, m move, _ skillAction, cards []card, _ []int) error {
			wine := card{Kind: "analeptic", ConvertedBy: "sp_zhujiu", Material: &cards}
			if slices.ContainsFunc(cards, func(c card) bool { return g.effectiveSuit(seat, c) != club }) {
				packMarkTurn(g, seat, "sp-zhujiu-disabled")
			}
			if g.Pending {
				g.takeSkillCards(seat, cards, true)
				return g.resolveDeclaredResponse(seat, m, wine, cards...)
			}
			return g.playEffectiveCard(seat, m, wine, cards)
		},
		Score: func(g *room, t aiTactics, _ skillAction, cards []card, _ *move) (float64, bool) {
			p := &g.Players[t.seat]
			return 4.2, !p.Drunk && slices.ContainsFunc(p.Hand, func(c card) bool {
				return isSlashKind(c.Kind) && !slices.Contains(cards, c) && g.canPlay(t.seat, c)
			})
		},
	})
	packOnCanSave(func(g *room, seat, dying int) bool {
		if seat != dying || !g.hasSkill(seat, "sp_zhujiu") || packTurnMark(g, seat, "sp-zhujiu-disabled") {
			return false
		}
		count := 0
		if packTurnMark(g, seat, "sp-wine-turn") {
			count = g.Players[seat].Counters["sp-wine-count"]
		}
		return len(skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return !g.qianxiBlocked(seat, c) })) > count
	})
	registerPrompt("sp_jinglei", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || packTurnMark(g, a.Seat, "sp-jinglei-used") {
			return
		}
		packMarkTurn(g, a.Seat, "sp-jinglei-used")
		g.announceSkill(a.Seat, a.Key)
		g.queuePrompt(promptSpec{Key: "sp_jinglei-target", Seat: a.Seat, Source: a.Seat, Automatic: true})
		g.LastDamageCard, g.LastSlashCard = nil, nil
		g.damage(-1, a.Seat, 1, "thunder")
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		p := &g.Players[s.Seat]
		invoke := p.HP > 2 && (len(p.Hand) <= p.MaxHP-2 || !slices.Contains(p.LimitedSkills, "sp_xudai"))
		return promptAnswer{Declined: !invoke}.base(s), true
	}})
	registerPrompt("sp_jinglei-target", promptHandler{Resolve: func(g *room, a promptAnswer) {
		targets := g.livingTargets(func(i int) bool { return g.hasSkill(i, "sp_zhujiu") })
		if !a.Declined && len(targets) > 0 {
			g.askPrompt(promptSpec{Key: "sp_jinglei-adjust", Name: "惊雷", Text: "请选择一名拥有煮酒的角色调整手牌",
				Seat: a.Seat, Source: a.Seat, Eligible: targets, MinTargets: 1, MaxTargets: 1})
		}
	}})
	registerPrompt("sp_jinglei-adjust", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		i := a.Targets[0]
		p := &g.Players[i]
		if excess := len(p.Hand) - p.MaxHP; excess > 0 {
			g.askPrompt(promptSpec{Key: "sp_jinglei-discard", Name: "惊雷", Text: "请选择多于体力上限的手牌弃置",
				Seat: i, Source: a.Seat, MinCards: excess, MaxCards: excess})
		} else if n := min(p.MaxHP, 5) - len(p.Hand); n > 0 {
			g.draw(i, n)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		target, best := s.Eligible[0], -100
		for _, i := range s.Eligible {
			p := &g.Players[i]
			move := min(p.MaxHP, 5) - len(p.Hand)
			if !g.sameTeam(s.Seat, i) {
				move = -move
			}
			if move > best {
				target, best = i, move
			}
		}
		return promptAnswer{Targets: []int{target}}.base(s), true
	}})
	registerPrompt("sp_jinglei-discard", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		g.takeSkillCards(a.Seat, a.Cards)
		if a.Seat != a.Source && g.alive(a.Source) {
			for _, c := range a.Cards {
				if g.removeDiscard(c) {
					g.receiveCards(a.Source, c)
				}
			}
		}
	}})

	packOnCardUsed(func(g *room, seat int, c card) {
		if !isSlashKind(c.Kind) && c.Kind != "jink" {
			g.noteRoundCardUse(seat, c.Kind)
		}
	})
	packOnCardNoRange(func(_ *room, _ int, c card) bool {
		return c.ConvertedBy == "sp_xixiang" || c.ConvertedBy == "sp_zhubei"
	})
	for _, id := range []string{"sp_xixiang", "sp_zhubei"} {
		registerPackSkill(id, packSkill{
			Keep: true,
			Actions: func(g *room, seat int) []skillAction {
				if !g.hasSkill(seat, id) {
					return nil
				}
				need := g.spBasicUses() + 1
				var actions []skillAction
				for _, kind := range []string{"slash", "duel"} {
					if packTurnMark(g, seat, id+":"+kind) || kind == "duel" && g.Players[seat].QiaoshuoLost {
						continue
					}
					var targets []int
					if id == "sp_xixiang" {
						targets = g.livingTargets(func(i int) bool {
							target, err := g.cardTarget(seat, card{Kind: kind, ConvertedBy: id}, i)
							return err == nil && target == i
						})
					} else {
						targets = g.livingTargets(func(i int) bool {
							if i == seat || len(skillCardIDs(g.Players[i].handAndGear(), func(c card) bool { return !g.qianxiBlocked(i, c) })) < need {
								return false
							}
							target, err := g.cardTarget(i, card{Kind: kind, ConvertedBy: id}, seat)
							return err == nil && target == seat
						})
					}
					a := actionFor(id, kind, 0, "eligible")
					a.Name += "·" + cardByID(kind).Name
					a.EligibleTargets = targets
					if id == "sp_xixiang" {
						cards := skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return !g.qianxiBlocked(seat, c) })
						if len(cards) < need {
							continue
						}
						a.Min, a.Max, a.Equipment, a.AllowedCards = need, len(cards), true, cards
					}
					if len(targets) > 0 {
						actions = append(actions, a)
					}
				}
				return actions
			},
			Use: func(g *room, seat int, m move, _ skillAction, cards []card, targets []int) error {
				packMarkTurn(g, seat, id+":"+m.Choice)
				target := targets[0]
				if id == "sp_zhubei" {
					n := g.spBasicUses() + 1
					cards := skillCardIDs(g.Players[target].handAndGear(), func(c card) bool { return !g.qianxiBlocked(target, c) })
					if len(cards) >= n {
						g.askPrompt(promptSpec{Key: "sp_zhubei-pay", Name: "逐北", Text: "选择将支付的牌，转化后对 SP 曹操出牌",
							Seat: target, Source: seat, Aim: seat, CardKind: m.Choice, Equipment: true,
							AllowedCards: cards, MinCards: n, MaxCards: len(cards)})
					}
					return nil
				}
				m.Target = target
				return g.playEffectiveCard(seat, m, card{Kind: m.Choice, ConvertedBy: id, Material: &cards}, cards)
			},
			Score: func(g *room, t aiTactics, a skillAction, cards []card, m *move) (float64, bool) {
				p := &g.Players[t.seat]
				if id == "sp_zhubei" {
					return 3.6, p.HP >= 2 && g.sameTeam(t.seat, m.Target) && (p.HP < p.MaxHP || len(p.Hand) < len(g.Players[m.Target].Hand))
				}
				cost := 0
				for _, c := range cards {
					cost += aiCardValue(c)
				}
				return 5.5 - .45*float64(cost), !g.sameTeam(t.seat, m.Target) && (a.Choice != "slash" || p.SlashUsed > 0 || g.aiAttackTarget(t.seat) < 0)
			},
		})
	}
	packOnDying(func(g *room, _, dying int) []pendingState {
		if g.Turn < 0 || g.Turn >= g.seatCount() {
			return nil
		}
		p := &g.Players[g.Turn]
		if !packTurnMark(g, g.Turn, "sp-aige-window-turn") {
			p.mark("sp-aige-window-count", 0)
			packMarkTurn(g, g.Turn, "sp-aige-window-turn")
		}
		p.mark("sp-aige-window-count", p.Counters["sp-aige-window-count"]+1)
		if p.Counters["sp-aige-window-count"] != 2 {
			return nil
		}
		var steps []pendingState
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "sp_aige") && g.Players[i].Counters["sp-aige-awake"] == 0 }) {
			s := promptSpec{Key: "sp_aige", Seat: owner, Source: owner, Aim: dying, Amount: g.Players[dying].MaxHP, Automatic: true}
			steps = append(steps, pendingState{Kind: "skill-prompt", SkillPrompt: &s})
		}
		return steps
	})
	registerPrompt("sp_aige", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		if !a.Declined && p.Counters["sp-aige-awake"] == 0 {
			p.mark("sp-aige-awake", 1)
			p.AcquiredSkills = append(p.AcquiredSkills, "sp_zhubei")
			g.announceSkill(a.Seat, a.Key)
			g.draw(a.Seat, max(0, a.Amount-len(p.Hand)))
			g.heal(a.Seat, max(0, min(a.Amount, p.MaxHP)-p.HP))
		}
	}})
	registerPrompt("sp_xixiang-end", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		p, other := &g.Players[a.Seat], &g.Players[a.Aim]
		if other.HP > len(p.Hand) {
			g.draw(a.Seat, 1)
		}
		if other.HP > p.HP {
			g.heal(a.Seat, 1)
			if g.areaCardCount(a.Aim) > 0 {
				g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Aim, Declared: "sp_xixiang", AreaSeed: rand.Uint64()})
			}
		}
	}})
	registerPrompt("sp_zhubei-pay", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		delete(g.Players[a.Aim].Counters, "sp-zhubei-hurt")
		c := card{Kind: a.CardKind, ConvertedBy: "sp_zhubei", Material: &a.Cards}
		if err := g.playEffectiveCard(a.Seat, move{Action: "play", Target: a.Aim}, c, a.Cards); err != nil {
			g.record("「逐北」未能结算：" + err.Error())
		}
	}})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.DamageCard != nil && step.DamageCard.ConvertedBy == "sp_zhubei" && g.alive(step.Target) && g.hasSkill(step.Target, "sp_zhubei") {
			packMarkTurn(g, step.Target, "sp-zhubei-hurt")
		}
		return nil
	})
	registerPrompt("sp_zhubei-end", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		if packTurnMark(g, a.Seat, "sp-zhubei-hurt") {
			pool := slices.DeleteFunc(slices.Clone(a.Pool), func(c card) bool { return !slices.ContainsFunc(g.Discard, func(d card) bool { return d.ID == c.ID }) })
			if len(pool) > 0 {
				g.askPrompt(promptSpec{Key: "sp_zhubei-take", Name: "逐北", Text: "可获得造成伤害的材料牌", Seat: a.Seat, Source: a.Seat, Aim: a.Aim, Pool: pool, Skip: true})
			}
		} else {
			g.heal(a.Seat, 1)
			if g.alive(a.Aim) {
				g.askPrompt(promptSpec{Key: "sp_zhubei-swap", Name: "逐北", Text: "可与对方交换手牌", Seat: a.Seat, Source: a.Seat, Aim: a.Aim, Skip: true})
			}
		}
	}})
	registerPrompt("sp_zhubei-take", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			for _, c := range a.Pool {
				g.collectPlayed(a.Seat, &c)
			}
		}
	}, AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true }})
	registerPrompt("sp_zhubei-swap", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.alive(a.Aim) {
			p, target := &g.Players[a.Seat], &g.Players[a.Aim]
			left, right := p.Hand, target.Hand
			p.Hand, target.Hand = nil, nil
			g.receiveCards(a.Seat, right...)
			g.receiveCards(a.Aim, left...)
			g.afterHandLost(a.Seat)
			g.afterHandLost(a.Aim)
			g.recordCombat(combatEvent{Type: "move", Source: a.Seat, Target: a.Aim, Skill: "sp_zhubei", Detail: "交换手牌"})
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		swap := len(g.Players[s.Aim].Hand) > len(g.Players[s.Seat].Hand) && !g.sameTeam(s.Seat, s.Aim)
		return promptAnswer{Declined: !swap}.base(s), true
	}})
}

func (g *room) spXudaiOffer(seat int) (promptSpec, bool) {
	p := &g.Players[seat]
	if !g.hasSkill(seat, "sp_xudai") || slices.Contains(p.LimitedSkills, "sp_xudai") {
		return promptSpec{}, false
	}
	targets := g.livingTargets(func(i int) bool { return i != seat && !g.hasSkill(i, "sp_zhujiu") })
	return promptSpec{Key: "sp_xudai", Name: "虚待", Text: "可令一名其他角色获得煮酒",
		Seat: seat, Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true}, len(targets) > 0
}

func (g *room) offerSPJinglei() {
	if g.hasOtherSeat(-1, func(i int) bool { return g.Players[i].HP <= 0 }) {
		return
	}
	for _, i := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "sp_jinglei") && !packTurnMark(g, i, "sp-jinglei-used") }) {
		g.queuePrompt(promptSpec{Key: "sp_jinglei", Name: "惊雷", Text: "可承受一点雷电伤害并调整有煮酒角色的手牌数",
			Seat: i, Source: i, Skip: true})
	}
}

func (g *room) noteRoundCardUse(seat int, kind string) {
	if isBasicKind(kind) || isTrickKind(kind) {
		if g.UsedRoundKinds == nil {
			g.UsedRoundKinds = make(map[string]bool)
		}
		g.UsedRoundKinds[cardNameKey(kind)] = true
	}
	if !isBasicKind(kind) {
		return
	}
	p := &g.Players[seat]
	if !packTurnMark(g, seat, "sp-basic-turn") {
		p.mark("sp-basic-count", 0)
		p.mark("sp-wine-count", 0)
		packMarkTurn(g, seat, "sp-basic-turn")
	}
	p.mark("sp-basic-count", p.Counters["sp-basic-count"]+1)
	if kind == "analeptic" {
		p.mark("sp-wine-count", p.Counters["sp-wine-count"]+1)
		packMarkTurn(g, seat, "sp-wine-turn")
	}
}

func (g *room) spBasicUses() int {
	total := 0
	for i := range g.seatCount() {
		if packTurnMark(g, i, "sp-basic-turn") {
			total += g.Players[i].Counters["sp-basic-count"]
		}
	}
	return total
}
