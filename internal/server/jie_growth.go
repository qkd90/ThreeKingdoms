package server

import "slices"

func init() {
	registerPackSkills(map[string]skillInfo{
		"jiaozhao_jie": {ID: "jiaozhao_jie", Name: "矫诏", Text: "出牌阶段限一次，可用一张牌当本轮无人使用过的基本牌或普通锦囊。第一次修改后改为每轮一次并解除牌名限制，第二次修改后无需材料。"},
		"danxin_jie":   {ID: "danxin_jie", Name: "殚心", Text: "受到伤害后，可按已经修改矫诏的次数摸牌，再将矫诏修改到下一阶段。"},
		"shibei_jie":   {ID: "shibei_jie", Name: "矢北", Text: "锁定技。开局获得三点护甲。每回合第一次受到伤害后回复一点体力，之后每次受伤再失去一点体力。"},
		"jianying_jie": {ID: "jianying_jie", Name: "渐营", Text: "出牌阶段，连续使用花色或点数相同的牌时，可以摸一张。此阶段还可以限一次将一张牌当基本牌，沿用上一张牌的花色。"},
	})
	packRole{role: general("jie_guohuanghou", "界郭皇后", packJie, "wei", "female", 3, "jiaozhao_jie", "danxin_jie")}.registerWithPortrait("guohuanghou")
	packRole{role: general("jie_jushou", "界沮授", packJie, "qun", "male", 3, "shibei_jie", "jianying_jie"),
		locked: []string{"shibei_jie"}}.registerWithPortrait("jushou")

	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if g.alive(step.Target) && g.hasSkill(step.Target, "danxin_jie") {
			return []promptSpec{{Key: "danxin_jie", Name: "殚心", Text: "可摸与既有修改次数等量的牌，并修改矫诏",
				Seat: step.Target, Source: step.Target, Skip: true}}
		}
		return nil
	})
	registerPrompt("danxin_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		g.announceSkill(a.Seat, a.Key)
		p := &g.Players[a.Seat]
		n := p.Counters["danxin-jie"]
		g.draw(a.Seat, n)
		p.mark("danxin-jie", min(n+1, 2))
	}, AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true }})
	packOnRoundReset(func(g *room, seat int) { delete(g.Players[seat].Counters, "jiaozhao-jie-round") })

	packOnGameStart(func(g *room) {
		for _, i := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "shibei_jie") }) {
			g.Players[i].Shield = 3
			g.announceSkill(i, "shibei_jie")
		}
	})

	for _, id := range []string{"jiaozhao_jie", "jianying_jie"} {
		virtual := func(p *player, kind string, material card) card {
			material.OriginalKind, material.Kind, material.ConvertedBy = material.Kind, kind, id
			if id == "jianying_jie" && slices.Contains([]string{spade, heart, club, diamond}, p.LastPlaySuit) {
				material.Suit = p.LastPlaySuit
			}
			return material
		}
		registerPackSkill(id, packSkill{
			Keep: true, Respond: id == "jiaozhao_jie",
			Actions: func(g *room, seat int) []skillAction {
				if !g.hasSkill(seat, id) {
					return nil
				}
				p := &g.Players[seat]
				level := p.Counters["danxin-jie"]
				if id == "jianying_jie" {
					level = 0
				}
				if level == 0 && p.Counters[id+":phase"] == g.PhaseNumber+1 || level > 0 && p.Counters["jiaozhao-jie-round"] > 0 {
					return nil
				}
				cost := 1
				if level >= 2 {
					cost = 0
				}
				materials := p.handAndGear()
				available := skillCardIDs(materials, func(c card) bool { return !g.qianxiBlocked(seat, c) })
				if cost > len(available) {
					return nil
				}
				var actions []skillAction
				for _, info := range cards {
					kind := info.ID
					if !isBasicKind(kind) && (id == "jianying_jie" || !isTrickKind(kind)) {
						continue
					}
					if id == "jiaozhao_jie" && level == 0 && g.UsedRoundKinds[cardNameKey(kind)] {
						continue
					}
					a, ok := g.declaredCardAction(seat, virtual(p, kind, card{}), level > 0, cost, available)
					if a.Aim == "eligible" && cost > 0 {
						var eligible [seatLimit]bool
						a.AllowedCards = nil
						for _, material := range materials {
							if !slices.Contains(available, material.ID) {
								continue
							}
							option, valid := g.declaredCardAction(seat, virtual(p, kind, material), level > 0, cost, nil)
							if valid {
								a.AllowedCards = append(a.AllowedCards, material.ID)
								for _, target := range option.EligibleTargets {
									eligible[target] = true
								}
							}
						}
						a.EligibleTargets = g.livingTargets(func(target int) bool { return eligible[target] })
						ok = len(a.AllowedCards) > 0
					}
					if ok {
						actions = append(actions, a)
					}
				}
				return actions
			},
			Use: func(g *room, seat int, m move, a skillAction, selected []card, targets []int) error {
				p := &g.Players[seat]
				level := p.Counters["danxin-jie"]
				if id == "jianying_jie" {
					level = 0
				}
				c := virtual(p, m.Choice, card{})
				if len(selected) == 1 {
					c = virtual(p, m.Choice, selected[0])
					c.Material = &selected
				}
				if len(targets) > 0 {
					resolved, err := g.cardTarget(seat, c, targets[0])
					if err != nil || resolved != targets[0] {
						return promptError("所选牌转化后不能指定该目标")
					}
				}
				if level > 0 {
					p.mark("jiaozhao-jie-round", 1)
				} else {
					p.mark(id+":phase", g.PhaseNumber+1)
				}
				if g.Pending {
					g.takeSkillCards(seat, selected, true)
					return g.resolveDeclaredResponse(seat, m, c, selected...)
				}
				return g.useDeclaredPlaying(seat, m, c, selected, targets)
			},
			Score: func(g *room, t aiTactics, a skillAction, selected []card, m *move) (float64, bool) {
				p := &g.Players[t.seat]
				cost := 0.0
				if len(selected) > 0 {
					material := selected[0]
					if a.Aim == "eligible" {
						material = card{}
						for _, candidate := range p.handAndGear() {
							if !slices.Contains(a.AllowedCards, candidate.ID) || candidate.Kind == a.Choice ||
								material.ID != 0 && aiCardValue(candidate) >= aiCardValue(material) {
								continue
							}
							if target, err := g.cardTarget(t.seat, virtual(p, a.Choice, candidate), m.Target); err == nil && target == m.Target {
								material = candidate
							}
						}
						if material.ID == 0 {
							return 0, false
						}
						m.CardIDs = []int{material.ID}
					}
					if material.Kind == a.Choice {
						return 0, false
					}
					cost = .45 * float64(aiCardValue(material))
				}
				switch a.Choice {
				case "ex_nihilo":
					return 5 - cost, true
				case "peach":
					return 5 - cost, p.HP < p.MaxHP
				case "slash", "fire_slash", "thunder_slash":
					return t.slashValue(nil, m.Target, 1) - cost, !g.sameTeam(t.seat, m.Target)
				case "duel":
					return 4.3 - cost, !g.sameTeam(t.seat, m.Target)
				}
				return 0, false
			},
		})
	}
}

