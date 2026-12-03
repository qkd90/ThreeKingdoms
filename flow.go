package main

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
)

func (g *room) applyPending(seat int, action move) error {
	if seat != g.PendingTarget {
		return requestError{http.StatusConflict, "请等待其他角色响应"}
	}
	if action.Action == "skill" {
		return g.useSkill(seat, action)
	}
	if action.Action == "question" {
		if g.PendingKind != "guhuo" {
			return requestError{http.StatusConflict, "当前不能质疑"}
		}
		g.resolveQuestion(seat)
		return nil
	}
	if action.Action == "accept" {
		g.acceptPending(seat)
		return nil
	}
	if action.Action != "play" {
		return requestError{http.StatusConflict, "请先完成当前响应"}
	}
	self := &g.Players[seat]
	index := slices.IndexFunc(self.Hand, func(c card) bool { return c.ID == action.CardID })
	if index < 0 {
		return requestError{http.StatusBadRequest, "这张牌不在你的手牌中"}
	}
	played := self.Hand[index]
	eff := g.playableAs(seat, played)
	if eff == "" {
		return requestError{http.StatusConflict, "这张牌不能用于当前响应"}
	}
	self.Hand = slices.Delete(self.Hand, index, index+1)
	g.record(fmt.Sprintf("%s 打出「%s」", self.Name, cardByID(played.Kind).Name))
	target := seat
	if eff == "strike" && g.PendingKind != "collateral" {
		target = g.PendingSource
	}
	g.recordCombat(combatEvent{Source: seat, Target: target, Card: played.Kind, Response: true})
	if g.PendingKind == "nullify" {
		owner, asked := g.PendingSource, g.PendingTarget
		aim, decl := g.PendingAim, g.PendingDeclared
		g.PendingNullCount++
		g.Discard = append(g.Discard, played)
		g.yajiaoCheck(seat, played)
		g.onCardLost(seat, played)
		g.setPending(pendingState{Kind: "nullify", Source: asked, Target: owner, Aim: aim, Declared: decl})
		if !g.canNullify(owner) {
			g.resolveNullify()
		}
		return nil
	}
	g.Discard = append(g.Discard, played)
	g.afterHandLost(seat)
	g.yajiaoCheck(seat, played)
	g.onCardLost(seat, played)
	kind := g.PendingKind
	switch kind {
	case "strike", "archery":
		if g.PendingGuard > 1 {
			g.PendingGuard--
			return nil
		}
		source := g.PendingSource
		g.advancePending()
		g.afterGuard(source, seat, played, kind)
	case "savage":
		g.advancePending()
	case "duel":
		if eff != "slash" {
			return requestError{http.StatusConflict, "决斗需要打出杀"}
		}
		if g.PendingGuard > 1 {
			g.PendingGuard--
			return nil
		}
		prevSource := g.PendingSource
		g.PendingTarget = prevSource
		g.PendingSource = seat
		guard := 1
		if g.hasSkill(seat, "wushuang") {
			guard = 2
		}
		g.PendingGuard = guard
	case "luanwu", "tiaoxin":
		g.advancePending()
	case "collateral":
		if eff != "slash" {
			return requestError{http.StatusConflict, "借刀杀人需要打出杀"}
		}
		source := g.PendingSource
		g.advancePending()
		g.startAttack(seat, source, &played)
	case "dying":
		g.heal(seat, 1)
		if g.Players[seat].HP > 0 {
			g.advancePending()
		}
	}
	return nil
}

func (g *room) yajiaoCheck(seat int, played card) {
	if g.Turn == seat || !g.hasSkill(seat, "yajiao") {
		return
	}
	revealed, ok := g.takeTop()
	if !ok {
		return
	}
	g.record(g.Players[seat].Name + " 发动「涯角」，展示牌堆顶一张牌")
	if cardByID(revealed.Kind).Type == cardByID(played.Kind).Type {
		g.Players[seat].Hand = append(g.Players[seat].Hand, revealed)
		g.record("「涯角」获得同类别的一张牌")
		return
	}
	g.Discard = append(g.Discard, revealed)
}

