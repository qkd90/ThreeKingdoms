package main

import (
	"slices"
	"testing"
)

func TestAIBingyiSuppliesAllEligibleAllies(t *testing.T) {
	g := room{Version: roomVersion, Phase: playing, ThreeVThree: &threeVThree{}, Turn: 0, TurnNumber: 2}
	for seat := range g.seatCount() {
		g.Players[seat] = player{ID: int64(seat + 1), Role: "caoren", HP: 4, MaxHP: 4}
	}
	g.Players[0].ID, g.Players[0].Role = computerID, "guyong"
	g.Players[0].Hand = []card{testCard("slash", heart, 3), testCard("jink", diamond, 4)}
	g.Players[4].HP = 1
	g.Deck = []card{testCard("jink", heart, 2), testCard("peach", heart, 3), testCard("slash", club, 8)}
	g.askPrompt(promptSpec{Key: "bingyi", Seat: 0, Source: 0, Skip: true})
	for range 2 {
		if err := g.stepAI(0, aiStandard); err != nil {
			t.Fatal(err)
		}
	}
	for seat := range g.seatCount() {
		want := 0
		if seat == 0 {
			want = 3
		} else if g.sameTeam(0, seat) {
			want = 1
		}
		if count := len(g.Players[seat].Hand); count != want {
			t.Fatalf("秉壹结算后，席位 %d 手牌 %d 张，应为 %d 张", seat, count, want)
		}
	}
}

func TestAIDimengTakesCardsForAlly(t *testing.T) {
	for _, difficulty := range []int{aiStandard, aiExpert, aiHell} {
		g := teamTestRoom()
		g.Players[0].ID, g.Players[0].Role = computerID, "lusu"
		g.Players[0].Hand = []card{testCard("jink", heart, 2), testCard("jink", diamond, 3)}
		loot := []card{testCard("peach", heart, 5), testCard("slash", club, 9)}
		g.Players[3].Hand = slices.Clone(loot)
		if err := g.stepAI(0, difficulty); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(g.Players[2].Hand, loot) || len(g.Players[3].Hand) != 0 || len(g.Players[0].Hand) != 0 {
			t.Fatalf("难度 %d 的缔盟应按两张差额付牌，把敌方手牌换给空手队友", difficulty)
		}
	}
}

func TestAIAreaPickUsesPublicEquipmentAndJudgments(t *testing.T) {
	g := teamTestRoom()
	g.Players[0].ID = computerID
	armor, guard := testCard("eight_diagram", spade, 2), testCard("jink", heart, 3)
	g.Players[1].Armor, g.Players[1].Hand = &armor, []card{guard}
	g.setPending(pendingState{Kind: "area-pick", Source: 0, Target: 0, Aim: 1, Declared: "snatch"})
	if err := g.stepAI(0, aiStandard); err != nil {
		t.Fatal(err)
	}
	if g.Players[1].Armor != nil || !slices.Contains(g.Players[0].Hand, armor) || !slices.Contains(g.Players[1].Hand, guard) {
		t.Fatal("夺牌应先拿公开的八卦阵")
	}
	indulgence := testCard("indulgence", diamond, 6)
	g.Players[2].Delayed, g.Players[2].Armor = []card{indulgence}, &armor
	g.setPending(pendingState{Kind: "area-pick", Source: 0, Target: 0, Aim: 2, Declared: "zhiman"})
	if err := g.stepAI(0, aiExpert); err != nil {
		t.Fatal(err)
	}
	if len(g.Players[2].Delayed) != 0 || g.Players[2].Armor == nil {
		t.Fatal("对队友的制蛮应优先解除乐不思蜀并保留其护甲")
	}
}

