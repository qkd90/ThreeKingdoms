package server

import (
	"fmt"
	"math/bits"
	"slices"
	"strings"
)

const (
	kwWuZhiheng   = "guo_2030_1"
	kwWuQixi      = "guo_2031_1"
	kwWuKeji      = "guo_2032_1"
	kwWuMouduan   = "guo_2032_2"
	kwWuKurou     = "guo_2033_1"
	kwWuYingzi    = "guo_2034_1"
	kwWuFanjian   = "guo_2034_2"
	kwWuGuose     = "guo_2035_1"
	kwWuLiuli     = "guo_2035_2"
	kwWuQianxun   = "guo_2036_1"
	kwWuDushi     = "guo_2036_2"
	kwWuXiaoji    = "guo_2037_1"
	kwWuJieyin    = "guo_2037_2"
	kwWuYinghun   = "guo_2038_1"
	kwWuHongyan   = "guo_2039_1"
	kwWuTianxiang = "guo_2039_2"
	kwWuTianyi    = "guo_2040_1"
	kwWuBuqu      = "guo_2041_1"
	kwWuFenji     = "guo_2041_2"
	kwWuHaoshi    = "guo_2042_1"
	kwWuDimeng    = "guo_2042_2"
	kwWuZhijian   = "guo_2043_1"
	kwWuGuzheng   = "guo_2043_2"
	kwWuDuanbing  = "guo_2044_1"
	kwWuFenxun    = "guo_2044_2"

	kwWuConservation = "kw_wu_conservation"

	kwWuKejiTurn       = "kw-wu-keji-turn"
	kwWuPlayColors     = "kw-wu-play-colors"
	kwWuPlaySuits      = "kw-wu-play-suits"
	kwWuPlayTypes      = "kw-wu-play-types"
	kwWuKurouPending   = "kw-wu-kurou-pending"
	kwWuKurouPhase     = "kw-wu-kurou-phase"
	kwWuDushiPhase     = "kw-wu-dushi-phase"
	kwWuDushiCount     = "kw-wu-dushi-count"
	kwWuBuquRecovering = "kw-wu-buqu-recovering"
	kwWuFenxunTurn     = "kw-wu-fenxun-turn"
	kwWuFenxunTarget   = "kw-wu-fenxun-target"
)

// 这些技能的目标、费用、次数和结算均与既有身份实现一致。规则不同的技能一律在下方独立登记。
func kwWuAlias(entries map[string]string) {
	registerKingdomWarSkillAliases(entries)
}

func kwWuHasGeneral(p *player, id string) bool {
	return p.Role == id || p.SubRole == id
}

func kwWuCheapest(g *room, seat int, equipment bool, count int) []card {
	return g.aiPromptMaterial(promptSpec{Seat: seat, Equipment: equipment}, count, false)
}

func kwWuRecordPlay(g *room, seat int, used card) {
	if g.KingdomWar == nil || g.Turn != seat || g.TablePhase != "play" || !g.alive(seat) {
		return
	}
	p := &g.Players[seat]
	switch g.colorOf(seat, used) {
	case "red":
		p.mark(kwWuPlayColors, p.Counters[kwWuPlayColors]|1)
	case "black":
		p.mark(kwWuPlayColors, p.Counters[kwWuPlayColors]|2)
	}
	suit := g.effectiveSuit(seat, used)
	if bit := 1 << suitOrder[suit]; suit == spade || suit == heart || suit == club || suit == diamond {
		p.mark(kwWuPlaySuits, p.Counters[kwWuPlaySuits]|bit)
	}
	kind := cardType(used.Kind)
	if used.Kind == kwWuConservation {
		kind = typeTrick
	}
	var bit int
	switch kind {
	case "basic":
		bit = 1
	case "trick":
		bit = 2
	case "equip":
		bit = 4
	}
	if bit != 0 {
		p.mark(kwWuPlayTypes, p.Counters[kwWuPlayTypes]|bit)
	}
}

func kwWuMouduanReady(p *player) bool {
	return p.Counters[kwWuPlaySuits] == 15 || bits.OnesCount(uint(p.Counters[kwWuPlayTypes])) >= 3
}

func kwWuDiscardPool(g *room, cards []card) []card {
	var pool []card
	for _, c := range cards {
		if !slices.ContainsFunc(g.Discard, func(current card) bool { return current.ID == c.ID }) ||
			slices.ContainsFunc(pool, func(current card) bool { return current.ID == c.ID }) {
			continue
		}
		pool = append(pool, c)
	}
	return pool
}

func kwWuMoveDestinations(g *room, seat, from int, c card) []int {
	kind := c.delayedKind()
	var targets []int
	for to := range g.seatCount() {
		if to == from || !g.alive(to) {
			continue
		}
		receiver := &g.Players[to]
		if isEquipKind(kind) {
			if slot := receiver.slot(kind); slot == nil || *slot != nil {
				continue
			}
		} else {
			played := c
			played.Kind = kind
			if !isDelayedKind(kind) || receiver.hasDelayed(kind) || g.hasSkill(to, "weimu") && g.isBlack(from, c) ||
				g.packTargetBlocked(seat, played, to) {
				continue
			}
		}
		targets = append(targets, to)
	}
	return targets
}

func kwWuFieldCard(g *room, id int) (int, card, bool) {
	for from := range g.seatCount() {
		if !g.alive(from) {
			continue
		}
		for _, c := range append(g.Players[from].equipment(), g.Players[from].Delayed...) {
			if c.ID == id {
				return from, c, true
			}
		}
	}
	return -1, card{}, false
}

func kwWuMoveScore(g *room, seat, from, to int, c card) float64 {
	kind := c.delayedKind()
	ownerAlly, receiverAlly := g.sameTeam(seat, from), g.sameTeam(seat, to)
	if isEquipKind(kind) {
		value := float64(aiCardValue(c))
		switch {
		case !ownerAlly && receiverAlly:
			return value + 2
		case ownerAlly && !receiverAlly:
			return -value - 2
		default:
			return 0
		}
	}
	threat := func(target int) float64 {
		value := 4.0
		if kind == "indulgence" {
			value += float64(len(g.Players[target].Hand)) * .35
		} else if kind == "lightning" {
			value += 2
		}
		if g.sameTeam(seat, target) {
			return -value
		}
		return value
	}
	return threat(to) - threat(from)
}

func kwWuBestMove(g *room, seat int, pool []card) (card, []int, float64) {
	var best card
	var targets []int
	bestScore := 0.0
	for _, c := range pool {
		from, current, ok := kwWuFieldCard(g, c.ID)
		if !ok {
			continue
		}
		for _, to := range kwWuMoveDestinations(g, seat, from, current) {
			if score := kwWuMoveScore(g, seat, from, to, current); score > bestScore {
				best, targets, bestScore = current, []int{to}, score
			}
		}
	}
	return best, targets, bestScore
}

