package server

import "slices"

func init() {
	registerPackSkills(map[string]skillInfo{
		"hanzhan_jie": {ID: "hanzhan_jie", Name: "酣战", Text: "拼点前可令对方用随机手牌拼点。拼点后可获得点数最高的拼点杀。"},
		"leiji_jie":   {ID: "leiji_jie", Name: "雷击", Text: "使用或打出闪、使用闪电时，可进行一次判定。你的任意一次判定为黑桃时可令一名角色受两点雷电伤害。梅花时回复一点体力，并可令一名角色受一点雷电伤害。"},
		"guidao_jie":  {ID: "guidao_jie", Name: "鬼道", Text: "判定牌生效前，可用黑色手牌或装备改判并获得原判定牌。用黑桃二至九改判时，摸一张牌。"},
	})
	packRole{role: general("jie_taishici", "界太史慈", packJie, "wu", "male", 4, "tianyi", "hanzhan_jie")}.registerWithPortrait("taishici")
	packRole{role: general("jie_zhangjiao", "界张角", packJie, "qun", "male", 3, "leiji_jie", "guidao_jie", "huangtian")}.registerWithPortrait("zhangjiao")

	registerPrompt("hanzhan_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.PindianRandom |= 1 << a.Aim
			g.announceSkill(a.Seat, a.Key)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		return promptAnswer{Declined: g.sameTeam(s.Seat, s.Aim)}.base(s), true
	}})
	registerPrompt("hanzhan_jie-start", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) || !g.alive(a.Seat) {
			g.clearPindian()
			return
		}
		if g.PindianCard != nil && g.PindianRandom&(1<<a.Seat) == 0 {
			g.askPindian(a.Aim)
		} else {
			g.askPindian(a.Seat)
		}
	}})
	registerPrompt("hanzhan_jie-take", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, "hanzhan_jie")
			for _, c := range a.Pool {
				g.collectPlayed(a.Seat, &c)
			}
		}
	}, AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true }})

	packOnCardUsed(func(g *room, seat int, c card) {
		if c.Kind == "lightning" && g.hasSkill(seat, "leiji_jie") {
			g.queuePrompt(promptSpec{Key: "leiji_jie", Name: "雷击", Seat: seat, Source: seat, Skip: true,
				Text: "可以进行一次判定"})
		}
	})
	registerPrompt("leiji_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		g.announceSkill(a.Seat, a.Key)
		if c, ok := g.judge(a.Seat, "black"); ok {
			g.finishJudge(a.Seat, c)
		}
	}, AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true }})
	packOnJudgeDone(func(g *room, seat int, c card) bool {
		if !g.alive(seat) || !g.hasSkill(seat, "leiji_jie") {
			return false
		}
		suit := g.effectiveSuit(seat, c)
		if suit != spade && suit != club {
			return false
		}
		amount := 2
		if suit == club {
			amount = 1
			g.heal(seat, 1)
		}
		g.queuePrompt(promptSpec{Key: "leiji_jie-damage", Name: "雷击", Seat: seat, Source: seat, Amount: amount,
			Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1, Skip: true,
			Text: "可选择一名角色造成雷电伤害"})
		return false
	})
	registerPrompt("leiji_jie-damage", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				g.announceSkill(a.Seat, "leiji_jie")
				g.LastDamageCard, g.LastSlashCard = nil, nil
				g.damage(a.Seat, a.Targets[0], a.Amount, "thunder")
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			enemies := g.enemies(s.Seat)
			if len(enemies) == 0 {
				return promptAnswer{}, false
			}
			slices.SortStableFunc(enemies, func(a, b int) int { return g.Players[a].HP - g.Players[b].HP })
			return promptAnswer{Targets: enemies[:1]}.base(s), true
		},
	})
	packOnJudgeReplaced(func(g *room, owner, _ int, c card) {
		if g.hasSkill(owner, "guidao_jie") && g.effectiveSuit(owner, c) == spade && c.rank() >= 2 && c.rank() <= 9 {
			g.draw(owner, 1)
		}
	})
}
