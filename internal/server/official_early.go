package server

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// This file contains rule implementations for pack other generals with gid <= 299.
// The catalog remains in official_roster.go; oe_* ids are engine-side skills so
// that this file can be initialized before the catalog's init function.
const (
	oeMoukui   = "oe_moukui"
	oeTianming = "oe_tianming"
	oeMizhao   = "oe_mizhao"
	oeBifa     = "oe_bifa"
	oeSongci   = "oe_songci"
	oeYuanhu   = "oe_yuanhu"
	oeXuehen   = "oe_xuehen"
	oeHuxiao   = "oe_huxiao"
	oeWuji     = "oe_wuji"
	oeBaobian  = "oe_baobian"
	oeXingwu   = "oe_xingwu"
	oeLuoyan   = "oe_luoyan"
	oeAocai    = "oe_aocai"
	oeDuwu     = "oe_duwu"
	oeXiaoguo  = "oe_xiaoguo"
	oeKangkai  = "oe_kangkai"
	oeShenxian = "oe_shenxian"
	oeQiangwu  = "oe_qiangwu"
	oeYinbing  = "oe_yinbing"
	oeJuedi    = "oe_juedi"
	oeKuangfu  = "oe_kuangfu"
	oeZishu    = "oe_zishu"
	oeYingyuan = "oe_yingyuan"
	oeGongao   = "oe_gongao"
	oeJuyi     = "oe_juyi"
	oeBenghuai = "oe_benghuai"
	oeWeizhong = "oe_weizhong"
	oeZhendu   = "oe_zhendu"
	oeQiluan   = "oe_qiluan"
	oeZhenwei  = "oe_zhenwei"
	oeRanshang = "oe_ranshang"
	oeHanyong  = "oe_hanyong"
	oeJieyuan  = "oe_jieyuan"
	oeZhoufu   = "oe_zhoufu"
	oeYingbing = "oe_yingbing"
	oeHongyuan = "oe_hongyuan"
	oeMingzhe  = "oe_mingzhe"
	oeDuanbing = "oe_duanbing"
	oeFenxun   = "oe_fenxun"
	oeBenyu    = "oe_benyu"
	oeMumu     = "oe_mumu"
	oeCanshi   = "oe_canshi"
	oeChouhai  = "oe_chouhai"
)

const oeBifaCode = -12000

func init() {
	oeBindSkills(map[string]string{
		"72_1": oeMoukui, "73_1": oeTianming, "73_2": oeMizhao,
		"113_1": oeBifa, "113_2": oeSongci, "114_1": oeYuanhu,
		"115_1": oeXuehen, "115_2": oeHuxiao, "115_3": oeWuji,
		"116_1": oeBaobian, "117_1": oeXingwu, "117_2": oeLuoyan,
		"118_1": oeAocai, "118_2": oeDuwu, "121_1": oeXiaoguo,
		"122_1": oeKangkai, "124_1": oeShenxian, "124_2": oeQiangwu,
		"125_1": oeYinbing, "125_2": oeJuedi, "127_1": oeKuangfu,
		"128_1": oeZishu, "128_2": oeYingyuan,
		"129_1": oeGongao, "129_2": oeJuyi,
		"131_1": oeZhendu, "131_2": oeQiluan, "136_1": oeZhenwei,
		"140_1": oeRanshang, "140_2": oeHanyong,
		"74_1":  oeJieyuan,
		"119_1": oeZhoufu, "119_2": oeYingbing,
		"123_2": oeHongyuan, "123_3": oeMingzhe,
		"126_1": oeDuanbing, "126_2": oeFenxun,
		"130_2": oeBenyu, "135_2": oeMumu,
		"137_1": oeCanshi, "137_2": oeChouhai,
	})
	registerPackSkills(map[string]skillInfo{
		oeBenghuai: {ID: oeBenghuai, Name: "崩坏", Text: "锁定技，结束阶段，若有其他角色的体力值比你低，你选择失去1点体力或减少1点体力上限。"},
		oeWeizhong: {ID: oeWeizhong, Name: "威重", Text: "锁定技，当你的体力上限变化后，你摸一张牌。"},
	})
	for _, id := range []string{oeBaobian, oeLuoyan, oeHuxiao, oeGongao, oeWeizhong, oeBenghuai,
		oeYingbing, oeMingzhe, oeDuanbing, oeChouhai} {
		lockedSkills[id] = true
	}
	for _, id := range []string{oeWuji, oeJuyi} {
		incarnationExcluded[id] = true
	}

	oeRegisterFuWan()
	oeRegisterLiuXie()
	oeRegisterChenLin()
	oeRegisterCaoHong()
	oeRegisterGuanYinping()
	oeRegisterXiahouBa()
	oeRegisterDoubleQiao()
	oeRegisterZhugeKe()
	oeRegisterYueJin()
	oeRegisterCaoAng()
	oeRegisterZhangXingcai()
	oeRegisterZuMao()
	oeRegisterPanFeng()
	oeRegisterMaLiang()
	oeRegisterZhugeDan()
	oeRegisterHeTaihou()
	oeRegisterWenPin()
	oeRegisterWuTugu()
	oeRegisterLingJuPartial()
	oeRegisterZhangBaoPartial()
	oeRegisterZhugeJinPartial()
	oeRegisterDingFengPartial()
	oeRegisterChengYuPartial()
	oeRegisterSunLuyuPartial()
	oeRegisterSunHaoPartial()

	// A general is made draftable only after every skill in that official
	// version has a live rules path. Unsupported mechanics stay RulesPending.
	for _, gid := range []int{72, 73, 113, 114, 115, 116, 117, 118, 121, 122, 124, 125, 127, 128, 129, 131, 140} {
		officialImplemented[fmt.Sprintf("ol_%d", gid)] = true
	}
}

func oeBindSkills(bindings map[string]string) {
	aliases := make(map[string]string, len(bindings))
	texts := make(map[string]skillInfo)
	for _, entry := range officialRoster {
		for i, skill := range entry.skills {
			key := fmt.Sprintf("%d_%d", entry.gid, i+1)
			engine, ok := bindings[key]
			if !ok {
				continue
			}
			official := fmt.Sprintf("ol_%s", key)
			aliases[official] = engine
			if strings.HasPrefix(engine, "oe_") {
				texts[engine] = skillInfo{ID: engine, Name: skill.name, Text: skill.text}
			}
		}
	}
	registerPackSkills(texts)
	registerOfficialSkillAliases(aliases)
}

func oeLowest(cards []card, count int, allowed []int) []card {
	pool := slices.DeleteFunc(slices.Clone(cards), func(c card) bool {
		return len(allowed) > 0 && !slices.Contains(allowed, c.ID)
	})
	slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
	if count > len(pool) {
		count = len(pool)
	}
	return pool[:count]
}

func oeAIAccept(g *room, spec promptSpec) promptAnswer {
	answer := promptAnswer{}.base(spec)
	answer.Cards = oeLowest(g.Players[spec.Seat].handAndGear(), spec.MinCards, spec.AllowedCards)
	if len(answer.Cards) < spec.MinCards {
		answer.Declined = true
	}
	return answer
}

func oeAIDecline(g *room, spec promptSpec) (promptAnswer, bool) {
	return promptAnswer{Declined: true}.base(spec), true
}

func oeRemoveResume(g *room, match func(pendingState) bool) (pendingState, bool) {
	for i, step := range g.PendingQueue {
		if match(step) {
			g.PendingQueue = slices.Delete(g.PendingQueue, i, i+1)
			return step, true
		}
	}
	return pendingState{}, false
}

func oeMoveCard(g *room, from, to int, c card) bool {
	if !g.removeAreaCard(from, c) {
		return false
	}
	g.receiveCards(to, c)
	g.onCardLost(from, c)
	g.receivedFrom(to, from, 1)
	return true
}

func oeDiscardEquipment(g *room, source, target int) int {
	gear := g.Players[target].equipment()
	for _, c := range gear {
		g.takeSlot(target, c)
		g.discardCards(source, target, c)
		g.onCardLost(target, c)
		g.noteDiscarded(target, c)
	}
	return len(gear)
}

func oeFindCard(g *room, kind string) (card, bool) {
	for seat := range g.seatCount() {
		if !g.alive(seat) {
			continue
		}
		for _, c := range g.Players[seat].equipment() {
			if c.Kind == kind {
				g.takeSlot(seat, c)
				g.onCardLost(seat, c)
				return c, true
			}
		}
	}
	for i := len(g.Deck) - 1; i >= 0; i-- {
		if g.Deck[i].Kind == kind {
			c := g.Deck[i]
			g.Deck = slices.Delete(g.Deck, i, i+1)
			return c, true
		}
	}
	for i := len(g.Discard) - 1; i >= 0; i-- {
		if g.Discard[i].Kind == kind {
			c := g.Discard[i]
			g.Discard = slices.Delete(g.Discard, i, i+1)
			return c, true
		}
	}
	return card{}, false
}

func oeNormalSlashAvailable(g *room, seat int) bool {
	p := &g.Players[seat]
	if p.NoStrike || p.NoSlash || g.Turn == seat && p.XianzhenLost {
		return false
	}
	if g.hasSkill(seat, "paoxiao") || g.hasSkill(seat, "paoxiao_jie") || p.Weapon != nil && p.Weapon.Kind == "crossbow" {
		return true
	}
	return p.SlashUsed < 1+p.ExtraSlash
}

/* ---------- 伏完 / 刘协 ---------- */

func oeRegisterFuWan() {
	key := func(source, target int) string {
		return fmt.Sprintf("oe-moukui:%d:%d", source, target)
	}
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || !isSlashKind(used.Kind) || !g.hasSkill(source, oeMoukui) {
			return nil
		}
		options := []string{"摸一张牌"}
		if g.areaCardCount(target) > 0 {
			options = append(options, "弃置其一张牌")
		}
		return []promptSpec{{Key: oeMoukui, Name: "谋溃", Seat: source, Source: source, Aim: target,
			Options: options, Text: "选择摸一张牌或弃置目标一张牌；若此杀被闪抵消，目标须弃置你一张牌", Skip: true}}
	})
	registerPrompt(oeMoukui, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			g.announceSkill(a.Seat, oeMoukui)
			g.Players[a.Seat].mark(key(a.Seat, a.Aim), g.TurnNumber+1)
			if a.Option == "弃置其一张牌" {
				g.dismantle(a.Seat, a.Aim)
			} else {
				g.draw(a.Seat, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Option: "摸一张牌"}.base(s)
			if !g.sameTeam(s.Seat, s.Aim) && slices.Contains(s.Options, "弃置其一张牌") && g.areaCardCount(s.Aim) > 1 {
				a.Option = "弃置其一张牌"
			}
			return a, true
		},
	})
	packOnDodge(func(g *room, source, target int) {
		p := &g.Players[source]
		if p.Counters[key(source, target)] != g.TurnNumber+1 || !g.hasSkill(source, oeMoukui) || !g.alive(target) {
			return
		}
		delete(p.Counters, key(source, target))
		g.record(g.battleLogName(source) + " 的杀被闪抵消，「谋溃」令目标弃置其一张牌")
		g.randomDiscard(target, source)
	})
}

