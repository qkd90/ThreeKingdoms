package server

import "fmt"

/* ---------- 界限突破 · 第一批（写法范例） ----------
   顺序：技能文本 → 武将名册 → 触发器 → 询问的结算。
   已有技能与官方文本一致的，名册里直接引用旧 ID，不必重写（界马超、界公孙瓒）。 */

func init() {
	registerPackSkills(map[string]skillInfo{
		"liegong_jie": {ID: "liegong_jie", Name: "烈弓", Text: "你【杀】的攻击范围为此【杀】点数。当你使用【杀】指定目标后，你可以执行以下效果：若其手牌数小于等于你，其不能抵消此【杀】；若其体力值大于等于你，此【杀】伤害值+1。"},
		"pojun_jie":   {ID: "pojun_jie", Name: "破军", Text: "当你使用【杀】指定目标后，你可以将其至多X张牌移出游戏直到回合结束（X为其体力值）。你使用的【杀】对手牌区与装备区内牌数皆小于等于你的角色造成的伤害+1。"},
	})
	for _, role := range []packRole{
		{role: general("jie_machao", "界马超", packJie, "shu", "male", 4, "mashu", "tieji")},
		{role: general("jie_gongsunzan", "界公孙瓒", packJie, "qun", "male", 4, "yicong", "qiaomeng")},
		{role: general("jie_huangzhong", "界黄忠", packJie, "shu", "male", 4, "liegong_jie")},
		{role: general("jie_xusheng", "界徐盛", packJie, "wu", "male", 4, "pojun_jie")},
	} {
		role.register()
	}

	// 界黄忠 · 烈弓：攻击范围为此杀的点数；两条强化满足条件即自动生效。
	packOnSlashRange(func(g *room, seat int, played card, other int) (bool, bool) {
		if !g.hasSkill(seat, "liegong_jie") || !isSlashKind(played.Kind) {
			return false, false
		}
		return g.distance(seat, other) <= cardRank(played), true
	})
	packOnSlashNoCancel(func(g *room, source, target int, used *card) bool {
		return g.hasSkill(source, "liegong_jie") && len(g.Players[target].Hand) <= len(g.Players[source].Hand)
	})
	packOnSlashDamage(func(g *room, source, target int, used *card) int {
		if g.hasSkill(source, "liegong_jie") && g.Players[target].HP >= g.Players[source].HP {
			g.record(g.battleLogName(source) + " 的「烈弓」令此杀伤害 +1")
			return 1
		}
		return 0
	})

	// 界徐盛 · 破军：不限于自己的出牌阶段；选牌沿用破军原有的移出游戏流程。
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if !g.hasSkill(source, "pojun_jie") || !isSlashKind(used.Kind) || !g.alive(target) || g.areaCardCount(target) == 0 {
			return nil
		}
		limit := g.Players[target].HP
		return []promptSpec{{Key: "pojun_jie", Name: "破军", Seat: source, Source: source, Aim: target, Amount: limit, Skip: true,
			Text: fmt.Sprintf("是否将 %s 至多 %d 张牌移出游戏，直到回合结束？", g.Players[target].Name, limit)}}
	})
	packOnSlashDamage(func(g *room, source, target int, used *card) int {
		attacker, victim := &g.Players[source], &g.Players[target]
		if g.hasSkill(source, "pojun_jie") && len(victim.Hand) <= len(attacker.Hand) && len(victim.equipment()) <= len(attacker.equipment()) {
			g.record(attacker.battleLogName() + " 的「破军」令此杀伤害 +1")
			return 1
		}
		return 0
	})
	registerPrompt("pojun_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.Players[a.Seat].PojunLeft = a.Amount
			g.announceSkill(a.Seat, "pojun_jie")
			g.record(fmt.Sprintf("%s 发动「破军」，可将 %s 至多 %d 张牌移出游戏", g.battleLogName(a.Seat), g.battleLogName(a.Aim), a.Amount))
			g.continuePojun(a.Seat, a.Aim)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(spec.Seat, spec.Aim)}.base(spec), true
		},
	})
}