func (g *room) acceptPending(seat int) {
	kind, source := g.PendingKind, g.PendingSource
	damage, declared := g.PendingDamage, g.PendingDeclared
	pendingCard := g.PendingCard
	switch kind {
	case "nullify":
		g.resolveNullify()
		return
	case "dying":
		g.eliminate(source, seat)
		return
	case "guhuo":
		g.PendingCard = nil
		g.advancePending()
		if pendingCard != nil {
			g.resolveGuhuo(source, seat, *pendingCard, declared)
		}
		return
	}
	g.advancePending()
	switch kind {
	case "strike", "archery", "savage", "duel":
		g.damage(source, seat, damage, kind)
	case "luanwu":
		g.loseHP(seat, 1)
	case "tiaoxin":
		g.record(g.Players[seat].Name + " 未打出杀")
		g.randomDiscard(source, seat)
	case "collateral":
		if w := g.Players[seat].Weapon; w != nil {
			c := *w
			g.takeSlot(seat, c)
			g.Players[source].Hand = append(g.Players[source].Hand, c)
			g.record(fmt.Sprintf("%s 未使用杀，「%s」交给了 %s", g.Players[seat].Name, cardByID(c.Kind).Name, g.Players[source].Name))
		}
	}
}

func (g *room) endTurn(seat int, discardIDs []int) error {
	p := &g.Players[seat]
	limit := g.handLimitFor(seat)
	excess := max(0, len(p.Hand)-limit)
	if len(discardIDs) != excess {
		return requestError{http.StatusConflict, fmt.Sprintf("请选中 %d 张牌弃置", excess)}
	}
	if excess > 0 {
		kept := make([]card, 0, limit)
		discarded := make([]card, 0, excess)
		for _, c := range p.Hand {
			if slices.Contains(discardIDs, c.ID) {
				discarded = append(discarded, c)
			} else {
				kept = append(kept, c)
			}
		}
		if len(discarded) != excess {
			return requestError{http.StatusBadRequest, "所选弃牌包含重复或无效的牌"}
		}
		p.Hand = kept
		g.Discard = append(g.Discard, discarded...)
		g.TurnDiscards = append(g.TurnDiscards, discarded...)
		g.record(fmt.Sprintf("%s 弃置了 %d 张牌", p.Name, excess))
		g.afterHandLost(seat)
	}
	g.afterTurn(seat)
	if g.Phase != playing {
		return nil
	}
	g.changeIncarnation(seat)
	next := g.nextSeat(seat)
	if p.ExtraTurn {
		p.ExtraTurn = false
		next = seat
	}
	g.startTurn(next)
	return nil
}

func (g *room) afterTurn(seat int) {
	p := &g.Players[seat]
	if p.Jushou {
		p.FaceDown = true
		g.record(p.Name + " 发动「据守」，将武将牌翻面")
	}
	if g.hasSkill(seat, "benghuai") && p.HP > g.maxEnemyHP(seat) {
		g.record(p.Name + " 触发「崩坏」")
		if p.HP > 1 {
			g.loseHP(seat, 1)
		} else {
			p.MaxHP--
			p.HP = min(p.HP, p.MaxHP)
			g.checkDeath(seat, seat)
		}
	}
	if g.hasSkill(seat, "biyue") && g.Phase == playing {
		g.draw(seat, 1)
		g.record(p.Name + " 发动「闭月」，摸一张牌")
	}
	if g.hasSkill(seat, "tishen") {
		p.TishenHP = p.HP
	}
	if g.Phase != playing || len(g.TurnDiscards) == 0 {
		return
	}
	holder := -1
	for i := range g.seatCount() {
		if i != seat && g.alive(i) && g.hasSkill(i, "guzheng") {
			holder = i
			break
		}
	}
	if holder < 0 {
		return
	}
	owner := &g.Players[holder]
	returned := g.TurnDiscards[0]
	g.removeDiscard(returned)
	p.Hand = append(p.Hand, returned)
	g.record(owner.Name + " 发动「固政」，返还一张弃牌")
	for _, c := range g.TurnDiscards[1:] {
		g.removeDiscard(c)
		owner.Hand = append(owner.Hand, c)
	}
	if len(g.TurnDiscards) > 1 {
		g.record(fmt.Sprintf("%s 获得其余 %d 张弃牌", owner.Name, len(g.TurnDiscards)-1))
	}
}

