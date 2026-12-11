package server

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

func actionFor(id, choice string, count int, aim string) skillAction {
	info := skillCatalog[id]
	if id == "jiaozhao-use" {
		info = skillCatalog["jiaozhao"]
	}
	if info.Name == "" {
		equipment := cardByID(id)
		info.Name, info.Text = equipment.Name, equipment.Text
	}
	name := info.Name
	switch choice {
	case "", "draw":
	case "hp":
		name += "·失去体力"
	case "max-hp":
		name += "·减少体力上限"
	case "weapon":
		name += "·弃置武器"
	case "mounted":
		name += "·弃置已装备武器"
	case "discard":
		name += "·跳过弃牌"
	case "play":
		name += "·转为决斗"
	case "slash":
		name += "·当杀使用"
	case "dismantlement":
		name += "·当过河拆桥"
	case "indulgence":
		name += "·当乐不思蜀"
	case "supply_shortage":
		name += "·当兵粮寸断"
	case "analeptic":
		name += "·当酒"
	case "heal":
		name += "·令其回复体力"
	case "discard-suit":
		name += "·展示手牌并弃同花色牌"
	case "transfer-damage":
		name += "·令目标受伤并摸牌"
	case "transfer-life":
		name += "·令目标失去体力并获得牌"
	case "iron_chain":
		name += "·切换连环"
	case "skip-judge":
		name += "·跳过判定和摸牌"
	case "skip-play":
		name += "·弃装备并跳过出牌"
	case "skip-discard":
		name += "·翻面并跳过弃牌"
	case "judge-only":
		name += "·跳过判定"
	case "draw-only":
		name += "·只跳过摸牌"
	case "play-only":
		name += "·跳过出牌并可移牌"
	case "discard-only":
		name += "·跳过弃牌"
	case "pick-card":
		name += "·选择一张手牌"
	case "heart", "diamond", "club", "spade":
		name += "·" + suitName(choice)
	case "basic", "trick", "equip", "red", "black":
		name += "·" + map[string]string{"basic": "基本牌", "trick": "锦囊牌", "equip": "装备牌", "red": "红色", "black": "黑色"}[choice]
	default:
		name += "·" + cardByID(choice).Name
	}
	action := skillAction{ID: id, Choice: choice, Name: name, Text: info.Text, Cards: count, Aim: aim}
	switch id {
	case "dimeng", "yijue", "qingjian", "zhiheng", "zhiheng_jie", "kurou", "chuli", "lijian", "qixi", "guose", "duanliang", "wusheng", "mingce", "sanyao", "gongqi":
		action.Equipment = true
	}
	if id == "shensu" && choice == "skip-play" {
		action.Equipment = true
	}
	return action
}

func (g *room) drawSkillActions(seat int) []skillAction {
	actions := make([]skillAction, 0)
	if g.hasSkill(seat, "xuanhuo") && g.hasOtherSeat(seat, func(int) bool { return true }) {
		actions = append(actions, actionFor("xuanhuo", "draw", 0, "other"))
	}
	p := &g.Players[seat]
	if g.hasSkill(seat, "tuxi") && g.DrawCount > 0 {
		action := actionFor("tuxi", "draw", 0, "eligible")
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && len(g.Players[other].Hand) > 0 {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		if len(action.EligibleTargets) > 0 {
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "tuxi_jie") && g.DrawCount > 0 {
		action := actionFor("tuxi_jie", "draw", 0, "eligible")
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && len(g.Players[other].Hand) > 0 {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		if len(action.EligibleTargets) > 0 {
			action.Targets, action.MinTargets = min(len(action.EligibleTargets), g.DrawCount), 1
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "luoyi") {
		actions = append(actions, actionFor("luoyi", "draw", 0, ""))
	}
	if g.hasSkill(seat, "zaiqi") && p.HP < p.MaxHP {
		actions = append(actions, actionFor("zaiqi", "draw", 0, ""))
	}
	if g.hasSkill(seat, "haoshi") {
		actions = append(actions, actionFor("haoshi", "draw", 0, ""))
	}
	if g.hasSkill(seat, "shuangxiong") {
		actions = append(actions, actionFor("shuangxiong", "draw", 0, ""))
	}
	if g.hasSkill(seat, "qiaobian") && len(p.Hand) > 0 {
		take := actionFor("qiaobian", "draw", 1, "eligible")
		take.Name = "巧变·跳过摸牌并取手牌"
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && len(g.Players[other].Hand) > 0 {
				take.EligibleTargets = append(take.EligibleTargets, other)
			}
		}
		if len(take.EligibleTargets) > 0 {
			take.Targets, take.MinTargets = min(2, len(take.EligibleTargets)), 1
			actions = append(actions, take)
		}
		actions = append(actions, actionFor("qiaobian", "draw-only", 1, ""))
	}
	if g.hasSkill(seat, "xunxun") {
		actions = append(actions, actionFor("xunxun", "draw", 0, ""))
	}
	return append(actions, g.packActions(seat, "draw")...)
}

func (g *room) haoshiRecipients(seat int) []int {
	targets := g.livingTargets(func(other int) bool { return other != seat })
	if len(targets) == 0 {
		return nil
	}
	least := len(g.Players[targets[0]].Hand)
	for _, target := range targets[1:] {
		least = min(least, len(g.Players[target].Hand))
	}
	return slices.DeleteFunc(targets, func(target int) bool { return len(g.Players[target].Hand) != least })
}

func init() {
	registerPrompt("haoshi-give", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		target := a.Targets[0]
		for _, c := range a.Cards {
			g.removeCard(a.Seat, c)
		}
		g.receiveCards(target, a.Cards...)
		g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: target, Skill: "haoshi", Count: len(a.Cards)})
		for _, c := range a.Cards {
			g.onCardLost(a.Seat, c)
		}
		g.receivedFrom(target, a.Seat, len(a.Cards))
	}, AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
		for _, target := range spec.Eligible {
			if g.sameTeam(spec.Seat, target) {
				hand := slices.Clone(g.Players[spec.Seat].Hand)
				slices.SortStableFunc(hand, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
				return promptAnswer{Option: spec.Options[0], Cards: hand[:spec.MinCards], Targets: []int{target}}.base(spec), true
			}
		}
		return promptAnswer{}, false
	}})
}

func (g *room) longdanResponseActions(seat int) []skillAction {
	if g.isComputer(seat) {
		return nil
	}
	id := ""
	if g.hasSkill(seat, "longdan") {
		id = "longdan"
	} else if g.hasSkill(seat, "longdan_jie") {
		id = "longdan_jie"
	}
	if id == "" {
		return nil
	}
	choice := ""
	matches := func(card) bool { return false }
	switch g.PendingKind {
	case "strike", "archery":
		choice = "jink"
		matches = func(c card) bool { return isSlashKind(c.Kind) }
	case "savage", "duel", "luanwu", "tiaoxin", "collateral", "blade":
		choice = "slash"
		matches = func(c card) bool { return c.Kind == "jink" }
	default:
		return nil
	}
	allowed := skillCardIDs(g.Players[seat].Hand, func(c card) bool {
		return matches(c) && g.playableAs(seat, c) == choice
	})
	if len(allowed) == 0 {
		return nil
	}
	action := actionFor(id, choice, 1, "")
	action.AllowedCards = allowed
	if choice == "jink" {
		action.Name = "龙胆·杀当闪"
	} else {
		action.Name = "龙胆·闪当杀"
	}
	if g.PendingKind == "luanwu" {
		action.Aim = "eligible"
		action.EligibleTargets = g.chaosTargets(seat)
	}
	return []skillAction{action}
}