func kwWuRegisterLvmeng() {
	packOn("discard", kwWuKeji, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.hasSkill(seat, kwWuKeji) || p.Counters[kwWuPlayColors] == 3 && !p.SkipPlay {
			return nil
		}
		return []promptSpec{{Key: "guo-wu-keji", Name: "克己", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt("guo-wu-keji", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		if !g.hasSkill(a.Seat, kwWuKeji) || p.Counters[kwWuPlayColors] == 3 && !p.SkipPlay {
			return
		}
		p.mark(kwWuKejiTurn, g.TurnNumber+1)
		g.announceSkill(a.Seat, kwWuKeji)
		g.record(g.battleLogName(a.Seat) + " 的「克己」令本回合手牌上限+4")
	}})

	packOn("end", kwWuMouduan, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, kwWuMouduan) || !kwWuMouduanReady(&g.Players[seat]) {
			return nil
		}
		var pool []card
		for from := range g.seatCount() {
			if !g.alive(from) {
				continue
			}
			for _, c := range append(g.Players[from].equipment(), g.Players[from].Delayed...) {
				if len(kwWuMoveDestinations(g, seat, from, c)) > 0 {
					pool = append(pool, c)
				}
			}
		}
		if len(pool) == 0 {
			return nil
		}
		return []promptSpec{{Key: "guo-wu-mouduan", Name: "谋断", Text: "可选择场上一张装备牌或延时锦囊牌并移动之", Seat: seat, Source: seat,
			Pool: pool, MinCards: 1, MaxCards: 1, Skip: true}}
	})
	registerPrompt("guo-wu-mouduan", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			from, c, ok := kwWuFieldCard(g, a.Cards[0].ID)
			if !ok || len(kwWuMoveDestinations(g, spec.Seat, from, c)) == 0 {
				return promptError("这张牌已不能移动")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || len(a.Cards) != 1 {
				return
			}
			from, c, ok := kwWuFieldCard(g, a.Cards[0].ID)
			if !ok {
				return
			}
			destinations := kwWuMoveDestinations(g, a.Seat, from, c)
			if len(destinations) == 0 {
				return
			}
			g.announceSkill(a.Seat, kwWuMouduan)
			g.askPrompt(promptSpec{Key: "guo-wu-mouduan-to", Name: "谋断", Text: "选择移动此牌的目标角色", Seat: a.Seat, Source: a.Seat,
				CardID: c.ID, Amount: from, Eligible: destinations, MinTargets: 1, MaxTargets: 1})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			c, _, score := kwWuBestMove(g, spec.Seat, spec.Pool)
			return promptAnswer{Cards: []card{c}, Declined: score <= 0}.base(spec), true
		},
	})
	registerPrompt("guo-wu-mouduan-to", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			from, c, ok := kwWuFieldCard(g, spec.CardID)
			if !ok || from != spec.Amount || len(a.Targets) != 1 ||
				!slices.Contains(kwWuMoveDestinations(g, spec.Seat, from, c), a.Targets[0]) {
				return promptError("目标角色已不能接收此牌")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) != 1 {
				return
			}
			from, c, ok := kwWuFieldCard(g, a.CardID)
			to := a.Targets[0]
			if !ok || !slices.Contains(kwWuMoveDestinations(g, a.Seat, from, c), to) || !g.removeAreaCard(from, c) {
				return
			}
			kind := c.delayedKind()
			if isEquipKind(kind) {
				g.equipCard(to, c)
			} else {
				g.Players[to].Delayed = append(g.Players[to].Delayed, c)
			}
			g.onCardLost(from, c)
			g.recordCombat(combatEvent{Type: "move", Source: a.Seat, Target: to, Card: kind, Suit: c.suit(), Rank: c.rank(), Skill: kwWuMouduan, Count: 1})
			g.record(fmt.Sprintf("「谋断」：%s 将 %s 的「%s」移动给 %s", g.battleLogName(a.Seat), g.battleLogName(from), cardByID(kind).Name, g.battleLogName(to)))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			from, c, ok := kwWuFieldCard(g, spec.CardID)
			if !ok {
				return promptAnswer{}, false
			}
			answer := promptAnswer{}.base(spec)
			best := 0.0
			for _, to := range spec.Eligible {
				if score := kwWuMoveScore(g, spec.Seat, from, to, c); score > best {
					answer.Targets, best = []int{to}, score
				}
			}
			return answer, len(answer.Targets) == 1
		},
	})
}

func kwWuRegisterHuanggai() {
	registerPackSkill(kwWuKurou, packSkill{
		Once: true, Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, kwWuKurou) || len(p.Hand)+len(p.equipment()) == 0 {
				return nil
			}
			a := actionFor(kwWuKurou, "", 1, "")
			a.Equipment = true
			a.Name = "苦肉·弃牌并失去体力"
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			p.mark(kwWuKurouPending, 1)
			g.loseHP(seat, 1)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			p := &g.Players[t.seat]
			if len(selected) != 1 || p.HP <= 1 && !g.hasSkill(t.seat, kwWuBuqu) {
				return 0, false
			}
			score := 7.0 - .45*float64(aiCardValue(selected[0]))
			if slices.ContainsFunc(p.Hand, func(c card) bool { return isSlashKind(g.effectiveCard(t.seat, c).Kind) }) {
				score += 1.5
			}
			return score, score > 1
		},
	})
}

func kwWuLiuliTargets(g *room, source, defender int, used *card) []int {
	played := card{Kind: "slash"}
	if used != nil {
		played = *used
	}
	var targets []int
	for other := range g.seatCount() {
		if other == defender || !g.alive(other) || g.distance(defender, other) > g.attackRange(defender) ||
			g.slashProhibited(source, other) || g.packTargetBlocked(source, played, other) ||
			g.hasSkill(other, "kongcheng") && len(g.Players[other].Hand) == 0 {
			continue
		}
		targets = append(targets, other)
	}
	return targets
}

func kwWuLiuliSpec(g *room, source, defender int, used *card, useID int) (promptSpec, bool) {
	targets := kwWuLiuliTargets(g, source, defender, used)
	if len(targets) == 0 || len(g.Players[defender].Hand)+len(g.Players[defender].equipment()) == 0 {
		return promptSpec{}, false
	}
	return promptSpec{Key: "guo-wu-liuli", Name: "流离", Text: "可弃置一张牌，将此【杀】转移给你攻击范围内的一名其他角色", Seat: defender, Source: source, Aim: defender,
		CardID: useID, Equipment: true, MinCards: 1, MaxCards: 1, Eligible: targets, MinTargets: 1, MaxTargets: 1, Options: []string{"转移"}, Skip: true}, true
}

