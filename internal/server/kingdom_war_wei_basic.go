package server

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// 国战魏基础包的技能 ID 与身份局保持隔离。只有规则完全相同的技能才在本文件末尾登记别名。
const (
	kwWeiGanglie   = "guo_2002_1"
	kwWeiTuxi      = "guo_2003_1"
	kwWeiLuoyi     = "guo_2004_1"
	kwWeiYiji      = "guo_2005_2"
	kwWeiShensu    = "guo_2007_1"
	kwWeiDuanliang = "guo_2009_1"
	kwWeiJushou    = "guo_2010_1"
	kwWeiQiangxi   = "guo_2011_1"
	kwWeiXiaoguo   = "guo_2014_1"
)

// kwWeiSlashTargets 列出一张无距离限制的虚拟杀可以指定的目标。它只负责目标合法性，不代替杀的次数检查。
func (g *room) kwWeiSlashTargets(seat int) []int {
	if seat < 0 || seat >= g.seatCount() || g.Players[seat].NoSlash || g.Players[seat].NoStrike {
		return nil
	}
	virtual := card{Kind: "slash", Suit: "none", ConvertedBy: kwWeiShensu}
	return g.livingTargets(func(other int) bool {
		return other != seat && !g.slashProhibited(seat, other) &&
			!(g.hasSkill(other, "kongcheng") && len(g.Players[other].Hand) == 0) &&
			!g.packTargetBlocked(seat, virtual, other)
	})
}

// kwWeiContinueAfterDraw 让替换或修改摸牌阶段的技能结算完失牌、获得牌引发的询问后，再进入出牌阶段。
func (g *room) kwWeiContinueAfterDraw(seat int) {
	if g.Phase != playing || !g.alive(seat) {
		return
	}
	if g.Pending || len(g.PendingQueue) > 0 || len(g.PromptChain) > 0 {
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-play-start", Target: seat})
		return
	}
	g.enterPlayPhase(seat)
}

// kwWeiBestSlashTarget 为电脑评估无距离限制的杀，不消耗实体牌，也不把队友当作攻击目标。
func (g *room) kwWeiBestSlashTarget(seat int, candidates []int) (int, float64) {
	t := g.aiTactics(seat, aiExpert)
	best, bestScore := -1, 0.0
	for _, target := range candidates {
		if target < 0 || !g.alive(target) || g.sameTeam(seat, target) {
			continue
		}
		if score := t.slashValue(nil, target, 1); best < 0 || score > bestScore {
			best, bestScore = target, score
		}
	}
	return best, bestScore
}

// 神速使用无实体的杀，但仍是一张真实使用的牌：需进入指定目标、防具、响应和伤害挂接流程。
func (g *room) kwWeiShensuSlash(seat, target int) {
	used := card{Kind: "slash", Suit: "none", ConvertedBy: kwWeiShensu}
	g.noteUsedCard(seat, used)
	g.recordCombat(combatEvent{Type: "effect", Source: seat, Target: target, Card: "slash", Suit: "none", Skill: kwWeiShensu})
	g.startAttack(seat, target, &used)
}

/* ---------- 夏侯惇 · 刚烈 ---------- */

func (g *room) kwWeiGanglieChoice(owner, source int) {
	if !g.alive(owner) || !g.alive(source) || owner == source {
		return
	}
	spec := promptSpec{Key: kwWeiGanglie + "-choice", Name: "刚烈", Seat: source, Source: owner, Aim: source,
		Text: "刚烈判定不为红桃：弃置两张手牌，或受到夏侯惇造成的 1 点伤害", Options: []string{"受到1点伤害"},
		OptionCards: map[string]int{"受到1点伤害": 0}}
	if len(g.Players[source].Hand) >= 2 {
		spec.Options = append([]string{"弃置两张手牌"}, spec.Options...)
		spec.OptionCards["弃置两张手牌"] = 2
		spec.MinCards, spec.MaxCards = 0, 2
		spec.AllowedCards = skillCardIDs(g.Players[source].Hand, func(card) bool { return true })
	}
	g.askPrompt(spec)
}

/* ---------- 郭嘉 · 遗计 ---------- */

// kwWeiYijiGive 每次分配一张，允许两张牌分别交给任意角色（包括郭嘉自己），不把观看的牌先混入手中。
func (g *room) kwWeiYijiGive(seat int, pool []card) {
	if len(pool) == 0 || !g.alive(seat) {
		return
	}
	g.askPrompt(promptSpec{Key: kwWeiYiji + "-give", Name: "遗计", Seat: seat, Source: seat,
		Pool: pool, PoolOwned: true, Eligible: g.livingTargets(func(int) bool { return true }),
		MinCards: 1, MaxCards: 1, MinTargets: 1, MaxTargets: 1,
		Text: "选择一张观看的牌交给一名角色；若还有剩余牌，继续分配"})
}

