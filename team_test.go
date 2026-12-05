package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func teamTestRoom() room {
	g := room{Version: roomVersion, Phase: playing, Turn: 0, TurnNumber: 2, TwoVTwo: true}
	for i, name := range []string{"甲", "乙", "丙", "丁"} {
		p := &g.Players[i]
		p.ID = int64(i + 1)
		p.Name = name
		p.Role = "caoren"
		p.HP, p.MaxHP = 4, 4
	}
	return g
}

func teamTestApply(t *testing.T, g *room, seat int, action move) {
	t.Helper()
	if err := g.apply(seat, action); err != nil {
		t.Fatalf("执行 %+v 失败: %v", action, err)
	}
}

func TestTeamStrikeTargetsChosenEnemy(t *testing.T) {
	g := teamTestRoom()
	g.Players[0].Hand = []card{{ID: 1, Kind: "slash", Suit: spade, Rank: 7}}
	g.Players[2].Hand = []card{{ID: 11, Kind: "jink", Suit: heart, Rank: 2}}
	teamTestApply(t, &g, 0, move{Action: "play", CardID: 1, Target: 3})
	if !g.Pending || g.PendingTarget != 3 || g.PendingSource != 0 {
		t.Fatalf("杀没有指向所选敌方: %+v", g)
	}
	teamTestApply(t, &g, 3, move{Action: "accept"})
	if g.Players[3].HP != 3 || g.Players[2].HP != 4 {
		t.Fatalf("伤害结算到了错误目标: %d %d", g.Players[2].HP, g.Players[3].HP)
	}
	if err := g.apply(0, move{Action: "play", CardID: 1, Target: 1}); err == nil {
		t.Fatal("不能重复使用已经结算的杀")
	}
}

func TestTeamDistanceSkipsEliminatedSeats(t *testing.T) {
	g := teamTestRoom()
	if g.ringDistance(1, 3) != 2 {
		t.Fatal("四席都存活时，对座距离应为 2")
	}
	g.Players[0].Dead = true
	if g.ringDistance(1, 3) != 1 || g.ringDistance(3, 1) != 1 {
		t.Fatal("有相邻席位阵亡时，两名存活对手之间应有一条距离为 1 的路径")
	}
	g.Players[2].Dead = true
	g.Turn = 1
	g.Players[1].Hand = []card{testCard("slash", spade, 7)}
	if err := g.stepAI(1, aiStandard); err != nil {
		t.Fatal(err)
	}
	if !g.Pending || g.PendingKind != "strike" || g.PendingTarget != 3 {
		t.Fatal("残局中基础档电脑应能对唯一存活对手使用杀")
	}
}

func TestTeamSavageHitsAllOthersInTurn(t *testing.T) {
	g := teamTestRoom()
	g.Players[0].Hand = []card{{ID: 2, Kind: "savage_assault", Suit: spade, Rank: 7}}
	g.Players[1].Hand = []card{{ID: 12, Kind: "slash", Suit: club, Rank: 3}}
	g.Players[2].Hand = []card{{ID: 11, Kind: "slash", Suit: club, Rank: 2}}
	teamTestApply(t, &g, 0, move{Action: "play", CardID: 2})
	if !g.Pending || g.PendingKind != "savage" || g.PendingTarget != 1 {
		t.Fatalf("南蛮入侵应按座次波及所有其他角色: %+v", g.PendingQueue)
	}
	teamTestApply(t, &g, 1, move{Action: "play", CardID: 12})
	if !g.Pending || g.PendingTarget != 2 {
		t.Fatalf("第一个目标结算后没有推进到第二个: %+v", g)
	}
	teamTestApply(t, &g, 2, move{Action: "play", CardID: 11})
	if !g.Pending || g.PendingTarget != 3 {
		t.Fatalf("第二个目标结算后没有推进到第三个: %+v", g)
	}
	teamTestApply(t, &g, 3, move{Action: "accept"})
	if g.Pending || g.Players[2].HP != 4 || g.Players[3].HP != 3 || g.Players[0].HP != 4 || g.Players[1].HP != 4 {
		t.Fatalf("南蛮入侵结算错误: %+v", g.Players)
	}
}