func TestAIXuanfengSkipsProtectedArmor(t *testing.T) {
	g := teamTestRoom()
	g.Players[0].ID, g.Players[0].Role = computerID, "jie_lingtong"
	guard := testCard("eight_diagram", spade, 2)
	g.Players[1].Role, g.Players[1].Armor = "jie_huangyueying", &guard
	g.Players[3].Hand = []card{testCard("jink", heart, 3)}
	g.askPrompt(promptSpec{Key: "xuanfeng_jie-check", Tag: "equip", Seat: 0, Source: 0, Automatic: true})
	if g.Prompt == nil || !slices.Equal(g.Prompt.Eligible, []int{3}) {
		t.Fatalf("旋风只能指定有合法弃牌的角色，实际询问 %+v", g.Prompt)
	}
	for range 2 {
		if err := g.stepAI(0, aiHell); err != nil {
			t.Fatal(err)
		}
	}
	if g.Pending || len(g.Players[3].Hand) != 0 || g.Players[1].Armor == nil {
		t.Fatal("旋风应弃掉另一名敌人的手牌，并保留受奇才保护的防具")
	}
	stale := pendingState{Kind: "area-pick", Source: 0, Target: 0, Aim: 1, Declared: "xuanfeng_jie"}
	g.PendingQueue = append(g.PendingQueue, stale)
	g.advancePending()
	if g.Pending {
		t.Fatal("轮到选牌时若已无合法牌，应继续处理队列")
	}
	g.setPending(stale)
	if err := g.stepAI(0, aiHell); err != nil || g.Pending {
		t.Fatalf("读档后的无可选牌询问也应结束，错误 %v", err)
	}
}

func TestAITongboCompletesFourSuitsToSupplyAllies(t *testing.T) {
	books := []card{testCard("jink", spade, 2), testCard("slash", spade, 7), testCard("slash", club, 6), testCard("peach", heart, 3)}
	diamondCard := testCard("jink", diamond, 9)
	for _, team := range []bool{true, false} {
		g := teamTestRoom()
		g.TwoVTwo = team
		p := &g.Players[0]
		p.ID, p.Role = computerID, "caiyong"
		p.Shu, p.Hand = slices.Clone(books), []card{diamondCard}
		g.askPrompt(promptSpec{Key: "tongbo", Seat: 0, Source: 0, MinCards: 1, MaxCards: 1, Equipment: true, Skip: true})
		for range 3 {
			if g.Prompt == nil {
				break
			}
			if err := g.stepAI(0, aiStandard); err != nil {
				t.Fatal(err)
			}
		}
		if team {
			if len(p.Shu) != 0 || len(g.Players[2].Hand) != 4 || !slices.Contains(g.Players[2].Hand, diamondCard) {
				t.Fatal("组队时应以唯一方片凑齐四花色，并将四张书交给队友")
			}
		} else if len(g.Players[1].Hand) != 0 || len(p.Shu) != len(books) || !slices.Contains(p.Hand, books[3]) {
			t.Fatal("单挑时应换入更有价值的桃，同时保留四张书，避免给对手交牌")
		}
	}
}

