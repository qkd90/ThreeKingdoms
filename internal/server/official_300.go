package server

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// 官网 300 号段使用名册中的 ol_<gid>_<n> 作为实际技能 ID。
// 同名技能只有在官方文本和本项目既有结算完全一致时才登记别名。
func o300ID(gid, index int) string { return fmt.Sprintf("ol_%d_%d", gid, index) }

func o300Key(skill string, parts ...any) string {
	var b strings.Builder
	b.WriteString("o300-")
	b.WriteString(skill)
	for _, part := range parts {
		fmt.Fprintf(&b, ":%v", part)
	}
	return b.String()
}

func o300RegisterSkill(id string, skill packSkill) {
	if _, exists := packSkills[id]; exists {
		panic("官网300号段: 重复登记技能 " + id)
	}
	packSkills[id] = &skill
	packSkillOrder = append(packSkillOrder, id)
}

func o300Done(gid int) { officialImplemented[fmt.Sprintf("ol_%d", gid)] = true }

func o300LowCards(g *room, seat int, spec promptSpec, count int) []card {
	pool := slices.Clone(spec.Pool)
	if spec.Pool == nil {
		pool = slices.Clone(g.Players[seat].Hand)
		if spec.Equipment {
			pool = append(pool, g.Players[seat].equipment()...)
		}
	}
	pool = slices.DeleteFunc(pool, func(c card) bool {
		return spec.AllowedCards != nil && !slices.Contains(spec.AllowedCards, c.ID)
	})
	slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
	return pool[:min(count, len(pool))]
}

func o300AIAccept(g *room, spec promptSpec) promptAnswer {
	a := promptAnswer{}.base(spec)
	a.Cards = o300LowCards(g, spec.Seat, spec, spec.MinCards)
	if len(a.Cards) < spec.MinCards {
		a.Declined = true
	}
	return a
}

func o300AIDiscard(g *room, spec promptSpec) (promptAnswer, bool) {
	return o300AIAccept(g, spec), true
}

func o300Give(g *room, from, to int, cards []card) {
	if len(cards) == 0 || !g.alive(from) || !g.alive(to) {
		return
	}
	moved := make([]card, 0, len(cards))
	for _, c := range cards {
		if g.removeCard(from, c) {
			moved = append(moved, c)
		}
	}
	if len(moved) > 0 {
		g.receiveCards(to, moved...)
		for _, c := range moved {
			g.onCardLost(from, c)
		}
		g.receivedFrom(to, from, len(moved))
		g.recordCombat(combatEvent{Type: "give", Source: from, Target: to, Count: len(moved)})
	}
}

func o300OnlyTarget(c *card) bool {
	return c != nil && c.AffectedSeats != 0 && c.AffectedSeats&(c.AffectedSeats-1) == 0
}

func init() {
	registerOfficialSkillAliases(map[string]string{o300ID(346, 1): "mashu"})
	for _, id := range []string{o300ID(345, 2), o300ID(349, 2), o300ID(352, 2), o300ID(365, 2), o300ID(373, 2)} {
		lockedSkills[id] = true
	}

	o300RegisterShiXie()
	o300Done(345)
	o300RegisterMaYunlu()
	o300Done(346)
	o300RegisterGuanSuo()
	o300Done(349)
	o300RegisterDengZhi()
	o300Done(352)
	o300RegisterWuYan()
	o300Done(356)
	o300RegisterSiMaLang()
	o300Done(360)
	o300RegisterWangJi()
	o300Done(362)
	o300RegisterLiTong()
	o300Done(364)
	o300RegisterMiZhu()
	o300Done(365)
	o300RegisterKanZe()
	o300Done(371)
	o300RegisterZhuGeGuo()
	o300Done(373)
	o300RegisterLuZhi()
	o300Done(379)
}

/* ---------- 士燮 ---------- */

func o300RegisterShiXie() {
	biluan, lixia := o300ID(345, 1), o300ID(345, 2)
	const distanceKey = "o300-shixie-distance"
	packOnDistance(func(g *room, from, to int) int {
		if from != to && (g.hasSkill(to, biluan) || g.hasSkill(to, lixia)) {
			return g.Players[to].Counters[distanceKey]
		}
		return 0
	})
	packOn("end", biluan, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, biluan) || len(g.Players[seat].handAndGear()) == 0 {
			return nil
		}
		near := g.hasOtherSeat(seat, func(other int) bool { return g.distance(other, seat) == 1 })
		if !near {
			return nil
		}
		return []promptSpec{{Key: biluan, Name: "避乱", Seat: seat, Source: seat, Equipment: true,
			MinCards: 1, MaxCards: 1, Skip: true,
			Text: fmt.Sprintf("可弃置一张牌，其他角色计算与你的距离+%d", g.kingdomCount())}}
	})
	registerPrompt(biluan, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !g.alive(a.Seat) {
				return
			}
			g.announceSkill(a.Seat, biluan)
			g.takeSkillCards(a.Seat, a.Cards)
			p := &g.Players[a.Seat]
			p.mark(distanceKey, p.Counters[distanceKey]+g.kingdomCount())
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if g.Players[s.Seat].Counters[distanceKey] > 0 {
				return promptAnswer{Declined: true}.base(s), true
			}
			return o300AIAccept(g, s), true
		},
	})
	packOn("end", lixia, func(g *room, turnSeat int) []promptSpec {
		var specs []promptSpec
		for owner := range g.seatCount() {
			if owner == turnSeat || !g.alive(owner) || !g.hasSkill(owner, lixia) ||
				g.distance(turnSeat, owner) <= g.attackRange(turnSeat) {
				continue
			}
			specs = append(specs, promptSpec{Key: lixia, Name: "礼下", Seat: owner, Source: owner, Aim: turnSeat,
				Options: []string{"摸一张牌", "令其摸两张牌", "令其回复1点体力", "自己摸牌并令其摸两张牌", "自己摸牌并令其回复体力", "令其摸牌并回复体力"},
				Text:    "锁定技：选择一至两项；每选择一项，其他角色计算与你的距离-1"})
		}
		return specs
	})
	registerPrompt(lixia, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			selfDraw, otherDraw, heal := false, false, false
			switch a.Option {
			case "摸一张牌":
				selfDraw = true
			case "令其摸两张牌":
				otherDraw = true
			case "令其回复1点体力":
				heal = true
			case "自己摸牌并令其摸两张牌":
				selfDraw, otherDraw = true, true
			case "自己摸牌并令其回复体力":
				selfDraw, heal = true, true
			case "令其摸牌并回复体力":
				otherDraw, heal = true, true
			default:
				return
			}
			g.announceSkill(a.Seat, lixia)
			count := 0
			if selfDraw {
				g.draw(a.Seat, 1)
				count++
			}
			if otherDraw {
				g.draw(a.Aim, 2)
				count++
			}
			if heal {
				g.heal(a.Aim, 1)
				count++
			}
			p := &g.Players[a.Seat]
			p.mark(distanceKey, p.Counters[distanceKey]-count)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			choice := "摸一张牌"
			if g.sameTeam(s.Seat, s.Aim) {
				if g.Players[s.Aim].HP < g.Players[s.Aim].MaxHP {
					choice = "自己摸牌并令其回复体力"
				} else {
					choice = "自己摸牌并令其摸两张牌"
				}
			}
			return promptAnswer{Option: choice}.base(s), true
		},
	})
}

