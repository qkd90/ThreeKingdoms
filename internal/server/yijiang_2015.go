package server

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

var basicDeclarations = []string{"slash", "fire_slash", "thunder_slash", "jink", "peach", "analeptic"}

func cardNameKey(kind string) string {
	if isSlashKind(kind) {
		return "slash"
	}
	return kind
}

func (g *room) huomoCosts(seat int) []int {
	return skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return g.isBlack(seat, c) && !isBasicKind(c.Kind) })
}

func (g *room) declarations(seat int, actions []skillAction, id string, kinds []string, costs []int, equipment bool) []skillAction {
	for _, kind := range kinds {
		a := actionFor(id, kind, 1, "")
		a.Equipment, a.AllowedCards = equipment, costs
		if g.Pending {
			valid := false
			switch g.PendingKind {
			case "strike", "archery":
				valid = kind == "jink"
			case "dying":
				valid = kind == "peach" || kind == "analeptic" && g.PendingAim == seat
			case "luanwu", "tiaoxin", "blade", "collateral", "zhige-use":
				valid = isSlashKind(kind) && !g.Players[seat].NoSlash
			case "savage", "duel":
				valid = isSlashKind(kind) && id != "huomo" && !g.Players[seat].NoSlash
			case "nullify":
				valid = kind == "nullification"
			}
			if !valid {
				continue
			}
			if g.PendingKind == "luanwu" {
				a.Aim, a.EligibleTargets = "eligible", g.chaosTargets(seat)
				if len(a.EligibleTargets) == 0 {
					continue
				}
			}
			actions = append(actions, a)
			continue
		}
		c := card{Kind: kind}
		if !g.canPlay(seat, c) {
			continue
		}
		switch kind {
		case "slash", "fire_slash", "thunder_slash", "snatch", "dismantlement", "duel", "fire_attack", "collateral", "iron_chain":
			a.Aim = "eligible"
			a.EligibleTargets = g.livingTargets(func(i int) bool {
				if id == "jiaozhao-use" && i == seat {
					return false
				}
				to, err := g.cardTarget(seat, c, i)
				return err == nil && to == i
			})
			if len(a.EligibleTargets) == 0 {
				continue
			}
			if kind == "iron_chain" {
				a.Targets, a.MinTargets = min(2, len(a.EligibleTargets)), 1
			}
			if kind == "collateral" {
				a.Targets = 2
			}
		}
		actions = append(actions, a)
	}
	return actions
}

func (g *room) yijiang2015Actions(seat int, actions []skillAction) []skillAction {
	p := &g.Players[seat]
	if g.hasSkill(seat, "huomo") {
		costs := g.huomoCosts(seat)
		if len(costs) > 0 {
			var allowed []string
			for _, kind := range basicDeclarations {
				if p.Counters["used:"+cardNameKey(kind)] != g.TurnNumber+1 {
					allowed = append(allowed, kind)
				}
			}
			actions = g.declarations(seat, actions, "huomo", allowed, costs, true)
		}
	}
	if g.Pending {
		if (g.PendingKind == "strike" || g.PendingKind == "archery") && !g.PendingShifeiUsed && g.hasSkill(seat, "shifei") {
			actions = append(actions, actionFor("shifei", "", 0, ""))
		}
		return actions
	}
	other := func(i int) bool { return i != seat }
	for _, id := range []string{"mingjian", "wurong", "yanzhu", "anguo", "huaiyi", "zhanjue", "yanyu"} {
		if !g.hasSkill(seat, id) || slices.Contains(p.UsedSkills, id) {
			continue
		}
		var a skillAction
		switch id {
		case "mingjian":
			if len(p.Hand) == 0 || !g.hasOtherSeat(seat, other) {
				continue
			}
			a = actionFor(id, "", 0, "other")
		case "wurong", "yanzhu", "zhanjue":
			if id != "yanzhu" && len(p.Hand) == 0 || id == "zhanjue" && p.Counters["zhanjue-draws"] >= 2 {
				continue
			}
			a = actionFor(id, "", 0, "eligible")
			if id == "wurong" {
				a.Cards = 1
			}
			a.EligibleTargets = g.livingTargets(func(i int) bool {
				if i == seat {
					return false
				}
				if id == "wurong" {
					return len(g.Players[i].Hand) > 0
				}
				if id == "yanzhu" {
					return len(g.Players[i].Hand)+len(g.Players[i].equipment()) > 0
				}
				target, err := g.cardTarget(seat, g.qiceCard(seat, "duel"), i)
				return err == nil && target == i
			})
			if len(a.EligibleTargets) == 0 {
				continue
			}
		case "anguo":
			if !g.hasOtherSeat(seat, other) {
				continue
			}
			a = actionFor(id, "", 0, "other")
		case "huaiyi":
			if len(p.Hand) == 0 {
				continue
			}
			a = actionFor(id, "", 0, "")
		case "yanyu":
			if !slices.ContainsFunc(p.Hand, func(c card) bool { return isSlashKind(c.Kind) }) {
				continue
			}
			a = actionFor(id, "", 1, "")
			a.AllowedCards = skillCardIDs(p.Hand, func(c card) bool { return isSlashKind(c.Kind) })
		}
		actions = append(actions, a)
	}
	return actions
}

