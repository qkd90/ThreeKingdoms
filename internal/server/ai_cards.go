package server

import "slices"

// specialCardMove 为容易被固定顺序漏掉的牌提供统一收益判断，三档难度共用。
func (t aiTactics) specialCardMove(c card) (move, float64, bool) {
	g, seat := t.game, t.seat
	self := &g.Players[seat]
	m := move{Action: "play", CardID: c.ID}
	switch c.Kind {
	case "analeptic":
		if self.Drunk {
			return move{}, 0, false
		}
		best, bestScore := move{}, 0.0
		for _, other := range self.Hand {
			if !isSlashKind(other.Kind) || !g.canPlay(seat, other) {
				continue
			}
			for _, target := range g.enemies(seat) {
				if resolved, err := g.cardTarget(seat, other, target); err != nil || resolved != target {
					continue
				}
				before := t.slashValue(&other, target, 1)
				self.Drunk = true
				after := t.slashValue(&other, target, 1)
				self.Drunk = false
				if after > before+0.2 && after > bestScore {
					best, bestScore = m, after-0.4
				}
			}
		}
		return best, bestScore, best.Action != ""
	case "iron_chain":
		var allies, foes []int
		for _, other := range g.livingTargets(func(other int) bool { return other != seat }) {
			if g.sameTeam(seat, other) && g.Players[other].Chained {
				allies = append(allies, other)
			} else if !g.sameTeam(seat, other) && !g.Players[other].Chained {
				foes = append(foes, other)
			}
		}
		elemental := slices.ContainsFunc(self.Hand, func(c card) bool {
			return c.Kind == "fire_slash" || c.Kind == "thunder_slash" || c.Kind == "fire_attack"
		})
		if len(allies) > 0 && (!elemental || len(foes) == 0) {
			m.Target, m.Targets = allies[0], []int{allies[0]}
			return m, 6, true
		}
		if elemental && len(foes) > 0 {
			m.Targets = foes[:min(2, len(foes))]
			m.Target = m.Targets[0]
			return m, 3 + 0.5*float64(len(m.Targets)), true
		}
		if len(allies) > 0 {
			m.Target, m.Targets = allies[0], []int{allies[0]}
			return m, 6, true
		}
		if g.canRecast(seat, c) {
			m.Action = "recast"
			return m, 1.2, true
		}
	case "lightning":
		alliedHP, enemyHP, judgeAllies, judgeEnemies := 0, 0, 0, 0
		for _, other := range g.livingTargets(func(int) bool { return true }) {
			p := &g.Players[other]
			if g.sameTeam(seat, other) {
				alliedHP += p.HP
			} else {
				enemyHP += p.HP
			}
			for _, id := range []string{"guicai", "guidao", "guicai_jie", "guidao_jie"} {
				if !g.hasSkill(other, id) {
					continue
				}
				if g.sameTeam(seat, other) {
					judgeAllies++
				} else {
					judgeEnemies++
				}
			}
		}
		score := 0.0
		if judgeAllies > 0 {
			score = 5
		} else if alliedHP <= enemyHP {
			score = 2.5
		}
		score -= 3 * float64(judgeEnemies)
		if score > 0 {
			return m, score, true
		}
	case "fire_attack":
		suits := map[string]bool{}
		cheapest := 1e9
		for _, other := range self.Hand {
			if other.ID != c.ID {
				suits[g.effectiveSuit(seat, other)] = true
				cheapest = min(cheapest, 0.3*float64(aiCardValue(other)))
			}
		}
		chance := min(1, float64(len(suits))/4)
		best, bestScore := move{}, 0.0
		for _, target := range g.enemies(seat) {
			if len(g.Players[target].Hand) == 0 {
				continue
			}
			score := chance*t.attackValue(target, 1) - cheapest
			if score > bestScore {
				m.Target = target
				best = m
				bestScore = score
			}
		}
		return best, bestScore, best.Action != ""
	}
	return move{}, 0, false
}

func (t aiTactics) equipBaseValue(c card) float64 {
	g, seat := t.game, t.seat
	self := &g.Players[seat]
	slashes := 0
	for _, other := range self.Hand {
		if isSlashKind(g.effectiveCard(seat, other).Kind) {
			slashes++
		}
	}
	value := 0.0
	switch cardByID(c.Kind).Type {
	case typeArmor:
		value = 6
		if self.HP < 3 {
			value += 2
		}
		if g.hasSkill(seat, "bazhen") {
			value -= 3
		}
	case typeHorseUp:
		value = 6
	case typeHorseDown:
		value = 5
	case typeWeapon:
		value = 2.75
		inRange := false
		for _, foe := range g.enemies(seat) {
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
	}
	return value
}

func (t aiTactics) equipScore(c card) float64 {
	value := t.equipBaseValue(c)
	if slot := t.game.Players[t.seat].slot(c.Kind); slot != nil && *slot != nil {
		value -= t.equipBaseValue(**slot) + 1.5
	}
	return value
}
