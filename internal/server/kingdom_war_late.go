package server

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

const (
	kwLateJieyue    = "guo_2100_1"
	kwLateZhengbi   = "guo_2101_1"
	kwLateFengying  = "guo_2101_2"
	kwLateWeidi     = "guo_2102_1"
	kwLateYongsi    = "guo_2102_2"
	kwLateFengzi    = "guo_2115_1"
	kwLateJizhan    = "guo_2115_2"
	kwLateFusong    = "guo_2115_3"
	kwLatePojun     = "guo_2116_1"
	kwLateWushuang  = "guo_2117_1"
	kwLateLiyu      = "guo_2117_2"
	kwLateTianyi    = "guo_2118_1"
	kwLateHanzhan   = "guo_2118_2"
	kwLateMashu     = "guo_2119_1"
	kwLateFengpo    = "guo_2119_2"
	kwLateWeicheng  = "guo_2120_1"
	kwLateDaoshu    = "guo_2120_2"
	kwLateQingzhong = "guo_2121_1"
	kwLateWeijing   = "guo_2121_2"
)

const (
	kwLatePrefix         = "kw-late-"
	kwLateHandOwner      = kwLatePrefix + "hand-owner:"
	kwLateJieyueDraw     = kwLatePrefix + "jieyue-draw"
	kwLateZhengbiTarget  = kwLatePrefix + "zhengbi-target"
	kwLateZhengbiPhase   = kwLatePrefix + "zhengbi-phase"
	kwLateFengyingExtra  = kwLatePrefix + "fengying-extra"
	kwLateDeckGain       = kwLatePrefix + "deck-gain"
	kwLateFengziUsed     = kwLatePrefix + "fengzi-used"
	kwLateFengziDamage   = kwLatePrefix + "fengzi-damage:"
	kwLateFengziDrunk    = kwLatePrefix + "fengzi-drunk:"
	kwLateFengziWine     = kwLatePrefix + "fengzi-wine"
	kwLateFengpoTurn     = kwLatePrefix + "fengpo-turn"
	kwLateFengpoDamage   = kwLatePrefix + "fengpo-damage:"
	kwLateNoHeal         = kwLatePrefix + "military-no-heal"
	kwLateDaoshuUsed     = kwLatePrefix + "daoshu-used"
	kwLateQingzhongPhase = kwLatePrefix + "qingzhong-phase"
	kwLateWeijingRound   = kwLatePrefix + "weijing-round"
)

var kwLateMilitaryText = map[int]string{
	1: "对发起者指定的一名角色造成1点伤害",
	2: "摸一张牌，然后依次交给发起者两张牌",
	3: "失去1点体力",
	4: "本回合不能使用或打出手牌且所有非锁定技失效",
	5: "将武将牌叠置，且本回合回复体力时取消之",
	6: "保留一张手牌和一张装备区里的牌，然后弃置其余的牌",
}

func kwLateSkill(g *room, seat int, id string) bool {
	// 国战铁骑只令一张武将牌失效；kwShuSkill 同时保留通用的明置、断肠与全局失效检查。
	return g.kwShuSkill(seat, id)
}

func kwLateRoleHasSkill(p *player, roleID, skillID string) bool {
	role := roleByID(roleID)
	return role != nil && slices.ContainsFunc(role.Skills, func(skill skillInfo) bool { return skill.ID == skillID })
}

func kwLateOptionCard(option string) (int, bool) {
	_, raw, ok := strings.Cut(option, ":")
	if !ok {
		return 0, false
	}
	id, err := strconv.Atoi(raw)
	return id, err == nil
}

func kwLateCardLabel(c card) string {
	return fmt.Sprintf("%s%s【%s】", suitName(c.suit()), rankName(c.rank()), cardByID(c.Kind).Name)
}

func kwLateShowHand(g *room, seat int, skill, detail string) {
	p := &g.Players[seat]
	if len(p.Hand) == 0 {
		g.record(g.battleLogName(seat) + " 展示了空手")
		return
	}
	g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Skill: skill, Detail: detail}, p.Hand...)
	g.record(fmt.Sprintf("%s 展示所有手牌（%d 张）", g.battleLogName(seat), len(p.Hand)))
}

func kwLateMove(g *room, from, to int, c card, skill string, asGive bool) bool {
	if from == to || from < 0 || to < 0 || !g.alive(from) || !g.alive(to) || !g.removeCard(from, c) {
		return false
	}
	if asGive && g.Turn != to && kwLateSkill(g, to, kwShuKongcheng) {
		g.onCardLost(from, c)
		stored := c.physical()
		stored.ConvertedBy = kwShuKongcheng
		g.Players[to].Fields = append(g.Players[to].Fields, stored)
		kwLateForgetHandCard(g, c)
		kwLateOfferWeicheng(g, from)
		g.announceSkill(to, kwShuKongcheng)
		g.recordCombat(combatEvent{Type: "reveal", Source: to, Target: to, Skill: kwShuKongcheng,
			Detail: "回合外获得的交牌正面朝上置于武将牌上"}, stored)
	} else {
		g.receiveCards(to, c)
		g.onCardLost(from, c)
	}
	g.receivedFrom(to, from, 1)
	g.recordCombat(combatEvent{Type: "give", Source: from, Target: to, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: skill, Count: 1})
	return true
}

func kwLateTransfer(g *room, from, to int, c card, skill string) bool {
	return kwLateMove(g, from, to, c, skill, false)
}

func kwLateGive(g *room, from, to int, c card, skill string) bool {
	return kwLateMove(g, from, to, c, skill, true)
}

func kwLateCheapest(cards []card, count int) []card {
	pool := slices.Clone(cards)
	slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
	if count > len(pool) {
		count = len(pool)
	}
	return slices.Clone(pool[:max(0, count)])
}

func kwLateCount(cards []card, pred func(card) bool) int {
	count := 0
	for _, c := range cards {
		if pred(c) {
			count++
		}
	}
	return count
}

func kwLateUniqueLargestFaction(g *room, seat int) bool {
	if seat < 0 || seat >= g.seatCount() || !g.alive(seat) || g.Players[seat].Faction == "" {
		return false
	}
	own := kwTargetFaction(g, seat)
	counts := map[string]int{}
	for _, other := range g.livingTargets(func(int) bool { return true }) {
		if g.Players[other].Faction != "" {
			counts[kwTargetFaction(g, other)]++
		}
	}
	for faction, count := range counts {
		if faction != own && count >= counts[own] {
			return false
		}
	}
	return counts[own] > 0
}

func init() {
	// 名册 init 在本文件之后执行；这里只开放注册资格，不预先写正式技能文本。
	for _, id := range []string{
		kwLateJieyue, kwLateZhengbi, kwLateFengying, kwLateWeidi, kwLateYongsi,
		kwLateFengzi, kwLateJizhan, kwLateFusong, kwLatePojun, kwLateLiyu,
		kwLateTianyi, kwLateFengpo, kwLateWeicheng, kwLateDaoshu, kwLateQingzhong, kwLateWeijing,
	} {
		packSkillTexts[id] = true
	}
	// 无双、马术均为锁定技，酣战的随机拼点与取最大点数杀也逐字沿用既有界太史慈规则。
	registerKingdomWarSkillAliases(map[string]string{
		kwLateWushuang: "wushuang",
		kwLateMashu:    "mashu",
		kwLateHanzhan:  "hanzhan_jie",
	})
	for _, id := range []string{kwLateYongsi, kwLateWushuang, kwLateMashu} {
		lockedSkills[id] = true
	}
	incarnationExcluded[kwLateFengying] = true

	kwLateRegisterMilitary()
	kwLateRegisterYujin()
	kwLateRegisterCuiyan()
	kwLateRegisterYuanshu()
	// 凤魄先于丰姿拦截决斗：先问首次指定目标，再在原牌后结算丰姿的额外效果。
	kwLateRegisterMayunlu()
	kwLateRegisterWangrong()
	kwLateRegisterJieXusheng()
	kwLateRegisterJieLubu()
	kwLateRegisterJieTaishici()
	kwLateRegisterJianggan()
	kwLateRegisterLuzhi()

	for _, gid := range []int{2100, 2101, 2102, 2115, 2116, 2117, 2118, 2119, 2120, 2121} {
		kingdomWarImplemented[fmt.Sprintf("guo_%d", gid)] = true
	}
}

/* ---------- 军令：权包六种军令，先由发起者从随机两项中选择 ---------- */

func kwLateMilitaryOption(order int) string {
	return fmt.Sprintf("军令%d：%s", order, kwLateMilitaryText[order])
}

func kwLateMilitaryOrder(option string) int {
	for order := range kwLateMilitaryText {
		if option == kwLateMilitaryOption(order) {
			return order
		}
	}
	return 0
}

func kwLateMilitaryStart(g *room, source, target int, skill string) {
	if !g.alive(source) || !g.alive(target) || source == target {
		return
	}
	orders := rand.Perm(6)[:2]
	options := make([]string, 0, 2)
	optionTargets := map[string]int{}
	for _, index := range orders {
		order := index + 1
		option := kwLateMilitaryOption(order)
		options = append(options, option)
		optionTargets[option] = 0
		if order == 1 {
			optionTargets[option] = 1
		}
	}
	g.askPrompt(promptSpec{Key: "kw-late-military-choose", Name: skillCatalog[skill].Name,
		Seat: source, Source: source, Aim: target, CardKind: skill, Options: options,
		Eligible: g.livingTargets(func(int) bool { return true }), OptionTargets: optionTargets,
		Text: "从随机抽取的两项军令中选择一项；军令一还需指定伤害目标"})
}

