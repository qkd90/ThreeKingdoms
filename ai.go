package main

import (
	"cmp"
	"fmt"
	"slices"
)

// 只从已经展示牌名的结算或公开快照记录弃牌。实体编号仅用于去重和移出记录。
func (g *room) rememberPublicDiscards(cards ...card) {
	if g.PublicDiscards == nil {
		g.PublicDiscards = make(map[int]string)
	}
	for _, c := range cards {
		g.PublicDiscards[c.ID] = c.Kind
	}
}

func (g *room) discardPublic(cards ...card) {
	before := len(g.Discard)
	for _, c := range cards {
		g.putInDiscard(c.physical())
	}
	if len(g.Discard) > before {
		g.rememberPublicDiscards(g.Discard[before:]...)
	}
}

type publicPass struct {
	Turn      int
	HandCount int
}

type aiTactics struct {
	game       *room
	seat       int
	countCards bool
	remaining  map[string]int
	unseen     int
}

func (g *room) aiTactics(seat, difficulty int) aiTactics {
	t := aiTactics{game: g, seat: seat, countCards: difficulty == aiHell, remaining: make(map[string]int)}
	for _, entry := range fullDeck {
		if g.ThreeVThree == nil || entry.kind != "lightning" {
			t.remaining[entry.kind]++
			t.unseen++
		}
	}
	subtract := func(kind string) {
		if t.remaining[kind] > 0 {
			t.remaining[kind]--
			t.unseen--
		}
	}
	for _, c := range g.Players[seat].Hand {
		if c.ForgedBy == 0 {
			subtract(c.Kind)
		}
	}
	if t.countCards {
		for _, kind := range g.PublicDiscards {
			subtract(kind)
		}
		for i := range g.seatCount() {
			p := &g.Players[i]
			for _, zone := range [][]card{p.equipment(), p.Delayed, p.Fields, p.Buqu} {
				for _, c := range zone {
					if c.ForgedBy == 0 {
						subtract(c.Kind)
					}
				}
			}
		}
		for _, c := range g.GracePool {
			subtract(c.Kind)
		}
	}
	return t
}

// 用公开手牌数和剩余牌数估计至少能出几张响应牌。
func (t aiTactics) responseChance(target int, kind string, need int) float64 {
	g := t.game
	if need <= 0 {
		return 1
	}
	if g.Players[target].YijueTurn == g.TurnNumber+1 {
		return 0
	}
	count := t.remaining[kind]
	if isSlashKind(kind) {
		count = t.remaining["slash"] + t.remaining["fire_slash"] + t.remaining["thunder_slash"]
	}
	switch kind {
	case "jink":
		if g.hasSkill(target, "longdan") {
			count += t.remaining["slash"] + t.remaining["fire_slash"] + t.remaining["thunder_slash"]
		}
		if g.hasSkill(target, "qingguo") {
			count += (t.unseen - count) / 2
		}
	case "slash":
		if g.hasSkill(target, "longdan") {
			count += t.remaining["jink"]
		}
		if g.hasSkill(target, "wusheng") {
			count += (t.unseen - count) / 2
		}
	case "peach":
		if target != g.Turn && g.hasSkill(target, "jijiu") {
			count += (t.unseen - count) / 2
		}
	case "nullification":
		if g.hasSkill(target, "kanpo") {
			count += (t.unseen - count) / 2
		}
	}
	for _, c := range g.Players[target].equipment() {
		if isSlashKind(kind) && g.hasSkill(target, "wusheng") && g.isRed(target, c) ||
			kind == "peach" && target != g.Turn && g.hasSkill(target, "jijiu") && g.isRed(target, c) {
			need--
		}
	}
	if need <= 0 {
		return 1
	}
	if target == t.seat {
		count = 0
		for _, c := range g.Players[target].Hand {
			if c.Kind == kind || kind == "peach" && target != g.Turn && g.hasSkill(target, "jijiu") && g.isRed(target, c) {
				count++
			}
		}
		if count >= need {
			return 1
		}
		return 0
	}
	hand := min(len(g.Players[target].Hand), t.unseen)
	if count < need || hand < need {
		return 0
	}
	// 无放回抽样，最后一格累积达到要求的概率。
	chance := make([]float64, need+1)
	chance[0] = 1
	for drawn := range hand {
		for hits := min(drawn, need-1); hits >= 0; hits-- {
			hit := float64(max(0, count-hits)) / float64(t.unseen-drawn)
			inc := chance[hits] * min(1, hit)
			chance[hits] -= inc
			chance[hits+1] += inc
		}
	}
	probability := chance[need]
	if t.countCards {
		// 放弃响应也可能是在保留手牌，因此只下调概率。
		if pass, ok := g.PublicPasses[target][kind]; ok && g.TurnNumber-pass.Turn <= 1 &&
			len(g.Players[target].Hand) <= pass.HandCount {
			probability *= 0.55
		}
	}
	return probability
}

func (t aiTactics) damageValue(target, damage int) float64 {
	g := t.game
	p := &g.Players[target]
	score := 4.0 * float64(damage)
	switch {
	case p.HP <= damage:
		score += 5 - 3*t.responseChance(target, "peach", damage-p.HP+1)
	case p.HP == damage+1:
		score += 1.5
	}
	for _, skill := range []string{"jieming", "yiji", "fankui", "fangzhu", "ganglie"} {
		if p.HP > damage && g.hasSkill(target, skill) {
			score -= 1
		}
	}
	return score
}

