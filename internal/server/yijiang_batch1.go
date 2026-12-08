package server

import (
	"fmt"
	"slices"
)

/* ---------- 徐盛 · 破军 ---------- */

// pojunOffer 在出牌阶段使用杀指定目标后询问；返回 true 表示已发起询问，调用方需要排队恢复结算。
func (g *room) pojunOffer(source, target int, used *card) bool {
	p := &g.Players[source]
	if used == nil || g.Turn != source || g.Pending || !g.hasSkill(source, "pojun") || p.PojunCardID == used.ID {
		return false
	}
	if !g.alive(target) || g.areaCardCount(target) == 0 {
		return false
	}
	p.PojunCardID = used.ID
	limit := g.Players[target].HP
	g.askPrompt(promptSpec{Key: "pojun", Name: "破军", Seat: source, Source: source, Aim: target, Amount: limit,
		Text: fmt.Sprintf("是否将 %s 至多 %d 张牌移出游戏，直到你的回合结束？", g.Players[target].Name, limit), Skip: true})
	return true
}

func (g *room) continuePojun(source, target int) {
	p := &g.Players[source]
	if p.PojunLeft <= 0 || !g.alive(target) || g.areaCardCount(target) == 0 {
		p.PojunLeft = 0
		return
	}
	g.setPending(pendingState{Kind: "area-pick", Source: source, Target: source, Aim: target, Declared: "pojun"})
}

/* ---------- 曹彰 · 将驰 ---------- */

// afterDrawPhase 在摸牌阶段结束时询问将驰；返回 true 表示已发起询问。
func (g *room) afterDrawPhase(seat int) bool {
	p := &g.Players[seat]
	if !g.hasSkill(seat, "jiangchi") || slices.Contains(p.UsedSkills, "jiangchi-asked") {
		return false
	}
	p.UsedSkills = append(p.UsedSkills, "jiangchi-asked")
	g.askPrompt(promptSpec{Key: "jiangchi", Name: "将驰", Seat: seat, Source: seat,
		Text:    "摸一张牌且本回合不能使用或打出【杀】（【杀】不计入手牌上限），或弃一张牌令本回合【杀】次数 +1 且无距离限制",
		Options: []string{"摸牌", "弃牌"}, MaxCards: 1, Skip: true})
	return true
}

// enterPlayPhase 结束摸牌阶段并进入出牌阶段；摸牌阶段结束时的技能先在这里结算。
func (g *room) enterPlayPhase(seat int) {
	if g.afterDrawPhase(seat) {
		return
	}
	if spec, ok := g.packPhaseOffer("draw-end", seat); ok {
		g.askPrompt(spec)
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-play-start", Target: seat})
		return
	}
	p := &g.Players[seat]
	if g.DrawCount > 0 && g.hasSkill(seat, "tongbo") && len(p.Shu) > 0 && len(p.Hand)+len(p.equipment()) > 0 &&
		!slices.Contains(p.UsedSkills, "draw:tongbo") {
		p.UsedSkills = append(p.UsedSkills, "draw:tongbo")
		g.askPrompt(promptSpec{Key: "tongbo", Name: "通博", Text: "可选择任意张牌与等量的书交换", Seat: seat, Source: seat,
			MinCards: 1, MaxCards: min(len(p.Shu), len(p.Hand)+len(p.equipment())), Equipment: true, Skip: true})
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-play-start", Target: seat})
		return
	}
	if !g.Hulao.shiftPending() {
		p := &g.Players[seat]
		if !p.SkipPlay && g.offerFenli(seat, "play") {
			g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-play-start", Target: seat})
			return
		}
		if p.SkipPlay {
			if !slices.Contains(p.UsedSkills, "play:skipped") {
				p.UsedSkills = append(p.UsedSkills, "play:skipped")
				p.mark("skipped", p.Counters["skipped"]+1)
			}
			return
		}
		g.setTablePhase("play")
		if !slices.Contains(p.UsedSkills, "play:started") {
			p.UsedSkills = append(p.UsedSkills, "play:started")
			p.ShownType, p.LastPlaySuit, p.LastPlayRank = "", "", 0
			for _, key := range []string{"phase-damage", "play-kills"} {
				delete(p.Counters, key)
			}
			specs := g.playStart2014(seat)
			if g.hasSkill(seat, "jigong") {
				specs = append(specs, promptSpec{Key: "jigong", Name: "急攻", Text: "可先摸两张牌，本回合手牌上限改为出牌阶段造成的伤害数",
					Seat: seat, Source: seat, Skip: true})
			}
			specs = append(specs, g.packPhaseOffers("play-start", seat)...)
			if len(specs) > 0 {
				g.startPromptChain(specs)
				g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-play-start", Target: seat})
				return
			}
		}
		if !p.SkipPlay && g.hasSkill(seat, "qiaoshuo") && !slices.Contains(p.UsedSkills, "play:qiaoshuo") && len(p.Hand) > 0 {
			targets := g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].Hand) > 0 })
			if len(targets) > 0 {
				p.UsedSkills = append(p.UsedSkills, "play:qiaoshuo")
				g.askPrompt(promptSpec{Key: "qiaoshuo", Name: "巧说", Text: "出牌前可与一名角色拼点", Seat: seat, Source: seat,
					Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true})
				return
			}
		}
		g.offerPhaseSkill(seat, "play")
	}
}

