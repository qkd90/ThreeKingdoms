package main

import (
	"slices"
	"unicode/utf8"
)

var weatherSkills = map[string]string{heart: "lieshu", diamond: "ningwu", spade: "zhouyu_weather", club: "yanshuang"}

func init() {
	registerPackSkills(map[string]skillInfo{
		"chenshuo":       {ID: "chenshuo", Name: "谶说", Text: "准备阶段可令一名有手牌的角色亮牌，再翻一张牌堆顶。牌类、花色、点数或名字字数相同即可继续，最多翻三张。获得翻出的牌堆牌。"},
		"tianhou":        {ID: "tianhou", Name: "天候", Text: "结束阶段查看牌堆顶三张，可与手牌作等量交换。再展示其中一张，令一名角色获得该花色的天气技能，直至你下次发动。"},
		"lieshu":         {ID: "lieshu", Name: "烈暑", Text: "其他角色结束阶段，若其体力为全场最高之一，其失去一点体力。"},
		"ningwu":         {ID: "ningwu", Name: "凝雾", Text: "其他角色用杀只指定一名不相邻的目标时进行判定，判定点数大于杀则此杀无效。"},
		"zhouyu_weather": {ID: "zhouyu_weather", Name: "骤雨", Text: "防止其他角色造成的火焰伤害。一名角色受到雷电伤害后，其相邻角色各失去一点体力。"},
		"yanshuang":      {ID: "yanshuang", Name: "严霜", Text: "其他角色结束阶段，若其体力为全场最低之一，其失去一点体力。"},
	})
	packRole{role: general("zhouqun", "周群", packSP, "shu", "male", 4, "chenshuo", "tianhou"),
		locked: []string{"tianhou", "lieshu", "ningwu", "zhouyu_weather", "yanshuang"}, mediaPending: true}.register()

	packOn("prepare", "chenshuo", func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, "chenshuo") || len(g.Deck)+len(g.Discard) == 0 {
			return nil
		}
		targets := g.livingTargets(func(i int) bool { return len(g.Players[i].Hand) > 0 })
		if len(targets) == 0 {
			return nil
		}
		return []promptSpec{{Key: "chenshuo", Name: "谶说", Text: "可选一名有手牌的角色亮出一张手牌", Seat: seat,
			Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true}}
	})
	registerPrompt("chenshuo", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if len(a.Targets) == 1 && !a.Declined {
			g.announceSkill(a.Seat, "chenshuo")
			g.askPrompt(promptSpec{Key: "chenshuo-show", Name: "谶说", Text: "请选择一张手牌展示", Seat: a.Targets[0],
				Source: a.Seat, MinCards: 1, MaxCards: 1})
		}
	}})
	registerPrompt("chenshuo-show", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if len(a.Cards) == 1 && !a.Declined {
			shown := a.Cards[0]
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Source, Skill: "chenshuo"}, shown)
			if top, ok := g.takeTop(); ok {
				g.WeatherReveals = append(g.WeatherReveals, top)
				g.recordCombat(combatEvent{Type: "reveal", Source: a.Source, Target: a.Source, Skill: "chenshuo"}, top)
				matches := cardType(shown.Kind) == cardType(top.Kind) || g.effectiveSuit(a.Seat, shown) == top.suit() ||
					shown.rank() == top.rank() || utf8.RuneCountInString(cardByID(shown.Kind).Name) == utf8.RuneCountInString(cardByID(top.Kind).Name)
				if matches && len(g.WeatherReveals) < 3 && len(g.Deck)+len(g.Discard) > 0 && g.alive(a.Seat) && len(g.Players[a.Seat].Hand) > 0 {
					g.askPrompt(promptSpec{Key: "chenshuo-show", Name: "谶说", Text: "比中，继续展示一张手牌", Seat: a.Seat,
						Source: a.Source, MinCards: 1, MaxCards: 1})
					return
				}
			}
		}
		pool := g.WeatherReveals
		g.WeatherReveals = nil
		g.receiveCards(a.Source, pool...)
	}})

	packOn("end", "tianhou", func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, "tianhou") {
			return []promptSpec{{Key: "tianhou-peek", Seat: seat, Source: seat, Automatic: true}}
		}
		return nil
	})
	registerPrompt("tianhou-peek", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		g.announceSkill(a.Seat, "tianhou")
		g.setWeather(a.Seat, -1, "")
		var top []card
		for range 3 {
			if c, ok := g.takeTop(); ok {
				top = append(top, c)
			}
		}
		slices.Reverse(top)
		g.Deck = append(g.Deck, top...)
		if len(top) == 0 {
			return
		}
		hand := g.Players[a.Seat].Hand
		if len(hand) == 0 {
			g.offerWeather(a.Seat)
			return
		}
		g.askPrompt(promptSpec{Key: "tianhou-exchange", Name: "天候", Text: "可分别从手牌和牌堆顶选等量牌交换。前几张为牌堆牌",
			Seat: a.Seat, Source: a.Seat, Pool: slices.Concat(top, hand), Amount: len(top), MinCards: 2,
			MaxCards: 2 * min(len(top), len(hand)), Skip: true})
	}})
	registerPrompt("tianhou-exchange", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			n := 0
			for _, c := range a.Cards {
				if slices.Contains(spec.Pool[:spec.Amount], c) {
					if !slices.Contains(g.Deck[max(0, len(g.Deck)-spec.Amount):], c) {
						return promptError("牌堆顶已经改变")
					}
					n++
				}
			}
			if n*2 != len(a.Cards) {
				return promptError("请选择等量的牌堆牌和手牌")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				var fromTop, fromHand []card
				for _, c := range a.Cards {
					if slices.Contains(a.Pool[:a.Amount], c) {
						fromTop = append(fromTop, c)
					} else {
						fromHand = append(fromHand, c)
					}
				}
				for i, c := range fromTop {
					index := slices.Index(g.Deck, c)
					g.Deck[index] = fromHand[i]
					g.removeCard(a.Seat, fromHand[i])
					g.onCardLost(a.Seat, fromHand[i])
				}
				g.receiveCards(a.Seat, fromTop...)
			}
			g.offerWeather(a.Seat)
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s).withDecline(), true },
	})
	registerPrompt("tianhou-show", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || len(a.Cards) == 0 || len(a.Targets) == 0 {
			return
		}
		c, target := a.Cards[0], a.Targets[0]
		if slices.Contains(g.Deck[max(0, len(g.Deck)-3):], c) {
			g.setWeather(a.Seat, target, weatherSkills[c.suit()])
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: target, Skill: "tianhou"}, c)
			g.announceSkill(target, weatherSkills[c.suit()], "zhouqun")
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		for _, c := range s.Pool {
			if c.suit() == heart || c.suit() == club {
				return promptAnswer{Cards: []card{c}, Targets: []int{s.Seat}}.base(s), true
			}
		}
		return promptAnswer{Cards: s.Pool[:1], Targets: []int{s.Seat}}.base(s), true
	}})

	packOn("end", "weather-hp", func(g *room, seat int) []promptSpec {
		var specs []promptSpec
		hp := g.Players[seat].HP
		for _, owner := range g.livingTargets(func(i int) bool { return i != seat }) {
			for _, id := range []string{"lieshu", "yanshuang"} {
				if g.hasSkill(owner, id) && !g.hasOtherSeat(seat, func(i int) bool {
					return id == "lieshu" && g.Players[i].HP > hp || id == "yanshuang" && g.Players[i].HP < hp
				}) {
					specs = append(specs, promptSpec{Key: "weather-loss", Tag: id, Seat: owner, Source: owner, Aim: seat, Automatic: true})
				}
			}
		}
		return specs
	})
	registerPrompt("weather-loss", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.alive(a.Aim) && g.hasSkill(a.Seat, a.Tag) {
			g.announceSkill(a.Seat, a.Tag, "zhouqun")
			g.loseHP(a.Aim, 1)
		}
	}})
	packOnSlashDivert(func(g *room, source, target int, c *card, _ int) bool {
		if c == nil || c.UseFlags&trickMultipleTargets != 0 || g.ringDistance(source, target) <= 1 {
			return false
		}
		for _, owner := range g.livingTargets(func(i int) bool { return i != source && g.hasSkill(i, "ningwu") }) {
			g.announceSkill(owner, "ningwu", "zhouqun")
			if judged, ok := g.judge(source, "none"); ok {
				g.finishJudge(source, judged)
				if judged.rank() > c.rank() {
					g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Skill: "ningwu", Card: c.Kind, Detail: "凝雾"})
					return true
				}
			}
		}
		return false
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Kind != "fire" || e.Source < 0 {
			return false, nil
		}
		for _, owner := range g.livingTargets(func(i int) bool { return i != e.Source && g.hasSkill(i, "zhouyu_weather") }) {
			g.announceSkill(owner, "zhouyu_weather", "zhouqun")
			g.recordCombat(combatEvent{Type: "blocked", Source: e.Source, Target: e.Target, Skill: "zhouyu_weather", Card: "fire", Detail: "骤雨"})
			return true, nil
		}
		return false, nil
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Declared != "thunder" {
			return nil
		}
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "zhouyu_weather") }) {
			for _, target := range g.livingTargets(func(i int) bool { return i != step.Target && g.ringDistance(i, step.Target) == 1 }) {
				specs = append(specs, promptSpec{Key: "weather-loss", Tag: "zhouyu_weather", Seat: owner, Source: owner, Aim: target, Automatic: true})
			}
		}
		return specs
	})
	packOnDeathCleanup(func(g *room, target int) { g.setWeather(target, -1, "") })
}

