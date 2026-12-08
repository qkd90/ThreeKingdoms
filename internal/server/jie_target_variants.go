package server

import "slices"

func init() {
	registerPackSkills(map[string]skillInfo{
		"zhuikong_jie": {ID: "zhuikong_jie", Name: "惴恐", Text: "其他角色开始回合时，若你已受伤，可与其拼点。赢则其本回合只能对自己用牌。没赢则获得对方拼点牌，然后其视为对你使用杀。"},
		"qiuyuan_jie":  {ID: "qiuyuan_jie", Name: "求援", Text: "成为杀或伤害锦囊的目标时，可求助另一名角色。其给你一张同类别异名牌，或成为此牌的额外目标。"},
		"shouxi_jie":   {ID: "shouxi_jie", Name: "守玺", Text: "每回合限一次。成为伤害牌的目标后，可弃置包含至少一张伤害牌的任意张手牌，对出牌者造成一点伤害。此牌若未伤及你，你摸牌至手牌上限。"},
		"huimin_jie":   {ID: "huimin_jie", Name: "惠民", Text: "出牌阶段限一次。你与你选择的手牌数不超过体力的其他角色各摸一张。到下回合开始前，你的手牌上限按此次摸牌人数增加。"},
	})
	packRole{role: general("jie_fuhuanghou", "界伏皇后", packJie, "qun", "female", 3, "zhuikong_jie", "qiuyuan_jie")}.registerWithPortrait("fuhuanghou")
	packRole{role: general("jie_caojie", "界曹节", packJie, "qun", "female", 3, "shouxi_jie", "huimin_jie")}.registerWithPortrait("caojie")

	packOn("turn-start", "zhuikong_jie", func(g *room, turn int) []promptSpec {
		if len(g.Players[turn].Hand) == 0 {
			return nil
		}
		var specs []promptSpec
		for _, seat := range g.livingTargets(func(i int) bool {
			p := &g.Players[i]
			return i != turn && p.HP < p.MaxHP && len(p.Hand) > 0 && g.hasSkill(i, "zhuikong_jie")
		}) {
			specs = append(specs, promptSpec{Key: "zhuikong_jie", Name: "惴恐", Text: "可与当前回合角色拼点",
				Seat: seat, Source: seat, Aim: turn, Skip: true})
		}
		return specs
	})
	registerPrompt("zhuikong_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.startPindian(a.Key, a.Seat, a.Aim) {
			g.announceSkill(a.Seat, a.Key)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		return promptAnswer{Declined: g.sameTeam(s.Seat, s.Aim) || len(g.Players[s.Seat].Hand) == 0}.base(s), true
	}})
	registerPindian("zhuikong_jie", func(g *room, source, target int, _, other card, win bool) {
		if win {
			g.Players[target].SelfOnlyTurn = g.TurnNumber + 1
			return
		}
		g.collectPlayed(source, &other)
		if g.alive(source) && !g.slashProhibited(target, source) {
			c := card{Kind: "slash", ConvertedBy: "zhuikong_jie"}
			g.recordCombat(combatEvent{Source: target, Target: source, Card: c.Kind, Skill: c.ConvertedBy})
			g.startAttack(target, source, &c)
		}
	})

	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		return g.jieDamageTargetOffers(source, target, used)
	})
	registerPrompt("qiuyuan_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		helper := a.Targets[0]
		c := a.Pool[0]
		cards := skillCardIDs(g.Players[helper].handAndGear(), func(card card) bool {
			return cardType(card.Kind) == cardType(c.Kind) && cardNameKey(card.Kind) != cardNameKey(c.Kind)
		})
		options := []string{"交牌"}
		allowedExtra := g.canJieQiuyuanExtra(a.Source, a.Seat, helper, c)
		if allowedExtra && len(cards) > 0 {
			options = append(options, "成为额外目标")
		} else if allowedExtra {
			options = []string{"成为额外目标"}
		} else if len(cards) == 0 {
			return
		}
		g.announceSkill(a.Seat, a.Key)
		g.askPrompt(promptSpec{Key: "qiuyuan_jie-help", Name: "求援", Text: "交一张同类别异名牌，或成为这张牌的额外目标",
			Seat: helper, Source: a.Source, Aim: a.Seat, Pool: nil, CardID: c.UseID, CardKind: c.Kind,
			Amount: c.UseFlags, AllowedCards: cards, Equipment: true, MaxCards: 1, Options: options,
			OptionCards: map[string]int{"交牌": 1, "成为额外目标": 0}})
	}})
	registerPrompt("qiuyuan_jie-help", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		if a.Option == "交牌" {
			c := a.Cards[0]
			if g.removeCard(a.Seat, c) {
				g.receiveCards(a.Aim, c)
				g.onCardLost(a.Seat, c)
				g.receivedFrom(a.Aim, a.Seat, 1)
				g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Skill: "qiuyuan_jie", Count: 1})
			}
			return
		}
		index := g.damageTargetContinuation(a.Source, a.Aim, a.CardID, a.CardKind)
		if index < 0 || !g.alive(a.Seat) {
			return
		}
		base := g.PendingQueue[index]
		if base.Card != nil {
			base.Card.AffectedSeats |= 1 << a.Seat
		}
		if base.DamageCard != nil {
			base.DamageCard.AffectedSeats |= 1 << a.Seat
		}
		g.recordCombat(combatEvent{Type: "effect", Source: a.Source, Target: a.Seat, Skill: "qiuyuan_jie", Detail: "成为额外目标"})
		base.Target, base.Aim = a.Seat, a.Seat
		base.Prompted = true
		if base.Kind == "trick-check" && index+1 < len(g.PendingQueue) && g.PendingQueue[index+1].Followup {
			effect := g.PendingQueue[index+1]
			effect.Target, effect.Aim = a.Seat, a.Seat
			g.PendingQueue = slices.Insert(g.PendingQueue, index+2, base, effect)
		} else {
			g.PendingQueue = slices.Insert(g.PendingQueue, index+1, base)
		}
	}})
	registerPrompt("shouxi_jie", promptHandler{
		Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
			if !slices.ContainsFunc(a.Cards, func(c card) bool { return isDamageCard(c.Kind) }) {
				return promptError("所选手牌须包含至少一张伤害牌")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Aim) || !packMarkTurn(g, a.Seat, "shouxi-jie-used") {
				return
			}
			index := g.damageTargetContinuation(a.Aim, a.Seat, a.CardID, a.CardKind)
			if index >= 0 {
				index++
				if index < len(g.PendingQueue) && g.PendingQueue[index].Followup && g.PendingQueue[index].Target == a.Seat {
					index++
				}
				s := promptSpec{Key: "shouxi_jie-end", Seat: a.Seat, Source: a.Seat, Aim: a.Aim, CardID: a.CardID, Automatic: true}
				g.PendingQueue = slices.Insert(g.PendingQueue, index, pendingState{Kind: "skill-prompt", SkillPrompt: &s})
			}
			g.Players[a.Seat].mark("shouxi-jie-card", a.CardID)
			g.announceSkill(a.Seat, a.Key)
			g.takeSkillCards(a.Seat, a.Cards)
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.damage(a.Seat, a.Aim, 1, "skill")
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if g.sameTeam(s.Seat, s.Aim) {
				return promptAnswer{}, false
			}
			for _, c := range jieHillCheapest(g.Players[s.Seat].Hand, len(g.Players[s.Seat].Hand)) {
				if isDamageCard(c.Kind) {
					return promptAnswer{Cards: []card{c}}.base(s), true
				}
			}
			return promptAnswer{}, false
		},
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.DamageCard != nil && step.DamageCard.UseID > 0 && g.Players[step.Target].Counters["shouxi-jie-card"] == step.DamageCard.UseID {
			g.Players[step.Target].mark("shouxi-jie-hit", step.DamageCard.UseID)
		}
		return nil
	})
	registerPrompt("shouxi_jie-end", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.Players[a.Seat].Counters["shouxi-jie-hit"] != a.CardID {
			n := g.handLimitFor(a.Seat) - len(g.Players[a.Seat].Hand)
			if n > 0 {
				g.draw(a.Seat, n)
			}
		}
	}})

	registerPackSkill("huimin_jie", packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "huimin_jie") {
				return nil
			}
			self := actionFor("huimin_jie", "仅自己", 0, "")
			targets := g.livingTargets(func(i int) bool { return i != seat && len(g.Players[i].Hand) <= g.Players[i].HP })
			if len(targets) == 0 {
				return []skillAction{self}
			}
			others := actionFor("huimin_jie", "选择其他角色", 0, "eligible")
			others.EligibleTargets, others.Targets, others.MinTargets = targets, len(targets), 1
			return []skillAction{self, others}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			g.draw(seat, 1)
			for _, t := range targets {
				g.draw(t, 1)
			}
			p := &g.Players[seat]
			p.mark("huimin-jie-limit", p.Counters["huimin-jie-limit"]+len(targets)+1)
			return nil
		},
		Score: func(g *room, t aiTactics, a skillAction, _ []card, m *move) (float64, bool) {
			if a.Choice == "仅自己" {
				return 4, true
			}
			m.Targets = slices.DeleteFunc(slices.Clone(a.EligibleTargets), func(i int) bool { return !g.sameTeam(t.seat, i) })
			return 4 + float64(len(m.Targets)), len(m.Targets) > 0
		},
	})
	packOnTurnReset(func(g *room, seat int) { delete(g.Players[seat].Counters, "huimin-jie-limit") })
	packOnHandLimit(func(g *room, seat int) int { return g.Players[seat].Counters["huimin-jie-limit"] })
}