/* ---------- 马云騄 ---------- */

func o300RegisterMaYunlu() {
	fengpo := o300ID(346, 2)
	offer := func(g *room, source, target, useID int) *promptSpec {
		if g.Turn != source || !g.alive(source) || !g.alive(target) || !g.hasSkill(source, fengpo) ||
			g.Players[source].Counters["o300-fengpo-turn"] == g.TurnNumber+1 {
			return nil
		}
		g.Players[source].mark("o300-fengpo-turn", g.TurnNumber+1)
		x := 0
		for _, c := range g.Players[target].Hand {
			if g.effectiveSuit(target, c) == diamond {
				x++
			}
		}
		return &promptSpec{Key: fengpo, Name: "凤魄", Seat: source, Source: source, Aim: target,
			CardID: useID, Amount: x, Options: []string{"摸牌", "增加伤害"}, Skip: true,
			Text: fmt.Sprintf("选择摸%d张牌，或令此牌伤害+%d", x, x)}
	}
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || !isSlashKind(used.Kind) || !o300OnlyTarget(used) {
			return nil
		}
		if spec := offer(g, source, target, used.UseID); spec != nil {
			return []promptSpec{*spec}
		}
		return nil
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		used := g.LastDamageCard
		if kind != "duel" || used == nil || !o300OnlyTarget(used) {
			return false
		}
		spec := offer(g, source, target, used.UseID)
		if spec == nil {
			return false
		}
		g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target,
			Declared: kind, DamageCard: used}}, g.PendingQueue...)
		g.askPrompt(*spec)
		return true
	})
	registerPrompt(fengpo, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			g.announceSkill(a.Seat, fengpo)
			if a.Option == "摸牌" {
				g.draw(a.Seat, a.Amount)
			} else if a.Option == "增加伤害" {
				g.Players[a.Seat].mark(o300Key("fengpo-damage", a.CardID), a.Amount)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if s.Amount == 0 {
				return promptAnswer{Declined: true}.base(s), true
			}
			choice := "摸牌"
			if s.Amount < 2 && !g.sameTeam(s.Seat, s.Aim) {
				choice = "增加伤害"
			}
			return promptAnswer{Option: choice}.base(s), true
		},
	})
	packOnSlashDamage(func(g *room, source, target int, used *card) int {
		if used == nil || target < 0 {
			return 0
		}
		return g.Players[source].Counters[o300Key("fengpo-damage", used.UseID)]
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Kind == "duel" && e.DamageCard != nil && e.Source >= 0 {
			e.Amount += g.Players[e.Source].Counters[o300Key("fengpo-damage", e.DamageCard.UseID)]
		}
		return false, nil
	})
}

/* ---------- 关索 ---------- */

func o300RegisterGuanSuo() {
	zhengnan, xiefang := o300ID(349, 1), o300ID(349, 2)
	packOnDistance(func(g *room, from, to int) int {
		if from == to || !g.hasSkill(from, xiefang) {
			return 0
		}
		females := 0
		for seat := range g.seatCount() {
			if g.alive(seat) {
				if role := g.effectiveRole(seat); role != nil && role.Gender == "female" {
					females++
				}
			}
		}
		return -females
	})
	packOnDeath(func(g *room, killer, target int) bool {
		var specs []promptSpec
		for owner := range g.seatCount() {
			if owner != target && g.alive(owner) && g.hasSkill(owner, zhengnan) {
				specs = append(specs, promptSpec{Key: zhengnan, Name: "征南", Seat: owner, Source: owner, Aim: target,
					Skip: true, Text: "可摸三张牌，然后获得“武圣”“当先”“制蛮”中的一个"})
			}
		}
		if len(specs) == 0 {
			return false
		}
		g.PendingQueue = append([]pendingState{{Kind: "finish-death", Source: killer, Target: target}}, g.PendingQueue...)
		g.startPromptChain(specs)
		return true
	})
	registerPrompt(zhengnan, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			g.announceSkill(a.Seat, zhengnan)
			g.draw(a.Seat, 3)
			g.askPrompt(promptSpec{Key: zhengnan + "-grant", Name: "征南", Seat: a.Seat, Source: a.Seat,
				Options: []string{"武圣", "当先", "制蛮"}, Text: "选择获得一个技能"})
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
	registerPrompt(zhengnan+"-grant", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			id := map[string]string{"武圣": "wusheng", "当先": "dangxian", "制蛮": "zhiman"}[a.Option]
			if id == "" || !g.alive(a.Seat) {
				return
			}
			if !g.hasSkill(a.Seat, id) {
				g.Players[a.Seat].AcquiredSkills = append(g.Players[a.Seat].AcquiredSkills, id)
			}
			g.record(g.battleLogName(a.Seat) + " 因「征南」获得「" + a.Option + "」")
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			choice := "武圣"
			for _, candidate := range []string{"武圣", "制蛮", "当先"} {
				id := map[string]string{"武圣": "wusheng", "制蛮": "zhiman", "当先": "dangxian"}[candidate]
				if !g.hasSkill(s.Seat, id) {
					choice = candidate
					break
				}
			}
			return promptAnswer{Option: choice}.base(s), true
		},
	})
}

/* ---------- 邓芝 ---------- */

