package server

import (
	"fmt"
	"net/http"
	"slices"
)

const (
	kwChuli     = "guo_2045_2"
	kwLuanji    = "guo_2048_1"
	kwLeiji     = "guo_2052_1"
	kwBeige     = "guo_2053_1"
	kwDuanchang = "guo_2053_2"
	kwXiongyi   = "guo_2054_2"
	kwMingshi   = "guo_2055_1"
	kwLirang    = "guo_2055_2"
	kwShuangren = "guo_2056_1"
	kwSijian    = "guo_2057_1"
	kwSuishi    = "guo_2057_2"
	kwKuangfu   = "guo_2058_1"
	kwHuoshui   = "guo_2059_1"
	kwQingcheng = "guo_2059_2"
	kwZhendu    = "guo_2060_1"
	kwQiluan    = "guo_2060_2"
)

const (
	kwHandCount = "guo-qun-hand-count"
	kwHandOnly  = "guo-qun-hand-only"
)

// 名册文件在本文件之后初始化。别名登记只读取目录，这里先放临时目录项，
// 登记后立即移除，正式技能文本仍统一由 kingdomWarRoster 的 init 写入。
func kwRegisterAliases(entries map[string]string) {
	var temporary []string
	for id := range entries {
		if skillCatalog[id].ID == "" {
			skillCatalog[id] = skillInfo{ID: id, Name: "国战技能"}
			temporary = append(temporary, id)
		}
	}
	registerKingdomWarSkillAliases(entries)
	for _, id := range temporary {
		delete(skillCatalog, id)
	}
}

func kwOtherTargets(g *room, seat int, pred func(int) bool) []int {
	return g.livingTargets(func(other int) bool { return other != seat && (pred == nil || pred(other)) })
}

func kwTargetFaction(g *room, seat int) string {
	p := &g.Players[seat]
	if p.Faction == "" {
		return fmt.Sprintf("unknown:%d", seat)
	}
	if p.Ambitious {
		return fmt.Sprintf("ambitious:%d", seat)
	}
	return p.Faction
}

