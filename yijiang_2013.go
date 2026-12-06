package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

func (g *room) livingTargets(eligible func(seat int) bool) []int {
	var result []int
	for seat := range g.seatCount() {
		if g.alive(seat) && eligible(seat) {
			result = append(result, seat)
		}
	}
	return result
}

func (p *player) handAndGear() []card {
	return append(slices.Clone(p.Hand), p.equipment()...)
}

func skillCardIDs(cards []card, eligible func(card) bool) []int {
	var ids []int
	for _, c := range cards {
		if eligible(c) {
			ids = append(ids, c.ID)
		}
	}
	return ids
}

func (g *room) yijiang2013Actions(seat int, actions []skillAction) []skillAction {
	p := &g.Players[seat]
	other := func(target int) bool { return target != seat }
	if g.hasSkill(seat, "junxing") && !slices.Contains(p.UsedSkills, "junxing") && len(p.Hand) > 0 && g.hasOtherSeat(seat, other) {
		a := actionFor("junxing", "", 1, "other")
		a.Min, a.Max = 1, len(p.Hand)
		actions = append(actions, a)
	}
	if g.hasSkill(seat, "danshou") {
		count := 1
		for _, used := range p.UsedSkills {
			if used == "danshou" {
				count++
			}
		}
		if len(p.Hand)+len(p.equipment()) >= count {
			a := actionFor("danshou", "", count, "eligible")
			a.Equipment = true
			a.EligibleTargets = g.livingTargets(func(target int) bool {
				return target != seat && g.distance(seat, target) <= g.attackRange(seat) &&
					(count >= 3 || len(g.Players[target].Hand)+len(g.Players[target].equipment()) > 0)
			})
			if len(a.EligibleTargets) > 0 {
				actions = append(actions, a)
			}
		}
	}
	if g.hasSkill(seat, "mieji") && !slices.Contains(p.UsedSkills, "mieji") &&
		slices.ContainsFunc(p.Hand, func(c card) bool { return g.isBlack(seat, c) && (isTrickKind(c.Kind) || isDelayedKind(c.Kind)) }) {
		a := actionFor("mieji", "", 1, "eligible")
		a.EligibleTargets = g.livingTargets(func(target int) bool { return target != seat && len(g.Players[target].Hand) > 0 })
		if len(a.EligibleTargets) > 0 {
			actions = append(actions, a)
		}
	}
	if g.hasSkill(seat, "fencheng") && !slices.Contains(p.LimitedSkills, "fencheng") && g.hasOtherSeat(seat, other) {
		actions = append(actions, actionFor("fencheng", "", 0, ""))
	}
	if g.Turn == seat && g.canStrike(seat) {
		a := actionFor("xiansi-slash", "", 0, "eligible")
		a.Name, a.Text = "陷嗣出杀", "移去目标武将牌上的两张「逆」，视为对其使用【杀】并计入出杀次数"
		a.EligibleTargets = g.livingTargets(func(target int) bool {
			if target == seat || len(g.Players[target].Ni) < 2 || !g.hasSkill(target, "xiansi") && !g.hasSkill(target, "xiansi_jie") {
				return false
			}
			resolved, err := g.cardTarget(seat, card{Kind: "slash", Suit: "none"}, target)
			return err == nil && resolved == target
		})
		if len(a.EligibleTargets) > 0 {
			actions = append(actions, a)
		}
	}
	return actions
}