func o300RegisterDengZhi() {
	xiuhao, sujian := o300ID(352, 1), o300ID(352, 2)
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Source < 0 || e.Source == e.Target || e.Amount <= 0 {
			return false, nil
		}
		var specs []promptSpec
		for _, owner := range []int{e.Source, e.Target} {
			if !g.alive(owner) || !g.hasSkill(owner, xiuhao) ||
				g.Players[owner].Counters["o300-xiuhao-turn"] == g.TurnNumber+1 ||
				len(specs) > 0 && specs[0].Seat == owner {
				continue
			}
			specs = append(specs, promptSpec{Key: xiuhao, Name: "修好", Seat: owner, Source: e.Source, Aim: e.Target,
				Skip: true, Text: "可防止此伤害，令伤害来源摸两张牌（每回合限一次）"})
		}
		return false, specs
	})
	registerPrompt(xiuhao, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || a.Source < 0 || !g.alive(a.Source) {
				return
			}
			g.Players[a.Seat].mark("o300-xiuhao-turn", g.TurnNumber+1)
			g.announceSkill(a.Seat, xiuhao)
			g.packCancelDamage()
			g.draw(a.Source, 2)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			accept := s.Seat == s.Aim || g.sameTeam(s.Source, s.Aim)
			return promptAnswer{Declined: !accept}.base(s), true
		},
	})
	packOnGain(func(g *room, seat int, cards []card) {
		if g.Turn != seat || !g.hasSkill(seat, sujian) {
			return
		}
		p := &g.Players[seat]
		for _, c := range cards {
			if !slices.Contains(p.GainedThisTurn, c.ID) {
				p.GainedThisTurn = append(p.GainedThisTurn, c.ID)
			}
		}
	})
	oldHand := func(g *room, seat int) []card {
		p := &g.Players[seat]
		return slices.DeleteFunc(slices.Clone(p.Hand), func(c card) bool { return slices.Contains(p.GainedThisTurn, c.ID) })
	}
	packOnDiscardExempt(func(g *room, seat, cardID int) bool {
		return g.hasSkill(seat, sujian) && g.Players[seat].Counters["o300-sujian-turn"] == g.TurnNumber+1 &&
			slices.ContainsFunc(g.Players[seat].Hand, func(c card) bool { return c.ID == cardID })
	})
	packOn("discard", sujian, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, sujian) || g.Players[seat].SkipDiscard {
			return nil
		}
		old := oldHand(g, seat)
		options := []string{"弃置并拆牌"}
		if len(g.livingTargets(func(i int) bool { return i != seat })) > 0 {
			options = append(options, "分配给其他角色")
		}
		return []promptSpec{{Key: sujian, Name: "素俭", Seat: seat, Source: seat, Options: options,
			Amount: len(old), Text: fmt.Sprintf("锁定技：本回合前已有的手牌共%d张；选择分配它们，或弃置它们并弃置一名其他角色至多等量张牌", len(old))}}
	})
	registerPrompt(sujian, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !g.alive(a.Seat) {
				return
			}
			p := &g.Players[a.Seat]
			p.mark("o300-sujian-turn", g.TurnNumber+1)
			old := oldHand(g, a.Seat)
			g.announceSkill(a.Seat, sujian)
			if a.Option == "分配给其他角色" {
				var specs []promptSpec
				eligible := g.livingTargets(func(i int) bool { return i != a.Seat })
				for _, c := range old {
					specs = append(specs, promptSpec{Key: sujian + "-give", Name: "素俭", Seat: a.Seat, Source: a.Seat,
						Pool: []card{c}, MinCards: 1, MaxCards: 1, Eligible: eligible, MinTargets: 1, MaxTargets: 1,
						Text: "选择将此牌交给的一名其他角色"})
				}
				g.startPromptChain(specs)
				return
			}
			g.takeSkillCards(a.Seat, old)
			if len(old) == 0 {
				return
			}
			eligible := g.livingTargets(func(i int) bool { return i != a.Seat && g.areaCardCount(i) > 0 })
			if len(eligible) > 0 {
				g.askPrompt(promptSpec{Key: sujian + "-target", Name: "素俭", Seat: a.Seat, Source: a.Seat,
					Amount: len(old), Eligible: eligible, MinTargets: 1, MaxTargets: 1,
					Text: "选择一名其他角色，至多弃置其等量张牌"})
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			choice := "弃置并拆牌"
			if g.hasOtherSeat(s.Seat, func(i int) bool { return g.sameTeam(s.Seat, i) }) && s.Amount > 1 {
				choice = "分配给其他角色"
			}
			return promptAnswer{Option: choice}.base(s), true
		},
	})
	registerPrompt(sujian+"-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) == 1 && len(a.Targets) == 1 {
				o300Give(g, a.Seat, a.Targets[0], a.Cards)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			target := s.Eligible[0]
			for _, candidate := range s.Eligible {
				if g.sameTeam(s.Seat, candidate) {
					target = candidate
					break
				}
			}
			return promptAnswer{Cards: slices.Clone(s.Pool), Targets: []int{target}}.base(s), true
		},
	})
	registerPrompt(sujian+"-target", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) != 1 {
				return
			}
			g.askPrompt(promptSpec{Key: sujian + "-next", Name: "素俭", Seat: a.Seat, Source: a.Seat,
				Aim: a.Targets[0], Amount: a.Amount, Skip: true, Text: "可弃置目标区域里的一张牌；也可停止"})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Targets: []int{s.Eligible[0]}}.base(s), true
		},
	})
	registerPrompt(sujian+"-next", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || a.Amount <= 0 || !g.alive(a.Aim) || g.areaCardCount(a.Aim) == 0 {
				return
			}
			if a.Amount > 1 {
				spec := promptSpec{Key: sujian + "-next", Name: "素俭", Seat: a.Seat, Source: a.Seat,
					Aim: a.Aim, Amount: a.Amount - 1, Skip: true, Text: "可继续弃置目标区域里的一张牌；也可停止"}
				g.PendingQueue = append([]pendingState{{Kind: "skill-prompt", SkillPrompt: &spec}}, g.PendingQueue...)
			}
			g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Aim, Declared: "dismantlement"})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(s.Seat, s.Aim)}.base(s), true
		},
	})
}

/* ---------- 吾彦 ---------- */