func TestAIGuolunUsesRevealedRankToHelpAnAlly(t *testing.T) {
	g := teamTestRoom()
	g.Players[0].ID, g.Players[0].Role = computerID, "sp_pangtong"
	g.Players[0].Hand = []card{testCard("jink", heart, 12), testCard("jink", diamond, 10), testCard("peach", heart, 5)}
	g.Players[1].Hand = []card{testCard("jink", diamond, 3)}
	g.Players[2].HP = 1
	shown, bonus := testCard("lightning", spade, 1), testCard("jink", diamond, 6)
	g.Players[2].Hand, g.Deck = []card{shown}, []card{bonus}
	for range 3 {
		if err := g.stepAI(0, aiStandard); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Contains(g.Players[0].Hand, shown) || len(g.Players[2].Hand) != 2 || !slices.Contains(g.Players[2].Hand, bonus) {
		t.Fatal("过论应选择缺牌队友，用更高点数的手牌交换，让队友多摸一张")
	}
}

func TestAIShengongSharesDrawEquipmentWithAlly(t *testing.T) {
	g := teamTestRoom()
	g.Players[0].ID, g.Players[0].Role = computerID, "puyuan"
	prior := testCard("forge_writ", diamond, 1)
	g.Players[0].Treasure = &prior
	g.Players[2].HP = 1
	g.askPrompt(promptSpec{Key: "shengong-equip", Seat: 0, Source: 0, Tag: "mount", MinTargets: 1, MaxTargets: 1,
		Options: []string{cardByID("forge_writ").Name, cardByID("forge_case").Name}, Eligible: []int{0, 1, 2, 3}})
	if err := g.stepAI(0, aiStandard); err != nil {
		t.Fatal(err)
	}
	if treasure := g.Players[2].Treasure; treasure == nil || treasure.Kind != "forge_case" || g.Players[0].Treasure != &prior {
		t.Fatal("神工应把能持续摸牌的工匠匣装给有空位的队友")
	}
}

func TestAIWangxiDoesNotSupplyEnemyWithoutAdvantage(t *testing.T) {
	for _, target := range []int{1, 2} {
		g := teamTestRoom()
		g.Players[0].ID, g.Players[0].Role = computerID, "lidian"
		g.Deck = []card{testCard("jink", heart, 2), testCard("slash", club, 7)}
		g.damage(0, target, 1, "duel")
		want := 0
		if g.sameTeam(0, target) {
			want = 1
		}
		if len(g.Players[0].Hand) != want || len(g.Players[target].Hand) != want {
			t.Fatalf("对席位 %d 发动忘隙后，双方应各有 %d 张手牌", target, want)
		}
	}
}

func TestAIHeavenBookChoosesAndSuppliesAlliedCards(t *testing.T) {
	g := teamTestRoom()
	g.Players[0].ID, g.Players[0].Role = computerID, "nanhualaoxian"
	g.Deck = []card{testCard("jink", heart, 2), testCard("slash", club, 7)}
	g.askPrompt(promptSpec{Key: "qingshu-effect", Tag: bookTimings["play-start"], Seat: 0, Source: 0,
		Options: []string{bookEffects["cost-hp"], bookEffects["give-draw"]}})
	if err := g.stepAI(0, aiStandard); err != nil {
		t.Fatal(err)
	}
	if len(g.Books) != 1 || g.Books[0].Effect != "give-draw" {
		t.Fatal("写书时应优先选给己方两人摸牌的效果")
	}
	g.startPromptChain(g.bookOffers(0, "play-start"))
	if err := g.stepAI(0, aiStandard); err != nil {
		t.Fatal(err)
	}
	if len(g.Players[0].Hand) != 1 || len(g.Players[2].Hand) != 1 || len(g.Players[1].Hand)+len(g.Players[3].Hand) != 0 {
		t.Fatal("天书应给自己和队友各摸一张牌")
	}
}

func TestAIAtlasPlaysTowardDrawReward(t *testing.T) {
	g := testRoom("peixiu", "caoren")
	g.Players[0].ID, g.Players[1].ID = computerID, 2
	spadeSlash, clubSlash := testCard("slash", spade, 7), testCard("slash", club, 8)
	g.Players[0].Hand = []card{spadeSlash, clubSlash}
	// 冀州图中央向南可抵达邯郸，得到两张牌。
	g.Players[0].Atlas = &mapAtlas{Routes: []atlasRoute{{Map: 3, Position: 4}}}
	g.Deck = []card{testCard("jink", heart, 2), testCard("peach", heart, 3)}
	if err := g.stepAI(0, aiStandard); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(g.Players[0].Hand, spadeSlash) || slices.Contains(g.Players[0].Hand, clubSlash) {
		t.Fatal("裴秀应先用能抵达摸牌城市的梅花杀")
	}
	for range 3 {
		if !g.Pending {
			break
		}
		if err := g.stepAI(g.PendingTarget, aiStandard); err != nil {
			t.Fatal(err)
		}
	}
	if g.Players[0].Atlas.Routes[0].Position != 7 || len(g.Players[0].Hand) != 3 {
		t.Fatal("尽览结算后应抵达邯郸并摸两张牌")
	}
}
