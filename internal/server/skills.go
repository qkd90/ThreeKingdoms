package server

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	zaoxianFieldThreshold = 3
	afterDamageStep       = "after-damage"
	afterRetaliationStep  = "after-damage-retaliation"
	afterHPLossStep       = "after-hp-loss"
	finishTrickStep       = "trick-finish"
)

func (g *room) effectiveSuit(seat int, c card) string {
	suit := c.suit()
	if suit == spade && (g.hasSkill(seat, "hongyan") || g.hasSkill(seat, "hongyan_jie")) {
		return heart
	}
	return suit
}

func (g *room) isRed(seat int, c card) bool {
	suit := g.effectiveSuit(seat, c)
	return suit == heart || suit == diamond || suit == "red"
}

func (g *room) isBlack(seat int, c card) bool {
	suit := g.effectiveSuit(seat, c)
	return suit == spade || suit == club || suit == "black"
}

func (g *room) startPending(kind string, source, target, damage int) {
	g.PendingQueue = nil
	g.PendingNullCount = 0
	g.setPending(pendingState{Kind: kind, Source: source, Target: target, Aim: target, Damage: damage, Guard: 1})
}

// startPendingMulti 让群体效果依次对每个目标发起响应，前一个结算后自动推进。
func (g *room) startPendingMulti(kind string, source int, targets []int, damage int) {
	g.PendingQueue = nil
	if len(targets) == 0 {
		g.resetPending()
		return
	}
	specs := make([]pendingState, 0, len(targets))
	for _, target := range targets {
		specs = append(specs, pendingState{Kind: kind, Source: source, Target: target, Aim: target, Damage: damage, Guard: 1})
	}
	for _, spec := range specs[1:] {
		g.PendingQueue = append(g.PendingQueue, spec)
	}
	g.setPending(specs[0])
}

func (g *room) setPending(p pendingState) {
	g.Pending = true
	g.PendingKind = p.Kind
	if p.Kind != promptKind {
		g.Prompt = nil
	}
	g.PendingSource = p.Source
	g.PendingTarget = p.Target
	g.PendingAim = p.Aim
	g.PendingDamage = p.Damage
	g.PendingGuard = p.Guard
	g.PendingPropagated = p.Propagated
	g.PendingArmorTried = p.ArmorTried
	g.PendingShifeiUsed = p.ShifeiUsed
	g.PendingEquipmentPrompted = p.EquipmentPrompted
	g.PendingNature = p.Nature
	g.PendingDeclared = p.Declared
	g.PendingAreaSeed = p.AreaSeed
	if p.Card != nil {
		g.PendingCard = p.Card
	}
	if p.DamageCard != nil {
		g.LastDamageCard = p.DamageCard
	}
}

func (g *room) currentSpec() pendingState {
	if g.PendingKind == promptKind && g.Prompt != nil {
		return pendingState{Kind: "skill-prompt", SkillPrompt: g.Prompt}
	}
	return pendingState{Kind: g.PendingKind, Source: g.PendingSource, Target: g.PendingTarget,
		Aim: g.PendingAim, Damage: g.PendingDamage, Guard: g.PendingGuard, Declared: g.PendingDeclared,
		Propagated: g.PendingPropagated, ArmorTried: g.PendingArmorTried, ShifeiUsed: g.PendingShifeiUsed,
		Nature: g.PendingNature, AreaSeed: g.PendingAreaSeed, EquipmentPrompted: g.PendingEquipmentPrompted}
}

func (g *room) advancePending() {
	for len(g.PendingQueue) > 0 {
		next := g.PendingQueue[0]
		g.PendingQueue = g.PendingQueue[1:]
		if next.ShifeiDodge {
			if g.alive(next.Target) {
				g.setPending(next)
				g.announceSkill(next.Target, "shifei")
				g.recordCombat(combatEvent{Source: next.Target, Target: next.Source, Card: "jink", Suit: "none", Skill: "shifei", Response: true})
				g.finishDodge(next.Target)
				return
			}
			continue
		}
		if next.Kind == "skill-prompt" && next.SkillPrompt != nil {
			spec := *next.SkillPrompt
			g.Pending = false
			if spec.Key == "zhuikong" && !g.canZhuikong(spec.Seat, spec.Aim) {
				continue
			}
			if spec.Tag != "dying" || g.alive(spec.Aim) && g.Players[spec.Aim].HP <= 0 {
				g.askPrompt(spec)
				if g.Pending {
					return
				}
			}
			continue
		}
		if next.Kind == "dying-rescue" {
			g.Pending = false
			if g.alive(next.Target) && g.Players[next.Target].HP <= 0 {
				if g.startDying(next.Source, next.Target, nil) || g.Pending || g.Phase != playing {
					return
				}
			}
			continue
		}
		if next.Kind == "finish-death" {
			g.Pending = false
			g.finishElimination(next.Source, next.Target)
			if g.Pending || g.Phase != playing {
				return
			}
			continue
		}
		if next.Kind == "fencheng-next" {
			g.Pending = false
			if next.Declared == "fencheng_jie" {
				g.fenchengNext(next.Source, next.Target, next.Damage, next.Guard)
			} else {
				g.fenchengNext(next.Source, next.Target, next.Damage)
			}
			if g.Pending {
				return
			}
			continue
		}
		if next.Kind == "fuzhu-next" {
			g.Pending = false
			g.fuzhuNext(next.Source, next.Target, next.Guard)
			if g.Pending {
				return
			}
			continue
		}
		if next.Kind == "resume-phase-discard" {
			g.Pending = false
			if g.alive(next.Target) {
				g.continuePhaseDiscard(next.Target, next.Declared, next.Guard)
				return
			}
			continue
		}
		if next.Kind == "end-after-discard" {
			g.Pending = false
			g.finishAfterDiscard(next.Target)
			return
		}
		if next.Kind == "after-skipped-turn" {
			g.Pending = false
			g.startTurn(g.nextTurnSeat(next.Target))
			return
		}
		if next.Kind == "resume-nullify" {
			g.setPending(pendingState{Kind: "nullify", Source: next.Source, Target: next.Target, Aim: next.Aim, Declared: next.Declared})
			g.continueNullify(next.Target)
			return
		}
		if next.Kind == "after-round-start" {
			g.Pending = false
			if g.alive(next.Target) {
				g.afterRoundStart(next.Target)
				return
			}
			continue
		}
		if next.Kind == "resume-draw-start" || next.Kind == "resume-play-start" {
			g.Pending = false
			if g.alive(next.Target) {
				if next.Kind == "resume-draw-start" {
					g.beginDrawStage(next.Target)
				} else {
					g.enterPlayPhase(next.Target)
				}
				return
			}
			continue
		}
		if next.Kind == "skill-hp" {
			g.Pending = false
			if g.alive(next.Target) {
				g.loseHP(next.Target, next.Damage)
				if g.Pending || g.Phase != playing {
					return
				}
			}
			continue
		}
		if next.Kind == "damage-apply" || next.Kind == "damage-final" {
			g.Pending = false
			g.applyDamage(next)
			if g.Pending || g.Phase != playing {
				return
			}
			continue
		}
		if next.Kind == finishTrickStep {
			g.discardTrickPayment(next)
			continue
		}
		if next.Declared == "amazing_grace" && len(g.GracePool) == 0 {
			continue
		}
		if next.Followup && g.alive(next.Target) {
			kind := next.Declared
			switch next.Kind {
			case "savage":
				kind = "savage_assault"
			case "archery":
				kind = "archery_attack"
			}
			detail := ""
			if kind == "god_salvation" && g.Players[next.Target].HP >= g.Players[next.Target].MaxHP {
				detail = "体力已满"
			}
			event := combatEvent{Type: "effect", Source: next.Source, Target: next.Target, Card: kind, Detail: detail}
			if next.DamageCard != nil && next.DamageCard.Kind == kind && next.DamageCard.Material == nil {
				g.recordCombat(event, *next.DamageCard)
			} else {
				g.recordCombat(event)
			}
		}
		if next.Kind == "trick-check" {
			if !next.Prompted {
				offers := g.jieDamageTargetOffers(next.Source, next.Aim, next.DamageCard)
				if len(offers) > 0 {
					next.Prompted = true
					g.PendingQueue = append([]pendingState{next}, g.PendingQueue...)
					g.startPromptChain(offers)
					return
				}
			}
			if !next.Prompted && g.offerZhenlie(next) {
				return
			}
			if g.alive(next.Aim) && g.zhichiBlocks(next.Source, next.Aim, next.Declared) {
				if len(g.PendingQueue) > 0 && g.PendingQueue[0].Followup && g.PendingQueue[0].Target == next.Aim {
					g.PendingQueue = g.PendingQueue[1:]
				}
				continue
			}
			if g.alive(next.Aim) && (next.DamageCard == nil || next.DamageCard.UseFlags&benxiCannotCancel == 0) &&
				g.startNullify(next.Source, next.Aim, next.Declared) {
				return
			}
			continue
		}
		if handled, stop := g.advanceKingdomWarCardStep(next); handled {
			if stop {
				return
			}
			continue
		}
		if next.Kind == "trick-start" {
			g.Pending = false
			g.LastDamageCard = next.DamageCard
			g.startTrick(next.Source, next.Target, next.Declared, true)
			if g.Pending {
				return
			}
			continue
		}
		if next.Kind == "qianxun-jie-trick" || next.Kind == "qianxun-jie-delayed" {
			g.Pending = false
			if next.Kind == "qianxun-jie-delayed" {
				c := next.PlayedCards[0]
				if g.alive(next.Target) {
					g.resolveDelayed(next.Target, c, next.Declared, true)
				} else {
					g.discardPublic(c)
				}
			} else if g.alive(next.Target) {
				g.LastDamageCard = next.DamageCard
				g.applyTrickEffect(next.Source, next.Target, next.Declared, true)
			}
			if g.Pending {
				return
			}
			continue
		}
		if next.Kind == "effect" {
			g.Pending = false
			if g.alive(next.Target) {
				g.LastDamageCard = next.DamageCard
				g.applyTrickEffect(next.Source, next.Target, next.Declared)
				if g.Pending {
					return
				}
			}
			continue
		}
		if next.Kind == "attack" {
			g.Pending = false
			if g.alive(next.Source) && g.alive(next.Target) {
				g.resolveAttack(next.Source, next.Target, next.Damage)
				if g.Pending {
					return
				}
			}
			continue
		}
		if next.Kind == "slash-target" {
			g.Pending = false
			g.LastSlashDrunk = next.SlashDrunk
			g.startSlash(next.Source, next.Target, next.Card, next.Damage, next.Prompted)
			if g.Pending {
				return
			}
			continue
		}
		if next.Kind == "lihuo-end" || next.Kind == "slash-finish" {
			g.Pending = false
			if g.alive(next.Source) {
				g.finishSlashSkill(next)
			}
			if g.Pending || g.Phase != playing {
				return
			}
			continue
		}
		if next.Kind == "juxiang" {
			if g.alive(next.Target) && g.hasSkill(next.Target, "juxiang") && next.Card != nil &&
				g.collectPlayed(next.Target, next.Card) {
				owner := &g.Players[next.Target]
				g.announceSkill(next.Target, "juxiang")
				g.record(owner.battleLogName() + " 发动「巨象」，获得南蛮入侵")
			}
			continue
		}
		if next.Kind == "skill-damage" {
			g.Pending = false
			if g.alive(next.Source) && g.alive(next.Target) {
				g.damage(next.Source, next.Target, next.Damage, "skill")
			}
			if g.Pending {
				return
			}
			continue
		}
		if next.Kind == "tianxiang-draw" {
			if g.alive(next.Target) {
				p := &g.Players[next.Target]
				g.draw(next.Target, min(5, p.MaxHP-p.HP))
			}
			continue
		}
		if next.Kind == afterDamageStep || next.Kind == afterRetaliationStep {
			g.Pending = false
			g.finishDamage(next)
			if g.Pending || g.Phase != playing {
				return
			}
			continue
		}
		if next.Kind == afterHPLossStep {
			g.Pending = false
			g.finishHPLoss(next.Target, next.Damage)
			continue
		}
		if next.Kind == "chain-damage" {
			if g.alive(next.Target) && g.Players[next.Target].Chained {
				g.Pending = false
				g.LastDamageCard = next.DamageCard
				g.LastSlashCard = nil
				g.dealDamage(next.Source, next.Target, next.Damage, next.Declared, true, true)
				if g.Pending {
					return
				}
			}
			continue
		}
		if next.Kind == "resume-begin-prepare" {
			g.Pending = false
			g.beginPreparation(next.Target)
			if g.Pending {
				return
			}
			continue
		}
		if next.Kind == "resume-prepare" {
			g.Pending = false
			g.preparePhase(next.Target)
			if g.Pending {
				return
			}
			continue
		}
		if next.Kind == "resume-judgment" || next.Kind == "resume-play" {
			if g.alive(next.Target) {
				g.Pending = false
				if next.Kind == "resume-judgment" {
					g.finishPreparation(next.Target)
				} else {
					g.enterPlayPhase(next.Target)
				}
				if g.Pending {
					return
				}
			}
			continue
		}
		if !g.alive(next.Target) || next.Kind == "area-pick" && len(g.areaPickActions(next.Source, next.Aim, next.Declared)) == 0 {
			continue
		}
		g.setPending(next)
		return
	}
	if !slices.ContainsFunc(g.PendingQueue, func(s pendingState) bool {
		return s.Kind == "grace" || s.Declared == "amazing_grace"
	}) {
		g.discardGracePool()
	}
	g.resetPending()
}

func (g *room) clearPending() {
	if g.JieGuhuo != nil && g.JieGuhuo.Original != nil && g.JieGuhuo.Original.Card != nil {
		g.discardPublic(*g.JieGuhuo.Original.Card)
	}
	g.JieGuhuo = nil
	if g.PendingCard != nil {
		g.putInDiscard(*g.PendingCard)
	}
	g.discardGracePool()
	if g.Prompt != nil && g.Prompt.PoolOwned {
		g.discardPublic(g.Prompt.Pool...)
	}
	for _, next := range g.PendingQueue {
		if next.Kind == "qianxun-jie-delayed" {
			g.discardPublic(next.PlayedCards...)
		}
		if next.Kind == finishTrickStep {
			g.discardTrickPayment(next)
		}
		if next.SkillPrompt != nil && next.SkillPrompt.PoolOwned {
			g.discardPublic(next.SkillPrompt.Pool...)
		}
	}
	g.PendingQueue = nil
	g.resetPending()
}

func (g *room) discardTrickPayment(step pendingState) {
	if step.HiddenCards {
		g.putInDiscard(step.PlayedCards...)
		return
	}
	g.discardPublic(step.PlayedCards...)
}

func (g *room) resetPending() {
	g.Pending = false
	g.PendingKind = ""
	g.Prompt = nil
	g.PromptChain = nil
	g.clearPindian()
	g.DeferredPlay, g.DeferredSlash = nil, nil
	g.PendingSource = 0
	g.PendingTarget = 0
	g.PendingAim = 0
	g.PendingDamage = 0
	g.PendingGuard = 0
	g.PendingPropagated = false
	g.PendingArmorTried = false
	g.PendingShifeiUsed = false
	g.PendingEquipmentPrompted = false
	g.PendingNature = ""
	g.PendingAreaSeed = 0
	g.PendingCard = nil
	g.PendingDeclared = ""
	g.PendingNullCount = 0
	g.PendingNullPasses = 0
	g.GroupNullPasses = 0
	g.PendingNullJudge = false
	g.PendingNullCaster, g.PendingNullPlayed = 0, nil
}

