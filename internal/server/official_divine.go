package server

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// 神诸葛亮的“星”使用独立、可持久化的私有牌列，避免与田、权等公开牌列混用。
// 名册在本文件之后登记文本；本文件仅安装实际结算和官方技能 ID 的询问。
const (
	divineQixing    = "ol_204_1"
	divineKuangfeng = "ol_204_2"
	divineDawu      = "ol_204_3"

	oeWushen     = "oe_wushen"
	oeWuhun      = "oe_wuhun"
	oeShelie     = "oe_shelie"
	oeQinyin     = "oe_qinyin"
	oeYeyan      = "oe_yeyan"
	oeGuixin     = "oe_guixin"
	oeFeiying    = "oe_feiying"
	oeJuejing    = "oe_juejing"
	oeLonghun    = "oe_longhun"
	oeLongnu     = "oe_longnu"
	oeJieyingLiu = "oe_jieying_liubei"
	oeJunlve     = "oe_junlve"
	oeCuike      = "oe_cuike"
	oeZhanhuo    = "oe_zhanhuo"
	oePoxi       = "oe_poxi"
	oeJieyingGan = "oe_jieying_ganning"
)

func oeQueueDamage(g *room, source int, targets []int, amounts []int, kind string) {
	steps := make([]pendingState, 0, len(targets))
	for i, target := range targets {
		amount := 1
		if i < len(amounts) {
			amount = amounts[i]
		}
		if amount > 0 && g.alive(target) {
			steps = append(steps, pendingState{Kind: "damage-apply", Source: source, Target: target, Damage: amount, Declared: kind})
		}
	}
	g.PendingQueue = append(steps, g.PendingQueue...)
}

func divineIDs(cards []card) string {
	ids := make([]string, 0, len(cards))
	for _, c := range cards {
		ids = append(ids, strconv.Itoa(c.ID))
	}
	return strings.Join(ids, ",")
}

func divineCardsFromIDs(cards []card, encoded string) ([]card, bool) {
	if encoded == "" {
		return nil, true
	}
	var selected []card
	for _, text := range strings.Split(encoded, ",") {
		id, err := strconv.Atoi(text)
		if err != nil {
			return nil, false
		}
		index := slices.IndexFunc(cards, func(c card) bool { return c.ID == id })
		if index < 0 || slices.Contains(selected, cards[index]) {
			return nil, false
		}
		selected = append(selected, cards[index])
	}
	return selected, true
}

func divineRemoveStars(g *room, seat, count int) {
	p := &g.Players[seat]
	count = min(count, len(p.TongboCost))
	removed := slices.Clone(p.TongboCost[:count])
	p.TongboCost = slices.Clone(p.TongboCost[count:])
	g.discardPublic(removed...)
}

func divineQixingHandSpec(g *room, seat int, initial bool) promptSpec {
	p := &g.Players[seat]
	text := "摸牌阶段结束，可选择任意张手牌，再选择等量「星」交换"
	if initial {
		text = "开局七星：可选择任意张手牌，再选择等量「星」交换"
	}
	return promptSpec{Key: "ol_204_1-hand", Name: "七星", Seat: seat, Source: seat,
		MinCards: 0, MaxCards: min(len(p.Hand), len(p.TongboCost)), Skip: true, Text: text}
}

func divineRegisterQixing() {
	packOnGameStart(func(g *room) {
		for _, seat := range g.livingTargets(func(i int) bool { return g.hasSkill(i, divineQixing) }) {
			p := &g.Players[seat]
			for range 7 {
				if c, ok := g.takeTop(); ok {
					p.TongboCost = append(p.TongboCost, c)
				}
			}
			p.mark("ol-204-initial", 1)
			g.announceSkill(seat, divineQixing)
			g.record(fmt.Sprintf("%s 将牌堆顶的 %d 张牌暗置为「星」", p.battleLogName(), len(p.TongboCost)))
		}
	})

	// 游戏开始的挂接点不能保留询问；在任何角色行动前完成所有开局换星。
	packOnTurnStart(func(g *room, seat int) bool {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			p := &g.Players[i]
			return g.hasSkill(i, divineQixing) && p.Counters["ol-204-initial"] != 0 && len(p.Hand) > 0 && len(p.TongboCost) > 0
		}) {
			specs = append(specs, divineQixingHandSpec(g, owner, true))
		}
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, divineQixing) }) {
			delete(g.Players[owner].Counters, "ol-204-initial")
		}
		if len(specs) == 0 {
			return false
		}
		g.startPromptChain(specs)
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-begin-prepare", Target: seat})
		return true
	})
	packOn("draw-end", divineQixing, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.hasSkill(seat, divineQixing) || len(p.Hand) == 0 || len(p.TongboCost) == 0 {
			return nil
		}
		return []promptSpec{divineQixingHandSpec(g, seat, false)}
	})

	registerPrompt("ol_204_1-hand", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) == 0 {
				return
			}
			stars := slices.Clone(g.Players[a.Seat].TongboCost)
			g.askPrompt(promptSpec{Key: "ol_204_1-stars", Name: "七星", Seat: a.Seat, Source: a.Seat,
				Tag: divineIDs(a.Cards), Pool: stars, MinCards: len(a.Cards), MaxCards: len(a.Cards),
				Text: fmt.Sprintf("选择 %d 张「星」与刚才的手牌交换", len(a.Cards))})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			hand := slices.Clone(g.Players[spec.Seat].Hand)
			stars := slices.Clone(g.Players[spec.Seat].TongboCost)
			slices.SortStableFunc(hand, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			slices.SortStableFunc(stars, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
			count := 0
			for count < min(len(hand), len(stars)) && aiCardValue(stars[count]) > aiCardValue(hand[count])+1 {
				count++
			}
			if count == 0 {
				return promptAnswer{Declined: true}.base(spec), true
			}
			return promptAnswer{Cards: hand[:count]}.base(spec), true
		},
	})
	registerPrompt("ol_204_1-stars", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			if a.Declined {
				return promptError("请选择等量的「星」")
			}
			if _, ok := divineCardsFromIDs(g.Players[spec.Seat].Hand, spec.Tag); !ok {
				return promptError("刚才选择的手牌已发生变化")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			hand, ok := divineCardsFromIDs(p.Hand, a.Tag)
			if !ok || len(hand) != len(a.Cards) {
				return
			}
			chosen := slices.Clone(a.Cards)
			p.Hand = slices.DeleteFunc(p.Hand, func(c card) bool { return slices.Contains(hand, c) })
			p.TongboCost = slices.DeleteFunc(p.TongboCost, func(c card) bool { return slices.Contains(chosen, c) })
			p.TongboCost = append(p.TongboCost, hand...)
			g.afterHandLost(a.Seat, len(hand))
			for _, c := range hand {
				g.onCardLost(a.Seat, c)
			}
			g.receiveCards(a.Seat, chosen...)
			g.announceSkill(a.Seat, divineQixing)
			g.record(fmt.Sprintf("%s 用 %d 张手牌交换了等量「星」", p.battleLogName(), len(hand)))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			stars := slices.Clone(spec.Pool)
			slices.SortStableFunc(stars, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
			return promptAnswer{Cards: stars[:spec.MinCards]}.base(spec), len(stars) >= spec.MinCards
		},
	})
}

