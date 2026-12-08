package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

const huashenSelect = "huashen-select"

type incarnationSkillCard struct {
	Role  string
	Skill string
}

func (c incarnationSkillCard) choice() string {
	role, skill := roleByID(c.Role), skillCatalog[c.Skill]
	if role == nil || skill.ID == "" {
		return ""
	}
	return skill.Name + " · " + role.Name
}

func (p *player) migrateHuashenSkills() {
	jie := p.Role == "jie_zuoci"
	if len(p.Incarnations) == 0 || !jie && p.Role != "zuoci" {
		return
	}
	for _, id := range p.Incarnations {
		role := roleByID(id)
		if role == nil {
			continue
		}
		// 每张旧化身保留一项。优先保留当前生效的技能，迁移结果在反复读档时保持一致。
		var chosen string
		for _, skill := range role.Skills {
			if skill.ID == "" || incarnationExcluded[skill.ID] ||
				!jie && slices.ContainsFunc(p.IncarnationSkills, func(c incarnationSkillCard) bool { return c.Skill == skill.ID }) {
				continue
			}
			if chosen == "" || skill.ID == p.IncarnationSkill && (!jie || p.IncarnationRole == id) {
				chosen = skill.ID
			}
		}
		if chosen != "" {
			p.IncarnationSkills = append(p.IncarnationSkills, incarnationSkillCard{Role: id, Skill: chosen})
		}
	}
	p.Incarnations = nil
	if !slices.ContainsFunc(p.IncarnationSkills, func(c incarnationSkillCard) bool {
		return c.Skill == p.IncarnationSkill && (!jie || c.Role == p.IncarnationRole)
	}) {
		p.IncarnationRole, p.IncarnationSkill = "", ""
	}
}

func (g *room) drawHuashenSkills(seat, count int) int {
	if count <= 0 {
		return 0
	}
	p := &g.Players[seat]
	jie := g.hasSkill(seat, "huashen_jie")
	seen := make(map[string]bool)
	for _, c := range p.IncarnationSkills {
		seen[c.Skill] = true
	}
	var candidates []incarnationSkillCard
	for _, role := range roles {
		if draftHeroKey(role.ID) == "zuoci" || slices.Contains(g.DisabledHeroes, role.ID) {
			continue
		}
		if jie {
			if slices.ContainsFunc(p.IncarnationSkills, func(c incarnationSkillCard) bool { return c.Role == role.ID }) ||
				g.hasOtherSeat(seat, func(other int) bool { return g.Players[other].Role == role.ID }) {
				continue
			}
			var skills []skillInfo
			for _, skill := range role.Skills {
				if skill.ID != "" && !incarnationExcluded[skill.ID] {
					skills = append(skills, skill)
				}
			}
			if len(skills) > 0 {
				candidates = append(candidates, incarnationSkillCard{Role: role.ID, Skill: skills[rand.IntN(len(skills))].ID})
			}
			continue
		}
		for _, skill := range role.Skills {
			if skill.ID == "" || seen[skill.ID] || incarnationExcluded[skill.ID] {
				continue
			}
			seen[skill.ID] = true
			candidates = append(candidates, incarnationSkillCard{Role: role.ID, Skill: skill.ID})
		}
	}
	before := len(p.IncarnationSkills)
	for _, i := range rand.Perm(len(candidates)) {
		candidate := candidates[i]
		if !jie && count > 1 && slices.ContainsFunc(p.IncarnationSkills, func(c incarnationSkillCard) bool { return c.Role == candidate.Role }) {
			continue
		}
		p.IncarnationSkills = append(p.IncarnationSkills, candidate)
		if len(p.IncarnationSkills)-before == count {
			break
		}
	}
	drawn := len(p.IncarnationSkills) - before
	if drawn > 0 {
		g.record(fmt.Sprintf("%s 抽取了 %d 项化身技能", p.battleLogName(), drawn))
	}
	return drawn
}