func kwWuLiuliAI(g *room, spec promptSpec) (promptAnswer, bool) {
	answer := promptAnswer{Declined: true}.base(spec)
	t := g.aiTactics(spec.Seat, aiStandard)
	costs := kwWuCheapest(g, spec.Seat, true, 1)
	if len(costs) == 0 {
		return answer, true
	}
	best := 1.0
	for _, target := range spec.Eligible {
		if g.sameTeam(spec.Seat, target) {
			continue
		}
		score := t.attackValue(target, 1) - .45*float64(aiCardValue(costs[0]))
		if score > best {
			answer.Declined, answer.Option, answer.Cards, answer.Targets = false, "转移", costs, []int{target}
			best = score
		}
	}
	return answer, true
}

func kwWuRegisterDaqiao() {
	registerPackSkill(kwWuGuose, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, kwWuGuose) {
				return nil
			}
			allowed := skillCardIDs(p.handAndGear(), func(c card) bool {
				return g.effectiveSuit(seat, c) == diamond && !g.qianxiBlocked(seat, c) && !g.fuhunJieBlocked(seat, c)
			})
			if len(allowed) == 0 {
				return nil
			}
			a := actionFor(kwWuGuose, "indulgence", 1, "eligible")
			a.Name, a.Equipment, a.AllowedCards = "国色·当乐不思蜀", true, allowed
			converted := card{Kind: "indulgence", Suit: diamond, ConvertedBy: kwWuGuose}
			for other := range g.seatCount() {
				if other != seat && g.alive(other) && !g.Players[other].hasDelayed("indulgence") {
					if target, err := g.cardTarget(seat, converted, other); err == nil && target == other {
						a.EligibleTargets = append(a.EligibleTargets, other)
					}
				}
			}
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{a}
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			return len(selected) == 1 && g.effectiveSuit(seat, selected[0]) == diamond
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(selected) != 1 || len(targets) != 1 {
				return promptError("请选择一张方片牌和一名其他角色")
			}
			cost, target := selected[0], targets[0]
			converted := cost
			converted.Kind, converted.OriginalKind, converted.ConvertedBy, converted.Material = "indulgence", cost.Kind, kwWuGuose, &selected
			if resolved, err := g.cardTarget(seat, converted, target); err != nil || resolved != target {
				return promptError("该角色不能成为乐不思蜀的目标")
			}
			if !g.removeCard(seat, cost) {
				return promptError("用于国色的牌已不在牌区")
			}
			g.onCardLost(seat, cost)
			g.noteUsedCard(seat, converted)
			g.recordCombat(combatEvent{Source: seat, Target: target, Card: "indulgence", Suit: diamond, Rank: cost.rank(), Skill: kwWuGuose}, cost)
			g.placeDelayed(target, converted, "indulgence")
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) != 1 || g.sameTeam(t.seat, m.Target) || g.Players[m.Target].hasDelayed("indulgence") {
				return 0, false
			}
			score := 4.5 - .45*float64(aiCardValue(selected[0]))
			return score, score > 1
		},
	})

	packOnSlashDivert(func(g *room, source, target int, used *card, damage int) bool {
		if used == nil || !isSlashKind(used.Kind) || !g.hasSkill(target, kwWuLiuli) {
			return false
		}
		mark := fmt.Sprintf("kw-wu-liuli-offered:%d", used.UseID)
		if g.Players[target].Counters[mark] != 0 {
			return false
		}
		spec, ok := kwWuLiuliSpec(g, source, target, used, used.UseID)
		if !ok {
			return false
		}
		g.Players[target].mark(mark, 1)
		resume := pendingState{Kind: "slash-target", Source: source, Target: target, Card: used, Damage: damage, SlashDrunk: g.LastSlashDrunk}
		g.PendingQueue = append([]pendingState{resume}, g.PendingQueue...)
		g.askPrompt(spec)
		return true
	})
	registerPrompt("guo-wu-liuli", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || len(a.Targets) != 1 || !g.alive(a.Seat) {
				return
			}
			redirect := a.Targets[0]
			index := slices.IndexFunc(g.PendingQueue, func(step pendingState) bool {
				return step.Kind == "slash-target" && step.Source == a.Source && step.Target == a.Aim && step.Card != nil && step.Card.UseID == a.CardID
			})
			if index < 0 || !slices.Contains(kwWuLiuliTargets(g, a.Source, a.Seat, g.PendingQueue[index].Card), redirect) {
				return
			}
			resume := g.PendingQueue[index]
			g.PendingQueue = slices.Delete(g.PendingQueue, index, index+1)
			g.takeSkillCards(a.Seat, a.Cards)
			g.announceSkill(a.Seat, kwWuLiuli)
			g.recordCombat(combatEvent{Type: "move", Source: a.Seat, Target: redirect, Card: usedKind(resume.Card), Skill: kwWuLiuli, Detail: "流离转移"})
			g.record(fmt.Sprintf("%s 发动「流离」，将【杀】转移给 %s", g.battleLogName(a.Seat), g.battleLogName(redirect)))
			used := resume.Card
			if used != nil {
				copy := *used
				copy.AffectedSeats &^= 1 << a.Aim
				copy.AffectedSeats |= 1 << redirect
				used = &copy
			}
			g.LastSlashCard, g.LastDamageCard = used, used
			g.startSlash(a.Source, redirect, used, resume.Damage)
		},
		AI: kwWuLiuliAI,
	})

	registerPackSkill(kwWuLiuli, packSkill{
		Respond: true, Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.Pending || g.PendingKind != "strike" || g.PendingTarget != seat || !g.hasSkill(seat, kwWuLiuli) {
				return nil
			}
			used := g.LastSlashCard
			if used != nil && g.Players[seat].Counters[fmt.Sprintf("kw-wu-liuli-offered:%d", used.UseID)] != 0 {
				return nil
			}
			targets := kwWuLiuliTargets(g, g.PendingSource, seat, used)
			if len(targets) == 0 || len(g.Players[seat].Hand)+len(g.Players[seat].equipment()) == 0 {
				return nil
			}
			a := actionFor(kwWuLiuli, "转移", 1, "eligible")
			a.Name, a.Equipment, a.EligibleTargets = "流离·弃牌并转移杀", true, targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) != 1 || g.PendingKind != "strike" || g.PendingTarget != seat {
				return promptError("当前不能发动流离")
			}
			source, damage, used := g.PendingSource, g.PendingDamage, g.LastSlashCard
			redirect := targets[0]
			if !slices.Contains(kwWuLiuliTargets(g, source, seat, used), redirect) {
				return promptError("该角色不能成为流离的目标")
			}
			g.Pending, g.PendingKind = false, ""
			if used != nil {
				copy := *used
				copy.AffectedSeats &^= 1 << seat
				copy.AffectedSeats |= 1 << redirect
				used = &copy
			}
			g.recordCombat(combatEvent{Type: "move", Source: seat, Target: redirect, Card: usedKind(used), Skill: kwWuLiuli, Detail: "流离转移"})
			g.record(fmt.Sprintf("%s 发动「流离」，将【杀】转移给 %s", g.battleLogName(seat), g.battleLogName(redirect)))
			g.LastSlashCard, g.LastDamageCard = used, used
			g.startSlash(source, redirect, used, damage)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) != 1 || g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			score := t.attackValue(m.Target, 1) - .45*float64(aiCardValue(selected[0]))
			return score, score > 1
		},
	})
}