func (g *room) takeSlot(seat int, c card) bool {
	p := &g.Players[seat]
	for _, slot := range []**card{&p.Weapon, &p.Armor, &p.HorsePlus, &p.HorseMinus} {
		if *slot != nil && (*slot).ID == c.ID {
			*slot = nil
			g.equipmentLost(seat)
			if c.Kind == "silver_lion" && g.Phase == playing && g.alive(seat) {
				g.heal(seat, 1)
				g.record(p.battleLogName() + " 失去「白银狮子」，回复 1 点体力")
			}
			return true
		}
	}
	return false
}

func (g *room) equipmentLost(seat int) {
	g.jieYj1OnEquipLost(seat)
	if g.hasSkill(seat, "xiaoji") {
		g.announceSkill(seat, "xiaoji")
		g.record(g.battleLogName(seat) + " 发动「枭姬」，摸两张牌")
		g.draw(seat, 2)
	}
	g.xuanfeng(seat)
}

func (g *room) equipCard(seat int, c card) {
	p := &g.Players[seat]
	slot := p.slot(c.Kind)
	if slot == nil {
		g.putInDiscard(c)
		return
	}
	if *slot != nil {
		g.discardCards(seat, seat, **slot)
		g.equipmentLost(seat)
	}
	copy := c
	*slot = &copy
}

func (g *room) startNullify(source, aim int, kind string) bool {
	if g.jieHillOnTrickTarget(source, aim, kind) {
		return true
	}
	if isTrickKind(kind) && g.packNullifyBlocked(source) {
		return false
	}
	g.PendingNullCount = 0
	g.PendingNullPasses = 0
	g.PendingNullJudge = false
	g.PendingNullCaster, g.PendingNullPlayed = 0, nil
	first := aim
	if aim == source {
		first = g.nextSeat(aim)
	}
	target := g.nextNullifier(first, kind)
	if target < 0 {
		return false
	}
	g.setPending(pendingState{Kind: "nullify", Source: source, Target: target, Aim: aim, Declared: kind})
	return true
}

func (g *room) nextNullifier(seat int, kind string) int {
	passes := g.PendingNullPasses
	if isGroupTrick(kind) {
		passes |= g.GroupNullPasses
	}
	for range g.seatCount() {
		if passes&(1<<seat) == 0 && g.canNullify(seat) {
			return seat
		}
		seat = g.nextSeat(seat)
	}
	return -1
}

func (g *room) continueNullify(seat int) {
	if g.PendingNullCaster > 0 && g.hasSkill(g.PendingNullCaster-1, "kanpo_jie") {
		g.announceSkill(g.PendingNullCaster-1, "kanpo_jie")
		g.resolveNullify()
		return
	}
	g.PendingNullPasses |= 1 << seat
	if target := g.nextNullifier(g.nextSeat(seat), g.PendingDeclared); target >= 0 {
		g.PendingTarget = target
		return
	}
	g.resolveNullify()
}

func (g *room) canNullify(seat int) bool {
	p := &g.Players[seat]
	if p.Dead || p.Role == "" || p.YijueTurn == g.TurnNumber+1 {
		return false
	}
	if g.hasSkill(seat, "taoluan") && p.Counters["taoluan-failed"] != g.TurnNumber+1 &&
		p.Counters["taoluan:nullification"] == 0 && len(p.Hand)+len(p.equipment()) > 0 && !g.isDyingWindow() {
		return true
	}
	for _, c := range p.Hand {
		if c.Kind == "nullification" {
			return true
		}
		if g.hasSkill(seat, "jiaozhao") && p.JiaozhaoKind == "nullification" && p.JiaozhaoCard == c.ID {
			return true
		}
		if g.hasSkill(seat, "kanpo") && g.isBlack(seat, c) {
			return true
		}
	}
	// 解围：装备区的牌也能当无懈可击使用。
	equipment := p.equipment()
	return g.hasSkill(seat, "jiewei") && len(equipment) > 0 ||
		g.hasSkill(seat, "kanpo_jie") && slices.ContainsFunc(equipment, func(c card) bool { return g.isBlack(seat, c) })
}

func (g *room) startTrick(source, target int, kind string, continued ...bool) {
	if g.zhichiBlocks(source, target, kind) {
		return
	}
	if g.alive(source) && g.Turn == source && source != target {
		g.Players[source].mark("used-on-other", 1)
	}
	if isDamageCard(kind) && !isSlashKind(kind) && len(continued) == 0 {
		g.markDamageTrick(kind, []int{target})
		if offers := g.jieDamageTargetOffers(source, target, g.LastDamageCard); len(offers) > 0 {
			g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target,
				Declared: kind, DamageCard: g.LastDamageCard}}, g.PendingQueue...)
			g.startPromptChain(offers)
			return
		}
	}
	if len(continued) == 0 && isTrickKind(kind) && g.offerZhenlie(pendingState{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind, DamageCard: g.LastDamageCard}) {
		return
	}
	if len(continued) == 0 && isTrickKind(kind) && g.packTrickDivert(source, target, kind) {
		return
	}
	if (g.LastDamageCard == nil || g.LastDamageCard.UseFlags&benxiCannotCancel == 0) && g.startNullify(source, target, kind) {
		return
	}
	g.applyTrickEffect(source, target, kind)
}

func (g *room) startAreaTrick(source int, kind string, victims []int) {
	if isDamageCard(kind) {
		g.markDamageTrick(kind, victims)
	}
	if g.LastDamageCard != nil && len(victims) > 1 {
		c := *g.LastDamageCard
		c.UseFlags |= trickMultipleTargets
		g.LastDamageCard = &c
	}
	if isGroupTrick(kind) {
		g.GroupNullPasses = 0
	}
	var specs []pendingState
	if len(victims) > 1 {
		for target := range g.seatCount() {
			p := &g.Players[target]
			if g.alive(target) && g.hasSkill(target, "fenwei") && !slices.Contains(p.LimitedSkills, "fenwei") {
				specs = append(specs, pendingState{Kind: "fenwei", Source: source, Target: target, Declared: kind})
			}
		}
	}
	damageSource := source
	if kind == "savage_assault" {
		for seat := range g.seatCount() {
			if seat != source && g.alive(seat) && g.hasSkill(seat, "huoshou") {
				damageSource = seat
				g.announceSkill(seat, "huoshou")
				g.record(g.battleLogName(seat) + " 发动「祸首」，成为南蛮入侵的伤害来源")
				break
			}
		}
	}
	for _, t := range victims {
		if !g.alive(t) || t == source && g.Players[source].Counters["caishi-self"] == g.TurnNumber+1 ||
			t != source && g.LastDamageCard != nil && g.isClub(source, *g.LastDamageCard) && g.Players[t].Counters["juexiang-shield"] > 0 {
			continue
		}
		specs = append(specs, pendingState{Kind: "trick-check", Source: source, Target: t, Aim: t, Declared: kind, DamageCard: g.LastDamageCard})
		if armor := g.Players[t].Armor; armor != nil && armor.Kind == "vine" && !g.xianzhenAgainst(source, t) &&
			(g.LastDamageCard == nil || g.LastDamageCard.UseFlags&benxiArmor == 0) &&
			(kind == "savage_assault" || kind == "archery_attack") {
			g.record(g.battleLogName(t) + " 的「藤甲」使" + cardByID(kind).Name + "无效")
			continue
		}
		switch kind {
		case "savage_assault":
			specs = append(specs, pendingState{Kind: "savage", Source: damageSource, Target: t, Aim: t, Damage: 1, Guard: 1, DamageCard: g.LastDamageCard, Followup: true})
		case "archery_attack":
			specs = append(specs, pendingState{Kind: "archery", Source: source, Target: t, Aim: t, Damage: 1, Guard: 1, DamageCard: g.LastDamageCard, Followup: true})
		default:
			specs = append(specs, pendingState{Kind: "effect", Source: source, Target: t, Aim: t, Declared: kind, DamageCard: g.LastDamageCard, Followup: true})
		}
	}
	if kind == "savage_assault" && g.LastDamageCard != nil && g.LastDamageCard.Kind == kind {
		for seat := range g.seatCount() {
			if seat != source && g.alive(seat) && g.hasSkill(seat, "juxiang") {
				specs = append(specs, pendingState{Kind: "juxiang", Source: source, Target: seat, Card: g.LastDamageCard})
				break
			}
		}
	}
	g.PendingQueue = append(specs, g.PendingQueue...)
	g.Pending = false
	g.advancePending()
}

// resolveNullify 在当前无懈响应结束时结算：奇数张无懈把锦囊抵消，偶数张正常生效。
func (g *room) resolveNullify() {
	count := g.PendingNullCount
	kind := g.PendingDeclared
	aim := g.PendingAim
	src := g.PendingSource
	delayedCard := g.PendingCard
	judging := g.PendingNullJudge
	g.PendingCard = nil
	canceled := count%2 == 1
	hasFollowup := len(g.PendingQueue) > 0 && g.PendingQueue[0].Followup && g.PendingQueue[0].Target == aim
	g.PendingNullCount = 0
	g.PendingNullPasses = 0
	g.PendingNullJudge = false
	g.PendingNullCaster, g.PendingNullPlayed = 0, nil
	if canceled {
		g.record("「" + cardByID(kind).Name + "」被无懈可击抵消")
		g.recordCombat(combatEvent{Type: "blocked", Source: src, Target: aim, Card: kind, Detail: "被无懈可击抵消"})
	}
	if judging && delayedCard != nil {
		g.Pending = false
		if !canceled {
			g.resolveDelayed(aim, *delayedCard, kind)
		} else if kind == "lightning" {
			g.passLightning(aim, *delayedCard)
		} else {
			g.discardPublic(*delayedCard)
		}
		if !g.Pending {
			g.advancePending()
		}
		return
	}
	// 兼容已经进入旧版放置无懈窗口的延时锦囊。
	if !canceled && isDelayedKind(kind) && delayedCard != nil {
		g.placeDelayed(aim, *delayedCard, kind)
	}
	if canceled {
		if delayedCard != nil {
			g.putInDiscard(*delayedCard)
		}
		if hasFollowup {
			g.PendingQueue = g.PendingQueue[1:]
		}
		if len(g.PendingQueue) > 0 {
			g.advancePending()
		} else {
			g.discardGracePool()
			g.resetPending()
		}
		return
	}
	if hasFollowup {
		g.advancePending()
		return
	}
	g.Pending = false
	g.applyTrickEffect(src, aim, kind)
	if !g.Pending {
		g.advancePending()
	}
}

// startAmazingGrace 按从出牌者起的席号顺序安排目标的无懈与选牌。
func (g *room) startAmazingGrace(source int, victims []int) {
	g.GroupNullPasses = 0
	g.GracePool = nil
	// 亮牌前合洗剩余牌和弃牌，剩在旧牌堆里的牌也会参与随机排序。
	if len(g.Deck) < len(victims) {
		g.reshuffleDeck()
	}
	for range len(victims) {
		c, ok := g.takeTop()
		if !ok {
			break
		}
		g.GracePool = append(g.GracePool, c)
	}
	if len(g.GracePool) > 0 {
		g.recordCombat(combatEvent{Type: "pool", Source: source, Target: source, Card: "amazing_grace"}, g.GracePool...)
	}
	specs := make([]pendingState, 0, len(victims)*2)
	if len(victims) > 1 && len(g.GracePool) > 0 {
		for seat := range g.seatCount() {
			if g.alive(seat) && g.hasSkill(seat, "fenwei") && !slices.Contains(g.Players[seat].LimitedSkills, "fenwei") {
				specs = append(specs, pendingState{Kind: "fenwei", Source: source, Target: seat, Declared: "amazing_grace"})
			}
		}
	}
	for _, target := range victims {
		if !g.alive(target) {
			continue
		}
		if len(g.GracePool) > 0 {
			specs = append(specs, pendingState{Kind: "trick-check", Source: source, Target: target, Aim: target, Declared: "amazing_grace"})
			specs = append(specs, pendingState{Kind: "grace", Source: source, Target: target, Aim: target, Declared: "amazing_grace", DamageCard: g.LastDamageCard, Followup: true})
		}
	}
	g.PendingQueue = append(specs, g.PendingQueue...)
	g.Pending = false
	g.advancePending()
}

func (g *room) takeGraceCard(seat, index int) {
	c := g.GracePool[index]
	g.GracePool = slices.Delete(g.GracePool, index, index+1)
	g.receiveCards(seat, c)
	g.recordCombat(combatEvent{Type: "take", Source: -1, Target: seat, Card: c.Kind, CardID: c.ID, Suit: c.suit(), Rank: c.rank(), Against: "amazing_grace"})
}

// aiGracePick 电脑自动选择价值最高的一张。
func (g *room) aiGracePick() (card, bool) {
	if len(g.GracePool) == 0 {
		return card{}, false
	}
	best := 0
	for i, c := range g.GracePool {
		if aiCardValue(c) > aiCardValue(g.GracePool[best]) {
			best = i
		}
	}
	return g.GracePool[best], true
}

func (g *room) pickGrace(seat, cardID int) error {
	if g.PendingKind != "grace" || seat != g.PendingTarget {
		return requestError{http.StatusConflict, "请等待其他角色选择"}
	}
	index := slices.IndexFunc(g.GracePool, func(c card) bool { return c.ID == cardID })
	if index < 0 {
		return requestError{http.StatusBadRequest, "请选择亮出的牌"}
	}
	g.takeGraceCard(seat, index)
	g.advancePending()
	return nil
}

func (g *room) discardGracePool() {
	count := len(g.GracePool)
	if count == 0 {
		return
	}
	g.discardPublic(g.GracePool...)
	g.GracePool = nil
	g.recordCombat(combatEvent{Type: "grace-clear", Source: -1, Target: -1, Against: "amazing_grace", Count: count})
}

const (
	fireAttackShow    = "fire-attack-show"
	fireAttackDiscard = "fire-attack-discard"
)

func init() {
	registerPrompt(fireAttackShow, promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Source) {
			g.LastDamageCard = nil
			return
		}
		g.finishFireAttackReveal(a.Source, a.Seat, a.Cards[0])
	}})
	registerPrompt(fireAttackDiscard, promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			g.LastDamageCard = nil
			g.record(g.battleLogName(a.Seat) + " 放弃弃置手牌，火攻未造成伤害")
			return
		}
		g.takeSkillCards(a.Seat, a.Cards)
		g.record(fmt.Sprintf("%s 为「火攻」弃置「%s」", g.battleLogName(a.Seat), cardByID(a.Cards[0].Kind).Name))
		g.damage(a.Seat, a.Aim, 1, "fire")
	}})
}

