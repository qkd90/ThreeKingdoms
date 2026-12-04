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
	if g.PendingKind == teamTurn {
		if action.Action != teamTurn || !slices.Contains(g.threeVThreeAvailable(g.teamIndex(seat)), action.Target) {
			return requestError{http.StatusBadRequest, "请选择本轮尚未行动的己方角色"}
		}
		m := g.ThreeVThree
		m.RegularSeat, m.Acted[action.Target] = action.Target, true
		g.startTurn(action.Target)
		return nil
	}
	if action.Action == "skill" {
		return g.useSkill(seat, action)
	}
	if action.Action == "grace" {
		return g.pickGrace(seat, action.CardID)
	}
	if action.Action == "question" {
		if g.PendingKind != "guhuo" {
			return requestError{http.StatusConflict, "当前不能质疑"}
		}
		g.resolveQuestion(seat)
		return nil
	}
	if action.Action == "accept" {
		if g.PendingKind == "yijue" {
			return requestError{http.StatusConflict, "请展示一张手牌"}
		}
		if g.PendingKind == "liyu-duel" {
			return requestError{http.StatusConflict, "请选择利驭的决斗目标"}
		}
		if g.PendingKind == "quhu-damage" {
			return requestError{http.StatusConflict, "请选择驱虎的伤害目标"}
		}
		if g.PendingKind == "benghuai" {
			return requestError{http.StatusConflict, "请选择崩坏的结算方式"}
		}
		if g.PendingKind == "jushou-pick" {
			return requestError{http.StatusConflict, "请选择据守需处理的一张手牌"}
		}
		g.acceptPending(seat)
		return nil
	}
	if action.Action != "play" {
		return requestError{http.StatusConflict, "请先完成当前响应"}
	}
	self := &g.Players[seat]
	index := slices.IndexFunc(self.Hand, func(c card) bool { return c.ID == action.CardID })
	var played card
	if index >= 0 {
		played = self.Hand[index]
	} else {
		for _, c := range self.equipment() {
			if c.ID == action.CardID && g.canRespondWithEquipment(seat, c) {
				played = c
				break
			}
		}
		if played.ID == 0 {
			return requestError{http.StatusBadRequest, "这张牌不能用于当前响应"}
		}
	}
	eff := g.playableAs(seat, played)
	if eff == "" {
		return requestError{http.StatusConflict, "这张牌不能用于当前响应"}
	}
	chaosTarget := -1
	if g.PendingKind == "luanwu" {
		targets := g.chaosTargets(seat)
		switch {
		case len(targets) == 1:
			chaosTarget = targets[0]
		case slices.Contains(targets, action.Target):
			chaosTarget = action.Target
		default:
			return requestError{http.StatusBadRequest, "请选择一名距离最近且可被杀指定的角色"}
		}
	}
	if g.PendingKind == "yijue" {
		owner := g.PendingSource
		g.record(fmt.Sprintf("%s 为「义绝」展示了 %s%s", self.Name, suitName(g.effectiveSuit(seat, played)), rankName(played.rank())))
		if g.isBlack(seat, played) {
			self.YijueTurn = g.TurnNumber + 1
			g.record(self.Name + " 本回合不能使用或打出手牌，非锁定技失效")
			g.advancePending()
		} else {
			g.removeCard(seat, played)
			g.receiveCards(owner, played)
			g.onCardLost(seat, played)
			if self.HP < self.MaxHP {
				g.setPending(pendingState{Kind: "yijue-heal", Source: seat, Target: owner, Aim: seat, Declared: "yijue"})
			} else {
				g.advancePending()
			}
		}
		return nil
	}
	if index >= 0 {
		self.Hand = slices.Delete(self.Hand, index, index+1)
	} else {
		g.takeSlot(seat, played)
	}
	g.record(fmt.Sprintf("%s 打出「%s」", self.Name, cardByID(played.Kind).Name))
	target := seat
	switch g.PendingKind {
	case "strike", "archery", "savage", "duel", "luanwu", "tiaoxin", "collateral", "nullify":
		target = g.PendingSource
	}
	if chaosTarget >= 0 {
		target = chaosTarget
	}
	if g.hasSkill(seat, "longdan") && ((eff == "jink" && played.Kind == "slash") || (eff == "slash" && played.Kind == "jink")) {
		g.chongzhen(seat, target)
	}
	g.recordCombat(combatEvent{Source: seat, Target: target, Card: played.Kind, Suit: played.suit(), Rank: played.rank(), Response: true})
	if eff == "jink" || eff == "slash" {
		delete(g.PublicPasses[seat], eff)
	}
	if g.PendingKind == "nullify" {
		owner, asked := g.PendingSource, g.PendingTarget
		aim, decl := g.PendingAim, g.PendingDeclared
		g.PendingNullCount++
		g.discardPublic(played)
		g.yajiaoCheck(seat, played)
		g.onCardLost(seat, played)
		g.setPending(pendingState{Kind: "nullify", Source: asked, Target: owner, Aim: aim, Declared: decl})
		if !g.canNullify(owner) {
			g.resolveNullify()
		}
		return nil
	}
	g.discardPublic(played)
	if index >= 0 {
		g.afterHandLost(seat)
		g.yajiaoCheck(seat, played)
	}
	g.onCardLost(seat, played)
	kind := g.PendingKind
	switch kind {
	case "double_sword":
		g.record(fmt.Sprintf("%s 为「雌雄双股剑」弃置一张手牌", self.Name))
		g.advancePending()
		return nil
	case "strike", "archery":
		if kind == "strike" && index >= 0 && played.Kind == "jink" && g.Turn != seat &&
			g.alive(g.PendingSource) && !g.sameTeam(seat, g.PendingSource) {
			g.triggerYijiang(seat, yjDodge, yijiangContext{other: g.PendingSource, card: &played})
		}
		if g.PendingGuard > 1 {
			g.PendingGuard--
			return nil
		}
		source := g.PendingSource
		g.Pending = false
		g.afterGuard(source, seat, played, kind)
		if !g.Pending {
			g.advancePending()
		}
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
	case "luanwu":
		g.Pending = false
		g.startAttack(seat, chaosTarget, &played)
		if !g.Pending {
			g.advancePending()
		}
	case "collateral":
		if eff != "slash" {
			return requestError{http.StatusConflict, "当前响应需要打出杀"}
		}
		victim := g.PendingAim
		g.Pending = false
		if victim >= 0 && g.alive(victim) {
			g.startAttack(seat, victim, &played)
		}
		if !g.Pending {
			g.advancePending()
		}
	case "tiaoxin":
		if eff != "slash" {
			return requestError{http.StatusConflict, "当前响应需要打出杀"}
		}
		source := g.PendingSource
		g.Pending = false
		g.startAttack(seat, source, &played)
		if !g.Pending {
			g.advancePending()
		}
	case "dying":
		dying := g.PendingAim
		g.heal(dying, 1)
		g.record(fmt.Sprintf("%s 用「%s」救了 %s", self.Name, cardByID(played.Kind).Name, g.Players[dying].Name))
		if g.Players[dying].HP > 0 {
			g.PendingQueue = slices.DeleteFunc(g.PendingQueue, func(spec pendingState) bool {
				return spec.Kind == "dying" && spec.Aim == dying
			})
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
		g.receiveCards(seat, revealed)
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
		dying := g.PendingAim
		if slices.ContainsFunc(g.PendingQueue, func(spec pendingState) bool {
			return spec.Kind == "dying" && spec.Aim == dying
		}) {
			g.advancePending()
			return
		}
		g.Pending = false
		g.eliminate(source, dying)
		if g.Phase == playing && !g.Pending {
			g.advancePending()
		}
		return
	case "double_sword":
		g.draw(source, 1)
		g.record(fmt.Sprintf("「雌雄双股剑」：%s 摸一张牌", g.Players[source].Name))
		g.advancePending()
		return
	case "grace":
		if c, ok := g.aiGracePick(); ok {
			g.takeGraceCard(seat, slices.IndexFunc(g.GracePool, func(x card) bool { return x.ID == c.ID }))
		}
		g.advancePending()
		return
	case "shensu-judge", "qiaobian-judge":
		g.resetPending()
		g.finishPreparation(seat)
		return
	case "guhuo":
		g.PendingCard = nil
		g.advancePending()
		if pendingCard != nil {
			g.resolveGuhuo(source, seat, *pendingCard, declared, false)
		}
		return
	}
	g.Pending = false
	switch kind {
	case "strike", "archery", "savage", "duel":
		if kind == "duel" && source >= 0 && g.alive(source) && g.Players[source].Luoyi {
			damage++
		}
		p := &g.Players[seat]
		if g.PendingGuard <= 1 && p.HP <= damage+1 && len(p.Hand) > 0 {
			reply := "slash"
			if kind == "strike" || kind == "archery" {
				reply = "jink"
			}
			if g.PublicPasses == nil {
				g.PublicPasses = make(map[int]map[string]publicPass)
			}
			if g.PublicPasses[seat] == nil {
				g.PublicPasses[seat] = make(map[string]publicPass)
			}
			g.PublicPasses[seat][reply] = publicPass{Turn: g.TurnNumber, HandCount: len(p.Hand)}
		}
		g.damage(source, seat, damage, kind)
	case "tianxiang":
		g.dealDamage(source, seat, damage, declared, false, g.PendingPropagated)
	case "luanwu":
		g.loseHP(seat, 1)
	case "fanjian":
		g.record(g.Players[seat].Name + " 因「反间」选择失去 1 点体力")
		g.loseHP(seat, 1)
	case "tiaoxin":
		g.record(g.Players[seat].Name + " 未打出杀")
		g.randomDiscard(source, seat)
	case "collateral":
		if w := g.Players[seat].Weapon; w != nil {
			c := *w
			g.takeSlot(seat, c)
			g.receiveCards(source, c)
			g.record(fmt.Sprintf("%s 未使用杀，「%s」交给了 %s", g.Players[seat].Name, cardByID(c.Kind).Name, g.Players[source].Name))
		}
	}
	if !g.Pending {
		g.advancePending()
	}
}

