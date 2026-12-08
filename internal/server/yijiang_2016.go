package server

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
)

func (g *room) yijiang2016Actions(seat int, actions []skillAction) []skillAction {
	p := &g.Players[seat]
	used := func(id string) bool { return slices.Contains(p.UsedSkills, id) }
	if g.hasSkill(seat, "taoluan") && p.Counters["taoluan-failed"] != g.TurnNumber+1 &&
		len(p.Hand)+len(p.equipment()) > 0 && !g.isDyingWindow() {
		var kinds []string
		for _, kind := range allDeclarations() {
			if p.Counters["taoluan:"+cardNameKey(kind)] == 0 {
				kinds = append(kinds, kind)
			}
		}
		actions = g.declarations(seat, actions, "taoluan", kinds, nil, true)
	}
	if g.hasSkill(seat, "jiaozhao") && p.JiaozhaoKind != "" && p.JiaozhaoKind != "ex_nihilo" &&
		slices.ContainsFunc(p.Hand, func(c card) bool { return c.ID == p.JiaozhaoCard }) &&
		(!g.Pending || g.PendingKind != "dying" || g.PendingAim != seat) {
		for _, a := range g.declarations(seat, nil, "jiaozhao-use", []string{p.JiaozhaoKind}, []int{p.JiaozhaoCard}, false) {
			if g.Pending || a.Aim != "" || !isBasicKind(p.JiaozhaoKind) {
				actions = append(actions, a)
			}
		}
	}
	if g.Pending {
		return actions
	}
	if g.hasSkill(seat, "jiaozhao") && len(p.Hand) > 0 && !used("jiaozhao") {
		a := actionFor("jiaozhao", "", 1, "eligible")
		if p.Counters["jiaozhao-level"] >= 2 {
			a.EligibleTargets = []int{seat}
		} else {
			nearest := seatLimit + 1
			for _, i := range g.livingTargets(func(i int) bool { return i != seat }) {
				nearest = min(nearest, g.distance(seat, i))
			}
			a.EligibleTargets = g.livingTargets(func(i int) bool { return i != seat && g.distance(seat, i) == nearest })
		}
		if len(a.EligibleTargets) > 0 {
			actions = append(actions, a)
		}
	}
	for _, id := range []string{"duliang", "kuangbi", "zhige", "jishe", "jiyu"} {
		if !g.hasSkill(seat, id) || used(id) {
			continue
		}
		a := actionFor(id, "", 0, "eligible")
		switch id {
		case "duliang", "kuangbi":
			a.EligibleTargets = g.livingTargets(func(i int) bool {
				other := &g.Players[i]
				return i != seat && (len(other.Hand) > 0 || id == "kuangbi" && len(other.equipment()) > 0)
			})
		case "zhige":
			if len(p.Hand) > p.HP {
				a.EligibleTargets = g.livingTargets(func(i int) bool { return i != seat && g.distance(i, seat) <= g.attackRange(i) })
			}
		case "jishe":
			if g.handLimitFor(seat) > 0 && len(g.Deck)+len(g.Discard) > 0 {
				a.Aim = ""
				actions = append(actions, a)
			}
			continue
		case "jiyu":
			if slices.ContainsFunc(p.Hand, func(c card) bool { return g.canPlay(seat, c) }) {
				a.EligibleTargets = g.livingTargets(func(i int) bool {
					return len(g.Players[i].Hand) > 0 && !used("jiyu:"+strconv.Itoa(i))
				})
			}
		}
		if len(a.EligibleTargets) > 0 {
			actions = append(actions, a)
		}
	}
	return actions
}

func allDeclarations() []string {
	return append(append(slices.Clone(basicDeclarations), "nullification"), qiceTricks...)
}

func (g *room) isDyingWindow() bool {
	if g.Pending && (g.PendingKind == "dying" || g.Prompt != nil && g.Prompt.Tag == "dying") {
		return true
	}
	return slices.ContainsFunc(g.PendingQueue, func(next pendingState) bool { return next.Kind == "dying" || next.Kind == "dying-rescue" })
}