func TestTeamDeathKeepsPlayingUntilTeamWiped(t *testing.T) {
	g := teamTestRoom()
	g.Players[2].HP = 1
	g.damage(0, 2, 1, "skill")
	if g.Phase != playing || !g.Players[2].Dead {
		t.Fatalf("单一敌方阵亡后对战应继续: phase=%s dead=%v", g.Phase, g.Players[2].Dead)
	}
	view := g.view(0)
	if len(view.Seats) != 4 || view.WinnerTeam != nil {
		t.Fatalf("2v2 视图席位错误: %+v", view.Seats)
	}
	g.Players[3].HP = 1
	g.damage(0, 3, 1, "skill")
	if g.Phase != finished {
		t.Fatalf("敌方全灭后对战应结束: %+v", g)
	}
	v0, v1, v2 := g.view(0), g.view(1), g.view(2)
	if v0.WinnerTeam == nil || *v0.WinnerTeam != 0 || !v0.Won || !v1.Won || v2.Won {
		t.Fatalf("团队胜负判定错误: won=%v/%v/%v", v0.Won, v1.Won, v2.Won)
	}
}

func TestTeamTurnOrderSkipsDeadSeats(t *testing.T) {
	g := teamTestRoom()
	g.Players[0].Role, g.Players[1].Role, g.Players[3].Role = "caocao", "sunquan", "ganning"
	g.Deck = []card{{ID: 90, Kind: "jink"}, {ID: 91, Kind: "jink"}, {ID: 92, Kind: "jink"}, {ID: 93, Kind: "jink"}, {ID: 94, Kind: "jink"}, {ID: 95, Kind: "jink"}}
	g.Players[2].Dead = true
	g.startTurn(1)
	if g.Turn != 1 {
		t.Fatalf("起始回合错误: %d", g.Turn)
	}
	if err := g.endTurn(1, nil); err != nil {
		t.Fatal(err)
	}
	if g.Turn != 3 {
		t.Fatalf("1 号座之后应轮到 3 号座: %d", g.Turn)
	}
	if err := g.endTurn(3, nil); err != nil {
		t.Fatal(err)
	}
	if g.Turn != 0 {
		t.Fatalf("3 号座之后应轮到 0 号座: %d", g.Turn)
	}
	if err := g.endTurn(0, nil); err != nil {
		t.Fatal(err)
	}
	if g.Turn != 1 {
		t.Fatalf("阵亡座次应被跳过: %d", g.Turn)
	}
}

func TestTeamSkillTargetsChosenEnemy(t *testing.T) {
	g := teamTestRoom()
	g.Players[0].Role = "dianwei"
	g.Players[0].Hand = []card{{ID: 40, Kind: "axe", Suit: diamond, Rank: 5}}
	teamTestApply(t, &g, 0, move{Action: "skill", Skill: "qiangxi", Choice: "weapon", CardIDs: []int{40}, Target: 3})
	if g.Players[3].HP != 3 || g.Players[2].HP != 4 {
		t.Fatalf("强袭应命中指定敌方: %d %d", g.Players[2].HP, g.Players[3].HP)
	}
}

