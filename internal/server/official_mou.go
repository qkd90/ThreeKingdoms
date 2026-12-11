package server

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

// 谋攻篇使用名册中的 ol_<gid>_<n> 作为真实技能 ID。主动技在 official_roster
// 注册文本之前登记到 packSkills；文本、按钮和结算因而始终指向同一技能。
// 主公技按本项目无主公规则不注册，其余技能均在本文件内完成。
const mouSizhaoSword = "mou_sizhao_sword"

func mouID(gid, index int) string { return fmt.Sprintf("ol_%d_%d", gid, index) }
func mouKey(skill string, parts ...any) string {
	var b strings.Builder
	b.WriteString("mou-")
	b.WriteString(skill)
	for _, part := range parts {
		fmt.Fprintf(&b, ":%v", part)
	}
	return b.String()
}

func mouRegisterSkill(id string, skill packSkill) {
	if _, exists := packSkills[id]; exists {
		panic("谋包: 重复登记技能 " + id)
	}
	packSkills[id] = &skill
	packSkillOrder = append(packSkillOrder, id)
}

func mouDone(gid int) { officialImplemented[fmt.Sprintf("ol_%d", gid)] = true }

func mouInvoke(g *room, seat int, id string) {
	g.announceSkill(seat, id)
	g.record(g.battleLogName(seat) + " 发动「" + skillCatalog[id].Name + "」")
}

func mouMarkPhase(g *room, seat int, key string) {
	g.Players[seat].mark(mouKey(key, "phase"), g.PhaseNumber)
}

func mouPhaseMarked(g *room, seat int, key string) bool {
	return g.Players[seat].Counters[mouKey(key, "phase")] == g.PhaseNumber
}

func mouRound(g *room, seat int) int { return max(1, g.Players[seat].Counters["mou-round"]) }

func mouLowCards(g *room, seat int, cards []card, count int) []card {
	pool := slices.Clone(cards)
	slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
	return pool[:min(count, len(pool))]
}

func mouTargets(g *room, seat int, c card, includeSelf bool) []int {
	return g.livingTargets(func(target int) bool {
		if !includeSelf && target == seat {
			return false
		}
		resolved, err := g.cardTarget(seat, c, target)
		return err == nil && resolved == target
	})
}

func mouPlay(g *room, seat int, played card, payment []card, targets []int, free bool) error {
	if played.ConvertedBy != "" && played.Material == nil && len(payment) > 0 {
		material := slices.Clone(payment)
		played.Material = &material
	}
	m := move{Action: "play", Target: seat, Targets: slices.Clone(targets)}
	if len(targets) > 0 {
		m.Target = targets[0]
	}
	if free && isSlashKind(played.Kind) {
		p := &g.Players[seat]
		before := p.SlashUsed
		p.mark("mou-free-slash", p.Counters["mou-free-slash"]+1)
		err := g.playEffectiveCard(seat, m, played, payment)
		if err != nil {
			p.SlashUsed = before
		} else {
			p.SlashUsed--
		}
		p.mark("mou-free-slash", p.Counters["mou-free-slash"]-1)
		return err
	}
	return g.playEffectiveCard(seat, m, played, payment)
}

func mouVirtual(g *room, seat int, kind, skill string, targets []int, free bool) error {
	return mouPlay(g, seat, card{Kind: kind, ConvertedBy: skill}, nil, targets, free)
}

func mouGive(g *room, from, to int, cards ...card) {
	if len(cards) == 0 || !g.alive(from) || !g.alive(to) {
		return
	}
	for _, c := range cards {
		if g.removeCard(from, c) {
			g.receiveCards(to, c)
			g.onCardLost(from, c)
		}
	}
	g.receivedFrom(to, from, len(cards))
	g.recordCombat(combatEvent{Type: "give", Source: from, Target: to, Count: len(cards)})
}

func mouTakeFromDeck(g *room, seat int, match func(card) bool) (card, bool) {
	var indexes []int
	for i, c := range g.Deck {
		if match(c) {
			indexes = append(indexes, i)
		}
	}
	if len(indexes) == 0 {
		return card{}, false
	}
	i := indexes[rand.IntN(len(indexes))]
	c := g.Deck[i]
	g.Deck = slices.Delete(g.Deck, i, i+1)
	g.receiveCards(seat, c)
	g.recordCombat(combatEvent{Type: "take", Source: -1, Target: seat, Count: 1})
	return c, true
}

func mouLastUse(g *room, seat int, c card) bool {
	for i := len(g.CombatEvents) - 1; i >= 0 && i >= len(g.CombatEvents)-4; i-- {
		e := g.CombatEvents[i]
		if e.Type != "" && e.Type != "area" || e.Source != seat || e.Card == "" {
			continue
		}
		if c.ID <= 0 {
			return true
		}
		if e.CardID == c.ID || slices.ContainsFunc(e.Cards, func(face combatCardFace) bool { return face.ID == c.ID }) {
			return true
		}
	}
	return false
}

func mouUseSteps(g *room, useID int) []int {
	var result []int
	for i, step := range g.PendingQueue {
		if step.Card != nil && step.Card.UseID == useID || step.DamageCard != nil && step.DamageCard.UseID == useID {
			result = append(result, i)
		}
	}
	return result
}

func mouAfterUse(g *room, useID int, target int, spec promptSpec) {
	if useID <= 0 {
		return
	}
	for i := len(g.PendingQueue) - 1; i >= 0; i-- {
		step := g.PendingQueue[i]
		if target >= 0 && step.Target != target {
			continue
		}
		if step.Card != nil && step.Card.UseID == useID || step.DamageCard != nil && step.DamageCard.UseID == useID {
			g.PendingQueue = slices.Insert(g.PendingQueue, i+1, pendingState{Kind: "skill-prompt", SkillPrompt: &spec})
			return
		}
	}
}

func mouUniqueTarget(c *card, target int) bool {
	if c == nil || target < 0 {
		return false
	}
	if c.AffectedSeats == 0 {
		return c.UseFlags&trickMultipleTargets == 0
	}
	return c.AffectedSeats&(c.AffectedSeats-1) == 0 && c.AffectedSeats&(1<<target) != 0
}

func mouDamageOfUse(g *room, seat, useID int) int {
	return g.Players[seat].Counters[mouKey("damage", useID)]
}

func mouRemoveUse(g *room, useID int) {
	g.PendingQueue = slices.DeleteFunc(g.PendingQueue, func(step pendingState) bool {
		return step.Card != nil && step.Card.UseID == useID || step.DamageCard != nil && step.DamageCard.UseID == useID
	})
}

func mouAddSlashTarget(g *room, source, target, useID, extra int) bool {
	for i, step := range g.PendingQueue {
		if step.Kind != "slash-target" || step.Card == nil || step.Card.UseID != useID || step.Target != target {
			continue
		}
		add := step
		add.Target, add.Aim, add.Prompted = extra, extra, false
		add.Card.AffectedSeats |= 1 << extra
		g.PendingQueue = slices.Insert(g.PendingQueue, i+1, add)
		return true
	}
	return false
}

func mouCanExtraSlash(g *room, source, target int, used card) bool {
	return g.alive(target) && target != source && !g.slashProhibited(source, target) &&
		!(g.hasSkill(target, "kongcheng") && len(g.Players[target].Hand) == 0) &&
		!g.packTargetBlocked(source, used, target)
}

func mouActiveScore(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
	value := 2.0
	for _, c := range selected {
		value -= .35 * float64(aiCardValue(c))
	}
	if m.Target >= 0 && m.Target < g.seatCount() {
		if isDamageCard(info.Choice) || info.Choice == "dismantlement" {
			if g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			value += 3
		} else if g.sameTeam(t.seat, m.Target) {
			value += 2
		}
	}
	return value, true
}

// 共用的记录、数值修正和阶段末入口。
func init() {
	cards = append(cards, cardInfo{ID: mouSizhaoSword, Name: "思召剑", Type: typeWeapon, Range: 2,
		Text: "攻击范围：2。当你使用【杀】指定目标后，其不能使用点数小于此【杀】的【闪】抵消此【杀】。"})

	packOnGameStart(func(g *room) {
		for seat := range g.seatCount() {
			g.Players[seat].mark("mou-round", 1)
			if g.hasSkill(seat, mouID(643, 1)) {
				g.Players[seat].mark("mou-liwen-xian", 3)
			}
			if g.hasSkill(seat, mouID(663, 1)) {
				g.Players[seat].mark("mou-luanchao-opening", 1)
			}
		}
	})
	packOnRoundReset(func(g *room, seat int) {
		p := &g.Players[seat]
		p.mark("mou-round", mouRound(g, seat)+1)
		for key := range p.Counters {
			if strings.HasPrefix(key, "mou-") && strings.Contains(key, ":round:") {
				delete(p.Counters, key)
			}
		}
		for _, key := range []string{"mou-yushi-switch", "mou-chenzhi-damage", "mou-luanchao-boost"} {
			delete(p.Counters, key)
		}
		if g.hasSkill(seat, mouID(663, 1)) {
			p.mark("mou-luanchao-opening", 1)
		}
	})
	packOnTurnReset(func(g *room, seat int) {
		p := &g.Players[seat]
		p.ExtraSlash += p.Counters["mou-doulie-slash"]
		for i := range g.seatCount() {
			q := &g.Players[i]
			for _, key := range []string{"mou-bojue-used", "mou-zhijian-count", "mou-renchuo-used", "mou-zuifeng-used",
				"mou-yangwei-draw", "mou-yangwei-discard", "mou-duduan-order", "mou-duduan-pos", "mou-duduan-skip"} {
				delete(q.Counters, key)
			}
			for key := range q.Counters {
				if strings.HasPrefix(key, "mou-target-count:") || strings.HasPrefix(key, "mou-yishi-suit:") {
					delete(q.Counters, key)
				}
			}
		}
		delete(p.Counters, "mou-zhuri-lost")
	})
	packOnUnlimitedSlash(func(g *room, seat int) bool { return g.Players[seat].Counters["mou-free-slash"] > 0 })
	packOnAttackRange(func(g *room, seat int) (int, bool) {
		p := &g.Players[seat]
		if p.Weapon != nil && p.Weapon.Kind == mouSizhaoSword {
			return 2, true
		}
		if g.hasSkill(seat, mouID(648, 1)) {
			return max(1, p.HP), true
		}
		delta := p.Counters["mou-doulie-range"] + p.Counters["mou-baojing-delta"]
		if delta != 0 {
			return max(1, p.weaponRange()+delta), true
		}
		return 0, false
	})
	packOnDistance(func(g *room, from, to int) int {
		if from == to {
			return 0
		}
		for owner, other := range [][2]int{{from, to}, {to, from}} {
			if g.hasSkill(owner, mouID(605, 1)) && g.Players[owner].Counters["mou-guanbian-lost"] == 0 {
				return g.seatCount()
			}
			_ = other
		}
		return 0
	})
	packOnHandLimit(func(g *room, seat int) int {
		p := &g.Players[seat]
		bonus := 0
		if g.hasSkill(seat, mouID(605, 1)) && p.Counters["mou-guanbian-lost"] == 0 {
			bonus += g.seatCount()
		}
		if p.Counters["mou-hongtu-hand"] > 0 {
			bonus += 2
		}
		if g.Turn == seat && p.Counters["mou-yinglve-discard"] > 0 {
			bonus -= 2
		}
		return bonus
	})
	packOnCardNoRange(func(g *room, seat int, c card) bool {
		if g.hasSkill(seat, mouID(593, 2)) && g.isRed(seat, c) && !packTurnMark(g, seat, "mou-duoshou-red") {
			return true
		}
		if c.Kind == "snatch" && g.Players[seat].Counters["mou-jiewan-active"] > 0 {
			return true
		}
		return false
	})
	packOnWine(true, func(g *room, seat int) (bool, string) {
		return g.hasSkill(seat, mouID(593, 2)) && !packTurnMark(g, seat, "mou-duoshou-basic"), ""
	})
	packOnCardUsed(func(g *room, seat int, c card) {
		p := &g.Players[seat]
		mouMarkDiscard := func(c card) {
			if c.ID > 0 {
				g.Players[0].mark(mouKey("discard-turn", c.ID), g.TurnNumber+1)
			}
		}
		mouMarkDiscard(c)
		if c.Material != nil {
			for _, material := range *c.Material {
				mouMarkDiscard(material)
			}
		}
		mouMarkPhase(g, seat, "hand-change")
		if !slices.Contains(p.UsedSkills, "mou-used-phase:"+strconv.Itoa(g.PhaseNumber)) {
			p.UsedSkills = append(p.UsedSkills, "mou-used-phase:"+strconv.Itoa(g.PhaseNumber))
		}
		if g.hasSkill(seat, mouID(593, 2)) {
			if g.isRed(seat, c) {
				packMarkTurn(g, seat, "mou-duoshou-red")
			}
			if isBasicKind(c.Kind) {
				if !packTurnMark(g, seat, "mou-duoshou-basic") && isSlashKind(c.Kind) {
					p.SlashUsed--
				}
				packMarkTurn(g, seat, "mou-duoshou-basic")
			}
		}
		if g.hasSkill(seat, mouID(643, 1)) {
			suit, typ := g.effectiveSuit(seat, c), cardType(c.Kind)
			if p.Counters["mou-liwen-last-suit"] == suitOrder[suit]+1 || p.Counters["mou-liwen-last-type"] == mouTypeNumber(typ) {
				p.mark("mou-liwen-xian", min(5, p.Counters["mou-liwen-xian"]+1))
			}
			if n, ok := suitOrder[suit]; ok {
				p.mark("mou-liwen-last-suit", n+1)
			}
			p.mark("mou-liwen-last-type", mouTypeNumber(typ))
		}
		if isTrickKind(c.Kind) {
			for i := range p.UsedSkills {
				if strings.HasPrefix(p.UsedSkills[i], "mou-last-trick:") {
					p.UsedSkills = slices.Delete(p.UsedSkills, i, i+1)
					break
				}
			}
			p.UsedSkills = append(p.UsedSkills, "mou-last-trick:"+c.Kind)
		}
		p.mark("mou-prev-damage", 0)
		p.mark("mou-prev-card", p.Counters["mou-prev-card"]+1)
		if g.hasSkill(seat, mouID(687, 2)) && isSlashKind(c.Kind) && p.Counters["mou-prev-card"] > 1 && p.Counters["mou-prev-hit"] == 0 {
			g.draw(seat, 1)
			p.mark("mou-zhuijiao-use", g.AttackSequence+1)
		}
		p.mark("mou-prev-hit", 0)
		if p.Counters["mou-wujing-free"] > 0 {
			delete(p.Counters, "mou-wujing-free")
		}
	})
	packOnGain(func(g *room, seat int, gained []card) {
		p := &g.Players[seat]
		mouMarkPhase(g, seat, "hand-change")
		p.mark("mou-hongtu-gain:"+strconv.Itoa(g.PhaseNumber), p.Counters["mou-hongtu-gain:"+strconv.Itoa(g.PhaseNumber)]+len(gained))
		if len(g.CombatEvents) > 0 {
			e := g.CombatEvents[len(g.CombatEvents)-1]
			if e.Type == "draw" && e.Target == seat && g.TablePhase != "draw" {
				p.mark("mou-yangwei-draw", p.Counters["mou-yangwei-draw"]+len(gained))
				if p.Counters["mou-yangwei-draw"] >= 2 && g.hasSkill(seat, mouID(644, 2)) {
					p.mark("mou-yangwei-out", 1)
				}
			}
		}
		mouLianceCheck(g, seat)
	})
	packOnCardLost(func(g *room, seat int, c card) {
		p := &g.Players[seat]
		if c.ID > 0 {
			g.Players[0].mark(mouKey("discard-turn", c.ID), g.TurnNumber+1)
		}
		mouMarkPhase(g, seat, "hand-change")
		if isSlashKind(c.Kind) && !mouLastUse(g, seat, c) {
			mouMarkPhase(g, seat, "yalian-lost")
		}
		if len(p.Hand) == 0 {
			p.AcquiredSkills = slices.DeleteFunc(p.AcquiredSkills, func(id string) bool { return id == mouID(719, 1) })
		}
		mouLianceCheck(g, seat)
	})
	packOnDiscard(func(g *room, seat int, discarded []card) {
		p := &g.Players[seat]
		if g.hasSkill(seat, mouID(644, 2)) && g.TablePhase != "discard" {
			p.mark("mou-yangwei-discard", p.Counters["mou-yangwei-discard"]+len(discarded))
			if p.Counters["mou-yangwei-discard"] >= 2 {
				p.mark("mou-yangwei-in", 1)
			}
		}
		for _, c := range discarded {
			g.Players[seat].mark(mouKey("turn-discard", c.ID), g.TurnNumber+1)
			g.Players[0].mark(mouKey("discard-turn", c.ID), g.TurnNumber+1)
		}
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Source >= 0 && g.alive(e.Source) {
			p := &g.Players[e.Source]
			if g.hasSkill(e.Source, mouID(644, 2)) && p.Counters["mou-yangwei-out"] > 0 {
				e.Amount++
				delete(p.Counters, "mou-yangwei-out")
			}
			if p.Counters["mou-luanchao-boost"] > 0 {
				e.Amount++
				delete(p.Counters, "mou-luanchao-boost")
			}
		}
		if g.hasSkill(e.Target, mouID(644, 2)) && g.Players[e.Target].Counters["mou-yangwei-in"] > 0 {
			e.Amount++
			delete(g.Players[e.Target].Counters, "mou-yangwei-in")
		}
		for owner := range g.seatCount() {
			if g.alive(owner) && g.Players[owner].Counters["mou-liance-next"] == g.TurnNumber+1 {
				e.Amount++
				delete(g.Players[owner].Counters, "mou-liance-next")
				break
			}
		}
		return false, nil
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Source >= 0 && step.Source < g.seatCount() {
			p := &g.Players[step.Source]
			p.mark("mou-prev-hit", 1)
			if step.DamageCard != nil && step.DamageCard.UseID > 0 {
				key := mouKey("damage", step.DamageCard.UseID)
				p.mark(key, p.Counters[key]+step.Damage)
			}
			if g.hasSkill(step.Source, mouID(593, 2)) && !packTurnMark(g, step.Source, "mou-duoshou-damage") {
				packMarkTurn(g, step.Source, "mou-duoshou-damage")
				g.draw(step.Source, 1)
			}
		}
		return nil
	})
	packOnDeath(func(g *room, killer, target int) bool {
		if killer >= 0 && killer < g.seatCount() {
			delete(g.Players[killer].Counters, "mou-ranji-noheal")
		}
		for owner := range g.seatCount() {
			pairA, pairB := g.Players[owner].Counters["mou-mengshi-a"]-1, g.Players[owner].Counters["mou-mengshi-b"]-1
			if target == pairA || target == pairB {
				delete(g.Players[owner].Counters, "mou-mengshi-a")
				delete(g.Players[owner].Counters, "mou-mengshi-b")
			}
		}
		return false
	})
	packOnHeal(func(g *room, seat int) {
		p := &g.Players[seat]
		if p.Counters["mou-ranji-noheal"] > 0 {
			p.HP = min(p.HP, p.Counters["mou-ranji-hp"])
			g.record(p.battleLogName() + " 因「燃己」不能回复体力")
		} else {
			p.mark("mou-ranji-hp", p.HP)
		}
		mouYipo(g, seat)
	})
	packOnHPLoss(func(g *room, seat, _ int) {
		g.Players[seat].mark("mou-ranji-hp", g.Players[seat].HP)
		mouYipo(g, seat)
	})
	packOnDamagePoint(func(g *room, step pendingState, _ int, fresh bool) bool {
		if fresh && step.Target >= 0 && step.Target < g.seatCount() {
			g.Players[step.Target].mark("mou-ranji-hp", g.Players[step.Target].HP)
			mouYipo(g, step.Target)
		}
		return false
	})

	mouRegisterJiangWei()
	mouRegisterGuanYu()
	mouRegisterDengAi()
	mouRegisterTaishiCi()
	mouRegisterDongZhuo()
	mouRegisterSunJian()
	mouRegisterYuanShao()
	mouRegisterPangTong()
	mouRegisterKongRong()
	mouRegisterHuaXiong()
	mouRegisterGongsunZan()
	mouRegisterTianFeng()
	mouRegisterJiaXu()
	mouRegisterWenChou()
	mouRegisterZhangXiu()
	mouRegisterLuZhi()
	mouRegisterZhangRang()
	mouRegisterXiaoQiao()
	mouRegisterZhugeLiang()
	mouRegisterLuSu()
	mouRegisterXuYou()
	mouRegisterXiZhiCai()
	mouRegisterChengYu()
	mouRegisterDongZhao()
	mouRegisterZhuRong()
	mouRegisterZhouYu()
}

func mouTypeNumber(typ string) int {
	return map[string]int{typeBasic: 1, typeTrick: 2, typeDelayed: 3, typeWeapon: 4, typeArmor: 5, typeHorseUp: 6, typeHorseDown: 7}[typ]
}

