package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"
)

func TestAIStandardChoosesBothCollateralTargets(t *testing.T) {
	g := threeVThreeBattle()
	g.Players[0].Hand = []card{testCard("collateral", club, 12)}
	g.Players[3].HP = 1
	weapon := testCard("spear", spade, 12)
	g.Players[4].Weapon = &weapon
	if err := g.stepAI(0, aiStandard); err != nil {
		t.Fatalf("基础电脑应同时提交合法持刀者和被杀目标: %v", err)
	}
	if g.PendingKind != "collateral" || g.PendingTarget != 4 || !slices.Contains(g.collateralVictims(4), g.PendingAim) {
		t.Fatal("低体力但未装备武器的角色不能成为持刀者")
	}
}

func TestAIExpertUsesRedSlashAgainstRenwangShield(t *testing.T) {
	for _, difficulty := range []int{aiStandard, aiExpert, aiHell} {
		shield := card{ID: 108, Kind: "renwang_shield", Suit: club}
		g := room{Phase: playing, Solo: true, Turn: 1, Players: [seatLimit]player{
			{ID: 1, Role: "xiahoudun", HP: 4, MaxHP: 4, Armor: &shield},
			{ID: computerID, Role: "zhangfei", HP: 4, MaxHP: 4, Hand: []card{
				{ID: 1, Kind: "slash", Suit: spade}, {ID: 22, Kind: "slash", Suit: heart},
			}},
		}}
		if err := g.stepAI(1, difficulty); err != nil {
			t.Fatal(err)
		}
		want := heart
		if difficulty == aiStandard {
			want = spade
		}
		if len(g.CombatEvents) == 0 || g.CombatEvents[0].Suit != want {
			t.Fatalf("难度 %d 使用的杀不符合预期: %+v", difficulty, g.CombatEvents)
		}
	}
}

func TestAIExpertProtectsAlliesAndKeepsIncompleteGuards(t *testing.T) {
	g := room{Phase: playing, TwoVTwo: true, Turn: 0, Players: [seatLimit]player{
		{ID: computerID, Role: "yuanshao", HP: 3, MaxHP: 4, Hand: []card{{ID: 75, Kind: "savage_assault", Suit: spade}}},
		{ID: 2, Role: "xiahoudun", HP: 1, MaxHP: 4},
		{ID: 3, Role: "menghuo", HP: 4, MaxHP: 4},
		{ID: 4, Role: "xiahoudun", HP: 4, MaxHP: 4},
	}}
	if got := g.aiTactics(0, aiExpert).play(); got.Action != "end" {
		t.Fatalf("应保留会危及队友的南蛮入侵: %+v", got)
	}
	g.Players[0].Hand = []card{{ID: 31, Kind: "jink", Suit: heart}}
	g.startPending("strike", 2, 0, 1)
	g.PendingGuard = 2
	if got, chosen := g.aiTactics(0, aiExpert).response(); !chosen || got.Action != "accept" {
		t.Fatalf("只有一张闪时应保留手牌: %+v", got)
	}
	g.resetPending()
	g.Players[0] = player{ID: computerID, Role: "sunshangxiang", HP: 3, MaxHP: 3, Hand: []card{
		{ID: 31, Kind: "jink", Suit: heart}, {ID: 32, Kind: "jink", Suit: heart},
	}}
	if err := g.stepAI(0, aiExpert); err != nil {
		t.Fatal(err)
	}
	if g.Players[1].HP != 2 {
		t.Fatal("即使自己满血，高手难度也应优先用结姻救助低体力队友")
	}
}

func TestAIHellCountsPublicCardsButCannotSeeHiddenCards(t *testing.T) {
	g := room{Phase: playing, Solo: true, Turn: 1, Players: [seatLimit]player{
		{ID: 1, Role: "xiahoudun", HP: 2, MaxHP: 4, Hand: []card{
			{ID: 2, Kind: "slash"}, {ID: 3, Kind: "slash"}, {ID: 4, Kind: "slash"}, {ID: 5, Kind: "slash"}, {ID: 6, Kind: "slash"},
		}},
		{ID: computerID, Role: "xiahoudun", HP: 4, MaxHP: 4, Hand: []card{
			{ID: 22, Kind: "slash", Suit: heart}, {ID: 88, Kind: "dismantlement", Suit: spade},
		}},
	}}
	for i, entry := range standardDeck {
		switch entry.kind {
		case "jink":
			g.discardPublic(card{ID: i + 1, Kind: entry.kind, Suit: entry.suit, Rank: entry.rank})
		case "peach":
			g.Deck = append(g.Deck, card{ID: i + 1, Kind: entry.kind, Suit: entry.suit, Rank: entry.rank})
		}
	}
	expert := g.aiTactics(1, aiExpert)
	hell := g.aiTactics(1, aiHell)
	if expert.responseChance(0, "jink", 1) <= 0 || hell.responseChance(0, "jink", 1) != 0 {
		t.Fatal("地狱难度应记住所有已公开离开牌堆的闪")
	}
	if expert.play().CardID != 88 || hell.play().CardID != 22 {
		t.Fatal("公开记牌应改变出牌选择")
	}
	original := hell.play()
	g.Players[0].Hand[0], g.Deck[0] = g.Deck[0], g.Players[0].Hand[0]
	slices.Reverse(g.Deck)
	g.Discard = slices.Insert(g.Discard, 0, card{ID: 102, Kind: "nullification"})
	if actual := g.aiTactics(1, aiHell); !reflect.DeepEqual(original, actual.play()) ||
		!reflect.DeepEqual(hell.remaining, actual.remaining) {
		t.Fatal("交换隐藏手牌或牌堆顺序不应改变地狱难度的决定")
	}
	g.removeDiscard(g.Discard[1])
	if g.aiTactics(1, aiHell).remaining["jink"] != 1 {
		t.Fatal("取回弃牌应删除对应的公开弃牌记录")
	}
	g.Deck = nil
	if _, ok := g.takeTop(); !ok || len(g.PublicDiscards) != 0 || g.aiTactics(1, aiHell).remaining["jink"] == 0 {
		t.Fatal("重洗后公开弃牌不再是确定无法打出的牌")
	}
}