func divineRegisterKuangfeng() {
	packOn("end", divineKuangfeng, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, divineKuangfeng) || len(g.Players[seat].TongboCost) == 0 {
			return nil
		}
		return []promptSpec{{Key: divineKuangfeng, Name: "狂风", Seat: seat, Source: seat, Skip: true,
			Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1,
			Text: "可移去一张「星」，令一名角色受到火焰伤害+1直到你的下回合开始"}}
	})
	registerPrompt(divineKuangfeng, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || len(g.Players[a.Seat].TongboCost) == 0 {
				return
			}
			target := a.Targets[0]
			g.announceSkill(a.Seat, divineKuangfeng)
			divineRemoveStars(g, a.Seat, 1)
			g.Players[target].mark("ol-204-gale", a.Seat+1)
			g.record(fmt.Sprintf("狂风：%s 受到的火焰伤害+1", g.battleLogName(target)))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			best, score := -1, 0.0
			tactics := g.aiTactics(spec.Seat, aiStandard)
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) {
					if value := tactics.attackValue(target, 2); value > score {
						best, score = target, value
					}
				}
			}
			return promptAnswer{Targets: []int{best}, Declined: best < 0}.base(spec), true
		},
	})
}

func divineRegisterDawu() {
	packOn("end", divineDawu, func(g *room, seat int) []promptSpec {
		stars := len(g.Players[seat].TongboCost)
		if !g.hasSkill(seat, divineDawu) || stars == 0 {
			return nil
		}
		return []promptSpec{{Key: divineDawu, Name: "大雾", Seat: seat, Source: seat, Skip: true,
			Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: stars,
			Text: "可移去任意张「星」，令等量角色防止非雷电伤害直到你的下回合开始"}}
	})
	registerPrompt(divineDawu, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || len(a.Targets) == 0 || len(a.Targets) > len(g.Players[a.Seat].TongboCost) {
				return
			}
			g.announceSkill(a.Seat, divineDawu)
			divineRemoveStars(g, a.Seat, len(a.Targets))
			for _, target := range a.Targets {
				g.Players[target].mark("ol-204-fog", a.Seat+1)
			}
			g.record(fmt.Sprintf("大雾保护 %d 名角色", len(a.Targets)))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			var targets []int
			for _, target := range spec.Eligible {
				p := &g.Players[target]
				if g.sameTeam(spec.Seat, target) && (p.HP <= 2 || target == spec.Seat) {
					targets = append(targets, target)
				}
			}
			return promptAnswer{Targets: targets, Declined: len(targets) == 0}.base(spec), true
		},
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Target < 0 || e.Target >= g.seatCount() || e.Amount <= 0 {
			return false, nil
		}
		p := &g.Players[e.Target]
		if owner := p.Counters["ol-204-fog"] - 1; owner >= 0 && e.Kind != "thunder" {
			g.announceSkill(owner, divineDawu)
			g.record(p.battleLogName() + " 的「大雾」防止了这次非雷电伤害")
			g.recordCombat(combatEvent{Type: "blocked", Source: e.Source, Target: e.Target, Detail: "大雾"})
			return true, nil
		}
		if owner := p.Counters["ol-204-gale"] - 1; owner >= 0 && e.Kind == "fire" {
			e.Amount++
			g.announceSkill(owner, divineKuangfeng)
			g.record(p.battleLogName() + " 的「狂风」使火焰伤害+1")
		}
		return false, nil
	})
}

func divineRegisterQixingCleanup() {
	packOnTurnReset(func(g *room, seat int) {
		for i := range g.seatCount() {
			p := &g.Players[i]
			if p.Counters["ol-204-gale"] == seat+1 {
				delete(p.Counters, "ol-204-gale")
			}
			if p.Counters["ol-204-fog"] == seat+1 {
				delete(p.Counters, "ol-204-fog")
			}
		}
	})
	packOnDeathCleanup(func(g *room, target int) {
		p := &g.Players[target]
		if len(p.TongboCost) > 0 && g.hasSkill(target, divineQixing) {
			g.discardPublic(p.TongboCost...)
			p.TongboCost = nil
		}
		delete(p.Counters, "ol-204-gale")
		delete(p.Counters, "ol-204-fog")
		for i := range g.seatCount() {
			other := &g.Players[i]
			if other.Counters["ol-204-gale"] == target+1 {
				delete(other.Counters, "ol-204-gale")
			}
			if other.Counters["ol-204-fog"] == target+1 {
				delete(other.Counters, "ol-204-fog")
			}
		}
	})
}

