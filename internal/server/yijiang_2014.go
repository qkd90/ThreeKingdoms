package server

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
)

const (
	benxiArmor = 1 << iota
	benxiCannotCancel
	benxiDraw
)

func (g *room) colorOf(seat int, c card) string {
	if g.isRed(seat, c) {
		return "red"
	}
	if g.isBlack(seat, c) {
		return "black"
	}
	return ""
}

func (g *room) flip(seat int) {
	p := &g.Players[seat]
	p.FaceDown = !p.FaceDown
	g.offerShebian(seat)
	if !p.FaceDown {
		g.offerFaen(seat)
	}
}

func (g *room) setChained(seat int, chained bool) {
	p := &g.Players[seat]
	if chained && !p.Chained {
		g.offerFaen(seat)
	}
	p.Chained = chained
}

func (g *room) offerFaen(target int) {
	for _, seat := range g.livingTargets(func(seat int) bool { return g.hasSkill(seat, "faen") }) {
		g.queuePrompt(promptSpec{Key: "skill-draw", Tag: "faen", Name: "法恩", Text: "是否令该角色摸一张牌",
			Seat: seat, Source: seat, Aim: target, Amount: 1, Skip: true})
	}
}

func (g *room) queuePrompt(spec promptSpec) {
	g.PendingQueue = append([]pendingState{{Kind: "skill-prompt", SkillPrompt: &spec}}, g.PendingQueue...)
}

func (g *room) setTablePhase(phase string) {
	if g.TablePhase != phase {
		g.TablePhase = phase
		g.PhaseNumber++
	}
}

func (g *room) offerYonglve(seat int) bool {
	p := &g.Players[seat]
	if len(p.Delayed) == 0 || slices.Contains(p.UsedSkills, "judge:yonglve") {
		return false
	}
	var specs []promptSpec
	for _, owner := range g.livingTargets(func(i int) bool {
		return i != seat && g.hasSkill(i, "yonglve") && g.distance(i, seat) <= g.attackRange(i)
	}) {
		specs = append(specs, promptSpec{Key: "yonglve", Name: "勇略", Text: "可弃置判定区一张牌并视为使用【杀】", Seat: owner,
			Source: owner, Aim: seat, Pool: slices.Clone(p.Delayed), MinCards: 1, MaxCards: 1, Skip: true})
	}
	if len(specs) == 0 {
		return false
	}
	p.UsedSkills = append(p.UsedSkills, "judge:yonglve")
	g.startPromptChain(specs)
	return true
}

func (g *room) playEnd2014(seat int) {
	p := &g.Players[seat]
	var steps []pendingState
	if owner := p.Counters["sidi-owner"] - 1; g.alive(owner) && !p.SlashPlayed && p.SidiColor != "" {
		c := card{Kind: "slash"}
		g.announceSkill(owner, "sidi")
		g.recordCombat(combatEvent{Source: owner, Target: seat, Card: "slash", Suit: "none", Skill: "sidi"})
		p.SidiColor = ""
		g.startAttack(owner, seat, &c)
	}
	p.SidiColor = ""
	if p.Counters["play-kills"] == 0 {
		for _, i := range g.livingTargets(func(i int) bool {
			return g.Players[i].Counters["xiantu-phase"] == g.PhaseNumber && g.hasSkill(i, "xiantu")
		}) {
			g.Players[i].mark("xiantu-phase", -1)
			steps = append(steps, pendingState{Kind: "skill-hp", Target: i, Damage: 1})
		}
	}
	if len(steps) > 0 {
		g.PendingQueue = append(steps, g.PendingQueue...)
	}
}

