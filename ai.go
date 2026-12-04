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
	g.Discard = append(g.Discard, cards...)
	g.rememberPublicDiscards(cards...)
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
	for _, entry := range standardDeck {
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
		subtract(c.Kind)
	}
	if t.countCards {
		for _, kind := range g.PublicDiscards {
			subtract(kind)
		}
		for i := range g.seatCount() {
			p := &g.Players[i]
			for _, zone := range [][]card{p.equipment(), p.Delayed, p.Fields, p.Buqu} {
				for _, c := range zone {
					subtract(c.Kind)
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
	switch kind {
	case "jink":
		if g.hasSkill(target, "longdan") {
			count += t.remaining["slash"]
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
		if kind == "slash" && g.hasSkill(target, "wusheng") && g.isRed(target, c) ||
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
		if g.ThreeVThree != nil && target%threeVThreeTeamSize == 0 {
			score += 7
		}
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

func (t aiTactics) slashValue(used *card, target, damage int) float64 {
	g, seat := t.game, t.seat
	self, foe := &g.Players[seat], &g.Players[target]
	ignoreArmor := self.Weapon != nil && self.Weapon.Kind == "qinggang_sword"
	red := used != nil && g.isRed(seat, *used)
	if !ignoreArmor && foe.Armor != nil && foe.Armor.Kind == "renwang_shield" && used != nil && !red {
		return 0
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
		if !slices.ContainsFunc(self.Hand, func(c card) bool {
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
	value := (1-dodge)*t.damageValue(target, damage) + dodge - cost
	if g.hasSkill(seat, "jiang") && red {
		value += 2.5
	}
	if g.hasSkill(target, "jiang") && red {
		value -= 1.5
	}
	return value
}

func (t aiTactics) areaValue(kind string, black bool, reverse bool) float64 {
	g, seat := t.game, t.seat
	value, eligible := 0.0, 0
	order := threeVThreeOrder(seat, reverse)
	for offset := range g.seatCount() {
		target := offset
		if g.ThreeVThree != nil {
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

func (t aiTactics) cardMove() (move, float64) {
	g, seat := t.game, t.seat
	self := &g.Players[seat]
	foes := g.enemies(seat)
	var best move
	bestScore := 0.0
	consider := func(m move, score float64) {
		if score > bestScore {
			best, bestScore = m, score
		}
	}
	slashes := 0
	for _, c := range self.Hand {
		if c.Kind == "slash" {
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
		m := move{Action: "play", CardID: c.ID}
		switch c.Kind {
		case "ex_nihilo":
			consider(m, 13)
		case "peach":
			consider(m, 7+t.damageValue(seat, 1))
		case "god_salvation", "amazing_grace", "savage_assault", "archery_attack":
			black := g.isBlack(seat, c)
			consider(m, t.areaValue(c.Kind, black, false)-1)
			if g.ThreeVThree != nil {
				m.Direction = "counterclockwise"
				consider(m, t.areaValue(c.Kind, black, true)-1)
			}
		case "slash", "duel", "snatch", "dismantlement", "indulgence", "supply_shortage", "collateral":
			var slashTargets []int
			for _, target := range foes {
				if resolved, err := g.cardTarget(seat, c, target); err != nil || resolved != target {
					continue
				}
				m.Target = target
				foe := &g.Players[target]
				score := 0.0
				switch c.Kind {
				case "slash":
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
					score = (1-block)*t.damageValue(target, 1) + block*float64(min(slashes, 2)-1)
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
					if !slices.ContainsFunc(foe.Delayed, func(old card) bool { return old.Kind == c.Kind }) {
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
						consider(m, 4+t.damageValue(victim, 1)/4)
					}
				}
				if t.countCards && c.Kind != "slash" && c.Kind != "collateral" {
					// 对方无懈可击的机会越高，锦囊越适合作为试探。
					score *= 1 - 0.35*t.responseChance(target, "nullification", 1)
				}
				consider(m, score)
			}
			if limit := g.maxSlashTargets(seat); c.Kind == "slash" && limit > 1 && len(slashTargets) > 1 {
				slices.SortStableFunc(slashTargets, func(a, b int) int {
					return cmp.Compare(t.slashValue(&c, b, 1), t.slashValue(&c, a, 1))
				})
				m.Targets = slashTargets[:min(limit, len(slashTargets))]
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
	best, bestScore := t.cardMove()
	for _, option := range g.skillActions(seat) {
		if slices.Contains(self.UsedSkills, option.ID) {
			continue
		}
		ids := g.aiSkillCards(seat, option)
		switch option.ID {
		case "zhiheng", "rende":
			hand := slices.Clone(self.Hand)
			slices.SortStableFunc(hand, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			ids = nil
			for _, c := range hand {
				if option.ID == "rende" && len(ids) == max(1, 2-self.HandGiven) {
					break
				}
				if c.Kind == "ex_nihilo" || c.Kind == "peach" || c.Kind == "jink" || c.Kind == "nullification" {
					continue
				}
				if option.ID == "rende" || aiCardValue(c) <= 5 || c.Kind == "slash" && !g.canPlay(seat, c) {
					ids = append(ids, c.ID)
				}
			}
		}
		selected, valid := g.validSkillCards(seat, option, ids)
		if !valid {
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
			case "wusheng", "longdan", "spear":
				var used *card
				c := card{Kind: "slash", Suit: club}
				if option.ID != "spear" {
					used = &selected[0]
					c = *used
					c.Kind = "slash"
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
			case "rende":
				if self.HP < self.MaxHP && self.HandGiven < 2 && self.HandGiven+len(ids) >= 2 {
					score = 6.0 - cost/2
				} else if len(self.Hand) > g.handLimitFor(seat) && len(p.Hand) < 2 {
					score = 2.5
				}
				if score > 0 {
					score += 1 / float64(1+len(p.Hand))
				}
			case "zhijian":
				if ally && !p.hasEquip(selected[0].Kind) {
					score = 6.0 - cost/2
				}
			case "zhiheng":
				score = 3.5 + 0.6*float64(len(ids))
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
							score += t.damageValue(target, 1) / 4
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
					score = t.damageValue(target, 1) - penalty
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
								score = max(score, t.damageValue(enemy, 1)-cost)
							}
						}
					} else if g.canStrike(seat) && slices.ContainsFunc(self.Hand, func(c card) bool {
						return c.Kind == "slash" && c.ID != selected[0].ID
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
					!slices.ContainsFunc(p.Delayed, func(c card) bool { return c.Kind == kind }) {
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
							score = t.damageValue(enemy, 1) + 2 - cost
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
			case "jianyan":
				if option.Choice == "trick" && len(g.Deck)+len(g.Discard) > 0 {
					score = 7
				}
			case "shuangxiong":
				if !ally && (len(p.Hand) == 0 || t.responseChance(target, "slash", 1) < 0.45) {
					score = t.damageValue(target, 1)*(1-t.responseChance(target, "slash", 1)) - cost
				}
			case "jiuchi":
				for _, c := range self.Hand {
					if c.ID == ids[0] || c.Kind != "slash" || !g.canPlay(seat, c) {
						continue
					}
					for _, foe := range g.enemies(seat) {
						if resolved, err := g.cardTarget(seat, c, foe); err == nil && resolved == foe && t.slashValue(&c, foe, 1) > 1 {
							score = max(score, t.slashValue(&c, foe, 2)-cost)
						}
					}
				}
			}
			if score > bestScore {
				best, bestScore = m, score
			}
		}
	}
	if best.Action == "" {
		return move{Action: "end", DiscardID: g.autoDiscardIDs(seat)}
	}
	return best
}

// 其余响应继续使用现有的出牌和技能策略。
func (t aiTactics) response() (move, bool) {
	g, seat := t.game, t.seat
	self := &g.Players[seat]
	pass := move{Action: "accept"}
	switch g.PendingKind {
	case teamTurn:
		choices := g.threeVThreeAvailable(g.teamIndex(seat))
		if len(choices) == 0 {
			break
		}
		score := func(target int) int {
			p := &g.Players[target]
			value := len(p.Hand)*2 + p.HP
			if !p.FaceDown {
				value += 6
			}
			if slices.ContainsFunc(p.Delayed, func(c card) bool { return c.Kind == "indulgence" }) {
				value -= 4
			}
			return value
		}
		best := choices[0]
		for _, target := range choices[1:] {
			if score(target) > score(best) {
				best = target
			}
		}
		return move{Action: teamTurn, Target: best}, true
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
		ally := g.sameTeam(seat, aim)
		kind := g.PendingDeclared
		beneficial := kind == "ex_nihilo" || kind == "god_salvation" || kind == "amazing_grace" ||
			kind == "iron_chain" && g.Players[aim].Chained
		wantEffect := ally == beneficial
		if wantEffect == (g.PendingNullCount%2 == 0) ||
			kind == "god_salvation" && g.Players[aim].HP >= g.Players[aim].MaxHP {
			return pass, true
		}
		if ally && aim == seat && (kind == "archery_attack" || kind == "savage_assault") {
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
			if count < g.PendingGuard && !g.hasSkill(seat, "lianying") && !g.hasSkill(seat, "yajiao") && !g.hasSkill(seat, "chongzhen") {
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
		for _, option := range g.skillActions(seat) {
			for _, target := range option.EligibleTargets {
				p := &g.Players[target]
				ally := g.sameTeam(seat, target)
				score := 0
				if g.PendingKind == "jieming" && ally {
					score = min(5, p.MaxHP) - len(p.Hand)
				}
				if g.PendingKind == "fangzhu" && ally == p.FaceDown {
					score = 3
					if ally {
						score += self.MaxHP - self.HP
					} else {
						score -= self.MaxHP - self.HP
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
