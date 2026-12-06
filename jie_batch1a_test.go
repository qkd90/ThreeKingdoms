package main

import "testing"

func TestJieBatch1aRoster(t *testing.T) {
	for id, skills := range map[string][]string{
		"jie_machao":     {"mashu", "tieji"},
		"jie_gongsunzan": {"yicong", "qiaomeng"},
		"jie_huangzhong": {"liegong_jie"},
		"jie_xusheng":    {"pojun_jie"},
	} {
		role := roleByID(id)
		if role == nil || role.Pack != packJie || len(role.Skills) != len(skills) {
			t.Fatalf("%s 应登记为界限突破武将: %+v", id, role)
		}
		for i, skill := range skills {
			if role.Skills[i].ID != skill {
				t.Fatalf("%s 的技能顺序应为 %v: %+v", id, skills, role.Skills)
			}
		}
	}
	if !lockedSkills["mashu"] || !lockedSkills["yicong"] {
		t.Fatal("马术、义从是锁定技")
	}
}

func TestJieHuangzhongLiegongRangeFollowsSlashRank(t *testing.T) {
	g := teamRoom("jie_huangzhong", "caoren", "zhangliao", "diaochan")
	slash := testCard("slash", spade, 3)
	// 2v2 的座位环上，对位与自己相距 2。
	if target, err := g.cardTarget(0, slash, 2); err != nil || target != 2 {
		t.Fatalf("点数 3 的杀应能指定距离 2 的角色: %d %v", target, err)
	}
	if target, err := g.cardTarget(0, testCard("slash", diamond, 1), 2); err != nil || target == 2 {
		t.Fatalf("点数 1 的杀够不到距离 2 的角色: %d %v", target, err)
	}
	plain := teamRoom("caoren", "zhangliao", "diaochan", "zhenji")
	if target, _ := plain.cardTarget(0, slash, 2); target == 2 {
		t.Fatal("没有烈弓时，武器范围 1 够不到距离 2 的角色")
	}
}

func TestJieHuangzhongLiegongBoostsSlash(t *testing.T) {
	g := testRoom("jie_huangzhong", "caoren")
	g.Players[0].Hand = []card{testCard("slash", spade, 7), testCard("peach", heart, 3)}
	g.Players[1].Hand = []card{testCard("jink", diamond, 2)}
	g.Players[1].HP, g.Players[1].MaxHP = 5, 5
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	if g.Players[1].HP != 3 || g.Pending {
		t.Fatalf("目标手牌不多于界黄忠且体力不少于界黄忠时，此杀不能抵消且伤害 +1: HP=%d pending=%v", g.Players[1].HP, g.Pending)
	}
	// 目标手牌更多、体力更低时两条都不生效。
	h := testRoom("jie_huangzhong", "caoren")
	h.Players[0].Hand = []card{testCard("slash", spade, 7), testCard("peach", heart, 3)}
	h.Players[1].Hand = []card{testCard("jink", diamond, 2), testCard("slash", club, 4)}
	h.Players[1].HP = 3
	testApply(t, &h, 0, move{Action: "play", CardID: h.Players[0].Hand[0].ID})
	if h.PendingKind != "strike" || h.PendingDamage != 1 {
		t.Fatalf("条件不满足时应照常询问闪: %s %d", h.PendingKind, h.PendingDamage)
	}
}

func TestJieXushengPojunAsksBeforeSlashAndBoostsDamage(t *testing.T) {
	g := testRoom("jie_xusheng", "caoren")
	g.Players[0].Hand = []card{testCard("slash", spade, 7)}
	g.Players[1].Hand = []card{testCard("jink", diamond, 2), testCard("peach", heart, 3)}
	testApply(t, &g, 0, move{Action: "play", CardID: g.Players[0].Hand[0].ID})
	if !g.Pending || g.PendingKind != promptKind || g.Prompt == nil || g.Prompt.Key != "pojun_jie" || g.Prompt.Amount != 4 {
		t.Fatalf("界徐盛使用杀后应先询问破军: %+v", g.Prompt)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind})
	if g.PendingKind != "area-pick" || g.Players[0].PojunLeft != 4 {
		t.Fatalf("发动破军后应进入移出游戏的选牌: %s %d", g.PendingKind, g.Players[0].PojunLeft)
	}
	testApply(t, &g, 0, move{Action: "accept"})
	if g.PendingKind != "strike" || g.PendingTarget != 1 {
		t.Fatalf("选牌结束后应继续结算这张杀: %s %d", g.PendingKind, g.PendingTarget)
	}

	h := testRoom("jie_xusheng", "caoren")
	h.Players[0].Hand = []card{testCard("slash", spade, 7), testCard("peach", heart, 3)}
	h.Players[1].Hand = []card{testCard("jink", diamond, 2)}
	testApply(t, &h, 0, move{Action: "play", CardID: h.Players[0].Hand[0].ID})
	testApply(t, &h, 0, move{Action: "accept"})
	if h.PendingKind != "strike" || h.PendingDamage != 2 {
		t.Fatalf("目标的手牌与装备都不多于界徐盛时伤害 +1: %s %d", h.PendingKind, h.PendingDamage)
	}
	testApply(t, &h, 1, move{Action: "accept"})
	if h.Players[1].HP != 2 {
		t.Fatalf("破军加成后应受到 2 点伤害: %d", h.Players[1].HP)
	}
}