func (g *room) huashenChoice(seat int, timing string) *promptSpec {
	if !g.alive(seat) || !g.hasSkill(seat, "huashen") && !g.hasSkill(seat, "huashen_jie") {
		return nil
	}
	p := &g.Players[seat]
	spec := promptSpec{Key: huashenSelect, Name: "化身", Seat: seat, Source: seat, Aim: seat,
		Text: "从已有化身中选择一项技能。", Skip: p.IncarnationSkill != ""}
	if timing != "" {
		spec.Text = timing + "，" + spec.Text
	}
	for _, c := range p.IncarnationSkills {
		if c.Skill == p.IncarnationSkill && (p.IncarnationRole == "" || c.Role == p.IncarnationRole) {
			continue
		}
		if option := c.choice(); option != "" {
			spec.Options = append(spec.Options, option)
		}
	}
	if len(spec.Options) == 0 {
		return nil
	}
	return &spec
}

// 旧局保留已有名册，正在等待重抽的询问改为选用已有技能。
func (g *room) refreshHuashenPrompt(spec *promptSpec) *promptSpec {
	switch spec.Key {
	case huashenSelect, "huashen_jie-select", "huashen_jie-menu", "huashen_jie-replace":
		if updated := g.huashenChoice(spec.Seat, ""); updated != nil {
			if spec.Key == huashenSelect && spec.Text != "" {
				updated.Text = spec.Text
			}
			return updated
		}
		return &promptSpec{Key: huashenSelect, Name: "化身", Text: "当前没有可更换的化身技能。",
			Seat: spec.Seat, Source: spec.Seat, Aim: spec.Seat, Options: []string{"继续"}, AllowDead: spec.AllowDead}
	}
	return spec
}

func init() {
	packOnGameStart(func(g *room) {
		for _, seat := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "huashen") }) {
			g.drawHuashenSkills(seat, 2-len(g.Players[seat].IncarnationSkills))
		}
	})
	packOn("turn-start", "huashen", func(g *room, seat int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			return (i == seat || g.TurnNumber == 1) && (g.hasSkill(i, "huashen") || g.hasSkill(i, "huashen_jie"))
		}) {
			timing := "回合开始"
			if g.TurnNumber == 1 {
				timing = "开局"
			}
			if spec := g.huashenChoice(owner, timing); spec != nil {
				specs = append(specs, *spec)
			}
		}
		return specs
	})
	registerPrompt("huashen-end", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if spec := g.huashenChoice(a.Seat, "回合结束"); spec != nil {
			g.askPrompt(*spec)
		}
	}})
	registerPrompt(huashenSelect, promptHandler{Resolve: func(g *room, a promptAnswer) {
		jie := g.hasSkill(a.Seat, "huashen_jie")
		if a.Declined || !jie && !g.hasSkill(a.Seat, "huashen") {
			return
		}
		p := &g.Players[a.Seat]
		for _, c := range p.IncarnationSkills {
			if c.choice() == a.Option {
				p.IncarnationSkill = c.Skill
				if jie {
					p.IncarnationRole = c.Role
					g.announceSkill(a.Seat, "huashen_jie")
					g.record(p.battleLogName() + " 化身为 " + roleByID(c.Role).Name + "，获得「" + skillCatalog[c.Skill].Name + "」")
				} else {
					g.announceSkill(a.Seat, "huashen")
					g.record(p.battleLogName() + " 选用化身技能「" + skillCatalog[c.Skill].Name + "」")
				}
				return
			}
		}
	}})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if !g.alive(step.Target) || !g.hasSkill(step.Target, "xinsheng") {
			return nil
		}
		var specs []promptSpec
		for range step.Damage {
			specs = append(specs, promptSpec{Key: "xinsheng", Name: "新生", Text: "受到 1 点伤害，可以随机抽取一项化身技能。",
				Seat: step.Target, Source: step.Target, Aim: step.Target, Skip: true})
		}
		return specs
	})
	registerPrompt("xinsheng", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.hasSkill(a.Seat, "xinsheng") && g.drawHuashenSkills(a.Seat, 1) > 0 {
			g.announceSkill(a.Seat, "xinsheng")
		}
	}, AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true }})
}