func oeRegisterLiuXie() {
	tianming := func(g *room, seat int) promptSpec {
		count := min(2, len(g.Players[seat].Hand)+len(g.Players[seat].equipment()))
		return promptSpec{Key: oeTianming, Name: "天命", Seat: seat, Source: seat, Aim: seat,
			Text: "可弃置至多两张牌（不足则全弃），然后摸两张牌", Equipment: true,
			MinCards: count, MaxCards: count, Options: []string{"发动"}, Skip: true}
	}
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || !g.hasSkill(target, oeTianming) {
			return nil
		}
		specs := []promptSpec{tianming(g, target)}
		highest, unique := -1, true
		for seat := range g.seatCount() {
			if !g.alive(seat) {
				continue
			}
			if highest < 0 || g.Players[seat].HP > g.Players[highest].HP {
				highest, unique = seat, true
			} else if g.Players[seat].HP == g.Players[highest].HP {
				unique = false
			}
		}
		if unique && highest >= 0 && highest != target {
			specs = append(specs, tianming(g, highest))
		}
		return specs
	})
	registerPrompt(oeTianming, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			g.announceSkill(a.Seat, oeTianming)
			g.takeSkillCards(a.Seat, a.Cards)
			g.draw(a.Seat, 2)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := oeAIAccept(g, s)
			a.Option = "发动"
			return a, true
		},
	})

	registerPackSkill(oeMizhao, packSkill{
		Once: true, Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, oeMizhao) || len(g.Players[seat].Hand) == 0 {
				return nil
			}
			targets := g.livingTargets(func(i int) bool { return i != seat })
			if len(targets) < 2 {
				return nil
			}
			a := actionFor(oeMizhao, "", 0, "eligible")
			a.EligibleTargets, a.Targets, a.MinTargets = targets, 2, 2
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			if len(targets) != 2 || len(g.Players[targets[1]].Hand) == 0 {
				return promptError("密诏的拼点另一方须有手牌")
			}
			p := &g.Players[seat]
			cards := slices.Clone(p.Hand)
			p.Hand = nil
			g.receiveCards(targets[0], cards...)
			for _, c := range cards {
				g.onCardLost(seat, c)
			}
			g.afterHandLost(seat)
			g.receivedFrom(targets[0], seat, len(cards))
			g.recordCombat(combatEvent{Type: "give", Source: seat, Target: targets[0], Skill: oeMizhao, Count: len(cards)})
			if !g.startPindian(oeMizhao, targets[0], targets[1]) {
				return promptError("双方当前无法拼点")
			}
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, _ []card, m *move) (float64, bool) {
			first, second := -1, -1
			for _, target := range info.EligibleTargets {
				if first < 0 && g.sameTeam(t.seat, target) {
					first = target
				}
				if second < 0 && !g.sameTeam(t.seat, target) && len(g.Players[target].Hand) > 0 {
					second = target
				}
			}
			if first < 0 {
				first = info.EligibleTargets[0]
			}
			if second < 0 || second == first {
				second = -1
				for _, target := range info.EligibleTargets {
					if target != first && len(g.Players[target].Hand) > 0 {
						second = target
						break
					}
				}
			}
			if second < 0 {
				return 0, false
			}
			m.Targets = []int{first, second}
			return 6 - .2*float64(len(g.Players[t.seat].Hand)), true
		},
	})
	registerPindian(oeMizhao, func(g *room, source, target int, _, _ card, win bool) {
		winner, loser := target, source
		if win {
			winner, loser = source, target
		}
		if !g.alive(winner) || !g.alive(loser) || g.slashProhibited(winner, loser) {
			return
		}
		used := card{Kind: "slash", ConvertedBy: oeMizhao}
		g.recordCombat(combatEvent{Source: winner, Target: loser, Card: "slash", Skill: oeMizhao})
		g.startAttack(winner, loser, &used)
	})
}

/* ---------- 陈琳 / 曹洪 ---------- */

func oeBifaEntries(g *room, target int) []int {
	var indexes []int
	for i, entry := range g.Exiled {
		if entry.By == oeBifaCode-target {
			indexes = append(indexes, i)
		}
	}
	return indexes
}

func oeRegisterChenLin() {
	packOn("end", oeBifa, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, oeBifa) || len(g.Players[seat].Hand) == 0 {
			return nil
		}
		targets := g.livingTargets(func(i int) bool { return i != seat })
		if len(targets) == 0 {
			return nil
		}
		return []promptSpec{{Key: oeBifa, Name: "笔伐", Seat: seat, Source: seat,
			Text: "可将一张手牌暗置于一名其他角色的武将牌上", MinCards: 1, MaxCards: 1,
			Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true}}
	})
	registerPrompt(oeBifa, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || len(a.Targets) != 1 || !g.alive(a.Seat) || !g.alive(a.Targets[0]) {
				return
			}
			c := a.Cards[0]
			if !g.removeCard(a.Seat, c) {
				return
			}
			target := a.Targets[0]
			g.Exiled = append(g.Exiled, exiledCard{Card: c.physical(), Owner: a.Seat, By: oeBifaCode - target, Hidden: true})
			g.onCardLost(a.Seat, c)
			g.announceSkill(a.Seat, oeBifa)
			g.record(g.battleLogName(a.Seat) + " 发动「笔伐」，暗置一张手牌")
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					return promptAnswer{Cards: oeLowest(g.Players[s.Seat].Hand, 1, nil), Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	packOn("turn-start", oeBifa+"-resolve", func(g *room, seat int) []promptSpec {
		var specs []promptSpec
		for _, index := range oeBifaEntries(g, seat) {
			entry := g.Exiled[index]
			owner := entry.Owner
			c := entry.Card
			sameType := skillCardIDs(g.Players[seat].Hand, func(hand card) bool { return cardType(hand.Kind) == cardType(c.Kind) })
			spec := promptSpec{Key: oeBifa + "-choice", Name: "笔伐", Seat: seat, Source: owner, Aim: seat,
				CardID: c.ID, CardKind: cardType(c.Kind), Text: fmt.Sprintf("笔伐牌为%s%s【%s】：交给来源同类型手牌并获得此牌，或失去1点体力",
					suitName(c.suit()), rankName(c.rank()), cardByID(c.Kind).Name),
				Options: []string{"失去1点体力"}, OptionCards: map[string]int{"失去1点体力": 0}}
			if owner >= 0 && g.alive(owner) && len(sameType) > 0 {
				spec.Options = append([]string{"交牌并获得笔伐牌"}, spec.Options...)
				spec.OptionCards["交牌并获得笔伐牌"] = 1
				spec.AllowedCards, spec.MinCards, spec.MaxCards = sameType, 1, 1
			}
			specs = append(specs, spec)
		}
		return specs
	})
	registerPrompt(oeBifa+"-choice", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			index := slices.IndexFunc(g.Exiled, func(entry exiledCard) bool {
				return entry.By == oeBifaCode-a.Seat && entry.Owner == a.Source && entry.Card.ID == a.CardID
			})
			if index < 0 {
				return
			}
			c := g.Exiled[index].Card
			g.Exiled = slices.Delete(g.Exiled, index, index+1)
			if a.Option == "交牌并获得笔伐牌" && len(a.Cards) == 1 && g.alive(a.Source) {
				if oeMoveCard(g, a.Seat, a.Source, a.Cards[0]) {
					g.receiveCards(a.Seat, c)
					g.recordCombat(combatEvent{Type: "give", Source: a.Source, Target: a.Seat, Card: c.Kind, Skill: oeBifa})
					return
				}
			}
			g.discardPublic(c)
			g.loseHP(a.Seat, 1)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if slices.Contains(s.Options, "交牌并获得笔伐牌") {
				return promptAnswer{Option: "交牌并获得笔伐牌", Cards: oeLowest(g.Players[s.Seat].Hand, 1, s.AllowedCards)}.base(s), true
			}
			return promptAnswer{Option: "失去1点体力"}.base(s), true
		},
	})
	packOnDeathCleanup(func(g *room, target int) {
		for _, index := range slices.Backward(oeBifaEntries(g, target)) {
			g.discardPublic(g.Exiled[index].Card)
			g.Exiled = slices.Delete(g.Exiled, index, index+1)
		}
	})

	registerPackSkill(oeSongci, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, oeSongci) {
				return nil
			}
			used := g.Players[seat].Counters["oe-songci-targets"]
			var drawTargets, discardTargets []int
			for target := range g.seatCount() {
				if used&(1<<target) != 0 || !g.alive(target) {
					continue
				}
				count := len(g.Players[target].Hand)
				if count < g.Players[target].HP {
					drawTargets = append(drawTargets, target)
				} else if count > g.Players[target].HP && len(g.Players[target].handAndGear()) >= 2 {
					discardTargets = append(discardTargets, target)
				}
			}
			var actions []skillAction
			if len(drawTargets) > 0 {
				a := actionFor(oeSongci, "摸两张牌", 0, "eligible")
				a.EligibleTargets = drawTargets
				actions = append(actions, a)
			}
			if len(discardTargets) > 0 {
				a := actionFor(oeSongci, "弃置两张牌", 0, "eligible")
				a.EligibleTargets = discardTargets
				actions = append(actions, a)
			}
			return actions
		},
		Use: func(g *room, seat int, action move, info skillAction, _ []card, targets []int) error {
			target := targets[0]
			p := &g.Players[seat]
			if p.Counters["oe-songci-targets"]&(1<<target) != 0 {
				return promptError("该角色的颂词已发动过")
			}
			p.mark("oe-songci-targets", p.Counters["oe-songci-targets"]|(1<<target))
			if info.Choice == "摸两张牌" {
				g.draw(target, 2)
			} else {
				g.askPrompt(promptSpec{Key: oeSongci + "-discard", Name: "颂词", Seat: target, Source: seat, Aim: target,
					Text: "颂词：弃置两张牌", Equipment: true, MinCards: 2, MaxCards: 2})
			}
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, _ []card, m *move) (float64, bool) {
			ally := g.sameTeam(t.seat, m.Target)
			if info.Choice == "摸两张牌" {
				return 5, ally
			}
			return 5, !ally
		},
	})
	registerPrompt(oeSongci+"-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) { g.takeSkillCards(a.Seat, a.Cards) },
		AI:      func(g *room, s promptSpec) (promptAnswer, bool) { return oeAIAccept(g, s), true },
	})
}