func (g *room) startTurn(seat int) {
	for steps := 0; steps < g.seatCount()*2+2; steps++ {
		if !g.alive(seat) {
			seat = g.nextSeat(seat)
			continue
		}
		g.clearPending()
		g.Turn, g.TurnNumber = seat, g.TurnNumber+1
		g.AwaitingDraw = false
		g.TurnDiscards = nil
		p := &g.Players[seat]
		p.UsedSkills = nil
		p.SlashUsed = 0
		p.ExtraSlash = 0
		p.SlashPlayed = false
		p.NoStrike = false
		p.Drunk = false
		p.SkipDiscard = false
		p.SkipPlay = false
		p.SkipDraw = false
		p.Jushou = false
		p.Shuangxiong = false
		p.Zhaxiang = false
		p.Luoyi = false
		p.HandGiven = 0
		g.record(fmt.Sprintf("第 %d 回合，轮到 %s", g.TurnNumber, p.Name))
		if p.FaceDown {
			p.FaceDown = false
			g.record(p.Name + " 翻至正面并跳过本回合")
			seat = g.nextSeat(seat)
			continue
		}
		g.changeIncarnation(seat)
		g.awaken(seat)
		if g.Phase != playing || !g.alive(seat) {
			return
		}
		g.luoshen(seat)
		g.guanxing(seat)
		if g.hasSkill(seat, "yinghun") && p.HP < p.MaxHP {
			count := p.MaxHP - p.HP
			g.record(p.Name + " 发动「英魂」")
			if foe := g.defaultEnemy(seat); foe >= 0 {
				g.draw(foe, 1)
				for range count {
					if !g.randomDiscard(seat, foe) {
						break
					}
				}
			}
		}
		if g.Phase != playing {
			return
		}
		g.judgePhase(seat)
		if g.Phase != playing || !g.alive(seat) {
			return
		}
		count := 2
		if g.TurnNumber == 1 {
			count = 1
		}
		if g.hasSkill(seat, "yingzi") {
			count++
		}
		if p.SkipDraw {
			p.SkipDraw = false
			count = 0
		}
		g.DrawCount = count
		if count == 0 {
			return
		}
		if len(g.drawSkillActions(seat)) > 0 {
			g.AwaitingDraw = true
			return
		}
		g.normalDraw(seat)
		return
	}
}

