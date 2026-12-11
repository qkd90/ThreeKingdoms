package server

import (
	"cmp"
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
	if action.Action == "accept" || action.Action == "skip-trick-nullify" {
		if action.Action == "skip-trick-nullify" {
			if g.PendingKind != "nullify" || !isGroupTrick(g.PendingDeclared) {
				return requestError{http.StatusConflict, "当前无法跳过本轮无懈询问"}
			}
			g.GroupNullPasses |= 1 << seat
		}
		if g.PendingKind == promptKind {
			if action.autoPass {
				g.recordCombat(combatEvent{Type: "auto-pass", Source: seat, Target: seat, Against: promptKind, Detail: g.Prompt.Name})
			}
			return g.declinePrompt(seat)
		}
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
		if g.PendingKind == "area-pick" && g.PendingDeclared != "pojun" &&
			len(g.areaPickActions(g.PendingSource, g.PendingAim, g.PendingDeclared)) > 0 {
			return requestError{http.StatusConflict, "请选择目标区域的一张牌"}
		}
		if g.PendingKind == "nullify" {
			g.acceptPending(seat)
			return nil
		}
		pace, kind := g.combatPaceMS, g.PendingKind
		if action.autoPass {
			event := combatEvent{Type: "auto-pass", Source: seat, Target: seat, Against: kind}
			if kind == "dying" {
				event.Target, event.Count = g.PendingAim, 1-g.Players[g.PendingAim].HP
			}
			g.recordCombat(event)
		}
		g.acceptPending(seat)
		if !action.autoPass && pace == g.combatPaceMS {
			g.recordCombat(combatEvent{Type: "pass", Source: seat, Target: seat, Detail: "跳过本次响应", Against: kind})
		}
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
	if self.NoSlash && isSlashKind(eff) {
		return requestError{http.StatusConflict, "本回合不能使用或打出【杀】"}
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
		g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: owner, Card: played.Kind, Suit: g.effectiveSuit(seat, played), Rank: played.rank(), Skill: "yijue"})
		if g.isBlack(seat, played) {
			self.YijueTurn = g.TurnNumber + 1
			g.record(self.battleLogName() + " 本回合不能使用或打出手牌，非锁定技失效")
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
	target, against := seat, g.PendingDeclared
	switch g.PendingKind {
	case "strike", "archery", "savage", "duel", "luanwu", "tiaoxin":
		target = g.PendingSource
		if g.PendingKind == "archery" {
			against = "archery_attack"
		} else if g.PendingKind == "savage" {
			against = "savage_assault"
		}
	case "blade":
		target, against = g.PendingAim, "slash"
	case "collateral", "nullify", "dying":
		target = g.PendingAim
	}
	if chaosTarget >= 0 {
		target, against = chaosTarget, "luanwu"
	}
	convertedBy := ""
	if eff != played.Kind {
		converted := g.effectiveCard(seat, played)
		switch eff {
		case "jink", "slash":
			if played.Kind == "analeptic" && eff == "slash" && g.hasSkill(seat, "jinjiu") {
				convertedBy = "jinjiu"
			} else if converted.Kind == eff && converted.ConvertedBy != "" {
				convertedBy = converted.ConvertedBy
			} else if g.hasSkill(seat, "longdan") && (isSlashKind(played.Kind) || played.Kind == "jink") {
				convertedBy = "longdan"
			} else if eff == "jink" {
				convertedBy = "qingguo"
			} else if played.Kind != "strike" {
				convertedBy = "wusheng"
			}
		case "peach":
			if g.hasSkill(seat, "jijiu") && g.Turn != seat && g.isRed(seat, played) {
				convertedBy = "jijiu"
			} else if played.Kind == "analeptic" && g.hasSkill(seat, "longdan_jie") {
				convertedBy = "longdan_jie"
			}
		case "nullification":
			if g.hasSkill(seat, "jiewei") && isEquipKind(played.Kind) {
				convertedBy = "jiewei"
			} else {
				convertedBy = "kanpo"
			}
		}
	}
	convertedBy = g.jieAlignOnResponse(seat, played, eff, convertedBy, target, index >= 0)
	if eff == "discard" {
		g.recordCombat(combatEvent{Type: "discard", Source: seat, Target: seat}, played)
	} else {
		if g.PendingKind != "duel" && g.PendingKind != "savage" {
			self.mark("used:"+cardNameKey(eff), g.TurnNumber+1)
		}
		skill, response := convertedBy, true
		if g.PendingKind == "blade" {
			skill, response = "blade", false
			g.announceSkill(seat, "blade")
		}
		event := combatEvent{Source: seat, Target: target, Card: eff, Suit: g.effectiveSuit(seat, played), Rank: played.rank(), Skill: skill, Against: against, Response: response}
		if convertedBy != "" && skill == convertedBy {
			event.VoiceRole = self.Role
		}
		g.recordCombat(event, played)
	}
	if eff == "jink" && g.PendingKind == "strike" && g.LastSlashCard != nil {
		for i, step := range g.PendingQueue {
			if step.Kind == "slash-finish" && step.Card != nil && step.Card.UseID == g.LastSlashCard.UseID {
				g.PendingQueue[i].PlayedCards = append(step.PlayedCards, played)
				break
			}
		}
	}
	if index >= 0 {
		self.Hand = slices.Delete(self.Hand, index, index+1)
	} else {
		g.takeSlot(seat, played)
	}
	if convertedBy == "longdan" {
		other := target
		if g.PendingKind == "collateral" {
			// 借刀的杀指向被攻击者，冲阵仍从借刀使用者处取牌。
			other = g.PendingSource
		}
		g.chongzhen(seat, other)
	}
	if eff == "jink" || eff == "slash" {
		delete(g.PublicPasses[seat], eff)
	}
	if eff != "discard" && (g.PendingKind != "nullify" || !g.PendingNullJudge) {
		if spec, ok := g.spXudaiOffer(seat); ok {
			g.queuePrompt(spec)
		}
	}
	if eff == "peach" || eff == "analeptic" {
		g.noteRoundCardUse(seat, eff)
	}
	if g.PendingKind == "nullify" {
		g.discardPublic(played)
		if played.Kind == "nullification" {
			g.packCardUsed(seat, played)
		} else {
			g.noteRoundCardUse(seat, "nullification")
		}
		g.onTrickUsed(seat, "nullification")
		g.yajiaoCheck(seat, played)
		g.onCardLost(seat, played)
		g.finishNullifyResponse(seat, played)
		return nil
	}
	g.discardPublic(played)
	switch g.PendingKind {
	case "strike", "archery", "savage", "duel":
		used, source := g.LastDamageCard, g.PendingSource
		if used != nil && used.Caster > 0 {
			source = used.Caster - 1
		}
		g.funanOffer(source, seat, used, played)
		defer func() {
			if g.Phase == playing && g.Pending && g.PendingKind != promptKind && len(g.PendingQueue) > 0 &&
				g.PendingQueue[0].SkillPrompt != nil && g.PendingQueue[0].SkillPrompt.Key == "funan" {
				g.PendingQueue = slices.Insert(g.PendingQueue, 1, g.currentSpec())
				g.Pending = false
				g.advancePending()
			}
		}()
	}
	if index >= 0 {
		g.afterHandLost(seat)
		g.yajiaoCheck(seat, played)
	}
	g.onCardLost(seat, played)
	kind := g.PendingKind
	if convertedBy == "jinjiu" || convertedBy == "shizhi" {
		played = g.effectiveCard(seat, played)
	}
	switch kind {
	case "double_sword":
		g.record(fmt.Sprintf("%s 为「雌雄双股剑」弃置一张手牌", self.battleLogName()))
		g.advancePending()
		return nil
	case "strike", "archery":
		g.finishDodge(seat)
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
	case "collateral", "blade":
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
		g.record(fmt.Sprintf("%s 用「%s」救了 %s", self.battleLogName(), cardByID(eff).Name, g.battleLogName(dying)))
		if eff == "analeptic" {
			g.offerSPJinglei()
		}
		g.finishDyingRescue(dying)
	}
	g.jieAlignPauseForResponse(seat)
	return nil
}

func (g *room) finishDyingRescue(dying int) {
	if g.Players[dying].HP <= 0 {
		return
	}
	g.PendingQueue = slices.DeleteFunc(g.PendingQueue, func(spec pendingState) bool {
		return spec.Kind == "dying" && spec.Aim == dying
	})
	g.Pending = false
	g.advancePending()
}

func (g *room) resolveSkillSlashResponse(seat int, action move, c card, material ...card) error {
	aim := g.PendingAim
	switch g.PendingKind {
	case "luanwu":
		aim = action.Target
	case "tiaoxin", "savage", "duel":
		aim = g.PendingSource
	}
	delete(g.PublicPasses[seat], "slash")
	g.recordCombat(combatEvent{Source: seat, Target: aim, Card: c.Kind, Suit: g.effectiveSuit(seat, c), Rank: c.rank(),
		Skill: c.ConvertedBy, Against: g.PendingKind, Response: true}, material...)
	if spec, ok := g.spXudaiOffer(seat); ok {
		g.queuePrompt(spec)
	}
	switch g.PendingKind {
	case "duel":
		if g.PendingGuard > 1 {
			g.PendingGuard--
		} else {
			g.PendingSource, g.PendingTarget, g.PendingGuard = seat, aim, 1
			if g.hasSkill(seat, "wushuang") {
				g.PendingGuard = 2
			}
		}
		return nil
	case "luanwu", "tiaoxin", "collateral", "blade", "zhige-use":
		g.Pending = false
		if g.alive(aim) {
			g.startAttack(seat, aim, &c)
		}
	}
	if !g.Pending || g.PendingKind == "savage" {
		g.advancePending()
	}
	return nil
}

func (g *room) resolveDeclaredResponse(seat int, action move, c card, material ...card) error {
	if c.Kind == "analeptic" && (g.PendingKind != "dying" || g.PendingAim != seat) {
		return promptError("酒只能对自己使用")
	}
	g.announceSkill(seat, c.ConvertedBy)
	p := &g.Players[seat]
	p.mark("used:"+cardNameKey(c.Kind), g.TurnNumber+1)
	if isSlashKind(c.Kind) {
		return g.resolveSkillSlashResponse(seat, action, c, material...)
	}
	target := g.PendingAim
	g.recordCombat(combatEvent{Source: seat, Target: target, Card: c.Kind, Suit: g.effectiveSuit(seat, c), Rank: c.rank(),
		Skill: c.ConvertedBy, Against: g.PendingKind, Response: true}, material...)
	if g.PendingKind != "nullify" || !g.PendingNullJudge {
		if spec, ok := g.spXudaiOffer(seat); ok {
			g.queuePrompt(spec)
		}
	}
	if c.Kind != "jink" {
		g.noteRoundCardUse(seat, c.Kind)
	}
	switch g.PendingKind {
	case "strike", "archery":
		g.finishDodge(seat)
	case "dying":
		g.heal(target, 1)
		if c.Kind == "analeptic" {
			g.offerSPJinglei()
		}
		g.finishDyingRescue(target)
	case "nullify":
		g.finishNullifyResponse(seat, c)
	}
	return nil
}

func (g *room) finishNullifyResponse(seat int, played card) {
	source, used := g.PendingSource, g.LastDamageCard
	if g.PendingNullCount > 0 {
		source, used = g.PendingNullCaster-1, g.PendingNullPlayed
	} else if g.PendingNullJudge {
		source, used = -1, nil
	}
	g.PendingNullCaster, g.PendingNullPlayed = seat+1, &played
	g.PendingNullCount++
	g.PendingNullPasses = 0
	if g.funanOffer(source, seat, used, played) {
		// 复难先处理本次响应的实体牌，随后继续原有无懈链。
		g.PendingQueue = slices.Insert(g.PendingQueue, 1, pendingState{Kind: "resume-nullify", Source: g.PendingSource,
			Target: seat, Aim: g.PendingAim, Declared: g.PendingDeclared})
		g.Pending = false
		g.advancePending()
		return
	}
	g.continueNullify(seat)
}

func (g *room) yajiaoCheck(seat int, played card) {
	if g.Turn == seat || !g.hasSkill(seat, "yajiao") {
		return
	}
	revealed, ok := g.takeTop()
	if !ok {
		return
	}
	g.announceSkill(seat, "yajiao")
	g.record(g.battleLogName(seat) + " 发动「涯角」，展示牌堆顶一张牌")
	if cardByID(revealed.Kind).Type == cardByID(played.Kind).Type {
		g.receiveCards(seat, revealed)
		g.record("「涯角」获得同类别的一张牌")
		return
	}
	g.discardCards(seat, seat, revealed)
}

func (g *room) acceptPending(seat int) {
	kind, source := g.PendingKind, g.PendingSource
	aim, damage, declared := g.PendingAim, g.PendingDamage, g.PendingDeclared
	pendingCard := g.PendingCard
	if kind == "area-pick" && declared == "pojun" {
		g.Players[seat].PojunLeft = 0
	}
	switch kind {
	case "nullify":
		g.continueNullify(seat)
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
		g.record(fmt.Sprintf("「雌雄双股剑」：%s 摸一张牌", g.battleLogName(source)))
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
	case "double-sword-invoke":
		g.resolveAttack(source, aim, damage)
	case "blade", "axe":
		g.afterGuard(source, aim, damage, false)
	case "ice_sword", "kylin_bow":
		g.dealDamage(source, aim, damage, declared, true)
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
		nature := kind
		if kind == "strike" && g.PendingNature != "" {
			nature = g.PendingNature
		}
		g.damage(source, seat, damage, nature)
	case "tianxiang":
		g.dealDamage(source, seat, damage, declared, false, g.PendingPropagated)
	case "luanwu":
		g.loseHP(seat, 1)
	case "fanjian":
		g.record(g.battleLogName(seat) + " 因「反间」选择失去 1 点体力")
		g.loseHP(seat, 1)
	case "tiaoxin":
		g.record(g.battleLogName(seat) + " 未打出杀")
		g.randomDiscard(source, seat)
	case "collateral":
		if w := g.Players[seat].Weapon; w != nil {
			c := *w
			g.recordCombat(combatEvent{Type: "give", Source: seat, Target: source, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Count: 1, Against: "collateral"})
			g.takeSlot(seat, c)
			g.receiveCards(source, c)
			g.record(fmt.Sprintf("%s 未使用杀，「%s」交给了 %s", g.battleLogName(seat), cardByID(c.Kind).Name, g.battleLogName(source)))
		}
	}
	if !g.Pending {
		g.advancePending()
	}
}

// 判断是否只剩放弃这一种响应，复用实际的手牌、装备和技能入口。
func (g *room) canAutoPassResponse() bool {
	if g.Phase != playing || !g.Pending || g.DebugPausedAt != 0 {
		return false
	}
	seat := g.PendingTarget
	if seat < 0 || seat >= g.seatCount() || !g.alive(seat) && (g.Prompt == nil || !g.Prompt.AllowDead) {
		return false
	}
	switch g.PendingKind {
	case "guhuo", "grace", "gongxin", "yijue", "liyu-duel", "quhu-damage", "benghuai", "jushou-pick":
		return false
	case "area-pick":
		return len(g.areaPickActions(g.PendingSource, g.PendingAim, g.PendingDeclared)) == 0
	case promptKind:
		if g.Prompt == nil || !g.Prompt.Skip {
			return false
		}
		if _, known := promptHandlers[g.Prompt.Key]; !known {
			return false
		}
	}
	p := &g.Players[seat]
	return !slices.ContainsFunc(p.Hand, func(c card) bool { return g.canPlay(seat, c) }) &&
		!slices.ContainsFunc(p.equipment(), func(c card) bool { return g.canRespondWithEquipment(seat, c) }) &&
		len(g.skillActions(seat)) == 0
}

func (g *room) passUnavailableResponses() error {
	for g.canAutoPassResponse() {
		if err := g.apply(g.PendingTarget, move{Action: "accept", autoPass: true}); err != nil {
			return err
		}
	}
	return nil
}

const yongsiDiscardMark = "discard:yongsi"

func (g *room) endTurn(seat int, discardIDs []int) error {
	p := &g.Players[seat]
	if g.DangxianPlay {
		if len(discardIDs) != 0 {
			return promptError("当先结束后先进入准备阶段，无需弃牌")
		}
		g.DangxianPlay = false
		p.UsedSkills = nil
		p.SlashUsed = 0
		p.SlashPlayed = false
		g.beginPreparation(seat)
		return nil
	}
	if g.jingceOffer(seat) {
		g.ResumeEnd = true
		g.ResumeDiscard = discardIDs
		return nil
	}
	if !slices.Contains(p.UsedSkills, "play:ended") {
		p.UsedSkills = append(p.UsedSkills, "play:ended")
		g.playEnd2014(seat)
		g.playEnd2015(seat)
		g.packPlayEnd(seat)
		if g.Pending || len(g.PendingQueue) > 0 {
			g.ResumeEnd, g.ResumeDiscard = true, discardIDs
			if !g.Pending {
				g.advancePending()
			}
			return nil
		}
	}
	g.setTablePhase("discard")
	if g.KingdomWar != nil && p.YinYangFish && !slices.Contains(p.UsedSkills, "kw-fish-discard-offer") {
		p.UsedSkills = append(p.UsedSkills, "kw-fish-discard-offer")
		g.ResumeEnd, g.ResumeDiscard = true, discardIDs
		g.askPrompt(promptSpec{Key: "kw-fish-discard", Name: "阴阳鱼", Text: "可弃置「阴阳鱼」，令本回合手牌上限+2", Seat: seat, Source: seat, Options: []string{"本回合手牌上限+2"}, Skip: true})
		return nil
	}
	if !p.SkipDiscard && g.offerFenli(seat, "discard") {
		g.ResumeEnd, g.ResumeDiscard = true, discardIDs
		return nil
	}
	if !p.SkipDiscard && !slices.Contains(p.UsedSkills, "discard-phase-entry") && g.offerPhaseSkill(seat, "discard") {
		p.UsedSkills = append(p.UsedSkills, "discard-phase-entry")
		g.ResumeEnd = true
		g.ResumeDiscard = discardIDs
		return nil
	}
	if !p.SkipDiscard && !slices.Contains(p.UsedSkills, yongsiDiscardMark) && g.hasSkill(seat, "yongsi") {
		if count := min(g.kingdomCount(), len(p.Hand)+len(p.equipment())); count > 0 {
			p.UsedSkills = append(p.UsedSkills, yongsiDiscardMark)
			g.continuePhaseDiscard(seat, "yongsi", count)
			return nil
		}
	}
	excess := g.discardExcess(seat)
	if len(discardIDs) == 0 {
		g.continuePhaseDiscard(seat, "hand-discard", excess)
		return nil
	}
	allowed := skillCardIDs(p.Hand, func(c card) bool { return !g.discardExempt(seat, c.ID) })
	spec := promptSpec{Key: "hand-discard", Seat: seat, Amount: excess, MinCards: 1,
		MaxCards: min(excess, len(allowed)), AllowedCards: allowed}
	discarded, err := g.promptCards(seat, spec, discardIDs)
	if err != nil {
		return err
	}
	g.resolvePhaseDiscard(promptAnswer{Cards: discarded}.base(spec))
	if !g.Pending && g.Phase == playing {
		g.advancePending()
	}
	return nil
}

func (g *room) continuePhaseDiscard(seat int, key string, count int) {
	p := &g.Players[seat]
	spec := promptSpec{Key: key, Name: "弃牌", Seat: seat, Source: seat, Aim: seat}
	hand := p.Hand
	if key == "yongsi" {
		gear := len(p.equipment())
		count = min(count, len(hand)+gear)
		if count > 0 {
			spec.Name = "庸肆"
			spec.Equipment = gear > 0
		} else {
			spec.Key = "hand-discard"
			count = g.discardExcess(seat)
		}
	}
	if spec.Key == "hand-discard" {
		hand = slices.DeleteFunc(slices.Clone(hand), func(c card) bool { return g.discardExempt(seat, c.ID) })
		// 失牌触发的摸牌不会增加本次已确定的弃牌数。
		count = min(count, g.discardExcess(seat), len(hand))
		for _, c := range hand {
			spec.AllowedCards = append(spec.AllowedCards, c.ID)
		}
	}
	if count == 0 {
		g.finishAfterDiscard(seat)
		return
	}
	spec.Amount, spec.MinCards, spec.MaxCards = count, 1, count
	spec.Text = fmt.Sprintf("还需弃置 %d 张手牌，可分次确认", count)
	if spec.Equipment {
		spec.Text = fmt.Sprintf("从手牌或装备区合计再弃置 %d 张牌，可分次确认", count)
	}
	if !spec.Equipment && count == len(hand) {
		g.resolvePhaseDiscard(promptAnswer{Cards: hand}.base(spec))
		if !g.Pending && g.Phase == playing {
			g.advancePending()
		}
		return
	}
	if g.isComputer(seat) {
		spec.MinCards = count
	}
	g.askPrompt(spec)
}

func (g *room) resolvePhaseDiscard(answer promptAnswer) {
	if answer.Declined {
		return
	}
	// 旧存档的庸肆询问等待 ResumeEnd，新流程在队列中接续弃牌。
	g.ResumeEnd, g.ResumeDiscard = false, nil
	seat := answer.Seat
	if answer.Key == "yongsi" {
		const announced = "discard:yongsi-announced"
		p := &g.Players[seat]
		if !slices.Contains(p.UsedSkills, announced) {
			p.UsedSkills = append(p.UsedSkills, announced)
			g.announceSkill(seat, "yongsi")
			g.record(fmt.Sprintf("%s 的「庸肆」令其弃置 %d 张牌", g.battleLogName(seat), answer.Amount))
		}
	}
	g.discardPhaseCards(seat, answer.Cards)
	if g.Phase == playing {
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-phase-discard", Target: seat,
			Declared: answer.Key, Guard: max(0, answer.Amount-len(answer.Cards))})
	}
}