/* ---------- 刘表 · 自守、宗室 ---------- */

// zishouOffer 在摸牌阶段开始时询问自守；返回 true 表示已发起询问。
func (g *room) zishouOffer(seat int) bool {
	p := &g.Players[seat]
	count := g.kingdomCount()
	if !g.hasSkill(seat, "zishou") || count == 0 || slices.Contains(p.UsedSkills, "zishou-asked") {
		return false
	}
	p.UsedSkills = append(p.UsedSkills, "zishou-asked")
	g.askPrompt(promptSpec{Key: "zishou", Name: "自守", Seat: seat, Source: seat, Amount: count,
		Text: fmt.Sprintf("是否多摸 %d 张牌（全场势力数），并防止你本回合对其他角色造成的伤害？", count), Skip: true})
	return true
}

func (g *room) continueDrawPhase(seat int) {
	if g.Phase != playing || !g.alive(seat) {
		return
	}
	if len(g.drawSkillActions(seat)) > 0 {
		g.AwaitingDraw = true
		return
	}
	g.normalDraw(seat)
}

// zishouPrevents 判断自守是否防止本次伤害。
func (g *room) zishouPrevents(source, target int) bool {
	if source < 0 || source == target || g.Phase != playing || !g.hasSkill(source, "zishou") {
		return false
	}
	return g.Players[source].ZishouTurn == g.TurnNumber
}

/* ---------- 郭淮 · 精策 ---------- */

// noteUsedCard 记录本回合使用过的手牌花色与类型，供精策结算。
func (g *room) noteUsedCard(seat int, c card) {
	g.packCardUsed(seat, c)
	g.Players[seat].mark("used:"+cardNameKey(c.Kind), g.TurnNumber+1)
	if g.Turn == seat && g.Phase == playing {
		p := &g.Players[seat]
		if g.hasSkill(seat, "benxi") {
			p.mark("benxi", p.Counters["benxi"]+1)
		}
		if g.TablePhase == "play" || g.TablePhase == "" {
			suit, rank := g.effectiveSuit(seat, c), c.rank()
			if g.hasSkill(seat, "jianying") && (rank > 0 && rank == p.LastPlayRank || suit != "" && suit != "none" && suit == p.LastPlaySuit) {
				g.queuePrompt(promptSpec{Key: "skill-draw", Tag: "jianying", Name: "渐营", Text: "花色或点数相同，是否摸一张牌", Seat: seat, Source: seat, Aim: seat, Amount: 1, Skip: true})
			}
			if g.hasSkill(seat, "qiangshi") && p.ShownType != "" && p.ShownType == cardType(c.Kind) {
				g.queuePrompt(promptSpec{Key: "skill-draw", Tag: "qiangshi", Name: "强识", Text: "使用的牌类别相同，是否摸一张牌", Seat: seat, Source: seat, Aim: seat, Amount: 1, Skip: true})
			}
			p.LastPlaySuit, p.LastPlayRank = suit, rank
		}
	}
	if g.Phase != playing || g.Turn != seat || !g.hasSkill(seat, "jingce") {
		return
	}
	p := &g.Players[seat]
	if suit := g.effectiveSuit(seat, c); !slices.Contains(p.JingceSuits, suit) {
		p.JingceSuits = append(p.JingceSuits, suit)
	}
	if kind := cardByID(c.Kind).Type; !slices.Contains(p.JingceTypes, kind) {
		p.JingceTypes = append(p.JingceTypes, kind)
	}
}