func (g *room) randomEquip(seat int) (card, bool) {
	var positions []int
	for i, c := range g.Deck {
		if isEquipKind(c.Kind) {
			positions = append(positions, i)
		}
	}
	if len(positions) > 0 {
		i := positions[rand.IntN(len(positions))]
		c := g.Deck[i]
		g.Deck = slices.Delete(g.Deck, i, i+1)
		g.equipCard(seat, c)
		g.recordCombat(combatEvent{Source: seat, Target: seat, Card: c.Kind, Suit: c.suit(), Rank: c.rank()})
		return c, true
	}
	return card{}, false
}

func (g *room) yijiang2015Active(seat, target int, id string, selected []card) {
	p := &g.Players[seat]
	switch id {
	case "mingjian":
		p.UsedSkills = append(p.UsedSkills, id)
		hand := p.Hand
		p.Hand = nil
		g.afterHandLost(seat)
		g.receiveCards(target, hand...)
		g.receivedFrom(target, seat, len(hand))
		other := &g.Players[target]
		other.mark("mingjian-pending", other.Counters["mingjian-pending"]+1)
		g.recordCombat(combatEvent{Type: "give", Source: seat, Target: target, Skill: id, Count: len(hand)})
	case "yanyu":
		g.removeCard(seat, selected[0])
		g.discardPublic(selected[0])
		g.recordCombat(combatEvent{Type: "discard", Source: seat, Target: seat, Skill: id, Detail: "重铸"}, selected[0])
		g.onCardLost(seat, selected[0])
		p.mark(id, p.Counters[id]+1)
		g.draw(seat, 1)
	case "wurong":
		p.UsedSkills = append(p.UsedSkills, id)
		g.askPrompt(promptSpec{Key: id, Name: "怃戎", Text: "选择一张手牌，与张嶷同时展示", Seat: target,
			Source: seat, Aim: target, CardID: selected[0].ID, MinCards: 1, MaxCards: 1})
	case "yanzhu":
		p.UsedSkills = append(p.UsedSkills, id)
		spec := promptSpec{Key: id, Name: "宴诛", Text: "弃置一张牌，或交出装备区里的所有牌", Seat: target,
			Source: seat, Aim: seat, Equipment: true, MaxCards: 1, Options: []string{"弃置一张牌"}, OptionCards: map[string]int{"弃置一张牌": 1}}
		if len(g.Players[target].equipment()) > 0 {
			spec.Options = append(spec.Options, "交出装备")
			spec.OptionCards["交出装备"] = 0
		}
		g.askPrompt(spec)
	case "anguo":
		p.UsedSkills = append(p.UsedSkills, id)
		metrics := []func(int) int{
			func(i int) int { return len(g.Players[i].Hand) },
			func(i int) int { return g.Players[i].HP },
			func(i int) int { return len(g.Players[i].equipment()) },
		}
		effects := []func(int){func(i int) { g.draw(i, 1) }, func(i int) { g.heal(i, 1) }, func(i int) { g.randomEquip(i) }}
		var first, second []int
		for i, metric := range metrics {
			lowest := g.livingTargets(func(j int) bool { return !g.hasOtherSeat(j, func(k int) bool { return metric(j) > metric(k) }) })
			if slices.Contains(lowest, target) {
				first = append(first, i)
			} else if slices.Contains(lowest, seat) {
				second = append(second, i)
			}
		}
		for _, i := range first {
			effects[i](target)
		}
		for _, i := range second {
			effects[i](seat)
		}
	case "huaiyi":
		p.UsedSkills = append(p.UsedSkills, id)
		g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Skill: id, Detail: "展示全部手牌"}, p.Hand...)
		var options []string
		for _, c := range p.Hand {
			color := g.colorOf(seat, c)
			if !slices.Contains(options, color) {
				options = append(options, color)
			}
		}
		if len(options) > 1 {
			g.askPrompt(promptSpec{Key: id, Name: "怀异", Text: "选择要弃置的一种颜色", Seat: seat, Source: seat, Options: options})
		}
	case "shifei":
		g.PendingShifeiUsed = true
		saved := g.currentSpec()
		g.draw(g.Turn, 1)
		targets := g.sanyaoTargets("hand")
		if len(targets) == 1 && targets[0] == g.Turn {
			g.record("「饰非」：当前回合角色手牌唯一最多，不能视为打出闪")
			return
		}
		g.PendingQueue = append([]pendingState{saved}, g.PendingQueue...)
		g.askPrompt(promptSpec{Key: id, Name: "饰非", Text: "选择手牌最多的一名角色，弃置其一张牌并视为打出闪", Seat: seat,
			Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: 1})
	}
}