func (g *room) declaredCardAction(seat int, c card, canRespond bool, cost int, allowed []int) (skillAction, bool) {
	p := &g.Players[seat]
	a := actionFor(c.ConvertedBy, c.Kind, cost, "")
	a.Name = skillCatalog[c.ConvertedBy].Name + "·" + cardByID(c.Kind).Name
	a.Equipment, a.AllowedCards = true, allowed
	if g.Pending {
		if !canRespond {
			return a, false
		}
		switch g.PendingKind {
		case "strike", "archery":
			return a, c.Kind == "jink"
		case "duel", "savage", "tiaoxin", "collateral", "blade":
			return a, isSlashKind(c.Kind) && !p.NoSlash
		case "dying":
			return a, c.Kind == "peach" || c.Kind == "analeptic" && g.PendingAim == seat
		case "nullify":
			return a, c.Kind == "nullification"
		}
		return a, false
	}
	if p.QiaoshuoLost && isTrickKind(c.Kind) || p.Counters["caishi-self"] == g.TurnNumber+1 && (c.Kind == "peach" || c.Kind == "ex_nihilo") {
		return a, false
	}
	switch {
	case c.Kind == "jink", c.Kind == "nullification":
		return a, false
	case c.Kind == "peach":
		return a, p.HP < p.MaxHP
	case c.Kind == "analeptic":
		return a, g.wineBlockReason(seat) == ""
	case isSlashKind(c.Kind), slices.Contains([]string{"duel", "snatch", "dismantlement", "collateral", "fire_attack", "iron_chain"}, c.Kind):
		a.Aim = "eligible"
		a.EligibleTargets = g.livingTargets(func(i int) bool {
			target, err := g.cardTarget(seat, c, i)
			return err == nil && target == i
		})
		return a, len(a.EligibleTargets) > 0
	}
	return a, true
}

func (g *room) useDeclaredPlaying(seat int, m move, c card, selected []card, targets []int) error {
	if len(targets) > 0 {
		m.Target = targets[0]
		if c.Kind == "collateral" {
			victim := g.collateralVictim(seat, m.Target, -1)
			if victim < 0 {
				return promptError("该持刀者没有合法的杀目标")
			}
			m.Targets = []int{m.Target, victim}
		}
	}
	return g.playEffectiveCard(seat, m, c, selected)
}