func (g *room) discardPhaseCards(seat int, discarded []card) {
	p := &g.Players[seat]
	before := len(p.Hand)
	p.Hand = slices.DeleteFunc(slices.Clone(p.Hand), func(c card) bool {
		return slices.ContainsFunc(discarded, func(picked card) bool { return c.ID == picked.ID })
	})
	handLost := before - len(p.Hand)
	for _, c := range discarded {
		if isEquipKind(c.Kind) {
			g.takeSlot(seat, c)
		}
	}
	g.discardCards(seat, seat, discarded...)
	g.TurnDiscards = append(g.TurnDiscards, discarded...)
	if handLost > 0 {
		g.afterHandLost(seat, handLost)
	}
	g.luoying(seat, discarded...)
	g.noteDiscarded(seat, discarded...)
}

func (g *room) finishAfterDiscard(seat int) {
	if !g.Players[seat].SkipDiscard {
		if spec, ok := g.packPhaseOffer("discard-end", seat); ok {
			g.PendingQueue = append([]pendingState{{Kind: "end-after-discard", Target: seat}}, g.PendingQueue...)
			g.askPrompt(spec)
			return
		}
	}
	if g.Players[seat].SkipDiscard {
		p := &g.Players[seat]
		p.mark("skipped", p.Counters["skipped"]+1)
	}
	g.setTablePhase("end")
	if len(g.TurnDiscards) >= 2 {
		g.xuanfeng(seat)
	}
	g.resolveGuzheng(seat)
	g.afterTurn(seat)
	if g.Phase != playing {
		return
	}
	g.jujian(seat)
	g.offerChunlao(seat)
	g.startPromptChain(g.end2014(seat))
	g.startPromptChain(g.end2015(seat))
	g.startPromptChain(g.end2016(seat))
	g.startPromptChain(g.end2017(seat))
	g.startPromptChain(g.packPhaseOffers("end", seat))
	if g.hasSkill(seat, "zhiyan") {
		g.startPromptChain([]promptSpec{{Key: "zhiyan", Name: "直言", Text: "令一名角色摸牌并展示，若为装备牌则使用并回复体力", Seat: seat, Source: seat,
			Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1, Skip: true}})
	}
	if g.hasSkill(seat, "juece") {
		targets := g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].Hand) == 0 })
		if len(targets) > 0 {
			g.startPromptChain([]promptSpec{{Key: "juece", Name: "绝策", Text: "可对一名没有手牌的其他角色造成 1 点伤害", Seat: seat, Source: seat,
				Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true}})
		}
	}
	g.offerQingjian()
	if g.alive(seat) && g.hasSkill(seat, "botu") {
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-prompt",
			SkillPrompt: &promptSpec{Key: "botu-check", Seat: seat, Automatic: true}})
	}
	g.startPromptChain(g.packPhaseOffers("turn-end", seat))
	if g.hasSkill(seat, "huashen") || g.hasSkill(seat, "huashen_jie") {
		// 在已经排队的结束阶段效果处理完之后，按最新的化身名册询问。
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-prompt",
			SkillPrompt: &promptSpec{Key: "huashen-end", Seat: seat, Source: seat, Automatic: true}})
	}
	if g.Pending {
		g.ResumeNextTurn = true
		return
	}
	if len(g.PendingQueue) > 0 {
		g.ResumeNextTurn = true
		g.advancePending()
		return
	}
	g.startTurn(g.nextTurnSeat(seat))
}