func (g *room) yijiang2014Actions(seat int, actions []skillAction) []skillAction {
	p := &g.Players[seat]
	other := func(i int) bool { return i != seat }
	if g.hasSkill(seat, "fuhun") && len(p.Hand) >= 2 && g.canStrike(seat) && g.hasOtherSeat(seat, func(i int) bool {
		t, err := g.cardTarget(seat, card{Kind: "slash"}, i)
		return err == nil && t == i
	}) {
		actions = append(actions, actionFor("fuhun", "slash", 2, "other"))
	}
	if g.hasSkill(seat, "shenxing") && len(p.Hand)+len(p.equipment()) >= 2 {
		a := actionFor("shenxing", "", 2, "")
		a.Equipment = true
		actions = append(actions, a)
	}
	if g.hasSkill(seat, "pindi") {
		targets := g.livingTargets(func(i int) bool { return i != seat && !slices.Contains(p.UsedSkills, "pindi:"+strconv.Itoa(i)) })
		costs := skillCardIDs(p.handAndGear(), func(c card) bool { return !slices.Contains(p.UsedSkills, "pindi:"+cardType(c.Kind)) })
		if len(targets) > 0 && len(costs) > 0 {
			for _, choice := range []string{"摸牌", "弃牌"} {
				a := actionFor("pindi", "", 1, "eligible")
				a.Choice, a.Name, a.Equipment = choice, "品第·令其"+choice, true
				a.EligibleTargets, a.AllowedCards = targets, costs
				actions = append(actions, a)
			}
		}
	}
	if g.hasSkill(seat, "xianzhou") && !slices.Contains(p.LimitedSkills, "xianzhou") &&
		len(p.equipment()) > 0 && g.hasOtherSeat(seat, other) {
		actions = append(actions, actionFor("xianzhou", "", 0, "other"))
	}
	return actions
}

func (g *room) yijiang2014Active(seat, target int, id, choice string, selected []card) {
	p := &g.Players[seat]
	switch id {
	case "shenxing":
		g.draw(seat, 1)
	case "pindi":
		count := p.Counters["pindi"] + 1
		p.mark("pindi", count)
		p.UsedSkills = append(p.UsedSkills, "pindi:"+strconv.Itoa(target), "pindi:"+cardType(selected[0].Kind))
		other := &g.Players[target]
		if other.HP < other.MaxHP {
			g.setChained(seat, true)
		}
		if choice == "摸牌" {
			g.draw(target, count)
		} else if n := min(count, len(other.Hand)+len(other.equipment())); n > 0 {
			g.startPromptChain([]promptSpec{{Key: "skill-discard", Tag: "pindi", Name: "品第", Text: fmt.Sprintf("请弃置 %d 张牌", n),
				Seat: target, Source: seat, Aim: target, Equipment: true, MinCards: n, MaxCards: n}})
		}
	case "xianzhou":
		p.LimitedSkills = append(p.LimitedSkills, id)
		gear := p.equipment()
		for _, c := range gear {
			g.takeSlot(seat, c)
			g.onCardLost(seat, c)
		}
		g.receiveCards(target, gear...)
		g.receivedFrom(target, seat, len(gear))
		targets := g.livingTargets(func(i int) bool { return target != i && g.distance(target, i) <= g.attackRange(target) })
		spec := promptSpec{Key: "xianzhou", Name: "献州", Text: "令蔡夫人回复等量体力，或选择攻击范围内的角色各造成 1 点伤害",
			Seat: target, Source: seat, Aim: seat, Amount: len(gear), Options: []string{"回复蔡夫人"}}
		if len(targets) > 0 {
			spec.Options = append(spec.Options, "造成伤害")
			spec.Eligible, spec.MaxTargets = targets, min(len(gear), len(targets))
			spec.OptionTargets = map[string]int{"回复蔡夫人": 0}
		}
		g.askPrompt(spec)
	}
}

func (g *room) offerZhenlie(next pendingState) bool {
	if g.jieYj1OnZhenlie(next) {
		return true
	}
	if next.Source == next.Target || !g.alive(next.Target) || !g.hasSkill(next.Target, "zhenlie") {
		return false
	}
	next.Prompted = true
	g.PendingQueue = append([]pendingState{next}, g.PendingQueue...)
	g.askPrompt(promptSpec{Key: "zhenlie", Name: "贞烈", Tag: next.Declared, Text: "可失去 1 点体力令此牌对你无效，然后弃置使用者一张牌",
		Seat: next.Target, Source: next.Source, Aim: next.Target, Skip: true})
	return true
}