// 谋姜维：逐日、燃己。
func mouRegisterJiangWei() {
	zhuri, ranji := mouID(586, 1), mouID(586, 2)
	incarnationExcluded[ranji] = true
	registerPindian(zhuri, func(g *room, source, target int, ca, cb card, won bool) {
		if won {
			var pool []card
			for _, c := range []card{ca, cb} {
				if g.canPlay(source, c) || isEquipKind(c.Kind) {
					pool = append(pool, c)
				}
			}
			if len(pool) > 0 {
				g.askPrompt(promptSpec{Key: zhuri + "-use", Name: "逐日", Text: "可使用一张拼点牌", Seat: source, Source: source,
					Pool: pool, MinCards: 1, MaxCards: 1, Eligible: g.livingTargets(func(int) bool { return true }), MaxTargets: 1, Skip: true})
			}
			return
		}
		g.askPrompt(promptSpec{Key: zhuri + "-loss", Name: "逐日", Text: "失去1点体力，或失去逐日直到回合结束",
			Seat: source, Source: source, Options: []string{"失去体力", "失去逐日"}})
	})
	registerPrompt(zhuri, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				mouInvoke(g, a.Seat, zhuri)
				g.startPindian(zhuri, a.Seat, a.Targets[0])
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if len(g.Players[s.Seat].Hand) == 0 {
				return promptAnswer{Declined: true}.base(s), true
			}
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	registerPrompt(zhuri+"-use", promptHandler{
		Validate: func(g *room, s promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			c := a.Cards[0]
			if !mouCardNeedsTarget(c.Kind) {
				if len(a.Targets) != 0 {
					return promptError("此牌不需要选择目标")
				}
				return nil
			}
			if len(a.Targets) != 1 {
				return promptError("请选择此牌的目标")
			}
			resolved, err := g.cardTarget(s.Seat, c, a.Targets[0])
			if err != nil || resolved != a.Targets[0] {
				return promptError("所选目标不合法")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			c := a.Cards[0]
			if !g.removeDiscard(c) {
				return
			}
			if err := mouPlay(g, a.Seat, c, nil, a.Targets, false); err != nil {
				g.discardPublic(c)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return mouAICardFromPool(g, s), true },
	})
	registerPrompt(zhuri+"-loss", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Option == "失去体力" {
				g.loseHP(a.Seat, 1)
			} else {
				g.Players[a.Seat].mark("mou-zhuri-lost", g.TurnNumber+1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			option := "失去逐日"
			if g.Players[s.Seat].HP > 2 {
				option = "失去体力"
			}
			return promptAnswer{Option: option}.base(s), true
		},
	})
	phaseOffer := func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.hasSkill(seat, zhuri) || p.Counters["mou-zhuri-lost"] == g.TurnNumber+1 || p.Counters["mou-zhuri-phase"] == g.PhaseNumber || !mouPhaseMarked(g, seat, "hand-change") {
			return nil
		}
		targets := g.livingTargets(func(i int) bool { return i != seat && len(g.Players[i].Hand) > 0 })
		if len(p.Hand) == 0 || len(targets) == 0 {
			return nil
		}
		p.mark("mou-zhuri-phase", g.PhaseNumber)
		return []promptSpec{{Key: zhuri, Name: "逐日", Text: "本阶段手牌数变化过，可进行拼点", Seat: seat, Source: seat,
			Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true}}
	}
	for _, phase := range []string{"prepare", "draw-start", "draw-end", "discard-end", "turn-end"} {
		packOn(phase, zhuri+phase, phaseOffer)
	}
	packOnPlayEnd(func(g *room, seat int) { g.startPromptChain(phaseOffer(g, seat)) })
	packOn("end", ranji, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.hasSkill(seat, ranji) || slices.Contains(p.LimitedSkills, ranji) {
			return nil
		}
		count := 0
		for _, used := range p.UsedSkills {
			if strings.HasPrefix(used, "mou-used-phase:") {
				count++
			}
		}
		var options []string
		if count >= p.HP {
			options = append(options, "获得困奋")
		}
		if count <= p.HP {
			options = append(options, "获得诈降")
		}
		if len(options) == 0 {
			return nil
		}
		return []promptSpec{{Key: ranji, Name: "燃己", Text: "选择获得的技能，然后将手牌数或体力值调整至上限",
			Seat: seat, Source: seat, Options: options, Skip: true}}
	})
	registerPrompt(ranji, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			p := &g.Players[a.Seat]
			p.LimitedSkills = append(p.LimitedSkills, ranji)
			if a.Option == "获得困奋" {
				p.AcquiredSkills = append(p.AcquiredSkills, "sp_kunfen")
			} else {
				p.AcquiredSkills = append(p.AcquiredSkills, "zhaxiang")
			}
			mouInvoke(g, a.Seat, ranji)
			g.askPrompt(promptSpec{Key: ranji + "-adjust", Name: "燃己", Seat: a.Seat, Source: a.Seat,
				Options: []string{"手牌调整至体力上限", "体力回复至上限"}})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			option := "获得诈降"
			if !slices.Contains(s.Options, option) || len(g.Players[s.Seat].Hand) <= 2 {
				option = s.Options[0]
			}
			return promptAnswer{Option: option}.base(s), true
		},
	})
	registerPrompt(ranji+"-adjust", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			if a.Option == "体力回复至上限" {
				g.heal(a.Seat, p.MaxHP-p.HP)
			} else if n := p.MaxHP - len(p.Hand); n > 0 {
				g.draw(a.Seat, n)
			} else if n < 0 {
				g.askPrompt(promptSpec{Key: ranji + "-discard", Name: "燃己", Text: "将手牌弃至体力上限",
					Seat: a.Seat, Source: a.Seat, MinCards: -n, MaxCards: -n})
			}
			p.mark("mou-ranji-noheal", 1)
			p.mark("mou-ranji-hp", p.HP)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if g.Players[s.Seat].HP < g.Players[s.Seat].MaxHP {
				return promptAnswer{Option: "体力回复至上限"}.base(s), true
			}
			return promptAnswer{Option: "手牌调整至体力上限"}.base(s), true
		},
	})
	registerPrompt(ranji+"-discard", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.takeSkillCards(a.Seat, a.Cards)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		return promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].Hand, s.MinCards)}.base(s), true
	}})
	mouDone(586)
}

func mouCardNeedsTarget(kind string) bool {
	return isSlashKind(kind) || slices.Contains([]string{"snatch", "dismantlement", "duel", "collateral", "indulgence", "supply_shortage", "fire_attack", "iron_chain"}, kind)
}

func mouAICardFromPool(g *room, s promptSpec) promptAnswer {
	pool := slices.Clone(s.Pool)
	slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
	for _, c := range pool {
		a := promptAnswer{Cards: []card{c}}.base(s)
		if !mouCardNeedsTarget(c.Kind) {
			return a
		}
		for _, target := range s.Eligible {
			if resolved, err := g.cardTarget(s.Seat, c, target); err == nil && resolved == target {
				a.Targets = []int{target}
				return a
			}
		}
	}
	return promptAnswer{Declined: true}.base(s)
}

// 谋关羽：威临、夺首。
func mouRegisterGuanYu() {
	weilin := mouID(593, 1)
	mouRegisterSkill(weilin, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			allowed := skillCardIDs(g.Players[seat].Hand, func(c card) bool {
				return g.Players[seat].Counters[mouKey("weilin-card", c.ID)] == g.TurnNumber+1 && !isSlashKind(c.Kind)
			})
			if len(allowed) > 0 && (!g.hasSkill(seat, weilin) || packTurnMark(g, seat, "mou-weilin-used")) {
				a := actionFor(weilin, "weilin-slash", 1, "eligible")
				a.Name = "威临·将同色手牌作为杀使用"
				a.AllowedCards = allowed
				a.EligibleTargets = mouTargets(g, seat, card{Kind: "slash", ConvertedBy: weilin}, false)
				if len(a.EligibleTargets) > 0 {
					return []skillAction{a}
				}
			}
			if !g.hasSkill(seat, weilin) || packTurnMark(g, seat, "mou-weilin-used") || len(g.Players[seat].handAndGear()) == 0 {
				return nil
			}
			var actions []skillAction
			if g.wineBlockReason(seat) == "" {
				a := actionFor(weilin, "analeptic", 1, "")
				a.Equipment = true
				actions = append(actions, a)
			}
			for _, kind := range []string{"slash", "fire_slash", "thunder_slash"} {
				c := card{Kind: kind, ConvertedBy: weilin}
				targets := mouTargets(g, seat, c, false)
				if len(targets) > 0 {
					a := actionFor(weilin, kind, 1, "eligible")
					a.Equipment, a.EligibleTargets = true, targets
					actions = append(actions, a)
				}
			}
			return actions
		},
		Use: func(g *room, seat int, m move, info skillAction, selected []card, targets []int) error {
			c := selected[0]
			if m.Choice == "weilin-slash" {
				c.Kind, c.OriginalKind, c.ConvertedBy = "slash", selected[0].Kind, weilin
				return mouPlay(g, seat, c, selected, targets, false)
			}
			packMarkTurn(g, seat, "mou-weilin-used")
			c.Kind, c.OriginalKind, c.ConvertedBy = m.Choice, selected[0].Kind, weilin
			color := g.colorOf(seat, selected[0])
			for _, target := range targets {
				for _, hand := range g.Players[target].Hand {
					if g.colorOf(target, hand) == color {
						g.Players[target].mark(mouKey("weilin-card", hand.ID), g.TurnNumber+1)
					}
				}
			}
			return mouPlay(g, seat, c, selected, targets, false)
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if info.Choice == "analeptic" {
				return 2.5 - .3*float64(aiCardValue(selected[0])), g.Players[t.seat].HP <= 2 || !g.Players[t.seat].Drunk
			}
			if m.Target < 0 || g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			return t.slashValue(nil, m.Target, 1) - .35*float64(aiCardValue(selected[0])), true
		},
	})
	packOnPlayableAs(false, func(g *room, seat int, c card) string {
		if g.Players[seat].Counters[mouKey("weilin-card", c.ID)] == g.TurnNumber+1 {
			return "slash"
		}
		return ""
	})
	mouDone(593)
}

// 谋邓艾：积谷、解腕。
func mouRegisterDengAi() {
	jigu, jiewan := mouID(601, 1), mouID(601, 2)
	lockedSkills[jigu] = true
	packOnCardLost(func(g *room, seat int, c card) {
		if g.TablePhase == "play" || g.effectiveSuit(seat, c) == heart || !mouLastUse(g, seat, c) {
			return
		}
		for _, owner := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, jigu) && len(g.Players[i].Fields) < g.Players[i].MaxHP
		}) {
			if g.removeDiscard(c) {
				g.Players[owner].Fields = append(g.Players[owner].Fields, c.physical())
				g.record(g.battleLogName(owner) + " 的「积谷」获得一张谷")
				break
			}
		}
	})
	packOn("turn-start", jigu, func(g *room, turn int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, jigu) && g.Players[i].MaxHP == g.Players[turn].MaxHP && len(g.Players[i].Fields) > 0 && len(g.Players[i].Hand) > 0
		}) {
			pool := append(slices.Clone(g.Players[owner].Hand), g.Players[owner].Fields...)
			specs = append(specs, promptSpec{Key: jigu + "-swap", Name: "积谷", Text: "选择等量的手牌与谷交换", Seat: owner, Source: owner,
				Pool: pool, MaxCards: 2 * min(len(g.Players[owner].Hand), len(g.Players[owner].Fields)), Skip: true})
		}
		return specs
	})
	registerPrompt(jigu+"-swap", promptHandler{
		Validate: func(g *room, s promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			if len(a.Cards) == 0 || len(a.Cards)%2 != 0 {
				return promptError("必须选择等量的手牌和谷")
			}
			hand, field := 0, 0
			for _, c := range a.Cards {
				if slices.ContainsFunc(g.Players[s.Seat].Hand, func(h card) bool { return h.ID == c.ID }) {
					hand++
				}
				if slices.ContainsFunc(g.Players[s.Seat].Fields, func(f card) bool { return f.ID == c.ID }) {
					field++
				}
			}
			if hand != field {
				return promptError("手牌与谷的数量必须相同")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			p := &g.Players[a.Seat]
			var hands, fields []card
			for _, c := range a.Cards {
				if slices.ContainsFunc(p.Hand, func(h card) bool { return h.ID == c.ID }) {
					hands = append(hands, c)
				} else {
					fields = append(fields, c)
				}
			}
			for _, c := range hands {
				g.removeCard(a.Seat, c)
				p.Fields = append(p.Fields, c.physical())
				g.onCardLost(a.Seat, c)
			}
			p.Fields = slices.DeleteFunc(p.Fields, func(f card) bool { return slices.Contains(fields, f) })
			g.receiveCards(a.Seat, fields...)
			mouInvoke(g, a.Seat, jigu)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			p := g.Players[s.Seat]
			n := min(len(p.Hand), len(p.Fields))
			if n == 0 {
				return promptAnswer{Declined: true}.base(s), true
			}
			hand := mouLowCards(g, s.Seat, p.Hand, n)
			fields := slices.Clone(p.Fields)
			slices.SortStableFunc(fields, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
			return promptAnswer{Cards: append(hand, fields[:n]...)}.base(s), true
		},
	})
	packOn("prepare", jiewan, func(g *room, _ int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			p := &g.Players[i]
			return g.hasSkill(i, jiewan) && len(p.Hand) > 0 && (p.MaxHP > 1 || len(p.Fields) >= 2)
		}) {
			p := &g.Players[owner]
			options := []string{}
			if p.MaxHP > 1 {
				options = append(options, "减少体力上限")
			}
			if len(p.Fields) >= 2 {
				options = append(options, "移去两张谷")
			}
			specs = append(specs, promptSpec{Key: jiewan, Name: "解腕", Text: "支付代价，将一张手牌当顺手牵羊使用",
				Seat: owner, Source: owner, Options: options, MinCards: 1, MaxCards: 1, Skip: true})
		}
		return specs
	})
	registerPrompt(jiewan, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			p := &g.Players[a.Seat]
			if a.Option == "减少体力上限" {
				p.MaxHP--
				p.HP = min(p.HP, p.MaxHP)
			} else {
				cost := slices.Clone(p.Fields[:2])
				p.Fields = p.Fields[2:]
				g.discardPublic(cost...)
			}
			mouInvoke(g, a.Seat, jiewan)
			c := a.Cards[0]
			c.Kind, c.OriginalKind, c.ConvertedBy = "snatch", a.Cards[0].Kind, jiewan
			distance := max(1, len(p.Fields))
			targets := g.livingTargets(func(i int) bool {
				return i != a.Seat && g.distance(a.Seat, i) <= distance && g.canSnatch(a.Seat, i)
			})
			if len(targets) == 0 {
				g.discardPublic(a.Cards[0])
				return
			}
			g.askPrompt(promptSpec{Key: jiewan + "-target", Name: "解腕", Text: fmt.Sprintf("选择距离不超过%d的顺手牵羊目标", distance),
				Seat: a.Seat, Source: a.Seat, Pool: []card{c}, CardKind: c.Kind, MinCards: 1, MaxCards: 1,
				Eligible: targets, MinTargets: 1, MaxTargets: 1})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].Hand, 1)}.base(s)
			a.Option = "减少体力上限"
			if slices.Contains(s.Options, "移去两张谷") {
				a.Option = "移去两张谷"
			}
			return a, true
		},
	})
	registerPrompt(jiewan+"-target", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			p := &g.Players[a.Seat]
			p.mark("mou-jiewan-active", 1)
			c := a.Cards[0]
			err := mouPlay(g, a.Seat, c, []card{c}, a.Targets, false)
			delete(p.Counters, "mou-jiewan-active")
			if err != nil {
				g.record("「解腕」未能使用顺手牵羊：" + err.Error())
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Cards: slices.Clone(s.Pool)}.base(s)
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					a.Targets = []int{target}
					break
				}
			}
			return a, len(a.Targets) == 1
		},
	})
	packOn("end", jiewan, func(g *room, _ int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			p := &g.Players[i]
			if !g.hasSkill(i, jiewan) || len(p.Fields) != len(p.Hand) {
				return false
			}
			higher := false
			for other := range g.seatCount() {
				if other != i && g.alive(other) && g.Players[other].MaxHP >= p.MaxHP {
					higher = true
				}
			}
			return higher
		}) {
			specs = append(specs, promptSpec{Key: jiewan + "-max", Name: "解腕", Seat: owner, Source: owner, Automatic: true})
		}
		return specs
	})
	registerPrompt(jiewan+"-max", promptHandler{Resolve: func(g *room, a promptAnswer) {
		g.Players[a.Seat].MaxHP++
		g.record(g.battleLogName(a.Seat) + " 的「解腕」令体力上限+1")
	}})
	mouDone(601)
}

// 谋太史慈：笃烈、斗缠。
func mouRegisterTaishiCi() {
	dulie, douchan := mouID(602, 1), mouID(602, 2)
	lockedSkills[douchan] = true
	offer := func(g *room, source, target int, used *card) []promptSpec {
		if source == target || used == nil || !mouUniqueTarget(used, target) || !g.hasSkill(target, dulie) || packTurnMark(g, target, "mou-dulie-used") {
			return nil
		}
		if !isBasicKind(used.Kind) && !isTrickKind(used.Kind) {
			return nil
		}
		return []promptSpec{{Key: dulie, Name: "笃烈", Text: "可令此牌额外结算一次，然后按攻击范围摸牌（至多五张）",
			Seat: target, Source: source, Aim: target, CardID: used.UseID, CardKind: used.Kind, Pool: []card{*used}, Skip: true}}
	}
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec { return offer(g, source, target, used) })
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		used := g.LastDamageCard
		specs := offer(g, source, target, used)
		if len(specs) == 0 {
			return false
		}
		g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind, DamageCard: used}}, g.PendingQueue...)
		g.startPromptChain(specs)
		return true
	})
	registerPrompt(dulie, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Pool) == 0 {
				return
			}
			packMarkTurn(g, a.Seat, "mou-dulie-used")
			mouInvoke(g, a.Seat, dulie)
			c := a.Pool[0]
			after := promptSpec{Key: dulie + "-draw", Name: "笃烈", Seat: a.Seat, Source: a.Seat, Automatic: true}
			if isSlashKind(c.Kind) {
				for i, step := range g.PendingQueue {
					if step.Kind == "slash-target" && step.Card != nil && step.Card.UseID == a.CardID && step.Target == a.Seat {
						extra := step
						extra.Prompted = true
						g.PendingQueue = slices.Insert(g.PendingQueue, i+1, extra, pendingState{Kind: "skill-prompt", SkillPrompt: &after})
						break
					}
				}
			} else {
				mouRemoveUse(g, a.CardID)
				steps := []pendingState{}
				for range 2 {
					steps = append(steps, pendingState{Kind: "trick-start", Source: a.Source, Target: a.Seat, Aim: a.Seat, Declared: c.Kind, DamageCard: &c})
				}
				steps = append(steps, pendingState{Kind: "skill-prompt", SkillPrompt: &after})
				g.PendingQueue = append(steps, g.PendingQueue...)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: len(s.Pool) > 0 && isDamageCard(s.Pool[0].Kind)}.base(s), true
		},
	})
	registerPrompt(dulie+"-draw", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if g.alive(a.Seat) {
			g.draw(a.Seat, min(5, g.attackRange(a.Seat)))
		}
	}})
	packOn("prepare", douchan, func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, douchan) {
			return []promptSpec{{Key: douchan, Name: "斗缠", Seat: seat, Source: seat, Automatic: true}}
		}
		return nil
	})
	registerPrompt(douchan, promptHandler{Resolve: func(g *room, a promptAnswer) {
		if _, ok := mouTakeFromDeck(g, a.Seat, func(c card) bool { return c.Kind == "duel" }); ok {
			g.record(g.battleLogName(a.Seat) + " 的「斗缠」获得一张决斗")
			return
		}
		p := &g.Players[a.Seat]
		p.mark("mou-doulie-range", p.Counters["mou-doulie-range"]+1)
		if p.Counters["mou-doulie-slash"] < g.seatCount() {
			p.mark("mou-doulie-slash", p.Counters["mou-doulie-slash"]+1)
			p.ExtraSlash++
		}
		g.record(g.battleLogName(a.Seat) + " 的「斗缠」令攻击范围与出杀次数+1")
	}})
	mouDone(602)
}