func (g *room) modeSkillActions(seat int) []skillAction {
	actions := make([]skillAction, 0)
	if g.Phase != playing {
		return actions
	}
	if g.Pending && g.PendingKind == promptKind {
		return g.promptActions(seat)
	}
	p := &g.Players[seat]
	foes := g.enemies(seat)
	anyFoe := func(pred func(foe int) bool) bool {
		for _, foe := range foes {
			if pred(foe) {
				return true
			}
		}
		return false
	}
	if g.Pending {
		if seat == g.PendingTarget {
			actions = g.yijiang2015Actions(seat, actions)
			actions = g.yijiang2016Actions(seat, actions)
			actions = append(actions, g.packActions(seat, "respond")...)
			actions = append(actions, g.longdanResponseActions(seat)...)
			switch g.PendingKind {
			case "double-sword-invoke":
				return []skillAction{actionFor("double_sword", "", 0, "")}
			case "axe":
				action := actionFor("axe", "", 2, "")
				action.Equipment, action.ExcludedCard = true, p.Weapon.ID
				return []skillAction{action}
			case "ice_sword":
				return []skillAction{actionFor("ice_sword", "", 0, "")}
			case "kylin_bow":
				victim := &g.Players[g.PendingAim]
				for _, horse := range []*card{victim.HorsePlus, victim.HorseMinus} {
					if horse != nil {
						action := actionFor("kylin_bow", horse.Kind, 0, "")
						action.Name = "弃置" + cardByID(horse.Kind).Name
						actions = append(actions, action)
					}
				}
				return actions
			case "strike", "archery":
				weapon := g.Players[g.PendingSource].Weapon
				ignoresArmor := g.PendingKind == "strike" && weapon != nil && weapon.Kind == "qinggang_sword" ||
					g.xianzhenAgainst(g.PendingSource, seat)
				if !g.PendingArmorTried && !ignoresArmor && len(g.Deck)+len(g.Discard) > 0 {
					if p.Armor != nil && p.Armor.Kind == "eight_diagram" {
						actions = append(actions, actionFor("eight_diagram", "", 0, ""))
					} else if p.Armor == nil && g.hasSkill(seat, "bazhen") {
						actions = append(actions, actionFor("bazhen", "", 0, ""))
					}
				}
			case "dying":
				if g.PendingAim == seat {
					for _, id := range []string{"fuli", "niepan"} {
						if g.canUseLimitedRescue(seat, id) {
							actions = append(actions, actionFor(id, "", 0, ""))
						}
					}
				}
				if g.hasSkill(seat, "chunlao") && g.PendingGuard == 0 {
					for _, c := range p.Chun {
						action := actionFor("chunlao", "", 0, "")
						action.Choice = strconv.Itoa(c.ID)
						action.Name = fmt.Sprintf("醇醪·移去%s%s【%s】", suitName(c.suit()), rankName(c.rank()), cardByID(c.Kind).Name)
						actions = append(actions, action)
					}
				}
			case "savage", "duel", "luanwu", "tiaoxin", "collateral", "blade":
				if g.hasSkill(seat, "fuhun") && !p.NoSlash && len(p.Hand) >= 2 {
					a := actionFor("fuhun", "slash", 2, "")
					if targets := g.chaosTargets(seat); g.PendingKind == "luanwu" {
						if len(targets) == 0 {
							break
						}
						a.Aim, a.EligibleTargets = "eligible", targets
					}
					actions = append(actions, a)
				}
			}
		}
		if seat == g.PendingTarget && g.PendingKind == "area-pick" {
			return g.areaPickActions(g.PendingSource, g.PendingAim, g.PendingDeclared)
		}
		if seat == g.PendingTarget && g.PendingKind == "jushou-offer" && g.hasSkill(seat, "jushou") {
			actions = append(actions, actionFor("jushou", "", 0, ""))
		}
		if seat == g.PendingTarget && g.PendingKind == "jushou-pick" {
			actions = append(actions, actionFor("jushou", "pick-card", 1, ""))
		}
		if seat == g.PendingTarget && g.hasSkill(seat, "qiaobian") {
			if len(p.Hand) > 0 {
				switch g.PendingKind {
				case "qiaobian-judge":
					actions = append(actions, actionFor("qiaobian", "judge-only", 1, ""))
				case "qiaobian-play":
					actions = append(actions, actionFor("qiaobian", "play-only", 1, ""))
				case "qiaobian-discard":
					actions = append(actions, actionFor("qiaobian", "discard-only", 1, ""))
				}
			}
			if g.PendingKind == "qiaobian-move" {
				for from := range g.seatCount() {
					if !g.alive(from) {
						continue
					}
					owner := &g.Players[from]
					for _, c := range append(owner.equipment(), owner.Delayed...) {
						kind := c.delayedKind()
						action := actionFor("qiaobian", "", 0, "eligible")
						action.Choice = fmt.Sprintf("move:%d:%d", from, c.ID)
						action.Name = fmt.Sprintf("巧变·移动 %s 的%s", owner.Name, cardByID(kind).Name)
						for to := range g.seatCount() {
							if to == from || !g.alive(to) {
								continue
							}
							receiver := &g.Players[to]
							if slot := receiver.slot(kind); slot != nil {
								if *slot != nil {
									continue
								}
							} else if receiver.hasDelayed(kind) || (g.hasSkill(to, "weimu") && g.isBlack(from, c)) ||
								((kind == "indulgence" || kind == "supply_shortage") && g.hasSkill(to, "qianxun")) {
								continue
							}
							action.EligibleTargets = append(action.EligibleTargets, to)
						}
						if len(action.EligibleTargets) > 0 {
							actions = append(actions, action)
						}
					}
				}
			}
		}
		if seat == g.PendingTarget && g.hasSkill(seat, "shensu") {
			choice, cost := "", 0
			switch g.PendingKind {
			case "shensu-judge":
				choice = "skip-judge"
			case "shensu-play":
				if len(p.equipment()) > 0 || slices.ContainsFunc(p.Hand, func(c card) bool { return isEquipKind(c.Kind) }) {
					choice, cost = "skip-play", 1
				}
			case "shensu-discard":
				choice = "skip-discard"
			}
			if choice != "" {
				action := actionFor("shensu", choice, cost, "eligible")
				for other := range g.seatCount() {
					if other != seat && g.alive(other) && !g.slashProhibited(seat, other) &&
						!(g.hasSkill(other, "kongcheng") && len(g.Players[other].Hand) == 0) {
						action.EligibleTargets = append(action.EligibleTargets, other)
					}
				}
				if len(action.EligibleTargets) > 0 {
					actions = append(actions, action)
				}
			}
		}
		if seat == g.PendingTarget && g.PendingKind == "yijue-heal" && g.hasSkill(seat, "yijue") {
			actions = append(actions, actionFor("yijue", "heal", 0, ""))
		}
		if seat == g.PendingTarget && g.PendingKind == "fanjian" {
			actions = append(actions, actionFor("fanjian", "discard-suit", 0, ""))
		}
		if seat == g.PendingTarget && g.PendingKind == "qingjian" && g.hasSkill(seat, "qingjian") {
			action := actionFor("qingjian", "", 0, "other")
			action.Min, action.Max = 1, len(p.Hand)+len(p.equipment())
			actions = append(actions, action)
		}
		if seat == g.PendingTarget && g.PendingKind == "tianxiang" && g.hasSkill(seat, "tianxiang") {
			actions = append(actions, actionFor("tianxiang", "transfer-damage", 1, "any"), actionFor("tianxiang", "transfer-life", 1, "any"))
		}
		if seat == g.PendingTarget && g.PendingKind == "benghuai" && g.hasSkill(seat, "benghuai") {
			actions = append(actions, actionFor("benghuai", "hp", 0, ""), actionFor("benghuai", "max-hp", 0, ""))
		}
		if seat == g.PendingTarget && (g.PendingKind == "fangzhu" || g.PendingKind == "jieming") && g.hasSkill(seat, g.PendingKind) {
			action := actionFor(g.PendingKind, "", 0, "eligible")
			for other := range g.seatCount() {
				if g.alive(other) && (g.PendingKind == "jieming" || other != seat) {
					action.EligibleTargets = append(action.EligibleTargets, other)
				}
			}
			actions = append(actions, action)
		}
		if seat == g.PendingTarget && g.PendingKind == "quhu-damage" {
			action := actionFor("quhu", "", 0, "eligible")
			action.Choice, action.Name = "damage-target", "驱虎·选择伤害目标"
			challenged := g.PendingSource
			for other := range g.seatCount() {
				if other != challenged && g.alive(other) && g.distance(challenged, other) <= g.attackRange(challenged) {
					action.EligibleTargets = append(action.EligibleTargets, other)
				}
			}
			if len(action.EligibleTargets) > 0 {
				actions = append(actions, action)
			}
		}
		if seat == g.PendingTarget && g.PendingKind == "gongxin" && g.hasSkill(seat, "gongxin") {
			other := g.PendingAim
			for _, c := range g.Players[other].Hand {
				if g.effectiveSuit(other, c) != heart {
					continue
				}
				for _, option := range []struct{ id, label string }{{"discard", "弃置"}, {"top", "置于牌堆顶"}} {
					action := actionFor("gongxin", "", 0, "")
					action.Choice = fmt.Sprintf("%s:%d", option.id, c.ID)
					action.Name = fmt.Sprintf("%s红桃%s「%s」", option.label, rankName(c.rank()), cardByID(c.Kind).Name)
					actions = append(actions, action)
				}
			}
		}
		if seat == g.PendingTarget && g.PendingKind == "liyu-take" && g.hasSkill(seat, "liyu") {
			victim := &g.Players[g.PendingAim]
			if len(victim.Hand) > 0 {
				action := actionFor("liyu", "", 0, "")
				action.Choice, action.Name = "hand", "利驭·获得一张手牌"
				actions = append(actions, action)
			}
			for _, c := range append(victim.equipment(), victim.Delayed...) {
				kind := c.delayedKind()
				action := actionFor("liyu", kind, 0, "")
				action.Name = "利驭·获得" + cardByID(kind).Name
				actions = append(actions, action)
			}
		}
		if seat == g.PendingTarget && g.PendingKind == "liyu-duel" {
			action := actionFor("liyu", "", 0, "eligible")
			action.Choice, action.Name = "duel", "利驭·指定决斗目标"
			for other := range g.seatCount() {
				if other != seat && other != g.PendingSource && g.alive(other) &&
					!(g.hasSkill(other, "kongcheng") && len(g.Players[other].Hand) == 0) {
					action.EligibleTargets = append(action.EligibleTargets, other)
				}
			}
			if len(action.EligibleTargets) > 0 {
				actions = append(actions, action)
			}
		}
		if seat == g.PendingTarget && g.PendingKind == "fenwei" && g.hasSkill(seat, "fenwei") && !slices.Contains(p.LimitedSkills, "fenwei") {
			action := actionFor("fenwei", "", 0, "eligible")
			for _, next := range g.PendingQueue {
				if next.Followup && g.alive(next.Target) {
					action.EligibleTargets = append(action.EligibleTargets, next.Target)
				}
			}
			if len(action.EligibleTargets) > 0 {
				action.Targets, action.MinTargets = len(action.EligibleTargets), 1
				actions = append(actions, action)
			}
		}
		if seat == g.PendingTarget && g.hasSkill(seat, "kanpo") && g.PendingKind == "nullify" &&
			slices.ContainsFunc(p.Hand, func(c card) bool { return g.isBlack(seat, c) && c.Kind != "nullification" }) {
			// 看破已由出牌通道自动视为无懈可击，无需额外按钮。
		}
		return actions
	}
	if seat != g.Turn {
		return actions
	}
	if g.AwaitingDraw {
		return g.drawSkillActions(seat)
	}
	if p.SkipPlay {
		return actions
	}
	used := func(id string) bool { return slices.Contains(p.UsedSkills, id) }
	actions = g.yijiang2013Actions(seat, actions)
	actions = g.yijiang2014Actions(seat, actions)
	actions = g.yijiang2015Actions(seat, actions)
	actions = g.yijiang2016Actions(seat, actions)
	actions = g.yijiang2017Actions(seat, actions)
	actions = append(actions, g.packActions(seat, "play")...)
	add := func(id, choice string, count int, aim string) {
		actions = append(actions, actionFor(id, choice, count, aim))
	}
	if g.hasSkill(seat, "xianzhen") && !used("xianzhen") && len(p.Hand) > 0 {
		action := actionFor("xianzhen", "", 0, "eligible")
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && len(g.Players[other].Hand) > 0 {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		if len(action.EligibleTargets) > 0 {
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "mingce") && !used("mingce") && g.hasOtherSeat(seat, func(int) bool { return true }) &&
		(len(p.equipment()) > 0 || slices.ContainsFunc(p.Hand, func(c card) bool { return isSlashKind(c.Kind) || isEquipKind(c.Kind) })) {
		add("mingce", "", 1, "other")
	}
	if g.hasSkill(seat, "sanyao") && len(p.Hand)+len(p.equipment()) > 0 {
		for _, choice := range []string{"health", "hand"} {
			if used("sanyao:" + choice) {
				continue
			}
			action := actionFor("sanyao", "", 1, "eligible")
			action.Choice, action.Name = choice, "散谣·体力最高"
			if choice == "hand" {
				action.Name = "散谣·手牌最多"
			}
			action.EligibleTargets = g.sanyaoTargets(choice)
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "ganlu") && !used("ganlu") {
		action := actionFor("ganlu", "", 0, "eligible")
		action.Targets = 2
		for first := range g.seatCount() {
			if g.alive(first) && g.hasOtherSeat(first, func(second int) bool { return g.canGanlu(seat, first, second) }) {
				action.EligibleTargets = append(action.EligibleTargets, first)
			}
		}
		if len(action.EligibleTargets) >= 2 {
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "qice") && !used("qice") && len(p.Hand) > 0 &&
		!slices.ContainsFunc(p.Hand, func(c card) bool { return g.qianxiBlocked(seat, c) }) {
		for _, kind := range qiceTricks {
			action := actionFor("qice", kind, 0, "")
			switch kind {
			case "duel", "snatch", "dismantlement", "fire_attack", "collateral", "iron_chain":
				converted := g.qiceCard(seat, kind)
				action.Aim = "eligible"
				for other := range g.seatCount() {
					if target, err := g.cardTarget(seat, converted, other); err == nil && target == other {
						action.EligibleTargets = append(action.EligibleTargets, other)
					}
				}
				if len(action.EligibleTargets) == 0 {
					continue
				}
				if kind == "iron_chain" {
					action.Targets, action.MinTargets = min(2, len(action.EligibleTargets)), 1
				}
				if kind == "collateral" {
					action.Targets = 2
				}
			}
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "anxu") && !used("anxu") {
		action := actionFor("anxu", "", 0, "eligible")
		action.Targets = 2
		for first := range g.seatCount() {
			if first != seat && g.alive(first) && g.hasOtherSeat(first, func(second int) bool {
				return second != seat && len(g.Players[first].Hand) != len(g.Players[second].Hand)
			}) {
				action.EligibleTargets = append(action.EligibleTargets, first)
			}
		}
		if len(action.EligibleTargets) >= 2 {
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "lihuo") && g.canStrike(seat) &&
		slices.ContainsFunc(p.Hand, func(c card) bool { return c.Kind == "slash" && g.canPlay(seat, c) }) {
		action := actionFor("lihuo", "fire_slash", 1, "eligible")
		for other := range g.seatCount() {
			if target, err := g.cardTarget(seat, card{Kind: "fire_slash", Suit: "none"}, other); err == nil && target == other {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		action.Targets, action.MinTargets = min(g.maxSlashTargets(seat, "fire_slash"), len(action.EligibleTargets)), 1
		actions = append(actions, action)
	}
	if g.hasSkill(seat, "gongqi") && !used("gongqi") && len(p.Hand)+len(p.equipment()) > 0 {
		add("gongqi", "", 1, "")
	}
	if g.hasSkill(seat, "jiefan") && !slices.Contains(p.LimitedSkills, "jiefan") {
		add("jiefan", "", 0, "any")
	}
	if battle := g.Hulao; battle != nil && g.alive(seat) {
		if slices.ContainsFunc(p.Hand, func(c card) bool { return cardByID(c.Kind).Type == typeWeapon }) {
			add(hulaoRecast, "", 1, "")
		}
		if seat != battle.bossSeat() && !battle.RallyUsed && len(p.Hand) >= 2 {
			rally := actionFor(hulaoRally, "", 2, "eligible")
			for i := range g.seatCount() {
				if i != battle.bossSeat() && g.Players[i].Dead && g.Players[i].MaxHP > 0 {
					rally.EligibleTargets = append(rally.EligibleTargets, i)
				}
			}
			if len(rally.EligibleTargets) > 0 {
				actions = append(actions, rally)
			}
		}
	}
	gear := p.equipment()
	handAndGear := append(slices.Clone(p.Hand), gear...)
	if g.hasSkill(seat, "yijue") && !used("yijue") && len(handAndGear) > 0 {
		action := actionFor("yijue", "", 1, "eligible")
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && len(g.Players[other].Hand) > 0 {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		if len(action.EligibleTargets) > 0 {
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "qiangxi") && len(p.QiangxiTargets) < 2 {
		action := actionFor("qiangxi", "hp", 0, "eligible")
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && !slices.Contains(p.QiangxiTargets, other) {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		if len(action.EligibleTargets) > 0 {
			actions = append(actions, action)
			if p.Weapon != nil {
				mounted := actionFor("qiangxi", "mounted", 0, action.Aim)
				mounted.EligibleTargets = action.EligibleTargets
				actions = append(actions, mounted)
			}
			if slices.ContainsFunc(p.Hand, func(c card) bool { return cardByID(c.Kind).Type == typeWeapon }) {
				weapon := actionFor("qiangxi", "weapon", 1, action.Aim)
				weapon.EligibleTargets = action.EligibleTargets
				actions = append(actions, weapon)
			}
		}
	}
	if g.hasSkill(seat, "quhu") && !used("quhu") && len(p.Hand) > 0 {
		action := actionFor("quhu", "", 1, "eligible")
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && g.Players[other].HP > p.HP && len(g.Players[other].Hand) > 0 {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		if len(action.EligibleTargets) > 0 {
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "huoji") && p.SelfOnlyTurn != g.TurnNumber+1 &&
		anyFoe(func(foe int) bool { return len(g.Players[foe].Hand) > 0 }) &&
		slices.ContainsFunc(p.Hand, func(c card) bool { return g.isRed(seat, c) }) {
		add("huoji", "", 1, "enemy")
	}
	if g.hasSkill(seat, "lianhuan") && slices.ContainsFunc(p.Hand, func(c card) bool { return g.effectiveSuit(seat, c) == club }) {
		reforge := actionFor("lianhuan", "", 1, "")
		reforge.Name = "连环·重铸"
		actions = append(actions, reforge)
		chain := actionFor("lianhuan", "iron_chain", 1, "eligible")
		for other := range g.seatCount() {
			if g.alive(other) && !g.hasSkill(other, "weimu") {
				chain.EligibleTargets = append(chain.EligibleTargets, other)
			}
		}
		if len(chain.EligibleTargets) > 0 {
			chain.Targets, chain.MinTargets = min(2, len(chain.EligibleTargets)), 1
			actions = append(actions, chain)
		}
	}
	if g.hasSkill(seat, "tianyi") && !used("tianyi") && len(p.Hand) > 0 {
		a := actionFor("tianyi", "", 1, "eligible")
		a.EligibleTargets = g.livingTargets(func(i int) bool { return i != seat && len(g.Players[i].Hand) > 0 })
		if len(a.EligibleTargets) > 0 {
			actions = append(actions, a)
		}
	}
	if g.hasSkill(seat, "luanji") && len(foes) > 0 && g.hasSameSuitPair(seat) {
		add("luanji", "", 2, "enemy")
	}
	if g.hasSkill(seat, "shuangxiong") && p.Shuangxiong && slices.ContainsFunc(p.Hand, func(c card) bool {
		color := "black"
		if g.isRed(seat, c) {
			color = "red"
		}
		return color != p.JudgementColor
	}) {
		add("shuangxiong", "play", 1, "enemy")
	}
	if g.hasSkill(seat, "duanliang") && slices.ContainsFunc(handAndGear, func(c card) bool {
		return g.isBlack(seat, c) && (isBasic(c.Kind) || isEquipKind(c.Kind))
	}) {
		action := actionFor("duanliang", "", 1, "eligible")
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && g.canSupplyShortage(seat, other) {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		if len(action.EligibleTargets) > 0 {
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "jiuchi") && g.wineBlockReason(seat) == "" && slices.ContainsFunc(p.Hand, func(c card) bool { return g.effectiveSuit(seat, c) == spade }) {
		add("jiuchi", "", 1, "")
	}
	if g.hasSkill(seat, "jiushi") && !p.FaceDown && g.wineBlockReason(seat) == "" {
		add("jiushi", "", 0, "")
	}
	if g.hasSkill(seat, "qimou") && !slices.Contains(p.LimitedSkills, "qimou") {
		for lost := 1; lost < p.HP; lost++ {
			add("qimou", strconv.Itoa(lost), 0, "")
		}
	}
	if p.Weapon != nil && p.Weapon.Kind == "fan" && g.canStrike(seat) &&
		slices.ContainsFunc(p.Hand, func(c card) bool { return c.Kind == "slash" }) {
		add("fan", "", 1, "enemy")
	}
	if g.hasSkill(seat, "luanwu") && !slices.Contains(p.LimitedSkills, "luanwu") && len(foes) > 0 {
		add("luanwu", "", 0, "enemy")
	}
	if g.hasSkill(seat, "jixi") && len(p.Fields) > 0 {
		action := actionFor("jixi", "", 0, "eligible")
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && g.canSnatch(seat, other) {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		if len(action.EligibleTargets) > 0 {
			for _, c := range p.Fields {
				action.Choice = strconv.Itoa(c.ID)
				action.Name = fmt.Sprintf("急袭·%s%s田", suitName(c.suit()), rankName(c.rank()))
				actions = append(actions, action)
			}
		}
	}
	if g.hasSkill(seat, "tiaoxin") && !used("tiaoxin") {
		action := actionFor("tiaoxin", "", 0, "eligible")
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && g.distance(other, seat) <= g.attackRange(other) {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		if len(action.EligibleTargets) > 0 {
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "fangquan") && len(p.Hand) > 0 && len(foes) > 0 {
		add("fangquan", "", 1, "other")
	}
	if g.hasSkill(seat, "zhijian") && slices.ContainsFunc(p.Hand, func(c card) bool { return isEquipKind(c.Kind) }) &&
		g.hasOtherSeat(seat, func(other int) bool {
			for _, c := range p.Hand {
				if isEquipKind(c.Kind) && !g.Players[other].hasEquip(c.Kind) {
					return true
				}
			}
			return false
		}) {
		add("zhijian", "", 1, "other")
	}
	if g.hasSkill(seat, "rende") && len(p.Hand) > 0 && g.hasOtherSeat(seat, func(int) bool { return true }) {
		action := actionFor("rende", "", 0, "other")
		action.Min, action.Max = 1, len(p.Hand)
		actions = append(actions, action)
	}
	if g.hasSkill(seat, "dimeng") && !used("dimeng") {
		others := make([]int, 0, seatLimit-1)
		for i := range g.seatCount() {
			if i != seat && g.alive(i) {
				others = append(others, i)
			}
		}
		costLimit := len(p.Hand) + len(p.equipment())
		possible := false
		for i, first := range others {
			for _, second := range others[i+1:] {
				difference := len(g.Players[first].Hand) - len(g.Players[second].Hand)
				if difference < 0 {
					difference = -difference
				}
				possible = possible || difference <= costLimit
			}
		}
		if possible {
			action := actionFor("dimeng", "", 0, "other")
			action.Min, action.Max, action.Targets = 0, costLimit, 2
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "zhiheng") && len(handAndGear) > 0 && !used("zhiheng") {
		action := actionFor("zhiheng", "", 0, "")
		action.Min, action.Max = 1, len(handAndGear)
		actions = append(actions, action)
	}
	if g.hasSkill(seat, "zhiheng_jie") && len(handAndGear) > 0 && !used("zhiheng_jie") {
		action := actionFor("zhiheng_jie", "", 0, "")
		action.Min, action.Max = 1, len(handAndGear)
		actions = append(actions, action)
	}
	if g.hasSkill(seat, "shizhan") && p.ShizhanUsed < 2 && g.hasOtherSeat(seat, func(other int) bool { return g.alive(other) }) {
		add("shizhan", "", 0, "other")
	}
	if g.hasSkill(seat, "paiyi") && len(p.Fields) > 0 && !used("paiyi") {
		action := actionFor("paiyi", "", 0, "eligible")
		for other := range g.seatCount() {
			if g.alive(other) {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		actions = append(actions, action)
	}
	if g.hasSkill(seat, "kurou") && !used("kurou") && len(handAndGear) > 0 {
		add("kurou", "", 1, "")
	}
	if g.hasSkill(seat, "fanjian") && !used("fanjian") && len(p.Hand) > 0 && g.hasOtherSeat(seat, func(int) bool { return true }) {
		seen := map[string]bool{}
		for _, c := range p.Hand {
			suit := g.effectiveSuit(seat, c)
			if seen[suit] {
				continue
			}
			seen[suit] = true
			add("fanjian", suit, 1, "any")
		}
	}
	if g.hasSkill(seat, "lijian") && !used("lijian") && len(handAndGear) > 0 {
		action := actionFor("lijian", "", 1, "eligible")
		action.Targets = 2
		for i := range g.seatCount() {
			if i == seat || !g.alive(i) {
				continue
			}
			if role := g.effectiveRole(i); role != nil && role.Gender == "male" {
				action.EligibleTargets = append(action.EligibleTargets, i)
			}
		}
		if len(action.EligibleTargets) >= 2 {
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "jieyin") && !used("jieyin") && len(p.Hand) >= 2 {
		action := actionFor("jieyin", "", 2, "eligible")
		for i := range g.seatCount() {
			if i == seat || !g.alive(i) || g.Players[i].HP >= g.Players[i].MaxHP {
				continue
			}
			if role := g.effectiveRole(i); role != nil && role.Gender == "male" {
				action.EligibleTargets = append(action.EligibleTargets, i)
			}
		}
		if len(action.EligibleTargets) > 0 {
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "chuli") && !used("chuli") && len(handAndGear) > 0 {
		action := actionFor("chuli", "", 1, "eligible")
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && len(g.Players[other].Hand)+len(g.Players[other].equipment()) > 0 {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		if len(action.EligibleTargets) > 0 {
			action.Targets, action.MinTargets = len(action.EligibleTargets), 1
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "gongxin") && !used("gongxin") {
		action := actionFor("gongxin", "", 0, "eligible")
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && len(g.Players[other].Hand) > 0 {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		if len(action.EligibleTargets) > 0 {
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "qixi") && slices.ContainsFunc(handAndGear, func(c card) bool { return g.isBlack(seat, c) }) {
		action := actionFor("qixi", "dismantlement", 1, "eligible")
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && g.canDismantle(seat, other) && !g.hasSkill(other, "weimu") {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		if len(action.EligibleTargets) > 0 {
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "guose") && slices.ContainsFunc(handAndGear, func(c card) bool { return g.effectiveSuit(seat, c) == diamond }) {
		action := actionFor("guose", "indulgence", 1, "eligible")
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && g.canIndulge(seat, other) {
				action.EligibleTargets = append(action.EligibleTargets, other)
			}
		}
		if len(action.EligibleTargets) > 0 {
			actions = append(actions, action)
		}
	}
	if g.hasSkill(seat, "wusheng") {
		targets := make(map[int]bool)
		allowed := skillCardIDs(handAndGear, func(c card) bool {
			if !g.isRed(seat, c) || g.qianxiBlocked(seat, c) {
				return false
			}
			used := c
			used.Kind, used.OriginalKind, used.ConvertedBy = "slash", c.Kind, "wusheng"
			valid := false
			for i := range g.seatCount() {
				if target, err := g.cardTarget(seat, used, i); err == nil && target == i {
					targets[i], valid = true, true
				}
			}
			return valid
		})
		if len(allowed) > 0 {
			a := actionFor("wusheng", "slash", 1, "eligible")
			a.AllowedCards = allowed
			a.EligibleTargets = g.livingTargets(func(i int) bool { return targets[i] })
			actions = append(actions, a)
		}
	}
	if g.hasSkill(seat, "longdan") && g.canStrike(seat) && g.aiAttackTarget(seat) >= 0 &&
		slices.ContainsFunc(p.Hand, func(c card) bool { return c.Kind == "jink" }) {
		add("longdan", "slash", 1, "enemy")
	}
	if p.Weapon != nil && p.Weapon.Kind == "spear" && g.canStrike(seat) && g.aiAttackTarget(seat) >= 0 && len(p.Hand) >= 2 {
		action := actionFor("spear", "slash", 2, "enemy")
		action.Name = "丈八蛇矛·两张手牌当杀"
		actions = append(actions, action)
	}
	if g.hasSkill(seat, "guhuo") && len(p.Hand) > 0 {
		if g.canStrike(seat) && g.aiAttackTarget(seat) >= 0 {
			add("guhuo", "slash", 1, "enemy")
		}
		if p.HP < p.MaxHP {
			add("guhuo", "peach", 1, "")
		}
		add("guhuo", "ex_nihilo", 1, "")
		if anyFoe(func(foe int) bool {
			return len(g.Players[foe].Hand)+len(g.Players[foe].equipment()) > 0 && !g.hasSkill(foe, "qianxun")
		}) {
			add("guhuo", "snatch", 1, "enemy")
		}
		if anyFoe(func(foe int) bool { return len(g.Players[foe].Hand) > 0 }) {
			add("guhuo", "duel", 1, "enemy")
		}
	}
	return actions
}

func (g *room) hasOtherSeat(seat int, pred func(other int) bool) bool {
	for i := range g.seatCount() {
		if i != seat && g.alive(i) && pred(i) {
			return true
		}
	}
	return false
}

func (g *room) hasSameSuitPair(seat int) bool {
	p := &g.Players[seat]
	for i, a := range p.Hand {
		for _, b := range p.Hand[i+1:] {
			if g.effectiveSuit(seat, a) == g.effectiveSuit(seat, b) {
				return true
			}
		}
	}
	return false
}

func (g *room) validSkillCards(seat int, action skillAction, ids []int) ([]card, bool) {
	if action.Max > 0 {
		if len(ids) < action.Min || len(ids) > action.Max {
			return nil, false
		}
	} else if len(ids) != action.Cards {
		return nil, false
	}
	p := &g.Players[seat]
	selected := make([]card, 0, len(ids))
	available := p.Hand
	if action.Equipment {
		available = append(slices.Clone(p.Hand), p.equipment()...)
	}
	// 潜袭禁止用牌或打出牌，交给别人、弃置或重铸时仍可选择这张牌。
	usesSelected := false
	switch action.ID {
	case "qixi", "guose", "duanliang", "wusheng", "longdan", "spear", "fan", "luanji", "shuangxiong",
		"jiuchi", "guhuo", "huoji", "lihuo", "fuhun", "huomo", "taoluan", "jiaozhao-use",
		"changbiao_jie", "duanliang_jie", "shuangxiong_jie", "fuhun_jie", "luanji_jie", "huoji_jie":
		usesSelected = true
	case "lianhuan", "lianhuan_jie":
		usesSelected = action.Choice == "iron_chain"
	case "guose_jie":
		usesSelected = action.Choice == "放置"
	}
	for _, id := range ids {
		if id == action.ExcludedCard || action.AllowedCards != nil && !slices.Contains(action.AllowedCards, id) ||
			slices.ContainsFunc(selected, func(c card) bool { return c.ID == id }) {
			return nil, false
		}
		index := slices.IndexFunc(available, func(c card) bool { return c.ID == id })
		if index < 0 || usesSelected &&
			(g.qianxiBlocked(seat, available[index]) || g.fuhunJieBlocked(seat, available[index])) {
			return nil, false
		}
		selected = append(selected, available[index])
	}
	valid := true
	if len(selected) > 0 {
		c := selected[0]
		switch action.ID {
		case "duanliang":
			valid = g.isBlack(seat, c) && (isBasic(c.Kind) || isEquipKind(c.Kind))
		case "huoji":
			valid = g.isRed(seat, c)
		case "lianhuan":
			valid = g.effectiveSuit(seat, c) == club
		case "fan", "lihuo":
			valid = c.Kind == "slash"
		case "shensu":
			valid = isEquipKind(c.Kind)
		case "tianxiang":
			valid = g.effectiveSuit(seat, c) == heart
		case "jiuchi":
			valid = g.effectiveSuit(seat, c) == spade
		case "shuangxiong":
			if action.Choice == "play" {
				color := "black"
				if g.isRed(seat, c) {
					color = "red"
				}
				valid = color != p.JudgementColor
			}
		case "qiangxi":
			valid = action.Choice != "weapon" || cardByID(c.Kind).Type == typeWeapon
		case hulaoRecast:
			valid = cardByID(c.Kind).Type == typeWeapon
		case "zhijian":
			valid = isEquipKind(c.Kind)
		case "mingce":
			valid = isSlashKind(c.Kind) || isEquipKind(c.Kind)
		case "mieji":
			valid = g.isBlack(seat, c) && cardType(c.Kind) == "trick"
		case "qixi", "guose":
			// 颜色与花色在下文单独校验
		case "wusheng":
			valid = g.isRed(seat, c)
		case "longdan":
			if action.Choice == "jink" {
				valid = isSlashKind(c.Kind)
			} else {
				valid = c.Kind == "jink"
			}
		case "longdan_jie":
			switch action.Choice {
			case "jink":
				valid = isSlashKind(c.Kind)
			case "slash":
				valid = c.Kind == "jink"
			}
		case "fanjian":
			valid = g.effectiveSuit(seat, c) == action.Choice
		}
	}
	if action.ID == "luanji" && len(selected) == 2 {
		valid = g.effectiveSuit(seat, selected[0]) == g.effectiveSuit(seat, selected[1])
	}
	if action.ID == "qixi" && len(selected) == 1 {
		valid = g.isBlack(seat, selected[0])
	}
	if action.ID == "guose" && len(selected) == 1 {
		valid = g.effectiveSuit(seat, selected[0]) == diamond
	}
	if action.ID == "jieyin" && len(selected) == 2 {
		valid = true
	}
	return selected, valid
}

func (g *room) takeSkillCards(seat int, selected []card, asUse ...bool) {
	p := &g.Players[seat]
	handLost := 0
	discard := len(asUse) == 0 || !asUse[0]
	if discard && len(selected) > 0 {
		g.recordCombat(combatEvent{Type: "discard", Source: seat, Target: seat}, selected...)
	}
	for _, c := range selected {
		if index := slices.IndexFunc(p.Hand, func(candidate card) bool { return candidate.ID == c.ID }); index >= 0 {
			p.Hand = slices.Delete(p.Hand, index, index+1)
			handLost++
		} else {
			g.takeSlot(seat, c)
		}
		if discard {
			g.discardPublic(c)
		} else {
			g.putInDiscard(c)
		}
		g.onCardLost(seat, c)
	}
	if handLost > 0 {
		g.afterHandLost(seat, handLost)
	}
	if discard {
		g.noteDiscarded(seat, selected...)
	}
}

func (g *room) useSkill(seat int, action move) error {
	if action.Skill == "area-pick" {
		return g.pickAreaCard(seat, action.Choice)
	}
	if action.Skill == promptKind {
		return g.answerPrompt(seat, action)
	}
	var selectedAction *skillAction
	for _, candidate := range g.skillActions(seat) {
		if candidate.ID == action.Skill && (candidate.Choice == action.Choice || (candidate.ID == "jixi" && action.Choice == "")) {
			selectedAction = &candidate
			break
		}
	}
	if selectedAction == nil {
		return requestError{http.StatusConflict, "当前不能发动此技能"}
	}
	id, choice := selectedAction.ID, selectedAction.Choice
	if handled, err := g.useKingdomWarAction(seat, action, *selectedAction); handled {
		return err
	}
	if g.Pending && (id == "longdan" || id == "longdan_jie") {
		selected, valid := g.validSkillCards(seat, *selectedAction, action.CardIDs)
		if !valid {
			return requestError{http.StatusBadRequest, "所选牌不符合技能要求"}
		}
		if g.PendingKind == "luanwu" && !slices.Contains(selectedAction.EligibleTargets, action.Target) {
			return requestError{http.StatusBadRequest, "请选择合法的杀目标"}
		}
		action.Action = "play"
		action.CardID = selected[0].ID
		return g.applyPending(seat, action)
	}
	if skill := packSkills[id]; skill != nil && skill.Use != nil {
		return g.usePackSkill(seat, skill, action, *selectedAction)
	}
	if g.Turn == seat && g.Players[seat].QiaoshuoLost {
		switch id {
		case "qice", "qixi", "guose", "lianhuan", "huoji", "luanji", "jixi", "duanliang", "guhuo", "shuangxiong":
			return promptError("本回合因「巧说」不能使用锦囊牌")
		}
	}
	if id == "qice" {
		if len(action.CardIDs) > 0 {
			return promptError("「奇策」自动使用全部手牌")
		}
		converted := g.qiceCard(seat, choice)
		if choice == "collateral" && len(action.Targets) != 2 {
			return promptError("请选择持刀者和被攻击者")
		}
		if selectedAction.Aim != "" && len(action.Targets) == 0 && !slices.Contains(selectedAction.EligibleTargets, action.Target) {
			return promptError("请选择合法的锦囊目标")
		}
		return g.playEffectiveCard(seat, action, converted, *converted.Material)
	}
	if id == "zhanjue" {
		converted := g.qiceCard(seat, "duel")
		converted.ConvertedBy, converted.Caster = id, seat+1
		return g.playEffectiveCard(seat, action, converted, *converted.Material)
	}
	if id == "luanji" && g.ThreeVThree != nil && action.Direction != "" && action.Direction != "clockwise" && action.Direction != "counterclockwise" {
		return requestError{http.StatusBadRequest, "请选择有效的结算方向"}
	}
	target := seat
	var targets []int
	if selectedAction.Targets > 0 {
		minTargets := selectedAction.Targets
		if selectedAction.MinTargets > 0 {
			minTargets = selectedAction.MinTargets
		}
		if len(action.Targets) == 0 && id == "qiaobian" && choice == "draw" {
			chosen := action.Target
			if chosen == seat {
				chosen = g.aiSkillTarget(seat, *selectedAction)
			}
			action.Targets = []int{chosen}
		}
		if len(action.Targets) < minTargets || len(action.Targets) > selectedAction.Targets {
			return requestError{http.StatusBadRequest, "请选择正确数量的目标"}
		}
		for i, candidate := range action.Targets {
			if i == 1 && choice == "collateral" && (id == "taoluan" || id == "jiaozhao-use") {
				if !slices.Contains(g.collateralVictims(targets[0]), candidate) {
					return promptError("请选择被借刀者攻击范围内的角色")
				}
				targets = append(targets, candidate)
				continue
			}
			if slices.Contains(targets, candidate) ||
				(len(selectedAction.EligibleTargets) > 0 && !slices.Contains(selectedAction.EligibleTargets, candidate)) ||
				(len(selectedAction.EligibleTargets) == 0 && (candidate == seat || !g.alive(candidate))) {
				return requestError{http.StatusBadRequest, "请选择不同且合法的目标"}
			}
			targets = append(targets, candidate)
		}
		target = targets[0]
		if id == "lijian" && g.hasSkill(targets[1], "kongcheng") && len(g.Players[targets[1]].Hand) == 0 {
			return requestError{http.StatusConflict, "空城角色不能成为决斗的目标"}
		}
		if id == "chuli" {
			factions := map[string]bool{}
			for _, other := range targets {
				role := g.effectiveRole(other)
				if role == nil || factions[role.Kingdom] {
					return requestError{http.StatusBadRequest, "除疠目标的势力须各不相同"}
				}
				factions[role.Kingdom] = true
			}
		}
	} else {
		switch selectedAction.Aim {
		case "enemy":
			resolved, err := g.targetEnemy(seat, action.Target)
			if err != nil {
				return err
			}
			target = resolved
		case "other":
			resolved, err := g.targetOther(seat, action.Target)
			if err != nil {
				return err
			}
			target = resolved
		case "male":
			resolved, err := g.targetMale(seat, action.Target)
			if err != nil {
				return err
			}
			target = resolved
		case "any":
			resolved, err := g.targetAny(seat, action.Target)
			if err != nil {
				return err
			}
			target = resolved
		case "eligible":
			if id == "tuxi" && action.Target == seat {
				action.Target = g.aiSkillTarget(seat, *selectedAction)
			}
			if !slices.Contains(selectedAction.EligibleTargets, action.Target) {
				return requestError{http.StatusBadRequest, "所选角色不满足技能条件"}
			}
			target = action.Target
		}
	}
	selected, valid := g.validSkillCards(seat, *selectedAction, action.CardIDs)
	if !valid {
		return requestError{http.StatusBadRequest, "所选牌不符合技能要求"}
	}
	if id == "xiansi-slash" {
		g.yijiang2013Active(seat, target, id, selected)
		return nil
	}
	if id == "huoji" {
		converted := selected[0]
		converted.Kind, converted.OriginalKind, converted.ConvertedBy, converted.Material = "fire_attack", selected[0].Kind, id, &selected
		action.Target = target
		return g.playEffectiveCard(seat, action, converted, selected)
	}
	if id == "ganlu" && !g.canGanlu(seat, targets[0], targets[1]) {
		return promptError("所选角色装备数量之差须不超过你已损失的体力，且不能同时没有装备")
	}
	if id == "anxu" && len(g.Players[targets[0]].Hand) == len(g.Players[targets[1]].Hand) {
		return promptError("「安恤」的两名目标须拥有不同数量的手牌")
	}
	if id == "lihuo" {
		converted := selected[0]
		converted.OriginalKind, converted.Kind, converted.ConvertedBy = converted.Kind, "fire_slash", id
		return g.playEffectiveCard(seat, action, converted, selected)
	}
	if id == "fuhun" {
		c := card{Kind: "slash", ConvertedBy: "fuhun", Material: &selected}
		if g.colorOf(seat, selected[0]) == g.colorOf(seat, selected[1]) {
			c.Suit = g.colorOf(seat, selected[0])
		}
		if g.Pending {
			action.Target = target
			g.announceSkill(seat, id)
			for _, paid := range selected {
				g.removeCard(seat, paid)
			}
			g.discardPublic(selected...)
			return g.resolveSkillSlashResponse(seat, action, c, selected...)
		}
		return g.playEffectiveCard(seat, action, c, selected)
	}
	if id == "huomo" {
		c := card{Kind: choice, ConvertedBy: id}
		if !g.Pending {
			return g.playEffectiveCard(seat, action, c, selected)
		}
		g.removeCard(seat, selected[0])
		g.Deck = append(g.Deck, selected[0])
		g.onCardLost(seat, selected[0])
		action.Target = target
		return g.resolveDeclaredResponse(seat, action, c)
	}
	if id == "taoluan" || id == "jiaozhao-use" {
		c := selected[0]
		c.Kind, c.ConvertedBy, c.Material = choice, id, &selected
		if id == "jiaozhao-use" {
			c.ConvertedBy = "jiaozhao"
		}
		if !g.Pending {
			return g.playEffectiveCard(seat, action, c, selected)
		}
		g.removeCard(seat, selected[0])
		g.discardPublic(selected...)
		g.onCardLost(seat, selected[0])
		if id == "taoluan" {
			g.queueTaoluan(seat, choice)
		}
		action.Target = target
		return g.resolveDeclaredResponse(seat, action, c, selected...)
	}
	if id == "dimeng" {
		difference := len(g.Players[targets[0]].Hand) - len(g.Players[targets[1]].Hand)
		if difference < 0 {
			difference = -difference
		}
		if len(selected) != difference {
			return requestError{http.StatusBadRequest, "缔盟弃牌数须等于两名角色的手牌数差"}
		}
	}
	p := &g.Players[seat]
	if id == "duanliang" && !g.canSupplyShortage(seat, target) {
		return requestError{http.StatusConflict, "该目标不能成为兵粮寸断的目标"}
	}
	if id == "wusheng" {
		conversion := selected[0]
		conversion.Kind, conversion.OriginalKind, conversion.ConvertedBy = "slash", selected[0].Kind, id
		resolved, err := g.cardTarget(seat, conversion, target)
		if err != nil || resolved != target {
			return promptError("该角色不能成为所选武圣杀的目标")
		}
	}
	if id == "longdan" || id == "spear" {
		if p.NoSlash {
			return requestError{http.StatusConflict, "本回合不能使用或打出【杀】"}
		}
		ignoreRange := p.TianyiWon || p.SlashNoDistance || (len(selected) > 0 && (id == "wusheng" && g.effectiveSuit(seat, selected[0]) == diamond ||
			p.Zhaxiang && g.hasSkill(seat, "zhaxiang") && g.isRed(seat, selected[0])))
		if inRange, ruled := g.packSlashRange(seat, selected[0], target); !ignoreRange && (!ruled && g.distance(seat, target) > g.attackRange(seat) || ruled && !inRange) {
			return requestError{http.StatusConflict, "目标不在攻击范围内"}
		}
		if g.slashProhibited(seat, target) || (g.hasSkill(target, "kongcheng") && len(g.Players[target].Hand) == 0) {
			return requestError{http.StatusConflict, "该角色不能成为此杀的目标"}
		}
	}
	if choice == "draw" {
		g.AwaitingDraw = false
		drawing := g.DrawingSeat
		g.DrawingSeat = seat + 1
		defer func() { g.DrawingSeat = drawing }()
	}
	hadHandCards := len(p.Hand) > 0
	event := combatEvent{Source: seat, Target: target, Targets: targets, Skill: id}
	switch id {
	case hulaoRecast:
		event.Type, event.Card, event.Count, event.Detail = "discard", selected[0].Kind, 1, "重铸"
	case "double_sword", "ice_sword", "kylin_bow":
		event.Type, event.Target = "effect", g.PendingAim
	case "eight_diagram", "bazhen":
		event.Type = "effect"
	case "shensu", "wusheng", "longdan", "spear":
		event.Card = "slash"
	case "fan":
		event.Card = "fire_slash"
	case "zhijian":
		event.Card = selected[0].Kind
	case "jushou":
		if choice == "pick-card" && isEquipKind(selected[0].Kind) {
			event.Card = selected[0].Kind
		}
	case "guhuo":
		event.Type, event.Card = "declare", choice
	case "fenwei":
		event.Type, event.Card = "blocked", g.PendingDeclared
	case "qixi":
		event.Card = "dismantlement"
	case "guose":
		event.Card = "indulgence"
	case "duanliang":
		event.Card = "supply_shortage"
	case "jixi":
		event.Card = "snatch"
	case "lianhuan":
		if choice == "iron_chain" {
			event.Type, event.Card = "area", "iron_chain"
		} else {
			event.Type, event.Detail = "discard", "重铸"
		}
	case "luanji":
		event.Type, event.Card = "area", "archery_attack"
		event.Targets = g.areaVictims(seat, event.Card, g.isBlack(seat, selected[0]), action.Direction == "clockwise")
	case "luanwu":
		for i := range g.seatCount() {
			if i != seat && g.alive(i) {
				event.Targets = append(event.Targets, i)
			}
		}
	case "shuangxiong":
		if choice == "play" {
			event.Card = "duel"
		}
	case "rende", "qingjian":
		event.Type, event.Count = "give", len(selected)
	}
	g.announceSkill(seat, id)
	if event.Type == "discard" {
		g.recordCombat(event, selected...)
	} else if id == "jiuchi" {
		display := event
		display.Card = "analeptic"
		g.recordCombat(display, selected[0])
	} else if event.Card != "" && event.Type != "declare" && event.Type != "blocked" {
		switch {
		case id == "jixi":
			field := slices.IndexFunc(p.Fields, func(c card) bool { return strconv.Itoa(c.ID) == choice })
			g.recordCombat(event, p.Fields[field])
		case len(selected) > 0 && id != "shensu":
			g.recordCombat(event, selected...)
		default:
			event.Suit = "none"
			g.recordCombat(event)
		}
	} else if id != "axe" {
		g.recordCombat(event)
	}
	switch id {
	case "quhu", "tianyi", "qiangxi", "rende", "fanjian", "qingjian", "tianxiang", "mingce", "sanyao", "mieji", "wurong", "yanyu", "jiaozhao", "zhongjian", "wengua":
	default:
		asUse := slices.Contains([]string{"qixi", "guose", "duanliang", "wusheng", "longdan", "spear", "fan", "luanji", "shuangxiong", "jiuchi", "lianhuan", "guhuo", hulaoRecast, "zhijian"}, id)
		g.takeSkillCards(seat, selected, asUse)
		if event.Type == "discard" && slices.ContainsFunc(g.Discard, func(c card) bool { return c.ID == selected[0].ID }) {
			g.rememberPublicDiscards(selected[0])
		}
		if asUse && len(selected) > 0 && event.Card != "" {
			c := selected[0]
			c.Kind = event.Card
			g.noteUsedCard(seat, c)
		}
	}
	markUsed := func() { p.UsedSkills = append(p.UsedSkills, id) }
	oncePerPhase := map[string]bool{
		"quhu": true, "tianyi": true, "tiaoxin": true,
		"zhiheng": true, "zhiheng_jie": true, "kurou": true, "lijian": true,
		"jieyin": true, "chuli": true, "dimeng": true, "paiyi": true,
		"xianzhen": true, "mingce": true, "ganlu": true, "anxu": true, "gongqi": true,
	}
	if oncePerPhase[id] {
		markUsed()
	}
	if event.Type != "discard" && event.Type != "declare" &&
		(event.Card == "" || event.Type != "" && event.Type != "area") {
		name := skillCatalog[id].Name
		if name == "" {
			name = cardByID(id).Name
		}
		g.record(p.battleLogName() + " 发动「" + name + "」")
	}

	switch id {
	case "xuanhuo":
		g.draw(target, 2)
		g.PendingQueue = append([]pendingState{{Kind: "resume-play", Target: seat}}, g.PendingQueue...)
		candidates := g.collateralVictims(target)
		if len(candidates) == 0 {
			g.startXuanhuoTake(seat, target, 0)
		} else {
			g.askPrompt(promptSpec{Key: "xuanhuo-aim", Name: "眩惑", Text: "为摸牌角色指定一名合法的杀目标", Seat: seat,
				Source: seat, Aim: target, Eligible: candidates, MinTargets: 1, MaxTargets: 1})
		}
	case "junxing", "danshou", "mieji", "fencheng":
		g.yijiang2013Active(seat, target, id, selected)
	case "shenxing", "pindi", "xianzhou":
		g.yijiang2014Active(seat, target, id, choice, selected)
	case "mingjian", "wurong", "yanzhu", "anguo", "huaiyi", "yanyu", "shifei":
		g.yijiang2015Active(seat, target, id, selected)
	case "jiaozhao", "duliang", "kuangbi", "zhige", "jishe", "jiyu":
		g.yijiang2016Active(seat, target, id, selected)
	case "zhongjian", "wengua":
		g.yijiang2017Active(seat, target, id, selected)
	case "xianzhen":
		g.startPindian(id, seat, target)
	case "mingce":
		c := selected[0]
		g.removeCard(seat, c)
		g.receiveCards(target, c)
		g.onCardLost(seat, c)
		g.recordCombat(combatEvent{Type: "give", Source: seat, Target: target, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: id, Count: 1})
		candidates := g.collateralVictims(target)
		if len(candidates) == 0 || g.Players[target].NoSlash {
			g.draw(target, 1)
		} else {
			g.askPrompt(promptSpec{Key: "mingce-aim", Name: "明策", Text: "为收到牌的角色指定一名可使用【杀】的目标",
				Seat: seat, Source: seat, Aim: target, MinTargets: 1, MaxTargets: 1, Eligible: candidates})
		}
	case "sanyao":
		p.UsedSkills = append(p.UsedSkills, "sanyao:"+choice)
		g.takeSkillCards(seat, selected)
		g.LastDamageCard, g.LastSlashCard = nil, nil
		g.damage(seat, target, 1, "skill")
	case "ganlu":
		first, second := &g.Players[targets[0]], &g.Players[targets[1]]
		a, b := first.equipment(), second.equipment()
		first.Weapon, second.Weapon = second.Weapon, first.Weapon
		first.Armor, second.Armor = second.Armor, first.Armor
		first.HorsePlus, second.HorsePlus = second.HorsePlus, first.HorsePlus
		first.HorseMinus, second.HorseMinus = second.HorseMinus, first.HorseMinus
		for i, gear := range [][]card{a, b} {
			for _, c := range gear {
				g.equipmentLost(targets[i])
				if c.Kind == "silver_lion" {
					g.heal(targets[i], 1)
				}
				g.onCardLost(targets[i], c)
			}
		}
		g.record(fmt.Sprintf("「甘露」：%s 与 %s 交换装备区里的牌", first.battleLogName(), second.battleLogName()))
	case "anxu":
		receiver, giver := targets[0], targets[1]
		if len(g.Players[receiver].Hand) > len(g.Players[giver].Hand) {
			receiver, giver = giver, receiver
		}
		g.setPending(pendingState{Kind: "area-pick", Source: seat, Target: receiver, Aim: giver,
			Declared: id, AreaSeed: rand.Uint64()})
	case "fuli":
		p.LimitedSkills = append(p.LimitedSkills, id)
		g.heal(seat, g.kingdomCount()-p.HP)
		g.flip(seat)
		g.record(fmt.Sprintf("「伏枥」：%s 回复至 %d 点体力并翻面", p.battleLogName(), p.HP))
		g.finishDyingRescue(seat)
	case "niepan":
		g.rescueNiepan(seat, id, "")
	case "chunlao":
		index := slices.IndexFunc(p.Chun, func(c card) bool { return strconv.Itoa(c.ID) == choice })
		c := p.Chun[index]
		p.Chun = slices.Delete(p.Chun, index, index+1)
		g.discardPublic(c)
		dying := g.PendingAim
		g.PendingGuard = 1
		g.recordCombat(combatEvent{Source: dying, Target: dying, Card: "analeptic", Suit: "none", Skill: id, Response: true})
		g.record(fmt.Sprintf("%s 移去一张「醇」，令 %s 视为使用【酒】", p.battleLogName(), g.battleLogName(dying)))
		g.heal(dying, 1)
		g.finishDyingRescue(dying)
	case "gongqi":
		p.GongqiTurn = g.TurnNumber + 1
		if isEquipKind(selected[0].Kind) {
			var candidates []int
			for other := range g.seatCount() {
				if other != seat && g.alive(other) && len(g.Players[other].Hand)+len(g.Players[other].equipment()) > 0 {
					candidates = append(candidates, other)
				}
			}
			if len(candidates) > 0 {
				g.askPrompt(promptSpec{Key: "gongqi-discard", Name: "弓骑", Seat: seat, Source: seat,
					Text: "可选择一名其他角色并弃置其一张牌", Skip: true, Eligible: candidates, MinTargets: 1, MaxTargets: 1})
			}
		}
	case "jiefan":
		p.LimitedSkills = append(p.LimitedSkills, id)
		g.offerJiefan(seat, target)
	case "double_sword":
		aim, damage := g.PendingAim, g.PendingDamage
		if len(g.Players[aim].Hand) > 0 {
			resume := pendingState{Kind: "attack", Source: seat, Target: aim, Aim: aim, Damage: damage}
			g.PendingQueue = append([]pendingState{resume}, g.PendingQueue...)
			g.setPending(pendingState{Kind: "double_sword", Source: seat, Target: aim, Aim: aim})
			break
		}
		g.draw(seat, 1)
		g.Pending = false
		g.resolveAttack(seat, aim, damage)
		if !g.Pending {
			g.advancePending()
		}
	case "eight_diagram", "bazhen":
		g.PendingArmorTried = true
		if judged, ok := g.judge(seat, "red"); ok {
			red := g.isRed(seat, judged)
			g.finishJudge(seat, judged)
			if red {
				g.record(p.battleLogName() + " 的红色判定视为打出闪")
				against := "slash"
				if g.PendingKind == "archery" {
					against = "archery_attack"
				}
				g.recordCombat(combatEvent{Source: seat, Target: g.PendingSource, Card: "jink", Suit: "none", Against: against, Skill: id, Response: true})
				g.finishDodge(seat)
			}
		}
	case "axe":
		g.Pending = false
		g.damage(seat, g.PendingAim, g.PendingDamage, "strike")
	case "ice_sword":
		g.LastDamageCard, g.LastSlashCard = nil, nil
		aim := g.PendingAim
		for range 2 {
			g.randomDiscard(seat, aim)
		}
		g.record("「寒冰剑」防止了此杀的伤害")
		g.advancePending()
	case "kylin_bow":
		aim, damage, declared := g.PendingAim, g.PendingDamage, g.PendingDeclared
		horse := *g.Players[aim].slot(choice)
		g.takeSlot(aim, *horse)
		g.discardCards(seat, aim, *horse)
		g.onCardLost(aim, *horse)
		g.Pending = false
		g.dealDamage(seat, aim, damage, declared, true)
		if !g.Pending {
			g.advancePending()
		}
	case hulaoRecast:
		g.draw(seat, 1)
		if g.isComputer(seat) {
			markUsed()
		}
	case hulaoRally:
		g.Hulao.RallyUsed = true
		fallen := g.Players[target]
		g.Players[target] = player{ID: fallen.ID, Name: fallen.Name, Role: fallen.Role, HP: min(2, fallen.MaxHP), MaxHP: fallen.MaxHP,
			LimitedSkills: fallen.LimitedSkills, AcquiredSkills: fallen.AcquiredSkills, Incarnations: fallen.Incarnations,
			IncarnationSkills: fallen.IncarnationSkills, IncarnationSkill: fallen.IncarnationSkill, Broken: fallen.Broken}
		g.draw(target, 2)
		g.record(fallen.battleLogName() + " 返回虎牢关牌桌")
	case "fenwei":
		p.LimitedSkills = append(p.LimitedSkills, "fenwei")
		g.PendingQueue = slices.DeleteFunc(g.PendingQueue, func(step pendingState) bool {
			return (step.Kind == "trick-check" || step.Followup) && slices.Contains(targets, step.Target)
		})
		for _, other := range targets {
			g.record("「奋威」令锦囊对 " + g.battleLogName(other) + " 无效")
		}
		g.advancePending()
	case "yijue":
		if choice == "heal" {
			g.heal(g.PendingAim, 1)
			g.record("「义绝」令 " + g.battleLogName(g.PendingAim) + " 回复 1 点体力")
			g.advancePending()
		} else {
			markUsed()
			g.startPending("yijue", seat, target, 0)
			g.PendingDeclared = "yijue"
		}
	case "tianxiang":
		source, kind := g.PendingSource, g.PendingDeclared
		propagated := g.PendingPropagated
		g.Pending = false
		c := selected[0]
		g.removeCard(seat, c)
		g.onCardLost(seat, c)
		g.record(fmt.Sprintf("「天香」防止了 %s 的原伤害，选择了 %s", p.battleLogName(), g.battleLogName(target)))
		if choice == "transfer-damage" {
			g.discardCards(seat, seat, c)
			g.PendingQueue = append([]pendingState{{Kind: "tianxiang-draw", Target: target}}, g.PendingQueue...)
			g.dealDamage(source, target, 1, kind, false, propagated)
		} else {
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.loseHP(target, 1)
			if g.alive(target) {
				g.receiveCards(target, c)
			} else {
				g.discardCards(seat, seat, c)
			}
		}
		if !g.Pending {
			g.advancePending()
		}
	case "shensu":
		switch choice {
		case "skip-judge":
			g.AwaitingDraw = false
			g.DrawCount = 0
			g.PendingQueue = append([]pendingState{{Kind: "resume-play", Target: seat}}, g.PendingQueue...)
		case "skip-play":
			p.SkipPlay = true
		case "skip-discard":
			p.SkipDiscard = true
			g.flip(seat)
			g.ResumeDiscard = nil
		}
		g.Pending = false
		g.startAttack(seat, target, nil)
		if !g.Pending {
			g.advancePending()
		}
	case "jushou":
		if choice == "pick-card" {
			c := selected[0]
			if isEquipKind(c.Kind) {
				g.removeDiscard(c)
				g.equipCard(seat, c)
				g.record(p.battleLogName() + " 因「据守」使用了一张装备")
			} else {
				g.record(p.battleLogName() + " 因「据守」弃置了一张手牌")
			}
			g.advancePending()
		} else {
			g.flip(seat)
			g.draw(seat, 4)
			g.record(p.battleLogName() + " 因「据守」翻面并摸四张牌")
			if len(p.Hand) > 0 {
				g.setPending(pendingState{Kind: "jushou-pick", Source: seat, Target: seat, Aim: seat, Declared: "jushou"})
			} else {
				g.advancePending()
			}
		}
	case "benghuai":
		g.Pending = false
		if choice == "max-hp" {
			p.MaxHP--
			p.HP = min(p.HP, p.MaxHP)
			g.record(p.battleLogName() + " 因「崩坏」减少 1 点体力上限")
			g.checkDeath(-1, seat)
		} else {
			g.loseHP(seat, 1)
		}
		if !g.Pending {
			g.advancePending()
		}
	case "fangzhu":
		other := &g.Players[target]
		count := max(0, p.MaxHP-p.HP)
		g.flip(target)
		g.draw(target, count)
		g.record(fmt.Sprintf("「放逐」令 %s 翻面并摸 %d 张牌", other.battleLogName(), count))
		g.advancePending()
	case "jieming":
		other := &g.Players[target]
		count := max(0, min(5, other.MaxHP)-len(other.Hand))
		g.draw(target, count)
		g.record(fmt.Sprintf("「节命」令 %s 摸 %d 张牌", other.battleLogName(), count))
		g.advancePending()
	case "qiangxi":
		p.QiangxiTargets = append(p.QiangxiTargets, target)
		switch choice {
		case "hp":
			g.loseHP(seat, 1)
		case "weapon":
			g.takeSkillCards(seat, selected)
		case "mounted":
			if p.Weapon != nil {
				c := *p.Weapon
				g.takeSlot(seat, c)
				g.discardCards(seat, seat, c)
			}
		}
		if g.Pending && g.PendingKind == "dying" {
			g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-damage", Source: seat, Target: target, Damage: 1})
		} else if g.Phase == playing && g.alive(seat) {
			g.damage(seat, target, 1, "skill")
		}
	case "quhu":
		if choice == "damage-target" {
			source := g.PendingSource
			g.Pending = false
			g.damage(source, target, 1, "skill")
			if !g.Pending {
				g.advancePending()
			}
			break
		}
		if (g.hasSkill(target, "tianbian") || g.hasSkill(seat, "hanzhan_jie") || g.hasSkill(target, "hanzhan_jie")) &&
			g.startPindian(id, seat, target, selected[0]) {
			break
		}
		foe := &g.Players[target]
		otherCard := foe.Hand[rand.IntN(len(foe.Hand))]
		won := g.resolvePindian(seat, target, selected[0], otherCard)
		pindianHandlers[id](g, seat, target, selected[0], otherCard, won)
	case "lianhuan":
		if choice == "iron_chain" {
			g.LastDamageCard = nil
			g.startAreaTrick(seat, "iron_chain", targets)
		} else {
			g.draw(seat, 1)
		}
	case "tianyi":
		markUsed()
		foe := &g.Players[target]
		if len(foe.Hand) > 0 && len(selected) > 0 {
			if (g.hasSkill(target, "tianbian") || g.hasSkill(seat, "hanzhan_jie") || g.hasSkill(target, "hanzhan_jie")) &&
				g.startPindian(id, seat, target, selected[0]) {
				break
			}
			otherCard := foe.Hand[rand.IntN(len(foe.Hand))]
			won := g.resolvePindian(seat, target, selected[0], otherCard)
			pindianHandlers[id](g, seat, target, selected[0], otherCard, won)
		}
	case "luanji":
		g.LastDamageCard = nil
		g.startAreaTrick(seat, "archery_attack", event.Targets)
	case "shuangxiong":
		if choice == "draw" {
			judged, ok := g.judge(seat, "none")
			if ok {
				g.receiveCards(seat, judged)
				p.Shuangxiong = true
				p.JudgementColor = "black"
				if g.isRed(seat, judged) {
					p.JudgementColor = "red"
				}
			}
		} else {
			g.startPending("duel", seat, target, 1)
			g.PendingDeclared = "duel"
			g.onDuel(seat)
			g.onDuel(target)
		}
	case "duanliang":
		g.removeDiscard(selected[0])
		g.placeDelayed(target, selected[0], "supply_shortage")
	case "jiuchi":
		p.Drunk = true
		p.mark("used:analeptic", g.TurnNumber+1)
		g.record(p.battleLogName() + " 使用了酒，本回合下一张杀伤害 +1")
	case "qimou":
		lost, err := strconv.Atoi(choice)
		if err != nil || lost < 1 || lost >= p.HP {
			return requestError{http.StatusBadRequest, "请选择有效的失去体力值"}
		}
		p.LimitedSkills = append(p.LimitedSkills, "qimou")
		p.QimouBonus += lost
		p.ExtraSlash += lost
		g.record(fmt.Sprintf("%s 发动「奇谋」，失去 %d 点体力，本回合距离 -%d、杀次数 +%d", p.battleLogName(), lost, lost, lost))
		g.loseHP(seat, lost)
	case "jiushi":
		p.FaceDown = true
		p.Drunk = true
		p.mark("used:analeptic", g.TurnNumber+1)
		g.record(p.battleLogName() + " 发动「酒诗」，翻至背面并视为使用一张【酒】")
	case "luanwu":
		p.LimitedSkills = append(p.LimitedSkills, "luanwu")
		g.startPendingMulti("luanwu", seat, event.Targets, 0)
	case "paiyi":
		index := len(p.Fields) - 1
		power := p.Fields[index]
		p.Fields = p.Fields[:index]
		g.discardCards(seat, seat, power)
		g.record(fmt.Sprintf("%s 发动「排异」，将一张「权」放入弃牌堆，令 %s 摸两张牌", p.battleLogName(), g.battleLogName(target)))
		g.draw(target, 2)
		if len(g.Players[target].Hand) > len(p.Hand) {
			g.damage(seat, target, 1, "skill")
		}
	case "qiaobian":
		switch choice {
		case "judge-only":
			g.resetPending()
			g.finishPreparation(seat, true)
		case "draw", "draw-only":
			for _, other := range targets {
				hand := g.Players[other].Hand
				c := hand[rand.IntN(len(hand))]
				g.removeCard(other, c)
				g.receiveCards(seat, c)
				g.onCardLost(other, c)
				g.record("「巧变」获得 " + g.battleLogName(other) + " 的一张手牌")
			}
			g.AwaitingDraw = false
			g.DrawCount = 0
			g.offerPhaseSkill(seat, "play")
		case "play-only":
			p.SkipPlay = true
			g.setPending(pendingState{Kind: "qiaobian-move", Source: seat, Target: seat, Aim: seat, Declared: "qiaobian"})
			if len(g.skillActions(seat)) == 0 {
				g.advancePending()
			}
		case "discard-only":
			p.SkipDiscard = true
			g.ResumeDiscard = nil
			g.advancePending()
		default:
			parts := strings.Split(choice, ":")
			from, _ := strconv.Atoi(parts[1])
			id, _ := strconv.Atoi(parts[2])
			owner := &g.Players[from]
			zone := append(owner.equipment(), owner.Delayed...)
			i := slices.IndexFunc(zone, func(c card) bool { return c.ID == id })
			c := zone[i]
			kind := c.delayedKind()
			g.removeAreaCard(from, c)
			if isEquipKind(kind) {
				g.equipCard(target, c)
			} else {
				g.Players[target].Delayed = append(g.Players[target].Delayed, c)
			}
			g.onCardLost(from, c)
			g.record(fmt.Sprintf("「巧变」将 %s 的%s 移给 %s", owner.battleLogName(), cardByID(kind).Name, g.battleLogName(target)))
			g.advancePending()
		}
	case "tuxi":
		victim := &g.Players[target]
		index := rand.IntN(len(victim.Hand))
		taken := victim.Hand[index]
		victim.Hand = slices.Delete(victim.Hand, index, index+1)
		g.receiveCards(seat, taken)
		g.afterHandLost(target)
		g.onCardLost(target, taken)
		g.DrawCount--
		g.draw(seat, g.DrawCount)
		g.record("「突袭」少摸一张，获得 " + victim.battleLogName() + " 的一张手牌")
	case "tuxi_jie":
		for _, other := range targets {
			victim := &g.Players[other]
			if len(victim.Hand) == 0 {
				continue
			}
			index := rand.IntN(len(victim.Hand))
			taken := victim.Hand[index]
			victim.Hand = slices.Delete(victim.Hand, index, index+1)
			g.receiveCards(seat, taken)
			g.afterHandLost(other)
			g.onCardLost(other, taken)
			g.DrawCount--
		}
		g.draw(seat, max(0, g.DrawCount))
		g.record(fmt.Sprintf("「突袭」少摸 %d 张，获得 %d 名角色各一张手牌", len(targets), len(targets)))
	case "xunxun":
		g.AwaitingDraw = false
		var top []card
		for range 4 {
			c, ok := g.takeTop()
			if !ok {
				break
			}
			top = append(top, c)
		}
		gained := slices.Clone(top)
		slices.SortStableFunc(gained, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
		gained = gained[:min(2, len(gained))]
		var rest []card
		for _, c := range top {
			if !slices.ContainsFunc(gained, func(x card) bool { return x.ID == c.ID }) {
				rest = append(rest, c)
			}
		}
		if len(rest) == 2 {
			rest[0], rest[1] = rest[1], rest[0]
		}
		g.Deck = append(rest, g.Deck...)
		slices.Reverse(gained)
		g.Deck = append(g.Deck, gained...)
		g.draw(seat, g.DrawCount)
		g.record(fmt.Sprintf("%s 发动「恂恂」，%d 张置顶，%d 张置底后摸牌", p.battleLogName(), len(gained), len(rest)))
	case "luoyi":
		g.AwaitingDraw = false
		p.Luoyi = true
		var gained int
		var discarded []card
		for range 3 {
			c, ok := g.takeTop()
			if !ok {
				break
			}
			info := cardByID(c.Kind)
			if isBasic(c.Kind) || info.Type == typeWeapon || c.Kind == "duel" {
				g.receiveCards(seat, c)
				gained++
			} else {
				g.discardPublic(c)
				discarded = append(discarded, c)
			}
		}
		if len(discarded) > 0 {
			g.recordCombat(combatEvent{Type: "discard", Source: seat, Target: seat, Skill: id}, discarded...)
		}
		g.record(fmt.Sprintf("%s 发动「裸衣」，获得 %d 张牌，本回合杀与决斗伤害 +1", p.battleLogName(), gained))
	case "jixi":
		fieldIndex := slices.IndexFunc(p.Fields, func(c card) bool { return strconv.Itoa(c.ID) == choice })
		field := p.Fields[fieldIndex]
		p.Fields = slices.Delete(p.Fields, fieldIndex, fieldIndex+1)
		g.putInDiscard(field)
		g.startTrick(seat, target, "snatch")
	case "tiaoxin":
		markUsed()
		g.startPending("tiaoxin", seat, target, 0)
		g.PendingDeclared = "tiaoxin"
	case "fangquan":
		g.ExtraTurnTarget = target + 1
		ids := g.autoDiscardIDs(seat)
		return g.endTurn(seat, ids)
	case "zhijian":
		g.removeDiscard(selected[0])
		g.equipCard(target, selected[0])
		g.draw(seat, 1)
	case "guhuo":
		responder := target
		if responder == seat {
			responder = g.defaultEnemy(seat)
		}
		g.removeDiscard(selected[0])
		copy := selected[0]
		g.startPending("guhuo", seat, responder, 0)
		g.PendingCard = &copy
		g.PendingDeclared = choice
	case "zaiqi":
		count := p.MaxHP - p.HP + 1
		var recovered []card
		for range count {
			c, ok := g.takeTop()
			if !ok {
				break
			}
			if g.effectiveSuit(seat, c) == heart {
				recovered = append(recovered, c)
			} else {
				g.receiveCards(seat, c)
			}
		}
		if len(recovered) > 0 {
			g.discardCards(seat, seat, recovered...)
			g.heal(seat, len(recovered))
			g.record(fmt.Sprintf("再起亮出 %d 张红桃，回复 %d 点体力", len(recovered), len(recovered)))
		}
	case "liyu":
		if g.PendingKind == "liyu-duel" {
			owner := g.PendingSource
			g.Pending = false
			g.LastDamageCard = nil
			g.recordCombat(combatEvent{Source: owner, Target: target, Card: "duel", Suit: "none", Skill: id})
			g.startTrick(owner, target, "duel")
			if !g.Pending {
				g.advancePending()
			}
			break
		}
		other := g.PendingAim
		victim := &g.Players[other]
		var taken card
		if choice == "hand" {
			taken = victim.Hand[rand.IntN(len(victim.Hand))]
		} else {
			zone := append(victim.equipment(), victim.Delayed...)
			if index := slices.IndexFunc(zone, func(c card) bool { return c.delayedKind() == choice }); index >= 0 {
				taken = zone[index]
			}
		}
		if taken.ID == 0 || !g.removeAreaCard(other, taken) {
			return requestError{http.StatusConflict, "利驭目标的牌已不在对应区域"}
		}
		g.receiveCards(seat, taken)
		g.onCardLost(other, taken)
		g.record(fmt.Sprintf("「利驭」：%s 获得 %s 的一张牌", p.battleLogName(), victim.battleLogName()))
		if !isEquipKind(taken.delayedKind()) {
			g.draw(other, 1)
		} else {
			g.setPending(pendingState{Kind: "liyu-duel", Source: seat, Target: other, Aim: other, Declared: "liyu"})
			if len(g.skillActions(other)) > 0 {
				break
			}
		}
		g.advancePending()
	case "haoshi":
		g.draw(seat, g.DrawCount+2)
		if len(p.Hand) > 5 {
			if eligible := g.haoshiRecipients(seat); len(eligible) > 0 {
				count := len(p.Hand) / 2
				g.queuePrompt(promptSpec{Key: "haoshi-give", Name: "好施", Seat: seat, Source: seat, Options: []string{"交牌"},
					Text:     fmt.Sprintf("选择 %d 张手牌，交给手牌数最少（%d 张）的一名其他存活角色。", count, len(g.Players[eligible[0]].Hand)),
					MinCards: count, MaxCards: count, Eligible: eligible, MinTargets: 1, MaxTargets: 1})
			}
		}
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-play-start", Target: seat})
	case "dimeng":
		first, second := targets[0], targets[1]
		firstCount, secondCount := len(g.Players[first].Hand), len(g.Players[second].Hand)
		firstHand, secondHand := g.Players[first].Hand, g.Players[second].Hand
		g.Players[first].Hand, g.Players[second].Hand = nil, nil
		g.receiveCards(first, secondHand...)
		g.receiveCards(second, firstHand...)
		g.receivedFrom(first, second, secondCount)
		g.receivedFrom(second, first, firstCount)
		g.record(fmt.Sprintf("缔盟：%s（原 %d 张）与 %s（原 %d 张）交换手牌", g.battleLogName(first), firstCount, g.battleLogName(second), secondCount))
		g.afterHandLost(first)
		g.afterHandLost(second)
	case "rende":
		g.receiveCards(target, selected...)
		g.receivedFrom(target, seat, len(selected))
		for _, c := range selected {
			g.removeCard(seat, c)
			g.onCardLost(seat, c)
		}
		g.record(fmt.Sprintf("仁德：将 %d 张手牌交给 %s", len(selected), g.battleLogName(target)))
		previous := p.HandGiven
		p.HandGiven += len(selected)
		if previous < 2 && p.HandGiven >= 2 {
			g.heal(seat, 1)
			g.record("仁德累计给出两张手牌，回复 1 点体力")
		}
	case "qingjian":
		p.QingjianTurn = g.TurnNumber + 1
		types := map[string]bool{}
		for _, c := range selected {
			group := "锦囊"
			if isBasicKind(c.Kind) {
				group = "基本"
			} else if isEquipKind(c.Kind) {
				group = "装备"
			}
			types[group] = true
			g.removeCard(seat, c)
			g.onCardLost(seat, c)
			g.record(fmt.Sprintf("「清俭」展示 %s%s「%s」", suitName(g.effectiveSuit(seat, c)), rankName(c.rank()), cardByID(c.Kind).Name))
		}
		g.receiveCards(target, selected...)
		g.receivedFrom(target, seat, len(selected))
		g.QingjianBonus += len(types)
		g.record(fmt.Sprintf("%s 获得 %d 张牌，%s 本回合手牌上限 +%d", g.battleLogName(target), len(selected), g.battleLogName(g.Turn), len(types)))
		g.advancePending()
	case "zhiheng":
		g.draw(seat, len(selected))
		g.record(fmt.Sprintf("制衡：弃置 %d 张牌并摸 %d 张牌", len(selected), len(selected)))
	case "zhiheng_jie":
		count := len(selected)
		emptied := hadHandCards && len(p.Hand) == 0
		if emptied {
			count++
		}
		g.draw(seat, count)
		if emptied {
			g.record(fmt.Sprintf("制衡：弃置 %d 张牌并摸 %d 张牌（弃光手牌额外摸一张）", len(selected), count))
		} else {
			g.record(fmt.Sprintf("制衡：弃置 %d 张牌并摸 %d 张牌", len(selected), count))
		}
	case "shizhan":
		p.ShizhanUsed++
		g.LastDamageCard = nil
		g.recordCombat(combatEvent{Source: target, Target: seat, Card: "duel", Suit: "none", Skill: id})
		g.onTrickUsed(target, "duel")
		g.startTrick(target, seat, "duel")
	case "kurou":
		g.loseHP(seat, 1)
	case "fanjian":
		if choice == "discard-suit" {
			var shown []string
			var discard []card
			for _, c := range p.Hand {
				shown = append(shown, fmt.Sprintf("%s%s「%s」", suitName(g.effectiveSuit(seat, c)), rankName(c.rank()), cardByID(c.Kind).Name))
			}
			if len(p.Hand) > 0 {
				g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Skill: "fanjian", Detail: "展示全部手牌"}, p.Hand...)
			}
			for _, c := range append(slices.Clone(p.Hand), p.equipment()...) {
				if g.effectiveSuit(seat, c) == g.PendingDeclared {
					discard = append(discard, c)
				}
			}
			g.record(p.battleLogName() + " 为「反间」展示手牌：" + strings.Join(shown, "、"))
			g.takeSkillCards(seat, discard)
			g.record(fmt.Sprintf("「反间」：%s 弃置 %d 张同花色牌", p.battleLogName(), len(discard)))
			g.advancePending()
		} else {
			markUsed()
			given := selected[0]
			g.removeCard(seat, given)
			other := &g.Players[target]
			g.receiveCards(target, given)
			g.onCardLost(seat, given)
			suit := g.effectiveSuit(seat, given)
			g.record(fmt.Sprintf("反间：%s 获得 %s%s「%s」", other.battleLogName(), suitName(suit), rankName(given.rank()), cardByID(given.Kind).Name))
			g.startPending("fanjian", seat, target, 0)
			g.PendingDeclared = suit
		}
	case "lijian":
		g.recordCombat(combatEvent{Source: targets[0], Target: targets[1], Card: "duel", Suit: "none", Skill: id})
		g.applyTrickEffect(targets[0], targets[1], "duel")
	case "jieyin":
		g.heal(seat, 1)
		if g.Players[target].HP < g.Players[target].MaxHP {
			g.heal(target, 1)
		}
		g.record(fmt.Sprintf("结姻：%s 与 %s 各回复 1 点体力", p.battleLogName(), g.battleLogName(target)))
	case "chuli":
		reward := make([]int, 0, len(targets)+1)
		if g.effectiveSuit(seat, selected[0]) == spade {
			reward = append(reward, seat)
		}
		for _, other := range targets {
			if c, ok := g.randomCard(other); ok {
				g.removeCard(other, c)
				g.discardCards(seat, other, c)
				g.onCardLost(other, c)
				g.record("「除疠」弃置 " + g.battleLogName(other) + " 的一张牌")
				if g.effectiveSuit(other, c) == spade {
					reward = append(reward, other)
				}
			}
		}
		for _, other := range reward {
			g.draw(other, 1)
		}
	case "gongxin":
		if choice == "" {
			markUsed()
			g.recordHandView(seat, target, id, g.gongxinHand(target))
			g.setPending(pendingState{Kind: "gongxin", Source: seat, Target: seat, Aim: target, Declared: "gongxin"})
			break
		}
		other := g.PendingAim
		option, cardID, _ := strings.Cut(choice, ":")
		hand := g.Players[other].Hand
		index := slices.IndexFunc(hand, func(c card) bool { return strconv.Itoa(c.ID) == cardID })
		c := hand[index]
		g.removeCard(other, c)
		g.record(fmt.Sprintf("「攻心」展示红桃%s「%s」", rankName(c.rank()), cardByID(c.Kind).Name))
		if option == "top" {
			g.Deck = append(g.Deck, c)
			g.record("「攻心」将这张牌置于牌堆顶")
		} else {
			g.discardCards(seat, other, c)
			g.record("「攻心」弃置了这张牌")
		}
		g.onCardLost(other, c)
		g.advancePending()
	case "qixi":
		if g.hasSkill(target, "qianxun") {
			return requestError{http.StatusConflict, "「谦逊」使奇袭无效"}
		}
		g.startTrick(seat, target, "dismantlement")
	case "guose":
		g.removeDiscard(selected[0])
		g.placeDelayed(target, selected[0], "indulgence")
	case "wusheng", "longdan", "spear":
		var used *card
		if id != "spear" && len(selected) > 0 {
			c := selected[0]
			c.Kind, c.OriginalKind, c.ConvertedBy, c.Material = "slash", selected[0].Kind, id, &selected
			used = &c
		}
		if used == nil || !g.slashFree(seat, *used) {
			p.SlashUsed++
		}
		p.SlashPlayed = true
		g.LastDamageCard = nil
		g.startAttack(seat, target, used)
		if id == "longdan" {
			g.chongzhen(seat, target)
		}
	case "fan":
		converted := selected[0]
		converted.Kind = "fire_slash"
		p.SlashUsed++
		p.SlashPlayed = true
		g.LastDamageCard = nil
		g.startAttack(seat, target, &converted)
	}
	return nil
}

func (g *room) rescueNiepan(seat int, skill, acquired string) {
	p := &g.Players[seat]
	p.LimitedSkills = append(p.LimitedSkills, skill)
	g.discardCards(seat, seat, append(p.handAndGear(), p.Delayed...)...)
	g.putInDiscard(p.Buqu...)
	p.Hand, p.Buqu, p.Delayed = nil, nil, nil
	p.Weapon, p.Armor, p.HorsePlus, p.HorseMinus = nil, nil, nil, nil
	p.FaceDown, p.Chained = false, false
	if acquired != "" {
		g.draw(seat, 3)
		g.heal(seat, min(3, p.MaxHP)-p.HP)
		p.AcquiredSkills = append(p.AcquiredSkills, acquired)
	} else {
		g.heal(seat, min(3, p.MaxHP)-p.HP)
		g.draw(seat, 3)
	}
	g.record(fmt.Sprintf("「涅槃」：%s 回复至 %d 点体力并摸三张牌", p.battleLogName(), p.HP))
	g.finishDyingRescue(seat)
}

func (g *room) offerJiefan(seat, target int) {
	var specs []promptSpec
	for offset := range g.seatCount() {
		other := (seat + offset) % g.seatCount()
		if !g.alive(other) || other == target || g.distance(other, target) > g.attackRange(other) {
			continue
		}
		spec := promptSpec{Key: "jiefan", Name: "解烦", Seat: other, Source: seat, Aim: target,
			Text: fmt.Sprintf("弃置一张武器牌，或令 %s 摸一张牌", g.Players[target].Name), Options: []string{"令其摸牌"}}
		who := &g.Players[other]
		if who.Weapon != nil || slices.ContainsFunc(who.Hand, func(c card) bool { return cardByID(c.Kind).Type == typeWeapon }) {
			spec.Options = append(spec.Options, "弃置武器")
			spec.Equipment, spec.MaxCards = true, 1
		}
		specs = append(specs, spec)
	}
	g.startPromptChain(specs)
}

// areaVictims 计算群体锦囊的合法目标。clockwise 为 true 时沿顺时针（座位号递减）结算，
// 否则沿逆时针（行动顺序）。五谷丰登固定按座位号递增。
func (g *room) areaVictims(source int, kind string, black, clockwise bool) []int {
	victims := make([]int, 0, seatLimit)
	order := threeVThreeOrder(source, clockwise)
	if g.ThreeVThree != nil && kind != "amazing_grace" {
		direction := "逆时针"
		if clockwise {
			direction = "顺时针"
		}
		g.record(g.battleLogName(source) + " 选择「" + cardByID(kind).Name + "」" + direction + "结算")
	}
	for offset := range g.seatCount() {
		i := offset
		if kind == "amazing_grace" {
			i = (source + offset) % g.seatCount()
		} else if g.ThreeVThree != nil {
			i = order[offset]
		}
		if !g.alive(i) || (black && g.hasSkill(i, "weimu")) || i != source && g.Players[source].SelfOnlyTurn == g.TurnNumber+1 {
			continue
		}
		if i == source && (kind == "savage_assault" || kind == "archery_attack") {
			continue
		}
		if kind == "savage_assault" && (g.hasSkill(i, "huoshou") || g.hasSkill(i, "juxiang")) {
			g.record(g.battleLogName(i) + " 免疫了南蛮入侵")
			continue
		}
		victims = append(victims, i)
	}
	return victims
}

func (g *room) autoDiscardIDs(seat int) []int {
	p := &g.Players[seat]
	excess := g.discardExcess(seat)
	hand := p.Hand
	if excess > 0 && g.isComputer(seat) {
		hand = slices.Clone(hand)
		slices.SortStableFunc(hand, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
	}
	ids := make([]int, 0, excess)
	for _, c := range hand {
		if len(ids) == excess {
			break
		}
		if !g.discardExempt(seat, c.ID) {
			ids = append(ids, c.ID)
		}
	}
	return ids
}

func (g *room) aiSkillCards(seat int, action skillAction) []int {
	hand := slices.Clone(g.Players[seat].Hand)
	if action.Equipment {
		hand = append(hand, g.Players[seat].equipment()...)
	}
	if action.Max > 0 {
		slices.SortStableFunc(hand, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
		ids := make([]int, 0, action.Min)
		for _, c := range hand {
			if len(ids) >= action.Min {
				break
			}
			if c.ID == action.ExcludedCard || action.AllowedCards != nil && !slices.Contains(action.AllowedCards, c.ID) {
				continue
			}
			ids = append(ids, c.ID)
		}
		return ids
	}
	if action.Cards == 0 {
		return []int{}
	}
	slices.SortStableFunc(hand, func(a, b card) int {
		if (action.ID == "tianyi" || action.ID == "quhu") && cardRank(a) != cardRank(b) {
			return cardRank(b) - cardRank(a)
		}
		return aiCardValue(a) - aiCardValue(b)
	})
	if action.Cards == 1 {
		for _, c := range hand {
			if action.ID == "guhuo" && c.Kind != action.Choice {
				continue
			}
			if action.ID == "jiuchi" && c.Kind == "slash" && !slices.ContainsFunc(hand, func(other card) bool {
				return other.ID != c.ID && other.Kind == "slash" && g.canPlay(seat, other)
			}) {
				continue
			}
			if _, ok := g.validSkillCards(seat, action, []int{c.ID}); ok {
				return []int{c.ID}
			}
		}
	}
	if action.Cards == 2 {
		for i, a := range hand {
			for _, b := range hand[i+1:] {
				if _, ok := g.validSkillCards(seat, action, []int{a.ID, b.ID}); ok {
					return []int{a.ID, b.ID}
				}
			}
		}
	}
	return nil
}

func aiCardValue(c card) int {
	switch c.Kind {
	case "ex_nihilo":
		return 10
	case "peach":
		return 9
	case "jink":
		return 8
	case "slash", "fire_slash", "thunder_slash":
		return 6
	case "snatch", "nullification":
		return 7
	}
	switch cardByID(c.Kind).Type {
	case typeArmor:
		return 7
	case typeWeapon:
		return 6
	case typeHorseUp, typeHorseDown:
		return 5
	case typeTrick:
		return 4
	}
	return 3
}
