package server

func init() {
	registerPackSkills(map[string]skillInfo{
		"huashen_jie":  {ID: "huashen_jie", Name: "化身", Text: "开局获得三张化身，每张随机分配一项可继承技能。开局选用其中一项，自己的回合开始和结束时可改选已有技能。性别和势力随当前化身。限定技、觉醒技和主公技不能被继承；同一人物的标准、界与 SP 版本全局只能化身其中一个，已有其他版本时标准版不进入化身池。"},
		"xinsheng_jie": {ID: "xinsheng_jie", Name: "新生", Text: "每受到一点伤害后，可获得一张新的化身牌及其随机分配的一项技能。同一局中已化身或已在场的人物不会再抽到其他版本。"},
	})
	packRole{role: general("jie_zuoci", "界左慈", packJie, "qun", "male", 3, "huashen_jie", "xinsheng_jie"),
		noClone: []string{"huashen_jie", "xinsheng_jie"}}.registerWithPortrait("zuoci")

	packOnGameStart(func(g *room) {
		for _, i := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "huashen_jie") }) {
			g.drawHuashenSkills(i, 3-len(g.Players[i].IncarnationSkills))
		}
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if !g.alive(step.Target) || !g.hasSkill(step.Target, "xinsheng_jie") {
			return nil
		}
		var specs []promptSpec
		for range step.Damage {
			specs = append(specs, promptSpec{Key: "xinsheng_jie", Name: "新生", Text: "可获得一张化身牌",
				Seat: step.Target, Source: step.Target, Skip: true})
		}
		return specs
	})
	registerPrompt("xinsheng_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.hasSkill(a.Seat, "xinsheng_jie") && g.drawHuashenSkills(a.Seat, 1) > 0 {
			g.announceSkill(a.Seat, a.Key)
		}
	}, AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true }})
}