// 组队攻击优先压制能支援队友的对手，同时考虑这次伤害可能带来的收益。
func (g *room) aiAttackPriority(seat, target, damage int) float64 {
	foe := &g.Players[target]
	if foe.HP <= damage || g.sameTeam(seat, target) || len(g.allies(target)) == 0 {
		return 0
	}
	priority := 0.0
	consider := func(skill string) {
		if priority < 0 || skill == "shibei" && foe.Counters["shibei-turn"] == g.TurnNumber+1 ||
			skill == "jiushi" && !foe.FaceDown {
			return
		}
		switch skill {
		case "yiji", "jieming", "fankui", "fankui_jie", "ganglie", "fangzhu", "jianxiong", "jianxiong_jie",
			"quanji", "chengxiang", "enyuan", "yuce", "zhichi", "zhiyu", "huituo", "danxin", "yaoming", "duodao",
			"qingxian", "jixian", "rouxian", "xinsheng", "yinghun", "shangshi", "zaiqi", "miji", "zhuikong", "shibei", "jiushi":
			if g.hasSkill(target, skill) {
				priority = -2
			}
		case "rende", "jijiu", "haoshi", "dimeng", "jieyin", "fangquan", "zhijian", "guzheng", "mingce", "jujian",
			"anxu", "zhiyan", "buyi", "renxin", "chunlao", "mingjian", "xingxue", "wengua", "yanyu", "pindi":
			if g.hasSkill(target, skill) {
				// 队友先打伤这类对手后，后续攻击更倾向继续追击。
				priority = 2.5 + 0.25*float64(min(2, max(0, foe.MaxHP-foe.HP)))
			}
		}
	}
	if role := roleByID(foe.Role); role != nil {
		for _, skill := range role.Skills {
			consider(skill.ID)
		}
	}
	for _, skill := range foe.AcquiredSkills {
		consider(skill)
	}
	consider(foe.IncarnationSkill)
	return priority
}

func (t aiTactics) attackValue(target, damage int) float64 {
	return t.damageValue(target, damage) + t.game.aiAttackPriority(t.seat, target, damage)
}

func (t aiTactics) slashValue(used *card, target, damage int) float64 {
	return t.slashValueFrom(t.seat, used, target, damage)
}

func (t aiTactics) slashValueFrom(seat int, used *card, target, damage int) float64 {
	g := t.game
	self, foe := &g.Players[seat], &g.Players[target]
	ignoreArmor := g.xianzhenAgainst(seat, target) || self.Weapon != nil && self.Weapon.Kind == "qinggang_sword"
	red := used != nil && g.isRed(seat, *used)
	if !ignoreArmor && foe.Armor != nil && foe.Armor.Kind == "renwang_shield" && used != nil && g.isBlack(seat, *used) {
		return 0
	}
	if !ignoreArmor && foe.Armor != nil && foe.Armor.Kind == "vine" {
		if used == nil || !isSlashKind(used.Kind) || used.Kind == "slash" {
			return 0
		}
		if used.Kind == "fire_slash" {
			damage++
		}
	}
	if g.hasSkill(target, "liuli") && len(foe.Hand)+len(foe.equipment()) > 0 {
		for _, ally := range g.allies(seat) {
			if g.distance(target, ally) <= g.attackRange(target) {
				return 0
			}
		}
	}
	cost := 0.0
	if g.hasSkill(target, "xiangle") {
		// 替队友估算时只知道手牌数，不能检查其手中有没有基本牌。
		if len(self.Hand) == 0 || seat == t.seat && !slices.ContainsFunc(self.Hand, func(c card) bool {
			return isBasic(c.Kind) && (used == nil || c.ID != used.ID)
		}) {
			return 0
		}
		cost = 1.8
	}
	if self.Drunk {
		damage++
	}
	if self.Luoyi {
		damage++
	}
	if used != nil && g.hasSkill(seat, "yijue") && foe.YijueTurn == g.TurnNumber+1 && g.effectiveSuit(seat, *used) == heart {
		damage++
	}
	guards := 1
	if g.hasSkill(seat, "wushuang") {
		guards = 2
	}
	if from, to := roleByID(self.Role), roleByID(foe.Role); from != nil && to != nil &&
		(g.hasSkill(seat, "roulin") && to.Gender == "female" || g.hasSkill(target, "roulin") && from.Gender == "female") {
		guards = 2
	}
	dodge := t.responseChance(target, "jink", guards)
	if !ignoreArmor && (foe.Armor != nil && foe.Armor.Kind == "eight_diagram" || foe.Armor == nil && g.hasSkill(target, "bazhen")) {
		dodge = (dodge + t.responseChance(target, "jink", guards-1)) / 2
	}
	if self.Zhaxiang && red && g.hasSkill(seat, "zhaxiang") ||
		g.hasSkill(seat, "liegong") && (len(foe.Hand) >= self.HP || len(foe.Hand) <= g.attackRange(seat)) {
		dodge = 0
	}
	value := (1-dodge)*t.attackValue(target, damage) + dodge - cost
	if g.hasSkill(seat, "jiang") && red {
		value += 2.5
	}
	if g.hasSkill(target, "jiang") && red {
		value -= 1.5
	}
	return value
}

// 一张额外摸牌的收益按一次普通命中的杀估算，收益相同时优先摸牌。
const aiXuanhuoCardValue = 4.0

func (t aiTactics) xuanhuoAim(source int, candidates []int) (int, float64) {
	g := t.game
	best, bestScore := -1, 0.0
	virtual := card{Kind: "slash", Suit: "none"}
	for _, target := range candidates {
		if g.sameTeam(t.seat, target) {
			continue
		}
		score := 0.0
		if !g.Players[source].NoSlash {
			score = t.slashValueFrom(source, &virtual, target, 1)
		}
		if best < 0 || score > bestScore {
			best, bestScore = target, score
		}
	}
	return best, bestScore
}