func TestTeamDimengSwapsChosenHands(t *testing.T) {
	g := teamTestRoom()
	g.Players[0].Role = "lusu"
	g.Players[0].Hand = []card{{ID: 40, Kind: "jink", Suit: heart, Rank: 2}, {ID: 41, Kind: "slash", Suit: spade, Rank: 7}}
	g.Players[0].Armor = &card{ID: 42, Kind: "eight_diagram", Suit: spade, Rank: 2}
	g.Players[1].Hand = []card{{ID: 11, Kind: "peach", Suit: heart, Rank: 3}}
	g.Players[2].Hand = []card{{ID: 12, Kind: "jink", Suit: heart, Rank: 4}, {ID: 13, Kind: "jink", Suit: diamond, Rank: 5}, {ID: 14, Kind: "slash", Suit: club, Rank: 6}}

	view := g.view(0)
	if len(view.You.GearCards) != 1 || view.You.GearCards[0].ID != 42 {
		t.Fatalf("装备栏需要装备 ID 和牌面信息: %+v", view.You.GearCards)
	}
	if len(view.Skills) != 1 || view.Skills[0].ID != "dimeng" || view.Skills[0].Targets != 2 || view.Skills[0].Max != 3 {
		t.Fatalf("缔盟动作应包含双目标和可弃牌上限: %+v", view.Skills)
	}
	if err := g.apply(0, move{Action: "skill", Skill: "dimeng", CardIDs: []int{40}, Targets: []int{1, 2}}); err == nil {
		t.Fatal("缔盟弃牌数不等于目标手牌数差时应被拒绝")
	}
	if err := g.apply(0, move{Action: "skill", Skill: "dimeng", Targets: []int{0, 2}}); err == nil {
		t.Fatal("缔盟不能选择自己为目标")
	}
	teamTestApply(t, &g, 0, move{Action: "skill", Skill: "dimeng", CardIDs: []int{40, 42}, Targets: []int{1, 2}})
	if len(g.Players[0].Hand) != 1 || g.Players[0].Hand[0].ID != 41 || g.Players[0].Armor != nil {
		t.Fatalf("缔盟应弃置所选手牌和装备: %+v", g.Players[0])
	}
	if len(g.Players[1].Hand) != 3 || g.Players[1].Hand[0].ID != 12 || len(g.Players[2].Hand) != 1 || g.Players[2].Hand[0].ID != 11 {
		t.Fatalf("缔盟没有交换所选角色的手牌: %+v %+v", g.Players[1].Hand, g.Players[2].Hand)
	}
	if err := g.apply(0, move{Action: "skill", Skill: "dimeng", CardIDs: []int{41}, Targets: []int{2, 3}}); err == nil {
		t.Fatal("缔盟每阶段限一次")
	}
}

func TestTeamDimengAllowsZeroCostExchange(t *testing.T) {
	g := teamTestRoom()
	g.Players[0].Role = "lusu"
	g.Players[1].Hand = []card{{ID: 21, Kind: "jink", Suit: heart, Rank: 2}}
	g.Players[2].Hand = []card{{ID: 22, Kind: "slash", Suit: club, Rank: 7}}
	teamTestApply(t, &g, 0, move{Action: "skill", Skill: "dimeng", Targets: []int{1, 2}})
	if g.Players[1].Hand[0].ID != 22 || g.Players[2].Hand[0].ID != 21 {
		t.Fatal("手牌数相同时应能不弃牌发动缔盟")
	}
}

