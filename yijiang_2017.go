package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

func (g *room) yijiang2017Actions(seat int, actions []skillAction) []skillAction {
	p := &g.Players[seat]
	if g.hasSkill(seat, "zhongjian") && len(p.Hand) > 0 &&
		p.Counters["zhongjian"] < 1+p.Counters["zhongjian-extra"] {
		a := actionFor("zhongjian", "", 1, "eligible")
		a.EligibleTargets = g.livingTargets(func(i int) bool { return i != seat && len(g.Players[i].Hand) > 0 })
		if len(a.EligibleTargets) > 0 {
			actions = append(actions, a)
		}
	}
	if len(p.Hand)+len(p.equipment()) > 0 && !slices.Contains(p.UsedSkills, "wengua") {
		a := actionFor("wengua", "", 1, "eligible")
		a.Equipment = true
		a.EligibleTargets = g.livingTargets(func(i int) bool { return g.hasSkill(i, "wengua") })
		if len(a.EligibleTargets) > 0 {
			actions = append(actions, a)
		}
	}
	return actions
}

func (g *room) yijiang2017Active(seat, target int, id string, selected []card) {
	p := &g.Players[seat]
	switch id {
	case "zhongjian":
		p.mark(id, p.Counters[id]+1)
		c := selected[0]
		g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: target, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: id})
		other := &g.Players[target]
		count := min(max(0, other.HP), len(other.Hand))
		colors, ranks := false, false
		for _, index := range rand.Perm(len(other.Hand))[:count] {
			shown := other.Hand[index]
			colors = colors || g.colorOf(seat, c) == g.colorOf(target, shown)
			ranks = ranks || c.rank() == shown.rank()
			g.recordCombat(combatEvent{Type: "reveal", Source: target, Target: seat, Card: shown.Kind, Suit: shown.suit(), Rank: shown.rank(), Skill: id})
		}
		if ranks {
			p.mark("zhongjian-extra", 1)
		}
		if colors {
			others := g.livingTargets(func(i int) bool { return i != seat && len(g.Players[i].Hand)+len(g.Players[i].equipment()) > 0 })
			spec := promptSpec{Key: id, Name: "忠鉴", Text: "颜色相同，摸一张牌或弃置另一名角色一张牌", Seat: seat, Source: seat,
				Options: []string{"摸牌"}, OptionTargets: map[string]int{"摸牌": 0}}
			if len(others) > 0 {
				spec.Options = append(spec.Options, "弃置一张牌")
				spec.OptionTargets["弃置一张牌"] = 1
				spec.Eligible, spec.MaxTargets = others, 1
			}
			g.askPrompt(spec)
		} else if !ranks {
			p.mark("zhongjian-limit", p.Counters["zhongjian-limit"]+1)
		}
	case "wengua":
		p.UsedSkills = append(p.UsedSkills, id)
		c := selected[0]
		if target != seat {
			g.removeCard(seat, c)
			g.receiveCards(target, c)
			g.onCardLost(seat, c)
			g.recordCombat(combatEvent{Type: "give", Source: seat, Target: target, Skill: id, Count: 1})
		}
		g.askPrompt(promptSpec{Key: id, Name: "问卦", Text: "可将此牌置于牌堆顶或牌堆底，并从另一端摸牌", Seat: target, Source: seat,
			CardID: c.ID, Pool: []card{c}, Options: []string{"置于牌堆顶", "置于牌堆底"}, Skip: true})
	}
}

func (g *room) drawOtherEnd(seat int, bottom bool) {
	if !bottom || len(g.Deck) == 0 {
		g.draw(seat, 1)
		return
	}
	c := g.Deck[0]
	g.Deck = g.Deck[1:]
	g.recordCombat(combatEvent{Type: "draw", Source: -1, Target: seat, Count: 1})
	g.receiveCards(seat, c)
}

