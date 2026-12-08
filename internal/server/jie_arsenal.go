package server

import (
	"math/rand/v2"
	"slices"
)

const jianchuNoDodge = 1 << 12

func init() {
	registerPackSkills(map[string]skillInfo{
		"jizhi_jie":   {ID: "jizhi_jie", Name: "集智", Text: "使用未转化的锦囊时，可摸一张牌。如果摸到基本牌，可以弃掉该牌，本回合手牌上限加一。"},
		"qicai_jie":   {ID: "qicai_jie", Name: "奇才", Text: "锁定技。使用锦囊不受距离限制。其他角色不能弃置你装备区的防具。"},
		"jieyin_jie":  {ID: "jieyin_jie", Name: "结姻", Text: "出牌阶段限一次。选择一名男性角色，弃一张手牌或为其装备一张装备牌。体力较高者摸一张，体力较低者回复一点。"},
		"jianchu_jie": {ID: "jianchu_jie", Name: "鞬出", Text: "用杀指定目标后，可弃置目标的一张手牌或装备。若弃的是基本牌，目标获得这张杀；否则目标不能抵消这张杀，且你本回合可额外用一次杀。"},
		"gongqi_jie":  {ID: "gongqi_jie", Name: "弓骑", Text: "出牌阶段限一次。弃一张牌，此回合攻击范围无限，使用同花色的杀不计次数。若弃的是装备，可弃另一名角色一张牌。"},
		"jiefan_jie":  {ID: "jiefan_jie", Name: "解烦", Text: "限定技。选一名角色，攻击范围内包含其的角色依次弃置武器或令其摸一张。若在第一轮发动，回合结束后恢复使用次数。"},
		"qianxi_jie":  {ID: "qianxi_jie", Name: "潜袭", Text: "出牌阶段开始时可亮一张手牌。距离为一的其他角色本回合不能使用或打出同色手牌。你本回合使用亮出的这一张牌造成的伤害加一。"},
	})
	for _, role := range []packRole{
		{role: general("jie_huangyueying", "界黄月英", packJie, "shu", "female", 3, "jizhi_jie", "qicai_jie"), locked: []string{"qicai_jie"}},
		{role: general("jie_sunshangxiang", "界孙尚香", packJie, "wu", "female", 3, "xiaoji", "jieyin_jie")},
		{role: general("jie_pangde", "界庞德", packJie, "qun", "male", 4, "mashu", "jianchu_jie")},
		{role: general("jie_handang", "界韩当", packJie, "wu", "male", 4, "gongqi_jie", "jiefan_jie"), noClone: []string{"jiefan_jie"}},
		{role: general("jie_madai", "界马岱", packJie, "shu", "male", 4, "mashu", "qianxi_jie")},
	} {
		role.registerWithPortrait(draftHeroKey(role.role.ID))
	}

	packOnCardUsed(func(g *room, seat int, used card) {
		if !g.hasSkill(seat, "jizhi_jie") || cardType(used.Kind) != "trick" ||
			used.ID <= 0 || used.ConvertedBy != "" || used.Material != nil || used.OriginalKind != "" {
			return
		}
		g.queuePrompt(promptSpec{Key: "jizhi_jie", Name: "集智", Text: "是否摸一张牌", Seat: seat, Source: seat, Skip: true})
	})
	registerPrompt("jizhi_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		g.announceSkill(a.Seat, a.Key)
		if len(g.Deck) == 0 && !g.reshuffleDeck() {
			return
		}
		id := g.Deck[len(g.Deck)-1].ID
		g.draw(a.Seat, 1)
		if slices.ContainsFunc(g.Players[a.Seat].Hand, func(c card) bool { return c.ID == id && isBasic(c.Kind) }) {
			g.askPrompt(promptSpec{Key: "jizhi_jie-discard", Name: "集智", Text: "可弃掉刚摸的基本牌，本回合手牌上限加一",
				Seat: a.Seat, Source: a.Seat, AllowedCards: []int{id}, MinCards: 1, MaxCards: 1, Skip: true})
		}
	}, AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true }})
	registerPrompt("jizhi_jie-discard", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.takeSkillCards(a.Seat, a.Cards)
			p := &g.Players[a.Seat]
			if !packTurnMark(g, a.Seat, "jizhi-jie-turn") {
				p.mark("jizhi-jie-extra", 0)
				packMarkTurn(g, a.Seat, "jizhi-jie-turn")
			}
			p.mark("jizhi-jie-extra", p.Counters["jizhi-jie-extra"]+1)
		}
	}, AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s).withDecline(), true }})
	packOnHandLimit(func(g *room, seat int) int {
		if packTurnMark(g, seat, "jizhi-jie-turn") {
			return g.Players[seat].Counters["jizhi-jie-extra"]
		}
		return 0
	})

	registerPackSkill("jieyin_jie", packSkill{
		Once: true, Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "jieyin_jie") {
				return nil
			}
			targets := g.livingTargets(func(i int) bool {
				role := g.effectiveRole(i)
				return i != seat && role != nil && role.Gender == "male"
			})
			if len(targets) == 0 {
				return nil
			}
			p := &g.Players[seat]
			var actions []skillAction
			if len(p.Hand) > 0 {
				a := actionFor("jieyin_jie", "弃置", 1, "eligible")
				a.Name, a.EligibleTargets = "结姻·弃置手牌", targets
				actions = append(actions, a)
			}
			cards := skillCardIDs(p.handAndGear(), func(c card) bool { return isEquipKind(c.Kind) })
			if len(cards) > 0 {
				a := actionFor("jieyin_jie", "装备", 1, "eligible")
				a.Name, a.Equipment, a.AllowedCards, a.EligibleTargets = "结姻·移交装备", true, cards, targets
				actions = append(actions, a)
			}
			return actions
		},
		Use: func(g *room, seat int, action move, _ skillAction, cards []card, targets []int) error {
			target, c := targets[0], cards[0]
			if action.Choice == "装备" {
				g.removeCard(seat, c)
				g.equipCard(target, c)
				g.onCardLost(seat, c)
			} else {
				g.takeSkillCards(seat, cards)
			}
			high, low := seat, target
			if g.Players[high].HP < g.Players[low].HP {
				high, low = low, high
			}
			if g.Players[high].HP != g.Players[low].HP {
				g.draw(high, 1)
				g.heal(low, 1)
			}
			return nil
		},
		Score: func(g *room, t aiTactics, a skillAction, cards []card, m *move) (float64, bool) {
			seat, target := t.seat, m.Target
			if g.Players[seat].HP == g.Players[target].HP {
				return 0, false
			}
			if g.sameTeam(seat, target) {
				return 4.5 - .25*float64(aiCardValue(cards[0])), true
			}
			return 3.5 - .3*float64(aiCardValue(cards[0])), a.Choice == "弃置" && g.Players[seat].HP < g.Players[target].HP
		},
	})

	packOnSlashTargeted(func(g *room, source, target int, _ *card) []promptSpec {
		if !g.hasSkill(source, "jianchu_jie") || !slices.ContainsFunc(g.Players[target].handAndGear(), func(c card) bool {
			return !g.discardProtected(source, target, c)
		}) {
			return nil
		}
		return []promptSpec{{Key: "jianchu_jie", Name: "鞬出", Text: "可弃置目标一张手牌或装备", Seat: source, Source: source, Aim: target, Skip: true}}
	})
	registerPrompt("jianchu_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.alive(a.Aim) && slices.ContainsFunc(g.Players[a.Aim].handAndGear(), func(c card) bool {
			return !g.discardProtected(a.Seat, a.Aim, c)
		}) {
			g.announceSkill(a.Seat, a.Key)
			g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Aim, Declared: a.Key, AreaSeed: rand.Uint64()})
		}
	}})

	registerPackSkill("gongqi_jie", packSkill{
		Once: true, Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "gongqi_jie") || len(g.Players[seat].handAndGear()) == 0 {
				return nil
			}
			a := actionFor("gongqi_jie", "", 1, "")
			a.Equipment = true
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, cards []card, _ []int) error {
			p := &g.Players[seat]
			p.GongqiTurn = g.TurnNumber + 1
			p.mark("gongqi-jie:"+g.effectiveSuit(seat, cards[0]), g.TurnNumber+1)
			if isEquipKind(cards[0].Kind) {
				targets := g.livingTargets(func(i int) bool {
					return i != seat && slices.ContainsFunc(g.Players[i].handAndGear(), func(c card) bool { return !g.discardProtected(seat, i, c) })
				})
				if len(targets) > 0 {
					g.askPrompt(promptSpec{Key: "gongqi-discard", Name: "弓骑", Text: "可弃置一名其他角色的一张牌",
						Seat: seat, Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true})
				}
			}
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, cards []card, _ *move) (float64, bool) {
			seat := t.seat
			return 4, slices.ContainsFunc(g.Players[seat].Hand, func(c card) bool {
				return c.ID != cards[0].ID && isSlashKind(c.Kind) &&
					(g.aiAttackTarget(seat) < 0 || g.effectiveSuit(seat, c) == g.effectiveSuit(seat, cards[0]))
			})
		},
	})
	registerPackSkill("jiefan_jie", packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "jiefan_jie") || slices.Contains(g.Players[seat].LimitedSkills, "jiefan_jie") {
				return nil
			}
			return []skillAction{actionFor("jiefan_jie", "", 0, "any")}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			p := &g.Players[seat]
			p.LimitedSkills = append(p.LimitedSkills, "jiefan_jie")
			if p.Counters["jiefan-jie-first-round-ended"] == 0 {
				p.mark("jiefan-jie-first", 1)
			}
			g.offerJiefan(seat, targets[0])
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			nearby := g.livingTargets(func(i int) bool { return i != m.Target && g.distance(i, m.Target) <= g.attackRange(i) })
			return 2.8 + float64(len(nearby)), g.sameTeam(t.seat, m.Target) && len(nearby) > 0
		},
	})
	packOnRoundReset(func(g *room, seat int) {
		g.Players[seat].mark("jiefan-jie-first-round-ended", 1)
	})
	packOn("turn-end", "jiefan_jie", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if p.Counters["jiefan-jie-first"] == 1 {
			p.LimitedSkills = slices.DeleteFunc(p.LimitedSkills, func(id string) bool { return id == "jiefan_jie" })
			delete(p.Counters, "jiefan-jie-first")
		}
		return nil
	})

	packOn("play-start", "qianxi_jie", func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, "qianxi_jie") && len(g.Players[seat].Hand) > 0 {
			return []promptSpec{{Key: "qianxi_jie", Name: "潜袭", Text: "可展示一张手牌", Seat: seat, Source: seat, MinCards: 1, MaxCards: 1, Skip: true}}
		}
		return nil
	})
	registerPrompt("qianxi_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			c := a.Cards[0]
			g.announceSkill(a.Seat, a.Key)
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Skill: a.Key}, c)
			p := &g.Players[a.Seat]
			p.mark("qianxi-jie-card", c.ID)
			packMarkTurn(g, a.Seat, "qianxi-jie-source")
			for _, target := range g.livingTargets(func(i int) bool { return i != a.Seat && g.distance(a.Seat, i) == 1 }) {
				g.Players[target].mark("qianxi-jie:"+g.colorOf(a.Seat, c), g.TurnNumber+1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			cards := slices.Clone(g.Players[s.Seat].Hand)
			slices.SortStableFunc(cards, func(a, b card) int {
				damages := func(c card) bool {
					return isSlashKind(c.Kind) || slices.Contains([]string{"duel", "fire_attack", "savage_assault", "archery_attack"}, c.Kind)
				}
				if damages(a) != damages(b) {
					if damages(a) {
						return -1
					}
					return 1
				}
				return aiCardValue(a) - aiCardValue(b)
			})
			return promptAnswer{Cards: cards[:min(1, len(cards))]}.base(s), len(cards) > 0
		},
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Source < 0 || e.Step.Propagated || !packTurnMark(g, e.Source, "qianxi-jie-source") {
			return false, nil
		}
		c := e.DamageCard
		if e.SlashCard != nil && isSlashKind(e.SlashCard.Kind) {
			c = e.SlashCard
		}
		if c != nil && c.ID == g.Players[e.Source].Counters["qianxi-jie-card"] {
			e.Amount++
		}
		return false, nil
	})
}

func (g *room) discardProtected(source, target int, c card) bool {
	armor := g.Players[target].Armor
	return source != target && armor != nil && armor.ID == c.ID && g.hasSkill(target, "qicai_jie")
}