// drawGainAction 用相对敌方的牌差比较可选摸牌技和正常摸牌。
func (t aiTactics) drawGainAction(actions []skillAction) (move, bool) {
	g, seat := t.game, t.seat
	self := &g.Players[seat]
	drawable := len(g.Deck) + len(g.Discard)
	bestScore := float64(min(g.DrawCount, drawable))
	var best move
	consider := func(action move, score float64) {
		if score > bestScore {
			best, bestScore = action, score
		}
	}
	for _, option := range actions {
		if option.Choice != "draw" {
			continue
		}
		action := move{Action: "skill", Skill: option.ID, Choice: option.Choice}
		switch option.ID {
		case "xuanhuo":
			drawn := min(2, drawable)
			recipients := g.livingTargets(func(other int) bool { return other != seat })
			slices.SortStableFunc(recipients, func(a, b int) int {
				if allyA, allyB := g.sameTeam(seat, a), g.sameTeam(seat, b); allyA != allyB {
					if allyA {
						return -1
					}
					return 1
				}
				return len(g.Players[a].Hand) - len(g.Players[b].Hand)
			})
			for _, target := range recipients {
				p := &g.Players[target]
				victims := g.collateralVictims(target)
				taken := min(2, len(p.Hand)+len(p.equipment())+drawn)
				action.Target = target
				if !g.sameTeam(seat, target) {
					if p.NoSlash || len(victims) == 0 {
						consider(action, float64(2*taken-drawn))
					}
					continue
				}
				_, attack := t.xuanhuoAim(target, victims)
				extraDraw := 0.0
				if taken == 2 && drawable > drawn && g.hasSkill(seat, "enyuan") {
					extraDraw = 1
				}
				consider(action, float64(drawn)+max(extraDraw, attack/aiXuanhuoCardValue))
			}
		case "haoshi":
			drawn := min(g.DrawCount+2, drawable)
			score := drawn
			if hand := len(self.Hand) + drawn; hand > 5 {
				recipients := g.haoshiRecipients(seat)
				if len(recipients) > 0 && !slices.ContainsFunc(recipients, func(other int) bool { return g.sameTeam(seat, other) }) {
					score -= 2 * (hand / 2)
				}
			}
			consider(action, float64(score))
		case "luoyi":
			if t.unseen == 0 {
				continue
			}
			usable := 0
			for kind, remaining := range t.remaining {
				if isBasic(kind) || cardByID(kind).Type == typeWeapon || kind == "duel" {
					usable += remaining
				}
			}
			gain := float64(min(3, drawable)*usable) / float64(t.unseen)
			bonus := 0.0
			for _, c := range self.Hand {
				c = g.effectiveCard(seat, c)
				if !isSlashKind(c.Kind) && c.Kind != "duel" {
					continue
				}
				for _, foe := range g.enemies(seat) {
					if target, err := g.cardTarget(seat, c, foe); err == nil && target == foe {
						if isSlashKind(c.Kind) {
							bonus = max(bonus, (t.slashValue(&c, foe, 2)-t.slashValue(&c, foe, 1))/4)
						} else {
							bonus = max(bonus, 1-t.responseChance(foe, "slash", 1))
						}
					}
				}
			}
			consider(action, gain+bonus)
		case "zaiqi":
			shown := float64(min(self.MaxHP-self.HP+1, drawable))
			heal := min(float64(self.MaxHP-self.HP), shown/4)
			healValue := 1.5
			if self.HP <= 2 {
				healValue = 2.5
			}
			consider(action, shown*.75+heal*healValue)
		case "shuangxiong":
			if drawable == 0 || len(self.Hand) < 3 || self.HP <= 1 {
				continue
			}
			best := 0.0
			for _, foe := range g.enemies(seat) {
				if len(g.Players[foe].Hand) <= 2 || g.Players[foe].HP <= 2 {
					best = max(best, t.attackValue(foe, 1)*(1-t.responseChance(foe, "slash", 1))/4)
				}
			}
			consider(action, 1+best)
		case "tuxi", "tuxi_jie", "qiaobian":
			for _, enemy := range option.EligibleTargets {
				if !g.sameTeam(seat, enemy) {
					action.Targets = append(action.Targets, enemy)
				}
			}
			if len(action.Targets) == 0 {
				continue
			}
			slices.SortStableFunc(action.Targets, func(a, b int) int { return len(g.Players[a].Hand) - len(g.Players[b].Hand) })
			action.Targets = action.Targets[:min(len(action.Targets), max(1, option.Targets))]
			action.Target = action.Targets[0]
			taken := len(action.Targets)
			if option.ID == "qiaobian" {
				action.CardIDs = g.aiSkillCards(seat, option)
				if len(action.CardIDs) == 0 {
					continue
				}
				consider(action, float64(2*taken-len(action.CardIDs)))
			} else {
				consider(action, float64(2*taken+min(g.DrawCount-taken, drawable)))
			}
		}
	}
	return best, best.Action != ""
}

// areaValue 估算群体锦囊的收益。clockwise 为 true 时按顺时针（座位号递减）的结算顺序计算。
func (t aiTactics) areaValue(kind string, black bool, clockwise bool) float64 {
	g, seat := t.game, t.seat
	value, eligible := 0.0, 0
	order := threeVThreeOrder(seat, clockwise)
	for offset := range g.seatCount() {
		target := offset
		if kind == "amazing_grace" {
			target = (seat + offset) % g.seatCount()
		} else if g.ThreeVThree != nil {
			target = order[offset]
		}
		if !g.alive(target) || black && g.hasSkill(target, "weimu") {
			continue
		}
		p := &g.Players[target]
		ally := g.sameTeam(seat, target)
		switch kind {
		case "god_salvation":
			if p.HP < p.MaxHP {
				if ally {
					value += 1.2 * t.damageValue(target, 1)
				} else {
					value -= t.damageValue(target, 1)
				}
			}
		case "amazing_grace":
			benefit := 2.6 - 0.6*float64(min(eligible, 3))
			if target == seat {
				benefit += 0.75
			}
			if ally {
				value += benefit
			} else {
				value -= benefit
			}
			eligible++
		case "savage_assault", "archery_attack":
			if target == seat || kind == "savage_assault" && (g.hasSkill(target, "juxiang") || g.hasSkill(target, "huoshou")) {
				continue
			}
			response := "jink"
			if kind == "savage_assault" {
				response = "slash"
			}
			dodge := t.responseChance(target, response, 1)
			pressure := dodge + (1-dodge)*t.damageValue(target, 1)
			if ally {
				value -= 1.35 * pressure
			} else {
				value += pressure
			}
		}
	}
	return value
}

