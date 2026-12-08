package server

import (
	"fmt"
	"slices"
	"strconv"
)

func init() {
	registerPackSkills(map[string]skillInfo{
		"rende_jie":    {ID: "rende_jie", Name: "仁德", Text: "出牌阶段可向每名其他角色交牌一次。此阶段累计交出第二张牌时，可以视为使用一张基本牌。"},
		"guanxing_jie": {ID: "guanxing_jie", Name: "观星", Text: "准备阶段，可查看牌堆顶五张牌，少于四名存活角色时改为三张。把牌依次放到牌堆顶或底。若全部置底，结束阶段可以再观星。"},
		"xunxun_jie":   {ID: "xunxun_jie", Name: "恂恂", Text: "摸牌阶段开始时，可以从牌堆顶查看四张牌，选择两张置顶，其余置底。"},
		"wangxi_jie":   {ID: "wangxi_jie", Name: "忘隙", Text: "与另一名角色之间每造成或受到一点伤害后，可摸两张牌并将其中一张交给对方。"},
		"fangquan_jie": {ID: "fangquan_jie", Name: "放权", Text: "可跳过自己的出牌阶段。如此做后，弃牌阶段开始时可弃置一张手牌，令另一名角色执行一个额外回合。"},
		"kuanggu_jie":  {ID: "kuanggu_jie", Name: "狂骨", Text: "对距离不超过一的角色每造成一点伤害后，可回复一点体力或摸一张牌。"},
		"qimou_jie":    {ID: "qimou_jie", Name: "奇谋", Text: "限定技。出牌阶段，可失去任意点体力并摸等量牌，此回合到其他角色的距离减少等量，允许多用等量的杀。"},
		"wulie_jie":    {ID: "wulie_jie", Name: "武烈", Text: "限定技。结束阶段，可选择数名其他角色并失去等量体力。每名被选中者获得一枚烈，下一次受伤时消耗一枚烈防止该伤害。"},
		"hongyan_jie":  {ID: "hongyan_jie", Name: "红颜", Text: "你的黑桃牌视为红桃。若装备区有红桃牌，你按体力上限计算手牌上限。"},
		"piaoling_jie": {ID: "piaoling_jie", Name: "飘零", Text: "结束阶段可判定。若判出红桃，把该牌置顶或交给一名角色。若交给自己，再弃置一张牌。"},
	})
	for _, role := range []packRole{
		{role: general("jie_liubei", "界刘备", packJie, "shu", "male", 4, "rende_jie", "jijiang")},
		{role: general("jie_zhugeliang", "界诸葛亮", packJie, "shu", "male", 3, "kongcheng", "guanxing_jie")},
		{role: general("jie_lidian", "界李典", packJie, "wei", "male", 3, "xunxun_jie", "wangxi_jie")},
		{role: general("jie_liushan", "界刘禅", packJie, "shu", "male", 3, "xiangle", "fangquan_jie", "ruoyu")},
		{role: general("jie_guohuai", "界郭淮", packJie, "wei", "male", 4, "jingce")},
		{role: general("jie_weiyan", "界魏延", packJie, "shu", "male", 4, "kuanggu_jie", "qimou_jie"), noClone: []string{"qimou_jie"}},
		{role: general("jie_sunjian", "界孙坚", packJie, "wu", "male", 5, "yinghun", "wulie_jie"), noClone: []string{"wulie_jie"}},
		{role: general("jie_xiaoqiao", "界小乔", packJie, "wu", "female", 3, "hongyan_jie", "tianxiang", "piaoling_jie"), locked: []string{"hongyan_jie"}},
	} {
		role.registerWithPortrait(draftHeroKey(role.role.ID))
	}

	registerPackSkill("rende_jie", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "rende_jie") || len(p.Hand) == 0 {
				return nil
			}
			targets := g.livingTargets(func(other int) bool {
				return other != seat && p.Counters[fmt.Sprintf("rende-jie:%d", other)] != g.PhaseNumber+1
			})
			if len(targets) == 0 {
				return nil
			}
			a := actionFor("rende_jie", "", 0, "eligible")
			a.Min, a.Max, a.EligibleTargets = 1, len(p.Hand), targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, cards []card, targets []int) error {
			target := targets[0]
			p := &g.Players[seat]
			p.mark(fmt.Sprintf("rende-jie:%d", target), g.PhaseNumber+1)
			if p.Counters["rende-jie-phase"] != g.PhaseNumber+1 {
				p.mark("rende-jie-phase", g.PhaseNumber+1)
				p.mark("rende-jie-count", 0)
			}
			before := p.Counters["rende-jie-count"]
			p.mark("rende-jie-count", before+len(cards))
			for _, c := range cards {
				g.removeCard(seat, c)
			}
			g.receiveCards(target, cards...)
			g.receivedFrom(target, seat, len(cards))
			g.recordCombat(combatEvent{Type: "give", Source: seat, Target: target, Skill: "rende_jie", Count: len(cards)})
			if before < 2 && before+len(cards) >= 2 {
				var opts []string
				if p.HP < p.MaxHP && p.Counters["caishi-self"] != g.TurnNumber+1 {
					opts = append(opts, "桃")
				}
				if g.wineBlockReason(seat) == "" {
					opts = append(opts, "酒")
				}
				if _, err := g.cardTarget(seat, card{Kind: "slash"}, -1); err == nil {
					opts = append(opts, "杀", "火杀", "雷杀")
				}
				if len(opts) > 0 {
					g.askPrompt(promptSpec{Key: "rende_jie-basic", Name: "仁德", Seat: seat, Source: seat, Options: opts, Skip: true,
						Text: "可视为使用一种基本牌"})
				}
			}
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			p := &g.Players[t.seat]
			return 3, g.sameTeam(t.seat, m.Target) && (p.HP < p.MaxHP || len(p.Hand) > p.HP)
		},
	})
	registerPrompt("rende_jie-basic", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			kind := map[string]string{"桃": "peach", "酒": "analeptic", "杀": "slash", "火杀": "fire_slash", "雷杀": "thunder_slash"}[a.Option]
			if !isSlashKind(kind) {
				if err := g.playEffectiveCard(a.Seat, move{Action: "play", Target: a.Seat}, card{Kind: kind, ConvertedBy: "rende_jie"}, nil); err != nil {
					g.record("「仁德」未能使用基本牌：" + err.Error())
				}
				return
			}
			targets := g.livingTargets(func(other int) bool {
				resolved, err := g.cardTarget(a.Seat, card{Kind: kind}, other)
				return err == nil && resolved == other
			})
			if len(targets) > 0 {
				g.askPrompt(promptSpec{Key: "rende_jie-slash", Name: "仁德", Seat: a.Seat, Source: a.Seat, CardKind: kind,
					MinTargets: 1, MaxTargets: 1, Eligible: targets, Text: "选择这张杀的目标", Skip: true})
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			for _, opt := range []string{"桃", "火杀", "雷杀", "杀"} {
				if slices.Contains(spec.Options, opt) {
					a.Option = opt
					return a, true
				}
			}
			a.Declined = true
			return a, true
		},
	})
	registerPrompt("rende_jie-slash", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				if err := g.playEffectiveCard(a.Seat, move{Action: "play", Target: a.Targets[0]}, card{Kind: a.CardKind, ConvertedBy: "rende_jie"}, nil); err != nil {
					g.record("「仁德」未能使用杀：" + err.Error())
				}
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			for _, other := range spec.Eligible {
				if !g.sameTeam(spec.Seat, other) {
					a.Targets = []int{other}
					return a, true
				}
			}
			a.Declined = true
			return a, true
		},
	})

	for _, timing := range []string{"prepare", "end"} {
		packOn(timing, "guanxing_jie", func(g *room, seat int) []promptSpec {
			if !g.hasSkill(seat, "guanxing_jie") || len(g.Deck)+len(g.Discard) == 0 {
				return nil
			}
			if timing == "prepare" {
				delete(g.Players[seat].Counters, "guanxing-jie-bottom")
			} else if g.Players[seat].Counters["guanxing-jie-bottom"] != g.TurnNumber+1 {
				return nil
			}
			count := 5
			if len(g.livingTargets(func(int) bool { return true })) < 4 {
				count = 3
			}
			return []promptSpec{{Key: "guanxing_jie", Name: "观星", Seat: seat, Source: seat, Tag: timing, Amount: count,
				Skip: true, Text: fmt.Sprintf("可查看牌堆顶 %d 张牌并按顺序放回顶或底", count)}}
		})
	}
	registerPrompt("guanxing_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			var pool []card
			for range a.Amount {
				if c, ok := g.takeTop(); ok {
					pool = append(pool, c)
				}
			}
			if len(pool) == 0 {
				return
			}
			g.announceSkill(a.Seat, "guanxing_jie")
			g.Players[a.Seat].mark("guanxing-jie-bottom", g.TurnNumber+1)
			g.jieGuanxingPlace(a.Seat, pool)
		},
	})
	registerPrompt("guanxing_jie-place", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			selected := a.Cards[0]
			if a.Option == "置顶" {
				g.Deck = append(g.Deck, selected)
				delete(g.Players[a.Seat].Counters, "guanxing-jie-bottom")
			} else {
				g.Deck = append([]card{selected}, g.Deck...)
			}
			g.jieGuanxingPlace(a.Seat, slices.DeleteFunc(a.Pool, func(c card) bool { return c.ID == selected.ID }))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Option: "置底"}.base(spec)
			pool := jieHillCheapest(spec.Pool, len(spec.Pool))
			a.Cards = pool[:1]
			if aiCardValue(pool[0]) >= 6 && g.TablePhase != "end" {
				a.Option = "置顶"
			}
			return a, true
		},
	})

	packOn("draw-start", "xunxun_jie", func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, "xunxun_jie") || len(g.Deck)+len(g.Discard) < 3 {
			return nil
		}
		return []promptSpec{{Key: "xunxun_jie", Name: "恂恂", Seat: seat, Source: seat, Skip: true, Text: "可查看四张牌并选择两张置于牌堆顶"}}
	})
	registerPrompt("xunxun_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			var pool []card
			for range 4 {
				if c, ok := g.takeTop(); ok {
					pool = append(pool, c)
				}
			}
			count := min(2, len(pool))
			if count > 0 {
				g.announceSkill(a.Seat, "xunxun_jie")
				g.askPrompt(promptSpec{Key: "xunxun_jie-place", Name: "恂恂", Seat: a.Seat, Source: a.Seat, Pool: pool, PoolOwned: true,
					MinCards: count, MaxCards: count, Text: "选择置顶的牌，其余牌置底"})
			}
		},
	})
	registerPrompt("xunxun_jie-place", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			for _, c := range a.Pool {
				if !slices.Contains(a.Cards, c) {
					g.Deck = append([]card{c}, g.Deck...)
				}
			}
			for i := len(a.Cards) - 1; i >= 0; i-- {
				g.Deck = append(g.Deck, a.Cards[i])
			}
		},
		AI: func(_ *room, spec promptSpec) (promptAnswer, bool) {
			pool := jieHillCheapest(spec.Pool, len(spec.Pool))
			return promptAnswer{Cards: pool[len(pool)-spec.MaxCards:]}.base(spec), true
		},
	})

	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		var specs []promptSpec
		if step.Source == step.Target || !g.alive(step.Source) || !g.alive(step.Target) {
			return nil
		}
		for range step.Damage {
			for _, pair := range [][2]int{{step.Source, step.Target}, {step.Target, step.Source}} {
				if g.hasSkill(pair[0], "wangxi_jie") {
					specs = append(specs, promptSpec{Key: "wangxi_jie", Name: "忘隙", Seat: pair[0], Source: pair[0], Aim: pair[1], Skip: true,
						Text: "可摸两张牌，并交给对方其中一张"})
				}
			}
			if g.hasSkill(step.Source, "kuanggu_jie") && g.distance(step.Source, step.Target) <= 1 {
				options := []string{"摸一张牌"}
				if p := &g.Players[step.Source]; p.HP < p.MaxHP {
					options = append(options, "回复一点体力")
				}
				specs = append(specs, promptSpec{Key: "kuanggu_jie", Name: "狂骨", Seat: step.Source, Source: step.Source, Options: options, Skip: true})
			}
		}
		return specs
	})
	registerPrompt("wangxi_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			var cards []card
			for range 2 {
				if c, ok := g.takeTop(); ok {
					cards = append(cards, c)
				}
			}
			if len(cards) > 0 {
				g.announceSkill(a.Seat, "wangxi_jie")
				g.recordCombat(combatEvent{Type: "draw", Source: -1, Target: a.Seat, Count: len(cards)})
				g.receiveCards(a.Seat, cards...)
				g.askPrompt(promptSpec{Key: "wangxi_jie-give", Name: "忘隙", Seat: a.Seat, Source: a.Seat, Aim: a.Aim,
					AllowedCards: skillCardIDs(cards, func(card) bool { return true }), MinCards: 1, MaxCards: 1,
					Text: "选择刚摸的牌中的一张交给对方"})
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !g.sameTeam(spec.Seat, spec.Aim) && len(g.Players[spec.Aim].Hand) == 0}.base(spec), true
		},
	})
	registerPrompt("wangxi_jie-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			c := a.Cards[0]
			g.removeCard(a.Seat, c)
			g.receiveCards(a.Aim, c)
			g.receivedFrom(a.Aim, a.Seat, 1)
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Skill: "wangxi_jie", Count: 1})
		},
	})
	registerPrompt("kuanggu_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.announceSkill(a.Seat, "kuanggu_jie")
			if a.Option == "回复一点体力" {
				g.heal(a.Seat, 1)
			} else {
				g.draw(a.Seat, 1)
			}
		},
		AI: func(_ *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: spec.Options[len(spec.Options)-1]}.base(spec), true
		},
	})

	packOn("play-start", "fangquan_jie", func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, "fangquan_jie") {
			return []promptSpec{{Key: "fangquan_jie", Name: "放权", Seat: seat, Source: seat, Skip: true, Text: "可跳过出牌阶段"}}
		}
		return nil
	})
	registerPrompt("fangquan_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				g.announceSkill(a.Seat, "fangquan_jie")
				p := &g.Players[a.Seat]
				p.SkipPlay = true
				p.mark("fangquan-jie", g.TurnNumber+1)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: len(g.allies(spec.Seat)) == 0 || len(g.Players[spec.Seat].Hand) != 1}.base(spec), true
		},
	})
	packOn("discard", "fangquan_jie", func(g *room, seat int) []promptSpec {
		if p := &g.Players[seat]; p.Counters["fangquan-jie"] == g.TurnNumber+1 && len(p.Hand) > 0 {
			targets := g.livingTargets(func(other int) bool { return other != seat })
			if len(targets) > 0 {
				return []promptSpec{{Key: "fangquan_jie-give", Name: "放权", Seat: seat, Source: seat, Skip: true,
					MinCards: 1, MaxCards: 1, MinTargets: 1, MaxTargets: 1, Eligible: targets, Text: "可弃置一张手牌，令另一名角色执行额外回合"}}
			}
		}
		return nil
	})
	registerPrompt("fangquan_jie-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				g.takeSkillCards(a.Seat, a.Cards)
				g.ExtraTurnTarget = a.Targets[0] + 1
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			for _, other := range spec.Eligible {
				if g.sameTeam(spec.Seat, other) {
					a.Targets = []int{other}
					a.Cards = jieHillCheapest(g.Players[spec.Seat].Hand, 1)
					return a, true
				}
			}
			a.Declined = true
			return a, true
		},
	})

	registerPackSkill("qimou_jie", packSkill{
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "qimou_jie") || slices.Contains(p.LimitedSkills, "qimou_jie") {
				return nil
			}
			var options []skillAction
			for n := 1; n <= p.HP; n++ {
				a := actionFor("qimou_jie", strconv.Itoa(n), 0, "")
				a.Name = fmt.Sprintf("奇谋·失去 %d 点体力", n)
				options = append(options, a)
			}
			return options
		},
		Use: func(g *room, seat int, action move, _ skillAction, _ []card, _ []int) error {
			amount, err := strconv.Atoi(action.Choice)
			p := &g.Players[seat]
			if err != nil || amount < 1 || amount > p.HP {
				return promptError("请选择实际失去的体力值")
			}
			p.LimitedSkills = append(p.LimitedSkills, "qimou_jie")
			g.queuePrompt(promptSpec{Key: "qimou_jie-finish", Seat: seat, Source: seat, Amount: amount, Automatic: true})
			g.loseHP(seat, amount)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, _ []card, _ *move) (float64, bool) {
			return 5, info.Choice == "1" && g.Players[t.seat].HP >= 3 && len(g.Players[t.seat].Hand) <= 3
		},
	})
	registerPrompt("qimou_jie-finish", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && g.alive(a.Seat) {
				g.draw(a.Seat, a.Amount)
				p := &g.Players[a.Seat]
				p.QimouBonus += a.Amount
				p.ExtraSlash += a.Amount
			}
		},
	})

	packOn("end", "wulie_jie", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.hasSkill(seat, "wulie_jie") || slices.Contains(p.LimitedSkills, "wulie_jie") {
			return nil
		}
		targets := g.livingTargets(func(other int) bool { return other != seat })
		if count := min(p.HP, len(targets)); count > 0 {
			return []promptSpec{{Key: "wulie_jie", Name: "武烈", Seat: seat, Source: seat, Skip: true, MinTargets: 1, MaxTargets: count,
				Eligible: targets, Text: "可选择要保护的其他角色，每选一名便失去一点体力"}}
		}
		return nil
	})
	registerPrompt("wulie_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				p := &g.Players[a.Seat]
				p.LimitedSkills = append(p.LimitedSkills, "wulie_jie")
				g.announceSkill(a.Seat, "wulie_jie")
				for _, other := range a.Targets {
					target := &g.Players[other]
					target.mark("wulie-jie", target.Counters["wulie-jie"]+1)
					g.record(g.battleLogName(other) + " 获得一枚「烈」")
				}
				g.loseHP(a.Seat, len(a.Targets))
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			if g.Players[spec.Seat].HP > 2 {
				for _, other := range spec.Eligible {
					if g.sameTeam(spec.Seat, other) && g.Players[other].HP <= 2 && g.Players[other].Counters["wulie-jie"] == 0 {
						a.Targets = []int{other}
						return a, true
					}
				}
			}
			a.Declined = true
			return a, true
		},
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		p := &g.Players[e.Target]
		if marks := p.Counters["wulie-jie"]; marks > 0 && e.Amount > 0 {
			p.mark("wulie-jie", marks-1)
			g.record(g.battleLogName(e.Target) + " 消耗一枚「烈」，防止本次伤害")
			return true, nil
		}
		return false, nil
	})

	packOnHandLimit(func(g *room, seat int) int {
		p := &g.Players[seat]
		if g.hasSkill(seat, "hongyan_jie") && !g.hasSkill(seat, "yingzi") &&
			slices.ContainsFunc(p.equipment(), func(c card) bool { return g.effectiveSuit(seat, c) == heart }) {
			return max(0, p.MaxHP-max(0, p.HP))
		}
		return 0
	})
	packOn("end", "piaoling_jie", func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, "piaoling_jie") && len(g.Deck)+len(g.Discard) > 0 {
			return []promptSpec{{Key: "piaoling_jie", Name: "飘零", Seat: seat, Source: seat, Skip: true, Text: "可判定，红桃时可把判定牌置顶或交给一名角色"}}
		}
		return nil
	})
	registerPrompt("piaoling_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.announceSkill(a.Seat, "piaoling_jie")
			c, ok := g.judge(a.Seat, "heart")
			if !ok {
				return
			}
			if g.effectiveSuit(a.Seat, c) != heart {
				g.finishJudge(a.Seat, c)
				return
			}
			g.askPrompt(promptSpec{Key: "piaoling_jie-place", Name: "飘零", Seat: a.Seat, Source: a.Seat, Options: []string{"置顶", "交给一名角色"},
				Pool: []card{c}, PoolOwned: true, Text: "选择如何处理这张红桃判定牌"})
		},
	})
	registerPrompt("piaoling_jie-place", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Option == "置顶" {
				g.Deck = append(g.Deck, a.Pool...)
				return
			}
			g.askPrompt(promptSpec{Key: "piaoling_jie-give", Name: "飘零", Seat: a.Seat, Source: a.Seat,
				Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1,
				Pool: a.Pool, PoolOwned: true, Text: "选择获得这张判定牌的角色"})
		},
	})
	registerPrompt("piaoling_jie-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			target := a.Targets[0]
			g.receiveCards(target, a.Pool...)
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: target, Skill: "piaoling_jie", Count: len(a.Pool)}, a.Pool...)
			if target == a.Seat {
				g.askPrompt(promptSpec{Key: "piaoling_jie-discard", Name: "飘零", Seat: a.Seat, Source: a.Seat,
					Equipment: true, MinCards: 1, MaxCards: 1, Text: "获得判定牌后，弃置一张牌"})
			}
		},
	})
	registerPrompt("piaoling_jie-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) { g.takeSkillCards(a.Seat, a.Cards) },
	})
}

func (g *room) jieGuanxingPlace(seat int, pool []card) {
	if len(pool) > 0 {
		g.askPrompt(promptSpec{Key: "guanxing_jie-place", Name: "观星", Seat: seat, Source: seat, Options: []string{"置顶", "置底"},
			Pool: pool, PoolOwned: true, MinCards: 1, MaxCards: 1, Text: "选择一张牌放到牌堆顶或底。最后一张置顶的牌最先被摸到"})
	}
}