func (g *room) end2017(seat int) []promptSpec {
	p := &g.Players[seat]
	other := g.livingTargets(func(i int) bool { return i != seat })
	var specs []promptSpec
	for _, rule := range []struct{ id, name, text string }{
		{"daiyan", "怠宴", "可令其他角色获得牌堆中一张红桃基本牌"},
		{"jiexun", "诫训", "可令一名其他角色按场上的方片数摸牌，再按已发动次数弃牌"},
	} {
		if len(other) > 0 && g.hasSkill(seat, rule.id) {
			specs = append(specs, promptSpec{Key: rule.id, Name: rule.name, Text: rule.text, Seat: seat, Source: seat,
				Eligible: other, MinTargets: 1, MaxTargets: 1, Skip: true})
		}
	}
	if g.hasSkill(seat, "huimin") {
		short := g.livingTargets(func(i int) bool { return len(g.Players[i].Hand) < g.Players[i].HP })
		if len(short) > 0 {
			specs = append(specs, promptSpec{Key: "huimin", Name: "惠民", Text: "可按手牌不足的角色数摸牌，并展示等量手牌供他们依次选择",
				Seat: seat, Source: seat, Eligible: short, Amount: len(short), Skip: true})
			p.HuiminTargets = short
		}
	}
	if role := roleByID(p.Role); role != nil && role.Gender == "male" && slices.ContainsFunc(g.Deck, func(c card) bool { return isSlashKind(c.Kind) }) {
		for _, i := range other {
			if g.hasSkill(i, "fuzhu") && len(g.Deck) <= g.Players[i].HP*10 {
				specs = append(specs, promptSpec{Key: "fuzhu", Name: "伏诛", Text: "可依次向当前角色使用牌堆内的杀，随后洗牌",
					Seat: i, Source: i, Aim: seat, Skip: true})
			}
		}
	}
	return specs
}

func (g *room) askHuiminPick(seat int) {
	p := &g.Players[seat]
	for len(p.HuiminTargets) > 0 && !g.alive(p.HuiminTargets[0]) {
		p.HuiminTargets = p.HuiminTargets[1:]
	}
	if len(p.HuiminTargets) == 0 || len(p.Huimin) == 0 {
		g.discardPublic(p.Huimin...)
		p.Huimin, p.HuiminTargets = nil, nil
		return
	}
	target := p.HuiminTargets[0]
	g.askPrompt(promptSpec{Key: "huimin-pick", Name: "惠民", Text: "请从展示区选择一张牌", Seat: target, Source: seat, Aim: target,
		Pool: p.Huimin, MinCards: 1, MaxCards: 1})
}

func (g *room) fuzhuNext(source, target, count int) {
	if !g.alive(target) || !g.alive(source) || count >= g.seatCount() {
		rand.Shuffle(len(g.Deck), func(i, j int) { g.Deck[i], g.Deck[j] = g.Deck[j], g.Deck[i] })
		return
	}
	pos := -1
	for i := len(g.Deck) - 1; i >= 0; i-- {
		if isSlashKind(g.Deck[i].Kind) {
			pos = i
			break
		}
	}
	if pos < 0 {
		rand.Shuffle(len(g.Deck), func(i, j int) { g.Deck[i], g.Deck[j] = g.Deck[j], g.Deck[i] })
		return
	}
	c := g.Deck[pos]
	g.Deck = slices.Delete(g.Deck, pos, pos+1)
	g.discardPublic(c)
	g.PendingQueue = append([]pendingState{{Kind: "fuzhu-next", Source: source, Target: target, Guard: count + 1}}, g.PendingQueue...)
	g.recordCombat(combatEvent{Source: source, Target: target, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: "fuzhu"})
	g.startAttack(source, target, &c)
}

func (g *room) queueStrings(seat, target int, fromHeal bool) {
	if g.anyDyingPlayer() {
		return
	}
	skillNames := []string{"qingxian", "jixian", "rouxian"}
	if fromHeal {
		skillNames = []string{"qingxian", "liexian", "hexian"}
	}
	for _, id := range skillNames {
		if !g.hasSkill(seat, id) {
			continue
		}
		spec := promptSpec{Key: "qingxian", Tag: id, Name: skillCatalog[id].Name, Text: "可令目标执行弦技效果", Seat: seat,
			Source: seat, Aim: target, Skip: true}
		if fromHeal {
			spec.Eligible = g.livingTargets(func(i int) bool { return i != seat })
			spec.MinTargets, spec.MaxTargets = 1, 1
			if len(spec.Eligible) == 0 {
				continue
			}
		} else if target == seat || !g.alive(target) {
			continue
		}
		switch id {
		case "qingxian":
			spec.Options = []string{"失去体力并装备", "回复体力并弃装备"}
		case "liexian", "jixian":
			spec.Options = []string{"失去体力并装备"}
		case "rouxian", "hexian":
			spec.Options = []string{"回复体力并弃装备"}
		}
		g.queuePrompt(spec)
	}
}