func (g *room) afterTurn(seat int) {
	g.returnExiled(seat)
	p := &g.Players[seat]
	p.NoSlash = false
	p.SlashNoDistance = false
	p.JiangchiTurn = 0
	if p.Jushou || g.hasSkill(seat, "jushou") {
		kind := "jushou-offer"
		if p.Jushou {
			kind = "jushou-pick"
			g.flip(seat)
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
				g.announceSkill(seat, "benghuai")
				g.record(p.battleLogName() + " 触发「崩坏」")
				g.setPending(pendingState{Kind: "benghuai", Source: seat, Target: seat, Aim: seat, Declared: "benghuai"})
				break
			}
		}
	}
	if g.hasSkill(seat, "biyue") && g.Phase == playing {
		g.announceSkill(seat, "biyue")
		g.draw(seat, 1)
		g.record(p.battleLogName() + " 发动「闭月」，摸一张牌")
	}
	if g.hasSkill(seat, "biyue_jie") && g.Phase == playing {
		count := 1
		if len(p.Hand) == 0 {
			count = 2
		}
		g.announceSkill(seat, "biyue_jie")
		g.draw(seat, count)
		g.record(fmt.Sprintf("%s 发动「闭月」，摸 %d 张牌", p.battleLogName(), count))
	}
	if g.Phase == playing && g.alive(seat) {
		g.awakenQinxue(seat)
	}
	if g.hasSkill(seat, "tishen") {
		p.TishenHP = p.HP
	}
}