func kwWuNullifyCards(g *room, seat int) []card {
	p := &g.Players[seat]
	if p.Dead || p.Role == "" || p.YijueTurn == g.TurnNumber+1 {
		return nil
	}
	var cards []card
	for _, c := range p.handAndGear() {
		inHand := slices.ContainsFunc(p.Hand, func(current card) bool { return current.ID == c.ID })
		valid := inHand && (c.Kind == "nullification" || g.hasSkill(seat, "kanpo") && g.isBlack(seat, c) ||
			g.hasSkill(seat, "jiaozhao") && p.JiaozhaoKind == "nullification" && p.JiaozhaoCard == c.ID)
		valid = valid || g.hasSkill(seat, "kanpo_jie") && g.isBlack(seat, c) ||
			!inHand && g.hasSkill(seat, "jiewei") && isEquipKind(c.Kind)
		if valid {
			cards = append(cards, c)
		}
	}
	return cards
}

func kwWuNextNullifier(g *room, start, passed int) int {
	for range g.seatCount() {
		if passed&(1<<start) == 0 && len(kwWuNullifyCards(g, start)) > 0 {
			return start
		}
		start = g.nextSeat(start)
	}
	return -1
}

func kwWuDushiEffect(g *room, source, target int) {
	if g.Phase != playing || !g.alive(target) {
		return
	}
	g.draw(target, 2)
	count := min(2, len(g.Players[target].Hand)+len(g.Players[target].equipment()))
	if count == 0 {
		return
	}
	g.askPrompt(promptSpec{Key: "guo-wu-dushi-discard", Name: "以逸待劳", Text: "摸两张牌后，须弃置两张牌（不足则全弃）", Seat: target, Source: source, Aim: target,
		Equipment: true, MinCards: count, MaxCards: count})
}

func kwWuDushiNullify(g *room, source, target, start, count, passed int) {
	candidate := kwWuNextNullifier(g, start, passed)
	if candidate < 0 {
		if count%2 == 1 {
			g.record(fmt.Sprintf("「以逸待劳」对 %s 的效果被【无懈可击】抵消", g.battleLogName(target)))
			g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Card: kwWuConservation, Detail: "被无懈可击抵消"})
			return
		}
		kwWuDushiEffect(g, source, target)
		return
	}
	pool := kwWuNullifyCards(g, candidate)
	g.askPrompt(promptSpec{Key: "guo-wu-dushi-nullify", Name: "无懈可击", Text: "是否使用【无懈可击】改变此【以逸待劳】的结算？", Seat: candidate, Source: source, Aim: target,
		Amount: count, CardID: passed, Pool: pool, MinCards: 1, MaxCards: 1, Options: []string{"使用"}, Skip: true})
}

func kwWuRegisterLuxun() {
	packOnTargetBlocked(func(g *room, seat int, played card, other int) bool {
		return (played.Kind == "snatch" || played.Kind == "indulgence") && g.hasSkill(other, kwWuQianxun)
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		if kind != "snatch" && kind != "indulgence" || !g.hasSkill(target, kwWuQianxun) {
			return false
		}
		g.announceSkill(target, kwWuQianxun)
		g.record(fmt.Sprintf("%s 的「谦逊」取消了对其使用的「%s」", g.battleLogName(target), cardByID(kind).Name))
		g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Card: kind, Skill: kwWuQianxun, Detail: "谦逊取消目标"})
		return true
	})

	registerPackSkill(kwWuDushi, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, kwWuDushi) {
				return nil
			}
			count := p.Counters[kwWuDushiCount]
			if p.Counters[kwWuDushiPhase] != g.PhaseNumber {
				count = 0
			}
			if count >= 4 {
				return nil
			}
			allowed := skillCardIDs(p.Hand, func(c card) bool { return g.isRed(seat, c) && !g.qianxiBlocked(seat, c) && !g.fuhunJieBlocked(seat, c) })
			if len(allowed) == 0 {
				return nil
			}
			a := actionFor(kwWuDushi, "", 1, "")
			a.Name, a.AllowedCards = fmt.Sprintf("度势·当以逸待劳（本阶段 %d/4）", count), allowed
			return []skillAction{a}
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			return len(selected) == 1 && g.isRed(seat, selected[0])
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			count := p.Counters[kwWuDushiCount]
			if p.Counters[kwWuDushiPhase] != g.PhaseNumber {
				count = 0
			}
			if count >= 4 {
				return promptError("本阶段度势已发动四次")
			}
			p.mark(kwWuDushiPhase, g.PhaseNumber)
			p.mark(kwWuDushiCount, count+1)
			cost := selected[0]
			index := slices.IndexFunc(p.Hand, func(c card) bool { return c.ID == cost.ID })
			if index < 0 {
				return promptError("用于度势的牌已不在手中")
			}
			p.Hand = slices.Delete(p.Hand, index, index+1)
			used := cost
			used.Kind, used.OriginalKind, used.ConvertedBy, used.Material = kwWuConservation, cost.Kind, kwWuDushi, &selected
			g.noteUsedCard(seat, used)
			g.onCardLost(seat, cost)
			g.afterHandLost(seat)
			var victims []int
			for offset := range g.seatCount() {
				other := (seat + offset) % g.seatCount()
				if g.alive(other) && g.kingdomWarSameTeam(seat, other) {
					victims = append(victims, other)
				}
			}
			g.recordCombat(combatEvent{Type: "area", Source: seat, Targets: victims, Card: kwWuConservation,
				Suit: g.effectiveSuit(seat, cost), Rank: cost.rank(), Skill: kwWuDushi}, cost)
			g.record(fmt.Sprintf("「度势」：%s 将一张红色手牌当【以逸待劳】使用", g.battleLogName(seat)))
			g.LastDamageCard = &used
			g.PendingQueue = append([]pendingState{{Kind: finishTrickStep, PlayedCards: selected}}, g.PendingQueue...)
			var specs []promptSpec
			for _, target := range victims {
				specs = append(specs, promptSpec{Key: "guo-wu-dushi-target", Name: "以逸待劳", Seat: target, Source: seat, Aim: target, Automatic: true})
			}
			g.startPromptChain(specs)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) != 1 || len(g.Deck)+len(g.Discard) == 0 {
				return 0, false
			}
			targets := 0
			for other := range g.seatCount() {
				if g.alive(other) && g.kingdomWarSameTeam(t.seat, other) {
					targets++
				}
			}
			score := 3.2 + .7*float64(targets) - .45*float64(aiCardValue(selected[0]))
			return score, score > 1
		},
	})
	registerPrompt("guo-wu-dushi-target", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !g.alive(a.Seat) {
			return
		}
		start := a.Seat
		if a.Seat == a.Source {
			start = g.nextSeat(start)
		}
		kwWuDushiNullify(g, a.Source, a.Seat, start, 0, 0)
	}})
	registerPrompt("guo-wu-dushi-nullify", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			count, passed := a.Amount, a.CardID
			if a.Declined {
				kwWuDushiNullify(g, a.Source, a.Aim, g.nextSeat(a.Seat), count, passed|(1<<a.Seat))
				return
			}
			if len(a.Cards) != 1 {
				return
			}
			cost := a.Cards[0]
			p := &g.Players[a.Seat]
			index := slices.IndexFunc(p.Hand, func(c card) bool { return c.ID == cost.ID })
			inHand := index >= 0
			if inHand {
				p.Hand = slices.Delete(p.Hand, index, index+1)
			} else if !g.takeSlot(a.Seat, cost) {
				return
			}
			convertedBy := ""
			if cost.Kind != "nullification" {
				switch {
				case g.hasSkill(a.Seat, "kanpo"), g.hasSkill(a.Seat, "kanpo_jie"):
					convertedBy = "kanpo"
				case g.hasSkill(a.Seat, "jiewei"):
					convertedBy = "jiewei"
				case g.hasSkill(a.Seat, "jiaozhao"):
					convertedBy = "jiaozhao"
				}
			}
			played := cost
			played.Kind, played.OriginalKind, played.ConvertedBy = "nullification", cost.Kind, convertedBy
			g.recordCombat(combatEvent{Source: a.Seat, Target: a.Aim, Card: "nullification", Suit: g.effectiveSuit(a.Seat, cost), Rank: cost.rank(),
				Skill: convertedBy, Against: kwWuConservation, Response: true}, cost)
			g.discardPublic(played)
			if inHand {
				g.afterHandLost(a.Seat)
			}
			g.onCardLost(a.Seat, cost)
			if convertedBy != "" {
				g.noteRoundCardUse(a.Seat, "nullification")
			}
			g.packCardUsed(a.Seat, played)
			g.onTrickUsed(a.Seat, "nullification")
			g.yajiaoCheck(a.Seat, played)
			kwWuDushiNullify(g, a.Source, a.Aim, g.nextSeat(a.Seat), count+1, 0)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			wantEffect := g.sameTeam(spec.Seat, spec.Aim)
			if wantEffect != (spec.Amount%2 == 0) {
				cards := kwWuCheapest(g, spec.Seat, true, 1)
				pool := spec.Pool
				if len(pool) > 0 {
					cards = slices.Clone(pool)
					slices.SortStableFunc(cards, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
				}
				if len(cards) > 0 {
					answer.Declined, answer.Option, answer.Cards = false, "使用", cards[:1]
				}
			}
			return answer, true
		},
	})
	registerPrompt("guo-wu-dushi-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) == 0 {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: kwWuCheapest(g, spec.Seat, true, spec.MinCards)}.base(spec), true
		},
	})
}