func (g *room) finishFireAttackReveal(source, target int, shown card) {
	g.recordCombat(combatEvent{Type: "reveal", Source: target, Target: source, Card: shown.Kind, Detail: "为「火攻」展示手牌", Against: "fire_attack"}, shown)
	suit := g.effectiveSuit(target, shown)
	byColor := g.hasSkill(source, "huoji_jie")
	match := suitName(suit)
	if byColor {
		match = "同色"
	}
	allowed := skillCardIDs(g.Players[source].Hand, func(c card) bool {
		if byColor {
			return g.colorOf(source, c) == g.colorOf(target, shown)
		}
		return g.effectiveSuit(source, c) == suit
	})
	if len(allowed) == 0 {
		g.LastDamageCard = nil
		g.record(g.battleLogName(source) + " 没有符合条件的手牌可弃置，火攻未造成伤害")
		return
	}
	g.askPrompt(promptSpec{Key: fireAttackDiscard, Name: "火攻", Text: "可弃置一张" + match + "手牌，对目标造成 1 点火焰伤害",
		Seat: source, Source: source, Aim: target, MinCards: 1, MaxCards: 1, AllowedCards: allowed, Skip: true})
}

func (g *room) applyTrickEffect(source, target int, kind string, resumed ...bool) {
	if g.Phase != playing || g.zhichiBlocks(source, target, kind) {
		return
	}
	if len(resumed) == 0 && g.offerJieQianxun(source, target, kind, nil) {
		return
	}
	if g.applyKingdomWarTrickEffect(source, target, kind) {
		return
	}
	switch kind {
	case "ex_nihilo":
		g.draw(target, 2)
	case "duel":
		if !g.alive(source) || !g.alive(target) {
			return
		}
		g.record(fmt.Sprintf("%s 与 %s 决斗", g.battleLogName(source), g.battleLogName(target)))
		guard := 1
		if g.hasSkill(source, "wushuang") {
			guard = 2
			g.record("「无双」：决斗中每次须打出两张杀")
		}
		g.setPending(pendingState{Kind: "duel", Source: source, Target: target, Aim: target, Declared: "duel", Guard: guard, Damage: 1})
		g.onDuel(source)
		g.onDuel(target)
	case "snatch", "dismantlement":
		if !g.alive(source) || !g.alive(target) || g.areaCardCount(target) == 0 {
			return
		}
		if kind == "dismantlement" && !g.canDismantle(source, target) {
			return
		}
		if g.isComputer(source) {
			victim := &g.Players[target]
			public := append(victim.equipment(), victim.Delayed...)
			if kind == "dismantlement" {
				public = slices.DeleteFunc(public, func(c card) bool { return g.discardProtected(source, target, c) })
			}
			if len(public) == 0 {
				g.resolveAreaPick(source, target, kind, victim.Hand[rand.IntN(len(victim.Hand))], true)
				return
			}
			if len(public) == 1 && len(victim.Hand) == 0 {
				g.resolveAreaPick(source, target, kind, public[0], false)
				return
			}
		}
		g.setPending(pendingState{Kind: "area-pick", Source: source, Target: source, Aim: target, Declared: kind})
		g.PendingAreaSeed = rand.Uint64()
	case "iron_chain":
		p := &g.Players[target]
		g.setChained(target, !p.Chained)
		if p.Chained {
			g.record(p.battleLogName() + " 进入连环状态")
		} else {
			g.record(p.battleLogName() + " 解除了连环状态")
		}
	case "collateral":
		if !g.alive(target) || g.Players[target].Weapon == nil {
			return
		}
		victim := g.CollateralVictim
		if g.LastDamageCard != nil && g.LastDamageCard.Kind == kind && g.LastDamageCard.CollateralTo != nil {
			victim = g.LastDamageCard.CollateralTo[target] - 1
		}
		if victim < 0 || !g.alive(victim) {
			return
		}
		g.record(fmt.Sprintf("%s 令 %s 对 %s 借刀杀人", g.battleLogName(source), g.battleLogName(target), g.battleLogName(victim)))
		g.setPending(pendingState{Kind: "collateral", Source: source, Target: target, Aim: victim, Declared: "collateral", Guard: 1})
	case "fire_attack":
		if !g.alive(source) || !g.alive(target) || len(g.Players[target].Hand) == 0 {
			return
		}
		if g.hasSkill(source, "huoji_jie") {
			hand := g.Players[target].Hand
			g.finishFireAttackReveal(source, target, hand[rand.IntN(len(hand))])
			return
		}
		g.askPrompt(promptSpec{Key: fireAttackShow, Name: "火攻", Text: "选择并展示你的一张手牌",
			Seat: target, Source: source, Aim: target, MinCards: 1, MaxCards: 1})
	case "god_salvation":
		if p := &g.Players[target]; p.HP < p.MaxHP && !p.Dead {
			g.heal(target, 1)
			g.record(fmt.Sprintf("%s 因桃园结义回复 1 点体力", p.battleLogName()))
		}
	}
}

func (g *room) placeDelayed(seat int, c card, kind string) {
	if c.Kind != kind {
		c.DelayedAs = kind
	}
	g.Players[seat].Delayed = append(g.Players[seat].Delayed, c)
	g.record(fmt.Sprintf("%s 的判定区置入了「%s」", g.battleLogName(seat), cardByID(kind).Name))
}

func (g *room) startAttack(source, target int, used *card, extra ...int) {
	g.noteRoundCardUse(source, "slash")
	attacker := &g.Players[source]
	if g.Turn == source {
		attacker.mark("used-on-other", 1)
	}
	if used != nil {
		g.AttackSequence++
		c := *used
		c.UseID = g.AttackSequence
		c.AffectedSeats = 1 << target
		for _, other := range extra {
			c.AffectedSeats |= 1 << other
		}
		used = &c
	}
	damage := 1
	g.LastSlashDrunk = attacker.Drunk
	if attacker.Drunk {
		damage++
		attacker.Drunk = false
		g.record(attacker.battleLogName() + " 的酒使此杀伤害 +1")
	}
	if attacker.Luoyi {
		damage++
	}
	if attacker.PaoxiaoBonus {
		damage++
		attacker.PaoxiaoBonus = false
		g.record(attacker.battleLogName() + " 的「咆哮」使此杀伤害 +1")
	}
	var steps []pendingState
	for _, other := range extra {
		steps = append(steps, pendingState{Kind: "slash-target", Source: source, Target: other, Card: used, Damage: damage, SlashDrunk: g.LastSlashDrunk})
	}
	if g.hasSkill(source, "zhongyong") || used != nil &&
		(used.ConvertedBy == "lihuo" || used.ConvertedBy == "yonglve" || used.ConvertedBy == "qinling_jie") {
		steps = append(steps, pendingState{Kind: "slash-finish", Source: source, Target: source, Card: used})
	}
	var offers []promptSpec
	if used != nil {
		targets := append([]int{target}, extra...)
		for _, owner := range g.livingTargets(func(i int) bool {
			return i != source && !slices.Contains(targets, i) && g.hasSkill(i, "jianzheng") &&
				g.distance(source, i) <= g.attackRange(source) && len(g.Players[i].Hand) > 0
		}) {
			offers = append(offers, promptSpec{Key: "jianzheng", Name: "谏征", Tag: g.colorOf(source, *used),
				Text: "可将一张手牌置顶，取消此杀的原目标", Seat: owner, Source: source, Aim: target,
				CardID: used.UseID, MinCards: 1, MaxCards: 1, Skip: true})
		}
	}
	if g.Turn == source && used != nil && isSlashKind(used.Kind) && !g.AwaitingDraw {
		tag := "black"
		if g.isRed(source, *used) {
			tag = "red"
		}
		g.LongyinUsed = false
		for seat := range g.seatCount() {
			if g.alive(seat) && g.hasSkill(seat, "longyin") && len(g.Players[seat].Hand)+len(g.Players[seat].equipment()) > 0 {
				offers = append(offers, promptSpec{Key: "longyin", Tag: tag, Name: "龙吟", Seat: seat, Source: source,
					Aim: source, Text: "可弃一张牌令此杀不计次数。若为红色，再摸一张牌",
					MinCards: 1, MaxCards: 1, Equipment: true, Skip: true})
			}
		}
	}
	if len(offers) > 0 {
		first := pendingState{Kind: "slash-target", Source: source, Target: target, Card: used, Damage: damage, SlashDrunk: g.LastSlashDrunk}
		g.PendingQueue = append(append([]pendingState{first}, steps...), g.PendingQueue...)
		g.startPromptChain(offers)
		return
	}
	g.PendingQueue = append(steps, g.PendingQueue...)
	g.startSlash(source, target, used, damage)
	if !g.Pending && len(g.PendingQueue) > 0 {
		g.advancePending()
	}
}

func (g *room) startSlash(source, target int, used *card, damage int, asked ...bool) {
	attacker, defender := &g.Players[source], &g.Players[target]
	if !g.alive(source) || !g.alive(target) {
		return
	}
	if used != nil && source != target && g.isClub(source, *used) && defender.Counters["juexiang-shield"] > 0 {
		return
	}
	if (len(asked) == 0 || !asked[0]) && g.offerSlashJudgment(pendingState{Kind: "slash-target", Source: source, Target: target,
		Aim: target, Card: used, Damage: damage, SlashDrunk: g.LastSlashDrunk}) {
		return
	}
	if (len(asked) == 0 || !asked[0]) && g.offerQiuyuan(source, target, used, damage) {
		return
	}
	if (len(asked) == 0 || !asked[0]) && g.offerZhenlie(pendingState{Kind: "slash-target", Source: source, Target: target, Aim: target,
		Card: used, Declared: "slash", Damage: damage, SlashDrunk: g.LastSlashDrunk}) {
		return
	}
	if (len(asked) == 0 || !asked[0]) && g.packSlashOffers(source, target, used, damage) {
		return
	}
	if g.pojunOffer(source, target, used) {
		g.PendingQueue = append([]pendingState{{Kind: "slash-target", Source: source, Target: target, Card: used, Damage: damage, SlashDrunk: g.LastSlashDrunk}}, g.PendingQueue...)
		return
	}
	if g.zhichiBlocks(source, target, "slash") {
		return
	}
	g.LastSlashCard = used
	g.LastDamageCard = used
	if used != nil && g.isRed(source, *used) {
		g.onDuel(source)
	}
	// 空城：无手牌不能成为杀的目标
	if g.hasSkill(target, "kongcheng") && len(defender.Hand) == 0 {
		g.announceSkill(target, "kongcheng")
		g.record(defender.battleLogName() + " 发动「空城」，杀对其无效")
		g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Card: "slash", Detail: "被空城化解"})
		return
	}
	if used != nil && g.isRed(source, *used) {
		g.onDuel(target)
	}
	// 流离：大乔可将杀转移给攻击范围内的另一名敌方角色
	if g.hasSkill(target, "liuli") {
		redirect := -1
		for i := range g.seatCount() {
			if i == target || i == source || !g.alive(i) {
				continue
			}
			if g.sameTeam(i, target) {
				continue
			}
			if g.distance(target, i) <= g.attackRange(target) {
				redirect = i
				break
			}
		}
		if redirect >= 0 && len(defender.Hand)+len(defender.equipment()) > 0 {
			var cost card
			if len(defender.Hand) > 0 {
				cost = defender.Hand[len(defender.Hand)-1]
				defender.Hand = defender.Hand[:len(defender.Hand)-1]
			} else {
				gear := defender.equipment()
				cost = gear[len(gear)-1]
				g.takeSlot(target, cost)
			}
			g.discardCards(target, target, cost)
			g.afterHandLost(target)
			g.announceSkill(target, "liuli")
			g.record(fmt.Sprintf("%s 发动「流离」，将杀转移给 %s", defender.battleLogName(), g.battleLogName(redirect)))
			event := combatEvent{Source: target, Target: redirect, Card: usedKind(used), Suit: "none", Skill: "liuli", Detail: "转移杀"}
			if used != nil {
				event.Suit, event.Rank = g.effectiveSuit(source, *used), used.rank()
			}
			g.recordCombat(event)
			g.onCardLost(target, cost)
			g.startSlash(source, redirect, used, damage)
			return
		}
	}
	if g.hasSkill(target, "xiangle") {
		index := slices.IndexFunc(attacker.Hand, func(c card) bool { return isBasic(c.Kind) })
		if index < 0 {
			g.announceSkill(target, "xiangle")
			g.record(defender.battleLogName() + " 发动「享乐」，杀因未额外弃置基本牌而无效")
			g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Card: "slash", Detail: "因享乐而无效"})
			return
		}
		extra := attacker.Hand[index]
		attacker.Hand = slices.Delete(attacker.Hand, index, index+1)
		g.discardCards(source, source, extra)
		g.afterHandLost(source)
		g.record(attacker.battleLogName() + " 为「享乐」额外弃置一张基本牌")
	}
	if used != nil && defender.YijueTurn == g.TurnNumber+1 && g.hasSkill(source, "yijue") && g.effectiveSuit(source, *used) == heart {
		damage++
	}
	// 出杀者确认发动后，才由目标选择弃牌或让其摸牌。
	if attacker.Weapon != nil && attacker.Weapon.Kind == "double_sword" {
		srcRole, dstRole := g.effectiveRole(source), g.effectiveRole(target)
		if srcRole != nil && dstRole != nil && srcRole.Gender != dstRole.Gender {
			g.setPending(pendingState{Kind: "double-sword-invoke", Source: source, Target: source, Aim: target, Damage: damage})
			return
		}
	}
	g.resolveAttack(source, target, damage)
}