func isDamageCard(kind string) bool {
	return isSlashKind(kind) || slices.Contains([]string{"duel", "fire_attack", "savage_assault", "archery_attack"}, kind)
}

func (g *room) jieDamageTargetOffers(source, target int, used *card) []promptSpec {
	if used == nil || !isDamageCard(used.Kind) || source == target || !g.alive(source) || !g.alive(target) {
		return nil
	}
	p := &g.Players[target]
	var specs []promptSpec
	if g.hasSkill(target, "qiuyuan_jie") && p.Counters["qiuyuan-jie-card"] != used.UseID {
		p.mark("qiuyuan-jie-card", used.UseID)
		targets := g.livingTargets(func(i int) bool {
			return i != source && i != target && (len(g.Players[i].handAndGear()) > 0 || g.canJieQiuyuanExtra(source, target, i, *used))
		})
		if len(targets) > 0 {
			specs = append(specs, promptSpec{Key: "qiuyuan_jie", Name: "求援", Text: "可向另一名角色求援",
				Seat: target, Source: source, Aim: target, Eligible: targets, MinTargets: 1, MaxTargets: 1, Pool: []card{*used}, Skip: true})
		}
	}
	if g.hasSkill(target, "shouxi_jie") && !packTurnMark(g, target, "shouxi-jie-used") && slices.ContainsFunc(p.Hand, func(c card) bool { return isDamageCard(c.Kind) }) {
		specs = append(specs, promptSpec{Key: "shouxi_jie", Name: "守玺", Text: "可弃置至少一张伤害牌，对用牌者造成一点伤害",
			Seat: target, Source: target, Aim: source, CardKind: used.Kind, CardID: used.UseID, MinCards: 1, MaxCards: len(p.Hand), Skip: true})
	}
	return specs
}