// aiPeachPlan 判断是否把桃留到其他出牌之后，并找出能保住关键手牌的一张桃。
func (g *room) aiPeachPlan(seat int) (delay bool, beforeDiscard int) {
	self := &g.Players[seat]
	lostHP := self.MaxHP - self.HP
	if self.HP <= 1 || lostHP <= 0 {
		return false, 0
	}
	delay = g.hasSkill(seat, "yinghun") || g.hasSkill(seat, "shangshi") ||
		lostHP >= 2 && g.hasSkill(seat, "zaiqi") ||
		g.hasSkill(seat, "miji") && len(g.allies(seat)) > 0
	if !delay || g.discardExcess(seat) == 0 {
		return delay, 0
	}

	// 对照当前弃牌和用桃后的弃牌，沿用牌局的手牌上限、免弃条件和选牌顺序。
	discard := g.autoDiscardIDs(seat)
	healed := *g
	healed.Players[seat].HP++
	bestValue := 0
	for i, peach := range self.Hand {
		if g.effectiveCard(seat, peach).Kind != "peach" || !g.canPlay(seat, peach) {
			continue
		}
		healed.Players[seat].Hand = slices.Delete(slices.Clone(self.Hand), i, i+1)
		after := healed.autoDiscardIDs(seat)
		value := 0
		spendsKeptPeach := !slices.Contains(discard, peach.ID)
		for _, c := range self.Hand {
			if c.ID == peach.ID || !slices.Contains(discard, c.ID) || slices.Contains(after, c.ID) {
				continue
			}
			// 消耗原本能保留的一张桃时，等量换留的桃按同价值处理。
			if spendsKeptPeach && c.Kind == "peach" {
				spendsKeptPeach = false
				continue
			}
			if worth := aiCardValue(c); worth >= 7 {
				value += worth
			}
		}
		if value > bestValue {
			bestValue, beforeDiscard = value, peach.ID
		}
	}
	return true, beforeDiscard
}

func (t aiTactics) cardMove(delayPeach bool) (move, float64) {
	g, seat := t.game, t.seat
	self := &g.Players[seat]
	foes := g.enemies(seat)
	var best move
	bestScore, drawBonus := 0.0, 0.0
	hasDrawCombo, equipping := g.aiHasDrawCombo(seat), false
	consider := func(m move, score float64) {
		if score > 0 || equipping {
			score += drawBonus
		}
		if score > bestScore {
			best, bestScore = m, score
		}
	}
	slashes := 0
	for _, c := range self.Hand {
		c = g.effectiveCard(seat, c)
		if isSlashKind(c.Kind) {
			slashes++
		}
	}
	equipValue := func(c card) float64 {
		switch cardByID(c.Kind).Type {
		case typeArmor:
			value := 6.0
			if self.HP < 3 {
				value += 2
			}
			if g.hasSkill(seat, "bazhen") {
				value -= 3
			}
			return value
		case typeHorseUp:
			return 6
		case typeHorseDown:
			return 5
		case typeTreasure:
			if c.Kind == "forge_case" {
				return 6
			}
			return 4.5
		case typeWeapon:
			value := 2.75
			inRange := false
			for _, foe := range foes {
				if g.distance(seat, foe) <= weaponRange(c.Kind) {
					inRange = true
					value += 1.2
					if c.Kind == "qinggang_sword" && g.Players[foe].Armor != nil {
						value += 2
					}
				}
			}
			if c.Kind == "crossbow" && inRange && !g.hasSkill(seat, "paoxiao") {
				value += float64(max(0, slashes-1+self.SlashUsed)) * 3
			}
			return value
		}
		return 0
	}
	for _, c := range self.Hand {
		if !g.canPlay(seat, c) {
			continue
		}
		c = g.effectiveCard(seat, c)
		equipping = isEquipKind(c.Kind)
		if hasDrawCombo {
			drawBonus = g.aiCardDrawBonus(seat, c)
		}
		m := move{Action: "play", CardID: c.ID}
		switch c.Kind {
		case "ex_nihilo":
			consider(m, 13)
		case "peach":
			if !delayPeach {
				consider(m, 7+t.damageValue(seat, 1))
			}
		case "god_salvation", "amazing_grace", "savage_assault", "archery_attack":
			black := g.isBlack(seat, c)
			consider(m, t.areaValue(c.Kind, black, false)-1)
			if g.ThreeVThree != nil && c.Kind != "amazing_grace" {
				// 逆时针是默认方向，再比较改选顺时针（座位号递减）的收益。
				m.Direction = "clockwise"
				consider(m, t.areaValue(c.Kind, black, true)-1)
			}
		case "slash", "fire_slash", "thunder_slash", "duel", "snatch", "dismantlement", "indulgence", "supply_shortage", "collateral":
			var slashTargets []int
			for _, target := range foes {
				if resolved, err := g.cardTarget(seat, c, target); err != nil || resolved != target {
					continue
				}
				m.Target = target
				foe := &g.Players[target]
				score := 0.0
				switch c.Kind {
				case "slash", "fire_slash", "thunder_slash":
					score = t.slashValue(&c, target, 1)
					if score > 0.5 {
						slashTargets = append(slashTargets, target)
					}
				case "duel":
					guards := 1
					if g.hasSkill(seat, "wushuang") {
						guards = 2
					}
					block := t.responseChance(target, "slash", guards)
					score = (1-block)*t.attackValue(target, 1) + block*float64(min(slashes, 2)-1)
					if foe.HP > 1 && slashes == 0 && block > 0.75 {
						score = 0
					}
				case "snatch", "dismantlement":
					score = 3.5
					if foe.Armor != nil || foe.Weapon != nil || len(foe.Hand) <= 2 {
						score += 1.2
					}
					if len(foe.Delayed) > 0 {
						score -= float64(len(foe.Delayed)) / float64(g.areaCardCount(target)) * 4
					}
					if c.Kind == "snatch" {
						score += 2.5
					}
				case "indulgence", "supply_shortage":
					if !foe.hasDelayed(c.Kind) {
						score = 3.5 + 0.35*float64(min(7, len(foe.Hand)))
						if c.Kind == "indulgence" && !foe.FaceDown {
							score += 1.5
						}
					}
				case "collateral":
					for _, victim := range g.collateralVictims(target) {
						if g.sameTeam(seat, victim) {
							continue
						}
						m.Targets = []int{target, victim}
						consider(m, 4+t.attackValue(victim, 1)/4)
					}
				}
				if t.countCards && !isSlashKind(c.Kind) && c.Kind != "collateral" {
					// 对方无懈可击的机会越高，锦囊越适合作为试探。
					score *= 1 - 0.35*t.responseChance(target, "nullification", 1)
				}
				consider(m, score)
			}
			if limit := g.maxSlashTargets(seat, c.Kind); isSlashKind(c.Kind) && limit > 1 && len(slashTargets) > 1 {
				slices.SortStableFunc(slashTargets, func(a, b int) int {
					return cmp.Compare(t.slashValue(&c, b, 1), t.slashValue(&c, a, 1))
				})
				m.Targets = slashTargets[:min(limit, len(slashTargets))]
				if len(m.Targets) > g.slashTargetLimit(seat, c.Kind) && !slices.Contains(m.Targets, self.XianzhenTarget-1) {
					continue
				}
				m.Target = m.Targets[0]
				score := 0.0
				for _, target := range m.Targets {
					score += t.slashValue(&c, target, 1)
				}
				consider(m, score)
			}
		default:
			if slot := self.slot(c.Kind); slot != nil {
				value := equipValue(c)
				if *slot != nil {
					value -= equipValue(**slot) + 1.5
				}
				consider(m, value)
			}
		}
	}
	return best, bestScore
}