func (g *room) anyDyingPlayer() bool {
	for i := range g.seatCount() {
		p := &g.Players[i]
		if !p.Dead && p.HP <= 0 && len(p.Buqu) == 0 {
			return true
		}
	}
	return false
}

func (g *room) offerFumianTargets(seat int, action move, c card, payment []card, targets []int) bool {
	p := &g.Players[seat]
	n := p.Counters["fumian-targets"]
	if n == 0 || !g.hasSkill(seat, "fumian") || !g.isRed(seat, c) || !(isBasicKind(c.Kind) || isTrickKind(c.Kind)) {
		return false
	}
	use := &cardUseChoice{Move: action, Card: c, Payment: slices.Clone(payment), Targets: slices.Clone(targets)}
	use.Add = g.livingTargets(func(i int) bool {
		if i == seat || slices.Contains(targets, i) || p.SelfOnlyTurn == g.TurnNumber+1 {
			return false
		}
		switch c.Kind {
		case "peach":
			return g.Players[i].HP < g.Players[i].MaxHP
		case "ex_nihilo", "analeptic":
			return true
		case "snatch":
			return !g.hasSkill(i, "qianxun") && g.areaCardCount(i) > 0
		}
		if isSlashKind(c.Kind) {
			return !g.slashProhibited(seat, i) && (!g.hasSkill(i, "kongcheng") || len(g.Players[i].Hand) > 0)
		}
		resolved, err := g.cardTarget(seat, c, i)
		return err == nil && resolved == i
	})
	if len(use.Add) == 0 {
		return false
	}
	g.DeferredPlay = use
	g.askPrompt(promptSpec{Key: "fumian-target", Name: "福绵", Text: "可为此牌无距离限制地增加目标", Seat: seat, Source: seat,
		Eligible: use.Add, MinTargets: 1, MaxTargets: min(n, len(use.Add)), Skip: true})
	return true
}

func (g *room) askTongboGive(seat int) {
	p := &g.Players[seat]
	targets := g.livingTargets(func(i int) bool { return i != seat })
	if len(p.Shu) > 0 && len(targets) > 0 {
		g.askPrompt(promptSpec{Key: "tongbo-give", Name: "通博", Text: "将任意张书交给一名其他角色，直至分完",
			Seat: seat, Source: seat, Pool: p.Shu, MinCards: 1, MaxCards: len(p.Shu), Eligible: targets, MinTargets: 1, MaxTargets: 1})
	}
}

func (g *room) isClub(seat int, c card) bool {
	return g.effectiveSuit(seat, c) == club
}

func (g *room) offerSlashJudgment(step pendingState) bool {
	source, target := step.Source, step.Target
	for _, seat := range []int{source, target} {
		if !g.hasSkill(seat, "zhuandui") || len(g.Players[source].Hand) == 0 || len(g.Players[target].Hand) == 0 {
			continue
		}
		opponent, tag := target, "zhuandui-hit"
		if seat == target {
			opponent, tag = source, "zhuandui-block"
		}
		step.Prompted = true
		g.PendingQueue = append([]pendingState{step}, g.PendingQueue...)
		g.askPrompt(promptSpec{Key: "zhuandui", Tag: tag, Name: "专对", Text: "是否与另一方拼点", Seat: seat, Source: source, Aim: opponent, Skip: true})
		return true
	}
	if !g.hasSkill(target, "shouxi") {
		return false
	}
	var names []string
	for _, kind := range append(allDeclarations(), "indulgence", "supply_shortage", "lightning") {
		if g.Players[target].Counters["shouxi:"+cardNameKey(kind)] == 0 {
			names = append(names, cardByID(kind).Name)
		}
	}
	if len(names) == 0 {
		return false
	}
	step.Prompted = true
	g.PendingQueue = append([]pendingState{step}, g.PendingQueue...)
	g.askPrompt(promptSpec{Key: "shouxi", Name: "守玺", Text: "可声明一种此前未声明过的非装备牌", Seat: target, Source: source, Aim: target,
		Options: names, Skip: true})
	return true
}

