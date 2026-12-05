package main

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"sort"
	"strconv"
)

const zaoxianFieldThreshold = 3

func (g *room) effectiveSuit(seat int, c card) string {
	suit := c.suit()
	if suit == spade && g.hasSkill(seat, "hongyan") {
		return heart
	}
	return suit
}

func (g *room) isRed(seat int, c card) bool {
	suit := g.effectiveSuit(seat, c)
	return suit == heart || suit == diamond
}

func (g *room) isBlack(seat int, c card) bool {
	return !g.isRed(seat, c)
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
	g.PendingSource = p.Source
	g.PendingTarget = p.Target
	g.PendingAim = p.Aim
	g.PendingDamage = p.Damage
	g.PendingGuard = p.Guard
	g.PendingPropagated = p.Propagated
	g.PendingDeclared = p.Declared
	if p.Card != nil {
		g.PendingCard = p.Card
	}
	if p.DamageCard != nil {
		g.LastDamageCard = p.DamageCard
	}
}

func (g *room) currentSpec() pendingState {
	return pendingState{Kind: g.PendingKind, Source: g.PendingSource, Target: g.PendingTarget,
		Aim: g.PendingAim, Damage: g.PendingDamage, Guard: g.PendingGuard, Declared: g.PendingDeclared, Propagated: g.PendingPropagated}
}