func kwWuVisibleMale(g *room, seat int) bool {
	if g.KingdomWar == nil {
		role := g.effectiveRole(seat)
		return role != nil && role.Gender == "male"
	}
	p := &g.Players[seat]
	for _, pair := range []struct {
		id       string
		revealed bool
	}{{p.Role, p.MainRevealed}, {p.SubRole, p.SubRevealed}} {
		if pair.revealed {
			if role := roleByID(pair.id); role != nil && role.Gender == "male" {
				return true
			}
		}
	}
	return false
}

func kwWuRegisterSunshangxiang() {
	registerPackSkill(kwWuJieyin, packSkill{
		Once: true, Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, kwWuJieyin) || len(g.Players[seat].Hand) < 2 {
				return nil
			}
			a := actionFor(kwWuJieyin, "", 2, "eligible")
			a.Name = "结姻·弃两张手牌并回复体力"
			a.EligibleTargets = g.livingTargets(func(other int) bool {
				return other != seat && g.Players[other].HP < g.Players[other].MaxHP && kwWuVisibleMale(g, other)
			})
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) != 1 {
				return promptError("请选择一名已受伤的男性角色")
			}
			target := targets[0]
			g.heal(seat, 1)
			if g.alive(target) {
				g.heal(target, 1)
			}
			g.record(fmt.Sprintf("「结姻」：%s 与 %s 各回复1点体力", g.battleLogName(seat), g.battleLogName(target)))
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) != 2 || !g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			cost := 0.0
			for _, c := range selected {
				cost += .45 * float64(aiCardValue(c))
			}
			score := 5 + g.aiCardNeed(m.Target) - cost
			if g.Players[t.seat].HP < g.Players[t.seat].MaxHP {
				score += 4
			}
			return score, score > 1
		},
	})
}

func kwWuRegisterSunjian() {
	packOn("prepare", kwWuYinghun, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.hasSkill(seat, kwWuYinghun) || p.HP >= p.MaxHP || !g.hasOtherSeat(seat, func(int) bool { return true }) {
			return nil
		}
		x := p.MaxHP - p.HP
		return []promptSpec{{Key: "guo-wu-yinghun", Name: "英魂", Text: fmt.Sprintf("选择一名其他角色：令其摸%d张弃1张，或摸1张弃%d张", x, x), Seat: seat, Source: seat, Amount: x,
			Options: []string{"摸X弃1", "摸1弃X"}, Eligible: g.livingTargets(func(other int) bool { return other != seat }), MinTargets: 1, MaxTargets: 1, Skip: true}}
	})
	registerPrompt("guo-wu-yinghun", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwWuYinghun) {
				return
			}
			target := a.Targets[0]
			x := a.Amount
			if x <= 0 || !g.alive(target) {
				return
			}
			draw, discard := x, 1
			if a.Option == "摸1弃X" {
				draw, discard = 1, x
			}
			g.announceSkill(a.Seat, kwWuYinghun)
			g.record(fmt.Sprintf("%s 对 %s 发动「英魂」（%s）", g.battleLogName(a.Seat), g.battleLogName(target), a.Option))
			g.draw(target, draw)
			discard = min(discard, len(g.Players[target].Hand)+len(g.Players[target].equipment()))
			if discard > 0 {
				g.askPrompt(promptSpec{Key: "guo-wu-yinghun-discard", Name: "英魂", Text: fmt.Sprintf("英魂结算：须弃置 %d 张牌", discard), Seat: target, Source: a.Seat, Aim: target,
					Amount: discard, Equipment: true, MinCards: discard, MaxCards: discard})
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			best := 0.0
			for _, target := range spec.Eligible {
				need := g.aiCardNeed(target)
				sign := -1.0
				if g.sameTeam(spec.Seat, target) {
					sign = 1
				}
				if spec.Amount == 1 && sign > 0 {
					answer.Declined, answer.Option, answer.Targets = false, "摸X弃1", []int{target}
					best = .75 + .1*need
					continue
				}
				for _, option := range spec.Options {
					gain := float64(spec.Amount - 1)
					if option == "摸1弃X" {
						gain = -gain
					}
					if score := sign * gain * need; score > best {
						answer.Declined, answer.Option, answer.Targets, best = false, option, []int{target}, score
					}
				}
			}
			return answer, true
		},
	})
	registerPrompt("guo-wu-yinghun-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) > 0 {
				g.takeSkillCards(a.Seat, a.Cards)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: kwWuCheapest(g, spec.Seat, true, spec.MinCards)}.base(spec), true
		},
	})
}

