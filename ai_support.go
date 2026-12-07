package main

import (
	"cmp"
	"math/bits"
	"slices"
	"strconv"
	"unicode/utf8"
)

// 只按公开信息排序。空城、翻面和跳过出牌会降低当前补牌的价值。
func (g *room) aiCardNeed(seat int) float64 {
	p := &g.Players[seat]
	value := 1.0 + .25*float64(max(0, 4-len(p.Hand)))
	if p.HP <= 2 {
		value += .65
	}
	if p.FaceDown || p.hasDelayed("indulgence") {
		value -= .45
	}
	if len(p.Hand) == 0 && g.hasSkill(seat, "kongcheng") {
		value -= 1.2
	}
	return max(.35, value)
}

func (g *room) aiSupplyTargets(seat int, eligible []int) []int {
	targets := make([]int, 0, len(eligible))
	for _, other := range eligible {
		if g.alive(other) && g.sameTeam(seat, other) {
			targets = append(targets, other)
		}
	}
	slices.SortStableFunc(targets, func(a, b int) int { return cmp.Compare(g.aiCardNeed(b), g.aiCardNeed(a)) })
	return targets
}

func (g *room) aiHasDrawCombo(seat int) bool {
	return slices.ContainsFunc(g.currentHeroSkills(seat), func(s skillInfo) bool {
		switch s.ID {
		case "jianying", "jianying_jie", "qiangshi", "qiangshi_jie", "jizhi", "jizhi_jie", "jingce", "xiaoji", "sp_zhanji", "jinlan":
			return true
		}
		return false
	})
}

func (g *room) aiCardDrawBonus(seat int, c card) float64 {
	if len(g.Deck)+len(g.Discard) == 0 {
		return 0
	}
	p := &g.Players[seat]
	bonus := 0.0
	suit := g.effectiveSuit(seat, c)
	if (g.hasSkill(seat, "jianying") || g.hasSkill(seat, "jianying_jie")) &&
		(c.rank() > 0 && c.rank() == p.LastPlayRank || suit != "none" && suit == p.LastPlaySuit) {
		bonus += 2.8
	}
	if p.ShownType == cardType(c.Kind) && (g.hasSkill(seat, "qiangshi") ||
		g.hasSkill(seat, "qiangshi_jie") && p.Counters["qiangshi-jie-phase"] == g.PhaseNumber+1) {
		bonus += 2.8
	}
	if isTrickKind(c.Kind) {
		if g.hasSkill(seat, "jizhi") {
			bonus += 1.3
		}
		if c.ConvertedBy == "" && g.hasSkill(seat, "jizhi_jie") {
			bonus += 2.8
		}
	}
	if g.hasSkill(seat, "jingce") && !slices.Contains(p.JingceTypes, cardByID(c.Kind).Type) {
		bonus += 2
	}
	if slot := p.slot(c.Kind); slot != nil && *slot != nil && len(g.Deck) > 0 && g.hasSkill(seat, "xiaoji") {
		bonus += 4.5
	}
	if c.Kind == "ex_nihilo" && g.hasSkill(seat, "sp_zhanji") {
		bonus += 1.5
	}
	if g.hasSkill(seat, "jinlan") {
		bonus += max(0, g.aiAtlasGain(seat, suit))
	}
	return bonus
}

// aiPromptMaterial 只从本席手牌、公开装备或这个询问已展示的牌中挑选。
func (g *room) aiPromptMaterial(s promptSpec, count int, preferHigh bool) []card {
	p := &g.Players[s.Seat]
	pool := slices.Clone(p.Hand)
	if s.Equipment {
		pool = append(pool, p.equipment()...)
	}
	if s.Pool != nil {
		pool = slices.Clone(s.Pool)
	}
	if s.AllowedCards != nil {
		pool = slices.DeleteFunc(pool, func(c card) bool { return !slices.Contains(s.AllowedCards, c.ID) })
	}
	slices.SortStableFunc(pool, func(a, b card) int {
		value := aiCardValue(a) - aiCardValue(b)
		if preferHigh {
			return -value
		}
		return value
	})
	return pool[:min(count, len(pool))]
}