func (g *room) findTrickPayment(id int) (*pendingState, int) {
	for i := range g.PendingQueue {
		step := &g.PendingQueue[i]
		if step.Kind != finishTrickStep {
			continue
		}
		if index := slices.IndexFunc(step.PlayedCards, func(c card) bool { return c.ID == id }); index >= 0 {
			return step, index
		}
	}
	return nil, -1
}

func (g *room) funanOffer(source, respondent int, used *card, response card) bool {
	if !g.alive(source) || source == respondent || !g.hasSkill(source, "funan") ||
		!slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == response.ID }) {
		return false
	}
	spec := promptSpec{Key: "funan", Name: "复难", Text: "是否发动复难交换本次用牌与响应牌", Seat: source, Source: source, Aim: respondent,
		CardID: response.ID, Skip: true}
	if g.Players[source].Counters["funan-upgraded"] == 0 {
		if used == nil {
			return false
		}
		var material []card
		if used.Material != nil {
			material = *used.Material
		} else if used.ID > 0 {
			material = []card{used.physical()}
		}
		for _, c := range material {
			step, _ := g.findTrickPayment(c.ID)
			if step != nil || slices.ContainsFunc(g.Discard, func(d card) bool { return c.ID == d.ID }) {
				spec.Pool = append(spec.Pool, c)
			}
		}
		if len(spec.Pool) == 0 {
			return false
		}
	}
	g.queuePrompt(spec)
	return true
}