func (g *room) resolveGuzheng(seat int) {
	if g.Phase != playing || len(g.TurnDiscards) == 0 {
		return
	}
	holder := -1
	var pool []card
	var returned card
	for i := range g.seatCount() {
		if i == seat || !g.alive(i) || !g.hasSkill(i, "guzheng") {
			continue
		}
		if pool == nil {
			pool = g.jieHillInDiscard(g.TurnDiscards)
			if len(pool) == 0 {
				return
			}
		}
		returned = pool[0]
		if g.isComputer(i) {
			var invoke bool
			returned, invoke = g.aiGuzhengReturn(i, seat, pool)
			if !invoke {
				continue
			}
		}
		holder = i
		break
	}
	if holder < 0 || !g.removeDiscard(returned) {
		return
	}
	g.announceSkill(holder, "guzheng")
	g.receiveCards(seat, returned)
	g.record(fmt.Sprintf("%s 发动「固政」，返还「%s」", g.battleLogName(holder), cardByID(returned.Kind).Name))
	var obtained []card
	for _, c := range pool {
		if c.ID != returned.ID && g.removeDiscard(c) {
			obtained = append(obtained, c)
		}
	}
	if len(obtained) > 0 {
		g.receiveCards(holder, obtained...)
		g.record(fmt.Sprintf("%s 获得其余 %d 张弃牌", g.battleLogName(holder), len(obtained)))
	}
}

func (g *room) startTurn(seat int) {
	for steps := 0; steps < g.seatCount()*2+2 && g.Phase == playing; steps++ {
		if battle := g.Hulao; battle != nil {
			if battle.Reshuffles >= hulaoReshuffleCap {
				battle.SupplyEnded = true
				g.record("第二次洗牌后的回合已结束，联军补给耗尽")
				g.finish(battle.bossSeat(), 0)
				return
			}
			if g.startHulaoFinale() {
				return
			}
			if seat == -1 && battle.legacyTurns() {
				seat = g.nextLegacyHulaoTurn()
			}
		}
		if !g.alive(seat) {
			if seat < 0 {
				return
			}
			if g.Hulao != nil {
				seat = g.nextTurnSeat(seat)
			} else {
				seat = g.nextSeat(seat)
			}
			continue
		}
		g.clearPending()
		// 旧版守关的吕布穿插行动与技能额外回合都不刷新轮次。
		if len(g.ExtraTurnReturns) == 0 && (!g.Hulao.legacyTurns() || g.Hulao.Stage != 1 || seat != g.Hulao.bossSeat()) {
			if seat < g.LastRegularSeat {
				g.UsedRoundKinds = nil
				for i := range g.seatCount() {
					delete(g.Players[i].Counters, "botu-uses")
					g.packRoundReset(i)
				}
			}
			g.LastRegularSeat = seat + 1
		}
		g.Turn, g.TurnNumber = seat, g.TurnNumber+1
		g.updateKingdomWarBattlefield()
		turnName := g.battleLogName(seat)
		g.record(fmt.Sprintf("第 %d 回合，轮到 %s", g.TurnNumber, turnName))
		g.setTablePhase("round")
		g.AwaitingDraw = false
		g.JudgmentStep = 0
		g.TurnDiscards = nil
		g.TurnDiscardSuits = nil
		g.ResumeEnd = false
		g.ResumeNextTurn = false
		g.DangxianPlay = false
		g.QingjianBonus = 0
		p := &g.Players[seat]
		p.mark("own-turns", p.Counters["own-turns"]+1)
		p.UsedSkills = nil
		p.SlashUsed = 0
		p.ExtraSlash = 0
		p.ExtraSlash += p.Counters["mingjian-pending"]
		p.mark("mingjian-current", p.Counters["mingjian-pending"])
		delete(p.Counters, "mingjian-pending")
		if g.Hulao != nil && g.Hulao.Stage == 2 && seat == g.Hulao.bossSeat() {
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
		p.LuoshenCards = nil
		p.QimouBonus = 0
		p.ShizhanUsed = 0
		p.NoSlash = false
		p.SlashNoDistance = false
		p.JingceSuits = nil
		p.JingceTypes = nil
		p.PojunLeft = 0
		p.QuanjiLeft = 0
		p.XianzhenTarget = 0
		p.XianzhenLost = false
		p.QiaoshuoReady, p.QiaoshuoLost = false, false
		p.ZhuikongNear = 0
		p.SidiColor, p.ShownType, p.LastPlaySuit, p.LastPlayRank = "", "", "", 0
		p.JiaozhaoCard, p.JiaozhaoKind, p.GainedThisTurn = 0, "", nil
		for _, key := range []string{"benxi", "pindi", "sidi-owner", "phase-damage", "skipped", "used-on-other", "play-kills", "yanyu", "zhanjue-draws",
			"jishe", "juexiang-shield", "zhongjian", "zhongjian-extra", "zhongjian-limit", "caishi-limit", "fumian-draw", "fumian-targets"} {
			delete(p.Counters, key)
		}
		g.packTurnReset(seat)
		if p.FaceDown {
			g.flip(seat)
			g.record(turnName + " 翻至正面并跳过本回合")
			g.jieweiFlip(seat)
			g.recordCombat(combatEvent{Type: "turn", Source: seat, Target: seat, Count: g.TurnNumber, Detail: "翻面并跳过回合"})
			if len(g.PendingQueue) > 0 {
				g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "after-skipped-turn", Target: seat})
				g.advancePending()
				return
			}
			seat = g.nextTurnSeat(seat)
			continue
		}
		g.recordCombat(combatEvent{Type: "turn", Source: seat, Target: seat, Count: g.TurnNumber})
		var offers []promptSpec
		for i := range g.seatCount() {
			if !g.canZhuikong(i, seat) {
				continue
			}
			offer := promptSpec{Key: "zhuikong", Name: "惴恐", Text: "当前角色的回合开始，可与其拼点", Seat: i, Source: i, Aim: seat, Skip: true}
			if !g.hasSkill(i, "tianbian") {
				offer.MinCards, offer.MaxCards = 1, 1
				offer.Text = "当前角色的回合开始。选择一张手牌与其拼点，或点不发动。"
			}
			offers = append(offers, offer)
		}
		offers = append(offers, g.packPhaseOffers("turn-start", seat)...)
		if len(offers) > 0 {
			g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "after-round-start", Target: seat})
			g.startPromptChain(offers)
		} else {
			g.afterRoundStart(seat)
		}
		return
	}
}

func (g *room) afterRoundStart(seat int) {
	p := &g.Players[seat]
	if len(p.Kuangbi) > 0 {
		count := len(p.Kuangbi)
		g.announceSkill(seat, "kuangbi")
		g.receiveCards(seat, p.Kuangbi...)
		p.Kuangbi = nil
		if owner := p.Counters["kuangbi-owner"] - 1; g.alive(owner) {
			g.draw(owner, count)
		}
		delete(p.Counters, "kuangbi-owner")
	}
	if g.hasSkill(seat, "dangxian") {
		g.DangxianPlay = true
		g.setTablePhase("play")
		g.announceSkill(seat, "dangxian")
		g.record(g.battleLogName(seat) + " 发动「当先」，在准备阶段前执行一个出牌阶段")
		return
	}
	if g.packTurnStart(seat) {
		return
	}
	g.beginPreparation(seat)
}