func (g *room) advancePending() {
	for len(g.PendingQueue) > 0 {
		next := g.PendingQueue[0]
		g.PendingQueue = g.PendingQueue[1:]
		if next.Kind == "trick-check" {
			if g.alive(next.Aim) && g.startNullify(next.Source, next.Aim, next.Declared) {
				return
			}
			continue
		}
		if next.Kind == "effect" {
			g.Pending = false
			if g.alive(next.Target) {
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
			g.startSlash(next.Source, next.Target, next.Card, next.Damage)
			if g.Pending {
				return
			}
			continue
		}
		if next.Kind == "juxiang" {
			if g.alive(next.Target) && g.hasSkill(next.Target, "juxiang") && next.Card != nil &&
				slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == next.Card.ID }) {
				g.removeDiscard(*next.Card)
				owner := &g.Players[next.Target]
				g.receiveCards(next.Target, *next.Card)
				g.record(owner.Name + " 发动「巨象」，获得南蛮入侵")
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
		if next.Kind == "resume-judgment" || next.Kind == "resume-play" {
			if g.alive(next.Target) {
				g.Pending = false
				if next.Kind == "resume-judgment" {
					g.finishPreparation(next.Target)
				} else {
					g.offerPhaseSkill(next.Target, "play")
				}
				if g.Pending {
					return
				}
			}
			continue
		}
		if !g.alive(next.Target) || next.Kind == "area-pick" && (!g.alive(next.Aim) || g.areaCardCount(next.Aim) == 0) {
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
	if g.PendingCard != nil {
		g.Discard = append(g.Discard, *g.PendingCard)
	}
	g.discardGracePool()
	g.PendingQueue = nil
	g.resetPending()
}

func (g *room) resetPending() {
	g.Pending = false
	g.PendingKind = ""
	g.PendingSource = 0
	g.PendingTarget = 0
	g.PendingAim = 0
	g.PendingDamage = 0
	g.PendingGuard = 0
	g.PendingPropagated = false
	g.PendingCard = nil
	g.PendingDeclared = ""
	g.PendingNullCount = 0
	g.PendingNullPasses = 0
	g.PendingNullJudge = false
}

func (g *room) takeSlot(seat int, c card) bool {
	p := &g.Players[seat]
	for _, slot := range []**card{&p.Weapon, &p.Armor, &p.HorsePlus, &p.HorseMinus} {
		if *slot != nil && (*slot).ID == c.ID {
			*slot = nil
			g.equipmentLost(seat)
			return true
		}
	}
	return false
}

func (g *room) equipmentLost(seat int) {
	if g.hasSkill(seat, "xiaoji") {
		g.record(g.Players[seat].Name + " 发动「枭姬」，摸两张牌")
		g.draw(seat, 2)
	}
}

func (g *room) equipCard(seat int, c card) {
	p := &g.Players[seat]
	slot := p.slot(c.Kind)
	if slot == nil {
		g.Discard = append(g.Discard, c)
		return
	}
	if *slot != nil {
		g.discardPublic(**slot)
		g.equipmentLost(seat)
	}
	copy := c
	*slot = &copy
	if g.Turn == seat {
		g.triggerYijiang(seat, yjEquip, yijiangContext{card: &c})
	}
}

func (g *room) startNullify(source, aim int, kind string) bool {
	g.PendingNullCount = 0
	g.PendingNullPasses = 0
	g.PendingNullJudge = false
	first := aim
	if aim == source {
		first = g.nextSeat(aim)
	}
	target := g.nextNullifier(first)
	if target < 0 {
		return false
	}
	g.setPending(pendingState{Kind: "nullify", Source: source, Target: target, Aim: aim, Declared: kind})
	return true
}

func (g *room) nextNullifier(seat int) int {
	for range g.seatCount() {
		if g.PendingNullPasses&(1<<seat) == 0 && g.canNullify(seat) {
			return seat
		}
		seat = g.nextSeat(seat)
	}
	return -1
}

func (g *room) continueNullify(seat int) {
	g.PendingNullPasses |= 1 << seat
	if target := g.nextNullifier(g.nextSeat(seat)); target >= 0 {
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
	for _, c := range p.Hand {
		if c.Kind == "nullification" {
			return true
		}
		if g.hasSkill(seat, "kanpo") && g.isBlack(seat, c) {
			return true
		}
	}
	return false
}

func (g *room) startTrick(source, target int, kind string) {
	if g.startNullify(source, target, kind) {
		return
	}
	g.applyTrickEffect(source, target, kind)
}

func (g *room) startAreaTrick(source int, kind string, victims []int) {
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
				g.record(g.Players[seat].Name + " 发动「祸首」，成为南蛮入侵的伤害来源")
				break
			}
		}
	}
	for _, t := range victims {
		if !g.alive(t) {
			continue
		}
		specs = append(specs, pendingState{Kind: "trick-check", Source: source, Target: t, Aim: t, Declared: kind})
		switch kind {
		case "savage_assault":
			specs = append(specs, pendingState{Kind: "savage", Source: damageSource, Target: t, Aim: t, Damage: 1, Guard: 1, DamageCard: g.LastDamageCard, Followup: true})
		case "archery_attack":
			specs = append(specs, pendingState{Kind: "archery", Source: source, Target: t, Aim: t, Damage: 1, Guard: 1, DamageCard: g.LastDamageCard, Followup: true})
		default:
			specs = append(specs, pendingState{Kind: "effect", Source: source, Target: t, Aim: t, Declared: kind, Followup: true})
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
	g.PendingQueue = specs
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
	if canceled {
		g.record("「" + cardByID(kind).Name + "」被无懈可击抵消")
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
			g.Discard = append(g.Discard, *delayedCard)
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

// startAmazingGrace 五谷丰登：亮出牌堆顶等同于目标角色数的牌，每名目标角色依次选择一张。
func (g *room) startAmazingGrace(source int, reverse bool) {
	victims := g.areaVictims(source, "amazing_grace", false, reverse)
	g.GracePool = nil
	for range len(victims) {
		c, ok := g.takeTop()
		if !ok {
			break
		}
		g.GracePool = append(g.GracePool, c)
	}
	g.record(fmt.Sprintf("%s 亮出 %d 张牌", g.Players[source].Name, len(g.GracePool)))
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
			specs = append(specs, pendingState{Kind: "grace", Source: source, Target: target, Aim: target, Declared: "amazing_grace", Followup: true})
		}
	}
	g.PendingQueue = specs
	g.Pending = false
	g.advancePending()
}

func (g *room) takeGraceCard(seat, index int) {
	c := g.GracePool[index]
	g.GracePool = slices.Delete(g.GracePool, index, index+1)
	g.receiveCards(seat, c)
	g.record(fmt.Sprintf("%s 选择了「%s」", g.Players[seat].Name, cardByID(c.Kind).Name))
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
	if len(g.GracePool) == 0 {
		return
	}
	g.discardPublic(g.GracePool...)
	g.GracePool = nil
}

func (g *room) applyTrickEffect(source, target int, kind string) {
	if g.Phase != playing {
		return
	}
	switch kind {
	case "ex_nihilo":
		g.draw(target, 2)
	case "duel":
		if !g.alive(source) || !g.alive(target) {
			return
		}
		g.record(fmt.Sprintf("%s 与 %s 决斗", g.Players[source].Name, g.Players[target].Name))
		guard := 1
		if g.hasSkill(source, "wushuang") {
			guard = 2
			g.record("「无双」：决斗中每次须打出两张杀")
		}
		g.setPending(pendingState{Kind: "duel", Source: source, Target: target, Aim: target, Declared: "duel", Guard: guard, Damage: 1})
		g.onDuel(source)
		g.onDuel(target)
	case "snatch", "dismantlement":
		if !g.alive(source) || !g.alive(target) {
			return
		}
		options := g.areaPickActions(target)
		if len(options) == 1 {
			g.resolveAreaPick(source, target, kind, options[0].Choice)
		} else if len(options) > 1 {
			g.setPending(pendingState{Kind: "area-pick", Source: source, Target: source, Aim: target, Declared: kind})
		}
	case "iron_chain":
		p := &g.Players[target]
		p.Chained = !p.Chained
		if p.Chained {
			g.record(p.Name + " 进入连环状态")
		} else {
			g.record(p.Name + " 解除了连环状态")
		}
	case "collateral":
		if !g.alive(target) || g.Players[target].Weapon == nil {
			return
		}
		victim := g.CollateralVictim
		if victim < 0 || !g.alive(victim) {
			return
		}
		g.record(fmt.Sprintf("%s 令 %s 对 %s 借刀杀人", g.Players[source].Name, g.Players[target].Name, g.Players[victim].Name))
		g.startPending("collateral", source, target, 0)
		g.PendingDeclared = "collateral"
		g.PendingAim = victim
	case "god_salvation":
		if p := &g.Players[target]; p.HP < p.MaxHP && !p.Dead {
			g.heal(target, 1)
			g.record(fmt.Sprintf("%s 因桃园结义回复 1 点体力", p.Name))
		}
	}
}

func (g *room) placeDelayed(seat int, c card, kind string) {
	if c.Kind != kind {
		c.DelayedAs = kind
	}
	g.Players[seat].Delayed = append(g.Players[seat].Delayed, c)
	g.record(fmt.Sprintf("%s 的判定区置入了「%s」", g.Players[seat].Name, cardByID(kind).Name))
}

func (g *room) startAttack(source, target int, used *card, extra ...int) {
	attacker := &g.Players[source]
	damage := 1
	if attacker.Drunk {
		damage++
		attacker.Drunk = false
		g.record(attacker.Name + " 的酒使此杀伤害 +1")
	}
	if attacker.Luoyi {
		damage++
	}
	if attacker.PaoxiaoBonus {
		damage++
		attacker.PaoxiaoBonus = false
		g.record(attacker.Name + " 的「咆哮」使此杀伤害 +1")
	}
	for _, other := range extra {
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "slash-target", Source: source, Target: other, Card: used, Damage: damage})
	}
	g.startSlash(source, target, used, damage)
	if !g.Pending && len(g.PendingQueue) > 0 {
		g.advancePending()
	}
}

func (g *room) startSlash(source, target int, used *card, damage int) {
	attacker, defender := &g.Players[source], &g.Players[target]
	if !g.alive(source) || !g.alive(target) {
		return
	}
	g.LastSlashCard = used
	g.LastDamageCard = used
	if used != nil && g.hasSkill(source, "jiang") && g.isRed(source, *used) {
		g.record(attacker.Name + " 发动「激昂」，摸一张牌")
		g.draw(source, 1)
	}
	// 空城：无手牌不能成为杀的目标
	if g.hasSkill(target, "kongcheng") && len(defender.Hand) == 0 {
		g.record(defender.Name + " 发动「空城」，杀对其无效")
		return
	}
	if used != nil && g.hasSkill(target, "jiang") && g.isRed(source, *used) {
		g.record(defender.Name + " 发动「激昂」，摸一张牌")
		g.draw(target, 1)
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
			g.Discard = append(g.Discard, cost)
			g.afterHandLost(target)
			g.record(fmt.Sprintf("%s 发动「流离」，将杀转移给 %s", defender.Name, g.Players[redirect].Name))
			g.onCardLost(target, cost)
			g.startSlash(source, redirect, used, damage)
			return
		}
	}
	if g.hasSkill(target, "xiangle") {
		index := slices.IndexFunc(attacker.Hand, func(c card) bool { return isBasic(c.Kind) })
		if index < 0 {
			g.record(defender.Name + " 发动「享乐」，杀因未额外弃置基本牌而无效")
			return
		}
		extra := attacker.Hand[index]
		attacker.Hand = slices.Delete(attacker.Hand, index, index+1)
		g.Discard = append(g.Discard, extra)
		g.afterHandLost(source)
		g.record(attacker.Name + " 为「享乐」额外弃置一张基本牌")
	}
	if used != nil && defender.YijueTurn == g.TurnNumber+1 && g.hasSkill(source, "yijue") && g.effectiveSuit(source, *used) == heart {
		damage++
	}
	// 雌雄双股剑：目标选择弃置一张手牌，或令攻击方摸一张牌
	if attacker.Weapon != nil && attacker.Weapon.Kind == "double_sword" {
		srcRole, dstRole := roleByID(attacker.Role), roleByID(defender.Role)
		if srcRole != nil && dstRole != nil && srcRole.Gender != dstRole.Gender {
			if len(defender.Hand) == 0 {
				g.draw(source, 1)
				g.record("「雌雄双股剑」：" + attacker.Name + " 摸一张牌")
			} else {
				resume := pendingState{Kind: "attack", Source: source, Target: target, Aim: target, Damage: damage}
				g.PendingQueue = append([]pendingState{resume}, g.PendingQueue...)
				g.setPending(pendingState{Kind: "double_sword", Source: source, Target: target, Aim: target})
				return
			}
		}
	}
	g.resolveAttack(source, target, damage)
}

