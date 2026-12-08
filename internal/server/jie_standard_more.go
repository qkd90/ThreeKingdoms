package server

import (
	"fmt"
	"slices"
)

func init() {
	registerPackSkills(map[string]skillInfo{
		"kurou_jie":   {ID: "kurou_jie", Name: "苦肉", Text: "出牌阶段限一次。你可以弃置一张手牌或装备，失去一点体力。"},
		"guose_jie":   {ID: "guose_jie", Name: "国色", Text: "出牌阶段限一次。你可以用一张方块牌放置乐不思蜀，或弃置一张方块牌移除场上一张乐不思蜀。完成后摸一张牌。"},
		"ganglie_jie": {ID: "ganglie_jie", Name: "刚烈", Text: "每受到有来源的一点伤害后，可以判定。红色时对来源造成一点伤害，黑色时弃置来源的一张牌。"},
		"luoyi_jie":   {ID: "luoyi_jie", Name: "裸衣", Text: "摸牌前可亮出牌堆顶三张牌。你可放弃正常摸牌，拿走亮牌中的基本牌、武器和决斗。此后至下回合开始，你的杀和决斗造成的伤害加一。"},
		"yiji_jie":    {ID: "yiji_jie", Name: "遗计", Text: "每受到一点伤害后，可以摸两张牌，再把至多两张手牌分给至多两名其他角色。"},
	})
	for _, role := range []packRole{
		{role: general("jie_guanyu", "界关羽", packJie, "shu", "male", 4, "yijue", "wusheng")},
		{role: general("jie_ganning", "界甘宁", packJie, "wu", "male", 4, "qixi", "fenwei")},
		{role: general("jie_huanggai", "界黄盖", packJie, "wu", "male", 4, "kurou_jie", "zhaxiang")},
		{role: general("jie_zhouyu", "界周瑜", packJie, "wu", "male", 3, "yingzi", "fanjian")},
		{role: general("jie_daqiao", "界大乔", packJie, "wu", "female", 3, "liuli", "guose_jie")},
		{role: general("jie_xiahoudun", "界夏侯惇", packJie, "wei", "male", 4, "ganglie_jie", "qingjian")},
		{role: general("jie_xuchu", "界许褚", packJie, "wei", "male", 4, "luoyi_jie")},
		{role: general("jie_guojia", "界郭嘉", packJie, "wei", "male", 3, "tiandu", "yiji_jie")},
		{role: general("jie_huatuo", "界华佗", packJie, "qun", "male", 3, "jijiu", "chuli")},
		{role: general("jie_lvbu", "界吕布", packJie, "qun", "male", 5, "wushuang", "liyu")},
	} {
		role.registerWithPortrait(draftHeroKey(role.role.ID))
	}

	registerPackSkill("kurou_jie", packSkill{
		Once: true, Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "kurou_jie") || len(g.Players[seat].handAndGear()) == 0 {
				return nil
			}
			a := actionFor("kurou_jie", "", 1, "")
			a.Equipment = true
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, _ []int) error {
			g.loseHP(seat, 1)
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, selected []card, _ *move) (float64, bool) {
			return 5.5 - .4*float64(aiCardValue(selected[0])), g.Players[t.seat].HP >= 3
		},
	})

	registerPackSkill("guose_jie", packSkill{
		Once: true, Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "guose_jie") {
				return nil
			}
			costs := skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return g.effectiveSuit(seat, c) == diamond })
			if len(costs) == 0 {
				return nil
			}
			var actions []skillAction
			for _, choice := range []string{"放置", "移除"} {
				targets := g.livingTargets(func(other int) bool {
					if choice == "移除" {
						return g.Players[other].hasDelayed("indulgence")
					}
					resolved, err := g.cardTarget(seat, card{Kind: "indulgence", Suit: diamond}, other)
					return err == nil && resolved == other
				})
				if len(targets) > 0 {
					a := actionFor("guose_jie", choice, 1, "eligible")
					a.Name = "国色·" + choice + "乐不思蜀"
					a.AllowedCards, a.EligibleTargets, a.Equipment = costs, targets, true
					actions = append(actions, a)
				}
			}
			return actions
		},
		Use: func(g *room, seat int, action move, _ skillAction, payment []card, targets []int) error {
			target, cost := targets[0], payment[0]
			if !g.removeCard(seat, cost) {
				return promptError("用于国色的牌已不在牌区")
			}
			g.onCardLost(seat, cost)
			if action.Choice == "移除" {
				c, ok := g.Players[target].removeDelayed("indulgence")
				if !ok {
					return promptError("目标判定区没有乐不思蜀")
				}
				g.discardCards(seat, seat, cost)
				g.discardCards(seat, target, c)
				g.noteDiscarded(seat, cost)
				g.noteDiscarded(target, c)
			} else {
				g.noteUsedCard(seat, card{Kind: "indulgence", Suit: diamond, Rank: cost.rank()})
				g.recordCombat(combatEvent{Source: seat, Target: target, Card: "indulgence", Suit: diamond, Rank: cost.rank(), Skill: "guose_jie"}, cost)
				g.onTrickUsed(seat, "indulgence")
				g.placeDelayed(target, cost, "indulgence")
			}
			g.draw(seat, 1)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			return 5 - .35*float64(aiCardValue(selected[0])), g.sameTeam(t.seat, m.Target) == (info.Choice == "移除")
		},
	})

	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		target, source := step.Target, step.Source
		if !g.alive(target) {
			return nil
		}
		var prompts []promptSpec
		for range step.Damage {
			if g.hasSkill(target, "ganglie_jie") && source != target && g.alive(source) {
				prompts = append(prompts, promptSpec{Key: "ganglie_jie", Name: "刚烈", Seat: target, Source: target, Aim: source, Skip: true,
					Text: "可判定，红色时伤害来源扣血，黑色时弃置其一张牌"})
			}
			if g.hasSkill(target, "yiji_jie") {
				prompts = append(prompts, promptSpec{Key: "yiji_jie", Name: "遗计", Seat: target, Source: target, Skip: true,
					Text: "可摸两张牌，然后可分出至多两张手牌"})
			}
		}
		return prompts
	})
	registerPrompt("ganglie_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			g.announceSkill(a.Seat, "ganglie_jie")
			judged, ok := g.judge(a.Seat, "none")
			if !ok {
				return
			}
			g.finishJudge(a.Seat, judged)
			if g.isRed(a.Seat, judged) {
				g.damage(a.Seat, a.Aim, 1, "ganglie")
			} else {
				g.randomDiscard(a.Seat, a.Aim)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(spec.Seat, spec.Aim)}.base(spec), true
		},
	})
	registerPrompt("yiji_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			g.announceSkill(a.Seat, "yiji_jie")
			g.draw(a.Seat, 2)
			g.jieYijiGive(a.Seat, -1, 2)
		},
		AI: func(_ *room, spec promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(spec), true },
	})
	registerPrompt("yiji_jie-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			receiver := a.Targets[0]
			for _, c := range a.Cards {
				g.removeCard(a.Seat, c)
			}
			g.receiveCards(receiver, a.Cards...)
			g.receivedFrom(receiver, a.Seat, len(a.Cards))
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: receiver, Skill: "yiji_jie", Count: len(a.Cards)})
			g.record(fmt.Sprintf("%s 发动「遗计」，交给 %s %d 张牌", g.battleLogName(a.Seat), g.battleLogName(receiver), len(a.Cards)))
			g.jieYijiGive(a.Seat, receiver, a.Amount-len(a.Cards))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			for _, other := range spec.Eligible {
				if g.sameTeam(spec.Seat, other) && len(g.Players[other].Hand) < len(g.Players[spec.Seat].Hand)-1 {
					a.Targets = []int{other}
					a.Cards = jieHillCheapest(g.Players[spec.Seat].Hand, spec.MaxCards)
					return a, true
				}
			}
			a.Declined = true
			return a, true
		},
	})

	packOn("draw-start", "luoyi_jie", func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, "luoyi_jie") || len(g.Deck)+len(g.Discard) == 0 {
			return nil
		}
		return []promptSpec{{Key: "luoyi_jie", Name: "裸衣", Seat: seat, Source: seat, Skip: true, Text: "是否亮出牌堆顶的三张牌？"}}
	})
	registerPrompt("luoyi_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			var pool []card
			for range 3 {
				if c, ok := g.takeTop(); ok {
					pool = append(pool, c)
				}
			}
			if len(pool) == 0 {
				return
			}
			g.announceSkill(a.Seat, "luoyi_jie")
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Skill: "luoyi_jie", Detail: "亮出牌堆顶的牌"}, pool...)
			g.askPrompt(promptSpec{Key: "luoyi_jie-pick", Name: "裸衣", Seat: a.Seat, Source: a.Seat, Skip: true, Pool: pool, PoolOwned: true,
				Text: "可跳过摸牌并获得其中的基本牌、武器与决斗"})
		},
		AI: func(_ *room, spec promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(spec), true },
	})
	registerPrompt("luoyi_jie-pick", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				g.discardPublic(a.Pool...)
				return
			}
			p := &g.Players[a.Seat]
			p.SkipDraw, p.Luoyi = true, true
			var gained, discarded []card
			for _, c := range a.Pool {
				if isBasic(c.Kind) || cardByID(c.Kind).Type == typeWeapon || c.Kind == "duel" {
					gained = append(gained, c)
				} else {
					discarded = append(discarded, c)
				}
			}
			g.discardPublic(discarded...)
			g.receiveCards(a.Seat, gained...)
			g.recordCombat(combatEvent{Type: "give", Source: -1, Target: a.Seat, Skill: "luoyi_jie", Count: len(gained)}, gained...)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			attack := slices.ContainsFunc(g.Players[spec.Seat].Hand, func(c card) bool { return isSlashKind(c.Kind) || c.Kind == "duel" }) ||
				slices.ContainsFunc(spec.Pool, func(c card) bool { return isSlashKind(c.Kind) || c.Kind == "duel" })
			return promptAnswer{Declined: !attack}.base(spec), true
		},
	})
}

func (g *room) jieYijiGive(seat, excluded, left int) {
	maxCards := min(left, len(g.Players[seat].Hand))
	targets := g.livingTargets(func(other int) bool { return other != seat && other != excluded })
	if maxCards > 0 && len(targets) > 0 {
		g.askPrompt(promptSpec{Key: "yiji_jie-give", Name: "遗计", Seat: seat, Source: seat, Amount: left, Skip: true,
			MinCards: 1, MaxCards: maxCards, MinTargets: 1, MaxTargets: 1, Eligible: targets, Text: "可选择手牌交给一名其他角色"})
	}
}