func oeRegisterCaoHong() {
	packOn("end", oeYuanhu, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, oeYuanhu) {
			return nil
		}
		ids := skillCardIDs(g.Players[seat].Hand, func(c card) bool { return isEquipKind(c.Kind) })
		targets := g.livingTargets(func(int) bool { return true })
		if len(ids) == 0 || len(targets) == 0 {
			return nil
		}
		return []promptSpec{{Key: oeYuanhu, Name: "援护", Seat: seat, Source: seat,
			Text: "可将一张手牌中的装备牌置入一名角色的装备区", AllowedCards: ids, MinCards: 1, MaxCards: 1,
			Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true}}
	})
	registerPrompt(oeYuanhu, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || len(a.Targets) != 1 || !isEquipKind(a.Cards[0].Kind) {
				return
			}
			target, c := a.Targets[0], a.Cards[0]
			if !g.removeCard(a.Seat, c) || !g.alive(target) {
				return
			}
			g.announceSkill(a.Seat, oeYuanhu)
			g.equipCard(target, c)
			g.onCardLost(a.Seat, c)
			switch cardByID(c.Kind).Type {
			case typeWeapon:
				eligible := g.livingTargets(func(other int) bool {
					return g.distance(target, other) == 1 && g.areaCardCount(other) > 0
				})
				if len(eligible) > 0 {
					g.askPrompt(promptSpec{Key: oeYuanhu + "-weapon", Name: "援护", Seat: a.Seat, Source: a.Seat, Aim: target,
						Text: "选择距离受援护角色为1的一名角色，弃置其区域里的一张牌", Eligible: eligible, MinTargets: 1, MaxTargets: 1})
				}
			case typeArmor:
				g.draw(target, 1)
			case typeHorseUp, typeHorseDown:
				g.heal(target, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			cards := oeLowest(g.Players[s.Seat].Hand, 1, s.AllowedCards)
			if len(cards) == 0 {
				return promptAnswer{Declined: true}.base(s), true
			}
			target := s.Seat
			for _, candidate := range s.Eligible {
				if g.sameTeam(s.Seat, candidate) {
					target = candidate
					break
				}
			}
			return promptAnswer{Cards: cards, Targets: []int{target}}.base(s), true
		},
	})
	registerPrompt(oeYuanhu+"-weapon", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) == 1 {
				g.dismantle(a.Seat, a.Targets[0])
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

/* ---------- 关银屏 / 夏侯霸 / 大乔小乔 ---------- */

func oeHuxiaoActive(g *room, seat int) bool {
	return g.hasSkill(seat, oeHuxiao) && !slices.Contains(g.Players[seat].LimitedSkills, oeWuji)
}

func oeRegisterGuanYinping() {
	registerPackSkill(oeXuehen, packSkill{
		Once: true, Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, oeXuehen) {
				return nil
			}
			ids := skillCardIDs(p.handAndGear(), func(c card) bool { return g.isRed(seat, c) })
			targets := g.livingTargets(func(i int) bool { return !g.Players[i].Chained })
			if len(ids) == 0 || len(targets) == 0 {
				return nil
			}
			x := max(1, p.MaxHP-p.HP)
			a := actionFor(oeXuehen, "", 1, "eligible")
			a.Equipment, a.AllowedCards = true, ids
			a.EligibleTargets, a.Targets, a.MinTargets = targets, min(x, len(targets)), 1
			return []skillAction{a}
		},
		Valid: func(g *room, seat int, _ skillAction, selected []card) bool {
			return len(selected) == 1 && g.isRed(seat, selected[0])
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			mask := 0
			for _, target := range targets {
				g.Players[target].Chained = true
				mask |= 1 << target
			}
			g.Players[seat].mark("oe-xuehen-targets", mask)
			g.askPrompt(promptSpec{Key: oeXuehen + "-damage", Name: "雪恨", Seat: seat, Source: seat,
				Text: "选择其中一名角色，对其造成1点火焰伤害", Eligible: targets, MinTargets: 1, MaxTargets: 1})
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			m.Targets = nil
			for _, target := range info.EligibleTargets {
				if !g.sameTeam(t.seat, target) && len(m.Targets) < info.Targets {
					m.Targets = append(m.Targets, target)
				}
			}
			if len(m.Targets) == 0 {
				return 0, false
			}
			return 5*float64(len(m.Targets)) - float64(aiCardValue(selected[0])), true
		},
	})
	registerPrompt(oeXuehen+"-damage", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) == 1 && g.alive(a.Targets[0]) {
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
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Source < 0 || step.Damage <= 0 || !g.alive(step.Source) {
			return nil
		}
		p := &g.Players[step.Source]
		if g.Turn == step.Source {
			if p.Counters["oe-wuji-turn"] != g.TurnNumber+1 {
				p.mark("oe-wuji-turn", g.TurnNumber+1)
				p.mark("oe-wuji-damage", 0)
			}
			p.mark("oe-wuji-damage", p.Counters["oe-wuji-damage"]+step.Damage)
		}
		if step.Declared == "fire" && oeHuxiaoActive(g, step.Source) {
			if p.Counters["oe-huxiao-turn"] != g.TurnNumber+1 {
				p.mark("oe-huxiao-turn", g.TurnNumber+1)
				p.mark("oe-huxiao-targets", 0)
			}
			if g.alive(step.Target) {
				g.draw(step.Target, 1)
			}
			p.mark("oe-huxiao-targets", p.Counters["oe-huxiao-targets"]|(1<<step.Target))
			g.record("「虎啸」：受伤角色摸一张牌，本回合对其用牌无次数限制")
		}
		return nil
	})
	packOnUnlimitedSlash(func(g *room, seat int) bool {
		return oeHuxiaoActive(g, seat) && g.Players[seat].Counters["oe-huxiao-turn"] == g.TurnNumber+1 && g.Players[seat].Counters["oe-huxiao-targets"] != 0
	})
	packOnTargetBlocked(func(g *room, seat int, played card, other int) bool {
		if !isSlashKind(played.Kind) || !oeHuxiaoActive(g, seat) || g.Players[seat].Counters["oe-huxiao-turn"] != g.TurnNumber+1 || oeNormalSlashAvailable(g, seat) {
			return false
		}
		mask := g.Players[seat].Counters["oe-huxiao-targets"]
		return mask != 0 && mask&(1<<other) == 0
	})
	packOn("end", oeWuji, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.hasSkill(seat, oeWuji) || slices.Contains(p.LimitedSkills, oeWuji) || p.Counters["oe-wuji-turn"] != g.TurnNumber+1 || p.Counters["oe-wuji-damage"] < 3 {
			return nil
		}
		return []promptSpec{{Key: oeWuji, Name: "武继", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt(oeWuji, promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		if slices.Contains(p.LimitedSkills, oeWuji) {
			return
		}
		p.LimitedSkills = append(p.LimitedSkills, oeWuji)
		p.MaxHP++
		g.heal(a.Seat, 1)
		g.announceSkill(a.Seat, oeWuji)
		g.record(g.battleLogName(a.Seat) + " 觉醒「武继」，失去「虎啸」")
		if c, ok := oeFindCard(g, "blade"); ok {
			g.receiveCards(a.Seat, c)
			g.record(g.battleLogName(a.Seat) + " 获得【青龙偃月刀】")
		}
	}})
}

func oeSyncBaobian(g *room, seat int) {
	p := &g.Players[seat]
	if p.Role != "ol_116" && !g.hasSkill(seat, oeBaobian) {
		return
	}
	grants := []struct {
		id   string
		want bool
	}{{"tiaoxin", p.HP <= 3}, {"paoxiao", p.HP <= 2}, {"shensu", p.HP == 1}}
	for _, grant := range grants {
		index := slices.Index(p.AcquiredSkills, grant.id)
		if grant.want && index < 0 {
			p.AcquiredSkills = append(p.AcquiredSkills, grant.id)
			g.announceSkill(seat, oeBaobian)
			g.record(fmt.Sprintf("%s 的「豹变」使其视为拥有「%s」", g.battleLogName(seat), skillCatalog[grant.id].Name))
		} else if !grant.want && index >= 0 {
			p.AcquiredSkills = slices.Delete(p.AcquiredSkills, index, index+1)
		}
	}
}

func oeRegisterXiahouBa() {
	packOnDamagePoint(func(g *room, step pendingState, _ int, fresh bool) bool {
		if fresh {
			oeSyncBaobian(g, step.Target)
			if step.Source >= 0 {
				oeSyncBaobian(g, step.Source)
			}
		}
		return false
	})
	packOnHeal(func(g *room, seat int) { oeSyncBaobian(g, seat) })
	packOnHPLoss(func(g *room, seat int, _ int) { oeSyncBaobian(g, seat) })
	packOnTurnReset(func(g *room, seat int) { oeSyncBaobian(g, seat) })
}

func oeStars(p *player) []card {
	var stars []card
	for _, c := range p.Fields {
		if c.ConvertedBy == oeXingwu {
			stars = append(stars, c)
		}
	}
	return stars
}

func oeSyncLuoyan(g *room, seat int) {
	p := &g.Players[seat]
	if p.Role != "ol_117" && !g.hasSkill(seat, oeLuoyan) {
		return
	}
	want := len(oeStars(p)) > 0
	for _, id := range []string{"tianxiang", "liuli"} {
		index := slices.Index(p.AcquiredSkills, id)
		if want && index < 0 {
			p.AcquiredSkills = append(p.AcquiredSkills, id)
		} else if !want && index >= 0 {
			p.AcquiredSkills = slices.Delete(p.AcquiredSkills, index, index+1)
		}
	}
}

func oeRegisterDoubleQiao() {
	packOn("discard", oeXingwu, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, oeXingwu) || len(g.Players[seat].handAndGear()) == 0 {
			return nil
		}
		return []promptSpec{{Key: oeXingwu, Name: "星舞", Seat: seat, Source: seat,
			Text: "可将一张牌置为星舞牌", Equipment: true, MinCards: 1, MaxCards: 1, Skip: true}}
	})
	registerPrompt(oeXingwu, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !g.removeAreaCard(a.Seat, a.Cards[0]) {
				return
			}
			c := a.Cards[0].physical()
			c.ConvertedBy = oeXingwu
			g.Players[a.Seat].Fields = append(g.Players[a.Seat].Fields, c)
			g.onCardLost(a.Seat, a.Cards[0])
			oeSyncLuoyan(g, a.Seat)
			p := &g.Players[a.Seat]
			targets := g.livingTargets(func(i int) bool { return i != a.Seat })
			if len(targets) == 0 {
				return
			}
			spec := promptSpec{Key: oeXingwu + "-release", Name: "星舞", Seat: a.Seat, Source: a.Seat,
				Text:     "可移去三张星舞牌，或翻面并弃置两张手牌，弃置一名其他角色全部装备并造成伤害",
				Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true,
				OptionCards: make(map[string]int)}
			if len(oeStars(p)) >= 3 {
				spec.Options = append(spec.Options, "移去三张星舞牌")
				spec.OptionCards["移去三张星舞牌"] = 0
			}
			if len(p.Hand) >= 2 {
				spec.Options = append(spec.Options, "翻面并弃置两张手牌")
				spec.OptionCards["翻面并弃置两张手牌"] = 2
				spec.MaxCards = 2
			}
			if len(spec.Options) > 0 {
				g.askPrompt(spec)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: oeLowest(g.Players[s.Seat].handAndGear(), 1, nil)}.base(s), true
		},
	})
	registerPrompt(oeXingwu+"-release", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 {
				return
			}
			p := &g.Players[a.Seat]
			if a.Option == "移去三张星舞牌" {
				left := 3
				p.Fields = slices.DeleteFunc(p.Fields, func(c card) bool {
					if left > 0 && c.ConvertedBy == oeXingwu {
						left--
						g.discardPublic(c)
						return true
					}
					return false
				})
			} else if a.Option == "翻面并弃置两张手牌" && len(a.Cards) == 2 {
				g.flip(a.Seat)
				g.takeSkillCards(a.Seat, a.Cards)
			} else {
				return
			}
			oeSyncLuoyan(g, a.Seat)
			target := a.Targets[0]
			oeDiscardEquipment(g, a.Seat, target)
			amount := 1
			if role := g.effectiveRole(target); role != nil && role.Gender == "male" {
				amount = 2
			}
			g.damage(a.Seat, target, amount, "skill")
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(s)
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) {
					continue
				}
				option := ""
				if slices.Contains(s.Options, "移去三张星舞牌") {
					option = "移去三张星舞牌"
				} else if slices.Contains(s.Options, "翻面并弃置两张手牌") && g.Players[s.Seat].HP > 1 {
					option = "翻面并弃置两张手牌"
					a.Cards = oeLowest(g.Players[s.Seat].Hand, 2, nil)
				}
				if option != "" {
					a.Declined, a.Option, a.Targets = false, option, []int{target}
				}
				break
			}
			return a, true
		},
	})
	packOnTurnReset(func(g *room, seat int) { oeSyncLuoyan(g, seat) })
}