// resolveAttack 在雌雄双股剑等指定目标时的效果结算完毕后，继续结算这张杀。
func (g *room) resolveAttack(source, target, damage int) {
	attacker, defender := &g.Players[source], &g.Players[target]
	used := g.LastSlashCard
	ignoreArmor := attacker.Weapon != nil && attacker.Weapon.Kind == "qinggang_sword"
	// 仁王盾
	if !ignoreArmor && defender.Armor != nil && defender.Armor.Kind == "renwang_shield" && used != nil && g.isBlack(source, *used) {
		g.record(defender.Name + " 的「仁王盾」使黑色杀无效")
		if g.hasSkill(source, "paoxiao_jie") {
			attacker.PaoxiaoBonus = true
			g.record(attacker.Name + " 的「咆哮」：本回合下一次【杀】伤害 +1")
		}
		return
	}
	noJink := false
	// 铁骑
	if g.hasSkill(source, "tieji") {
		defender.TiejiTurn = g.TurnNumber + 1
		g.record(defender.Name + " 因「铁骑」本回合非锁定技失效")
		if judged, ok := g.judge(source, "none"); ok {
			g.record("「铁骑」判定为" + suitName(g.effectiveSuit(source, judged)) + rankName(cardRank(judged)))
			suit := g.effectiveSuit(source, judged)
			discarded := false
			index := slices.IndexFunc(defender.Hand, func(c card) bool { return g.effectiveSuit(target, c) == suit })
			if index >= 0 {
				extra := defender.Hand[index]
				defender.Hand = slices.Delete(defender.Hand, index, index+1)
				g.Discard = append(g.Discard, extra)
				g.afterHandLost(target)
				discarded = true
				g.record(fmt.Sprintf("%s 弃置一张牌响应「铁骑」", defender.Name))
			} else {
				for _, c := range defender.equipment() {
					if g.effectiveSuit(target, c) == suit {
						g.takeSlot(target, c)
						g.Discard = append(g.Discard, c)
						discarded = true
						g.record(fmt.Sprintf("%s 弃置装备响应「铁骑」", defender.Name))
						break
					}
				}
			}
			if !discarded {
				noJink = true
				g.record(defender.Name + " 不能使用闪响应「铁骑」")
			}
			g.finishJudge(source, judged)
		}
	}
	// 烈弓
	if g.Turn == source && g.hasSkill(source, "liegong") &&
		(len(defender.Hand) >= attacker.HP || len(defender.Hand) <= g.attackRange(source)) {
		g.record(attacker.Name + " 发动「烈弓」，此杀不可闪避")
		noJink = true
	}
	// 诈降：红色杀不可闪
	if used != nil && attacker.Zhaxiang && g.hasSkill(source, "zhaxiang") && g.isRed(source, *used) {
		g.record("「诈降」：红色杀不可被闪响应")
		noJink = true
	}
	if noJink {
		g.damage(source, target, damage, "strike")
		return
	}
	// 八卦阵（装备或卧龙八阵）
	guard := 1
	if g.hasSkill(source, "wushuang") {
		guard = 2
		g.record("「无双」：此杀需两张闪抵消")
	}
	attackerRole, defenderRole := roleByID(attacker.Role), roleByID(defender.Role)
	if attackerRole != nil && defenderRole != nil &&
		((g.hasSkill(source, "roulin") && defenderRole.Gender == "female") || (g.hasSkill(target, "roulin") && attackerRole.Gender == "female")) {
		guard = 2
		g.record("「肉林」要求连续使用两张闪")
	}
	hasBazhenArmor := !ignoreArmor && defender.Armor != nil && defender.Armor.Kind == "eight_diagram"
	hasBazhenSkill := !ignoreArmor && defender.Armor == nil && g.hasSkill(target, "bazhen")
	if hasBazhenArmor || hasBazhenSkill {
		if judged, ok := g.judge(target, "red"); ok {
			if g.isRed(target, judged) {
				g.record(defender.Name + " 发动「八卦阵」，视为打出闪")
				virtual := card{ID: judged.ID, Kind: "jink", Suit: judged.Suit, Rank: judged.Rank}
				g.finishJudge(target, judged)
				guard--
				if guard == 0 {
					g.afterGuard(source, target, virtual, "strike")
					return
				}
			} else {
				g.finishJudge(target, judged)
			}
		}
	}
	g.setPending(pendingState{Kind: "strike", Source: source, Target: target, Aim: target, Declared: "slash", Damage: damage, Guard: guard})
}