// jingceOffer 在出牌阶段结束时询问精策；返回 true 表示已发起询问。
func (g *room) jingceOffer(seat int) bool {
	p := &g.Players[seat]
	count := len(p.JingceTypes)
	if !g.hasSkill(seat, "jingce") || count == 0 || slices.Contains(p.UsedSkills, "jingce-asked") {
		return false
	}
	p.UsedSkills = append(p.UsedSkills, "jingce-asked")
	g.askPrompt(promptSpec{Key: "jingce", Name: "精策", Seat: seat, Source: seat, Amount: count,
		Text: fmt.Sprintf("是否摸 %d 张牌（本回合使用过牌的类型数）？", count), Skip: true})
	return true
}

/* ---------- 钟会 · 权计、自立、排异 ---------- */

func (g *room) quanjiSpec(seat int) promptSpec {
	return promptSpec{Key: "quanji", Name: "权计", Seat: seat, Source: seat,
		Text: "是否摸一张牌，然后将一张手牌置于你的武将牌上（称为「权」）？", Skip: true}
}

// quanjiNext 继续结算剩余点数的权计。
func (g *room) quanjiNext(seat int) {
	p := &g.Players[seat]
	if p.QuanjiLeft > 0 {
		p.QuanjiLeft--
	}
	if p.QuanjiLeft > 0 && g.alive(seat) && g.hasSkill(seat, "quanji") {
		g.askPrompt(g.quanjiSpec(seat))
	}
}

// ziliOffer 在准备阶段检查觉醒技自立；返回 true 表示已发起询问。
func (g *room) ziliOffer(seat int) bool {
	p := &g.Players[seat]
	if !g.hasSkill(seat, "zili") || slices.Contains(p.AcquiredSkills, "paiyi") || len(p.Fields) < 3 {
		return false
	}
	g.askPrompt(promptSpec{Key: "zili", Name: "自立", Seat: seat, Source: seat,
		Text:    "觉醒技：回复 1 点体力或摸两张牌，然后减少 1 点体力上限并获得「排异」",
		Options: []string{"回复体力", "摸两张牌"}})
	return true
}

/* ---------- 全琮 · 邀名 ---------- */

func (g *room) yaomingSpec(seat int) (promptSpec, bool) {
	mine := len(g.Players[seat].Hand)
	var eligible []int
	for i := range g.seatCount() {
		if i == seat || !g.alive(i) {
			continue
		}
		count := len(g.Players[i].Hand)
		if (count > mine && count > 0) || count < mine {
			eligible = append(eligible, i)
		}
	}
	if len(eligible) == 0 {
		return promptSpec{}, false
	}
	return promptSpec{Key: "yaoming", Name: "邀名", Seat: seat, Source: seat, Eligible: eligible,
		MinTargets: 1, MaxTargets: 1, Options: []string{"弃牌", "摸牌"}, Skip: true,
		Text: "弃置手牌数大于你的一名角色一张手牌，或令手牌数小于你的一名角色摸一张牌"}, true
}

func (g *room) yaomingAllows(seat, target int, option string) bool {
	if !g.alive(target) || target == seat {
		return false
	}
	mine, theirs := len(g.Players[seat].Hand), len(g.Players[target].Hand)
	if option == "弃牌" {
		return theirs > mine && theirs > 0
	}
	return theirs < mine
}