/* ---------- 神关羽 / 神吕蒙 ---------- */
func oeSyncWushen(g *room, seat int) {
	p := &g.Players[seat]
	for i, c := range p.Hand {
		if g.hasSkill(seat, oeWushen) && c.suit() == heart {
			if !isSlashKind(c.Kind) {
				c.OriginalKind, c.Kind = c.Kind, "slash"
			}
			c.ConvertedBy = oeWushen
			p.Hand[i] = c
		} else if c.ConvertedBy == oeWushen && c.OriginalKind != "" && !g.hasSkill(seat, oeWushen) {
			p.Hand[i] = c.physical()
		}
	}
}

func oeRegisterGodGuanYu() {
	packOnGameStart(func(g *room) {
		for seat := range g.seatCount() {
			g.Players[seat].mark("oe-round", 1)
			oeSyncWushen(g, seat)
		}
	})
	packOnRoundReset(func(g *room, seat int) {
		p := &g.Players[seat]
		p.mark("oe-round", max(1, p.Counters["oe-round"]+1))
	})
	packOnGain(func(g *room, seat int, _ []card) { oeSyncWushen(g, seat) })
	packOnTurnReset(func(g *room, seat int) { oeSyncWushen(g, seat) })
	packOnCardNoRange(func(g *room, seat int, c card) bool {
		return isSlashKind(c.Kind) && c.suit() == heart && g.hasSkill(seat, oeWushen)
	})
	packOnUnlimitedSlash(func(g *room, seat int) bool { return g.hasSkill(seat, oeWushen) })
	packOnTargetBlocked(func(g *room, seat int, played card, other int) bool {
		return isSlashKind(played.Kind) && g.hasSkill(seat, oeWushen) && !oeNormalSlashAvailable(g, seat) && played.suit() != heart
	})
	packOnSlashNoCancel(func(g *room, source, target int, used *card) bool {
		return used != nil && used.suit() == heart && g.hasSkill(source, oeWushen)
	})
	packOnDamagePoint(func(g *room, step pendingState, _ int, fresh bool) bool {
		if fresh && g.hasSkill(step.Target, oeWuhun) && step.Source >= 0 && step.Source != step.Target && g.alive(step.Source) {
			p := &g.Players[step.Source]
			p.mark("oe-nightmare", p.Counters["oe-nightmare"]+1)
			g.announceSkill(step.Target, oeWuhun)
		}
		return false
	})
	packOnDeath(func(g *room, killer, target int) bool {
		if !g.hasSkill(target, oeWuhun) {
			return false
		}
		chosen, most := -1, -1
		for seat := range g.seatCount() {
			if seat != target && g.alive(seat) && g.Players[seat].Counters["oe-nightmare"] > most {
				chosen, most = seat, g.Players[seat].Counters["oe-nightmare"]
			}
		}
		if chosen < 0 {
			return false
		}
		judged, ok := g.judge(target, "none")
		if !ok {
			return false
		}
		g.finishJudge(target, judged)
		if judged.Kind == "peach" || judged.Kind == "god_salvation" {
			return false
		}
		finish := pendingState{Kind: "finish-death", Source: killer, Target: target}
		spec := promptSpec{Key: oeWuhun + "-kill", Name: "武魂", Seat: chosen, Source: target, Aim: chosen, Automatic: true}
		g.PendingQueue = append([]pendingState{finish, {Kind: "skill-prompt", SkillPrompt: &spec}}, g.PendingQueue...)
		g.advancePending()
		return true
	})
	registerPrompt(oeWuhun+"-kill", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if g.alive(a.Seat) && g.Phase == playing {
			g.record(g.battleLogName(a.Seat) + " 因「武魂」死亡")
			g.eliminate(a.Source, a.Seat)
		}
	}})
}

func oeRegisterGodLvMeng() {
	registerPackSkill(oeShelie, packSkill{
		Draw: true,
		Actions: func(g *room, seat int) []skillAction {
			if g.hasSkill(seat, oeShelie) {
				return []skillAction{actionFor(oeShelie, "draw", 0, "")}
			}
			return nil
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, _ []int) error {
			g.AwaitingDraw = false
			var revealed []card
			for range 5 {
				c, ok := g.takeTop()
				if !ok {
					break
				}
				revealed = append(revealed, c)
			}
			if len(revealed) == 0 {
				g.enterPlayPhase(seat)
				return nil
			}
			g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Skill: oeShelie}, revealed...)
			suits := make(map[string]bool)
			for _, c := range revealed {
				suits[c.suit()] = true
			}
			count := len(suits)
			g.askPrompt(promptSpec{Key: oeShelie + "-pick", Name: "涉猎", Seat: seat, Source: seat,
				Text: "获得每种花色的牌各一张，其余牌置入弃牌堆", Pool: revealed,
				MinCards: count, MaxCards: count})
			return nil
		},
		Score: func(_ *room, _ aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) { return 5, true },
	})
	registerPrompt(oeShelie+"-pick", promptHandler{
		Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
			suits := make(map[string]bool)
			for _, c := range a.Pool {
				suits[c.suit()] = true
			}
			chosen := make(map[string]bool)
			for _, c := range a.Cards {
				if chosen[c.suit()] {
					return promptError("每种花色只能选择一张")
				}
				chosen[c.suit()] = true
			}
			if len(chosen) != len(suits) {
				return promptError("须选择每种花色各一张")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			for _, c := range a.Pool {
				if slices.ContainsFunc(a.Cards, func(chosen card) bool { return chosen.ID == c.ID }) {
					g.receiveCards(a.Seat, c)
				} else {
					g.discardPublic(c)
				}
			}
			g.enterPlayPhase(a.Seat)
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(s)
			seen := make(map[string]bool)
			pool := slices.Clone(s.Pool)
			slices.SortStableFunc(pool, func(x, y card) int { return aiCardValue(y) - aiCardValue(x) })
			for _, c := range pool {
				if !seen[c.suit()] {
					seen[c.suit()] = true
					a.Cards = append(a.Cards, c)
				}
			}
			return a, true
		},
	})
}