func (g *room) aiSupportPrompt(s promptSpec) (promptAnswer, bool) {
	p := &g.Players[s.Seat]
	drawable := len(g.Deck) + len(g.Discard)
	answer := promptAnswer{}.base(s)
	pass := promptAnswer{Declined: true}.base(s)
	switch s.Key {
	case "choose-draw", "zuoding", "huituo", "bingyi-draw", "xingxue", "juexiang":
		targets := g.aiSupplyTargets(s.Seat, s.Eligible)
		if len(targets) < s.MinTargets || drawable == 0 && s.Key != "juexiang" {
			return pass, true
		}
		answer.Targets = targets[:min(len(targets), s.MaxTargets)]
	case "skill-draw":
		if s.Skip && (!g.sameTeam(s.Seat, s.Aim) || drawable == 0) {
			return pass, true
		}
	case "qiaoshi", "qiaoshi_jie":
		if !g.sameTeam(s.Seat, s.Aim) || drawable == 0 {
			return pass, true
		}
	case "mingce-aim":
		if len(s.Eligible) == 0 {
			return promptAnswer{}, false
		}
		best, _ := g.aiTactics(s.Seat, aiStandard).xuanhuoAim(s.Aim, s.Eligible)
		if best < 0 {
			best = s.Eligible[0]
		}
		answer.Targets = []int{best}
	case "mingce-choice":
		answer.Option = "摸牌"
		if !p.NoSlash && g.alive(s.Aim) && !g.sameTeam(s.Seat, s.Aim) {
			virtual := card{Kind: "slash", Suit: "none"}
			value := g.aiTactics(s.Seat, aiStandard).slashValue(&virtual, s.Aim, 1)
			if value > aiXuanhuoCardValue || drawable == 0 && value > 0 {
				answer.Option = "使用杀"
			}
		}
	case "longyin":
		if !g.alive(s.Aim) || !g.sameTeam(s.Seat, s.Aim) {
			return pass, true
		}
		ally := &g.Players[s.Aim]
		if s.Tag != "red" && (g.LongyinUsed || len(ally.Hand) < 2 || g.hasSkill(s.Aim, "paoxiao") ||
			ally.Weapon != nil && ally.Weapon.Kind == "crossbow") {
			return pass, true
		}
		answer.Cards = g.aiPromptMaterial(s, 1, false)
		if len(answer.Cards) == 0 || p.HP <= 2 && aiCardValue(answer.Cards[0]) >= 8 {
			return pass, true
		}
	case "duodao":
		if !g.alive(s.Aim) || g.sameTeam(s.Seat, s.Aim) || g.Players[s.Aim].Weapon == nil {
			return pass, true
		}
		answer.Cards = g.aiPromptMaterial(s, s.MinCards, false)
		if len(answer.Cards) == 0 || p.HP <= 2 && aiCardValue(answer.Cards[0]) >= 8 {
			return pass, true
		}
	case "bingyi":
		if len(p.Hand) == 0 || drawable == 0 {
			return pass, true
		}
		color := g.colorOf(s.Seat, p.Hand[0])
		if slices.ContainsFunc(p.Hand, func(c card) bool { return g.colorOf(s.Seat, c) != color }) {
			return pass, true
		}
	case "daiyan":
		targets := g.aiSupplyTargets(s.Seat, s.Eligible)
		last := p.Counters["daiyan-target"] - 1
		if p.Counters["daiyan-turn"]+1 == p.Counters["own-turns"] {
			if slices.Contains(s.Eligible, last) && !g.sameTeam(s.Seat, last) && g.Players[last].HP == 1 {
				answer.Targets = []int{last}
				return answer, true
			}
			targets = slices.DeleteFunc(targets, func(other int) bool { return other == last })
		}
		if len(targets) == 0 || len(g.Deck) == 0 {
			return pass, true
		}
		answer.Targets = targets[:1]
	case "huimin":
		allies := g.aiSupplyTargets(s.Seat, s.Eligible)
		if len(allies) == 0 || drawable == 0 || 2*len(allies) < len(s.Eligible) {
			return pass, true
		}
	case "huimin-show":
		answer.Cards = g.aiPromptMaterial(s, s.MinCards, false)
		if targets := g.aiSupplyTargets(s.Seat, s.Eligible); len(targets) > 0 {
			answer.Targets = targets[:1]
		} else {
			return promptAnswer{}, false
		}
	case "huimin-pick", "huisheng-gain":
		answer.Cards = g.aiPromptMaterial(s, s.MinCards, true)
	case "chenshuo":
		if drawable == 0 || len(s.Eligible) == 0 {
			return pass, true
		}
		if allies := g.aiSupplyTargets(s.Seat, s.Eligible); len(allies) > 0 {
			answer.Targets = allies[:1]
		} else {
			answer.Targets = s.Eligible[:1]
		}
	case "chenshuo-show":
		ally := g.sameTeam(s.Seat, s.Source)
		best := -1
		for _, c := range p.Hand {
			matches := 0
			nameLen := utf8.RuneCountInString(cardByID(c.Kind).Name)
			for _, entry := range fullDeck {
				if cardType(c.Kind) == cardType(entry.kind) || g.effectiveSuit(s.Seat, c) == entry.suit ||
					c.rank() == entry.rank || nameLen == utf8.RuneCountInString(cardByID(entry.kind).Name) {
					matches++
				}
			}
			if !ally {
				matches = len(fullDeck) - matches
			}
			if matches > best {
				best, answer.Cards = matches, []card{c}
			}
		}
	case "duliang":
		answer.Option = "下回合多摸一张"
		if g.sameTeam(s.Seat, s.Aim) && (g.Players[s.Aim].HP <= 2 || g.Players[s.Aim].hasDelayed("supply_shortage")) {
			answer.Option = "查看并获得基本牌"
		}
	case "funan":
		if p.Counters["funan-upgraded"] == 0 && !g.sameTeam(s.Seat, s.Aim) {
			response := slices.IndexFunc(g.Discard, func(c card) bool { return c.ID == s.CardID })
			if response < 0 {
				return pass, true
			}
			value := aiCardValue(g.Discard[response])
			for _, c := range s.Pool {
				value -= aiCardValue(c) - 2
			}
			if value <= 0 {
				return pass, true
			}
		}
	case "yaoming":
		best := 0.0
		for _, other := range s.Eligible {
			ally := g.sameTeam(s.Seat, other)
			option, score := "弃牌", 1.85
			if ally {
				if drawable == 0 {
					continue
				}
				option, score = "摸牌", g.aiCardNeed(other)
			}
			if score > best && g.yaomingAllows(s.Seat, other, option) {
				best, answer.Option, answer.Targets = score, option, []int{other}
			}
		}
		if len(answer.Targets) == 0 {
			return pass, true
		}
	case "zhiyu":
		if drawable == 0 && (g.sameTeam(s.Seat, s.Aim) || !g.alive(s.Aim) || len(g.Players[s.Aim].Hand) == 0) {
			return pass, true
		}
	case "qingxian":
		targets := s.Eligible
		if s.MaxTargets == 0 {
			targets = []int{s.Aim}
		}
		best := 0.0
		for _, other := range targets {
			if !g.alive(other) {
				continue
			}
			q := &g.Players[other]
			ally := g.sameTeam(s.Seat, other)
			for _, option := range s.Options {
				score := 0.0
				switch {
				case option == "失去体力并装备" && !ally:
					score = 2
					if q.HP == 1 {
						score += 4
					}
				case option == "回复体力并弃装备" && ally && q.HP < q.MaxHP:
					score = 3
					if q.HP <= 2 {
						score += 2
					}
					if len(q.equipment()) > 0 {
						score--
					}
				}
				if score > best {
					best, answer.Option = score, option
					if s.MaxTargets > 0 {
						answer.Targets = []int{other}
					}
				}
			}
		}
		if answer.Option == "" {
			return pass, true
		}
	case "qingxian-discard":
		materials := g.aiPromptMaterial(s, len(p.equipment()), false)
		if len(materials) == 0 {
			return promptAnswer{}, false
		}
		answer.Cards = materials[:1]
		if s.Tag == "qingxian" && drawable > 0 && g.sameTeam(s.Seat, s.Source) {
			for _, c := range materials {
				if g.isClub(s.Seat, c) && aiCardValue(c) <= aiCardValue(materials[0])+2 {
					answer.Cards = []card{c}
					break
				}
			}
		}
	case "yonglve":
		if !g.alive(s.Aim) {
			return pass, true
		}
		q := &g.Players[s.Aim]
		t := g.aiTactics(s.Seat, aiStandard)
		blocked := t.slashValue(&card{Kind: "slash"}, s.Aim, 1) == 0
		for _, c := range s.Pool {
			ally := g.sameTeam(s.Seat, s.Aim)
			if ally && (blocked || q.HP > 2 && len(q.Hand) >= 2) ||
				!ally && (c.delayedKind() == "lightning" || !blocked && q.HP == 1 && len(q.Hand) == 0) {
				answer.Cards = []card{c}
				break
			}
		}
		if len(answer.Cards) == 0 {
			return pass, true
		}
	case "shifei":
		for _, other := range s.Eligible {
			if !g.sameTeam(s.Seat, other) {
				answer.Targets = []int{other}
				break
			}
		}
		if len(answer.Targets) == 0 {
			return promptAnswer{}, false
		}
	case "guizao", "zili", "caishi", "danxin":
		if len(s.Options) == 0 {
			return promptAnswer{}, false
		}
		answer.Option = s.Options[0]
		if s.Key == "zili" && slices.Contains(s.Options, "摸两张牌") {
			answer.Option = "摸两张牌"
		}
		for _, option := range s.Options {
			switch option {
			case "回复体力", "回复一点体力":
				if p.HP <= 2 || drawable == 0 || s.Key == "caishi" && p.MaxHP-p.HP >= 2 {
					answer.Option = option
				}
			case "升级矫诏":
				if p.Counters["jiaozhao-level"] < 2 && (p.HP > 1 || drawable == 0) {
					answer.Option = option
				}
			}
		}
	case "fenli":
		// 手牌多时跳过弃牌能保住资源，跳过摸牌或出牌通常会浪费机会。
		if s.Tag != "discard" || g.discardExcess(s.Seat) == 0 {
			return pass, true
		}
	case "jigong":
		if drawable == 0 || len(p.Hand) >= max(3, g.handLimitFor(s.Seat)) ||
			p.HP <= 2 && !slices.ContainsFunc(p.Hand, func(c card) bool { return isSlashKind(c.Kind) || c.Kind == "duel" }) {
			return pass, true
		}
	case "fumian":
		answer.Option = "额外摸牌"
		if !slices.Contains(s.Options, answer.Option) {
			return promptAnswer{}, false
		}
	case "fumian-target":
		if g.DeferredPlay == nil {
			return pass, true
		}
		beneficial := slices.Contains([]string{"peach", "god_salvation", "ex_nihilo"}, g.DeferredPlay.Card.Kind)
		for _, other := range s.Eligible {
			if g.sameTeam(s.Seat, other) == beneficial && (g.DeferredPlay.Card.Kind != "peach" || g.Players[other].HP < g.Players[other].MaxHP) {
				answer.Targets = append(answer.Targets, other)
			}
		}
		if len(answer.Targets) == 0 {
			return pass, true
		}
		answer.Targets = answer.Targets[:min(s.MaxTargets, len(answer.Targets))]
	case "wengua":
		if !g.sameTeam(s.Seat, s.Source) || drawable <= 1 {
			return pass, true
		}
		answer.Option = "置于牌堆底"
	case "kuangbi":
		count := 1
		if g.sameTeam(s.Seat, s.Source) {
			count = min(s.MaxCards, max(1, len(p.Hand)-1))
		}
		answer.Cards = g.aiPromptMaterial(s, count, false)
	case "huaiyi":
		answer.Option, _ = g.aiTactics(s.Seat, aiStandard).huaiyiColor()
		if answer.Option == "" {
			return promptAnswer{}, false
		}
	case "huaiyi-targets":
		for _, other := range s.Eligible {
			if !g.sameTeam(s.Seat, other) {
				answer.Targets = append(answer.Targets, other)
			}
		}
		if len(answer.Targets) == 0 {
			return pass, true
		}
		limit := s.MaxTargets
		if p.HP <= 2 {
			limit = 1
		}
		answer.Targets = answer.Targets[:min(limit, len(answer.Targets))]
	case "jiexun":
		diamonds := 0
		for i := range g.seatCount() {
			for _, c := range append(g.Players[i].equipment(), g.Players[i].Delayed...) {
				if c.suit() == diamond {
					diamonds++
				}
			}
		}
		draw, best := min(diamonds, drawable), 0.0
		for _, other := range s.Eligible {
			cards := len(g.Players[other].handAndGear())
			discard := min(cards+draw, p.Counters["jiexun"])
			score := float64(draw-discard) * g.aiCardNeed(other)
			if !g.sameTeam(s.Seat, other) {
				score = -score
				if cards > 0 && discard == cards+draw {
					score += 1
				}
			}
			if score > best {
				best, answer.Targets = score, []int{other}
			}
		}
		if len(answer.Targets) == 0 {
			return pass, true
		}
	case "qieting":
		answer.Option = "摸牌"
		if !g.sameTeam(s.Seat, s.Aim) && slices.Contains(s.Options, "移动装备") {
			for _, c := range g.aiPromptMaterial(s, len(s.Pool), true) {
				if slot := p.slot(c.Kind); slot != nil && (*slot == nil || aiCardValue(c) > aiCardValue(**slot)) {
					answer.Option, answer.Cards = "移动装备", []card{c}
					break
				}
			}
		}
		if answer.Option == "摸牌" && drawable == 0 {
			return pass, true
		}
	case "piaoling_jie-place":
		answer.Option = "置顶"
		if len(g.allies(s.Seat)) > 0 {
			answer.Option = "交给一名角色"
		}
	case "piaoling_jie-give":
		targets := g.aiSupplyTargets(s.Seat, s.Eligible)
		targets = slices.DeleteFunc(targets, func(other int) bool { return s.Seat == other })
		if len(targets) == 0 {
			return promptAnswer{}, false
		}
		answer.Targets = targets[:1]
	case "tongbo", "tongbo-replace":
		answer.Cards = g.aiTongboCards(s)
		if len(answer.Cards) == 0 {
			return pass, true
		}
	case "tongbo-give", "miji-give", "miji_jie-give", "yiji_jie-give", "sp_mubing-give", "haoshi-give", "haoshi_jie-give":
		targets := g.aiSupplyTargets(s.Seat, s.Eligible)
		if len(targets) == 0 {
			if s.Skip {
				return pass, true
			}
			return promptAnswer{}, false
		}
		count := s.MaxCards
		if s.Key == "sp_mubing-give" || s.Key == "miji_jie-give" || s.Key == "yiji_jie-give" {
			count = min(count, max(0, len(p.Hand)-max(1, p.HP-1)))
			if s.Key == "yiji_jie-give" {
				count = min(count, (len(p.Hand)-len(g.Players[targets[0]].Hand))/2)
			}
			if count < max(1, s.MinCards) {
				return pass, true
			}
		}
		if s.Key == "tongbo-give" && len(targets) > 1 {
			count = max(s.MinCards, (s.MaxCards+len(targets)-1)/len(targets))
		}
		answer.Targets, answer.Cards = targets[:1], g.aiPromptMaterial(s, count, false)
	case "anxu_jie-give":
		targets := g.aiSupplyTargets(s.Seat, s.Eligible)
		if len(targets) == 0 {
			targets = s.Eligible
		}
		if len(targets) == 0 {
			return promptAnswer{}, false
		}
		materials := g.aiPromptMaterial(s, len(p.Hand), false)
		if i := slices.IndexFunc(materials, func(c card) bool { return g.effectiveSuit(s.Seat, c) != spade }); i >= 0 {
			materials = materials[i:]
		}
		answer.Targets, answer.Cards = targets[:1], materials[:min(1, len(materials))]
	case "zhongyong":
		targets := g.aiSupplyTargets(s.Seat, s.Eligible)
		if len(targets) == 0 {
			return pass, true
		}
		answer.Targets = targets[:1]
		var guards []card
		for _, c := range s.Pool {
			if c.ID != s.CardID {
				guards = append(guards, c)
			}
		}
		if len(guards) > 0 {
			answer.Cards = guards[:min(len(guards), s.MaxCards)]
		} else {
			answer.Cards = g.aiPromptMaterial(s, s.MinCards, true)
		}
	case "zhongyong-slash", "forced-card-slash":
		t := g.aiTactics(s.Seat, aiStandard)
		best := 0.0
		for _, target := range s.Eligible {
			if g.sameTeam(s.Seat, target) {
				continue
			}
			for _, c := range g.aiPromptMaterial(s, len(p.Hand), false) {
				used := g.effectiveCard(s.Seat, c)
				if score := t.slashValue(&used, target, 1) - .35*float64(aiCardValue(c)); score > best {
					best = score
					answer.Cards, answer.Targets = []card{c}, []int{target}
				}
			}
		}
		if len(answer.Targets) == 0 {
			if s.Skip {
				return pass, true
			}
			return promptAnswer{}, false
		}
	case "taoluan-reply":
		answer.Option = "拒绝交牌"
		if g.sameTeam(s.Seat, s.Aim) && slices.Contains(s.Options, "交牌") {
			answer.Option, answer.Cards = "交牌", g.aiPromptMaterial(s, 1, false)
		}
	case "taoluan":
		best := -1
		for _, other := range s.Eligible {
			if g.sameTeam(s.Seat, other) {
				if score := len(g.Players[other].handAndGear()); score > best {
					best, answer.Targets = score, []int{other}
				}
			}
		}
		if len(answer.Targets) == 0 {
			return promptAnswer{}, false
		}
	case "zhongjian":
		answer.Option = "摸牌"
		if drawable == 0 && slices.Contains(s.Options, "弃置一张牌") {
			for _, other := range s.Eligible {
				if !g.sameTeam(s.Seat, other) {
					answer.Option, answer.Targets = "弃置一张牌", []int{other}
					break
				}
			}
		}
	case "qiangshi", "qiangshi_jie":
		if len(s.Eligible) == 0 || drawable == 0 {
			return pass, true
		}
		if s.Key == "qiangshi" && len(p.Hand) == 0 {
			return pass, true
		}
		answer.Targets = s.Eligible[:1]
		for _, other := range s.Eligible {
			if !g.sameTeam(s.Seat, other) {
				answer.Targets = []int{other}
				break
			}
		}
	case "qiangshi_jie-reveal":
		counts := map[string]int{}
		for _, c := range p.Hand {
			if c.Kind != "jink" && c.Kind != "nullification" {
				counts[cardType(c.Kind)]++
			}
		}
		best := -1
		for _, c := range s.Pool {
			if count := counts[cardType(c.Kind)]; count > best {
				best, answer.Cards = count, []card{c}
			}
		}
	case "xianzhou":
		answer.Option = "回复蔡夫人"
		for _, other := range s.Eligible {
			if !g.sameTeam(s.Seat, other) {
				answer.Targets = append(answer.Targets, other)
			}
		}
		if len(answer.Targets) > 0 && (!g.sameTeam(s.Seat, s.Aim) || g.Players[s.Aim].HP > 2 || g.Players[s.Aim].HP == g.Players[s.Aim].MaxHP) {
			answer.Option = "造成伤害"
			answer.Targets = answer.Targets[:min(s.MaxTargets, len(answer.Targets))]
		} else {
			answer.Targets = nil
		}
	case "fangquan_jie", "fangquan_jie-give":
		best, strength := -1, 0
		targets := s.Eligible
		if s.Key == "fangquan_jie" {
			targets = g.allies(s.Seat)
		}
		for _, other := range targets {
			ally := &g.Players[other]
			if g.sameTeam(s.Seat, other) && !ally.FaceDown && !ally.hasDelayed("indulgence") && len(ally.Hand) > strength {
				best, strength = other, len(ally.Hand)
			}
		}
		if best < 0 || s.Key == "fangquan_jie" && (len(p.Hand) == 0 || len(p.Hand) > 2 || strength <= len(p.Hand)) {
			return pass, true
		}
		if s.Key == "fangquan_jie-give" {
			answer.Targets, answer.Cards = []int{best}, g.aiPromptMaterial(s, 1, false)
		}
	case "sp_liantao":
		t := g.aiTactics(s.Seat, aiStandard)
		best := -1.0
		for _, other := range s.Eligible {
			if g.sameTeam(s.Seat, other) || len(p.Hand) < 2 || p.HP <= 1 {
				continue
			}
			block := t.responseChance(other, "slash", 1)
			score := (1 - block) * t.attackValue(other, 1)
			if score > best && score > 2.5 {
				answer.Targets, best = []int{other}, score
			}
		}
		if len(answer.Targets) == 0 {
			return pass, true
		}
	default:
		return promptAnswer{}, false
	}
	return answer, true
}