func (g *room) yijiang2013Active(seat, target int, id string, selected []card) {
	p := &g.Players[seat]
	switch id {
	case "junxing":
		p.UsedSkills = append(p.UsedSkills, id)
		types := map[string]bool{}
		for _, c := range selected {
			types[cardType(c.Kind)] = true
		}
		allowed := skillCardIDs(g.Players[target].Hand, func(c card) bool { return !types[cardType(c.Kind)] })
		spec := promptSpec{Key: id, Name: "峻刑", Seat: target, Source: seat, Aim: target, Amount: len(selected),
			Text: "弃置一张与弃牌类别均不同的手牌，或翻面并摸牌", Options: []string{"翻面摸牌"}}
		if len(allowed) > 0 {
			spec.Options = append(spec.Options, "弃置手牌")
			spec.OptionCards = map[string]int{"翻面摸牌": 0, "弃置手牌": 1}
			spec.MaxCards, spec.AllowedCards = 1, allowed
		}
		g.askPrompt(spec)
	case "danshou":
		p.UsedSkills = append(p.UsedSkills, id)
		switch len(selected) {
		case 1:
			g.setPending(pendingState{Kind: "area-pick", Source: seat, Target: seat, Aim: target, Declared: id, AreaSeed: rand.Uint64()})
		case 2:
			g.askPrompt(promptSpec{Key: "give-card", Name: "胆守", Text: "请选择一张手牌或装备牌交给朱然",
				Seat: target, Source: seat, Aim: seat, Equipment: true, MinCards: 1, MaxCards: 1})
		case 3:
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.damage(seat, target, 1, "skill")
		default:
			g.draw(seat, 2)
			g.draw(target, 2)
		}
	case "mieji":
		p.UsedSkills = append(p.UsedSkills, id)
		g.removeCard(seat, selected[0])
		g.Deck = append(g.Deck, selected[0])
		g.onCardLost(seat, selected[0])
		g.recordCombat(combatEvent{Type: "move", Source: seat, Target: -1, Card: selected[0].Kind, Skill: id}, selected[0])
		cards := g.Players[target].handAndGear()
		tricks := len(skillCardIDs(cards, func(c card) bool { return cardType(c.Kind) == "trick" }))
		spec := promptSpec{Key: id, Name: "灭计", Text: "弃置一张锦囊牌，或弃置两张非锦囊牌",
			Seat: target, Source: seat, Aim: target, Equipment: true, MaxCards: 2, OptionCards: map[string]int{}}
		if tricks > 0 {
			spec.Options = append(spec.Options, "弃置锦囊")
			spec.OptionCards["弃置锦囊"] = 1
		}
		if others := len(cards) - tricks; others >= 2 || tricks == 0 {
			spec.Options = append(spec.Options, "弃置非锦囊")
			spec.OptionCards["弃置非锦囊"] = min(2, others)
		}
		g.askPrompt(spec)
	case "fencheng":
		p.LimitedSkills = append(p.LimitedSkills, id)
		g.fenchengNext(seat, g.nextSeat(seat), 0)
	case "xiansi-slash":
		ni := g.Players[target].Ni
		g.askPrompt(promptSpec{Key: "xiansi-slash", Name: "陷嗣", Text: "选择两张「逆」并对其使用【杀】",
			Seat: seat, Source: seat, Aim: target, Pool: slices.Clone(ni), MinCards: 2, MaxCards: 2, Skip: true})
	}
}

func (g *room) fenchengNext(source, target, previous int, remainingSeats ...int) {
	if g.Phase != playing {
		return
	}
	tag, remaining := "", 0
	if len(remainingSeats) > 0 {
		tag, remaining = "fencheng_jie", remainingSeats[0]
		for remaining > 0 && (target == source || !g.alive(target)) {
			target, remaining = (target+1)%g.seatCount(), remaining-1
		}
		if remaining == 0 {
			return
		}
	} else {
		for target != source && !g.alive(target) {
			target = g.nextSeat(target)
		}
		if target == source {
			return
		}
	}
	p := &g.Players[target]
	spec := promptSpec{Key: "fencheng", Name: "焚城", Seat: target, Aim: target, Source: source, Equipment: true, Amount: previous + 1,
		Tag: tag, CardID: remaining, MaxCards: len(p.Hand) + len(p.equipment()), Options: []string{"受到火焰伤害"}}
	spec.Text = fmt.Sprintf("须弃至少 %d 张牌，否则受到 2 点火焰伤害", spec.Amount)
	if spec.MaxCards >= spec.Amount {
		spec.Options = append(spec.Options, "弃置牌")
	}
	g.askPrompt(spec)
}

func (g *room) noteDiscarded(seat int, cards ...card) {
	if g.Phase != playing || len(cards) == 0 || !g.alive(seat) {
		return
	}
	g.packDiscard(seat, cards)
	pool := make([]card, 0, len(cards))
	for _, c := range cards {
		if slices.ContainsFunc(g.Discard, func(discarded card) bool { return discarded.ID == c.ID }) {
			pool = append(pool, c)
		}
	}
	if len(pool) > 0 && g.hasSkill(seat, "zongxuan") {
		prompt := promptSpec{Key: "zongxuan", Name: "纵玄", Seat: seat, Source: seat, Pool: pool,
			Text: "可选择任意张弃置的牌。先点的牌放在最上面", MinCards: 1, MaxCards: len(pool), Skip: true}
		g.queuePrompt(prompt)
	}
	if len(pool) > 0 && g.hasSkill(seat, "shenduan") {
		targets := g.livingTargets(func(i int) bool {
			return i != seat && !g.hasSkill(i, "qianxun") && !g.hasSkill(i, "weimu") && !g.Players[i].hasDelayed("supply_shortage")
		})
		for _, c := range pool {
			if len(targets) > 0 && isBasicKind(c.Kind) && g.isBlack(seat, c) {
				g.queuePrompt(promptSpec{Key: "shenduan", Name: "慎断", Text: "可将弃置的黑色基本牌当【兵粮寸断】使用", Seat: seat, Source: seat,
					CardID: c.ID, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true})
			}
		}
	}
	p := &g.Players[seat]
	if len(p.Hand) > 0 && g.hasSkill(seat, "bingyi") && p.Counters["bingyi-phase"] != g.PhaseNumber+1 {
		g.queuePrompt(promptSpec{Key: "bingyi", Name: "秉壹", Text: "可展示全部手牌。颜色相同则可令自己与其他角色摸牌",
			Seat: seat, Source: seat, Skip: true})
	}
}