/* ---------- 神周瑜 ---------- */

func oeFourSuitCards(g *room, seat int) []card {
	seen := make(map[string]bool)
	var cards []card
	for _, c := range g.Players[seat].Hand {
		if !seen[c.suit()] {
			seen[c.suit()] = true
			cards = append(cards, c)
		}
	}
	return cards
}

func oeRegisterGodZhouYu() {
	packOnTurnReset(func(g *room, seat int) { delete(g.Players[seat].Counters, "oe-qinyin-discard") })
	packOnDiscard(func(g *room, seat int, cards []card) {
		if g.TablePhase == "discard" && g.hasSkill(seat, oeQinyin) {
			p := &g.Players[seat]
			p.mark("oe-qinyin-discard", p.Counters["oe-qinyin-discard"]+len(cards))
		}
	})
	packOn("discard-end", oeQinyin, func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, oeQinyin) && g.Players[seat].Counters["oe-qinyin-discard"] >= 2 {
			return []promptSpec{{Key: oeQinyin, Name: "琴音", Seat: seat, Source: seat,
				Options: []string{"所有角色各回复1点体力", "所有角色各失去1点体力"},
				Text:    "选择令所有角色回复体力或失去体力", Skip: true}}
		}
		return nil
	})
	registerPrompt(oeQinyin, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.announceSkill(a.Seat, oeQinyin)
			targets := g.livingTargets(func(int) bool { return true })
			if a.Option == "所有角色各回复1点体力" {
				for _, target := range targets {
					g.heal(target, 1)
				}
				return
			}
			steps := make([]pendingState, 0, len(targets))
			for _, target := range targets {
				steps = append(steps, pendingState{Kind: "skill-hp", Target: target, Damage: 1})
			}
			g.PendingQueue = append(steps, g.PendingQueue...)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			allies, enemies := 0, 0
			for target := range g.seatCount() {
				if !g.alive(target) {
					continue
				}
				if g.sameTeam(s.Seat, target) {
					if g.Players[target].HP < g.Players[target].MaxHP {
						allies++
					}
				} else if g.Players[target].HP > 0 {
					enemies++
				}
			}
			if allies > enemies {
				return promptAnswer{Option: "所有角色各回复1点体力"}.base(s), true
			}
			return promptAnswer{Option: "所有角色各失去1点体力"}.base(s), true
		},
	})
	registerPackSkill(oeYeyan, packSkill{
		Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, oeYeyan) || slices.Contains(p.LimitedSkills, oeYeyan) {
				return nil
			}
			targets := g.livingTargets(func(int) bool { return true })
			four := len(oeFourSuitCards(g, seat)) >= 4
			patterns := []struct {
				choice string
				count  int
				high   bool
			}{{"1", 1, false}, {"2", 1, true}, {"3", 1, true}, {"1+1", 2, false}, {"2+1", 2, true}, {"1+1+1", 3, false}}
			var actions []skillAction
			for _, pattern := range patterns {
				if len(targets) < pattern.count || pattern.high && !four {
					continue
				}
				cost := 0
				if pattern.high {
					cost = 4
				}
				a := actionFor(oeYeyan, pattern.choice, cost, "eligible")
				a.EligibleTargets, a.Targets, a.MinTargets = targets, pattern.count, pattern.count
				actions = append(actions, a)
			}
			return actions
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			if info.Cards == 0 {
				return len(selected) == 0
			}
			seen := make(map[string]bool)
			for _, c := range selected {
				if seen[c.suit()] {
					return false
				}
				seen[c.suit()] = true
			}
			return len(selected) == 4 && len(seen) == 4
		},
		Use: func(g *room, seat int, _ move, info skillAction, _ []card, targets []int) error {
			p := &g.Players[seat]
			if slices.Contains(p.LimitedSkills, oeYeyan) {
				return promptError("业炎已发动过")
			}
			p.LimitedSkills = append(p.LimitedSkills, oeYeyan)
			amounts := make([]int, len(targets))
			switch info.Choice {
			case "1", "2", "3":
				amounts[0], _ = strconv.Atoi(info.Choice)
			case "1+1":
				amounts[0], amounts[1] = 1, 1
			case "2+1":
				amounts[0], amounts[1] = 2, 1
			case "1+1+1":
				amounts[0], amounts[1], amounts[2] = 1, 1, 1
			}
			oeQueueDamage(g, seat, targets, amounts, "fire")
			if info.Cards == 4 {
				g.loseHP(seat, 3)
			}
			if !g.Pending && len(g.PendingQueue) > 0 {
				g.advancePending()
			}
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			m.Targets = nil
			for _, target := range info.EligibleTargets {
				if !g.sameTeam(t.seat, target) && len(m.Targets) < info.Targets {
					m.Targets = append(m.Targets, target)
				}
			}
			if len(m.Targets) < info.Targets || g.Players[t.seat].HP <= 3 && info.Cards == 4 {
				return 0, false
			}
			return 8*float64(info.Targets) - float64(len(selected)), true
		},
	})
}

/* ---------- 神曹操 ---------- */