// 谋董卓：观变、凶逆、封赏；执柄为不启用的主公技。
func mouRegisterDongZhuo() {
	guanbian, xiongny, fengshang := mouID(605, 1), mouID(605, 2), mouID(605, 3)
	lockedSkills[guanbian] = true
	loseGuanbian := func(g *room, seat int) { g.Players[seat].mark("mou-guanbian-lost", 1) }
	packOnRoundReset(func(g *room, seat int) {
		if g.hasSkill(seat, guanbian) {
			loseGuanbian(g, seat)
		}
	})
	packOn("play-start", xiongny, func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, xiongny) && len(g.Players[seat].handAndGear()) > 0 && len(g.livingTargets(func(i int) bool { return i != seat })) > 0 {
			return []promptSpec{{Key: xiongny, Name: "凶逆", Text: "可弃置一张牌，令其他角色弃同花色牌或受到伤害",
				Seat: seat, Source: seat, Equipment: true, MinCards: 1, MaxCards: 1, Skip: true}}
		}
		return nil
	})
	registerPrompt(xiongny, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			mouInvoke(g, a.Seat, xiongny)
			loseGuanbian(g, a.Seat)
			c := a.Cards[0]
			g.takeSkillCards(a.Seat, a.Cards)
			var specs []promptSpec
			for _, target := range g.livingTargets(func(i int) bool { return i != a.Seat }) {
				allowed := skillCardIDs(g.Players[target].handAndGear(), func(card card) bool { return g.effectiveSuit(target, card) == g.effectiveSuit(a.Seat, c) })
				specs = append(specs, promptSpec{Key: xiongny + "-respond", Name: "凶逆", Text: "弃置一张同花色牌，否则受到1点伤害",
					Seat: target, Source: a.Seat, Aim: target, Equipment: true, AllowedCards: allowed, MaxCards: 1, Skip: true})
			}
			g.startPromptChain(specs)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].handAndGear(), 1)}.base(s), true
		},
	})
	registerPrompt(xiongny+"-respond", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) == 1 {
				g.takeSkillCards(a.Seat, a.Cards)
			} else if g.alive(a.Source) {
				g.damage(a.Source, a.Seat, 1, "skill")
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			pool := slices.Clone(g.Players[s.Seat].handAndGear())
			pool = slices.DeleteFunc(pool, func(c card) bool { return !slices.Contains(s.AllowedCards, c.ID) })
			if len(pool) > 0 && (g.Players[s.Seat].HP > 1 || aiCardValue(pool[0]) < 7) {
				return promptAnswer{Cards: mouLowCards(g, s.Seat, pool, 1)}.base(s), true
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	mouFengshangPairs := func(g *room, seat int) []card {
		var pool []card
		for _, c := range g.Discard {
			if g.Players[0].Counters[mouKey("discard-turn", c.ID)] == g.TurnNumber+1 {
				pool = append(pool, c)
			}
		}
		return pool
	}
	resolve := func(g *room, seat int, selected []card, targets []int) error {
		mouInvoke(g, seat, fengshang)
		loseGuanbian(g, seat)
		g.Players[seat].mark(mouKey("fengshang-suit", selected[0].suit()), mouRound(g, seat))
		self := false
		for i, c := range selected {
			if g.removeDiscard(c) {
				g.receiveCards(targets[i], c)
				self = self || targets[i] == seat
			}
		}
		if !self {
			return mouVirtual(g, seat, "analeptic", fengshang, []int{seat}, true)
		}
		return nil
	}
	validate := func(g *room, s promptSpec, a promptAnswer) error {
		if a.Declined {
			return nil
		}
		if len(a.Cards) != 2 || a.Cards[0].suit() != a.Cards[1].suit() {
			return promptError("须选择两张同花色牌")
		}
		if g.Players[s.Seat].Counters[mouKey("fengshang-suit", a.Cards[0].suit())] == mouRound(g, s.Seat) {
			return promptError("本轮此花色已发动过封赏")
		}
		return nil
	}
	mouRegisterSkill(fengshang, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			pool := mouFengshangPairs(g, seat)
			if !g.hasSkill(seat, fengshang) || len(pool) < 2 || len(g.livingTargets(func(int) bool { return true })) < 2 {
				return nil
			}
			var actions []skillAction
			for _, suit := range []string{spade, heart, club, diamond} {
				if g.Players[seat].Counters[mouKey("fengshang-suit", suit)] == mouRound(g, seat) {
					continue
				}
				cards := slices.DeleteFunc(slices.Clone(pool), func(c card) bool { return c.suit() != suit })
				if len(cards) >= 2 {
					actions = append(actions, actionFor(fengshang, suit, 0, ""))
				}
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, _ []int) error {
			pool := slices.DeleteFunc(mouFengshangPairs(g, seat), func(c card) bool { return c.suit() != m.Choice })
			g.askPrompt(promptSpec{Key: fengshang + "-select", Name: "封赏", Text: "选择两张同花色牌及两名角色分配",
				Seat: seat, Source: seat, Pool: pool, MinCards: 2, MaxCards: 2,
				Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 2, MaxTargets: 2})
			return nil
		},
		Score: func(g *room, _ aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) { return 6, true },
	})
	registerPrompt(fengshang+"-select", promptHandler{
		Validate: validate,
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				_ = resolve(g, a.Seat, a.Cards, a.Targets)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			targets := g.aiSupplyTargets(s.Seat, s.Eligible)
			if len(targets) < 2 {
				return promptAnswer{}, false
			}
			return promptAnswer{Cards: slices.Clone(s.Pool[:2]), Targets: targets[:2]}.base(s), true
		},
	})
	packOnDying(func(g *room, _, dying int) []pendingState {
		var steps []pendingState
		for _, owner := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, fengshang) && !packTurnMark(g, i, "mou-fengshang-dying") && len(mouFengshangPairs(g, i)) >= 2
		}) {
			s := promptSpec{Key: fengshang + "-dying", Name: "封赏", Text: "可分配本回合弃牌堆中两张同花色牌",
				Seat: owner, Source: owner, Aim: dying, Tag: "dying", Pool: mouFengshangPairs(g, owner), MinCards: 2, MaxCards: 2,
				Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 2, MaxTargets: 2, Skip: true}
			steps = append(steps, pendingState{Kind: "skill-prompt", SkillPrompt: &s})
		}
		return steps
	})
	registerPrompt(fengshang+"-dying", promptHandler{
		Validate: validate,
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				packMarkTurn(g, a.Seat, "mou-fengshang-dying")
				_ = resolve(g, a.Seat, a.Cards, a.Targets)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, suit := range []string{spade, heart, club, diamond} {
				pool := slices.DeleteFunc(slices.Clone(s.Pool), func(c card) bool { return c.suit() != suit })
				if len(pool) < 2 || g.Players[s.Seat].Counters[mouKey("fengshang-suit", suit)] == mouRound(g, s.Seat) {
					continue
				}
				targets := g.aiSupplyTargets(s.Seat, s.Eligible)
				if len(targets) >= 2 {
					return promptAnswer{Cards: pool[:2], Targets: targets[:2]}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	mouDone(605)
}

// 谋孙坚：毅魄、虎烈。
func mouYipo(g *room, seat int) {
	p := &g.Players[seat]
	id := mouID(609, 1)
	if !g.alive(seat) || p.HP <= 0 || !g.hasSkill(seat, id) || p.HP >= 63 {
		return
	}
	bit := 1 << p.HP
	if p.Counters["mou-yipo-mask"]&bit != 0 {
		return
	}
	p.mark("mou-yipo-mask", p.Counters["mou-yipo-mask"]|bit)
	x := max(1, p.MaxHP-p.HP)
	g.queuePrompt(promptSpec{Key: id, Name: "毅魄", Text: "可选择一名角色摸牌并弃牌", Seat: seat, Source: seat,
		Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1,
		Options: []string{"摸X弃一", "摸一弃X"}, Amount: x, Skip: true})
}

func mouRegisterSunJian() {
	yipo, hulie := mouID(609, 1), mouID(609, 2)
	registerPrompt(yipo, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			mouInvoke(g, a.Seat, yipo)
			target := a.Targets[0]
			if a.Option == "摸X弃一" {
				g.draw(target, a.Amount)
				g.askPrompt(promptSpec{Key: yipo + "-discard", Name: "毅魄", Seat: target, Source: a.Seat, Equipment: true,
					MinCards: min(1, len(g.Players[target].handAndGear())), MaxCards: min(1, len(g.Players[target].handAndGear()))})
			} else {
				g.draw(target, 1)
				n := min(a.Amount, len(g.Players[target].handAndGear()))
				g.askPrompt(promptSpec{Key: yipo + "-discard", Name: "毅魄", Seat: target, Source: a.Seat, Equipment: true, MinCards: n, MaxCards: n})
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Option: "摸X弃一"}.base(s)
			if allies := g.aiSupplyTargets(s.Seat, s.Eligible); len(allies) > 0 {
				a.Targets = []int{allies[0]}
				return a, true
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	registerPrompt(yipo+"-discard", promptHandler{Resolve: func(g *room, a promptAnswer) {
		g.takeSkillCards(a.Seat, a.Cards)
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		return promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].handAndGear(), s.MinCards)}.base(s), true
	}})
	offer := func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || source == target || !mouUniqueTarget(used, target) || !g.hasSkill(source, hulie) {
			return nil
		}
		kind := "slash"
		if used.Kind == "duel" {
			kind = "duel"
		} else if !isSlashKind(used.Kind) {
			return nil
		}
		if packTurnMark(g, source, "mou-hulie-"+kind) {
			return nil
		}
		return []promptSpec{{Key: hulie, Name: "虎烈", Text: "可令此牌伤害+1；若未造成伤害，目标可视为对你使用杀",
			Seat: source, Source: source, Aim: target, CardID: used.UseID, CardKind: used.Kind, Pool: []card{*used}, Skip: true}}
	}
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec { return offer(g, source, target, used) })
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		if kind != "duel" || len(offer(g, source, target, g.LastDamageCard)) == 0 {
			return false
		}
		g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind, DamageCard: g.LastDamageCard}}, g.PendingQueue...)
		g.startPromptChain(offer(g, source, target, g.LastDamageCard))
		return true
	})
	registerPrompt(hulie, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			kind := "slash"
			if a.CardKind == "duel" {
				kind = "duel"
			}
			packMarkTurn(g, a.Source, "mou-hulie-"+kind)
			mouInvoke(g, a.Source, hulie)
			g.Players[a.Source].mark(mouKey("hulie-damage", a.CardID), 1)
			after := promptSpec{Key: hulie + "-after", Name: "虎烈", Seat: a.Aim, Source: a.Source, Aim: a.Aim,
				CardID: a.CardID, CardKind: a.CardKind, Skip: true}
			if isSlashKind(a.CardKind) {
				mouAfterUse(g, a.CardID, a.Aim, after)
			} else {
				mouRemoveUse(g, a.CardID)
				c := a.Pool[0]
				g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: a.Source, Target: a.Aim, Aim: a.Aim, Declared: a.CardKind, DamageCard: &c},
					{Kind: "skill-prompt", SkillPrompt: &after}}, g.PendingQueue...)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(s.Source, s.Aim)}.base(s), true
		},
	})
	registerPrompt(hulie+"-after", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Source) || mouDamageOfUse(g, a.Source, a.CardID) > 0 {
				return
			}
			_ = mouVirtual(g, a.Seat, "slash", hulie, []int{a.Source}, true)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(s.Seat, s.Source)}.base(s), true
		},
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		useID := 0
		if e.DamageCard != nil {
			useID = e.DamageCard.UseID
		} else if e.SlashCard != nil {
			useID = e.SlashCard.UseID
		}
		if useID > 0 && g.Players[e.Source].Counters[mouKey("hulie-damage", useID)] > 0 {
			e.Amount++
		}
		return false, nil
	})
	mouDone(609)
}

// 谋袁绍：合讨、神离、玉锋；士首为不启用的主公技。
func mouRegisterYuanShao() {
	hetao, shenli, yufeng := mouID(623, 1), mouID(623, 2), mouID(623, 3)
	packOnGameStart(func(g *room) {
		for _, seat := range g.livingTargets(func(i int) bool { return g.hasSkill(i, yufeng) }) {
			g.equipCard(seat, card{ID: 10000 + seat, Kind: mouSizhaoSword, Suit: spade, Rank: 6})
			mouInvoke(g, seat, yufeng)
		}
	})
	offer := func(g *room, source int, used *card) []promptSpec {
		if used == nil || used.UseID <= 0 || source < 0 || used.AffectedSeats == 0 || used.AffectedSeats&(used.AffectedSeats-1) == 0 {
			return nil
		}
		for _, owner := range g.livingTargets(func(i int) bool {
			if i == source || !g.hasSkill(i, hetao) || g.Players[i].Counters[mouKey("hetao-use", used.UseID)] > 0 {
				return false
			}
			return slices.ContainsFunc(g.Players[i].handAndGear(), func(c card) bool { return g.colorOf(i, c) == g.colorOf(source, *used) })
		}) {
			var targets []int
			for target := range g.seatCount() {
				if used.AffectedSeats&(1<<target) != 0 && g.alive(target) {
					targets = append(targets, target)
				}
			}
			return []promptSpec{{Key: hetao, Name: "合讨", Text: "可弃一张同色牌，令此牌仅对一名目标生效两次",
				Seat: owner, Source: source, Aim: owner, CardID: used.UseID, CardKind: used.Kind, Pool: []card{*used},
				Eligible: targets, MinTargets: 1, MaxTargets: 1, Equipment: true, MinCards: 1, MaxCards: 1, Skip: true}}
		}
		return nil
	}
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if target >= 0 && used != nil && used.AffectedSeats&(1<<target) != 0 {
			return offer(g, source, used)
		}
		return nil
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		specs := offer(g, source, g.LastDamageCard)
		if len(specs) == 0 {
			return false
		}
		g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind, DamageCard: g.LastDamageCard}}, g.PendingQueue...)
		g.startPromptChain(specs)
		return true
	})
	registerPrompt(hetao, promptHandler{
		Validate: func(g *room, s promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			if len(a.Pool) == 0 || g.colorOf(a.Seat, a.Cards[0]) != g.colorOf(a.Source, a.Pool[0]) {
				return promptError("须弃置与此牌颜色相同的一张牌")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.Players[a.Seat].mark(mouKey("hetao-use", a.CardID), 1)
			mouInvoke(g, a.Seat, hetao)
			g.takeSkillCards(a.Seat, a.Cards)
			chosen := a.Targets[0]
			c := a.Pool[0]
			mouRemoveUse(g, a.CardID)
			if isSlashKind(c.Kind) {
				for range 2 {
					g.PendingQueue = append([]pendingState{{Kind: "slash-target", Source: a.Source, Target: chosen, Aim: chosen, Card: &c, Damage: 1, Prompted: true}}, g.PendingQueue...)
				}
			} else {
				for range 2 {
					g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: a.Source, Target: chosen, Aim: chosen, Declared: c.Kind, DamageCard: &c}}, g.PendingQueue...)
				}
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if len(s.Pool) == 0 || !g.sameTeam(s.Seat, s.Source) {
				return promptAnswer{Declined: true}.base(s), true
			}
			pool := slices.DeleteFunc(g.Players[s.Seat].handAndGear(), func(c card) bool { return g.colorOf(s.Seat, c) != g.colorOf(s.Source, s.Pool[0]) })
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) {
					return promptAnswer{Cards: mouLowCards(g, s.Seat, pool, 1), Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || !g.hasSkill(source, shenli) || g.Turn != source || g.TablePhase != "play" || packTurnMark(g, source, "mou-shenli-used") {
			return nil
		}
		return []promptSpec{{Key: shenli, Name: "神离", Text: "可令所有其他角色均成为此杀的目标",
			Seat: source, Source: source, Aim: target, CardID: used.UseID, CardKind: used.Kind, Pool: []card{*used}, Skip: true}}
	})
	registerPrompt(shenli, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			packMarkTurn(g, a.Seat, "mou-shenli-used")
			mouInvoke(g, a.Seat, shenli)
			c := a.Pool[0]
			for target := range g.seatCount() {
				if c.AffectedSeats&(1<<target) != 0 || !mouCanExtraSlash(g, a.Seat, target, c) {
					continue
				}
				mouAddSlashTarget(g, a.Seat, a.Aim, a.CardID, target)
				c.AffectedSeats |= 1 << target
			}
			after := promptSpec{Key: shenli + "-after", Name: "神离", Seat: a.Seat, Source: a.Seat, CardID: a.CardID,
				CardKind: c.Kind, Pool: []card{c}, Automatic: true}
			mouAfterUse(g, a.CardID, -1, after)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			value := 0
			for _, target := range g.enemies(s.Seat) {
				if len(g.Players[target].Hand) > 0 {
					value++
				}
			}
			return promptAnswer{Declined: value == 0}.base(s), true
		},
	})
	registerPrompt(shenli+"-after", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !g.alive(a.Seat) {
			return
		}
		damage := mouDamageOfUse(g, a.Seat, a.CardID)
		if damage > len(g.Players[a.Seat].Hand) {
			g.draw(a.Seat, min(5, damage))
		}
		if damage > g.Players[a.Seat].HP && len(a.Pool) > 0 {
			c := a.Pool[0]
			for target := range g.seatCount() {
				if c.AffectedSeats&(1<<target) != 0 && g.alive(target) {
					g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "slash-target", Source: a.Seat, Target: target, Aim: target, Card: &c, Damage: 1, Prompted: true})
				}
			}
		}
	}})
	// 思召剑逐张封锁低点数闪，且只持续到此杀结算结束。
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || g.Players[source].Weapon == nil || g.Players[source].Weapon.Kind != mouSizhaoSword {
			return nil
		}
		for _, c := range g.Players[target].Hand {
			if c.Kind == "jink" && c.rank() < used.rank() {
				g.Players[target].mark("funan:"+strconv.Itoa(c.ID), g.TurnNumber+1)
				g.Players[target].mark(mouKey("sizhao-block", c.ID), used.UseID)
			}
		}
		return []promptSpec{{Key: yufeng + "-schedule", Name: "玉锋", Seat: target, Source: source, CardID: used.UseID, Automatic: true}}
	})
	registerPrompt(yufeng+"-schedule", promptHandler{Resolve: func(g *room, a promptAnswer) {
		mouAfterUse(g, a.CardID, a.Seat, promptSpec{Key: yufeng + "-clear", Name: "玉锋", Seat: a.Seat, Source: a.Source, CardID: a.CardID, Automatic: true})
	}})
	registerPrompt(yufeng+"-clear", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		for key, useID := range p.Counters {
			if strings.HasPrefix(key, "mou-sizhao-block:") && useID == a.CardID {
				id := strings.TrimPrefix(key, "mou-sizhao-block:")
				delete(p.Counters, "funan:"+id)
				delete(p.Counters, key)
			}
		}
	}})
	mouDone(623)
}

// 谋庞统：鸿图、栖梧。飞军为鸿图授予的标准技能。
func mouRegisterPangTong() {
	hongtu, qiwu := mouID(635, 1), mouID(635, 2)
	const feijun = "mou_feijun"
	registerPackSkills(map[string]skillInfo{feijun: {ID: feijun, Name: "飞军",
		Text: "出牌阶段限一次，你可以弃置一张牌，令手牌数大于你的角色交给你一张牌，或令装备区牌数大于你的角色弃置一张装备牌。"}})
	mouRegisterSkill(feijun, packSkill{
		Once: true, Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			if !slices.Contains(g.Players[seat].AcquiredSkills, feijun) || len(g.Players[seat].handAndGear()) == 0 {
				return nil
			}
			targets := g.livingTargets(func(i int) bool {
				return i != seat && (len(g.Players[i].Hand) > len(g.Players[seat].Hand) || len(g.Players[i].equipment()) > len(g.Players[seat].equipment()))
			})
			if len(targets) == 0 {
				return nil
			}
			a := actionFor(feijun, "", 1, "eligible")
			a.Equipment, a.EligibleTargets = true, targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			target := targets[0]
			if len(g.Players[target].Hand) > len(g.Players[seat].Hand) {
				mouGive(g, target, seat, g.Players[target].Hand[rand.IntN(len(g.Players[target].Hand))])
			} else if len(g.Players[target].equipment()) > 0 {
				gear := g.Players[target].equipment()
				c := gear[rand.IntN(len(gear))]
				g.removeCard(target, c)
				g.discardCards(seat, target, c)
				g.onCardLost(target, c)
			}
			return nil
		},
		Score: mouActiveScore,
	})
	phaseOffer := func(g *room, _ int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, hongtu) && g.Players[i].Counters["mou-hongtu-gain:"+strconv.Itoa(g.PhaseNumber)] >= 2 &&
				len(g.livingTargets(func(j int) bool { return j != i })) > 0
		}) {
			specs = append(specs, promptSpec{Key: hongtu, Name: "鸿图", Text: "可摸三张牌并展示三张手牌，令一名其他角色选择使用",
				Seat: owner, Source: owner, Eligible: g.livingTargets(func(i int) bool { return i != owner }), MinTargets: 1, MaxTargets: 1, Skip: true})
		}
		return specs
	}
	for _, phase := range []string{"prepare", "draw-start", "draw-end", "turn-end"} {
		packOn(phase, hongtu+phase, phaseOffer)
	}
	packOnPlayEnd(func(g *room, _ int) { g.startPromptChain(phaseOffer(g, -1)) })
	registerPrompt(hongtu, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			mouInvoke(g, a.Seat, hongtu)
			g.draw(a.Seat, 3)
			if len(g.Players[a.Seat].Hand) < 3 {
				return
			}
			g.askPrompt(promptSpec{Key: hongtu + "-show", Name: "鸿图", Text: "选择三张手牌展示", Seat: a.Seat, Source: a.Seat,
				Aim: a.Targets[0], MinCards: 3, MaxCards: 3})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	registerPrompt(hongtu+"-show", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Aim) {
				return
			}
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Aim, Skill: hongtu}, a.Cards...)
			g.askPrompt(promptSpec{Key: hongtu + "-use", Name: "鸿图", Text: "可选择其中一张使用；不使用则双方受到火焰伤害",
				Seat: a.Aim, Source: a.Seat, Aim: a.Seat, Pool: a.Cards, MinCards: 1, MaxCards: 1,
				Eligible: g.livingTargets(func(int) bool { return true }), MaxTargets: 1, Skip: true})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].Hand, 3)}.base(s), true
		},
	})
	registerPrompt(hongtu+"-use", promptHandler{
		Validate: func(g *room, s promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			c := a.Cards[0]
			if !g.canPlay(a.Seat, c) && !isEquipKind(c.Kind) {
				return promptError("此牌当前不能使用")
			}
			if mouCardNeedsTarget(c.Kind) {
				if len(a.Targets) != 1 {
					return promptError("请选择使用目标")
				}
				resolved, err := g.cardTarget(a.Seat, c, a.Targets[0])
				if err != nil || resolved != a.Targets[0] {
					return promptError("目标不合法")
				}
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			owner, user := a.Aim, a.Seat
			if a.Declined {
				if g.alive(owner) && g.alive(user) {
					g.damage(owner, user, 1, "fire")
					if g.alive(owner) {
						g.damage(owner, owner, 1, "fire")
					}
				}
				return
			}
			c := a.Cards[0]
			others := slices.DeleteFunc(slices.Clone(a.Pool), func(x card) bool { return x.ID == c.ID })
			if len(others) > 0 {
				discard := others[rand.IntN(len(others))]
				if g.removeCard(owner, discard) {
					g.discardCards(owner, owner, discard)
					g.onCardLost(owner, discard)
				}
			}
			minRank, maxRank := 99, -1
			for _, shown := range a.Pool {
				minRank, maxRank = min(minRank, shown.rank()), max(maxRank, shown.rank())
			}
			p := &g.Players[user]
			p.mark("mou-hongtu-expiry", p.Counters["own-turns"]+1)
			switch {
			case c.rank() == maxRank:
				if !slices.Contains(p.AcquiredSkills, feijun) {
					p.AcquiredSkills = append(p.AcquiredSkills, feijun)
				}
			case c.rank() != minRank:
				if !slices.Contains(p.AcquiredSkills, "qianxi") {
					p.AcquiredSkills = append(p.AcquiredSkills, "qianxi")
				}
			default:
				p.mark("mou-hongtu-hand", 1)
			}
			if g.removeCard(owner, c) {
				g.onCardLost(owner, c)
				if err := mouPlay(g, user, c, []card{c}, a.Targets, false); err != nil {
					g.discardPublic(c)
				}
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return mouAICardFromPool(g, s), true },
	})
	packOn("turn-end", hongtu+"-expire", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if p.Counters["mou-hongtu-expiry"] > 0 && p.Counters["own-turns"] >= p.Counters["mou-hongtu-expiry"] {
			p.AcquiredSkills = slices.DeleteFunc(p.AcquiredSkills, func(id string) bool { return id == feijun || id == "qianxi" })
			delete(p.Counters, "mou-hongtu-expiry")
			delete(p.Counters, "mou-hongtu-hand")
		}
		return nil
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		target := e.Target
		if !g.hasSkill(target, qiwu) || packTurnMark(g, target, "mou-qiwu-used") || e.Source < 0 ||
			(e.Source != target && (e.Source >= g.seatCount() || g.distance(target, e.Source) > g.attackRange(target))) {
			return false, nil
		}
		allowed := skillCardIDs(g.Players[target].handAndGear(), func(c card) bool { return g.isRed(target, c) })
		if len(allowed) == 0 {
			return false, nil
		}
		return false, []promptSpec{{Key: qiwu, Name: "栖梧", Text: "可弃置一张红色牌，防止此伤害", Seat: target, Source: e.Source,
			Aim: target, Equipment: true, AllowedCards: allowed, MinCards: 1, MaxCards: 1, Skip: true}}
	})
	registerPrompt(qiwu, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || packMarkTurn(g, a.Seat, "mou-qiwu-used") {
				return
			}
			mouInvoke(g, a.Seat, qiwu)
			g.takeSkillCards(a.Seat, a.Cards)
			g.packCancelDamage()
			g.recordCombat(combatEvent{Type: "blocked", Source: a.Source, Target: a.Seat, Skill: qiwu})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			pool := slices.DeleteFunc(g.Players[s.Seat].handAndGear(), func(c card) bool { return !slices.Contains(s.AllowedCards, c.ID) })
			return promptAnswer{Cards: mouLowCards(g, s.Seat, pool, 1)}.base(s), true
		},
	})
	mouDone(635)
}