func kwLateMilitaryRefuse(g *room, source, target int, skill string) {
	if !g.alive(target) {
		return
	}
	switch skill {
	case kwLateJieyue:
		g.Players[source].mark(kwLateJieyueDraw, g.TurnNumber+1)
		g.record(fmt.Sprintf("%s 不执行军令，%s 本回合摸牌阶段多摸三张牌", g.battleLogName(target), g.battleLogName(source)))
	case kwLateWeidi:
		cards := slices.Clone(g.Players[target].Hand)
		g.Players[target].Hand = nil
		if len(cards) > 0 {
			g.receiveCards(source, cards...)
			for _, c := range cards {
				g.onCardLost(target, c)
			}
			g.afterHandLost(target, len(cards))
			g.receivedFrom(source, target, len(cards))
			g.recordCombat(combatEvent{Type: "give", Source: target, Target: source, Skill: skill, Count: len(cards)})
		}
		g.record(fmt.Sprintf("%s 不执行军令，%s 获得其全部手牌并须交还等量牌", g.battleLogName(target), g.battleLogName(source)))
		if len(cards) > 0 && g.alive(source) {
			g.askPrompt(promptSpec{Key: kwLateWeidi + "-return", Name: "伪帝", Seat: source, Source: source, Aim: target,
				MinCards: len(cards), MaxCards: len(cards), Text: fmt.Sprintf("选择 %d 张手牌交给 %s", len(cards), g.battleLogName(target))})
		}
	}
}

func kwLateMilitaryFinalSpec(source, target int, skill string) promptSpec {
	return promptSpec{Key: "kw-late-military-final", Name: skillCatalog[skill].Name, Seat: source, Source: source, Aim: target,
		CardKind: skill, Automatic: true}
}

func kwLateRegisterMilitary() {
	registerPrompt("kw-late-military-choose", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			order := kwLateMilitaryOrder(a.Option)
			if order == 0 || !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			victim := -1
			if order == 1 {
				if len(a.Targets) != 1 || !g.alive(a.Targets[0]) {
					return
				}
				victim = a.Targets[0]
			}
			g.record(fmt.Sprintf("%s 对 %s 发起「%s」", g.battleLogName(a.Seat), g.battleLogName(a.Aim), a.Option))
			g.askPrompt(promptSpec{Key: "kw-late-military-reply", Name: "军令", Seat: a.Aim, Source: a.Seat, Aim: victim,
				CardKind: a.CardKind, CardID: order, Options: []string{"执行", "不执行"}, Text: a.Option + "。是否执行？"})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			best, bestScore := "", -1000.0
			for _, option := range spec.Options {
				order := kwLateMilitaryOrder(option)
				score := []float64{0, 5, 4.5, 4, 5.5, 4.2, 4.3}[order]
				if g.sameTeam(spec.Seat, spec.Aim) {
					score = -score
				}
				if score > bestScore {
					best, bestScore = option, score
				}
			}
			answer := promptAnswer{Option: best}.base(spec)
			if kwLateMilitaryOrder(best) == 1 {
				target := g.defaultEnemy(spec.Seat)
				if target < 0 && len(spec.Eligible) > 0 {
					target = spec.Eligible[0]
				}
				answer.Targets = []int{target}
			}
			return answer, best != ""
		},
	})
	registerPrompt("kw-late-military-reply", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !g.alive(a.Seat) {
				return
			}
			if a.Option != "执行" {
				kwLateMilitaryRefuse(g, a.Source, a.Seat, a.CardKind)
				return
			}
			g.record(g.battleLogName(a.Seat) + " 选择执行军令")
			// 所有后续询问或濒死结算完成后，再结算节钺的执行奖励。
			g.queuePrompt(kwLateMilitaryFinalSpec(a.Source, a.Seat, a.CardKind))
			switch a.CardID {
			case 1:
				if g.alive(a.Source) && g.alive(a.Aim) {
					g.LastDamageCard, g.LastSlashCard = nil, nil
					g.damage(a.Seat, a.Aim, 1, "skill")
				}
			case 2:
				g.draw(a.Seat, 1)
				count := min(2, len(g.Players[a.Seat].Hand))
				if count > 0 && g.alive(a.Source) {
					g.askPrompt(promptSpec{Key: "kw-late-military-give", Name: "军令二", Seat: a.Seat, Source: a.Source, Aim: a.Seat,
						CardKind: a.CardKind, MinCards: count, MaxCards: count, Text: "依次交给发起者两张牌；不足两张时交出全部"})
				}
			case 3:
				g.loseHP(a.Seat, 1)
			case 4:
				p := &g.Players[a.Seat]
				p.YijueTurn = g.TurnNumber + 1
				g.record(g.battleLogName(a.Seat) + " 本回合不能使用或打出手牌，所有非锁定技失效")
			case 5:
				g.flip(a.Seat)
				g.Players[a.Seat].mark(kwLateNoHeal, g.TurnNumber+1)
				g.record(g.battleLogName(a.Seat) + " 叠置武将牌，本回合的回复体力均取消")
			case 6:
				p := &g.Players[a.Seat]
				need := 0
				if len(p.Hand) > 0 {
					need++
				}
				if len(p.equipment()) > 0 {
					need++
				}
				if need > 0 {
					g.askPrompt(promptSpec{Key: "kw-late-military-keep", Name: "军令六", Seat: a.Seat, Source: a.Source, Aim: a.Seat,
						CardKind: a.CardKind, Equipment: true, MinCards: need, MaxCards: need,
						Text: "保留一张手牌和一张装备区里的牌（缺少一类则只保留另一类）"})
				}
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			execute := true
			p := &g.Players[spec.Seat]
			switch spec.CardID {
			case 3:
				execute = p.HP > 1 || len(p.Hand)+len(p.equipment()) > 0
			case 4:
				execute = g.Turn != spec.Seat || len(p.Hand) <= 2
			case 6:
				execute = len(p.Hand)+len(p.equipment()) <= 3
			}
			if spec.CardKind == kwLateJieyue && !g.sameTeam(spec.Seat, spec.Source) && p.HP > 1 {
				execute = true
			}
			return promptAnswer{Option: map[bool]string{true: "执行", false: "不执行"}[execute]}.base(spec), true
		},
	})
	registerPrompt("kw-late-military-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !g.alive(a.Source) {
				return
			}
			for _, c := range a.Cards {
				kwLateGive(g, a.Seat, a.Source, c, a.CardKind)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: kwLateCheapest(g.Players[spec.Seat].Hand, spec.MaxCards)}.base(spec), true
		},
	})
	registerPrompt("kw-late-military-keep", promptHandler{
		Validate: func(g *room, _ promptSpec, a promptAnswer) error {
			hand, gear := 0, 0
			for _, c := range a.Cards {
				if slices.ContainsFunc(g.Players[a.Seat].Hand, func(current card) bool { return current.ID == c.ID }) {
					hand++
				} else if slices.ContainsFunc(g.Players[a.Seat].equipment(), func(current card) bool { return current.ID == c.ID }) {
					gear++
				}
			}
			if len(g.Players[a.Seat].Hand) > 0 && hand != 1 || len(g.Players[a.Seat].equipment()) > 0 && gear != 1 {
				return promptError("须保留一张手牌和一张装备区里的牌")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			var discard []card
			for _, c := range append(slices.Clone(p.Hand), p.equipment()...) {
				if !slices.ContainsFunc(a.Cards, func(kept card) bool { return kept.ID == c.ID }) {
					discard = append(discard, c)
				}
			}
			g.takeSkillCards(a.Seat, discard)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			p := &g.Players[spec.Seat]
			var keep []card
			if len(p.Hand) > 0 {
				hand := slices.Clone(p.Hand)
				slices.SortStableFunc(hand, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
				keep = append(keep, hand[0])
			}
			if len(p.equipment()) > 0 {
				gear := p.equipment()
				slices.SortStableFunc(gear, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
				keep = append(keep, gear[0])
			}
			return promptAnswer{Cards: keep}.base(spec), true
		},
	})
	registerPrompt("kw-late-military-final", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.CardKind == kwLateJieyue && g.alive(a.Source) {
			g.draw(a.Source, 1)
			g.record(g.battleLogName(a.Source) + " 因对方执行军令摸一张牌")
		}
	}})
	// 现有 heal 会先记录实际回复量；此钩子抵销该回复量，且不会再产生失去体力事件。
	packOnHeal(func(g *room, seat int) {
		p := &g.Players[seat]
		if p.Counters[kwLateNoHeal] != g.TurnNumber+1 {
			return
		}
		for i := len(g.CombatEvents) - 1; i >= 0; i-- {
			event := g.CombatEvents[i]
			if event.Type != "heal" || event.Target != seat || event.Count <= 0 {
				continue
			}
			p.HP -= event.Count
			g.record(fmt.Sprintf("%s 的军令取消了本次 %d 点体力回复", g.battleLogName(seat), event.Count))
			g.recordCombat(combatEvent{Type: "blocked", Source: seat, Target: seat, Count: event.Count, Detail: "军令取消回复体力"})
			return
		}
	})
	registerPrompt(kwLateWeidi+"-return", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			store := g.Turn != a.Aim && kwLateSkill(g, a.Aim, kwShuKongcheng)
			for _, c := range a.Cards {
				if g.removeCard(a.Seat, c) {
					g.onCardLost(a.Seat, c)
				}
				if store {
					physical := c.physical()
					physical.ConvertedBy = kwShuKongcheng
					g.Players[a.Aim].Fields = append(g.Players[a.Aim].Fields, physical)
					kwLateForgetHandCard(g, c)
				}
			}
			if store {
				g.announceSkill(a.Aim, kwShuKongcheng)
				g.recordCombat(combatEvent{Type: "reveal", Source: a.Aim, Target: a.Aim, Skill: kwShuKongcheng,
					Detail: "伪帝交牌于回合外正面朝上置于武将牌上"}, a.Cards...)
				kwLateOfferWeicheng(g, a.Seat)
			} else {
				g.receiveCards(a.Aim, a.Cards...)
			}
			g.afterHandLost(a.Seat, len(a.Cards))
			g.receivedFrom(a.Aim, a.Seat, len(a.Cards))
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Skill: kwLateWeidi, Count: len(a.Cards)})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: kwLateCheapest(g.Players[spec.Seat].Hand, spec.MaxCards)}.base(spec), true
		},
	})
}

