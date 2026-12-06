package main

import (
	"slices"
	"testing"
)

func TestJieHillRoster(t *testing.T) {
	for id, skills := range map[string][]string{
		"jie_dongzhuo":        {"roulin", "benghuai_jie", "jiuchi_jie", "baonue"},
		"jie_dengai":          {"tuntian_jie", "zaoxian_jie"},
		"jie_zhurong":         {"juxiang", "lieren_jie", "changbiao_jie"},
		"jie_jiangwei":        {"tiaoxin_jie", "zhiji_jie"},
		"jie_jiaxu":           {"weimu_jie", "luanwu_jie", "wansha_jie"},
		"jie_lusu":            {"haoshi_jie", "dimeng_jie"},
		"jie_zhanghe":         {"qiaobian_jie"},
		"jie_menghuo":         {"huoshou", "zaiqi_jie"},
		"jie_xuhuang":         {"duanliang_jie", "jiezhi_jie"},
		"jie_caiwenji":        {"duanchang", "beige_jie"},
		"jie_xunyu":           {"quhu", "jieming_jie"},
		"jie_dianwei":         {"qiangxi_jie", "ninge_jie"},
		"jie_yanliangwenchou": {"shuangxiong_jie"},
		"jie_erzhang":         {"zhijian_jie", "guzheng_jie"},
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
	for _, id := range []string{"roulin", "huoshou", "wushuang", "weimu_jie", "wansha_jie", "duanchang", "benghuai_jie"} {
		if !lockedSkills[id] {
			t.Errorf("%s 是锁定技", id)
		}
	}
	for _, id := range []string{"luanwu_jie", "niepan", "zaoxian_jie", "zhiji_jie"} {
		if !incarnationExcluded[id] {
			t.Errorf("%s 不应被化身继承", id)
		}
	}
}

// 酒池把黑桃手牌当酒使用，支付的黑桃牌只进弃牌堆一次。
func TestJieDongzhuoJiuchiPaysOnce(t *testing.T) {
	g := testRoom("jie_dongzhuo", "caoren")
	wine := testCard("peach", spade, 5)
	g.Players[0].Hand = []card{wine}
	g.Deck = []card{testCard("jink", club, 2)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "jiuchi_jie", Choice: "analeptic", CardIDs: []int{wine.ID}})
	if !g.Players[0].Drunk {
		t.Fatal("酒池应视为使用一张酒")
	}
	count := 0
	for _, c := range g.Discard {
		if c.ID == wine.ID {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("支付的黑桃牌应只进入弃牌堆一次，实际 %d 次", count)
	}
}

// 长标把多张手牌当杀使用，支付后这些牌只进弃牌堆一次。
func TestJieZhurongChangbiaoPaysOnce(t *testing.T) {
	g := testRoom("jie_zhurong", "caoren")
	first, second := testCard("duel", diamond, 1), testCard("jink", diamond, 8)
	g.Players[0].Hand = []card{first, second}
	g.Players[1].Hand = nil
	testApply(t, &g, 0, move{Action: "skill", Skill: "changbiao_jie", Choice: "slash", CardIDs: []int{first.ID, second.ID}, Target: 1})
	for _, paid := range []card{first, second} {
		count := 0
		for _, c := range g.Discard {
			if c.ID == paid.ID {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("长标支付的牌 %s 应只进入弃牌堆一次，实际 %d 次", cardByID(paid.Kind).Name, count)
		}
	}
}

func TestJieZhurongAIRecalculatesDiscardAfterChangbiao(t *testing.T) {
	for _, difficulty := range []int{aiStandard, aiExpert, aiHell} {
		g := testRoom("jie_zhurong", "caoren")
		g.Players[0].ID, g.Players[0].HP = computerID, 1
		g.Players[0].mark(jieHillChangbiaoDraw, 2)
		g.Players[0].Hand = []card{testCard("jink", club, 2)}
		for rank := 3; rank <= 7; rank++ {
			g.Deck = append(g.Deck, testCard("jink", club, rank))
		}
		if err := g.stepAI(0, difficulty); err != nil {
			t.Fatalf("难度 %d 的电脑应按长标补牌后的手牌弃置: %v", difficulty, err)
		}
		if g.Turn != 1 || len(g.Players[0].Hand) != 1 || len(g.Discard) != 2 {
			t.Fatalf("长标应只补两张并结束回合: 当前席位 %d，手牌 %v，弃牌 %v", g.Turn, g.Players[0].Hand, g.Discard)
		}
	}
}

func TestJieShuangxiongConvertedCardIsDiscardedOnce(t *testing.T) {
	g := testRoom("jie_yanliangwenchou", "caoren")
	g.Players[0].mark(jieHillShuangColor, 1)
	cost := testCard("jink", spade, 8)
	g.Players[0].Hand = []card{cost}
	testApply(t, &g, 0, move{Action: "skill", Skill: "shuangxiong_jie", Choice: "play", CardIDs: []int{cost.ID}, Target: 1})
	if g.Pending {
		testApply(t, &g, 1, move{Action: "accept"})
	}
	if !slices.Equal(g.Discard, []card{cost}) || len(g.Players[0].Hand) != 0 || g.Players[1].HP != 3 {
		t.Fatalf("双雄应结算一次决斗，且实体材料只能出现一次: 弃牌 %v，对手体力 %d", g.Discard, g.Players[1].HP)
	}
}

func TestJieXuhuangDuanliangCannotUseItsOwnHorseRange(t *testing.T) {
	g := teamRoom("jie_xuhuang", "caoren", "guanyu", "caocao")
	horse, hand := testCard("zixing", club, 13), testCard("jink", spade, 7)
	for _, difficulty := range []int{aiStandard, aiExpert} {
		withHorse := teamRoom("jie_xuhuang", "caoren", "guanyu", "caocao")
		withHorse.Players[0].HorseMinus, withHorse.Players[0].DealtDamage = &horse, true
		withHorse.Players[0].Hand = []card{hand}
		if err := withHorse.stepAI(0, difficulty); err != nil {
			t.Fatalf("难度 %d 的断粮应产生合法行动: %v", difficulty, err)
		}
	}
	g.Players[0].HorseMinus, g.Players[0].DealtDamage = &horse, true
	g.Players[0].Hand = []card{hand}
	if !g.jieHillDuanliangCanTarget(0, 2, hand) || g.jieHillDuanliangCanTarget(0, 2, horse) {
		t.Fatal("手牌转化可以借坐骑够到两格目标，转化该坐骑时则不能")
	}
	if err := g.apply(0, move{Action: "skill", Skill: "duanliang_jie", Choice: "supply_shortage", CardIDs: []int{horse.ID}, Target: 2}); err == nil || g.Players[0].HorseMinus == nil {
		t.Fatalf("无效目标不应消耗作为材料的坐骑: %v", err)
	}
	testApply(t, &g, 0, move{Action: "skill", Skill: "duanliang_jie", Choice: "supply_shortage", CardIDs: []int{hand.ID}, Target: 2})
	if !g.Players[2].hasDelayed("supply_shortage") || len(g.Discard) != 0 {
		t.Fatal("合法转化应把实体牌直接放入该角色的判定区")
	}
}

func TestJieErzhangAIOnlyOffersEquipment(t *testing.T) {
	g := teamRoom("jie_erzhang", "caoren", "guanyu", "caocao")
	gear, trick := testCard("renwang_shield", club, 2), testCard("lightning", spade, 1)
	g.Players[0].Hand = []card{trick, gear}
	ally := g.allies(0)[0]
	for _, option := range g.skillActions(0) {
		if option.ID != "zhijian_jie" {
			continue
		}
		if !slices.Equal(option.AllowedCards, []int{gear.ID}) {
			t.Fatalf("直谏应在服务端只提供装备材料: %v", option.AllowedCards)
		}
		action, ok := g.packAIPlay(g.aiTactics(0, aiStandard), []skillAction{option})
		if !ok || action.Target != ally || !slices.Equal(action.CardIDs, []int{gear.ID}) {
			t.Fatalf("电脑应将装备交给队友: %+v", action)
		}
		testApply(t, &g, 0, action)
		if g.Players[ally].Armor == nil || g.Players[ally].Armor.ID != gear.ID {
			t.Fatal("直谏应把装备置入队友的装备区")
		}
		return
	}
	t.Fatal("持有可用装备时应提供直谏")
}

// 双雄把一张牌当决斗使用后，这张牌只应出现在一个牌区。
func TestJieShuangxiongConversionConservesCards(t *testing.T) {
	g := testRoom("jie_yanliangwenchou", "caiyong")
	red := testCard("slash", heart, 3)
	g.Players[0].Hand = []card{red}
	g.Players[0].mark(jieHillShuangColor, 2) // 弃黑牌后可将红牌当决斗使用
	g.Players[1].Hand = []card{testCard("slash", spade, 4), testCard("slash", spade, 5)}
	testApply(t, &g, 0, move{Action: "skill", Skill: "shuangxiong_jie", Choice: "play", CardIDs: []int{red.ID}, Target: 1})
	seen := map[int]int{}
	for _, list := range [][]card{g.Deck, g.Discard} {
		for _, c := range list {
			seen[c.ID]++
		}
	}
	for i := range g.Players {
		for _, c := range g.Players[i].Hand {
			seen[c.ID]++
		}
		for _, c := range g.Players[i].equipment() {
			seen[c.ID]++
		}
	}
	if seen[red.ID] != 1 {
		t.Fatalf("当决斗使用的红牌应只出现在一个牌区，实际 %d 次", seen[red.ID])
	}
}