/* ---------- 诸葛恪 ---------- */

func oeAocaiKind(g *room, seat int) string {
	if g.Turn == seat || !g.Pending || g.PendingTarget != seat {
		return ""
	}
	switch g.PendingKind {
	case "strike", "archery":
		return "jink"
	case "savage", "duel", "luanwu", "tiaoxin", "collateral", "blade":
		return "slash"
	case "dying":
		if g.PendingAim == seat {
			return "peach"
		}
	}
	return ""
}

func oeRestoreTop(g *room, revealed []card) {
	for i := len(revealed) - 1; i >= 0; i-- {
		g.Deck = append(g.Deck, revealed[i])
	}
}

func oeRegisterZhugeKe() {
	registerPackSkill(oeAocai, packSkill{
		Keep: true, Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			kind := oeAocaiKind(g, seat)
			if !g.hasSkill(seat, oeAocai) || kind == "" || len(g.Deck)+len(g.Discard) == 0 {
				return nil
			}
			a := actionFor(oeAocai, kind, 0, "")
			if g.PendingKind == "luanwu" {
				a.Aim, a.EligibleTargets = "eligible", g.chaosTargets(seat)
				if len(a.EligibleTargets) == 0 {
					return nil
				}
			}
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, _ []card, _ []int) error {
			kind := oeAocaiKind(g, seat)
			if kind == "" || kind != info.Choice {
				return promptError("当前不需要使用该基本牌")
			}
			original := g.currentSpec()
			g.Pending = false
			g.PendingQueue = append([]pendingState{original}, g.PendingQueue...)
			count := 2
			if len(g.Players[seat].Hand) == 0 {
				count = 4
			}
			var revealed []card
			for range count {
				c, ok := g.takeTop()
				if !ok {
					break
				}
				revealed = append(revealed, c)
			}
			allowed := skillCardIDs(revealed, func(c card) bool {
				switch kind {
				case "slash":
					return isSlashKind(c.Kind)
				case "peach":
					return c.Kind == "peach" || c.Kind == "analeptic"
				default:
					return c.Kind == kind
				}
			})
			if len(allowed) == 0 {
				oeRestoreTop(g, revealed)
				g.PendingQueue = g.PendingQueue[1:]
				g.setPending(original)
				return nil
			}
			g.askPrompt(promptSpec{Key: oeAocai + "-pick", Name: "傲才", Seat: seat, Source: seat,
				Text: "观看牌堆顶牌，可使用或打出其中一张需要的基本牌", CardKind: kind,
				Pool: revealed, AllowedCards: allowed, MinCards: 1, MaxCards: 1, Skip: true})
			g.Prompt.CardID = action.Target
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) {
			for _, c := range g.Players[t.seat].Hand {
				if g.canPlay(t.seat, c) {
					return 0, false
				}
			}
			return 6, true
		},
	})
	registerPrompt(oeAocai+"-pick", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			resume, ok := oeRemoveResume(g, func(step pendingState) bool {
				return step.Kind != "skill-prompt" && step.Target == a.Seat
			})
			if !ok {
				return
			}
			if a.Declined || len(a.Cards) != 1 {
				oeRestoreTop(g, a.Pool)
				g.PendingQueue = append([]pendingState{resume}, g.PendingQueue...)
				return
			}
			used := a.Cards[0]
			rest := slices.DeleteFunc(slices.Clone(a.Pool), func(c card) bool { return c.ID == used.ID })
			oeRestoreTop(g, rest)
			g.setPending(resume)
			used.ConvertedBy = oeAocai
			g.discardPublic(used)
			m := move{Action: "play", Target: a.CardID}
			_ = g.resolveDeclaredResponse(a.Seat, m, used)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if len(s.AllowedCards) == 0 {
				return promptAnswer{Declined: true}.base(s), true
			}
			for _, c := range s.Pool {
				if slices.Contains(s.AllowedCards, c.ID) {
					return promptAnswer{Cards: []card{c}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})

	registerPackSkill(oeDuwu, packSkill{
		Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, oeDuwu) || p.Counters["oe-duwu-disabled"] == g.TurnNumber+1 {
				return nil
			}
			var actions []skillAction
			for target := range g.seatCount() {
				if target == seat || !g.alive(target) || g.distance(seat, target) > g.attackRange(seat) {
					continue
				}
				cost := g.Players[target].HP
				if cost <= 0 || len(p.handAndGear()) < cost {
					continue
				}
				a := actionFor(oeDuwu, strconv.Itoa(target), cost, "eligible")
				a.Equipment, a.EligibleTargets = true, []int{target}
				actions = append(actions, a)
			}
			return actions
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			target, _ := strconv.Atoi(info.Choice)
			return g.alive(target) && len(selected) == g.Players[target].HP
		},
		Use: func(g *room, seat int, _ move, info skillAction, _ []card, targets []int) error {
			target := targets[0]
			if strconv.Itoa(target) != info.Choice {
				return promptError("黩武目标与费用不一致")
			}
			g.Players[seat].mark("oe-duwu-target", target+1)
			g.Players[seat].mark("oe-duwu-active", g.TurnNumber+1)
			g.damage(seat, target, 1, "skill")
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, selected []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			cost := 0.0
			for _, c := range selected {
				cost += float64(aiCardValue(c))
			}
			score := t.attackValue(m.Target, 1) - .3*cost
			return score, score > 1
		},
	})
	packOnDying(func(g *room, source, target int) []pendingState {
		if source >= 0 && g.hasSkill(source, oeDuwu) && g.Players[source].Counters["oe-duwu-active"] == g.TurnNumber+1 && g.Players[source].Counters["oe-duwu-target"] == target+1 {
			g.Players[source].mark("oe-duwu-dying", target+1)
		}
		return nil
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Source < 0 || !g.alive(step.Source) {
			return nil
		}
		p := &g.Players[step.Source]
		if p.Counters["oe-duwu-active"] == g.TurnNumber+1 && p.Counters["oe-duwu-target"] == step.Target+1 {
			delete(p.Counters, "oe-duwu-active")
			delete(p.Counters, "oe-duwu-target")
		}
		if p.Counters["oe-duwu-dying"] != step.Target+1 {
			return nil
		}
		delete(p.Counters, "oe-duwu-dying")
		if g.alive(step.Target) {
			return []promptSpec{{Key: oeDuwu + "-backfire", Name: "黩武", Seat: step.Source, Source: step.Source, Automatic: true}}
		}
		return nil
	})
	registerPrompt(oeDuwu+"-backfire", promptHandler{Resolve: func(g *room, a promptAnswer) {
		g.Players[a.Seat].mark("oe-duwu-disabled", g.TurnNumber+1)
		g.loseHP(a.Seat, 1)
	}})
	packOnCardUsed(func(g *room, seat int, _ card) {
		delete(g.Players[seat].Counters, "oe-duwu-active")
		delete(g.Players[seat].Counters, "oe-duwu-target")
	})
}

/* ---------- 乐进 / 曹昂 / 张星彩 ---------- */

func oeRegisterYueJin() {
	packOn("end", oeXiaoguo, func(g *room, turnSeat int) []promptSpec {
		var specs []promptSpec
		for owner := range g.seatCount() {
			if owner == turnSeat || !g.alive(owner) || !g.hasSkill(owner, oeXiaoguo) {
				continue
			}
			ids := skillCardIDs(g.Players[owner].Hand, func(c card) bool { return isBasic(c.Kind) })
			if len(ids) > 0 {
				specs = append(specs, promptSpec{Key: oeXiaoguo, Name: "骁果", Seat: owner, Source: owner, Aim: turnSeat,
					Text:         "可弃置一张基本牌，令当前角色弃置一张装备牌（你摸一张牌）或受到你造成的1点伤害",
					AllowedCards: ids, MinCards: 1, MaxCards: 1, Skip: true})
			}
		}
		return specs
	})
	registerPrompt(oeXiaoguo, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !isBasic(a.Cards[0].Kind) || !g.alive(a.Aim) {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.announceSkill(a.Seat, oeXiaoguo)
			ids := skillCardIDs(g.Players[a.Aim].handAndGear(), func(c card) bool { return isEquipKind(c.Kind) })
			spec := promptSpec{Key: oeXiaoguo + "-choice", Name: "骁果", Seat: a.Aim, Source: a.Seat, Aim: a.Seat,
				Options: []string{"受到1点伤害"}, OptionCards: map[string]int{"受到1点伤害": 0}}
			if len(ids) > 0 {
				spec.Options = append([]string{"弃置一张装备牌"}, spec.Options...)
				spec.OptionCards["弃置一张装备牌"] = 1
				spec.AllowedCards, spec.Equipment, spec.MinCards, spec.MaxCards = ids, true, 1, 1
			}
			g.askPrompt(spec)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if g.sameTeam(s.Seat, s.Aim) {
				return promptAnswer{Declined: true}.base(s), true
			}
			return oeAIAccept(g, s), true
		},
	})
	registerPrompt(oeXiaoguo+"-choice", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Option == "弃置一张装备牌" && len(a.Cards) == 1 && isEquipKind(a.Cards[0].Kind) {
				g.takeSkillCards(a.Seat, a.Cards)
				if g.alive(a.Aim) {
					g.draw(a.Aim, 1)
				}
			} else if g.alive(a.Aim) {
				g.damage(a.Aim, a.Seat, 1, "skill")
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if slices.Contains(s.Options, "弃置一张装备牌") {
				a := oeAIAccept(g, s)
				a.Option = "弃置一张装备牌"
				return a, true
			}
			return promptAnswer{Option: "受到1点伤害"}.base(s), true
		},
	})
}

func oeRegisterCaoAng() {
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if used == nil {
			return nil
		}
		var specs []promptSpec
		for owner := range g.seatCount() {
			if g.alive(owner) && g.hasSkill(owner, oeKangkai) && g.distance(owner, target) <= 1 {
				specs = append(specs, promptSpec{Key: oeKangkai, Name: "慷忾", Seat: owner, Source: owner, Aim: target,
					Text: "可摸一张牌，然后展示并交给目标一张牌", Skip: true})
			}
		}
		return specs
	})
	registerPrompt(oeKangkai, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			g.announceSkill(a.Seat, oeKangkai)
			g.draw(a.Seat, 1)
			if len(g.Players[a.Seat].handAndGear()) == 0 {
				return
			}
			g.askPrompt(promptSpec{Key: oeKangkai + "-give", Name: "慷忾", Seat: a.Seat, Source: a.Seat, Aim: a.Aim,
				Text: "展示并交给目标一张牌", Equipment: true, MinCards: 1, MaxCards: 1})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			accept := g.sameTeam(s.Seat, s.Aim) || s.Seat == s.Aim
			return promptAnswer{Declined: !accept}.base(s), true
		},
	})
	registerPrompt(oeKangkai+"-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != 1 || !g.alive(a.Aim) {
				return
			}
			c := a.Cards[0]
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Aim, Card: c.Kind, Skill: oeKangkai}, c)
			if a.Seat == a.Aim {
				return
			}
			if !oeMoveCard(g, a.Seat, a.Aim, c) {
				return
			}
			if isEquipKind(c.Kind) {
				g.askPrompt(promptSpec{Key: oeKangkai + "-equip", Name: "慷忾", Seat: a.Aim, Source: a.Seat, Aim: a.Aim,
					Text: "可使用获得的装备牌", CardID: c.ID, Options: []string{"使用"}, Skip: true})
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: oeLowest(g.Players[s.Seat].handAndGear(), 1, nil)}.base(s), true
		},
	})
	registerPrompt(oeKangkai+"-equip", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			p := &g.Players[a.Seat]
			index := slices.IndexFunc(p.Hand, func(c card) bool { return c.ID == a.CardID && isEquipKind(c.Kind) })
			if index >= 0 {
				c := p.Hand[index]
				p.Hand = slices.Delete(p.Hand, index, index+1)
				g.equipCard(a.Seat, c)
				g.onCardLost(a.Seat, c)
				g.afterHandLost(a.Seat)
			}
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: "使用"}.base(s), true
		},
	})
}