func (g *room) playEnd2015(seat int) {
	if g.Players[seat].Counters["yanyu"] >= 2 && g.hasSkill(seat, "yanyu") {
		targets := g.livingTargets(func(i int) bool {
			return roleByID(g.Players[i].Role) != nil && roleByID(g.Players[i].Role).Gender == "male"
		})
		if len(targets) > 0 {
			g.startPromptChain([]promptSpec{{Key: "choose-draw", Tag: "yanyu", Name: "燕语", Text: "可令一名男性角色摸两张牌",
				Seat: seat, Source: seat, Eligible: targets, Amount: 2, MinTargets: 1, MaxTargets: 1, Skip: true}})
		}
	}
}

func (g *room) end2015(seat int) []promptSpec {
	var specs []promptSpec
	p := &g.Players[seat]
	if g.hasSkill(seat, "xingxue") {
		count := p.HP
		if p.Counters["xingxue-upgraded"] > 0 {
			count = p.MaxHP
		}
		targets := g.livingTargets(func(int) bool { return true })
		if count > 0 && len(targets) > 0 {
			specs = append(specs, promptSpec{Key: "xingxue", Name: "兴学", Text: "可令若干角色各摸一张牌再置一张牌于牌堆顶",
				Seat: seat, Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: min(count, len(targets)), Skip: true})
		}
	}
	for _, i := range g.livingTargets(func(i int) bool {
		return i != seat && g.hasSkill(i, "qiaoshi") && len(g.Players[i].Hand) == len(p.Hand)
	}) {
		specs = append(specs, promptSpec{Key: "qiaoshi", Name: "樵拾", Text: "你与当前角色手牌数相同，是否各摸一张牌", Seat: i, Source: i, Aim: seat, Skip: true})
	}
	return specs
}

func (g *room) qingxiOffer(source, target int) promptSpec {
	return promptSpec{Key: "qingxi", Name: "倾袭", Text: "可令目标弃置手牌并弃去你的武器，否则此伤害 +1",
		Seat: source, Source: source, Aim: target, Amount: g.Players[source].weaponRange(), Skip: true}
}

