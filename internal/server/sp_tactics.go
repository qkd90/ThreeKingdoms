package server

import (
	"fmt"
	"slices"
)

func init() {
	registerPackSkills(map[string]skillInfo{
		"sp_weikui":   {ID: "sp_weikui", Name: "伪溃", Text: "出牌阶段限一次。失去一点体力后查看一名其他角色的手牌。其有闪则视为对其用杀且本回合到其距离为一，否则从中弃置一张牌。"},
		"sp_lizhan":   {ID: "sp_lizhan", Name: "励战", Text: "结束阶段，可选任意名受伤角色各摸一张牌。"},
		"sp_guolun":   {ID: "sp_guolun", Name: "过论", Text: "出牌阶段限一次。选一张其他角色的手牌亮出，你可以用自己的一张牌与其交换。交换前点数较小的一方摸一张牌。"},
		"sp_songsang": {ID: "sp_songsang", Name: "送丧", Text: "限定技。其他角色阵亡时，可回复一点体力；若已满体力，改为增加一点体力上限。然后获得展骥。"},
		"sp_zhanji":   {ID: "sp_zhanji", Name: "展骥", Text: "出牌阶段，每次因其他效果摸牌后，再摸一张牌。"},
		"sp_zhenlue":  {ID: "sp_zhenlue", Name: "缜略", Text: "你使用的普通锦囊不能被无懈抵消。你不能成为延时锦囊的目标。"},
		"sp_jianshu":  {ID: "sp_jianshu", Name: "间书", Text: "限定技。交给一名其他角色一张黑色手牌，令其与另一个选中的角色拼点。赢者弃置两张牌，每个没赢者失去一点体力。"},
		"sp_yongdi":   {ID: "sp_yongdi", Name: "拥嫡", Text: "限定技。回合开始时可令一名其他男性角色增加一点体力上限并回复一点体力。若模式存在主公技，令其主公技生效。"},
	})
	for _, role := range []packRole{
		{role: general("sp_caoren", "SP曹仁", packSP, "wei", "male", 4, "sp_weikui", "sp_lizhan")},
		{role: general("sp_pangtong", "SP庞统", packSP, "wu", "male", 3, "sp_guolun", "sp_songsang"),
			locked: []string{"sp_zhanji"}, noClone: []string{"sp_songsang"}},
		{role: general("sp_jiaxu", "SP贾诩", packSP, "wei", "male", 3, "sp_zhenlue", "sp_jianshu", "sp_yongdi"),
			locked: []string{"sp_zhenlue"}, noClone: []string{"sp_jianshu", "sp_yongdi"}},
	} {
		role.registerWithPortrait(draftHeroKey(role.role.ID))
	}

	registerPackSkill("sp_weikui", packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "sp_weikui") {
				return nil
			}
			targets := g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].Hand) > 0 })
			if len(targets) == 0 {
				return nil
			}
			a := actionFor("sp_weikui", "", 0, "eligible")
			a.EligibleTargets = targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			g.queuePrompt(promptSpec{Key: "sp_weikui-look", Seat: seat, Source: seat, Aim: targets[0], Automatic: true})
			g.loseHP(seat, 1)
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			return 3 + float64(len(g.Players[m.Target].Hand))*.2, g.Players[t.seat].HP >= 3 && !g.sameTeam(t.seat, m.Target)
		},
	})
	registerPrompt("sp_weikui-look", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			hand := g.Players[a.Aim].Hand
			g.recordHandView(a.Seat, a.Aim, "sp_weikui", pileCards(hand))
			if slices.ContainsFunc(hand, func(c card) bool { return c.Kind == "jink" }) {
				p := &g.Players[a.Seat]
				p.mark("sp-weikui-target", a.Aim+1)
				p.mark("sp-weikui-turn", g.TurnNumber+1)
				slash := card{Kind: "slash", ConvertedBy: "sp_weikui"}
				if g.slashProhibited(a.Seat, a.Aim) {
					return
				}
				g.noteUsedCard(a.Seat, slash)
				g.recordCombat(combatEvent{Source: a.Seat, Target: a.Aim, Card: "slash", Skill: "sp_weikui"})
				g.startAttack(a.Seat, a.Aim, &slash)
			} else if len(hand) > 0 {
				g.askPrompt(promptSpec{Key: "sp_weikui-discard", Name: "伪溃", Seat: a.Seat, Source: a.Seat, Aim: a.Aim,
					Pool: slices.Clone(hand), MinCards: 1, MaxCards: 1, Text: "对方没有闪，从其手牌中选一张弃置"})
			}
		},
	})
	registerPrompt("sp_weikui-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			c := a.Cards[0]
			if g.removeCard(a.Aim, c) {
				g.discardCards(a.Seat, a.Aim, c)
				g.onCardLost(a.Aim, c)
				g.noteDiscarded(a.Aim, c)
			}
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) {
			pool := jieHillCheapest(s.Pool, len(s.Pool))
			return promptAnswer{Cards: pool[len(pool)-1:]}.base(s), true
		},
	})
	packOn("end", "sp_lizhan", func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, "sp_lizhan") {
			return nil
		}
		targets := g.livingTargets(func(other int) bool { return g.Players[other].HP < g.Players[other].MaxHP })
		if len(targets) > 0 {
			return []promptSpec{{Key: "sp_lizhan", Name: "励战", Seat: seat, Source: seat, Skip: true, MinTargets: 1,
				MaxTargets: len(targets), Eligible: targets, Text: "可选择受伤角色，各摸一张牌"}}
		}
		return nil
	})
	registerPrompt("sp_lizhan", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				g.announceSkill(a.Seat, "sp_lizhan")
				for _, target := range a.Targets {
					g.draw(target, 1)
				}
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(s)
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) {
					a.Targets = append(a.Targets, target)
				}
			}
			a.Declined = len(a.Targets) == 0
			return a, true
		},
	})

	registerPackSkill("sp_guolun", packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "sp_guolun") {
				return nil
			}
			targets := g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].Hand) > 0 })
			if len(targets) == 0 {
				return nil
			}
			a := actionFor("sp_guolun", "", 0, "eligible")
			a.EligibleTargets = targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			target := targets[0]
			slots := make([]string, len(g.Players[target].Hand))
			for i := range slots {
				slots[i] = fmt.Sprintf("第 %d 张", i+1)
			}
			g.askPrompt(promptSpec{Key: "sp_guolun-reveal", Name: "过论", Seat: seat, Source: seat, Aim: target,
				Text: "从对方手牌中选一个位置并亮出该牌", Options: slots})
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			p := &g.Players[t.seat]
			if len(p.handAndGear()) == 0 {
				return 0, false
			}
			if g.sameTeam(t.seat, m.Target) {
				need := g.aiCardNeed(m.Target) - g.aiCardNeed(t.seat)
				// 手牌位置在亮牌前未知。队友明显缺牌时，可利用已有的高点数牌帮其补牌。
				help := need > .45 && len(g.Deck)+len(g.Discard) > 0 && slices.ContainsFunc(p.Hand, func(c card) bool { return c.rank() >= 9 })
				return 4.1 + need, help
			}
			return 4, true
		},
	})
	registerPrompt("sp_guolun-reveal", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			hand := g.Players[a.Aim].Hand
			var slot int
			if _, err := fmt.Sscanf(a.Option, "第 %d 张", &slot); err != nil || slot < 1 || slot > len(hand) {
				return
			}
			c := hand[slot-1]
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Aim, Target: a.Aim, Skill: "sp_guolun", Suit: c.suit(), Rank: c.rank(), Card: c.Kind})
			if len(g.Players[a.Seat].handAndGear()) > 0 {
				g.askPrompt(promptSpec{Key: "sp_guolun-swap", Name: "过论", Seat: a.Seat, Source: a.Seat, Aim: a.Aim,
					CardID: c.ID, Equipment: true, Skip: true, MinCards: 1, MaxCards: 1, Text: "可选择一张牌与亮出的牌交换"})
			}
		},
	})
	registerPrompt("sp_guolun-swap", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			index := slices.IndexFunc(g.Players[a.Aim].Hand, func(c card) bool { return c.ID == a.CardID })
			if index < 0 {
				return
			}
			first, second := a.Cards[0], g.Players[a.Aim].Hand[index]
			g.removeCard(a.Seat, first)
			g.onCardLost(a.Seat, first)
			g.removeCard(a.Aim, second)
			g.receiveCards(a.Seat, second)
			g.receiveCards(a.Aim, first)
			g.receivedFrom(a.Seat, a.Aim, 1)
			g.receivedFrom(a.Aim, a.Seat, 1)
			g.recordCombat(combatEvent{Type: "give", Source: a.Aim, Target: a.Seat, Skill: "sp_guolun", Count: 1}, second)
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Skill: "sp_guolun", Count: 1})
			if first.rank() < second.rank() {
				g.draw(a.Seat, 1)
			} else if second.rank() < first.rank() {
				g.draw(a.Aim, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(s)
			shown := g.Players[s.Aim].Hand
			index := slices.IndexFunc(shown, func(c card) bool { return c.ID == s.CardID })
			if index < 0 {
				return a.withDecline(), true
			}
			second := shown[index]
			self, ally := &g.Players[s.Seat], g.sameTeam(s.Seat, s.Aim)
			myNeed, theirNeed := g.aiCardNeed(s.Seat), g.aiCardNeed(s.Aim)
			if !ally {
				theirNeed = -theirNeed
			}
			best := 0.0
			for _, first := range self.handAndGear() {
				value := float64(aiCardValue(second)-aiCardValue(first)) * (myNeed - theirNeed)
				if !slices.Contains(self.Hand, first) {
					value -= 2
				}
				if len(g.Deck)+len(g.Discard) > 0 {
					switch {
					case first.rank() < second.rank():
						value += 3.5 * myNeed
					case first.rank() > second.rank():
						value += 3.5 * theirNeed
					}
				}
				if value > best {
					best, a.Cards = value, []card{first}
				}
			}
			a.Declined = len(a.Cards) == 0
			return a, true
		},
	})
	packOnDeath(func(g *room, killer, target int) bool {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(other int) bool {
			return other != target && g.hasSkill(other, "sp_songsang") && !slices.Contains(g.Players[other].LimitedSkills, "sp_songsang")
		}) {
			specs = append(specs, promptSpec{Key: "sp_songsang", Name: "送丧", Seat: owner, Source: owner, Skip: true,
				Text: "可回复一点体力，已满体力则增加一点体力上限，然后获得展骥"})
		}
		if len(specs) == 0 {
			return false
		}
		g.PendingQueue = append([]pendingState{{Kind: "finish-death", Source: killer, Target: target}}, g.PendingQueue...)
		g.startPromptChain(specs)
		return true
	})
	registerPrompt("sp_songsang", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				p := &g.Players[a.Seat]
				p.LimitedSkills = append(p.LimitedSkills, "sp_songsang")
				p.AcquiredSkills = append(p.AcquiredSkills, "sp_zhanji")
				g.announceSkill(a.Seat, "sp_songsang")
				if p.HP < p.MaxHP {
					g.heal(a.Seat, 1)
				} else {
					p.MaxHP++
				}
			}
		},
	})

	packOnTargetBlocked(func(g *room, _ int, played card, target int) bool {
		return isDelayedKind(played.Kind) && g.hasSkill(target, "sp_zhenlue")
	})
	packOnNullifyBlocked(func(g *room, source int) bool { return g.alive(source) && g.hasSkill(source, "sp_zhenlue") })
	registerPackSkill("sp_jianshu", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "sp_jianshu") || slices.Contains(p.LimitedSkills, "sp_jianshu") {
				return nil
			}
			ids := skillCardIDs(p.Hand, func(c card) bool { return g.isBlack(seat, c) })
			targets := g.livingTargets(func(other int) bool { return other != seat })
			if len(ids) == 0 || len(targets) < 2 || !slices.ContainsFunc(targets, func(other int) bool { return len(g.Players[other].Hand) > 0 }) {
				return nil
			}
			a := actionFor("sp_jianshu", "", 1, "")
			a.Targets, a.EligibleTargets, a.AllowedCards = 2, targets, ids
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, cards []card, targets []int) error {
			first, second := targets[0], targets[1]
			if len(g.Players[second].Hand) == 0 {
				return promptError("第二名角色必须有手牌")
			}
			p := &g.Players[seat]
			p.LimitedSkills = append(p.LimitedSkills, "sp_jianshu")
			g.removeCard(seat, cards[0])
			g.receiveCards(first, cards...)
			g.receivedFrom(first, seat, 1)
			g.recordCombat(combatEvent{Type: "give", Source: seat, Target: first, Count: 1, Skill: "sp_jianshu"})
			g.startPindian("sp_jianshu", first, second)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, _ []card, m *move) (float64, bool) {
			var opponents []int
			for _, other := range info.EligibleTargets {
				if !g.sameTeam(t.seat, other) {
					opponents = append(opponents, other)
				}
			}
			if len(opponents) < 2 {
				return 0, false
			}
			second := slices.IndexFunc(opponents, func(other int) bool { return len(g.Players[other].Hand) > 0 })
			if second < 0 {
				return 0, false
			}
			first := opponents[0]
			if second == 0 {
				first = opponents[1]
			}
			m.Target, m.Targets = first, []int{first, opponents[second]}
			return 6, true
		},
	})
	registerPindian("sp_jianshu", func(g *room, source, target int, ca, cb card, won bool) {
		if won {
			g.loseHP(target, 1)
		} else if g.pindianRank(source, ca) == g.pindianRank(target, cb) {
			g.loseHP(source, 1)
			if g.alive(target) {
				g.queuePrompt(promptSpec{Key: "sp_jianshu-loss", Seat: target, Source: target, Automatic: true})
			}
			return
		} else {
			g.loseHP(source, 1)
			source = target
		}
		if g.alive(source) {
			count := min(2, len(g.Players[source].handAndGear()))
			if count > 0 {
				g.queuePrompt(promptSpec{Key: "sp_jianshu-discard", Name: "间书", Seat: source, Source: source,
					MinCards: count, MaxCards: count, Equipment: true, Text: "拼点赢家弃置至多两张牌"})
			}
		}
	})
	registerPrompt("sp_jianshu-loss", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				g.loseHP(a.Seat, 1)
			}
		},
	})
	registerPrompt("sp_jianshu-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) { g.takeSkillCards(a.Seat, a.Cards) },
	})
	packOn("turn-start", "sp_yongdi", func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, "sp_yongdi") || slices.Contains(g.Players[seat].LimitedSkills, "sp_yongdi") {
			return nil
		}
		targets := g.livingTargets(func(other int) bool {
			r := roleByID(g.Players[other].Role)
			return other != seat && r != nil && r.Gender == "male"
		})
		if len(targets) > 0 {
			return []promptSpec{{Key: "sp_yongdi", Name: "拥嫡", Seat: seat, Source: seat, Skip: true, Eligible: targets,
				MinTargets: 1, MaxTargets: 1, Text: "可令另一名男性角色增加一点体力上限并回复一点体力"}}
		}
		return nil
	})
	registerPrompt("sp_yongdi", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				g.Players[a.Seat].LimitedSkills = append(g.Players[a.Seat].LimitedSkills, "sp_yongdi")
				g.announceSkill(a.Seat, "sp_yongdi")
				target := a.Targets[0]
				g.Players[target].MaxHP++
				g.heal(target, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(s)
			for _, other := range s.Eligible {
				if g.sameTeam(s.Seat, other) {
					a.Targets = []int{other}
					return a, true
				}
			}
			a.Declined = true
			return a, true
		},
	})
}