func (t aiTactics) play() move {
	g, seat := t.game, t.seat
	self := &g.Players[seat]
	delayPeach, beforeDiscard := g.aiPeachPlan(seat)
	best, bestScore := t.cardMove(delayPeach)
	actions := g.skillActions(seat)
	if support, score := t.supportMove(actions, bestScore); support.Action != "" {
		best, bestScore = support, score
	}
	for _, option := range actions {
		if aiSupplyAction(option.ID) || slices.Contains(self.UsedSkills, option.ID) {
			continue
		}
		ids := g.packAICards(seat, option)
		selected, valid := g.validSkillCards(seat, option, ids)
		if !valid || packSkills[option.ID] != nil && packSkills[option.ID].Valid != nil && !packSkills[option.ID].Valid(g, seat, option, selected) {
			continue
		}
		cost := 0.0
		for _, c := range selected {
			cost += 0.45 * float64(aiCardValue(c))
		}
		targets := option.EligibleTargets
		if len(targets) == 0 {
			switch option.Aim {
			case "enemy", "any":
				targets = g.enemies(seat)
			case "other":
				targets = g.allies(seat)
			case "male":
				for _, candidate := range append([]int{seat}, g.allies(seat)...) {
					if role := roleByID(g.Players[candidate].Role); role != nil && role.Gender == "male" {
						targets = append(targets, candidate)
					}
				}
			case "":
				targets = []int{seat}
			}
		}
		for _, target := range targets {
			m := move{Action: "skill", Skill: option.ID, Choice: option.Choice, CardIDs: ids, Target: target}
			p := &g.Players[target]
			ally := g.sameTeam(seat, target)
			score := 0.0
			switch option.ID {
			case "xianzhen":
				if !ally && len(self.Hand) >= 2 && slices.ContainsFunc(self.Hand, func(c card) bool { return c.rank() >= 10 }) {
					score = 6.5
				}
			case "sanyao":
				if !ally {
					score = t.attackValue(target, 1) - cost
				}
			case "qice":
				qiceCost := cost
				for _, c := range self.Hand {
					qiceCost += .8 * float64(aiCardValue(c))
				}
				switch option.Choice {
				case "ex_nihilo":
					score = 10 - qiceCost
				case "god_salvation", "savage_assault", "archery_attack", "amazing_grace":
					score = t.areaValue(option.Choice, g.isBlack(seat, g.qiceCard(seat, option.Choice)), false) - qiceCost
				case "snatch", "dismantlement", "duel":
					if !ally {
						score = 5.5 - qiceCost
						if option.Choice == "duel" {
							score += g.aiAttackPriority(seat, target, 1) * (1 - t.responseChance(target, "slash", 1))
						}
					}
				}
			case "lihuo":
				if !ally {
					converted := selected[0]
					converted.Kind = "fire_slash"
					score = t.slashValue(&converted, target, 1) - 2
					m.Targets = []int{target}
					if option.Targets > 1 {
						for _, other := range option.EligibleTargets {
							if other != target && !g.sameTeam(seat, other) && t.slashValue(&converted, other, 1) > 1 {
								m.Targets = append(m.Targets, other)
								score += t.slashValue(&converted, other, 1)
								break
							}
						}
					}
				}
			case "gongqi":
				if isEquipKind(selected[0].Kind) {
					score = 4 - cost
				}
				if g.aiAttackTarget(seat) < 0 && slices.ContainsFunc(self.Hand, func(c card) bool {
					return c.ID != selected[0].ID && isSlashKind(c.Kind)
				}) {
					score = 6 - cost
				}
			case "jiefan":
				targets := append([]int{seat}, g.allies(seat)...)
				for _, receiver := range targets {
					benefit := 0.0
					for other := range g.seatCount() {
						if g.alive(other) && other != receiver && g.distance(other, receiver) <= g.attackRange(other) {
							benefit += 2
						}
					}
					if benefit > score && (g.Players[receiver].HP <= 2 || benefit >= 4) {
						m.Target, score = receiver, benefit
					}
				}
			case "junxing":
				if !ally && !p.FaceDown {
					score = 4 - cost
				}
			case "mieji", "danshou":
				if !ally {
					score = 4 - cost
				}
			case "fencheng":
				for other := range g.seatCount() {
					if other == seat || !g.alive(other) {
						continue
					}
					loss := t.damageValue(other, 2)
					if len(g.Players[other].handAndGear()) > 0 {
						loss *= 0.45
					}
					if g.sameTeam(seat, other) {
						score -= loss
					} else {
						score += loss
					}
				}
				score -= 3
			case "fuhun", "xiansi-slash":
				if !ally {
					if resolved, err := g.cardTarget(seat, card{Kind: "slash"}, target); err == nil && resolved == target {
						score = t.slashValue(nil, target, 1) - cost
					}
				}
			case "wusheng", "longdan", "spear":
				var used *card
				c := card{Kind: "slash", Suit: club}
				if option.ID != "spear" {
					c = selected[0]
					c.Kind, c.OriginalKind, c.ConvertedBy = "slash", selected[0].Kind, option.ID
					used = &c
				}
				if resolved, err := g.cardTarget(seat, c, target); err == nil && resolved == target {
					score = t.slashValue(used, target, 1) - cost
					if option.ID == "longdan" && len(p.Hand) > 0 && g.hasSkill(seat, "chongzhen") {
						score += 3
					}
				}
			case "luanji":
				score = t.areaValue("archery_attack", g.isBlack(seat, selected[0]), false) - cost
			case "jieyin":
				if ally {
					score = t.damageValue(target, 1) - cost
					if self.HP < self.MaxHP {
						score += 5
					}
				}
			case "kurou":
				if self.HP >= 3 || self.HP == 2 && g.hasSkill(seat, "zhaxiang") && len(g.allies(seat)) > 0 {
					score = 5.5 - cost
				}
			case "gongxin":
				if !ally {
					score = 5.5
				}
			case "huoji":
				if !ally && len(p.Hand) > 0 {
					var suits [4]bool
					for _, c := range self.Hand {
						if c.ID != ids[0] {
							suits[suitOrder[g.effectiveSuit(seat, c)]] = true
						}
					}
					for _, present := range suits {
						if present {
							score += t.attackValue(target, 1) / 4
						}
					}
					score -= cost + 1
				}
			case "qiangxi":
				if !ally {
					penalty := cost
					if option.Choice == "mounted" {
						penalty = 4
					}
					if option.Choice == "hp" {
						penalty = t.damageValue(seat, 1) + 1
						if self.HP <= 1 {
							continue
						}
					}
					score = t.attackValue(target, 1) - penalty
				}
			case "yijue", "fanjian":
				if !ally {
					score = 4.5 - cost
					if p.HP <= 1 {
						score += 1.5
					}
				}
			case "tiaoxin":
				if !ally && g.areaCardCount(target) > 0 {
					attack := t.responseChance(target, "slash", 1)
					score = 4.5 * (1 - attack)
					if t.responseChance(seat, "jink", 1) == 0 {
						score -= attack * t.damageValue(seat, 1)
					}
				}
			case "luanwu":
				for other := range g.seatCount() {
					if other == seat || !g.alive(other) {
						continue
					}
					strike := 0.0
					if len(g.chaosTargets(other)) > 0 {
						strike = t.responseChance(other, "slash", 1)
					}
					damage := t.damageValue(other, 1) * (1 - strike)
					if g.sameTeam(seat, other) {
						score -= 1.35 * damage
					} else {
						score += damage - strike*t.damageValue(seat, 1)
					}
				}
				score -= 2.5
			case "quhu", "tianyi":
				if !ally && len(p.Hand) > 0 && cardRank(selected[0]) >= 10 {
					if option.ID == "quhu" {
						for _, enemy := range g.enemies(seat) {
							if enemy != target && g.distance(target, enemy) <= g.attackRange(target) {
								score = max(score, t.attackValue(enemy, 1)-cost)
							}
						}
					} else if g.canStrike(seat) && slices.ContainsFunc(self.Hand, func(c card) bool {
						return isSlashKind(c.Kind) && c.ID != selected[0].ID
					}) {
						score = 3 + 0.75*float64(cardRank(selected[0])-10) - cost/2
					}
				}
			case "qixi", "jixi":
				if !ally {
					score = 5.5 - cost
				}
			case "duanliang", "guose":
				kind := "supply_shortage"
				if option.ID == "guose" {
					kind = "indulgence"
				}
				if !ally && (option.ID == "duanliang" || g.canIndulge(seat, target)) &&
					!p.hasDelayed(kind) {
					score = 4.5 - cost
				}
			case "chuli", "lijian":
				if ally {
					continue
				}
				m.Targets = []int{target}
				factions := map[string]bool{}
				if role := roleByID(p.Role); role != nil {
					factions[role.Kingdom] = true
				}
				for _, enemy := range option.EligibleTargets {
					if enemy == target || g.sameTeam(seat, enemy) {
						continue
					}
					if option.ID == "lijian" {
						if !g.hasSkill(enemy, "kongcheng") || len(g.Players[enemy].Hand) > 0 {
							m.Targets = append(m.Targets, enemy)
							score = t.attackValue(enemy, 1) + 2 - cost
							break
						}
					} else if role := roleByID(g.Players[enemy].Role); role != nil && !factions[role.Kingdom] {
						m.Targets = append(m.Targets, enemy)
						factions[role.Kingdom] = true
					}
				}
				if option.ID == "chuli" {
					score = 3*float64(len(m.Targets)) - cost
				}
			case "lianhuan", hulaoRecast:
				if option.Choice == "" && len(g.Deck) > 0 {
					score = 3.25 - cost
				}
			case hulaoRally:
				score = 15 - cost
			case "shuangxiong":
				if !ally && (len(p.Hand) == 0 || t.responseChance(target, "slash", 1) < 0.45) {
					score = t.attackValue(target, 1)*(1-t.responseChance(target, "slash", 1)) - cost
				}
			case "jiuchi":
				for _, c := range self.Hand {
					if c.ID == ids[0] || !isSlashKind(c.Kind) || !g.canPlay(seat, c) {
						continue
					}
					for _, foe := range g.enemies(seat) {
						if resolved, err := g.cardTarget(seat, c, foe); err == nil && resolved == foe && t.slashValue(&c, foe, 1) > 1 {
							score = max(score, t.slashValue(&c, foe, 2)-cost)
						}
					}
				}
			default:
				if value, ok := g.packSkillScore(t, option, selected, &m); ok {
					score = value
				}
			}
			if score > bestScore {
				best, bestScore = m, score
			}
		}
	}
	if best.Action == "" {
		if beforeDiscard != 0 {
			return move{Action: "play", CardID: beforeDiscard}
		}
		return move{Action: "end", DiscardID: g.autoDiscardIDs(seat)}
	}
	return best
}