func (g *room) receivedFrom(seat, giver, count int) {
	g.jieYj1OnReceivedFrom(seat, giver, count)
	if count >= 2 && seat != giver && g.alive(seat) && g.alive(giver) && g.hasSkill(seat, "enyuan") {
		prompt := promptSpec{Key: "enyuan-draw", Name: "恩怨", Text: "是否令交出牌的角色摸一张牌", Seat: seat, Source: seat, Aim: giver, Skip: true}
		g.PendingQueue = append([]pendingState{{Kind: "skill-prompt", SkillPrompt: &prompt}}, g.PendingQueue...)
	}
}

type cardUseChoice struct {
	Move     move
	Card     card
	Payment  []card
	Targets  []int
	Add      []int
	Remove   []int
	Override *int
}

func (g *room) offerQiaoshuoTargets(seat int, action move, c card, payment []card, targets []int) bool {
	choice := cardUseChoice{Move: action, Card: c, Payment: slices.Clone(payment), Targets: slices.Clone(targets)}
	switch c.Kind {
	case "savage_assault", "archery_attack", "god_salvation", "amazing_grace":
	default:
		choice.Add = g.livingTargets(func(target int) bool {
			if slices.Contains(targets, target) || target != seat && g.Players[seat].SelfOnlyTurn == g.TurnNumber+1 ||
				isTrickKind(c.Kind) && g.isBlack(seat, c) && g.hasSkill(target, "weimu") {
				return false
			}
			switch c.Kind {
			case "peach":
				return g.Players[target].HP < g.Players[target].MaxHP
			case "ex_nihilo", "analeptic":
				return true
			case "snatch":
				return target != seat && !g.hasSkill(target, "qianxun") && g.areaCardCount(target) > 0
			}
			if isSlashKind(c.Kind) {
				return target != seat && !g.slashProhibited(seat, target) &&
					(!g.hasSkill(target, "kongcheng") || len(g.Players[target].Hand) > 0)
			}
			resolved, err := g.cardTarget(seat, c, target)
			return err == nil && resolved == target
		})
	}
	if len(targets) > 1 {
		choice.Remove = targets
	}
	if len(choice.Add)+len(choice.Remove) == 0 {
		return false
	}
	spec := promptSpec{Key: "qiaoshuo-targets", Name: "巧说", Text: "可为这张牌增加或移除一个目标", Seat: seat, Source: seat,
		Eligible: append(slices.Clone(choice.Add), choice.Remove...), MinTargets: 1, MaxTargets: 1, Skip: true}
	if len(choice.Add) > 0 {
		spec.Options = append(spec.Options, "增加目标")
	}
	if len(choice.Remove) > 0 {
		spec.Options = append(spec.Options, "移除目标")
	}
	g.DeferredPlay = &choice
	g.askPrompt(spec)
	return true
}

func (g *room) startXuanhuoTake(seat, target, taken int) {
	if taken >= 2 || !g.alive(target) || len(g.Players[target].Hand)+len(g.Players[target].equipment()) == 0 {
		g.receivedFrom(seat, target, taken)
		return
	}
	g.setPending(pendingState{Kind: "area-pick", Source: seat, Target: seat, Aim: target,
		Declared: "xuanhuo", Damage: taken, AreaSeed: rand.Uint64()})
}

