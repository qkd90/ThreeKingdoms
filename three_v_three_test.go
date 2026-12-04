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

func TestThreeVThreeRoomDraftAndReconnect(t *testing.T) {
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
	act(0, move{Action: startThree}, http.StatusConflict)
	for _, seat := range []int{3, 1, 4, 2, 5} {
		state = call(app.joinRoom, seat, join, http.StatusOK)
		if !slices.ContainsFunc(state.Seats, func(v seatView) bool { return v.IsYou && v.Seat == seat }) {
			t.Fatalf("玩家未入座 %d，席位为 %+v", seat, state.Seats)
		}
	}
	if state.Phase != waiting || state.ThreeVThree.Stage != "" || len(state.ThreeVThree.Pool) != 0 ||
		slices.ContainsFunc(state.Seats, func(v seatView) bool { return v.Captain }) {
		t.Fatalf("六席齐备后应留在大厅等待房主开始，状态为 %+v", state)
	}
	act(3, move{Action: startThree}, http.StatusConflict)
	act(4, move{Action: "leave"}, http.StatusOK)
	if view := get(2); view.Phase != waiting || len(view.Seats) != 5 || view.Closed {
		t.Fatal("成员离席后应保留其他成员并重新等待")
	}
	call(app.joinRoom, 4, join, http.StatusOK)
	state = act(0, move{Action: startThree}, http.StatusOK)
	if !state.IsHost || state.Phase != choosing || state.ThreeVThree.Stage != draftOrder ||
		len(state.ThreeVThree.Pool) != 23 || state.TurnNumber != 0 || len(state.Hand) != 0 {
		t.Fatalf("房主开始后应先分配身份和候选，状态为 %+v", state)
	}
	pool := slices.Clone(state.ThreeVThree.Pool)
	slices.Sort(pool)
	if len(slices.Compact(pool)) != 23 {
		t.Fatal("候选武将应有 23 名且互不重复")
	}
	var accountAt [seatLimit]int
	for i, account := range players {
		view := get(i)
		index := slices.IndexFunc(view.Seats, func(v seatView) bool { return v.IsYou })
		if index < 0 || view.Seats[index].Name != account.Name || view.YourTeam != i/3 || view.IsHost != (i == 0) {
			t.Fatalf("换座后应按账号保留房主与阵营，账号 %d 看到 %+v", i, view)
		}
		seat := view.Seats[index]
		if seat.Captain != (seat.Seat%3 == 0) {
			t.Fatalf("牌桌身份与实际座次不一致: %+v", seat)
		}
		accountAt[seat.Seat] = i
	}
	act(0, move{Action: startThree}, http.StatusConflict)
	warmCaptain, coolCaptain := accountAt[0], accountAt[3]
	act(accountAt[1], move{Action: draftOrder, Target: 0}, http.StatusConflict)
	state = act(warmCaptain, move{Action: draftOrder, Target: 3}, http.StatusOK)
	for i, seat := range []int{3, 0, 0, 3, 3, 0, 0, 3, 3, 0, 0, 3} {
		if state.ThreeVThree.DecisionSeat != seat || len(state.ThreeVThree.Pool) != 23-i {
			t.Fatalf("第 %d 次挑将顺序错误，状态为 %+v", i+1, state.ThreeVThree)
		}
		state = act(accountAt[seat], move{Action: draftPick, Role: state.ThreeVThree.Pool[0]}, http.StatusOK)
		if i == 0 {
			act(warmCaptain, move{Action: draftPick, Role: state.ThreeVThree.Picks[1][0]}, http.StatusBadRequest)
		}
	}
	warm, cool := state.ThreeVThree.Picks[0], state.ThreeVThree.Picks[1]
	act(warmCaptain, move{Action: deployTeam, Roles: []string{warm[0], warm[0], cool[0]}}, http.StatusBadRequest)
	act(warmCaptain, move{Action: deployTeam, Roles: warm[:3]}, http.StatusOK)
	if enemy := get(coolCaptain); !enemy.ThreeVThree.Ready[0] || enemy.Seats[0].Role != "" {
		t.Fatal("双方锁定前对方的布阵应保密")
	}
	state = act(coolCaptain, move{Action: deployTeam, Roles: cool[:3]}, http.StatusOK)
	if state.ThreeVThree.Stage != openBattle || state.Seats[0].Role != warm[0] {
		t.Fatal("双方锁定后应同时公布阵容")
	}
	state = act(coolCaptain, move{Action: openBattle, Target: 3}, http.StatusOK)
	if state.Phase != playing || !state.YourTurn || state.ThreeVThree.Round != 1 || state.ThreeVThree.DeadlineAt <= state.ThreeVThree.OvertimeAt ||
		state.You.MaxHP != roleByID(cool[0]).HP+1 || state.Seats[0].MaxHP != roleByID(warm[0]).HP+1 {
		t.Fatalf("首回合、计时或主帅体力错误，状态为 %+v", state.ThreeVThree)
	}
	act(accountAt[4], move{Action: "surrender"}, http.StatusConflict)
	act(coolCaptain, move{Action: "end-game"}, http.StatusConflict)
	if warmCaptain != 0 {
		act(warmCaptain, move{Action: "end-game"}, http.StatusConflict)
	}
	if err := app.db.Close(); err != nil {
		t.Fatal(err)
	}
	app.db, err = openDatabase(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if after := get(coolCaptain); after.Revision != state.Revision || after.ThreeVThree.DeadlineAt != state.ThreeVThree.DeadlineAt || !after.YourTurn {
		t.Fatal("重新打开数据库后应恢复当前行动和截止时间")
	}
	state = act(coolCaptain, move{Action: "surrender"}, http.StatusOK)
	if state.Phase != finished || !get(2).Won || get(4).Won {
		t.Fatal("冷方主帅认输后应按阵营判胜负")
	}
	for seat := range players {
		state = act(seat, move{Action: "rematch"}, http.StatusOK)
	}
	if state.Phase != waiting || state.ThreeVThree.Stage != "" || len(state.Seats) != 6 {
		t.Fatal("六人同意后应保留原阵营，等待房主开始")
	}
	refill := warmCaptain
	if refill == 0 {
		refill = accountAt[1]
	}
	act(refill, move{Action: "leave"}, http.StatusOK)
	refilled := call(app.joinRoom, refill, join, http.StatusOK)
	if refilled.Phase != waiting || refilled.YourTeam != 0 || len(refilled.Seats) != 6 {
		t.Fatal("随机换座后应能补回暖方空席")
	}
	for account := 1; account < len(players); account++ {
		act(account, move{Action: "leave"}, http.StatusOK)
	}
	act(0, move{Action: "add-ai"}, http.StatusOK)
	state = act(0, move{Action: startThree}, http.StatusOK)
	if state.Phase != choosing || state.ThreeVThree.Stage != draftOrder || len(state.ThreeVThree.Pool) != 23 {
		t.Fatal("电脑主帅也应先进入牌桌选将")
	}
	warmIsHuman := state.Seats[0].IsYou
	if warmIsHuman {
		state = act(0, move{Action: draftOrder, Target: 3}, http.StatusOK)
	}
	if state.AIWaitMS == nil {
		t.Fatal("电脑选将应安排独立行动")
	}
	if _, err := app.db.ExecContext(t.Context(), `UPDATE rooms SET state = CAST(
		json_set(CAST(state AS TEXT), '$.AINextAt', 0) AS BLOB) WHERE code = ?`, state.Code); err != nil {
		t.Fatal(err)
	}
	state = act(0, move{Action: "advance-ai"}, http.StatusOK)
	poolSize := 23
	if warmIsHuman {
		poolSize--
	}
	if state.Phase != choosing || state.ThreeVThree.Stage != draftPick || len(state.ThreeVThree.Pool) != poolSize {
		t.Fatal("每次只应推进一个电脑选将操作")
	}
	if out := act(0, move{Action: "leave"}, http.StatusOK); out != nil || get(0) != nil {
		t.Fatal("房主应能从随机位置解散房间")
	}
}

func TestThreeVThreeLegacyDraftMigration(t *testing.T) {
	g := room{Version: roomVersion, Phase: choosing, Revision: 5, ThreeVThree: &threeVThree{Stage: draftOrder}}
	g.Players[0].ID = 12
	started := g
	started.ThreeVThree = &threeVThree{Stage: draftPick, Picks: [2][]string{{"zhangfei"}, nil}}
	normalizeRoom(&g)
	if g.Phase != waiting || g.ThreeVThree.Stage != "" || g.OwnerID != 12 || g.Revision != 6 {
		t.Fatal("尚未选将的旧房间应等房主开始，并更新房间版本")
	}
	normalizeRoom(&started)
	if started.Phase != choosing || started.ThreeVThree.Stage != draftPick ||
		!slices.Equal(started.ThreeVThree.Picks[0], []string{"zhangfei"}) || started.OwnerID != 12 {
		t.Fatal("旧房间已开始的选将应保留进度和房主")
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
		if want >= 0 && (g.Turn != want || g.Pending) {
			t.Fatalf("应轮到 %d，当前 %d，待响应 %s", want, g.Turn, g.PendingKind)
		}
	}
	g.ExtraTurnTarget = 5
	end(4)
	if g.ThreeVThree.Acted[4] {
		t.Fatal("额外回合不应消耗轮内行动机会")
	}
	end(-1)
	if g.PendingKind != teamTurn || g.PendingTarget != 3 {
		t.Fatal("暖方主帅行动后应由冷方主帅选择")
	}
	if err := g.apply(3, move{Action: teamTurn, Target: 1}); err == nil {
		t.Fatal("主帅不能安排对方前锋的行动")
	}
	if err := g.apply(3, move{Action: teamTurn, Target: 5}); err != nil {
		t.Fatal(err)
	}
	g.Players[2].Dead = true
	end(4)
	end(1)
	end(3)
	end(-1)
	if g.ThreeVThree.Round != 2 || g.PendingTarget != 3 || !slices.Equal(g.view(3).ThreeVThree.TurnChoices, []int{3, 4, 5}) {
		t.Fatal("新一轮应重置行动状态并由另一方开轮")
	}
	if g.ringDistance(0, 5) != 1 || g.ringDistance(0, 3) != 2 {
		t.Fatal("距离应跳过阵亡的前锋，并沿存活座位取较短一侧")
	}
}

func TestThreeVThreeDirectedTrickRescueAndCaptainDeath(t *testing.T) {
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
		t.Fatal("救援失败后应判前锋阵亡，击杀己方前锋也奖励三张牌")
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
		t.Fatal("逆时针轮到最后一名角色时仍可救回主帅")
	}
	accept(4, "archery")
	accept(1, "archery")
	g.PendingQueue = []pendingState{{Kind: "savage", Target: 2, Damage: 1}}
	g.damage(0, 3, 1, "skill")
	if g.Phase != finished || g.Pending || len(g.PendingQueue) != 0 || !g.view(2).Won || g.view(4).Won {
		t.Fatal("主帅阵亡后应立即结束并按阵营判胜")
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
		t.Fatal(err)
	}
	var rest int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM room_seats`).Scan(&rest); err != nil || rest != 0 {
		t.Fatalf("房间删除后应继续级联删除席位，剩余 %d，错误 %v", rest, err)
	}
}