// 通博至多交换四张牌。用花色组合找出代价最低的换法，同一次询问的两步用相同评分。
func (g *room) aiTongboCards(s promptSpec) []card {
	p := &g.Players[s.Seat]
	type payment struct {
		cards []card
		value int
	}
	var costs [5][16]*payment
	maxSwap := min(s.MaxCards, len(p.Shu), 4)
	if s.Key == "tongbo-replace" {
		mask, value := 0, 0
		if len(p.TongboCost) == 0 || len(p.TongboCost) > maxSwap {
			return nil
		}
		for _, c := range p.TongboCost {
			mask |= 1 << suitOrder[c.suit()]
			value += aiCardValue(c)
		}
		costs[len(p.TongboCost)][mask] = &payment{cards: p.TongboCost, value: value}
	} else {
		gear := p.equipment()
		materials := g.aiPromptMaterial(s, len(p.Hand)+len(gear), false)
		costs[0][0] = &payment{}
		for _, c := range materials {
			suit := 1 << suitOrder[c.suit()]
			value := aiCardValue(c)
			if slices.Contains(gear, c) {
				value++
			}
			for n := maxSwap; n > 0; n-- {
				for mask, prev := range costs[n-1] {
					if prev == nil {
						continue
					}
					newMask, newValue := mask|suit, prev.value+value
					if current := costs[n][newMask]; current == nil || newValue < current.value {
						costs[n][newMask] = &payment{cards: append(slices.Clone(prev.cards), c), value: newValue}
					}
				}
			}
		}
	}
	hasAlly := len(g.allies(s.Seat)) > 0
	initialMask := 0
	for _, c := range p.Shu {
		initialMask |= 1 << suitOrder[c.suit()]
	}
	bestScore, best := 0, []card(nil)
	for subset := 1; subset < 1<<len(p.Shu); subset++ {
		count := bits.OnesCount(uint(subset))
		if count < s.MinCards || count > maxSwap {
			continue
		}
		remaining, gained := 0, 0
		received := make([]card, 0, count)
		for i, c := range p.Shu {
			if subset&(1<<i) != 0 {
				received = append(received, c)
				gained += aiCardValue(c)
			} else {
				remaining |= 1 << suitOrder[c.suit()]
			}
		}
		for mask, pay := range costs[count] {
			if pay == nil {
				continue
			}
			suits := remaining | mask
			score := gained - pay.value
			if hasAlly {
				score += 2 * (bits.OnesCount(uint(suits)) - bits.OnesCount(uint(initialMask)))
				if suits == 15 {
					score += 12
				}
			} else if suits == 15 {
				score -= 18
			}
			if score > bestScore || s.Key == "tongbo-replace" && best == nil {
				bestScore, best = score, pay.cards
				if s.Key == "tongbo-replace" {
					best = received
				}
			}
		}
	}
	return best
}

