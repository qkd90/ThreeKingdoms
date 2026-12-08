package server

import (
	"math/rand/v2"
	"slices"
)

func init() {
	registerPackSkills(map[string]skillInfo{
		"sp_danqi":    {ID: "sp_danqi", Name: "单骑", Text: "觉醒技。准备阶段若手牌数大于当前体力，且主公不是刘备，减少一点体力上限，获得马术和怒斩。"},
		"sp_nuzhan":   {ID: "sp_nuzhan", Name: "怒斩", Text: "锁定技。由一张锦囊转化的杀不计次数，由一张装备转化的杀伤害加一。"},
		"sp_zhouxuan": {ID: "sp_zhouxuan", Name: "周旋", Text: "弃牌阶段开始时，可暗置手牌到武将牌上，至多五张旋。每当你使用牌，随机移去一张旋并摸一张。若手牌不为全场唯一最多，再摸等同剩余旋的牌。下个出牌阶段结束时移去剩余的旋。"},
	})
	packRole{role: general("sp_guanyu", "SP关羽", packSP, "wei", "male", 4, "sp_danqi", "wusheng"),
		locked: []string{"sp_nuzhan"}, noClone: []string{"sp_danqi"}}.registerWithPortrait("guanyu")
	packRole{role: general("sp_zhanghe", "SP张郃", packSP, "qun", "male", 4, "sp_zhouxuan")}.registerWithPortrait("zhanghe")

	packOnAwaken(func(g *room, seat int) {
		p := &g.Players[seat]
		if !g.hasSkill(seat, "sp_danqi") || p.Counters["sp-danqi"] > 0 || len(p.Hand) <= p.HP {
			return
		}
		p.mark("sp-danqi", 1)
		p.MaxHP = max(1, p.MaxHP-1)
		p.HP = min(p.HP, p.MaxHP)
		p.AcquiredSkills = append(p.AcquiredSkills, "mashu", "sp_nuzhan")
		g.announceSkill(seat, "sp_danqi")
		g.record(g.battleLogName(seat) + " 发动「单骑」，获得马术和怒斩")
	})
	packOnSlashDamage(func(g *room, source, _ int, used *card) int {
		if used == nil || used.ConvertedBy == "" || !g.hasSkill(source, "sp_nuzhan") {
			return 0
		}
		if material := jieHillMaterials(used); len(material) == 1 && isEquipKind(material[0].Kind) ||
			used.Material == nil && isEquipKind(used.OriginalKind) {
			return 1
		}
		return 0
	})

	packOn("discard", "sp_zhouxuan", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if g.hasSkill(seat, "sp_zhouxuan") && len(p.Hand) > 0 && len(p.Xuan) < 5 {
			return []promptSpec{{Key: "sp_zhouxuan", Name: "周旋", Text: "可将至多五张手牌暗置为旋",
				Seat: seat, Source: seat, MinCards: 1, MaxCards: min(5-len(p.Xuan), len(p.Hand)), Skip: true}}
		}
		return nil
	})
	registerPrompt("sp_zhouxuan", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.announceSkill(a.Seat, a.Key)
			p := &g.Players[a.Seat]
			p.Hand = slices.DeleteFunc(p.Hand, func(c card) bool { return slices.Contains(a.Cards, c) })
			p.Xuan = append(p.Xuan, a.Cards...)
			g.afterHandLost(a.Seat)
			for _, c := range a.Cards {
				g.onCardLost(a.Seat, c)
			}
			g.recordCombat(combatEvent{Type: "move", Source: a.Seat, Target: a.Seat, Count: len(a.Cards), Skill: a.Key, Detail: "暗置为旋"})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			hand := g.Players[s.Seat].Hand
			n := max(0, min(s.MaxCards, g.discardExcess(s.Seat)))
			return promptAnswer{Cards: jieHillCheapest(hand, n)}.base(s), n > 0
		},
	})
	packOnCardUsed(func(g *room, seat int, _ card) {
		p := &g.Players[seat]
		if !g.hasSkill(seat, "sp_zhouxuan") || len(p.Xuan) == 0 {
			return
		}
		i := rand.IntN(len(p.Xuan))
		c := p.Xuan[i]
		p.Xuan = slices.Delete(p.Xuan, i, i+1)
		count := 1
		if len(p.Xuan) > 0 && g.hasOtherSeat(seat, func(other int) bool { return len(g.Players[other].Hand) >= len(p.Hand) }) {
			count += len(p.Xuan)
		}
		g.announceSkill(seat, "sp_zhouxuan")
		g.discardPublic(c)
		g.draw(seat, count)
	})
	packOnPlayEnd(func(g *room, seat int) {
		p := &g.Players[seat]
		if !p.SkipPlay && len(p.Xuan) > 0 {
			g.discardPublic(p.Xuan...)
			p.Xuan = nil
		}
	})
	packOnDeathCleanup(func(g *room, seat int) {
		p := &g.Players[seat]
		g.discardPublic(p.Xuan...)
		p.Xuan = nil
	})
}