func oeRegisterGodCaoCao() {
	packOnDamagePoint(func(g *room, step pendingState, point int, fresh bool) bool {
		if !fresh || !g.alive(step.Target) || !g.hasSkill(step.Target, oeGuixin) {
			return false
		}
		g.packResumeDamage(step, point)
		g.queuePrompt(promptSpec{Key: oeGuixin, Name: "归心", Seat: step.Target, Source: step.Target,
			Text: "可随机获得每名其他角色区域里的一张牌，然后翻面", Skip: true})
		return true
	})
	registerPrompt(oeGuixin, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			g.announceSkill(a.Seat, oeGuixin)
			for other := range g.seatCount() {
				if other == a.Seat || !g.alive(other) {
					continue
				}
				if c, ok := g.areaCard(other); ok && g.removeAreaCard(other, c) {
					g.receiveCards(a.Seat, c)
					g.onCardLost(other, c)
				}
			}
			g.flip(a.Seat)
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
	packOnDistance(func(g *room, from, to int) int {
		if from != to && g.hasSkill(to, oeFeiying) {
			return 1
		}
		return 0
	})
}

/* ---------- 神赵云 ---------- */

func oeLonghunCard(seat int, kind string, selected []card) card {
	c := card{Kind: kind, ConvertedBy: oeLonghun, Material: &selected}
	if len(selected) == 1 {
		c = selected[0]
		c.OriginalKind, c.Kind, c.ConvertedBy, c.Material = c.Kind, kind, oeLonghun, &selected
	} else if len(selected) > 0 {
		c.Suit = selected[0].suit()
	}
	return c
}

func oeRegisterGodZhaoYun() {
	packOnHandLimit(func(g *room, seat int) int {
		if g.hasSkill(seat, oeJuejing) {
			return 2
		}
		return 0
	})
	packOnDying(func(g *room, source, target int) []pendingState {
		if g.hasSkill(target, oeJuejing) && g.Players[target].Counters["oe-juejing-dying"] == 0 {
			g.Players[target].mark("oe-juejing-dying", 1)
			g.announceSkill(target, oeJuejing)
			g.draw(target, 1)
		}
		return nil
	})
	packOnHeal(func(g *room, seat int) {
		p := &g.Players[seat]
		if p.HP > 0 && p.Counters["oe-juejing-dying"] != 0 && g.hasSkill(seat, oeJuejing) {
			delete(p.Counters, "oe-juejing-dying")
			g.announceSkill(seat, oeJuejing)
			g.draw(seat, 1)
		}
	})
	packOnDeathCleanup(func(g *room, target int) { delete(g.Players[target].Counters, "oe-juejing-dying") })
	registerPackSkill(oeLonghun, packSkill{
		Keep: true, Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, oeLonghun) {
				return nil
			}
			var actions []skillAction
			for _, entry := range []struct{ suit, kind string }{{heart, "peach"}, {diamond, "fire_slash"}, {club, "jink"}, {spade, "nullification"}} {
				ids := skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return c.suit() == entry.suit })
				if len(ids) == 0 {
					continue
				}
				converted := oeLonghunCard(seat, entry.kind, nil)
				a, ok := g.declaredCardAction(seat, converted, true, 1, ids)
				if !ok {
					continue
				}
				a.Min, a.Max, a.Cards, a.Equipment = 1, 2, 1, true
				if g.PendingKind == "luanwu" && isSlashKind(converted.Kind) {
					a.Aim, a.EligibleTargets = "eligible", g.chaosTargets(seat)
					ok = len(a.EligibleTargets) > 0
				}
				if ok {
					actions = append(actions, a)
				}
			}
			return actions
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			if len(selected) < 1 || len(selected) > 2 {
				return false
			}
			wantSuit := map[string]string{"peach": heart, "fire_slash": diamond, "jink": club, "nullification": spade}[info.Choice]
			for _, c := range selected {
				if c.suit() != wantSuit {
					return false
				}
			}
			return true
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			c := oeLonghunCard(seat, info.Choice, selected)
			twoRed := len(selected) == 2 && (c.Suit == heart || c.Suit == diamond)
			twoBlack := len(selected) == 2 && (c.Suit == spade || c.Suit == club)
			if g.Pending {
				g.takeSkillCards(seat, selected, true)
				if twoBlack && g.Turn >= 0 && g.alive(g.Turn) {
					g.dismantle(seat, g.Turn)
				}
				if info.Choice == "peach" && twoRed && g.alive(g.PendingAim) {
					g.heal(g.PendingAim, 1)
				}
				return g.resolveDeclaredResponse(seat, action, c, selected...)
			}
			if info.Choice == "peach" {
				g.takeSkillCards(seat, selected, true)
				g.noteUsedCard(seat, c)
				g.recordCombat(combatEvent{Source: seat, Target: seat, Card: "peach", Skill: oeLonghun}, selected...)
				amount := 1
				if twoRed {
					amount++
				}
				g.heal(seat, amount)
				return nil
			}
			return g.useDeclaredPlaying(seat, action, c, selected, targets)
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			switch info.Choice {
			case "fire_slash":
				if g.sameTeam(t.seat, m.Target) {
					return 0, false
				}
				c := oeLonghunCard(t.seat, info.Choice, selected)
				damage := 1
				if len(selected) == 2 {
					damage++
				}
				return t.slashValue(&c, m.Target, damage), true
			case "peach":
				return 3, g.Players[t.seat].HP < g.Players[t.seat].MaxHP || g.PendingKind == "dying"
			default:
				return 5, g.Pending
			}
		},
	})
	packOnSlashDamage(func(g *room, source, target int, used *card) int {
		if used != nil && used.ConvertedBy == oeLonghun && used.Material != nil && len(*used.Material) == 2 && used.suit() == diamond {
			return 1
		}
		return 0
	})
}

/* ---------- 神刘备 ---------- */

func oeRestoreLongnu(g *room, seat int) {
	p := &g.Players[seat]
	for i, c := range p.Hand {
		if c.ConvertedBy == oeLongnu && c.OriginalKind != "" {
			p.Hand[i] = c.physical()
		}
	}
}