func (g *room) damageTargetContinuation(source, target, useID int, kind string) int {
	return slices.IndexFunc(g.PendingQueue, func(next pendingState) bool {
		return next.Source == source && next.Target == target &&
			(isSlashKind(kind) && next.Kind == "slash-target" && next.Card != nil && next.Card.UseID == useID ||
				(next.Kind == "trick-start" || next.Kind == "trick-check") && next.DamageCard != nil && next.DamageCard.UseID == useID)
	})
}

func (g *room) canJieQiuyuanExtra(source, target, helper int, c card) bool {
	if !g.alive(helper) || helper == source || helper == target || c.AffectedSeats&(1<<helper) != 0 ||
		g.damageTargetContinuation(source, helper, c.UseID, c.Kind) >= 0 {
		return false
	}
	if isSlashKind(c.Kind) {
		return !g.slashProhibited(source, helper) && !(g.hasSkill(helper, "kongcheng") && len(g.Players[helper].Hand) == 0)
	}
	if c.Kind == "savage_assault" || c.Kind == "archery_attack" {
		return !g.hasSkill(helper, "weimu") || !g.isBlack(source, c)
	}
	resolved, err := g.cardTarget(source, c, helper)
	return err == nil && resolved == helper
}

func (g *room) markDamageTrick(kind string, targets []int) {
	c := card{Kind: kind}
	if g.LastDamageCard != nil && g.LastDamageCard.Kind == kind {
		c = *g.LastDamageCard
	}
	g.AttackSequence++
	c.UseID = g.AttackSequence
	c.AffectedSeats = 0
	for _, target := range targets {
		c.AffectedSeats |= 1 << target
	}
	g.LastDamageCard = &c
}