func (g *room) aiWantsNullify(seat int) bool {
	aim, kind := g.PendingAim, g.PendingDeclared
	if kind == "god_salvation" && g.Players[aim].HP >= g.Players[aim].MaxHP {
		return false
	}
	beneficial := kind == "ex_nihilo" || kind == "god_salvation" || kind == "amazing_grace" ||
		kind == "iron_chain" && g.Players[aim].Chained
	wantEffect := g.sameTeam(seat, aim) == beneficial
	return wantEffect != (g.PendingNullCount%2 == 0)
}

// aiWantsDamage 在能利用受伤收益时保留响应牌，只使用本席手牌和桌面公开信息。
func (g *room) aiWantsDamage(seat, difficulty int) bool {
	source, kind, damage := g.PendingSource, g.PendingKind, g.PendingDamage
	if !g.Pending || g.PendingTarget != seat || !g.alive(source) || g.sameTeam(seat, source) {
		return false
	}
	self, attacker := &g.Players[seat], &g.Players[source]
	switch kind {
	case "strike":
		if g.PendingNature != "" {
			kind = g.PendingNature
		}
	case "duel":
		if attacker.HP == 1 || len(attacker.Hand) == 0 {
			return false
		}
		if attacker.Luoyi {
			damage++
		}
	case "archery", "savage":
	case "fanjian":
		damage = 1
	default:
		return false
	}
	// 至少保留两点体力。已知可能增伤、改换伤害效果或波及队友时保留防御。
	if damage != 1 || self.HP-damage < 2 || g.zishouPrevents(source, seat) {
		return false
	}
	drawable := len(g.Deck) + len(g.Discard)
	if kind == "fanjian" || g.jueqingApplies(source) {
		return g.hasSkill(seat, "zhaxiang") && drawable >= 2
	}
	if g.hasSkill(source, "zhiman") ||
		kind == "fire" && self.Armor != nil && self.Armor.Kind == "vine" {
		return false
	}
	if g.PendingKind == "strike" {
		if g.hasSkill(source, "anjian") && g.distance(seat, source) > g.attackRange(seat) {
			return false
		}
		if weapon := attacker.Weapon; kind == "strike" && weapon != nil {
			if weapon.Kind == "guding_blade" && len(self.Hand) == 0 ||
				weapon.Kind == "ice_sword" && len(self.Hand)+len(self.equipment()) >= 2 ||
				weapon.Kind == "kylin_bow" && (self.HorsePlus != nil || self.HorseMinus != nil) {
				return false
			}
		}
	}
	if self.Chained && (kind == "fire" || kind == "thunder") {
		for _, ally := range g.allies(seat) {
			if g.Players[ally].Chained {
				return false
			}
		}
	}
	if g.hasSkill(seat, "shibei") {
		return self.Counters["shibei-turn"] != g.TurnNumber+1
	}

	benefit, minimum := 0, 4
	if difficulty >= aiExpert {
		minimum = 3
	}
	if source == g.Turn && len(attacker.Hand) > 0 && (g.hasSkill(source, "paoxiao") || g.hasSkill(source, "paoxiao_jie") ||
		attacker.Weapon != nil && attacker.Weapon.Kind == "crossbow") {
		minimum++
	}
	if g.hasSkill(seat, "yiji") || g.hasSkill(seat, "yiji_jie") {
		benefit += 2 * min(2, drawable)
	}
	if g.hasSkill(seat, "chengxiang") || g.hasSkill(seat, "chengxiang_jie") {
		benefit += min(4, drawable)
	}
	if g.hasSkill(seat, "quanji") && drawable > 0 {
		benefit += 3
		if len(self.Fields) == 2 && !g.hasSkill(seat, "paiyi") {
			benefit++
		}
	}
	if g.hasSkill(seat, "quanji_jie") && drawable > 0 && g.alive(g.Turn) && !g.sameTeam(seat, g.Turn) && len(g.Players[g.Turn].Hand) > 0 {
		benefit += 4
	}
	jieJianxiong := g.hasSkill(seat, "jianxiong_jie") || g.hasSkill(seat, "jianxiong_jie2")
	if jieJianxiong && drawable > 0 {
		benefit += 2
	}
	if used := g.LastDamageCard; used != nil && (g.hasSkill(seat, "jianxiong") || jieJianxiong) {
		if _, visible := g.PublicDiscards[used.ID]; visible {
			benefit += 3
		} else if used.Material != nil && slices.ContainsFunc(*used.Material, func(c card) bool {
			_, visible := g.PublicDiscards[c.ID]
			return visible
		}) {
			benefit += 3
		}
	}
	sourceGear := len(attacker.equipment())
	if (g.hasSkill(seat, "fankui") || g.hasSkill(seat, "fankui_jie") || g.hasSkill(seat, "fankui_jie2")) && len(attacker.Hand)+sourceGear > 0 {
		benefit += 3 + min(sourceGear, 1)
	}
	if g.hasSkill(seat, "huituo") && drawable >= 2 {
		benefit += 3
	}
	if g.hasSkill(seat, "zhiyu") && drawable > 0 {
		benefit += 2
		if len(self.Hand) <= 1 && len(attacker.Hand) > 0 {
			benefit++
		}
	}
	if g.hasSkill(seat, "ganglie") && drawable > 0 && (attacker.HP == 1 || len(attacker.Hand)+sourceGear > 0) {
		benefit += 3
	}
	if g.hasSkill(seat, "enyuan") {
		benefit += 3
		if attacker.HP == 1 {
			benefit++
		}
	}
	if g.hasSkill(seat, "yuce") && len(self.Hand) > 0 {
		benefit += 2
		if len(attacker.Hand) == 0 {
			benefit += 2
		}
	}
	if g.hasSkill(seat, "zhichi") && g.Turn != seat && self.ZhichiTurn != g.TurnNumber+1 {
		benefit += 3
	}
	if g.hasSkill(seat, "jieming") && drawable > 0 {
		cards := 0
		for _, target := range append([]int{seat}, g.allies(seat)...) {
			p := &g.Players[target]
			cards = max(cards, min(5, p.MaxHP)-len(p.Hand))
		}
		benefit += 2 * min(cards, drawable)
	}
	if g.hasSkill(seat, "fangzhu") {
		lostHP, best := self.MaxHP-self.HP+damage, 0
		for target := range g.seatCount() {
			if target != seat && g.alive(target) {
				ally, faceDown := g.sameTeam(seat, target), g.Players[target].FaceDown
				switch {
				case ally && faceDown:
					best = max(best, 3+min(lostHP, drawable))
				case !ally && !faceDown:
					best = max(best, 4-min(lostHP, drawable))
				}
			}
		}
		benefit += best
	}
	if g.hasSkill(source, "kuanggu") && g.distance(source, seat) <= 1 {
		minimum += 2
	}
	return benefit >= minimum
}