func (g *room) finishSlashSkill(step pendingState) {
	if step.Card != nil {
		switch step.Card.ConvertedBy {
		case "lihuo":
			if step.Damage > 0 {
				g.announceSkill(step.Source, "lihuo")
				g.loseHP(step.Source, 1)
			}
		case "yonglve":
			if step.Damage == 0 {
				g.draw(step.Source, 1)
			}
		case "qinling_jie":
			if step.Damage > 0 {
				g.draw(step.Source, 1)
			} else {
				for _, c := range jieHillMaterials(step.Card) {
					if g.removeDiscard(c) {
						p := &g.Players[step.Source]
						p.Ni = append(p.Ni, c)
						g.recordCombat(combatEvent{Type: "move", Source: step.Source, Target: step.Source, Skill: "qinling_jie", Detail: "置为逆"}, c)
					}
				}
			}
		}
	}
	if !g.hasSkill(step.Source, "zhongyong") {
		return
	}
	cards := slices.Clone(step.PlayedCards)
	if step.Card != nil && step.Card.ID > 0 {
		cards = append(cards, step.Card.physical())
	}
	cards = slices.DeleteFunc(cards, func(c card) bool {
		return !slices.ContainsFunc(g.Discard, func(other card) bool { return other.ID == c.ID })
	})
	targets := g.livingTargets(func(i int) bool { return i != step.Source })
	if len(cards) > 0 && len(targets) > 0 {
		cardID := 0
		if step.Card != nil {
			cardID = step.Card.ID
		}
		g.askPrompt(promptSpec{Key: "zhongyong", Name: "忠勇", Text: "可将此杀或抵消此杀的闪交给另一名角色",
			Seat: step.Source, Source: step.Source, Pool: cards, Eligible: targets, MinTargets: 1, MaxTargets: 1,
			CardID: cardID, MinCards: 1, MaxCards: len(cards), Skip: true})
	}
}

func (g *room) offer2014CardChange(seat int, action move, c card, payment []card, targets []int) bool {
	if len(targets) != 1 || !(isSlashKind(c.Kind) || isTrickKind(c.Kind)) {
		return false
	}
	use := &cardUseChoice{Move: action, Card: c, Payment: slices.Clone(payment), Targets: slices.Clone(targets)}
	use.Add = g.livingTargets(func(other int) bool {
		if other == targets[0] || other == seat ||
			other != seat && g.Players[seat].SelfOnlyTurn == g.TurnNumber+1 {
			return false
		}
		if c.Kind == "ex_nihilo" {
			return !g.isBlack(seat, c) || !g.hasSkill(other, "weimu")
		}
		target, err := g.cardTarget(seat, c, other)
		return err == nil && target == other
	})
	if g.hasSkill(seat, "benxi") && !g.hasOtherSeat(seat, func(other int) bool { return g.distance(seat, other) > 2 }) {
		g.DeferredPlay = use
		g.askBenxi(seat, 0)
		return true
	}
	if g.hasSkill(seat, "zenhui") && !slices.Contains(g.Players[seat].UsedSkills, "zenhui") &&
		(isSlashKind(c.Kind) || g.isBlack(seat, c)) && len(use.Add) > 0 {
		g.DeferredPlay = use
		g.askPrompt(promptSpec{Key: "zenhui", Name: "谮毁", Text: "可选另一名合法目标，令其交给你一张牌并代替你使用，或成为额外目标",
			Seat: seat, Source: seat, Eligible: use.Add, MinTargets: 1, MaxTargets: 1, Skip: true})
		return true
	}
	return false
}