// 谋孔融：立文、争义。
func mouRegisterKongRong() {
	liwen, zhengyi := mouID(643, 1), mouID(643, 2)
	packOn("turn-end", liwen, func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, liwen) && g.Players[seat].Counters["mou-liwen-xian"] > 0 {
			return []promptSpec{{Key: liwen, Name: "立文", Text: "可将贤分配给角色；结束后有贤者依次使用一张牌",
				Seat: seat, Source: seat, Options: []string{"分配", "结束分配"}, Skip: true}}
		}
		return nil
	})
	registerPrompt(liwen, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || a.Option == "结束分配" {
				mouLiwenUse(g, a.Seat)
				return
			}
			n := g.Players[a.Seat].Counters["mou-liwen-xian"]
			eligible := g.livingTargets(func(i int) bool { return g.Players[i].Counters["mou-liwen-xian"] < 5 })
			if len(eligible) == 0 {
				mouLiwenUse(g, a.Seat)
				return
			}
			var options []string
			for i := 1; i <= n; i++ {
				options = append(options, strconv.Itoa(i))
			}
			g.askPrompt(promptSpec{Key: liwen + "-give", Name: "立文", Text: "选择一名角色及分配的贤数量", Seat: a.Seat, Source: a.Seat,
				Options: options, Eligible: eligible, MinTargets: 1, MaxTargets: 1})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: "结束分配"}.base(s), true
		},
	})
	registerPrompt(liwen+"-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			n, _ := strconv.Atoi(a.Option)
			target := a.Targets[0]
			n = min(n, g.Players[a.Seat].Counters["mou-liwen-xian"], 5-g.Players[target].Counters["mou-liwen-xian"])
			g.Players[a.Seat].mark("mou-liwen-xian", g.Players[a.Seat].Counters["mou-liwen-xian"]-n)
			g.Players[target].mark("mou-liwen-xian", g.Players[target].Counters["mou-liwen-xian"]+n)
			if g.Players[a.Seat].Counters["mou-liwen-xian"] > 0 {
				g.askPrompt(promptSpec{Key: liwen, Name: "立文", Seat: a.Seat, Source: a.Seat, Options: []string{"分配", "结束分配"}, Skip: true})
			} else {
				mouLiwenUse(g, a.Seat)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			targets := g.aiSupplyTargets(s.Seat, s.Eligible)
			if len(targets) == 0 {
				targets = s.Eligible
			}
			return promptAnswer{Option: "1", Targets: []int{targets[0]}}.base(s), true
		},
	})
	registerPrompt(liwen+"-use", promptHandler{
		Validate: func(g *room, s promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			c := a.Cards[0]
			if !g.canPlay(a.Seat, c) {
				return promptError("此牌当前不能使用")
			}
			if mouCardNeedsTarget(c.Kind) {
				if len(a.Targets) != 1 {
					return promptError("请选择使用目标")
				}
				resolved, err := g.cardTarget(a.Seat, c, a.Targets[0])
				if err != nil || resolved != a.Targets[0] {
					return promptError("目标不合法")
				}
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				n := g.Players[a.Seat].Counters["mou-liwen-xian"]
				g.Players[a.Seat].mark("mou-liwen-xian", 0)
				if g.alive(a.Source) {
					g.draw(a.Source, n)
				}
				return
			}
			c := a.Cards[0]
			g.removeCard(a.Seat, c)
			g.onCardLost(a.Seat, c)
			if err := mouPlay(g, a.Seat, c, []card{c}, a.Targets, false); err != nil {
				g.discardPublic(c)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, c := range g.Players[s.Seat].Hand {
				if g.canPlay(s.Seat, c) {
					a := promptAnswer{Cards: []card{c}}.base(s)
					if mouCardNeedsTarget(c.Kind) {
						for _, target := range s.Eligible {
							if resolved, err := g.cardTarget(s.Seat, c, target); err == nil && resolved == target {
								a.Targets = []int{target}
								break
							}
						}
					}
					return a, true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	registerPrompt(liwen+"-empty", promptHandler{Resolve: func(g *room, a promptAnswer) {
		n := g.Players[a.Seat].Counters["mou-liwen-xian"]
		g.Players[a.Seat].mark("mou-liwen-xian", 0)
		if g.alive(a.Source) {
			g.draw(a.Source, n)
		}
	}})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Kind == "fire" || e.Kind == "thunder" || g.Players[e.Target].Counters["mou-liwen-xian"] == 0 {
			return false, nil
		}
		var specs []promptSpec
		g.Players[e.Target].mark("mou-zhengyi-consent", 0)
		for _, seat := range g.livingTargets(func(i int) bool { return i != e.Target && g.Players[i].Counters["mou-liwen-xian"] > 0 }) {
			specs = append(specs, promptSpec{Key: zhengyi, Name: "争义", Text: "是否同意失去体力以防止此伤害", Seat: seat, Source: e.Source,
				Aim: e.Target, Amount: e.Amount, Options: []string{"同意", "拒绝"}})
		}
		if len(specs) > 0 {
			specs = append(specs, promptSpec{Key: zhengyi + "-finish", Name: "争义", Seat: e.Target, Source: e.Source, Aim: e.Target, Amount: e.Amount, Automatic: true})
		}
		return false, specs
	})
	registerPrompt(zhengyi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Option == "同意" {
				p := &g.Players[a.Aim]
				p.mark("mou-zhengyi-consent", p.Counters["mou-zhengyi-consent"]|(1<<a.Seat))
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: map[bool]string{true: "同意", false: "拒绝"}[g.sameTeam(s.Seat, s.Aim) && g.Players[s.Seat].HP > s.Amount]}.base(s), true
		},
	})
	registerPrompt(zhengyi+"-finish", promptHandler{Resolve: func(g *room, a promptAnswer) {
		mask := g.Players[a.Aim].Counters["mou-zhengyi-consent"]
		if mask == 0 {
			return
		}
		g.packCancelDamage()
		g.recordCombat(combatEvent{Type: "blocked", Source: a.Source, Target: a.Aim, Skill: zhengyi})
		chosen, hp := -1, -1
		for seat := range g.seatCount() {
			if mask&(1<<seat) != 0 && g.Players[seat].HP > hp {
				chosen, hp = seat, g.Players[seat].HP
			}
		}
		if chosen >= 0 {
			g.loseHP(chosen, a.Amount)
		}
	}})
	mouDone(643)
}

func mouLiwenUse(g *room, owner int) {
	seats := g.livingTargets(func(i int) bool { return g.Players[i].Counters["mou-liwen-xian"] > 0 })
	slices.SortStableFunc(seats, func(a, b int) int {
		return g.Players[b].Counters["mou-liwen-xian"] - g.Players[a].Counters["mou-liwen-xian"]
	})
	var specs []promptSpec
	for _, seat := range seats {
		if len(g.Players[seat].Hand) == 0 {
			specs = append(specs, promptSpec{Key: liwenKey() + "-empty", Name: "立文", Seat: seat, Source: owner, Automatic: true})
			continue
		}
		specs = append(specs, promptSpec{Key: liwenKey() + "-use", Name: "立文", Text: "可使用一张牌；不使用则移去贤，立文拥有者摸等量牌",
			Seat: seat, Source: owner, MinCards: 1, MaxCards: 1, Eligible: g.livingTargets(func(int) bool { return true }), MaxTargets: 1, Skip: true})
	}
	g.startPromptChain(specs)
}

func liwenKey() string { return mouID(643, 1) }

// 谋华雄：搏决、扬威。
func mouRegisterHuaXiong() {
	bojue := mouID(644, 1)
	lockedSkills[mouID(644, 2)] = true
	mouRegisterSkill(bojue, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, bojue) || g.Players[seat].Counters["mou-bojue-used"] >= 2 {
				return nil
			}
			a := actionFor(bojue, "", 0, "other")
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			g.Players[seat].mark("mou-bojue-used", g.Players[seat].Counters["mou-bojue-used"]+1)
			g.askPrompt(promptSpec{Key: bojue, Name: "搏决", Text: "选择摸一张牌或弃置一张牌", Seat: seat, Source: seat, Aim: targets[0],
				Options: []string{"摸牌", "弃牌"}, OptionCards: map[string]int{"摸牌": 0, "弃牌": 1}, MaxCards: 1, Equipment: true})
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			return 4, !g.sameTeam(t.seat, m.Target)
		},
	})
	registerPrompt(bojue, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			g.Players[a.Seat].mark("mou-bojue-choice", map[string]int{"摸牌": 1, "弃牌": 2}[a.Option])
			g.Players[a.Seat].mark("mou-bojue-card", 0)
			if len(a.Cards) > 0 {
				g.Players[a.Seat].mark("mou-bojue-card", a.Cards[0].ID)
			}
			g.askPrompt(promptSpec{Key: bojue + "-other", Name: "搏决", Text: "选择摸一张牌或弃置一张牌", Seat: a.Aim, Source: a.Seat, Aim: a.Seat,
				Options: []string{"摸牌", "弃牌"}, OptionCards: map[string]int{"摸牌": 0, "弃牌": 1}, MaxCards: 1, Equipment: true})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if len(g.Players[s.Seat].Hand) <= 1 {
				return promptAnswer{Option: "摸牌"}.base(s), true
			}
			return promptAnswer{Option: "弃牌", Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].handAndGear(), 1)}.base(s), true
		},
	})
	registerPrompt(bojue+"-other", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			owner, other := a.Aim, a.Seat
			choice := g.Players[owner].Counters["mou-bojue-choice"]
			act := func(seat, option, cardID int) {
				if option == 1 {
					g.draw(seat, 1)
					return
				}
				if c, ok := g.findOwnedCard(seat, cardID); ok {
					g.takeSkillCards(seat, []card{c})
				}
			}
			act(owner, choice, g.Players[owner].Counters["mou-bojue-card"])
			act(other, map[string]int{"摸牌": 1, "弃牌": 2}[a.Option], func() int {
				if len(a.Cards) > 0 {
					return a.Cards[0].ID
				}
				return 0
			}())
			delta := 0
			for _, option := range []int{choice, map[string]int{"摸牌": 1, "弃牌": 2}[a.Option]} {
				if option == 1 {
					delta++
				} else {
					delta--
				}
			}
			if delta == 0 {
				g.randomDiscard(owner, other)
				g.randomDiscard(other, owner)
			} else if delta == 2 {
				_ = mouVirtual(g, owner, "slash", bojue, []int{other}, true)
				if g.alive(other) && g.alive(owner) {
					_ = mouVirtual(g, other, "slash", bojue, []int{owner}, true)
				}
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if len(g.Players[s.Seat].Hand) == 0 {
				return promptAnswer{Option: "摸牌"}.base(s), true
			}
			return promptAnswer{Option: "弃牌", Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].handAndGear(), 1)}.base(s), true
		},
	})
	mouDone(644)
}

func (g *room) findOwnedCard(seat, id int) (card, bool) {
	for _, c := range g.Players[seat].handAndGear() {
		if c.ID == id {
			return c, true
		}
	}
	return card{}, false
}

// 谋公孙瓒：剿狄、保京。
func mouRegisterGongsunZan() {
	jiaodi, baojing := mouID(648, 1), mouID(648, 2)
	lockedSkills[jiaodi] = true
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || !g.hasSkill(source, jiaodi) || !mouUniqueTarget(used, target) {
			return nil
		}
		mine, theirs := g.attackRange(source), g.attackRange(target)
		if theirs <= mine {
			g.Players[source].mark(mouKey("jiaodi-damage", used.UseID), 1)
			if len(g.Players[target].Hand) > 0 {
				c := g.Players[target].Hand[rand.IntN(len(g.Players[target].Hand))]
				mouGive(g, target, source, c)
			}
		}
		if theirs >= mine {
			g.randomDiscard(source, target)
			eligible := g.livingTargets(func(i int) bool {
				return used.AffectedSeats&(1<<i) == 0 && mouCanExtraSlash(g, source, i, *used)
			})
			if len(eligible) > 0 {
				return []promptSpec{{Key: jiaodi, Name: "剿狄", Text: "选择一名角色成为此杀的额外目标", Seat: source, Source: source,
					Aim: target, CardID: used.UseID, Eligible: eligible, MinTargets: 1, MaxTargets: 1}}
			}
		}
		return nil
	})
	registerPrompt(jiaodi, promptHandler{Resolve: func(g *room, a promptAnswer) {
		mouAddSlashTarget(g, a.Seat, a.Aim, a.CardID, a.Targets[0])
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		for _, target := range s.Eligible {
			if !g.sameTeam(s.Seat, target) {
				return promptAnswer{Targets: []int{target}}.base(s), true
			}
		}
		return promptAnswer{Targets: []int{s.Eligible[0]}}.base(s), true
	}})
	packOnSlashDamage(func(g *room, source, _ int, used *card) int {
		if used != nil && g.Players[source].Counters[mouKey("jiaodi-damage", used.UseID)] > 0 {
			return 1
		}
		return 0
	})
	mouRegisterSkill(baojing, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, baojing) {
				return nil
			}
			var actions []skillAction
			for _, choice := range []string{"攻击范围+1", "攻击范围-1"} {
				a := actionFor(baojing, choice, 0, "other")
				actions = append(actions, a)
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, targets []int) error {
			delta := 1
			if m.Choice == "攻击范围-1" {
				delta = -1
			}
			p := &g.Players[targets[0]]
			p.mark("mou-baojing-delta", max(-p.weaponRange()+1, p.Counters["mou-baojing-delta"]+delta))
			p.mark("mou-baojing-owner", seat+1)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, _ []card, m *move) (float64, bool) {
			ally := g.sameTeam(t.seat, m.Target)
			return 3, ally == (info.Choice == "攻击范围+1")
		},
	})
	packOn("play-start", baojing+"-clear", func(g *room, seat int) []promptSpec {
		for i := range g.seatCount() {
			if g.Players[i].Counters["mou-baojing-owner"] == seat+1 {
				delete(g.Players[i].Counters, "mou-baojing-delta")
				delete(g.Players[i].Counters, "mou-baojing-owner")
			}
		}
		return nil
	})
	mouDone(648)
}

// 谋田丰：执谏、效竭。
func mouZhijianApply(g *room, owner, target int, c card) {
	p := &g.Players[owner]
	count := p.Counters["mou-zhijian-count"]
	g.draw(owner, max(0, 3-count))
	p.mark("mou-zhijian-count", count+1)
	mouGive(g, owner, target, c)
	receiver := &g.Players[target]
	receiver.mark("mou-zhijian-card", c.ID)
	receiver.mark("mou-zhijian-owner", owner+1)
	receiver.mark("mou-zhijian-expiry", receiver.Counters["own-turns"]+1)
}

func mouRegisterTianFeng() {
	zhijian, xiaojie := mouID(659, 1), mouID(659, 2)
	mouRegisterSkill(zhijian, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, zhijian) || g.Players[seat].Counters["mou-zhijian-count"] > 0 || len(g.Players[seat].Hand) == 0 {
				return nil
			}
			a := actionFor(zhijian, "", 1, "other")
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, selected []card, targets []int) error {
			mouZhijianApply(g, seat, targets[0], selected[0])
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, selected []card, m *move) (float64, bool) {
			return 3 - .3*float64(aiCardValue(selected[0])), g.sameTeam(t.seat, m.Target)
		},
	})
	packOnCardUsed(func(g *room, seat int, c card) {
		p := &g.Players[seat]
		cardID, owner := p.Counters["mou-zhijian-card"], p.Counters["mou-zhijian-owner"]-1
		if cardID == 0 || !g.alive(owner) {
			return
		}
		if cardID == c.ID {
			delete(p.Counters, "mou-zhijian-card")
			delete(p.Counters, "mou-zhijian-owner")
			return
		}
		delete(p.Counters, "mou-zhijian-card")
		delete(p.Counters, "mou-zhijian-owner")
		if g.hasSkill(owner, zhijian) && len(g.Players[owner].Hand) > 0 {
			g.queuePrompt(promptSpec{Key: zhijian + "-again", Name: "执谏", Text: "其下一张牌不为谏，可再对其发动执谏",
				Seat: owner, Source: owner, Aim: seat, MinCards: 1, MaxCards: 1, Skip: true})
		}
	})
	registerPrompt(zhijian+"-again", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && g.alive(a.Aim) {
				mouInvoke(g, a.Seat, zhijian)
				mouZhijianApply(g, a.Seat, a.Aim, a.Cards[0])
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !g.sameTeam(s.Seat, s.Aim), Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].Hand, 1)}.base(s), true
		},
	})
	packOn("turn-end", zhijian+"-expire", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if p.Counters["mou-zhijian-expiry"] > 0 && p.Counters["own-turns"] >= p.Counters["mou-zhijian-expiry"] {
			delete(p.Counters, "mou-zhijian-card")
			delete(p.Counters, "mou-zhijian-owner")
			delete(p.Counters, "mou-zhijian-expiry")
		}
		return nil
	})
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || source == target || !g.hasSkill(target, xiaojie) {
			return nil
		}
		last := ""
		for _, mark := range g.Players[target].UsedSkills {
			if strings.HasPrefix(mark, "mou-last-trick:") {
				last = strings.TrimPrefix(mark, "mou-last-trick:")
			}
		}
		options := []string{"摸一张牌"}
		if last != "" {
			options = append(options, "使用"+cardByID(last).Name)
		}
		return []promptSpec{{Key: xiaojie, Name: "效竭", Text: "可令此杀不可响应；结算后使用上一张普通锦囊或摸牌",
			Seat: target, Source: source, Aim: target, CardID: used.UseID, CardKind: last, Pool: []card{*used}, Options: options, Skip: true}}
	})
	registerPrompt(xiaojie, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			mouInvoke(g, a.Seat, xiaojie)
			g.Players[a.Seat].mark(mouKey("xiaojie-no-cancel", a.CardID), 1)
			after := promptSpec{Key: xiaojie + "-after", Name: "效竭", Seat: a.Seat, Source: a.Seat, CardKind: a.CardKind,
				Eligible: g.livingTargets(func(int) bool { return true }), MaxTargets: 1, Skip: true}
			mouAfterUse(g, a.CardID, a.Aim, after)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: "摸一张牌"}.base(s), true
		},
	})
	registerPrompt(xiaojie+"-after", promptHandler{
		Validate: func(g *room, s promptSpec, a promptAnswer) error {
			if a.Declined || a.CardKind == "" {
				return nil
			}
			if len(a.Targets) != 1 {
				return promptError("请选择锦囊目标")
			}
			c := card{Kind: a.CardKind, ConvertedBy: xiaojie}
			resolved, err := g.cardTarget(a.Seat, c, a.Targets[0])
			if err != nil || resolved != a.Targets[0] {
				return promptError("目标不合法")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			if a.CardKind == "" {
				g.draw(a.Seat, 1)
				return
			}
			_ = mouVirtual(g, a.Seat, a.CardKind, xiaojie, a.Targets, true)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if s.CardKind == "" {
				return promptAnswer{}.base(s), true
			}
			c := card{Kind: s.CardKind, ConvertedBy: xiaojie}
			for _, target := range s.Eligible {
				if resolved, err := g.cardTarget(s.Seat, c, target); err == nil && resolved == target {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	packOnSlashNoCancel(func(g *room, _, target int, used *card) bool {
		return used != nil && g.Players[target].Counters[mouKey("xiaojie-no-cancel", used.UseID)] > 0
	})
	mouDone(659)
}

// 谋贾诩：乱朝、完策、沉智。
func mouRegisterJiaXu() {
	luanchao, wance, chenzhi := mouID(663, 1), mouID(663, 2), mouID(663, 3)
	incarnationExcluded[luanchao] = true
	packOn("turn-start", luanchao, func(g *room, _ int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, luanchao) && g.Players[i].Counters["mou-luanchao-opening"] > 0 && !slices.Contains(g.Players[i].LimitedSkills, luanchao)
		}) {
			g.Players[owner].mark("mou-luanchao-opening", 0)
			specs = append(specs, promptSpec{Key: luanchao, Name: "乱朝", Text: "可令所有角色依次从牌堆获得杀或闪",
				Seat: owner, Source: owner, Skip: true})
		}
		return specs
	})
	registerPrompt(luanchao, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.Players[a.Seat].LimitedSkills = append(g.Players[a.Seat].LimitedSkills, luanchao)
			mouInvoke(g, a.Seat, luanchao)
			var specs []promptSpec
			for _, target := range g.livingTargets(func(int) bool { return true }) {
				specs = append(specs, promptSpec{Key: luanchao + "-pick", Name: "乱朝", Text: "选择从牌堆获得杀或闪",
					Seat: target, Source: a.Seat, Options: []string{"杀", "闪"}})
			}
			g.startPromptChain(specs)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
	registerPrompt(luanchao+"-pick", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Option == "闪" {
				mouTakeFromDeck(g, a.Seat, func(c card) bool { return c.Kind == "jink" })
				return
			}
			if _, ok := mouTakeFromDeck(g, a.Seat, func(c card) bool { return c.Kind == "slash" }); ok {
				g.Players[a.Seat].mark("mou-luanchao-boost", 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			option := "杀"
			if len(g.Players[s.Seat].Hand) > g.Players[s.Seat].HP {
				option = "闪"
			}
			return promptAnswer{Option: option}.base(s), true
		},
	})
	mouRegisterSkill(wance, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, wance) {
				return nil
			}
			var actions []skillAction
			for _, kind := range []string{"duel", "snatch", "dismantlement", "fire_attack", "iron_chain", "ex_nihilo"} {
				a := actionFor(wance, kind, 0, "any")
				actions = append(actions, a)
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, targets []int) error {
			target := targets[0]
			p := &g.Players[target]
			p.mark("mou-wance-left", min(3, mouRound(g, seat)))
			p.mark("mou-wance-owner", seat+1)
			p.UsedSkills = append(p.UsedSkills, "mou-wance-kind:"+m.Choice)
			mouWanceNext(g, target)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, _ []card, m *move) (float64, bool) {
			return 4, g.sameTeam(t.seat, m.Target) || isDamageCard(info.Choice) && !g.sameTeam(t.seat, m.Target)
		},
	})
	registerPrompt(wance+"-card", promptHandler{
		Validate: func(g *room, s promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			kind := mouWanceKind(g, s.Seat)
			c := a.Cards[0]
			c.Kind, c.OriginalKind, c.ConvertedBy = kind, c.Kind, wance
			if mouCardNeedsTarget(kind) {
				if len(a.Targets) != 1 {
					return promptError("请选择锦囊目标")
				}
				resolved, err := g.cardTarget(s.Seat, c, a.Targets[0])
				if err != nil || resolved != a.Targets[0] {
					return promptError("目标不合法")
				}
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) == 0 {
				mouWanceClear(g, a.Seat)
				return
			}
			owner := g.Players[a.Seat].Counters["mou-wance-owner"] - 1
			g.Players[a.Seat].mark("mou-wance-card", a.Cards[0].ID)
			g.Players[a.Seat].mark("mou-wance-aim", -1)
			if len(a.Targets) > 0 {
				g.Players[a.Seat].mark("mou-wance-aim", a.Targets[0])
			}
			if g.alive(owner) && len(g.Players[owner].handAndGear()) > 0 {
				g.askPrompt(promptSpec{Key: wance + "-redirect", Name: "完策", Text: "可弃置一张牌并更改此牌目标",
					Seat: owner, Source: a.Seat, Aim: a.Seat, Equipment: true, MinCards: 1, MaxCards: 1,
					Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1, Skip: true})
			} else {
				mouWancePlay(g, a.Seat)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			kind := mouWanceKind(g, s.Seat)
			for _, c := range mouLowCards(g, s.Seat, g.Players[s.Seat].Hand, len(g.Players[s.Seat].Hand)) {
				a := promptAnswer{Cards: []card{c}}.base(s)
				if !mouCardNeedsTarget(kind) {
					return a, true
				}
				converted := c
				converted.Kind, converted.ConvertedBy = kind, wance
				for _, target := range s.Eligible {
					if resolved, err := g.cardTarget(s.Seat, converted, target); err == nil && resolved == target {
						a.Targets = []int{target}
						return a, true
					}
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	registerPrompt(wance+"-redirect", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				g.takeSkillCards(a.Seat, a.Cards)
				g.Players[a.Aim].mark("mou-wance-aim", a.Targets[0])
			}
			mouWancePlay(g, a.Aim)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{Declined: true}.base(s), true },
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		seat := e.Target
		p := &g.Players[seat]
		if !g.hasSkill(seat, chenzhi) || p.Counters["mou-chenzhi-damage"] < min(3, mouRound(g, seat))-1 || len(p.handAndGear()) == 0 {
			return false, nil
		}
		return false, []promptSpec{{Key: chenzhi, Name: "沉智", Text: "可弃置一张牌，防止此伤害", Seat: seat, Source: e.Source,
			Aim: seat, Equipment: true, MinCards: 1, MaxCards: 1, Skip: true}}
	})
	registerPrompt(chenzhi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			mouInvoke(g, a.Seat, chenzhi)
			g.takeSkillCards(a.Seat, a.Cards)
			g.Players[a.Seat].mark("mou-chenzhi-used", mouRound(g, a.Seat))
			g.packCancelDamage()
			g.recordCombat(combatEvent{Type: "blocked", Source: a.Source, Target: a.Seat, Skill: chenzhi})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].handAndGear(), 1)}.base(s), true
		},
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if g.hasSkill(step.Target, chenzhi) {
			p := &g.Players[step.Target]
			p.mark("mou-chenzhi-damage", p.Counters["mou-chenzhi-damage"]+1)
		}
		return nil
	})
	packOn("turn-end", chenzhi, func(g *room, turn int) []promptSpec {
		if g.nextTurnSeat(turn) >= turn {
			return nil
		}
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			p := &g.Players[i]
			return g.hasSkill(i, chenzhi) && p.Counters["mou-chenzhi-used"] != mouRound(g, i) && p.Counters["mou-chenzhi-restore"] == 0 && mouRestorableLimited(g)
		}) {
			specs = append(specs, promptSpec{Key: chenzhi + "-restore", Name: "沉智", Text: "可复原一名角色的一个限定技（每局限一次）",
				Seat: owner, Source: owner, Skip: true})
		}
		return specs
	})
	registerPrompt(chenzhi+"-restore", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			var options []string
			for seat := range g.seatCount() {
				for _, id := range g.Players[seat].LimitedSkills {
					options = append(options, fmt.Sprintf("%d:%s", seat, id))
				}
			}
			if len(options) > 0 {
				g.askPrompt(promptSpec{Key: chenzhi + "-restore-pick", Name: "沉智", Seat: a.Seat, Source: a.Seat, Options: options})
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for seat := range g.seatCount() {
				if g.sameTeam(s.Seat, seat) && len(g.Players[seat].LimitedSkills) > 0 {
					return promptAnswer{}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	registerPrompt(chenzhi+"-restore-pick", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			parts := strings.SplitN(a.Option, ":", 2)
			seat, _ := strconv.Atoi(parts[0])
			g.Players[seat].LimitedSkills = slices.DeleteFunc(g.Players[seat].LimitedSkills, func(id string) bool { return id == parts[1] })
			g.Players[a.Seat].mark("mou-chenzhi-restore", 1)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: s.Options[0]}.base(s), true
		},
	})
	mouDone(663)
}

