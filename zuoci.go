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
	if p.Role != "zuoci" || len(p.Incarnations) == 0 {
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
				slices.ContainsFunc(p.IncarnationSkills, func(c incarnationSkillCard) bool { return c.Skill == skill.ID }) {
				continue
			}
			if chosen == "" || skill.ID == p.IncarnationSkill {
				chosen = skill.ID
			}
		}
		if chosen != "" {
			p.IncarnationSkills = append(p.IncarnationSkills, incarnationSkillCard{Role: id, Skill: chosen})
		}
	}
	p.Incarnations = nil
	if !slices.ContainsFunc(p.IncarnationSkills, func(c incarnationSkillCard) bool { return c.Skill == p.IncarnationSkill }) {
		p.IncarnationSkill = ""
	}
}

func (g *room) drawHuashenSkills(seat, count int) int {
	if count <= 0 {
		return 0
	}
	p := &g.Players[seat]
	seen := make(map[string]bool)
	for _, c := range p.IncarnationSkills {
		seen[c.Skill] = true
	}
	var candidates []incarnationSkillCard
	for _, role := range roles {
		if draftHeroKey(role.ID) == "zuoci" || slices.Contains(g.DisabledHeroes, role.ID) {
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
	count = min(count, len(candidates))
	for _, i := range rand.Perm(len(candidates))[:count] {
		p.IncarnationSkills = append(p.IncarnationSkills, candidates[i])
	}
	if count > 0 {
		g.record(fmt.Sprintf("%s 抽取了 %d 项化身技能", p.battleLogName(), count))
	}
	return count
}

func (g *room) huashenChoice(seat int, timing string) *promptSpec {
	if !g.alive(seat) || !g.hasSkill(seat, "huashen") {
		return nil
	}
	spec := promptSpec{Key: huashenSelect, Name: "化身", Seat: seat, Source: seat, Aim: seat,
		Text: timing + "，请选择一项化身技能生效。"}
	for _, c := range g.Players[seat].IncarnationSkills {
		if option := c.choice(); option != "" {
			spec.Options = append(spec.Options, option)
		}
	}
	if len(spec.Options) == 0 {
		return nil
	}
	return &spec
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
			return (i == seat || g.TurnNumber == 1) && g.hasSkill(i, "huashen")
		}) {
			if len(g.Players[owner].IncarnationSkills) == 0 {
				g.drawHuashenSkills(owner, 2)
			}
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
		if a.Declined || !g.hasSkill(a.Seat, "huashen") {
			return
		}
		p := &g.Players[a.Seat]
		for _, c := range p.IncarnationSkills {
			if c.choice() == a.Option {
				p.IncarnationSkill = c.Skill
				g.announceSkill(a.Seat, "huashen")
				g.record(p.battleLogName() + " 选用化身技能「" + skillCatalog[c.Skill].Name + "」")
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