/* ---------- 徐晃 · 断粮 ---------- */

func (g *room) kwWeiDuanliangTarget(seat, target int, cost card) bool {
	if target == seat || !g.alive(target) {
		return false
	}
	converted := cost
	converted.Kind, converted.OriginalKind, converted.ConvertedBy = "supply_shortage", cost.Kind, kwWeiDuanliang
	resolved, err := g.cardTarget(seat, converted, target)
	return err == nil && resolved == target
}

/* ---------- 曹仁 · 据守 ---------- */

func (g *room) kwWeiRevealedFactions() int {
	// 国战 Faction 只在明置武将后产生；kingdomCount 同时按规则区分各野心家并排除阵亡角色。
	return g.kingdomCount()
}

// kwWeiJushouChoose 要求先处理一张手牌，再按发起据守时的 X 判断是否翻面。
func (g *room) kwWeiJushouChoose(seat, x int) {
	if !g.alive(seat) {
		return
	}
	p := &g.Players[seat]
	spec := promptSpec{Key: kwWeiJushou + "-choose", Name: "据守", Seat: seat, Source: seat, Aim: seat, Amount: x, MaxCards: 1,
		OptionCards: make(map[string]int), Text: "据守：弃置手中一张非装备牌，或使用手中的一张装备牌"}
	var nonEquipment, equipment []int
	for _, c := range p.Hand {
		if isEquipKind(c.Kind) {
			equipment = append(equipment, c.ID)
		} else {
			nonEquipment = append(nonEquipment, c.ID)
		}
	}
	if len(nonEquipment) > 0 {
		spec.Options = append(spec.Options, "弃置一张非装备牌")
		spec.OptionCards["弃置一张非装备牌"] = 1
		spec.AllowedCards = append(spec.AllowedCards, nonEquipment...)
	}
	if len(equipment) > 0 {
		spec.Options = append(spec.Options, "使用一张装备牌")
		spec.OptionCards["使用一张装备牌"] = 1
		spec.AllowedCards = append(spec.AllowedCards, equipment...)
	}
	if len(spec.Options) == 0 {
		if x > 2 {
			g.flip(seat)
			g.record(fmt.Sprintf("%s 的「据守」X 为 %d，翻面", g.battleLogName(seat), x))
		}
		return
	}
	g.askPrompt(spec)
}

func (g *room) kwWeiJushouFlip(seat, x int) {
	if x > 2 && g.alive(seat) {
		g.flip(seat)
		g.record(fmt.Sprintf("%s 的「据守」X 为 %d，翻面", g.battleLogName(seat), x))
	}
}

/* ---------- 乐进 · 骁果 ---------- */

func (g *room) kwWeiXiaoguoChoice(owner, target int) {
	if !g.alive(owner) || !g.alive(target) {
		return
	}
	spec := promptSpec{Key: kwWeiXiaoguo + "-choice", Name: "骁果", Seat: target, Source: owner, Aim: target,
		Text:    "骁果：弃置一张装备牌并令乐进摸一张牌，或受到乐进造成的 1 点伤害",
		Options: []string{"受到1点伤害"}, OptionCards: map[string]int{"受到1点伤害": 0}, Equipment: true}
	ids := skillCardIDs(g.Players[target].handAndGear(), func(c card) bool { return isEquipKind(c.Kind) })
	if len(ids) > 0 {
		spec.Options = append([]string{"弃置一张装备牌"}, spec.Options...)
		spec.OptionCards["弃置一张装备牌"] = 1
		spec.AllowedCards, spec.MaxCards = ids, 1
	}
	g.askPrompt(spec)
}