func o300RegisterWuYan() {
	lanjiang := o300ID(356, 1)
	drawChoice := func(g *room, owner int, mask int) {
		eligible := g.livingTargets(func(i int) bool {
			return mask&(1<<i) != 0 && len(g.Players[i].Hand) < len(g.Players[owner].Hand)
		})
		if len(eligible) > 0 {
			g.askPrompt(promptSpec{Key: lanjiang + "-draw", Name: "澜疆", Seat: owner, Source: owner,
				Eligible: eligible, MinTargets: 1, MaxTargets: 1, Text: "令其中一名手牌数小于你的角色摸一张牌"})
		}
	}
	packOn("end", lanjiang, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, lanjiang) {
			return nil
		}
		return []promptSpec{{Key: lanjiang, Name: "澜疆", Seat: seat, Source: seat, Skip: true,
			Text: "可令所有手牌数大于等于你的角色依次选择是否令你摸一张牌，然后执行后续效果"}}
	})
	registerPrompt(lanjiang, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			g.announceSkill(a.Seat, lanjiang)
			mask := 0
			var specs []promptSpec
			for _, voter := range g.livingTargets(func(i int) bool { return len(g.Players[i].Hand) >= len(g.Players[a.Seat].Hand) }) {
				mask |= 1 << voter
				specs = append(specs, promptSpec{Key: lanjiang + "-each", Name: "澜疆", Seat: voter, Source: a.Seat, Aim: a.Seat,
					Skip: true, Text: "是否令澜疆发动者摸一张牌"})
			}
			specs = append(specs, promptSpec{Key: lanjiang + "-finish", Name: "澜疆", Seat: a.Seat, Source: a.Seat,
				Amount: mask, Automatic: true})
			g.startPromptChain(specs)
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
	registerPrompt(lanjiang+"-each", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && g.alive(a.Source) {
				g.draw(a.Source, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: s.Seat != s.Source && !g.sameTeam(s.Seat, s.Source)}.base(s), true
		},
	})
	registerPrompt(lanjiang+"-finish", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !g.alive(a.Seat) {
			return
		}
		eligible := g.livingTargets(func(i int) bool {
			return a.Amount&(1<<i) != 0 && len(g.Players[i].Hand) == len(g.Players[a.Seat].Hand)
		})
		if len(eligible) > 0 {
			g.askPrompt(promptSpec{Key: lanjiang + "-damage", Name: "澜疆", Seat: a.Seat, Source: a.Seat, Amount: a.Amount,
				Eligible: eligible, MinTargets: 1, MaxTargets: 1, Skip: true, Text: "可对其中一名手牌数等于你的角色造成1点伤害"})
		} else {
			drawChoice(g, a.Seat, a.Amount)
		}
	}})
	registerPrompt(lanjiang+"-damage", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 {
				drawChoice(g, a.Seat, a.Amount)
				return
			}
			mask := a.Amount
			spec := promptSpec{Key: lanjiang + "-draw-queued", Name: "澜疆", Seat: a.Seat, Source: a.Seat,
				Amount: mask, Automatic: true}
			g.PendingQueue = append([]pendingState{{Kind: "skill-prompt", SkillPrompt: &spec}}, g.PendingQueue...)
			g.damage(a.Seat, a.Targets[0], 1, "skill")
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	registerPrompt(lanjiang+"-draw-queued", promptHandler{Resolve: func(g *room, a promptAnswer) {
		drawChoice(g, a.Seat, a.Amount)
	}})
	registerPrompt(lanjiang+"-draw", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) == 1 && g.alive(a.Targets[0]) {
				g.draw(a.Targets[0], 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Targets: []int{s.Eligible[0]}}.base(s), true
		},
	})
}

/* ---------- 司马朗 ---------- */

func o300RegisterSiMaLang() {
	junbing, quji := o300ID(360, 1), o300ID(360, 2)
	packOn("end", junbing, func(g *room, turnSeat int) []promptSpec {
		if len(g.Players[turnSeat].Hand) > 1 {
			return nil
		}
		var specs []promptSpec
		for owner := range g.seatCount() {
			if g.alive(owner) && g.hasSkill(owner, junbing) {
				specs = append(specs, promptSpec{Key: junbing, Name: "郡兵", Seat: turnSeat, Source: owner, Aim: turnSeat,
					Skip: true, Text: "可摸一张牌，然后将所有手牌交给郡兵发动者，由其交还等量张牌"})
			}
		}
		return specs
	})
	registerPrompt(junbing, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Source) {
				return
			}
			g.announceSkill(a.Source, junbing)
			g.draw(a.Seat, 1)
			if a.Seat == a.Source {
				return
			}
			count := len(g.Players[a.Seat].Hand)
			o300Give(g, a.Seat, a.Source, slices.Clone(g.Players[a.Seat].Hand))
			count = min(count, len(g.Players[a.Source].Hand))
			if count > 0 {
				g.askPrompt(promptSpec{Key: junbing + "-return", Name: "郡兵", Seat: a.Source, Source: a.Source, Aim: a.Seat,
					MinCards: count, MaxCards: count, Text: fmt.Sprintf("交给%v %d张手牌", g.battleLogName(a.Seat), count)})
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !g.sameTeam(s.Seat, s.Source) && s.Seat != s.Source}.base(s), true
		},
	})
	registerPrompt(junbing+"-return", promptHandler{Resolve: func(g *room, a promptAnswer) {
		o300Give(g, a.Seat, a.Aim, a.Cards)
	}, AI: o300AIDiscard})
	o300RegisterSkill(quji, packSkill{
		Once: true, Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			x := g.Players[seat].MaxHP - g.Players[seat].HP
			if x <= 0 || !g.hasSkill(seat, quji) || len(g.Players[seat].handAndGear()) < x {
				return nil
			}
			eligible := g.livingTargets(func(i int) bool { return g.Players[i].HP < g.Players[i].MaxHP })
			if len(eligible) == 0 {
				return nil
			}
			a := actionFor(quji, "", x, "eligible")
			a.Equipment, a.EligibleTargets = true, eligible
			a.Targets, a.MinTargets = x, 1
			return []skillAction{a}
		},
		Valid: func(g *room, seat int, _ skillAction, selected []card) bool {
			return len(selected) == g.Players[seat].MaxHP-g.Players[seat].HP
		},
		Use: func(g *room, seat int, _ move, _ skillAction, selected []card, targets []int) error {
			if len(targets) == 0 || len(targets) > len(selected) {
				return promptError("请选择至多等量名已受伤角色")
			}
			for _, target := range targets {
				g.heal(target, 1)
			}
			if slices.ContainsFunc(selected, func(c card) bool { return g.isBlack(seat, c) }) {
				g.loseHP(seat, 1)
			}
			return nil
		},
		Cards: func(g *room, seat int, info skillAction) []int {
			pool := slices.Clone(g.Players[seat].handAndGear())
			slices.SortStableFunc(pool, func(a, b card) int {
				if g.isBlack(seat, a) != g.isBlack(seat, b) {
					if g.isBlack(seat, a) {
						return 1
					}
					return -1
				}
				return aiCardValue(a) - aiCardValue(b)
			})
			ids := make([]int, 0, info.Cards)
			for _, c := range pool[:min(info.Cards, len(pool))] {
				ids = append(ids, c.ID)
			}
			return ids
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			m.Targets = nil
			for _, target := range info.EligibleTargets {
				if g.sameTeam(t.seat, target) && len(m.Targets) < len(selected) {
					m.Targets = append(m.Targets, target)
				}
			}
			if len(m.Targets) == 0 {
				return 0, false
			}
			m.Target = m.Targets[0]
			value := 6 * float64(len(m.Targets))
			if slices.ContainsFunc(selected, func(c card) bool { return g.isBlack(t.seat, c) }) {
				value -= 4
			}
			return value, true
		},
	})
}