func (g *room) endTurn(seat int, discardIDs []int) error {
	if g.zhuhaiTrigger(seat) {
		g.ResumeEnd = true
		g.ResumeDiscard = discardIDs
		return nil
	}
	p := &g.Players[seat]
	if !p.SkipDiscard && !slices.Contains(p.UsedSkills, "discard-phase-entry") && g.offerPhaseSkill(seat, "discard") {
		p.UsedSkills = append(p.UsedSkills, "discard-phase-entry")
		g.ResumeEnd = true
		g.ResumeDiscard = discardIDs
		return nil
	}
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
	g.triggerYijiang(seat, yjEnd, yijiangContext{})
	g.offerQingjian()
	if g.Pending {
		g.ResumeNextTurn = true
		return nil
	}
	g.changeIncarnation(seat)
	g.startTurn(g.nextTurnSeat(seat))
	return nil
}

func (g *room) afterTurn(seat int) {
	p := &g.Players[seat]
	if p.Jushou || g.hasSkill(seat, "jushou") {
		kind := "jushou-offer"
		if p.Jushou {
			kind = "jushou-pick"
			p.FaceDown = !p.FaceDown
			g.draw(seat, 4)
		}
		p.Jushou = false
		if kind == "jushou-offer" || len(p.Hand) > 0 {
			g.setPending(pendingState{Kind: kind, Source: seat, Target: seat, Aim: seat, Declared: "jushou"})
		}
	}
	if g.hasSkill(seat, "benghuai") {
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && g.Players[other].HP < p.HP {
				g.record(p.Name + " 触发「崩坏」")
				g.setPending(pendingState{Kind: "benghuai", Source: seat, Target: seat, Aim: seat, Declared: "benghuai"})
				break
			}
		}
	}
	if g.hasSkill(seat, "biyue") && g.Phase == playing {
		g.draw(seat, 1)
		g.record(p.Name + " 发动「闭月」，摸一张牌")
	}
	if g.hasSkill(seat, "biyue_jie") && g.Phase == playing {
		count := 1
		if len(p.Hand) == 0 {
			count = 2
		}
		g.draw(seat, count)
		g.record(fmt.Sprintf("%s 发动「闭月」，摸 %d 张牌", p.Name, count))
	}
	if g.Phase == playing && g.alive(seat) {
		g.awakenQinxue(seat)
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
	g.receiveCards(seat, returned)
	g.record(owner.Name + " 发动「固政」，返还一张弃牌")
	for _, c := range g.TurnDiscards[1:] {
		g.removeDiscard(c)
		g.receiveCards(holder, c)
	}
	if len(g.TurnDiscards) > 1 {
		g.record(fmt.Sprintf("%s 获得其余 %d 张弃牌", owner.Name, len(g.TurnDiscards)-1))
	}
}