/* ---------- 于禁 · 节钺 ---------- */

func kwLateRegisterYujin() {
	packOn("prepare", kwLateJieyue, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !kwLateSkill(g, seat, kwLateJieyue) || len(p.Hand) == 0 {
			return nil
		}
		targets := g.livingTargets(func(other int) bool {
			return other != seat && (g.Players[other].Ambitious || g.Players[other].Faction != "wei")
		})
		if len(targets) == 0 {
			return nil
		}
		return []promptSpec{{Key: kwLateJieyue, Name: "节钺", Seat: seat, Source: seat, Skip: true,
			Options: []string{"交给一张手牌并发起军令"}, OptionCards: map[string]int{"交给一张手牌并发起军令": 1},
			AllowedCards: skillCardIDs(p.Hand, func(card) bool { return true }), Eligible: targets, MinTargets: 1, MaxTargets: 1,
			Text: "交给不是魏势力的一名角色一张手牌，然后对其发起军令"}}
	})
	registerPrompt(kwLateJieyue, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || len(a.Targets) != 1 || !kwLateSkill(g, a.Seat, kwLateJieyue) {
				return
			}
			target := a.Targets[0]
			if !g.alive(target) || target == a.Seat || !g.Players[target].Ambitious && g.Players[target].Faction == "wei" {
				return
			}
			g.announceSkill(a.Seat, kwLateJieyue)
			if kwLateGive(g, a.Seat, target, a.Cards[0], kwLateJieyue) {
				kwLateMilitaryStart(g, a.Seat, target, kwLateJieyue)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) && len(g.Players[spec.Seat].Hand) > 0 {
					answer.Declined, answer.Option = false, "交给一张手牌并发起军令"
					answer.Targets = []int{target}
					answer.Cards = kwLateCheapest(g.Players[spec.Seat].Hand, 1)
					break
				}
			}
			return answer, true
		},
	})
	packOnDrawBonus(func(g *room, seat int) int {
		if kwLateSkill(g, seat, kwLateJieyue) && g.Players[seat].Counters[kwLateJieyueDraw] == g.TurnNumber+1 {
			return 3
		}
		return 0
	})
}

/* ---------- 崔琰毛玠 · 征辟、奉迎 ---------- */

func kwLateZhengbiCanReturn(p *player, offered card) bool {
	basic := 0
	if isBasic(offered.Kind) {
		basic++
	}
	for _, c := range p.Hand {
		if !isBasic(c.Kind) {
			return true
		}
		basic++
	}
	return basic >= 2
}

func kwLateRegisterCuiyan() {
	packOn("play-start", kwLateZhengbi, func(g *room, seat int) []promptSpec {
		if !kwLateSkill(g, seat, kwLateZhengbi) {
			return nil
		}
		p := &g.Players[seat]
		var eligible []int
		for _, target := range g.livingTargets(func(other int) bool { return other != seat }) {
			other := &g.Players[target]
			if other.Faction == "" || other.MainRevealed || other.SubRevealed {
				eligible = append(eligible, target)
			}
		}
		if len(eligible) == 0 {
			return nil
		}
		basics := skillCardIDs(p.Hand, func(c card) bool { return isBasic(c.Kind) })
		spec := promptSpec{Key: kwLateZhengbi, Name: "征辟", Seat: seat, Source: seat, Skip: true,
			Options: []string{"征辟未确定势力者"}, OptionCards: map[string]int{"征辟未确定势力者": 0},
			OptionTargets: map[string]int{"征辟未确定势力者": 1}, Eligible: eligible, MinTargets: 1, MaxTargets: 1,
			AllowedCards: basics, Text: "选择未确定势力的角色，或交给有明置武将的其他角色一张基本牌"}
		if len(basics) > 0 {
			spec.Options = append(spec.Options, "交基本牌并令其回交")
			spec.OptionCards["交基本牌并令其回交"] = 1
			spec.OptionTargets["交基本牌并令其回交"] = 1
		}
		return []promptSpec{spec}
	})
	registerPrompt(kwLateZhengbi, promptHandler{
		Validate: func(g *room, _ promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			if len(a.Targets) != 1 {
				return promptError("请选择一名目标")
			}
			target := &g.Players[a.Targets[0]]
			switch a.Option {
			case "征辟未确定势力者":
				if target.Faction != "" {
					return promptError("该角色已经确定势力")
				}
			case "交基本牌并令其回交":
				if len(a.Cards) != 1 || !isBasic(a.Cards[0].Kind) || !target.MainRevealed && !target.SubRevealed {
					return promptError("目标须有明置武将牌，且须交出一张基本手牌")
				}
				if !kwLateZhengbiCanReturn(target, a.Cards[0]) {
					return promptError("目标无法交出一非基本牌或两基本牌")
				}
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !kwLateSkill(g, a.Seat, kwLateZhengbi) {
				return
			}
			target := a.Targets[0]
			g.announceSkill(a.Seat, kwLateZhengbi)
			if a.Option == "征辟未确定势力者" {
				p := &g.Players[a.Seat]
				p.mark(kwLateZhengbiTarget, target+1)
				p.mark(kwLateZhengbiPhase, g.PhaseNumber+1)
				g.record(fmt.Sprintf("%s 征辟 %s；若其本阶段明置武将，阶段结束时获得其手牌和装备各一张", g.battleLogName(a.Seat), g.battleLogName(target)))
				return
			}
			if len(a.Cards) != 1 || !kwLateGive(g, a.Seat, target, a.Cards[0], kwLateZhengbi) {
				return
			}
			p := &g.Players[target]
			spec := promptSpec{Key: kwLateZhengbi + "-return", Name: "征辟", Seat: target, Source: a.Seat, Aim: target,
				Options: []string{}, OptionCards: map[string]int{}, AllowedCards: skillCardIDs(p.Hand, func(card) bool { return true }),
				Text: "交还给征辟发动者一张非基本牌或两张基本牌"}
			if slices.ContainsFunc(p.Hand, func(c card) bool { return !isBasic(c.Kind) }) {
				spec.Options = append(spec.Options, "交一张非基本牌")
				spec.OptionCards["交一张非基本牌"] = 1
			}
			if kwLateCount(p.Hand, func(c card) bool { return isBasic(c.Kind) }) >= 2 {
				spec.Options = append(spec.Options, "交两张基本牌")
				spec.OptionCards["交两张基本牌"] = 2
			}
			if len(spec.Options) > 0 {
				g.askPrompt(spec)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			for _, target := range spec.Eligible {
				if g.Players[target].Faction == "" && !g.sameTeam(spec.Seat, target) {
					answer.Declined, answer.Option, answer.Targets = false, "征辟未确定势力者", []int{target}
					break
				}
			}
			return answer, true
		},
	})
	registerPrompt(kwLateZhengbi+"-return", promptHandler{
		Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
			for _, c := range a.Cards {
				if a.Option == "交一张非基本牌" && isBasic(c.Kind) || a.Option == "交两张基本牌" && !isBasic(c.Kind) {
					return promptError("回交牌的类别不符合所选项目")
				}
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			for _, c := range a.Cards {
				kwLateGive(g, a.Seat, a.Source, c, kwLateZhengbi)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			option := "交一张非基本牌"
			if g.sameTeam(spec.Seat, spec.Source) && slices.Contains(spec.Options, "交两张基本牌") {
				option = "交两张基本牌"
			}
			if !slices.Contains(spec.Options, option) {
				if slices.Contains(spec.Options, "交一张非基本牌") {
					option = "交一张非基本牌"
				} else {
					option = "交两张基本牌"
				}
			}
			pool := slices.DeleteFunc(slices.Clone(g.Players[spec.Seat].Hand), func(c card) bool {
				return option == "交一张非基本牌" && isBasic(c.Kind) || option == "交两张基本牌" && !isBasic(c.Kind)
			})
			if !slices.Contains(spec.Options, option) {
				return promptAnswer{}, false
			}
			return promptAnswer{Option: option, Cards: kwLateCheapest(pool, spec.OptionCards[option])}.base(spec), true
		},
	})
	packOnPlayEnd(func(g *room, seat int) {
		p := &g.Players[seat]
		if p.Counters[kwLateZhengbiPhase] != g.PhaseNumber+1 {
			return
		}
		target := p.Counters[kwLateZhengbiTarget] - 1
		delete(p.Counters, kwLateZhengbiPhase)
		delete(p.Counters, kwLateZhengbiTarget)
		if !g.alive(seat) || !g.alive(target) || !kwLateSkill(g, seat, kwLateZhengbi) || g.Players[target].Faction == "" {
			return
		}
		spec := promptSpec{Key: kwLateZhengbi + "-take", Name: "征辟", Seat: seat, Source: seat, Aim: target, Automatic: true}
		g.queuePrompt(spec)
	})
	registerPrompt(kwLateZhengbi+"-take", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !g.alive(a.Seat) || !g.alive(a.Aim) {
			return
		}
		target := &g.Players[a.Aim]
		if len(target.Hand) > 0 {
			c := target.Hand[rand.IntN(len(target.Hand))]
			kwLateTransfer(g, a.Aim, a.Seat, c, kwLateZhengbi)
		}
		gear := target.equipment()
		if len(gear) == 1 {
			kwLateTransfer(g, a.Aim, a.Seat, gear[0], kwLateZhengbi)
			return
		}
		if len(gear) > 1 {
			spec := promptSpec{Key: kwLateZhengbi + "-equipment", Name: "征辟", Seat: a.Seat, Source: a.Seat, Aim: a.Aim,
				Text: "选择其装备区里的一张牌获得"}
			for _, c := range gear {
				spec.Options = append(spec.Options, fmt.Sprintf("获得:%d", c.ID))
			}
			g.askPrompt(spec)
		}
	}})
	registerPrompt(kwLateZhengbi+"-equipment", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			id, ok := kwLateOptionCard(a.Option)
			if !ok {
				return
			}
			for _, c := range g.Players[a.Aim].equipment() {
				if c.ID == id {
					kwLateTransfer(g, a.Aim, a.Seat, c, kwLateZhengbi)
					return
				}
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			gear := g.Players[spec.Aim].equipment()
			if len(gear) == 0 {
				return promptAnswer{}, false
			}
			slices.SortStableFunc(gear, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
			return promptAnswer{Option: fmt.Sprintf("获得:%d", gear[0].ID)}.base(spec), true
		},
	})

	registerPackSkill(kwLateFengying, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !kwLateSkill(g, seat, kwLateFengying) || slices.Contains(p.LimitedSkills, kwLateFengying) {
				return nil
			}
			a := actionFor(kwLateFengying, "", 0, "")
			a.Name = "奉迎·弃置所有手牌并获得额外回合"
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, _ []int) error {
			p := &g.Players[seat]
			if slices.Contains(p.LimitedSkills, kwLateFengying) || !kwLateSkill(g, seat, kwLateFengying) {
				return promptError("奉迎已经发动过")
			}
			p.LimitedSkills = append(p.LimitedSkills, kwLateFengying)
			g.takeSkillCards(seat, slices.Clone(p.Hand))
			p.ExtraTurn = true
			p.mark(kwLateFengyingExtra, 1)
			g.record(g.battleLogName(seat) + " 发动「奉迎」，本回合结束后执行一个额外回合")
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) {
			p := &g.Players[t.seat]
			score := 5.0 - float64(len(p.Hand))
			if kwLateUniqueLargestFaction(g, t.seat) && len(p.Hand) < p.MaxHP {
				score += 3
			}
			return score, score > 1
		},
	})
	packOnTurnStart(func(g *room, seat int) bool {
		p := &g.Players[seat]
		if p.Counters[kwLateFengyingExtra] == 0 {
			return false
		}
		delete(p.Counters, kwLateFengyingExtra)
		if kwLateUniqueLargestFaction(g, seat) {
			count := max(0, p.MaxHP-len(p.Hand))
			g.draw(seat, count)
			g.record(fmt.Sprintf("%s 的势力全场唯一最多，奉迎额外回合开始将手牌摸至体力上限（摸 %d 张）", g.battleLogName(seat), count))
		}
		return false
	})
}