func (g *room) afterGuard(source, target int, played card, kind string) {
	if kind == "strike" && g.hasSkill(source, "paoxiao_jie") {
		g.Players[source].PaoxiaoBonus = true
		g.record(g.Players[source].Name + " 的「咆哮」：本回合下一次【杀】伤害 +1")
	}
	if kind == "strike" && g.hasSkill(source, "mengjin") {
		g.record(g.Players[source].Name + " 发动「猛进」")
		g.randomDiscard(source, target)
	}
	if played.Kind == "jink" {
		// 青龙偃月刀
		if w := g.Players[source].Weapon; w != nil && w.Kind == "blade" && g.alive(source) && g.alive(target) {
			index := slices.IndexFunc(g.Players[source].Hand, func(c card) bool { return c.Kind == "slash" })
			if index >= 0 {
				next := g.Players[source].Hand[index]
				g.Players[source].Hand = slices.Delete(g.Players[source].Hand, index, index+1)
				g.Discard = append(g.Discard, next)
				g.record(g.Players[source].Name + " 发动「青龙偃月刀」，再使用一张杀")
				g.startAttack(source, target, &next)
				return
			}
		}
		// 贯石斧：弃两张牌（不含武器本身）使杀依然造成伤害
		if w := g.Players[source].Weapon; w != nil && w.Kind == "axe" {
			p := &g.Players[source]
			others := 0
			for _, c := range p.equipment() {
				if c.ID != w.ID {
					others++
				}
			}
			if len(p.Hand)+others >= 2 {
				for range 2 {
					if len(p.Hand) > 0 {
						c := p.Hand[0]
						p.Hand = p.Hand[1:]
						g.Discard = append(g.Discard, c)
						g.afterHandLost(source)
						g.onCardLost(source, c)
						continue
					}
					gear := p.equipment()
					index := slices.IndexFunc(gear, func(c card) bool { return c.ID != w.ID })
					if index < 0 {
						break
					}
					c := gear[index]
					g.takeSlot(source, c)
					g.Discard = append(g.Discard, c)
					g.onCardLost(source, c)
				}
				g.record(g.Players[source].Name + " 发动「贯石斧」，弃两张牌使杀命中")
				g.damage(source, target, 1, "strike")
				return
			}
		}
		if kind == "strike" && g.hasSkill(target, "leiji") && g.Phase == playing {
			if judged, ok := g.judge(target, "spade"); ok {
				if g.effectiveSuit(target, judged) == spade {
					g.record(g.Players[target].Name + " 发动「雷击」")
					g.finishJudge(target, judged)
					g.damage(target, source, 2, "thunder")
					return
				}
				g.finishJudge(target, judged)
			}
		}
	}
}