func oeRegisterZhangXingcai() {
	packOnDiscard(func(g *room, seat int, cards []card) {
		if !slices.ContainsFunc(cards, func(c card) bool { return isBasic(c.Kind) }) {
			return
		}
		for owner := range g.seatCount() {
			if owner == seat || g.Turn == owner || !g.alive(owner) || !g.hasSkill(owner, oeShenxian) || packTurnMark(g, owner, "oe-shenxian-used") {
				continue
			}
			packMarkTurn(g, owner, "oe-shenxian-used")
			g.queuePrompt(promptSpec{Key: oeShenxian, Name: "甚贤", Seat: owner, Source: owner,
				Text: "其他角色因弃置失去基本牌，可摸一张牌", Skip: true})
		}
	})
	registerPrompt(oeShenxian, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				g.draw(a.Seat, 1)
			}
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
	registerPackSkill(oeQiangwu, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if g.hasSkill(seat, oeQiangwu) && len(g.Deck)+len(g.Discard) > 0 {
				return []skillAction{actionFor(oeQiangwu, "", 0, "")}
			}
			return nil
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, _ []int) error {
			judged, ok := g.judge(seat, "none")
			if !ok {
				return nil
			}
			g.finishJudge(seat, judged)
			p := &g.Players[seat]
			p.mark("oe-qiangwu-turn", g.TurnNumber+1)
			p.mark("oe-qiangwu-rank", judged.rank())
			g.record(fmt.Sprintf("「枪舞」判定点数为%s", rankName(judged.rank())))
			return nil
		},
		Score: func(_ *room, _ aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) { return 3, true },
	})
	packOnCardNoRange(func(g *room, seat int, c card) bool {
		p := &g.Players[seat]
		return isSlashKind(c.Kind) && p.Counters["oe-qiangwu-turn"] == g.TurnNumber+1 && c.rank() < p.Counters["oe-qiangwu-rank"]
	})
	packOnUnlimitedSlash(func(g *room, seat int) bool {
		return g.Players[seat].Counters["oe-qiangwu-turn"] == g.TurnNumber+1
	})
	packOnTargetBlocked(func(g *room, seat int, played card, other int) bool {
		p := &g.Players[seat]
		return isSlashKind(played.Kind) && p.Counters["oe-qiangwu-turn"] == g.TurnNumber+1 &&
			!oeNormalSlashAvailable(g, seat) && played.rank() <= p.Counters["oe-qiangwu-rank"]
	})
}

/* ---------- 祖茂 / 潘凤 / 马良 ---------- */

func oeYinbingCards(p *player) []card {
	var cards []card
	for _, c := range p.Fields {
		if c.ConvertedBy == oeYinbing {
			cards = append(cards, c)
		}
	}
	return cards
}

func oeRegisterZuMao() {
	packOn("end", oeYinbing, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, oeYinbing) {
			return nil
		}
		ids := skillCardIDs(g.Players[seat].handAndGear(), func(c card) bool { return !isBasic(c.Kind) })
		if len(ids) == 0 {
			return nil
		}
		return []promptSpec{{Key: oeYinbing, Name: "引兵", Seat: seat, Source: seat,
			Text: "可将任意张非基本牌置为引兵牌", Equipment: true, AllowedCards: ids,
			MinCards: 1, MaxCards: len(ids), Skip: true}}
	})
	registerPrompt(oeYinbing, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			for _, c := range a.Cards {
				if g.removeAreaCard(a.Seat, c) {
					stored := c.physical()
					stored.ConvertedBy = oeYinbing
					g.Players[a.Seat].Fields = append(g.Players[a.Seat].Fields, stored)
					g.onCardLost(a.Seat, c)
				}
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: oeLowest(g.Players[s.Seat].handAndGear(), min(2, len(s.AllowedCards)), s.AllowedCards)}.base(s), true
		},
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if !g.alive(step.Target) || !g.hasSkill(step.Target, oeYinbing) || step.Damage <= 0 ||
			!(step.Declared == "strike" || step.Declared == "duel") {
			return nil
		}
		p := &g.Players[step.Target]
		cards := oeYinbingCards(p)
		if len(cards) == 0 {
			return nil
		}
		c := cards[0]
		p.Fields = slices.DeleteFunc(p.Fields, func(field card) bool { return field.ID == c.ID })
		g.discardPublic(c)
		return nil
	})
	packOn("prepare", oeJuedi, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, oeJuedi) {
			return nil
		}
		p := &g.Players[seat]
		spec := promptSpec{Key: oeJuedi, Name: "绝地", Seat: seat, Source: seat,
			Options: []string{"移去引兵牌并将手牌摸至体力上限"}, OptionTargets: map[string]int{"移去引兵牌并将手牌摸至体力上限": 0}}
		if len(oeYinbingCards(p)) > 0 {
			targets := g.livingTargets(func(i int) bool { return i != seat && g.Players[i].HP <= p.HP })
			if len(targets) > 0 {
				spec.Options = append(spec.Options, "交出引兵牌并回复摸牌")
				spec.OptionTargets["交出引兵牌并回复摸牌"] = 1
				spec.Eligible, spec.MinTargets, spec.MaxTargets = targets, 0, 1
			}
		}
		return []promptSpec{spec}
	})
	registerPrompt(oeJuedi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			cards := oeYinbingCards(p)
			p.Fields = slices.DeleteFunc(p.Fields, func(c card) bool { return c.ConvertedBy == oeYinbing })
			if a.Option == "交出引兵牌并回复摸牌" && len(a.Targets) == 1 && len(cards) > 0 {
				for _, c := range cards {
					g.receiveCards(a.Targets[0], c)
				}
				g.heal(a.Seat, 1)
				g.draw(a.Seat, len(cards))
				return
			}
			for _, c := range cards {
				g.discardPublic(c)
			}
			if count := p.MaxHP - len(p.Hand); count > 0 {
				g.draw(a.Seat, count)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			p := &g.Players[s.Seat]
			if len(p.Hand) < p.MaxHP || !slices.Contains(s.Options, "交出引兵牌并回复摸牌") {
				return promptAnswer{Option: "移去引兵牌并将手牌摸至体力上限"}.base(s), true
			}
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) {
					return promptAnswer{Option: "交出引兵牌并回复摸牌", Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Option: "移去引兵牌并将手牌摸至体力上限"}.base(s), true
		},
	})
}

func oeRegisterPanFeng() {
	packOnCardNoRange(func(g *room, seat int, c card) bool {
		return c.ConvertedBy == oeKuangfu && g.hasSkill(seat, oeKuangfu)
	})
	registerPackSkill(oeKuangfu, packSkill{
		Once: true, Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, oeKuangfu) || !g.canStrike(seat) {
				return nil
			}
			var ids []int
			for target := range g.seatCount() {
				if g.alive(target) {
					ids = append(ids, skillCardIDs(g.Players[target].equipment(), func(card) bool { return true })...)
				}
			}
			used := card{Kind: "slash", ConvertedBy: oeKuangfu}
			targets := g.livingTargets(func(i int) bool {
				if i == seat {
					return false
				}
				resolved, err := g.cardTarget(seat, used, i)
				return err == nil && resolved == i
			})
			if len(ids) == 0 || len(targets) == 0 {
				return nil
			}
			a := actionFor(oeKuangfu, "", 1, "eligible")
			a.Equipment, a.AllowedCards, a.EligibleTargets = true, ids, targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, _ skillAction, selected []card, targets []int) error {
			c := selected[0]
			owner := -1
			for i := range g.seatCount() {
				if slices.ContainsFunc(g.Players[i].equipment(), func(gear card) bool { return gear.ID == c.ID }) {
					owner = i
					break
				}
			}
			if owner < 0 {
				return promptError("所选装备已不在装备区")
			}
			g.takeSlot(owner, c)
			g.discardCards(seat, owner, c)
			g.onCardLost(owner, c)
			g.noteDiscarded(owner, c)
			p := &g.Players[seat]
			p.mark("oe-kuangfu-owner", owner+1)
			p.mark("oe-kuangfu-hit", 0)
			after := promptSpec{Key: oeKuangfu + "-finish", Name: "狂斧", Seat: seat, Source: seat, Automatic: true}
			g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-prompt", SkillPrompt: &after})
			used := card{Kind: "slash", ConvertedBy: oeKuangfu}
			action.Target, action.Targets = targets[0], nil
			return g.playEffectiveCard(seat, action, used, nil)
		},
		Score: func(g *room, t aiTactics, _ skillAction, selected []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			used := card{Kind: "slash", ConvertedBy: oeKuangfu}
			return t.slashValue(&used, m.Target, 1) + float64(aiCardValue(selected[0]))/3, true
		},
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Source >= 0 && step.Damage > 0 && (step.Card != nil && step.Card.ConvertedBy == oeKuangfu ||
			step.DamageCard != nil && step.DamageCard.ConvertedBy == oeKuangfu) {
			g.Players[step.Source].mark("oe-kuangfu-hit", 1)
		}
		return nil
	})
	registerPrompt(oeKuangfu+"-finish", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		owner := p.Counters["oe-kuangfu-owner"] - 1
		hit := p.Counters["oe-kuangfu-hit"] == 1
		delete(p.Counters, "oe-kuangfu-owner")
		delete(p.Counters, "oe-kuangfu-hit")
		switch {
		case owner == a.Seat && hit:
			g.draw(a.Seat, 2)
		case owner >= 0 && owner != a.Seat && !hit && len(p.Hand) > 0:
			count := min(2, len(p.Hand))
			g.askPrompt(promptSpec{Key: oeKuangfu + "-penalty", Name: "狂斧", Seat: a.Seat, Source: a.Seat,
				Text: "狂斧未造成伤害，弃置两张手牌（不足则全弃）", MinCards: count, MaxCards: count})
		}
	}})
	registerPrompt(oeKuangfu+"-penalty", promptHandler{
		Resolve: func(g *room, a promptAnswer) { g.takeSkillCards(a.Seat, a.Cards) },
		AI:      func(g *room, s promptSpec) (promptAnswer, bool) { return oeAIAccept(g, s), true },
	})
}

