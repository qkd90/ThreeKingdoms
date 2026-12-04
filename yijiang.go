package main

import (
	"fmt"
	"slices"
)

const (
	yijiangPack        = "yijiang"
	yijiangSkillPrefix = "yijiang_"
)

type yijiangEvent string

const (
	yjPrepare   yijiangEvent = "你的准备阶段开始时"
	yjDrawPhase yijiangEvent = "完成摸牌阶段的常规摸牌后"
	yjEnd       yijiangEvent = "你的结束阶段开始时"
	yjEquip     yijiangEvent = "你的回合内有装备牌置入你的装备区后"
	yjDodge     yijiangEvent = "在回合外打出手牌中的闪响应敌人的杀后"
	yjTrick     yijiangEvent = "你从手牌使用普通锦囊牌后、该牌结算前"
	yjHurt      yijiangEvent = "受到敌人伤害且你的体力仍大于 0 时"
	yjHit       yijiangEvent = "你的回合内对敌人造成伤害后"
	yjBrace     yijiangEvent = "将受到敌人造成的至少 2 点伤害时"
)

type yijiangCondition string

const (
	yjFullHP           yijiangCondition = "你的体力已满"
	yjInjured          yijiangCondition = "你已受伤"
	yjLowHP            yijiangCondition = "你的体力不多于 2 点"
	yjCriticalHP       yijiangCondition = "你的体力为 1 点"
	yjHandAtMostOne    yijiangCondition = "你的手牌不多于一张"
	yjHandAtMostTwo    yijiangCondition = "你的手牌不多于两张"
	yjHandBelowHP      yijiangCondition = "你的手牌数小于当前体力"
	yjHandAtLeastFour  yijiangCondition = "你的手牌至少四张"
	yjNoArmor          yijiangCondition = "你未装备防具"
	yjHasArmor         yijiangCondition = "你装备了防具"
	yjNoWeapon         yijiangCondition = "你未装备武器"
	yjHasWeapon        yijiangCondition = "你装备了武器"
	yjOffTurn          yijiangCondition = "当前是其他角色的回合"
	yjNoDamage         yijiangCondition = "你在本回合未对其他角色造成过伤害"
	yjNoSlash          yijiangCondition = "你在本回合出牌阶段未使用过杀"
	yjDiscarded        yijiangCondition = "你在本回合的弃牌阶段弃过牌"
	yjRedCard          yijiangCondition = "这张牌为红色"
	yjBlackCard        yijiangCondition = "这张牌为黑色"
	yjDiamondCard      yijiangCondition = "这张闪为方块"
	yjBlackSlash       yijiangCondition = "此伤害由黑色杀直接造成"
	yjWeaponCard       yijiangCondition = "置入的装备是武器"
	yjArmorCard        yijiangCondition = "置入的装备是防具"
	yjMountCard        yijiangCondition = "置入的装备是坐骑"
	yjOpponentEquipped yijiangCondition = "该敌人装备区有牌"
	yjOpponentArmed    yijiangCondition = "该敌人装备了武器"
	yjOpponentHasCards yijiangCondition = "该敌人还有手牌或装备牌"
	yjSlashDamage      yijiangCondition = "此伤害由杀直接造成"
)

type yijiangEffect string

const (
	yjDrawOne    yijiangEffect = "你摸一张牌"
	yjDrawTwo    yijiangEffect = "你摸两张牌"
	yjFindBasic  yijiangEffect = "从牌堆顶至多两张牌中获得第一张基本牌，其余按原顺序置于牌堆底"
	yjFindTrick  yijiangEffect = "从牌堆顶至多两张牌中获得第一张普通锦囊牌，其余按原顺序置于牌堆底"
	yjFindEquip  yijiangEffect = "从牌堆顶至多两张牌中获得第一张装备牌，其余按原顺序置于牌堆底"
	yjFindRed    yijiangEffect = "从牌堆顶至多两张牌中获得第一张红牌，其余按原顺序置于牌堆底"
	yjFindBlack  yijiangEffect = "从牌堆顶至多两张牌中获得第一张黑牌，其余按原顺序置于牌堆底"
	yjFindHigh   yijiangEffect = "从牌堆顶至多两张牌中获得点数最大的一张，另一张置于牌堆底。点数相同取靠近牌堆顶的一张"
	yjFindLow    yijiangEffect = "从牌堆顶至多两张牌中获得点数最小的一张，另一张置于牌堆底。点数相同取靠近牌堆顶的一张"
	yjRally      yijiangEffect = "你和手牌最少的一名未濒死队友各摸一张牌。没有符合条件的队友时仅你摸一张"
	yjSupply     yijiangEffect = "手牌最少的一名未濒死队友摸两张牌。没有符合条件的队友时改为你摸一张"
	yjMend       yijiangEffect = "受伤且未濒死的队友中体力最低的一名回复 1 点体力。没有符合条件的队友时改为你摸一张"
	yjPress      yijiangEffect = "该敌人随机弃置一张手牌或装备牌。该角色无法弃牌、濒死或已离场时改为你摸一张"
	yjDisarm     yijiangEffect = "弃置该敌人装备区的武器。该角色没有武器、濒死或已离场时改为你摸一张"
	yjDisrupt    yijiangEffect = "手牌和装备牌总数最多的一名未濒死敌人随机弃置其中一张。没有符合条件的敌人时改为你摸一张"
	yjExtraSlash yijiangEffect = "本回合你可额外使用一张杀"
	yjShield     yijiangEffect = "此伤害减少 1 点"
	yjShieldDraw yijiangEffect = "此伤害减少 1 点，然后你摸一张牌"
	yjSalvage    yijiangEffect = "获得你本回合弃牌阶段弃置且仍在弃牌堆中的第一张装备牌。没有符合条件的牌时改为你摸一张"
)

