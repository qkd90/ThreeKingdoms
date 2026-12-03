package main

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
)

func actionFor(id, choice string, count int, aim string) skillAction {
	info := skillCatalog[id]
	name := info.Name
	switch choice {
	case "", "draw":
	case "hp":
		name += "·失去体力"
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
	case "heart", "diamond", "club", "spade":
		name += "·" + suitName(choice)
	default:
		name += "·" + cardByID(choice).Name
	}
	return skillAction{ID: id, Choice: choice, Name: name, Text: info.Text, Cards: count, Aim: aim}
}

func (g *room) drawSkillActions(seat int) []skillAction {
	actions := make([]skillAction, 0)
	p := &g.Players[seat]
	foes := g.enemies(seat)
	stealable := false
	for _, foe := range foes {
		if len(g.Players[foe].Hand) > 0 {
			stealable = true
			break
		}
	}
	if g.hasSkill(seat, "shensu") && g.canStrike(seat) && len(foes) > 0 {
		actions = append(actions, actionFor("shensu", "draw", 0, "enemy"))
	}
	if g.hasSkill(seat, "tuxi") && stealable && g.DrawCount > 0 {
		actions = append(actions, actionFor("tuxi", "draw", 0, "enemy"))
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
	if g.hasSkill(seat, "shuangxiong") && len(p.Hand) > 0 {
		actions = append(actions, actionFor("shuangxiong", "draw", 0, ""))
	}
	if g.hasSkill(seat, "qiaobian") && len(p.Hand) > 0 && stealable {
		actions = append(actions, actionFor("qiaobian", "draw", 1, "enemy"))
	}
	return actions
}

func (g *room) skillActions(seat int) []skillAction {
	actions := make([]skillAction, 0)
	if g.Phase != playing {
		return actions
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
	add := func(id, choice string, count int, aim string) {
		actions = append(actions, actionFor(id, choice, count, aim))
	}
	if g.hasSkill(seat, "jushou") && !used("jushou") {
		add("jushou", "", 0, "")
	}
	if g.hasSkill(seat, "qiangxi") && !used("qiangxi") && len(foes) > 0 {
		if p.Weapon != nil {
			add("qiangxi", "mounted", 0, "enemy")
		}
		if slices.ContainsFunc(p.Hand, func(c card) bool { return cardByID(c.Kind).Type == typeWeapon }) {
			add("qiangxi", "weapon", 1, "enemy")
		}
		if p.HP > 1 {
			add("qiangxi", "hp", 0, "enemy")
		}
	}
	if g.hasSkill(seat, "quhu") && !used("quhu") && len(p.Hand) > 0 && anyFoe(func(foe int) bool {
		return g.Players[foe].HP > p.HP && len(g.Players[foe].Hand) > 0
	}) {
		add("quhu", "", 1, "enemy")
	}
	if g.hasSkill(seat, "huoji") && anyFoe(func(foe int) bool { return len(g.Players[foe].Hand) > 0 }) &&
		slices.ContainsFunc(p.Hand, func(c card) bool { return g.isRed(seat, c) }) {
		add("huoji", "", 1, "enemy")
	}
	if g.hasSkill(seat, "lianhuan") && slices.ContainsFunc(p.Hand, func(c card) bool { return g.effectiveSuit(seat, c) == club }) {
		add("lianhuan", "", 1, "")
	}
	if g.hasSkill(seat, "tianyi") && !used("tianyi") && len(p.Hand) > 0 && anyFoe(func(foe int) bool { return len(g.Players[foe].Hand) > 0 }) {
		add("tianyi", "", 1, "enemy")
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
	if g.hasSkill(seat, "duanliang") && anyFoe(func(foe int) bool { return !g.hasSkill(foe, "weimu") && !g.hasSkill(foe, "qianxun") }) &&
		slices.ContainsFunc(p.Hand, func(c card) bool {
			return g.isBlack(seat, c) && (isBasic(c.Kind) || isEquipKind(c.Kind))
		}) {
		add("duanliang", "", 1, "enemy")
	}
	if g.hasSkill(seat, "jiuchi") && !p.Drunk && slices.ContainsFunc(p.Hand, func(c card) bool { return g.effectiveSuit(seat, c) == spade }) {
		add("jiuchi", "", 1, "")
	}
	if g.hasSkill(seat, "luanwu") && !slices.Contains(p.LimitedSkills, "luanwu") && len(foes) > 0 {
		add("luanwu", "", 0, "enemy")
	}
	if g.hasSkill(seat, "qiaobian") && !p.SkipDiscard && len(p.Hand) > 0 {
		add("qiaobian", "discard", 1, "")
	}
	if g.hasSkill(seat, "jixi") && len(p.Fields) > 0 && anyFoe(func(foe int) bool { return len(g.Players[foe].Hand)+len(g.Players[foe].equipment()) > 0 }) {
		add("jixi", "", 0, "enemy")
	}
	if g.hasSkill(seat, "tiaoxin") && !used("tiaoxin") && anyFoe(func(foe int) bool { return len(g.Players[foe].Hand)+len(g.Players[foe].equipment()) > 0 }) {
		add("tiaoxin", "", 0, "enemy")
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
	if g.hasSkill(seat, "rende") && len(p.Hand) > 0 && g.hasOtherSeat(seat, func(int) bool { return true }) && !used("rende") {
		action := actionFor("rende", "", 0, "other")
		action.Min, action.Max = 1, len(p.Hand)
		actions = append(actions, action)
	}
	if g.hasSkill(seat, "zhiheng") && len(p.Hand) > 0 && !used("zhiheng") {
		action := actionFor("zhiheng", "", 0, "")
		action.Min, action.Max = 1, len(p.Hand)
		actions = append(actions, action)
	}
	if g.hasSkill(seat, "kurou") && !used("kurou") && len(p.Hand) > 0 && p.HP > 1 {
		add("kurou", "", 1, "")
	}
	if g.hasSkill(seat, "fanjian") && !used("fanjian") && len(p.Hand) > 0 && len(foes) > 0 {
		seen := map[string]bool{}
		for _, c := range p.Hand {
			suit := g.effectiveSuit(seat, c)
			if seen[suit] {
				continue
			}
			seen[suit] = true
			add("fanjian", suit, 1, "enemy")
		}
	}
	if g.hasSkill(seat, "lijian") && !used("lijian") && len(p.Hand) > 0 {
		males := 0
		for i := range g.seatCount() {
			if i == seat || !g.alive(i) {
				continue
			}
			if role := roleByID(g.Players[i].Role); role != nil && role.Gender == "male" {
				males++
			}
		}
		if males >= 2 {
			add("lijian", "", 1, "enemy")
		}
	}
	if g.hasSkill(seat, "jieyin") && !used("jieyin") && len(p.Hand) >= 2 && p.HP < p.MaxHP {
		valid := false
		for i := range g.seatCount() {
			if i == seat || !g.alive(i) || g.Players[i].HP >= g.Players[i].MaxHP {
				continue
			}
			if role := roleByID(g.Players[i].Role); role != nil && role.Gender == "male" {
				valid = true
				break
			}
		}
		if valid {
			add("jieyin", "", 2, "other")
		}
	}
	if g.hasSkill(seat, "chuli") && !used("chuli") && len(p.Hand) > 0 &&
		anyFoe(func(foe int) bool { return len(g.Players[foe].Hand)+len(g.Players[foe].equipment()) > 0 }) {
		add("chuli", "", 1, "enemy")
	}
	if g.hasSkill(seat, "gongxin") && !used("gongxin") && anyFoe(func(foe int) bool { return len(g.Players[foe].Hand) > 0 }) {
		add("gongxin", "", 0, "enemy")
	}
	if g.hasSkill(seat, "qixi") && anyFoe(func(foe int) bool {
		return len(g.Players[foe].Hand)+len(g.Players[foe].equipment()) > 0 && !g.hasSkill(foe, "qianxun")
	}) && slices.ContainsFunc(p.Hand, func(c card) bool { return g.isBlack(seat, c) }) {
		add("qixi", "dismantlement", 1, "enemy")
	}
	if g.hasSkill(seat, "guose") && anyFoe(func(foe int) bool { return g.canIndulge(seat, foe) }) &&
		slices.ContainsFunc(p.Hand, func(c card) bool { return g.effectiveSuit(seat, c) == diamond }) {
		add("guose", "indulgence", 1, "enemy")
	}
	if g.hasSkill(seat, "wusheng") && g.canStrike(seat) && g.aiAttackTarget(seat) >= 0 &&
		slices.ContainsFunc(p.Hand, func(c card) bool { return g.isRed(seat, c) }) {
		add("wusheng", "slash", 1, "enemy")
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
	for _, id := range ids {
		if slices.ContainsFunc(selected, func(c card) bool { return c.ID == id }) {
			return nil, false
		}
		index := slices.IndexFunc(p.Hand, func(c card) bool { return c.ID == id })
		if index < 0 {
			return nil, false
		}
		selected = append(selected, p.Hand[index])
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
		case "zhijian":
			valid = isEquipKind(c.Kind)
		case "qixi", "guose":
			// 颜色与花色在下文单独校验
		case "wusheng":
			valid = g.isRed(seat, c)
		case "longdan":
			valid = c.Kind == "jink"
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

func (g *room) takeSkillCards(seat int, selected []card) {
	p := &g.Players[seat]
	for _, c := range selected {
		p.Hand = slices.DeleteFunc(p.Hand, func(candidate card) bool { return candidate.ID == c.ID })
		g.Discard = append(g.Discard, c)
		g.onCardLost(seat, c)
	}
	g.afterHandLost(seat)
}

func (g *room) useSkill(seat int, action move) error {
	var selectedAction *skillAction
	for _, candidate := range g.skillActions(seat) {
		if candidate.ID == action.Skill && candidate.Choice == action.Choice {
			selectedAction = &candidate
			break
		}
	}
	if selectedAction == nil {
		return requestError{http.StatusConflict, "当前不能发动此技能"}
	}
	selected, valid := g.validSkillCards(seat, *selectedAction, action.CardIDs)
	if !valid {
		return requestError{http.StatusBadRequest, "所选手牌不符合技能要求"}
	}
	target := seat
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
	}
	id, choice := selectedAction.ID, selectedAction.Choice
	p := &g.Players[seat]
	if choice == "draw" {
		g.AwaitingDraw = false
	}
	noConsume := map[string]bool{"quhu": true, "tianyi": true, "qiangxi": true, "rende": false}
	if !noConsume[id] {
		g.takeSkillCards(seat, selected)
	}
	markUsed := func() { p.UsedSkills = append(p.UsedSkills, id) }
	oncePerPhase := map[string]bool{
		"jushou": true, "qiangxi": true, "quhu": true, "tianyi": true, "tiaoxin": true,
		"zhiheng": true, "kurou": true, "rende": true, "fanjian": true, "lijian": true,
		"jieyin": true, "chuli": true, "gongxin": true,
	}
	if oncePerPhase[id] {
		markUsed()
	}
	g.record(p.Name + " 发动「" + skillCatalog[id].Name + "」")

	event := combatEvent{Source: seat, Target: seat, Skill: id, Response: g.Pending}
	switch id {
	case "shensu", "wusheng", "longdan", "spear":
		event.Target, event.Card = target, "slash"
	case "zhijian":
		event.Target, event.Card = target, "equip"
	case "guhuo":
		responder := target
		if responder == seat {
			responder = g.defaultEnemy(seat)
		}
		event.Target, event.Card = responder, choice
	case "qixi":
		event.Target, event.Card = target, "dismantlement"
	case "guose":
		event.Target, event.Card = target, "indulgence"
	case "duanliang":
		event.Target, event.Card = target, "supply_shortage"
	case "kanpo", "qiangxi", "quhu", "huoji", "tianyi", "luanji", "luanwu", "jixi", "tiaoxin", "fangquan", "yijue", "fanjian", "lijian", "chuli", "gongxin", "kurou":
		event.Target = target
	case "shuangxiong":
		if choice == "play" {
			event.Target, event.Card = target, "duel"
		}
	case "qiaobian", "tuxi":
		if choice == "draw" {
			event.Target = target
		}
	}
	g.recordCombat(event)

	switch id {
	case "shensu":
		markUsed()
		p.SlashUsed++
		p.SlashPlayed = true
		g.startAttack(seat, target, nil)
	case "jushou":
		markUsed()
		g.draw(seat, 3)
		p.Jushou = true
	case "qiangxi":
		if g.distance(seat, target) > g.attackRange(seat) {
			return requestError{http.StatusConflict, "目标不在攻击范围内"}
		}
		markUsed()
		switch choice {
		case "hp":
			g.loseHP(seat, 1)
		case "weapon":
			g.takeSlot(seat, selected[0])
			g.Discard = append(g.Discard, selected[0])
		case "mounted":
			if p.Weapon != nil {
				c := *p.Weapon
				g.takeSlot(seat, c)
				g.Discard = append(g.Discard, c)
			}
		}
		if g.Phase == playing && g.alive(seat) {
			g.damage(seat, target, 1, "skill")
		}
	case "quhu":
		markUsed()
		foe := &g.Players[target]
		if len(foe.Hand) > 0 && len(selected) > 0 {
			i := rand.IntN(len(foe.Hand))
			win := g.resolvePindian(seat, target, selected[0], foe.Hand[i])
			if win {
				g.damage(seat, target, 1, "skill")
			} else {
				g.damage(target, seat, 1, "skill")
			}
		}
	case "huoji":
		foe := &g.Players[target]
		if len(foe.Hand) > 0 {
			revealed := foe.Hand[rand.IntN(len(foe.Hand))]
			g.record("火计展示对手牌：" + suitName(g.effectiveSuit(target, revealed)) + rankName(cardRank(revealed)))
			index := slices.IndexFunc(p.Hand, func(c card) bool { return g.effectiveSuit(seat, c) == g.effectiveSuit(target, revealed) })
			if index >= 0 {
				cost := p.Hand[index]
				p.Hand = slices.Delete(p.Hand, index, index+1)
				g.Discard = append(g.Discard, cost)
				g.afterHandLost(seat)
				g.damage(seat, target, 1, "fire")
			} else {
				g.record("未弃置同花色手牌，火计不造成伤害")
			}
		}
	case "lianhuan":
		g.draw(seat, 1)
	case "tianyi":
		markUsed()
		foe := &g.Players[target]
		if len(foe.Hand) > 0 && len(selected) > 0 {
			i := rand.IntN(len(foe.Hand))
			if g.resolvePindian(seat, target, selected[0], foe.Hand[i]) {
				p.ExtraSlash++
				g.record("天义拼点获胜，本回合可多用一张杀")
			} else {
				p.NoStrike = true
				g.record("天义拼点未获胜，本回合不能使用杀")
			}
		}
	case "luanji":
		g.LastDamageCard = nil
		victims := g.areaVictims(seat, "archery_attack")
		g.startAreaTrick(seat, "archery_attack", victims)
	case "shuangxiong":
		if choice == "draw" {
			judged, ok := g.judge(seat, "none")
			if ok {
				p.Hand = append(p.Hand, judged)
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
		if g.hasSkill(target, "weimu") || g.hasSkill(target, "qianxun") {
			return requestError{http.StatusConflict, "该目标不能成为兵粮寸断的目标"}
		}
		copy := selected[0]
		g.removeDiscard(copy)
		g.PendingCard = &copy
		if g.canNullify(target) {
			g.startNullify(seat, target, target, "supply_shortage")
		} else {
			g.applyTrickEffect(seat, target, "supply_shortage")
		}
	case "jiuchi":
		p.Drunk = true
		g.record(p.Name + " 使用了酒，本回合下一张杀伤害 +1")
	case "luanwu":
		p.LimitedSkills = append(p.LimitedSkills, "luanwu")
		others := make([]int, 0, seatLimit)
		for i := range g.seatCount() {
			if i != seat && g.alive(i) {
				others = append(others, i)
			}
		}
		g.startPendingMulti("luanwu", seat, others, 0)
	case "qiaobian":
		if choice == "draw" {
			g.steal(seat, target)
		} else {
			p.SkipDiscard = true
		}
	case "tuxi":
		steals := 1
		if g.TwoVTwo {
			steals = min(2, len(g.enemies(seat)))
		}
		done := 0
		for _, foe := range g.enemies(seat) {
			if done >= steals {
				break
			}
			if g.steal(seat, foe) {
				done++
			}
		}
		g.AwaitingDraw = false
		remaining := max(0, g.DrawCount-done)
		g.DrawCount = remaining
		g.draw(seat, remaining)
		g.record(fmt.Sprintf("突袭获得 %d 张手牌，少摸 %d 张牌", done, done))
	case "luoyi":
		g.AwaitingDraw = false
		p.Luoyi = true
		var gained int
		for range 3 {
			c, ok := g.takeTop()
			if !ok {
				break
			}
			info := cardByID(c.Kind)
			if isBasic(c.Kind) || info.Type == typeWeapon || c.Kind == "duel" {
				p.Hand = append(p.Hand, c)
				gained++
			} else {
				g.Discard = append(g.Discard, c)
			}
		}
		g.record(fmt.Sprintf("%s 发动「裸衣」，获得 %d 张牌，本回合杀与决斗伤害 +1", p.Name, gained))
	case "jixi":
		last := len(p.Fields) - 1
		field := p.Fields[last]
		p.Fields = p.Fields[:last]
		g.Discard = append(g.Discard, field)
		g.steal(seat, target)
	case "tiaoxin":
		markUsed()
		g.startPending("tiaoxin", seat, target, 0)
		g.PendingDeclared = "tiaoxin"
	case "fangquan":
		if target != seat {
			g.Players[target].ExtraTurn = true
		}
		ids := g.autoDiscardIDs(seat)
		return g.endTurn(seat, ids)
	case "zhijian":
		g.removeDiscard(selected[0])
		g.equipCard(target, selected[0])
		g.draw(seat, 1)
		g.record(fmt.Sprintf("直谏：%s 装备了「%s」", g.Players[target].Name, cardByID(selected[0].Kind).Name))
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
		count := p.MaxHP - p.HP
		var recovered []card
		for range count {
			c, ok := g.takeTop()
			if !ok {
				break
			}
			if g.effectiveSuit(seat, c) == heart {
				recovered = append(recovered, c)
			} else {
				p.Hand = append(p.Hand, c)
			}
		}
		if len(recovered) > 0 {
			g.Discard = append(g.Discard, recovered...)
			g.heal(seat, len(recovered))
			g.record(fmt.Sprintf("再起亮出 %d 张红桃，回复 %d 点体力", len(recovered), len(recovered)))
		}
	case "haoshi":
		g.draw(seat, g.DrawCount+2)
		if len(p.Hand) > 5 {
			receiver := -1
			if mates := g.allies(seat); len(mates) > 0 {
				receiver = mates[0]
			}
			if receiver >= 0 {
				count := len(p.Hand) / 2
				given := append([]card(nil), p.Hand[:count]...)
				p.Hand = p.Hand[count:]
				g.Players[receiver].Hand = append(g.Players[receiver].Hand, given...)
				g.record(fmt.Sprintf("好施将 %d 张牌交给 %s", count, g.Players[receiver].Name))
			}
		}
	case "rende":
		g.Players[target].Hand = append(g.Players[target].Hand, selected...)
		g.record(fmt.Sprintf("仁德：将 %d 张手牌交给 %s", len(selected), g.Players[target].Name))
		p.HandGiven += len(selected)
		if p.HandGiven >= 2 {
			g.heal(seat, 1)
			g.record("仁德累计给出两张手牌，回复 1 点体力")
		}
	case "zhiheng":
		g.draw(seat, len(selected))
		g.record(fmt.Sprintf("制衡：弃置 %d 张牌并摸 %d 张牌", len(selected), len(selected)))
	case "kurou":
		g.loseHP(seat, 1)
	case "fanjian":
		foe := &g.Players[target]
		given := selected[0]
		g.removeDiscard(given)
		foe.Hand = append(foe.Hand, given)
		g.record(fmt.Sprintf("反间：%s 获得一张%s牌", foe.Name, suitName(g.effectiveSuit(seat, given))))
		suit := g.effectiveSuit(seat, given)
		discardIDs := []card{}
		for _, c := range foe.Hand {
			if g.effectiveSuit(target, c) == suit {
				discardIDs = append(discardIDs, c)
			}
		}
		if len(discardIDs) > 0 && foe.HP > 1 {
			for _, c := range discardIDs {
				g.removeCard(target, c)
				g.Discard = append(g.Discard, c)
			}
			g.afterHandLost(target)
			g.record(fmt.Sprintf("反间：%s 弃置了 %d 张%s牌", foe.Name, len(discardIDs), suitName(suit)))
		} else {
			g.loseHP(target, 1)
			g.record(fmt.Sprintf("反间：%s 失去 1 点体力", foe.Name))
		}
	case "lijian":
		males := make([]int, 0, 3)
		for i := range g.seatCount() {
			if i == seat || !g.alive(i) {
				continue
			}
			if role := roleByID(g.Players[i].Role); role != nil && role.Gender == "male" {
				males = append(males, i)
			}
		}
		first := target
		second := -1
		for _, m := range males {
			if m != first && !g.sameTeam(m, seat) {
				second = m
				break
			}
		}
		if second < 0 {
			for _, m := range males {
				if m != first {
					second = m
					break
				}
			}
		}
		if second >= 0 {
			g.record(fmt.Sprintf("离间：%s 与 %s 决斗", g.Players[first].Name, g.Players[second].Name))
			g.startPending("duel", first, second, 1)
			g.PendingDeclared = "duel"
			g.onDuel(first)
			g.onDuel(second)
		}
	case "jieyin":
		g.heal(seat, 1)
		if g.Players[target].HP < g.Players[target].MaxHP {
			g.heal(target, 1)
		}
		g.record(fmt.Sprintf("结姻：%s 与 %s 各回复 1 点体力", p.Name, g.Players[target].Name))
	case "chuli":
		g.takeSkillCards(seat, selected)
		var removed card
		if c, ok := g.randomCard(target); ok {
			removed = c
			g.removeCard(target, c)
			g.Discard = append(g.Discard, c)
			g.onCardLost(target, c)
		}
		g.record(fmt.Sprintf("除疠：%s 与 %s 各弃置一张牌", p.Name, g.Players[target].Name))
		if g.effectiveSuit(seat, selected[0]) == spade {
			g.draw(seat, 1)
		}
		if removed.ID != 0 && g.effectiveSuit(target, removed) == spade {
			g.draw(target, 1)
		}
	case "gongxin":
		foe := &g.Players[target]
		if len(foe.Hand) > 0 {
			index := rand.IntN(len(foe.Hand))
			c := foe.Hand[index]
			g.record(fmt.Sprintf("攻心：%s 观看了一张%s%s", p.Name, suitName(g.effectiveSuit(target, c)), rankName(cardRank(c))))
			if g.effectiveSuit(target, c) == heart {
				foe.Hand = slices.Delete(foe.Hand, index, index+1)
				g.Discard = append(g.Discard, c)
				g.record("攻心：弃置了这张红桃牌")
			}
		}
	case "qixi":
		if g.hasSkill(target, "qianxun") {
			return requestError{http.StatusConflict, "「谦逊」使奇袭无效"}
		}
		g.startTrick(seat, target, "dismantlement")
	case "guose":
		if !g.canIndulge(seat, target) {
			return requestError{http.StatusConflict, "该目标不能成为乐不思蜀的目标"}
		}
		copy := selected[0]
		g.removeDiscard(copy)
		g.PendingCard = &copy
		g.startTrick(seat, target, "indulgence")
	case "wusheng", "longdan", "spear":
		if g.distance(seat, target) > g.attackRange(seat) {
			return requestError{http.StatusConflict, "目标不在攻击范围内"}
		}
		p.SlashUsed++
		p.SlashPlayed = true
		g.LastDamageCard = nil
		g.startAttack(seat, target, nil)
	}
	return nil
}

// areaVictims 计算群体锦囊的合法目标。
func (g *room) areaVictims(source int, kind string) []int {
	victims := make([]int, 0, seatLimit)
	for i := range g.seatCount() {
		if !g.alive(i) {
			continue
		}
		if i == source && (kind == "savage_assault" || kind == "archery_attack") {
			continue
		}
		if kind == "savage_assault" && (g.hasSkill(i, "huoshou") || g.hasSkill(i, "juxiang")) {
			g.record(g.Players[i].Name + " 免疫了南蛮入侵")
			continue
		}
		victims = append(victims, i)
	}
	return victims
}

func (g *room) autoDiscardIDs(seat int) []int {
	p := &g.Players[seat]
	excess := max(0, len(p.Hand)-g.handLimitFor(seat))
	hand := p.Hand
	if excess > 0 && g.isComputer(seat) {
		hand = slices.Clone(hand)
		slices.SortStableFunc(hand, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
	}
	ids := make([]int, 0, excess)
	for _, c := range hand[:excess] {
		ids = append(ids, c.ID)
	}
	return ids
}

func (g *room) aiSkillCards(seat int, action skillAction) []int {
	if action.Max > 0 {
		hand := slices.Clone(g.Players[seat].Hand)
		slices.SortStableFunc(hand, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
		ids := make([]int, 0, action.Min)
		for _, c := range hand {
			if len(ids) >= action.Min {
				break
			}
			if _, ok := g.validSkillCards(seat, action, append(ids, c.ID)); ok {
				ids = append(ids, c.ID)
			}
		}
		if action.ID == "zhiheng" || action.ID == "rende" {
			return ids
		}
		return ids
	}
	if action.Cards == 0 {
		return []int{}
	}
	hand := slices.Clone(g.Players[seat].Hand)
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
	case "peach":
		return 9
	case "jink":
		return 8
	case "slash":
		return 6
	case "nullification":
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
