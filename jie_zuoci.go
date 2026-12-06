package main

import (
	"slices"
	"strings"
)

func init() {
	registerPackSkills(map[string]skillInfo{
		"huashen_jie":  {ID: "huashen_jie", Name: "化身", Text: "开局获得三张化身，展示其中一张并选择其技能，性别和势力随化身。回合开始或结束后，可更换展示的化身及技能，或更换至多两张化身牌。"},
		"xinsheng_jie": {ID: "xinsheng_jie", Name: "新生", Text: "每受到一点伤害后，可获得一张新的化身牌。"},
	})
	packRole{role: general("jie_zuoci", "界左慈", packJie, "qun", "male", 3, "huashen_jie", "xinsheng_jie"),
		noClone: []string{"huashen_jie", "xinsheng_jie"}}.registerWithPortrait("zuoci")

	packOnGameStart(func(g *room) {
		for _, i := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "huashen_jie") }) {
			g.addIncarnations(i, 3)
		}
	})
	packOn("turn-start", "huashen_jie", func(g *room, seat int) []promptSpec {
		var specs []promptSpec
		for _, i := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, "huashen_jie") && g.Players[i].IncarnationRole == ""
		}) {
			if len(g.Players[i].Incarnations) == 0 {
				g.addIncarnations(i, 3)
			}
			if s, ok := g.jieHuashenChoice(i); ok {
				specs = append(specs, s)
			}
		}
		if g.hasSkill(seat, "huashen_jie") && g.Players[seat].IncarnationRole != "" {
			specs = append(specs, promptSpec{Key: "huashen_jie-menu", Name: "化身", Text: "可更换化身的技能，或换掉一至两张化身牌",
				Seat: seat, Source: seat, Options: []string{"更换展示技能", "换一张化身", "换两张化身"}, Skip: true})
		}
		return specs
	})
	packOn("turn-end", "huashen_jie", func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, "huashen_jie") && len(g.Players[seat].Incarnations) > 0 {
			return []promptSpec{{Key: "huashen_jie-menu", Name: "化身", Text: "可更换化身的技能，或换掉一至两张化身牌",
				Seat: seat, Source: seat, Options: []string{"更换展示技能", "换一张化身", "换两张化身"}, Skip: true}}
		}
		return nil
	})
	registerPrompt("huashen_jie-menu", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		if a.Option == "更换展示技能" {
			if s, ok := g.jieHuashenChoice(a.Seat); ok {
				g.askPrompt(s)
			}
			return
		}
		n := 1
		if a.Option == "换两张化身" {
			n = 2
		}
		g.offerJieHuashenReplace(a.Seat, min(n, len(g.Players[a.Seat].Incarnations)), 0)
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		p := &g.Players[s.Seat]
		if slices.Contains([]string{"yinghun", "rende", "qingjian", "rende_jie", "sp_lizhan"}, p.IncarnationSkill) &&
			p.HP == p.MaxHP && len(g.allies(s.Seat)) == 0 {
			return promptAnswer{Option: "换一张化身"}.base(s), true
		}
		return promptAnswer{}.base(s).withDecline(), true
	}})
	registerPrompt("huashen_jie-replace", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		p := &g.Players[a.Seat]
		p.Incarnations = slices.DeleteFunc(p.Incarnations, func(id string) bool { return roleByID(id).Name == a.Option })
		if a.Amount > 1 && len(p.Incarnations) > 0 {
			g.offerJieHuashenReplace(a.Seat, a.Amount-1, a.CardID+1)
			return
		}
		g.announceSkill(a.Seat, "huashen_jie")
		g.addIncarnations(a.Seat, a.CardID+1)
		if !slices.Contains(p.Incarnations, p.IncarnationRole) {
			p.IncarnationRole, p.IncarnationSkill = "", ""
			if s, ok := g.jieHuashenChoice(a.Seat); ok {
				g.askPrompt(s)
			}
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		active := roleByID(g.Players[s.Seat].IncarnationRole)
		for _, option := range s.Options {
			if active == nil || option != active.Name {
				return promptAnswer{Option: option}.base(s), true
			}
		}
		return promptAnswer{Option: s.Options[0]}.base(s), true
	}})
	registerPrompt("huashen_jie-select", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		name, skillName, ok := strings.Cut(a.Option, " · ")
		if !ok {
			return
		}
		p := &g.Players[a.Seat]
		for _, id := range p.Incarnations {
			r := roleByID(id)
			if r == nil || r.Name != name {
				continue
			}
			for _, s := range r.Skills {
				if s.Name == skillName && !incarnationExcluded[s.ID] {
					p.IncarnationRole, p.IncarnationSkill = r.ID, s.ID
					g.announceSkill(a.Seat, "huashen_jie")
					g.record(p.battleLogName() + " 化身为 " + r.Name + "，获得「" + s.Name + "」")
					return
				}
			}
		}
	}})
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
		if !a.Declined {
			g.announceSkill(a.Seat, a.Key)
			g.addIncarnations(a.Seat, 1)
		}
	}, AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true }})
}

func (g *room) jieHuashenChoice(seat int) (promptSpec, bool) {
	p := &g.Players[seat]
	s := promptSpec{Key: "huashen_jie-select", Name: "化身", Text: "选择要展示的武将和获得的技能",
		Seat: seat, Source: seat, Skip: p.IncarnationRole != ""}
	for _, id := range p.Incarnations {
		if r := roleByID(id); r != nil {
			for _, skill := range r.Skills {
				if !incarnationExcluded[skill.ID] {
					s.Options = append(s.Options, r.Name+" · "+skill.Name)
				}
			}
		}
	}
	return s, len(s.Options) > 0
}

func (g *room) offerJieHuashenReplace(seat, remaining, removed int) {
	var names []string
	for _, id := range g.Players[seat].Incarnations {
		if r := roleByID(id); r != nil {
			names = append(names, r.Name)
		}
	}
	if len(names) > 0 {
		g.askPrompt(promptSpec{Key: "huashen_jie-replace", Name: "化身", Text: "选择要换掉的化身",
			Seat: seat, Source: seat, Amount: remaining, CardID: removed, Options: names})
	}
}