func (g *room) beginPreparation(seat int) {
	g.setTablePhase("prepare")
	p := &g.Players[seat]
	if g.KingdomWar != nil && !slices.Contains(p.UsedSkills, "kw-prepare-reveal") {
		p.UsedSkills = append(p.UsedSkills, "kw-prepare-reveal")
		var offers []promptSpec
		if !p.MainRevealed {
			offers = append(offers, promptSpec{Key: "kw-reveal-start", Tag: "main", Name: "明置主将", Text: "可在准备阶段开始时明置主将，或保持暗置", Seat: seat, Source: seat, Options: []string{"明置"}, Skip: true})
		}
		if !p.SubRevealed {
			offers = append(offers, promptSpec{Key: "kw-reveal-start", Tag: "sub", Name: "明置副将", Text: "可在准备阶段开始时明置副将，或保持暗置", Seat: seat, Source: seat, Options: []string{"明置"}, Skip: true})
		}
		if len(offers) > 0 {
			g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-begin-prepare", Target: seat})
			g.startPromptChain(offers)
			return
		}
	}
	g.awaken(seat)
	if g.Phase != playing || !g.alive(seat) {
		return
	}
	id, hp := "tishen", min(p.TishenHP, p.MaxHP)
	if g.hasSkill(seat, "tishen_jie") {
		id, hp = "tishen_jie", p.MaxHP
	}
	if !g.Pending && p.HP > 0 && hp > p.HP && g.hasSkill(seat, id) && !slices.Contains(p.LimitedSkills, "tishen") {
		count := hp - p.HP
		g.askPrompt(promptSpec{Key: "tishen", Tag: id, Name: "替身", Seat: seat, Source: seat, Aim: seat, Amount: count, Skip: true,
			Text: fmt.Sprintf("可回复 %d 点体力并摸 %d 张牌。放弃本次发动会保留次数。", count, count)})
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-prepare", Target: seat})
		return
	}
	g.preparePhase(seat)
}

func init() {
	registerPrompt("yongsi", promptHandler{Resolve: (*room).resolvePhaseDiscard})
	registerPrompt("hand-discard", promptHandler{Resolve: (*room).resolvePhaseDiscard})
	registerPrompt("tishen", promptHandler{
		Resolve: func(g *room, answer promptAnswer) {
			if answer.Declined {
				return
			}
			p := &g.Players[answer.Seat]
			p.LimitedSkills = append(p.LimitedSkills, "tishen")
			g.announceSkill(answer.Seat, answer.Tag)
			g.heal(answer.Seat, answer.Amount)
			g.draw(answer.Seat, answer.Amount)
			g.record(fmt.Sprintf("%s 发动限定技「替身」，回复 %d 点体力并摸 %d 张牌", p.battleLogName(), answer.Amount, answer.Amount))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: spec.Amount < 2 && g.Players[spec.Seat].HP > 1}, true
		},
	})
}

// preparePhase 结算准备阶段的技能并进入判定阶段；发起询问时排队在询问结束后继续。
func (g *room) preparePhase(seat int) {
	p := &g.Players[seat]
	if g.ziliOffer(seat) || g.offerZhenjun(seat) {
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-prepare", Target: seat})
		return
	}
	if spec, ok := g.packPhaseOffer("prepare", seat); ok {
		g.askPrompt(spec)
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-prepare", Target: seat})
		return
	}
	if g.hasSkill(seat, "fumian") && !slices.Contains(p.UsedSkills, "prepare:fumian") {
		p.UsedSkills = append(p.UsedSkills, "prepare:fumian")
		g.askPrompt(promptSpec{Key: "fumian", Name: "福绵", Text: "可增加本回合摸牌数量，或为一张红色牌增加目标",
			Seat: seat, Source: seat, Options: []string{"额外摸牌", "额外目标"}, Skip: true})
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-prepare", Target: seat})
		return
	}
	if g.hasSkill(seat, "xiansi") && !slices.Contains(p.UsedSkills, "prepare:xiansi") {
		targets := g.livingTargets(func(other int) bool {
			return len(g.Players[other].Hand)+len(g.Players[other].equipment()) > 0
		})
		if len(targets) > 0 {
			p.UsedSkills = append(p.UsedSkills, "prepare:xiansi")
			g.askPrompt(promptSpec{Key: "xiansi", Name: "陷嗣", Text: "可选至多两名角色并将其各一张牌置为「逆」", Seat: seat, Source: seat,
				Eligible: targets, MinTargets: 1, MaxTargets: min(2, len(targets)), Skip: true})
			g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-prepare", Target: seat})
			return
		}
	}
	g.qianxi(seat)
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
		g.announceSkill(seat, "yinghun")
		g.record(p.battleLogName() + " 发动「英魂」")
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
	if phase == "discard" {
		if spec, ok := g.packPhaseOffer(phase, seat); ok {
			g.askPrompt(spec)
			return true
		}
	}
	return false
}

func (g *room) finishPreparation(seat int, skipJudge ...bool) {
	if g.Hulao.shiftPending() {
		return
	}
	if len(skipJudge) == 0 || !skipJudge[0] {
		g.setTablePhase("judge")
		if g.offerYonglve(seat) {
			g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-judgment", Target: seat})
			return
		}
		g.judgePhase(seat)
	} else {
		p := &g.Players[seat]
		p.mark("skipped", p.Counters["skipped"]+1)
	}
	if g.Phase != playing || !g.alive(seat) || g.Hulao.shiftPending() {
		return
	}
	if g.Pending {
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-judgment", Target: seat})
		return
	}
	p := &g.Players[seat]
	g.setTablePhase("draw")
	if !p.SkipDraw && g.offerFenli(seat, "draw") {
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-draw-start", Target: seat})
		return
	}
	g.beginDrawStage(seat)
}