func (g *room) onDuel(seat int) {
	if g.hasSkill(seat, "jiang") {
		g.record(g.Players[seat].Name + " 发动「激昂」，摸一张牌")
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
	g.dealDamage(source, target, amount, kind, true)
	if !g.Pending && len(g.PendingQueue) > 0 {
		g.advancePending()
	}
}

func (g *room) dealDamage(source, target, amount int, kind string, allowTransfer bool, chained ...bool) {
	if g.Phase != playing || amount <= 0 {
		return
	}
	damageCard := g.LastDamageCard
	g.LastDamageCard = nil
	slashCard := g.LastSlashCard
	g.LastSlashCard = nil
	p := &g.Players[target]
	if p.Dead {
		return
	}
	propagated := len(chained) > 0 && chained[0]
	if allowTransfer && g.hasSkill(target, "tianxiang") && g.hasOtherSeat(target, func(int) bool { return true }) &&
		slices.ContainsFunc(p.Hand, func(c card) bool { return g.effectiveSuit(target, c) == heart }) {
		if g.Pending {
			g.PendingQueue = append([]pendingState{g.currentSpec()}, g.PendingQueue...)
		}
		g.LastDamageCard, g.LastSlashCard = damageCard, slashCard
		g.setPending(pendingState{Kind: "tianxiang", Source: source, Target: target, Aim: target, Damage: amount, Declared: kind, Propagated: propagated})
		return
	}
	// 目标只剩一点体力时，保留杀的伤害。
	if kind == "strike" && source >= 0 && g.alive(source) {
		if w := g.Players[source].Weapon; w != nil && w.Kind == "ice_sword" && p.HP > 1 && len(p.Hand)+len(p.equipment()) >= 2 {
			for range 2 {
				if !g.randomDiscard(source, target) {
					break
				}
			}
			g.record("「寒冰剑」弃置目标两张牌，防止了伤害")
			return
		}
		// 麒麟弓：弃置目标装备区里的一张坐骑牌
		if w := g.Players[source].Weapon; w != nil && w.Kind == "kylin_bow" {
			for _, slot := range []**card{&p.HorseMinus, &p.HorsePlus} {
				if *slot == nil {
					continue
				}
				horse := **slot
				g.takeSlot(target, horse)
				g.Discard = append(g.Discard, horse)
				g.onCardLost(target, horse)
				g.record("「麒麟弓」弃置了目标的一张坐骑")
				break
			}
		}
	}
	enemyDamage := g.alive(source) && !g.sameTeam(source, target)
	if enemyDamage && amount >= 2 {
		amount -= g.triggerYijiang(target, yjBrace, yijiangContext{})
	}
	if kind == "strike" && source >= 0 && source != target && g.alive(source) && g.hasSkill(target, "yaowu") &&
		slashCard != nil && g.isRed(source, *slashCard) {
		if attacker := &g.Players[source]; attacker.HP < attacker.MaxHP {
			g.heal(source, 1)
			g.record(attacker.Name + " 因「耀武」回复 1 点体力")
		} else {
			g.draw(source, 1)
			g.record(g.Players[source].Name + " 因「耀武」摸一张牌")
		}
	}
	if g.hasSkill(target, "yaowu_jie") && damageCard != nil {
		if source >= 0 && source != target && g.alive(source) && g.isRed(source, *damageCard) {
			g.draw(source, 1)
			g.record(g.Players[source].Name + " 因「耀武」摸一张牌")
		} else {
			g.draw(target, 1)
			g.record(p.Name + " 因「耀武」摸一张牌")
		}
	}
	if p.Chained && (kind == "fire" || kind == "thunder") {
		p.Chained = false
		g.record(p.Name + " 因属性伤害解除了连环状态")
		if !propagated {
			var chain []pendingState
			order := threeVThreeOrder(g.Turn, true)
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
	p.HP -= amount
	g.record(fmt.Sprintf("%s 受到 %d 点伤害，剩余体力 %d", p.Name, amount, p.HP))
	if source >= 0 && source != target {
		g.Players[source].DealtDamage = true
	}
	g.checkDeath(source, target)
	if enemyDamage {
		g.triggerYijiang(target, yjHurt, yijiangContext{other: source})
		if source == g.Turn {
			slash := !propagated && (kind == "strike" || kind == "fire" && slashCard != nil)
			g.triggerYijiang(source, yjHit, yijiangContext{other: target, card: slashCard, slash: slash})
		}
	}
	if g.Phase != playing || p.Dead {
		g.LastDamageCard = nil
		return
	}
	var damageSkills []pendingState
	if g.hasSkill(target, "jieming") {
		for range amount {
			damageSkills = append(damageSkills, pendingState{Kind: "jieming", Source: source, Target: target, Aim: target, Declared: "jieming"})
		}
	}
	if g.hasSkill(target, "fangzhu") && g.hasOtherSeat(target, func(int) bool { return true }) {
		damageSkills = append(damageSkills, pendingState{Kind: "fangzhu", Source: source, Target: target, Aim: target, Declared: "fangzhu"})
	}
	if g.Pending {
		// 濒死中的角色先完成救援，再处理受伤后发动的技能。
		index := 0
		for index < len(g.PendingQueue) && g.PendingQueue[index].Kind == "dying" {
			index++
		}
		g.PendingQueue = slices.Insert(g.PendingQueue, index, damageSkills...)
	} else {
		g.PendingQueue = append(damageSkills, g.PendingQueue...)
	}
	for point := range amount {
		if source >= 0 && source != target && g.alive(source) && g.hasSkill(source, "kuanggu") && g.distance(source, target) <= 1 {
			if g.Players[source].HP < g.Players[source].MaxHP {
				g.heal(source, 1)
				g.record(g.Players[source].Name + " 发动「狂骨」，回复 1 点体力")
			} else {
				g.draw(source, 1)
				g.record(g.Players[source].Name + " 发动「狂骨」，摸一张牌")
			}
		}
		if g.hasSkill(target, "xinsheng") {
			g.addIncarnations(target, 1)
		}
		if (g.hasSkill(target, "fankui_jie") || point == 0 && g.hasSkill(target, "fankui")) && source >= 0 && source != target && g.alive(source) {
			if g.steal(target, source) {
				g.record(fmt.Sprintf("%s 发动「反馈」，获得 %s 一张牌", p.Name, g.Players[source].Name))
			}
		}
		if g.hasSkill(target, "ganglie") && source >= 0 && source != target && g.alive(source) {
			if judged, ok := g.judge(target, "red"); ok {
				g.record(p.Name + " 发动「刚烈」")
				red := g.isRed(target, judged)
				g.finishJudge(target, judged)
				if g.Phase != playing {
					g.LastDamageCard = nil
					return
				}
				if red {
					g.damage(target, source, 1, "skill")
				} else if g.alive(source) {
					g.randomDiscard(target, source)
				}
			}
		}
		if g.hasSkill(target, "yiji") {
			g.record(p.Name + " 发动「遗计」，摸两张牌")
			g.draw(target, 2)
			if g.TwoVTwo {
				if mate := g.allyTarget(target); mate >= 0 && mate != target && g.Players[mate].HP < g.Players[mate].MaxHP && len(p.Hand) > 0 {
					c := p.Hand[len(p.Hand)-1]
					p.Hand = p.Hand[:len(p.Hand)-1]
					g.receiveCards(mate, c)
					g.record(fmt.Sprintf("「遗计」将一张牌交给 %s", g.Players[mate].Name))
				}
			}
		}
		if point == 0 && g.hasSkill(target, "jianxiong") {
			if damageCard != nil && slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == damageCard.ID }) {
				g.removeDiscard(*damageCard)
				g.receiveCards(target, *damageCard)
				g.record(fmt.Sprintf("%s 发动「奸雄」，获得「%s」", p.Name, cardByID(damageCard.Kind).Name))
			}
		}
		if point == 0 && g.hasSkill(target, "jianxiong_jie") {
			gotDamageCard := damageCard != nil && g.removeDiscard(*damageCard)
			g.draw(target, 1)
			g.record(p.Name + " 发动「奸雄」，摸一张牌")
			if gotDamageCard {
				g.receiveCards(target, *damageCard)
				g.record(fmt.Sprintf("%s 发动「奸雄」，获得「%s」", p.Name, cardByID(damageCard.Kind).Name))
			}
		}
		if source >= 0 && source != target && g.alive(source) && g.alive(target) {
			if g.hasSkill(source, "wangxi") {
				g.record(fmt.Sprintf("%s 发动「忘隙」，与 %s 各摸一张牌", g.Players[source].Name, p.Name))
				g.draw(source, 1)
				g.draw(target, 1)
			}
			if g.hasSkill(target, "wangxi") {
				g.record(fmt.Sprintf("%s 发动「忘隙」，与 %s 各摸一张牌", p.Name, g.Players[source].Name))
				g.draw(target, 1)
				g.draw(source, 1)
			}
		}
	}
	g.LastDamageCard = nil
	if source >= 0 && g.alive(source) && g.hasSkill(source, "qianxin") && !slices.Contains(g.Players[source].AcquiredSkills, "jianyan") &&
		g.Players[source].HP < g.Players[source].MaxHP {
		owner := &g.Players[source]
		owner.MaxHP--
		owner.HP = min(owner.HP, owner.MaxHP)
		owner.AcquiredSkills = append(owner.AcquiredSkills, "jianyan")
		g.record(owner.Name + " 发动觉醒技「潜心」，失去 1 点体力上限并获得「荐言」")
		g.checkDeath(-1, source)
		if g.Phase != playing {
			return
		}
	}
	if kind != "strike" || source < 0 {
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
			g.removeAreaCard(target, pick)
			if isHorseKind(pick.Kind) {
				g.receiveCards(source, pick)
				g.record(fmt.Sprintf("%s 发动「趫猛」，弃置 %s 的「%s」并获得之", g.Players[source].Name, p.Name, cardByID(pick.Kind).Name))
			} else {
				g.Discard = append(g.Discard, pick)
				g.record(fmt.Sprintf("%s 发动「趫猛」，弃置 %s 的「%s」", g.Players[source].Name, p.Name, cardByID(pick.Kind).Name))
			}
			g.onCardLost(target, pick)
		}
	}
	for i := range g.seatCount() {
		if !g.alive(i) || !g.hasSkill(i, "beige") || len(g.Players[i].Hand) == 0 {
			continue
		}
		owner := &g.Players[i]
		cost := owner.Hand[0]
		owner.Hand = owner.Hand[1:]
		g.Discard = append(g.Discard, cost)
		g.afterHandLost(i)
		g.onCardLost(i, cost)
		g.record(owner.Name + " 发动「悲歌」")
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
			g.Players[source].FaceDown = true
			g.record(g.Players[source].Name + " 因「悲歌」翻面")
		}
	}
	if g.Phase == playing && source != target && g.hasSkill(source, "lieren") && len(g.Players[source].Hand) > 0 && len(g.Players[target].Hand) > 0 {
		g.record(g.Players[source].Name + " 发动「烈刃」")
		if g.pindian(source, target) {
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
}

func (g *room) heal(seat, count int) {
	p := &g.Players[seat]
	p.HP = min(p.MaxHP, p.HP+count)
	if p.HP > 0 {
		g.Discard = append(g.Discard, p.Buqu...)
		p.Buqu = nil
	}
}

func (g *room) loseHP(seat, count int) {
	p := &g.Players[seat]
	p.HP -= count
	g.record(fmt.Sprintf("%s 失去 %d 点体力，剩余体力 %d", p.Name, count, p.HP))
	if g.hasSkill(seat, "zhaxiang") {
		g.draw(seat, 3*count)
		g.record(fmt.Sprintf("%s 发动「诈降」，摸 %d 张牌", p.Name, 3*count))
		if g.Turn == seat {
			p.Zhaxiang = true
			p.ExtraSlash += count
			g.record(fmt.Sprintf("「诈降」：本回合可多用 %d 张杀，红色杀无距离限制且不可闪", count))
		}
	}
	g.checkDeath(-1, seat)
}

// canSave 该角色是否有可用于濒死救援的桃（含急救）。
func (g *room) canSave(seat int) bool {
	p := &g.Players[seat]
	if p.YijueTurn == g.TurnNumber+1 {
		return false
	}
	jijiu := g.hasSkill(seat, "jijiu") && g.Turn != seat
	for _, c := range p.Hand {
		if c.Kind == "peach" {
			return true
		}
		if jijiu && g.isRed(seat, c) {
			return true
		}
	}
	return jijiu && slices.ContainsFunc(p.equipment(), func(c card) bool { return g.isRed(seat, c) })
}

func (g *room) anyoneCanSave(dying int) bool {
	for i := range g.seatCount() {
		if g.alive(i) && g.canSave(i) && (i == dying || i == g.Turn || !g.hasSkill(g.Turn, "wansha")) {
			return true
		}
	}
	return false
}

// startDying 由被询问的 Target 决定是否为濒死的 Aim 使用桃。
func (g *room) startDying(source, target int) {
	rest := slices.Clone(g.PendingQueue)
	if g.Pending {
		rest = append([]pendingState{g.currentSpec()}, rest...)
	}
	var specs []pendingState
	order := threeVThreeOrder(g.Turn, true)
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
	g.PendingQueue = append(specs[1:], rest...)
	g.setPending(specs[0])
}

func (g *room) checkDeath(source, target int) {
	if g.Phase != playing {
		return
	}
	p := &g.Players[target]
	if battle := g.Hulao; battle != nil && battle.Stage == 1 && target == hulaoBossSeat && p.HP <= 4 {
		if battle.Shift == "" {
			battle.Shift = "health"
		}
		return
	}
	if p.HP > 0 || p.Dead {
		return
	}
	if g.hasSkill(target, "buqu") {
		c, ok := g.takeTop()
		if ok {
			duplicate := slices.ContainsFunc(p.Buqu, func(old card) bool { return cardRank(old) == cardRank(c) })
			p.Buqu = append(p.Buqu, c)
			g.record(fmt.Sprintf("%s 发动「不屈」，亮出 %s%s", p.Name, suitName(c.suit()), rankName(cardRank(c))))
			if !duplicate {
				return
			}
			g.record(p.Name + " 的不屈牌出现重复点数")
		}
	}
	if g.hasSkill(target, "niepan") && !slices.Contains(p.LimitedSkills, "niepan") {
		p.LimitedSkills = append(p.LimitedSkills, "niepan")
		g.Discard = append(g.Discard, p.Hand...)
		g.Discard = append(g.Discard, p.equipment()...)
		g.discardPublic(p.Delayed...)
		g.Discard = append(g.Discard, p.Buqu...)
		p.Hand, p.Buqu, p.Delayed = nil, nil, nil
		p.Weapon, p.Armor, p.HorsePlus, p.HorseMinus = nil, nil, nil, nil
		p.HP = min(3, p.MaxHP)
		p.FaceDown, p.Chained = false, false
		g.draw(target, 3)
		g.record(p.Name + " 发动「涅槃」，回复至 3 点体力并摸三张牌")
		return
	}
	if g.anyoneCanSave(target) {
		g.startDying(source, target)
		g.record(fmt.Sprintf("%s 濒死，可使用桃救援", p.Name))
		return
	}
	g.eliminate(source, target)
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
	p.Dead = true
	g.discardPublic(p.Fields...)
	g.discardPublic(p.Buqu...)
	p.Fields, p.Buqu = nil, nil
	g.record(fmt.Sprintf("%s 阵亡", p.Name))
	for seat := range g.seatCount() {
		if len(cards) > 0 && g.alive(seat) && g.hasSkill(seat, "xingshang") {
			g.receiveCards(seat, cards...)
			g.record(fmt.Sprintf("%s 发动「行殇」，获得 %s 的手牌和装备", g.Players[seat].Name, p.Name))
			cards = nil
			break
		}
	}
	g.Discard = append(g.Discard, cards...)
	if killer >= 0 && g.hasSkill(target, "duanchang") {
		victor := &g.Players[killer]
		victor.Broken = true
		victor.AcquiredSkills = nil
		victor.IncarnationSkill = ""
		g.record(victor.Name + " 因「断肠」失去全部武将技能")
	}
	if g.ThreeVThree != nil && killer >= 0 {
		g.draw(killer, 3)
		g.record(fmt.Sprintf("%s 击杀 %s，摸三张牌", g.Players[killer].Name, p.Name))
	}
	if !g.teamAlive(target) {
		g.finish(g.victorySeat(target), target)
		return
	}
	if g.Hulao != nil && target != hulaoBossSeat {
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
	} else if g.Hulao != nil {
		if winner == hulaoBossSeat {
			g.record("吕布守住虎牢关")
		} else {
			g.record("联军攻破虎牢关")
		}
	} else if g.ThreeVThree != nil {
		g.record(threeVThreeTeamNames[g.teamIndex(winner)] + "获胜")
	} else if g.TwoVTwo {
		g.record(g.Players[winner].Name + " 所在的队伍获胜")
	} else {
		g.record(g.Players[winner].Name + " 获胜")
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

func (g *room) areaPickActions(target int) []skillAction {
	p := &g.Players[target]
	var options []skillAction
	if len(p.Hand) > 0 {
		options = append(options, skillAction{ID: "area-pick", Choice: "hand", Name: "手牌 · 随机一张"})
	}
	for _, c := range p.equipment() {
		options = append(options, skillAction{ID: "area-pick", Choice: strconv.Itoa(c.ID), Name: "装备区 · " + cardByID(c.Kind).Name})
	}
	for _, c := range p.Delayed {
		options = append(options, skillAction{ID: "area-pick", Choice: strconv.Itoa(c.ID), Name: "判定区 · " + cardByID(c.delayedKind()).Name})
	}
	return options
}

func (g *room) resolveAreaPick(source, target int, kind, choice string) {
	p := &g.Players[target]
	var c card
	if choice == "hand" {
		c = p.Hand[rand.IntN(len(p.Hand))]
	} else {
		cards := append(p.equipment(), p.Delayed...)
		index := slices.IndexFunc(cards, func(candidate card) bool { return strconv.Itoa(candidate.ID) == choice })
		c = cards[index]
	}
	g.removeAreaCard(target, c)
	if kind == "snatch" {
		g.receiveCards(source, c)
		g.record(fmt.Sprintf("%s 获得 %s 的一张牌", g.Players[source].Name, p.Name))
	} else {
		g.discardPublic(c)
		g.record(fmt.Sprintf("%s 弃置了 %s 的一张牌「%s」", g.Players[source].Name, p.Name, cardByID(c.delayedKind()).Name))
	}
	g.onCardLost(target, c)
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
	p := &g.Players[victim]
	c, ok := g.randomCard(victim)
	if !ok {
		return false
	}
	g.removeCard(victim, c)
	g.discardPublic(c)
	g.record(fmt.Sprintf("%s 随机弃置了 %s 的「%s」", g.Players[source].Name, p.Name, cardByID(c.Kind).Name))
	g.onCardLost(victim, c)
	return true
}

func (g *room) steal(source, target int) bool {
	p := &g.Players[target]
	c, ok := g.randomCard(target)
	if !ok {
		return false
	}
	g.removeCard(target, c)
	g.receiveCards(source, c)
	g.record(fmt.Sprintf("%s 获得 %s 的一张牌", g.Players[source].Name, p.Name))
	g.onCardLost(target, c)
	return true
}

func (g *room) dismantle(source, target int) bool {
	p := &g.Players[target]
	c, ok := g.randomCard(target)
	if !ok {
		return false
	}
	g.removeCard(target, c)
	g.discardPublic(c)
	g.record(fmt.Sprintf("%s 弃置了 %s 的一张牌「%s」", g.Players[source].Name, p.Name, cardByID(c.Kind).Name))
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
	g.Discard = append(g.Discard, ca, cb)
	g.record(fmt.Sprintf("拼点：%s 为 %d，%s 为 %d", a.Name, cardRank(ca), b.Name, cardRank(cb)))
	g.onCardLost(source, ca)
	g.onCardLost(target, cb)
	return cardRank(ca) > cardRank(cb)
}

func (g *room) afterHandLost(seat int) {
	if g.Phase != playing {
		return
	}
	p := &g.Players[seat]
	if len(p.Hand) == 0 && g.alive(seat) && g.hasSkill(seat, "lianying") {
		g.record(p.Name + " 发动「连营」，摸一张牌")
		g.draw(seat, 1)
	}
}

func (g *room) onCardLost(seat int, c card) {
	if g.Phase != playing || g.Turn == seat || !g.hasSkill(seat, "tuntian") {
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
	g.record(fmt.Sprintf("%s 发动「屯田」，获得第 %d 张田", g.Players[seat].Name, len(g.Players[seat].Fields)))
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
	order := threeVThreeOrder(g.Turn, true)
	for offset := range g.seatCount() {
		i := offset
		if g.ThreeVThree != nil {
			i = order[offset]
		}
		if want == "none" || !g.alive(i) {
			continue
		}
		hasGuidao, hasGuicai, hasGuicaiJie := g.hasSkill(i, "guidao"), g.hasSkill(i, "guicai"), g.hasSkill(i, "guicai_jie")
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
		} else if hasGuicaiJie {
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
			g.record(p.Name + " 发动「鬼道」，替换判定牌")
			skill = "guidao"
		} else {
			g.Discard = append(g.Discard, c)
			g.record(p.Name + " 发动「鬼才」，替换判定牌")
		}
		g.recordCombat(combatEvent{Type: "replace", Source: i, Target: seat, Card: replacement.Kind, Suit: replacement.suit(), Rank: replacement.rank(), Skill: skill})
		c = replacement
	}
	g.record(fmt.Sprintf("%s 的判定牌为 %s%s", g.Players[seat].Name, suitName(g.effectiveSuit(seat, c)), rankName(cardRank(c))))
	g.recordCombat(combatEvent{Type: "judge", Source: seat, Target: seat, Card: c.Kind, Suit: c.suit(), Rank: cardRank(c)})
	return c, true
}

func (g *room) finishJudge(seat int, judged card) {
	if g.alive(seat) && g.hasSkill(seat, "tiandu") {
		g.receiveCards(seat, judged)
		g.record(g.Players[seat].Name + " 发动「天妒」，获得判定牌")
		g.recordCombat(combatEvent{Type: "take", Source: seat, Target: seat, Card: judged.Kind, Suit: judged.suit(), Rank: cardRank(judged), Skill: "tiandu"})
		return
	}
	g.Discard = append(g.Discard, judged)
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
	g.record(fmt.Sprintf("%s 质疑蛊惑，牌面为「%s」", g.Players[seat].Name, cardByID(c.Kind).Name))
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
	if revealed {
		g.discardPublic(c)
	} else {
		g.Discard = append(g.Discard, c)
	}
	g.record(g.Players[source].Name + " 的蛊惑按「" + cardByID(declared).Name + "」结算")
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

func (g *room) awaken(seat int) {
	p := &g.Players[seat]
	if g.hasSkill(seat, "zaoxian") && len(p.Fields) >= zaoxianFieldThreshold && !slices.Contains(p.AcquiredSkills, "jixi") {
		p.MaxHP--
		p.HP = min(p.HP, p.MaxHP)
		p.AcquiredSkills = append(p.AcquiredSkills, "jixi")
		g.record(p.Name + " 发动觉醒技「凿险」，获得「急袭」")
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
		g.record(p.Name + " 发动觉醒技「志继」，获得「观星」")
		g.checkDeath(-1, seat)
	}
	if g.hasSkill(seat, "hunzi") && p.HP == 1 && !slices.Contains(p.AcquiredSkills, "yingzi") {
		p.MaxHP--
		p.AcquiredSkills = append(p.AcquiredSkills, "yingzi", "yinghun")
		g.record(p.Name + " 发动觉醒技「魂姿」，获得「英姿」和「英魂」")
		g.checkDeath(-1, seat)
	}
	g.awakenQinxue(seat)
	tishenHP := min(p.TishenHP, p.MaxHP)
	if g.hasSkill(seat, "tishen_jie") {
		tishenHP = p.MaxHP
	}
	if (g.hasSkill(seat, "tishen") || g.hasSkill(seat, "tishen_jie")) && !slices.Contains(p.LimitedSkills, "tishen") && tishenHP > 0 && p.HP < tishenHP {
		p.LimitedSkills = append(p.LimitedSkills, "tishen")
		diff := tishenHP - p.HP
		g.heal(seat, diff)
		g.draw(seat, diff)
		g.record(fmt.Sprintf("%s 发动限定技「替身」，回复 %d 点体力并摸 %d 张牌", p.Name, diff, diff))
	}
}

func (g *room) awakenQinxue(seat int) {
	p := &g.Players[seat]
	if !g.hasSkill(seat, "qinxue") || len(p.Hand)-p.HP < 2 || slices.Contains(p.AcquiredSkills, "gongxin") {
		return
	}
	p.MaxHP--
	p.HP = min(p.HP, p.MaxHP)
	p.AcquiredSkills = append(p.AcquiredSkills, "gongxin")
	g.record(p.Name + " 发动觉醒技「勤学」，获得「攻心」")
	if p.HP < p.MaxHP {
		g.heal(seat, 1)
	} else {
		g.draw(seat, 2)
	}
	g.checkDeath(-1, seat)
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
	g.record(fmt.Sprintf("%s 发动「观星」，调整牌堆顶 %d 张牌", g.Players[seat].Name, count))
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
			g.record(g.Players[seat].Name + " 发动「洛神」，获得黑色判定牌")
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
	g.record(g.Players[seat].Name + " 发动「集智」")
	if isBasicKind(c.Kind) {
		g.Discard = append(g.Discard, c)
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
	g.record(fmt.Sprintf("%s 发动「冲阵」，获得 %s 的一张手牌", g.Players[seat].Name, g.Players[other].Name))
}

// zhuhaiTrigger 诛害：其他角色结束阶段开始时，若其本回合造成过伤害，徐庶可对其使用一张无距离限制的杀。
func (g *room) zhuhaiTrigger(seat int) bool {
	if g.ZhuhaiDone || !g.Players[seat].DealtDamage {
		return false
	}
	victim := &g.Players[seat]
	if g.hasSkill(seat, "kongcheng") && len(victim.Hand) == 0 {
		return false
	}
	for i := range g.seatCount() {
		if i == seat || !g.alive(i) || !g.hasSkill(i, "zhuhai") || g.slashProhibited(i, seat) {
			continue
		}
		owner := &g.Players[i]
		index := slices.IndexFunc(owner.Hand, func(c card) bool { return c.Kind == "slash" })
		if index < 0 {
			continue
		}
		slash := owner.Hand[index]
		owner.Hand = slices.Delete(owner.Hand, index, index+1)
		g.discardPublic(slash)
		g.afterHandLost(i)
		g.onCardLost(i, slash)
		g.ZhuhaiDone = true
		g.record(fmt.Sprintf("%s 发动「诛害」，对 %s 使用一张无距离限制的【杀】", owner.Name, victim.Name))
		g.recordCombat(combatEvent{Source: i, Target: seat, Card: "slash", Skill: "zhuhai"})
		g.startAttack(i, seat, &slash)
		return true
	}
	return false
}

func (g *room) jianyanMatches(seat int, c card, choice string) bool {
	switch choice {
	case "basic":
		return isBasic(c.Kind)
	case "trick":
		return isTrickKind(c.Kind) || isDelayedKind(c.Kind)
	case "equip":
		return isEquipKind(c.Kind)
	case "red":
		return g.isRed(seat, c)
	case "black":
		return g.isBlack(seat, c)
	}
	return false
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