func (g *room) offerZuoding(seat int, action move, c card, payment []card, targets []int) bool {
	if g.Turn != seat || g.TablePhase != "play" || g.DamagePhase == g.PhaseNumber+1 || g.effectiveSuit(seat, c) != spade || len(targets) == 0 {
		return false
	}
	for _, owner := range g.livingTargets(func(i int) bool { return i != seat && g.hasSkill(i, "zuoding") }) {
		g.DeferredPlay = &cardUseChoice{Move: action, Card: c, Payment: slices.Clone(payment), Targets: slices.Clone(targets), Override: action.sourceOverride}
		g.askPrompt(promptSpec{Key: "zuoding", Name: "佐定", Text: "可令此黑桃牌的一个目标摸一张牌", Seat: owner, Source: seat,
			Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true})
		return true
	}
	return false
}

func init() {
	registerPrompt("zuoding", promptHandler{Resolve: func(g *room, a promptAnswer) {
		use := g.DeferredPlay
		g.DeferredPlay = nil
		if use == nil {
			return
		}
		if !a.Declined {
			g.announceSkill(a.Seat, "zuoding")
			g.draw(a.Targets[0], 1)
		}
		use.Move.adjustedTargets, use.Move.sourceOverride, use.Move.preUseChecked = use.Targets, use.Override, true
		if err := g.playEffectiveCard(a.Source, use.Move, use.Card, use.Payment); err != nil {
			g.record("佐定询问后此牌已无法使用：" + err.Error())
		}
	}})
	registerPrompt("huituo", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		target := a.Targets[0]
		g.announceSkill(a.Seat, "huituo")
		if c, ok := g.judge(target, "red"); ok {
			g.finishJudge(target, c)
			if g.isRed(target, c) {
				g.heal(target, 1)
			} else {
				g.draw(target, a.Amount)
			}
		}
	}})
	registerPrompt("qingxi", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		g.announceSkill(a.Seat, "qingxi")
		spec := promptSpec{Key: "qingxi-reply", Name: "倾袭", Text: fmt.Sprintf("可弃置 %d 张手牌并弃去来源武器，或令伤害 +1", a.Amount),
			Seat: a.Aim, Source: a.Seat, Aim: a.Aim, Options: []string{"增加伤害"}, OptionCards: map[string]int{"增加伤害": 0}}
		if len(g.Players[a.Aim].Hand) >= a.Amount {
			spec.Options = append(spec.Options, "弃置手牌")
			spec.OptionCards["弃置手牌"], spec.MaxCards = a.Amount, a.Amount
		}
		g.askPrompt(spec)
	}})
	registerPrompt("qingxi-reply", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Option == "弃置手牌" {
			g.takeSkillCards(a.Seat, a.Cards)
			if w := g.Players[a.Source].Weapon; w != nil {
				g.takeSkillCards(a.Source, []card{*w})
			}
		} else if !a.Declined {
			for i, next := range g.PendingQueue {
				if next.Kind == "damage-final" {
					g.PendingQueue[i].Damage++
					break
				}
			}
		}
	}})
	registerPrompt("choose-draw", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, a.Tag)
			g.draw(a.Targets[0], a.Amount)
		}
	}})
	registerPrompt("qiaoshi", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.alive(a.Aim) && len(g.Players[a.Seat].Hand) == len(g.Players[a.Aim].Hand) {
			g.announceSkill(a.Seat, "qiaoshi")
			g.draw(a.Aim, 1)
			g.draw(a.Seat, 1)
		}
	}})
	registerPrompt("wurong", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Source) {
			return
		}
		p := &g.Players[a.Source]
		i := slices.IndexFunc(p.Hand, func(c card) bool { return c.ID == a.CardID })
		if i < 0 {
			return
		}
		own, other := p.Hand[i], a.Cards[0]
		for j, c := range []card{own, other} {
			seat := []int{a.Source, a.Seat}[j]
			g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Skill: "wurong", Card: g.effectiveCard(seat, c).Kind,
				Suit: c.suit(), Rank: c.rank()})
		}
		slash, jink := isSlashKind(g.effectiveCard(a.Source, own).Kind), g.effectiveCard(a.Seat, other).Kind == "jink"
		if slash == jink {
			return
		}
		g.takeSkillCards(a.Source, []card{own})
		if slash {
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.damage(a.Source, a.Seat, 1, "skill")
		} else {
			g.setPending(pendingState{Kind: "area-pick", Source: a.Source, Target: a.Source, Aim: a.Seat, Declared: "wurong", AreaSeed: rand.Uint64()})
		}
	}})
	registerPrompt("yanzhu", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Option == "弃置一张牌" {
			g.takeSkillCards(a.Seat, a.Cards)
		} else if !a.Declined && g.alive(a.Aim) {
			gear := g.Players[a.Seat].equipment()
			for _, c := range gear {
				g.takeSlot(a.Seat, c)
			}
			g.receiveCards(a.Aim, gear...)
			g.receivedFrom(a.Aim, a.Seat, len(gear))
			g.Players[a.Aim].mark("xingxue-upgraded", 1)
			g.record("「宴诛」失去，兴学改为按体力上限选择")
		}
	}})
	registerPrompt("xingxue", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		g.announceSkill(a.Seat, "xingxue")
		for i := len(a.Targets) - 1; i >= 0; i-- {
			target := a.Targets[i]
			g.queuePrompt(promptSpec{Key: "xingxue-target", Name: "兴学", Seat: target, Source: a.Seat, Aim: target, Automatic: true})
		}
	}})
	registerPrompt("xingxue-target", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.alive(a.Seat) {
			g.draw(a.Seat, 1)
			if len(g.Players[a.Seat].Hand) > 0 {
				g.askPrompt(promptSpec{Key: "put-top", Name: "兴学", Text: "选择一张手牌置于牌堆顶", Seat: a.Seat, Source: a.Source, MinCards: 1, MaxCards: 1})
			}
		}
	}})
	registerPrompt("put-top", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			c := a.Cards[0]
			g.removeCard(a.Seat, c)
			g.Deck = append(g.Deck, c)
			g.onCardLost(a.Seat, c)
		}
	}})
	registerPrompt("huaiyi", promptHandler{Resolve: func(g *room, a promptAnswer) {
		cards := slices.Clone(g.Players[a.Seat].Hand)
		cards = slices.DeleteFunc(cards, func(c card) bool { return g.colorOf(a.Seat, c) != a.Option })
		g.takeSkillCards(a.Seat, cards)
		targets := g.livingTargets(func(i int) bool { return i != a.Seat && len(g.Players[i].Hand)+len(g.Players[i].equipment()) > 0 })
		if len(targets) > 0 && len(cards) > 0 {
			g.askPrompt(promptSpec{Key: "huaiyi-targets", Name: "怀异", Text: "选择要各获得一张牌的角色", Seat: a.Seat, Source: a.Seat,
				Eligible: targets, MinTargets: 1, MaxTargets: min(len(cards), len(targets)), Skip: true})
		}
	}})
	registerPrompt("huaiyi-targets", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		var steps []pendingState
		for _, i := range a.Targets {
			steps = append(steps, pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: i, Declared: "huaiyi", AreaSeed: rand.Uint64()})
		}
		if len(steps) >= 2 {
			steps = append(steps, pendingState{Kind: "skill-hp", Target: a.Seat, Damage: 1})
		}
		g.PendingQueue = append(steps, g.PendingQueue...)
	}})
	registerPrompt("jigong", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, "jigong")
			g.Players[a.Seat].mark("jigong", g.TurnNumber+1)
			g.draw(a.Seat, 2)
		}
	}})
	registerPrompt("shifei", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Targets[0], Declared: "shifei", AreaSeed: rand.Uint64()})
		}
	}})
}
