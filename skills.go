package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"sort"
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
	g.PendingDeclared = p.Declared
	if p.Card != nil {
		g.PendingCard = p.Card
	}
}

func (g *room) currentSpec() pendingState {
	return pendingState{Kind: g.PendingKind, Source: g.PendingSource, Target: g.PendingTarget,
		Aim: g.PendingAim, Damage: g.PendingDamage, Guard: g.PendingGuard, Declared: g.PendingDeclared}
}

func (g *room) advancePending() {
	for len(g.PendingQueue) > 0 {
		next := g.PendingQueue[0]
		g.PendingQueue = g.PendingQueue[1:]
		if next.Kind == "effect" {
			if g.alive(next.Target) {
				g.applyTrickEffect(next.Source, next.Target, next.Declared)
			}
			continue
		}
		if !g.alive(next.Target) {
			continue
		}
		g.setPending(next)
		return
	}
	g.resetPending()
}

func (g *room) clearPending() {
	if g.PendingCard != nil {
		g.Discard = append(g.Discard, *g.PendingCard)
	}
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
	g.PendingCard = nil
	g.PendingDeclared = ""
	g.PendingNullCount = 0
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
		g.Discard = append(g.Discard, **slot)
		g.equipmentLost(seat)
	}
	copy := c
	*slot = &copy
}

func (g *room) startNullify(source, target, aim int, kind string) {
	g.PendingNullCount = 0
	g.setPending(pendingState{Kind: "nullify", Source: source, Target: target, Aim: aim, Declared: kind})
}