func init() {
	registerPrompt("jianzheng", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		c := a.Cards[0]
		g.removeCard(a.Seat, c)
		g.Deck = append(g.Deck, c)
		g.onCardLost(a.Seat, c)
		g.announceSkill(a.Seat, "jianzheng")
		var redirected *pendingState
		g.PendingQueue = slices.DeleteFunc(g.PendingQueue, func(next pendingState) bool {
			if next.Kind != "slash-target" || next.Card == nil || next.Card.UseID != a.CardID {
				return false
			}
			if redirected == nil {
				next.Target, next.Aim = a.Seat, a.Seat
				redirected = &next
			}
			return true
		})
		if redirected != nil && a.Tag != "black" {
			g.PendingQueue = append([]pendingState{*redirected}, g.PendingQueue...)
			g.recordCombat(combatEvent{Type: "effect", Source: a.Source, Target: a.Seat, Card: redirected.Card.Kind, Skill: "jianzheng"}, *redirected.Card)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		if s.Tag != "black" && g.Players[s.Seat].HP < 3 {
			return promptAnswer{Declined: true}.base(s), true
		}
		return promptAnswer{}, false
	}})
	registerPrompt("zhuandui", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, "zhuandui")
			g.startPindian(a.Tag, a.Seat, a.Aim)
		}
	}})
	registerPindian("zhuandui-hit", func(g *room, _, target int, _, _ card, win bool) {
		if !win {
			return
		}
		if i := slices.IndexFunc(g.PendingQueue, func(next pendingState) bool { return next.Kind == "slash-target" && next.Target == target }); i >= 0 {
			step := &g.PendingQueue[i]
			c := card{Kind: "slash"}
			if step.Card != nil {
				c = *step.Card
			}
			c.UseFlags |= benxiCannotCancel
			step.Card = &c
		}
	})
	registerPindian("zhuandui-block", func(g *room, source, _ int, _, _ card, win bool) {
		if win {
			if i := slices.IndexFunc(g.PendingQueue, func(next pendingState) bool { return next.Kind == "slash-target" && next.Target == source }); i >= 0 {
				g.PendingQueue = slices.Delete(g.PendingQueue, i, i+1)
			}
		}
	})
	registerPrompt("shouxi", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		var kind string
		for _, candidate := range append(allDeclarations(), "indulgence", "supply_shortage", "lightning") {
			if cardByID(candidate).Name == a.Option {
				kind = cardNameKey(candidate)
				break
			}
		}
		if kind == "" {
			return
		}
		g.Players[a.Seat].mark("shouxi:"+kind, 1)
		g.announceSkill(a.Seat, "shouxi")
		g.record("「守玺」声明【" + a.Option + "】")
		ids := skillCardIDs(g.Players[a.Source].Hand, func(c card) bool { return cardNameKey(g.effectiveCard(a.Source, c).Kind) == kind })
		spec := promptSpec{Key: "shouxi-reply", Name: "守玺", Text: "弃置声明牌并获得曹节一张牌，或令此杀对曹节无效",
			Seat: a.Source, Source: a.Seat, Aim: a.Seat, Options: []string{"令杀无效"}}
		if len(ids) > 0 {
			spec.Options = append(spec.Options, "弃置声明牌")
			spec.AllowedCards, spec.MaxCards = ids, 1
			spec.OptionCards = map[string]int{"令杀无效": 0, "弃置声明牌": 1}
		}
		g.askPrompt(spec)
	}})
	registerPrompt("shouxi-reply", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		if a.Option == "弃置声明牌" {
			g.takeSkillCards(a.Seat, a.Cards)
			if len(g.Players[a.Aim].Hand)+len(g.Players[a.Aim].equipment()) > 0 {
				g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Aim, Declared: "shouxi", AreaSeed: rand.Uint64()})
			}
		} else if i := slices.IndexFunc(g.PendingQueue, func(next pendingState) bool { return next.Kind == "slash-target" && next.Target == a.Aim }); i >= 0 {
			g.PendingQueue = slices.Delete(g.PendingQueue, i, i+1)
			g.recordCombat(combatEvent{Type: "blocked", Source: a.Seat, Target: a.Aim, Card: "slash", Skill: "shouxi"})
		}
	}})
	registerPrompt("funan", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		i := slices.IndexFunc(g.Discard, func(c card) bool { return c.ID == a.CardID })
		if i < 0 {
			return
		}
		if g.Players[a.Seat].Counters["funan-upgraded"] == 0 {
			if !g.alive(a.Aim) || len(a.Pool) == 0 {
				return
			}
			for _, c := range a.Pool {
				if step, index := g.findTrickPayment(c.ID); step != nil {
					step.PlayedCards = slices.Delete(step.PlayedCards, index, index+1)
				} else if !g.removeDiscard(c) {
					continue
				}
				g.receiveCards(a.Aim, c)
				g.Players[a.Aim].mark(fmt.Sprintf("funan:%d", c.ID), g.TurnNumber+1)
			}
		}
		i = slices.IndexFunc(g.Discard, func(c card) bool { return c.ID == a.CardID })
		if i >= 0 {
			c := g.Discard[i]
			g.removeDiscard(c)
			g.receiveCards(a.Seat, c)
			g.announceSkill(a.Seat, "funan")
		}
	}})
}

