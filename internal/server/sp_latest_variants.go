package server

import (
	"fmt"
	"slices"
	"strconv"
)

func init() {
	registerPackSkills(map[string]skillInfo{
		"sp_chenqing": {ID: "sp_chenqing", Name: "陈情", Text: "每轮限一次。有人进入濒死时，可令另一名其他角色摸四张并弃四张。若弃置四种花色，该角色视为对濒死者使用一张桃。"},
		"sp_moshi":    {ID: "sp_moshi", Name: "默识", Text: "结束阶段，可用一张手牌复用出牌阶段使用的第一张基本牌或普通锦囊，然后可再用一张手牌复用第二张。"},
		"sp_mubing":   {ID: "sp_mubing", Name: "募兵", Text: "出牌阶段开始时可亮三张牌，弃置任意张手牌，再选取点数总和不超过弃置牌的亮牌。觉醒后亮四张，获得的牌可分给其他角色。"},
		"sp_ziqu":     {ID: "sp_ziqu", Name: "资取", Text: "对每名角色限一次。即将伤及另一名角色时，可防止该次伤害，改令其交给你一张点数最大的牌。"},
		"sp_diaoling": {ID: "sp_diaoling", Name: "调令", Text: "觉醒技。准备阶段，若募兵累计取得的杀、伤害锦囊及武器共至少六张，回复一点体力或摸两张，升级募兵。"},
	})
	packRole{role: general("sp_caiwenji", "SP蔡文姬", packSP, "wei", "female", 3, "sp_chenqing", "sp_moshi")}.registerWithPortrait("caiwenji")
	packRole{role: general("sp_zhangliao", "SP张辽", packSP, "qun", "male", 4, "sp_mubing", "sp_ziqu", "sp_diaoling"),
		noClone: []string{"sp_diaoling"}}.registerWithPortrait("zhangliao")

	packOnDying(func(g *room, _, dying int) []pendingState {
		var steps []pendingState
		for _, owner := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, "sp_chenqing") && g.Players[i].Counters["sp-chenqing-used"] == 0
		}) {
			targets := g.livingTargets(func(i int) bool { return i != owner && i != dying })
			if len(targets) > 0 {
				s := promptSpec{Key: "sp_chenqing", Tag: "dying", Name: "陈情", Text: "可令另一名其他角色摸四张再弃四张",
					Seat: owner, Source: owner, Aim: dying, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true}
				steps = append(steps, pendingState{Kind: "skill-prompt", SkillPrompt: &s})
			}
		}
		return steps
	})
	packOnRoundReset(func(g *room, seat int) { delete(g.Players[seat].Counters, "sp-chenqing-used") })
	registerPrompt("sp_chenqing", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Aim) || g.Players[a.Aim].HP > 0 || g.Players[a.Seat].Counters["sp-chenqing-used"] != 0 {
				return
			}
			g.Players[a.Seat].mark("sp-chenqing-used", 1)
			g.announceSkill(a.Seat, a.Key)
			target := a.Targets[0]
			g.draw(target, 4)
			n := min(4, len(g.Players[target].handAndGear()))
			if n > 0 {
				g.askPrompt(promptSpec{Key: "sp_chenqing-discard", Name: "陈情", Text: "弃牌中若包含四种花色，视为对濒死者用桃",
					Seat: target, Source: a.Seat, Aim: a.Aim, Equipment: true, MinCards: n, MaxCards: n})
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if g.sameTeam(s.Seat, s.Aim) {
				for _, target := range s.Eligible {
					if g.sameTeam(s.Seat, target) {
						return promptAnswer{Targets: []int{target}}.base(s), true
					}
				}
			}
			return promptAnswer{}, false
		},
	})
	registerPrompt("sp_chenqing-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			suits := map[string]bool{}
			for _, c := range a.Cards {
				suits[g.effectiveSuit(a.Seat, c)] = true
			}
			g.takeSkillCards(a.Seat, a.Cards)
			if suits[spade] && suits[heart] && suits[club] && suits[diamond] && g.alive(a.Aim) && g.Players[a.Aim].HP <= 0 {
				g.recordCombat(combatEvent{Source: a.Seat, Target: a.Aim, Card: "peach", Skill: "sp_chenqing", Response: true})
				g.noteRoundCardUse(a.Seat, "peach")
				g.heal(a.Aim, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			cards := g.Players[s.Seat].handAndGear()
			slices.SortStableFunc(cards, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			if s.MinCards == 4 && g.sameTeam(s.Seat, s.Aim) {
				var picked []card
				for _, suit := range []string{spade, heart, club, diamond} {
					if i := slices.IndexFunc(cards, func(c card) bool { return g.effectiveSuit(s.Seat, c) == suit }); i >= 0 {
						picked = append(picked, cards[i])
					}
				}
				if len(picked) == 4 {
					return promptAnswer{Cards: picked}.base(s), true
				}
			}
			return promptAnswer{Cards: cards[:min(s.MinCards, len(cards))]}.base(s), true
		},
	})

	packOnTurnReset(func(g *room, seat int) { g.Players[seat].MoshiCards = nil })
	packOnCardUsed(func(g *room, seat int, c card) {
		p := &g.Players[seat]
		if g.Turn == seat && g.TablePhase == "play" && g.hasSkill(seat, "sp_moshi") &&
			len(p.MoshiCards) < 2 && (isBasicKind(c.Kind) || isTrickKind(c.Kind)) {
			p.MoshiCards = append(p.MoshiCards, c.Kind)
		}
	})
	packOn("end", "sp_moshi", func(g *room, seat int) []promptSpec {
		if s, ok := g.spMoshiOffer(seat, 0); ok {
			return []promptSpec{s}
		}
		return nil
	})
	registerPrompt("sp_moshi-next", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if s, ok := g.spMoshiOffer(a.Seat, 1); ok {
			g.askPrompt(s)
		}
	}})
	registerPrompt("sp_moshi", promptHandler{
		Validate: func(g *room, s promptSpec, a promptAnswer) error {
			if len(a.Targets) > 0 {
				c := a.Cards[0]
				c.Kind, c.OriginalKind, c.ConvertedBy = s.CardKind, c.Kind, "sp_moshi"
				if i, err := g.cardTarget(a.Seat, c, a.Targets[0]); err != nil || i != a.Targets[0] {
					return promptError("所选手牌转化后不能指定该目标")
				}
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			c := a.Cards[0]
			c.Kind, c.OriginalKind, c.ConvertedBy, c.Material = a.CardKind, c.Kind, "sp_moshi", &a.Cards
			m := move{Action: "play", Target: a.Seat}
			if len(a.Targets) > 0 {
				m.Target = a.Targets[0]
				if c.Kind == "collateral" {
					victim := g.collateralVictim(a.Seat, m.Target, -1)
					if victim < 0 {
						return
					}
					m.Targets = []int{m.Target, victim}
				}
			}
			if a.Amount == 0 {
				g.queuePrompt(promptSpec{Key: "sp_moshi-next", Seat: a.Seat, Source: a.Seat, Automatic: true})
			}
			if err := g.playEffectiveCard(a.Seat, m, c, a.Cards); err != nil {
				g.record("「默识」未能使用所选牌：" + err.Error())
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, c := range jieHillCheapest(g.Players[s.Seat].Hand, len(g.Players[s.Seat].Hand)) {
				if g.qianxiBlocked(s.Seat, c) || aiCardValue(c) >= 6 {
					continue
				}
				a := promptAnswer{Cards: []card{c}}.base(s)
				if s.MaxTargets == 0 {
					return a, true
				}
				c.Kind, c.ConvertedBy = s.CardKind, "sp_moshi"
				for _, i := range s.Eligible {
					if target, err := g.cardTarget(s.Seat, c, i); err == nil && target == i && !g.sameTeam(s.Seat, i) {
						a.Targets = []int{i}
						return a, true
					}
				}
			}
			return promptAnswer{}, false
		},
	})

	packOn("play-start", "sp_mubing", func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, "sp_mubing") && len(g.Deck)+len(g.Discard) > 0 {
			return []promptSpec{{Key: "sp_mubing", Name: "募兵", Text: "可亮牌，并用弃置手牌的点数换取亮牌",
				Seat: seat, Source: seat, Skip: true}}
		}
		return nil
	})
	registerPrompt("sp_mubing", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.announceSkill(a.Seat, a.Key)
			p := &g.Players[a.Seat]
			n := 3 + p.Counters["sp-diaoling-awake"]
			p.mark("sp-mubing-budget", 0)
			var pool []card
			for range n {
				if c, ok := g.takeTop(); ok {
					pool = append(pool, c)
				}
			}
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Skill: a.Key}, pool...)
			g.queuePrompt(promptSpec{Key: "sp_mubing-options", Seat: a.Seat, Source: a.Seat, Pool: pool, PoolOwned: true, Automatic: true})
			if len(p.Hand) > 0 && len(pool) > 0 {
				g.askPrompt(promptSpec{Key: "sp_mubing-pay", Name: "募兵", Text: "可弃置手牌，弃牌的点数之和决定可获得的亮牌",
					Seat: a.Seat, Source: a.Seat, MinCards: 1, MaxCards: len(p.Hand), Skip: true})
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: len(g.Players[s.Seat].Hand) == 0 || len(g.Deck)+len(g.Discard) == 0}.base(s), true
		},
	})
	registerPrompt("sp_mubing-pay", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				sum := 0
				for _, c := range a.Cards {
					sum += c.rank()
				}
				g.Players[a.Seat].mark("sp-mubing-budget", sum)
				g.takeSkillCards(a.Seat, a.Cards)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			cards := slices.Clone(g.Players[s.Seat].Hand)
			slices.SortStableFunc(cards, func(a, b card) int { return 3*(aiCardValue(a)-aiCardValue(b)) + b.rank() - a.rank() })
			if len(cards) == 0 || aiCardValue(cards[0]) > 5 {
				return promptAnswer{}, false
			}
			return promptAnswer{Cards: cards[:1]}.base(s), true
		},
	})
	registerPrompt("sp_mubing-options", promptHandler{Resolve: func(g *room, a promptAnswer) {
		budget := g.Players[a.Seat].Counters["sp-mubing-budget"]
		if a.Declined || !slices.ContainsFunc(a.Pool, func(c card) bool { return c.rank() <= budget }) {
			g.discardPublic(a.Pool...)
			return
		}
		g.askPrompt(promptSpec{Key: "sp_mubing-pick", Name: "募兵", Text: fmt.Sprintf("选取点数总和最多为 %d 的亮牌", budget),
			Seat: a.Seat, Source: a.Seat, Pool: a.Pool, PoolOwned: true, Amount: budget, MinCards: 1, MaxCards: len(a.Pool), Skip: true})
	}})
	registerPrompt("sp_mubing-pick", promptHandler{
		Validate: func(_ *room, s promptSpec, a promptAnswer) error {
			sum := 0
			for _, c := range a.Cards {
				sum += c.rank()
			}
			if sum > s.Amount {
				return promptError("所选牌的点数之和不能超过 %d", s.Amount)
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			remaining := slices.DeleteFunc(slices.Clone(a.Pool), func(c card) bool { return slices.Contains(a.Cards, c) })
			g.discardPublic(remaining...)
			if a.Declined {
				return
			}
			g.receiveCards(a.Seat, a.Cards...)
			p := &g.Players[a.Seat]
			for _, c := range a.Cards {
				if isSlashKind(c.Kind) || cardByID(c.Kind).Type == typeWeapon || slices.Contains([]string{"duel", "fire_attack", "savage_assault", "archery_attack"}, c.Kind) {
					p.mark("sp-mubing-weapons", p.Counters["sp-mubing-weapons"]+1)
				}
			}
			if p.Counters["sp-diaoling-awake"] > 0 {
				g.offerSPMubingGive(a.Seat, a.Cards)
			}
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) {
			pool := slices.Clone(s.Pool)
			slices.SortStableFunc(pool, func(a, b card) int { return (aiCardValue(b)-aiCardValue(a))*5 + a.rank() - b.rank() })
			budget := s.Amount
			var cards []card
			for _, c := range pool {
				if c.rank() <= budget {
					cards = append(cards, c)
					budget -= c.rank()
				}
			}
			return promptAnswer{Cards: cards}.base(s), len(cards) > 0
		},
	})
	registerPrompt("sp_mubing-give", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			target := a.Targets[0]
			for _, c := range a.Cards {
				g.removeCard(a.Seat, c)
				g.onCardLost(a.Seat, c)
			}
			g.receiveCards(target, a.Cards...)
			g.receivedFrom(target, a.Seat, len(a.Cards))
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: target, Skill: "sp_mubing", Count: len(a.Cards)})
			g.offerSPMubingGive(a.Seat, slices.DeleteFunc(slices.Clone(a.Pool), func(c card) bool { return slices.Contains(a.Cards, c) }))
		}
	}})

	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if !g.alive(e.Source) || !g.hasSkill(e.Source, "sp_ziqu") || e.Source == e.Target || len(g.Players[e.Target].handAndGear()) == 0 ||
			g.Players[e.Source].Counters["sp-ziqu:"+strconv.Itoa(e.Target)] > 0 {
			return false, nil
		}
		return false, []promptSpec{{Key: "sp_ziqu", Name: "资取", Text: "可防止这次伤害，改令目标交出点数最高的一张牌",
			Seat: e.Source, Source: e.Source, Aim: e.Target, Skip: true}}
	})
	registerPrompt("sp_ziqu", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Aim) {
				return
			}
			cards := g.Players[a.Aim].handAndGear()
			if len(cards) == 0 {
				return
			}
			maxRank := 0
			for _, c := range cards {
				maxRank = max(maxRank, c.rank())
			}
			g.announceSkill(a.Seat, a.Key)
			g.Players[a.Seat].mark("sp-ziqu:"+strconv.Itoa(a.Aim), 1)
			g.packCancelDamage()
			g.askPrompt(promptSpec{Key: "give-card", Tag: a.Key, Name: "资取", Text: "选一张点数最高的牌交给 SP 张辽",
				Seat: a.Aim, Source: a.Seat, Aim: a.Seat, Equipment: true, MinCards: 1, MaxCards: 1,
				AllowedCards: skillCardIDs(cards, func(c card) bool { return c.rank() == maxRank })})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			p := &g.Players[s.Seat]
			take := g.sameTeam(s.Seat, s.Aim) || len(p.Hand) <= 1 && g.Players[s.Aim].HP > 2
			return promptAnswer{Declined: !take}.base(s), true
		},
	})
	packOn("prepare", "sp_diaoling", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if g.hasSkill(seat, "sp_diaoling") && p.Counters["sp-mubing-weapons"] >= 6 && p.Counters["sp-diaoling-awake"] == 0 {
			return []promptSpec{{Key: "sp_diaoling", Name: "调令", Text: "选择回复一点体力或摸两张，再升级募兵",
				Seat: seat, Source: seat, Options: []string{"回复体力", "摸两张牌"}}}
		}
		return nil
	})
	registerPrompt("sp_diaoling", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		g.announceSkill(a.Seat, a.Key)
		g.Players[a.Seat].mark("sp-diaoling-awake", 1)
		if a.Option == "回复体力" {
			g.heal(a.Seat, 1)
		} else {
			g.draw(a.Seat, 2)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		p := &g.Players[s.Seat]
		option := "摸两张牌"
		if p.HP < p.MaxHP {
			option = "回复体力"
		}
		return promptAnswer{Option: option}.base(s), true
	}})
}