func (g *room) judgePhase(seat int) {
	p := &g.Players[seat]
	if c, ok := p.removeDelayed("lightning"); ok {
		if judged, ok2 := g.judge(seat, "notLightning"); ok2 {
			danger := g.effectiveSuit(seat, judged) == spade && cardRank(judged) >= 2 && cardRank(judged) <= 9
			g.finishJudge(seat, judged)
			if danger {
				g.Discard = append(g.Discard, c)
				g.record(p.Name + " 的「闪电」生效")
				g.damage(-1, seat, 3, "thunder")
				if g.Phase != playing || !g.alive(seat) {
					return
				}
			} else {
				next := g.nextAliveSeat(seat)
				if next >= 0 {
					g.Players[next].Delayed = append(g.Players[next].Delayed, c)
					g.record("「闪电」移动到 " + g.Players[next].Name + " 的判定区")
				} else {
					g.Discard = append(g.Discard, c)
				}
			}
		} else {
			g.Discard = append(g.Discard, c)
		}
	}
	if c, ok := p.removeDelayed("indulgence"); ok {
		if judged, ok2 := g.judge(seat, "heart"); ok2 {
			bad := g.effectiveSuit(seat, judged) != heart
			g.finishJudge(seat, judged)
			if bad {
				p.SkipPlay = true
				g.record(p.Name + " 的「乐不思蜀」生效，跳过出牌阶段")
			}
		}
		g.Discard = append(g.Discard, c)
	}
	if c, ok := p.removeDelayed("supply_shortage"); ok {
		if judged, ok2 := g.judge(seat, "club"); ok2 {
			bad := g.effectiveSuit(seat, judged) != club
			g.finishJudge(seat, judged)
			if bad {
				p.SkipDraw = true
				g.record(p.Name + " 的「兵粮寸断」生效，跳过摸牌阶段")
			}
		}
		g.Discard = append(g.Discard, c)
	}
}

func (g *room) normalDraw(seat int) {
	g.AwaitingDraw = false
	g.draw(seat, g.DrawCount)
}

func (g *room) draw(seat, count int) {
	for range count {
		c, ok := g.takeTop()
		if !ok {
			return
		}
		g.Players[seat].Hand = append(g.Players[seat].Hand, c)
	}
}

func (g *room) takeTop() (card, bool) {
	if len(g.Deck) == 0 {
		if len(g.Discard) == 0 {
			return card{}, false
		}
		g.Deck, g.Discard = g.Discard, nil
		rand.Shuffle(len(g.Deck), func(i, j int) { g.Deck[i], g.Deck[j] = g.Deck[j], g.Deck[i] })
		g.record("弃牌堆已洗回牌堆")
	}
	last := len(g.Deck) - 1
	c := g.Deck[last]
	g.Deck = g.Deck[:last]
	return c, true
}

func (g *room) record(message string) {
	const logLimit = 80
	if len(g.Log) >= logLimit {
		copy(g.Log, g.Log[len(g.Log)-logLimit+1:])
		g.Log = g.Log[:logLimit-1]
	}
	g.Log = append(g.Log, message)
}

// 电脑可在同一次房间更新中连续行动，保留一段有序的公开出牌记录。
func (g *room) recordCombat(event combatEvent) {
	const eventLimit = 32
	event.ID = 1
	if n := len(g.CombatEvents); n > 0 {
		event.ID = g.CombatEvents[n-1].ID + 1
	}
	if len(g.CombatEvents) >= eventLimit {
		copy(g.CombatEvents, g.CombatEvents[len(g.CombatEvents)-eventLimit+1:])
		g.CombatEvents = g.CombatEvents[:eventLimit-1]
	}
	g.CombatEvents = append(g.CombatEvents, event)
}

/* ---------------- AI ---------------- */

func (g *room) aiSkillTarget(seat int, action skillAction) int {
	switch action.Aim {
	case "enemy":
		if t := g.defaultEnemy(seat); t >= 0 {
			return t
		}
	case "other":
		if t := g.allyTarget(seat); t >= 0 {
			return t
		}
	}
	return seat
}

func (g *room) aiAttackTarget(seat int) int {
	best, bestHP := -1, 0
	for _, foe := range g.enemies(seat) {
		if g.distance(seat, foe) > g.attackRange(seat) {
			continue
		}
		if g.hasSkill(foe, "kongcheng") && len(g.Players[foe].Hand) == 0 {
			continue
		}
		hp := g.Players[foe].HP
		if best < 0 || hp < bestHP {
			best, bestHP = foe, hp
		}
	}
	return best
}