// resolveAttack 在雌雄双股剑等指定目标时的效果结算完毕后，继续结算这张杀。
func (g *room) resolveAttack(source, target, damage int) {
	attacker, defender := &g.Players[source], &g.Players[target]
	used := g.LastSlashCard
	if used != nil && g.hasSkill(target, "yizhong_jie") && g.Players[source].HP >= defender.HP && g.isBlack(source, *used) {
		g.announceSkill(target, "yizhong_jie")
		g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Card: used.Kind, Detail: "毅重使黑色杀无效"})
		return
	}
	ignoreArmor := g.xianzhenAgainst(source, target) || attacker.Weapon != nil && attacker.Weapon.Kind == "qinggang_sword" ||
		used != nil && used.UseFlags&benxiArmor != 0 || g.packIgnoreArmor(source, target)
	// 藤甲：普通杀无效
	if !ignoreArmor && defender.Armor != nil && defender.Armor.Kind == "vine" && used != nil && used.Kind == "slash" {
		g.record(defender.battleLogName() + " 的「藤甲」使普通杀无效")
		g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Card: "slash", Detail: "被藤甲挡下"})
		if g.hasSkill(source, "paoxiao_jie") {
			attacker.PaoxiaoBonus = true
			g.record(attacker.battleLogName() + " 的「咆哮」：本回合下一次【杀】伤害 +1")
		}
		return
	}
	// 仁王盾
	if !ignoreArmor && defender.Armor != nil && defender.Armor.Kind == "renwang_shield" && used != nil && g.isBlack(source, *used) {
		g.record(defender.battleLogName() + " 的「仁王盾」使黑色杀无效")
		g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Card: "slash", Detail: "被仁王盾挡下"})
		if g.hasSkill(source, "paoxiao_jie") {
			attacker.PaoxiaoBonus = true
			g.record(attacker.battleLogName() + " 的「咆哮」：本回合下一次【杀】伤害 +1")
		}
		return
	}
	noJink := used != nil && used.UseFlags&jianchuNoDodge != 0
	// 鞬出：弃置目标一张牌，装备牌令其不能抵消此杀，非装备牌令其获得此杀。
	if used != nil && g.hasSkill(source, "jianchu") {
		if c, ok := g.randomCard(target); ok {
			g.announceSkill(source, "jianchu")
			g.removeCard(target, c)
			g.discardCards(source, target, c)
			g.onCardLost(target, c)
			if isEquipKind(c.Kind) {
				g.record(fmt.Sprintf("%s 发动「鞬出」，弃置 %s 的「%s」，其不能抵消此杀",
					attacker.battleLogName(), defender.battleLogName(), cardByID(c.Kind).Name))
				noJink = true
			} else if g.removeDiscard(*used) {
				g.receiveCards(target, *used)
				g.record(fmt.Sprintf("%s 发动「鞬出」，弃置 %s 的「%s」，%s 获得此杀",
					attacker.battleLogName(), defender.battleLogName(), cardByID(c.Kind).Name, defender.battleLogName()))
			}
		}
	}
	// 铁骑
	if g.hasSkill(source, "tieji") {
		defender.TiejiTurn = g.TurnNumber + 1
		g.record(defender.battleLogName() + " 因「铁骑」本回合非锁定技失效")
		if judged, ok := g.judge(source, "none"); ok {
			g.record("「铁骑」判定为" + suitName(g.effectiveSuit(source, judged)) + rankName(cardRank(judged)))
			suit := g.effectiveSuit(source, judged)
			discarded := false
			index := slices.IndexFunc(defender.Hand, func(c card) bool { return g.effectiveSuit(target, c) == suit })
			if index >= 0 {
				extra := defender.Hand[index]
				defender.Hand = slices.Delete(defender.Hand, index, index+1)
				g.discardCards(target, target, extra)
				g.afterHandLost(target)
				discarded = true
				g.record(fmt.Sprintf("%s 弃置一张牌响应「铁骑」", defender.battleLogName()))
			} else {
				for _, c := range defender.equipment() {
					if g.effectiveSuit(target, c) == suit {
						g.takeSlot(target, c)
						g.discardCards(target, target, c)
						discarded = true
						g.record(fmt.Sprintf("%s 弃置装备响应「铁骑」", defender.battleLogName()))
						break
					}
				}
			}
			if !discarded {
				noJink = true
				g.record(defender.battleLogName() + " 不能使用闪响应「铁骑」")
			}
			g.finishJudge(source, judged)
		}
	}
	// 烈弓
	if g.Turn == source && g.hasSkill(source, "liegong") &&
		(len(defender.Hand) >= attacker.HP || len(defender.Hand) <= g.attackRange(source)) {
		g.announceSkill(source, "liegong")
		g.record(attacker.battleLogName() + " 发动「烈弓」，此杀不可闪避")
		noJink = true
	}
	// 诈降：红色杀不可闪
	if used != nil && attacker.Zhaxiang && g.hasSkill(source, "zhaxiang") && g.isRed(source, *used) {
		g.record("「诈降」：红色杀不可被闪响应")
		noJink = true
	}
	damage += g.packSlashDamage(source, target, used)
	noJink = noJink || g.packSlashNoCancel(source, target, used)
	if noJink {
		g.damage(source, target, damage, slashNature(usedKind(used)))
		return
	}
	if used != nil && used.UseFlags&benxiCannotCancel != 0 {
		g.damage(source, target, damage, slashNature(usedKind(used)))
		return
	}
	guard := 1
	if g.hasSkill(source, "wushuang") {
		guard = 2
		g.record("「无双」：此杀需两张闪抵消")
	}
	attackerRole, defenderRole := g.effectiveRole(source), g.effectiveRole(target)
	if attackerRole != nil && defenderRole != nil &&
		((g.hasSkill(source, "roulin") && defenderRole.Gender == "female") || (g.hasSkill(target, "roulin") && attackerRole.Gender == "female")) {
		guard = 2
		g.record("「肉林」要求连续使用两张闪")
	}
	g.setPending(pendingState{Kind: "strike", Source: source, Target: target, Aim: target, Declared: "slash",
		Damage: damage, Guard: guard, Nature: slashNature(usedKind(used))})
}

func (g *room) finishDodge(seat int) {
	g.noteRoundCardUse(seat, "jink")
	invokeLeiji := g.hasSkill(seat, "leiji_jie")
	if g.PendingGuard > 1 {
		g.PendingGuard--
		g.PendingArmorTried = false
		g.PendingShifeiUsed = false
		if invokeLeiji {
			resume := g.currentSpec()
			g.PendingQueue = append([]pendingState{resume}, g.PendingQueue...)
			g.askPrompt(promptSpec{Key: "leiji_jie", Name: "雷击", Seat: seat, Source: seat, Skip: true, Text: "可以进行一次判定"})
		}
		return
	}
	g.Pending = false
	if invokeLeiji {
		g.queuePrompt(promptSpec{Key: "leiji_jie", Name: "雷击", Seat: seat, Source: seat, Skip: true, Text: "可以进行一次判定"})
	}
	if g.PendingKind == "strike" {
		g.afterGuard(g.PendingSource, seat, g.PendingDamage, true)
	} else {
		g.LastDamageCard = nil
	}
	if !g.Pending {
		g.advancePending()
	}
}

func (g *room) afterGuard(source, target, damage int, offerWeapon bool) {
	attacker := &g.Players[source]
	if offerWeapon {
		if g.hasSkill(source, "paoxiao_jie") {
			attacker.PaoxiaoBonus = true
			g.record(attacker.battleLogName() + " 的「咆哮」：本回合下一次【杀】伤害 +1")
		}
		if w := attacker.Weapon; w != nil && g.alive(source) && g.alive(target) {
			switch w.Kind {
			case "blade":
				if !g.slashProhibited(source, target) && !(g.hasSkill(target, "kongcheng") && len(g.Players[target].Hand) == 0) {
					g.setPending(pendingState{Kind: "blade", Source: source, Target: source, Aim: target})
					if slices.ContainsFunc(attacker.Hand, func(c card) bool { return g.playableAs(source, c) == "slash" }) ||
						slices.ContainsFunc(attacker.equipment(), func(c card) bool { return g.canRespondWithEquipment(source, c) }) {
						return
					}
					g.Pending = false
				}
			case "axe":
				if len(attacker.Hand)+len(attacker.equipment()) >= 3 {
					g.setPending(pendingState{Kind: "axe", Source: source, Target: source, Aim: target, Damage: damage})
					return
				}
			}
		}
	}
	g.LastDamageCard, g.LastSlashCard = nil, nil
	if g.Phase == playing && g.alive(target) && g.alive(source) {
		g.packDodge(source, target)
	}
	if g.hasSkill(target, "leiji") && g.Phase == playing && g.alive(source) {
		if judged, ok := g.judge(target, "spade"); ok {
			hit := g.effectiveSuit(target, judged) == spade
			g.finishJudge(target, judged)
			if hit {
				g.announceSkill(target, "leiji")
				g.record(g.battleLogName(target) + " 发动「雷击」")
				g.damage(target, source, 2, "thunder")
			}
		}
	}
}

func (g *room) onDuel(seat int) {
	skill := "jiang"
	if g.hasSkill(seat, "jiang_jie") {
		skill = "jiang_jie"
	}
	if g.hasSkill(seat, skill) {
		g.announceSkill(seat, skill)
		g.record(g.battleLogName(seat) + " 发动「激昂」，摸一张牌")
		g.draw(seat, 1)
	}
}

func (g *room) chaosTargets(seat int) []int {
	closest := g.attackRange(seat) + 1
	for other := range g.seatCount() {
		if other != seat && g.alive(other) {
			closest = min(closest, g.distance(seat, other))
		}
	}
	if closest > g.attackRange(seat) {
		return nil
	}
	var targets []int
	for other := range g.seatCount() {
		if other != seat && g.alive(other) && g.distance(seat, other) == closest && !g.slashProhibited(seat, other) &&
			!(g.hasSkill(other, "kongcheng") && len(g.Players[other].Hand) == 0) {
			targets = append(targets, other)
		}
	}
	return targets
}

func (g *room) damage(source, target, amount int, kind string) {
	if g.zishouPrevents(source, target) && amount > 0 {
		g.announceSkill(source, "zishou")
		g.record(fmt.Sprintf("%s 的「自守」防止了本次伤害", g.battleLogName(source)))
		g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Detail: "自守防止伤害"})
		if !g.Pending && len(g.PendingQueue) > 0 {
			g.advancePending()
		}
		return
	}
	if g.jueqingApplies(source) && g.Phase == playing && amount > 0 && g.alive(target) {
		g.announceSkill(source, "jueqing")
		g.loseHP(target, amount)
		if !g.Pending && len(g.PendingQueue) > 0 {
			g.advancePending()
		}
		return
	}
	if kind == "strike" && amount > 0 && g.Phase == playing && g.alive(source) && g.alive(target) {
		p := &g.Players[target]
		if w := g.Players[source].Weapon; w != nil &&
			(w.Kind == "ice_sword" && p.HP > 1 && len(p.Hand)+len(p.equipment()) >= 2 ||
				w.Kind == "kylin_bow" && (p.HorsePlus != nil || p.HorseMinus != nil)) {
			g.setPending(pendingState{Kind: w.Kind, Source: source, Target: source, Aim: target, Damage: amount, Declared: kind})
			return
		}
	}
	g.dealDamage(source, target, amount, kind, true)
	if !g.Pending && len(g.PendingQueue) > 0 {
		g.advancePending()
	}
}

func (g *room) dealDamage(source, target, amount int, kind string, allowTransfer bool, chained ...bool) {
	if g.Phase != playing || amount <= 0 {
		return
	}
	if g.jueqingApplies(source) && !g.Players[target].Dead {
		g.announceSkill(source, "jueqing")
		g.loseHP(target, amount)
		return
	}
	damageCard := g.LastDamageCard
	g.LastDamageCard = nil
	slashCard := g.LastSlashCard
	g.LastSlashCard = nil
	slashDrunk := g.LastSlashDrunk
	g.LastSlashDrunk = false
	p := &g.Players[target]
	if p.Dead {
		return
	}
	if damageCard != nil && (isTrickKind(damageCard.Kind) || isDelayedKind(damageCard.Kind)) {
		guardian := -1
		if source >= 0 && g.hasSkill(source, "wuyan") {
			guardian = source
		} else if g.hasSkill(target, "wuyan") {
			guardian = target
		}
		if guardian >= 0 {
			g.announceSkill(guardian, "wuyan")
			g.record(g.battleLogName(guardian) + " 的「无言」防止了锦囊牌造成的伤害")
			return
		}
	}
	step := pendingState{Kind: "damage-apply", Source: source, Target: target, Damage: amount, Declared: kind,
		DamageCard: damageCard, Card: slashCard, SlashDrunk: slashDrunk, Propagated: len(chained) > 0 && chained[0],
		AllowTransfer: allowTransfer, Transferred: !allowTransfer}
	if g.alive(source) && !step.Propagated && g.hasSkill(source, "anjian") && slashCard != nil &&
		g.distance(target, source) > g.attackRange(target) {
		step.Damage++
		g.announceSkill(source, "anjian")
		g.record("「暗箭」使此【杀】伤害 +1")
	}
	// 火焰和雷电也可能来自锦囊或技能，属性杀须核对造成伤害的牌。
	slashDamage := kind == "strike" || damageCard != nil && isSlashKind(damageCard.Kind) && slashNature(damageCard.Kind) == kind
	if slashDamage && allowTransfer && !step.Propagated && source != target && g.alive(source) && len(p.Hand) == 0 {
		if weapon := g.Players[source].Weapon; weapon != nil && weapon.Kind == "guding_blade" {
			step.Damage++
			g.record(p.battleLogName() + " 没有手牌，「古锭刀」使伤害 +1")
		}
	}
	if source != target && g.alive(source) && g.hasSkill(source, "zhiman") {
		if g.Pending {
			g.PendingQueue = append([]pendingState{g.currentSpec()}, g.PendingQueue...)
		}
		g.PendingQueue = append([]pendingState{step}, g.PendingQueue...)
		g.askPrompt(promptSpec{Key: "zhiman", Name: "制蛮", Seat: source, Source: source, Aim: target, Skip: true,
			Text: fmt.Sprintf("可防止对 %s 的此次伤害，并获得其区域里的一张牌", p.Name)})
		return
	}
	g.applyDamage(step)
}