func oeLongnuConvert(g *room, seat int, ids []int) {
	p := &g.Players[seat]
	yin := p.Counters["oe-longnu-mode"] == 2
	for i, c := range p.Hand {
		if len(ids) > 0 && !slices.Contains(ids, c.ID) || c.ConvertedBy == oeLongnu {
			continue
		}
		convert := !yin && g.isRed(seat, c) || yin && cardType(c.Kind) == "trick"
		if !convert {
			continue
		}
		c.OriginalKind = c.Kind
		if yin {
			c.Kind = "thunder_slash"
		} else {
			c.Kind = "fire_slash"
		}
		c.ConvertedBy = oeLongnu
		p.Hand[i] = c
	}
}

func oeRegisterGodLiuBei() {
	packOn("play-start", oeLongnu, func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, oeLongnu) {
			return []promptSpec{{Key: oeLongnu, Name: "龙怒", Seat: seat, Source: seat, Automatic: true}}
		}
		return nil
	})
	registerPrompt(oeLongnu, promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		p.mark("oe-longnu-turn", g.TurnNumber+1)
		if p.Counters["oe-longnu-mode"] != 2 {
			p.mark("oe-longnu-mode", 2)
			g.loseHP(a.Seat, 1)
		} else {
			p.mark("oe-longnu-mode", 1)
			p.MaxHP--
			p.HP = min(p.HP, p.MaxHP)
			if p.MaxHP <= 0 {
				g.eliminate(-1, a.Seat)
				return
			}
		}
		g.draw(a.Seat, 1)
		oeLongnuConvert(g, a.Seat, nil)
		if p.Counters["oe-longnu-mode"] == 2 {
			g.record("「龙怒·阳」：红色手牌视为火杀且无距离限制")
		} else {
			g.record("「龙怒·阴」：锦囊牌视为雷杀且无次数限制")
		}
	}})
	packOnGain(func(g *room, seat int, cards []card) {
		if g.Turn == seat && g.TablePhase == "play" && g.Players[seat].Counters["oe-longnu-turn"] == g.TurnNumber+1 {
			ids := make([]int, 0, len(cards))
			for _, c := range cards {
				ids = append(ids, c.ID)
			}
			oeLongnuConvert(g, seat, ids)
		}
	})
	packOnPlayEnd(func(g *room, seat int) { oeRestoreLongnu(g, seat) })
	packOnTurnReset(func(g *room, seat int) {
		oeRestoreLongnu(g, seat)
		if g.hasSkill(seat, oeJieyingLiu) {
			g.Players[seat].Chained = true
		}
	})
	packOnCardNoRange(func(g *room, seat int, c card) bool {
		return c.ConvertedBy == oeLongnu && c.Kind == "fire_slash" && g.Players[seat].Counters["oe-longnu-turn"] == g.TurnNumber+1
	})
	packOnUnlimitedSlash(func(g *room, seat int) bool {
		return g.Players[seat].Counters["oe-longnu-turn"] == g.TurnNumber+1 && g.Players[seat].Counters["oe-longnu-mode"] == 1
	})
	packOnTargetBlocked(func(g *room, seat int, played card, other int) bool {
		p := &g.Players[seat]
		return isSlashKind(played.Kind) && p.Counters["oe-longnu-turn"] == g.TurnNumber+1 && p.Counters["oe-longnu-mode"] == 1 &&
			!oeNormalSlashAvailable(g, seat) && !(played.ConvertedBy == oeLongnu && played.Kind == "thunder_slash")
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		for seat := range g.seatCount() {
			if g.alive(seat) && g.hasSkill(seat, oeJieyingLiu) {
				g.Players[seat].Chained = true
			}
		}
		return nil
	})
	packOn("end", oeJieyingLiu, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, oeJieyingLiu) {
			return nil
		}
		targets := g.livingTargets(func(i int) bool { return i != seat })
		if len(targets) == 0 {
			return nil
		}
		return []promptSpec{{Key: oeJieyingLiu, Name: "结营", Seat: seat, Source: seat,
			Text: "令一名其他角色进入连环状态", Eligible: targets, MinTargets: 1, MaxTargets: 1}}
	})
	registerPrompt(oeJieyingLiu, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) == 1 && g.alive(a.Targets[0]) {
				g.Players[a.Targets[0]].Chained = true
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Targets: []int{s.Eligible[0]}}.base(s), true
		},
	})
	packOnHandLimit(func(g *room, seat int) int {
		if !g.Players[seat].Chained {
			return 0
		}
		for owner := range g.seatCount() {
			if g.alive(owner) && g.hasSkill(owner, oeJieyingLiu) {
				return 2
			}
		}
		return 0
	})
	packOnGameStart(func(g *room) {
		for seat := range g.seatCount() {
			if g.hasSkill(seat, oeJieyingLiu) {
				g.Players[seat].Chained = true
			}
		}
	})
}

/* ---------- 神陆逊 ---------- */