func (g *room) runAI() error {
	if !g.Solo && !g.TwoVTwo {
		return nil
	}
	for steps := 0; steps < 1200; steps++ {
		seat := g.aiSeat()
		if seat < 0 {
			return nil
		}
		if g.Phase == choosing {
			pool := g.Choices[seat]
			if len(pool) == 0 {
				for i := range roles {
					pool = append(pool, roles[i].ID)
				}
			}
			role := pool[rand.IntN(len(pool))]
			if err := g.apply(seat, move{Action: "choose", Role: role}); err != nil {
				return err
			}
			continue
		}
		if g.Phase != playing {
			return nil
		}
		self := &g.Players[seat]
		if g.Pending {
			if g.PendingKind == "guhuo" && self.HP > 1 {
				if err := g.apply(seat, move{Action: "question"}); err != nil {
					return err
				}
				continue
			}
			actions := g.skillActions(seat)
			if len(actions) > 0 {
				ids := g.aiSkillCards(seat, actions[0])
				action := move{Action: "skill", Skill: actions[0].ID, Choice: actions[0].Choice, CardIDs: ids, Target: g.aiSkillTarget(seat, actions[0])}
				if err := g.apply(seat, action); err != nil {
					return err
				}
				continue
			}
			response := -1
			for i, c := range self.Hand {
				if g.canPlay(seat, c) && (response < 0 || aiCardValue(c) < aiCardValue(self.Hand[response])) {
					response = i
				}
			}
			action := move{Action: "accept"}
			if response >= 0 {
				action = move{Action: "play", CardID: self.Hand[response].ID}
			}
			if err := g.apply(seat, action); err != nil {
				return err
			}
			continue
		}
		if g.Turn != seat {
			return nil
		}
		if g.AwaitingDraw {
			actions := g.drawSkillActions(seat)
			var chosen *skillAction
			for _, id := range []string{"tuxi", "luoyi", "zaiqi", "shensu", "shuangxiong", "qiaobian", "haoshi"} {
				for i := range actions {
					if actions[i].ID == id && (id != "haoshi" || len(self.Hand) <= 3) {
						chosen = &actions[i]
						break
					}
				}
				if chosen != nil {
					break
				}
			}
			if chosen == nil {
				if err := g.apply(seat, move{Action: "draw"}); err != nil {
					return err
				}
				continue
			}
			action := move{Action: "skill", Skill: chosen.ID, Choice: chosen.Choice, CardIDs: g.aiSkillCards(seat, *chosen), Target: g.aiSkillTarget(seat, *chosen)}
			if err := g.apply(seat, action); err != nil {
				return err
			}
			continue
		}
		if self.SkipPlay {
			if err := g.apply(seat, move{Action: "end", DiscardID: g.autoDiscardIDs(seat)}); err != nil {
				return err
			}
			continue
		}

		enemySeat := g.defaultEnemy(seat)
		attackSeat := g.aiAttackTarget(seat)
		actions := g.skillActions(seat)
		var skill move
		for _, id := range []string{"kurou", "zhiheng", "guanxing", "rende", "yijue", "qiangxi", "quhu", "tianyi", "jiuchi", "huoji", "luanji", "shuangxiong", "duanliang", "luanwu", "jixi", "tiaoxin", "guhuo", "fanjian", "lijian", "jieyin", "chuli", "gongxin", "lianhuan", "zhijian", "qixi", "guose", "wusheng", "longdan", "jushou", "qiaobian"} {
			if slices.Contains(self.UsedSkills, id) {
				continue
			}
			switch id {
			case "tianyi":
				if len(self.Hand) < 2 || !slices.ContainsFunc(self.Hand, func(c card) bool { return c.Kind == "slash" }) {
					continue
				}
			case "jiuchi":
				if !slices.ContainsFunc(self.Hand, func(c card) bool { return c.Kind == "slash" && g.canPlay(seat, c) }) {
					continue
				}
			case "lianhuan":
				if len(g.Deck)+len(g.Discard) == 0 {
					continue
				}
			case "jushou":
				if len(self.Hand) > 3 {
					continue
				}
			case "qiaobian":
				if len(self.Hand) <= 5 {
					continue
				}
			case "kurou":
				if self.HP <= 1 || len(self.Hand) == 0 {
					continue
				}
			case "zhiheng":
				if len(self.Hand) < 2 {
					continue
				}
			case "rende":
				if len(self.Hand) == 0 || len(g.allies(seat)) == 0 {
					continue
				}
			case "zhijian":
				if len(g.allies(seat)) == 0 {
					continue
				}
			case "jieyin":
				if self.HP >= self.MaxHP {
					continue
				}
				male := -1
				for i := range g.seatCount() {
					if i == seat || !g.alive(i) || g.Players[i].HP >= g.Players[i].MaxHP {
						continue
					}
					if role := roleByID(g.Players[i].Role); role != nil && role.Gender == "male" && g.sameTeam(i, seat) {
						male = i
						break
					}
				}
				if male < 0 {
					continue
				}
			}
			for _, action := range actions {
				if action.ID != id {
					continue
				}
				if id == "qiangxi" && action.Choice == "hp" && (self.HP <= 1 || (self.HP == 2 && enemySeat >= 0 && g.Players[enemySeat].HP > 1)) {
					continue
				}
				ids := g.aiSkillCards(seat, action)
				if action.Max > 0 {
					if len(ids) < action.Min {
						continue
					}
				} else if len(ids) != action.Cards {
					continue
				}
				if id == "tianyi" && !slices.ContainsFunc(self.Hand, func(c card) bool {
					return c.Kind == "slash" && !slices.Contains(ids, c.ID)
				}) {
					continue
				}
				skill = move{Action: "skill", Skill: action.ID, Choice: action.Choice, CardIDs: ids, Target: g.aiSkillTarget(seat, action)}
				break
			}
			if skill.Action != "" {
				break
			}
		}
		if skill.Action != "" {
			if err := g.apply(seat, skill); err != nil {
				return err
			}
			if !slices.Contains(self.UsedSkills, skill.Skill) {
				self.UsedSkills = append(self.UsedSkills, skill.Skill)
			}
			continue
		}
		priority := []string{"peach", "crossbow", "double_sword", "qinggang_sword", "ice_sword", "blade", "spear", "axe", "halberd", "kylin_bow", "eight_diagram", "renwang_shield", "jueying", "dilu", "zhuahuangfeidian", "chitu", "dayuan", "zixing", "ex_nihilo", "amazing_grace", "god_salvation", "snatch", "dismantlement", "duel", "savage_assault", "archery_attack", "slash", "indulgence"}
		if enemySeat >= 0 && self.HP <= 1 {
			priority[0], priority[26] = priority[26], priority[0]
		}
		played := false
		for _, kind := range priority {
			if kind == "slash" && attackSeat < 0 {
				continue
			}
			if isEquipKind(kind) {
				slot := self.slot(kind)
				if slot != nil && *slot != nil {
					continue
				}
			}
			for _, c := range self.Hand {
				if c.Kind != kind || !g.canPlay(seat, c) {
					continue
				}
				mv := move{Action: "play", CardID: c.ID}
				switch kind {
				case "slash":
					mv.Target = attackSeat
				case "snatch", "dismantlement", "duel", "indulgence", "collateral":
					mv.Target = enemySeat
				}
				if kind == "snatch" && enemySeat >= 0 && !g.canSnatch(seat, enemySeat) {
					continue
				}
				if kind == "indulgence" && enemySeat >= 0 && !g.canIndulge(seat, enemySeat) {
					continue
				}
				if err := g.apply(seat, mv); err != nil {
					return err
				}
				played = true
				break
			}
			if played {
				break
			}
		}
		if played {
			continue
		}

		if err := g.apply(seat, move{Action: "end", DiscardID: g.autoDiscardIDs(seat)}); err != nil {
			return err
		}
	}
	return fmt.Errorf("电脑行动超过结算上限")
}