func (g *room) applyDamage(step pendingState) {
	source, target, amount, kind := step.Source, step.Target, step.Damage, step.Declared
	damageCard, slashCard, slashDrunk, propagated := step.DamageCard, step.Card, step.SlashDrunk, step.Propagated
	p := &g.Players[target]
	if !g.alive(target) || amount <= 0 {
		return
	}
	if step.AllowTransfer && g.hasSkill(target, "tianxiang") && g.hasOtherSeat(target, func(int) bool { return true }) &&
		slices.ContainsFunc(p.Hand, func(c card) bool { return g.effectiveSuit(target, c) == heart }) {
		if g.Pending {
			g.PendingQueue = append([]pendingState{g.currentSpec()}, g.PendingQueue...)
		}
		g.LastDamageCard, g.LastSlashCard = damageCard, slashCard
		g.LastSlashDrunk = slashDrunk
		g.setPending(pendingState{Kind: "tianxiang", Source: source, Target: target, Aim: target, Damage: amount, Declared: kind, Propagated: propagated})
		return
	}
	if step.Kind != "damage-final" {
		var offers []promptSpec
		event := packDamageEvent{Source: source, Target: target, Amount: amount, Kind: kind, DamageCard: damageCard, SlashCard: slashCard, Step: step}
		if g.packDamageGate(&event, &offers) {
			return
		}
		amount, step.Damage = event.Amount, event.Amount
		if g.alive(source) && !step.Propagated && slashCard != nil && g.hasSkill(source, "qingxi") && g.Players[source].Weapon != nil {
			offers = append(offers, g.qingxiOffer(source, target))
		}
		if g.alive(source) && g.hasSkill(target, "jiaojin") && g.effectiveRole(source) != nil && g.effectiveRole(source).Gender == "male" {
			cards := skillCardIDs(p.handAndGear(), func(c card) bool { return isEquipKind(c.Kind) })
			if len(cards) > 0 {
				offers = append(offers, promptSpec{Key: "jiaojin", Name: "骄矜", Text: "可弃置一张装备牌令伤害减 1",
					Seat: target, Source: source, Aim: target, AllowedCards: cards, MinCards: 1, MaxCards: 1, Equipment: true, Skip: true})
			}
		}
		if source != target && g.alive(source) && g.hasSkill(target, "huisheng") && p.Counters["huisheng:"+strconv.Itoa(source)] == 0 &&
			len(p.Hand)+len(p.equipment()) > 0 {
			offers = append(offers, promptSpec{Key: "huisheng", Name: "贿生", Text: "可私下向伤害来源展示任意张牌", Seat: target,
				Source: target, Aim: source, Equipment: true, MinCards: 1, MaxCards: len(p.Hand) + len(p.equipment()), Skip: true})
		}
		for seat := range g.seatCount() {
			if p.HP != 1 || seat == target || !g.alive(seat) || !g.hasSkill(seat, "renxin") {
				continue
			}
			cards := skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return isEquipKind(c.Kind) })
			if len(cards) > 0 {
				offers = append(offers, promptSpec{Key: "renxin", Name: "仁心", Seat: seat, Source: source, Aim: target,
					Text: "可弃置一张装备牌并翻面，防止此伤害", AllowedCards: cards, MinCards: 1, MaxCards: 1, Equipment: true, Skip: true})
			}
		}
		if len(offers) > 0 {
			step.Kind, step.AllowTransfer = "damage-final", false
			g.PendingQueue = append([]pendingState{step}, g.PendingQueue...)
			g.startPromptChain(offers)
			return
		}
	}
	if kind == "strike" && source >= 0 && source != target && g.alive(source) && g.hasSkill(target, "yaowu") &&
		slashCard != nil && g.isRed(source, *slashCard) {
		if attacker := &g.Players[source]; attacker.HP < attacker.MaxHP {
			g.heal(source, 1)
			g.record(attacker.battleLogName() + " 因「耀武」回复 1 点体力")
		} else {
			g.draw(source, 1)
			g.record(g.battleLogName(source) + " 因「耀武」摸一张牌")
		}
	}
	if g.hasSkill(target, "yaowu_jie") && damageCard != nil {
		if source >= 0 && source != target && g.alive(source) && g.isRed(source, *damageCard) {
			g.draw(source, 1)
			g.record(g.battleLogName(source) + " 因「耀武」摸一张牌")
		} else {
			g.draw(target, 1)
			g.record(p.battleLogName() + " 因「耀武」摸一张牌")
		}
	}
	if p.Chained && kind == "fire" && !propagated && g.hasSkill(target, "lianhuo") {
		amount++
		g.announceSkill(target, "lianhuo")
	}
	ignoreArmor := (damageCard != nil || slashCard != nil) && g.xianzhenAgainst(source, target) || damageCard != nil && damageCard.UseFlags&benxiArmor != 0
	if kind == "fire" && !ignoreArmor && p.Armor != nil && p.Armor.Kind == "vine" {
		amount++
		g.record(p.battleLogName() + " 的「藤甲」使火焰伤害 +1")
	}
	if amount > 1 && !ignoreArmor && p.Armor != nil && p.Armor.Kind == "silver_lion" {
		g.record(p.battleLogName() + " 的「白银狮子」防止了多余的伤害")
		amount = 1
	}
	if p.Shield > 0 {
		blocked := min(p.Shield, amount)
		p.Shield -= blocked
		amount -= blocked
		g.record(fmt.Sprintf("%s 消耗 %d 点护甲抵挡伤害", p.battleLogName(), blocked))
		g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Count: blocked, Detail: "护甲吸收伤害"})
		if amount == 0 {
			return
		}
	}
	p.HP -= amount
	if p.Chained && (kind == "fire" || kind == "thunder") {
		p.Chained = false
		g.record(p.battleLogName() + " 因属性伤害解除了连环状态")
		if !propagated {
			var chain []pendingState
			// 取本次实际扣减的体力作为传导基数。3v3 从当前回合角色起询问。
			order := threeVThreeOrder(g.Turn, false)
			for offset := range g.seatCount() {
				i := offset
				if g.ThreeVThree != nil {
					i = order[offset]
				}
				if i != target && g.alive(i) && g.Players[i].Chained {
					chain = append(chain, pendingState{Kind: "chain-damage", Source: source, Target: i, Damage: amount, Declared: kind, DamageCard: damageCard})
				}
			}
			g.PendingQueue = append(chain, g.PendingQueue...)
		}
	}
	g.DamagePhase = g.PhaseNumber + 1
	if damageCard != nil && damageCard.UseID > 0 && amount > 0 {
		for i, next := range g.PendingQueue {
			if next.Kind == "slash-finish" && next.Source == source && next.Card != nil && next.Card.UseID == damageCard.UseID {
				g.PendingQueue[i].Damage = 1
				break
			}
		}
	}
	if amount > 0 {
		origin := kind
		switch kind {
		case "strike":
			origin = "slash"
		case "savage":
			origin = "savage_assault"
		case "archery":
			origin = "archery_attack"
		}
		hp := p.HP
		g.recordCombat(combatEvent{Type: "damage", Source: source, Target: target, Card: origin, Count: amount, HP: &hp})
	}
	if source >= 0 && source != target {
		g.Players[source].DealtDamage = true
		if source == g.Turn {
			p := &g.Players[source]
			p.mark("phase-damage", p.Counters["phase-damage"]+amount)
		}
	}
	step = pendingState{Kind: afterDamageStep, Source: source, Target: target, Damage: amount, Declared: kind,
		Card: slashCard, DamageCard: damageCard, Propagated: propagated, SlashDrunk: slashDrunk, AllowTransfer: step.AllowTransfer, Transferred: step.Transferred,
		Adjacent: source != target && g.alive(source) && g.distance(source, target) <= 1}
	if !g.checkDeath(source, target, step) {
		g.finishDamage(step)
	}
}

func (g *room) finishDamage(step pendingState) {
	if g.Phase != playing {
		return
	}
	source, target, amount, kind := step.Source, step.Target, step.Damage, step.Declared
	p := &g.Players[target]
	damageCard, slashCard := step.DamageCard, step.Card
	resuming := step.Kind == afterRetaliationStep
	if !resuming && !step.EquipmentPrompted {
		step.EquipmentPrompted = true
		if spec, ok := g.kingdomWarTripleOffer(step); ok {
			g.PendingQueue = append([]pendingState{step}, g.PendingQueue...)
			g.askPrompt(spec)
			return
		}
	}
	if !resuming {
		if damageCard != nil && damageCard.ConvertedBy == "zhanjue" && g.alive(damageCard.Caster-1) {
			caster := damageCard.Caster - 1
			owner := &g.Players[caster]
			owner.mark("zhanjue-draws", owner.Counters["zhanjue-draws"]+1)
			g.draw(caster, 1)
			if g.alive(target) {
				g.draw(target, 1)
				if caster == target {
					owner.mark("zhanjue-draws", owner.Counters["zhanjue-draws"]+1)
				}
			}
		}
		if step.Guard == 0 && g.alive(target) && g.hasSkill(target, "shibei") {
			g.announceSkill(target, "shibei")
			if p.Counters["shibei-turn"] != g.TurnNumber+1 {
				p.mark("shibei-turn", g.TurnNumber+1)
				g.heal(target, 1)
			} else {
				step.Guard = 1
				g.PendingQueue = append([]pendingState{step}, g.PendingQueue...)
				g.loseHP(target, 1)
				return
			}
		}
		if g.alive(source) && damageCard != nil && damageCard.UseFlags&benxiDraw != 0 {
			g.draw(source, 1)
		}
		if g.alive(source) && source == g.Turn && damageCard != nil && damageCard.ConvertedBy == "fuhun" && g.hasSkill(source, "fuhun") {
			g.Players[source].mark("fuhun-turn", g.TurnNumber+1)
			g.announceSkill(source, "fuhun")
		}
		if g.alive(source) && source == g.Turn && g.TablePhase == "play" && slashCard != nil && g.hasSkill(source, "fuhun_jie") {
			g.Players[source].mark("fuhun-turn", g.TurnNumber+1)
			g.announceSkill(source, "fuhun_jie")
		}
		if g.alive(target) && g.Turn != target && g.hasSkill(target, "zhichi") && p.ZhichiTurn != g.TurnNumber+1 {
			p.ZhichiTurn = g.TurnNumber + 1
			g.announceSkill(target, "zhichi")
			g.record(p.battleLogName() + " 因「智迟」在本回合免受【杀】及普通锦囊牌的效果")
		}
		if g.alive(target) && g.hasSkill(target, "shiyong") && kind == "strike" && slashCard != nil &&
			(step.SlashDrunk || source >= 0 && g.isRed(source, *slashCard)) {
			g.announceSkill(target, "shiyong")
			p.MaxHP--
			p.HP = min(p.HP, p.MaxHP)
			g.record(fmt.Sprintf("%s 发动「恃勇」，减少 1 点体力上限", p.battleLogName()))
			if p.MaxHP <= 0 {
				g.eliminate(source, target)
				if g.Phase != playing {
					return
				}
			}
		}
		var damageSkills []pendingState
		if !p.Dead && g.hasSkill(target, "jieming") {
			for range amount {
				damageSkills = append(damageSkills, pendingState{Kind: "jieming", Source: source, Target: target, Aim: target, Declared: "jieming"})
			}
		}
		if !p.Dead && g.hasSkill(target, "fangzhu") && g.hasOtherSeat(target, func(int) bool { return true }) {
			damageSkills = append(damageSkills, pendingState{Kind: "fangzhu", Source: source, Target: target, Aim: target, Declared: "fangzhu"})
		}
		g.PendingQueue = append(damageSkills, g.PendingQueue...)
	}
	for point := step.DamagePoint; point < amount; point++ {
		beforeRetaliation := !resuming || point != step.DamagePoint
		if beforeRetaliation && step.Adjacent && g.alive(source) && g.hasSkill(source, "kuanggu") {
			g.announceSkill(source, "kuanggu")
			if g.Players[source].HP < g.Players[source].MaxHP {
				g.heal(source, 1)
				g.record(g.battleLogName(source) + " 发动「狂骨」，回复 1 点体力")
			} else {
				g.draw(source, 1)
				g.record(g.battleLogName(source) + " 发动「狂骨」，摸一张牌")
			}
		}
		if p.Dead {
			continue
		}
		if g.packDamagePoint(step, point, beforeRetaliation) {
			return
		}
		if beforeRetaliation && (g.hasSkill(target, "fankui_jie") || point == 0 && g.hasSkill(target, "fankui")) && source != target && g.alive(source) {
			if g.steal(target, source) {
				feedback := "fankui"
				if g.hasSkill(target, "fankui_jie") {
					feedback = "fankui_jie"
				}
				g.announceSkill(target, feedback)
				g.record(fmt.Sprintf("%s 发动「反馈」，获得 %s 一张牌", p.battleLogName(), g.battleLogName(source)))
			}
		}
		if beforeRetaliation && g.hasSkill(target, "ganglie") && source != target && g.alive(source) {
			if judged, ok := g.judge(target, "red"); ok {
				g.announceSkill(target, "ganglie")
				g.record(p.battleLogName() + " 发动「刚烈」")
				red := g.isRed(target, judged)
				g.finishJudge(target, judged)
				if red {
					// 反伤也可能触发新的濒死，保留当前伤害事件已执行到的位置。
					step.Kind, step.DamagePoint = afterRetaliationStep, point
					g.PendingQueue = append([]pendingState{{Kind: "skill-damage", Source: target, Target: source, Damage: 1}, step}, g.PendingQueue...)
					return
				} else if g.alive(source) {
					g.randomDiscard(target, source)
				}
			}
		}
		if g.hasSkill(target, "yiji") {
			g.announceSkill(target, "yiji")
			g.record(p.battleLogName() + " 发动「遗计」，摸两张牌")
			g.draw(target, 2)
			if g.TwoVTwo {
				if mate := g.allyTarget(target); mate >= 0 && mate != target && g.Players[mate].HP < g.Players[mate].MaxHP && len(p.Hand) > 0 {
					c := p.Hand[len(p.Hand)-1]
					p.Hand = p.Hand[:len(p.Hand)-1]
					g.receiveCards(mate, c)
					g.record(fmt.Sprintf("「遗计」将一张牌交给 %s", g.battleLogName(mate)))
				}
			}
		}
		if point == 0 && g.hasSkill(target, "jianxiong") {
			if g.collectPlayed(target, damageCard) {
				g.announceSkill(target, "jianxiong")
				g.record(fmt.Sprintf("%s 发动「奸雄」，获得「%s」", p.battleLogName(), cardByID(damageCard.Kind).Name))
			}
		}
		if point == 0 && g.hasSkill(target, "jianxiong_jie") {
			gotDamageCard := g.collectPlayed(target, damageCard)
			g.announceSkill(target, "jianxiong_jie")
			g.draw(target, 1)
			g.record(p.battleLogName() + " 发动「奸雄」，摸一张牌")
			if gotDamageCard {
				g.record(fmt.Sprintf("%s 发动「奸雄」，获得「%s」", p.battleLogName(), cardByID(damageCard.Kind).Name))
			}
		}
		if source >= 0 && source != target && g.alive(source) && g.alive(target) {
			for _, pair := range [][2]int{{source, target}, {target, source}} {
				owner, other := pair[0], pair[1]
				if !g.hasSkill(owner, "wangxi") {
					continue
				}
				if g.isComputer(owner) {
					drawable := len(g.Deck) + len(g.Discard)
					if drawable == 0 || drawable > 1 && !g.sameTeam(owner, other) && g.aiCardNeed(owner) < g.aiCardNeed(other)+.65 {
						continue
					}
				}
				g.announceSkill(owner, "wangxi")
				g.record(fmt.Sprintf("%s 发动「忘隙」，与 %s 各摸一张牌", g.battleLogName(owner), g.battleLogName(other)))
				g.draw(owner, 1)
				g.draw(other, 1)
			}
		}
	}
	if p.Dead || g.Phase != playing || kind != "strike" || source < 0 {
		g.damagePromptsOnce(step, source, target, amount)
		return
	}
	if source != target && g.alive(source) && g.alive(target) && g.hasSkill(source, "qiaomeng") {
		if pick, ok := g.areaCard(target); ok {
			for _, c := range p.equipment() {
				if isHorseKind(c.Kind) {
					pick = c
					break
				}
			}
			g.announceSkill(source, "qiaomeng")
			g.removeAreaCard(target, pick)
			if isHorseKind(pick.Kind) {
				g.recordCombat(combatEvent{Type: "discard", Source: source, Target: target}, pick)
				g.receiveCards(source, pick)
				g.record(fmt.Sprintf("%s 发动「趫猛」，弃置 %s 的「%s」并获得之", g.battleLogName(source), p.battleLogName(), cardByID(pick.Kind).Name))
			} else {
				g.discardCards(source, target, pick)
				g.record(fmt.Sprintf("%s 发动「趫猛」，弃置 %s 的「%s」", g.battleLogName(source), p.battleLogName(), cardByID(pick.Kind).Name))
			}
			g.onCardLost(target, pick)
		}
	}
	for i := range g.seatCount() {
		if !g.alive(i) || !g.hasSkill(i, "beige") || len(g.Players[i].Hand) == 0 {
			continue
		}
		owner := &g.Players[i]
		costIndex := 0
		if g.isComputer(i) {
			// 判定有机会帮助受伤者，也有机会惩罚出杀者，两边都按阵营判断。
			if !g.sameTeam(i, target) || g.sameTeam(i, source) {
				continue
			}
			for j := 1; j < len(owner.Hand); j++ {
				if aiCardValue(owner.Hand[j]) < aiCardValue(owner.Hand[costIndex]) {
					costIndex = j
				}
			}
		}
		cost := owner.Hand[costIndex]
		owner.Hand = slices.Delete(owner.Hand, costIndex, costIndex+1)
		g.discardCards(i, i, cost)
		g.afterHandLost(i)
		g.onCardLost(i, cost)
		g.announceSkill(i, "beige")
		g.record(owner.battleLogName() + " 发动「悲歌」")
		judged, ok := g.judge(target, "none")
		if !ok {
			continue
		}
		g.finishJudge(target, judged)
		switch g.effectiveSuit(target, judged) {
		case heart:
			g.heal(target, 1)
		case diamond:
			g.draw(target, 2)
		case club:
			for range 2 {
				g.randomDiscard(source, source)
			}
		case spade:
			g.flip(source)
			g.record(g.battleLogName(source) + " 因「悲歌」翻面")
		}
	}
	if g.Phase == playing && source != target && g.hasSkill(source, "lieren") && len(g.Players[source].Hand) > 0 && len(g.Players[target].Hand) > 0 {
		g.announceSkill(source, "lieren")
		g.record(g.battleLogName(source) + " 发动「烈刃」")
		if g.hasSkill(target, "tianbian") || g.hasSkill(source, "hanzhan_jie") || g.hasSkill(target, "hanzhan_jie") {
			g.queuePrompt(promptSpec{Key: "lieren-pindian", Seat: source, Source: source, Aim: target, Automatic: true})
		} else if g.pindian(source, target) {
			g.steal(source, target)
		}
	}
	if g.Phase == playing && source != target && g.alive(source) && g.alive(target) && p.HP > 0 &&
		g.hasSkill(source, "liyu") && g.areaCardCount(target) > 0 {
		if g.Pending {
			g.PendingQueue = append([]pendingState{g.currentSpec()}, g.PendingQueue...)
		}
		g.setPending(pendingState{Kind: "liyu-take", Source: source, Target: source, Aim: target, Declared: "liyu"})
	}
	g.jiushiFlip(target)
	g.damagePromptsOnce(step, source, target, amount)
}