func kwWuRegisterTaishici() {
	registerPackSkill(kwWuTianyi, packSkill{
		Once: true, Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, kwWuTianyi) || len(g.Players[seat].Hand) == 0 {
				return nil
			}
			a := actionFor(kwWuTianyi, "", 1, "eligible")
			a.Name = "天义·选择一张手牌拼点"
			a.EligibleTargets = g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].Hand) > 0 })
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{a}
		},
		Cards: func(g *room, seat int, info skillAction) []int {
			hand := slices.Clone(g.Players[seat].Hand)
			slices.SortStableFunc(hand, func(a, b card) int {
				if a.rank() != b.rank() {
					return b.rank() - a.rank()
				}
				return aiCardValue(a) - aiCardValue(b)
			})
			if len(hand) == 0 {
				return nil
			}
			return []int{hand[0].ID}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(selected) != 1 || len(targets) != 1 || !g.startPindian(kwWuTianyi, seat, targets[0], selected[0]) {
				return promptError("双方必须有手牌才能拼点")
			}
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) != 1 || g.sameTeam(t.seat, m.Target) || !g.canStrike(t.seat) {
				return 0, false
			}
			hasSlash := slices.ContainsFunc(g.Players[t.seat].Hand, func(c card) bool {
				return c.ID != selected[0].ID && isSlashKind(g.effectiveCard(t.seat, c).Kind)
			})
			if !hasSlash {
				return 0, false
			}
			score := 2.5 + .75*float64(selected[0].rank()-7) + t.attackValue(m.Target, 1)/3
			return score, score > 1
		},
	})
	registerPindian(kwWuTianyi, func(g *room, source, target int, _, _ card, won bool) {
		p := &g.Players[source]
		if won {
			p.ExtraSlash++
			p.TianyiWon = true
			g.record(g.battleLogName(source) + " 的「天义」拼点获胜：本回合使用【杀】次数+1、无距离限制且可额外指定一个目标")
			return
		}
		p.NoStrike = true
		g.record(g.battleLogName(source) + " 的「天义」拼点未获胜：本回合不能使用【杀】")
	})
}

func kwWuRegisterZhoutai() {
	packOnDying(func(g *room, source, target int) []pendingState {
		if !g.hasSkill(target, kwWuBuqu) || g.Players[target].HP > 0 {
			return nil
		}
		spec := promptSpec{Key: "guo-wu-buqu", Name: "不屈", Tag: "dying", Seat: target, Source: source, Aim: target, Automatic: true}
		return []pendingState{{Kind: "skill-prompt", SkillPrompt: &spec}}
	})
	registerPrompt("guo-wu-buqu", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		if p.Dead || p.HP > 0 || !g.hasSkill(a.Seat, kwWuBuqu) {
			return
		}
		c, ok := g.takeTop()
		if !ok {
			return
		}
		duplicate := slices.ContainsFunc(p.Buqu, func(old card) bool { return old.rank() == c.rank() })
		g.announceSkill(a.Seat, kwWuBuqu)
		g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: kwWuBuqu}, c)
		if duplicate {
			g.discardPublic(c)
			g.record(fmt.Sprintf("%s 的「不屈」出现重复点数 %s，移去此牌", g.battleLogName(a.Seat), rankName(c.rank())))
			return
		}
		p.Buqu = append(p.Buqu, c)
		before := p.HP
		p.HP = 1
		hp := p.HP
		g.recordCombat(combatEvent{Type: "heal", Source: a.Seat, Target: a.Seat, Count: 1 - before, HP: &hp})
		p.mark(kwWuBuquRecovering, 1)
		g.packHeal(a.Seat)
		delete(p.Counters, kwWuBuquRecovering)
		if g.Phase == playing && g.alive(a.Seat) {
			g.queueStrings(a.Seat, -1, true)
		}
		g.record(fmt.Sprintf("%s 的「不屈」点数未重复，回复至1点体力并保留此「创」", g.battleLogName(a.Seat)))
	}})
	// 身份版核心在回复体力后会清理旧“不屈”牌；国战的“创”必须继续保留。
	packOnHeal(func(g *room, seat int) {
		p := &g.Players[seat]
		if g.KingdomWar == nil || len(p.Buqu) == 0 || p.Counters[kwWuBuquRecovering] != 0 || !kwWuHasGeneral(p, "guo_2041") {
			return
		}
		cards := slices.Clone(p.Buqu)
		p.Buqu = nil
		g.queuePrompt(promptSpec{Key: "guo-wu-buqu-preserve", Name: "不屈", Seat: seat, Source: seat, Automatic: true, Pool: cards, PoolOwned: true})
	})
	registerPrompt("guo-wu-buqu-preserve", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		if p.Dead {
			g.discardPublic(a.Pool...)
			return
		}
		if !kwWuHasGeneral(p, "guo_2041") {
			return
		}
		for _, c := range a.Pool {
			if !slices.ContainsFunc(p.Buqu, func(current card) bool { return current.ID == c.ID }) {
				p.Buqu = append(p.Buqu, c)
			}
		}
	}})

	packOn("end", kwWuFenji, func(g *room, seat int) []promptSpec {
		if len(g.Players[seat].Hand) != 0 {
			return nil
		}
		var specs []promptSpec
		for _, holder := range g.livingTargets(func(i int) bool { return g.hasSkill(i, kwWuFenji) }) {
			specs = append(specs, promptSpec{Key: "guo-wu-fenji", Name: "奋激", Text: fmt.Sprintf("%s 没有手牌，可令其摸两张牌，然后你失去1点体力", g.battleLogName(seat)),
				Seat: holder, Source: holder, Aim: seat, Options: []string{"发动"}, Skip: true})
		}
		return specs
	})
	registerPrompt("guo-wu-fenji", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwWuFenji) || !g.alive(a.Aim) || len(g.Players[a.Aim].Hand) != 0 {
				return
			}
			g.announceSkill(a.Seat, kwWuFenji)
			g.record(fmt.Sprintf("%s 发动「奋激」，令 %s 摸两张牌，然后失去1点体力", g.battleLogName(a.Seat), g.battleLogName(a.Aim)))
			g.draw(a.Aim, 2)
			if g.alive(a.Seat) {
				g.loseHP(a.Seat, 1)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			p := &g.Players[spec.Seat]
			invoke := g.sameTeam(spec.Seat, spec.Aim) && len(g.Deck)+len(g.Discard) > 0 && (p.HP > 1 || g.hasSkill(spec.Seat, kwWuBuqu))
			answer := promptAnswer{Declined: !invoke}.base(spec)
			if invoke {
				answer.Option = "发动"
			}
			return answer, true
		},
	})
}