// 其余响应继续使用现有的出牌和技能策略。
func (t aiTactics) response() (move, bool) {
	g, seat := t.game, t.seat
	self := &g.Players[seat]
	pass := move{Action: "accept"}
	switch g.PendingKind {
	case "grace":
		var best card
		bestValue := 0
		for _, c := range g.GracePool {
			value := aiCardValue(c)
			if c.Kind == "ex_nihilo" {
				value = 10
			}
			if self.HP <= 2 && (c.Kind == "jink" || c.Kind == "peach") {
				value += 4
			}
			if value > bestValue {
				best, bestValue = c, value
			}
		}
		if best.ID != 0 {
			return move{Action: "grace", CardID: best.ID}, true
		}
	case "gongxin":
		// 攻心窗口已经为发动技能的角色展示了这些手牌。
		var best card
		bestValue := 0
		for _, c := range g.view(seat).RevealedHand {
			candidate := card{ID: c.ID, Kind: c.Kind}
			if c.Suit == heart && aiCardValue(candidate) > bestValue {
				best, bestValue = candidate, aiCardValue(candidate)
			}
		}
		if best.ID != 0 {
			return move{Action: "skill", Skill: "gongxin", Choice: fmt.Sprintf("discard:%d", best.ID)}, true
		}
	case "nullify":
		aim := g.PendingAim
		kind := g.PendingDeclared
		if aim == seat && g.PendingNullCount%2 == 0 && (kind == "archery_attack" || kind == "savage_assault") {
			guard := "jink"
			if kind == "savage_assault" {
				guard = "slash"
			}
			if slices.ContainsFunc(self.Hand, func(c card) bool { return c.Kind == guard }) {
				return pass, true
			}
		}
	case "strike", "archery", "duel", "savage":
		if g.PendingGuard > 1 {
			count := 0
			for _, c := range self.Hand {
				if g.canPlay(seat, c) {
					count++
				}
			}
			for _, c := range self.equipment() {
				if g.canRespondWithEquipment(seat, c) {
					count++
				}
			}
			hasArmorResponse := slices.ContainsFunc(g.skillActions(seat), func(action skillAction) bool {
				return action.ID == "eight_diagram" || action.ID == "bazhen"
			})
			if count < g.PendingGuard && !hasArmorResponse && !g.hasSkill(seat, "lianying") && !g.hasSkill(seat, "yajiao") && !g.hasSkill(seat, "chongzhen") {
				return pass, true
			}
		}
	case "collateral", "tiaoxin":
		aim := g.PendingAim
		if g.PendingKind == "tiaoxin" {
			aim = g.PendingSource
		}
		if g.sameTeam(seat, aim) {
			return pass, true
		}
	case "yijue":
		var best card
		bestValue := 0
		for _, c := range self.Hand {
			value := 12 - aiCardValue(c)
			if g.isRed(seat, c) {
				value += 6
			}
			if value > bestValue {
				best, bestValue = c, value
			}
		}
		if best.ID != 0 {
			return move{Action: "play", CardID: best.ID}, true
		}
	case "benghuai":
		choice := "hp"
		if self.HP < self.MaxHP {
			choice = "max-hp"
		}
		return move{Action: "skill", Skill: "benghuai", Choice: choice}, true
	case "fanjian":
		cost := 0.0
		for _, c := range append(slices.Clone(self.Hand), self.equipment()...) {
			if g.effectiveSuit(seat, c) == g.PendingDeclared {
				cost += 0.45 * float64(aiCardValue(c))
			}
		}
		if self.HP > 1 && cost > t.damageValue(seat, 1) {
			return pass, true
		}
		return move{Action: "skill", Skill: "fanjian", Choice: "discard-suit"}, true
	case "jieming", "fangzhu":
		best, highest := -1, 0
		drawable := len(g.Deck) + len(g.Discard)
		for _, option := range g.skillActions(seat) {
			for _, target := range option.EligibleTargets {
				p := &g.Players[target]
				ally := g.sameTeam(seat, target)
				score := 0
				if g.PendingKind == "jieming" && ally {
					score = min(drawable, min(5, p.MaxHP)-len(p.Hand))
				}
				if g.PendingKind == "fangzhu" && ally == p.FaceDown {
					draw := min(self.MaxHP-self.HP, drawable)
					if ally {
						score = 3 + draw
					} else {
						score = 4 - draw
					}
				}
				if score > highest {
					best, highest = target, score
				}
			}
		}
		if best >= 0 {
			return move{Action: "skill", Skill: g.PendingKind, Target: best}, true
		}
		return pass, true
	case "guhuo":
		if t.remaining[g.PendingDeclared] == 0 || self.HP > 2 && !g.sameTeam(seat, g.PendingSource) {
			return move{Action: "question"}, true
		}
		return pass, true
	}
	return move{}, false
}