/* ---------- 袁术 · 伪帝、庸肆（虚拟玉玺） ---------- */

func kwLateRealSeal(p *player) bool {
	return slices.ContainsFunc(p.equipment(), func(c card) bool { return c.Kind == "jade_seal" || c.Kind == "yuxi" })
}

func kwLateAnySeal(g *room) bool {
	for i := range g.seatCount() {
		if g.alive(i) && kwLateRealSeal(&g.Players[i]) {
			return true
		}
	}
	return false
}

func kwLateSealActive(g *room, seat int) bool {
	p := &g.Players[seat]
	if !p.MainRevealed && !p.SubRevealed {
		return false
	}
	return kwLateRealSeal(p) || kwLateSkill(g, seat, kwLateYongsi) && !kwLateAnySeal(g)
}

func kwLateRegisterYuanshu() {
	registerPackSkill(kwLateWeidi, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !kwLateSkill(g, seat, kwLateWeidi) {
				return nil
			}
			a := actionFor(kwLateWeidi, "", 0, "eligible")
			a.EligibleTargets = g.livingTargets(func(other int) bool {
				return other != seat && g.Players[other].Counters[kwLateDeckGain] == g.TurnNumber+1
			})
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			if len(targets) != 1 || g.Players[targets[0]].Counters[kwLateDeckGain] != g.TurnNumber+1 {
				return promptError("伪帝目标须本回合从牌堆获得过牌")
			}
			kwLateMilitaryStart(g, seat, targets[0], kwLateWeidi)
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			return 4 + float64(len(g.Players[m.Target].Hand))/3, true
		},
	})
	packOnGain(func(g *room, seat int, cards []card) {
		if len(cards) == 0 || g.Phase != playing {
			return
		}
		if n := len(g.CombatEvents); n > 0 {
			event := g.CombatEvents[n-1]
			if event.Type == "draw" && event.Target == seat && event.Count > 0 {
				g.Players[seat].mark(kwLateDeckGain, g.TurnNumber+1)
			}
		}
	})
	packOnJudgeDone(func(g *room, seat int, judged card) bool {
		// 判定牌从牌堆离开；之后若由角色获得，同样满足伪帝的“从牌堆获得”。
		g.Players[seat].mark(kwLatePrefix+fmt.Sprintf("judge-deck:%d", judged.ID), g.TurnNumber+1)
		return false
	})
	packOnGain(func(g *room, seat int, cards []card) {
		fromGrace := g.Pending && g.PendingKind == "grace" && g.PendingTarget == seat && g.PendingDeclared == "amazing_grace"
		fromReveal := false
		if n := len(g.CombatEvents); n > 0 {
			fromReveal = g.CombatEvents[n-1].Type == "reveal"
		}
		for _, c := range cards {
			judged := false
			for owner := range g.seatCount() {
				if g.Players[owner].Counters[kwLatePrefix+fmt.Sprintf("judge-deck:%d", c.ID)] == g.TurnNumber+1 {
					judged = true
					break
				}
			}
			previousHandOwner := g.Players[0].Counters[kwLateHandOwner+strconv.Itoa(c.ID)]
			if judged || fromGrace || fromReveal && previousHandOwner == 0 {
				g.Players[seat].mark(kwLateDeckGain, g.TurnNumber+1)
			}
		}
	})
	lockedSkills[kwLateYongsi] = true
	packOnDrawBonus(func(g *room, seat int) int {
		if kwLateSealActive(g, seat) {
			return 1
		}
		return 0
	})
	packOn("play-start", kwLateYongsi, func(g *room, seat int) []promptSpec {
		if !kwLateSealActive(g, seat) {
			return nil
		}
		targets := g.livingTargets(func(other int) bool { return other != seat })
		if len(targets) == 0 {
			return nil
		}
		return []promptSpec{{Key: "kw-late-zizhi", Name: "玉玺·知己知彼", Seat: seat, Source: seat,
			Eligible: targets, MinTargets: 1, MaxTargets: 1,
			Text: "玉玺：视为使用知己知彼，选择一名其他角色；随后按牌面规则观看其手牌或随机一张暗置武将牌"}}
	})
	packOnTrickDivert(func(g *room, _, target int, kind string) bool {
		if kind == kwKnownCard && kwLateSkill(g, target, kwLateYongsi) {
			g.announceSkill(target, kwLateYongsi)
			kwLateShowHand(g, target, kwLateYongsi, "成为知己知彼目标，庸肆展示所有手牌")
		}
		return false
	})
	registerPrompt("kw-late-zizhi", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) != 1 {
				return
			}
			target := a.Targets[0]
			if !g.alive(target) || target == a.Seat {
				return
			}
			used := card{Kind: kwKnownCard, Suit: "none", ConvertedBy: kwLateYongsi}
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.noteUsedCard(a.Seat, used)
			g.recordCombat(combatEvent{Type: "effect", Source: a.Seat, Target: target, Card: kwKnownCard, Skill: kwLateYongsi})
			g.startTrick(a.Seat, target, kwKnownCard)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			best := -1
			for _, target := range spec.Eligible {
				p := &g.Players[target]
				score := len(p.Hand)
				if !p.MainRevealed || !p.SubRevealed {
					score += 8
				}
				if !g.sameTeam(spec.Seat, target) {
					score += 4
				}
				if score > best {
					best, answer.Targets = score, []int{target}
				}
			}
			return answer, len(answer.Targets) > 0
		},
	})
}

/* ---------- 王荣 · 丰姿、吉占、赋颂 ---------- */

func kwLateFengziOffer(g *room, seat int, used card) (promptSpec, bool) {
	p := &g.Players[seat]
	if g.KingdomWar == nil || g.Turn != seat || g.TablePhase != "play" || !kwLateSkill(g, seat, kwLateFengzi) ||
		p.Counters[kwLateFengziUsed] == g.PhaseNumber+1 || !isBasicKind(used.Kind) && !isTrickKind(used.Kind) {
		return promptSpec{}, false
	}
	kind := cardType(used.Kind)
	spec := promptSpec{Key: kwLateFengzi, Name: "丰姿", Seat: seat, Source: seat, Skip: true,
		Pool: []card{used}, CardID: used.UseID, CardKind: used.Kind, Amount: len(g.CombatEvents) + 1,
		Text: "可弃置一张类型相同的手牌，令此牌的效果额外结算一次"}
	for _, c := range p.Hand {
		if cardType(c.Kind) == kind {
			spec.Options = append(spec.Options, fmt.Sprintf("弃置:%d", c.ID))
		}
	}
	return spec, len(spec.Options) > 0
}

func kwLateFengziPending(g *room, seat int, kind string) *promptSpec {
	for i := range g.PendingQueue {
		spec := g.PendingQueue[i].SkillPrompt
		if spec != nil && spec.Key == kwLateFengzi && spec.Seat == seat && spec.CardKind == kind {
			return spec
		}
	}
	return nil
}

func kwLateFinishAfterFengzi(g *room, seat int) {
	promptIndex, finishIndex := -1, -1
	for i, step := range g.PendingQueue {
		if step.Kind == finishTrickStep && finishIndex < 0 {
			finishIndex = i
		}
		if step.SkillPrompt != nil && step.SkillPrompt.Key == kwLateFengzi && step.SkillPrompt.Seat == seat {
			promptIndex = i
		}
	}
	if promptIndex < 0 || finishIndex < 0 || finishIndex > promptIndex {
		return
	}
	finish := g.PendingQueue[finishIndex]
	g.PendingQueue = slices.Delete(g.PendingQueue, finishIndex, finishIndex+1)
	promptIndex--
	g.PendingQueue = slices.Insert(g.PendingQueue, promptIndex+1, finish)
}

func kwLateFengziEvent(g *room, spec promptSpec) (combatEvent, []int, bool) {
	index := spec.Amount - 1
	if index < 0 || index >= len(g.CombatEvents) {
		return combatEvent{}, nil, false
	}
	event := g.CombatEvents[index]
	if event.Card != spec.CardKind {
		return combatEvent{}, nil, false
	}
	targets := slices.Clone(event.Targets)
	if len(targets) == 0 {
		targets = []int{event.Target}
	}
	return event, targets, true
}