// damagePromptsOnce 保证一次伤害事件只询问一次伤害相关技能，反击打断后继续结算时不会重复询问。
func (g *room) damagePromptsOnce(step pendingState, source, target, amount int) {
	if step.Prompted || g.Phase != playing {
		return
	}
	step.Prompted = true
	if g.alive(target) {
		g.queueStrings(target, source, false)
	}
	g.afterDamagePrompts(step, source, target, amount)
}

func (g *room) heal(seat, count int) {
	p := &g.Players[seat]
	before := p.HP
	p.HP = min(p.MaxHP, p.HP+count)
	if gained := p.HP - before; gained > 0 {
		hp := p.HP
		g.recordCombat(combatEvent{Type: "heal", Source: seat, Target: seat, Count: gained, HP: &hp})
		g.packHeal(seat)
		if g.Phase == playing && g.alive(seat) {
			g.queueStrings(seat, -1, true)
		}
	}
	if p.HP > 0 {
		g.putInDiscard(p.Buqu...)
		p.Buqu = nil
	}
}

func (g *room) loseHP(seat, count int) {
	p := &g.Players[seat]
	p.HP -= count
	if count > 0 {
		hp := p.HP
		g.recordCombat(combatEvent{Type: "loss", Source: -1, Target: seat, Count: count, HP: &hp})
	}
	if !g.checkDeath(-1, seat, pendingState{Kind: afterHPLossStep, Target: seat, Damage: count}) {
		g.finishHPLoss(seat, count)
	}
}

func (g *room) finishHPLoss(seat, count int) {
	if g.Phase != playing || !g.alive(seat) {
		return
	}
	g.packHPLoss(seat, count)
	if !g.hasSkill(seat, "zhaxiang") {
		return
	}
	p := &g.Players[seat]
	g.announceSkill(seat, "zhaxiang")
	g.draw(seat, 3*count)
	g.record(fmt.Sprintf("%s 发动「诈降」，摸 %d 张牌", p.battleLogName(), 3*count))
	if g.Turn == seat {
		p.Zhaxiang = true
		p.ExtraSlash += count
		g.record(fmt.Sprintf("「诈降」：本回合可多用 %d 张杀，红色杀无距离限制且不可闪", count))
	}
}

// canSave 判断该角色是否有可用救援。酒只供濒死者自救。
func (g *room) canSave(seat, dying int) bool {
	p := &g.Players[seat]
	if g.KingdomWar != nil && p.Pearl && seat == dying {
		return true
	}
	if p.YijueTurn == g.TurnNumber+1 {
		return false
	}
	if g.hasSkill(seat, "huomo") && p.Counters["used:peach"] != g.TurnNumber+1 && len(g.huomoCosts(seat)) > 0 {
		return true
	}
	jijiu := g.hasSkill(seat, "jijiu") && g.Turn != seat
	for _, c := range p.Hand {
		if seat != dying && g.hasSkill(seat, "jiaozhao") && p.JiaozhaoKind == "peach" && p.JiaozhaoCard == c.ID {
			return true
		}
		if c.Kind == "peach" && (g.KingdomWar == nil || !g.KingdomWar.Battlefield) || seat == dying && g.effectiveCard(seat, c).Kind == "analeptic" {
			return true
		}
		if jijiu && g.isRed(seat, c) {
			return true
		}
	}
	return jijiu && slices.ContainsFunc(p.equipment(), func(c card) bool { return g.isRed(seat, c) }) || g.packCanSave(seat, dying)
}

func (g *room) anyoneCanSave(dying int) bool {
	for i := range g.seatCount() {
		if !g.alive(i) || i != dying && i != g.Turn && g.hasSkill(g.Turn, "wansha") {
			continue
		}
		p := &g.Players[i]
		if g.canSave(i, dying) || g.hasSkill(i, "chunlao") && len(p.Chun) > 0 ||
			i == dying && (g.canUseLimitedRescue(i, "fuli") || g.canUseLimitedRescue(i, "niepan")) {
			return true
		}
	}
	return false
}

func (g *room) canUseLimitedRescue(seat int, id string) bool {
	p := &g.Players[seat]
	return p.HP <= 0 && p.MaxHP > 0 && g.hasSkill(seat, id) && !slices.Contains(p.LimitedSkills, id)
}

// startDying 把本次扣血的后续效果安排在救援之后、原结算继续之前。
func (g *room) startDying(source, target int, after []pendingState) bool {
	var specs []pendingState
	// 救援沿逆时针（行动顺序）询问：先濒死者，3v3 从当前回合角色起。
	order := threeVThreeOrder(g.Turn, false)
	for i := range g.seatCount() {
		seat := (target + i) % g.seatCount()
		if g.ThreeVThree != nil {
			seat = order[i]
		}
		if !g.alive(seat) || (seat != target && seat != g.Turn && g.hasSkill(g.Turn, "wansha")) {
			continue
		}
		specs = append(specs, pendingState{Kind: "dying", Source: source, Target: seat, Aim: target})
	}
	if !g.anyoneCanSave(target) {
		for _, spec := range specs {
			g.recordCombat(combatEvent{Type: "auto-pass", Source: spec.Target, Target: target, Against: "dying", Count: 1 - g.Players[target].HP})
		}
		g.eliminate(source, target)
		return false
	}
	rest := slices.Clone(g.PendingQueue)
	if g.Pending {
		rest = append([]pendingState{g.currentSpec()}, rest...)
	}
	g.PendingQueue = append(specs[1:], after...)
	g.PendingQueue = append(g.PendingQueue, rest...)
	g.setPending(specs[0])
	return true
}

// checkDeath 返回是否打开了需要其他操作才能完成的救援窗口。
func (g *room) checkDeath(source, target int, after ...pendingState) bool {
	if g.Phase != playing {
		return false
	}
	p := &g.Players[target]
	if battle := g.Hulao; battle != nil && battle.Stage == 1 && target == battle.bossSeat() && p.HP <= 4 {
		if battle.Shift == "" {
			battle.Shift = "health"
		}
		return false
	}
	if p.HP > 0 || p.Dead {
		return false
	}
	if g.hasSkill(target, "buqu") {
		c, ok := g.takeTop()
		if ok {
			duplicate := slices.ContainsFunc(p.Buqu, func(old card) bool { return cardRank(old) == cardRank(c) })
			p.Buqu = append(p.Buqu, c)
			g.announceSkill(target, "buqu")
			g.record(fmt.Sprintf("%s 发动「不屈」，亮出 %s%s", p.battleLogName(), suitName(c.suit()), rankName(cardRank(c))))
			if !duplicate {
				return false
			}
			g.record(p.battleLogName() + " 的不屈牌出现重复点数")
		}
	}
	var offers []pendingState
	offers = append(offers, g.packDying(source, target)...)
	if len(p.Hand) > 0 {
		for offset := range g.seatCount() {
			seat := (target + offset) % g.seatCount()
			if !g.alive(seat) || !g.hasSkill(seat, "buyi") {
				continue
			}
			spec := promptSpec{Key: "buyi", Tag: "dying", Name: "补益", Seat: seat, Source: seat, Aim: target,
				Text: fmt.Sprintf("可展示 %s 的一张手牌，若非基本牌，其弃置此牌并回复 1 点体力", p.Name), Skip: true}
			if seat == target {
				spec.MinCards, spec.MaxCards = 1, 1
			}
			offers = append(offers, pendingState{Kind: "skill-prompt", SkillPrompt: &spec})
		}
	}
	if len(offers) > 0 {
		offers = append(offers, pendingState{Kind: "dying-rescue", Source: source, Target: target})
		offers = append(offers, after...)
		if g.Pending {
			offers = append(offers, g.currentSpec())
		}
		g.PendingQueue = append(offers, g.PendingQueue...)
		g.record(fmt.Sprintf("%s 濒死", p.battleLogName()))
		g.advancePending()
		return true
	}
	if g.startDying(source, target, after) {
		g.record(fmt.Sprintf("%s 进入濒死，等待救援", p.battleLogName()))
		return true
	}
	return false
}

// 阵亡结算在清理武将牌后检查当前模式的胜负条件。
func (g *room) eliminate(source, target int) {
	p := &g.Players[target]
	killer := source
	if killer < 0 || killer == target || !g.alive(killer) {
		killer = -1
	}
	cards := make([]card, 0, len(p.Hand)+len(p.equipment()))
	cards = append(cards, p.Hand...)
	cards = append(cards, p.equipment()...)
	g.discardPublic(p.Delayed...)
	p.Hand, p.Weapon, p.Armor, p.HorsePlus, p.HorseMinus, p.Delayed = nil, nil, nil, nil, nil, nil
	p.Shield = 0
	p.Dead = true
	if g.KingdomWar != nil {
		g.revealKingdomWarOnDeath(target)
	}
	g.discardPublic(p.Fields...)
	g.discardPublic(p.Buqu...)
	g.discardPublic(p.Chun...)
	g.discardPublic(p.Ni...)
	g.discardPublic(p.Kuangbi...)
	g.discardPublic(p.Shu...)
	g.discardPublic(p.Huimin...)
	p.Fields, p.Buqu, p.Chun, p.Ni, p.Kuangbi = nil, nil, nil, nil, nil
	p.Shu, p.Huimin, p.HuiminTargets, p.TongboCost = nil, nil, nil, nil
	g.packDeathCleanup(target)
	g.releaseExiled(target)
	g.record(fmt.Sprintf("%s 阵亡", p.battleLogName()))
	g.recordCombat(combatEvent{Type: "defeat", Source: killer, Target: target})
	for seat := range g.seatCount() {
		if len(cards) > 0 && g.alive(seat) && g.hasSkill(seat, "xingshang") {
			g.receiveCards(seat, cards...)
			g.announceSkill(seat, "xingshang")
			g.record(fmt.Sprintf("%s 发动「行殇」，获得 %s 的手牌和装备", g.battleLogName(seat), p.battleLogName()))
			cards = nil
			break
		}
	}
	g.putInDiscard(cards...)
	if g.hasSkill(target, "zhuiyi") || g.hasSkill(target, "juexiang") {
		key, name := "zhuiyi", "追忆"
		description := "选择除击杀者外的一名存活角色，令其摸三张牌并回复 1 点体力"
		if g.hasSkill(target, "juexiang") {
			key, name = "juexiang", "绝响"
			description = "可令一名存活角色随机获得一种弦技，并暂时免于被梅花牌指定"
		}
		var candidates []int
		for i := range g.seatCount() {
			if (i != killer || key == "juexiang") && g.alive(i) {
				candidates = append(candidates, i)
			}
		}
		if len(candidates) > 0 {
			if g.Pending && g.PendingTarget != target {
				g.PendingQueue = append([]pendingState{g.currentSpec()}, g.PendingQueue...)
			}
			g.PendingQueue = append([]pendingState{{Kind: "finish-death", Source: killer, Target: target}}, g.PendingQueue...)
			g.askPrompt(promptSpec{Key: key, Name: name, Seat: target, Source: target, AllowDead: true, Skip: true,
				Text: description, Eligible: candidates, MinTargets: 1, MaxTargets: 1})
			return
		}
	}
	if g.packDeath(killer, target) {
		return
	}
	g.finishElimination(killer, target)
}

func (g *room) finishElimination(killer, target int) {
	p := &g.Players[target]
	if role := roleByID(p.Role); role != nil && !g.hasOtherSeat(target, func(i int) bool {
		other := roleByID(g.Players[i].Role)
		return other != nil && other.Kingdom == role.Kingdom
	}) {
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "zongzuo") }) {
			other := &g.Players[owner]
			other.MaxHP = max(1, other.MaxHP-1)
			other.HP = min(other.HP, other.MaxHP)
			g.announceSkill(owner, "zongzuo")
		}
	}
	if killer >= 0 && killer == g.Turn && g.TablePhase == "play" {
		owner := &g.Players[killer]
		owner.mark("play-kills", owner.Counters["play-kills"]+1)
	}
	if killer >= 0 && g.hasSkill(target, "duanchang") {
		victor := &g.Players[killer]
		victor.Broken = true
		victor.AcquiredSkills = nil
		victor.IncarnationSkill = ""
		victor.IncarnationRole = ""
		g.record(victor.battleLogName() + " 因「断肠」失去全部武将技能")
	}
	if g.KingdomWar != nil {
		g.finishKingdomWarElimination(killer, target)
		return
	}
	if g.ThreeVThree != nil && killer >= 0 {
		g.draw(killer, 3)
		g.record(fmt.Sprintf("%s 击杀 %s，摸三张牌", g.battleLogName(killer), p.battleLogName()))
	}
	if !g.teamAlive(target) {
		g.finish(g.victorySeat(target), target)
		return
	}
	if g.Hulao != nil && target != g.Hulao.bossSeat() {
		for _, ally := range g.allies(target) {
			g.heal(ally, 1)
			g.draw(ally, 2)
		}
		g.record("其余存活联军回复 1 点体力并各摸两张牌")
	}
	if g.Pending && g.PendingTarget == target {
		g.advancePending()
	}
}

func (g *room) finish(winner, loser int) {
	if g.Phase == finished {
		return
	}
	g.clearPending()
	g.Phase, g.Winner, g.DebugPausedAt = finished, winner, 0
	if winner < 0 {
		g.record("双方平局")
	} else if g.KingdomWar != nil {
		p := &g.Players[winner]
		if p.Ambitious {
			g.record(p.Name + " 以野心家身份获胜")
		} else {
			g.record(kingdomName(p.Faction) + "势力获胜")
		}
	} else if g.Hulao != nil {
		if winner == g.Hulao.bossSeat() {
			g.record("吕布守住虎牢关")
		} else {
			g.record("联军攻破虎牢关")
		}
	} else if g.ThreeVThree != nil {
		g.record(threeVThreeTeamNames[g.teamIndex(winner)] + "获胜")
	} else if g.TwoVTwo {
		g.record(g.battleLogName(winner) + " 所在的队伍获胜")
	} else {
		g.record(g.battleLogName(winner) + " 获胜")
	}
}

func (g *room) randomCard(seat int) (card, bool) {
	p := &g.Players[seat]
	total := len(p.Hand) + len(p.equipment())
	if total == 0 {
		return card{}, false
	}
	index := rand.IntN(total)
	if index < len(p.Hand) {
		return p.Hand[index], true
	}
	return p.equipment()[index-len(p.Hand)], true
}