func mouWanceKind(g *room, seat int) string {
	for _, mark := range g.Players[seat].UsedSkills {
		if strings.HasPrefix(mark, "mou-wance-kind:") {
			return strings.TrimPrefix(mark, "mou-wance-kind:")
		}
	}
	return ""
}

func mouWanceClear(g *room, seat int) {
	p := &g.Players[seat]
	delete(p.Counters, "mou-wance-left")
	delete(p.Counters, "mou-wance-owner")
	delete(p.Counters, "mou-wance-card")
	delete(p.Counters, "mou-wance-aim")
	p.UsedSkills = slices.DeleteFunc(p.UsedSkills, func(mark string) bool { return strings.HasPrefix(mark, "mou-wance-kind:") })
}

func mouWanceNext(g *room, seat int) {
	if !g.alive(seat) || g.Players[seat].Counters["mou-wance-left"] <= 0 || len(g.Players[seat].Hand) == 0 {
		mouWanceClear(g, seat)
		return
	}
	g.queuePrompt(promptSpec{Key: mouID(663, 2) + "-card", Name: "完策", Text: "选择一张手牌当指定锦囊使用",
		Seat: seat, Source: seat, MinCards: 1, MaxCards: 1, Eligible: g.livingTargets(func(int) bool { return true }), MaxTargets: 1, Skip: true})
}

func mouWancePlay(g *room, seat int) {
	p := &g.Players[seat]
	id := mouID(663, 2)
	c, ok := g.findOwnedCard(seat, p.Counters["mou-wance-card"])
	if !ok {
		mouWanceClear(g, seat)
		return
	}
	kind := mouWanceKind(g, seat)
	c.Kind, c.OriginalKind, c.ConvertedBy = kind, c.Kind, id
	aim := p.Counters["mou-wance-aim"]
	var targets []int
	if aim >= 0 {
		targets = []int{aim}
	}
	p.mark("mou-wance-left", p.Counters["mou-wance-left"]-1)
	delete(p.Counters, "mou-wance-card")
	delete(p.Counters, "mou-wance-aim")
	if err := mouPlay(g, seat, c, []card{c}, targets, false); err == nil {
		// 当前牌的所有目标结算后，再询问下一次完策。
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-prompt", SkillPrompt: &promptSpec{Key: id + "-next", Seat: seat, Source: seat, Automatic: true}})
	} else {
		mouWanceClear(g, seat)
	}
}

func init() {
	registerPrompt(mouID(663, 2)+"-next", promptHandler{Resolve: func(g *room, a promptAnswer) { mouWanceNext(g, a.Seat) }})
}

func mouRestorableLimited(g *room) bool {
	for seat := range g.seatCount() {
		if len(g.Players[seat].LimitedSkills) > 0 {
			return true
		}
	}
	return false
}

// 谋文丑：轮战、决绝。
func mouRegisterWenChou() {
	lunzhan, juejue := mouID(681, 1), mouID(681, 2)
	lockedSkills[juejue] = true
	mouRegisterSkill(lunzhan, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, lunzhan) {
				return nil
			}
			var actions []skillAction
			for n := 1; n <= min(5, len(p.handAndGear())); n++ {
				if slices.Contains(p.UsedSkills, "mou-lunzhan-count:"+strconv.Itoa(n)) {
					continue
				}
				targets := g.livingTargets(func(i int) bool {
					if i == seat || slices.Contains(p.UsedSkills, "mou-lunzhan-ban:"+strconv.Itoa(i)) {
						return false
					}
					resolved, err := g.cardTarget(seat, card{Kind: "duel", ConvertedBy: lunzhan}, i)
					return err == nil && resolved == i
				})
				if len(targets) > 0 {
					a := actionFor(lunzhan, strconv.Itoa(n), n, "eligible")
					a.Equipment, a.EligibleTargets = true, targets
					actions = append(actions, a)
				}
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, selected []card, targets []int) error {
			g.Players[seat].UsedSkills = append(g.Players[seat].UsedSkills, "mou-lunzhan-count:"+m.Choice)
			c := selected[0]
			c.Kind, c.OriginalKind, c.ConvertedBy = "duel", c.Kind, lunzhan
			return mouPlay(g, seat, c, selected, targets, false)
		},
		Score: func(g *room, t aiTactics, _ skillAction, selected []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			value := 5 * (1 - t.responseChance(m.Target, "slash", 1))
			for _, c := range selected {
				value -= .4 * float64(aiCardValue(c))
			}
			return value, true
		},
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		c := step.DamageCard
		if c == nil || c.ConvertedBy != lunzhan || !g.alive(step.Source) || !g.hasSkill(step.Source, lunzhan) {
			return nil
		}
		g.Players[step.Source].UsedSkills = append(g.Players[step.Source].UsedSkills, "mou-lunzhan-ban:"+strconv.Itoa(step.Target))
		x := g.Players[step.Source].Counters[mouKey("target-count", step.Target)]
		return []promptSpec{{Key: lunzhan + "-draw", Name: "轮战", Text: fmt.Sprintf("可摸%d张牌，本回合不能再对该目标发动轮战", x),
			Seat: step.Source, Source: step.Source, Aim: step.Target, Amount: x, Skip: true}}
	})
	registerPrompt(lunzhan+"-draw", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				g.draw(a.Seat, a.Amount)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
	track := func(g *room, source, target int, used *card) {
		if used == nil || source < 0 || source >= g.seatCount() || target < 0 {
			return
		}
		key := mouKey("target-count", target)
		g.Players[source].mark(key, g.Players[source].Counters[key]+1)
		if !g.hasSkill(source, juejue) || g.Turn != source || !mouUniqueTarget(used, target) || packTurnMark(g, source, "mou-juejue-used") {
			return
		}
		if g.Players[source].Counters[mouKey("juejue-card", used.ID)] != g.TurnNumber+1 {
			return
		}
		packMarkTurn(g, source, "mou-juejue-used")
		n := min(g.Players[source].Counters[key], len(g.Players[target].handAndGear()))
		if n > 0 {
			g.askPrompt(promptSpec{Key: juejue, Name: "决绝", Text: fmt.Sprintf("须弃置%d张牌", n), Seat: target, Source: source,
				Aim: target, Equipment: true, MinCards: n, MaxCards: n})
		}
	}
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec { track(g, source, target, used); return nil })
	packOnTrickDivert(func(g *room, source, target int, _ string) bool {
		track(g, source, target, g.LastDamageCard)
		return false
	})
	packOnCardUsed(func(g *room, seat int, c card) {
		p := &g.Players[seat]
		if g.Turn != seat || !g.hasSkill(seat, juejue) || len(p.Hand) == 0 {
			return
		}
		var materials []card
		if c.Material != nil {
			materials = *c.Material
		} else if c.ID > 0 {
			materials = []card{c}
		}
		if len(materials) != len(p.Hand) {
			return
		}
		for _, material := range materials {
			if !slices.ContainsFunc(p.Hand, func(h card) bool { return h.ID == material.ID }) {
				return
			}
		}
		p.mark(mouKey("juejue-card", c.ID), g.TurnNumber+1)
	})
	registerPrompt(juejue, promptHandler{
		Resolve: func(g *room, a promptAnswer) { g.takeSkillCards(a.Seat, a.Cards) },
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].handAndGear(), s.MinCards)}.base(s), true
		},
	})
	mouDone(681)
}

// 谋张绣：仇猎、追剿。
func mouRegisterZhangXiu() {
	choulie, zhuijiao := mouID(687, 1), mouID(687, 2)
	incarnationExcluded[choulie] = true
	lockedSkills[zhuijiao] = true
	packOn("turn-start", choulie, func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, choulie) && !slices.Contains(g.Players[seat].LimitedSkills, choulie) {
			return []promptSpec{{Key: choulie, Name: "仇猎", Text: "可选择一名其他角色，本回合各阶段开始可对其用杀",
				Seat: seat, Source: seat, Eligible: g.livingTargets(func(i int) bool { return i != seat }), MinTargets: 1, MaxTargets: 1, Skip: true}}
		}
		return nil
	})
	registerPrompt(choulie, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.Players[a.Seat].LimitedSkills = append(g.Players[a.Seat].LimitedSkills, choulie)
			g.Players[a.Seat].mark("mou-choulie-target", a.Targets[0]+1)
			mouInvoke(g, a.Seat, choulie)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	offer := func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		target := p.Counters["mou-choulie-target"] - 1
		if !g.alive(target) || len(p.handAndGear()) == 0 || !g.hasSkill(seat, choulie) {
			return nil
		}
		return []promptSpec{{Key: choulie + "-phase", Name: "仇猎", Text: "可弃置一张牌，视为对仇猎目标使用杀",
			Seat: seat, Source: seat, Aim: target, Equipment: true, MinCards: 1, MaxCards: 1, Skip: true}}
	}
	for _, phase := range []string{"turn-start", "prepare", "draw-start", "play-start", "discard", "end"} {
		packOn(phase, choulie+phase, offer)
	}
	registerPrompt(choulie+"-phase", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Aim) {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			allowed := skillCardIDs(g.Players[a.Aim].handAndGear(), func(c card) bool { return isBasicKind(c.Kind) || cardByID(c.Kind).Type == typeWeapon })
			if len(allowed) > 0 {
				g.askPrompt(promptSpec{Key: choulie + "-cancel", Name: "仇猎", Text: "可弃置一张基本牌或武器牌，令此杀无效",
					Seat: a.Aim, Source: a.Seat, Aim: a.Seat, Equipment: true, AllowedCards: allowed, MinCards: 1, MaxCards: 1, Skip: true})
				return
			}
			_ = mouVirtual(g, a.Seat, "slash", choulie, []int{a.Aim}, true)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].handAndGear(), 1)}.base(s), true
		},
	})
	registerPrompt(choulie+"-cancel", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				g.takeSkillCards(a.Seat, a.Cards)
				g.recordCombat(combatEvent{Type: "blocked", Source: a.Source, Target: a.Seat, Skill: choulie})
				return
			}
			_ = mouVirtual(g, a.Source, "slash", choulie, []int{a.Aim}, true)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			pool := slices.DeleteFunc(g.Players[s.Seat].handAndGear(), func(c card) bool { return !slices.Contains(s.AllowedCards, c.ID) })
			return promptAnswer{Declined: g.Players[s.Seat].HP <= 1 && !g.sameTeam(s.Seat, s.Source), Cards: mouLowCards(g, s.Seat, pool, 1)}.base(s), true
		},
	})
	packOnSlashDamage(func(g *room, source, _ int, used *card) int {
		if used != nil && g.Players[source].Counters["mou-zhuijiao-use"] == used.UseID {
			return 1
		}
		return 0
	})
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || !g.hasSkill(source, zhuijiao) || g.Players[source].Counters["mou-zhuijiao-use"] != used.UseID {
			return nil
		}
		return []promptSpec{{Key: zhuijiao + "-after", Name: "追剿", Seat: source, Source: source, Aim: target,
			CardID: used.UseID, Automatic: true}}
	})
	registerPrompt(zhuijiao+"-after", promptHandler{Resolve: func(g *room, a promptAnswer) {
		// 本询问在指定目标时只登记，真正的结算后检查排在当前杀之后。
		mouAfterUse(g, a.CardID, a.Aim, promptSpec{Key: zhuijiao + "-finish", Name: "追剿", Seat: a.Seat, Source: a.Seat, CardID: a.CardID, Automatic: true})
	}})
	registerPrompt(zhuijiao+"-finish", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if mouDamageOfUse(g, a.Seat, a.CardID) == 0 && len(g.Players[a.Seat].handAndGear()) > 0 {
			g.askPrompt(promptSpec{Key: zhuijiao + "-discard", Name: "追剿", Text: "此杀仍未造成伤害，须弃置一张牌",
				Seat: a.Seat, Source: a.Seat, Equipment: true, MinCards: 1, MaxCards: 1})
		}
	}})
	registerPrompt(zhuijiao+"-discard", promptHandler{Resolve: func(g *room, a promptAnswer) { g.takeSkillCards(a.Seat, a.Cards) },
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].handAndGear(), 1)}.base(s), true
		}})
	mouDone(687)
}

// 谋卢植：司兵、敛策。
func mouLianceCheck(g *room, seat int) {
	id := mouID(692, 2)
	p := &g.Players[seat]
	if !g.alive(seat) || !g.hasSkill(seat, id) || p.Counters["mou-liance-used"] == mouRound(g, seat) || len(p.Hand) >= p.MaxHP ||
		p.Counters["mou-liance-offer-turn"] == g.TurnNumber+1 && p.Counters["mou-liance-offer-hand"] == len(p.Hand) {
		return
	}
	for other := range g.seatCount() {
		if g.alive(other) && len(g.Players[other].Hand) < len(p.Hand) {
			return
		}
	}
	p.mark("mou-liance-offer-turn", g.TurnNumber+1)
	p.mark("mou-liance-offer-hand", len(p.Hand))
	g.queuePrompt(promptSpec{Key: id, Name: "敛策", Text: "手牌为全场最少，可将手牌摸至体力上限；本回合下一次伤害+1",
		Seat: seat, Source: seat, Skip: true})
}

func mouRegisterLuZhi() {
	sibing, liance := mouID(692, 1), mouID(692, 2)
	offer := func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || source == target || !g.hasSkill(source, sibing) || packTurnMark(g, source, "mou-sibing-used") || !mouUniqueTarget(used, target) || !isDamageCard(used.Kind) {
			return nil
		}
		allowed := skillCardIDs(g.Players[source].handAndGear(), func(c card) bool { return g.isRed(source, c) })
		if len(allowed) == 0 {
			return nil
		}
		return []promptSpec{{Key: sibing, Name: "司兵", Text: "可弃任意张红色牌，令目标弃等量红色手牌，否则不能响应",
			Seat: source, Source: source, Aim: target, CardID: used.UseID, CardKind: used.Kind, Pool: []card{*used}, Equipment: true,
			AllowedCards: allowed, MinCards: 1, MaxCards: len(allowed), Skip: true}}
	}
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec { return offer(g, source, target, used) })
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		specs := offer(g, source, target, g.LastDamageCard)
		if len(specs) == 0 {
			return false
		}
		g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind, DamageCard: g.LastDamageCard}}, g.PendingQueue...)
		g.startPromptChain(specs)
		return true
	})
	registerPrompt(sibing, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			packMarkTurn(g, a.Seat, "mou-sibing-used")
			mouInvoke(g, a.Seat, sibing)
			g.takeSkillCards(a.Seat, a.Cards)
			n := len(a.Cards)
			allowed := skillCardIDs(g.Players[a.Aim].Hand, func(c card) bool { return g.isRed(a.Aim, c) })
			if len(allowed) >= n {
				g.askPrompt(promptSpec{Key: sibing + "-respond", Name: "司兵", Text: fmt.Sprintf("弃置%d张红色手牌，否则不能响应此牌", n),
					Seat: a.Aim, Source: a.Seat, Aim: a.Seat, CardID: a.CardID, CardKind: a.CardKind, AllowedCards: allowed,
					MinCards: n, MaxCards: n, Skip: true})
			} else {
				mouSibingNoResponse(g, a.Aim, a.CardID, a.CardKind)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if g.sameTeam(s.Seat, s.Aim) {
				return promptAnswer{Declined: true}.base(s), true
			}
			pool := slices.DeleteFunc(g.Players[s.Seat].handAndGear(), func(c card) bool { return !slices.Contains(s.AllowedCards, c.ID) })
			return promptAnswer{Cards: mouLowCards(g, s.Seat, pool, 1)}.base(s), true
		},
	})
	registerPrompt(sibing+"-respond", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				mouSibingNoResponse(g, a.Seat, a.CardID, a.CardKind)
			} else {
				g.takeSkillCards(a.Seat, a.Cards)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			pool := slices.DeleteFunc(g.Players[s.Seat].Hand, func(c card) bool { return !slices.Contains(s.AllowedCards, c.ID) })
			return promptAnswer{Cards: mouLowCards(g, s.Seat, pool, s.MinCards)}.base(s), true
		},
	})
	packOnSlashNoCancel(func(g *room, _, target int, used *card) bool {
		return used != nil && g.Players[target].Counters[mouKey("sibing-no-response", used.UseID)] > 0
	})
	makeAfter := func(g *room, source, target int, used *card) promptSpec {
		allowed := skillCardIDs(g.Players[target].handAndGear(), func(c card) bool { return g.isBlack(target, c) })
		return promptSpec{Key: sibing + "-after", Name: "司兵", Text: "此牌未造成伤害，可弃一张黑色牌并视为使用杀",
			Seat: target, Source: target, Aim: source, CardID: used.UseID, Equipment: true, AllowedCards: allowed, MinCards: 1, MaxCards: 1,
			Eligible: mouTargets(g, target, card{Kind: "slash", ConvertedBy: sibing}, false), MaxTargets: 1, Skip: true}
	}
	afterOffer := func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || source == target || !g.hasSkill(target, sibing) || !isDamageCard(used.Kind) ||
			len(skillCardIDs(g.Players[target].handAndGear(), func(c card) bool { return g.isBlack(target, c) })) == 0 {
			return nil
		}
		if isSlashKind(used.Kind) {
			return []promptSpec{{Key: sibing + "-schedule", Name: "司兵", Seat: target, Source: source, Aim: target, CardID: used.UseID, Automatic: true}}
		}
		spec := makeAfter(g, source, target, used)
		return []promptSpec{spec}
	}
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec { return afterOffer(g, source, target, used) })
	registerPrompt(sibing+"-schedule", promptHandler{Resolve: func(g *room, a promptAnswer) {
		for _, step := range g.PendingQueue {
			if step.Kind == "slash-target" && step.Card != nil && step.Card.UseID == a.CardID && step.Target == a.Seat {
				mouAfterUse(g, a.CardID, a.Seat, makeAfter(g, a.Source, a.Seat, step.Card))
				return
			}
		}
	}})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		specs := afterOffer(g, source, target, g.LastDamageCard)
		if len(specs) == 0 {
			return false
		}
		g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind, DamageCard: g.LastDamageCard}}, g.PendingQueue...)
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-prompt", SkillPrompt: &specs[0]})
		return true
	})
	registerPrompt(sibing+"-after", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || mouDamageOfUse(g, a.Aim, a.CardID) > 0 {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			_ = mouVirtual(g, a.Seat, "slash", sibing, a.Targets, true)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			pool := slices.DeleteFunc(g.Players[s.Seat].handAndGear(), func(c card) bool { return !slices.Contains(s.AllowedCards, c.ID) })
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					return promptAnswer{Cards: mouLowCards(g, s.Seat, pool, 1), Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	registerPrompt(sibing+"-restore", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		for key, useID := range p.Counters {
			if strings.HasPrefix(key, "mou-sibing-block:") && useID > 0 {
				id := strings.TrimPrefix(key, "mou-sibing-block:")
				delete(p.Counters, "funan:"+id)
				delete(p.Counters, key)
				_ = useID
			}
		}
	}})
	registerPrompt(liance, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			p := &g.Players[a.Seat]
			p.mark("mou-liance-used", mouRound(g, a.Seat))
			mouInvoke(g, a.Seat, liance)
			g.draw(a.Seat, p.MaxHP-len(p.Hand))
			p.mark("mou-liance-next", g.TurnNumber+1)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
	mouDone(692)
}

func mouSibingNoResponse(g *room, target, useID int, _ string) {
	p := &g.Players[target]
	p.mark(mouKey("sibing-no-response", useID), 1)
	for _, c := range p.handAndGear() {
		p.mark("funan:"+strconv.Itoa(c.ID), g.TurnNumber+1)
		p.mark(mouKey("sibing-block", c.ID), useID)
	}
	mouAfterUse(g, useID, target, promptSpec{Key: mouID(692, 1) + "-restore", Name: "司兵", Seat: target, Source: target, Automatic: true})
}

// 谋张让：赂存、蜕生。
func mouRegisterZhangRang() {
	lucun, tuisheng := mouID(697, 1), mouID(697, 2)
	incarnationExcluded[tuisheng] = true
	mouRegisterSkill(lucun, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, lucun) {
				return nil
			}
			var actions []skillAction
			for _, kind := range []string{"slash", "peach", "analeptic", "ex_nihilo", "snatch", "dismantlement", "duel", "fire_attack", "iron_chain", "savage_assault", "archery_attack", "god_salvation", "amazing_grace"} {
				if g.Players[seat].Counters[mouKey("lucun-kind", kind)] > 0 || g.Players[seat].Counters[mouKey("lucun", "round", kind)] == mouRound(g, seat) {
					continue
				}
				c := card{Kind: kind, ConvertedBy: lucun}
				if kind == "peach" && g.Players[seat].HP >= g.Players[seat].MaxHP || kind == "analeptic" && g.wineBlockReason(seat) != "" {
					continue
				}
				a := actionFor(lucun, kind, 0, "")
				if mouCardNeedsTarget(kind) {
					a.Aim = "eligible"
					a.EligibleTargets = mouTargets(g, seat, c, kind == "iron_chain")
					if kind == "iron_chain" {
						a.Targets, a.MinTargets = min(2, len(a.EligibleTargets)), 1
					}
					if len(a.EligibleTargets) == 0 {
						continue
					}
				}
				actions = append(actions, a)
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, targets []int) error {
			kind := m.Choice
			g.Players[seat].mark(mouKey("lucun-kind", kind), 1)
			g.Players[seat].mark(mouKey("lucun", "round", kind), mouRound(g, seat))
			actual := slices.Clone(targets)
			if isGroupTrick(kind) {
				actual = g.areaVictims(seat, kind, false, false)
			}
			if len(actual) > 0 {
				maxHand := -1
				var richest []int
				for _, target := range actual {
					if !g.alive(target) {
						continue
					}
					n := len(g.Players[target].Hand)
					if n > maxHand {
						maxHand, richest = n, []int{target}
					} else if n == maxHand {
						richest = append(richest, target)
					}
				}
				if len(richest) > 0 && maxHand > 0 {
					target := richest[rand.IntN(len(richest))]
					g.queuePrompt(promptSpec{Key: lucun + "-bribe", Name: "赂存", Text: "选择一张手牌置为赂", Seat: target, Source: seat, Aim: target, MinCards: 1, MaxCards: 1})
				}
			}
			err := mouVirtual(g, seat, kind, lucun, targets, false)
			if !g.Pending && len(g.PendingQueue) > 0 {
				g.advancePending()
			}
			return err
		},
		Score: func(g *room, t aiTactics, info skillAction, _ []card, m *move) (float64, bool) {
			if isGroupTrick(info.Choice) {
				return t.areaValue(info.Choice, false, false) + 2, true
			}
			return mouActiveScore(g, t, info, nil, m)
		},
	})
	registerPrompt(lucun+"-bribe", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) == 0 {
				return
			}
			c := a.Cards[0]
			if g.removeCard(a.Seat, c) {
				g.Players[a.Source].Fields = append(g.Players[a.Source].Fields, c.physical())
				g.onCardLost(a.Seat, c)
				g.recordCombat(combatEvent{Type: "move", Source: a.Seat, Target: a.Source, Skill: lucun, Detail: "置为赂"}, c)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].Hand, 1)}.base(s), true
		},
	})
	packOn("turn-end", lucun, func(g *room, _ int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, lucun) && len(g.Players[i].Fields) > 0 }) {
			specs = append(specs, promptSpec{Key: lucun + "-end", Name: "赂存", Seat: owner, Source: owner, Automatic: true})
		}
		return specs
	})
	registerPrompt(lucun+"-end", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		if len(p.Fields) == 0 {
			return
		}
		i := rand.IntN(len(p.Fields))
		c := p.Fields[i]
		p.Fields = slices.Delete(p.Fields, i, i+1)
		g.discardPublic(c)
		g.draw(a.Seat, 1)
	}})
	offer := func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, tuisheng) && !slices.Contains(g.Players[seat].LimitedSkills, tuisheng) {
			return []promptSpec{{Key: tuisheng, Name: "蜕生", Text: "可重置赂存牌名并回复1点体力，选择置手牌为赂或从弃牌堆获得牌",
				Seat: seat, Source: seat, Options: []string{"所有手牌置为赂", "获得弃牌堆牌"}, Skip: true}}
		}
		return nil
	}
	packOn("prepare", tuisheng, offer)
	packOnCanSave(func(g *room, seat, dying int) bool {
		return seat == dying && g.canUseLimitedRescue(seat, tuisheng)
	})
	mouRegisterSkill(tuisheng, packSkill{
		Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			if g.PendingKind != "dying" || g.PendingAim != seat || !g.canUseLimitedRescue(seat, tuisheng) {
				return nil
			}
			return []skillAction{actionFor(tuisheng, "所有手牌置为赂", 0, ""), actionFor(tuisheng, "获得弃牌堆牌", 0, "")}
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, _ []int) error {
			mouTuisheng(g, seat, m.Choice)
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) { return 100, true },
	})
	registerPrompt(tuisheng, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				mouTuisheng(g, a.Seat, a.Option)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: "获得弃牌堆牌"}.base(s), true
		},
	})
	mouDone(697)
}