func oeRegisterGodLuXun() {
	packOnDamagePoint(func(g *room, step pendingState, _ int, fresh bool) bool {
		if !fresh {
			return false
		}
		if step.Source == step.Target && step.Source >= 0 && g.hasSkill(step.Source, oeJunlve) {
			p := &g.Players[step.Source]
			p.mark("oe-junlve", p.Counters["oe-junlve"]+1)
			return false
		}
		for _, seat := range []int{step.Source, step.Target} {
			if seat >= 0 && g.alive(seat) && g.hasSkill(seat, oeJunlve) {
				p := &g.Players[seat]
				p.mark("oe-junlve", p.Counters["oe-junlve"]+1)
				g.announceSkill(seat, oeJunlve)
			}
		}
		return false
	})
	packOn("play-start", oeCuike, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, oeCuike) {
			return nil
		}
		count := g.Players[seat].Counters["oe-junlve"]
		spec := promptSpec{Key: oeCuike, Name: "摧克", Seat: seat, Source: seat, Skip: true,
			Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1}
		if count%2 == 1 {
			spec.Text = "军略为奇数：可对一名角色造成1点伤害"
			spec.Options = []string{"造成1点伤害"}
		} else {
			spec.Text = "军略为偶数：可弃置一名角色区域里的一张牌并令其进入连环状态"
			spec.Options = []string{"弃牌并连环"}
		}
		specs := []promptSpec{spec}
		if count > 7 {
			specs = append(specs, promptSpec{Key: oeCuike + "-all", Name: "摧克", Seat: seat, Source: seat,
				Text: "可移去所有军略，对所有其他角色各造成1点伤害", Skip: true})
		}
		return specs
	})
	registerPrompt(oeCuike, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Targets[0]) {
				return
			}
			if a.Option == "造成1点伤害" {
				g.damage(a.Seat, a.Targets[0], 1, "skill")
			} else {
				g.dismantle(a.Seat, a.Targets[0])
				g.Players[a.Targets[0]].Chained = true
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					return promptAnswer{Option: s.Options[0], Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	registerPrompt(oeCuike+"-all", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.Players[a.Seat].mark("oe-junlve", 0)
			targets := g.livingTargets(func(i int) bool { return i != a.Seat })
			oeQueueDamage(g, a.Seat, targets, nil, "skill")
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
	registerPackSkill(oeZhanhuo, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			count := p.Counters["oe-junlve"]
			if !g.hasSkill(seat, oeZhanhuo) || slices.Contains(p.LimitedSkills, oeZhanhuo) || count == 0 {
				return nil
			}
			targets := g.livingTargets(func(i int) bool { return g.Players[i].Chained })
			if len(targets) == 0 {
				return nil
			}
			a := actionFor(oeZhanhuo, "", 0, "eligible")
			a.EligibleTargets, a.Targets, a.MinTargets = targets, min(count, len(targets)), 1
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			p := &g.Players[seat]
			if len(targets) > p.Counters["oe-junlve"] {
				return promptError("绽火目标数超过军略数")
			}
			p.LimitedSkills = append(p.LimitedSkills, oeZhanhuo)
			p.mark("oe-junlve", 0)
			for _, target := range targets {
				oeDiscardEquipment(g, seat, target)
			}
			g.askPrompt(promptSpec{Key: oeZhanhuo + "-damage", Name: "绽火", Seat: seat, Source: seat,
				Text: "选择其中一名角色，对其造成1点火焰伤害", Eligible: targets, MinTargets: 1, MaxTargets: 1})
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, _ []card, m *move) (float64, bool) {
			m.Targets = nil
			for _, target := range info.EligibleTargets {
				if !g.sameTeam(t.seat, target) && len(m.Targets) < info.Targets {
					m.Targets = append(m.Targets, target)
				}
			}
			return 7 * float64(len(m.Targets)), len(m.Targets) > 0
		},
	})
	registerPrompt(oeZhanhuo+"-damage", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) == 1 {
				g.damage(a.Seat, a.Targets[0], 1, "fire")
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Targets: []int{s.Eligible[0]}}.base(s), true
		},
	})
}

/* ---------- 神甘宁 ---------- */

func oeYingHolder(g *room) int {
	for seat := range g.seatCount() {
		if g.alive(seat) && g.Players[seat].Counters["oe-ying"] > 0 {
			return seat
		}
	}
	return -1
}

func oeGiveYing(g *room, target int) {
	for seat := range g.seatCount() {
		delete(g.Players[seat].Counters, "oe-ying")
	}
	if target >= 0 && g.alive(target) {
		g.Players[target].mark("oe-ying", 1)
		if g.Turn == target {
			g.Players[target].ExtraSlash++
		}
	}
}