func (g *room) startTurn(seat int) {
	for steps := 0; steps < g.seatCount()*2+2 && g.Phase == playing; steps++ {
		if battle := g.Hulao; battle != nil {
			if battle.Reshuffles >= hulaoReshuffleCap {
				battle.SupplyEnded = true
				g.record("第二次洗牌后的回合已结束，联军补给耗尽")
				g.finish(hulaoBossSeat, 0)
				return
			}
			if g.startHulaoFinale() {
				return
			}
			if seat == -1 {
				seat = g.nextHulaoTurn()
			}
		} else if seat == -1 && g.ThreeVThree != nil {
			seat = g.nextThreeVThreeTurn()
			if seat == -1 {
				return
			}
		}
		if !g.alive(seat) {
			if seat < 0 {
				return
			}
			if g.ThreeVThree != nil || g.Hulao != nil {
				seat = g.nextTurnSeat(seat)
			} else {
				seat = g.nextSeat(seat)
			}
			continue
		}
		g.clearPending()
		g.Turn, g.TurnNumber = seat, g.TurnNumber+1
		g.AwaitingDraw = false
		g.TurnDiscards = nil
		g.ZhuhaiDone = false
		g.ResumeEnd = false
		g.ResumeNextTurn = false
		g.QingjianBonus = 0
		p := &g.Players[seat]
		p.UsedSkills = nil
		p.SlashUsed = 0
		p.ExtraSlash = 0
		if g.Hulao != nil && g.Hulao.Stage == 2 && seat == hulaoBossSeat {
			p.ExtraSlash = 1
		}
		p.SlashPlayed = false
		p.NoStrike = false
		p.TianyiWon = false
		p.QiangxiTargets = nil
		p.Drunk = false
		p.SkipDiscard = false
		p.SkipPlay = false
		p.SkipDraw = false
		p.Jushou = false
		p.Shuangxiong = false
		p.Zhaxiang = false
		p.Luoyi = false
		p.HandGiven = 0
		p.DealtDamage = false
		p.PaoxiaoBonus = false
		p.LuoshenFree = false
		p.ShizhanUsed = 0
		g.record(fmt.Sprintf("第 %d 回合，轮到 %s", g.TurnNumber, p.Name))
		if p.FaceDown {
			p.FaceDown = false
			g.record(p.Name + " 翻至正面并跳过本回合")
			seat = g.nextTurnSeat(seat)
			continue
		}
		g.changeIncarnation(seat)
		g.awaken(seat)
		if g.Phase != playing || !g.alive(seat) {
			return
		}
		g.triggerYijiang(seat, yjPrepare, yijiangContext{})
		if g.startHulaoFinale() {
			return
		}
		g.luoshen(seat)
		if g.startHulaoFinale() {
			return
		}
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
		if g.Phase != playing || g.startHulaoFinale() {
			return
		}
		if !g.offerPhaseSkill(seat, "judge") {
			g.finishPreparation(seat)
		}
		g.startHulaoFinale()
		return
	}
}