func kwLateRegisterWangrong() {
	packOnCardUsed(func(g *room, seat int, used card) {
		p := &g.Players[seat]
		if isSlashKind(used.Kind) {
			switch p.Counters[kwLateFengziWine] {
			case 1:
				p.mark(kwLateFengziWine, 2)
			case 2:
				delete(p.Counters, kwLateFengziWine)
			}
		}
		if spec, ok := kwLateFengziOffer(g, seat, used); ok {
			if isSlashKind(used.Kind) || isTrickKind(used.Kind) {
				g.queuePrompt(spec)
			} else {
				// 桃、酒没有目标响应队列；保留询问，原牌效果随后执行，答完立即执行额外效果。
				g.askPrompt(spec)
			}
		}
	})
	packOnSlashDivert(func(g *room, source, target int, used *card, damage int) bool {
		if used == nil {
			return false
		}
		if spec := kwLateFengziPending(g, source, used.Kind); spec != nil {
			spec.Pool = []card{*used}
			spec.CardID = used.UseID
			p := &g.Players[source]
			p.mark(kwLateFengziDamage+strconv.Itoa(used.UseID), damage)
			if g.LastSlashDrunk {
				p.mark(kwLateFengziDrunk+strconv.Itoa(used.UseID), 1)
			}
		}
		return false
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		spec := kwLateFengziPending(g, source, kind)
		if spec == nil {
			return false
		}
		if g.LastDamageCard != nil {
			spec.Pool = []card{*g.LastDamageCard}
			spec.CardID = g.LastDamageCard.UseID
		}
		resume := pendingState{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind, DamageCard: g.LastDamageCard}
		g.PendingQueue = append([]pendingState{resume}, g.PendingQueue...)
		kwLateFinishAfterFengzi(g, source)
		g.Pending = false
		g.advancePending()
		return true
	})
	packOnGain(func(g *room, _ int, _ []card) {
		for seat := range g.seatCount() {
			kwLateFinishAfterFengzi(g, seat)
		}
	})
	registerPrompt(kwLateFengzi, promptHandler{
		Validate: func(g *room, _ promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			id, ok := kwLateOptionCard(a.Option)
			if !ok || len(a.Pool) != 1 {
				return promptError("请选择一张同类型手牌弃置")
			}
			for _, c := range g.Players[a.Seat].Hand {
				if c.ID == id && cardType(c.Kind) == cardType(a.Pool[0].Kind) {
					return nil
				}
			}
			return promptError("所选牌不在手中或类型不同")
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Pool) != 1 || !kwLateSkill(g, a.Seat, kwLateFengzi) {
				return
			}
			id, ok := kwLateOptionCard(a.Option)
			if !ok {
				return
			}
			var cost card
			for _, c := range g.Players[a.Seat].Hand {
				if c.ID == id && cardType(c.Kind) == cardType(a.Pool[0].Kind) {
					cost = c
					break
				}
			}
			if cost.ID == 0 {
				return
			}
			p := &g.Players[a.Seat]
			p.mark(kwLateFengziUsed, g.PhaseNumber+1)
			g.takeSkillCards(a.Seat, []card{cost})
			g.announceSkill(a.Seat, kwLateFengzi)
			g.record(fmt.Sprintf("%s 弃置 %s，令【%s】效果额外结算一次", g.battleLogName(a.Seat), kwLateCardLabel(cost), cardByID(a.CardKind).Name))
			g.queuePrompt(promptSpec{Key: kwLateFengzi + "-repeat", Name: "丰姿", Seat: a.Seat, Source: a.Seat,
				Pool: a.Pool, CardID: a.CardID, CardKind: a.CardKind, Amount: a.Amount, Automatic: true})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			var cheapest card
			for _, option := range spec.Options {
				id, _ := kwLateOptionCard(option)
				for _, c := range g.Players[spec.Seat].Hand {
					if c.ID == id && (cheapest.ID == 0 || aiCardValue(c) < aiCardValue(cheapest)) {
						cheapest = c
					}
				}
			}
			if cheapest.ID == 0 {
				return answer, true
			}
			invoke := aiCardValue(cheapest) <= 7
			if isSlashKind(spec.CardKind) || slices.Contains([]string{"duel", "fire_attack", "snatch", "dismantlement", "collateral"}, spec.CardKind) {
				_, targets, ok := kwLateFengziEvent(g, spec)
				hostile := false
				if ok {
					for _, target := range targets {
						if g.alive(target) && !g.sameTeam(spec.Seat, target) {
							hostile = true
							break
						}
					}
				}
				invoke = invoke && hostile
			}
			switch spec.CardKind {
			case "peach":
				invoke = g.Players[spec.Seat].HP < g.Players[spec.Seat].MaxHP
			case "analeptic":
				invoke = slices.ContainsFunc(g.Players[spec.Seat].Hand, func(c card) bool { return isSlashKind(c.Kind) })
			case "god_salvation", "amazing_grace", "iron_chain":
				invoke = aiCardValue(cheapest) <= 5
			}
			if !invoke {
				return answer, true
			}
			answer.Declined = false
			answer.Option = fmt.Sprintf("弃置:%d", cheapest.ID)
			return answer, true
		},
	})
	registerPrompt(kwLateFengzi+"-repeat", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if len(a.Pool) != 1 || !g.alive(a.Seat) {
			return
		}
		used := a.Pool[0]
		switch a.CardKind {
		case "peach":
			g.heal(a.Seat, 1)
			return
		case "analeptic":
			g.Players[a.Seat].mark(kwLateFengziWine, 1)
			g.record(g.battleLogName(a.Seat) + " 的丰姿酒令下一张杀再增加 1 点伤害")
			return
		case "jink":
			return
		}
		event, targets, ok := kwLateFengziEvent(g, promptSpec{Amount: a.Amount, CardKind: a.CardKind})
		if !ok {
			return
		}
		source := event.Source
		if !g.alive(source) {
			return
		}
		targets = slices.DeleteFunc(targets, func(target int) bool { return !g.alive(target) })
		if len(targets) == 0 {
			return
		}
		used.UseID = a.CardID
		g.LastSlashCard = nil
		if isSlashKind(used.Kind) {
			damage := g.Players[a.Seat].Counters[kwLateFengziDamage+strconv.Itoa(a.CardID)]
			if damage <= 0 {
				damage = 1
			}
			drunk := g.Players[a.Seat].Counters[kwLateFengziDrunk+strconv.Itoa(a.CardID)] != 0
			steps := make([]pendingState, 0, len(targets)-1)
			for _, target := range targets[1:] {
				steps = append(steps, pendingState{Kind: "slash-target", Source: source, Target: target, Card: &used,
					Damage: damage, SlashDrunk: drunk})
			}
			g.PendingQueue = append(steps, g.PendingQueue...)
			g.LastSlashDrunk = drunk
			g.startSlash(source, targets[0], &used, damage)
			return
		}
		g.LastDamageCard = &used
		switch {
		case used.Kind == kwAwaitCard:
			g.startKingdomWarAwaiting(source, targets)
		case used.Kind == "amazing_grace":
			g.startAmazingGrace(source, targets)
		case used.Kind == "savage_assault" || used.Kind == "archery_attack" || used.Kind == "god_salvation" ||
			used.Kind == "iron_chain" || len(targets) > 1:
			g.startAreaTrick(source, used.Kind, targets)
		default:
			g.startTrick(source, targets[0], used.Kind, true)
		}
	}})

	packOn("draw-start", kwLateJizhan, func(g *room, seat int) []promptSpec {
		if !kwLateSkill(g, seat, kwLateJizhan) || len(g.Deck)+len(g.Discard) == 0 {
			return nil
		}
		return []promptSpec{{Key: kwLateJizhan, Name: "吉占", Seat: seat, Source: seat, Skip: true,
			Options: []string{"改为吉占"}, Text: "放弃正常摸牌，展示牌堆顶牌并连续猜测下一张点数大小"}}
	})
	registerPrompt(kwLateJizhan, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwLateSkill(g, a.Seat, kwLateJizhan) {
				return
			}
			p := &g.Players[a.Seat]
			p.SkipDraw = true
			g.announceSkill(a.Seat, kwLateJizhan)
			first, ok := g.takeTop()
			if !ok {
				return
			}
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Skill: kwLateJizhan, Detail: "吉占展示牌堆顶"}, first)
			g.askPrompt(promptSpec{Key: kwLateJizhan + "-guess", Name: "吉占", Seat: a.Seat, Source: a.Seat,
				Pool: []card{first}, PoolOwned: true, Amount: cardRank(first), Options: []string{"大于", "小于"},
				Text: fmt.Sprintf("上一张为%d点；猜测下一张点数大于或小于它（相等即猜错）", cardRank(first))})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: "改为吉占", Declined: len(g.Deck)+len(g.Discard) < 2}.base(spec), true
		},
	})
	registerPrompt(kwLateJizhan+"-guess", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Option != "大于" && a.Option != "小于" {
				return
			}
			next, ok := g.takeTop()
			if !ok {
				g.receiveCards(a.Seat, a.Pool...)
				g.Players[a.Seat].mark(kwLateDeckGain, g.TurnNumber+1)
				return
			}
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Skill: kwLateJizhan, Detail: "吉占展示猜测结果"}, next)
			pool := append(slices.Clone(a.Pool), next)
			rank := cardRank(next)
			correct := a.Option == "大于" && rank > a.Amount || a.Option == "小于" && rank < a.Amount
			if correct {
				g.record(g.battleLogName(a.Seat) + " 吉占猜对，继续猜测")
				g.askPrompt(promptSpec{Key: kwLateJizhan + "-guess", Name: "吉占", Seat: a.Seat, Source: a.Seat,
					Pool: pool, PoolOwned: true, Amount: rank, Options: []string{"大于", "小于"},
					Text: fmt.Sprintf("上一张为%d点；继续猜测下一张", rank)})
				return
			}
			g.record(g.battleLogName(a.Seat) + " 吉占猜错，获得所有以此法展示的牌")
			g.receiveCards(a.Seat, pool...)
			g.Players[a.Seat].mark(kwLateDeckGain, g.TurnNumber+1)
		},
		AI: func(_ *room, spec promptSpec) (promptAnswer, bool) {
			option := "大于"
			if spec.Amount > 7 {
				option = "小于"
			}
			return promptAnswer{Option: option}.base(spec), true
		},
	})

	packOnDeath(func(g *room, killer, target int) bool {
		if !kwLateSkill(g, target, kwLateFusong) {
			return false
		}
		maxHP := g.Players[target].MaxHP
		candidates := g.livingTargets(func(seat int) bool { return g.Players[seat].MaxHP > maxHP })
		if len(candidates) == 0 {
			return false
		}
		g.PendingQueue = append([]pendingState{{Kind: "finish-death", Source: killer, Target: target}}, g.PendingQueue...)
		g.askPrompt(promptSpec{Key: kwLateFusong, Name: "赋颂", Seat: target, Source: target, AllowDead: true, Skip: true,
			Eligible: candidates, MinTargets: 1, MaxTargets: 1, Text: "可令一名体力上限大于你的角色选择获得丰姿或吉占"})
		return true
	})
	registerPrompt(kwLateFusong, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Targets[0]) {
				return
			}
			target := a.Targets[0]
			g.announceSkill(a.Seat, kwLateFusong)
			g.askPrompt(promptSpec{Key: kwLateFusong + "-gain", Name: "赋颂", Seat: target, Source: a.Seat, Aim: target,
				Options: []string{"丰姿", "吉占"}, Text: "选择获得丰姿或吉占"})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			allies := g.aiSupplyTargets(spec.Seat, spec.Eligible)
			if len(allies) == 0 {
				return promptAnswer{Declined: true}.base(spec), true
			}
			return promptAnswer{Targets: allies[:1]}.base(spec), true
		},
	})
	registerPrompt(kwLateFusong+"-gain", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			id := kwLateFengzi
			if a.Option == "吉占" {
				id = kwLateJizhan
			} else if a.Option != "丰姿" {
				return
			}
			p := &g.Players[a.Seat]
			if !slices.Contains(p.AcquiredSkills, id) {
				p.AcquiredSkills = append(p.AcquiredSkills, id)
			}
			g.record(fmt.Sprintf("%s 因「赋颂」获得「%s」", g.battleLogName(a.Seat), skillCatalog[id].Name))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			option := "吉占"
			if slices.Contains(g.Players[spec.Seat].AcquiredSkills, kwLateJizhan) {
				option = "丰姿"
			}
			return promptAnswer{Option: option}.base(spec), true
		},
	})
}