func (g *room) askBenxi(seat, picked int) {
	use := g.DeferredPlay
	if use == nil {
		return
	}
	if picked >= 2 {
		g.resumeChangedPlay(seat)
		return
	}
	spec := promptSpec{Key: "benxi", Name: "奔袭", Text: "可以依次添加至多两项本牌效果", Seat: seat, Source: seat, Amount: picked, Skip: true}
	if len(use.Targets) == 1 && len(use.Add) > 0 {
		spec.Options = append(spec.Options, "增加目标")
		spec.Eligible, spec.MaxTargets = use.Add, 1
	}
	if use.Card.UseFlags&benxiArmor == 0 {
		spec.Options = append(spec.Options, "无视防具")
	}
	if use.Card.UseFlags&benxiCannotCancel == 0 {
		spec.Options = append(spec.Options, "不能抵消")
	}
	if use.Card.UseFlags&benxiDraw == 0 {
		spec.Options = append(spec.Options, "伤害后摸牌")
	}
	spec.OptionTargets = map[string]int{"增加目标": 1, "无视防具": 0, "不能抵消": 0, "伤害后摸牌": 0}
	g.askPrompt(spec)
}

func (g *room) resumeChangedPlay(seat int) {
	use := g.DeferredPlay
	if use == nil {
		return
	}
	if use.Card.Kind == "collateral" && len(use.Targets) > 1 {
		if use.Card.CollateralTo == nil {
			use.Card.CollateralTo = &[seatLimit]int{}
		}
		for _, holder := range use.Targets[1:] {
			if use.Card.CollateralTo[holder] != 0 {
				continue
			}
			victims := g.collateralVictims(holder)
			if len(victims) == 0 {
				use.Card.CollateralTo[holder] = -1
				continue
			}
			g.askPrompt(promptSpec{Key: "collateral-extra", Name: "借刀杀人", Seat: seat, Source: seat, Aim: holder,
				Text:     fmt.Sprintf("为额外的持刀者 %s 选择被攻击者", g.Players[holder].Name),
				Eligible: victims, MinTargets: 1, MaxTargets: 1})
			return
		}
		use.Targets = slices.DeleteFunc(use.Targets, func(holder int) bool { return use.Card.CollateralTo[holder] == -1 })
	}
	g.DeferredPlay = nil
	use.Move.adjustedTargets = use.Targets
	if err := g.playEffectiveCard(seat, use.Move, use.Card, use.Payment); err != nil {
		g.record("调整目标后此牌已无法使用：" + err.Error())
	}
}

func (g *room) playStart2014(seat int) []promptSpec {
	var specs []promptSpec
	if g.hasSkill(seat, "qiangshi") {
		targets := g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].Hand) > 0 })
		if len(targets) > 0 {
			specs = append(specs, promptSpec{Key: "qiangshi", Name: "强识", Text: "可展示另一名角色的一张手牌", Seat: seat,
				Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true})
		}
	}
	for _, owner := range g.livingTargets(func(i int) bool { return i != seat }) {
		p := &g.Players[owner]
		if g.hasSkill(owner, "xiantu") {
			specs = append(specs, promptSpec{Key: "xiantu", Name: "献图", Text: "可摸两张牌并交出两张牌。若该角色此阶段未杀死角色，你失去 1 点体力",
				Seat: owner, Source: owner, Aim: seat, Skip: true})
		}
		if g.hasSkill(owner, "sidi") {
			gear := p.equipment()
			costs := skillCardIDs(p.handAndGear(), func(c card) bool {
				return !isBasicKind(c.Kind) && slices.ContainsFunc(gear, func(e card) bool { return g.colorOf(owner, e) == g.colorOf(owner, c) })
			})
			if len(costs) > 0 {
				specs = append(specs, promptSpec{Key: "sidi", Name: "司敌", Text: "可弃置一张与自己装备颜色相同的非基本牌",
					Seat: owner, Source: owner, Aim: seat, AllowedCards: costs, Equipment: true, MinCards: 1, MaxCards: 1, Skip: true})
			}
		}
	}
	return specs
}