func oeRegisterGodGanNing() {
	registerPackSkill(oePoxi, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, oePoxi) {
				return nil
			}
			targets := g.livingTargets(func(i int) bool { return i != seat })
			if len(targets) == 0 {
				return nil
			}
			a := actionFor(oePoxi, "", 0, "eligible")
			a.EligibleTargets = targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			target := targets[0]
			pool := append(slices.Clone(g.Players[seat].Hand), g.Players[target].Hand...)
			g.askPrompt(promptSpec{Key: oePoxi + "-discard", Name: "魄袭", Seat: seat, Source: seat, Aim: target,
				Text: "观看其手牌，可弃置你与其手牌中共计四张花色各不相同的牌", Pool: pool,
				MinCards: 0, MaxCards: 4, Skip: true})
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			return 6, !g.sameTeam(t.seat, m.Target)
		},
	})
	registerPrompt(oePoxi+"-discard", promptHandler{
		Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
			if a.Declined || len(a.Cards) == 0 {
				return nil
			}
			if len(a.Cards) != 4 {
				return promptError("须弃置四张牌或仅观看手牌")
			}
			seen := make(map[string]bool)
			for _, c := range a.Cards {
				if seen[c.suit()] {
					return promptError("四张牌的花色须各不相同")
				}
				seen[c.suit()] = true
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) == 0 {
				return
			}
			var own, other []card
			for _, c := range a.Cards {
				if slices.ContainsFunc(g.Players[a.Seat].Hand, func(hand card) bool { return hand.ID == c.ID }) {
					own = append(own, c)
				} else if slices.ContainsFunc(g.Players[a.Aim].Hand, func(hand card) bool { return hand.ID == c.ID }) {
					other = append(other, c)
				}
			}
			if len(own)+len(other) != 4 {
				return
			}
			g.takeSkillCards(a.Seat, own)
			for _, c := range other {
				if g.removeCard(a.Aim, c) {
					g.discardCards(a.Seat, a.Aim, c)
					g.onCardLost(a.Aim, c)
					g.noteDiscarded(a.Aim, c)
				}
			}
			p := &g.Players[a.Seat]
			switch len(own) {
			case 0:
				p.MaxHP--
				p.HP = min(p.HP, p.MaxHP)
				if p.MaxHP <= 0 {
					g.eliminate(-1, a.Seat)
				}
			case 1:
				p.mark("oe-poxi-limit", g.TurnNumber+1)
				p.SkipPlay = true
				_ = g.endTurn(a.Seat, nil)
			case 3:
				g.heal(a.Seat, 1)
			case 4:
				g.draw(a.Seat, 4)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(s)
			bySuit := make(map[string]card)
			for _, c := range g.Players[s.Aim].Hand {
				bySuit[c.suit()] = c
			}
			for _, c := range g.Players[s.Seat].Hand {
				if len(bySuit) >= 3 && !slices.ContainsFunc(g.Players[s.Seat].Hand, func(other card) bool {
					return other.ID != c.ID && other.suit() == c.suit()
				}) {
					bySuit[c.suit()] = c
				}
			}
			if len(bySuit) == 4 {
				a.Declined = false
				for _, c := range bySuit {
					a.Cards = append(a.Cards, c)
				}
			}
			return a, true
		},
	})
	packOnHandLimit(func(g *room, seat int) int {
		if g.Players[seat].Counters["oe-poxi-limit"] == g.TurnNumber+1 {
			return -1
		}
		return 0
	})
	packOn("turn-start", oeJieyingGan, func(g *room, _ int) []promptSpec {
		if oeYingHolder(g) >= 0 {
			return nil
		}
		var specs []promptSpec
		for owner := range g.seatCount() {
			if g.alive(owner) && g.hasSkill(owner, oeJieyingGan) {
				specs = append(specs, promptSpec{Key: oeJieyingGan + "-start", Name: "劫营", Seat: owner, Source: owner, Automatic: true})
			}
		}
		return specs
	})
	registerPrompt(oeJieyingGan+"-start", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if oeYingHolder(g) < 0 {
			oeGiveYing(g, a.Seat)
		}
	}})
	packOn("end", oeJieyingGan, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, oeJieyingGan) || g.Players[seat].Counters["oe-ying"] == 0 {
			return nil
		}
		return []promptSpec{{Key: oeJieyingGan + "-move", Name: "劫营", Seat: seat, Source: seat,
			Text: "可将营置于一名角色的武将牌上", Eligible: g.livingTargets(func(int) bool { return true }),
			MinTargets: 1, MaxTargets: 1, Skip: true}}
	})
	registerPrompt(oeJieyingGan+"-move", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && len(a.Targets) == 1 {
				oeGiveYing(g, a.Targets[0])
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if target != s.Seat && g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	packOn("turn-end", oeJieyingGan+"-rob", func(g *room, turnSeat int) []promptSpec {
		if g.Players[turnSeat].Counters["oe-ying"] == 0 {
			return nil
		}
		var specs []promptSpec
		for owner := range g.seatCount() {
			if owner != turnSeat && g.alive(owner) && g.hasSkill(owner, oeJieyingGan) {
				specs = append(specs, promptSpec{Key: oeJieyingGan + "-rob", Name: "劫营", Seat: owner, Source: owner, Aim: turnSeat, Automatic: true})
			}
		}
		return specs
	})
	registerPrompt(oeJieyingGan+"-rob", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !g.alive(a.Aim) || g.Players[a.Aim].Counters["oe-ying"] == 0 {
			return
		}
		p := &g.Players[a.Aim]
		cards := slices.Clone(p.Hand)
		p.Hand = nil
		if len(cards) > 0 {
			g.receiveCards(a.Seat, cards...)
			for _, c := range cards {
				g.onCardLost(a.Aim, c)
			}
			g.afterHandLost(a.Aim)
		}
		oeGiveYing(g, a.Seat)
	}})
	packOnDrawBonus(func(g *room, seat int) int {
		if g.Players[seat].Counters["oe-ying"] > 0 {
			return 1
		}
		return 0
	})
	packOnHandLimit(func(g *room, seat int) int {
		if g.Players[seat].Counters["oe-ying"] > 0 {
			return 1
		}
		return 0
	})
	packOnTurnReset(func(g *room, seat int) {
		if g.Players[seat].Counters["oe-ying"] > 0 {
			g.Players[seat].ExtraSlash++
		}
	})
	packOnDeathCleanup(func(g *room, target int) { delete(g.Players[target].Counters, "oe-ying") })
}

func init() {
	// 这些 oe_* 实现与官网同名技能逐项对应；绑定发生在名册 init 之前。
	oeBindSkills(map[string]string{
		"201_1": oeWushen, "201_2": oeWuhun,
		"202_1": oeShelie, "202_2": "gongxin",
		"203_1": oeQinyin, "203_2": oeYeyan,
		"205_1": oeGuixin, "205_2": oeFeiying,
		"207_1": oeJuejing, "207_2": oeLonghun,
		"220_1": oeLongnu, "220_2": oeJieyingLiu,
		"221_1": oeJunlve, "221_2": oeCuike, "221_3": oeZhanhuo,
		"224_1": oePoxi, "224_2": oeJieyingGan,
	})
	for _, id := range []string{oeWushen, oeWuhun, oeFeiying, oeJuejing, oeLongnu, oeJieyingLiu, oeJunlve} {
		lockedSkills[id] = true
	}
	for _, id := range []string{oeYeyan, oeZhanhuo} {
		incarnationExcluded[id] = true
	}

	oeRegisterGodGuanYu()
	officialImplemented["ol_201"] = true
	oeRegisterGodLvMeng()
	officialImplemented["ol_202"] = true
	oeRegisterGodZhouYu()
	officialImplemented["ol_203"] = true
	divineRegisterQixing()
	divineRegisterKuangfeng()
	divineRegisterDawu()
	divineRegisterQixingCleanup()
	officialImplemented["ol_204"] = true
	oeRegisterGodCaoCao()
	officialImplemented["ol_205"] = true
	oeRegisterGodZhaoYun()
	officialImplemented["ol_207"] = true
	oeRegisterGodLiuBei()
	oeRegisterGodLuXun()
	officialImplemented["ol_221"] = true
	oeRegisterGodGanNing()
	officialImplemented["ol_224"] = true
}