type yijiangRule struct {
	name      string
	event     yijiangEvent
	condition yijiangCondition
	effect    yijiangEffect
}

type yijiangContext struct {
	other int
	card  *card
	slash bool
}

var yijiangSkills = make(map[string]yijiangRule, len(yijiangRoster))

func init() {
	for _, entry := range yijiangRoster {
		id := yijiangSkillPrefix + entry.id
		rule := entry.rule
		text := fmt.Sprintf("每回合限一次。%s，若%s，%s。", rule.event, rule.condition, rule.effect)
		skillCatalog[id] = skillInfo{ID: id, Name: rule.name, Text: text}
		yijiangSkills[id] = rule
		roles = append(roles, general(entry.id, entry.name, yijiangPack, entry.kingdom, entry.gender, entry.hp, id))
	}
}

func (g *room) yijiangConditionMet(seat int, condition yijiangCondition, ctx yijiangContext) bool {
	p := &g.Players[seat]
	switch condition {
	case yjFullHP:
		return p.HP == p.MaxHP
	case yjInjured:
		return p.HP < p.MaxHP
	case yjLowHP:
		return p.HP <= 2
	case yjCriticalHP:
		return p.HP == 1
	case yjHandAtMostOne:
		return len(p.Hand) <= 1
	case yjHandAtMostTwo:
		return len(p.Hand) <= 2
	case yjHandBelowHP:
		return len(p.Hand) < p.HP
	case yjHandAtLeastFour:
		return len(p.Hand) >= 4
	case yjNoArmor:
		return p.Armor == nil
	case yjHasArmor:
		return p.Armor != nil
	case yjNoWeapon:
		return p.Weapon == nil
	case yjHasWeapon:
		return p.Weapon != nil
	case yjOffTurn:
		return seat != g.Turn
	case yjNoDamage:
		return !p.DealtDamage
	case yjNoSlash:
		return !p.SlashPlayed
	case yjDiscarded:
		return len(g.TurnDiscards) > 0
	case yjRedCard:
		return ctx.card != nil && g.isRed(seat, *ctx.card)
	case yjBlackCard:
		return ctx.card != nil && g.isBlack(seat, *ctx.card)
	case yjDiamondCard:
		return ctx.card != nil && g.effectiveSuit(seat, *ctx.card) == diamond
	case yjBlackSlash:
		return ctx.slash && ctx.card != nil && g.isBlack(seat, *ctx.card)
	case yjWeaponCard:
		return ctx.card != nil && cardByID(ctx.card.Kind).Type == typeWeapon
	case yjArmorCard:
		return ctx.card != nil && cardByID(ctx.card.Kind).Type == typeArmor
	case yjMountCard:
		return ctx.card != nil && isHorseKind(ctx.card.Kind)
	case yjOpponentEquipped:
		return g.alive(ctx.other) && len(g.Players[ctx.other].equipment()) > 0
	case yjOpponentArmed:
		return g.alive(ctx.other) && g.Players[ctx.other].Weapon != nil
	case yjOpponentHasCards:
		return g.alive(ctx.other) && (len(g.Players[ctx.other].Hand) > 0 || len(g.Players[ctx.other].equipment()) > 0)
	case yjSlashDamage:
		return ctx.slash
	}
	return false
}