/* ---------- 王基 ---------- */

func o300RegisterWangJi() {
	qizhi, jinqu := o300ID(362, 1), o300ID(362, 2)
	packOnCardUsed(func(g *room, seat int, c card) {
		if g.Turn != seat || isEquipKind(c.Kind) || !g.hasSkill(seat, qizhi) {
			return
		}
		eligible := g.livingTargets(func(i int) bool { return i != seat && g.areaCardCount(i) > 0 })
		if len(eligible) > 0 {
			g.queuePrompt(promptSpec{Key: qizhi, Name: "奇制", Seat: seat, Source: seat, Eligible: eligible,
				MinTargets: 1, MaxTargets: 1, Skip: true, Text: "可弃置另一名角色区域里的一张牌，然后令其摸一张牌"})
		}
	})
	registerPrompt(qizhi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Seat) || !g.alive(a.Targets[0]) {
				return
			}
			target := a.Targets[0]
			g.announceSkill(a.Seat, qizhi)
			if g.dismantle(a.Seat, target) {
				p := &g.Players[a.Seat]
				p.mark("o300-qizhi-count", p.Counters["o300-qizhi-count"]+1)
				g.draw(target, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) && len(g.Players[target].Hand) > 0 {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) && g.Players[target].hasDelayed("indulgence") {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	packOn("end", jinqu, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, jinqu) {
			return nil
		}
		return []promptSpec{{Key: jinqu, Name: "进趋", Seat: seat, Source: seat, Skip: true,
			Amount: g.Players[seat].Counters["o300-qizhi-count"], Text: "可摸两张牌，然后将手牌弃至本回合发动奇制的次数"}}
	})
	registerPrompt(jinqu, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			g.announceSkill(a.Seat, jinqu)
			g.draw(a.Seat, 2)
			count := max(0, len(g.Players[a.Seat].Hand)-a.Amount)
			if count > 0 {
				g.askPrompt(promptSpec{Key: jinqu + "-discard", Name: "进趋", Seat: a.Seat, Source: a.Seat,
					MinCards: count, MaxCards: count, Text: fmt.Sprintf("弃置%d张手牌，将手牌调整至%d张", count, a.Amount)})
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			accept := s.Amount >= 2 || len(g.Players[s.Seat].Hand)+2 <= s.Amount
			return promptAnswer{Declined: !accept}.base(s), true
		},
	})
	registerPrompt(jinqu+"-discard", promptHandler{Resolve: func(g *room, a promptAnswer) {
		g.takeSkillCards(a.Seat, a.Cards)
	}, AI: o300AIDiscard})
}

/* ---------- 李通 ---------- */

const o300TuifengExile = -303640

func o300TuifengEntries(g *room, seat int) []int {
	var indexes []int
	for i, entry := range g.Exiled {
		if entry.Owner == seat && entry.By == o300TuifengExile {
			indexes = append(indexes, i)
		}
	}
	return indexes
}

