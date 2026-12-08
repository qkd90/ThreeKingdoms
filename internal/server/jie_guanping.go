package server

func init() {
	registerPackSkills(map[string]skillInfo{
		"jieyong": {ID: "jieyong", Name: "竭勇", Text: "可以将手牌中仅剩的一张红色牌当杀使用或打出。"},
	})
	packRole{role: general("jie_guanping", "界关平", packJie, "shu", "male", 4, "longyin", "jieyong"), mediaPending: true}.registerWithPortrait("guanping")

	registerPackSkill("jieyong", packSkill{
		Keep: true, Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "jieyong") {
				return nil
			}
			var red card
			for _, c := range g.Players[seat].Hand {
				if !g.isRed(seat, c) {
					continue
				}
				if red.ID != 0 {
					return nil
				}
				red = c
			}
			if red.ID == 0 || g.qianxiBlocked(seat, red) || g.fuhunJieBlocked(seat, red) {
				return nil
			}
			red.OriginalKind, red.Kind, red.ConvertedBy = red.Kind, "slash", "jieyong"
			a, ok := g.declaredCardAction(seat, red, true, 1, []int{red.ID})
			a.Equipment = false
			if ok {
				return []skillAction{a}
			}
			return nil
		},
		Use: func(g *room, seat int, m move, _ skillAction, cards []card, targets []int) error {
			c := cards[0]
			c.OriginalKind, c.Kind, c.ConvertedBy, c.Material = c.Kind, "slash", "jieyong", &cards
			if g.Pending {
				g.takeSkillCards(seat, cards, true)
				return g.resolveDeclaredResponse(seat, m, c, cards...)
			}
			return g.useDeclaredPlaying(seat, m, c, cards, targets)
		},
		Score: func(g *room, t aiTactics, _ skillAction, cards []card, m *move) (float64, bool) {
			c := cards[0]
			if c.Kind == "peach" || isSlashKind(c.Kind) {
				return 0, false
			}
			c.OriginalKind, c.Kind, c.ConvertedBy = c.Kind, "slash", "jieyong"
			return t.slashValue(&c, m.Target, 1) - .5*float64(aiCardValue(cards[0])), !g.sameTeam(t.seat, m.Target)
		},
	})
}