/* ---------- 界徐盛 · 破军（国战不限自己出牌阶段） ---------- */

func kwLateRegisterJieXusheng() {
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || !isSlashKind(used.Kind) || !kwLateSkill(g, source, kwLatePojun) || !g.alive(target) || g.areaCardCount(target) == 0 {
			return nil
		}
		limit := g.Players[target].HP
		return []promptSpec{{Key: kwLatePojun, Name: "破军", Seat: source, Source: source, Aim: target, Amount: limit, Skip: true,
			Text: fmt.Sprintf("可将 %s 至多 %d 张牌移出游戏，直到当前回合结束", g.battleLogName(target), limit)}}
	})
	registerPrompt(kwLatePojun, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwLateSkill(g, a.Seat, kwLatePojun) || !g.alive(a.Aim) {
				return
			}
			g.Players[a.Seat].PojunLeft = a.Amount
			g.announceSkill(a.Seat, kwLatePojun)
			g.continuePojun(a.Seat, a.Aim)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(spec.Seat, spec.Aim)}.base(spec), true
		},
	})
	packOnCardLost(func(g *room, owner int, c card) {
		if g.PendingKind != "area-pick" || g.PendingDeclared != "pojun" || g.PendingAim != owner ||
			!kwLateSkill(g, g.PendingSource, kwLatePojun) {
			return
		}
		for i := len(g.Exiled) - 1; i >= 0; i-- {
			entry := &g.Exiled[i]
			if entry.Owner == owner && entry.By == g.PendingSource && entry.Card.ID == c.ID {
				// 破军文本是“直到回合结束”，回合外使用杀也在当前回合结束归还。
				entry.By = g.Turn
				return
			}
		}
	})
	packOnSlashDamage(func(g *room, source, target int, used *card) int {
		if used == nil || !kwLateSkill(g, source, kwLatePojun) {
			return 0
		}
		attacker, victim := &g.Players[source], &g.Players[target]
		if len(victim.Hand) <= len(attacker.Hand) && len(victim.equipment()) <= len(attacker.equipment()) {
			g.record(g.battleLogName(source) + " 的「破军」令此杀伤害+1")
			return 1
		}
		return 0
	})
	// 丰姿双酒的额外加成只作用于下一张杀，并对该杀的每名目标分别生效。
	packOnSlashDamage(func(g *room, source, target int, used *card) int {
		if used != nil && g.Players[source].Counters[kwLateFengziWine] == 2 {
			return 1
		}
		return 0
	})
}

/* ---------- 界吕布 · 利驭（无双使用严格同规则别名） ---------- */

func kwLateLiyuDuel(g *room, owner, victim int) {
	if !g.alive(owner) || !g.alive(victim) {
		return
	}
	used := card{Kind: "duel", Suit: "none", ConvertedBy: kwLateLiyu}
	eligible := g.livingTargets(func(other int) bool {
		if other == owner || other == victim {
			return false
		}
		resolved, err := g.cardTarget(owner, used, other)
		return err == nil && resolved == other
	})
	if len(eligible) == 0 {
		return
	}
	g.askPrompt(promptSpec{Key: kwLateLiyu + "-duel", Name: "利驭", Seat: victim, Source: owner, Aim: victim,
		Eligible: eligible, MinTargets: 1, MaxTargets: 1, Text: "获得的是装备牌：由你指定另一名角色，吕布视为对其使用决斗"})
}

func kwLateRegisterJieLubu() {
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Damage <= 0 || step.Card == nil || !isSlashKind(step.Card.Kind) || step.Source == step.Target ||
			!g.alive(step.Source) || !g.alive(step.Target) || !kwLateSkill(g, step.Source, kwLateLiyu) || g.areaCardCount(step.Target) == 0 {
			return nil
		}
		spec := promptSpec{Key: kwLateLiyu, Name: "利驭", Seat: step.Source, Source: step.Source, Aim: step.Target, Skip: true,
			Text: "杀造成伤害后，可获得其区域里的一张牌"}
		p := &g.Players[step.Target]
		if len(p.Hand) > 0 {
			spec.Options = append(spec.Options, "随机获得一张手牌")
		}
		for _, c := range append(p.equipment(), p.Delayed...) {
			spec.Options = append(spec.Options, fmt.Sprintf("获得:%d", c.ID))
		}
		if len(spec.Options) == 0 {
			return nil
		}
		return []promptSpec{spec}
	})
	registerPrompt(kwLateLiyu, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) || !kwLateSkill(g, a.Seat, kwLateLiyu) {
				return
			}
			var taken card
			if a.Option == "随机获得一张手牌" && len(g.Players[a.Aim].Hand) > 0 {
				hand := g.Players[a.Aim].Hand
				taken = hand[rand.IntN(len(hand))]
			} else if id, ok := kwLateOptionCard(a.Option); ok {
				for _, c := range append(g.Players[a.Aim].equipment(), g.Players[a.Aim].Delayed...) {
					if c.ID == id {
						taken = c
						break
					}
				}
			}
			if taken.ID == 0 || !g.removeAreaCard(a.Aim, taken) {
				return
			}
			g.announceSkill(a.Seat, kwLateLiyu)
			g.receiveCards(a.Seat, taken)
			g.onCardLost(a.Aim, taken)
			g.record(fmt.Sprintf("%s 发动「利驭」，获得 %s 区域里的一张牌", g.battleLogName(a.Seat), g.battleLogName(a.Aim)))
			if !isEquipKind(taken.delayedKind()) {
				g.draw(a.Aim, 1)
				return
			}
			kwLateLiyuDuel(g, a.Seat, a.Aim)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: g.sameTeam(spec.Seat, spec.Aim)}.base(spec)
			if answer.Declined {
				return answer, true
			}
			bestValue := -1
			for _, option := range spec.Options {
				value := 3
				if id, ok := kwLateOptionCard(option); ok {
					for _, c := range g.Players[spec.Aim].equipment() {
						if c.ID == id {
							value = aiCardValue(c) + 2
						}
					}
				}
				if value > bestValue {
					bestValue, answer.Option = value, option
				}
			}
			return answer, answer.Option != ""
		},
	})
	registerPrompt(kwLateLiyu+"-duel", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) != 1 || !g.alive(a.Source) || !g.alive(a.Targets[0]) {
				return
			}
			target := a.Targets[0]
			used := card{Kind: "duel", Suit: "none", ConvertedBy: kwLateLiyu}
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.noteUsedCard(a.Source, used)
			g.recordCombat(combatEvent{Source: a.Source, Target: target, Card: "duel", Suit: "none", Skill: kwLateLiyu})
			g.startTrick(a.Source, target, "duel")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			enemies := g.enemies(spec.Source)
			for _, target := range spec.Eligible {
				if slices.Contains(enemies, target) {
					return promptAnswer{Targets: []int{target}}.base(spec), true
				}
			}
			if len(spec.Eligible) > 0 {
				return promptAnswer{Targets: spec.Eligible[:1]}.base(spec), true
			}
			return promptAnswer{}, false
		},
	})
}

/* ---------- 界太史慈 · 天义、酣战 ---------- */