func oeRegisterMaLiang() {
	packOnGain(func(g *room, seat int, cards []card) {
		if !g.alive(seat) || !g.hasSkill(seat, oeZishu) || len(cards) == 0 || g.TurnNumber == 0 {
			return
		}
		p := &g.Players[seat]
		if g.Turn != seat {
			for _, c := range cards {
				if !slices.Contains(p.GainedThisTurn, c.ID) {
					p.GainedThisTurn = append(p.GainedThisTurn, c.ID)
				}
			}
			return
		}
		if p.Counters["oe-zishu-drawing"] == 0 {
			p.mark("oe-zishu-drawing", 1)
			g.announceSkill(seat, oeZishu)
			g.draw(seat, 1)
			delete(p.Counters, "oe-zishu-drawing")
		}
	})
	packOn("turn-end", oeZishu, func(g *room, turnSeat int) []promptSpec {
		var specs []promptSpec
		for seat := range g.seatCount() {
			if seat != turnSeat && g.alive(seat) && g.hasSkill(seat, oeZishu) && len(g.Players[seat].GainedThisTurn) > 0 {
				specs = append(specs, promptSpec{Key: oeZishu + "-discard", Name: "自书", Seat: seat, Source: seat, Automatic: true})
			}
		}
		return specs
	})
	registerPrompt(oeZishu+"-discard", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		ids := slices.Clone(p.GainedThisTurn)
		p.GainedThisTurn = nil
		cards := slices.DeleteFunc(slices.Clone(p.Hand), func(c card) bool { return !slices.Contains(ids, c.ID) })
		if len(cards) > 0 {
			g.takeSkillCards(a.Seat, cards)
		}
	}})
	packOnCardUsed(func(g *room, seat int, c card) {
		if g.Turn != seat || !g.hasSkill(seat, oeYingyuan) {
			return
		}
		typeOf := cardType(c.Kind)
		if packTurnMark(g, seat, "oe-yingyuan:"+typeOf) {
			return
		}
		found := slices.ContainsFunc(g.Deck, func(deck card) bool { return cardType(deck.Kind) == typeOf })
		targets := g.livingTargets(func(i int) bool { return i != seat })
		if found && len(targets) > 0 {
			g.queuePrompt(promptSpec{Key: oeYingyuan, Name: "应援", Seat: seat, Source: seat, CardKind: typeOf,
				Text: "可令一名其他角色获得牌堆中一张同类型牌", Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true})
		}
	})
	registerPrompt(oeYingyuan, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || packMarkTurn(g, a.Seat, "oe-yingyuan:"+a.CardKind) {
				return
			}
			for i := len(g.Deck) - 1; i >= 0; i-- {
				if cardType(g.Deck[i].Kind) == a.CardKind {
					c := g.Deck[i]
					g.Deck = slices.Delete(g.Deck, i, i+1)
					g.receiveCards(a.Targets[0], c)
					g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Targets[0], Card: c.Kind, Skill: oeYingyuan})
					return
				}
			}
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
}

/* ---------- 诸葛诞 / 何太后 ---------- */

func oeRegisterZhugeDan() {
	packOnDeathCleanup(func(g *room, target int) {
		for seat := range g.seatCount() {
			if seat == target || !g.alive(seat) || !g.hasSkill(seat, oeGongao) {
				continue
			}
			p := &g.Players[seat]
			p.MaxHP++
			g.announceSkill(seat, oeGongao)
			g.heal(seat, 1)
			if g.hasSkill(seat, oeWeizhong) {
				g.announceSkill(seat, oeWeizhong)
				g.draw(seat, 1)
			}
		}
	})
	packOnAwaken(func(g *room, seat int) {
		p := &g.Players[seat]
		alive := len(g.livingTargets(func(int) bool { return true }))
		if !g.hasSkill(seat, oeJuyi) || slices.Contains(p.LimitedSkills, oeJuyi) || p.MaxHP <= alive {
			return
		}
		p.LimitedSkills = append(p.LimitedSkills, oeJuyi)
		g.announceSkill(seat, oeJuyi)
		g.draw(seat, p.MaxHP)
		p.AcquiredSkills = append(p.AcquiredSkills, oeBenghuai, oeWeizhong)
		g.record(g.battleLogName(seat) + " 觉醒「举义」，获得「崩坏」和「威重」")
	})
	packOn("end", oeBenghuai, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.hasSkill(seat, oeBenghuai) {
			return nil
		}
		lower := false
		for other := range g.seatCount() {
			if other != seat && g.alive(other) && g.Players[other].HP < p.HP {
				lower = true
				break
			}
		}
		if !lower {
			return nil
		}
		return []promptSpec{{Key: oeBenghuai, Name: "崩坏", Seat: seat, Source: seat,
			Options: []string{"失去1点体力", "减少1点体力上限"}}}
	})
	registerPrompt(oeBenghuai, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			if a.Option == "减少1点体力上限" {
				p.MaxHP--
				p.HP = min(p.HP, p.MaxHP)
				if p.MaxHP <= 0 {
					g.eliminate(-1, a.Seat)
					return
				}
				if g.hasSkill(a.Seat, oeWeizhong) {
					g.announceSkill(a.Seat, oeWeizhong)
					g.draw(a.Seat, 1)
				}
			} else {
				g.loseHP(a.Seat, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if g.Players[s.Seat].HP <= 1 {
				return promptAnswer{Option: "减少1点体力上限"}.base(s), true
			}
			return promptAnswer{Option: "失去1点体力"}.base(s), true
		},
	})
}

func oeRegisterHeTaihou() {
	packOnDeath(func(g *room, killer, target int) bool {
		for owner := range g.seatCount() {
			if !g.alive(owner) || !g.hasSkill(owner, oeQiluan) {
				continue
			}
			p := &g.Players[owner]
			if p.Counters["oe-qiluan-turn"] != g.TurnNumber {
				p.mark("oe-qiluan-turn", g.TurnNumber)
				p.mark("oe-qiluan-deaths", 0)
				p.mark("oe-qiluan-kills", 0)
			}
			p.mark("oe-qiluan-deaths", p.Counters["oe-qiluan-deaths"]+1)
			if killer == owner {
				p.mark("oe-qiluan-kills", p.Counters["oe-qiluan-kills"]+1)
			}
		}
		return false
	})
	packOn("turn-end", oeQiluan, func(g *room, _ int) []promptSpec {
		var specs []promptSpec
		for owner := range g.seatCount() {
			p := &g.Players[owner]
			if !g.alive(owner) || !g.hasSkill(owner, oeQiluan) || p.Counters["oe-qiluan-turn"] != g.TurnNumber {
				continue
			}
			amount := p.Counters["oe-qiluan-deaths"] + 2*p.Counters["oe-qiluan-kills"]
			if amount > 0 {
				specs = append(specs, promptSpec{Key: oeQiluan, Name: "戚乱", Seat: owner, Source: owner,
					Amount: amount, Text: fmt.Sprintf("本回合有角色死亡，可摸%d张牌", amount), Skip: true})
			}
		}
		return specs
	})
	registerPrompt(oeQiluan, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && a.Amount > 0 {
				g.announceSkill(a.Seat, oeQiluan)
				g.draw(a.Seat, a.Amount)
			}
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
	packOn("play-start", oeZhendu, func(g *room, turnSeat int) []promptSpec {
		var specs []promptSpec
		for owner := range g.seatCount() {
			if g.alive(owner) && g.hasSkill(owner, oeZhendu) && len(g.Players[owner].Hand) > 0 {
				specs = append(specs, promptSpec{Key: oeZhendu, Name: "鸩毒", Seat: owner, Source: owner, Aim: turnSeat,
					Text:     "可弃置一张手牌，令当前角色视为使用酒；若其不是你，你对其造成1点伤害",
					MinCards: 1, MaxCards: 1, Skip: true})
			}
		}
		return specs
	})
	registerPrompt(oeZhendu, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !g.alive(a.Aim) {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.announceSkill(a.Seat, oeZhendu)
			target := &g.Players[a.Aim]
			target.Drunk = true
			target.mark("used:analeptic", g.TurnNumber+1)
			g.recordCombat(combatEvent{Source: a.Aim, Target: a.Aim, Card: "analeptic", Skill: oeZhendu})
			if a.Aim != a.Seat {
				g.damage(a.Seat, a.Aim, 1, "skill")
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			accept := s.Seat == s.Aim && g.canStrike(s.Seat) || s.Seat != s.Aim && !g.sameTeam(s.Seat, s.Aim)
			if !accept {
				return promptAnswer{Declined: true}.base(s), true
			}
			return promptAnswer{Cards: oeLowest(g.Players[s.Seat].Hand, 1, nil)}.base(s), true
		},
	})
}

/* ---------- 文聘 ---------- */

func oeZhenweiMark(owner, target, useID int) string {
	return fmt.Sprintf("oe-zhenwei:%d:%d:%d", owner, target, useID)
}

func oeZhenweiSpec(g *room, owner, source, target int, used *card, kind, tag string) promptSpec {
	spec := promptSpec{Key: oeZhenwei, Name: "镇卫", Seat: owner, Source: source, Aim: target,
		Tag: tag, CardKind: kind, Text: "可弃置一张牌：摸一张牌并代替成为目标，或令此牌无效并由使用者于回合结束收回",
		Options: []string{"令此牌无效"}, OptionCards: map[string]int{"令此牌无效": 1},
		Equipment: true, MinCards: 1, MaxCards: 1, Skip: true}
	if used != nil {
		spec.CardID = used.UseID
	}
	legal := true
	if used != nil && isSlashKind(used.Kind) {
		legal = !g.slashProhibited(source, owner) && !(g.hasSkill(owner, "kongcheng") && len(g.Players[owner].Hand) == 0)
	} else if used != nil && g.isBlack(source, *used) && g.hasSkill(owner, "weimu") {
		legal = false
	}
	if legal {
		spec.Options = append([]string{"摸牌并代替成为目标"}, spec.Options...)
		spec.OptionCards["摸牌并代替成为目标"] = 1
	}
	return spec
}

func oeExileZhenwei(g *room, source int, used *card) {
	if used == nil {
		return
	}
	var cards []card
	if used.Material != nil {
		cards = append(cards, (*used.Material)...)
	} else if used.ID > 0 {
		cards = append(cards, *used)
	}
	for _, c := range cards {
		physical := c.physical()
		if g.removeDiscard(physical) {
			g.Exiled = append(g.Exiled, exiledCard{Card: physical, Owner: source, By: g.Turn})
		}
	}
}

func oeRegisterWenPin() {
	packOnSlashDivert(func(g *room, source, target int, used *card, damage int) bool {
		if used == nil || used.AffectedSeats == 0 || used.AffectedSeats&(used.AffectedSeats-1) != 0 {
			return false
		}
		for owner := range g.seatCount() {
			if owner == target || owner == source || !g.alive(owner) || !g.hasSkill(owner, oeZhenwei) ||
				g.Players[target].HP >= g.Players[owner].HP || len(g.Players[owner].handAndGear()) == 0 ||
				g.Players[owner].Counters[oeZhenweiMark(owner, target, used.UseID)] == g.TurnNumber+1 {
				continue
			}
			g.Players[owner].mark(oeZhenweiMark(owner, target, used.UseID), g.TurnNumber+1)
			resume := pendingState{Kind: "slash-target", Source: source, Target: target, Card: used, Damage: damage, SlashDrunk: g.LastSlashDrunk}
			g.PendingQueue = append([]pendingState{resume}, g.PendingQueue...)
			g.askPrompt(oeZhenweiSpec(g, owner, source, target, used, used.Kind, "slash"))
			return true
		}
		return false
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		used := g.LastDamageCard
		if used == nil || !isTrickKind(kind) && !isDelayedKind(kind) || !g.isBlack(source, *used) ||
			used.UseFlags&trickMultipleTargets != 0 {
			return false
		}
		for owner := range g.seatCount() {
			if owner == target || owner == source || !g.alive(owner) || !g.hasSkill(owner, oeZhenwei) ||
				g.Players[target].HP >= g.Players[owner].HP || len(g.Players[owner].handAndGear()) == 0 ||
				g.Players[owner].Counters[oeZhenweiMark(owner, target, used.UseID)] == g.TurnNumber+1 {
				continue
			}
			g.Players[owner].mark(oeZhenweiMark(owner, target, used.UseID), g.TurnNumber+1)
			resume := pendingState{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind, DamageCard: used}
			g.PendingQueue = append([]pendingState{resume}, g.PendingQueue...)
			g.askPrompt(oeZhenweiSpec(g, owner, source, target, used, kind, "trick"))
			return true
		}
		return false
	})
	registerPrompt(oeZhenwei, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 {
				return
			}
			match := func(step pendingState) bool {
				if a.Tag == "slash" {
					return step.Kind == "slash-target" && step.Source == a.Source && step.Target == a.Aim && step.Card != nil && step.Card.UseID == a.CardID
				}
				return step.Kind == "trick-start" && step.Source == a.Source && step.Target == a.Aim && step.Declared == a.CardKind
			}
			resume, ok := oeRemoveResume(g, match)
			if !ok {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.announceSkill(a.Seat, oeZhenwei)
			if a.Option == "摸牌并代替成为目标" {
				g.draw(a.Seat, 1)
				if a.Tag == "slash" {
					g.startSlash(a.Source, a.Seat, resume.Card, resume.Damage)
				} else {
					g.LastDamageCard = resume.DamageCard
					g.startTrick(a.Source, a.Seat, a.CardKind)
				}
				return
			}
			used := resume.DamageCard
			if a.Tag == "slash" {
				used = resume.Card
			}
			oeExileZhenwei(g, a.Source, used)
			g.recordCombat(combatEvent{Type: "blocked", Source: a.Source, Target: a.Aim, Card: a.CardKind, Skill: oeZhenwei, Detail: "镇卫令此牌无效"})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if !g.sameTeam(s.Seat, s.Aim) {
				return promptAnswer{Declined: true}.base(s), true
			}
			option := "令此牌无效"
			if slices.Contains(s.Options, "摸牌并代替成为目标") && g.Players[s.Seat].HP > 2 {
				option = "摸牌并代替成为目标"
			}
			return promptAnswer{Option: option, Cards: oeLowest(g.Players[s.Seat].handAndGear(), 1, nil)}.base(s), true
		},
	})
}

