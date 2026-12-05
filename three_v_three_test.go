package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestThreeVThreeRoomChooseAndReconnect(t *testing.T) {
	dir := t.TempDir()
	db, err := openDatabase(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	app := &server{db: db}
	t.Cleanup(func() { app.db.Close() })
	var players [seatLimit]user
	for i := range players {
		account := user{ID: int64(i + 1), Name: fmt.Sprintf("玩家%d", i+1)}
		if _, err := app.db.ExecContext(t.Context(), `INSERT INTO users(id, name, login_name, salt, password_hash)
			VALUES (?, ?, ?, x'00', x'00')`, account.ID, account.Name, account.Name); err != nil {
			t.Fatal(err)
		}
		players[i] = account
	}
	type handler func(http.ResponseWriter, *http.Request, user) error
	call := func(handle handler, seat int, input any, want int) *roomView {
		t.Helper()
		body, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/room", bytes.NewReader(body))
		res := httptest.NewRecorder()
		serve(func(w http.ResponseWriter, r *http.Request) error { return handle(w, r, players[seat]) }).ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("席位 %d 请求 %s 返回 %d，期望 %d，响应 %s", seat, body, res.Code, want, res.Body.String())
		}
		if want >= 400 {
			return nil
		}
		var response roomResponse
		if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		return response.Room
	}
	get := func(seat int) *roomView {
		return call(app.currentRoom, seat, nil, http.StatusOK)
	}
	act := func(seat int, action move, want int) *roomView {
		t.Helper()
		state := get(seat)
		action.Code, action.Revision = state.Code, state.Revision
		return call(app.roomAction, seat, action, want)
	}
	state := call(app.createRoom, 0, map[string]string{"mode": "3v3"}, http.StatusCreated)
	join := map[string]string{"code": state.Code}
	hostAvatar := state.Seats[0].LobbyAvatar
	act(0, move{Action: startThree}, http.StatusConflict)
	state = act(0, move{Action: moveThreeSeat, Target: 5}, http.StatusOK)
	if hostAvatar < 1 || !state.IsHost || state.YourTeam != 1 || len(state.Seats) != 1 ||
		!state.Seats[0].IsYou || state.Seats[0].Seat != 5 || state.Seats[0].LobbyAvatar != hostAvatar {
		t.Fatalf("房主应移到冷方空席并保留头像和权限，席位为 %+v", state.Seats)
	}
	state = call(app.joinRoom, 3, join, http.StatusOK)
	guestAvatar := state.Seats[0].LobbyAvatar
	state = act(3, move{Action: moveThreeSeat, Target: 2}, http.StatusOK)
	if state.IsHost || state.YourTeam != 0 || !slices.ContainsFunc(state.Seats, func(v seatView) bool {
		return v.IsYou && v.Seat == 2 && v.LobbyAvatar == guestAvatar && guestAvatar != hostAvatar
	}) {
		t.Fatalf("好友应能换到暖方并保留自己的头像，席位为 %+v", state.Seats)
	}
	act(0, move{Action: moveThreeSeat, Target: 2}, http.StatusConflict)
	act(0, move{Action: moveThreeSeat, Target: seatLimit}, http.StatusBadRequest)
	for _, joiner := range []struct{ account, seat int }{{4, 3}, {1, 1}, {5, 4}, {2, 0}} {
		state = call(app.joinRoom, joiner.account, join, http.StatusOK)
		if !slices.ContainsFunc(state.Seats, func(v seatView) bool { return v.IsYou && v.Seat == joiner.seat }) {
			t.Fatalf("玩家未入座 %d，席位为 %+v", joiner.seat, state.Seats)
		}
	}
	if state.Phase != waiting || len(state.Choices) != 0 {
		t.Fatalf("六席齐备后应留在大厅等待房主开始，状态为 %+v", state)
	}
	avatars := make(map[string]int, seatLimit)
	var usedAvatars [seatLimit + 1]bool
	for _, seat := range state.Seats {
		n := seat.LobbyAvatar
		if n < 1 || n > seatLimit || usedAvatars[n] {
			t.Fatalf("六席头像应该全部不同，席位为 %+v", state.Seats)
		}
		usedAvatars[n] = true
		avatars[seat.Name] = seat.LobbyAvatar
	}
	if avatars[players[0].Name] != hostAvatar || avatars[players[3].Name] != guestAvatar {
		t.Fatal("新玩家入席后应保留原玩家头像")
	}
	act(3, move{Action: startThree}, http.StatusConflict)
	act(4, move{Action: "leave"}, http.StatusOK)
	if view := get(2); view.Phase != waiting || len(view.Seats) != 5 || view.Closed {
		t.Fatal("成员离席后应保留其他成员并重新等待")
	}
	call(app.joinRoom, 4, join, http.StatusOK)
	state = act(0, move{Action: startThree}, http.StatusOK)
	if !state.IsHost || state.Phase != choosing || len(state.Choices) != 7 || state.TurnNumber != 0 || len(state.Hand) != 0 {
		t.Fatalf("房主开始后应进入各自选将，状态为 %+v", state)
	}
	var accountAt [seatLimit]int
	expectedSeat := [seatLimit]int{5, 1, 0, 2, 3, 4}
	var offered []string
	for i, account := range players {
		view := get(i)
		index := slices.IndexFunc(view.Seats, func(v seatView) bool { return v.IsYou })
		if index < 0 || view.Seats[index].Name != account.Name || view.YourTeam != expectedSeat[i]/3 || view.IsHost != (i == 0) {
			t.Fatalf("换座后应按账号保留房主与阵营，账号 %d 看到 %+v", i, view)
		}
		seat := view.Seats[index]
		if seat.Seat != expectedSeat[i] || seat.Team != seat.Seat/3 || len(view.Choices) != 7 {
			t.Fatalf("牌桌阵营与候选应与实际座次一致: %+v", seat)
		}
		accountAt[seat.Seat] = i
		offered = append(offered, view.Choices...)
	}
	if len(slices.Compact(slices.Sorted(slices.Values(offered)))) != len(offered) {
		t.Fatal("六席候选武将应互不重复")
	}
	act(0, move{Action: startThree}, http.StatusConflict)
	act(1, move{Action: moveThreeSeat, Target: 3}, http.StatusConflict)
	act(1, move{Action: "choose", Role: get(1).Choices[0]}, http.StatusOK)
	if after := get(1); after.Phase != choosing || !after.You.Ready || len(after.Hand) != 0 {
		t.Fatal("锁定武将后应等待其余席位")
	}
	act(1, move{Action: "choose", Role: get(1).Choices[1]}, http.StatusConflict)
	for account := 2; account < len(players); account++ {
		state = act(account, move{Action: "choose", Role: get(account).Choices[0]}, http.StatusOK)
	}
	state = act(0, move{Action: "choose", Role: get(0).Choices[0]}, http.StatusOK)
	if state.Phase != playing || state.ThreeVThree.Round != 1 || state.ThreeVThree.DeadlineAt <= state.ThreeVThree.OvertimeAt {
		t.Fatalf("六席锁定后应开战并启动计时，状态为 %+v", state.ThreeVThree)
	}
	for _, seat := range state.Seats {
		if seat.MaxHP != roleByID(seat.Role).HP {
			t.Fatalf("3v3 所有席位平等，不应有额外体力: %+v", seat)
		}
	}
	act(accountAt[3], move{Action: "play", CardID: 0}, http.StatusConflict)
	if err := app.db.Close(); err != nil {
		t.Fatal(err)
	}
	app.db, err = openDatabase(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if after := get(0); after.Revision != state.Revision || after.ThreeVThree.DeadlineAt != state.ThreeVThree.DeadlineAt {
		t.Fatal("重新打开数据库后应恢复牌局和截止时间")
	}
	state = act(accountAt[4], move{Action: "surrender"}, http.StatusOK)
	if state.Phase != finished || !get(2).Won || get(4).Won {
		t.Fatal("任一成员认输都应按阵营判胜负")
	}
	for seat := range players {
		state = act(seat, move{Action: "rematch"}, http.StatusOK)
	}
	if state.Phase != waiting || len(state.Seats) != 6 || len(state.Choices) != 0 {
		t.Fatal("六人同意后应保留原阵营，等待房主开始")
	}
	for _, seat := range state.Seats {
		if seat.Name != players[accountAt[seat.Seat]].Name || seat.LobbyAvatar != avatars[seat.Name] {
			t.Fatalf("再战应保留座次和头像，席位为 %+v", seat)
		}
	}
	refill := accountAt[0]
	if refill == 0 {
		refill = accountAt[1]
	}
	act(refill, move{Action: "leave"}, http.StatusOK)
	refilled := call(app.joinRoom, refill, join, http.StatusOK)
	if refilled.Phase != waiting || refilled.YourTeam != 0 || len(refilled.Seats) != 6 {
		t.Fatal("重新加入时应能补回暖方空席")
	}
	for account := 1; account < len(players); account++ {
		act(account, move{Action: "leave"}, http.StatusOK)
	}
	state = act(0, move{Action: "add-ai"}, http.StatusOK)
	for _, seat := range state.Seats {
		if seat.LobbyAvatar < 1 || seat.LobbyAvatar > seatLimit {
			t.Fatalf("电脑补位后应有头像，席位为 %+v", seat)
		}
	}
	state = act(0, move{Action: startThree}, http.StatusOK)
	if state.Phase != choosing || len(state.Choices) != 7 {
		t.Fatal("电脑补位后也应进入各自选将")
	}
	for _, seat := range state.Seats {
		if seat.Bot != seat.Ready {
			t.Fatalf("电脑应立即锁定武将: %+v", seat)
		}
	}
	if out := act(0, move{Action: "leave"}, http.StatusOK); out != nil || get(0) != nil {
		t.Fatal("房主应能从新席位解散房间")
	}
}

func TestThreeVThreeLegacyDraftMigration(t *testing.T) {
	g := room{Version: roomVersion, Phase: choosing, Revision: 5, ThreeVThree: &threeVThree{}}
	g.Players[0].ID = 12
	normalizeRoom(&g)
	if g.Phase != waiting || g.OwnerID != 12 || g.Revision != 6 {
		t.Fatal("旧版团队选将的房间应回到大厅，由房主重新开始")
	}
	started := room{Version: roomVersion, Phase: choosing, Revision: 5, ThreeVThree: &threeVThree{}}
	started.Players[0].ID = 12
	started.Choices[0] = []string{"zhangfei"}
	normalizeRoom(&started)
	if started.Phase != choosing || started.OwnerID != 12 || started.Revision != 5 {
		t.Fatal("已分发候选的房间应保留选将进度和房主")
	}
	stuck := room{Version: roomVersion, Phase: playing, Revision: 9, OwnerID: 12, ThreeVThree: &threeVThree{}, DebugEnabled: true,
		Pending: true, PendingKind: "team-turn", PendingTarget: 0}
	stuck.Players[0] = player{ID: 12, Name: "甲", Role: "zhangfei", HP: 4, MaxHP: 4}
	stuck.Players[5] = player{ID: 13, Name: "乙"}
	normalizeRoom(&stuck)
	if stuck.Phase != waiting || stuck.Pending || stuck.Players[0].Role != "" || stuck.OwnerID != 12 || stuck.Revision != 10 {
		t.Fatal("旧版等待认领行动权的房间应回到大厅，由房主重新开始")
	}
	if stuck.ThreeVThree == nil || stuck.seatCount() != 6 || stuck.Players[5].ID != 13 || !stuck.DebugEnabled {
		t.Fatal("旧房迁移应保留 3v3 模式、所有席位与调试设置")
	}
}

func threeVThreeBattle() *room {
	g := &room{Phase: playing, TurnNumber: 1, ThreeVThree: &threeVThree{Round: 1, Acted: [seatLimit]bool{true}}}
	for i := range g.Players {
		g.Players[i] = player{ID: int64(i + 1), Name: fmt.Sprint(i), Role: "zhangfei", HP: 4, MaxHP: 4}
	}
	return g
}

func TestThreeVThreeTurnUnitsAndExtraTurn(t *testing.T) {
	g := threeVThreeBattle()
	end := func(want int) {
		t.Helper()
		if err := g.apply(g.Turn, move{Action: "end"}); err != nil {
			t.Fatal(err)
		}
		if g.Pending {
			t.Fatalf("行动权应自动安排，不应等待认领，当前待响应 %s", g.PendingKind)
		}
		if want >= 0 && g.Turn != want {
			t.Fatalf("应轮到 %d，当前 %d", want, g.Turn)
		}
	}
	g.ExtraTurnTarget = 5
	end(4)
	if g.ThreeVThree.Acted[4] {
		t.Fatal("额外回合不应消耗轮内行动机会")
	}
	end(1)
	end(2)
	end(3)
	g.Players[2].Dead = true
	end(4)
	end(5)
	end(-1)
	if g.ThreeVThree.Round != 2 || g.Turn != 3 {
		t.Fatalf("全员行动后应重置行动状态并由另一方开轮，当前第 %d 轮，轮到 %d", g.ThreeVThree.Round, g.Turn)
	}
	if g.ringDistance(0, 5) != 1 || g.ringDistance(0, 3) != 2 {
		t.Fatal("距离应跳过阵亡成员，并沿存活座位取较短一侧")
	}
}

func TestThreeVThreeDirectedTrickAndRescue(t *testing.T) {
	g := threeVThreeBattle()
	g.Players[0].Hand = []card{{ID: 1, Kind: "archery_attack"}}
	g.Players[2].HP, g.Players[3].HP = 1, 1
	g.Players[1].Hand = []card{{ID: 2, Kind: "peach"}}
	g.Deck = []card{{ID: 3, Kind: "slash"}, {ID: 4, Kind: "jink"}, {ID: 5, Kind: "slash"}}
	if err := g.apply(0, move{Action: "play", CardID: 1, Direction: "counterclockwise"}); err != nil {
		t.Fatal(err)
	}
	accept := func(seat int, kind string) {
		t.Helper()
		if !g.Pending || g.PendingTarget != seat || g.PendingKind != kind {
			t.Fatalf("应由 %d 响应 %s，当前为 %d %s", seat, kind, g.PendingTarget, g.PendingKind)
		}
		if err := g.apply(seat, move{Action: "accept"}); err != nil {
			t.Fatal(err)
		}
	}
	accept(2, "archery")
	for _, seat := range []int{0, 2, 5, 3, 4, 1} {
		accept(seat, "dying")
	}
	if !g.Players[2].Dead || len(g.Players[0].Hand) != 3 || g.Phase != playing {
		t.Fatal("击杀队友同样奖励三张牌，敌方未全灭时对局继续")
	}
	accept(5, "archery")
	accept(3, "archery")
	for _, seat := range []int{0, 5, 3, 4} {
		accept(seat, "dying")
	}
	if err := g.apply(1, move{Action: "play", CardID: 2}); err != nil {
		t.Fatal(err)
	}
	if g.Players[3].HP != 1 || g.Players[3].Dead {
		t.Fatal("逆时针轮到最后一名角色时仍可救回队友")
	}
	accept(4, "archery")
	accept(1, "archery")
	g.damage(0, 3, 1, "skill")
	if !g.Players[3].Dead || g.Phase != playing {
		t.Fatal("敌方仍有存活成员时对局应继续")
	}
}

func TestThreeVThreeEliminationAndKillReward(t *testing.T) {
	g := threeVThreeBattle()
	g.Deck = []card{
		{ID: 1, Kind: "slash"}, {ID: 2, Kind: "slash"}, {ID: 3, Kind: "slash"},
		{ID: 4, Kind: "slash"}, {ID: 5, Kind: "slash"}, {ID: 6, Kind: "slash"},
	}
	for _, target := range []int{3, 4, 5} {
		g.Players[target].HP = 1
	}
	for _, target := range []int{3, 4} {
		g.damage(0, target, 1, "skill")
		if !g.Players[target].Dead || g.Phase != playing {
			t.Fatalf("击杀 %d 后对局应继续", target)
		}
	}
	if len(g.Players[0].Hand) != 6 {
		t.Fatalf("每次击杀都应摸三张牌，实际 %d 张", len(g.Players[0].Hand))
	}
	g.PendingQueue = []pendingState{{Kind: "savage", Target: 2, Damage: 1}}
	g.damage(0, 5, 1, "skill")
	if g.Phase != finished || g.Winner != 0 || g.Pending || len(g.PendingQueue) != 0 {
		t.Fatal("敌方全部阵亡后应立即判暖方获胜")
	}
	if !g.view(2).Won || g.view(4).Won {
		t.Fatal("胜负应按阵营判定")
	}
}

func TestThreeVThreeDeckDrawAndHalberd(t *testing.T) {
	g := threeVThreeBattle()
	g.TurnNumber = 0
	g.startGame(0)
	if len(g.Deck) != 80 || len(g.Players[0].Hand) != 6 {
		t.Fatal("106 张牌应先发 24 张起手牌，首回合再摸两张")
	}
	for _, p := range g.Players {
		if slices.ContainsFunc(p.Hand, func(c card) bool { return c.Kind == "lightning" }) {
			t.Fatal("起手牌不应含闪电")
		}
	}
	if slices.ContainsFunc(g.Deck, func(c card) bool { return c.Kind == "lightning" }) {
		t.Fatal("牌堆不应含闪电")
	}
	g.Players[0].Hand = []card{{ID: 1000, Kind: "slash"}}
	g.Players[0].Weapon = &card{ID: 1001, Kind: "halberd"}
	if g.view(0).Hand[0].MaxTargets != 3 {
		t.Fatal("装备方天画戟的最后一张杀允许选择三名目标")
	}
	if err := g.apply(0, move{Action: "play", CardID: 1000, Target: 5, Targets: []int{5, 5}}); err == nil {
		t.Fatal("方天画戟的目标应互不重复")
	}
	if err := g.apply(0, move{Action: "play", CardID: 1000, Target: 5, Targets: []int{5, 1, 4}}); err != nil {
		t.Fatal(err)
	}
	for _, seat := range []int{5, 1, 4} {
		if !g.Pending || g.PendingTarget != seat {
			t.Fatalf("应按所选顺序由 %d 响应杀", seat)
		}
		if err := g.apply(seat, move{Action: "accept"}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestThreeVThreeTimeoutRules(t *testing.T) {
	t.Run("存活人数优先", func(t *testing.T) {
		g := threeVThreeBattle()
		g.Players[4].Dead = true
		for i := range 3 {
			g.Players[i].HP = 1
		}
		g.finishThreeVThreeOnTime()
		if g.Winner != 0 {
			t.Fatal("暖方存活人数更多，应获胜")
		}
	})
	t.Run("同人数比较体力损失", func(t *testing.T) {
		g := threeVThreeBattle()
		g.Players[0].HP--
		g.finishThreeVThreeOnTime()
		if g.Winner != 3 {
			t.Fatal("冷方损失体力更少，应获胜")
		}
	})
	t.Run("本轮结束同分判平", func(t *testing.T) {
		g := threeVThreeBattle()
		g.ThreeVThree.OvertimeAt = time.Now().Add(-time.Second).UnixMilli()
		g.ThreeVThree.Acted = [seatLimit]bool{true, true, true, true, true, true}
		if g.threeVThreeExpired(time.Now()) {
			t.Fatal("应允许在加时内完成当前轮")
		}
		if err := g.apply(0, move{Action: "end"}); err != nil {
			t.Fatal(err)
		}
		if view := g.view(0); view.Phase != finished || !view.ThreeVThree.TimedOut || view.WinnerTeam != nil || view.Won {
			t.Fatal("同分应判平局，所有玩家均无获胜标记")
		}
	})
	t.Run("满五分钟加时后读取即结算", func(t *testing.T) {
		g := threeVThreeBattle()
		g.Code, g.Version, g.Revision = "ABC234", roomVersion, 8
		g.ThreeVThree.OvertimeAt = time.Now().Add(-threeVThreeOvertime - time.Second).UnixMilli()
		g.Players[0].HP--
		db, err := openDatabase(t.Context(), t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		data, err := json.Marshal(g)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(t.Context(), `INSERT INTO users(id, name, login_name, salt, password_hash)
			VALUES (1, '玩家', 'player', x'00', x'00');
			INSERT INTO rooms(code, state) VALUES ('ABC234', ?);
			INSERT INTO room_seats VALUES (1, 'ABC234', 0);`, data); err != nil {
			t.Fatal(err)
		}
		account := user{ID: 1}
		req := httptest.NewRequest(http.MethodGet, "/api/room", nil)
		req.Header.Set("If-None-Match", `"ABC234-8-0"`)
		res := httptest.NewRecorder()
		if err := (&server{db: db}).currentRoom(res, req, account); err != nil {
			t.Fatal(err)
		}
		if res.Code != http.StatusOK || res.Header().Get("ETag") != `"ABC234-9-0"` {
			t.Fatal("超时后读取应返回新的版本")
		}
		stored, _, err := findMembership(t.Context(), db, account)
		if err != nil || stored == nil || stored.Phase != finished || stored.Winner != 3 || !stored.ThreeVThree.TimedOut {
			t.Fatal("加时结束应保存限时裁定结果", err)
		}
	})
}

func TestUpgradeRoomSeatsPreservesExistingMembership(t *testing.T) {
	dir := t.TempDir()
	db, err := openDatabase(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.ExecContext(t.Context(), `DROP TABLE room_seats;
		CREATE TABLE room_seats (
			user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
			room_code TEXT NOT NULL REFERENCES rooms(code) ON DELETE CASCADE,
			seat INTEGER NOT NULL CHECK (seat IN (0, 1)), UNIQUE(room_code, seat)
		);
		PRAGMA user_version = 0;
		INSERT INTO users(id, name, login_name, salt, password_hash)
			VALUES (1, '玩家一', 'one', x'00', x'00'), (2, '玩家二', 'two', x'00', x'00');
		INSERT INTO rooms(code, state) VALUES ('ABC234', '{"Version":2,"Phase":"playing","Players":[{"ID":1},{"ID":2},{},{}]}');
		INSERT INTO room_seats VALUES (1, 'ABC234', 0);`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = openDatabase(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	game, seat, err := findMembership(t.Context(), db, user{ID: 1})
	if err != nil || game == nil || seat != 0 || game.Phase != playing || game.seatCount() != 2 {
		t.Fatalf("应保留旧房间状态及座次，房间 %v，位置 %d，错误 %v", game, seat, err)
	}
	if _, err := db.ExecContext(t.Context(), `INSERT INTO room_seats VALUES (2, 'ABC234', 5);`); err != nil {
		t.Fatalf("迁移后应能保存第六个座位: %v", err)
	}
	if _, err := db.ExecContext(t.Context(), `DELETE FROM rooms WHERE code = 'ABC234';`); err != nil {
		t.Fatalf("删除房间应级联删除席位: %v", err)
	}
	var rest int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM room_seats`).Scan(&rest); err != nil || rest != 0 {
		t.Fatalf("房间删除后应继续级联删除席位，剩余 %d，错误 %v", rest, err)
	}
}
