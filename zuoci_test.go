package main

import (
	"slices"
	"strings"
	"testing"
)

func TestZuociHuashenSelectsAtOpeningAndTurnBoundaries(t *testing.T) {
	g := teamRoom("caocao", "zuoci", "xuchu", "zhaoyun")
	for i := range g.seatCount() {
		g.Players[i].ID = int64(i + 1)
	}
	for _, role := range roles {
		if role.ID != "guanyu" && role.ID != "zhangfei" {
			g.DisabledHeroes = append(g.DisabledHeroes, role.ID)
		}
	}
	p := &g.Players[1]
	p.HP, p.MaxHP = 3, 3
	g.TurnNumber = 0
	g.startGame()
	if g.Turn != 0 || p.IncarnationSkill != "" || len(p.IncarnationSkills) != 2 ||
		p.IncarnationSkills[0].Skill == p.IncarnationSkills[1].Skill || len(p.Incarnations) != 0 {
		t.Fatalf("开局应抽两项不同的技能，由后手左慈先选: %+v", p.IncarnationSkills)
	}
	for _, c := range p.IncarnationSkills {
		role := roleByID(c.Role)
		if role == nil || !slices.ContainsFunc(role.Skills, func(s skillInfo) bool { return s.ID == c.Skill }) || incarnationExcluded[c.Skill] {
			t.Fatalf("化身技能的来源或继承资格不正确: %+v", c)
		}
	}
	first, second := p.IncarnationSkills[0], p.IncarnationSkills[1]
	choose := func(timing string, c incarnationSkillCard) {
		t.Helper()
		if g.Prompt == nil || g.Prompt.Key != huashenSelect || g.Prompt.Seat != 1 || g.Prompt.Skip || !strings.Contains(g.Prompt.Text, timing) {
			t.Fatalf("%s应让左慈选择化身技能: %+v", timing, g.Prompt)
		}
		if err := g.apply(1, move{Action: "skill", Skill: promptKind, Choice: "未抽到的技能"}); err == nil {
			t.Fatal("不能选用未抽到的技能")
		}
		if err := g.apply(1, move{Action: "skill", Skill: promptKind, Choice: c.choice()}); err != nil {
			t.Fatal(err)
		}
		if p.IncarnationSkill != c.Skill || p.IncarnationRole != "" || !g.hasSkill(1, c.Skill) {
			t.Fatalf("化身应只生效玩家选中的技能: %+v", p)
		}
	}
	choose("开局", first)
	g.startTurn(1)
	if p.IncarnationSkill != first.Skill {
		t.Fatal("回合开始不能自动更换化身技能")
	}
	choose("回合开始", second)
	if g.hasSkill(1, first.Skill) {
		t.Fatal("选用新化身后，旧的化身技能应立即失效")
	}
	if g.AwaitingDraw {
		testApply(t, &g, 1, move{Action: "draw"})
	}
	testApply(t, &g, 1, move{Action: "end", DiscardID: g.autoDiscardIDs(1)})
	if g.Turn != 1 || p.IncarnationSkill != second.Skill {
		t.Fatal("回合结束应等待左慈选择，当前技能在选择前仍生效")
	}
	choose("回合结束", first)
	if g.Turn != 2 {
		t.Fatalf("选用结束时的化身后应继续下一席回合: turn=%d", g.Turn)
	}
}

func TestZuociXinshengOffersOneDrawPerDamagePoint(t *testing.T) {
	g := teamRoom("zuoci", "caocao", "guojia", "zhaoyun")
	p := &g.Players[0]
	p.HP, p.MaxHP = 3, 3
	p.IncarnationSkills = []incarnationSkillCard{{Role: "guanyu", Skill: "wusheng"}}
	p.IncarnationSkill = "wusheng"
	g.damage(1, 0, 2, "skill")
	if p.HP != 1 || g.Prompt == nil || g.Prompt.Key != "xinsheng" || !g.Prompt.Skip {
		t.Fatalf("两点伤害应从第一次新生询问开始: HP=%d prompt=%+v", p.HP, g.Prompt)
	}
	if err := g.apply(0, move{Action: "accept"}); err != nil {
		t.Fatal(err)
	}
	if g.Prompt == nil || g.Prompt.Key != "xinsheng" || len(p.IncarnationSkills) != 1 {
		t.Fatalf("放弃这一点的新生后，应继续询问下一点: %+v", g.Prompt)
	}
	if err := g.apply(0, move{Action: "skill", Skill: promptKind}); err != nil {
		t.Fatal(err)
	}
	if len(p.IncarnationSkills) != 2 || p.IncarnationSkills[1].Skill == "wusheng" || p.IncarnationSkill != "wusheng" || g.Pending {
		t.Fatalf("只应抽一项不重复的新技能，保留正在生效的化身: %+v", p.IncarnationSkills)
	}
}

func TestZuociMigratesOldIncarnationsAndKeepsSelectedSkill(t *testing.T) {
	g := teamRoom("zuoci", "jie_zuoci", "caocao", "zhaoyun")
	p := &g.Players[0]
	p.Incarnations = []string{"diaochan", "sunquan"}
	p.IncarnationSkill = "biyue"
	g.Players[1].Incarnations = []string{"diaochan", "sunquan"}
	normalizeRoom(&g)
	normalizeRoom(&g)
	want := []incarnationSkillCard{{Role: "diaochan", Skill: "biyue"}, {Role: "sunquan", Skill: "zhiheng"}}
	if len(p.Incarnations) != 0 || !slices.Equal(p.IncarnationSkills, want) || p.IncarnationSkill != "biyue" {
		t.Fatalf("旧对局应逐张迁移，并保留已选技能: %+v", p)
	}
	if len(g.Players[1].Incarnations) != 2 || len(g.Players[1].IncarnationSkills) != 0 {
		t.Fatal("界左慈应沿用其武将牌化身格式")
	}
}