func kwWuRegisterErzhang() {
	registerPackSkill(kwWuZhijian, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, kwWuZhijian) {
				return nil
			}
			allowed := skillCardIDs(p.Hand, func(c card) bool { return isEquipKind(c.Kind) })
			if len(allowed) == 0 {
				return nil
			}
			var targets []int
			for other := range g.seatCount() {
				if other == seat || !g.alive(other) {
					continue
				}
				if slices.ContainsFunc(p.Hand, func(c card) bool { return isEquipKind(c.Kind) && !g.Players[other].hasEquip(c.Kind) }) {
					targets = append(targets, other)
				}
			}
			if len(targets) == 0 {
				return nil
			}
			a := actionFor(kwWuZhijian, "", 1, "eligible")
			a.Name, a.AllowedCards, a.EligibleTargets = "直谏·置入其他角色装备区", allowed, targets
			return []skillAction{a}
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			return len(selected) == 1 && isEquipKind(selected[0].Kind)
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(selected) != 1 || len(targets) != 1 {
				return promptError("请选择一张手牌中的装备牌和一名其他角色")
			}
			target, c := targets[0], selected[0]
			if g.Players[target].hasEquip(c.Kind) {
				return promptError("该角色装备区已有同类装备")
			}
			if !g.removeCard(seat, c) {
				return promptError("用于直谏的装备牌已不在手中")
			}
			g.onCardLost(seat, c)
			g.equipCard(target, c)
			g.recordCombat(combatEvent{Type: "give", Source: seat, Target: target, Card: c.Kind, Skill: kwWuZhijian, Count: 1}, c)
			g.record(fmt.Sprintf("「直谏」：%s 将「%s」置入 %s 的装备区", g.battleLogName(seat), cardByID(c.Kind).Name, g.battleLogName(target)))
			g.draw(seat, 1)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) != 1 || !g.sameTeam(t.seat, m.Target) || g.Players[m.Target].hasEquip(selected[0].Kind) {
				return 0, false
			}
			score := 4 + g.aiCardNeed(m.Target) - .25*float64(aiCardValue(selected[0]))
			return score, score > 1
		},
	})

	packOn("discard-end", kwWuGuzheng, func(g *room, seat int) []promptSpec {
		pool := kwWuDiscardPool(g, g.TurnDiscards)
		if len(pool) == 0 {
			return nil
		}
		var specs []promptSpec
		for _, holder := range g.livingTargets(func(i int) bool { return i != seat && g.hasSkill(i, kwWuGuzheng) }) {
			specs = append(specs, promptSpec{Key: "guo-wu-guzheng", Name: "固政", Text: fmt.Sprintf("可选择 %s 此阶段弃置的一张牌令其获得，然后你可以获得剩余牌", g.battleLogName(seat)),
				Seat: holder, Source: holder, Aim: seat, Pool: pool, MinCards: 1, MaxCards: 1, Skip: true})
		}
		return specs
	})
	registerPrompt("guo-wu-guzheng", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			if !a.Declined && (len(a.Cards) != 1 || len(kwWuDiscardPool(g, a.Cards)) != 1) {
				return promptError("这张牌已不在弃牌堆")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			pool := kwWuDiscardPool(g, a.Pool)
			returned := a.Cards[0]
			if !slices.ContainsFunc(pool, func(c card) bool { return c.ID == returned.ID }) || !g.removeDiscard(returned) {
				return
			}
			g.announceSkill(a.Seat, kwWuGuzheng)
			g.receiveCards(a.Aim, returned)
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Card: returned.Kind, Skill: kwWuGuzheng, Count: 1})
			g.record(fmt.Sprintf("「固政」：%s 令 %s 获得弃置的「%s」", g.battleLogName(a.Seat), g.battleLogName(a.Aim), cardByID(returned.Kind).Name))
			pool = slices.DeleteFunc(pool, func(c card) bool { return c.ID == returned.ID })
			pool = kwWuDiscardPool(g, pool)
			if len(pool) > 0 {
				g.askPrompt(promptSpec{Key: "guo-wu-guzheng-take", Name: "固政", Text: "是否获得其余全部弃牌？", Seat: a.Seat, Source: a.Seat, Aim: a.Aim,
					Pool: pool, Options: []string{"获得剩余牌"}, MinCards: len(pool), MaxCards: len(pool), OptionCards: map[string]int{"获得剩余牌": len(pool)}, Skip: true})
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			pool := kwWuDiscardPool(g, spec.Pool)
			returned, invoke := g.aiGuzhengReturn(spec.Seat, spec.Aim, pool)
			return promptAnswer{Cards: []card{returned}, Declined: !invoke}.base(spec), true
		},
	})
	registerPrompt("guo-wu-guzheng-take", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			var gained []card
			for _, c := range a.Cards {
				if g.removeDiscard(c) {
					gained = append(gained, c)
				}
			}
			if len(gained) > 0 {
				g.receiveCards(a.Seat, gained...)
				g.record(fmt.Sprintf("%s 因「固政」获得其余 %d 张牌", g.battleLogName(a.Seat), len(gained)))
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: "获得剩余牌", Cards: kwWuDiscardPool(g, spec.Pool)}.base(spec), true
		},
	})
}

func kwWuDuanbingBlock(g *room, source, target int, used *card) bool {
	if used == nil || !isSlashKind(used.Kind) || !g.hasSkill(source, kwWuDuanbing) || bits.OnesCount8(used.AffectedSeats) < 2 {
		return false
	}
	p := &g.Players[source]
	prefix := fmt.Sprintf("kw-wu-duanbing:%d:", used.UseID)
	seenKey, farKey := prefix+"seen", prefix+"far"
	seen := p.Counters[seenKey]
	if seen&(1<<target) != 0 {
		return false
	}
	p.mark(seenKey, seen|(1<<target))
	if bits.OnesCount(uint(seen)) == 0 {
		return false
	}
	if g.distance(source, target) == 1 {
		return false
	}
	// 其余技能提供的目标额度仍可让远位角色成为目标；短兵增加的那一名必须距离为1。
	otherExtra := max(0, g.maxSlashTargets(source, used.Kind)-2)
	far := p.Counters[farKey]
	if far < otherExtra {
		p.mark(farKey, far+1)
		return false
	}
	g.record(fmt.Sprintf("「短兵」增加的杀目标须距离为1，%s 不是该额外目标", g.battleLogName(target)))
	g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Card: used.Kind, Skill: kwWuDuanbing, Detail: "短兵额外目标距离须为1"})
	return true
}