func mouTuisheng(g *room, seat int, option string) {
	id := mouID(697, 2)
	p := &g.Players[seat]
	if slices.Contains(p.LimitedSkills, id) {
		return
	}
	p.LimitedSkills = append(p.LimitedSkills, id)
	mouInvoke(g, seat, id)
	var names []string
	for key := range p.Counters {
		if strings.HasPrefix(key, "mou-lucun-kind:") && p.Counters[key] > 0 {
			names = append(names, strings.TrimPrefix(key, "mou-lucun-kind:"))
		}
	}
	for _, kind := range names {
		delete(p.Counters, mouKey("lucun-kind", kind))
	}
	if option == "所有手牌置为赂" {
		cards := slices.Clone(p.Hand)
		p.Hand = nil
		for _, c := range cards {
			p.Fields = append(p.Fields, c.physical())
			g.onCardLost(seat, c)
		}
		g.afterHandLost(seat, len(cards))
	} else {
		var pool []card
		for _, c := range g.Discard {
			if slices.Contains(names, c.Kind) {
				pool = append(pool, c)
			}
		}
		rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		for _, c := range pool[:min(mouRound(g, seat), len(pool))] {
			if g.removeDiscard(c) {
				g.receiveCards(seat, c)
			}
		}
	}
	g.heal(seat, 1)
	if g.PendingKind == "dying" && g.Players[seat].HP > 0 {
		g.finishDyingRescue(seat)
	}
}

// 谋小乔：迷落、绝颜。
func mouRegisterXiaoQiao() {
	miluo, jueyan := mouID(705, 1), mouID(705, 2)
	mouRegisterSkill(miluo, packSkill{
		Once: true, Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, miluo) || len(g.Players[seat].Hand) == 0 {
				return nil
			}
			targets := g.livingTargets(func(i int) bool { return i != seat })
			n := min(2, len(g.Players[seat].Hand), len(targets))
			if n == 0 {
				return nil
			}
			a := actionFor(miluo, "", 1, "eligible")
			a.Min, a.Max, a.Targets, a.MinTargets, a.EligibleTargets = 1, n, n, 1, targets
			return []skillAction{a}
		},
		Valid: func(_ *room, _ int, _ skillAction, selected []card) bool {
			return len(selected) >= 1 && len(selected) <= 2
		},
		Use: func(g *room, seat int, m move, _ skillAction, selected []card, targets []int) error {
			if len(selected) != len(targets) {
				return promptError("牌数与目标数必须相同")
			}
			for i, c := range selected {
				target := targets[i]
				g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: target, Skill: miluo}, c)
				mouGive(g, seat, target, c)
				g.Players[target].mark(mouKey("miluo-card", c.ID), mouRound(g, seat))
				g.Players[seat].mark(mouKey("miluo-target", target), mouRound(g, seat))
			}
			return nil
		},
		Cards: func(g *room, seat int, info skillAction) []int {
			return skillCardIDs(mouLowCards(g, seat, g.Players[seat].Hand, info.MinTargets), func(card card) bool { return true })
		},
		Score: func(g *room, t aiTactics, info skillAction, _ []card, m *move) (float64, bool) {
			allies := g.aiSupplyTargets(t.seat, info.EligibleTargets)
			if len(allies) == 0 {
				return 0, false
			}
			m.Targets = allies[:min(info.Targets, len(allies))]
			return 3, true
		},
	})
	packOn("turn-end", miluo, func(g *room, turn int) []promptSpec {
		if g.nextTurnSeat(turn) >= turn {
			return nil
		}
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, miluo) }) {
			var without, with []int
			for target := range g.seatCount() {
				if !g.alive(target) || g.Players[owner].Counters[mouKey("miluo-target", target)] != mouRound(g, owner) {
					continue
				}
				has := slices.ContainsFunc(g.Players[target].Hand, func(c card) bool { return g.Players[target].Counters[mouKey("miluo-card", c.ID)] == mouRound(g, owner) })
				if has {
					with = append(with, target)
				} else {
					without = append(without, target)
				}
			}
			var options []string
			eligible := []int{}
			if len(without) > 0 {
				options = append(options, "失去体力")
				eligible = append(eligible, without...)
			}
			if len(with) > 0 {
				options = append(options, "回复体力")
				eligible = append(eligible, with...)
			}
			if len(options) > 0 {
				specs = append(specs, promptSpec{Key: miluo + "-end", Name: "迷落", Text: "选择一名角色执行迷落效果", Seat: owner, Source: owner,
					Options: options, Eligible: eligible, MinTargets: 1, MaxTargets: 1, Skip: true})
			}
		}
		return specs
	})
	registerPrompt(miluo+"-end", promptHandler{
		Validate: func(g *room, s promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			has := slices.ContainsFunc(g.Players[a.Targets[0]].Hand, func(c card) bool {
				return g.Players[a.Targets[0]].Counters[mouKey("miluo-card", c.ID)] == mouRound(g, s.Seat)
			})
			if (a.Option == "回复体力") != has {
				return promptError("目标不符合所选的迷落条件")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			if a.Option == "回复体力" {
				g.heal(a.Targets[0], 1)
			} else {
				g.loseHP(a.Targets[0], 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) && slices.Contains(s.Options, "回复体力") {
					a := promptAnswer{Option: "回复体力", Targets: []int{target}}.base(s)
					if handler := promptHandlers[miluo+"-end"]; handler.Validate == nil || handler.Validate(g, s, a) == nil {
						return a, true
					}
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	mouRegisterSkill(jueyan, packSkill{
		Keep: true, Respond: true,
		Actions: func(g *room, seat int) []skillAction { return mouJueyanActions(g, seat) },
		Use: func(g *room, seat int, m move, _ skillAction, selected []card, targets []int) error {
			c := selected[0]
			kind := m.Choice
			mouJueyanReveal(g, seat, c, kind)
			c.Kind, c.OriginalKind, c.ConvertedBy = kind, c.Kind, jueyan
			if g.Pending {
				return g.resolveDeclaredResponse(seat, m, c)
			}
			return mouPlay(g, seat, c, nil, targets, false)
		},
		Score: mouActiveScore,
	})
	mouDone(705)
}

func mouJueyanReveal(g *room, seat int, c card, kind string) {
	id := mouID(705, 2)
	p := &g.Players[seat]
	p.mark(mouKey("jueyan", "round", kind), mouRound(g, seat))
	p.mark(mouKey("jueyan", "round", c.Kind), mouRound(g, seat))
	g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: id}, c)
	suit := g.effectiveSuit(seat, c)
	if p.Counters[mouKey("jueyan", "suit-round", suit)] != mouRound(g, seat) {
		p.mark(mouKey("jueyan", "suit-round", suit), mouRound(g, seat))
		g.draw(seat, 1)
	}
}

func mouJueyanActions(g *room, seat int) []skillAction {
	id := mouID(705, 2)
	if !g.hasSkill(seat, id) {
		return nil
	}
	wanted := map[string]bool{}
	if g.Pending {
		switch g.PendingKind {
		case "strike", "archery":
			wanted["jink"] = true
		case "savage", "duel", "luanwu", "tiaoxin", "collateral", "blade":
			wanted["slash"] = true
		case "nullify":
			wanted["nullification"] = true
		case "dying":
			wanted["peach"] = true
			if g.PendingAim == seat {
				wanted["analeptic"] = true
			}
		default:
			return nil
		}
	} else {
		for _, kind := range []string{"slash", "fire_slash", "thunder_slash", "peach", "analeptic", "duel", "snatch", "dismantlement", "fire_attack", "iron_chain", "savage_assault", "archery_attack", "ex_nihilo", "god_salvation", "amazing_grace"} {
			wanted[kind] = true
		}
	}
	byKind := map[string][]int{}
	for _, c := range g.Players[seat].Hand {
		ordinaryTrick := isTrickKind(c.Kind)
		redBasic := isBasicKind(c.Kind) && g.isRed(seat, c)
		if (!ordinaryTrick && !redBasic) || g.Players[seat].Counters[mouKey("jueyan", "round", c.Kind)] == mouRound(g, seat) {
			continue
		}
		if wanted[c.Kind] || wanted["slash"] && isSlashKind(c.Kind) {
			byKind[c.Kind] = append(byKind[c.Kind], c.ID)
		}
	}
	var actions []skillAction
	for _, kind := range []string{"slash", "fire_slash", "thunder_slash", "jink", "peach", "analeptic", "nullification", "duel", "snatch", "dismantlement", "fire_attack", "iron_chain", "savage_assault", "archery_attack", "ex_nihilo", "god_salvation", "amazing_grace"} {
		allowed := byKind[kind]
		if len(allowed) == 0 || kind == "peach" && !g.Pending && g.Players[seat].HP >= g.Players[seat].MaxHP || kind == "analeptic" && !g.Pending && g.wineBlockReason(seat) != "" {
			continue
		}
		c := card{Kind: kind, ConvertedBy: id}
		a := actionFor(id, kind, 1, "")
		a.AllowedCards = allowed
		if mouCardNeedsTarget(kind) {
			a.Aim = "eligible"
			a.EligibleTargets = mouTargets(g, seat, c, kind == "iron_chain")
			if kind == "iron_chain" {
				a.Targets, a.MinTargets = min(2, len(a.EligibleTargets)), 1
			}
			if len(a.EligibleTargets) == 0 {
				continue
			}
		}
		actions = append(actions, a)
	}
	return actions
}

// 谋诸葛亮：知天、武靖、智绝。
func mouZhiTianCount(g *room, seat int) int {
	return max(1, 7-g.Players[seat].Counters["mou-zhi-tian-down"])
}

func mouZhiTianView(g *room, seat int) []card {
	n := min(mouZhiTianCount(g, seat), len(g.Deck))
	pool := slices.Clone(g.Deck[len(g.Deck)-n:])
	slices.Reverse(pool)
	var views []pileCardView
	var names []string
	for _, c := range pool {
		views = append(views, pileCardView{ID: c.ID, Kind: c.Kind, Suit: c.suit(), Rank: c.rank()})
		names = append(names, battleLogFace("「"+cardByID(c.Kind).Name+"」", c.suit(), c.rank()))
	}
	if len(names) > 0 {
		g.PrivateLog = append(g.PrivateLog, privateLogEntry{Seat: seat, After: g.LogOffset + len(g.Log),
			Message: "「知天」：牌堆顶依次为 " + strings.Join(names, "、") + "（仅自己可见）"})
	}
	_ = views
	return pool
}

func mouRegisterZhugeLiang() {
	zhitian, wujing, zhijue := mouID(717, 1), mouID(717, 2), mouID(717, 3)
	lockedSkills[wujing] = true
	packOn("play-start", zhitian, func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, zhitian) {
			mouZhiTianView(g, seat)
		}
		return nil
	})
	packOnJudgeDone(func(g *room, seat int, judged card) bool {
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, wujing) && g.Turn == i }) {
			if !packTurnMark(g, owner, "mou-wujing-nonhand") {
				packMarkTurn(g, owner, "mou-wujing-nonhand")
				g.draw(owner, 1)
			}
			mouMarkPhase(g, owner, "wujing")
			g.Players[owner].mark("mou-wujing-free", 1)
			_ = judged
		}
		return false
	})
	packOnDiscard(func(g *room, seat int, discarded []card) {
		if g.Turn != seat || !g.hasSkill(seat, wujing) {
			return
		}
		for _, c := range discarded {
			if !mouLastUse(g, seat, c) {
				g.Players[seat].mark("mou-wujing-free", 1)
			}
		}
	})
	packOnUnlimitedSlash(func(g *room, seat int) bool { return g.Players[seat].Counters["mou-wujing-free"] > 0 })
	packOnWine(true, func(g *room, seat int) (bool, string) { return g.Players[seat].Counters["mou-wujing-free"] > 0, "" })
	mouRegisterSkill(zhijue, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, zhijue) {
				return nil
			}
			p := &g.Players[seat]
			if p.Counters["mou-zhijue-state"] == 0 {
				if len(g.Deck)+len(g.Discard) == 0 {
					return nil
				}
				a := actionFor(zhijue, "阳", 0, "eligible")
				a.EligibleTargets = mouTargets(g, seat, card{Kind: "fire_attack", ConvertedBy: zhijue}, false)
				if len(a.EligibleTargets) > 0 {
					return []skillAction{a}
				}
				return nil
			}
			var actions []skillAction
			for _, color := range []string{"red", "black"} {
				if packTurnMark(g, seat, "mou-zhijue-"+color) {
					continue
				}
				n := 0
				for _, c := range p.Hand {
					if g.colorOf(seat, c) == color {
						n++
					}
				}
				if n > 0 {
					actions = append(actions, actionFor(zhijue, color, 0, ""))
				}
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, targets []int) error {
			p := &g.Players[seat]
			if m.Choice == "阳" {
				c, ok := g.takeTop()
				if !ok {
					return nil
				}
				c.Kind, c.OriginalKind, c.ConvertedBy = "fire_attack", c.Kind, zhijue
				p.mark("mou-zhijue-state", 1)
				mouYushiSwitch(g, seat)
				p.mark("mou-zhijue-pending", 1)
				return mouPlay(g, seat, c, []card{c}, targets, false)
			}
			color := m.Choice
			packMarkTurn(g, seat, "mou-zhijue-"+color)
			cards := slices.DeleteFunc(slices.Clone(p.Hand), func(c card) bool { return g.colorOf(seat, c) != color })
			for _, c := range cards {
				g.removeCard(seat, c)
				g.discardPublic(c)
				g.onCardLost(seat, c)
			}
			p.mark("mou-zhijue-state", 0)
			mouYushiSwitch(g, seat)
			if len(cards) > 0 {
				g.askPrompt(promptSpec{Key: zhijue + "-yin", Name: "智绝", Text: "可使用其中一张基本牌或普通锦囊牌",
					Seat: seat, Source: seat, Pool: cards, MinCards: 1, MaxCards: 1, Eligible: g.livingTargets(func(int) bool { return true }), MaxTargets: 1, Skip: true})
			}
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, _ []card, m *move) (float64, bool) {
			if info.Choice == "阳" {
				return 5, m.Target >= 0 && !g.sameTeam(t.seat, m.Target)
			}
			return 2, len(g.Players[t.seat].Hand) <= 3
		},
	})
	registerPrompt(zhijue+"-yin", promptHandler{
		Validate: func(g *room, s promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			c := a.Cards[0]
			if !isBasicKind(c.Kind) && !isTrickKind(c.Kind) || !g.canPlay(s.Seat, c) {
				return promptError("只能选择当前可使用的基本牌或普通锦囊")
			}
			if mouCardNeedsTarget(c.Kind) {
				if len(a.Targets) != 1 {
					return promptError("请选择目标")
				}
				resolved, err := g.cardTarget(s.Seat, c, a.Targets[0])
				if err != nil || resolved != a.Targets[0] {
					return promptError("目标不合法")
				}
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				p := &g.Players[a.Seat]
				p.mark("mou-zhi-tian-down", min(6, p.Counters["mou-zhi-tian-down"]+1))
				g.draw(a.Seat, 2)
				return
			}
			c := a.Cards[0]
			if !g.removeDiscard(c) {
				return
			}
			c.ConvertedBy = zhijue
			g.Players[a.Seat].mark("mou-zhijue-pending", 1)
			if err := mouPlay(g, a.Seat, c, []card{c}, a.Targets, false); err != nil {
				g.discardPublic(c)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return mouAICardFromPool(g, s), true },
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		if g.hasSkill(source, zhitian) && kind == "fire_attack" {
			spec := promptSpec{Key: zhitian + "-fire-show", Name: "知天", Text: "选择并展示一张手牌", Seat: target, Source: source, Aim: target, MinCards: 1, MaxCards: 1}
			steps := []pendingState{{Kind: "skill-prompt", SkillPrompt: &spec, Target: target, Followup: true}}
			if g.Players[source].Counters["mou-zhijue-pending"] > 0 && g.LastDamageCard != nil && g.LastDamageCard.ConvertedBy == zhijue {
				g.Players[source].mark("mou-zhijue-pending", 0)
				after := promptSpec{Key: zhijue + "-after", Name: "智绝", Seat: source, Source: source, CardID: g.LastDamageCard.UseID, Automatic: true}
				steps = append(steps, pendingState{Kind: "skill-prompt", SkillPrompt: &after})
			}
			g.PendingQueue = append(steps, g.PendingQueue...)
			if g.startNullify(source, target, kind) {
				return true
			}
			g.Pending = false
			g.advancePending()
			return true
		}
		if g.Players[source].Counters["mou-zhijue-pending"] > 0 && g.LastDamageCard != nil && g.LastDamageCard.ConvertedBy == zhijue {
			g.Players[source].mark("mou-zhijue-pending", 0)
			after := promptSpec{Key: zhijue + "-after", Name: "智绝", Seat: source, Source: source, CardID: g.LastDamageCard.UseID, Automatic: true}
			g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind, DamageCard: g.LastDamageCard},
				{Kind: "skill-prompt", SkillPrompt: &after}}, g.PendingQueue...)
			return true
		}
		return false
	})
	registerPrompt(zhitian+"-fire-show", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) == 0 {
				return
			}
			shown := a.Cards[0]
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Source, Against: "fire_attack"}, shown)
			top := mouZhiTianView(g, a.Source)
			pool := skillCardIDs(g.Players[a.Source].Hand, func(c card) bool { return g.effectiveSuit(a.Source, c) == g.effectiveSuit(a.Seat, shown) })
			allowed := append(slices.Clone(pool), skillCardIDs(top, func(card card) bool { return true })...)
			g.askPrompt(promptSpec{Key: zhitian + "-fire-discard", Name: "知天", Text: "弃同花色手牌，或选择一张知天牌代替火攻弃牌",
				Seat: a.Source, Source: a.Source, Aim: a.Seat, Pool: append(slices.Clone(g.Players[a.Source].Hand), top...), AllowedCards: allowed,
				MinCards: 1, MaxCards: 1, Skip: true})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].Hand, 1)}.base(s), true
		},
	})
	registerPrompt(zhitian+"-fire-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) == 0 {
				return
			}
			c := a.Cards[0]
			if slices.ContainsFunc(g.Players[a.Seat].Hand, func(h card) bool { return h.ID == c.ID }) {
				g.takeSkillCards(a.Seat, []card{c})
			} else {
				i := slices.IndexFunc(g.Deck, func(d card) bool { return d.ID == c.ID })
				if i < 0 {
					return
				}
				g.Deck = slices.Delete(g.Deck, i, i+1)
				g.discardPublic(c)
			}
			g.damage(a.Seat, a.Aim, 1, "fire")
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			pool := slices.DeleteFunc(slices.Clone(s.Pool), func(c card) bool { return !slices.Contains(s.AllowedCards, c.ID) })
			if len(pool) == 0 {
				return promptAnswer{Declined: true}.base(s), true
			}
			return promptAnswer{Cards: mouLowCards(g, s.Seat, pool, 1)}.base(s), true
		},
	})
	registerPrompt(zhijue+"-after", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !g.alive(a.Seat) || mouDamageOfUse(g, a.Seat, a.CardID) > 0 {
			return
		}
		p := &g.Players[a.Seat]
		p.mark("mou-zhi-tian-down", min(6, p.Counters["mou-zhi-tian-down"]+1))
		g.draw(a.Seat, 2)
	}})
	mouDone(717)
}