/* ---------- 兀突骨 ---------- */

func oeRegisterWuTugu() {
	packOnDamagePoint(func(g *room, step pendingState, _ int, fresh bool) bool {
		if fresh && step.Declared == "fire" && g.hasSkill(step.Target, oeRanshang) {
			p := &g.Players[step.Target]
			p.mark("oe-ran", p.Counters["oe-ran"]+1)
			g.announceSkill(step.Target, oeRanshang)
		}
		return false
	})
	packOn("end", oeRanshang, func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, oeRanshang) && g.Players[seat].Counters["oe-ran"] > 0 {
			return []promptSpec{{Key: oeRanshang, Name: "燃殇", Seat: seat, Source: seat,
				Amount: g.Players[seat].Counters["oe-ran"], Automatic: true}}
		}
		return nil
	})
	registerPrompt(oeRanshang, promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Amount > 0 {
			g.loseHP(a.Seat, a.Amount)
		}
	}})
	packOnCardUsed(func(g *room, seat int, c card) {
		if !g.hasSkill(seat, oeHanyong) || c.Kind != "savage_assault" && c.Kind != "archery_attack" {
			return
		}
		round := max(1, g.Players[seat].Counters["oe-round"])
		if g.Players[seat].HP < round {
			g.queuePrompt(promptSpec{Key: oeHanyong, Name: "悍勇", Seat: seat, Source: seat,
				Amount: g.AttackSequence + 1, Text: "可令此牌伤害+1", Skip: true})
		}
	})
	registerPrompt(oeHanyong, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				g.Players[a.Seat].mark("oe-hanyong-use", a.Amount)
			}
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Source >= 0 && e.DamageCard != nil && g.hasSkill(e.Source, oeHanyong) &&
			g.Players[e.Source].Counters["oe-hanyong-use"] == e.DamageCard.UseID &&
			(e.Kind == "savage" || e.Kind == "archery") {
			e.Amount++
			g.announceSkill(e.Source, oeHanyong)
		}
		return false, nil
	})
}

/* ---------- 可独立结算但整将仍待核心机制的官网技能 ---------- */

func oeRegisterLingJuPartial() {
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		var specs []promptSpec
		if e.Source >= 0 && e.Source != e.Target && g.alive(e.Source) && g.hasSkill(e.Source, oeJieyuan) && e.Target >= 0 && g.Players[e.Target].HP >= g.Players[e.Source].HP {
			ids := skillCardIDs(g.Players[e.Source].Hand, func(c card) bool { return g.isBlack(e.Source, c) })
			if len(ids) > 0 {
				specs = append(specs, promptSpec{Key: oeJieyuan + "-up", Name: "竭缘", Seat: e.Source, Source: e.Source, Aim: e.Target,
					Text: "可弃置一张黑色手牌令此伤害+1", AllowedCards: ids, MinCards: 1, MaxCards: 1, Skip: true})
			}
		}
		if e.Source >= 0 && e.Source != e.Target && g.alive(e.Target) && g.hasSkill(e.Target, oeJieyuan) && g.Players[e.Source].HP >= g.Players[e.Target].HP {
			ids := skillCardIDs(g.Players[e.Target].Hand, func(c card) bool { return g.isRed(e.Target, c) })
			if len(ids) > 0 {
				specs = append(specs, promptSpec{Key: oeJieyuan + "-down", Name: "竭缘", Seat: e.Target, Source: e.Source, Aim: e.Target,
					Text: "可弃置一张红色手牌令此伤害-1", AllowedCards: ids, MinCards: 1, MaxCards: 1, Skip: true})
			}
		}
		return false, specs
	})
	adjust := func(g *room, a promptAnswer, delta int) {
		if a.Declined || len(a.Cards) != 1 {
			return
		}
		for i, step := range g.PendingQueue {
			if step.Kind != "damage-final" || step.Source != a.Source || step.Target != a.Aim {
				continue
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.announceSkill(a.Seat, oeJieyuan)
			step.Damage += delta
			if step.Damage <= 0 {
				g.PendingQueue = slices.Delete(g.PendingQueue, i, i+1)
			} else {
				g.PendingQueue[i] = step
			}
			return
		}
	}
	registerPrompt(oeJieyuan+"-up", promptHandler{
		Resolve: func(g *room, a promptAnswer) { adjust(g, a, 1) },
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if g.sameTeam(s.Seat, s.Aim) {
				return promptAnswer{Declined: true}.base(s), true
			}
			return oeAIAccept(g, s), true
		},
	})
	registerPrompt(oeJieyuan+"-down", promptHandler{
		Resolve: func(g *room, a promptAnswer) { adjust(g, a, -1) },
		AI:      func(g *room, s promptSpec) (promptAnswer, bool) { return oeAIAccept(g, s), true },
	})
}

func oeRegisterZhangBaoPartial() {
	registerPackSkill(oeZhoufu, packSkill{
		Once: true, Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, oeZhoufu) || len(g.Players[seat].handAndGear()) == 0 {
				return nil
			}
			targets := g.livingTargets(func(i int) bool { return i != seat })
			if len(targets) == 0 {
				return nil
			}
			a := actionFor(oeZhoufu, "", 1, "eligible")
			a.Equipment, a.EligibleTargets = true, targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, selected []card, targets []int) error {
			c := selected[0]
			if !g.removeAreaCard(seat, c) {
				return promptError("所选牌已不在你的区域")
			}
			stored := c.physical()
			stored.ConvertedBy, stored.Caster = oeZhoufu, seat+1
			g.Players[targets[0]].Fields = append(g.Players[targets[0]].Fields, stored)
			g.onCardLost(seat, c)
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			return 4, !g.sameTeam(t.seat, m.Target)
		},
	})
	packOnCardUsed(func(g *room, seat int, used card) {
		fields := slices.Clone(g.Players[seat].Fields)
		for _, curse := range fields {
			if curse.ConvertedBy != oeZhoufu || curse.suit() != used.suit() {
				continue
			}
			owner := curse.Caster - 1
			if owner < 0 || !g.alive(owner) || !g.hasSkill(owner, oeYingbing) {
				continue
			}
			p := &g.Players[owner]
			key := fmt.Sprintf("oe-yingbing:%d", curse.ID)
			p.mark(key, p.Counters[key]+1)
			g.draw(owner, 1)
			if p.Counters[key] == 2 {
				g.Players[seat].Fields = slices.DeleteFunc(g.Players[seat].Fields, func(c card) bool { return c.ID == curse.ID })
				g.receiveCards(owner, curse)
				g.Players[seat].mark(fmt.Sprintf("oe-zhoufu-lost:%d", owner), g.TurnNumber+1)
			}
		}
	})
	packOn("turn-end", oeZhoufu+"-loss", func(g *room, _ int) []promptSpec {
		var specs []promptSpec
		for owner := range g.seatCount() {
			if !g.alive(owner) || !g.hasSkill(owner, oeZhoufu) {
				continue
			}
			for target := range g.seatCount() {
				if g.alive(target) && g.Players[target].Counters[fmt.Sprintf("oe-zhoufu-lost:%d", owner)] == g.TurnNumber+1 {
					specs = append(specs, promptSpec{Key: oeZhoufu + "-loss", Name: "咒缚", Seat: target, Source: owner, Automatic: true})
				}
			}
		}
		return specs
	})
	registerPrompt(oeZhoufu+"-loss", promptHandler{Resolve: func(g *room, a promptAnswer) {
		delete(g.Players[a.Seat].Counters, fmt.Sprintf("oe-zhoufu-lost:%d", a.Source))
		g.loseHP(a.Seat, 1)
	}})
}

func oeHongyuanAsk(g *room, seat, count int) {
	targets := g.livingTargets(func(i int) bool { return i != seat })
	if len(targets) == 0 || len(g.Players[seat].Hand) == 0 {
		return
	}
	g.askPrompt(promptSpec{Key: oeHongyuan, Name: "弘援", Seat: seat, Source: seat, Amount: count,
		Text: "可交给至多两名其他角色各一张牌", Eligible: targets, MinTargets: 1, MaxTargets: 1,
		MinCards: 1, MaxCards: 1, Skip: true})
}