func (g *room) offerPhaseSkill(seat int, phase string) bool {
	if g.Pending || (phase == "play" && g.Players[seat].SkipPlay) {
		return false
	}
	for _, skill := range []string{"shensu", "qiaobian"} {
		if !g.hasSkill(seat, skill) {
			continue
		}
		g.setPending(pendingState{Kind: skill + "-" + phase, Source: seat, Target: seat, Aim: seat, Declared: skill})
		if len(g.skillActions(seat)) > 0 {
			return true
		}
		g.resetPending()
	}
	return false
}

func (g *room) finishPreparation(seat int, skipJudge ...bool) {
	if g.Hulao.shiftPending() {
		return
	}
	if len(skipJudge) == 0 || !skipJudge[0] {
		g.judgePhase(seat)
	}
	if g.Phase != playing || !g.alive(seat) || g.Hulao.shiftPending() {
		return
	}
	if g.Pending {
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-judgment", Target: seat})
		return
	}
	p := &g.Players[seat]
	count := 2
	if g.TurnNumber == 1 && g.ThreeVThree == nil && g.Hulao == nil {
		count = 1
	}
	if g.Hulao != nil && seat == hulaoBossSeat {
		if g.Hulao.Stage == 1 {
			// 守关阶段会连续穿插多个吕布回合，减少单次补牌。
			count = 1
		} else {
			count += min(2, len(g.enemies(seat)))
		}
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
		g.offerPhaseSkill(seat, "play")
		return
	}
	if len(g.drawSkillActions(seat)) > 0 {
		g.AwaitingDraw = true
		return
	}
	g.normalDraw(seat)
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
				g.recordCombat(combatEvent{Type: "lightning", Source: seat, Target: seat, Card: "lightning"})
				g.LastDamageCard = &c
				g.damage(-1, seat, 3, "thunder")
				if g.Phase != playing || !g.alive(seat) || g.Pending {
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
	if g.Hulao.shiftPending() {
		return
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
	if g.Hulao.shiftPending() {
		return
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
	drawing := g.DrawingSeat
	g.DrawingSeat = seat + 1
	g.draw(seat, g.DrawCount)
	g.DrawingSeat = drawing
	g.triggerYijiang(seat, yjDrawPhase, yijiangContext{})
	if !g.Hulao.shiftPending() {
		g.offerPhaseSkill(seat, "play")
	}
}

func (g *room) draw(seat, count int) {
	var drawn []card
	for range count {
		c, ok := g.takeTop()
		if !ok {
			break
		}
		drawn = append(drawn, c)
	}
	g.receiveCards(seat, drawn...)
}

func (g *room) receiveCards(seat int, cards ...card) {
	if len(cards) == 0 {
		return
	}
	p := &g.Players[seat]
	p.Hand = append(p.Hand, cards...)
	if g.Phase == playing && g.TurnNumber > 0 && g.DrawingSeat != seat+1 &&
		p.QingjianTurn != g.TurnNumber+1 && g.hasSkill(seat, "qingjian") && !slices.Contains(g.QingjianQueue, seat) {
		g.QingjianQueue = append(g.QingjianQueue, seat)
	}
}

func (g *room) offerQingjian() {
	if g.Phase != playing || (g.Pending && g.PendingKind == "qingjian") {
		return
	}
	for len(g.QingjianQueue) > 0 {
		seat := g.QingjianQueue[0]
		g.QingjianQueue = g.QingjianQueue[1:]
		p := &g.Players[seat]
		if !g.alive(seat) || p.QingjianTurn == g.TurnNumber+1 || !g.hasSkill(seat, "qingjian") ||
			len(p.Hand)+len(p.equipment()) == 0 || !g.hasOtherSeat(seat, func(int) bool { return true }) {
			continue
		}
		if g.Pending {
			g.PendingQueue = append([]pendingState{g.currentSpec()}, g.PendingQueue...)
		}
		g.setPending(pendingState{Kind: "qingjian", Source: seat, Target: seat, Aim: seat, Declared: "qingjian"})
		return
	}
}

func (g *room) takeTop() (card, bool) {
	if len(g.Deck) == 0 {
		if len(g.Discard) == 0 {
			return card{}, false
		}
		g.Deck, g.Discard = g.Discard, nil
		g.PublicDiscards = nil
		rand.Shuffle(len(g.Deck), func(i, j int) { g.Deck[i], g.Deck[j] = g.Deck[j], g.Deck[i] })
		g.record("弃牌堆已洗回牌堆")
		if battle := g.Hulao; battle != nil && g.Phase == playing {
			battle.Reshuffles++
			if battle.Stage == 1 && battle.Shift == "" {
				battle.Shift = "shuffle"
			}
			if battle.Reshuffles == hulaoReshuffleCap {
				g.record("联军补给告急，本回合结束时将判负")
			}
		}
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
	if len(action.EligibleTargets) > 0 {
		if foe := g.defaultEnemy(seat); slices.Contains(action.EligibleTargets, foe) {
			return foe
		}
		return action.EligibleTargets[0]
	}
	if action.Choice == "slash" {
		if target := g.aiAttackTarget(seat); target >= 0 {
			return target
		}
		if action.ID == "wusheng" {
			for _, target := range g.enemies(seat) {
				if !g.slashProhibited(seat, target) && !(g.hasSkill(target, "kongcheng") && len(g.Players[target].Hand) == 0) {
					return target
				}
			}
		}
	}
	switch action.Aim {
	case "enemy":
		if t := g.defaultEnemy(seat); t >= 0 {
			return t
		}
	case "any":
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
		if !(g.Turn == seat && g.Players[seat].TianyiWon) && g.distance(seat, foe) > g.attackRange(seat) {
			continue
		}
		if g.hasSkill(foe, "kongcheng") && len(g.Players[foe].Hand) == 0 {
			continue
		}
		if g.slashProhibited(seat, foe) {
			continue
		}
		hp := g.Players[foe].HP
		if best < 0 || hp < bestHP {
			best, bestHP = foe, hp
		}
	}
	return best
}

func (g *room) chooseAI() error {
	for g.Phase == choosing && g.ThreeVThree == nil {
		seat := g.aiSeat()
		if seat < 0 {
			break
		}
		pool := g.Choices[seat]
		if len(pool) == 0 {
			break
		}
		role := pool[rand.IntN(len(pool))]
		if err := g.apply(seat, move{Action: "choose", Role: role}); err != nil {
			return err
		}
	}
	return nil
}

func (g *room) stepAI(seat, difficulty int) error {
	if m := g.ThreeVThree; m != nil && g.Phase == choosing {
		action := move{Action: m.Stage}
		switch m.Stage {
		case draftPick:
			action.Role = m.Pool[rand.IntN(len(m.Pool))]
		case deployTeam:
			action.Roles = m.Picks[g.teamIndex(seat)][:threeVThreeTeamSize]
		case openBattle:
			action.Target = seat
		}
		return g.apply(seat, action)
	}
	self := &g.Players[seat]
	if difficulty >= aiExpert {
		if g.Pending {
			if action, chosen := g.aiTactics(seat, difficulty).response(); chosen {
				return g.apply(seat, action)
			}
		} else if !g.AwaitingDraw && !self.SkipPlay {
			return g.apply(seat, g.aiTactics(seat, difficulty).play())
		}
	}
	if g.Pending {
		if g.PendingKind == teamTurn {
			choices := g.threeVThreeAvailable(g.teamIndex(seat))
			return g.apply(seat, move{Action: teamTurn, Target: choices[0]})
		}
		if g.PendingKind == "grace" {
			if c, ok := g.aiGracePick(); ok {
				return g.apply(seat, move{Action: "grace", CardID: c.ID})
			}
			return g.apply(seat, move{Action: "accept"})
		}
		if g.PendingKind == "dying" && g.PendingAim != seat && !g.sameTeam(seat, g.PendingAim) {
			return g.apply(seat, move{Action: "accept"})
		}
		if g.PendingKind == "yijue-heal" && !g.sameTeam(seat, g.PendingAim) {
			return g.apply(seat, move{Action: "accept"})
		}
		if g.PendingKind == "liyu-take" && g.sameTeam(seat, g.PendingAim) {
			return g.apply(seat, move{Action: "accept"})
		}
		if g.PendingKind == "qingjian" && len(g.allies(seat)) == 0 {
			return g.apply(seat, move{Action: "accept"})
		}
		if (g.PendingKind == "shensu-judge" && len(self.Hand) < 3 && len(self.Delayed) == 0) ||
			(g.PendingKind == "shensu-play" && slices.ContainsFunc(self.Hand, func(c card) bool { return c.Kind == "slash" })) ||
			(g.PendingKind == "shensu-discard" && len(self.Hand) <= g.handLimitFor(seat)) {
			return g.apply(seat, move{Action: "accept"})
		}
		if (g.PendingKind == "qiaobian-judge" && len(self.Delayed) == 0) ||
			g.PendingKind == "qiaobian-play" ||
			(g.PendingKind == "qiaobian-discard" && len(self.Hand)-g.handLimitFor(seat) < 2) {
			return g.apply(seat, move{Action: "accept"})
		}
		if g.PendingKind == "jushou-offer" && len(self.Hand) > 3 {
			return g.apply(seat, move{Action: "accept"})
		}
		if g.PendingKind == "fanjian" && self.HP > 1 {
			count := 0
			for _, c := range append(slices.Clone(self.Hand), self.equipment()...) {
				if g.effectiveSuit(seat, c) == g.PendingDeclared {
					count++
				}
			}
			if count > 2 {
				return g.apply(seat, move{Action: "accept"})
			}
		}
		if g.PendingKind == "fenwei" {
			var targets []int
			hostile := g.PendingDeclared == "savage_assault" || g.PendingDeclared == "archery_attack"
			if actions := g.skillActions(seat); len(actions) > 0 {
				for _, candidate := range actions[0].EligibleTargets {
					if g.sameTeam(seat, candidate) == hostile {
						targets = append(targets, candidate)
					}
				}
			}
			if len(targets) > 0 {
				return g.apply(seat, move{Action: "skill", Skill: "fenwei", Targets: targets})
			}
			return g.apply(seat, move{Action: "accept"})
		}
		if g.PendingKind == "guhuo" && self.HP > 1 {
			return g.apply(seat, move{Action: "question"})
		}
		actions := g.skillActions(seat)
		for _, skill := range actions {
			ids := g.aiSkillCards(seat, skill)
			if len(ids) < max(skill.Min, skill.Cards) {
				continue
			}
			action := move{Action: "skill", Skill: skill.ID, Choice: skill.Choice, CardIDs: ids, Target: g.aiSkillTarget(seat, skill)}
			return g.apply(seat, action)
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
		} else {
			for _, c := range self.equipment() {
				if g.canRespondWithEquipment(seat, c) {
					action = move{Action: "play", CardID: c.ID}
					break
				}
			}
		}
		if action.Action == "play" && g.PendingKind == "luanwu" {
			targets := g.chaosTargets(seat)
			action.Target = targets[0]
			if difficulty >= aiExpert {
				for _, target := range targets {
					if !g.sameTeam(seat, target) {
						action.Target = target
						break
					}
				}
			}
		}
		return g.apply(seat, action)
	}
	if g.AwaitingDraw {
		actions := g.drawSkillActions(seat)
		var chosen *skillAction
		for _, id := range []string{"tuxi", "tuxi_jie", "luoyi", "zaiqi", "shensu", "shuangxiong", "qiaobian", "haoshi", "xunxun"} {
			if difficulty >= aiExpert && (id == "zaiqi" && self.MaxHP-self.HP < g.DrawCount ||
				id == "shuangxiong" && len(self.Hand) < 3 ||
				id == "luoyi" && !slices.ContainsFunc(self.Hand, func(c card) bool { return c.Kind == "slash" || c.Kind == "duel" })) {
				continue
			}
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
			return g.apply(seat, move{Action: "draw"})
		}
		action := move{Action: "skill", Skill: chosen.ID, Choice: chosen.Choice, CardIDs: g.aiSkillCards(seat, *chosen), Target: g.aiSkillTarget(seat, *chosen)}
		if difficulty >= aiExpert && chosen.ID == "tuxi" {
			for _, target := range chosen.EligibleTargets {
				if !g.sameTeam(seat, target) && (g.sameTeam(seat, action.Target) ||
					len(g.Players[target].Hand) < len(g.Players[action.Target].Hand)) {
					action.Target = target
				}
			}
		}
		if chosen.ID == "tuxi" && g.sameTeam(seat, action.Target) {
			return g.apply(seat, move{Action: "draw"})
		}
		if chosen.ID == "tuxi_jie" {
			for _, target := range chosen.EligibleTargets {
				if !g.sameTeam(seat, target) && len(action.Targets) < chosen.Targets {
					action.Targets = append(action.Targets, target)
				}
			}
			if len(action.Targets) == 0 {
				return g.apply(seat, move{Action: "draw"})
			}
			action.Target = action.Targets[0]
		}
		if chosen.ID == "qiaobian" {
			for _, other := range chosen.EligibleTargets {
				if !g.sameTeam(seat, other) && len(action.Targets) < chosen.Targets {
					action.Targets = append(action.Targets, other)
				}
			}
			if len(action.Targets) < 2 {
				return g.apply(seat, move{Action: "draw"})
			}
		}
		return g.apply(seat, action)
	}
	if self.SkipPlay {
		return g.apply(seat, move{Action: "end", DiscardID: g.autoDiscardIDs(seat)})
	}

	enemySeat := g.defaultEnemy(seat)
	attackSeat := g.aiAttackTarget(seat)
	actions := g.skillActions(seat)
	var skill move
	for _, id := range []string{hulaoRally, "kurou", "zhiheng", "zhiheng_jie", "guanxing", "rende", "yijue", "qiangxi", "quhu", "tianyi", "jiuchi", "huoji", "luanji", "shuangxiong", "duanliang", "luanwu", "jixi", "tiaoxin", "guhuo", "fanjian", "lijian", "jieyin", "chuli", "gongxin", "lianhuan", "zhijian", "qixi", "guose", "wusheng", "longdan", "jianyan", "shizhan"} {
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
			switch action.ID {
			case "chuli":
				skill.Targets = []int{skill.Target}
			case "lijian":
				for _, second := range action.EligibleTargets {
					if second != skill.Target && !(g.hasSkill(second, "kongcheng") && len(g.Players[second].Hand) == 0) {
						skill.Targets = []int{skill.Target, second}
						break
					}
				}
				if len(skill.Targets) < 2 {
					skill = move{}
					continue
				}
			}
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
		return nil
	}
	priority := []string{"peach", "crossbow", "double_sword", "qinggang_sword", "ice_sword", "blade", "spear", "axe", "halberd", "kylin_bow", "eight_diagram", "renwang_shield", "jueying", "dilu", "zhuahuangfeidian", "chitu", "dayuan", "zixing", "ex_nihilo", "amazing_grace", "god_salvation", "snatch", "dismantlement", "duel", "savage_assault", "archery_attack", "slash", "indulgence"}
	if enemySeat >= 0 && self.HP <= 1 {
		priority[0], priority[26] = priority[26], priority[0]
	}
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
				if limit := g.maxSlashTargets(seat); (g.ThreeVThree != nil || g.Hulao != nil) && limit > 1 {
					mv.Targets = []int{attackSeat}
					for _, enemy := range g.enemies(seat) {
						if enemy == attackSeat || len(mv.Targets) >= limit {
							continue
						}
						if target, err := g.cardTarget(seat, c, enemy); err == nil && target == enemy {
							mv.Targets = append(mv.Targets, enemy)
						}
					}
				}
			case "snatch", "dismantlement", "duel", "indulgence", "collateral":
				mv.Target = enemySeat
			}
			if kind == "snatch" && enemySeat >= 0 && !g.canSnatch(seat, enemySeat) {
				continue
			}
			if kind == "indulgence" && enemySeat >= 0 && !g.canIndulge(seat, enemySeat) {
				continue
			}
			return g.apply(seat, mv)
		}
	}

	if g.Hulao != nil && len(g.Deck) > 0 && !slices.Contains(self.UsedSkills, hulaoRecast) {
		for _, action := range actions {
			if action.ID == hulaoRecast {
				return g.apply(seat, move{Action: "skill", Skill: hulaoRecast, CardIDs: g.aiSkillCards(seat, action)})
			}
		}
	}
	return g.apply(seat, move{Action: "end", DiscardID: g.autoDiscardIDs(seat)})
}