// 减伤技能返回抵消的伤害点数。其他效果沿用已有的牌区、摸牌和回复结算。
func (g *room) triggerYijiang(seat int, event yijiangEvent, ctx yijiangContext) int {
	if g.Phase != playing || !g.alive(seat) {
		return 0
	}
	p := &g.Players[seat]
	if p.HP <= 0 || p.YijiangUsedTurn == g.TurnNumber+1 {
		return 0
	}
	id := yijiangSkillPrefix + p.Role
	rule, ok := yijiangSkills[id]
	if !ok {
		id = p.IncarnationSkill
		rule, ok = yijiangSkills[id]
	}
	if !ok || rule.event != event || !g.hasSkill(seat, id) || !g.yijiangConditionMet(seat, rule.condition, ctx) {
		return 0
	}
	p.YijiangUsedTurn = g.TurnNumber + 1
	g.record(p.Name + " 发动「" + rule.name + "」")

	switch rule.effect {
	case yjDrawOne:
		g.draw(seat, 1)
	case yjDrawTwo:
		g.draw(seat, 2)
	case yjFindBasic, yjFindTrick, yjFindEquip, yjFindRed, yjFindBlack, yjFindHigh, yjFindLow:
		g.yijiangLookAtDeck(seat, rule.effect)
	case yjRally, yjSupply, yjMend:
		mate, best := -1, 0
		for _, candidate := range g.allies(seat) {
			ally := &g.Players[candidate]
			if ally.HP <= 0 || rule.effect == yjMend && ally.HP == ally.MaxHP {
				continue
			}
			score := len(ally.Hand)
			if rule.effect == yjMend {
				score = ally.HP
			}
			if mate < 0 || score < best {
				mate, best = candidate, score
			}
		}
		switch {
		case mate < 0:
			g.draw(seat, 1)
		case rule.effect == yjMend:
			g.heal(mate, 1)
			g.record(g.Players[mate].Name + " 回复 1 点体力")
		case rule.effect == yjSupply:
			g.draw(mate, 2)
		default:
			g.draw(seat, 1)
			g.draw(mate, 1)
		}
	case yjPress, yjDisarm, yjDisrupt:
		foe := ctx.other
		if rule.effect == yjDisrupt {
			foe = -1
			most := 0
			for _, candidate := range g.enemies(seat) {
				enemy := &g.Players[candidate]
				if count := len(enemy.Hand) + len(enemy.equipment()); enemy.HP > 0 && count > most {
					foe, most = candidate, count
				}
			}
		}
		if g.alive(foe) && !g.sameTeam(seat, foe) && g.Players[foe].HP > 0 {
			if rule.effect != yjDisarm {
				if g.randomDiscard(seat, foe) {
					return 0
				}
			} else if weapon := g.Players[foe].Weapon; weapon != nil {
				c := *weapon
				g.takeSlot(foe, c)
				g.discardPublic(c)
				g.record(fmt.Sprintf("%s 的「%s」被弃置", g.Players[foe].Name, cardByID(c.Kind).Name))
				g.onCardLost(foe, c)
				return 0
			}
		}
		g.draw(seat, 1)
	case yjExtraSlash:
		p.ExtraSlash++
	case yjShieldDraw:
		g.draw(seat, 1)
		return 1
	case yjShield:
		return 1
	case yjSalvage:
		for _, discarded := range g.TurnDiscards {
			if isEquipKind(discarded.Kind) && slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == discarded.ID }) {
				g.removeDiscard(discarded)
				g.receiveCards(seat, discarded)
				return 0
			}
		}
		g.draw(seat, 1)
	}
	return 0
}

func (g *room) yijiangLookAtDeck(seat int, effect yijiangEffect) {
	var seen []card
	pick := -1
	for range 2 {
		c, ok := g.takeTop()
		if !ok {
			break
		}
		i := len(seen)
		seen = append(seen, c)
		switch effect {
		case yjFindHigh:
			if pick < 0 || cardRank(c) > cardRank(seen[pick]) {
				pick = i
			}
		case yjFindLow:
			if pick < 0 || cardRank(c) < cardRank(seen[pick]) {
				pick = i
			}
		default:
			if pick < 0 && (effect == yjFindBasic && isBasicKind(c.Kind) ||
				effect == yjFindTrick && isTrickKind(c.Kind) ||
				effect == yjFindEquip && isEquipKind(c.Kind) ||
				effect == yjFindRed && g.isRed(seat, c) ||
				effect == yjFindBlack && g.isBlack(seat, c)) {
				pick = i
			}
		}
	}
	if pick >= 0 {
		g.receiveCards(seat, seen[pick])
		seen = slices.Delete(seen, pick, pick+1)
	}
	slices.Reverse(seen)
	g.Deck = append(seen, g.Deck...)
}