func kwWuRegisterDingfeng() {
	packOnSlashTargets(func(g *room, seat int, kind string) int {
		if isSlashKind(kind) && g.hasSkill(seat, kwWuDuanbing) {
			return 1
		}
		return 0
	})
	packOnSlashDivert(func(g *room, source, target int, used *card, damage int) bool {
		return kwWuDuanbingBlock(g, source, target, used)
	})

	registerPackSkill(kwWuFenxun, packSkill{
		Once: true, Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, kwWuFenxun) || len(p.Hand)+len(p.equipment()) == 0 {
				return nil
			}
			targets := g.livingTargets(func(other int) bool { return other != seat })
			if len(targets) == 0 {
				return nil
			}
			a := actionFor(kwWuFenxun, "", 1, "eligible")
			a.Name, a.Equipment, a.EligibleTargets = "奋迅·弃牌并令与其距离视为1", true, targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) != 1 {
				return promptError("请选择一名其他角色")
			}
			p := &g.Players[seat]
			p.mark(kwWuFenxunTurn, g.TurnNumber+1)
			p.mark(kwWuFenxunTarget, targets[0]+1)
			g.record(fmt.Sprintf("%s 发动「奋迅」，本回合计算与 %s 的距离视为1", g.battleLogName(seat), g.battleLogName(targets[0])))
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) != 1 || g.sameTeam(t.seat, m.Target) || g.distance(t.seat, m.Target) <= 1 {
				return 0, false
			}
			usable := false
			for _, c := range g.Players[t.seat].Hand {
				c = g.effectiveCard(t.seat, c)
				if c.ID != selected[0].ID && (isSlashKind(c.Kind) || c.Kind == "snatch" || c.Kind == "supply_shortage") {
					usable = true
					break
				}
			}
			if !usable {
				return 0, false
			}
			score := t.attackValue(m.Target, 1) - .45*float64(aiCardValue(selected[0]))
			return score, score > 1
		},
	})
}

func kwWuRegisterShared() {
	if cardByID(kwWuConservation).Name == kwWuConservation {
		cards = append(cards, cardInfo{ID: kwWuConservation, Name: "以逸待劳", Type: typeTrick,
			Text: "出牌阶段，对你和与你势力相同的所有角色使用。每名目标角色摸两张牌，然后弃置两张牌。"})
	}
	for _, id := range []string{kwWuKeji, kwWuYingzi, kwWuQianxun, kwWuHongyan, kwWuBuqu} {
		lockedSkills[id] = true
	}
	packOnCardUsed(kwWuRecordPlay)
	packOnTurnReset(func(g *room, seat int) {
		p := &g.Players[seat]
		for _, key := range []string{kwWuKejiTurn, kwWuPlayColors, kwWuPlaySuits, kwWuPlayTypes, kwWuKurouPending, kwWuKurouPhase,
			kwWuDushiPhase, kwWuDushiCount, kwWuBuquRecovering, kwWuFenxunTurn, kwWuFenxunTarget} {
			delete(p.Counters, key)
		}
		for key := range p.Counters {
			if strings.HasPrefix(key, "kw-wu-liuli-") || strings.HasPrefix(key, "kw-wu-duanbing:") {
				delete(p.Counters, key)
			}
		}
	})
	packOnHPLoss(func(g *room, seat, count int) {
		p := &g.Players[seat]
		if p.Counters[kwWuKurouPending] == 0 {
			return
		}
		delete(p.Counters, kwWuKurouPending)
		if !g.alive(seat) || g.Phase != playing {
			return
		}
		p.ExtraSlash++
		p.mark(kwWuKurouPhase, g.PhaseNumber)
		g.draw(seat, 3)
		g.record(fmt.Sprintf("%s 的「苦肉」令其摸三张牌，本阶段使用【杀】的限制次数+1", g.battleLogName(seat)))
	})
	packOnPlayEnd(func(g *room, seat int) {
		p := &g.Players[seat]
		if p.Counters[kwWuKurouPhase] != 0 && p.Counters[kwWuKurouPhase] == g.PhaseNumber {
			p.ExtraSlash = max(0, p.ExtraSlash-1)
			delete(p.Counters, kwWuKurouPhase)
		}
	})
	packOnHandLimit(func(g *room, seat int) int {
		p := &g.Players[seat]
		bonus := 0
		if p.Counters[kwWuKejiTurn] == g.TurnNumber+1 && g.hasSkill(seat, kwWuKeji) {
			bonus += 4
		}
		if len(p.Buqu) > 0 && g.hasSkill(seat, kwWuBuqu) {
			base := max(0, p.HP)
			if g.hasSkill(seat, "yingzi") {
				base = max(0, p.MaxHP)
			}
			bonus += len(p.Buqu) - base
		}
		return bonus
	})
	packOnDistance(func(g *room, from, to int) int {
		p := &g.Players[from]
		if g.KingdomWar != nil && g.Turn == from && p.Counters[kwWuFenxunTurn] == g.TurnNumber+1 && p.Counters[kwWuFenxunTarget] == to+1 {
			return -1000
		}
		return 0
	})
}

func init() {
	kwWuRegisterShared()

	kwWuAlias(map[string]string{kwWuZhiheng: "zhiheng"})
	kingdomWarImplemented["guo_2030"] = true

	kwWuAlias(map[string]string{kwWuQixi: "qixi"})
	kingdomWarImplemented["guo_2031"] = true

	kwWuRegisterLvmeng()
	kingdomWarImplemented["guo_2032"] = true

	kwWuRegisterHuanggai()
	kingdomWarImplemented["guo_2033"] = true

	kwWuAlias(map[string]string{kwWuYingzi: "yingzi", kwWuFanjian: "fanjian"})
	kingdomWarImplemented["guo_2034"] = true

	kwWuRegisterDaqiao()
	kingdomWarImplemented["guo_2035"] = true

	kwWuRegisterLuxun()
	kingdomWarImplemented["guo_2036"] = true

	kwWuAlias(map[string]string{kwWuXiaoji: "xiaoji"})
	kwWuRegisterSunshangxiang()
	kingdomWarImplemented["guo_2037"] = true

	kwWuRegisterSunjian()
	kingdomWarImplemented["guo_2038"] = true

	kwWuAlias(map[string]string{kwWuHongyan: "hongyan", kwWuTianxiang: "tianxiang"})
	kingdomWarImplemented["guo_2039"] = true

	kwWuRegisterTaishici()
	kingdomWarImplemented["guo_2040"] = true

	kwWuRegisterZhoutai()
	kingdomWarImplemented["guo_2041"] = true

	kwWuAlias(map[string]string{kwWuHaoshi: "haoshi", kwWuDimeng: "dimeng"})
	kingdomWarImplemented["guo_2042"] = true

	kwWuRegisterErzhang()
	kingdomWarImplemented["guo_2043"] = true

	kwWuRegisterDingfeng()
	kingdomWarImplemented["guo_2044"] = true
}