// 谋鲁肃：独断、英略、盟势。独断以真实阶段序列驱动重排。
func mouDuduanOrder(g *room, seat int) []int {
	n := g.Players[seat].Counters["mou-duduan-order"]
	if n == 0 {
		return nil
	}
	return []int{n / 1000 % 10, n / 100 % 10, n / 10 % 10}
}

func mouDuduanNext(g *room, seat int) {
	p := &g.Players[seat]
	order := mouDuduanOrder(g, seat)
	pos := p.Counters["mou-duduan-pos"]
	if pos >= len(order) {
		old := p.SkipDiscard
		p.SkipDiscard = true
		g.finishAfterDiscard(seat)
		p.SkipDiscard = old
		return
	}
	p.mark("mou-duduan-pos", pos+1)
	switch order[pos] {
	case 1:
		g.setTablePhase("judge")
		g.judgePhase(seat)
		if g.Pending {
			g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-prompt", SkillPrompt: &promptSpec{Key: mouID(718, 1) + "-next", Seat: seat, Source: seat, Automatic: true}})
		} else {
			mouDuduanNext(g, seat)
		}
	case 2:
		g.setTablePhase("draw")
		g.beginDrawStage(seat)
	case 3:
		g.setTablePhase("play")
		g.enterPlayPhase(seat)
	case 4:
		p.UsedSkills = append(p.UsedSkills, "play:started", "play:ended")
		_ = g.endTurn(seat, nil)
	}
}

func mouDuduanInterrupt(g *room, seat int, resume string) bool {
	if len(mouDuduanOrder(g, seat)) == 0 {
		return false
	}
	g.PendingQueue = slices.DeleteFunc(g.PendingQueue, func(step pendingState) bool { return step.Kind == resume })
	mouDuduanNext(g, seat)
	return true
}

func mouRegisterLuSu() {
	duduan, yinglue, mengshi := mouID(718, 1), mouID(718, 2), mouID(718, 3)
	incarnationExcluded[mengshi] = true
	packOn("turn-start", duduan, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, duduan) {
			return nil
		}
		var options []string
		for _, entry := range []struct {
			phase int
			name  string
		}{{1, "判定"}, {2, "摸牌"}, {3, "出牌"}, {4, "弃牌"}} {
			if g.Players[seat].Counters["mou-duduan-skip-used:"+strconv.Itoa(entry.phase)] == 0 {
				options = append(options, entry.name)
			}
		}
		if len(options) == 0 {
			return nil
		}
		return []promptSpec{{Key: duduan, Name: "独断", Text: "可摸一张牌，跳过一个阶段并交换另外两个阶段（每项限跳过一次）",
			Seat: seat, Source: seat, Options: options, Skip: true}}
	})
	registerPrompt(duduan, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.draw(a.Seat, 1)
			skip := map[string]int{"判定": 1, "摸牌": 2, "出牌": 3, "弃牌": 4}[a.Option]
			p := &g.Players[a.Seat]
			p.mark("mou-duduan-skip", skip)
			p.mark("mou-duduan-skip-used:"+strconv.Itoa(skip), 1)
			switch skip {
			case 2:
				p.SkipDraw = true
			case 3:
				p.SkipPlay = true
			case 4:
				p.SkipDiscard = true
			}
			var pairs []string
			for i := 1; i <= 4; i++ {
				for j := i + 1; j <= 4; j++ {
					if i != skip && j != skip {
						pairs = append(pairs, fmt.Sprintf("%d%d", i, j))
					}
				}
			}
			g.askPrompt(promptSpec{Key: duduan + "-swap", Name: "独断", Text: "选择交换顺序的两个阶段（1判定 2摸牌 3出牌 4弃牌）",
				Seat: a.Seat, Source: a.Seat, Options: pairs})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			option := "判定"
			if len(g.Players[s.Seat].Delayed) == 0 && len(g.Players[s.Seat].Hand) <= g.Players[s.Seat].HP {
				option = "弃牌"
			}
			if !slices.Contains(s.Options, option) {
				option = s.Options[0]
			}
			return promptAnswer{Option: option}.base(s), true
		},
	})
	registerPrompt(duduan+"-swap", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			skip := g.Players[a.Seat].Counters["mou-duduan-skip"]
			var order []int
			for phase := 1; phase <= 4; phase++ {
				if phase != skip {
					order = append(order, phase)
				}
			}
			pair, _ := strconv.Atoi(a.Option)
			x, y := pair/10, pair%10
			for i, phase := range order {
				if phase == x {
					order[i] = y
				} else if phase == y {
					order[i] = x
				}
			}
			g.Players[a.Seat].mark("mou-duduan-order", order[0]*1000+order[1]*100+order[2]*10)
			g.Players[a.Seat].mark("mou-duduan-pos", 0)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: s.Options[0]}.base(s), true
		},
	})
	packOn("prepare", duduan+"-run", func(g *room, seat int) []promptSpec {
		if len(mouDuduanOrder(g, seat)) > 0 {
			return []promptSpec{{Key: duduan + "-run", Name: "独断", Seat: seat, Source: seat, Options: []string{"继续"}}}
		}
		return nil
	})
	registerPrompt(duduan+"-run", promptHandler{Resolve: func(g *room, a promptAnswer) { mouDuduanInterrupt(g, a.Seat, "resume-prepare") }})
	packOn("draw-end", duduan+"-draw", func(g *room, seat int) []promptSpec {
		if len(mouDuduanOrder(g, seat)) > 0 {
			return []promptSpec{{Key: duduan + "-draw", Name: "独断", Seat: seat, Source: seat, Options: []string{"继续"}}}
		}
		return nil
	})
	registerPrompt(duduan+"-draw", promptHandler{Resolve: func(g *room, a promptAnswer) { mouDuduanInterrupt(g, a.Seat, "resume-play-start") }})
	packOnPlayEnd(func(g *room, seat int) {
		if len(mouDuduanOrder(g, seat)) > 0 {
			g.queuePrompt(promptSpec{Key: duduan + "-play", Name: "独断", Seat: seat, Source: seat, Automatic: true})
		}
	})
	registerPrompt(duduan+"-play", promptHandler{Resolve: func(g *room, a promptAnswer) { mouDuduanNext(g, a.Seat) }})
	packOn("discard-end", duduan+"-discard", func(g *room, seat int) []promptSpec {
		if len(mouDuduanOrder(g, seat)) > 0 {
			return []promptSpec{{Key: duduan + "-discard", Name: "独断", Seat: seat, Source: seat, Options: []string{"继续"}}}
		}
		return nil
	})
	registerPrompt(duduan+"-discard", promptHandler{Resolve: func(g *room, a promptAnswer) { mouDuduanInterrupt(g, a.Seat, "end-after-discard") }})
	registerPrompt(duduan+"-next", promptHandler{Resolve: func(g *room, a promptAnswer) { mouDuduanNext(g, a.Seat) }})
	mouRegisterSkill(yinglue, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, yinglue) {
				return nil
			}
			var actions []skillAction
			for _, choice := range []string{"失去体力", "摸两张牌"} {
				if !slices.Contains(g.Players[seat].UsedSkills, "mou-yinglue-"+choice) {
					actions = append(actions, actionFor(yinglue, choice, 0, "any"))
				}
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, targets []int) error {
			target := targets[0]
			g.Players[seat].UsedSkills = append(g.Players[seat].UsedSkills, "mou-yinglue-"+m.Choice)
			if m.Choice == "失去体力" {
				g.loseHP(target, 1)
				g.Players[target].mark("mou-yinglue-draw", 2)
			} else {
				g.draw(target, 2)
				g.Players[target].mark("mou-yinglue-discard", 1)
			}
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, _ []card, m *move) (float64, bool) {
			if info.Choice == "失去体力" {
				return 4, !g.sameTeam(t.seat, m.Target) && g.Players[m.Target].HP > 1
			}
			return 5, g.sameTeam(t.seat, m.Target)
		},
	})
	packOnDrawBonus(func(g *room, seat int) int {
		n := g.Players[seat].Counters["mou-yinglue-draw"]
		delete(g.Players[seat].Counters, "mou-yinglue-draw")
		return n
	})
	packOn("discard-end", yinglue, func(g *room, seat int) []promptSpec {
		delete(g.Players[seat].Counters, "mou-yinglue-discard")
		return nil
	})
	packOn("end", mengshi, func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, mengshi) && !slices.Contains(g.Players[seat].LimitedSkills, mengshi) && len(g.livingTargets(func(i int) bool { return i != seat })) >= 2 {
			return []promptSpec{{Key: mengshi, Name: "盟势", Text: "可失去两名其他角色体力差并交换其体力",
				Seat: seat, Source: seat, Eligible: g.livingTargets(func(i int) bool { return i != seat }), MinTargets: 2, MaxTargets: 2, Skip: true}}
		}
		return nil
	})
	registerPrompt(mengshi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			p := &g.Players[a.Seat]
			p.LimitedSkills = append(p.LimitedSkills, mengshi)
			x, y := a.Targets[0], a.Targets[1]
			g.loseHP(a.Seat, mouAbs(g.Players[x].HP-g.Players[y].HP))
			if g.alive(a.Seat) && g.alive(x) && g.alive(y) {
				g.Players[x].HP, g.Players[y].HP = g.Players[y].HP, g.Players[x].HP
				p.mark("mou-mengshi-a", x+1)
				p.mark("mou-mengshi-b", y+1)
				mouYipo(g, x)
				mouYipo(g, y)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{Declined: true}.base(s), true },
	})
	packOn("turn-end", mengshi+"-ongoing", func(g *room, _ int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, mengshi) && g.Players[i].Counters["mou-mengshi-a"] > 0 && g.Players[i].Counters["mou-mengshi-b"] > 0
		}) {
			specs = append(specs, promptSpec{Key: mengshi + "-ongoing", Name: "盟势", Seat: owner, Source: owner, Automatic: true})
		}
		return specs
	})
	registerPrompt(mengshi+"-ongoing", promptHandler{Resolve: func(g *room, a promptAnswer) {
		g.draw(a.Seat, 1)
		g.heal(a.Seat, 1)
	}})
	mouDone(718)
}

// 谋许攸：迁附、驭势、焚巢。
func mouRegisterXuYou() {
	qianfu, yushi, fenchao := mouID(719, 1), mouID(719, 2), mouID(719, 3)
	incarnationExcluded[fenchao] = true
	mouRegisterSkill(qianfu, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, qianfu) {
				return nil
			}
			kind, color := "dismantlement", "black"
			if g.Players[seat].Counters["mou-qianfu-state"] > 0 {
				kind, color = "fire_attack", "red"
			}
			if slices.Contains(g.Players[seat].AcquiredSkills, qianfu) && slices.Contains(g.Players[seat].UsedSkills, "mou-qianfu-"+kind) {
				return nil
			}
			allowed := skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return g.colorOf(seat, c) == color })
			targets := mouTargets(g, seat, card{Kind: kind, ConvertedBy: qianfu}, false)
			if len(allowed) == 0 || len(targets) == 0 {
				return nil
			}
			a := actionFor(qianfu, kind, 1, "eligible")
			a.Equipment, a.AllowedCards, a.EligibleTargets = true, allowed, targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, m move, _ skillAction, selected []card, targets []int) error {
			c := selected[0]
			c.Kind, c.OriginalKind, c.ConvertedBy = m.Choice, selected[0].Kind, qianfu
			g.Players[seat].mark("mou-qianfu-state", 1-g.Players[seat].Counters["mou-qianfu-state"])
			g.Players[seat].UsedSkills = append(g.Players[seat].UsedSkills, "mou-qianfu-"+m.Choice)
			g.Players[seat].mark("mou-qianfu-active", 1)
			for _, material := range selected {
				g.Players[seat].mark(mouKey("qianfu-discard", material.ID), 1)
			}
			mouYushiSwitch(g, seat)
			return mouPlay(g, seat, c, selected, targets, false)
		},
		Score: mouActiveScore,
	})
	packOnDiscard(func(g *room, _ int, discarded []card) {
		for seat := range g.seatCount() {
			if g.Players[seat].Counters["mou-qianfu-active"] > 0 {
				for _, c := range discarded {
					g.Players[seat].mark(mouKey("qianfu-discard", c.ID), 1)
				}
			}
		}
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		if g.Players[source].Counters["mou-qianfu-active"] == 0 || g.LastDamageCard == nil || g.LastDamageCard.ConvertedBy != qianfu {
			return false
		}
		after := promptSpec{Key: qianfu + "-after", Name: "迁附", Seat: source, Source: source, Automatic: true}
		g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind, DamageCard: g.LastDamageCard},
			{Kind: "skill-prompt", SkillPrompt: &after}}, g.PendingQueue...)
		return true
	})
	registerPrompt(qianfu+"-after", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		p.mark("mou-qianfu-active", 0)
		var pool []card
		for _, c := range g.Discard {
			if p.Counters[mouKey("qianfu-discard", c.ID)] > 0 {
				pool = append(pool, c)
			}
		}
		if len(pool) > 0 {
			g.askPrompt(promptSpec{Key: qianfu + "-top", Name: "迁附", Text: "可将因此弃置的牌置于牌堆顶（先选的最靠近牌堆顶）",
				Seat: a.Seat, Source: a.Seat, Pool: pool, MaxCards: len(pool), Skip: true})
		}
	}})
	registerPrompt(qianfu+"-top", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			for _, c := range a.Cards {
				delete(g.Players[a.Seat].Counters, mouKey("qianfu-discard", c.ID))
			}
			if a.Declined {
				return
			}
			for i := len(a.Cards) - 1; i >= 0; i-- {
				if g.removeDiscard(a.Cards[i]) {
					g.Deck = append(g.Deck, a.Cards[i])
				}
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{Declined: true}.base(s), true },
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		var specs []promptSpec
		seen := map[int]bool{}
		for _, seat := range []int{step.Source, step.Target} {
			if seat < 0 || seen[seat] || !g.alive(seat) || !g.hasSkill(seat, yushi) {
				continue
			}
			seen[seat] = true
			specs = append(specs, promptSpec{Key: yushi, Name: "驭势", Text: "可令有转换技者切换状态，或无转换技者获得迁附",
				Seat: seat, Source: seat, Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1, Skip: true})
		}
		return specs
	})
	registerPrompt(yushi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			mouInvoke(g, a.Seat, yushi)
			target := a.Targets[0]
			p := &g.Players[target]
			switch {
			case g.hasSkill(target, qianfu):
				p.mark("mou-qianfu-state", 1-p.Counters["mou-qianfu-state"])
				mouYushiSwitch(g, a.Seat)
			case g.hasSkill(target, mouID(717, 3)):
				p.mark("mou-zhijue-state", 1-p.Counters["mou-zhijue-state"])
				mouYushiSwitch(g, a.Seat)
			default:
				if !slices.Contains(p.AcquiredSkills, qianfu) {
					p.AcquiredSkills = append(p.AcquiredSkills, qianfu)
				}
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) && !g.hasSkill(target, qianfu) && !g.hasSkill(target, mouID(717, 3)) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	packOn("end", fenchao, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, fenchao) || slices.Contains(g.Players[seat].LimitedSkills, fenchao) {
			return nil
		}
		pool := slices.DeleteFunc(slices.Clone(g.Discard), func(c card) bool { return !isDamageCard(c.Kind) })
		if len(pool) == 0 {
			return nil
		}
		return []promptSpec{{Key: fenchao, Name: "焚巢", Text: "可令一名角色获得弃牌堆中的伤害牌，这些牌造成伤害改为火焰",
			Seat: seat, Source: seat, Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1, Skip: true}}
	})
	registerPrompt(fenchao, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			pool := slices.DeleteFunc(slices.Clone(g.Discard), func(c card) bool { return !isDamageCard(c.Kind) })
			g.askPrompt(promptSpec{Key: fenchao + "-cards", Name: "焚巢", Text: "选择不超过存活人数的伤害牌", Seat: a.Seat, Source: a.Seat, Aim: a.Targets[0],
				Pool: pool, MinCards: 1, MaxCards: min(len(pool), len(g.livingTargets(func(int) bool { return true })))})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	registerPrompt(fenchao+"-cards", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			p.LimitedSkills = append(p.LimitedSkills, fenchao)
			mouInvoke(g, a.Seat, fenchao)
			for _, c := range a.Cards {
				if g.removeDiscard(c) {
					g.receiveCards(a.Aim, c)
					g.Players[a.Aim].mark(mouKey("fenchao-card", c.ID), 1)
					g.Players[0].mark(mouKey("fenchao-global", c.ID), 1)
				}
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: s.Pool[:min(s.MaxCards, len(s.Pool))]}.base(s), true
		},
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		c := e.DamageCard
		if c == nil {
			c = e.SlashCard
		}
		if c == nil || e.Source < 0 || e.Source >= g.seatCount() || g.Players[e.Target].Counters["mou-fenchao-bypass"] > 0 || g.Players[0].Counters[mouKey("fenchao-global", c.ID)] == 0 {
			return false, nil
		}
		g.Players[e.Target].mark("mou-fenchao-bypass", 1)
		g.damage(e.Source, e.Target, e.Amount, "fire")
		delete(g.Players[e.Target].Counters, "mou-fenchao-bypass")
		return true, nil
	})
	mouDone(719)
}

func mouYushiSwitch(g *room, _ int) {
	for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, mouID(719, 2)) }) {
		p := &g.Players[owner]
		if p.Counters["mou-yushi-switch"] < p.MaxHP {
			p.mark("mou-yushi-switch", p.Counters["mou-yushi-switch"]+1)
			g.draw(owner, 1)
		}
	}
}

// 谋戏志才：薪传、金烬。
func mouRegisterXiZhiCai() {
	xinchuan, jinjin := mouID(723, 1), mouID(723, 2)
	packOnCardUsed(func(g *room, seat int, c card) {
		if g.hasSkill(seat, xinchuan) && isTrickKind(c.Kind) {
			g.Players[seat].mark("mou-xinchuan-pending", 1)
		}
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		if g.Players[source].Counters["mou-xinchuan-pending"] == 0 {
			return false
		}
		g.Players[source].mark("mou-xinchuan-pending", 0)
		after := promptSpec{Key: xinchuan, Name: "薪传", Seat: source, Source: source, Automatic: true}
		g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind, DamageCard: g.LastDamageCard},
			{Kind: "skill-prompt", SkillPrompt: &after}}, g.PendingQueue...)
		return true
	})
	registerPrompt(xinchuan, promptHandler{Resolve: func(g *room, a promptAnswer) {
		x := 4 - len(g.TurnDiscardSuits)
		if x <= 0 {
			return
		}
		g.Players[a.Seat].mark("mou-xinchuan-left", x)
		g.askPrompt(promptSpec{Key: xinchuan + "-target", Name: "薪传", Text: fmt.Sprintf("令一名角色依次摸并弃%d张牌", x),
			Seat: a.Seat, Source: a.Seat, Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1, Skip: true})
	}})
	registerPrompt(xinchuan+"-target", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			mouInvoke(g, a.Seat, xinchuan)
			mouXinchuanStep(g, a.Seat, a.Targets[0], g.Players[a.Seat].Counters["mou-xinchuan-left"], false)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	registerPrompt(xinchuan+"-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) > 0 {
				g.takeSkillCards(a.Seat, a.Cards)
			}
			mouXinchuanStep(g, a.Source, a.Seat, a.Amount-1, true)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].Hand, 1)}.base(s), true
		},
	})
	packOnDiscard(func(g *room, _ int, discarded []card) {
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, jinjin) && g.Players[i].Counters["mou-jinjin-lost"] == 0 }) {
			for _, c := range discarded {
				g.Players[owner].mark(mouKey("jinjin-turn", c.ID), g.TurnNumber+1)
			}
		}
	})
	mouRegisterSkill(jinjin, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, jinjin) || g.Players[seat].Counters["mou-jinjin-lost"] != 0 {
				return nil
			}
			pool := mouJinjinPool(g, seat)
			if len(pool) == 0 {
				return nil
			}
			var actions []skillAction
			for _, kind := range []string{"duel", "snatch", "dismantlement", "fire_attack", "iron_chain", "ex_nihilo", "savage_assault", "archery_attack", "god_salvation", "amazing_grace"} {
				a := actionFor(jinjin, kind, 0, "")
				if mouCardNeedsTarget(kind) {
					a.Aim = "eligible"
					a.EligibleTargets = mouTargets(g, seat, card{Kind: kind, ConvertedBy: jinjin}, kind == "iron_chain")
					if len(a.EligibleTargets) == 0 {
						continue
					}
				}
				actions = append(actions, a)
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, targets []int) error {
			pool := mouJinjinPool(g, seat)
			g.Players[seat].UsedSkills = append(g.Players[seat].UsedSkills, "mou-jinjin-kind:"+m.Choice)
			g.Players[seat].mark("mou-jinjin-target", -1)
			if len(targets) > 0 {
				g.Players[seat].mark("mou-jinjin-target", targets[0])
			}
			g.askPrompt(promptSpec{Key: jinjin, Name: "金烬", Text: "移出本回合弃牌堆中任意张不同花色的牌并失去此技能",
				Seat: seat, Source: seat, Pool: pool, MinCards: 1, MaxCards: len(pool)})
			return nil
		},
		Score: mouActiveScore,
	})
	registerPrompt(jinjin, promptHandler{
		Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
			seen := map[string]bool{}
			for _, c := range a.Cards {
				if seen[c.suit()] {
					return promptError("移出的牌花色必须不同")
				}
				seen[c.suit()] = true
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			for _, c := range a.Cards {
				if g.removeDiscard(c) {
					p.Fields = append(p.Fields, c)
				}
			}
			p.mark("mou-jinjin-lost", 1)
			kind := ""
			for _, mark := range p.UsedSkills {
				if strings.HasPrefix(mark, "mou-jinjin-kind:") {
					kind = strings.TrimPrefix(mark, "mou-jinjin-kind:")
				}
			}
			target := p.Counters["mou-jinjin-target"]
			var targets []int
			if target >= 0 {
				targets = []int{target}
			}
			_ = mouVirtual(g, a.Seat, kind, jinjin, targets, false)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			seen := map[string]bool{}
			var cards []card
			for _, c := range s.Pool {
				if !seen[c.suit()] {
					seen[c.suit()] = true
					cards = append(cards, c)
				}
			}
			return promptAnswer{Cards: cards}.base(s), true
		},
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if g.Players[step.Target].Counters["mou-jinjin-lost"] == 1 {
			g.Players[step.Target].mark("mou-jinjin-return", g.TurnNumber+1)
		}
		return nil
	})
	packOn("turn-end", jinjin+"-return", func(g *room, turn int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			return g.Players[i].Counters["mou-jinjin-lost"] == 1 && g.Players[i].Counters["mou-jinjin-return"] == g.TurnNumber+1
		}) {
			specs = append(specs, promptSpec{Key: jinjin + "-return", Name: "金烬", Text: "令一名角色获得移出的牌与金烬",
				Seat: owner, Source: owner, Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1})
		}
		return specs
	})
	registerPrompt(jinjin+"-return", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			target := a.Targets[0]
			cards := slices.Clone(p.Fields)
			p.Fields = nil
			g.receiveCards(target, cards...)
			p.mark("mou-jinjin-lost", 2)
			if !slices.Contains(g.Players[target].AcquiredSkills, jinjin) {
				g.Players[target].AcquiredSkills = append(g.Players[target].AcquiredSkills, jinjin)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			targets := g.aiSupplyTargets(s.Seat, s.Eligible)
			if len(targets) == 0 {
				targets = s.Eligible
			}
			return promptAnswer{Targets: []int{targets[0]}}.base(s), true
		},
	})
	mouDone(723)
}