func o300RegisterLiTong() {
	tuifeng := o300ID(364, 1)
	packOnDamagePoint(func(g *room, step pendingState, point int, fresh bool) bool {
		if !fresh || !g.alive(step.Target) || !g.hasSkill(step.Target, tuifeng) || len(g.Players[step.Target].handAndGear()) == 0 {
			return false
		}
		g.packResumeDamage(step, point)
		g.queuePrompt(promptSpec{Key: tuifeng, Name: "推锋", Seat: step.Target, Source: step.Target, Equipment: true,
			MinCards: 1, MaxCards: 1, Skip: true, Text: "受到1点伤害后，可将一张牌置于武将牌上称为“锋”"})
		return true
	})
	registerPrompt(tuifeng, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !g.alive(a.Seat) {
				return
			}
			g.announceSkill(a.Seat, tuifeng)
			g.exileCard(a.Seat, o300TuifengExile, a.Cards[0])
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return o300AIAccept(g, s), true },
	})
	packOn("prepare", tuifeng+"-remove", func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, tuifeng) || len(o300TuifengEntries(g, seat)) == 0 {
			return nil
		}
		return []promptSpec{{Key: tuifeng + "-remove", Name: "推锋", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt(tuifeng+"-remove", promptHandler{Resolve: func(g *room, a promptAnswer) {
		indexes := o300TuifengEntries(g, a.Seat)
		if len(indexes) == 0 {
			return
		}
		g.announceSkill(a.Seat, tuifeng)
		for _, index := range slices.Backward(indexes) {
			c := g.Exiled[index].Card
			g.Exiled = slices.Delete(g.Exiled, index, index+1)
			g.discardPublic(c)
		}
		g.draw(a.Seat, 2*len(indexes))
		g.Players[a.Seat].ExtraSlash += len(indexes)
	}})
}

/* ---------- 糜竺 ---------- */

func o300Subset13(cards []card) []card {
	// 点数均为正数，按目标和做 0/1 背包；避免手牌较多时枚举所有子集。
	sets := make([][]int, 14)
	sets[0] = []int{}
	for i, c := range cards {
		rank := c.rank()
		if rank <= 0 || rank > 13 {
			continue
		}
		for sum := 13; sum >= rank; sum-- {
			if sets[sum] != nil || sets[sum-rank] == nil {
				continue
			}
			sets[sum] = append(slices.Clone(sets[sum-rank]), i)
		}
	}
	if sets[13] == nil {
		return nil
	}
	picked := make([]card, 0, len(sets[13]))
	for _, index := range sets[13] {
		picked = append(picked, cards[index])
	}
	return picked
}

func o300RegisterMiZhu() {
	ziyuan, jugu := o300ID(365, 1), o300ID(365, 2)
	o300RegisterSkill(ziyuan, packSkill{
		Once: true, Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, ziyuan) || len(g.Players[seat].Hand) == 0 ||
				len(g.livingTargets(func(i int) bool { return i != seat })) == 0 || len(o300Subset13(g.Players[seat].Hand)) == 0 {
				return nil
			}
			a := actionFor(ziyuan, "", 0, "other")
			a.Cards, a.Min, a.Max = 1, 1, len(g.Players[seat].Hand)
			return []skillAction{a}
		},
		Valid: func(_ *room, _ int, _ skillAction, selected []card) bool {
			sum := 0
			for _, c := range selected {
				sum += c.rank()
			}
			return len(selected) > 0 && sum == 13
		},
		Use: func(g *room, seat int, _ move, _ skillAction, selected []card, targets []int) error {
			if len(targets) != 1 {
				return promptError("请选择资援目标")
			}
			o300Give(g, seat, targets[0], selected)
			g.heal(targets[0], 1)
			return nil
		},
		Cards: func(g *room, seat int, _ skillAction) []int {
			picked := o300Subset13(g.Players[seat].Hand)
			ids := make([]int, 0, len(picked))
			for _, c := range picked {
				ids = append(ids, c.ID)
			}
			return ids
		},
		Score: func(g *room, t aiTactics, _ skillAction, selected []card, m *move) (float64, bool) {
			for _, target := range g.livingTargets(func(i int) bool { return i != t.seat && g.Players[i].HP < g.Players[i].MaxHP }) {
				if g.sameTeam(t.seat, target) {
					m.Target = target
					return 7 - float64(len(selected)), true
				}
			}
			return 0, false
		},
	})
	packOnGameStart(func(g *room) {
		for seat := range g.seatCount() {
			if g.alive(seat) && g.hasSkill(seat, jugu) {
				g.announceSkill(seat, jugu)
				g.draw(seat, g.Players[seat].MaxHP)
			}
		}
	})
	packOnHandLimit(func(g *room, seat int) int {
		if g.hasSkill(seat, jugu) {
			return g.Players[seat].MaxHP
		}
		return 0
	})
}

/* ---------- 阚泽 ---------- */

func o300XiashuStore(p *player, ids []int) {
	for group := range 3 {
		var mask int64
		for _, id := range ids {
			index := id - 1 - group*60
			if index >= 0 && index < 60 {
				mask |= 1 << index
			}
		}
		p.mark("o300-xiashu-shown:"+strconv.Itoa(group), int(mask))
	}
}

func o300XiashuShown(p *player, id int) bool {
	index := id - 1
	if index < 0 || index >= 180 {
		return false
	}
	group := index / 60
	return p.Counters["o300-xiashu-shown:"+strconv.Itoa(group)]&(1<<(index%60)) != 0
}

func o300RegisterKanZe() {
	xiashu, kuanshi := o300ID(371, 1), o300ID(371, 2)
	packOn("play-start", xiashu, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, xiashu) || len(g.Players[seat].Hand) == 0 {
			return nil
		}
		eligible := g.livingTargets(func(i int) bool { return i != seat })
		if len(eligible) == 0 {
			return nil
		}
		return []promptSpec{{Key: xiashu, Name: "下书", Seat: seat, Source: seat, Eligible: eligible,
			MinTargets: 1, MaxTargets: 1, Skip: true, Text: "可交给一名其他角色所有手牌，然后由其展示任意张手牌并选择一组获得"}}
	})
	registerPrompt(xiashu, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Seat) || !g.alive(a.Targets[0]) {
				return
			}
			target := a.Targets[0]
			g.announceSkill(a.Seat, xiashu)
			o300Give(g, a.Seat, target, slices.Clone(g.Players[a.Seat].Hand))
			g.askPrompt(promptSpec{Key: xiashu + "-show", Name: "下书", Seat: target, Source: a.Seat, Aim: target,
				MinCards: 0, MaxCards: len(g.Players[target].Hand), Text: "展示任意张手牌；下书发动者将选择获得展示或未展示的手牌"})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	registerPrompt(xiashu+"-show", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !g.alive(a.Seat) || !g.alive(a.Source) {
				return
			}
			ids := make([]int, 0, len(a.Cards))
			for _, c := range a.Cards {
				ids = append(ids, c.ID)
			}
			o300XiashuStore(&g.Players[a.Source], ids)
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Source, Skill: xiashu}, a.Cards...)
			g.askPrompt(promptSpec{Key: xiashu + "-choose", Name: "下书", Seat: a.Source, Source: a.Source, Aim: a.Seat,
				Options: []string{"获得展示的牌", "获得未展示的手牌"}, Text: "选择获得其中一组牌"})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(s)
			if g.sameTeam(s.Seat, s.Source) {
				a.Cards = slices.Clone(g.Players[s.Seat].Hand)
			} else if len(g.Players[s.Seat].Hand) > 0 {
				a.Cards = o300LowCards(g, s.Seat, s, min(1, len(g.Players[s.Seat].Hand)))
			}
			return a, true
		},
	})
	registerPrompt(xiashu+"-choose", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			shown := a.Option == "获得展示的牌"
			var moved []card
			for _, c := range slices.Clone(g.Players[a.Aim].Hand) {
				if o300XiashuShown(&g.Players[a.Seat], c.ID) == shown {
					moved = append(moved, c)
				}
			}
			o300Give(g, a.Aim, a.Seat, moved)
			for group := range 3 {
				delete(g.Players[a.Seat].Counters, "o300-xiashu-shown:"+strconv.Itoa(group))
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			shownValue, unshown := 0, 0
			for _, c := range g.Players[s.Aim].Hand {
				if o300XiashuShown(&g.Players[s.Seat], c.ID) {
					shownValue += aiCardValue(c)
				} else {
					unshown++
				}
			}
			choice := "获得展示的牌"
			if 3*unshown > shownValue {
				choice = "获得未展示的手牌"
			}
			return promptAnswer{Option: choice}.base(s), true
		},
	})
	packOn("end", kuanshi, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, kuanshi) {
			return nil
		}
		return []promptSpec{{Key: kuanshi, Name: "宽释", Seat: seat, Source: seat,
			Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1, Skip: true,
			Text: "选择一名角色；直到你下回合开始，防止其受到的大于1点伤害，并令你跳过下回合摸牌阶段"}}
	})
	registerPrompt(kuanshi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Seat) || !g.alive(a.Targets[0]) {
				return
			}
			g.announceSkill(a.Seat, kuanshi)
			g.Players[a.Targets[0]].mark(o300Key("kuanshi", a.Seat), 1)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Targets: []int{s.Seat}}.base(s), true
		},
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Amount <= 1 || e.Target < 0 {
			return false, nil
		}
		for owner := range g.seatCount() {
			if g.alive(owner) && g.hasSkill(owner, kuanshi) && g.Players[e.Target].Counters[o300Key("kuanshi", owner)] > 0 {
				g.announceSkill(owner, kuanshi)
				g.Players[owner].mark("o300-kuanshi-skip", 1)
				g.recordCombat(combatEvent{Type: "blocked", Source: owner, Target: e.Target, Skill: kuanshi, Detail: "宽释防止大于1点的伤害"})
				return true, nil
			}
		}
		return false, nil
	})
	packOnTurnReset(func(g *room, seat int) {
		for target := range g.seatCount() {
			delete(g.Players[target].Counters, o300Key("kuanshi", seat))
		}
		if g.Players[seat].Counters["o300-kuanshi-skip"] > 0 {
			g.Players[seat].SkipDraw = true
			delete(g.Players[seat].Counters, "o300-kuanshi-skip")
		}
	})
}