func (g *room) yijiang2016Active(seat, target int, id string, selected []card) {
	p := &g.Players[seat]
	switch id {
	case "jiaozhao":
		p.UsedSkills = append(p.UsedSkills, id)
		c := selected[0]
		g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: target, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: id})
		kinds := basicDeclarations
		if p.Counters["jiaozhao-level"] > 0 {
			kinds = allDeclarations()
		}
		var options []string
		for _, kind := range kinds {
			options = append(options, cardByID(kind).Name)
		}
		g.askPrompt(promptSpec{Key: id, Name: "矫诏", Text: "为展示牌选择声明的牌名",
			Seat: target, Source: seat, CardID: c.ID, Options: options})
	case "duliang":
		p.UsedSkills = append(p.UsedSkills, id)
		g.setPending(pendingState{Kind: "area-pick", Source: seat, Target: seat, Aim: target,
			Declared: id, AreaSeed: rand.Uint64()})
	case "kuangbi":
		p.UsedSkills = append(p.UsedSkills, id)
		count := min(3, len(g.Players[target].Hand)+len(g.Players[target].equipment()))
		g.askPrompt(promptSpec{Key: id, Name: "匡弼", Text: "选择至多三张牌放在孙登武将牌上", Seat: target, Source: seat,
			Aim: seat, Equipment: true, MinCards: 1, MaxCards: count})
	case "zhige":
		p.UsedSkills = append(p.UsedSkills, id)
		other := &g.Players[target]
		opts := make([]string, 0, 2)
		ids := skillCardIDs(other.Hand, func(c card) bool { return isSlashKind(g.effectiveCard(target, c).Kind) })
		targets := g.collateralVictims(target)
		if len(ids) > 0 && len(targets) > 0 && !other.NoSlash {
			opts = append(opts, "使用杀")
		}
		if len(other.equipment()) > 0 {
			opts = append(opts, "交出装备")
		}
		if len(opts) > 0 {
			g.askPrompt(promptSpec{Key: "zhige", Name: "止戈", Text: "请选择使用杀，或交出一张已经装备的牌",
				Seat: target, Source: seat, Aim: seat, Options: opts})
		}
	case "jishe":
		p.mark(id, p.Counters[id]+1)
		g.draw(seat, 1)
	case "jiyu":
		p.UsedSkills = append(p.UsedSkills, "jiyu:"+strconv.Itoa(target))
		g.askPrompt(promptSpec{Key: id, Name: "讥谀", Text: "弃置一张手牌", Seat: target, Source: seat,
			MinCards: 1, MaxCards: 1})
	}
}

func (g *room) end2016(seat int) []promptSpec {
	var specs []promptSpec
	p := &g.Players[seat]
	if g.hasSkill(seat, "jishe") && len(p.Hand) == 0 && p.HP > 0 {
		targets := g.livingTargets(func(i int) bool { return !g.Players[i].Chained })
		if len(targets) > 0 {
			specs = append(specs, promptSpec{Key: "jishe-end", Name: "极奢", Text: "可选择至多等同你体力值的角色进入连环",
				Seat: seat, Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: min(p.HP, len(targets)), Skip: true})
		}
	}
	if g.hasSkill(seat, "guizao") && len(g.TurnDiscards) >= 2 {
		suits := map[string]bool{}
		for _, c := range g.TurnDiscards {
			suits[g.effectiveSuit(seat, c)] = true
		}
		if len(suits) == len(g.TurnDiscards) {
			opts := []string{"摸牌"}
			if p.HP < p.MaxHP {
				opts = append(opts, "回复体力")
			}
			specs = append(specs, promptSpec{Key: "guizao", Name: "瑰藻", Text: "可摸一张牌或回复一点体力",
				Seat: seat, Source: seat, Options: opts, Skip: true})
		}
	}
	return specs
}

func (g *room) queueTaoluan(seat int, kind string) {
	p := &g.Players[seat]
	p.mark("taoluan:"+cardNameKey(kind), 1)
	targets := g.livingTargets(func(i int) bool { return i != seat })
	if len(targets) > 0 {
		g.queuePrompt(promptSpec{Key: "taoluan", Name: "滔乱", Text: "选择一名角色交出异类别牌，否则你失去一点体力",
			Seat: seat, Source: seat, CardKind: kind, Eligible: targets, MinTargets: 1, MaxTargets: 1})
	}
}