// afterDamagePrompts 在一次伤害结算完毕后依次询问伤害相关的技能。
func (g *room) afterDamagePrompts(step pendingState, source, target, amount int) {
	var specs []promptSpec
	if g.alive(target) && g.hasSkill(target, "danxin") {
		opts := []string{"摸牌"}
		if g.Players[target].Counters["jiaozhao-level"] < 2 {
			opts = append(opts, "升级矫诏")
		}
		specs = append(specs, promptSpec{Key: "danxin", Name: "殚心", Text: "可摸一张牌或升级矫诏", Seat: target,
			Source: target, Options: opts, Skip: true})
	}
	if g.alive(target) && g.hasSkill(target, "huituo") && len(g.Deck)+len(g.Discard) > 0 {
		specs = append(specs, promptSpec{Key: "huituo", Name: "恢拓", Text: "可选一名角色判定，红色回血，黑色按伤害值摸牌",
			Seat: target, Source: target, Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1, Amount: amount, Skip: true})
	}
	if g.alive(target) && g.hasSkill(target, "chengxiang") && len(g.Deck)+len(g.Discard) > 0 {
		specs = append(specs, promptSpec{Key: "chengxiang", Name: "称象", Text: "是否亮出牌堆顶四张牌并选择点数和不超过 13 的牌", Seat: target, Source: target, Skip: true})
	}
	if g.alive(target) && g.alive(source) && g.hasSkill(target, "yuce") && len(g.Players[target].Hand) > 0 {
		specs = append(specs, promptSpec{Key: "yuce", Name: "御策", Text: "可展示一张手牌，让伤害来源弃牌或令你回复体力", Seat: target, Source: target,
			Aim: source, MinCards: 1, MaxCards: 1, Skip: true})
	}
	if g.alive(target) && source != target && g.alive(source) && g.hasSkill(target, "enyuan") {
		for range amount {
			specs = append(specs, promptSpec{Key: "enyuan", Name: "恩怨", Text: "是否令伤害来源交给你一张手牌或失去一点体力", Seat: target, Source: target, Aim: source, Skip: true})
		}
	}
	if g.alive(target) && source != target && g.alive(source) && g.hasSkill(target, "duodao") &&
		g.Players[source].Weapon != nil && len(g.Players[target].Hand)+len(g.Players[target].equipment()) > 0 &&
		(step.Card != nil || step.DamageCard != nil && isSlashKind(step.DamageCard.Kind)) {
		specs = append(specs, promptSpec{Key: "duodao", Name: "夺刀", Text: "可弃置一张牌，获得伤害来源已装备的武器", Seat: target, Source: target,
			Aim: source, MinCards: 1, MaxCards: 1, Equipment: true, Skip: true})
	}
	if g.alive(target) && g.hasSkill(target, "zhiyu") {
		specs = append(specs, promptSpec{Key: "zhiyu", Name: "智愚", Seat: target, Source: target, Aim: source, Skip: true,
			Text: "可摸一张牌并展示全部手牌。同色时令伤害来源弃置一张手牌"})
	}
	if g.alive(target) && g.hasSkill(target, "quanji") && amount > 0 {
		g.Players[target].QuanjiLeft = amount
		specs = append(specs, g.quanjiSpec(target))
	}
	for _, seat := range []int{source, target} {
		if seat < 0 || seat == target && seat == source || !g.alive(seat) || !g.hasSkill(seat, "yaoming") {
			continue
		}
		if g.Players[seat].YaomingTurn == g.TurnNumber {
			continue
		}
		if spec, ok := g.yaomingSpec(seat); ok {
			specs = append(specs, spec)
		}
	}
	specs = append(specs, g.packDamagePrompts(step)...)
	g.startPromptChain(specs)
}