// areaCardCount 手牌、装备区和判定区的牌总数。
func (g *room) areaCardCount(seat int) int {
	p := &g.Players[seat]
	return len(p.Hand) + len(p.equipment()) + len(p.Delayed)
}

// areaCard 从手牌、装备区和判定区随机取一张牌。
func (g *room) areaCard(seat int) (card, bool) {
	p := &g.Players[seat]
	total := g.areaCardCount(seat)
	if total == 0 {
		return card{}, false
	}
	index := rand.IntN(total)
	if index < len(p.Hand) {
		return p.Hand[index], true
	}
	index -= len(p.Hand)
	if gear := p.equipment(); index < len(gear) {
		return gear[index], true
	}
	return p.Delayed[index-len(p.equipment())], true
}

func (g *room) removeAreaCard(seat int, c card) bool {
	p := &g.Players[seat]
	if index := slices.IndexFunc(p.Hand, func(x card) bool { return x.ID == c.ID }); index >= 0 {
		p.Hand = slices.Delete(p.Hand, index, index+1)
		g.afterHandLost(seat)
		return true
	}
	if g.takeSlot(seat, c) {
		return true
	}
	if index := slices.IndexFunc(p.Delayed, func(x card) bool { return x.ID == c.ID }); index >= 0 {
		p.Delayed = slices.Delete(p.Delayed, index, index+1)
		return true
	}
	return false
}

func (g *room) areaPickActions(source, target int, kind string) []skillAction {
	if !g.alive(target) {
		return nil
	}
	p := &g.Players[target]
	var options []skillAction
	if len(p.Hand) > 0 {
		options = append(options, skillAction{ID: "area-pick", Choice: "hand", Name: "手牌 · 随机一张"})
	}
	equip, delayed := areaPickPublicZones(kind)
	if equip {
		for _, c := range p.equipment() {
			if areaPickDiscards(kind) && g.discardProtected(source, target, c) {
				continue
			}
			options = append(options, skillAction{ID: "area-pick", Choice: strconv.Itoa(c.ID), Name: "装备区 · " + cardByID(c.Kind).Name})
		}
	}
	if delayed {
		for _, c := range p.Delayed {
			options = append(options, skillAction{ID: "area-pick", Choice: strconv.Itoa(c.ID), Name: "判定区 · " + cardByID(c.delayedKind()).Name})
		}
	}
	return options
}

func areaPickPublicZones(kind string) (equipment, delayed bool) {
	switch kind {
	case "buyi", "anxu", "qiangshi", "duliang":
		return false, false
	case "zhenjun", "zhenjun_jie", "gongqi", "xiansi", "danshou", "xuanhuo", "zhenlie", "wurong", "huaiyi", "shifei", "shouxi", "zhongjian", "jianchu_jie":
		return true, false
	}
	return true, true
}

func areaPickDiscards(kind string) bool {
	switch kind {
	case "snatch", "zhiman", "xuanhuo", "wurong", "huaiyi", "duliang", "shouxi", "pojun", "anxu", "anxu_jie", "xiansi", "buyi", "qiangshi", "sp_xixiang":
		return false
	}
	return true
}

func (g *room) pickAreaCard(source int, choice string) error {
	target, kind := g.PendingAim, g.PendingDeclared
	if !g.Pending || g.PendingKind != "area-pick" || g.PendingTarget != source || !g.alive(target) {
		return requestError{http.StatusConflict, "当前不能选择目标区域的牌"}
	}
	p := &g.Players[target]
	var c card
	slotText, numberedHand := strings.CutPrefix(choice, "hand:")
	fromHand := numberedHand || choice == "hand"
	invalidChoice := requestError{http.StatusBadRequest, "请选择窗口中的一张牌"}
	switch {
	case numberedHand:
		slot, err := strconv.Atoi(slotText)
		if err != nil || slot < 1 || slot > len(p.Hand) {
			return invalidChoice
		}
		// 牌背的排列只在服务端计算，保存牌局后重连仍使用同一排列。
		seed := g.PendingAreaSeed
		if seed == 0 {
			seed = rand.Uint64()
		}
		order := rand.New(rand.NewPCG(seed, 0)).Perm(len(p.Hand))
		c = p.Hand[order[slot-1]]
	case fromHand:
		if len(p.Hand) == 0 {
			return invalidChoice
		}
		c = p.Hand[rand.IntN(len(p.Hand))]
	default:
		equip, delayed := areaPickPublicZones(kind)
		var cards []card
		if equip {
			cards = p.equipment()
		}
		if delayed {
			cards = append(cards, p.Delayed...)
		}
		if target == source {
			cards = append(cards, p.Hand...)
		}
		index := slices.IndexFunc(cards, func(candidate card) bool { return strconv.Itoa(candidate.ID) == choice })
		if index < 0 {
			return invalidChoice
		}
		c = cards[index]
		fromHand = slices.ContainsFunc(p.Hand, func(hand card) bool { return hand.ID == c.ID })
	}
	if areaPickDiscards(kind) && g.discardProtected(source, target, c) {
		return invalidChoice
	}
	g.Pending = false
	g.resolveAreaPick(source, target, kind, c, fromHand)
	if !g.Pending {
		g.advancePending()
	}
	return nil
}

func (g *room) resolveAreaPick(source, target int, kind string, c card, fromHand bool) {
	p := &g.Players[target]
	if kind == "shifei" && len(g.PendingQueue) > 0 {
		// 纵玄等技能由弃牌触发，先结算这些技能，再将原响应视为打出闪。
		g.PendingQueue[0].ShifeiDodge = true
	}
	if kind == "buyi" {
		g.revealBuyi(source, target, c)
		return
	}
	if kind == "qiangshi" {
		g.Players[source].ShownType = cardType(c.Kind)
		g.recordCombat(combatEvent{Type: "reveal", Source: target, Target: source, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: "qiangshi"})
		return
	}
	if kind == "anxu" {
		suit := g.effectiveSuit(target, c)
		g.removeCard(target, c)
		g.receiveCards(source, c)
		g.onCardLost(target, c)
		g.recordCombat(combatEvent{Type: "give", Source: target, Target: source, Card: c.Kind, Skill: "anxu", Suit: suit, Rank: c.rank(), Count: 1})
		g.record(fmt.Sprintf("「安恤」：%s 展示并获得 %s 的【%s】", g.battleLogName(source), p.battleLogName(), cardByID(c.Kind).Name))
		if suit != spade && g.alive(g.PendingSource) {
			g.draw(g.PendingSource, 1)
		}
		return
	}
	if kind == "xiansi" {
		g.removeCard(target, c)
		g.Players[source].Ni = append(g.Players[source].Ni, c)
		g.onCardLost(target, c)
		g.recordCombat(combatEvent{Type: "give", Source: target, Target: source, Skill: "xiansi", Count: 1})
		return
	}
	if kind == "pojun" {
		g.exileCard(target, source, c)
		g.Players[source].PojunLeft--
		g.continuePojun(source, target)
		return
	}
	if kind == "jianchu_jie" {
		g.removeCard(target, c)
		g.discardCards(source, target, c)
		g.onCardLost(target, c)
		g.noteDiscarded(target, c)
		for index, next := range g.PendingQueue {
			if next.Kind != "slash-target" || next.Source != source || next.Target != target || next.Card == nil {
				continue
			}
			if isBasic(c.Kind) {
				materials := jieHillMaterials(next.Card)
				for _, material := range materials {
					if g.removeDiscard(material) {
						g.receiveCards(target, material)
					}
				}
			} else {
				used := *next.Card
				used.UseFlags |= jianchuNoDodge
				g.PendingQueue[index].Card = &used
				g.Players[source].ExtraSlash++
			}
			break
		}
		return
	}
	g.removeAreaCard(target, c)
	if kind == "snatch" || kind == "zhiman" || kind == "xuanhuo" || kind == "wurong" || kind == "huaiyi" || kind == "duliang" || kind == "shouxi" || kind == "anxu_jie" || kind == "sp_xixiang" {
		g.receiveCards(source, c)
		event := combatEvent{Type: "give", Source: target, Target: source, Count: 1, Against: kind}
		if !fromHand {
			event.Card, event.Suit, event.Rank = c.delayedKind(), c.suit(), c.rank()
		}
		g.recordCombat(event)
	} else {
		g.discardCards(source, target, c)
		if kind == "zhenjun" || kind == "zhenjun_jie" || kind == "gongqi" {
			g.luoying(target, c)
		}
		g.noteDiscarded(target, c)
	}
	g.onCardLost(target, c)
	if kind == "xuanhuo" {
		g.startXuanhuoTake(source, target, g.PendingDamage+1)
	}
	if kind == "duliang" {
		g.askPrompt(promptSpec{Key: "duliang", Name: "督粮", Text: "选择令该角色现在看牌或下回合多摸", Seat: source,
			Source: source, Aim: target, Options: []string{"查看并获得基本牌", "下回合多摸一张"}})
	}
	if kind == "zhenjun" || kind == "zhenjun_jie" {
		remaining, nonEquipment := g.PendingDamage-1, g.PendingGuard
		if !isEquipKind(c.Kind) {
			nonEquipment++
		}
		if remaining > 0 && slices.ContainsFunc(p.handAndGear(), func(c card) bool { return !g.discardProtected(source, target, c) }) {
			g.setPending(pendingState{Kind: "area-pick", Source: source, Target: source, Aim: target,
				Declared: kind, Damage: remaining, Guard: nonEquipment})
			g.PendingAreaSeed = rand.Uint64()
		} else if nonEquipment > 0 {
			owner := &g.Players[source]
			drawOption := "令目标摸牌"
			if kind == "zhenjun_jie" {
				drawOption = "令目标结束阶段摸牌"
			}
			options := []string{drawOption}
			if len(owner.Hand)+len(owner.equipment()) >= nonEquipment {
				options = append(options, "自己弃牌")
			}
			g.askPrompt(promptSpec{Key: "zhenjun-cost", Name: "镇军", Tag: kind, Seat: source, Source: source, Aim: target, Amount: nonEquipment,
				Text:    fmt.Sprintf("弃置了 %d 张非装备牌。自己弃置等量牌，或令目标摸等量牌", nonEquipment),
				Options: options, MaxCards: nonEquipment, Equipment: true})
		}
	}
}

func (g *room) removeCard(seat int, c card) bool {
	p := &g.Players[seat]
	if index := slices.IndexFunc(p.Hand, func(x card) bool { return x.ID == c.ID }); index >= 0 {
		p.Hand = slices.Delete(p.Hand, index, index+1)
		g.afterHandLost(seat)
		return true
	}
	return g.takeSlot(seat, c)
}

func (g *room) randomDiscard(source, victim int) bool {
	options := g.Players[victim].handAndGear()
	options = slices.DeleteFunc(options, func(c card) bool { return g.discardProtected(source, victim, c) })
	if len(options) == 0 {
		return false
	}
	c := options[rand.IntN(len(options))]
	g.removeCard(victim, c)
	g.discardCards(source, victim, c)
	g.onCardLost(victim, c)
	g.luoying(victim, c)
	g.noteDiscarded(victim, c)
	return true
}

func (g *room) steal(source, target int) bool {
	c, ok := g.randomCard(target)
	if !ok {
		return false
	}
	g.recordCombat(combatEvent{Type: "give", Source: target, Target: source, Count: 1})
	g.removeCard(target, c)
	g.receiveCards(source, c)
	g.onCardLost(target, c)
	return true
}

func (g *room) dismantle(source, target int) bool {
	c, ok := g.randomCard(target)
	if !ok {
		return false
	}
	g.removeCard(target, c)
	g.discardCards(source, target, c)
	g.onCardLost(target, c)
	return true
}

func (g *room) pindian(source, target int) bool {
	a, b := &g.Players[source], &g.Players[target]
	if len(a.Hand) == 0 || len(b.Hand) == 0 {
		return false
	}
	i, j := rand.IntN(len(a.Hand)), rand.IntN(len(b.Hand))
	ca, cb := a.Hand[i], b.Hand[j]
	return g.resolvePindian(source, target, ca, cb)
}

func (g *room) resolvePindian(source, target int, ca, cb card) bool {
	a, b := &g.Players[source], &g.Players[target]
	a.Hand = slices.DeleteFunc(a.Hand, func(c card) bool { return c.ID == ca.ID })
	b.Hand = slices.DeleteFunc(b.Hand, func(c card) bool { return c.ID == cb.ID })
	g.putInDiscard(ca, cb)
	rankA, rankB := g.pindianRank(source, ca), g.pindianRank(target, cb)
	g.record(fmt.Sprintf("拼点：%s 为 %d，%s 为 %d", a.battleLogName(), rankA, b.battleLogName(), rankB))
	g.recordCombat(combatEvent{Type: "reveal", Source: source, Target: target, Card: ca.Kind, Suit: ca.suit(), Rank: rankA, Detail: "拼点"})
	g.recordCombat(combatEvent{Type: "reveal", Source: target, Target: source, Card: cb.Kind, Suit: cb.suit(), Rank: rankB, Detail: "拼点"})
	g.onCardLost(source, ca)
	g.onCardLost(target, cb)
	for _, seat := range []int{source, target} {
		if g.hasSkill(seat, "hanzhan_jie") {
			var picked []card
			bestRank := 0
			for index, c := range []card{ca, cb} {
				if !isSlashKind(c.Kind) {
					continue
				}
				rank := []int{rankA, rankB}[index]
				if rank > bestRank {
					bestRank, picked = rank, nil
				}
				if rank == bestRank {
					picked = append(picked, c)
				}
			}
			if len(picked) > 0 {
				g.queuePrompt(promptSpec{Key: "hanzhan_jie-take", Name: "酣战", Text: "可获得点数最高的拼点杀",
					Seat: seat, Source: seat, Pool: picked, Skip: true})
			}
		}
		if !g.hasSkill(seat, "zongshi_jianyong") {
			continue
		}
		pick := ca
		if seat == source && rankA > rankB || seat == target && rankB <= rankA {
			pick = cb
		}
		prompt := promptSpec{Key: "zongshi-jianyong", Name: "纵适", Text: "可获得这张拼点牌", Seat: seat, Source: seat, Pool: []card{pick}, Skip: true}
		g.PendingQueue = append([]pendingState{{Kind: "skill-prompt", SkillPrompt: &prompt}}, g.PendingQueue...)
	}
	return rankA > rankB
}

// 天辩让红桃拼点牌的点数视为 K。
func (g *room) pindianRank(seat int, c card) int {
	if g.hasSkill(seat, "tianbian") && g.effectiveSuit(seat, c) == heart {
		return 13
	}
	return cardRank(c)
}

func (g *room) afterHandLost(seat int, loss ...int) {
	if g.Phase != playing {
		return
	}
	p := &g.Players[seat]
	if g.alive(seat) && len(p.Hand) == 0 && g.hasSkill(seat, "lianying_jie") {
		count := 1
		if len(loss) > 0 {
			count = loss[0]
		}
		if count > 0 {
			targets := g.livingTargets(func(int) bool { return true })
			g.queuePrompt(promptSpec{Key: "lianying_jie", Name: "连营", Text: "可选择角色各摸一张",
				Seat: seat, Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: min(count, len(targets)), Skip: true})
		}
	}
	g.fenji(seat)
	if len(p.Hand) == 0 && g.alive(seat) && g.hasSkill(seat, "lianying") {
		g.announceSkill(seat, "lianying")
		g.record(p.battleLogName() + " 发动「连营」，摸一张牌")
		g.draw(seat, 1)
	}
	g.shangshi(seat)
}