func kwLateHanzhanSuppressed(g *room, seat int) bool {
	if g.KingdomWar == nil || seat < 0 || seat >= g.seatCount() {
		return false
	}
	p := &g.Players[seat]
	if !kwLateRoleHasSkill(p, p.Role, kwLateHanzhan) && !kwLateRoleHasSkill(p, p.SubRole, kwLateHanzhan) {
		return false
	}
	if kwLateSkill(g, seat, kwLateHanzhan) {
		return false
	}
	return !slices.Contains(p.AcquiredSkills, "hanzhan_jie") && p.IncarnationSkill != "hanzhan_jie"
}

func kwLateRegisterJieTaishici() {
	registerPackSkill(kwLateTianyi, packSkill{
		Once: true, Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !kwLateSkill(g, seat, kwLateTianyi) || len(g.Players[seat].Hand) == 0 {
				return nil
			}
			a := actionFor(kwLateTianyi, "", 1, "eligible")
			a.EligibleTargets = g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].Hand) > 0 })
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{a}
		},
		Cards: func(g *room, seat int, _ skillAction) []int {
			hand := slices.Clone(g.Players[seat].Hand)
			slices.SortStableFunc(hand, func(a, b card) int {
				if cardRank(a) != cardRank(b) {
					return cardRank(b) - cardRank(a)
				}
				return aiCardValue(a) - aiCardValue(b)
			})
			if len(hand) == 0 {
				return nil
			}
			return []int{hand[0].ID}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, selected []card, targets []int) error {
			if len(selected) != 1 || len(targets) != 1 || !kwLateSkill(g, seat, kwLateTianyi) ||
				!g.startPindian(kwWuTianyi, seat, targets[0], selected[0]) {
				return promptError("双方必须有手牌才能拼点")
			}
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) != 1 || g.sameTeam(t.seat, m.Target) || !g.canStrike(t.seat) {
				return 0, false
			}
			hasSlash := slices.ContainsFunc(g.Players[t.seat].Hand, func(c card) bool {
				return c.ID != selected[0].ID && isSlashKind(g.effectiveCard(t.seat, c).Kind)
			})
			if !hasSlash {
				return 0, false
			}
			score := 2.5 + .75*float64(cardRank(selected[0])-7) + t.attackValue(m.Target, 1)/3
			return score, score > 1
		},
	})
	// 通用拼点流程通过别名识别酣战；这里补上国战铁骑的单武将失效判定。
	for _, key := range []string{"hanzhan_jie", "hanzhan_jie-take"} {
		original := promptHandlers[key]
		registerPrompt(key, promptHandler{
			Validate: original.Validate,
			AI:       original.AI,
			Resolve: func(g *room, a promptAnswer) {
				if kwLateHanzhanSuppressed(g, a.Seat) {
					return
				}
				original.Resolve(g, a)
			},
		})
	}
}

/* ---------- 马云騄 · 凤魄（马术使用严格同规则别名） ---------- */

func kwLateFengpoOffer(g *room, source, target int, used card) (promptSpec, bool) {
	p := &g.Players[source]
	if g.Turn != source || source == target || !g.alive(target) || !kwLateSkill(g, source, kwLateFengpo) ||
		p.Counters[kwLateFengpoTurn] == g.TurnNumber+1 {
		return promptSpec{}, false
	}
	p.mark(kwLateFengpoTurn, g.TurnNumber+1)
	return promptSpec{Key: kwLateFengpo, Name: "凤魄", Seat: source, Source: source, Aim: target, Skip: true,
		Pool: []card{used}, CardID: used.UseID, Options: []string{"摸X张牌", "令此牌伤害+X"},
		Text: "本回合首次使用杀或决斗指定目标；X为目标方片手牌数"}, true
}

func kwLateFengpoX(g *room, target int) int {
	return kwLateCount(g.Players[target].Hand, func(c card) bool { return g.effectiveSuit(target, c) == diamond })
}

func kwLateRegisterMayunlu() {
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || !isSlashKind(used.Kind) {
			return nil
		}
		if spec, ok := kwLateFengpoOffer(g, source, target, *used); ok {
			return []promptSpec{spec}
		}
		return nil
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		if kind != "duel" || g.LastDamageCard == nil {
			return false
		}
		spec, ok := kwLateFengpoOffer(g, source, target, *g.LastDamageCard)
		if !ok {
			return false
		}
		resume := pendingState{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind, DamageCard: g.LastDamageCard}
		g.PendingQueue = append([]pendingState{resume}, g.PendingQueue...)
		g.askPrompt(spec)
		return true
	})
	registerPrompt(kwLateFengpo, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Aim) || !kwLateSkill(g, a.Seat, kwLateFengpo) {
				return
			}
			x := kwLateFengpoX(g, a.Aim)
			g.announceSkill(a.Seat, kwLateFengpo)
			if a.Option == "摸X张牌" {
				g.draw(a.Seat, x)
				g.record(fmt.Sprintf("%s 的「凤魄」摸 %d 张牌", g.battleLogName(a.Seat), x))
				return
			}
			if a.Option != "令此牌伤害+X" {
				return
			}
			value := (a.Aim+1)<<16 | (x + 1)
			g.Players[a.Seat].mark(kwLateFengpoDamage+strconv.Itoa(a.CardID), value)
			g.record(fmt.Sprintf("%s 的「凤魄」令此牌对 %s 的伤害+%d", g.battleLogName(a.Seat), g.battleLogName(a.Aim), x))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			option := "令此牌伤害+X"
			if g.sameTeam(spec.Seat, spec.Aim) || len(g.Players[spec.Aim].Hand) >= 4 {
				option = "摸X张牌"
			}
			return promptAnswer{Option: option}.base(spec), true
		},
	})
	packOnSlashDamage(func(g *room, source, target int, used *card) int {
		if used == nil {
			return 0
		}
		value := g.Players[source].Counters[kwLateFengpoDamage+strconv.Itoa(used.UseID)]
		if value>>16 != target+1 {
			return 0
		}
		return max(0, (value&0xffff)-1)
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Kind != "duel" || e.Source < 0 || e.DamageCard == nil {
			return false, nil
		}
		value := g.Players[e.Source].Counters[kwLateFengpoDamage+strconv.Itoa(e.DamageCard.UseID)]
		if value>>16 == e.Target+1 {
			e.Amount += max(0, (value&0xffff)-1)
		}
		return false, nil
	})
}

/* ---------- 蒋干 · 伪诚、盗书 ---------- */

func kwLateOfferWeicheng(g *room, owner int) {
	if g.KingdomWar == nil || g.Phase != playing || !g.alive(owner) || !kwLateSkill(g, owner, kwLateWeicheng) ||
		len(g.Players[owner].Hand) >= g.Players[owner].HP {
		return
	}
	g.queuePrompt(promptSpec{Key: kwLateWeicheng, Name: "伪诚", Seat: owner, Source: owner, Skip: true,
		Text: "其他角色获得了你的手牌，且你的手牌数小于体力值，可摸一张牌"})
}

func kwLateSyncHandOwners(g *room) {
	tracker := &g.Players[0]
	if tracker.Counters == nil {
		tracker.Counters = map[string]int{}
	}
	for key := range tracker.Counters {
		if strings.HasPrefix(key, kwLateHandOwner) {
			delete(tracker.Counters, key)
		}
	}
	for seat := range g.seatCount() {
		for _, c := range g.Players[seat].Hand {
			tracker.Counters[kwLateHandOwner+strconv.Itoa(c.ID)] = seat + 1
		}
	}
}

func kwLateForgetHandCard(g *room, c card) {
	delete(g.Players[0].Counters, kwLateHandOwner+strconv.Itoa(c.ID))
}