func TestTeamRoomFlow(t *testing.T) {
	dir := t.TempDir()
	db, err := openDatabase(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	app := &server{db: db, authSlots: make(chan struct{}, 4)}
	host := httptest.NewServer(app.routes())
	t.Cleanup(func() {
		host.Close()
		db.Close()
	})
	newClient := func(name string) *http.Client {
		t.Helper()
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatal(err)
		}
		client := &http.Client{Jar: jar, Timeout: 5 * time.Second}
		body, _ := json.Marshal(map[string]string{"name": name, "password": "sample-credential"})
		res, err := client.Post(host.URL+"/api/register", "application/json", bytes.NewReader(body))
		if err != nil || res.StatusCode != http.StatusCreated {
			t.Fatalf("注册失败: %v %v", err, res.Status)
		}
		res.Body.Close()
		return client
	}
	call := func(client *http.Client, path string, value any) *roomView {
		t.Helper()
		body, _ := json.Marshal(value)
		res, err := client.Post(host.URL+path, "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, _ := io.ReadAll(res.Body)
		if res.StatusCode >= 300 {
			t.Fatalf("%s: %s %s", path, res.Status, data)
		}
		var out roomResponse
		if len(data) > 0 {
			if err := json.Unmarshal(data, &out); err != nil {
				t.Fatal(err)
			}
		}
		return out.Room
	}
	get := func(client *http.Client) *roomView {
		t.Helper()
		res, err := client.Get(host.URL + "/api/room")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out roomResponse
		if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out.Room
	}
	act := func(client *http.Client, state *roomView, action move) *roomView {
		t.Helper()
		action.Code, action.Revision = state.Code, state.Revision
		return call(client, "/api/room/action", action)
	}

	owner, guest := newClient("队主"), newClient("队友")
	state := call(owner, "/api/room", map[string]string{"mode": "team"})
	if !state.TwoVTwo || state.Phase != waiting || len(state.Seats) != 1 {
		t.Fatalf("2v2 房间创建错误: %+v", state)
	}
	state = act(owner, state, move{Action: "add-ai"})
	if state.Phase != waiting || len(state.Seats) != 3 {
		t.Fatalf("加入两个电脑后应等待好友: %+v", state)
	}
	joined := call(guest, "/api/room/join", map[string]string{"code": state.Code})
	if joined.Phase != choosing || len(joined.Seats) != 4 || !joined.TwoVTwo {
		t.Fatalf("好友加入后应进入选将: %+v", joined)
	}
	ownerPick, guestPick := get(owner), get(guest)
	if len(ownerPick.Choices) != 7 || len(guestPick.Choices) != 7 {
		t.Fatalf("2v2 选将应各分发 7 名候选: owner=%v guest=%v", ownerPick.Choices, guestPick.Choices)
	}
	act(owner, get(owner), move{Action: "choose", Role: ownerPick.Choices[0]})
	act(guest, get(guest), move{Action: "choose", Role: guestPick.Choices[0]})
	ownerView, guestView := get(owner), get(guest)
	if ownerView.Phase != playing || len(ownerView.Seats) != 4 || len(guestView.Seats) != 4 {
		t.Fatalf("四方锁定武将后应开局: %+v", ownerView)
	}
	for _, seat := range ownerView.Seats {
		if seat.Seat >= 2 && (seat.Name == "" || seat.Role == "") {
			t.Fatalf("电脑席位缺少武将: %+v", seat)
		}
	}
	result := act(owner, ownerView, move{Action: "surrender"})
	if result.Phase != finished || result.WinnerTeam == nil || *result.WinnerTeam != 1 || result.Won {
		t.Fatalf("房主认输应判敌方获胜: %+v", result)
	}
	if get(guest).Won {
		t.Fatal("队伍认输后队友也应判负")
	}
	ownerView = act(owner, result, move{Action: "rematch"})
	if ownerView.Phase != finished {
		t.Fatal("仅房主再战时应等待队友")
	}
	guestView = act(guest, get(guest), move{Action: "rematch"})
	if guestView.Phase != choosing || !guestView.TwoVTwo || len(guestView.Seats) != 4 {
		t.Fatalf("双方再战后应回到选将: %+v", guestView)
	}
	act(guest, get(guest), move{Action: "leave"})
	pending := get(owner)
	if pending.Phase != waiting || len(pending.Seats) != 3 {
		t.Fatalf("队友离开后应保留房主与电脑: %+v", pending)
	}
	act(owner, pending, move{Action: "remove-ai"})
	if final := get(owner); final.Phase != waiting || len(final.Seats) != 1 {
		t.Fatalf("移除电脑后应只剩房主: %+v", final)
	}
	act(owner, get(owner), move{Action: "add-ai", Target: 1})
	if withMate := get(owner); withMate.Phase != waiting || len(withMate.Seats) != 2 {
		t.Fatalf("电脑队友应入座 1 号位: %+v", withMate.Seats)
	}
	if slices.ContainsFunc(get(owner).Seats, func(s seatView) bool { return s.Seat == 2 || s.Seat == 3 }) {
		t.Fatal("按座位添加电脑时不应顺带添加其他电脑")
	}
}