func init() {
	registerPrompt("jiaozhao", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		for _, kind := range allDeclarations() {
			if cardByID(kind).Name == a.Option {
				p := &g.Players[a.Source]
				p.JiaozhaoCard, p.JiaozhaoKind = a.CardID, kind
				g.record(fmt.Sprintf("%s 为「矫诏」声明【%s】", g.battleLogName(a.Seat), a.Option))
				break
			}
		}
	}})
	registerPrompt("danxin", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		g.announceSkill(a.Seat, "danxin")
		p := &g.Players[a.Seat]
		if a.Option == "升级矫诏" {
			p.mark("jiaozhao-level", min(2, p.Counters["jiaozhao-level"]+1))
		} else {
			g.draw(a.Seat, 1)
		}
	}})
	registerPrompt("duliang", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		p := &g.Players[a.Aim]
		if a.Option == "下回合多摸一张" {
			p.mark("duliang", p.Counters["duliang"]+1)
			return
		}
		var cards []card
		for range 2 {
			if c, ok := g.takeTop(); ok {
				cards = append(cards, c)
			}
		}
		if len(cards) > 0 {
			g.askPrompt(promptSpec{Key: "duliang-look", Name: "督粮", Text: "查看两张牌，获得其中的基本牌", Seat: a.Aim,
				Source: a.Seat, Pool: cards, PoolOwned: true})
		}
	}})
	registerPrompt("duliang-look", promptHandler{Resolve: func(g *room, a promptAnswer) {
		for i := len(a.Pool) - 1; i >= 0; i-- {
			if c := a.Pool[i]; isBasicKind(c.Kind) && !a.Declined {
				g.receiveCards(a.Seat, c)
			} else {
				g.Deck = append(g.Deck, c)
			}
		}
	}})
	registerPrompt("kuangbi", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		for _, c := range a.Cards {
			g.removeCard(a.Seat, c)
			g.onCardLost(a.Seat, c)
		}
		p := &g.Players[a.Aim]
		p.Kuangbi = append(p.Kuangbi, a.Cards...)
		p.mark("kuangbi-owner", a.Seat+1)
		g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Skill: "kuangbi", Count: len(a.Cards)})
	}})
	registerPrompt("zhige", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		other := &g.Players[a.Seat]
		if a.Option == "交出装备" {
			ids := skillCardIDs(other.equipment(), func(card) bool { return true })
			g.askPrompt(promptSpec{Key: "give-card", Name: "止戈", Text: "将一张已经装备的牌交给对方", Seat: a.Seat,
				Source: a.Source, Aim: a.Aim, AllowedCards: ids, MinCards: 1, MaxCards: 1, Equipment: true})
			return
		}
		ids := skillCardIDs(other.Hand, func(c card) bool { return isSlashKind(g.effectiveCard(a.Seat, c).Kind) })
		g.askPrompt(promptSpec{Key: "forced-card-slash", Name: "止戈", Text: "选择一张杀与攻击目标", Seat: a.Seat, Source: a.Source, Tag: "zhige",
			AllowedCards: ids, Eligible: g.collateralVictims(a.Seat), MinCards: 1, MaxCards: 1, MinTargets: 1, MaxTargets: 1})
	}})
	registerPrompt("forced-card-slash", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			raw := a.Cards[0]
			c := g.effectiveCard(a.Seat, raw)
			g.removeCard(a.Seat, raw)
			g.discardPublic(raw)
			g.onCardLost(a.Seat, raw)
			g.recordCombat(combatEvent{Source: a.Seat, Target: a.Targets[0], Skill: a.Tag, Card: c.Kind, Suit: c.suit(), Rank: c.rank()}, raw)
			g.startAttack(a.Seat, a.Targets[0], &c)
		}
	}})
	registerPrompt("jishe-end", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, "jishe")
			for _, i := range a.Targets {
				g.setChained(i, true)
				g.recordCombat(combatEvent{Type: "effect", Source: a.Seat, Target: i, Skill: "jishe", Detail: "进入连环"})
			}
		}
	}})
	registerPrompt("guizao", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, "guizao")
			if a.Option == "回复体力" {
				g.heal(a.Seat, 1)
			} else {
				g.draw(a.Seat, 1)
			}
		}
	}})
	registerPrompt("jiyu", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		c := a.Cards[0]
		suit := g.effectiveSuit(a.Seat, c)
		g.takeSkillCards(a.Seat, a.Cards)
		g.Players[a.Source].mark("jiyu:"+suit, g.TurnNumber+1)
		if suit == spade {
			g.queuePrompt(promptSpec{Key: "skill-flip", Name: "讥谀", Seat: a.Source, Source: a.Source, Automatic: true})
			g.loseHP(a.Seat, 1)
		}
	}})
	registerPrompt("skill-flip", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.flip(a.Seat)
		}
	}})
	registerPrompt("huisheng", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		g.announceSkill(a.Seat, "huisheng")
		opts := []string{"获得一张并防止伤害"}
		if len(g.Players[a.Aim].Hand)+len(g.Players[a.Aim].equipment()) >= len(a.Cards) {
			opts = append(opts, "弃置等量牌")
		}
		g.askPrompt(promptSpec{Key: "huisheng-reply", Name: "贿生", Text: "请选择获得一张牌，或弃置等量的牌",
			Seat: a.Aim, Source: a.Seat, Aim: a.Seat, Amount: len(a.Cards), Pool: a.Cards, Options: opts})
	}})
	registerPrompt("huisheng-reply", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		if a.Option == "弃置等量牌" {
			g.askPrompt(promptSpec{Key: "skill-discard", Tag: "huisheng", Name: "贿生", Text: "请弃置等量牌",
				Seat: a.Seat, Source: a.Source, Equipment: true, MinCards: a.Amount, MaxCards: a.Amount})
		} else {
			g.askPrompt(promptSpec{Key: "huisheng-gain", Name: "贿生", Text: "选择要获得的一张牌",
				Seat: a.Seat, Source: a.Source, Pool: a.Pool, MinCards: 1, MaxCards: 1})
		}
	}})
	registerPrompt("huisheng-gain", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		if g.removeCard(a.Source, a.Cards[0]) {
			g.receiveCards(a.Seat, a.Cards[0])
			g.onCardLost(a.Source, a.Cards[0])
			g.Players[a.Source].mark("huisheng:"+strconv.Itoa(a.Seat), 1)
			if i := slices.IndexFunc(g.PendingQueue, func(next pendingState) bool { return next.Kind == "damage-final" }); i >= 0 {
				g.PendingQueue = g.PendingQueue[i+1:]
			}
			g.recordCombat(combatEvent{Type: "blocked", Source: a.Seat, Target: a.Source, Detail: "贿生防止伤害"})
		}
	}})
	registerPrompt("taoluan", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		target := a.Targets[0]
		ids := skillCardIDs(g.Players[target].handAndGear(), func(c card) bool { return cardType(c.Kind) != cardType(a.CardKind) })
		spec := promptSpec{Key: "taoluan-reply", Name: "滔乱", Text: "可交给张让一张类别不同的牌，否则张让失去一点体力",
			Seat: target, Source: a.Seat, Aim: a.Seat, Options: []string{"拒绝交牌"}}
		if len(ids) > 0 {
			spec.Options = append(spec.Options, "交牌")
			spec.AllowedCards, spec.MaxCards, spec.Equipment = ids, 1, true
			spec.OptionCards = map[string]int{"交牌": 1, "拒绝交牌": 0}
		}
		g.askPrompt(spec)
	}})
	registerPrompt("taoluan-reply", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		if a.Option == "交牌" {
			g.removeCard(a.Seat, a.Cards[0])
			g.receiveCards(a.Aim, a.Cards[0])
			g.onCardLost(a.Seat, a.Cards[0])
		} else {
			g.Players[a.Aim].mark("taoluan-failed", g.TurnNumber+1)
			g.loseHP(a.Aim, 1)
		}
	}})
}