func init() {
	// 这些旧技的触发次数、牌区、目标和效果与国战文本一致；别名同时继承其人机响应入口。
	registerKingdomWarSkillAliases(map[string]string{
		"guo_2000_1": "jianxiong",
		"guo_2001_1": "fankui",
		"guo_2001_2": "guicai",
		"guo_2005_1": "tiandu",
		"guo_2006_1": "luoshen",
		"guo_2006_2": "qingguo",
		"guo_2008_1": "qiaobian",
		"guo_2012_1": "quhu",
		"guo_2012_2": "jieming",
		"guo_2013_1": "xingshang",
		"guo_2013_2": "fangzhu",
	})

	// 刚烈是每次伤害后一次，不是每点伤害一次；非红桃后由伤害来源选择两项之一。
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if g.KingdomWar == nil || step.Damage <= 0 || !g.alive(step.Target) || !g.hasSkill(step.Target, kwWeiGanglie) ||
			step.Source < 0 || step.Source == step.Target || !g.alive(step.Source) {
			return nil
		}
		return []promptSpec{{Key: kwWeiGanglie, Name: "刚烈", Seat: step.Target, Source: step.Target, Aim: step.Source, Skip: true,
			Text: "受到伤害后，可判定；若结果不为红桃，伤害来源选择弃置两张手牌或受到 1 点伤害"}}
	})
	registerPrompt(kwWeiGanglie, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwWeiGanglie) || !g.alive(a.Aim) || a.Aim == a.Seat {
				return
			}
			g.announceSkill(a.Seat, kwWeiGanglie)
			judged, ok := g.judge(a.Seat, "notHeart")
			if !ok {
				return
			}
			notHeart := g.effectiveSuit(a.Seat, judged) != heart
			g.finishJudge(a.Seat, judged)
			g.record(fmt.Sprintf("%s 发动「刚烈」，判定结果为%s", g.battleLogName(a.Seat), suitName(g.effectiveSuit(a.Seat, judged))))
			if notHeart {
				g.kwWeiGanglieChoice(a.Seat, a.Aim)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(spec.Seat, spec.Aim)}.base(spec), true
		},
	})
	registerPrompt(kwWeiGanglie+"-choice", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !g.alive(a.Seat) {
				return
			}
			if a.Option == "弃置两张手牌" {
				if len(a.Cards) != 2 {
					return
				}
				g.takeSkillCards(a.Seat, a.Cards)
				g.record(g.battleLogName(a.Seat) + " 因「刚烈」弃置两张手牌")
				return
			}
			if a.Option != "受到1点伤害" || !g.alive(a.Source) {
				return
			}
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.record(g.battleLogName(a.Seat) + " 因「刚烈」选择受到 1 点伤害")
			g.damage(a.Source, a.Seat, 1, "skill")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Option: "受到1点伤害"}.base(spec)
			if slices.Contains(spec.Options, "弃置两张手牌") {
				p := &g.Players[spec.Seat]
				cards := slices.Clone(p.Hand)
				slices.SortStableFunc(cards, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
				cost := 0.0
				for _, c := range cards[:2] {
					cost += float64(aiCardValue(c))
				}
				// 濒死风险高于两张低价值手牌时仍须选择一项，但电脑优先保留活命机会。
				if p.HP > 1 && cost < 15 || g.sameTeam(spec.Seat, spec.Source) {
					answer.Option, answer.Cards = "弃置两张手牌", cards[:2]
				}
			}
			return answer, true
		},
	})

	// 突袭改为不摸牌，并从至多两名仍有手牌的角色处各随机获得一张手牌。
	registerPackSkill(kwWeiTuxi, packSkill{
		Draw: true,
		Actions: func(g *room, seat int) []skillAction {
			if g.KingdomWar == nil || !g.hasSkill(seat, kwWeiTuxi) {
				return nil
			}
			a := actionFor(kwWeiTuxi, "draw", 0, "eligible")
			a.EligibleTargets = g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].Hand) > 0 })
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			a.Targets, a.MinTargets = min(2, len(a.EligibleTargets)), 0
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) > 2 {
				return promptError("突袭至多选择两名角色")
			}
			g.AwaitingDraw, g.DrawCount = false, 0
			g.announceSkill(seat, kwWeiTuxi)
			obtained := 0
			for _, target := range targets {
				if target == seat || !g.alive(target) || len(g.Players[target].Hand) == 0 {
					continue
				}
				hand := g.Players[target].Hand
				c := hand[rand.IntN(len(hand))]
				if !g.removeCard(target, c) {
					continue
				}
				g.receiveCards(seat, c)
				g.onCardLost(target, c)
				obtained++
				g.recordCombat(combatEvent{Type: "give", Source: target, Target: seat, Skill: kwWeiTuxi, Count: 1})
			}
			g.record(fmt.Sprintf("%s 发动「突袭」，放弃摸牌并获得 %d 名角色的各一张手牌", g.battleLogName(seat), obtained))
			g.kwWeiContinueAfterDraw(seat)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			var foes []int
			for _, target := range info.EligibleTargets {
				if !g.sameTeam(t.seat, target) && len(g.Players[target].Hand) > 0 {
					foes = append(foes, target)
				}
			}
			slices.SortStableFunc(foes, func(a, b int) int { return len(g.Players[a].Hand) - len(g.Players[b].Hand) })
			if len(foes) > 2 {
				foes = foes[:2]
			}
			if len(foes) == 0 {
				return 0, false
			}
			m.Targets, m.Target = foes, foes[0]
			// 获得敌人的手牌同时造成双方牌差；只有一名可选目标时与正常摸两张牌价值相近。
			return 2.1 * float64(len(foes)), true
		},
	})

	// 裸衣只少摸一张，加成严格限本回合，且只对杀与决斗伤害生效。
	registerPackSkill(kwWeiLuoyi, packSkill{
		Draw: true,
		Actions: func(g *room, seat int) []skillAction {
			if g.KingdomWar == nil || !g.hasSkill(seat, kwWeiLuoyi) || g.DrawCount <= 0 {
				return nil
			}
			return []skillAction{actionFor(kwWeiLuoyi, "draw", 0, "")}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			g.AwaitingDraw = false
			g.DrawCount = max(0, g.DrawCount-1)
			p.mark(kwWeiLuoyi+"-turn", g.TurnNumber+1)
			g.announceSkill(seat, kwWeiLuoyi)
			g.record(fmt.Sprintf("%s 发动「裸衣」，少摸一张牌；本回合使用杀或决斗造成的伤害 +1", g.battleLogName(seat)))
			g.draw(seat, g.DrawCount)
			g.kwWeiContinueAfterDraw(seat)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			attacks := 0
			for _, c := range g.Players[t.seat].Hand {
				if isSlashKind(c.Kind) || c.Kind == "duel" {
					attacks++
				}
			}
			if attacks == 0 {
				return 0, false
			}
			return 1.5 + float64(min(2, attacks)), true
		},
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if g.KingdomWar == nil || e.Source < 0 || e.Source >= g.seatCount() || !g.hasSkill(e.Source, kwWeiLuoyi) ||
			g.Players[e.Source].Counters[kwWeiLuoyi+"-turn"] != g.TurnNumber+1 {
			return false, nil
		}
		slash := e.Kind == "strike" || (e.Kind == "fire" || e.Kind == "thunder") &&
			(e.SlashCard != nil || e.DamageCard != nil && isSlashKind(e.DamageCard.Kind))
		if e.Kind == "duel" || slash {
			e.Amount++
			g.announceSkill(e.Source, kwWeiLuoyi)
			g.record(fmt.Sprintf("「裸衣」令 %s 造成的此次伤害 +1", g.battleLogName(e.Source)))
		}
		return false, nil
	})

	// 遗计按伤害点数逐次询问；观看的两张牌可以分给同一角色，也可分给不同角色。
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if g.KingdomWar == nil || step.Damage <= 0 || !g.alive(step.Target) || !g.hasSkill(step.Target, kwWeiYiji) {
			return nil
		}
		specs := make([]promptSpec, 0, step.Damage)
		for range step.Damage {
			specs = append(specs, promptSpec{Key: kwWeiYiji, Name: "遗计", Seat: step.Target, Source: step.Target, Skip: true,
				Text: "每受到 1 点伤害后，可观看牌堆顶两张牌，并将这些牌交给任意角色"})
		}
		return specs
	})
	registerPrompt(kwWeiYiji, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwWeiYiji) {
				return
			}
			g.announceSkill(a.Seat, kwWeiYiji)
			var pool []card
			for range 2 {
				if c, ok := g.takeTop(); ok {
					pool = append(pool, c)
				}
			}
			if len(pool) == 0 {
				return
			}
			g.record(fmt.Sprintf("%s 发动「遗计」，观看牌堆顶的 %d 张牌", g.battleLogName(a.Seat), len(pool)))
			g.recordCombat(combatEvent{Type: "effect", Source: a.Seat, Target: a.Seat, Skill: kwWeiYiji, Count: len(pool), Detail: "观看牌堆顶"})
			message := "遗计观看："
			for i, c := range pool {
				if i > 0 {
					message += "、"
				}
				message += fmt.Sprintf("%s%s【%s】", suitName(c.suit()), rankName(c.rank()), cardByID(c.Kind).Name)
			}
			g.PrivateLog = append(g.PrivateLog, privateLogEntry{Seat: a.Seat, After: g.LogOffset + len(g.Log), Message: message})
			g.kwWeiYijiGive(a.Seat, pool)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(spec), true },
	})
	registerPrompt(kwWeiYiji+"-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != 1 || len(a.Targets) != 1 || !g.alive(a.Targets[0]) {
				return
			}
			c, target := a.Cards[0], a.Targets[0]
			g.receiveCards(target, c)
			g.receivedFrom(target, a.Seat, 1)
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: target, Skill: kwWeiYiji, Count: 1})
			g.record(fmt.Sprintf("「遗计」将一张牌交给 %s", g.battleLogName(target)))
			rest := slices.DeleteFunc(slices.Clone(a.Pool), func(candidate card) bool { return candidate.ID == c.ID })
			g.kwWeiYijiGive(a.Seat, rest)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			receiver := spec.Seat
			for _, target := range spec.Eligible {
				if g.alive(target) && g.sameTeam(spec.Seat, target) && len(g.Players[target].Hand) < len(g.Players[receiver].Hand) {
					receiver = target
				}
			}
			cards := slices.Clone(spec.Pool)
			slices.SortStableFunc(cards, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
			if len(cards) > 0 {
				answer.Cards, answer.Targets = cards[:1], []int{receiver}
			}
			return answer, true
		},
	})

	// 神速只有官方国战的两项，不继承旧实现中“翻面并跳过弃牌阶段”的第三项。
	packOn("prepare", kwWeiShensu+"-judge-draw", func(g *room, seat int) []promptSpec {
		if g.KingdomWar == nil || !g.alive(seat) || !g.hasSkill(seat, kwWeiShensu) {
			return nil
		}
		targets := g.kwWeiSlashTargets(seat)
		if len(targets) == 0 {
			return nil
		}
		return []promptSpec{{Key: kwWeiShensu + "-judge-draw", Name: "神速", Seat: seat, Source: seat,
			Options: []string{"跳过判定阶段和摸牌阶段"}, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true,
			Text: "可跳过判定阶段和摸牌阶段，并视为对所选角色使用一张无距离限制的杀"}}
	})
	registerPrompt(kwWeiShensu+"-judge-draw", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwWeiShensu) ||
				!slices.Contains(g.kwWeiSlashTargets(a.Seat), a.Targets[0]) {
				return
			}
			p := &g.Players[a.Seat]
			g.JudgmentStep = 3
			p.SkipDraw = true
			p.mark("skipped", p.Counters["skipped"]+1)
			g.announceSkill(a.Seat, kwWeiShensu)
			g.record(fmt.Sprintf("%s 发动「神速」，跳过判定阶段和摸牌阶段，视为使用杀", g.battleLogName(a.Seat)))
			g.kwWeiShensuSlash(a.Seat, a.Targets[0])
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			target, score := g.kwWeiBestSlashTarget(spec.Seat, spec.Eligible)
			if target >= 0 && score > 2 {
				answer.Declined, answer.Option, answer.Targets = false, spec.Options[0], []int{target}
			}
			return answer, true
		},
	})
	packOn("draw-end", kwWeiShensu+"-play", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if g.KingdomWar == nil || !g.alive(seat) || !g.hasSkill(seat, kwWeiShensu) || p.SkipPlay {
			return nil
		}
		targets := g.kwWeiSlashTargets(seat)
		ids := skillCardIDs(p.handAndGear(), func(c card) bool { return isEquipKind(c.Kind) })
		if len(targets) == 0 || len(ids) == 0 {
			return nil
		}
		return []promptSpec{{Key: kwWeiShensu + "-play", Name: "神速", Seat: seat, Source: seat,
			Options: []string{"弃置装备并跳过出牌阶段"}, AllowedCards: ids, MinCards: 1, MaxCards: 1, Equipment: true,
			Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true,
			Text: "可弃置一张装备牌并跳过出牌阶段，视为对所选角色使用一张无距离限制的杀"}}
	})
	registerPrompt(kwWeiShensu+"-play", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || len(a.Targets) != 1 || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwWeiShensu) ||
				!isEquipKind(a.Cards[0].Kind) || !slices.Contains(g.kwWeiSlashTargets(a.Seat), a.Targets[0]) {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.Players[a.Seat].SkipPlay = true
			g.announceSkill(a.Seat, kwWeiShensu)
			g.record(fmt.Sprintf("%s 发动「神速」，弃置装备并跳过出牌阶段，视为使用杀", g.battleLogName(a.Seat)))
			g.kwWeiShensuSlash(a.Seat, a.Targets[0])
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			target, score := g.kwWeiBestSlashTarget(spec.Seat, spec.Eligible)
			var costs []card
			for _, c := range g.Players[spec.Seat].handAndGear() {
				if isEquipKind(c.Kind) && slices.Contains(spec.AllowedCards, c.ID) {
					costs = append(costs, c)
				}
			}
			slices.SortStableFunc(costs, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			if target >= 0 && len(costs) > 0 && score-0.45*float64(aiCardValue(costs[0])) > 2 {
				answer.Declined, answer.Option, answer.Targets = false, spec.Options[0], []int{target}
				answer.Cards = costs[:1]
			}
			return answer, true
		},
	})

	// 断粮的普通兵粮寸断也享受距离 2；用目标拦截撤销超过 2 的放宽，避免误写成全图无距离。
	packOnCardNoRange(func(g *room, seat int, c card) bool {
		return g.KingdomWar != nil && c.Kind == "supply_shortage" && g.hasSkill(seat, kwWeiDuanliang)
	})
	packOnTargetBlocked(func(g *room, seat int, played card, other int) bool {
		if g.KingdomWar == nil || played.Kind != "supply_shortage" || !g.hasSkill(seat, kwWeiDuanliang) || g.distance(seat, other) <= 2 {
			return false
		}
		// 其他真正无距离限制的效果优先；断粮自身只把距离上限从一扩展到二。
		return !g.hasSkill(seat, "qicai") && !g.hasSkill(seat, "qicai_jie") && !g.xianzhenAgainst(seat, other)
	})
	registerPackSkill(kwWeiDuanliang, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if g.KingdomWar == nil || !g.hasSkill(seat, kwWeiDuanliang) || p.QiaoshuoLost {
				return nil
			}
			var costs, targets []int
			for _, c := range p.handAndGear() {
				if !g.isBlack(seat, c) || !isBasic(c.Kind) && !isEquipKind(c.Kind) || g.qianxiBlocked(seat, c) {
					continue
				}
				valid := g.livingTargets(func(other int) bool { return g.kwWeiDuanliangTarget(seat, other, c) })
				if len(valid) == 0 {
					continue
				}
				costs = append(costs, c.ID)
				for _, target := range valid {
					if !slices.Contains(targets, target) {
						targets = append(targets, target)
					}
				}
			}
			if len(costs) == 0 || len(targets) == 0 {
				return nil
			}
			a := actionFor(kwWeiDuanliang, "supply_shortage", 1, "eligible")
			a.Equipment, a.AllowedCards, a.EligibleTargets = true, costs, targets
			return []skillAction{a}
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			return len(selected) == 1 && g.isBlack(seat, selected[0]) && (isBasic(selected[0].Kind) || isEquipKind(selected[0].Kind)) &&
				!g.qianxiBlocked(seat, selected[0])
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(selected) != 1 || len(targets) != 1 || !g.kwWeiDuanliangTarget(seat, targets[0], selected[0]) {
				return promptError("该角色不能成为此兵粮寸断的目标")
			}
			c, target := selected[0], targets[0]
			converted := c
			converted.Kind, converted.OriginalKind, converted.ConvertedBy = "supply_shortage", c.Kind, kwWeiDuanliang
			if !g.removeCard(seat, c) {
				return promptError("用于断粮的牌已不在你的牌区")
			}
			g.onCardLost(seat, c)
			g.noteUsedCard(seat, converted)
			g.recordCombat(combatEvent{Source: seat, Target: target, Card: "supply_shortage", Suit: c.suit(), Rank: c.rank(), Skill: kwWeiDuanliang}, c)
			g.record(fmt.Sprintf("%s 发动「断粮」，将一张黑色基本牌或装备牌当兵粮寸断使用", g.battleLogName(seat)))
			g.placeDelayed(target, c, "supply_shortage")
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) != 1 || g.sameTeam(t.seat, m.Target) || !g.kwWeiDuanliangTarget(t.seat, m.Target, selected[0]) {
				return 0, false
			}
			score := 4.5 - 0.45*float64(aiCardValue(selected[0]))
			return score, score > 0
		},
	})

	// 据守的 X 按当前存活角色已亮明的不同势力计算，先摸牌并处理手牌，再在 X>2 时翻面。
	packOn("end", kwWeiJushou, func(g *room, seat int) []promptSpec {
		if g.KingdomWar == nil || !g.alive(seat) || !g.hasSkill(seat, kwWeiJushou) {
			return nil
		}
		x := g.kwWeiRevealedFactions()
		return []promptSpec{{Key: kwWeiJushou, Name: "据守", Seat: seat, Source: seat, Amount: x, Skip: true,
			Text: fmt.Sprintf("结束阶段，可摸 %d 张牌（已亮明势力数），再弃置一张非装备手牌或使用一张装备手牌；X 大于 2 时翻面", x)}}
	})
	registerPrompt(kwWeiJushou, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwWeiJushou) {
				return
			}
			x := max(0, a.Amount)
			g.announceSkill(a.Seat, kwWeiJushou)
			g.record(fmt.Sprintf("%s 发动「据守」，摸 %d 张牌", g.battleLogName(a.Seat), x))
			g.draw(a.Seat, x)
			g.kwWeiJushouChoose(a.Seat, x)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			p := &g.Players[spec.Seat]
			hasEquipment := slices.ContainsFunc(p.Hand, func(c card) bool { return isEquipKind(c.Kind) })
			invoke := spec.Amount >= 2 || spec.Amount == 1 && hasEquipment || p.FaceDown && spec.Amount > 0
			return promptAnswer{Declined: !invoke}.base(spec), true
		},
	})
	registerPrompt(kwWeiJushou+"-choose", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			if len(a.Cards) != 1 {
				return promptError("据守须选择一张手牌")
			}
			isEquipment := isEquipKind(a.Cards[0].Kind)
			if a.Option == "使用一张装备牌" && !isEquipment || a.Option == "弃置一张非装备牌" && isEquipment {
				return promptError("所选牌不符合据守的选项")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != 1 || !g.alive(a.Seat) {
				return
			}
			c := a.Cards[0]
			if a.Option == "使用一张装备牌" && isEquipKind(c.Kind) {
				if g.removeCard(a.Seat, c) {
					g.onCardLost(a.Seat, c)
					g.noteUsedCard(a.Seat, c)
					g.equipCard(a.Seat, c)
					g.recordCombat(combatEvent{Source: a.Seat, Target: a.Seat, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: kwWeiJushou}, c)
					g.record(g.battleLogName(a.Seat) + " 因「据守」使用一张装备牌")
				}
			} else if a.Option == "弃置一张非装备牌" && !isEquipKind(c.Kind) {
				g.takeSkillCards(a.Seat, a.Cards)
				g.record(g.battleLogName(a.Seat) + " 因「据守」弃置一张非装备手牌")
			}
			g.kwWeiJushouFlip(a.Seat, a.Amount)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			p := &g.Players[spec.Seat]
			if slices.Contains(spec.Options, "使用一张装备牌") {
				var equipment []card
				for _, c := range p.Hand {
					if isEquipKind(c.Kind) && slices.Contains(spec.AllowedCards, c.ID) {
						equipment = append(equipment, c)
					}
				}
				slices.SortStableFunc(equipment, func(a, b card) int {
					aEmpty, bEmpty := p.slot(a.Kind) != nil && *p.slot(a.Kind) == nil, p.slot(b.Kind) != nil && *p.slot(b.Kind) == nil
					if aEmpty != bEmpty {
						if aEmpty {
							return -1
						}
						return 1
					}
					return aiCardValue(a) - aiCardValue(b)
				})
				if len(equipment) > 0 {
					answer.Option, answer.Cards = "使用一张装备牌", equipment[:1]
					return answer, true
				}
			}
			var cards []card
			for _, c := range p.Hand {
				if !isEquipKind(c.Kind) && slices.Contains(spec.AllowedCards, c.ID) {
					cards = append(cards, c)
				}
			}
			slices.SortStableFunc(cards, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			if len(cards) > 0 {
				answer.Option, answer.Cards = "弃置一张非装备牌", cards[:1]
			}
			return answer, true
		},
	})

	// 强袭出牌阶段限一次，目标必须在使用者攻击范围内；失去体力与弃武器两种支付不能混用。
	registerPackSkill(kwWeiQiangxi, packSkill{
		Once: true, Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			if g.KingdomWar == nil || !g.hasSkill(seat, kwWeiQiangxi) {
				return nil
			}
			targets := g.livingTargets(func(other int) bool {
				return other != seat && g.distance(seat, other) <= g.attackRange(seat)
			})
			if len(targets) == 0 {
				return nil
			}
			hp := actionFor(kwWeiQiangxi, "hp", 0, "eligible")
			hp.Name, hp.EligibleTargets = "强袭·失去1点体力", targets
			actions := []skillAction{hp}
			ids := skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return cardByID(c.Kind).Type == typeWeapon })
			if len(ids) > 0 {
				weapon := actionFor(kwWeiQiangxi, "weapon", 1, "eligible")
				weapon.Name, weapon.Equipment, weapon.AllowedCards, weapon.EligibleTargets = "强袭·弃置一张武器牌", true, ids, targets
				actions = append(actions, weapon)
			}
			return actions
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			return info.Choice != "weapon" || len(selected) == 1 && cardByID(selected[0].Kind).Type == typeWeapon
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) != 1 {
				return promptError("强袭须选择攻击范围内的一名其他角色")
			}
			target := targets[0]
			if target == seat || !g.alive(target) || g.distance(seat, target) > g.attackRange(seat) {
				return promptError("强袭目标不在你的攻击范围内")
			}
			g.record(fmt.Sprintf("%s 发动「强袭」，对 %s 造成 1 点伤害", g.battleLogName(seat), g.battleLogName(target)))
			if info.Choice == "hp" {
				g.loseHP(seat, 1)
				if g.Phase != playing || !g.alive(seat) {
					return nil
				}
				g.LastDamageCard, g.LastSlashCard = nil, nil
				if g.Pending || len(g.PendingQueue) > 0 {
					g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-damage", Source: seat, Target: target, Damage: 1})
					return nil
				}
			} else {
				g.LastDamageCard, g.LastSlashCard = nil, nil
			}
			g.damage(seat, target, 1, "skill")
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			score := t.attackValue(m.Target, 1)
			if info.Choice == "hp" {
				if g.Players[t.seat].HP <= 1 {
					return 0, false
				}
				score -= t.damageValue(t.seat, 1) + 1
			} else if len(selected) == 1 {
				score -= 0.45 * float64(aiCardValue(selected[0]))
			}
			return score, score > 0
		},
	})

	// 骁果在每名其他角色的结束阶段分别询问，没有次数限制；第二项由乐进造成伤害。
	packOn("end", kwWeiXiaoguo, func(g *room, seat int) []promptSpec {
		if g.KingdomWar == nil || !g.alive(seat) {
			return nil
		}
		var specs []promptSpec
		for owner := range g.seatCount() {
			if owner == seat || !g.alive(owner) || !g.hasSkill(owner, kwWeiXiaoguo) {
				continue
			}
			ids := skillCardIDs(g.Players[owner].Hand, func(c card) bool { return isBasic(c.Kind) })
			if len(ids) == 0 {
				continue
			}
			specs = append(specs, promptSpec{Key: kwWeiXiaoguo, Name: "骁果", Seat: owner, Source: owner, Aim: seat,
				AllowedCards: ids, MinCards: 1, MaxCards: 1, Skip: true,
				Text: fmt.Sprintf("可弃置一张基本牌，令 %s 选择弃置一张装备牌（你摸一张牌）或受到你造成的 1 点伤害", g.battleLogName(seat))})
		}
		return specs
	})
	registerPrompt(kwWeiXiaoguo, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !isBasic(a.Cards[0].Kind) || !g.alive(a.Seat) ||
				!g.hasSkill(a.Seat, kwWeiXiaoguo) || !g.alive(a.Aim) || a.Aim == a.Seat {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.announceSkill(a.Seat, kwWeiXiaoguo)
			g.record(fmt.Sprintf("%s 发动「骁果」，弃置一张基本牌并指定 %s", g.battleLogName(a.Seat), g.battleLogName(a.Aim)))
			g.kwWeiXiaoguoChoice(a.Seat, a.Aim)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			if g.sameTeam(spec.Seat, spec.Aim) || !g.alive(spec.Aim) {
				return answer, true
			}
			var cards []card
			for _, c := range g.Players[spec.Seat].Hand {
				if isBasic(c.Kind) && slices.Contains(spec.AllowedCards, c.ID) {
					cards = append(cards, c)
				}
			}
			slices.SortStableFunc(cards, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			if len(cards) > 0 {
				answer.Declined, answer.Cards = false, cards[:1]
			}
			return answer, true
		},
	})
	registerPrompt(kwWeiXiaoguo+"-choice", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			if a.Option == "弃置一张装备牌" && (len(a.Cards) != 1 || !isEquipKind(a.Cards[0].Kind)) {
				return promptError("骁果须弃置一张装备牌")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if !g.alive(a.Seat) {
				return
			}
			if a.Option == "弃置一张装备牌" {
				if len(a.Cards) != 1 || !isEquipKind(a.Cards[0].Kind) {
					return
				}
				g.takeSkillCards(a.Seat, a.Cards)
				g.record(g.battleLogName(a.Seat) + " 因「骁果」弃置一张装备牌")
				if g.alive(a.Source) {
					g.draw(a.Source, 1)
					g.record(g.battleLogName(a.Source) + " 因「骁果」摸一张牌")
				}
				return
			}
			if a.Option != "受到1点伤害" || !g.alive(a.Source) {
				return
			}
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.record(g.battleLogName(a.Seat) + " 因「骁果」选择受到 1 点伤害")
			g.damage(a.Source, a.Seat, 1, "skill")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Option: "受到1点伤害"}.base(spec)
			if slices.Contains(spec.Options, "弃置一张装备牌") {
				var equipment []card
				for _, c := range g.Players[spec.Seat].handAndGear() {
					if isEquipKind(c.Kind) && slices.Contains(spec.AllowedCards, c.ID) {
						equipment = append(equipment, c)
					}
				}
				slices.SortStableFunc(equipment, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
				if len(equipment) > 0 && (g.Players[spec.Seat].HP <= 1 || g.sameTeam(spec.Seat, spec.Source) || aiCardValue(equipment[0]) <= 8) {
					answer.Option, answer.Cards = "弃置一张装备牌", equipment[:1]
				}
			}
			return answer, true
		},
	})

	// 每名武将的全部官方技能均已接入真实结算或严格同规则别名后，才解除选将限制。
	for gid := 2000; gid <= 2014; gid++ {
		kingdomWarImplemented[fmt.Sprintf("guo_%d", gid)] = true
	}
}