func kwValidFactionTargets(g *room, targets []int) bool {
	seen := make(map[string]bool, len(targets))
	for _, target := range targets {
		key := kwTargetFaction(g, target)
		if seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}

func kwBothRevealed(p *player) bool {
	return p.Role != "" && p.SubRole != "" && p.MainRevealed && p.SubRevealed
}

func kwConcealRole(g *room, target int, secondary bool, skill string) bool {
	p := &g.Players[target]
	roleID, position := p.Role, "主将"
	if secondary {
		roleID, position = p.SubRole, "副将"
	}
	if roleByID(roleID) == nil || secondary && !p.SubRevealed || !secondary && !p.MainRevealed {
		return false
	}
	if secondary {
		p.SubRevealed = false
	} else {
		p.MainRevealed = false
	}
	g.record(fmt.Sprintf("%s 因「%s」暗置了 %s 的%s", g.battleLogName(g.Turn), skillCatalog[skill].Name, p.Name, position))
	g.recordCombat(combatEvent{Type: "reveal", Source: g.Turn, Target: target, Role: roleID, Skill: skill, Detail: "暗置" + position})
	return true
}

func kwLowestPromptCard(g *room, spec promptSpec) []card {
	cards := g.aiPromptMaterial(spec, 1, false)
	return cards
}

func kwOfferSijian(g *room, seat int) {
	if !g.alive(seat) || !g.hasSkill(seat, kwSijian) {
		return
	}
	targets := kwOtherTargets(g, seat, func(other int) bool {
		return len(g.Players[other].handAndGear()) > 0
	})
	if len(targets) == 0 {
		return
	}
	g.queuePrompt(promptSpec{Key: "guo-qun-sijian", Name: "死谏", Seat: seat, Source: seat, Skip: true,
		Text: "你失去了最后的手牌，可弃置一名其他角色的一张牌", Eligible: targets, MinTargets: 1, MaxTargets: 1})
}

// 手牌轨迹只使用可持久化计数。旧手牌编号还覆盖了失去最后手牌后立即摸牌的流程。
func kwSyncHand(g *room, seat int, mayTrigger bool) {
	if seat < 0 || seat >= g.seatCount() {
		return
	}
	p := &g.Players[seat]
	before := p.Counters[kwHandCount] - 1
	onlyID := p.Counters[kwHandOnly]
	now := len(p.Hand)
	lostLast := mayTrigger && before > 0 && now == 0
	if mayTrigger && before == 1 && onlyID > 0 && now > 0 &&
		!slices.ContainsFunc(p.Hand, func(c card) bool { return c.ID == onlyID }) {
		lostLast = true
	}
	p.mark(kwHandCount, now+1)
	if now == 1 {
		p.mark(kwHandOnly, p.Hand[0].ID)
	} else {
		p.mark(kwHandOnly, 0)
	}
	if lostLast {
		kwOfferSijian(g, seat)
	}
}

func kwJinkResponse(g *room, seat int, c card) bool {
	if !g.Pending || g.PendingTarget != seat || g.PendingKind != "strike" && g.PendingKind != "archery" {
		return false
	}
	return c.Kind == "jink" || g.playableAs(seat, c) == "jink"
}

func kwLeijiOffer(g *room, seat int) {
	if !g.alive(seat) || !g.hasSkill(seat, kwLeiji) {
		return
	}
	targets := kwOtherTargets(g, seat, nil)
	if len(targets) == 0 {
		return
	}
	g.queuePrompt(promptSpec{Key: "guo-qun-leiji", Name: "雷击", Seat: seat, Source: seat, Skip: true,
		Text:     "你使用或打出了【闪】，可令一名其他角色判定；若为黑桃，你对其造成2点雷电伤害",
		Eligible: targets, MinTargets: 1, MaxTargets: 1})
}

func kwSkilllessRoleID(id string) string { return id + "_skillless" }

func kwBreakOneRole(g *room, killer int, secondary bool) {
	p := &g.Players[killer]
	if secondary {
		p.SubRole = kwSkilllessRoleID(p.SubRole)
	} else {
		p.Role = kwSkilllessRoleID(p.Role)
	}
}

func init() {
	kwRegisterAliases(map[string]string{
		"guo_2045_1": "jijiu",
		"guo_2046_1": "wushuang",
		"guo_2047_1": "biyue",
		"guo_2047_2": "lijian",
		"guo_2049_1": "shuangxiong",
		"guo_2050_1": "wansha",
		"guo_2050_2": "luanwu",
		"guo_2050_3": "weimu",
		"guo_2051_1": "mashu",
		"guo_2051_2": "jianchu",
		"guo_2054_1": "mashu",
	})

	// 主动技的正式文本由随后的名册初始化登记；这里只开放 packSkill 注册资格。
	for _, id := range []string{kwChuli, kwLuanji, kwXiongyi, kwQingcheng} {
		packSkillTexts[id] = true
	}
	for _, id := range []string{
		"guo_2046_1", "guo_2050_1", "guo_2050_3", "guo_2051_1", kwDuanchang,
		"guo_2054_1", kwMingshi, kwSuishi, kwHuoshui,
	} {
		lockedSkills[id] = true
	}
	for _, id := range []string{"guo_2050_2", kwXiongyi} {
		incarnationExcluded[id] = true
	}

	// 断肠的内部替身保留单张武将的姓名、势力、性别、阴阳鱼和素材，只移除该将技能。
	// 替身不可参与选将；原将在名册注册后由 zz_pack_art 补齐共用素材。
	for _, entry := range kingdomWarRoster {
		id := fmt.Sprintf("guo_%d", entry.gid)
		role := general(kwSkilllessRoleID(id), entry.name, "kingdom-internal", entry.kingdom, entry.gender, int(entry.hp+0.5))
		role.HPFish = int(entry.hp * 2)
		role.RulesPending = true
		packRole{role: role}.registerWithPortrait(id)
	}

	registerPackSkill(kwChuli, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, kwChuli) || slices.Contains(p.UsedSkills, kwChuli) || len(p.handAndGear()) == 0 {
				return nil
			}
			a := actionFor(kwChuli, "", 1, "eligible")
			a.Equipment = true
			a.EligibleTargets = kwOtherTargets(g, seat, func(other int) bool {
				return len(g.Players[other].handAndGear()) > 0
			})
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			a.Targets, a.MinTargets = len(a.EligibleTargets), 1
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, info skillAction, selected []card, targets []int) error {
			if len(targets) == 0 || !kwValidFactionTargets(g, targets) {
				return requestError{http.StatusBadRequest, "除疠目标的势力须各不相同"}
			}
			for _, target := range targets {
				if target == seat || !g.alive(target) || len(g.Players[target].handAndGear()) == 0 {
					return requestError{http.StatusBadRequest, "除疠目标须为有牌的其他存活角色"}
				}
			}
			p := &g.Players[seat]
			p.UsedSkills = append(p.UsedSkills, info.ID)
			var draw []int
			if g.effectiveSuit(seat, selected[0]) == spade {
				draw = append(draw, seat)
			}
			g.takeSkillCards(seat, selected)
			for _, target := range targets {
				c, ok := g.randomCard(target)
				if !ok {
					continue
				}
				if g.effectiveSuit(target, c) == spade {
					draw = append(draw, target)
				}
				g.removeCard(target, c)
				g.discardCards(seat, target, c)
				g.onCardLost(target, c)
				g.noteDiscarded(target, c)
			}
			for _, target := range draw {
				if g.alive(target) {
					g.draw(target, 1)
				}
			}
			g.record(fmt.Sprintf("「除疠」弃置了 %d 名其他角色的牌，%d 名角色因黑桃牌摸牌", len(targets), len(draw)))
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			seat := t.seat
			if m.Target < 0 || g.sameTeam(seat, m.Target) {
				return 0, false
			}
			m.Targets = []int{m.Target}
			seen := map[string]bool{kwTargetFaction(g, m.Target): true}
			for _, other := range info.EligibleTargets {
				key := kwTargetFaction(g, other)
				if other != m.Target && !g.sameTeam(seat, other) && !seen[key] {
					seen[key] = true
					m.Targets = append(m.Targets, other)
				}
			}
			score := 3*float64(len(m.Targets)) - .45*float64(aiCardValue(selected[0]))
			if g.effectiveSuit(seat, selected[0]) == spade {
				score += 1.5
			}
			return score, true
		},
	})

	registerPackSkill(kwLuanji, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, kwLuanji) || len(g.Players[seat].Hand) < 2 {
				return nil
			}
			a := actionFor(kwLuanji, "", 2, "")
			a.AllowedCards = skillCardIDs(g.Players[seat].Hand, func(c card) bool {
				suit := g.effectiveSuit(seat, c)
				return g.Players[seat].Counters["guo-luanji:"+suit] != g.TurnNumber+1
			})
			if len(a.AllowedCards) < 2 {
				return nil
			}
			return []skillAction{a}
		},
		Valid: func(g *room, seat int, _ skillAction, selected []card) bool {
			if len(selected) != 2 {
				return false
			}
			for _, c := range selected {
				suit := g.effectiveSuit(seat, c)
				if g.Players[seat].Counters["guo-luanji:"+suit] == g.TurnNumber+1 || g.qianxiBlocked(seat, c) || g.fuhunJieBlocked(seat, c) {
					return false
				}
			}
			return true
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, _ []int) error {
			p := &g.Players[seat]
			played := card{Kind: "archery_attack", ConvertedBy: info.ID, Material: &selected}
			for _, c := range selected {
				p.mark("guo-luanji:"+g.effectiveSuit(seat, c), g.TurnNumber+1)
			}
			if first, second := g.effectiveSuit(seat, selected[0]), g.effectiveSuit(seat, selected[1]); first == second {
				played.Suit, played.Rank = first, selected[0].rank()
			} else {
				played.Suit = "none"
			}
			return g.playEffectiveCard(seat, action, played, selected)
		},
		Score: func(g *room, t aiTactics, _ skillAction, selected []card, _ *move) (float64, bool) {
			played := card{Kind: "archery_attack", Suit: "none"}
			if first, second := g.effectiveSuit(t.seat, selected[0]), g.effectiveSuit(t.seat, selected[1]); first == second {
				played.Suit = first
			}
			cost := .45 * float64(aiCardValue(selected[0])+aiCardValue(selected[1]))
			return t.areaValue("archery_attack", g.isBlack(t.seat, played), false) - cost, true
		},
	})

	registerPackSkill(kwXiongyi, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, kwXiongyi) || p.Faction == "" || slices.Contains(p.LimitedSkills, kwXiongyi) {
				return nil
			}
			return []skillAction{actionFor(kwXiongyi, "", 0, "")}
		},
		Use: func(g *room, seat int, _ move, info skillAction, _ []card, _ []int) error {
			p := &g.Players[seat]
			p.LimitedSkills = append(p.LimitedSkills, info.ID)
			count := 0
			for other := range g.seatCount() {
				if g.alive(other) && g.kingdomWarSameTeam(seat, other) {
					g.draw(other, 3)
					count++
				}
			}
			factions := make(map[string]int)
			for other := range g.seatCount() {
				if g.alive(other) && g.Players[other].Faction != "" {
					factions[kwTargetFaction(g, other)]++
				}
			}
			mine := factions[kwTargetFaction(g, seat)]
			smallest := mine > 0
			for _, size := range factions {
				if size < mine {
					smallest = false
					break
				}
			}
			if smallest {
				g.heal(seat, 1)
			}
			g.record(fmt.Sprintf("%s 发动「雄异」，%d 名同势力角色各摸三张牌", p.battleLogName(), count))
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) {
			count := 0
			for other := range g.seatCount() {
				if g.alive(other) && g.kingdomWarSameTeam(t.seat, other) {
					count++
				}
			}
			score := 2.4 * float64(count)
			if p := &g.Players[t.seat]; p.HP < p.MaxHP {
				score += 2.5
			}
			return score, count > 0
		},
	})

	registerPackSkill(kwQingcheng, packSkill{
		Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, kwQingcheng) {
				return nil
			}
			allowed := skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return g.isBlack(seat, c) })
			if len(allowed) == 0 {
				return nil
			}
			targets := kwOtherTargets(g, seat, func(other int) bool { return kwBothRevealed(&g.Players[other]) })
			if len(targets) == 0 {
				return nil
			}
			var actions []skillAction
			for _, choice := range []string{"main", "sub"} {
				a := actionFor(kwQingcheng, choice, 1, "eligible")
				a.Name = "倾城·暗置" + map[string]string{"main": "主将", "sub": "副将"}[choice]
				a.Equipment, a.AllowedCards, a.EligibleTargets = true, allowed, targets
				actions = append(actions, a)
			}
			return actions
		},
		Valid: func(g *room, seat int, _ skillAction, selected []card) bool {
			return len(selected) == 1 && g.isBlack(seat, selected[0])
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			target := targets[0]
			if !kwBothRevealed(&g.Players[target]) || !kwConcealRole(g, target, action.Choice == "sub", info.ID) {
				return requestError{http.StatusConflict, "目标的当前武将明置状态已变化"}
			}
			if !isEquipKind(selected[0].Kind) || !g.isBlack(seat, selected[0]) {
				return nil
			}
			eligible := kwOtherTargets(g, seat, func(other int) bool {
				return other != target && kwBothRevealed(&g.Players[other])
			})
			if len(eligible) > 0 {
				g.askPrompt(promptSpec{Key: "guo-qun-qingcheng-second", Name: "倾城", Seat: seat, Source: seat, Amount: target + 1,
					Text: "因弃置黑色装备牌，可再暗置另一名角色的一张武将牌", Options: []string{"主将", "副将"}, Skip: true,
					Eligible: eligible, MinTargets: 1, MaxTargets: 1})
			}
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, selected []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			score := 5.0 - .4*float64(aiCardValue(selected[0]))
			if isEquipKind(selected[0].Kind) {
				score += 3
			}
			return score, true
		},
	})

	packOnCardLost(func(g *room, seat int, c card) {
		kwSyncHand(g, seat, true)
		if kwJinkResponse(g, seat, c) {
			kwLeijiOffer(g, seat)
			if g.PendingKind == "strike" {
				g.Players[seat].mark("guo-leiji-entity", g.AttackSequence+1)
			}
			if g.PendingKind == "archery" && g.LastDamageCard != nil && g.LastDamageCard.ConvertedBy == kwLuanji {
				source := g.PendingSource
				if source >= 0 && source != seat && g.kingdomWarSameTeam(source, seat) {
					g.queuePrompt(promptSpec{Key: "guo-qun-luanji-draw", Name: "乱击", Seat: seat, Source: source, Skip: true,
						Text: "你打出【闪】响应了同势力袁绍的【万箭齐发】，可摸一张牌"})
				}
			}
		}
	})
	packOnCardUsed(func(g *room, seat int, _ card) { kwSyncHand(g, seat, true) })
	packOnDiscard(func(g *room, seat int, cards []card) {
		kwSyncHand(g, seat, true)
		if !g.hasSkill(seat, kwLirang) {
			return
		}
		for i := len(cards) - 1; i >= 0; i-- {
			c := cards[i]
			if !slices.ContainsFunc(g.Discard, func(inPile card) bool { return inPile.ID == c.ID }) {
				continue
			}
			targets := kwOtherTargets(g, seat, nil)
			if len(targets) == 0 {
				continue
			}
			g.queuePrompt(promptSpec{Key: "guo-qun-lirang", Name: "礼让", Seat: seat, Source: seat, Skip: true,
				Text: "可将这张因弃置进入弃牌堆的牌交给一名其他角色", Pool: []card{c}, MinCards: 1, MaxCards: 1,
				Eligible: targets, MinTargets: 1, MaxTargets: 1})
		}
	})
	packOnGain(func(g *room, seat int, _ []card) { kwSyncHand(g, seat, true) })
	packOnGameStart(func(g *room) {
		for seat := range g.seatCount() {
			kwSyncHand(g, seat, false)
		}
	})

	packOnDodge(func(g *room, _, target int) {
		// 有实体闪时已在失去牌时记录；这里补充八卦阵等视为打出闪。
		if g.Players[target].Counters["guo-leiji-entity"] == g.AttackSequence+1 {
			return
		}
		kwLeijiOffer(g, target)
	})
	registerPrompt("guo-qun-leiji", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwLeiji) {
				return
			}
			target := a.Targets[0]
			if target == a.Seat || !g.alive(target) {
				return
			}
			g.announceSkill(a.Seat, kwLeiji)
			judged, ok := g.judge(target, "spade")
			if !ok {
				return
			}
			hit := g.effectiveSuit(target, judged) == spade
			g.finishJudge(target, judged)
			if hit {
				g.record(fmt.Sprintf("%s 的「雷击」判定为黑桃，对 %s 造成2点雷电伤害", g.battleLogName(a.Seat), g.battleLogName(target)))
				g.LastDamageCard, g.LastSlashCard = nil, nil
				g.damage(a.Seat, target, 2, "thunder")
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			best, hp := -1, 0
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) && (best < 0 || g.Players[target].HP < hp) {
					best, hp = target, g.Players[target].HP
				}
			}
			if best >= 0 {
				answer.Declined, answer.Targets = false, []int{best}
			}
			return answer, true
		},
	})
	registerPrompt("guo-qun-luanji-draw", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && g.alive(a.Seat) {
				g.announceSkill(a.Source, kwLuanji)
				g.draw(a.Seat, 1)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: len(g.Deck)+len(g.Discard) == 0}.base(spec), true
		},
	})

	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Declared != "strike" || step.Damage <= 0 || step.Source < 0 {
			return nil
		}
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(seat int) bool {
			return g.hasSkill(seat, kwBeige) && len(g.Players[seat].handAndGear()) > 0
		}) {
			specs = append(specs, promptSpec{Key: "guo-qun-beige", Name: "悲歌", Seat: owner, Source: step.Source, Aim: step.Target,
				Text: "可弃置一张牌，令受到【杀】伤害的角色判定", Equipment: true, MinCards: 1, MaxCards: 1, Skip: true})
		}
		if g.alive(step.Source) && g.alive(step.Target) && g.hasSkill(step.Source, kwKuangfu) && len(g.Players[step.Target].equipment()) > 0 {
			specs = append(specs, promptSpec{Key: "guo-qun-kuangfu", Name: "狂斧", Seat: step.Source, Source: step.Source, Aim: step.Target,
				Text: "可将受伤角色装备区里的一张牌置入你的装备区或弃置之", Pool: g.Players[step.Target].equipment(),
				MinCards: 1, MaxCards: 1, Options: []string{"置入装备区", "弃置"}, Skip: true})
		}
		return specs
	})
	registerPrompt("guo-qun-beige", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwBeige) {
				return
			}
			g.announceSkill(a.Seat, kwBeige)
			g.takeSkillCards(a.Seat, a.Cards)
			judged, ok := g.judge(a.Aim, "none")
			if !ok {
				return
			}
			g.finishJudge(a.Aim, judged)
			switch g.effectiveSuit(a.Aim, judged) {
			case heart:
				if g.alive(a.Aim) {
					g.heal(a.Aim, 1)
				}
			case diamond:
				if g.alive(a.Aim) {
					g.draw(a.Aim, 2)
				}
			case club:
				if g.alive(a.Source) {
					for range 2 {
						if !g.randomDiscard(a.Source, a.Source) {
							break
						}
					}
				}
			case spade:
				if g.alive(a.Source) {
					g.flip(a.Source)
				}
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			if !g.sameTeam(spec.Seat, spec.Aim) || g.sameTeam(spec.Seat, spec.Source) {
				return promptAnswer{Declined: true}.base(spec), true
			}
			return promptAnswer{Cards: kwLowestPromptCard(g, spec)}.base(spec), true
		},
	})
	registerPrompt("guo-qun-kuangfu", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !g.alive(a.Seat) || !g.alive(a.Aim) || !g.hasSkill(a.Seat, kwKuangfu) {
				return
			}
			c := a.Cards[0]
			if !slices.ContainsFunc(g.Players[a.Aim].equipment(), func(equipment card) bool { return equipment.ID == c.ID }) {
				return
			}
			g.announceSkill(a.Seat, kwKuangfu)
			g.removeAreaCard(a.Aim, c)
			if a.Option == "置入装备区" {
				g.equipCard(a.Seat, c)
			} else {
				g.discardCards(a.Seat, a.Aim, c)
				g.noteDiscarded(a.Aim, c)
			}
			g.onCardLost(a.Aim, c)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			if g.sameTeam(spec.Seat, spec.Aim) {
				return promptAnswer{Declined: true}.base(spec), true
			}
			cards := g.aiPromptMaterial(spec, 1, true)
			if len(cards) == 0 {
				return promptAnswer{Declined: true}.base(spec), true
			}
			option := "弃置"
			if slot := g.Players[spec.Seat].slot(cards[0].Kind); slot != nil && *slot == nil {
				option = "置入装备区"
			}
			return promptAnswer{Option: option, Cards: cards}.base(spec), true
		},
	})

	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Amount <= 0 || e.Source < 0 || e.Source >= g.seatCount() || !g.hasSkill(e.Target, kwMingshi) {
			return false, nil
		}
		source := &g.Players[e.Source]
		hidden := source.Role != "" && !source.MainRevealed || source.SubRole != "" && !source.SubRevealed
		if !hidden {
			return false, nil
		}
		e.Amount--
		g.announceSkill(e.Target, kwMingshi)
		g.record(g.battleLogName(e.Target) + " 的「名士」令此伤害-1")
		return e.Amount <= 0, nil
	})

	registerPrompt("guo-qun-lirang", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || len(a.Targets) != 1 || !g.alive(a.Targets[0]) {
				return
			}
			c := a.Cards[0]
			if !g.removeDiscard(c) {
				return
			}
			target := a.Targets[0]
			g.announceSkill(a.Seat, kwLirang)
			g.receiveCards(target, c)
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: target, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: kwLirang, Count: 1})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			targets := g.aiSupplyTargets(spec.Seat, spec.Eligible)
			if len(targets) == 0 {
				return promptAnswer{Declined: true}.base(spec), true
			}
			return promptAnswer{Cards: spec.Pool, Targets: targets[:1]}.base(spec), true
		},
	})
	registerPrompt("guo-qun-sijian", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwSijian) {
				return
			}
			target := a.Targets[0]
			if target == a.Seat || !g.alive(target) {
				return
			}
			g.announceSkill(a.Seat, kwSijian)
			g.randomDiscard(a.Seat, target)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(spec), true
				}
			}
			return promptAnswer{Declined: true}.base(spec), true
		},
	})

	packOn("play-start", kwShuangren, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, kwShuangren) || len(g.Players[seat].Hand) == 0 {
			return nil
		}
		targets := kwOtherTargets(g, seat, func(other int) bool { return len(g.Players[other].Hand) > 0 })
		if len(targets) == 0 {
			return nil
		}
		return []promptSpec{{Key: "guo-qun-shuangren", Name: "双刃", Seat: seat, Source: seat, Skip: true,
			Text:     "可与一名有手牌的其他角色拼点；赢则选择其或其同势力角色视为使用【杀】，未赢则结束出牌阶段",
			Eligible: targets, MinTargets: 1, MaxTargets: 1}}
	})
	registerPrompt("guo-qun-shuangren", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.hasSkill(a.Seat, kwShuangren) {
				return
			}
			g.announceSkill(a.Seat, kwShuangren)
			g.startPindian(kwShuangren, a.Seat, a.Targets[0])
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			if len(g.Players[spec.Seat].Hand) < 2 {
				return promptAnswer{Declined: true}.base(spec), true
			}
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(spec), true
				}
			}
			return promptAnswer{Declined: true}.base(spec), true
		},
	})
	registerPindian(kwShuangren, func(g *room, source, target int, _, _ card, won bool) {
		if !won {
			g.Players[source].SkipPlay = true
			g.record(g.battleLogName(source) + " 的「双刃」拼点未赢，结束出牌阶段")
			return
		}
		targets := g.livingTargets(func(other int) bool {
			if other == source || other != target && !g.kingdomWarSameTeam(target, other) || g.slashProhibited(source, other) {
				return false
			}
			return !g.hasSkill(other, "kongcheng") || len(g.Players[other].Hand) > 0
		})
		if len(targets) == 0 {
			return
		}
		g.askPrompt(promptSpec{Key: "guo-qun-shuangren-slash", Name: "双刃", Seat: source, Source: source, Aim: target,
			Text: "拼点获胜，选择被拼点者或与其同势力的一名角色，视为对其使用【杀】", Eligible: targets, MinTargets: 1, MaxTargets: 1})
	})
	registerPrompt("guo-qun-shuangren-slash", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Seat) {
				return
			}
			target := a.Targets[0]
			if !g.alive(target) || target == a.Seat || target != a.Aim && !g.kingdomWarSameTeam(a.Aim, target) {
				return
			}
			played := card{Kind: "slash", Suit: "none", ConvertedBy: kwShuangren}
			g.recordCombat(combatEvent{Source: a.Seat, Target: target, Card: "slash", Skill: kwShuangren})
			g.startAttack(a.Seat, target, &played)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			best, bestScore := -1, 0.0
			t := g.aiTactics(spec.Seat, aiStandard)
			played := card{Kind: "slash", Suit: "none"}
			for _, target := range spec.Eligible {
				if score := t.slashValue(&played, target, 1); best < 0 || score > bestScore {
					best, bestScore = target, score
				}
			}
			if best < 0 {
				return promptAnswer{}, false
			}
			return promptAnswer{Targets: []int{best}}.base(spec), true
		},
	})

	packOnDying(func(g *room, source, target int) []pendingState {
		if source < 0 || source >= g.seatCount() {
			return nil
		}
		for _, owner := range g.livingTargets(func(seat int) bool {
			return seat != target && g.hasSkill(seat, kwSuishi) && g.kingdomWarSameTeam(seat, source)
		}) {
			g.announceSkill(owner, kwSuishi)
			g.draw(owner, 1)
			g.record(g.battleLogName(owner) + " 的「随势」因同势力伤害来源摸一张牌")
		}
		return nil
	})
	packOnDeath(func(g *room, killer, target int) bool {
		for seat := range g.seatCount() {
			p := &g.Players[seat]
			if p.Counters["guo-qiluan-turn"] != g.TurnNumber {
				p.mark("guo-qiluan-turn", g.TurnNumber)
				p.mark("guo-qiluan-deaths", 0)
				p.mark("guo-qiluan-kills", 0)
			}
			p.mark("guo-qiluan-deaths", p.Counters["guo-qiluan-deaths"]+1)
			if seat == killer {
				p.mark("guo-qiluan-kills", p.Counters["guo-qiluan-kills"]+1)
			}
		}
		for _, owner := range g.livingTargets(func(seat int) bool {
			return seat != target && g.hasSkill(seat, kwSuishi) && g.kingdomWarSameTeam(seat, target)
		}) {
			g.announceSkill(owner, kwSuishi)
			g.record(g.battleLogName(owner) + " 的「随势」因同势力角色死亡失去1点体力")
			g.loseHP(owner, 1)
		}
		if killer >= 0 && g.alive(killer) && g.hasSkill(target, kwDuanchang) {
			var options []string
			p := &g.Players[killer]
			if role := roleByID(p.Role); role != nil && len(role.Skills) > 0 {
				options = append(options, "主将")
			}
			if role := roleByID(p.SubRole); role != nil && len(role.Skills) > 0 {
				options = append(options, "副将")
			}
			if len(options) > 0 {
				g.PendingQueue = append([]pendingState{{Kind: "finish-death", Source: killer, Target: target}}, g.PendingQueue...)
				g.askPrompt(promptSpec{Key: "guo-qun-duanchang", Name: "断肠", Seat: killer, Source: killer, Aim: target,
					Text: "蔡文姬死亡：选择你的一张武将牌，失去该武将牌上的所有技能", Options: options})
				return true
			}
		}
		return false
	})
	registerPrompt("guo-qun-duanchang", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || a.Seat < 0 || !g.alive(a.Seat) {
				return
			}
			secondary := a.Option == "副将"
			if a.Option != "主将" && !secondary {
				return
			}
			p := &g.Players[a.Seat]
			roleID := p.Role
			if secondary {
				roleID = p.SubRole
			}
			if role := roleByID(roleID); role == nil || len(role.Skills) == 0 {
				return
			}
			g.announceSkill(a.Aim, kwDuanchang)
			kwBreakOneRole(g, a.Seat, secondary)
			g.record(fmt.Sprintf("%s 因「断肠」失去%s上的所有技能", p.battleLogName(), a.Option))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			best := -1
			p := &g.Players[spec.Seat]
			for _, option := range spec.Options {
				role := roleByID(p.Role)
				if option == "副将" {
					role = roleByID(p.SubRole)
				}
				if role != nil && (best < 0 || len(role.Skills) < best) {
					best, answer.Option = len(role.Skills), option
				}
			}
			return answer, answer.Option != ""
		},
	})

	packOn("turn-end", kwQiluan, func(g *room, _ int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(seat int) bool {
			return g.hasSkill(seat, kwQiluan) && g.Players[seat].Counters["guo-qiluan-turn"] == g.TurnNumber &&
				g.Players[seat].Counters["guo-qiluan-deaths"] > 0
		}) {
			p := &g.Players[owner]
			amount := p.Counters["guo-qiluan-deaths"] + 2*p.Counters["guo-qiluan-kills"]
			specs = append(specs, promptSpec{Key: "guo-qun-qiluan", Name: "戚乱", Seat: owner, Source: owner, Amount: amount, Skip: true,
				Text: fmt.Sprintf("本回合有角色死亡，你可摸 %d 张牌（含你击杀角色的额外摸牌）", amount)})
		}
		return specs
	})
	registerPrompt("guo-qun-qiluan", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwQiluan) {
				return
			}
			p := &g.Players[a.Seat]
			if p.Counters["guo-qiluan-turn"] != g.TurnNumber {
				return
			}
			amount := p.Counters["guo-qiluan-deaths"] + 2*p.Counters["guo-qiluan-kills"]
			if amount > 0 {
				g.announceSkill(a.Seat, kwQiluan)
				g.draw(a.Seat, amount)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: len(g.Deck)+len(g.Discard) == 0}.base(spec), true
		},
	})

	packOn("play-start", kwZhendu, func(g *room, turnSeat int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(seat int) bool {
			return g.hasSkill(seat, kwZhendu) && len(g.Players[seat].Hand) > 0
		}) {
			specs = append(specs, promptSpec{Key: "guo-qun-zhendu", Name: "鸩毒", Seat: owner, Source: owner, Aim: turnSeat, Skip: true,
				Text: "可弃置一张手牌，令当前角色视为使用【酒】；若其不是你，你对其造成1点伤害", MinCards: 1, MaxCards: 1})
		}
		return specs
	})
	registerPrompt("guo-qun-zhendu", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !g.alive(a.Seat) || !g.alive(a.Aim) || !g.hasSkill(a.Seat, kwZhendu) {
				return
			}
			g.announceSkill(a.Seat, kwZhendu)
			g.takeSkillCards(a.Seat, a.Cards)
			target := &g.Players[a.Aim]
			target.Drunk = true
			target.mark("used:analeptic", g.TurnNumber+1)
			g.recordCombat(combatEvent{Source: a.Aim, Target: a.Aim, Card: "analeptic", Suit: "none", Skill: kwZhendu})
			g.record(target.battleLogName() + " 因「鸩毒」视为使用【酒】")
			if a.Aim != a.Seat {
				g.LastDamageCard, g.LastSlashCard = nil, nil
				g.damage(a.Seat, a.Aim, 1, "skill")
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			accept := false
			if spec.Seat == spec.Aim {
				accept = g.canStrike(spec.Seat) && slices.ContainsFunc(g.Players[spec.Seat].Hand, func(c card) bool {
					return isSlashKind(g.effectiveCard(spec.Seat, c).Kind)
				})
			} else if !g.sameTeam(spec.Seat, spec.Aim) {
				accept = g.Players[spec.Aim].HP <= 2 || !slices.ContainsFunc(g.Players[spec.Aim].Hand, func(c card) bool { return isSlashKind(c.Kind) })
			}
			if !accept {
				return promptAnswer{Declined: true}.base(spec), true
			}
			return promptAnswer{Cards: kwLowestPromptCard(g, spec)}.base(spec), true
		},
	})

	// 准备阶段的明置询问在这里补上祸水限制；响应窗口由通用明置操作控制。
	registerPrompt("kw-reveal-start", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || a.Option != "明置" || a.Seat != g.Turn && g.hasSkill(g.Turn, kwHuoshui) {
				return
			}
			g.revealKingdomWarRole(a.Seat, a.Tag == "sub", false)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			if spec.Seat != g.Turn && g.hasSkill(g.Turn, kwHuoshui) {
				return promptAnswer{Declined: true}.base(spec), true
			}
			return promptAnswer{Option: "明置"}.base(spec), true
		},
	})
	registerPrompt("guo-qun-qingcheng-second", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.hasSkill(a.Seat, kwQingcheng) {
				return
			}
			target := a.Targets[0]
			if target == a.Amount-1 || target == a.Seat || !kwBothRevealed(&g.Players[target]) {
				return
			}
			kwConcealRole(g, target, a.Option == "副将", kwQingcheng)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) {
					return promptAnswer{Option: "主将", Targets: []int{target}}.base(spec), true
				}
			}
			return promptAnswer{Declined: true}.base(spec), true
		},
	})

	// 验收门只放已经完成全部官方技能的武将；有独立机制缺口的武将不出现在此表。
	for gid, complete := range map[int]bool{
		2045: true, // 急救、除疠（按国战势力选择目标）
		2046: true, // 无双；2.5 阴阳鱼由名册 HPFish=5 保证
		2047: true, // 闭月、离间
		2048: true, // 乱击花色记录及同势力响应摸牌
		2049: true, // 双雄
		2050: true, // 完杀、乱武、帷幕
		2051: true, // 马术、鞬出
		2053: true, // 悲歌、单张武将断肠
		2054: true, // 马术、雄异
		2055: true, // 名士、礼让
		2056: true, // 双刃
		2057: true, // 死谏、随势
		2058: true, // 狂斧
		2060: true, // 鸩毒、戚乱
	} {
		if complete {
			kingdomWarImplemented[fmt.Sprintf("guo_%d", gid)] = true
		}
	}
}