func (g *room) offerQiuyuan(source, target int, used *card, damage int) bool {
	if !g.hasSkill(target, "qiuyuan") {
		return false
	}
	candidates := g.livingTargets(func(other int) bool {
		return other != source && other != target && !slices.ContainsFunc(g.PendingQueue, func(next pendingState) bool {
			return next.Kind == "slash-target" && next.Source == source && next.Target == other && next.Card == used
		})
	})
	if len(candidates) == 0 {
		return false
	}
	g.DeferredSlash = &pendingState{Kind: "slash-target", Source: source, Target: target, Card: used, Damage: damage,
		SlashDrunk: g.LastSlashDrunk, Prompted: true}
	g.askPrompt(promptSpec{Key: "qiuyuan", Name: "求援", Text: "可请一名角色给你一张【闪】或成为此杀的额外目标",
		Seat: target, Source: target, Aim: source, Eligible: candidates, MinTargets: 1, MaxTargets: 1, Skip: true})
	return true
}

func (g *room) canZhuikong(holder, turn int) bool {
	if holder == turn || !g.alive(holder) || !g.alive(turn) || len(g.Players[turn].Hand) == 0 {
		return false
	}
	p := &g.Players[holder]
	return p.HP < p.MaxHP && len(p.Hand) > 0 && g.hasSkill(holder, "zhuikong")
}