func kwLateRegisterJianggan() {
	packOnGameStart(kwLateSyncHandOwners)
	packOnTurnReset(func(g *room, _ int) { kwLateSyncHandOwners(g) })
	packOnGain(func(g *room, receiver int, cards []card) {
		if g.KingdomWar == nil || g.Phase != playing {
			return
		}
		tracker := &g.Players[0]
		fromDraw := false
		if n := len(g.CombatEvents); n > 0 {
			event := g.CombatEvents[n-1]
			fromDraw = event.Type == "draw" && event.Target == receiver
		}
		seen := map[int]bool{}
		for _, c := range cards {
			key := kwLateHandOwner + strconv.Itoa(c.ID)
			owner := tracker.Counters[key] - 1
			if owner < 0 {
				if n := len(g.CombatEvents); n > 0 {
					event := g.CombatEvents[n-1]
					if event.Type == "give" && event.Target == receiver {
						owner = event.Source
					}
				}
			}
			if !fromDraw && owner >= 0 && owner != receiver && !seen[owner] {
				seen[owner] = true
				kwLateOfferWeicheng(g, owner)
			}
			tracker.mark(key, receiver+1)
		}
	})
	packOnDiscard(func(g *room, _ int, cards []card) {
		for _, c := range cards {
			kwLateForgetHandCard(g, c)
		}
	})
	packOnCardLost(func(g *room, owner int, c card) {
		tracker := &g.Players[0]
		key := kwLateHandOwner + strconv.Itoa(c.ID)
		if tracker.Counters[key] != owner+1 {
			return
		}
		for seat := range g.seatCount() {
			if seat != owner && slices.ContainsFunc(g.Players[seat].Hand, func(current card) bool { return current.ID == c.ID }) {
				tracker.mark(key, seat+1)
				kwLateOfferWeicheng(g, owner)
				return
			}
		}
		for _, pile := range [][]card{g.Deck, g.Discard} {
			if slices.ContainsFunc(pile, func(current card) bool { return current.ID == c.ID }) {
				kwLateForgetHandCard(g, c)
				return
			}
		}
	})
	registerPrompt(kwLateWeicheng, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			// 手牌数条件已在获得牌的触发时点检查；等待询问期间的后续移动不反噬本次触发。
			if a.Declined || !g.alive(a.Seat) || !kwLateSkill(g, a.Seat, kwLateWeicheng) {
				return
			}
			g.announceSkill(a.Seat, kwLateWeicheng)
			g.draw(a.Seat, 1)
		},
		AI: func(_ *room, spec promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(spec), true },
	})

	registerPackSkill(kwLateDaoshu, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !kwLateSkill(g, seat, kwLateDaoshu) || p.Counters[kwLateDaoshuUsed] == g.PhaseNumber+1 {
				return nil
			}
			targets := g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].Hand) > 0 })
			if len(targets) == 0 {
				return nil
			}
			var actions []skillAction
			for _, suit := range []string{spade, heart, club, diamond} {
				a := actionFor(kwLateDaoshu, suit, 0, "eligible")
				a.Name = "盗书·选择" + suitName(suit)
				a.EligibleTargets = targets
				actions = append(actions, a)
			}
			return actions
		},
		Use: func(g *room, seat int, _ move, info skillAction, _ []card, targets []int) error {
			if len(targets) != 1 || !kwLateSkill(g, seat, kwLateDaoshu) {
				return promptError("盗书须选择一名有手牌的角色")
			}
			target := targets[0]
			hand := g.Players[target].Hand
			if len(hand) == 0 {
				return promptError("目标没有手牌")
			}
			taken := hand[rand.IntN(len(hand))]
			if !kwLateTransfer(g, target, seat, taken, kwLateDaoshu) {
				return promptError("获得的牌已不在目标手中")
			}
			matched := g.effectiveSuit(seat, taken) == info.Choice
			g.record(fmt.Sprintf("%s 盗书选择%s，获得 %s", g.battleLogName(seat), suitName(info.Choice), kwLateCardLabel(taken)))
			if matched {
				g.record(g.battleLogName(seat) + " 猜中花色，造成1点伤害且盗书视为未发动")
				g.LastDamageCard, g.LastSlashCard = nil, nil
				g.damage(seat, target, 1, "skill")
				return nil
			}
			g.Players[seat].mark(kwLateDaoshuUsed, g.PhaseNumber+1)
			stolenSuit := g.effectiveSuit(seat, taken)
			allowed := skillCardIDs(g.Players[seat].Hand, func(c card) bool { return g.effectiveSuit(seat, c) != stolenSuit })
			if len(allowed) == 0 {
				kwLateShowHand(g, seat, kwLateDaoshu, "盗书没有不同花色手牌可交给目标")
				return nil
			}
			g.askPrompt(promptSpec{Key: kwLateDaoshu + "-give", Name: "盗书", Seat: seat, Source: seat, Aim: target,
				AllowedCards: allowed, MinCards: 1, MaxCards: 1, Text: "花色不同：交给目标一张与获得牌花色不同的手牌"})
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			return 4.5 + float64(len(g.Players[m.Target].Hand))/4, !g.sameTeam(t.seat, m.Target)
		},
	})
	registerPrompt(kwLateDaoshu+"-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) == 1 {
				kwLateGive(g, a.Seat, a.Aim, a.Cards[0], kwLateDaoshu)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			pool := slices.DeleteFunc(slices.Clone(g.Players[spec.Seat].Hand), func(c card) bool { return !slices.Contains(spec.AllowedCards, c.ID) })
			return promptAnswer{Cards: kwLateCheapest(pool, 1)}.base(spec), true
		},
	})
}

/* ---------- 鲁芝 · 清忠、卫境 ---------- */

func kwLateQingzhongSwap(g *room, first, second int) {
	if first == second || !g.alive(first) || !g.alive(second) {
		return
	}
	a, b := &g.Players[first], &g.Players[second]
	firstHand, secondHand := a.Hand, b.Hand
	a.Hand, b.Hand = nil, nil
	g.receiveCards(first, secondHand...)
	g.receiveCards(second, firstHand...)
	g.receivedFrom(first, second, len(secondHand))
	g.receivedFrom(second, first, len(firstHand))
	g.afterHandLost(first, len(firstHand))
	g.afterHandLost(second, len(secondHand))
	g.recordCombat(combatEvent{Type: "give", Source: first, Target: second, Skill: kwLateQingzhong, Count: len(firstHand)})
	g.recordCombat(combatEvent{Type: "give", Source: second, Target: first, Skill: kwLateQingzhong, Count: len(secondHand)})
	g.record(fmt.Sprintf("「清忠」：%s 与 %s 交换手牌", g.battleLogName(first), g.battleLogName(second)))
}

func kwLateWeijingUsed(g *room, seat int) bool {
	return g.Players[seat].Counters[kwLateWeijingRound] != 0
}

func kwLateRegisterLuzhi() {
	packOn("play-start", kwLateQingzhong, func(g *room, seat int) []promptSpec {
		if !kwLateSkill(g, seat, kwLateQingzhong) {
			return nil
		}
		return []promptSpec{{Key: kwLateQingzhong, Name: "清忠", Seat: seat, Source: seat, Skip: true,
			Options: []string{"摸两张牌"}, Text: "摸两张牌；本阶段结束时与手牌数最少的角色交换手牌"}}
	})
	registerPrompt(kwLateQingzhong, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwLateSkill(g, a.Seat, kwLateQingzhong) {
				return
			}
			g.announceSkill(a.Seat, kwLateQingzhong)
			g.Players[a.Seat].mark(kwLateQingzhongPhase, g.PhaseNumber+1)
			g.draw(a.Seat, 2)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			p := &g.Players[spec.Seat]
			projected := len(p.Hand) + 2
			invoke := true
			for _, other := range g.livingTargets(func(other int) bool { return other != spec.Seat }) {
				if len(g.Players[other].Hand) >= projected {
					continue
				}
				invoke = g.sameTeam(spec.Seat, other)
				break
			}
			return promptAnswer{Option: "摸两张牌", Declined: !invoke}.base(spec), true
		},
	})
	packOnPlayEnd(func(g *room, seat int) {
		p := &g.Players[seat]
		if p.Counters[kwLateQingzhongPhase] != g.PhaseNumber+1 {
			return
		}
		delete(p.Counters, kwLateQingzhongPhase)
		if !g.alive(seat) || !kwLateSkill(g, seat, kwLateQingzhong) {
			return
		}
		living := g.livingTargets(func(int) bool { return true })
		if len(living) == 0 {
			return
		}
		least := len(g.Players[living[0]].Hand)
		for _, other := range living[1:] {
			least = min(least, len(g.Players[other].Hand))
		}
		eligible := slices.DeleteFunc(slices.Clone(living), func(other int) bool { return len(g.Players[other].Hand) != least })
		g.askPrompt(promptSpec{Key: kwLateQingzhong + "-swap", Name: "清忠", Seat: seat, Source: seat,
			Eligible: eligible, MinTargets: 1, MaxTargets: 1, Text: "选择一名手牌数最少的角色交换手牌（选择自己则不交换）"})
	})
	registerPrompt(kwLateQingzhong+"-swap", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) == 1 {
				kwLateQingzhongSwap(g, a.Seat, a.Targets[0])
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			for _, target := range spec.Eligible {
				if g.sameTeam(spec.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(spec), true
				}
			}
			if slices.Contains(spec.Eligible, spec.Seat) {
				return promptAnswer{Targets: []int{spec.Seat}}.base(spec), true
			}
			return promptAnswer{Targets: spec.Eligible[:1]}.base(spec), true
		},
	})

	packOnRoundReset(func(g *room, seat int) { delete(g.Players[seat].Counters, kwLateWeijingRound) })
	registerPackSkill(kwLateWeijing, packSkill{
		Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			if !kwLateSkill(g, seat, kwLateWeijing) || kwLateWeijingUsed(g, seat) {
				return nil
			}
			if g.Pending {
				if g.PendingTarget != seat {
					return nil
				}
				switch g.PendingKind {
				case "strike", "archery":
					a := actionFor(kwLateWeijing, "jink", 0, "")
					a.Name = "卫境·视为使用闪"
					return []skillAction{a}
				case "savage", "duel", "luanwu", "tiaoxin", "collateral", "blade":
					if g.Players[seat].NoSlash {
						return nil
					}
					a := actionFor(kwLateWeijing, "slash", 0, "")
					a.Name = "卫境·视为使用杀"
					if g.PendingKind == "luanwu" {
						a.Aim = "eligible"
						a.EligibleTargets = g.chaosTargets(seat)
						if len(a.EligibleTargets) == 0 {
							return nil
						}
					}
					return []skillAction{a}
				default:
					return nil
				}
			}
			used := card{Kind: "slash", Suit: "none", ConvertedBy: kwLateWeijing}
			if !g.canStrike(seat, used) {
				return nil
			}
			var targets []int
			for other := range g.seatCount() {
				if resolved, err := g.cardTarget(seat, used, other); err == nil && resolved == other {
					targets = append(targets, other)
				}
			}
			if len(targets) == 0 {
				return nil
			}
			a := actionFor(kwLateWeijing, "slash", 0, "eligible")
			a.Name = "卫境·视为使用杀"
			a.EligibleTargets = targets
			a.Targets, a.MinTargets = min(g.maxSlashTargets(seat, "slash"), len(targets)), 1
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, _ []card, targets []int) error {
			if kwLateWeijingUsed(g, seat) || !kwLateSkill(g, seat, kwLateWeijing) {
				return promptError("本轮卫境已发动")
			}
			used := card{Kind: info.Choice, Suit: "none", ConvertedBy: kwLateWeijing}
			g.Players[seat].mark(kwLateWeijingRound, 1)
			if g.Pending {
				return g.resolveDeclaredResponse(seat, action, used)
			}
			if len(targets) == 0 {
				delete(g.Players[seat].Counters, kwLateWeijingRound)
				return promptError("卫境杀须选择目标")
			}
			action.Action = "play"
			action.Target, action.Targets = targets[0], targets
			if err := g.playEffectiveCard(seat, action, used, nil); err != nil {
				delete(g.Players[seat].Counters, kwLateWeijingRound)
				return err
			}
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			used := card{Kind: "slash", Suit: "none", ConvertedBy: kwLateWeijing}
			return t.slashValue(&used, m.Target, 1) + 1, true
		},
	})
}