func (g *room) spMoshiOffer(seat, index int) (promptSpec, bool) {
	p := &g.Players[seat]
	if !g.hasSkill(seat, "sp_moshi") || len(p.Hand) == 0 || len(p.MoshiCards) <= index {
		return promptSpec{}, false
	}
	kind := p.MoshiCards[index]
	s := promptSpec{Key: "sp_moshi", Name: "默识", Text: "可将一张手牌当【" + cardByID(kind).Name + "】使用",
		Seat: seat, Source: seat, CardKind: kind, Amount: index, MinCards: 1, MaxCards: 1, Skip: true}
	switch {
	case kind == "jink", kind == "nullification", kind == "peach" && p.HP >= p.MaxHP,
		kind == "analeptic" && g.wineBlockReason(seat) != "", p.QiaoshuoLost && isTrickKind(kind):
		return promptSpec{}, false
	case isSlashKind(kind), slices.Contains([]string{"duel", "snatch", "dismantlement", "collateral", "fire_attack", "iron_chain"}, kind):
		for _, i := range g.livingTargets(func(int) bool { return true }) {
			if slices.ContainsFunc(p.Hand, func(c card) bool {
				c.Kind, c.ConvertedBy = kind, "sp_moshi"
				target, err := g.cardTarget(seat, c, i)
				return err == nil && target == i
			}) {
				s.Eligible = append(s.Eligible, i)
			}
		}
		s.MinTargets, s.MaxTargets = 1, 1
		if len(s.Eligible) == 0 {
			return promptSpec{}, false
		}
	}
	s.AllowedCards = skillCardIDs(p.Hand, func(c card) bool { return !g.qianxiBlocked(seat, c) })
	return s, len(s.AllowedCards) > 0
}

func (g *room) offerSPMubingGive(seat int, pool []card) {
	targets := g.livingTargets(func(i int) bool { return i != seat })
	if len(pool) == 0 || len(targets) == 0 {
		return
	}
	g.askPrompt(promptSpec{Key: "sp_mubing-give", Name: "募兵", Text: "可从本次获得的牌中选择任意张交给一名其他角色",
		Seat: seat, Source: seat, Pool: pool, MinCards: 1, MaxCards: len(pool), Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true})
}