func (g *room) offerWeather(seat int) {
	top := g.Deck[max(0, len(g.Deck)-3):]
	if len(top) > 0 {
		g.askPrompt(promptSpec{Key: "tianhou-show", Name: "天候", Text: "选一张展示，再选获得天气技能的角色", Seat: seat,
			Source: seat, Pool: slices.Clone(top), MinCards: 1, MaxCards: 1,
			Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1})
	}
}

func (g *room) setWeather(owner, target int, skill string) {
	p := &g.Players[owner]
	oldTarget, oldSkill := p.WeatherTarget-1, p.WeatherSkill
	p.WeatherTarget, p.WeatherSkill = target+1, skill
	if oldTarget >= 0 && oldSkill != "" && !g.hasOtherSeat(owner, func(i int) bool {
		return g.Players[i].WeatherTarget == oldTarget+1 && g.Players[i].WeatherSkill == oldSkill
	}) {
		q := &g.Players[oldTarget]
		q.AcquiredSkills = slices.DeleteFunc(q.AcquiredSkills, func(id string) bool { return id == oldSkill })
	}
	if target >= 0 && skill != "" && !slices.Contains(g.Players[target].AcquiredSkills, skill) {
		g.Players[target].AcquiredSkills = append(g.Players[target].AcquiredSkills, skill)
	}
}
