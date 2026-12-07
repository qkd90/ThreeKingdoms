package main

import (
	"fmt"
	"slices"
)

func init() {
	registerPackSkills(map[string]skillInfo{
		"sp_liangzhu":  {ID: "sp_liangzhu", Name: "良助", Text: "角色在自己的出牌阶段回复体力后，你可以自己摸一张，或让该角色摸两张。"},
		"sp_fanxiang":  {ID: "sp_fanxiang", Name: "返乡", Text: "准备阶段，如果曾因良助摸过两张牌的角色仍受伤，你觉醒：增加一点体力上限并回复一点，失去良助并获得枭姬。"},
		"sp_juesi":     {ID: "sp_juesi", Name: "决死", Text: "你可在出牌阶段弃置一张杀，令攻击范围内的一名其他角色弃置一张牌。若其未弃杀且体力值不少于你，你视为对其使用决斗。"},
		"sp_zhuiji":    {ID: "sp_zhuiji", Name: "追击", Text: "你到体力值不高于你的角色的距离为一。你用杀指定距离为一的角色时，该角色弃置一张牌或重铸整个装备区。"},
		"sp_shichou":   {ID: "sp_shichou", Name: "誓仇", Text: "你的杀额外可选一名目标，且每失去一点体力再增加一名。"},
		"sp_lihun":     {ID: "sp_lihun", Name: "离魂", Text: "出牌阶段限一次。弃置一张牌并翻面，拿走一名男性角色的全部手牌。出牌阶段结束时，向其交还等于其当前体力值的牌。"},
		"sp_kunfen":    {ID: "sp_kunfen", Name: "困奋", Text: "结束阶段失去一点体力，然后摸两张牌。逢亮觉醒后，你可以放弃发动。"},
		"sp_fengliang": {ID: "sp_fengliang", Name: "逢亮", Text: "首次进入濒死时，减少一点体力上限且回复至两点体力，获得挑衅，并可选择是否发动困奋。"},
		"sp_jiqiao":    {ID: "sp_jiqiao", Name: "机巧", Text: "出牌阶段开始时，可弃置任意张装备牌，翻开两倍数量的牌堆顶牌，拿走其中的非装备牌。"},
		"sp_linglong":  {ID: "sp_linglong", Name: "玲珑", Text: "无武器时每回合多用一张杀；无防具时视为有八卦阵；无坐骑时手牌上限加一；无宝物时拥有奇才。"},
	})
	for _, role := range []packRole{
		{role: general("sp_sunshangxiang", "SP孙尚香", packSP, "shu", "female", 3, "sp_liangzhu", "sp_fanxiang"), noClone: []string{"sp_fanxiang"}},
		{role: general("sp_pangde", "SP庞德", packSP, "wei", "male", 4, "mashu", "sp_juesi")},
		{role: general("sp_machao", "SP马超", packSP, "qun", "male", 4, "sp_zhuiji", "sp_shichou"), locked: []string{"sp_zhuiji"}},
		{role: general("sp_diaochan", "SP貂蝉", packSP, "qun", "female", 3, "sp_lihun", "biyue_jie2")},
		{role: general("sp_jiangwei", "SP姜维", packSP, "wei", "male", 4, "sp_kunfen", "sp_fengliang"),
			locked: []string{"sp_kunfen"}, noClone: []string{"sp_fengliang"}},
		{role: general("sp_huangyueying", "SP黄月英", packSP, "qun", "female", 3, "sp_jiqiao", "sp_linglong"), locked: []string{"sp_linglong"}},
	} {
		role.registerWithPortrait(draftHeroKey(role.role.ID))
	}

	packOnHeal(func(g *room, seat int) {
		if g.Turn != seat || g.TablePhase != "play" {
			return
		}
		for _, owner := range g.livingTargets(func(other int) bool { return g.hasSkill(other, "sp_liangzhu") }) {
			g.queuePrompt(promptSpec{Key: "sp_liangzhu", Name: "良助", Seat: owner, Source: owner, Aim: seat, Skip: true,
				Options: []string{"自己摸一张", "令其摸两张"}, Text: "回复体力后，可自己摸牌或协助回复体力的角色"})
		}
	})
	registerPrompt("sp_liangzhu", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.announceSkill(a.Seat, "sp_liangzhu")
			if a.Option == "令其摸两张" && g.alive(a.Aim) {
				g.Players[a.Seat].mark(fmt.Sprintf("sp-liangzhu:%d", a.Aim), 1)
				g.draw(a.Aim, 2)
			} else {
				g.draw(a.Seat, 1)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Option: "自己摸一张"}.base(spec)
			if g.sameTeam(spec.Seat, spec.Aim) {
				a.Option = "令其摸两张"
			}
			return a, true
		},
	})
	packOnAwaken(func(g *room, seat int) {
		p := &g.Players[seat]
		if !g.hasSkill(seat, "sp_fanxiang") || p.Counters["sp-fanxiang"] > 0 ||
			!slices.ContainsFunc(g.livingTargets(func(int) bool { return true }), func(other int) bool {
				return p.Counters[fmt.Sprintf("sp-liangzhu:%d", other)] > 0 && g.Players[other].HP < g.Players[other].MaxHP
			}) {
			return
		}
		p.mark("sp-fanxiang", 1)
		p.MaxHP++
		p.AcquiredSkills = append(p.AcquiredSkills, "xiaoji")
		g.announceSkill(seat, "sp_fanxiang")
		g.heal(seat, 1)
	})

	registerPackSkill("sp_juesi", packSkill{
		Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "sp_juesi") {
				return nil
			}
			cards := skillCardIDs(g.Players[seat].Hand, func(c card) bool { return isSlashKind(c.Kind) })
			targets := g.livingTargets(func(other int) bool {
				return other != seat && g.distance(seat, other) <= g.attackRange(seat) && len(g.Players[other].handAndGear()) > 0
			})
			if len(cards) == 0 || len(targets) == 0 {
				return nil
			}
			a := actionFor("sp_juesi", "", 1, "eligible")
			a.AllowedCards, a.EligibleTargets = cards, targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			g.askPrompt(promptSpec{Key: "sp_juesi", Name: "决死", Seat: targets[0], Source: seat, Aim: targets[0],
				MinCards: 1, MaxCards: 1, Equipment: true, Text: "弃置一张牌。若弃的牌不是杀且你的体力不少于其，可能进行决斗"})
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			return 5 * (1 - t.responseChance(m.Target, "slash", 1)), true
		},
	})
	registerPrompt("sp_juesi", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != 1 || !g.alive(a.Seat) {
				return
			}
			c := a.Cards[0]
			g.takeSkillCards(a.Seat, a.Cards)
			if !isSlashKind(c.Kind) && g.alive(a.Source) && g.Players[a.Seat].HP >= g.Players[a.Source].HP {
				duel := card{Kind: "duel", ConvertedBy: "sp_juesi"}
				if resolved, err := g.cardTarget(a.Source, duel, a.Seat); err == nil && resolved == a.Seat {
					g.LastDamageCard = &duel
					g.recordCombat(combatEvent{Source: a.Source, Target: a.Seat, Card: "duel", Skill: "sp_juesi"})
					g.startTrick(a.Source, a.Seat, "duel")
				}
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			p := &g.Players[spec.Seat]
			if p.HP >= g.Players[spec.Source].HP && !g.sameTeam(spec.Seat, spec.Source) {
				for _, c := range p.Hand {
					if isSlashKind(c.Kind) {
						a.Cards = []card{c}
						return a, true
					}
				}
			}
			a.Cards = jieHillCheapest(p.handAndGear(), 1)
			return a, true
		},
	})

	packOnSlashTargets(func(g *room, seat int, _ string) int {
		if g.hasSkill(seat, "sp_shichou") {
			p := &g.Players[seat]
			return 1 + max(0, p.MaxHP-p.HP)
		}
		return 0
	})
	packOnSlashTargeted(func(g *room, source, target int, _ *card) []promptSpec {
		p := &g.Players[target]
		if !g.hasSkill(source, "sp_zhuiji") || g.distance(source, target) != 1 || len(p.handAndGear()) == 0 {
			return nil
		}
		spec := promptSpec{Key: "sp_zhuiji", Name: "追击", Seat: target, Source: source, Aim: target,
			MinCards: 1, MaxCards: 1, Equipment: true, Text: "弃置一张牌，或重铸装备区里的所有牌"}
		if len(p.equipment()) > 0 {
			spec.MinCards, spec.Options = 0, []string{"弃置一张牌", "重铸装备"}
		}
		return []promptSpec{spec}
	})
	registerPrompt("sp_zhuiji", promptHandler{
		Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
			if (a.Option == "重铸装备") != (len(a.Cards) == 0) {
				return promptError("弃置时请选择一张牌，重铸时直接确认")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			g.announceSkill(a.Source, "sp_zhuiji")
			if a.Option != "重铸装备" {
				g.takeSkillCards(a.Seat, a.Cards)
				return
			}
			gear := g.Players[a.Seat].equipment()
			for _, c := range gear {
				g.removeCard(a.Seat, c)
				g.onCardLost(a.Seat, c)
			}
			g.discardPublic(gear...)
			g.recordCombat(combatEvent{Type: "discard", Source: a.Seat, Target: a.Seat, Detail: "重铸"}, gear...)
			g.draw(a.Seat, len(gear))
		},
	})

	registerPackSkill("sp_lihun", packSkill{
		Once: true, Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "sp_lihun") || len(g.Players[seat].handAndGear()) == 0 {
				return nil
			}
			targets := g.livingTargets(func(other int) bool {
				role := roleByID(g.Players[other].Role)
				return other != seat && role != nil && role.Gender == "male" && len(g.Players[other].Hand) > 0
			})
			if len(targets) == 0 {
				return nil
			}
			a := actionFor("sp_lihun", "", 1, "eligible")
			a.Equipment, a.EligibleTargets = true, targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			target := targets[0]
			g.Players[seat].mark("sp-lihun-target", target+1)
			g.flip(seat)
			cards := g.Players[target].Hand
			g.Players[target].Hand = nil
			g.afterHandLost(target)
			g.receiveCards(seat, cards...)
			g.receivedFrom(seat, target, len(cards))
			g.recordCombat(combatEvent{Type: "give", Source: target, Target: seat, Skill: "sp_lihun", Count: len(cards)})
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			p := &g.Players[m.Target]
			value := 2*float64(len(p.Hand)-max(0, p.HP)) - 2
			if g.Players[t.seat].FaceDown {
				value += 3
			}
			return value, !g.sameTeam(t.seat, m.Target)
		},
	})
	packOnPlayEnd(func(g *room, seat int) {
		p := &g.Players[seat]
		target := p.Counters["sp-lihun-target"] - 1
		delete(p.Counters, "sp-lihun-target")
		if g.alive(target) {
			count := min(max(0, g.Players[target].HP), len(p.handAndGear()))
			if count > 0 {
				g.queuePrompt(promptSpec{Key: "sp_lihun-return", Name: "离魂", Seat: seat, Source: seat, Aim: target, Equipment: true,
					MinCards: count, MaxCards: count, Text: fmt.Sprintf("选择 %d 张牌交还给离魂的目标", count)})
			}
		}
	})
	registerPrompt("sp_lihun-return", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !g.alive(a.Aim) {
				return
			}
			for _, c := range a.Cards {
				g.removeCard(a.Seat, c)
				g.onCardLost(a.Seat, c)
			}
			g.receiveCards(a.Aim, a.Cards...)
			g.receivedFrom(a.Aim, a.Seat, len(a.Cards))
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Skill: "sp_lihun", Count: len(a.Cards)})
		},
	})

	packOn("end", "sp_kunfen", func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, "sp_kunfen") {
			return nil
		}
		awakened := g.Players[seat].Counters["sp-fengliang"] > 0
		return []promptSpec{{Key: "sp_kunfen", Name: "困奋", Seat: seat, Source: seat, Skip: awakened, Automatic: !awakened,
			Text: "失去一点体力，然后摸两张牌"}}
	})
	registerPrompt("sp_kunfen", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.announceSkill(a.Seat, "sp_kunfen")
			g.queuePrompt(promptSpec{Key: "sp_kunfen-draw", Seat: a.Seat, Source: a.Seat, Automatic: true})
			g.loseHP(a.Seat, 1)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.Players[spec.Seat].HP <= 2}.base(spec), true
		},
	})
	registerPrompt("sp_kunfen-draw", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && g.alive(a.Seat) && g.Phase == playing {
				g.draw(a.Seat, 2)
			}
		},
	})
	packOnDying(func(g *room, _, target int) []pendingState {
		if !g.hasSkill(target, "sp_fengliang") || g.Players[target].Counters["sp-fengliang"] > 0 {
			return nil
		}
		spec := promptSpec{Key: "sp_fengliang", Name: "逢亮", Seat: target, Source: target, Aim: target, Tag: "dying", Automatic: true}
		return []pendingState{{Kind: "skill-prompt", SkillPrompt: &spec}}
	})
	registerPrompt("sp_fengliang", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			p.mark("sp-fengliang", 1)
			p.MaxHP = max(1, p.MaxHP-1)
			p.AcquiredSkills = append(p.AcquiredSkills, "tiaoxin_jie")
			g.announceSkill(a.Seat, "sp_fengliang")
			g.heal(a.Seat, min(p.MaxHP, 2)-p.HP)
		},
	})

	packOn("play-start", "sp_jiqiao", func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, "sp_jiqiao") {
			return nil
		}
		costs := skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return isEquipKind(c.Kind) })
		if len(costs) == 0 {
			return nil
		}
		return []promptSpec{{Key: "sp_jiqiao", Name: "机巧", Seat: seat, Source: seat, Skip: true, Equipment: true,
			AllowedCards: costs, MinCards: 1, MaxCards: len(costs), Text: "可弃置任意张装备牌，获得亮出的非装备牌"}}
	})
	registerPrompt("sp_jiqiao", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.announceSkill(a.Seat, "sp_jiqiao")
			g.takeSkillCards(a.Seat, a.Cards)
			var revealed, gained, discarded []card
			for range 2 * len(a.Cards) {
				c, ok := g.takeTop()
				if !ok {
					break
				}
				revealed = append(revealed, c)
				if isEquipKind(c.Kind) {
					discarded = append(discarded, c)
				} else {
					gained = append(gained, c)
				}
			}
			if len(revealed) > 0 {
				g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Skill: "sp_jiqiao"}, revealed...)
			}
			g.discardPublic(discarded...)
			g.receiveCards(a.Seat, gained...)
		},
	})
	packOnHandLimit(func(g *room, seat int) int {
		if p := &g.Players[seat]; g.hasSkill(seat, "sp_linglong") && p.HorsePlus == nil && p.HorseMinus == nil {
			return 1
		}
		return 0
	})
	packOnUnlimitedSlash(func(g *room, seat int) bool {
		p := &g.Players[seat]
		return g.hasSkill(seat, "sp_linglong") && p.Weapon == nil && p.SlashUsed < 2+p.ExtraSlash
	})
}