func (g *room) end2014(seat int) []promptSpec {
	p := &g.Players[seat]
	var specs []promptSpec
	if lost := p.MaxHP - p.HP; lost > 0 && g.hasSkill(seat, "miji") {
		specs = append(specs, promptSpec{Key: "miji", Name: "秘计", Text: "可摸等同已损失体力的牌，再将等量手牌交给其他角色",
			Seat: seat, Source: seat, Amount: lost, Skip: true})
	}
	if n := p.Counters["skipped"]; n > 0 && g.hasSkill(seat, "pingkou") {
		targets := g.livingTargets(func(other int) bool { return other != seat })
		if len(targets) > 0 {
			specs = append(specs, promptSpec{Key: "pingkou", Name: "平寇", Text: "可按跳过的阶段数选择若干其他角色，各造成 1 点伤害",
				Seat: seat, Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: min(n, len(targets)), Skip: true})
		}
	}
	if p.Counters["used-on-other"] == 0 {
		for _, other := range g.livingTargets(func(i int) bool { return i != seat && g.hasSkill(i, "qieting") }) {
			spec := promptSpec{Key: "qieting", Name: "窃听", Text: "可摸一张牌，或将该角色的一张装备移到你的装备区",
				Seat: other, Source: other, Aim: seat, Skip: true, Options: []string{"摸牌"}}
			spec.Pool = p.equipment()
			if len(spec.Pool) > 0 {
				spec.Options = append(spec.Options, "移动装备")
				spec.OptionCards = map[string]int{"摸牌": 0, "移动装备": 1}
				spec.MaxCards = 1
			}
			specs = append(specs, spec)
		}
	}
	return specs
}

func (g *room) askMiji(seat, count int, skip bool) {
	targets := g.livingTargets(func(i int) bool { return i != seat })
	count = min(count, len(g.Players[seat].Hand))
	if count > 0 && len(targets) > 0 {
		g.askPrompt(promptSpec{Key: "miji-give", Name: "秘计", Text: fmt.Sprintf("还可交出 %d 张手牌，选择牌和接收者", count), Seat: seat, Source: seat,
			Eligible: targets, MinTargets: 1, MaxTargets: 1, MinCards: 1, MaxCards: count, Amount: count, Skip: skip})
	}
}

func (g *room) offerFenli(seat int, phase string) bool {
	p := &g.Players[seat]
	if !g.hasSkill(seat, "fenli") || slices.Contains(p.UsedSkills, "fenli:"+phase) {
		return false
	}
	metric := func(i int) int {
		other := &g.Players[i]
		switch phase {
		case "draw":
			return len(other.Hand)
		case "play":
			return other.HP
		default:
			return len(other.equipment())
		}
	}
	if phase == "discard" && metric(seat) == 0 || g.hasOtherSeat(seat, func(i int) bool { return metric(i) > metric(seat) }) {
		return false
	}
	p.UsedSkills = append(p.UsedSkills, "fenli:"+phase)
	names := map[string]string{"draw": "摸牌", "play": "出牌", "discard": "弃牌"}
	g.askPrompt(promptSpec{Key: "fenli", Tag: phase, Name: "奋励", Text: "是否跳过" + names[phase] + "阶段", Seat: seat, Source: seat, Skip: true})
	return true
}

