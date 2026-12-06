package main

import (
	"math/rand/v2"
	"slices"
)

type assessedSkill struct {
	Owner   int
	Holder  int
	Skill   string
	Stage   int  `json:",omitempty"`
	Pending bool `json:",omitempty"`
}

var assessmentPools = map[string][]string{
	"play":    {"zhiheng", "qingnang", "qiangxi", "fanjian", "qixi", "guose", "wusheng", "jiuchi", "pindi", "gongxin"},
	"caused":  {"lieren", "tieji", "mengjin", "kuanggu", "shanjia", "qianxi", "kuangfu"},
	"damaged": {"jianxiong", "jieming", "ganglie", "yiji", "fangzhu", "fankui", "chengxiang", "quanji"},
}

func init() {
	registerPackSkills(map[string]skillInfo{
		"shilun":   {ID: "shilun", Name: "世论", Text: "出牌阶段可评鉴一次，从三个当前时机的候选技能中获得一个，直到发动或此阶段结束。每回合各时机限一次。"},
		"zhuoming": {ID: "zhuoming", Name: "濯名", Text: "每回合首次造成或受到伤害后，可令另一名角色选择获得一个对应时机的评鉴技能，直到其发动该技能。有角色失去此类评鉴技能后，你摸一张牌。"},
	})
	packRole{role: general("xushao", "许劭", packSP, "qun", "male", 4, "shilun", "zhuoming"), mediaPending: true}.register()
	registerPackSkill("shilun", packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if g.hasSkill(seat, "shilun") && !packTurnMark(g, seat, "shilun-play") {
				return []skillAction{actionFor("shilun", "", 0, "")}
			}
			return nil
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, _ []int) error {
			packMarkTurn(g, seat, "shilun-play")
			g.offerAssessment(seat, seat, "play")
			return nil
		},
		Score: func(_ *room, _ aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) { return 5, true },
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		var specs []promptSpec
		for _, participant := range []struct {
			seat  int
			stage string
		}{{step.Source, "caused"}, {step.Target, "damaged"}} {
			seat, stage := participant.seat, participant.stage
			if !g.alive(seat) || !g.hasSkill(seat, "zhuoming") || packTurnMark(g, seat, "zhuoming-"+stage) {
				continue
			}
			packMarkTurn(g, seat, "zhuoming-"+stage)
			targets := g.livingTargets(func(i int) bool { return i != seat })
			if len(targets) > 0 {
				specs = append(specs, promptSpec{Key: "zhuoming", Tag: stage, Name: "濯名", Text: "可令另一名角色获得一个评鉴技能",
					Seat: seat, Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true})
			}
		}
		return specs
	})
	registerPrompt("zhuoming", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && len(a.Targets) == 1 {
			g.announceSkill(a.Seat, "zhuoming")
			g.offerAssessment(a.Seat, a.Targets[0], a.Tag)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		for _, target := range s.Eligible {
			if g.sameTeam(s.Seat, target) {
				return promptAnswer{Targets: []int{target}}.base(s), true
			}
		}
		return promptAnswer{}.base(s).withDecline(), true
	}})
	registerPrompt("pingjian", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		for _, skill := range assessmentPools[a.Tag] {
			if skillCatalog[skill].Name == a.Option && !g.hasSkill(a.Seat, skill) {
				grant := assessedSkill{Owner: a.Source, Holder: a.Seat, Skill: skill}
				if a.Source == a.Seat {
					grant.Stage = g.PhaseNumber + 1
				}
				g.Assessed = append(g.Assessed, grant)
				p := &g.Players[a.Seat]
				p.AcquiredSkills = append(p.AcquiredSkills, skill)
				g.record(p.battleLogName() + " 通过「评鉴」获得「" + a.Option + "」")
				return
			}
		}
	}})
	registerPrompt("pingjian-finish", promptHandler{Resolve: func(g *room, a promptAnswer) {
		g.releaseAssessment(a.Seat, func(grant assessedSkill) bool { return grant.Skill == a.Tag })
	}})
	packOnPlayEnd(func(g *room, seat int) {
		g.releaseAssessment(seat, func(grant assessedSkill) bool { return grant.Stage != 0 })
	})
	packOnTurnStart(func(g *room, _ int) bool {
		for seat := range g.seatCount() {
			g.releaseAssessment(seat, func(grant assessedSkill) bool { return grant.Stage != 0 && grant.Stage != g.PhaseNumber+1 })
		}
		return false
	})
	packOnDeathCleanup(func(g *room, target int) {
		g.releaseAssessment(target, func(assessedSkill) bool { return true })
	})
}

func (g *room) offerAssessment(owner, holder int, stage string) {
	p := &g.Players[holder]
	var candidates []string
	for _, skill := range assessmentPools[stage] {
		if info, ok := skillCatalog[skill]; ok && !g.hasSkill(holder, skill) && !slices.Contains(p.AcquiredSkills, skill) {
			candidates = append(candidates, info.Name)
		}
	}
	if len(candidates) > 0 {
		rand.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
		g.askPrompt(promptSpec{Key: "pingjian", Tag: stage, Name: "评鉴", Text: "选择一项技能获得", Seat: holder, Source: owner,
			Options: candidates[:min(3, len(candidates))]})
	}
}

func (g *room) releaseAssessment(holder int, matches func(assessedSkill) bool) {
	var lost []assessedSkill
	g.Assessed = slices.DeleteFunc(g.Assessed, func(grant assessedSkill) bool {
		if grant.Holder == holder && matches(grant) {
			lost = append(lost, grant)
			return true
		}
		return false
	})
	for _, grant := range lost {
		p := &g.Players[holder]
		p.AcquiredSkills = slices.DeleteFunc(p.AcquiredSkills, func(id string) bool { return id == grant.Skill })
		g.record(p.battleLogName() + " 失去评鉴技能「" + skillCatalog[grant.Skill].Name + "」")
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "zhuoming") }) {
			g.announceSkill(owner, "zhuoming")
			g.draw(owner, 1)
		}
	}
}