// 区域选择默认保留队友装备。夺牌只根据公开装备和手牌张数评估。
func (g *room) aiAreaPick(seat int, actions []skillAction) (move, bool) {
	target := g.PendingAim
	if !g.alive(target) {
		return move{}, false
	}
	ally := g.sameTeam(seat, target)
	foe := &g.Players[target]
	take := !areaPickDiscards(g.PendingDeclared)
	best, bestValue := move{}, -1.0
	for _, option := range actions {
		value := 0.0
		if option.Choice == "hand" {
			value = 4.5
			if !ally && len(foe.Hand) <= 2 {
				value += 1
			}
		} else if id, err := strconv.Atoi(option.Choice); err == nil {
			for _, c := range foe.Delayed {
				if c.ID == id {
					if ally && (c.delayedKind() == "supply_shortage" || c.delayedKind() == "indulgence") {
						value = 12
					}
					if !ally && c.delayedKind() == "lightning" {
						value = 1
					}
				}
			}
			for _, c := range foe.equipment() {
				if c.ID != id {
					continue
				}
				value = float64(aiCardValue(c))
				if ally {
					value = 1
					if c.Kind == "silver_lion" && foe.HP < foe.MaxHP {
						value = 8
					}
				} else if slot := g.Players[seat].slot(c.Kind); take && slot != nil && *slot == nil {
					value += 2
				}
			}
		}
		if value > bestValue {
			bestValue = value
			best = move{Action: "skill", Skill: option.ID, Choice: option.Choice}
		}
	}
	return best, best.Action != ""
}