func init() {
	registerPindian("qiaoshuo", func(g *room, source, _ int, _, _ card, win bool) {
		p := &g.Players[source]
		p.QiaoshuoReady, p.QiaoshuoLost = win, !win
		if win {
			g.record(p.battleLogName() + " 因「巧说」可增减下一张牌的一个目标")
		} else {
			g.record(p.battleLogName() + " 因「巧说」本回合不能使用锦囊牌")
		}
	})
	registerPindian("zhuikong", func(g *room, source, target int, _, _ card, win bool) {
		p := &g.Players[target]
		if win {
			p.SelfOnlyTurn = g.TurnNumber + 1
			g.record(p.battleLogName() + " 因「惴恐」本回合只能对自己使用牌")
		} else {
			p.ZhuikongNear = source + 1
			g.record(p.battleLogName() + " 因「惴恐」本回合到 " + g.battleLogName(source) + " 的距离视为 1")
		}
	})
	for _, key := range []string{"qiaoshuo", "zhuikong"} {
		registerPrompt(key, promptHandler{Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				target := a.Aim
				if a.Key == "qiaoshuo" {
					target = a.Targets[0]
				}
				if g.startPindian(a.Key, a.Seat, target, a.Cards...) {
					g.announceSkill(a.Seat, a.Key)
				}
			}
		}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			hand := g.Players[s.Seat].Hand
			if !slices.ContainsFunc(hand, func(c card) bool { return c.rank() >= 10 }) {
				return promptAnswer{Declined: true}.base(s), true
			}
			if s.Key == "zhuikong" && s.MinCards == 1 {
				best := slices.MaxFunc(hand, func(a, b card) int { return a.rank() - b.rank() })
				return promptAnswer{Cards: []card{best}}.base(s), true
			}
			return promptAnswer{}, false
		}})
	}
	registerPrompt("qiaoshuo-targets", promptHandler{
		Validate: func(g *room, _ promptSpec, a promptAnswer) error {
			if g.DeferredPlay == nil {
				return promptError("此牌已经结算")
			}
			allowed := g.DeferredPlay.Add
			if a.Option == "移除目标" {
				allowed = g.DeferredPlay.Remove
			}
			if !slices.Contains(allowed, a.Targets[0]) {
				return promptError("此角色不能按所选方式调整")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			use := g.DeferredPlay
			if use == nil {
				return
			}
			if !a.Declined {
				if a.Option == "移除目标" {
					use.Targets = slices.DeleteFunc(use.Targets, func(i int) bool { return i == a.Targets[0] })
				} else {
					use.Targets = append(use.Targets, a.Targets[0])
				}
			}
			g.resumeChangedPlay(a.Seat)
		},
	})
	registerPrompt("zongshi-jianyong", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.collectPlayed(a.Seat, &a.Pool[0]) {
			g.announceSkill(a.Seat, "zongshi_jianyong")
		}
	}})
	registerPrompt("xuanhuo-aim", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		g.askPrompt(promptSpec{Key: "xuanhuo-choice", Name: "眩惑", Text: "对法正指定的目标使用【杀】，或由法正获得你的两张牌",
			Seat: a.Aim, Source: a.Seat, Aim: a.Targets[0], Options: []string{"使用杀", "交出两张牌"}})
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		if len(s.Eligible) == 0 {
			return promptAnswer{}, false
		}
		target, _ := g.aiTactics(s.Seat, aiStandard).xuanhuoAim(s.Aim, s.Eligible)
		if target < 0 {
			target = s.Eligible[0]
		}
		return promptAnswer{Targets: []int{target}}.base(s), true
	}})
	registerPrompt("xuanhuo-choice", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		if a.Option == "使用杀" && g.alive(a.Aim) && !g.Players[a.Seat].NoSlash && g.Players[a.Seat].SelfOnlyTurn != g.TurnNumber+1 {
			c := card{Kind: "slash", Suit: "none"}
			g.recordCombat(combatEvent{Source: a.Seat, Target: a.Aim, Card: c.Kind, Skill: "xuanhuo"}, c)
			g.startAttack(a.Seat, a.Aim, &c)
		} else {
			g.startXuanhuoTake(a.Source, a.Seat, 0)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		give := promptAnswer{Option: "交出两张牌"}.base(s)
		p := &g.Players[s.Seat]
		if g.sameTeam(s.Seat, s.Aim) || p.NoSlash || !slices.Contains(g.collateralVictims(s.Seat), s.Aim) {
			return give, true
		}
		if g.sameTeam(s.Seat, s.Source) {
			tactics := g.aiTactics(s.Seat, aiStandard)
			virtual := card{Kind: "slash", Suit: "none"}
			threshold := 0.0
			if g.hasSkill(s.Source, "enyuan") && len(p.Hand)+len(p.equipment()) >= 2 && len(g.Deck)+len(g.Discard) > 0 {
				threshold = aiXuanhuoCardValue
			}
			if tactics.slashValue(&virtual, s.Aim, 1) <= threshold {
				return give, true
			}
		}
		return promptAnswer{Option: "使用杀"}.base(s), true
	}})
	registerPrompt("qiuyuan", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if g.DeferredSlash == nil {
			return
		}
		if a.Declined {
			g.PendingQueue = append([]pendingState{*g.DeferredSlash}, g.PendingQueue...)
			g.DeferredSlash = nil
			return
		}
		g.announceSkill(a.Seat, a.Key)
		helper := a.Targets[0]
		allowed := skillCardIDs(g.Players[helper].Hand, func(c card) bool { return c.Kind == "jink" })
		spec := promptSpec{Key: "qiuyuan-reply", Name: "求援", Text: "给求援者一张【闪】，或成为此杀的额外目标",
			Seat: helper, Source: a.Seat, Aim: a.Seat, Options: []string{"成为目标"}}
		if len(allowed) > 0 {
			spec.Options = append(spec.Options, "交出闪")
			spec.MaxCards, spec.AllowedCards = 1, allowed
			spec.OptionCards = map[string]int{"成为目标": 0, "交出闪": 1}
		}
		g.askPrompt(spec)
	}})
	registerPrompt("qiuyuan-reply", promptHandler{Resolve: func(g *room, a promptAnswer) {
		strike := g.DeferredSlash
		g.DeferredSlash = nil
		if strike == nil {
			return
		}
		steps := []pendingState{*strike}
		if a.Option == "交出闪" && g.alive(a.Aim) {
			g.removeCard(a.Seat, a.Cards[0])
			g.receiveCards(a.Aim, a.Cards[0])
			g.onCardLost(a.Seat, a.Cards[0])
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Skill: "qiuyuan", Card: "jink", Count: 1})
		} else if g.alive(a.Seat) && !g.slashProhibited(strike.Source, a.Seat) {
			extra := *strike
			extra.Target, extra.Prompted = a.Seat, false
			steps = append(steps, extra)
		}
		g.PendingQueue = append(steps, g.PendingQueue...)
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		for _, c := range g.Players[s.Seat].Hand {
			if c.Kind == "jink" && (g.sameTeam(s.Seat, s.Aim) || g.Players[s.Seat].HP <= 2) {
				return promptAnswer{Cards: []card{c}, Option: "交出闪"}.base(s), true
			}
		}
		return promptAnswer{Option: "成为目标"}.base(s), true
	}})
}