func mouJinjinPool(g *room, seat int) []card {
	var pool []card
	seen := map[string]bool{}
	for _, c := range g.Discard {
		if g.Players[seat].Counters[mouKey("jinjin-turn", c.ID)] == g.TurnNumber+1 && !seen[c.suit()] {
			pool = append(pool, c)
			seen[c.suit()] = true
		}
	}
	return pool
}

func mouXinchuanStep(g *room, owner, seat, left int, discarding bool) {
	if left <= 0 || !g.alive(seat) {
		return
	}
	if len(g.Players[seat].Hand) == g.Players[seat].HP {
		seat = g.nextSeat(seat)
		if !g.alive(seat) {
			return
		}
	}
	if !discarding {
		g.draw(seat, 1)
		mouXinchuanStep(g, owner, seat, left-1, false)
		return
	}
	if len(g.Players[seat].Hand) == 0 {
		mouXinchuanStep(g, owner, g.nextSeat(seat), left, true)
		return
	}
	g.askPrompt(promptSpec{Key: mouID(723, 1) + "-discard", Name: "薪传", Text: fmt.Sprintf("弃置一张牌（剩余%d张）", left),
		Seat: seat, Source: owner, Amount: left, MinCards: 1, MaxCards: 1})
}

// 谋程昱：戾断、胆持。
func mouRegisterChengYu() {
	liduan, danchi := mouID(734, 1), mouID(734, 2)
	packOnCardUsed(func(g *room, seat int, c card) {
		if !g.hasSkill(seat, liduan) {
			return
		}
		p := &g.Players[seat]
		if isSlashKind(c.Kind) {
			p.mark("mou-liduan-trick", 1)
			p.mark("mou-liduan-slash", 0)
		} else if isTrickKind(c.Kind) {
			p.mark("mou-liduan-slash", 1)
			if p.Counters["mou-liduan-trick"] > 0 {
				g.queuePrompt(promptSpec{Key: liduan + "-clear", Name: "戾断", Seat: seat, Source: seat, Automatic: true})
			}
		}
	})
	registerPrompt(liduan+"-clear", promptHandler{Resolve: func(g *room, a promptAnswer) {
		g.Players[a.Seat].mark("mou-liduan-trick", 0)
	}})
	packOnSlashTargets(func(g *room, seat int, _ string) int { return g.Players[seat].Counters["mou-liduan-slash"] })
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		if g.Players[source].Counters["mou-liduan-trick"] == 0 {
			return false
		}
		g.Players[source].mark("mou-liduan-trick", 0)
		used := g.LastDamageCard
		eligible := g.livingTargets(func(i int) bool {
			if i == target || used != nil && used.AffectedSeats&(1<<i) != 0 {
				return false
			}
			c := card{Kind: kind}
			resolved, err := g.cardTarget(source, c, i)
			return err == nil && resolved == i
		})
		g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind, DamageCard: used}}, g.PendingQueue...)
		if len(eligible) > 0 {
			g.startPromptChain([]promptSpec{{Key: liduan, Name: "戾断", Text: "可为锦囊增加一个目标", Seat: source, Source: source, Aim: target,
				CardKind: kind, Eligible: eligible, MinTargets: 1, MaxTargets: 1, Skip: true}})
		}
		return true
	})
	registerPrompt(liduan, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			step := pendingState{Kind: "trick-start", Source: a.Seat, Target: a.Targets[0], Aim: a.Targets[0], Declared: a.CardKind, DamageCard: g.LastDamageCard}
			g.PendingQueue = slices.Insert(g.PendingQueue, 1, step)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if isDamageCard(s.CardKind) && !g.sameTeam(s.Seat, target) || !isDamageCard(s.CardKind) && g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, danchi) && !packTurnMark(g, i, "mou-danchi-used") && g.distance(i, step.Target) <= 1
		}) {
			specs = append(specs, promptSpec{Key: danchi, Name: "胆持", Text: "可令受伤角色选择一个类型；伤害来源下次用牌后触发",
				Seat: owner, Source: step.Source, Aim: step.Target, Skip: true})
		}
		return specs
	})
	registerPrompt(danchi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			packMarkTurn(g, a.Seat, "mou-danchi-used")
			g.askPrompt(promptSpec{Key: danchi + "-type", Name: "胆持", Text: "选择一个牌类型", Seat: a.Aim, Source: a.Source, Aim: a.Seat,
				Options: []string{"基本牌", "锦囊牌", "装备牌"}})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
	registerPrompt(danchi+"-type", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Source >= 0 && a.Source < g.seatCount() {
				g.Players[a.Source].mark("mou-danchi-owner", a.Aim+1)
				g.Players[a.Source].mark("mou-danchi-type", map[string]int{"基本牌": 1, "锦囊牌": 2, "装备牌": 3}[a.Option])
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: s.Options[0]}.base(s), true
		},
	})
	packOnCardUsed(func(g *room, seat int, c card) {
		p := &g.Players[seat]
		owner := p.Counters["mou-danchi-owner"] - 1
		typ := p.Counters["mou-danchi-type"]
		if owner < 0 || typ == 0 {
			return
		}
		delete(p.Counters, "mou-danchi-owner")
		delete(p.Counters, "mou-danchi-type")
		actual := 3
		if isBasicKind(c.Kind) {
			actual = 1
		} else if isTrickKind(c.Kind) {
			actual = 2
		}
		g.queuePrompt(promptSpec{Key: danchi + "-trigger", Name: "胆持", Seat: owner, Source: owner, Amount: map[bool]int{true: 1, false: 0}[actual != typ], Automatic: true})
	})
	registerPrompt(danchi+"-trigger", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !g.alive(a.Seat) {
			return
		}
		_ = mouVirtual(g, a.Seat, "ex_nihilo", danchi, []int{a.Seat}, true)
		if a.Amount > 0 {
			if target := g.defaultEnemy(a.Seat); target >= 0 {
				_ = mouVirtual(g, a.Seat, "slash", danchi, []int{target}, true)
			}
		}
	}})
	mouDone(734)
}

// 谋董昭：顺机、移势。
func mouRegisterDongZhao() {
	shunji, yishi := mouID(735, 1), mouID(735, 2)
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, shunji) && g.Players[i].Counters[mouKey("shunji", "round-target", step.Target)] != mouRound(g, i)
		}) {
			specs = append(specs, promptSpec{Key: shunji, Name: "顺机", Text: "可摸至多两张牌并交给受伤角色等量牌",
				Seat: owner, Source: owner, Aim: step.Target, Options: []string{"1", "2"}, Skip: true})
		}
		return specs
	})
	registerPrompt(shunji, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			n, _ := strconv.Atoi(a.Option)
			g.Players[a.Seat].mark(mouKey("shunji", "round-target", a.Aim), mouRound(g, a.Seat))
			g.draw(a.Seat, n)
			if len(g.Players[a.Seat].handAndGear()) >= n {
				g.askPrompt(promptSpec{Key: shunji + "-give", Name: "顺机", Text: "选择等量牌交给受伤角色", Seat: a.Seat, Source: a.Seat, Aim: a.Aim,
					Equipment: true, MinCards: n, MaxCards: n})
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !g.sameTeam(s.Seat, s.Aim), Option: "1"}.base(s), true
		},
	})
	registerPrompt(shunji+"-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			var exhausted []string
			for _, c := range a.Cards {
				if !slices.ContainsFunc(slices.DeleteFunc(slices.Clone(g.Players[a.Seat].handAndGear()), func(x card) bool { return slices.Contains(a.Cards, x) }), func(x card) bool { return x.Kind == c.Kind }) &&
					!slices.Contains(exhausted, c.Kind) {
					exhausted = append(exhausted, c.Kind)
				}
			}
			mouGive(g, a.Seat, a.Aim, a.Cards...)
			for _, kind := range exhausted {
				key := mouKey("shunji-kind", kind)
				if g.Players[a.Seat].Counters[key] == 0 && g.alive(a.Aim) {
					g.Players[a.Seat].mark(key, 1)
					g.damage(a.Seat, a.Aim, 1, "skill")
				}
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].handAndGear(), s.MinCards)}.base(s), true
		},
	})
	mouRegisterSkill(yishi, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, yishi) {
				return nil
			}
			for seat := range g.seatCount() {
				if g.alive(seat) && len(g.Players[seat].equipment())+len(g.Players[seat].Delayed) > 0 {
					return []skillAction{actionFor(yishi, "", 0, "")}
				}
			}
			return nil
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, _ []int) error {
			p := &g.Players[seat]
			seen := map[string]bool{}
			var keep, discard []card
			for _, c := range p.Hand {
				suit := g.effectiveSuit(seat, c)
				if !seen[suit] {
					seen[suit] = true
					keep = append(keep, c)
				} else {
					discard = append(discard, c)
				}
			}
			g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Skill: yishi}, keep...)
			for _, c := range discard {
				g.removeCard(seat, c)
				g.discardPublic(c)
				g.onCardLost(seat, c)
			}
			if len(discard) == 0 {
				p.mark("mou-yishi-no-loss", 1)
			}
			var pool []card
			for i := range g.seatCount() {
				if g.alive(i) {
					pool = append(pool, g.Players[i].equipment()...)
					pool = append(pool, g.Players[i].Delayed...)
				}
			}
			g.askPrompt(promptSpec{Key: yishi + "-move", Name: "移势", Text: "选择场上一张牌及移动目标", Seat: seat, Source: seat,
				Pool: pool, MinCards: 1, MaxCards: 1, Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1})
			return nil
		},
		Score: func(g *room, _ aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) { return 3, true },
	})
	registerPrompt(yishi+"-move", promptHandler{
		Validate: func(g *room, _ promptSpec, a promptAnswer) error {
			c, target := a.Cards[0], a.Targets[0]
			if isDelayedKind(c.delayedKind()) && (target == a.Seat || g.Players[target].hasDelayed(c.delayedKind())) {
				return promptError("延时锦囊目标不合法")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			c, target := a.Cards[0], a.Targets[0]
			owner := -1
			for i := range g.seatCount() {
				if slices.ContainsFunc(g.Players[i].equipment(), func(x card) bool { return x.ID == c.ID }) || slices.ContainsFunc(g.Players[i].Delayed, func(x card) bool { return x.ID == c.ID }) {
					owner = i
					break
				}
			}
			if owner < 0 || owner == target {
				return
			}
			if isDelayedKind(c.delayedKind()) {
				g.Players[owner].Delayed = slices.DeleteFunc(g.Players[owner].Delayed, func(x card) bool { return x.ID == c.ID })
				g.placeDelayed(target, c, c.delayedKind())
			} else {
				g.removeCard(owner, c)
				g.equipCard(target, c)
			}
			g.onCardLost(owner, c)
			if g.Players[a.Seat].Counters["mou-yishi-no-loss"] > 0 {
				g.Players[a.Seat].mark("mou-yishi-suit:"+c.suit(), 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if len(s.Pool) == 0 || len(s.Eligible) == 0 {
				return promptAnswer{}, false
			}
			return promptAnswer{Cards: []card{s.Pool[0]}, Targets: []int{s.Eligible[0]}}.base(s), true
		},
	})
	packOnCardLost(func(g *room, seat int, c card) {
		if !mouLastUse(g, seat, c) && g.Players[seat].Counters["mou-yishi-suit:"+c.suit()] > 0 {
			g.draw(seat, 1)
		}
	})
	mouDone(735)
}

// 谋祝融：刃掣、牙镰。
func mouRegisterZhuRong() {
	renchuo, yalian := mouID(765, 1), mouID(765, 2)
	countSlash := func(g *room) int {
		n := 0
		for _, c := range g.Discard {
			if isSlashKind(c.Kind) && g.Players[0].Counters[mouKey("discard-turn", c.ID)] == g.TurnNumber+1 {
				n++
			}
		}
		return n
	}
	mouRegisterSkill(renchuo, packSkill{
		Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, renchuo) {
				return nil
			}
			x := max(1, countSlash(g))
			if g.Players[seat].Counters["mou-renchuo-used"] >= x || len(g.Players[seat].handAndGear()) < x {
				return nil
			}
			targets := g.livingTargets(func(i int) bool { return i != seat && len(g.Players[i].handAndGear()) > 0 })
			if len(targets) == 0 {
				return nil
			}
			a := actionFor(renchuo, "", x, "eligible")
			a.Equipment, a.EligibleTargets, a.Targets, a.MinTargets = true, targets, min(x, len(targets)), 1
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, selected []card, targets []int) error {
			x := len(selected)
			g.Players[seat].mark("mou-renchuo-used", g.Players[seat].Counters["mou-renchuo-used"]+1)
			var specs []promptSpec
			for _, target := range targets {
				specs = append(specs, promptSpec{Key: renchuo + "-discard", Name: "刃掣", Text: "须弃置一张牌", Seat: target, Source: seat,
					Aim: seat, Equipment: true, MinCards: 1, MaxCards: 1})
			}
			g.Players[seat].mark("mou-renchuo-draw", 0)
			g.startPromptChain(specs)
			_ = x
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, selected []card, m *move) (float64, bool) {
			value := 0.0
			for _, c := range selected {
				value -= .3 * float64(aiCardValue(c))
			}
			return value + 4, m.Target >= 0 && !g.sameTeam(t.seat, m.Target)
		},
	})
	registerPrompt(renchuo+"-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) == 0 {
				return
			}
			c := a.Cards[0]
			g.takeSkillCards(a.Seat, a.Cards)
			if !isSlashKind(c.Kind) && g.alive(a.Aim) {
				g.draw(a.Aim, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: mouLowCards(g, s.Seat, g.Players[s.Seat].handAndGear(), 1)}.base(s), true
		},
	})
	phaseOffer := func(g *room, _ int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, yalian) && mouPhaseMarked(g, i, "yalian-lost") }) {
			x := max(1, countSlash(g))
			eligible := g.livingTargets(func(target int) bool {
				return target != owner && len(g.Players[target].Hand) <= x && mouCanExtraSlash(g, owner, target, card{Kind: "fire_slash"})
			})
			if len(eligible) > 0 {
				specs = append(specs, promptSpec{Key: yalian, Name: "牙镰", Text: "可视为对手牌数不大于X的角色使用火杀",
					Seat: owner, Source: owner, Eligible: eligible, MinTargets: 1, MaxTargets: len(eligible), Skip: true})
			}
		}
		return specs
	}
	for _, phase := range []string{"prepare", "draw-start", "draw-end", "discard-end", "turn-end"} {
		packOn(phase, yalian+phase, phaseOffer)
	}
	packOnPlayEnd(func(g *room, _ int) { g.startPromptChain(phaseOffer(g, -1)) })
	packOnSlashTargets(func(g *room, seat int, _ string) int {
		if g.Players[seat].Counters["mou-yalian-multi"] > 0 {
			return seatLimit
		}
		return 0
	})
	registerPrompt(yalian, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				mouInvoke(g, a.Seat, yalian)
				g.Players[a.Seat].mark("mou-yalian-multi", 1)
				_ = mouVirtual(g, a.Seat, "fire_slash", yalian, a.Targets, true)
				delete(g.Players[a.Seat].Counters, "mou-yalian-multi")
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			var targets []int
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					targets = append(targets, target)
				}
			}
			return promptAnswer{Declined: len(targets) == 0, Targets: targets}.base(s), true
		},
	})
	mouDone(765)
}

// 谋周瑜：顾曲、醉锋。
func mouRegisterZhouYu() {
	guqu, zuifeng := mouID(770, 1), mouID(770, 2)
	lockedSkills[guqu] = true
	mouRegisterSkill(zuifeng, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, zuifeng) || p.Counters["mou-zuifeng-used"] >= p.MaxHP {
				return nil
			}
			var actions []skillAction
			for _, c := range p.Hand {
				unique := true
				for _, other := range p.Hand {
					if other.ID != c.ID && g.effectiveSuit(seat, other) == g.effectiveSuit(seat, c) {
						unique = false
						break
					}
				}
				if unique {
					a := actionFor(zuifeng, c.suit(), 1, "eligible")
					a.AllowedCards = []int{c.ID}
					a.EligibleTargets = g.livingTargets(func(i int) bool { return len(g.Players[i].Hand) > 0 })
					if len(a.EligibleTargets) > 0 {
						actions = append(actions, a)
					}
				}
			}
			return actions
		},
		Use: func(g *room, seat int, _ move, _ skillAction, selected []card, targets []int) error {
			g.Players[seat].mark("mou-zuifeng-used", g.Players[seat].Counters["mou-zuifeng-used"]+1)
			g.Players[seat].mark(mouKey("zuifeng-cost", targets[0]), selected[0].ID)
			var views []pileCardView
			for _, hand := range g.Players[targets[0]].Hand {
				views = append(views, pileCardView{ID: hand.ID, Kind: hand.Kind, Suit: hand.suit(), Rank: hand.rank()})
			}
			g.recordHandView(seat, targets[0], zuifeng, views)
			g.askPrompt(promptSpec{Key: zuifeng, Name: "醉锋", Text: "观看其手牌并展示其中一张", Seat: seat, Source: seat, Aim: targets[0],
				Pool: slices.Clone(g.Players[targets[0]].Hand), MinCards: 1, MaxCards: 1})
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, selected []card, m *move) (float64, bool) {
			return 4 - .3*float64(aiCardValue(selected[0])), m.Target >= 0 && !g.sameTeam(t.seat, m.Target)
		},
	})
	registerPrompt(zuifeng, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) == 0 {
				return
			}
			shown := a.Cards[0]
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Aim, Target: a.Seat, Skill: zuifeng}, shown)
			g.Players[a.Aim].mark(mouKey("que", shown.ID), a.Seat+1)
			mouGuquRestrict(g, a.Seat)
			costID := g.Players[a.Seat].Counters[mouKey("zuifeng-cost", a.Aim)]
			cost, _ := g.findOwnedCard(a.Seat, costID)
			if cost.ID != 0 {
				g.takeSkillCards(a.Seat, []card{cost})
			}
			if cost.ID != 0 && g.effectiveSuit(a.Seat, cost) == g.effectiveSuit(a.Aim, shown) {
				g.damage(a.Seat, a.Aim, 1, "fire")
			}
			if g.alive(a.Aim) && g.alive(a.Seat) {
				g.askPrompt(promptSpec{Key: zuifeng + "-wine", Name: "醉锋", Text: "可将展示的牌当酒对谋周瑜使用",
					Seat: a.Aim, Source: a.Seat, Aim: a.Seat, Pool: []card{shown}, MinCards: 1, MaxCards: 1, Skip: true})
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if len(s.Pool) == 0 {
				return promptAnswer{}, false
			}
			c := s.Pool[rand.IntN(len(s.Pool))]
			return promptAnswer{Cards: []card{c}}.base(s), true
		},
	})
	registerPrompt(zuifeng+"-wine", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) == 0 {
				return
			}
			c := a.Cards[0]
			if !g.removeCard(a.Seat, c) {
				return
			}
			c.Kind, c.OriginalKind, c.ConvertedBy = "analeptic", c.Kind, zuifeng
			g.recordCombat(combatEvent{Source: a.Seat, Target: a.Aim, Card: "analeptic", Skill: zuifeng}, c)
			g.noteUsedCard(a.Seat, c)
			g.discardPublic(c)
			g.onCardLost(a.Seat, c)
			if g.Players[a.Aim].HP <= 0 {
				g.heal(a.Aim, 1)
			} else {
				g.Players[a.Aim].Drunk = true
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !g.sameTeam(s.Seat, s.Aim), Cards: slices.Clone(s.Pool)}.base(s), true
		},
	})
	packOnCardUsed(func(g *room, seat int, c card) {
		owner := g.Players[seat].Counters[mouKey("que", c.ID)] - 1
		if owner >= 0 && g.hasSkill(owner, guqu) && g.Turn == owner {
			g.draw(owner, 2)
		}
	})
	packOnGain(func(g *room, _ int, _ []card) {
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, guqu) && g.Turn == i }) {
			mouGuquRestrict(g, owner)
		}
	})
	mouDone(770)
}

func mouGuquRestrict(g *room, owner int) {
	for seat := range g.seatCount() {
		if seat == owner || !g.alive(seat) {
			continue
		}
		for _, c := range g.Players[seat].Hand {
			if g.Players[seat].Counters[mouKey("que", c.ID)] != owner+1 {
				g.Players[seat].mark("funan:"+strconv.Itoa(c.ID), g.TurnNumber+1)
			}
		}
	}
}

func mouAbs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