func init() {
	registerPrompt("pojun", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			p := &g.Players[a.Seat]
			p.PojunLeft = a.Amount
			g.announceSkill(a.Seat, "pojun")
			g.record(fmt.Sprintf("%s 发动「破军」，可将 %s 至多 %d 张牌移出游戏", p.battleLogName(), g.battleLogName(a.Aim), a.Amount))
			g.continuePojun(a.Seat, a.Aim)
		},
	})

	registerPrompt("jiangchi", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			if a.Option == "摸牌" && len(a.Cards) != 0 {
				return promptError("选择摸牌时不能同时弃牌")
			}
			if a.Option == "弃牌" && len(a.Cards) != 1 {
				return promptError("请选择一张手牌弃置")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				g.enterPlayPhase(a.Seat)
				return
			}
			p := &g.Players[a.Seat]
			g.announceSkill(a.Seat, "jiangchi")
			if a.Option == "摸牌" {
				g.draw(a.Seat, 1)
				p.NoSlash = true
				p.JiangchiTurn = g.TurnNumber
				g.record(p.battleLogName() + " 发动「将驰」，摸一张牌，本回合不能使用或打出【杀】")
			} else {
				g.removeCard(a.Seat, a.Cards[0])
				g.discardCards(a.Seat, a.Seat, a.Cards[0])
				g.onCardLost(a.Seat, a.Cards[0])
				p.ExtraSlash++
				p.SlashNoDistance = true
				g.record(p.battleLogName() + " 发动「将驰」，弃一张牌，本回合【杀】次数 +1 且无距离限制")
			}
			g.enterPlayPhase(a.Seat)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			hand := g.Players[spec.Seat].Hand
			if !slices.ContainsFunc(hand, func(c card) bool { return isSlashKind(c.Kind) }) {
				answer.Option = "摸牌"
				return answer, true
			}
			pool := slices.Clone(hand)
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			for _, c := range pool {
				if !isSlashKind(c.Kind) {
					answer.Option, answer.Cards = "弃牌", []card{c}
					return answer, true
				}
			}
			// 只有杀可弃时保留出杀能力，本回合不发动将驰。
			answer.Declined = true
			return answer, true
		},
	})

	registerPrompt("zishou", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				p := &g.Players[a.Seat]
				p.ZishouTurn = g.TurnNumber
				g.DrawCount += a.Amount
				g.announceSkill(a.Seat, "zishou")
				g.record(fmt.Sprintf("%s 发动「自守」，多摸 %d 张牌并防止本回合对其他角色造成的伤害", p.battleLogName(), a.Amount))
			}
			g.continueDrawPhase(a.Seat)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			p := &g.Players[spec.Seat]
			if g.seatCount() == 2 && p.HP > 1 && p.HP >= g.Players[1-spec.Seat].HP {
				// 单挑体力占优时保留进攻回合，即使进攻牌要等本次摸到。
				answer.Declined = true
				return answer, true
			}
			// 自守会防止本回合造成的伤害，手里有进攻牌时不发动。
			for _, c := range p.Hand {
				switch c.Kind {
				case "slash", "fire_slash", "thunder_slash", "duel", "savage_assault", "archery_attack", "fire_attack":
					answer.Declined = true
					return answer, true
				}
			}
			return answer, true
		},
	})

	registerPrompt("jingce", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.announceSkill(a.Seat, "jingce")
			g.record(fmt.Sprintf("%s 发动「精策」，摸 %d 张牌", g.battleLogName(a.Seat), a.Amount))
			g.draw(a.Seat, a.Amount)
		},
	})

	registerPrompt("quanji", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				g.quanjiNext(a.Seat)
				return
			}
			g.announceSkill(a.Seat, "quanji")
			g.draw(a.Seat, 1)
			g.record(g.battleLogName(a.Seat) + " 发动「权计」，摸一张牌")
			if len(g.Players[a.Seat].Hand) == 0 {
				g.quanjiNext(a.Seat)
				return
			}
			g.askPrompt(promptSpec{Key: "quanji-place", Name: "权计", Seat: a.Seat, Source: a.Seat,
				Text: "请选择一张手牌置于你的武将牌上（称为「权」）", MinCards: 1, MaxCards: 1})
		},
	})

	registerPrompt("quanji-place", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			c := a.Cards[0]
			g.removeCard(a.Seat, c)
			p.Fields = append(p.Fields, c)
			g.record(fmt.Sprintf("%s 将一张手牌置于武将牌上，称为「权」（共 %d 张）", p.battleLogName(), len(p.Fields)))
			g.quanjiNext(a.Seat)
		},
	})

	registerPrompt("zili", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			p.AcquiredSkills = append(p.AcquiredSkills, "paiyi")
			g.announceSkill(a.Seat, "zili")
			if a.Option == "回复体力" {
				g.heal(a.Seat, 1)
			} else {
				g.draw(a.Seat, 2)
			}
			p.MaxHP--
			p.HP = min(p.HP, p.MaxHP)
			g.record(p.battleLogName() + " 发动觉醒技「自立」，减少 1 点体力上限并获得「排异」")
			g.checkDeath(-1, a.Seat)
		},
	})

	registerPrompt("yaoming", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			if len(a.Targets) != 1 {
				return promptError("请选择一名角色")
			}
			if !g.yaomingAllows(a.Seat, a.Targets[0], a.Option) {
				return promptError("所选角色不满足「邀名」的条件")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			target := a.Targets[0]
			g.Players[a.Seat].YaomingTurn = g.TurnNumber
			g.announceSkill(a.Seat, "yaoming")
			if a.Option == "弃牌" {
				g.record(fmt.Sprintf("%s 发动「邀名」，弃置 %s 的一张手牌", g.battleLogName(a.Seat), g.battleLogName(target)))
				g.randomDiscard(a.Seat, target)
				return
			}
			g.record(fmt.Sprintf("%s 发动「邀名」，令 %s 摸一张牌", g.battleLogName(a.Seat), g.battleLogName(target)))
			g.draw(target, 1)
		},
	})
}