func init() {
	registerPrompt("xianzhen-collateral", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.DeferredPlay != nil {
			g.DeferredPlay.Targets = append(g.DeferredPlay.Targets, a.Aim)
		}
		g.resumeChangedPlay(a.Seat)
	}})
	registerPrompt("collateral-extra", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if g.DeferredPlay == nil || g.DeferredPlay.Card.CollateralTo == nil {
			return
		}
		if a.Declined {
			g.DeferredPlay.Card.CollateralTo[a.Aim] = -1
		} else {
			g.DeferredPlay.Card.CollateralTo[a.Aim] = a.Targets[0] + 1
		}
		g.resumeChangedPlay(a.Seat)
	}})
	registerPrompt("zhongyong", promptHandler{
		Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
			if len(a.Cards) > 1 && slices.ContainsFunc(a.Cards, func(c card) bool { return c.ID == a.CardID }) {
				return promptError("请选择该杀，或选择响应的闪")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			target := a.Targets[0]
			red := false
			var received []card
			for _, c := range a.Cards {
				if g.removeDiscard(c) {
					received = append(received, c.physical())
					red = red || g.isRed(a.Seat, c)
				}
			}
			g.announceSkill(a.Seat, "zhongyong")
			g.receiveCards(target, received...)
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: target, Skill: "zhongyong", Count: len(received)})
			targets := g.livingTargets(func(i int) bool {
				return i != target && i != a.Seat && g.distance(a.Seat, i) <= g.attackRange(a.Seat) && !g.slashProhibited(target, i)
			})
			ids := skillCardIDs(g.Players[target].Hand, func(c card) bool { return isSlashKind(g.effectiveCard(target, c).Kind) })
			if red && len(targets) > 0 && len(ids) > 0 {
				g.askPrompt(promptSpec{Key: "zhongyong-slash", Name: "忠勇", Text: "可用一张杀攻击周仓攻击范围内的角色",
					Seat: target, Source: a.Seat, Eligible: targets, AllowedCards: ids, MinTargets: 1, MaxTargets: 1,
					MinCards: 1, MaxCards: 1, Skip: true})
			}
		},
	})
	registerPrompt("zhongyong-slash", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			c := g.effectiveCard(a.Seat, a.Cards[0])
			g.removeCard(a.Seat, a.Cards[0])
			g.discardPublic(a.Cards[0])
			g.recordCombat(combatEvent{Source: a.Seat, Target: a.Targets[0], Card: c.Kind, Skill: "zhongyong"}, c)
			g.startAttack(a.Seat, a.Targets[0], &c)
		}
	}})
	registerPrompt("skill-draw", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.alive(a.Aim) {
			g.announceSkill(a.Seat, a.Tag)
			g.draw(a.Aim, a.Amount)
		}
	}})
	registerPrompt("skill-discard", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.takeSkillCards(a.Seat, a.Cards)
		}
	}})
	registerPrompt("zhenlie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || len(g.PendingQueue) == 0 {
			return
		}
		next := g.PendingQueue[0]
		g.PendingQueue = g.PendingQueue[1:]
		if next.Kind == "trick-check" && len(g.PendingQueue) > 0 && g.PendingQueue[0].Followup && g.PendingQueue[0].Target == a.Seat {
			g.PendingQueue = g.PendingQueue[1:]
		}
		g.announceSkill(a.Seat, "zhenlie")
		g.recordCombat(combatEvent{Type: "blocked", Source: a.Source, Target: a.Seat, Detail: "贞烈使此牌无效"})
		if g.alive(a.Source) && g.areaCardCount(a.Source) > 0 {
			g.PendingQueue = append([]pendingState{{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Source,
				Declared: "zhenlie", AreaSeed: rand.Uint64()}}, g.PendingQueue...)
		}
		g.loseHP(a.Seat, 1)
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		return promptAnswer{Declined: g.Players[s.Seat].HP < 2 || s.Tag == "god_salvation" || s.Tag == "amazing_grace"}.base(s), true
	}})
	registerPrompt("miji", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, "miji")
			g.draw(a.Seat, a.Amount)
			g.askMiji(a.Seat, a.Amount, true)
		}
	}})
	registerPrompt("miji-give", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			target := a.Targets[0]
			for _, c := range a.Cards {
				g.removeCard(a.Seat, c)
				g.onCardLost(a.Seat, c)
			}
			g.receiveCards(target, a.Cards...)
			g.receivedFrom(target, a.Seat, len(a.Cards))
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: target, Skill: "miji", Count: len(a.Cards)})
			g.askMiji(a.Seat, a.Amount-len(a.Cards), false)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		for _, i := range s.Eligible {
			if g.sameTeam(i, s.Seat) {
				return promptAnswer{Cards: g.Players[s.Seat].Hand[:s.MaxCards], Targets: []int{i}}.base(s), true
			}
		}
		if s.Skip {
			return promptAnswer{Declined: true}.base(s), true
		}
		return promptAnswer{}, false
	}})
	registerPrompt("sidi", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.alive(a.Aim) {
			g.announceSkill(a.Seat, "sidi")
			g.takeSkillCards(a.Seat, a.Cards)
			p := &g.Players[a.Aim]
			p.SidiColor = g.colorOf(a.Seat, a.Cards[0])
			p.mark("sidi-owner", a.Seat+1)
		}
	}})
	registerPrompt("qiangshi", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, "qiangshi")
			g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Targets[0], Declared: "qiangshi", AreaSeed: rand.Uint64()})
		}
	}})
	registerPrompt("xiantu", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.alive(a.Aim) {
			g.announceSkill(a.Seat, "xiantu")
			g.draw(a.Seat, 2)
			n := min(2, len(g.Players[a.Seat].Hand))
			g.Players[a.Seat].mark("xiantu-phase", g.PhaseNumber)
			if n > 0 {
				g.askPrompt(promptSpec{Key: "give-card", Name: "献图", Text: "将两张手牌交给当前角色", Seat: a.Seat, Source: a.Seat,
					Aim: a.Aim, MinCards: n, MaxCards: n})
			}
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		return promptAnswer{Declined: !g.sameTeam(s.Seat, s.Aim)}.base(s), true
	}})
	registerPrompt("shenduan", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		target := a.Targets[0]
		i := slices.IndexFunc(g.Discard, func(c card) bool { return c.ID == a.CardID })
		if i < 0 || g.Players[target].hasDelayed("supply_shortage") {
			return
		}
		c := g.Discard[i]
		g.removeDiscard(c)
		g.announceSkill(a.Seat, "shenduan")
		g.recordCombat(combatEvent{Source: a.Seat, Target: target, Card: "supply_shortage", Suit: c.suit(), Rank: c.rank(), Skill: "shenduan"}, c)
		g.placeDelayed(target, c, "supply_shortage")
	}})
	registerPrompt("yonglve", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) || len(g.Players[a.Aim].Delayed) == 0 {
			return
		}
		c := a.Cards[0]
		if g.removeAreaCard(a.Aim, c) {
			g.discardCards(a.Seat, a.Aim, c)
			g.noteDiscarded(a.Aim, c)
			g.announceSkill(a.Seat, "yonglve")
			slash := card{Kind: "slash", ConvertedBy: "yonglve"}
			g.recordCombat(combatEvent{Source: a.Seat, Target: a.Aim, Card: "slash", Suit: "none", Skill: "yonglve"})
			g.startAttack(a.Seat, a.Aim, &slash)
		}
	}})
	registerPrompt("bingyi", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || len(g.Players[a.Seat].Hand) == 0 {
			return
		}
		p := &g.Players[a.Seat]
		p.mark("bingyi-phase", g.PhaseNumber+1)
		g.announceSkill(a.Seat, "bingyi")
		g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Skill: "bingyi", Detail: "展示全部手牌"}, p.Hand...)
		color := g.colorOf(a.Seat, p.Hand[0])
		if slices.ContainsFunc(p.Hand, func(c card) bool { return g.colorOf(a.Seat, c) != color }) {
			return
		}
		targets := g.livingTargets(func(i int) bool { return a.Seat != i })
		if len(targets) == 0 {
			g.draw(a.Seat, 1)
			return
		}
		g.askPrompt(promptSpec{Key: "bingyi-draw", Name: "秉壹", Text: "可选择其他角色与你各摸一张牌", Seat: a.Seat, Source: a.Seat,
			Eligible: targets, MaxTargets: min(len(p.Hand), len(targets)), Skip: true})
	}})
	registerPrompt("bingyi-draw", promptHandler{Resolve: func(g *room, a promptAnswer) {
		g.draw(a.Seat, 1)
		for _, i := range a.Targets {
			g.draw(i, 1)
		}
	}})
	registerPrompt("fenli", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		if !a.Declined {
			g.announceSkill(a.Seat, "fenli")
			switch a.Tag {
			case "draw":
				p.SkipDraw = true
			case "play":
				p.SkipPlay = true
			case "discard":
				p.SkipDiscard = true
			}
		}
	}})
	registerPrompt("pingkou", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, "pingkou")
			for i := len(a.Targets) - 1; i >= 0; i-- {
				g.PendingQueue = append([]pendingState{{Kind: "skill-damage", Source: a.Seat, Target: a.Targets[i], Damage: 1}}, g.PendingQueue...)
			}
		}
	}})
	registerPrompt("qieting", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		g.announceSkill(a.Seat, "qieting")
		if a.Option == "移动装备" && g.alive(a.Aim) && g.takeSlot(a.Aim, a.Cards[0]) {
			g.equipCard(a.Seat, a.Cards[0])
			g.onCardLost(a.Aim, a.Cards[0])
		} else if a.Option == "摸牌" {
			g.draw(a.Seat, 1)
		}
	}})
	registerPrompt("xianzhou", promptHandler{Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
		if (a.Option == "回复蔡夫人") != (len(a.Targets) == 0) {
			return promptError("造成伤害时才需要选择目标")
		}
		return nil
	}, Resolve: func(g *room, a promptAnswer) {
		if a.Option == "回复蔡夫人" && g.alive(a.Aim) {
			g.heal(a.Aim, a.Amount)
		}
		for i := len(a.Targets) - 1; i >= 0; i-- {
			g.PendingQueue = append([]pendingState{{Kind: "skill-damage", Source: a.Seat, Target: a.Targets[i], Damage: 1}}, g.PendingQueue...)
		}
	}})
	registerPrompt("jiaojin", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.takeSkillCards(a.Seat, a.Cards)
			g.announceSkill(a.Seat, "jiaojin")
			for i, step := range g.PendingQueue {
				if step.Kind == "damage-final" {
					g.PendingQueue[i].Damage--
					break
				}
			}
		}
	}})
	registerPrompt("benxi", promptHandler{Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
		if (a.Option == "增加目标") != (len(a.Targets) == 1) {
			return promptError("仅在增加目标时指定一名角色")
		}
		return nil
	}, Resolve: func(g *room, a promptAnswer) {
		if g.DeferredPlay == nil {
			return
		}
		if a.Declined {
			g.resumeChangedPlay(a.Seat)
			return
		}
		g.announceSkill(a.Seat, "benxi")
		switch a.Option {
		case "增加目标":
			g.DeferredPlay.Targets = append(g.DeferredPlay.Targets, a.Targets[0])
		case "无视防具":
			g.DeferredPlay.Card.UseFlags |= benxiArmor
		case "不能抵消":
			g.DeferredPlay.Card.UseFlags |= benxiCannotCancel
		case "伤害后摸牌":
			g.DeferredPlay.Card.UseFlags |= benxiDraw
		}
		g.askBenxi(a.Seat, a.Amount+1)
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		for _, target := range s.Eligible {
			if !g.sameTeam(s.Seat, target) {
				return promptAnswer{Option: "增加目标", Targets: []int{target}}.base(s), true
			}
		}
		for _, option := range []string{"不能抵消", "伤害后摸牌", "无视防具"} {
			if slices.Contains(s.Options, option) {
				return promptAnswer{Option: option}.base(s), true
			}
		}
		return promptAnswer{Declined: true}.base(s), true
	}})
	registerPrompt("zenhui", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			g.resumeChangedPlay(a.Seat)
			return
		}
		p := &g.Players[a.Seat]
		p.UsedSkills = append(p.UsedSkills, "zenhui")
		target := a.Targets[0]
		g.announceSkill(a.Seat, "zenhui")
		spec := promptSpec{Key: "zenhui-choice", Name: "谮毁", Text: "交一张牌并成为此牌使用者，或成为额外目标",
			Seat: target, Source: a.Seat, Aim: a.Seat, Options: []string{"成为目标"}}
		if len(g.Players[target].Hand)+len(g.Players[target].equipment()) > 0 {
			spec.Options = append(spec.Options, "交牌")
			spec.MaxCards, spec.Equipment = 1, true
			spec.OptionCards = map[string]int{"交牌": 1, "成为目标": 0}
		}
		g.askPrompt(spec)
	}})
	registerPrompt("zenhui-choice", promptHandler{Resolve: func(g *room, a promptAnswer) {
		use := g.DeferredPlay
		if use == nil {
			return
		}
		if a.Option == "交牌" {
			g.removeCard(a.Seat, a.Cards[0])
			g.receiveCards(a.Aim, a.Cards[0])
			g.onCardLost(a.Seat, a.Cards[0])
			use.Move.sourceOverride = &a.Seat
		} else if !a.Declined {
			use.Targets = append(use.Targets, a.Seat)
		}
		g.resumeChangedPlay(a.Source)
	}})
}