func oeRegisterZhugeJinPartial() {
	packOnGain(func(g *room, seat int, cards []card) {
		p := &g.Players[seat]
		if len(cards) < 2 || !g.hasSkill(seat, oeHongyuan) || p.Counters["oe-hongyuan-phase"] == g.PhaseNumber {
			return
		}
		p.mark("oe-hongyuan-phase", g.PhaseNumber)
		g.queuePrompt(promptSpec{Key: oeHongyuan, Name: "弘援", Seat: seat, Source: seat, Amount: 1,
			Text: "可交给至多两名其他角色各一张牌", Eligible: g.livingTargets(func(i int) bool { return i != seat }),
			MinTargets: 1, MaxTargets: 1, MinCards: 1, MaxCards: 1, Skip: true})
	})
	registerPrompt(oeHongyuan, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || len(a.Targets) != 1 {
				return
			}
			if oeMoveCard(g, a.Seat, a.Targets[0], a.Cards[0]) && a.Amount < 2 {
				oeHongyuanAsk(g, a.Seat, a.Amount+1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) {
					return promptAnswer{Cards: oeLowest(g.Players[s.Seat].Hand, 1, nil), Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	packOnCardLost(func(g *room, seat int, c card) {
		if g.TablePhase != "play" && g.hasSkill(seat, oeMingzhe) && g.isRed(seat, c) {
			g.announceSkill(seat, oeMingzhe)
			g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Card: c.Kind, Skill: oeMingzhe}, c)
			g.draw(seat, 1)
		}
	})
}

func oeRegisterDingFengPartial() {
	packOnSlashTargets(func(g *room, seat int, kind string) int {
		if isSlashKind(kind) && g.hasSkill(seat, oeDuanbing) {
			return 1
		}
		return 0
	})
	packOnSlashDivert(func(g *room, source, target int, used *card, _ int) bool {
		if used == nil || !isSlashKind(used.Kind) || !g.hasSkill(source, oeDuanbing) || used.AffectedSeats == 0 || used.AffectedSeats&(used.AffectedSeats-1) == 0 {
			return false
		}
		p := &g.Players[source]
		prefix := fmt.Sprintf("oe-duanbing:%d:", used.UseID)
		seenKey, farKey := prefix+"seen", prefix+"far"
		seen := p.Counters[seenKey]
		if seen&(1<<target) != 0 {
			return false
		}
		p.mark(seenKey, seen|(1<<target))
		if seen == 0 || g.distance(source, target) == 1 {
			return false
		}
		otherExtra := max(0, g.maxSlashTargets(source, used.Kind)-2)
		far := p.Counters[farKey]
		if far < otherExtra {
			p.mark(farKey, far+1)
			return false
		}
		g.record("「短兵」增加的杀目标须距离为1")
		return true
	})
	registerPackSkill(oeFenxun, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, oeFenxun) {
				return nil
			}
			targets := g.livingTargets(func(i int) bool { return i != seat })
			if len(targets) == 0 {
				return nil
			}
			a := actionFor(oeFenxun, "", 0, "eligible")
			a.EligibleTargets = targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			p := &g.Players[seat]
			p.mark("oe-fenxun-turn", g.TurnNumber+1)
			p.mark("oe-fenxun-target", targets[0]+1)
			p.mark("oe-fenxun-hit", 0)
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			return 4, !g.sameTeam(t.seat, m.Target) && g.distance(t.seat, m.Target) > 1
		},
	})
	packOnDistance(func(g *room, from, to int) int {
		p := &g.Players[from]
		if p.Counters["oe-fenxun-turn"] == g.TurnNumber+1 && p.Counters["oe-fenxun-target"] == to+1 {
			return -1000
		}
		return 0
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Source >= 0 && g.Players[step.Source].Counters["oe-fenxun-target"] == step.Target+1 && step.Damage > 0 {
			g.Players[step.Source].mark("oe-fenxun-hit", 1)
		}
		return nil
	})
	packOn("end", oeFenxun, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if p.Counters["oe-fenxun-turn"] == g.TurnNumber+1 && p.Counters["oe-fenxun-hit"] == 0 && len(p.handAndGear()) > 0 {
			return []promptSpec{{Key: oeFenxun + "-discard", Name: "奋迅", Seat: seat, Source: seat,
				Text: "本回合未对奋迅目标造成伤害，弃置一张牌", Equipment: true, MinCards: 1, MaxCards: 1}}
		}
		return nil
	})
	registerPrompt(oeFenxun+"-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) { g.takeSkillCards(a.Seat, a.Cards) },
		AI:      func(g *room, s promptSpec) (promptAnswer, bool) { return oeAIAccept(g, s), true },
	})
}

func oeRegisterChengYuPartial() {
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Source < 0 || step.Source == step.Target || !g.alive(step.Source) || !g.alive(step.Target) || !g.hasSkill(step.Target, oeBenyu) {
			return nil
		}
		x := len(g.Players[step.Source].Hand)
		spec := promptSpec{Key: oeBenyu, Name: "贲育", Seat: step.Target, Source: step.Source, Aim: step.Source,
			Amount: x, Text: "可将手牌摸至来源手牌数（至多五张），或弃置至少X+1张手牌对来源造成1点伤害",
			Options: []string{"摸牌"}, OptionCards: map[string]int{"摸牌": 0}, Skip: true}
		cost := x + 1
		if len(g.Players[step.Target].Hand) >= cost {
			spec.Options = append(spec.Options, "弃牌并造成伤害")
			spec.OptionCards["弃牌并造成伤害"] = cost
			spec.MinCards, spec.MaxCards = 0, cost
		}
		return []promptSpec{spec}
	})
	registerPrompt(oeBenyu, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Aim) {
				return
			}
			if a.Option == "弃牌并造成伤害" {
				g.takeSkillCards(a.Seat, a.Cards)
				g.damage(a.Seat, a.Aim, 1, "skill")
				return
			}
			count := min(5, a.Amount) - len(g.Players[a.Seat].Hand)
			if count > 0 {
				g.draw(a.Seat, count)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if len(g.Players[s.Seat].Hand) < min(5, s.Amount) || g.sameTeam(s.Seat, s.Aim) {
				return promptAnswer{Option: "摸牌"}.base(s), true
			}
			if slices.Contains(s.Options, "弃牌并造成伤害") {
				return promptAnswer{Option: "弃牌并造成伤害", Cards: oeLowest(g.Players[s.Seat].Hand, s.Amount+1, nil)}.base(s), true
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
}

func oeRegisterSunLuyuPartial() {
	packOn("play-start", oeMumu, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, oeMumu) {
			return nil
		}
		spec := promptSpec{Key: oeMumu, Name: "穆穆", Seat: seat, Source: seat, Skip: true,
			OptionTargets: make(map[string]int), MinTargets: 1, MaxTargets: 1}
		eligible := make(map[int]bool)
		for target := range g.seatCount() {
			if !g.alive(target) {
				continue
			}
			if target != seat && len(g.Players[target].equipment()) > 0 {
				eligible[target] = true
			}
			if g.Players[target].Armor != nil {
				eligible[target] = true
			}
		}
		if slices.ContainsFunc(g.livingTargets(func(i int) bool { return i != seat }), func(i int) bool { return len(g.Players[i].equipment()) > 0 }) {
			spec.Options = append(spec.Options, "弃置其他角色装备")
			spec.OptionTargets["弃置其他角色装备"] = 1
		}
		if slices.ContainsFunc(g.livingTargets(func(int) bool { return true }), func(i int) bool { return g.Players[i].Armor != nil }) {
			spec.Options = append(spec.Options, "获得防具且本回合不能杀")
			spec.OptionTargets["获得防具且本回合不能杀"] = 1
		}
		for target := range eligible {
			spec.Eligible = append(spec.Eligible, target)
		}
		slices.Sort(spec.Eligible)
		if len(spec.Options) == 0 {
			return nil
		}
		spec.Text = "选择弃置一名其他角色装备区里的一张牌，或获得一名角色的防具且本回合不能使用或打出杀"
		return []promptSpec{spec}
	})
	registerPrompt(oeMumu, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) != 1 {
				return
			}
			target := a.Targets[0]
			if a.Option == "弃置其他角色装备" {
				if target == a.Seat || len(g.Players[target].equipment()) == 0 {
					return
				}
				g.askPrompt(promptSpec{Key: oeMumu + "-card", Name: "穆穆", Tag: a.Option, Seat: a.Seat, Source: a.Seat, Aim: target,
					Pool: g.Players[target].equipment(), MinCards: 1, MaxCards: 1})
			} else if a.Option == "获得防具且本回合不能杀" && g.Players[target].Armor != nil {
				g.Players[a.Seat].NoSlash = true
				g.askPrompt(promptSpec{Key: oeMumu + "-card", Name: "穆穆", Tag: a.Option, Seat: a.Seat, Source: a.Seat, Aim: target,
					Pool: []card{*g.Players[target].Armor}, MinCards: 1, MaxCards: 1})
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if target != s.Seat && len(g.Players[target].equipment()) > 0 && !g.sameTeam(s.Seat, target) && slices.Contains(s.Options, "弃置其他角色装备") {
					return promptAnswer{Option: "弃置其他角色装备", Targets: []int{target}}.base(s), true
				}
			}
			for _, target := range s.Eligible {
				if g.Players[target].Armor != nil && slices.Contains(s.Options, "获得防具且本回合不能杀") {
					return promptAnswer{Option: "获得防具且本回合不能杀", Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Option: s.Options[0], Targets: []int{s.Eligible[0]}}.base(s), true
		},
	})
	registerPrompt(oeMumu+"-card", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != 1 {
				return
			}
			c := a.Cards[0]
			if a.Tag == "弃置其他角色装备" {
				if g.takeSlot(a.Aim, c) {
					g.discardCards(a.Seat, a.Aim, c)
					g.onCardLost(a.Aim, c)
					g.noteDiscarded(a.Aim, c)
				}
			} else if g.takeSlot(a.Aim, c) {
				g.receiveCards(a.Seat, c)
				g.onCardLost(a.Aim, c)
			}
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: oeLowest(s.Pool, 1, nil)}.base(s), true
		},
	})
}

func oeRegisterSunHaoPartial() {
	registerPackSkill(oeCanshi, packSkill{
		Draw: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, oeCanshi) {
				return nil
			}
			count := 0
			for target := range g.seatCount() {
				if g.alive(target) && g.Players[target].HP < g.Players[target].MaxHP {
					count++
				}
			}
			if count > 0 {
				a := actionFor(oeCanshi, "draw", 0, "")
				a.Name = fmt.Sprintf("残蚀·多摸%d张牌", count)
				return []skillAction{a}
			}
			return nil
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, _ []int) error {
			count := 0
			for target := range g.seatCount() {
				if g.alive(target) && g.Players[target].HP < g.Players[target].MaxHP {
					count++
				}
			}
			g.Players[seat].mark("oe-canshi-turn", g.TurnNumber+1)
			g.DrawCount += count
			g.normalDraw(seat)
			return nil
		},
		Score: func(_ *room, _ aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) { return 4, true },
	})
	packOnCardUsed(func(g *room, seat int, c card) {
		if g.Players[seat].Counters["oe-canshi-turn"] != g.TurnNumber+1 || !isSlashKind(c.Kind) && !isTrickKind(c.Kind) || len(g.Players[seat].handAndGear()) == 0 {
			return
		}
		g.queuePrompt(promptSpec{Key: oeCanshi + "-discard", Name: "残蚀", Seat: seat, Source: seat,
			Text: "残蚀：使用杀或普通锦囊牌后须弃置一张牌", Equipment: true, MinCards: 1, MaxCards: 1})
	})
	registerPrompt(oeCanshi+"-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) { g.takeSkillCards(a.Seat, a.Cards) },
		AI:      func(g *room, s promptSpec) (promptAnswer, bool) { return oeAIAccept(g, s), true },
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if g.hasSkill(e.Target, oeChouhai) && len(g.Players[e.Target].Hand) == 0 {
			e.Amount++
			g.announceSkill(e.Target, oeChouhai)
		}
		return false, nil
	})
}