func TestAIHellUsesPublicPassAsEvidence(t *testing.T) {
	g := room{Phase: playing, Solo: true, Turn: 1, TurnNumber: 3, Players: [seatLimit]player{
		{ID: 1, Role: "zhangfei", HP: 2, MaxHP: 4, Hand: []card{{ID: 1, Kind: "slash"}, {ID: 2, Kind: "slash"}}},
		{ID: computerID, Role: "zhangfei", HP: 4, MaxHP: 4},
	}}
	g.startPending("strike", 1, 0, 1)
	g.acceptPending(0)
	ordinary := g.aiTactics(1, aiExpert).responseChance(0, "jink", 1)
	remembered := g.aiTactics(1, aiHell).responseChance(0, "jink", 1)
	if remembered <= 0 || remembered >= ordinary {
		t.Fatal("公开放弃闪只应降低估算概率，不能据此断定目标没有闪")
	}
	g.Players[0].Hand = append(g.Players[0].Hand, card{ID: 3, Kind: "slash"})
	ordinary = g.aiTactics(1, aiExpert).responseChance(0, "jink", 1)
	if got := g.aiTactics(1, aiHell).responseChance(0, "jink", 1); got != ordinary {
		t.Fatal("目标手牌增加后不应沿用之前的响应判断")
	}
}

func TestAIDifficultyMigratesAndUsesHostPreference(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := openDatabase(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		ALTER TABLE user_settings DROP COLUMN ai_difficulty;
		INSERT INTO users(id, name, login_name, salt, password_hash) VALUES
			(1, '房主', 'host', X'00', X'00'), (2, '客人', 'guest', X'00', X'00');
		INSERT INTO user_settings(user_id, ai_delay_ms) VALUES (1, 3200), (2, 1200);
	`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = openDatabase(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := &server{db: db}
	save := func(id int64, body string) user {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/settings", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		if err := s.saveSettings(w, req, user{ID: id}); err != nil {
			t.Fatal(err)
		}
		var result struct{ User user }
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result.User
	}
	if result := save(2, `{"aiDelayMs":1400}`); result.AIDifficulty != aiStandard {
		t.Fatalf("旧用户默认难度为基础: %+v", result)
	}
	if result := save(1, `{"aiDifficulty":2}`); result.AIDifficulty != aiExpert || result.AIDelayMS != 3200 {
		t.Fatalf("只改难度时应保留旧用户的行动间隔: %+v", result)
	}
	if result := save(1, `{"aiDelayMs":3000}`); result.AIDifficulty != aiExpert {
		t.Fatalf("旧版仅保存行动间隔时应保留难度: %+v", result)
	}
	for _, body := range []string{`{"aiDifficulty":0}`, `{"aiDifficulty":4}`} {
		req := httptest.NewRequest("POST", "/api/settings", bytes.NewBufferString(body))
		if err := s.saveSettings(httptest.NewRecorder(), req, user{ID: 1}); err == nil {
			t.Fatalf("保存无效难度时应拒绝: %s", body)
		}
	}

	shield := card{ID: 108, Kind: "renwang_shield", Suit: club}
	state := room{Version: roomVersion, Code: "ABC234", Revision: 1, Phase: playing, TwoVTwo: true, Turn: 2, Players: [seatLimit]player{
		{ID: 1, Role: "xiahoudun", HP: 4, MaxHP: 4},
		{ID: 2, Role: "xiahoudun", HP: 3, MaxHP: 4, Armor: &shield},
		{ID: computerID, Role: "zhangfei", HP: 4, MaxHP: 4, Hand: []card{
			{ID: 1, Kind: "slash", Suit: spade}, {ID: 22, Kind: "slash", Suit: heart},
		}},
		{ID: computerID, Role: "xiahoudun", HP: 4, MaxHP: 4},
	}}
	payload, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO rooms(code, state) VALUES (?, ?)", state.Code, payload); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO room_seats(user_id, room_code, seat) VALUES (1, ?, 0), (2, ?, 1)", state.Code, state.Code); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{heart, spade} {
		req := httptest.NewRequest("POST", "/api/room/action", bytes.NewBufferString(`{"action":"advance-ai","code":"ABC234","revision":1}`))
		w := httptest.NewRecorder()
		if err := s.roomAction(w, req, user{ID: 2, AIDifficulty: aiStandard}); err != nil {
			t.Fatal(err)
		}
		var result roomResponse
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Room == nil || len(result.Room.CombatEvents) == 0 || result.Room.CombatEvents[0].Suit != want {
			t.Fatalf("由访客推进时，电脑应使用房主当前的难度: %s", w.Body.String())
		}
		if want == heart {
			save(1, `{"aiDifficulty":1}`)
			if _, err := db.Exec("UPDATE rooms SET state = ? WHERE code = ?", payload, state.Code); err != nil {
				t.Fatal(err)
			}
		}
	}
}