func (g *room) beginDrawStage(seat int) {
	p := &g.Players[seat]
	if !p.SkipDraw && g.Phase == playing {
		if spec, ok := g.packPhaseOffer("draw-start", seat); ok {
			g.askPrompt(spec)
			g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-draw-start", Target: seat})
			return
		}
	}
	if !p.SkipDraw && g.hasSkill(seat, "caishi") && !slices.Contains(p.UsedSkills, "draw:caishi") {
		p.UsedSkills = append(p.UsedSkills, "draw:caishi")
		opts := []string{"手牌上限加一"}
		if p.HP < p.MaxHP {
			opts = append(opts, "回复体力")
		}
		g.askPrompt(promptSpec{Key: "caishi", Name: "才识", Text: "可提高手牌上限，或回复体力并在本回合禁止对自己用牌",
			Seat: seat, Source: seat, Options: opts, Skip: true})
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-draw-start", Target: seat})
		return
	}
	count := 2
	if g.TurnNumber == 1 && g.ThreeVThree == nil && g.Hulao == nil {
		count = 1
	}
	if g.Hulao != nil && seat == g.Hulao.bossSeat() {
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
	if g.hasSkill(seat, "yongsi") {
		count += g.kingdomCount()
	}
	count += p.Counters["duliang"]
	count += p.Counters["fumian-draw"]
	count += g.packDrawBonus(seat)
	delete(p.Counters, "duliang")
	if p.SkipDraw {
		p.mark("skipped", p.Counters["skipped"]+1)
		p.SkipDraw = false
		count = 0
		g.jiezhi(seat)
	}
	g.DrawCount = count
	if count == 0 {
		g.enterPlayPhase(seat)
		return
	}
	if g.zishouOffer(seat) {
		return
	}
	if len(g.drawSkillActions(seat)) > 0 {
		g.AwaitingDraw = true
		return
	}
	g.normalDraw(seat)
}

func (g *room) judgePhase(seat int) {
	order := [...]string{"lightning", "indulgence", "supply_shortage"}
	for g.JudgmentStep < len(order) && g.Phase == playing && g.alive(seat) && !g.Pending && !g.Hulao.shiftPending() {
		kind := order[g.JudgmentStep]
		g.JudgmentStep++
		c, ok := g.Players[seat].removeDelayed(kind)
		if !ok {
			continue
		}
		if g.startNullify(-1, seat, kind) {
			physical := c.physical()
			g.PendingNullJudge, g.PendingCard = true, &physical
			return
		}
		g.resolveDelayed(seat, c, kind)
	}
}

func (g *room) resolveDelayed(seat int, c card, kind string, resumed ...bool) {
	if len(resumed) == 0 && g.offerJieQianxun(-1, seat, kind, &c) {
		return
	}
	want := "notLightning"
	if kind == "indulgence" {
		want = "heart"
	} else if kind == "supply_shortage" {
		want = "club"
	}
	judged, ok := g.judge(seat, want)
	if !ok {
		g.discardPublic(c)
		return
	}
	favorable := judgeMatches(g, seat, judged, want)
	g.finishJudge(seat, judged)
	if kind == "lightning" && favorable {
		g.passLightning(seat, c)
		return
	}
	g.discardPublic(c)
	if favorable {
		return
	}
	p := &g.Players[seat]
	switch kind {
	case "lightning":
		g.record(p.battleLogName() + " 的「闪电」生效")
		g.recordCombat(combatEvent{Type: "lightning", Source: seat, Target: seat, Card: "lightning"})
		g.LastDamageCard = &c
		g.damage(-1, seat, 3, "thunder")
	case "indulgence":
		p.SkipPlay = true
		g.record(p.battleLogName() + " 的「乐不思蜀」生效，跳过出牌阶段")
		g.recordCombat(combatEvent{Type: "effect", Source: seat, Target: seat, Card: kind, Detail: "跳过出牌阶段"}, c)
	case "supply_shortage":
		p.SkipDraw = true
		g.record(p.battleLogName() + " 的「兵粮寸断」生效，跳过摸牌阶段")
		g.recordCombat(combatEvent{Type: "effect", Source: seat, Target: seat, Card: kind, Detail: "跳过摸牌阶段"}, c)
	}
}

func (g *room) passLightning(seat int, c card) {
	for next, i := g.nextSeat(seat), 0; i < g.seatCount(); next, i = g.nextSeat(next), i+1 {
		if g.alive(next) && !g.Players[next].hasDelayed("lightning") && !(g.hasSkill(next, "weimu") && g.isBlack(next, c)) {
			g.Players[next].Delayed = append(g.Players[next].Delayed, c)
			g.record("「闪电」移动到 " + g.battleLogName(next) + " 的判定区")
			g.recordCombat(combatEvent{Type: "move", Source: seat, Target: next, Card: "lightning", Suit: c.suit(), Rank: c.rank()})
			return
		}
	}
	g.discardPublic(c)
}

func (g *room) normalDraw(seat int) {
	g.AwaitingDraw = false
	drawing := g.DrawingSeat
	g.DrawingSeat = seat + 1
	g.draw(seat, g.DrawCount)
	g.DrawingSeat = drawing
	g.enterPlayPhase(seat)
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
	if len(drawn) > 0 {
		kind := "draw"
		if g.Phase == choosing {
			kind = "opening-draw"
		}
		g.recordCombat(combatEvent{Type: kind, Source: -1, Target: seat, Count: len(drawn)})
	}
	g.receiveCards(seat, drawn...)
	if len(drawn) > 0 && g.Phase == playing && g.Turn == seat && g.TablePhase == "play" &&
		g.hasSkill(seat, "sp_zhanji") && g.Players[seat].Counters["sp-zhanji-drawing"] == 0 {
		p := &g.Players[seat]
		p.mark("sp-zhanji-drawing", 1)
		g.announceSkill(seat, "sp_zhanji")
		g.draw(seat, 1)
		delete(p.Counters, "sp-zhanji-drawing")
	}
}

func (g *room) receiveCards(seat int, cards ...card) {
	if len(cards) == 0 {
		return
	}
	p := &g.Players[seat]
	for _, c := range cards {
		p.Hand = append(p.Hand, c.physical())
		if g.Phase == playing && g.Turn == seat && g.hasSkill(seat, "fulin") && !slices.Contains(p.GainedThisTurn, c.ID) {
			p.GainedThisTurn = append(p.GainedThisTurn, c.ID)
		}
	}
	if g.Phase == playing && g.TurnNumber > 0 && g.DrawingSeat != seat+1 &&
		p.QingjianTurn != g.TurnNumber+1 && g.hasSkill(seat, "qingjian") && !slices.Contains(g.QingjianQueue, seat) {
		g.QingjianQueue = append(g.QingjianQueue, seat)
	}
	g.packGain(seat, cards)
}

func (g *room) offerQingjian() {
	if g.Phase != playing || g.Pending && (g.PendingKind == "qingjian" || g.PendingKind == promptKind || g.PendingKind == "area-pick") {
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
	if len(g.Deck) == 0 && !g.reshuffleDeck() {
		return card{}, false
	}
	last := len(g.Deck) - 1
	c := g.Deck[last]
	g.Deck = g.Deck[:last]
	return c, true
}

func (g *room) reshuffleDeck() bool {
	if len(g.Discard) == 0 {
		return false
	}
	g.Deck = append(g.Deck, g.Discard...)
	g.Discard, g.PublicDiscards = nil, nil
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
	return true
}

func (g *room) record(message string) {
	if trace := g.matchTrace; trace != nil {
		*trace = append(*trace, matchEvent{Message: message})
	}
	const logLimit = 80
	if len(g.Log) >= logLimit {
		dropped := len(g.Log) - logLimit + 1
		copy(g.Log, g.Log[dropped:])
		g.Log = g.Log[:logLimit-1]
		g.LogOffset += dropped
		g.PrivateLog = slices.DeleteFunc(g.PrivateLog, func(entry privateLogEntry) bool { return entry.After < g.LogOffset })
	}
	g.Log = append(g.Log, message)
}

// 一次行动可产生多项结算，按发生顺序保留给每个席位播放。
// 技能发动时播一条独立的特效事件，让每个席位都能看到是谁发动了什么技能。
func (g *room) announceSkill(seat int, id string) {
	g.recordCombat(combatEvent{Type: "skill", Source: seat, Target: seat, Skill: id})
}

func (g *room) putInDiscard(cards ...card) {
	for _, c := range cards {
		g.jieHillOnDiscardPile(c)
		g.Discard = append(g.Discard, c)
	}
	for _, c := range cards {
		if len(g.TurnDiscardSuits) == 4 {
			break
		}
		suit := c.suit()
		switch suit {
		case spade, heart, club, diamond:
			if !slices.Contains(g.TurnDiscardSuits, suit) {
				g.TurnDiscardSuits = append(g.TurnDiscardSuits, suit)
			}
		}
	}
}

func (g *room) discardCards(source, target int, discarded ...card) {
	if len(discarded) == 0 {
		return
	}
	g.discardPublic(discarded...)
	g.recordCombat(combatEvent{Type: "discard", Source: source, Target: target}, discarded...)
}

func (g *room) recordCombat(event combatEvent, revealed ...card) {
	const eventLimit = 96
	speaker := event.Source
	if event.Type == "defeat" {
		speaker = event.Target
	}
	if (event.Type == "skill" || event.Type == "defeat" || event.VoiceRole != "") && speaker >= 0 && speaker < g.seatCount() {
		p := &g.Players[speaker]
		if event.VoiceRole == "" {
			event.VoiceRole = p.Role
		}
		if event.Type != "defeat" && event.Skill != "" && event.VoiceRole == p.Role && event.Skill == p.IncarnationSkill {
			if role := g.effectiveRole(speaker); role != nil {
				event.VoiceRole = role.ID
			}
		}
	}
	discard := event.Type == "discard"
	group := discard || event.Type == "pool" || event.Type == "reveal" && event.Card == ""
	use := event.Card != "" && (event.Type == "" || event.Type == "area")
	if use && event.Source >= 0 && event.Source < g.seatCount() {
		if role := g.effectiveRole(event.Source); role != nil {
			event.VoiceGender = role.Gender
		}
	}
	for _, c := range revealed {
		kind, suit := c.Kind, c.suit()
		if discard {
			kind = c.delayedKind()
		} else if event.Type != "pool" && event.Skill != "chengxiang" && event.Source >= 0 && event.Source < g.seatCount() {
			suit = g.effectiveSuit(event.Source, c)
		}
		if !group && len(revealed) == 1 && event.Rank == 0 {
			event.Suit, event.Rank = suit, c.rank()
		}
		if use && c.ID > 0 {
			kind, suit = c.physical().Kind, c.suit()
		} else if !group {
			break
		}
		// 同一批公开牌随一个事件保存，只广播可见的牌面。
		face := combatCardFace{Kind: kind, Suit: suit, Rank: c.rank()}
		if event.Type == "pool" && event.Card == "amazing_grace" {
			face.ID = c.ID
		}
		event.Cards = append(event.Cards, face)
	}
	event.DurationMS = 1850
	switch event.Type {
	case "area":
		event.DurationMS = 2200
		event.Target = -1
		if len(event.Targets) > 0 {
			event.Target = event.Targets[0]
		}
	case "judge", "replace", "reveal", "lightning":
		event.DurationMS = 1550
	case "discard", "give", "take", "move", "pool":
		event.DurationMS = 1350
	case "draw", "deal":
		event.DurationMS = min(2350, 1650+max(0, event.Count-1)*90)
	case "opening-draw":
		event.DurationMS = min(1950, 1270+max(0, event.Count-1)*100)
	case "auto-pass":
		event.DurationMS = 650
	case "skill":
		event.DurationMS = 1050
	case "turn", "effect", "blocked", "damage", "loss", "heal", "defeat", "pass", "grace-clear":
		event.DurationMS = 1100
	}
	if len(event.Cards) > 0 {
		event.Count = len(event.Cards)
		if discard {
			if event.Count == 1 {
				face := event.Cards[0]
				event.Card, event.Suit, event.Rank = face.Kind, face.Suit, face.Rank
			}
			event.DurationMS = min(3200, 1350+(event.Count-1)*160)
		} else if !use || event.Count > 1 {
			event.DurationMS = min(5500, 2200+event.Count*180)
		}
	}
	event.Targets = slices.Clone(event.Targets)
	g.combatPaceMS += event.DurationMS
	event.ID = 1
	if n := len(g.CombatEvents); n > 0 {
		event.ID = g.CombatEvents[n-1].ID + 1
	}
	if len(g.CombatEvents) >= eventLimit {
		copy(g.CombatEvents, g.CombatEvents[len(g.CombatEvents)-eventLimit+1:])
		g.CombatEvents = g.CombatEvents[:eventLimit-1]
	}
	g.CombatEvents = append(g.CombatEvents, event)
	g.recordCombatLog(event)
	if trace := g.matchTrace; trace != nil {
		*trace = append(*trace, matchEvent{Effect: &event})
	}
}

/* ---------------- AI ---------------- */

// aiEndTurn 提交结束出牌。出牌阶段结束时的技能（如长标补牌）会改变手牌数，
// 第一次因弃牌数不符被拒绝时，按新牌数重算后再提交一次。
func (g *room) aiEndTurn(seat int) error {
	err := g.apply(seat, move{Action: "end", DiscardID: g.autoDiscardIDs(seat)})
	if err == nil || g.Phase != playing || g.Pending {
		return err
	}
	return g.apply(seat, move{Action: "end", DiscardID: g.autoDiscardIDs(seat)})
}

func (g *room) aiSkillTarget(seat int, action skillAction) int {
	if len(action.EligibleTargets) > 0 {
		if action.ID == "qiangxi" && len(action.EligibleTargets) > 1 {
			tactics := g.aiTactics(seat, aiStandard)
			best, bestScore := -1, 0.0
			for _, target := range action.EligibleTargets {
				if g.sameTeam(seat, target) {
					continue
				}
				if score := tactics.attackValue(target, 1); best < 0 || score > bestScore {
					best, bestScore = target, score
				}
			}
			if best >= 0 {
				return best
			}
		}
		if foe := g.defaultEnemy(seat); slices.Contains(action.EligibleTargets, foe) {
			return foe
		}
		return action.EligibleTargets[0]
	}
	if action.ID == "huoji" {
		// 火攻要求目标有手牌，默认敌人没有手牌时换一名有手牌的敌人。
		if foe := g.defaultEnemy(seat); foe >= 0 && len(g.Players[foe].Hand) > 0 {
			return foe
		}
		for _, foe := range g.enemies(seat) {
			if len(g.Players[foe].Hand) > 0 {
				return foe
			}
		}
	}
	if action.Choice == "slash" {
		if target := g.aiAttackTarget(seat); target >= 0 {
			return target
		}
		if action.ID == "wusheng" && !g.Pending {
			for _, target := range g.enemies(seat) {
				if !g.slashProhibited(seat, target) && !(g.hasSkill(target, "kongcheng") && len(g.Players[target].Hand) == 0) {
					return target
				}
			}
			return -1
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
	best, bestScore := -1, 0.0
	for _, foe := range g.enemies(seat) {
		if !(g.Turn == seat && g.Players[seat].TianyiWon) && !g.xianzhenAgainst(seat, foe) && g.distance(seat, foe) > g.attackRange(seat) {
			continue
		}
		if g.hasSkill(foe, "kongcheng") && len(g.Players[foe].Hand) == 0 {
			continue
		}
		if g.slashProhibited(seat, foe) {
			continue
		}
		hp := g.Players[foe].HP
		score := g.aiAttackPriority(seat, foe, 1) - float64(hp)
		if hp == 1 {
			score += 4
		}
		if best < 0 || score > bestScore {
			best, bestScore = foe, score
		}
	}
	return best
}

func (g *room) chooseAI() error {
	for g.Phase == choosing {
		seat := g.aiSeat()
		if seat < 0 {
			break
		}
		pool := g.Choices[seat]
		if len(pool) == 0 {
			break
		}
		if g.KingdomWar != nil {
			if err := g.chooseKingdomWarAI(seat); err != nil {
				return err
			}
			continue
		}
		role := pool[rand.IntN(len(pool))]
		versions := g.choiceVariants(seat)[role]
		if index := rand.IntN(len(versions) + 1); index < len(versions) {
			role = versions[index]
		}
		if err := g.apply(seat, move{Action: "choose", Role: role}); err != nil {
			return err
		}
	}
	return nil
}

func (g *room) stepAI(seat, difficulty int) error {
	return g.aiDecisionRoom(seat).stepAIView(seat, difficulty)
}

func (g *room) stepAIView(seat, difficulty int) error {
	self := &g.Players[seat]
	if g.KingdomWar != nil {
		if action, ok := g.aiKingdomWarAction(seat); ok {
			return g.apply(seat, action)
		}
	}
	if g.Pending && g.PendingKind == promptKind {
		if answer, ok := g.aiPromptAnswer(seat); ok {
			return g.apply(seat, answer)
		}
		return g.apply(seat, move{Action: "accept"})
	}
	if g.Pending && g.PendingKind == "nullify" {
		wantNullify := g.aiWantsNullify(seat)
		if kingdomWarWant, handled := g.kingdomWarAIWantsNullify(seat); handled {
			wantNullify = kingdomWarWant
		}
		if !wantNullify {
			return g.apply(seat, move{Action: "accept"})
		}
	}
	if g.Pending {
		if g.PendingKind == "qingjian" {
			targets := g.aiSupplyTargets(seat, g.allies(seat))
			if len(targets) > 0 {
				hand := append(slices.Clone(self.Hand), self.equipment()...)
				slices.SortStableFunc(hand, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
				count := max(1, len(self.Hand)-g.handLimitFor(seat))
				for _, option := range g.skillActions(seat) {
					if option.ID != "qingjian" {
						continue
					}
					ids := skillCardIDs(hand[:min(count, len(hand))], func(card) bool { return true })
					if _, valid := g.validSkillCards(seat, option, ids); valid &&
						(aiCardValue(hand[0]) <= 6 || g.Players[targets[0]].HP <= 1 && self.HP > 2) {
						return g.apply(seat, move{Action: "skill", Skill: "qingjian", Target: targets[0], CardIDs: ids})
					}
				}
			}
			return g.apply(seat, move{Action: "accept"})
		}
		if g.PendingKind == "area-pick" {
			if action, ok := g.aiAreaPick(seat, g.skillActions(seat)); ok {
				return g.apply(seat, action)
			}
			return g.apply(seat, move{Action: "accept", autoPass: true})
		}
		if g.aiWantsDamage(seat, difficulty) {
			return g.apply(seat, move{Action: "accept"})
		}
		if (g.PendingKind == "strike" || g.PendingKind == "archery") && g.hasSkill(seat, "shifei") &&
			!g.PendingShifeiUsed && g.alive(g.Turn) {
			draw := min(1, len(g.Deck)+len(g.Discard))
			turnCards := len(g.Players[g.Turn].Hand) + draw
			maxCards, enemyTop := turnCards, !g.sameTeam(seat, g.Turn)
			otherTop := false
			for _, other := range g.livingTargets(func(i int) bool { return i != g.Turn }) {
				count := len(g.Players[other].Hand)
				if count > maxCards {
					maxCards, enemyTop = count, false
				}
				if count == maxCards {
					otherTop, enemyTop = true, enemyTop || !g.sameTeam(seat, other)
				}
			}
			hasJink := slices.ContainsFunc(self.Hand, func(c card) bool {
				return g.effectiveCard(seat, c).Kind == "jink" && g.playableAs(seat, c) == "jink"
			})
			if otherTop && (enemyTop && (!hasJink || g.sameTeam(seat, g.Turn) && draw > 0) || !hasJink && self.HP <= 2) {
				for _, action := range g.skillActions(seat) {
					if action.ID == "shifei" {
						return g.apply(seat, move{Action: "skill", Skill: "shifei"})
					}
				}
			}
		}
		if difficulty >= aiExpert || g.PendingKind == "jieming" || g.PendingKind == "fangzhu" {
			if action, chosen := g.aiTactics(seat, difficulty).response(); chosen {
				return g.apply(seat, action)
			}
		}
	} else if difficulty >= aiExpert && !g.AwaitingDraw && !self.SkipPlay {
		action := g.aiTactics(seat, difficulty).play()
		if err := g.apply(seat, action); err == nil || action.Action != "end" || g.Phase != playing || g.Pending {
			return err
		}
		// 出牌阶段结束时的技能（如长标补牌）改变了手牌数，按新牌数重算弃牌再提交一次。
		return g.apply(seat, move{Action: "end", DiscardID: g.autoDiscardIDs(seat)})
	}
	if g.Pending {
		if g.PendingKind == "grace" {
			if c, ok := g.aiGracePick(); ok {
				return g.apply(seat, move{Action: "grace", CardID: c.ID})
			}
			return g.apply(seat, move{Action: "accept"})
		}
		if g.PendingKind == "dying" && g.PendingAim != seat && !g.sameTeam(seat, g.PendingAim) {
			return g.apply(seat, move{Action: "accept"})
		}
		switch g.PendingKind {
		case "double-sword-invoke", "blade", "axe", "kylin_bow":
			if g.sameTeam(seat, g.PendingAim) {
				return g.apply(seat, move{Action: "accept"})
			}
		case "ice_sword":
			if g.Players[g.PendingAim].HP <= g.PendingDamage || g.sameTeam(seat, g.PendingAim) {
				return g.apply(seat, move{Action: "accept"})
			}
		}
		if g.PendingKind == "yijue-heal" && !g.sameTeam(seat, g.PendingAim) {
			return g.apply(seat, move{Action: "accept"})
		}
		if g.PendingKind == "liyu-take" && g.sameTeam(seat, g.PendingAim) {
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
			if skill.ID == "niepan" || skill.ID == "niepan_jie" {
				// 能用自己的牌脱离濒死且还能留下足够的牌时，保留涅槃。
				needed, rescue := 1-self.HP, 0
				for _, c := range self.Hand {
					if g.canPlay(seat, c) {
						rescue++
					}
				}
				if rescue >= needed && len(self.Hand)+len(self.equipment())-needed >= 3 {
					continue
				}
			}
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
		if len(actions) == 0 {
			return g.apply(seat, move{Action: "draw"})
		}
		tactics := g.aiTactics(seat, difficulty)
		if action, ok := g.packAIPlay(tactics, actions); ok {
			return g.apply(seat, action)
		}
		if action, ok := tactics.drawGainAction(actions); ok {
			return g.apply(seat, action)
		}
		var chosen *skillAction
		for _, id := range []string{"shensu", "xunxun"} {
			for i := range actions {
				if actions[i].ID == id {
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
		return g.apply(seat, action)
	}
	if self.SkipPlay {
		return g.aiEndTurn(seat)
	}
	actions := g.skillActions(seat)
	if slices.ContainsFunc(actions, func(action skillAction) bool { return aiSupplyAction(action.ID) }) {
		tactics := g.aiTactics(seat, difficulty)
		delayPeach, _ := g.aiPeachPlan(seat)
		_, cardScore := tactics.cardMove(delayPeach)
		if support, _ := tactics.supportMove(actions, cardScore); support.Action != "" {
			return g.apply(seat, support)
		}
	}
	if len(yijiangReworked[self.Role]) > 0 || g.hasSkill(seat, "wengua") {
		candidate := g.aiTactics(seat, difficulty).play()
		if candidate.Action == "skill" && (slices.Contains(yijiangReworked[self.Role], candidate.Skill) || candidate.Skill == "xiansi-slash") {
			return g.apply(seat, candidate)
		}
	}

	enemySeat := g.defaultEnemy(seat)
	var skill move
	for _, id := range []string{hulaoRally, "kurou", "guanxing", "yijue", "qiangxi", "quhu", "tianyi", "jiuchi", "huoji", "luanji", "shuangxiong", "duanliang", "luanwu", "jixi", "tiaoxin", "guhuo", "fanjian", "lijian", "jieyin", "chuli", "gongxin", "lianhuan", "qixi", "guose", "wusheng", "longdan", "shizhan"} {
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
		case "jieyin":
			if self.HP >= self.MaxHP {
				continue
			}
			male := -1
			for i := range g.seatCount() {
				if i == seat || !g.alive(i) || g.Players[i].HP >= g.Players[i].MaxHP {
					continue
				}
				if role := g.effectiveRole(i); role != nil && role.Gender == "male" && g.sameTeam(i, seat) {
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
			target := g.aiSkillTarget(seat, action)
			if target < 0 {
				continue
			}
			skill = move{Action: "skill", Skill: action.ID, Choice: action.Choice, CardIDs: ids, Target: target}
			switch action.ID {
			case "wusheng":
				cards, _ := g.validSkillCards(seat, action, ids)
				c := cards[0]
				c.Kind, c.OriginalKind, c.ConvertedBy = "slash", cards[0].Kind, "wusheng"
				best, bestScore := -1, 0.0
				for _, foe := range g.enemies(seat) {
					if resolved, err := g.cardTarget(seat, c, foe); err != nil || resolved != foe {
						continue
					}
					score := g.aiAttackPriority(seat, foe, 1) - float64(g.Players[foe].HP)
					if g.Players[foe].HP == 1 {
						score += 4
					}
					if best < 0 || score > bestScore {
						best, bestScore = foe, score
					}
				}
				if best < 0 {
					skill = move{}
					continue
				}
				skill.Target = best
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
	if skill.Action == "" {
		skill, _ = g.packAIPlay(g.aiTactics(seat, difficulty), actions)
	}
	if skill.Action != "" {
		if err := g.apply(seat, skill); err != nil {
			return err
		}
		if !slices.Contains(self.UsedSkills, skill.Skill) {
			g.noteAIUsedSkill(seat, skill.Skill)
		}
		return nil
	}
	if g.aiHasDrawCombo(seat) {
		delayPeach, _ := g.aiPeachPlan(seat)
		candidate, _ := g.aiTactics(seat, difficulty).cardMove(delayPeach)
		if candidate.Action == "play" {
			for _, c := range self.Hand {
				if c.ID == candidate.CardID && g.aiCardDrawBonus(seat, g.effectiveCard(seat, c)) > 0 {
					return g.apply(seat, candidate)
				}
			}
		}
	}
	if action, ok := g.kingdomWarAICardAction(seat); ok {
		return g.apply(seat, action)
	}
	priority := []string{"peach", "crossbow", "double_sword", "qinggang_sword", "ice_sword", "guding_blade", "blade", "spear", "axe", "sanjian_blade", "wu_liu_sword", "halberd", "fan", "kylin_bow", "eight_diagram", "renwang_shield", "vine", "silver_lion", "jueying", "dilu", "zhuahuangfeidian", "hualiu", "chitu", "dayuan", "zixing", "ex_nihilo", "amazing_grace", "god_salvation", "snatch", "dismantlement", "duel", "savage_assault", "archery_attack", "slash", "fire_slash", "thunder_slash", "analeptic", "indulgence", "collateral", "iron_chain", "lightning", "fire_attack"}
	if enemySeat >= 0 && self.HP <= 1 {
		first, slash := 0, slices.Index(priority, "slash")
		priority[first], priority[slash] = priority[slash], priority[first]
	}
	delayPeach, beforeDiscard := g.aiPeachPlan(seat)
	tactics := g.aiTactics(seat, difficulty)
	for _, kind := range priority {
		if kind == "peach" && delayPeach {
			continue
		}
		for _, c := range self.Hand {
			if g.effectiveCard(seat, c).Kind != kind || !g.canPlay(seat, c) {
				continue
			}
			c = g.effectiveCard(seat, c)
			if isEquipKind(kind) && tactics.equipScore(c) <= 0 {
				continue
			}
			mv := move{Action: "play", CardID: c.ID}
			switch kind {
			case "analeptic", "iron_chain", "lightning", "fire_attack":
				special, score, ok := tactics.specialCardMove(c)
				if !ok || score <= 0 {
					continue
				}
				return g.apply(seat, special)
			case "slash", "fire_slash", "thunder_slash", "snatch", "dismantlement", "duel", "indulgence", "collateral":
				var targets []int
				for _, foe := range g.enemies(seat) {
					armor := g.Players[foe].Armor
					if kind == "slash" && armor != nil && armor.Kind == "vine" && !g.xianzhenAgainst(seat, foe) &&
						(self.Weapon == nil || self.Weapon.Kind != "qinggang_sword") {
						continue
					}
					if target, err := g.cardTarget(seat, c, foe); err == nil && target == foe {
						targets = append(targets, foe)
					}
				}
				if len(targets) == 0 {
					continue
				}
				var scores [seatLimit]float64
				if len(targets) > 1 && (isSlashKind(kind) || kind == "duel") {
					tactics := g.aiTactics(seat, difficulty)
					for _, target := range targets {
						if isSlashKind(kind) {
							scores[target] = tactics.slashValue(&c, target, 1)
						} else {
							scores[target] = tactics.attackValue(target, 1)
						}
					}
				}
				slices.SortStableFunc(targets, func(a, b int) int {
					if order := cmp.Compare(scores[b], scores[a]); order != 0 {
						return order
					}
					return g.Players[a].HP - g.Players[b].HP
				})
				mv.Target = targets[0]
				if isSlashKind(kind) {
					limit := g.slashTargetLimit(seat, kind)
					if g.maxSlashTargets(seat, kind) > limit {
						if extra := slices.Index(targets, self.XianzhenTarget-1); extra >= 0 {
							if extra > limit {
								targets[limit], targets[extra] = targets[extra], targets[limit]
							}
							limit++
						}
					}
					if n := min(len(targets), limit); n > 1 {
						mv.Targets = targets[:n]
					}
				}
				if kind == "collateral" {
					if victim := g.collateralVictim(seat, mv.Target, -1); victim >= 0 {
						mv.Targets = []int{mv.Target, victim}
					}
				}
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
	if beforeDiscard != 0 {
		return g.apply(seat, move{Action: "play", CardID: beforeDiscard})
	}
	return g.aiEndTurn(seat)
}