func aiSupplyAction(id string) bool {
	switch id {
	case "rende", "zhijian", "zhiheng", "zhiheng_jie", "anxu", "ganlu", "dimeng", "fangquan", "mingce", "mingjian",
		"anguo", "yanzhu", "yanyu", "wurong", "zhongjian", "duliang", "kuangbi", "zhige", "jishe",
		"paiyi", "pindi", "wengua", "huaiyi", "xianzhou", "zhanjue", "taoluan":
		return true
	}
	return false
}

func (t aiTactics) supportMove(actions []skillAction, bestScore float64) (move, float64) {
	g, seat := t.game, t.seat
	self := &g.Players[seat]
	drawable := len(g.Deck) + len(g.Discard)
	mates, foes := g.allies(seat), g.enemies(seat)
	allies := append([]int{seat}, mates...)
	handExcess := max(0, len(self.Hand)-g.handLimitFor(seat))
	var best move
	for _, option := range actions {
		id := option.ID
		if !aiSupplyAction(id) || slices.Contains(self.UsedSkills, id) {
			continue
		}
		offer := func(target int, targets, ids []int, score float64) {
			if score <= bestScore {
				return
			}
			if _, valid := g.validSkillCards(seat, option, ids); valid {
				best = move{Action: "skill", Skill: id, Choice: option.Choice, CardIDs: ids, Target: target, Targets: targets}
				bestScore = score
			}
		}
		ids := g.aiSkillCards(seat, option)
		selected, valid := g.validSkillCards(seat, option, ids)
		cost := 0.0
		for _, c := range selected {
			cost += .45 * float64(aiCardValue(c))
		}
		targets := option.EligibleTargets
		if len(targets) == 0 {
			switch option.Aim {
			case "":
				targets = []int{seat}
			case "enemy":
				targets = foes
			default:
				targets = mates
			}
		}
		switch id {
		case "rende", "zhiheng", "zhiheng_jie":
			hand := g.aiPromptMaterial(promptSpec{Seat: seat}, len(self.Hand), false)
			count := len(hand)
			if id == "rende" {
				count = max(handExcess, 2-self.HandGiven)
				for _, mate := range mates {
					if self.HP < 3 || g.Players[mate].HP > 1 || len(g.Players[mate].Hand) != 0 {
						continue
					}
					for _, c := range hand {
						if c.Kind == "jink" || c.Kind == "peach" {
							offer(mate, nil, []int{c.ID}, 2.5+g.aiCardNeed(mate))
							break
						}
					}
				}
			}
			ids = nil
			for _, c := range hand {
				if len(ids) >= count || aiCardValue(c) >= 7 {
					break
				}
				if id == "rende" || aiCardValue(c) <= 5 || !g.canPlay(seat, c) {
					ids = append(ids, c.ID)
				}
			}
			if len(ids) == 0 {
				continue
			}
			if id != "rende" {
				draw := len(ids)
				extra := 0.0
				if id == "zhiheng_jie" && draw == len(self.Hand) {
					draw++
					extra = 1.8
				}
				if min(draw, drawable+len(ids)) >= len(ids) {
					offer(seat, nil, ids, 2.5+.45*float64(len(ids))+extra)
				}
				continue
			}
			for _, mate := range mates {
				value := float64(min(len(ids), handExcess)) * (1 + g.aiCardNeed(mate))
				if self.HP < self.MaxHP && self.HandGiven < 2 && self.HandGiven+len(ids) >= 2 {
					value += t.damageValue(seat, 1)
				}
				offer(mate, nil, ids, value)
			}
		case "zhijian":
			for _, c := range self.Hand {
				if !isEquipKind(c.Kind) {
					continue
				}
				for _, mate := range mates {
					p := &g.Players[mate]
					if p.hasEquip(c.Kind) {
						continue
					}
					value := 3.4 + g.aiCardNeed(mate)
					if slot := self.slot(c.Kind); slot != nil && *slot == nil && self.HP <= 2 && cardByID(c.Kind).Type == typeArmor {
						value -= 2
					}
					if drawable == 0 {
						value -= 2
					}
					offer(mate, nil, []int{c.ID}, value)
				}
			}
		case "anxu", "ganlu", "dimeng":
			receivers := mates
			if id == "ganlu" {
				receivers = allies
			}
			for _, mate := range receivers {
				for _, foe := range foes {
					p, enemy := &g.Players[mate], &g.Players[foe]
					if len(option.EligibleTargets) > 0 && (!slices.Contains(option.EligibleTargets, mate) || !slices.Contains(option.EligibleTargets, foe)) {
						continue
					}
					switch id {
					case "anxu":
						if len(p.Hand) < len(enemy.Hand) {
							offer(mate, []int{mate, foe}, nil, 4.5+g.aiCardNeed(mate))
						}
					case "ganlu":
						delta := len(enemy.equipment()) - len(p.equipment())
						if delta > 0 && g.canGanlu(seat, mate, foe) {
							offer(mate, []int{mate, foe}, nil, 4*float64(delta)+g.aiCardNeed(mate))
						}
					case "dimeng":
						delta := len(enemy.Hand) - len(p.Hand)
						if delta <= 0 || delta > option.Max {
							continue
						}
						payment := g.aiPromptMaterial(promptSpec{Seat: seat, Equipment: true}, delta, false)
						cards := skillCardIDs(payment, func(card) bool { return true })
						if len(cards) != delta {
							continue
						}
						value := 4 * float64(delta)
						for _, c := range payment {
							value -= .4 * float64(aiCardValue(c))
						}
						offer(mate, []int{mate, foe}, cards, value+g.aiCardNeed(mate))
					}
				}
			}
		case "anguo":
			// 先按安国的三个公开条件算出每项收益去向，再比较实际得到的牌、装备和回复。
			for _, target := range g.livingTargets(func(other int) bool { return other != seat }) {
				value := 0.0
				for metric := range 3 {
					count := func(i int) int {
						p := &g.Players[i]
						switch metric {
						case 0:
							return len(p.Hand)
						case 1:
							return p.HP
						default:
							return len(p.equipment())
						}
					}
					recipient := target
					if g.hasOtherSeat(target, func(i int) bool { return count(i) < count(target) }) {
						recipient = seat
						if g.hasOtherSeat(seat, func(i int) bool { return count(i) < count(seat) }) {
							continue
						}
					}
					benefit := 0.0
					switch metric {
					case 0:
						if drawable > 0 {
							benefit = 2 * g.aiCardNeed(recipient)
						}
					case 1:
						if p := &g.Players[recipient]; p.HP < p.MaxHP {
							benefit = t.damageValue(recipient, 1)
						}
					case 2:
						if len(g.Deck) > 0 {
							benefit = 2
						}
					}
					if g.sameTeam(seat, recipient) {
						value += benefit
					} else {
						value -= benefit
					}
				}
				offer(target, nil, nil, value)
			}
		case "yanyu":
			if valid && len(selected) == 1 && drawable > 0 && self.Counters[id] < 2 {
				usable := !g.canPlay(seat, selected[0]) || g.aiAttackTarget(seat) < 0
				score := 0.0
				if usable && len(self.Hand) > 1 {
					score = 3.4
				}
				if self.Counters[id] == 1 && slices.ContainsFunc(allies, func(other int) bool {
					role := g.effectiveRole(other)
					return role != nil && role.Gender == "male"
				}) && (usable || g.canStrike(seat) && len(self.Hand) >= 3) {
					score = 5.5
				}
				offer(seat, nil, ids, score)
			}
		case "huaiyi":
			if color, value := t.huaiyiColor(); color != "" {
				offer(seat, nil, nil, value)
			}
		case "jishe":
			if drawable > 0 && (len(self.Hand) < g.handLimitFor(seat)-1 || len(self.Hand) == 0) {
				offer(seat, nil, ids, 3.3)
			}
		default:
			if !valid {
				continue
			}
			for _, target := range targets {
				p := &g.Players[target]
				friend := g.sameTeam(seat, target)
				score := 0.0
				switch id {
				case "fangquan":
					if friend && !p.FaceDown && len(p.Hand) > 0 && len(ids) > 0 {
						score = 2.5 + .65*float64(min(5, len(p.Hand))) + g.aiCardNeed(target) - cost
					}
				case "mingce":
					if friend && len(ids) > 0 {
						_, attack := t.xuanhuoAim(target, g.collateralVictims(target))
						score = g.aiCardNeed(target) + max(attack, min(1, float64(drawable))*2*g.aiCardNeed(target)) - .5*cost
					}
				case "mingjian":
					if friend && len(self.Hand) > 0 && !p.FaceDown && (self.HP >= 3 || handExcess > 0) {
						score = g.aiCardNeed(target) + .4*float64(len(self.Hand)) + float64(handExcess)
					}
				case "yanzhu", "duliang":
					if !friend {
						score = 3 + min(1, float64(len(p.equipment()))) - .35*float64(len(p.Hand))
						if id == "duliang" {
							score += .65
						}
					}
				case "kuangbi":
					if p.FaceDown || p.hasDelayed("indulgence") || friend && len(p.Hand) > 2 && self.HP > 1 {
						score = 2 + .45*float64(min(3, len(p.Hand)))
					}
				case "zhige":
					if friend && !p.NoSlash && len(p.Hand) > 1 {
						_, attack := t.xuanhuoAim(target, g.collateralVictims(target))
						score = attack - 2
					} else if !friend && len(p.equipment()) > 0 && (p.NoSlash || len(p.Hand) == 0 ||
						!slices.ContainsFunc(g.collateralVictims(target), func(victim int) bool { return g.sameTeam(seat, victim) })) {
						score = 4
					}
				case "paiyi":
					draw := min(2, drawable+1)
					if friend && (target == seat || len(p.Hand)+draw <= len(self.Hand)) {
						score = float64(draw) * 1.7 * g.aiCardNeed(target)
					} else if !friend && p.HP == 1 && len(p.Hand)+draw > len(self.Hand) {
						score = t.attackValue(target, 1) - 2*float64(draw)
					}
				case "pindi":
					count := self.Counters[id] + 1
					if friend && option.Choice == "摸牌" {
						score = 2.4*float64(min(count, drawable))*g.aiCardNeed(target) - cost
					} else if !friend && option.Choice == "弃牌" {
						score = 2.8*float64(min(count, len(p.handAndGear()))) - cost
					}
				case "wengua":
					if friend && drawable > 1 && len(ids) > 0 {
						score = 2.7 + g.aiCardNeed(target) - .55*cost
					}
				case "xianzhou":
					if friend && self.HP < self.MaxHP && len(self.equipment()) > 0 {
						score = 2.0*float64(min(self.MaxHP-self.HP, len(self.equipment()))) + g.aiCardNeed(target)
					}
				case "zhongjian":
					if !friend && len(p.Hand) > 0 && len(ids) > 0 {
						score = 1.2 + .6*float64(min(len(p.Hand), p.HP))
					}
				case "wurong":
					if !friend && len(selected) == 1 {
						jink := t.responseChance(target, "jink", 1)
						if isSlashKind(selected[0].Kind) {
							score = (1 - jink) * max(0, t.attackValue(target, 1)-cost)
						} else {
							score = jink * max(0, 4.2-cost)
						}
					}
				case "zhanjue":
					if !friend && len(self.Hand) <= 2 && len(self.Hand) > 0 {
						score = (1-t.responseChance(target, "slash", 1))*t.attackValue(target, 1) - float64(len(self.Hand))
					}
				case "taoluan":
					if len(selected) == 1 && (len(mates) > 0 || self.HP > 2) {
						if option.Choice == "ex_nihilo" {
							score = 4.8 - cost
						}
						if option.Choice == "snatch" && !friend {
							converted := selected[0]
							converted.Kind, converted.ConvertedBy = "snatch", id
							if next, err := g.cardTarget(seat, converted, target); err == nil && next == target {
								score = 4.8 - cost
							}
						}
						if len(mates) == 0 {
							score -= 2
						}
					}
				}
				offer(target, nil, ids, score)
			}
		}
	}
	return best, bestScore
}

// 怀异只有两色手牌时才能拿牌。舍去较便宜的一色，并计入多拿时的失血。
func (t aiTactics) huaiyiColor() (string, float64) {
	g, seat := t.game, t.seat
	p := &g.Players[seat]
	counts, costs := map[string]int{}, map[string]float64{}
	for _, c := range p.Hand {
		color := g.colorOf(seat, c)
		counts[color]++
		costs[color] += .55 * float64(aiCardValue(c))
	}
	if len(counts) != 2 {
		return "", 0
	}
	foes := g.livingTargets(func(i int) bool { return !g.sameTeam(seat, i) && len(g.Players[i].handAndGear()) > 0 })
	best, bestScore := "", 0.0
	for _, color := range []string{"red", "black"} {
		taken := min(counts[color], len(foes))
		if p.HP <= 2 {
			taken = min(taken, 1)
		}
		if taken <= 0 {
			continue
		}
		score := 4.5*float64(taken) - costs[color]
		if taken >= 2 {
			score -= t.damageValue(seat, 1)
		}
		if score > bestScore {
			best, bestScore = color, score
		}
	}
	return best, bestScore
}
