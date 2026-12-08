package server

import (
	"fmt"
	"slices"
)

const trickMultipleTargets = 1 << 13

func init() {
	registerPackSkills(map[string]skillInfo{
		"qianxun_jie":  {ID: "qianxun_jie", Name: "谦逊", Text: "当延时锦囊或他人使用的普通锦囊对你生效且你是唯一目标时，可将所有手牌暗置移出游戏，当前回合结束后收回。"},
		"lianying_jie": {ID: "lianying_jie", Name: "连营", Text: "失去最后的手牌后，可令至多等于本次失去手牌数的角色各摸一张。"},
		"shebian_jie":  {ID: "shebian_jie", Name: "设变", Text: "翻面时，可以把场上的一张装备移动到另一名角色的对应空装备栏。"},
	})
	packRole{role: general("jie_luxun", "界陆逊", packJie, "wu", "male", 3, "qianxun_jie", "lianying_jie")}.registerWithPortrait("luxun")
	packRole{role: general("jie_xiahouyuan", "界夏侯渊", packJie, "wei", "male", 4, "shensu", "shebian_jie")}.registerWithPortrait("xiahouyuan")

	registerPrompt("qianxun_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			p := &g.Players[a.Seat]
			hand := p.Hand
			p.Hand = nil
			for _, c := range hand {
				g.Exiled = append(g.Exiled, exiledCard{Card: c.physical(), Owner: a.Seat, By: g.Turn, Hidden: true})
				g.onCardLost(a.Seat, c)
			}
			g.announceSkill(a.Seat, a.Key)
			g.recordCombat(combatEvent{Type: "move", Source: a.Seat, Target: a.Seat, Count: len(hand), Skill: a.Key, Detail: "移出全部手牌"})
			g.afterHandLost(a.Seat, len(hand))
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{}.base(s), slices.Contains([]string{"snatch", "dismantlement", "fire_attack"}, s.CardKind)
		},
	})
	registerPrompt("lianying_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, a.Key)
			for _, target := range a.Targets {
				g.draw(target, 1)
			}
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		var targets []int
		for _, i := range s.Eligible {
			if g.sameTeam(s.Seat, i) && len(targets) < s.MaxTargets {
				targets = append(targets, i)
			}
		}
		return promptAnswer{Targets: targets}.base(s), len(targets) > 0
	}})

	registerPrompt("shebian_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			c := a.Cards[0]
			for _, field := range g.jieHillQiaobianField() {
				if field.card.ID != c.ID || !isEquipKind(field.card.Kind) {
					continue
				}
				targets := g.jieHillQiaobianReceivers(field.from, field.card)
				if len(targets) > 0 {
					g.announceSkill(a.Seat, a.Key)
					g.askPrompt(promptSpec{Key: "shebian_jie-move", Name: "设变", Text: "选择接收这张装备的角色",
						Seat: a.Seat, Source: field.from, Pool: []card{field.card}, Eligible: targets, MinTargets: 1, MaxTargets: 1})
				}
				break
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			score := 0.0
			var picked []card
			for _, field := range g.jieHillQiaobianField() {
				if !isEquipKind(field.card.Kind) {
					continue
				}
				for _, i := range g.jieHillQiaobianReceivers(field.from, field.card) {
					if value := g.jieHillQiaobianMoveValue(s.Seat, field.from, i, field.card); value > score {
						score, picked = value, []card{field.card}
					}
				}
			}
			return promptAnswer{Cards: picked}.base(s), len(picked) > 0
		},
	})
	registerPrompt("shebian_jie-move", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			c, other := a.Pool[0], a.Targets[0]
			if slices.Contains(g.jieHillQiaobianReceivers(a.Source, c), other) && g.takeSlot(a.Source, c) {
				g.onCardLost(a.Source, c)
				g.equipCard(other, c)
				g.recordCombat(combatEvent{Type: "move", Source: a.Source, Target: other, Skill: "shebian_jie"}, c)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			best, value := s.Eligible[0], -100.0
			for _, i := range s.Eligible {
				if score := g.jieHillQiaobianMoveValue(s.Seat, s.Source, i, s.Pool[0]); score > value {
					best, value = i, score
				}
			}
			return promptAnswer{Targets: []int{best}}.base(s), true
		},
	})
}

func (g *room) offerJieQianxun(source, seat int, kind string, delayed *card) bool {
	if !g.alive(seat) || !g.hasSkill(seat, "qianxun_jie") || len(g.Players[seat].Hand) == 0 {
		return false
	}
	next := pendingState{Kind: "qianxun-jie-trick", Source: source, Target: seat, Aim: seat, Declared: kind, DamageCard: g.LastDamageCard}
	if delayed != nil {
		next.Kind, next.PlayedCards = "qianxun-jie-delayed", []card{delayed.physical()}
	} else if source == seat || g.LastDamageCard != nil && g.LastDamageCard.UseFlags&trickMultipleTargets != 0 || g.LastDamageCard == nil && isGroupTrick(kind) {
		return false
	}
	g.PendingQueue = append([]pendingState{next}, g.PendingQueue...)
	g.askPrompt(promptSpec{Key: "qianxun_jie", Name: "谦逊", Text: "可将全部手牌移出游戏，回合结束后收回",
		Seat: seat, Source: source, Aim: seat, CardKind: kind, Skip: true})
	return true
}

func (g *room) offerShebian(seat int) {
	if !g.hasSkill(seat, "shebian_jie") {
		return
	}
	var pool []card
	for _, f := range g.jieHillQiaobianField() {
		if isEquipKind(f.card.Kind) {
			pool = append(pool, f.card)
		}
	}
	if len(pool) > 0 {
		g.queuePrompt(promptSpec{Key: "shebian_jie", Name: "设变", Text: fmt.Sprintf("可选择场上 %d 张可移动装备中的一张", len(pool)),
			Seat: seat, Source: seat, Pool: pool, MinCards: 1, MaxCards: 1, Skip: true})
	}
}