/* ---------- 诸葛果 ---------- */

func o300RegisterZhuGeGuo() {
	qirang, yuhua := o300ID(373, 1), o300ID(373, 2)
	packOnDiscardExempt(func(g *room, seat, cardID int) bool {
		if !g.hasSkill(seat, yuhua) {
			return false
		}
		return slices.ContainsFunc(g.Players[seat].Hand, func(c card) bool {
			return c.ID == cardID && (isTrickKind(c.Kind) || isDelayedKind(c.Kind) || isEquipKind(c.Kind))
		})
	})
	packOnCardUsed(func(g *room, seat int, c card) {
		if !isEquipKind(c.Kind) || !g.hasSkill(seat, qirang) {
			return
		}
		var pool []card
		for _, candidate := range g.Deck {
			if isTrickKind(candidate.Kind) || isDelayedKind(candidate.Kind) {
				pool = append(pool, candidate)
			}
		}
		if len(pool) > 0 {
			g.queuePrompt(promptSpec{Key: qirang, Name: "祈禳", Seat: seat, Source: seat, Pool: pool,
				MinCards: 1, MaxCards: 1, Skip: true, Text: "可获得牌堆中的一张锦囊牌"})
		}
	})
	registerPrompt(qirang, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !g.alive(a.Seat) {
				return
			}
			c := a.Cards[0]
			index := slices.IndexFunc(g.Deck, func(candidate card) bool { return candidate.ID == c.ID })
			if index < 0 {
				return
			}
			g.announceSkill(a.Seat, qirang)
			g.Deck = slices.Delete(g.Deck, index, index+1)
			g.receiveCards(a.Seat, c)
			p := &g.Players[a.Seat]
			if isDelayedKind(c.Kind) {
				p.mark("o300-yuhua-pending", min(4, p.Counters["o300-yuhua-pending"]+1))
			} else {
				p.mark(o300Key("qirang-card", c.ID), 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			pool := slices.Clone(s.Pool)
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			if len(pool) == 0 {
				return promptAnswer{Declined: true}.base(s), true
			}
			return promptAnswer{Cards: []card{pool[len(pool)-1]}}.base(s), true
		},
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		used := g.LastDamageCard
		if used == nil || used.ID <= 0 || !g.hasSkill(source, qirang) ||
			g.Players[source].Counters[o300Key("qirang-card", used.ID)] == 0 {
			return false
		}
		switch kind {
		case "duel", "snatch", "dismantlement", "fire_attack", "ex_nihilo":
		default:
			return false
		}
		var eligible []int
		for candidate := range g.seatCount() {
			if candidate == source || candidate == target || !g.alive(candidate) {
				continue
			}
			if kind == "ex_nihilo" {
				if g.isBlack(source, *used) && g.hasSkill(candidate, "weimu") || g.packTargetBlocked(source, *used, candidate) {
					continue
				}
			} else if resolved, err := g.cardTarget(source, *used, candidate); err != nil || resolved != candidate {
				continue
			}
			eligible = append(eligible, candidate)
		}
		if len(eligible) == 0 {
			return false
		}
		g.Players[source].mark(o300Key("qirang-card", used.ID), 0)
		g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target,
			Declared: kind, DamageCard: used}}, g.PendingQueue...)
		g.askPrompt(promptSpec{Key: qirang + "-target", Name: "祈禳", Seat: source, Source: source, Aim: target,
			CardID: used.ID, CardKind: kind, Eligible: eligible, MinTargets: 1, MaxTargets: 1, Skip: true,
			Text: "此普通锦囊指定唯一目标，可增加一个目标"})
		return true
	})
	registerPrompt(qirang+"-target", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 {
				return
			}
			extra := a.Targets[0]
			index := slices.IndexFunc(g.PendingQueue, func(step pendingState) bool {
				return step.Kind == "trick-start" && step.DamageCard != nil && step.DamageCard.ID == a.CardID && step.Target == a.Aim
			})
			if index < 0 || !g.alive(extra) {
				return
			}
			original := g.PendingQueue[index]
			copyCard := *original.DamageCard
			copyCard.AffectedSeats |= 1<<original.Target | 1<<extra
			original.DamageCard = &copyCard
			g.PendingQueue[index] = original
			add := pendingState{Kind: "trick-start", Source: original.Source, Target: extra, Aim: extra,
				Declared: original.Declared, DamageCard: &copyCard}
			g.PendingQueue = slices.Insert(g.PendingQueue, index+1, add)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if s.CardKind == "ex_nihilo" && g.sameTeam(s.Seat, target) || s.CardKind != "ex_nihilo" && !g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	packOnTurnReset(func(g *room, seat int) {
		p := &g.Players[seat]
		p.mark("o300-yuhua-active", p.Counters["o300-yuhua-pending"])
		p.mark("o300-yuhua-pending", 0)
	})
	yuhuaOffer := func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, yuhua) || len(g.Deck) == 0 {
			return nil
		}
		count := min(len(g.Deck), 1+g.Players[seat].Counters["o300-yuhua-active"])
		pool := make([]card, 0, count)
		for range count {
			if c, ok := g.takeTop(); ok {
				pool = append(pool, c)
			}
		}
		if len(pool) == 0 {
			return nil
		}
		return []promptSpec{{Key: yuhua, Name: "羽化", Seat: seat, Source: seat, Pool: pool, PoolOwned: true,
			MinCards: 1, MaxCards: 1, Options: []string{"置于牌堆顶", "置于牌堆底"},
			Text: "观看牌堆顶的这些牌，选择其中一张置于牌堆顶或牌堆底；其余牌保持原顺序"}}
	}
	packOn("prepare", yuhua, yuhuaOffer)
	packOn("end", yuhua, yuhuaOffer)
	registerPrompt(yuhua, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != 1 {
				return
			}
			chosen := a.Cards[0]
			g.announceSkill(a.Seat, yuhua)
			if a.Option == "置于牌堆底" {
				g.Deck = append([]card{chosen}, g.Deck...)
			}
			for i := len(a.Pool) - 1; i >= 0; i-- {
				if a.Pool[i].ID != chosen.ID {
					g.Deck = append(g.Deck, a.Pool[i])
				}
			}
			if a.Option == "置于牌堆顶" {
				g.Deck = append(g.Deck, chosen)
			}
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) {
			pool := slices.Clone(s.Pool)
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			return promptAnswer{Option: "置于牌堆顶", Cards: []card{pool[len(pool)-1]}}.base(s), true
		},
	})
}

