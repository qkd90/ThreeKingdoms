package main

import (
	"encoding/json"
	"testing"
)

func init() {
	registerPrompt("test-prompt", promptHandler{
		Validate: func(g *room, spec promptSpec, answer promptAnswer) error {
			if answer.Declined {
				return nil
			}
			if answer.Option == "摸牌" && len(answer.Cards) != 0 {
				return promptError("选择摸牌时不能选牌")
			}
			if answer.Option == "弃牌" && len(answer.Cards) != 1 {
				return promptError("请选择一张手牌弃置")
			}
			return nil
		},
		Resolve: func(g *room, answer promptAnswer) {
			if answer.Declined {
				g.record("测试技能未发动")
				return
			}
			if answer.Option == "摸牌" {
				g.draw(answer.Seat, 1)
				g.record("测试技能摸一张牌")
				return
			}
			g.removeCard(answer.Seat, answer.Cards[0])
			g.discardPublic(answer.Cards[0])
			g.record("测试技能弃置一张牌")
		},
	})
}

func TestPromptAnswerAndDecline(t *testing.T) {
	g := testRoom("caocao", "zhenji")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	g.Players[0].Hand = []card{testCard("slash", spade, 5), testCard("jink", heart, 6)}
	g.Deck = []card{testCard("peach", heart, 7)}

	g.askPrompt(promptSpec{Key: "test-prompt", Name: "测试技能", Text: "请选择一项", Seat: 0, Source: 0,
		Options: []string{"摸牌", "弃牌"}, MaxCards: 1, Skip: true})
	if !g.Pending || g.PendingKind != promptKind {
		t.Fatalf("询问应进入 prompt 等待: %+v", g)
	}
	if actions := g.skillActions(0); len(actions) != 2 || actions[0].Choice != "摸牌" || actions[1].Max != 1 {
		t.Fatalf("询问应向被询问者暴露两个选项: %+v", actions)
	}
	if actions := g.skillActions(1); len(actions) != 0 {
		t.Fatalf("其他席位不应看到询问选项: %+v", actions)
	}
	if view := g.view(0); view.PromptText != "请选择一项" || !view.PromptSkip || view.PromptName != "测试技能" {
		t.Fatalf("视图应公开询问文案: %+v", view)
	}
	if err := g.apply(1, move{Action: "skill", Skill: promptKind, Choice: "摸牌"}); err == nil {
		t.Fatal("非询问对象不应能作答")
	}
	if err := g.apply(0, move{Action: "skill", Skill: promptKind, Choice: "弃牌"}); err == nil {
		t.Fatal("弃牌选项缺少手牌时应被拒绝")
	}
	if err := g.apply(0, move{Action: "skill", Skill: promptKind, Choice: "摸牌", CardIDs: []int{g.Players[0].Hand[0].ID}}); err == nil {
		t.Fatal("摸牌选项不应接受手牌")
	}
	if !g.Pending {
		t.Fatal("校验失败时询问应保持等待")
	}
	discard := g.Players[0].Hand[0]
	testApply(t, &g, 0, move{Action: "skill", Skill: promptKind, Choice: "弃牌", CardIDs: []int{discard.ID}})
	if g.Pending || g.Prompt != nil {
		t.Fatalf("作答后应结束询问: %+v", g)
	}
	if len(g.Players[0].Hand) != 1 || len(g.Discard) != 1 || g.Discard[0].ID != discard.ID {
		t.Fatalf("弃牌选项应弃掉所选手牌: 手牌 %+v 弃牌堆 %+v", g.Players[0].Hand, g.Discard)
	}

	g.askPrompt(promptSpec{Key: "test-prompt", Name: "测试技能", Text: "请选择一项", Seat: 0, Source: 0,
		Options: []string{"摸牌"}, MaxCards: 1, Skip: true})
	testApply(t, &g, 0, move{Action: "accept"})
	if g.Pending || len(g.Players[0].Hand) != 1 {
		t.Fatalf("不发动应直接结束询问且不结算: %+v", g.Players[0].Hand)
	}

	g.askPrompt(promptSpec{Key: "test-prompt", Name: "测试技能", Text: "请选择一项", Seat: 0, Source: 0,
		Options: []string{"摸牌"}, MaxCards: 1})
	if err := g.apply(0, move{Action: "accept"}); err == nil {
		t.Fatal("不允许跳过时「不发动」应被拒绝")
	}
}

func TestPromptSurvivesReloadAndAIAnswer(t *testing.T) {
	g := testRoom("caocao", "zhenji")
	g.Players[0].ID, g.Players[1].ID = computerID, 2
	g.Players[0].Hand = []card{testCard("slash", spade, 5)}
	g.askPrompt(promptSpec{Key: "test-prompt", Name: "测试技能", Text: "请选择一项", Seat: 0, Source: 0,
		Options: []string{"摸牌", "弃牌"}, MaxCards: 1, Skip: true})

	data, err := json.Marshal(g)
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}
	var reloaded room
	if err := json.Unmarshal(data, &reloaded); err != nil {
		t.Fatalf("反序列化失败: %v", err)
	}
	if reloaded.Prompt == nil || reloaded.Prompt.Key != "test-prompt" || !reloaded.Pending {
		t.Fatalf("询问应在存档中保留: %+v", reloaded.Prompt)
	}

	if err := g.stepAI(0, aiStandard); err != nil {
		t.Fatalf("电脑应能回答询问: %v", err)
	}
	if g.Pending || g.Prompt != nil {
		t.Fatalf("电脑作答后应结束询问: %+v", g)
	}
}

func TestPromptForDeadSeatResolvesAsDeclined(t *testing.T) {
	g := testRoom("caocao", "zhenji")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	g.Players[1].Dead = true
	g.askPrompt(promptSpec{Key: "test-prompt", Name: "测试技能", Text: "请选择一项", Seat: 1, Source: 0,
		Options: []string{"摸牌"}, MaxCards: 1, Skip: true})
	if g.Pending || g.Prompt != nil {
		t.Fatalf("阵亡席位不应进入等待: %+v", g)
	}
}

func TestExileReturnsCardsAtTurnEnd(t *testing.T) {
	g := testRoom("caocao", "zhenji")
	g.Players[0].ID, g.Players[1].ID = 1, 2
	hand := testCard("slash", spade, 5)
	gear := testCard("qinggang_sword", spade, 6)
	g.Players[1].Hand = []card{hand}
	g.Players[1].Weapon = &gear
	if !g.exileCard(1, 0, hand) || !g.exileCard(1, 0, gear) {
		t.Fatal("应能把目标的手牌与装备移出游戏")
	}
	if len(g.Exiled) != 2 || len(g.Players[1].Hand) != 0 || g.Players[1].Weapon != nil {
		t.Fatalf("移出后目标区域应为空: %+v", g.Exiled)
	}
	g.afterTurn(0)
	if len(g.Exiled) != 0 || len(g.Players[1].Hand) != 2 {
		t.Fatalf("回合结束应把牌归还给原主: 移出区 %+v 手牌 %+v", g.Exiled, g.Players[1].Hand)
	}
}