func init() {
	registerPrompt("zhongjian", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if len(a.Targets) > 0 {
			g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Targets[0], Declared: a.Key, AreaSeed: rand.Uint64()})
		} else if !a.Declined {
			g.draw(a.Seat, 1)
		}
	}})
	registerPrompt("caishi", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		p := &g.Players[a.Seat]
		g.announceSkill(a.Seat, "caishi")
		if a.Option == "回复体力" {
			p.mark("caishi-self", g.TurnNumber+1)
			g.heal(a.Seat, 1)
		} else {
			p.mark("caishi-limit", 1)
		}
	}})
	registerPrompt("fumian", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		p := &g.Players[a.Seat]
		mode, count := 1, 1
		if a.Option == "额外目标" {
			mode = 2
		}
		if last := p.Counters["fumian-last"]; last != 0 && last != mode {
			count++
		}
		p.mark("fumian-last", mode)
		if mode == 1 {
			p.mark("fumian-draw", count)
		} else {
			p.mark("fumian-targets", count)
		}
		g.announceSkill(a.Seat, "fumian")
	}})
	registerPrompt("fumian-target", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.DeferredPlay != nil {
			g.DeferredPlay.Targets = append(g.DeferredPlay.Targets, a.Targets...)
			g.Players[a.Seat].mark("fumian-targets", 0)
		}
		g.resumeChangedPlay(a.Seat)
	}})
	registerPrompt("daiyan", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		target, p := a.Targets[0], &g.Players[a.Seat]
		g.announceSkill(a.Seat, "daiyan")
		if i := slices.IndexFunc(g.Deck, func(c card) bool { return c.suit() == heart && isBasicKind(c.Kind) }); i >= 0 {
			c := g.Deck[i]
			g.Deck = slices.Delete(g.Deck, i, i+1)
			g.receiveCards(target, c)
			g.recordCombat(combatEvent{Type: "give", Source: -1, Target: target, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: a.Key})
		}
		lastTarget, lastTurn := p.Counters["daiyan-target"], p.Counters["daiyan-turn"]
		p.mark("daiyan-target", target+1)
		p.mark("daiyan-turn", p.Counters["own-turns"])
		if lastTarget == target+1 && lastTurn+1 == p.Counters["own-turns"] {
			g.loseHP(target, 1)
		}
	}})
	registerPrompt("wengua", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.removeCard(a.Seat, a.Pool[0]) {
			return
		}
		c := a.Pool[0]
		g.onCardLost(a.Seat, c)
		top := a.Option == "置于牌堆顶"
		if top {
			g.Deck = append(g.Deck, c)
		} else {
			g.Deck = slices.Insert(g.Deck, 0, c)
		}
		g.drawOtherEnd(a.Seat, top)
		if a.Source != a.Seat && g.alive(a.Source) {
			g.drawOtherEnd(a.Source, top)
		}
	}})
	registerPrompt("fuzhu", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, "fuzhu")
			g.fuzhuNext(a.Seat, a.Aim, 0)
		}
	}})
	registerPrompt("huimin", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			g.Players[a.Seat].HuiminTargets = nil
			return
		}
		g.announceSkill(a.Seat, "huimin")
		g.draw(a.Seat, a.Amount)
		p := &g.Players[a.Seat]
		count := min(a.Amount, len(p.Hand))
		if count > 0 {
			g.askPrompt(promptSpec{Key: "huimin-show", Name: "惠民", Text: "选择展示的手牌和第一名选牌者", Seat: a.Seat, Source: a.Seat,
				Eligible: p.HuiminTargets, MinCards: count, MaxCards: count, MinTargets: 1, MaxTargets: 1})
		}
	}})
	registerPrompt("huimin-show", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		p := &g.Players[a.Seat]
		p.Hand = slices.DeleteFunc(p.Hand, func(c card) bool { return slices.Contains(a.Cards, c) })
		g.afterHandLost(a.Seat)
		p.Huimin = slices.Clone(a.Cards)
		var seats []int
		for current, i := a.Targets[0], 0; i < g.seatCount(); current, i = g.nextSeat(current), i+1 {
			if slices.Contains(p.HuiminTargets, current) {
				seats = append(seats, current)
			}
		}
		p.HuiminTargets = seats
		for _, c := range p.Huimin {
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: "huimin"})
		}
		g.askHuiminPick(a.Seat)
	}})
	registerPrompt("huimin-pick", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Source]
		p.HuiminTargets = p.HuiminTargets[1:]
		if !a.Declined {
			p.Huimin = slices.DeleteFunc(p.Huimin, func(c card) bool { return c.ID == a.Cards[0].ID })
			g.receiveCards(a.Seat, a.Cards[0])
		}
		g.askHuiminPick(a.Source)
	}})
	registerPrompt("qingxian", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		target := a.Aim
		if len(a.Targets) > 0 {
			target = a.Targets[0]
		}
		if !g.alive(target) {
			return
		}
		g.announceSkill(a.Seat, a.Tag)
		if a.Option == "失去体力并装备" {
			g.queuePrompt(promptSpec{Key: "qingxian-equip", Seat: target, Source: a.Seat, Tag: a.Tag, Automatic: true})
			g.loseHP(target, 1)
		} else {
			g.heal(target, 1)
			if gear := g.Players[target].equipment(); len(gear) > 0 {
				g.askPrompt(promptSpec{Key: "qingxian-discard", Name: skillCatalog[a.Tag].Name, Tag: a.Tag, Text: "选择一张已经装备的牌弃置",
					Seat: target, Source: a.Seat, AllowedCards: skillCardIDs(gear, func(card) bool { return true }), Equipment: true, MinCards: 1, MaxCards: 1})
			}
		}
	}})
	registerPrompt("qingxian-equip", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			if c, ok := g.randomEquip(a.Seat); ok && a.Tag == "qingxian" && g.isClub(a.Seat, c) && g.alive(a.Source) {
				g.draw(a.Source, 1)
			}
		}
	}})
	registerPrompt("qingxian-discard", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.takeSkillCards(a.Seat, a.Cards)
			if a.Tag == "qingxian" && g.isClub(a.Seat, a.Cards[0]) && g.alive(a.Source) {
				g.draw(a.Source, 1)
			}
		}
	}})
	registerPrompt("juexiang", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			p := &g.Players[a.Targets[0]]
			ids := []string{"jixian", "liexian", "rouxian", "hexian"}
			id := ids[rand.IntN(len(ids))]
			if !slices.Contains(p.AcquiredSkills, id) {
				p.AcquiredSkills = append(p.AcquiredSkills, id)
			}
			p.mark("juexiang-shield", 1)
			g.announceSkill(a.Seat, "juexiang")
			g.record(p.Name + " 获得「" + skillCatalog[id].Name + "」")
		}
	}})
	registerPrompt("jiexun", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		target, diamonds := a.Targets[0], 0
		p := &g.Players[a.Seat]
		count := p.Counters["jiexun"]
		p.mark("jiexun", count+1)
		for i := range g.seatCount() {
			for _, c := range append(g.Players[i].equipment(), g.Players[i].Delayed...) {
				if c.suit() == diamond {
					diamonds++
				}
			}
		}
		g.announceSkill(a.Seat, "jiexun")
		g.draw(target, diamonds)
		n := min(count, len(g.Players[target].Hand)+len(g.Players[target].equipment()))
		if n > 0 {
			g.askPrompt(promptSpec{Key: "jiexun-discard", Name: "诫训", Text: "请按诫训已发动次数弃牌", Seat: target, Source: a.Seat,
				Equipment: true, MinCards: n, MaxCards: n})
		}
	}})
	registerPrompt("jiexun-discard", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			had := len(g.Players[a.Seat].Hand) + len(g.Players[a.Seat].equipment())
			g.takeSkillCards(a.Seat, a.Cards)
			if len(a.Cards) == had {
				g.Players[a.Source].mark("funan-upgraded", 1)
			}
		}
	}})
	registerPrompt("bizhuan", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		if !a.Declined && len(p.Shu) < 4 {
			if c, ok := g.takeTop(); ok {
				p.Shu = append(p.Shu, c)
				g.announceSkill(a.Seat, "bizhuan")
			}
		}
	}})
	registerPrompt("tongbo", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			p := &g.Players[a.Seat]
			p.TongboCost = slices.Clone(a.Cards)
			g.askPrompt(promptSpec{Key: "tongbo-replace", Name: "通博", Text: "选择等量的书替换", Seat: a.Seat, Source: a.Seat,
				Pool: p.Shu, MinCards: len(a.Cards), MaxCards: len(a.Cards)})
		}
	}})
	registerPrompt("tongbo-replace", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		if !a.Declined {
			for _, c := range p.TongboCost {
				g.removeCard(a.Seat, c)
				g.onCardLost(a.Seat, c)
			}
			p.Shu = slices.DeleteFunc(p.Shu, func(c card) bool { return slices.Contains(a.Cards, c) })
			p.Shu = append(p.Shu, p.TongboCost...)
			g.receiveCards(a.Seat, a.Cards...)
			g.announceSkill(a.Seat, "tongbo")
			suits := map[string]bool{}
			for _, c := range p.Shu {
				suits[c.suit()] = true
			}
			if len(suits) == 4 {
				g.askTongboGive(a.Seat)
			}
		}
		p.TongboCost = nil
	}})
	registerPrompt("tongbo-give", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			p := &g.Players[a.Seat]
			target := a.Targets[0]
			p.Shu = slices.DeleteFunc(p.Shu, func(c card) bool { return slices.Contains(a.Cards, c) })
			g.receiveCards(target, a.Cards...)
			g.receivedFrom(target, a.Seat, len(a.Cards))
			g.askTongboGive(a.Seat)
		}
	}})
}