func init() {
	registerPrompt("chengxiang", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		var pool []card
		for range 4 {
			c, ok := g.takeTop()
			if !ok {
				break
			}
			pool = append(pool, c)
		}
		if len(pool) > 0 {
			g.announceSkill(a.Seat, a.Key)
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Skill: a.Key, Detail: "展示牌堆顶的牌"}, pool...)
			g.askPrompt(promptSpec{Key: "chengxiang-pick", Name: "称象", Text: "选择点数之和不超过 13 的牌", Seat: a.Seat,
				Source: a.Seat, Pool: pool, PoolOwned: true, MaxCards: len(pool), Skip: true})
		}
	}})
	registerPrompt("chengxiang-pick", promptHandler{
		Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
			total := 0
			for _, c := range a.Cards {
				total += c.rank()
			}
			if total > 13 {
				return promptError("选择的牌点数和不能超过 13")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			g.receiveCards(a.Seat, a.Cards...)
			for _, c := range a.Pool {
				if !slices.Contains(a.Cards, c) {
					g.discardPublic(c)
				}
			}
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) {
			var best []card
			bestValue := 0
			for mask := 1; mask < 1<<len(s.Pool); mask++ {
				var cards []card
				total, value := 0, 0
				for i, c := range s.Pool {
					if mask&(1<<i) != 0 {
						total, value = total+c.rank(), value+aiCardValue(c)
						cards = append(cards, c)
					}
				}
				if total <= 13 && value > bestValue {
					best, bestValue = cards, value
				}
			}
			return promptAnswer{Cards: best}.base(s), true
		},
	})
	registerPrompt("renxin", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			if i := slices.IndexFunc(g.PendingQueue, func(next pendingState) bool { return next.Kind == "damage-final" }); i >= 0 {
				g.PendingQueue = g.PendingQueue[i+1:]
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.flip(a.Seat)
			g.announceSkill(a.Seat, a.Key)
			g.recordCombat(combatEvent{Type: "blocked", Source: a.Seat, Target: a.Aim, Detail: "仁心防止伤害"})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if !g.sameTeam(s.Seat, s.Aim) {
				return promptAnswer{Declined: true}.base(s), true
			}
			return promptAnswer{}, false
		},
	})
	registerPrompt("junxing", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Option == "弃置手牌" {
			g.takeSkillCards(a.Seat, a.Cards)
		} else if !a.Declined {
			p := &g.Players[a.Seat]
			g.flip(a.Seat)
			g.draw(a.Seat, a.Amount)
			g.record(p.battleLogName() + " 因「峻刑」翻面")
		}
	}})
	registerPrompt("yuce", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		c := a.Cards[0]
		g.announceSkill(a.Seat, a.Key)
		g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Aim, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: a.Key})
		allowed := skillCardIDs(g.Players[a.Aim].Hand, func(other card) bool { return cardType(other.Kind) != cardType(c.Kind) })
		if len(allowed) == 0 {
			g.heal(a.Seat, 1)
			return
		}
		g.askPrompt(promptSpec{Key: "yuce-reply", Name: "御策", Text: "弃置一张类别不同的手牌，或令满宠回复 1 点体力",
			Seat: a.Aim, Source: a.Seat, Aim: a.Seat, AllowedCards: allowed, MaxCards: 1,
			Options: []string{"令其回复", "弃置手牌"}, OptionCards: map[string]int{"弃置手牌": 1, "令其回复": 0}})
	}})
	registerPrompt("yuce-reply", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Option == "弃置手牌" {
			g.takeSkillCards(a.Seat, a.Cards)
		} else if !a.Declined && g.alive(a.Aim) {
			g.heal(a.Aim, 1)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		self, target := &g.Players[s.Seat], &g.Players[s.Aim]
		if g.sameTeam(s.Seat, s.Aim) || target.HP >= target.MaxHP {
			return promptAnswer{Option: "令其回复"}.base(s), true
		}
		var cheapest card
		found := false
		for _, c := range self.Hand {
			if slices.Contains(s.AllowedCards, c.ID) && (!found || aiCardValue(c) < aiCardValue(cheapest)) {
				cheapest, found = c, true
			}
		}
		defensive := cheapest.Kind == "peach" || cheapest.Kind == "jink" || cheapest.Kind == "analeptic"
		if found && (self.HP > 2 || !defensive) {
			return promptAnswer{Option: "弃置手牌", Cards: []card{cheapest}}.base(s), true
		}
		return promptAnswer{Option: "令其回复"}.base(s), true
	}})
	registerPrompt("longyin", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		g.takeSkillCards(a.Seat, a.Cards)
		g.announceSkill(a.Seat, "longyin")
		if !g.LongyinUsed {
			p := &g.Players[a.Aim]
			p.SlashUsed = max(0, p.SlashUsed-1)
			g.LongyinUsed = true
		}
		if a.Tag == "red" {
			g.draw(a.Seat, 1)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		if !g.sameTeam(s.Seat, s.Aim) || s.Tag != "red" {
			return promptAnswer{Declined: true}.base(s), true
		}
		return promptAnswer{}, false
	}})
	registerPrompt("duodao", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.alive(a.Aim) && g.Players[a.Aim].Weapon != nil {
			g.takeSkillCards(a.Seat, a.Cards)
			weapon := *g.Players[a.Aim].Weapon
			g.takeSlot(a.Aim, weapon)
			g.receiveCards(a.Seat, weapon)
			g.onCardLost(a.Aim, weapon)
			g.announceSkill(a.Seat, a.Key)
			g.recordCombat(combatEvent{Type: "give", Source: a.Aim, Target: a.Seat, Card: weapon.Kind, Skill: a.Key, Count: 1}, weapon)
		}
	}})
	registerPrompt("zongxuan", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		for i := len(a.Cards) - 1; i >= 0; i-- {
			c := a.Cards[i]
			if g.removeDiscard(c) {
				g.Deck = append(g.Deck, c.physical())
			}
		}
		g.announceSkill(a.Seat, a.Key)
		g.record(fmt.Sprintf("「纵玄」将 %d 张弃牌置于牌堆顶", len(a.Cards)))
	}})
	registerPrompt("zhiyan", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		target := a.Targets[0]
		if c, ok := g.takeTop(); ok {
			g.announceSkill(a.Seat, a.Key)
			g.recordCombat(combatEvent{Type: "draw", Source: -1, Target: target, Count: 1})
			g.recordCombat(combatEvent{Type: "reveal", Source: target, Target: target, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: a.Key})
			if isEquipKind(c.Kind) {
				g.equipCard(target, c)
				g.heal(target, 1)
			} else {
				g.receiveCards(target, c)
			}
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		best := s.Seat
		for _, seat := range s.Eligible {
			if g.sameTeam(seat, s.Seat) && g.Players[seat].HP < g.Players[best].HP {
				best = seat
			}
		}
		return promptAnswer{Targets: []int{best}}.base(s), true
	}})
	registerPrompt("give-card", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		for _, c := range a.Cards {
			g.removeCard(a.Seat, c)
			g.receiveCards(a.Aim, c)
			g.onCardLost(a.Seat, c)
		}
		g.receivedFrom(a.Aim, a.Seat, len(a.Cards))
		g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Count: len(a.Cards)})
	}})
	registerPrompt("mieji", promptHandler{Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
		trick := a.Option == "弃置锦囊"
		if slices.ContainsFunc(a.Cards, func(c card) bool { return (cardType(c.Kind) == "trick") != trick }) {
			return promptError("所选牌的类别不符合灭计要求")
		}
		return nil
	}, Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.takeSkillCards(a.Seat, a.Cards)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		cards := g.Players[s.Seat].handAndGear()
		slices.SortStableFunc(cards, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
		best, bestCost := promptAnswer{}, 1000
		for _, option := range s.Options {
			var picked []card
			need, cost := s.OptionCards[option], 0
			for _, c := range cards {
				if (cardType(c.Kind) == "trick") == (option == "弃置锦囊") && len(picked) < need {
					picked, cost = append(picked, c), cost+aiCardValue(c)
				}
			}
			if len(picked) == need && cost < bestCost {
				best, bestCost = promptAnswer{Cards: picked, Option: option}.base(s), cost
			}
		}
		return best, bestCost < 1000
	}})
	registerPrompt("juece", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			skill := a.Key
			if a.Tag == "juece_jie" {
				skill = a.Tag
			}
			g.announceSkill(a.Seat, skill)
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.damage(a.Seat, a.Targets[0], 1, "skill")
		}
	}})
	registerPrompt("fencheng", promptHandler{
		Validate: func(_ *room, s promptSpec, a promptAnswer) error {
			if a.Option == "弃置牌" && len(a.Cards) < s.Amount || a.Option == "受到火焰伤害" && len(a.Cards) > 0 {
				return promptError("请选择至少 %d 张牌弃置，或接受伤害", s.Amount)
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			next := pendingState{Kind: "fencheng-next", Source: a.Source, Target: g.nextSeat(a.Seat), Damage: len(a.Cards)}
			if a.Tag == "fencheng_jie" {
				next.Declared, next.Target, next.Guard = a.Tag, (a.Seat+1)%g.seatCount(), a.CardID-1
			}
			g.PendingQueue = append([]pendingState{next}, g.PendingQueue...)
			if a.Option == "弃置牌" {
				g.takeSkillCards(a.Seat, a.Cards)
			} else {
				source := a.Source
				if !g.alive(source) {
					source = -1
				}
				g.LastDamageCard, g.LastSlashCard = nil, nil
				g.damage(source, a.Seat, 2, "fire")
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			cards := g.Players[s.Seat].handAndGear()
			if len(cards) >= s.Amount && (g.Players[s.Seat].HP <= 2 || s.Amount <= 2) {
				slices.SortStableFunc(cards, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
				return promptAnswer{Option: "弃置牌", Cards: cards[:s.Amount]}.base(s), true
			}
			return promptAnswer{Option: "受到火焰伤害"}.base(s), true
		},
	})
	registerPrompt("enyuan-draw", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.alive(a.Aim) {
			g.announceSkill(a.Seat, "enyuan")
			g.draw(a.Aim, 1)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		return promptAnswer{Declined: !g.sameTeam(s.Aim, s.Seat) || len(g.Deck)+len(g.Discard) == 0}.base(s), true
	}})
	registerPrompt("enyuan", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		g.announceSkill(a.Seat, "enyuan")
		spec := promptSpec{Key: "enyuan-reply", Name: "恩怨", Text: "交给法正一张手牌，或失去一点体力",
			Seat: a.Aim, Source: a.Seat, Aim: a.Seat, Options: []string{"失去体力"}}
		if len(g.Players[a.Aim].Hand) > 0 {
			spec.Options = append(spec.Options, "交牌")
			spec.MaxCards = 1
			spec.OptionCards = map[string]int{"失去体力": 0, "交牌": 1}
		}
		g.askPrompt(spec)
	}})
	registerPrompt("enyuan-reply", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		if a.Option == "交牌" && g.alive(a.Aim) {
			g.removeCard(a.Seat, a.Cards[0])
			g.receiveCards(a.Aim, a.Cards[0])
			g.onCardLost(a.Seat, a.Cards[0])
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Skill: "enyuan", Count: 1})
		} else {
			g.loseHP(a.Seat, 1)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		hand := slices.Clone(g.Players[s.Seat].Hand)
		if len(hand) == 0 {
			return promptAnswer{Option: "失去体力"}.base(s), true
		}
		slices.SortStableFunc(hand, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
		return promptAnswer{Option: "交牌", Cards: hand[:1]}.base(s), true
	}})
	registerPrompt("xiansi-slash", promptHandler{Validate: func(g *room, _ promptSpec, a promptAnswer) error {
		if g.Turn != a.Seat || !g.canStrike(a.Seat) || !g.alive(a.Aim) ||
			!g.hasSkill(a.Aim, "xiansi") && !g.hasSkill(a.Aim, "xiansi_jie") {
			return promptError("当前不能对该角色发动陷嗣出杀")
		}
		if target, err := g.cardTarget(a.Seat, card{Kind: "slash", Suit: "none"}, a.Aim); err != nil || target != a.Aim {
			return promptError("该角色不能成为此杀的目标")
		}
		for _, chosen := range a.Cards {
			if !slices.ContainsFunc(g.Players[a.Aim].Ni, func(c card) bool { return c.ID == chosen.ID }) {
				return promptError("所选牌已不在目标的「逆」中")
			}
		}
		return nil
	}, Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		p := &g.Players[a.Aim]
		p.Ni = slices.DeleteFunc(p.Ni, func(c card) bool {
			return slices.ContainsFunc(a.Cards, func(chosen card) bool { return chosen.ID == c.ID })
		})
		g.discardPublic(a.Cards...)
		g.recordCombat(combatEvent{Type: "discard", Source: a.Seat, Target: a.Aim, Skill: "xiansi", Detail: "移去「逆」"}, a.Cards...)
		g.Players[a.Seat].SlashUsed++
		g.Players[a.Seat].SlashPlayed = true
		c := card{Kind: "slash", Suit: "none"}
		g.announceSkill(a.Aim, "xiansi")
		g.recordCombat(combatEvent{Source: a.Seat, Target: a.Aim, Card: c.Kind, Skill: "xiansi"}, c)
		g.startAttack(a.Seat, a.Aim, &c)
	}})
	registerPrompt("xiansi", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		g.announceSkill(a.Seat, a.Key)
		steps := make([]pendingState, 0, len(a.Targets))
		for _, target := range a.Targets {
			steps = append(steps, pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: target,
				Declared: a.Key, AreaSeed: rand.Uint64()})
		}
		g.PendingQueue = append(steps, g.PendingQueue...)
	}})
}

func cardType(kind string) string {
	switch {
	case isBasicKind(kind):
		return "basic"
	case isTrickKind(kind) || isDelayedKind(kind):
		return "trick"
	case isEquipKind(kind):
		return "equip"
	}
	return ""
}