func (g *room) canNullify(seat int) bool {
	p := &g.Players[seat]
	if p.Dead || p.Role == "" {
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
	nullifier := target
	if nullifier == source {
		nullifier = g.defaultEnemy(source)
	}
	if nullifier >= 0 && g.alive(nullifier) && g.canNullify(nullifier) {
		g.startNullify(source, nullifier, target, kind)
		return
	}
	g.applyTrickEffect(source, target, kind)
}

func (g *room) startAreaTrick(source int, kind string, victims []int) {
	var specs []pendingState
	for _, t := range victims {
		if !g.alive(t) {
			continue
		}
		if t != source && !g.sameTeam(t, source) && g.canNullify(t) {
			specs = append(specs, pendingState{Kind: "nullify", Source: source, Target: t, Aim: t, Declared: kind})
		}
		switch kind {
		case "savage_assault":
			specs = append(specs, pendingState{Kind: "savage", Source: source, Target: t, Aim: t, Damage: 1, Guard: 1, Followup: true})
		case "archery_attack":
			specs = append(specs, pendingState{Kind: "archery", Source: source, Target: t, Aim: t, Damage: 1, Guard: 1, Followup: true})
		default:
			specs = append(specs, pendingState{Kind: "effect", Source: source, Target: t, Aim: t, Declared: kind, Followup: true})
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
	tgt := g.PendingTarget
	delayedCard := g.PendingCard
	g.PendingCard = nil
	canceled := count%2 == 1
	g.PendingNullCount = 0
	if !canceled && isDelayedKind(kind) && delayedCard != nil {
		g.Players[aim].Delayed = append(g.Players[aim].Delayed, *delayedCard)
		g.record(fmt.Sprintf("%s 的判定区置入了「%s」", g.Players[aim].Name, cardByID(kind).Name))
	}
	if canceled {
		if delayedCard != nil {
			g.Discard = append(g.Discard, *delayedCard)
		}
		if len(g.PendingQueue) > 0 && g.PendingQueue[0].Followup && g.PendingQueue[0].Target == tgt {
			g.PendingQueue = g.PendingQueue[1:]
		}
		g.record("「" + cardByID(kind).Name + "」被无懈可击抵消")
		if len(g.PendingQueue) > 0 {
			g.advancePending()
		} else {
			g.resetPending()
		}
		return
	}
	if len(g.PendingQueue) > 0 {
		g.advancePending()
		return
	}
	g.resetPending()
	g.applyTrickEffect(src, aim, kind)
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
		g.startPending("duel", source, target, 1)
		g.PendingDeclared = "duel"
		guard := 1
		if g.hasSkill(source, "wushuang") {
			guard = 2
			g.record("「无双」：决斗中每次须打出两张杀")
		}
		g.PendingGuard = guard
		g.onDuel(source)
		g.onDuel(target)
	case "snatch":
		g.steal(source, target)
	case "dismantlement":
		g.dismantle(source, target)
	case "collateral":
		if !g.alive(target) || g.Players[target].Weapon == nil {
			return
		}
		g.record(fmt.Sprintf("%s 令 %s 借刀杀人", g.Players[source].Name, g.Players[target].Name))
		g.startPending("collateral", source, target, 0)
		g.PendingDeclared = "collateral"
	case "indulgence", "supply_shortage":
		if g.PendingCard != nil {
			g.Players[target].Delayed = append(g.Players[target].Delayed, *g.PendingCard)
			g.record(fmt.Sprintf("%s 的判定区置入了「%s」", g.Players[target].Name, cardByID(g.PendingCard.Kind).Name))
			g.PendingCard = nil
		}
	case "god_salvation":
		if p := &g.Players[target]; p.HP < p.MaxHP && !p.Dead {
			g.heal(target, 1)
			g.record(fmt.Sprintf("%s 因桃园结义回复 1 点体力", p.Name))
		}
	case "amazing_grace":
		if g.alive(target) {
			g.draw(target, 1)
			g.record(g.Players[target].Name + " 因五谷丰登摸一张牌")
		}
	}
}

func (g *room) startAttack(source, target int, used *card) {
	attacker, defender := &g.Players[source], &g.Players[target]
	if !g.alive(source) || !g.alive(target) {
		return
	}
	if used != nil {
		g.LastDamageCard = used
	}
	if used != nil && g.hasSkill(source, "jiang") && g.isRed(source, *used) {
		g.record(attacker.Name + " 发动「激昂」，摸一张牌")
		g.draw(source, 1)
	}
	// 空城：无手牌不能成为杀的目标
	if g.hasSkill(target, "kongcheng") && len(defender.Hand) == 0 {
		g.record(defender.Name + " 发动「空城」，杀对其无效")
		return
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
			g.startAttack(source, redirect, used)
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
	damage := 1
	if attacker.Drunk {
		damage++
		attacker.Drunk = false
		g.record(attacker.Name + " 的酒使此杀伤害 +1")
	}
	if attacker.Luoyi {
		damage++
	}
	// 雌雄双股剑
	if attacker.Weapon != nil && attacker.Weapon.Kind == "double_sword" {
		srcRole, dstRole := roleByID(attacker.Role), roleByID(defender.Role)
		if srcRole != nil && dstRole != nil && srcRole.Gender != dstRole.Gender {
			if len(defender.Hand) > 0 {
				index := rand.IntN(len(defender.Hand))
				extra := defender.Hand[index]
				defender.Hand = slices.Delete(defender.Hand, index, index+1)
				g.Discard = append(g.Discard, extra)
				g.afterHandLost(target)
				g.record(fmt.Sprintf("「雌雄双股剑」：%s 弃置一张手牌", defender.Name))
			} else {
				g.draw(source, 1)
				g.record("「雌雄双股剑」：攻击方摸一张牌")
			}
		}
	}
	ignoreArmor := attacker.Weapon != nil && attacker.Weapon.Kind == "qinggang_sword"
	// 仁王盾
	if !ignoreArmor && defender.Armor != nil && defender.Armor.Kind == "renwang_shield" && used != nil && g.isBlack(source, *used) {
		g.record(defender.Name + " 的「仁王盾」使黑色杀无效")
		return
	}
	noJink := false
	// 铁骑
	if g.hasSkill(source, "tieji") {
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
	if g.hasSkill(source, "liegong") && (len(defender.Hand) >= attacker.HP || len(defender.Hand) <= g.attackRange(source)) {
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
	hasBazhenArmor := !ignoreArmor && defender.Armor != nil && defender.Armor.Kind == "eight_diagram"
	hasBazhenSkill := !ignoreArmor && g.hasSkill(target, "bazhen")
	if hasBazhenArmor || hasBazhenSkill {
		if judged, ok := g.judge(target, "red"); ok {
			if g.isRed(target, judged) {
				g.record(defender.Name + " 发动「八卦阵」，视为打出闪")
				virtual := card{ID: judged.ID, Kind: "jink", Suit: judged.Suit, Rank: judged.Rank}
				g.finishJudge(target, judged)
				g.afterGuard(source, target, virtual, "strike")
				return
			}
			g.finishJudge(target, judged)
		}
	}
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
	g.startPending("strike", source, target, damage)
	g.PendingDeclared = "slash"
	g.PendingGuard = guard
}

func (g *room) afterGuard(source, target int, played card, kind string) {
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
		// 贯石斧
		if w := g.Players[source].Weapon; w != nil && w.Kind == "axe" {
			p := &g.Players[source]
			total := len(p.Hand) + len(p.equipment())
			if total >= 2 && (g.Players[target].HP <= 1 || total >= 4) {
				for range 2 {
					if len(p.Hand) > 0 {
						c := p.Hand[0]
						p.Hand = p.Hand[1:]
						g.Discard = append(g.Discard, c)
						g.afterHandLost(source)
					} else {
						gear := p.equipment()
						if len(gear) == 0 {
							break
						}
						c := gear[0]
						g.takeSlot(source, c)
						g.Discard = append(g.Discard, c)
					}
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

// halberdFollowups 方天画戟：杀为最后手牌时额外指定敌方目标。
func (g *room) halberdFollowups(source, primary int) {
	p := &g.Players[source]
	if p.Weapon == nil || p.Weapon.Kind != "halberd" || len(p.Hand) != 0 || !g.alive(source) {
		return
	}
	var specs []pendingState
	for _, foe := range g.enemies(source) {
		if foe == primary || !g.alive(foe) {
			continue
		}
		if g.distance(source, foe) > g.attackRange(source) {
			continue
		}
		if g.hasSkill(foe, "kongcheng") && len(g.Players[foe].Hand) == 0 {
			continue
		}
		specs = append(specs, pendingState{Kind: "strike", Source: source, Target: foe, Aim: foe, Damage: 1, Guard: 1})
	}
	if len(specs) == 0 {
		return
	}
	g.record("「方天画戟」额外指定了目标")
	if g.Pending {
		g.PendingQueue = append(g.PendingQueue, specs...)
		return
	}
	g.PendingQueue = specs
	g.advancePending()
}

func (g *room) damage(source, target, amount int, kind string) {
	g.dealDamage(source, target, amount, kind, true)
}

func (g *room) dealDamage(source, target, amount int, kind string, allowTransfer bool) {
	if g.Phase != playing || amount <= 0 {
		return
	}
	damageCard := g.LastDamageCard
	g.LastDamageCard = nil
	p := &g.Players[target]
	if p.Dead {
		return
	}
	if allowTransfer && source >= 0 && source != target && g.hasSkill(target, "tianxiang") {
		index := slices.IndexFunc(p.Hand, func(c card) bool { return g.effectiveSuit(target, c) == heart })
		if index >= 0 {
			c := p.Hand[index]
			p.Hand = slices.Delete(p.Hand, index, index+1)
			g.Discard = append(g.Discard, c)
			g.afterHandLost(target)
			g.onCardLost(target, c)
			g.record(p.Name + " 发动「天香」，将伤害转移给 " + g.Players[source].Name)
			g.dealDamage(source, source, amount, kind, false)
			if g.Phase == playing && g.alive(source) {
				g.draw(source, g.Players[source].MaxHP-g.Players[source].HP)
			}
			return
		}
	}
	// 寒冰剑：防止伤害改为弃两张牌
	if kind == "strike" && source >= 0 && g.alive(source) {
		if w := g.Players[source].Weapon; w != nil && w.Kind == "ice_sword" {
			if len(p.Hand)+len(p.equipment()) >= 2 && p.HP > 1 {
				for range 2 {
					g.randomDiscard(source, target)
				}
				g.record("「寒冰剑」弃置目标两张牌，防止了伤害")
				return
			}
		}
		// 麒麟弓
		if w := g.Players[source].Weapon; w != nil && w.Kind == "kylin_bow" {
			gear := p.equipment()
			count := 0
			for _, c := range gear {
				info := cardByID(c.Kind)
				if info.Type == typeHorseUp || info.Type == typeHorseDown {
					g.takeSlot(target, c)
					g.Discard = append(g.Discard, c)
					count++
				}
			}
			if count > 0 {
				g.record("「麒麟弓」弃置了目标坐骑")
			}
		}
	}
	p.HP -= amount
	g.record(fmt.Sprintf("%s 受到 %d 点伤害，剩余体力 %d", p.Name, amount, p.HP))
	g.checkDeath(source, target)
	if g.Phase != playing || p.Dead {
		g.LastDamageCard = nil
		return
	}
	jianxiongDone := false
	for range amount {
		if source >= 0 && source != target && g.hasSkill(source, "kuanggu") && g.Players[source].HP < g.Players[source].MaxHP {
			g.heal(source, 1)
			g.record(g.Players[source].Name + " 发动「狂骨」，回复 1 点体力")
		}
		if g.hasSkill(target, "jieming") {
			count := min(5, p.MaxHP) - len(p.Hand)
			if count > 0 {
				g.draw(target, count)
				g.record(fmt.Sprintf("%s 发动「节命」，补 %d 张牌", p.Name, count))
			}
		}
		if g.hasSkill(target, "xinsheng") {
			g.addIncarnations(target, 1)
		}
		if g.hasSkill(target, "fankui") && source >= 0 && source != target && g.alive(source) {
			if c, ok := g.randomCard(source); ok {
				g.removeCard(source, c)
				g.Discard = append(g.Discard, c)
				p.Hand = append(p.Hand, c)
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
					g.Players[mate].Hand = append(g.Players[mate].Hand, c)
					g.record(fmt.Sprintf("「遗计」将一张牌交给 %s", g.Players[mate].Name))
				}
			}
		}
		if !jianxiongDone && g.hasSkill(target, "jianxiong") {
			jianxiongDone = true
			if damageCard != nil {
				g.removeDiscard(*damageCard)
				p.Hand = append(p.Hand, *damageCard)
				g.record(fmt.Sprintf("%s 发动「奸雄」，获得「%s」", p.Name, cardByID(damageCard.Kind).Name))
			} else {
				g.draw(target, 1)
				g.record(p.Name + " 发动「奸雄」，摸一张牌")
			}
		}
	}
	g.LastDamageCard = nil
	if g.hasSkill(target, "fangzhu") {
		aggressor := source
		if aggressor < 0 || aggressor == target || !g.alive(aggressor) {
			aggressor = g.defaultEnemy(target)
		}
		if aggressor >= 0 {
			other := &g.Players[aggressor]
			count := max(0, p.MaxHP-p.HP)
			g.draw(aggressor, count)
			other.FaceDown = true
			g.record(fmt.Sprintf("%s 发动「放逐」，%s 摸 %d 张牌并翻面", p.Name, other.Name, count))
		}
	}
	if kind != "strike" || source < 0 {
		return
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
		g.draw(seat, 3)
		g.record(p.Name + " 发动「诈降」，摸三张牌")
		if g.Turn == seat {
			p.Zhaxiang = true
			p.ExtraSlash++
			g.record("「诈降」：本回合可多用一张杀，红色杀无距离限制且不可闪")
		}
	}
	g.checkDeath(-1, seat)
}

func (g *room) canSelfSave(seat int) bool {
	p := &g.Players[seat]
	for _, c := range p.Hand {
		if g.playableAs(seat, c) == "peach" {
			return true
		}
	}
	return false
}

func (g *room) startDying(source, target int) {
	if g.Pending {
		cur := g.currentSpec()
		g.PendingQueue = append([]pendingState{cur}, g.PendingQueue...)
	}
	g.setPending(pendingState{Kind: "dying", Source: source, Target: target, Aim: target})
}

func (g *room) checkDeath(source, target int) {
	if g.Phase != playing {
		return
	}
	p := &g.Players[target]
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
		g.Discard = append(g.Discard, p.Buqu...)
		p.Hand, p.Buqu = nil, nil
		p.Weapon, p.Armor, p.HorsePlus, p.HorseMinus = nil, nil, nil, nil
		p.MaxHP = max(3, p.MaxHP)
		p.HP = 3
		p.FaceDown = false
		g.draw(target, 3)
		g.record(p.Name + " 发动「涅槃」，回复至 3 点体力并摸三张牌")
		return
	}
	if g.canSelfSave(target) {
		g.startDying(source, target)
		g.record(fmt.Sprintf("%s 濒死，可使用桃自救", p.Name))
		return
	}
	g.eliminate(source, target)
}

// 阵亡结算：保留其余席位继续对战，直到一方全灭。
func (g *room) eliminate(source, target int) {
	p := &g.Players[target]
	killer := source
	if killer < 0 || killer == target || !g.alive(killer) || g.sameTeam(killer, target) {
		killer = -1
	}
	cards := make([]card, 0, len(p.Hand)+len(p.equipment())+len(p.Delayed))
	cards = append(cards, p.Hand...)
	cards = append(cards, p.equipment()...)
	cards = append(cards, p.Delayed...)
	p.Hand, p.Weapon, p.Armor, p.HorsePlus, p.HorseMinus, p.Delayed = nil, nil, nil, nil, nil, nil
	p.Dead = true
	g.record(fmt.Sprintf("%s 阵亡", p.Name))
	if killer >= 0 && g.hasSkill(killer, "xingshang") {
		g.Players[killer].Hand = append(g.Players[killer].Hand, cards...)
		g.record(fmt.Sprintf("%s 发动「行殇」，获得 %s 的全部牌", g.Players[killer].Name, p.Name))
	} else {
		g.Discard = append(g.Discard, cards...)
	}
	if killer >= 0 && g.hasSkill(target, "duanchang") {
		victor := &g.Players[killer]
		victor.Broken = true
		victor.AcquiredSkills = nil
		victor.IncarnationSkill = ""
		g.record(victor.Name + " 因「断肠」失去全部武将技能")
	}
	if !g.teamAlive(target) {
		g.finish(g.victorySeat(target), target)
		return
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
	g.Phase, g.Winner = finished, winner
	if g.TwoVTwo {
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
	g.Discard = append(g.Discard, c)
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
	g.Players[source].Hand = append(g.Players[source].Hand, c)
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
	g.Discard = append(g.Discard, c)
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
	for i := range g.seatCount() {
		if want == "none" || !g.alive(i) {
			continue
		}
		hasGuidao, hasGuicai := g.hasSkill(i, "guidao"), g.hasSkill(i, "guicai")
		if !hasGuidao && !hasGuicai {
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
		index := slices.IndexFunc(p.Hand, func(candidate card) bool {
			if hasGuidao && !hasGuicai && !g.isBlack(i, candidate) {
				return false
			}
			return judgeMatches(g, i, candidate, desired)
		})
		if index < 0 {
			continue
		}
		replacement := p.Hand[index]
		p.Hand = slices.Delete(p.Hand, index, index+1)
		if hasGuidao {
			p.Hand = append(p.Hand, c)
			g.record(p.Name + " 发动「鬼道」，替换判定牌")
		} else {
			g.Discard = append(g.Discard, c)
			g.record(p.Name + " 发动「鬼才」，替换判定牌")
		}
		c = replacement
	}
	g.record(fmt.Sprintf("%s 的判定牌为 %s%s", g.Players[seat].Name, suitName(g.effectiveSuit(seat, c)), rankName(cardRank(c))))
	return c, true
}

func (g *room) finishJudge(seat int, judged card) {
	if g.alive(seat) && g.hasSkill(seat, "tiandu") {
		g.Players[seat].Hand = append(g.Players[seat].Hand, judged)
		g.record(g.Players[seat].Name + " 发动「天妒」，获得判定牌")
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
		g.resolveGuhuo(source, target, *c, declared)
		return
	}
	g.Discard = append(g.Discard, *c)
	if g.Phase == playing {
		g.record("蛊惑牌置入弃牌堆，不产生声明效果")
	}
}

func (g *room) resolveGuhuo(source, target int, c card, declared string) {
	g.Discard = append(g.Discard, c)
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
		g.draw(source, 2)
	case "snatch":
		g.steal(source, target)
	case "duel":
		g.startPending("duel", source, target, 1)
		g.PendingDeclared = "duel"
		g.onDuel(source)
		g.onDuel(target)
	}
}

func (g *room) removeDiscard(c card) {
	for i := len(g.Discard) - 1; i >= 0; i-- {
		if g.Discard[i].ID == c.ID {
			g.Discard = slices.Delete(g.Discard, i, i+1)
			return
		}
	}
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
		p.MaxHP--
		if p.HP < p.MaxHP {
			g.heal(seat, 1)
		} else {
			g.draw(seat, 2)
		}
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
	if g.hasSkill(seat, "qinxue") && len(p.Hand)-p.HP >= 3 && !slices.Contains(p.AcquiredSkills, "gongxin") {
		p.MaxHP--
		p.HP = min(p.HP, p.MaxHP)
		p.AcquiredSkills = append(p.AcquiredSkills, "gongxin")
		g.record(p.Name + " 发动觉醒技「勤学」，获得「攻心」")
		g.checkDeath(-1, seat)
	}
	if g.hasSkill(seat, "tishen") && !slices.Contains(p.LimitedSkills, "tishen") && p.TishenHP > 0 && p.HP < p.TishenHP {
		p.LimitedSkills = append(p.LimitedSkills, "tishen")
		diff := p.TishenHP - p.HP
		g.heal(seat, diff)
		g.draw(seat, diff)
		g.record(fmt.Sprintf("%s 发动限定技「替身」，回复 %d 点体力并摸 %d 张牌", p.Name, diff, diff))
	}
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
	for g.hasSkill(seat, "luoshen") && g.alive(seat) && g.Phase == playing {
		judged, ok := g.judge(seat, "black")
		if !ok {
			return
		}
		if g.isBlack(seat, judged) {
			g.Players[seat].Hand = append(g.Players[seat].Hand, judged)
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
	g.Players[seat].Hand = append(g.Players[seat].Hand, c)
	g.record("「集智」获得「" + cardByID(c.Kind).Name + "」")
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