/* ---------- 鲁芝 ---------- */

func o300RegisterLuZhi() {
	qingzhong, weijing := o300ID(379, 1), o300ID(379, 2)
	packOn("play-start", qingzhong, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, qingzhong) {
			return nil
		}
		return []promptSpec{{Key: qingzhong, Name: "清忠", Seat: seat, Source: seat, Skip: true,
			Text: "可摸两张牌；本阶段结束时与手牌数最少的角色交换手牌"}}
	})
	registerPrompt(qingzhong, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			g.announceSkill(a.Seat, qingzhong)
			g.draw(a.Seat, 2)
			g.Players[a.Seat].mark("o300-qingzhong-turn", g.TurnNumber+1)
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
	packOnPlayEnd(func(g *room, seat int) {
		if g.Players[seat].Counters["o300-qingzhong-turn"] != g.TurnNumber+1 || !g.hasSkill(seat, qingzhong) {
			return
		}
		minimum := -1
		var eligible []int
		for _, target := range g.livingTargets(func(int) bool { return true }) {
			count := len(g.Players[target].Hand)
			if minimum < 0 || count < minimum {
				minimum, eligible = count, []int{target}
			} else if count == minimum {
				eligible = append(eligible, target)
			}
		}
		if len(eligible) > 0 {
			g.askPrompt(promptSpec{Key: qingzhong + "-swap", Name: "清忠", Seat: seat, Source: seat,
				Eligible: eligible, MinTargets: 1, MaxTargets: 1, Text: "选择手牌数最少的一名角色，与其交换手牌"})
		}
	})
	registerPrompt(qingzhong+"-swap", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) != 1 || !g.alive(a.Seat) || !g.alive(a.Targets[0]) || a.Targets[0] == a.Seat {
				return
			}
			other := a.Targets[0]
			first, second := &g.Players[a.Seat], &g.Players[other]
			firstHand, secondHand := first.Hand, second.Hand
			first.Hand, second.Hand = nil, nil
			g.receiveCards(a.Seat, secondHand...)
			g.receiveCards(other, firstHand...)
			g.receivedFrom(a.Seat, other, len(secondHand))
			g.receivedFrom(other, a.Seat, len(firstHand))
			g.record(fmt.Sprintf("清忠：%s与%s交换手牌", g.battleLogName(a.Seat), g.battleLogName(other)))
			g.afterHandLost(a.Seat)
			g.afterHandLost(other)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Targets: []int{s.Eligible[0]}}.base(s), true
		},
	})
	packOnRoundReset(func(g *room, seat int) { delete(g.Players[seat].Counters, "o300-weijing-round") })
	o300RegisterSkill(weijing, packSkill{
		Keep: true, Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, weijing) || g.Players[seat].Counters["o300-weijing-round"] > 0 {
				return nil
			}
			var actions []skillAction
			kinds := []string{"slash"}
			if g.Pending {
				kinds = append(kinds, "jink")
			}
			for _, kind := range kinds {
				c := card{Kind: kind, Suit: "none", ConvertedBy: weijing}
				if a, ok := g.declaredCardAction(seat, c, true, 0, nil); ok {
					a.Equipment = false
					actions = append(actions, a)
				}
			}
			return actions
		},
		Use: func(g *room, seat int, m move, info skillAction, _ []card, targets []int) error {
			kind := info.Choice
			if kind != "slash" && kind != "jink" {
				return promptError("卫境只能视为使用杀或闪")
			}
			g.Players[seat].mark("o300-weijing-round", 1)
			c := card{Kind: kind, Suit: "none", ConvertedBy: weijing}
			if g.Pending {
				return g.resolveDeclaredResponse(seat, m, c)
			}
			return g.useDeclaredPlaying(seat, m, c, nil, targets)
		},
		Score: func(g *room, t aiTactics, info skillAction, _ []card, m *move) (float64, bool) {
			if info.Choice != "slash" || m.Target < 0 || g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			c := card{Kind: "slash", Suit: "none", ConvertedBy: weijing}
			return t.slashValue(&c, m.Target, 1), true
		},
	})
}