func (g *room) onCardLost(seat int, c card) {
	if g.Phase != playing {
		return
	}
	g.packCardLost(seat, c)
	if g.Turn == seat || !g.hasSkill(seat, "tuntian") {
		return
	}
	judged, ok := g.judge(seat, "notHeart")
	if !ok {
		return
	}
	if g.effectiveSuit(seat, judged) == heart {
		g.finishJudge(seat, judged)
		return
	}
	g.Players[seat].Fields = append(g.Players[seat].Fields, judged)
	g.announceSkill(seat, "tuntian")
	g.record(fmt.Sprintf("%s 发动「屯田」，获得第 %d 张田", g.battleLogName(seat), len(g.Players[seat].Fields)))
}

func judgeMatches(g *room, seat int, c card, want string) bool {
	suit := g.effectiveSuit(seat, c)
	switch want {
	case "spade":
		return suit == spade
	case "notSpade":
		return suit != spade
	case "red":
		return suit == heart || suit == diamond
	case "black":
		return suit == spade || suit == club
	case "heart":
		return suit == heart
	case "notHeart":
		return suit != heart
	case "club":
		return suit == club
	case "notClub":
		return suit != club
	case "lightning":
		return suit == spade && cardRank(c) >= 2 && cardRank(c) <= 9
	case "notLightning":
		return !(suit == spade && cardRank(c) >= 2 && cardRank(c) <= 9)
	}
	return true
}

func oppositeWant(want string) string {
	return map[string]string{
		"spade": "notSpade", "notSpade": "spade",
		"red": "black", "black": "red",
		"heart": "notHeart", "notHeart": "heart",
		"club": "notClub", "notClub": "club",
		"lightning": "notLightning", "notLightning": "lightning",
	}[want]
}

func (g *room) judge(seat int, want string) (card, bool) {
	c, ok := g.takeTop()
	if !ok {
		return card{}, false
	}
	// 改判沿逆时针（行动顺序）询问，3v3 从当前回合角色起。
	order := threeVThreeOrder(g.Turn, false)
	for offset := range g.seatCount() {
		i := offset
		if g.ThreeVThree != nil {
			i = order[offset]
		}
		if want == "none" || !g.alive(i) {
			continue
		}
		hasGuidaoJie := g.hasSkill(i, "guidao_jie")
		hasGuidao, hasGuicai, hasGuicaiJie := hasGuidaoJie || g.hasSkill(i, "guidao"), g.hasSkill(i, "guicai"), g.hasSkill(i, "guicai_jie")
		if !hasGuidao && !hasGuicai && !hasGuicaiJie {
			continue
		}
		desired := want
		if i != seat && !g.sameTeam(i, seat) {
			desired = oppositeWant(want)
		}
		if desired == "" || judgeMatches(g, i, c, desired) {
			continue
		}
		p := &g.Players[i]
		matches := func(candidate card) bool {
			if hasGuidao && !hasGuicai && !hasGuicaiJie && !g.isBlack(i, candidate) {
				return false
			}
			return judgeMatches(g, i, candidate, desired)
		}
		index := slices.IndexFunc(p.Hand, matches)
		var replacement card
		if index >= 0 {
			replacement = p.Hand[index]
			p.Hand = slices.Delete(p.Hand, index, index+1)
		} else if hasGuicaiJie || hasGuidaoJie {
			for _, candidate := range p.equipment() {
				if matches(candidate) {
					replacement = candidate
					break
				}
			}
			if replacement.ID == 0 {
				continue
			}
			g.takeSlot(i, replacement)
		} else {
			continue
		}
		skill := "guicai"
		if hasGuidao {
			g.receiveCards(i, c)
			g.record(p.battleLogName() + " 发动「鬼道」，替换判定牌")
			skill = "guidao"
			if hasGuidaoJie {
				skill = "guidao_jie"
			}
		} else {
			g.putInDiscard(c)
			g.record(p.battleLogName() + " 发动「鬼才」，替换判定牌")
		}
		g.announceSkill(i, skill)
		g.recordCombat(combatEvent{Type: "replace", Source: i, Target: seat, Card: replacement.Kind, Suit: replacement.suit(), Rank: replacement.rank(), Skill: skill})
		g.packJudgeReplaced(i, seat, replacement)
		c = replacement
	}
	g.record(fmt.Sprintf("%s 的判定牌为 %s%s", g.battleLogName(seat), suitName(g.effectiveSuit(seat, c)), rankName(cardRank(c))))
	g.recordCombat(combatEvent{Type: "judge", Source: seat, Target: seat, Card: c.Kind, Suit: c.suit(), Rank: cardRank(c)})
	return c, true
}

func (g *room) finishJudge(seat int, judged card) {
	if g.packJudgeDone(seat, judged) {
		return
	}
	if g.alive(seat) && g.hasSkill(seat, "tiandu") {
		g.announceSkill(seat, "tiandu")
		g.receiveCards(seat, judged)
		g.record(g.battleLogName(seat) + " 发动「天妒」，获得判定牌")
		g.recordCombat(combatEvent{Type: "take", Source: seat, Target: seat, Card: judged.Kind, Suit: judged.suit(), Rank: cardRank(judged), Skill: "tiandu"})
		return
	}
	g.putInDiscard(judged)
	g.luoying(seat, judged)
}

func (g *room) resolveQuestion(seat int) {
	source := g.PendingSource
	declared := g.PendingDeclared
	target := g.PendingTarget
	c := g.PendingCard
	g.PendingCard = nil
	g.clearPending()
	if c == nil {
		return
	}
	truth := c.Kind == declared
	g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: source, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: "guhuo", Detail: "质疑蛊惑并翻开牌面"})
	if truth {
		g.loseHP(seat, 1)
	} else {
		g.draw(seat, 1)
	}
	if g.Phase == playing && truth && g.effectiveSuit(source, *c) == heart {
		g.resolveGuhuo(source, target, *c, declared, true)
		return
	}
	g.discardPublic(*c)
	if g.Phase == playing {
		g.record("蛊惑牌置入弃牌堆，不产生声明效果")
	}
}

func (g *room) resolveGuhuo(source, target int, c card, declared string, revealed bool) {
	if declared == "ex_nihilo" {
		g.PendingQueue = append([]pendingState{{Kind: finishTrickStep, PlayedCards: []card{c}, HiddenCards: !revealed}}, g.PendingQueue...)
	} else if revealed {
		g.discardPublic(c)
	} else {
		g.putInDiscard(c)
	}
	if declared == "peach" || declared == "ex_nihilo" {
		target = source
	}
	event := combatEvent{Source: source, Target: target, Card: declared, Skill: "guhuo"}
	if revealed {
		g.recordCombat(event, c)
	} else {
		g.recordCombat(event)
	}
	switch declared {
	case "slash":
		g.LastDamageCard = &c
		if g.alive(source) && g.alive(target) {
			g.startAttack(source, target, &c)
		}
	case "peach":
		g.heal(source, 1)
	case "ex_nihilo":
		g.startTrick(source, source, declared)
	case "snatch", "duel":
		g.LastDamageCard = &c
		g.startTrick(source, target, declared)
	}
}

func (g *room) removeDiscard(c card) bool {
	for i := len(g.Discard) - 1; i >= 0; i-- {
		if g.Discard[i].ID == c.ID {
			g.Discard = slices.Delete(g.Discard, i, i+1)
			delete(g.PublicDiscards, c.ID)
			return true
		}
	}
	return false
}

func (g *room) collectPlayed(seat int, used *card) bool {
	if used == nil {
		return false
	}
	cards := []card{*used}
	if used.Material != nil {
		cards = *used.Material
	}
	var obtained []card
	for _, c := range cards {
		if i := slices.IndexFunc(g.Discard, func(d card) bool { return d.ID == c.ID }); c.ID > 0 && i >= 0 {
			physical := g.Discard[i]
			if g.removeDiscard(physical) {
				obtained = append(obtained, physical)
			}
		}
	}
	g.receiveCards(seat, obtained...)
	return len(obtained) > 0
}

func (g *room) awaken(seat int) {
	p := &g.Players[seat]
	if g.hasSkill(seat, "zaoxian") && len(p.Fields) >= zaoxianFieldThreshold && !slices.Contains(p.AcquiredSkills, "jixi") {
		p.MaxHP--
		p.HP = min(p.HP, p.MaxHP)
		p.AcquiredSkills = append(p.AcquiredSkills, "jixi")
		g.announceSkill(seat, "zaoxian")
		g.record(p.battleLogName() + " 发动觉醒技「凿险」，获得「急袭」")
		g.checkDeath(-1, seat)
	}
	if g.hasSkill(seat, "zhiji") && len(p.Hand) == 0 && !slices.Contains(p.AcquiredSkills, "guanxing") {
		if p.HP < p.MaxHP {
			g.heal(seat, 1)
		} else {
			g.draw(seat, 2)
		}
		p.MaxHP--
		p.HP = min(p.HP, p.MaxHP)
		p.AcquiredSkills = append(p.AcquiredSkills, "guanxing")
		g.announceSkill(seat, "zhiji")
		g.record(p.battleLogName() + " 发动觉醒技「志继」，获得「观星」")
		g.checkDeath(-1, seat)
	}
	if g.hasSkill(seat, "hunzi") && p.HP == 1 && !slices.Contains(p.AcquiredSkills, "yingzi") {
		p.MaxHP--
		p.AcquiredSkills = append(p.AcquiredSkills, "yingzi", "yinghun")
		g.announceSkill(seat, "hunzi")
		g.record(p.battleLogName() + " 发动觉醒技「魂姿」，获得「英姿」和「英魂」")
		g.checkDeath(-1, seat)
	}
	g.awakenQinxue(seat)
	g.packAwaken(seat)
}

func (g *room) awakenQinxue(seat int) {
	p := &g.Players[seat]
	if !g.hasSkill(seat, "qinxue") || len(p.Hand)-p.HP < 2 || slices.Contains(p.AcquiredSkills, "gongxin") {
		return
	}
	p.MaxHP--
	p.HP = min(p.HP, p.MaxHP)
	p.AcquiredSkills = append(p.AcquiredSkills, "gongxin")
	g.announceSkill(seat, "qinxue")
	g.record(p.battleLogName() + " 发动觉醒技「勤学」，获得「攻心」")
	if p.HP < p.MaxHP {
		g.heal(seat, 1)
	} else {
		g.draw(seat, 2)
	}
	g.checkDeath(-1, seat)
}

func init() {
	registerPrompt("botu-check", promptHandler{Resolve: func(g *room, answer promptAnswer) {
		seat := answer.Seat
		if answer.Declined || g.Phase != playing || g.Turn != seat || len(g.TurnDiscardSuits) != 4 || !g.hasSkill(seat, "botu") {
			return
		}
		alive := 0
		for i := range g.seatCount() {
			if g.alive(i) {
				alive++
			}
		}
		if g.Players[seat].Counters["botu-uses"] < min(alive, 3) {
			g.askPrompt(promptSpec{Key: "botu", Name: "博图", Text: "本回合进入弃牌堆的牌已集齐四种花色，可再行动一回合",
				Seat: seat, Source: seat, Skip: true})
		}
	}})
	registerPrompt("botu", promptHandler{Resolve: func(g *room, answer promptAnswer) {
		if answer.Declined {
			return
		}
		p := &g.Players[answer.Seat]
		p.mark("botu-uses", p.Counters["botu-uses"]+1)
		p.ExtraTurn = true
		g.announceSkill(answer.Seat, "botu")
		g.record(p.battleLogName() + " 发动「博图」，获得一个额外回合")
	}})
}

func (g *room) guanxing(seat int) {
	if !g.hasSkill(seat, "guanxing") || g.Turn != seat {
		return
	}
	alive := 0
	for i := range g.seatCount() {
		if g.alive(i) {
			alive++
		}
	}
	count := min(5, alive, len(g.Deck))
	if count < 2 {
		return
	}
	start := len(g.Deck) - count
	sort.SliceStable(g.Deck[start:], func(i, j int) bool {
		return cardPriority(g.Deck[start+i]) > cardPriority(g.Deck[start+j])
	})
	g.announceSkill(seat, "guanxing")
	g.record(fmt.Sprintf("%s 发动「观星」，调整牌堆顶 %d 张牌", g.battleLogName(seat), count))
}

func (g *room) luoshen(seat int) {
	for (g.hasSkill(seat, "luoshen") || g.hasSkill(seat, "luoshen_jie")) && g.alive(seat) && g.Phase == playing {
		judged, ok := g.judge(seat, "black")
		if !ok {
			return
		}
		if g.isBlack(seat, judged) {
			if g.hasSkill(seat, "luoshen_jie") {
				g.Players[seat].LuoshenCards = append(g.Players[seat].LuoshenCards, judged.ID)
			}
			g.receiveCards(seat, judged)
			luoshen := "luoshen"
			if g.hasSkill(seat, "luoshen_jie") {
				luoshen = "luoshen_jie"
			}
			g.announceSkill(seat, luoshen)
			g.record(g.battleLogName(seat) + " 发动「洛神」，获得黑色判定牌")
			continue
		}
		g.finishJudge(seat, judged)
		return
	}
}

// onTrickUsed 集智：使用非延时锦囊时展示牌堆顶一张。
func (g *room) onTrickUsed(seat int, kind string) {
	if !isTrickKind(kind) || !g.hasSkill(seat, "jizhi") {
		return
	}
	c, ok := g.takeTop()
	if !ok {
		return
	}
	g.announceSkill(seat, "jizhi")
	g.record(g.battleLogName(seat) + " 发动「集智」")
	g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: "jizhi"})
	if isBasicKind(c.Kind) {
		g.putInDiscard(c)
		return
	}
	g.receiveCards(seat, c)
	g.record("「集智」获得「" + cardByID(c.Kind).Name + "」")
}

// chongzhen 冲阵：发动龙胆使用或打出一张手牌时，获得对方的一张手牌。
func (g *room) chongzhen(seat, other int) {
	if !g.hasSkill(seat, "chongzhen") || other < 0 || other == seat || !g.alive(other) {
		return
	}
	hand := g.Players[other].Hand
	if len(hand) == 0 {
		return
	}
	index := rand.IntN(len(hand))
	c := hand[index]
	g.Players[other].Hand = slices.Delete(hand, index, index+1)
	g.receiveCards(seat, c)
	g.afterHandLost(other)
	g.announceSkill(seat, "chongzhen")
	g.record(fmt.Sprintf("%s 发动「冲阵」，获得 %s 的一张手牌", g.battleLogName(seat), g.battleLogName(other)))
	g.recordCombat(combatEvent{Type: "give", Source: other, Target: seat, Count: 1, Skill: "chongzhen"})
}

func cardPriority(c card) int {
	switch cardByID(c.Kind).Type {
	case typeBasic:
		switch c.Kind {
		case "jink":
			return 0
		case "slash":
			return 1
		case "peach":
			return 8
		}
		return 5
	case typeWeapon, typeArmor, typeHorseUp, typeHorseDown:
		return 2
	case typeTrick:
		return 4
	}
	return 5
}
