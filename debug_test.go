package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestRoomDebugControls(t *testing.T) {
	ctx := context.Background()
	db, err := openDatabase(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	app := &server{db: db}
	owner, guest := user{ID: 1}, user{ID: 2}
	state := room{
		Version: roomVersion, Code: "ABC234", Revision: 1, Phase: playing, OwnerID: owner.ID, Turn: 2, TurnNumber: 2,
		ThreeVThree: &threeVThree{Round: 1},
		Players: [seatLimit]player{
			{ID: guest.ID, Name: "客人", Role: "guanyu", HP: 4, MaxHP: 4},
			{ID: computerID, Role: "xiahoudun", HP: 4, MaxHP: 4},
			{ID: owner.ID, Name: "房主", Role: "zhaoyun", HP: 4, MaxHP: 4},
			{ID: computerID, Role: "zhangfei", HP: 4, MaxHP: 4},
			{ID: computerID, Role: "machao", HP: 4, MaxHP: 4},
			{ID: computerID, Role: "huangyueying", HP: 3, MaxHP: 3},
		},
		Deck: []card{{ID: 9, Kind: "jink"}, {ID: 4, Kind: "peach"}, {ID: 2, Kind: "slash"}, {ID: 8, Kind: "duel"}},
	}
	state.setPending(pendingState{Kind: "strike", Source: 2, Target: 3, Aim: 3, Damage: 1, Guard: 1})
	payload, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO users(id, name, login_name, salt, password_hash) VALUES
		(1, '房主', 'host', X'00', X'00'), (2, '客人', 'guest', X'00', X'00')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO rooms(code, state) VALUES (?, ?)", state.Code, payload); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO room_seats(user_id, room_code, seat) VALUES (1, ?, 2), (2, ?, 0)", state.Code, state.Code); err != nil {
		t.Fatal(err)
	}
	call := func(account user, action move, revision, status int) *roomView {
		t.Helper()
		method, path := http.MethodPost, "/api/room/action"
		handler := app.roomAction
		if action.Action == "" {
			method, path, handler = http.MethodGet, "/api/room", app.currentRoom
		}
		action.Code, action.Revision = state.Code, revision
		body, err := json.Marshal(action)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		w := httptest.NewRecorder()
		serve(func(w http.ResponseWriter, r *http.Request) error { return handler(w, r, account) })(w, req)
		if w.Code != status {
			t.Fatalf("%s: 状态码 %d，期望 %d，响应 %s", action.Action, w.Code, status, w.Body.String())
		}
		if status != http.StatusOK {
			return nil
		}
		var response roomResponse
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Room == nil {
			t.Fatalf("房间响应有误: %v %s", err, w.Body.String())
		}
		return response.Room
	}
	if initial := call(owner, move{}, 0, 200); initial.DebugEnabled || len(initial.DebugCards) != 0 {
		t.Fatal("初始牌局不应开启调试或显示牌堆")
	}
	call(guest, move{Action: "debug-enable"}, 1, 403)
	call(owner, move{Action: "debug-deal", Target: 0, CardIDs: []int{4}}, 1, 409)
	view := call(owner, move{Action: "debug-enable"}, 1, 200)
	if !view.DebugEnabled || len(view.DebugCards) != 4 || view.DebugCards[0].ID != 2 {
		t.Fatalf("房主应看到按牌 ID 排序的发牌选项: %+v", view.DebugCards)
	}
	view = call(owner, move{Action: "debug-pause"}, view.Revision, 200)
	paused := call(guest, move{}, 0, 200)
	if paused.DebugPausedAt == 0 || paused.AIWaitMS != nil || len(paused.DebugCards) != 0 || !paused.Pending {
		t.Fatal("访客应看到暂停和待响应状态，同时看不到电脑计时和牌堆详情")
	}
	call(guest, move{Action: "debug-resume"}, view.Revision, 403)
	call(guest, move{Action: "surrender"}, view.Revision, 409)
	if ai := call(guest, move{Action: "advance-ai"}, view.Revision, 200); ai.Revision != view.Revision || !ai.Pending {
		t.Fatal("暂停期间电脑不应处理待响应结算")
	}
	call(owner, move{Action: "debug-deal", Target: 0, CardIDs: []int{4, 4}}, view.Revision, 400)
	call(owner, move{Action: "debug-deal", Target: 0, CardIDs: []int{4, 99}}, view.Revision, 400)
	call(owner, move{Action: "debug-deal", Target: -1, CardIDs: []int{4}}, view.Revision, 400)
	oldRevision := view.Revision
	view = call(owner, move{Action: "debug-deal", Target: 0, CardIDs: []int{8, 4}}, view.Revision, 200)
	call(owner, move{Action: "debug-deal", Target: 0, CardIDs: []int{2}}, oldRevision, 409)
	saved, _, err := findMembership(ctx, db, guest)
	if err != nil || saved == nil || !reflect.DeepEqual(saved.Deck, []card{state.Deck[0], state.Deck[2]}) ||
		!reflect.DeepEqual(saved.Players[0].Hand, []card{state.Deck[3], state.Deck[1]}) || !saved.Pending || saved.PendingTarget != state.PendingTarget {
		t.Fatalf("发牌应保留剩余牌堆顺序和待响应状态: %v", err)
	}
	view = call(owner, move{Action: "debug-resume"}, view.Revision, 200)
	if view.DebugPausedAt != 0 || view.AIWaitMS == nil || !view.Pending {
		t.Fatal("继续后应恢复电脑计时和暂停前的待响应状态")
	}
	view = call(owner, move{Action: "debug-pause"}, view.Revision, 200)
	if !view.DebugCanStep || view.AIWaitMS != nil {
		t.Fatal("暂停期间房主应可手动推进电脑响应")
	}
	call(guest, move{Action: "debug-step-response"}, view.Revision, 403)
	call(owner, move{Action: "debug-change-hero", Role: "zhouyu"}, view.Revision, 409)
	view = call(owner, move{Action: "debug-step-response"}, view.Revision, 200)
	if view.Pending || view.DebugPausedAt == 0 || !view.YourTurn || view.Seats[3].HP != 3 {
		t.Fatal("单步响应应结算伤害并继续暂停")
	}
	call(guest, move{Action: "play", CardID: 8, Target: 2}, view.Revision, 409)
	if _, err := db.Exec(`INSERT INTO disabled_heroes(role_id) VALUES ('machao')`); err != nil {
		t.Fatal(err)
	}
	heroList := httptest.NewRecorder()
	if err := app.debugHeroes(heroList, httptest.NewRequest(http.MethodGet, "/api/room/debug/heroes", nil), owner); err != nil {
		t.Fatal(err)
	}
	var list struct {
		Heroes []string `json:"heroes"`
	}
	if err := json.Unmarshal(heroList.Body.Bytes(), &list); err != nil ||
		slices.Contains(list.Heroes, "machao") || !slices.Contains(list.Heroes, "zhouyu") {
		t.Fatalf("暂停换将的列表应排除停用武将: %v", err)
	}
	if err := app.debugHeroes(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/room/debug/heroes", nil), guest); err == nil {
		t.Fatal("只有房主能读取换将列表")
	}
	view = call(owner, move{Action: "debug-deal", Target: 2, CardIDs: []int{2}}, view.Revision, 200)
	call(owner, move{Action: "debug-change-hero", Role: "machao"}, view.Revision, 409)
	view = call(owner, move{Action: "debug-change-hero", Role: "zhouyu", Target: 0}, view.Revision, 200)
	if view.You.Role != "zhouyu" || view.You.HP != roleByID("zhouyu").HP || view.Seats[0].Role != "guanyu" ||
		len(view.Hand) != 1 || view.Hand[0].ID != 2 || !view.Hand[0].Playable || view.DebugPausedAt == 0 {
		t.Fatal("暂停换将只能更换房主，并保留可用手牌")
	}
	// 房主在 3 号位，相邻的 2、4 号位都是敌方；选没有受伤触发技能的张飞。
	view = call(owner, move{Action: "play", CardID: 2, Target: 3}, view.Revision, 200)
	if !view.Pending || !view.DebugCanStep || view.DebugPausedAt == 0 {
		t.Fatal("房主暂停时出的杀应进入正常响应")
	}
	view = call(owner, move{Action: "debug-step-response"}, view.Revision, 200)
	if view.Pending || view.Seats[3].HP != 2 || view.DebugPausedAt == 0 || view.AIWaitMS != nil {
		t.Fatal("单步结算后应能查看攻击结果，且仍不推进电脑回合")
	}
	view = call(owner, move{Action: "end"}, view.Revision, 200)
	if view.YourTurn || view.DebugPausedAt == 0 {
		t.Fatal("手动结束房主回合后应保持暂停")
	}
	view = call(owner, move{Action: "debug-turn"}, view.Revision, 200)
	if !view.YourTurn || view.DebugPausedAt == 0 {
		t.Fatal("切回房主回合后应保持暂停并允许试牌")
	}
	view = call(owner, move{Action: "debug-end"}, view.Revision, 200)
	if view.Phase != finished || !view.DebugEnded || view.Won || view.Winner != "" || view.Pending || view.DebugPausedAt != 0 {
		t.Fatal("手动结束应清理暂停和响应状态，并保留无胜负的结算")
	}
	view = call(owner, move{Action: "rematch"}, view.Revision, 200)
	view = call(guest, move{Action: "rematch"}, view.Revision, 200)
	if view.Phase != waiting || !view.DebugEnabled || view.DebugEnded {
		t.Fatal("再战应沿用房间调试设置，并清理上一局的结算标记")
	}
	var preference bool
	if err := db.QueryRow(`SELECT debug_enabled FROM user_settings WHERE user_id = ?`, owner.ID).Scan(&preference); err != nil || !preference {
		t.Fatalf("牌桌开启调试后应记录到房主账号: %v", err)
	}
	call(owner, move{Action: "debug-disable"}, view.Revision, 200)
	if err := db.QueryRow(`SELECT debug_enabled FROM user_settings WHERE user_id = ?`, owner.ID).Scan(&preference); err != nil || preference {
		t.Fatalf("牌桌关闭调试后应更新房主账号: %v", err)
	}
}

func TestDebugPreferenceFollowsAccount(t *testing.T) {
	host, _ := startAdminServer(t, "")
	owner, guest := adminClient(t, host), adminClient(t, host)
	ownerLogin := map[string]string{"name": "test-debug-host", "password": "local-debug-test-pass"}
	guestLogin := map[string]string{"name": "test-debug-guest", "password": "local-debug-test-pass"}
	call := func(client *http.Client, method, path string, body any, want int) map[string]any {
		t.Helper()
		status, result := adminCall(t, client, host, method, path, body)
		if status != want {
			t.Fatalf("%s %s 返回 %d，预期 %d: %v", method, path, status, want, result)
		}
		return result
	}
	assertDebug := func(body map[string]any, key string, want bool) map[string]any {
		t.Helper()
		item, ok := body[key].(map[string]any)
		if !ok || (item["debugEnabled"] == true) != want {
			t.Fatalf("%s 的调试开关应为 %v: %v", key, want, item)
		}
		return item
	}
	call(owner, "POST", "/api/register", ownerLogin, 201)
	call(guest, "POST", "/api/register", guestLogin, 201)
	created := call(owner, "POST", "/api/room", map[string]string{"mode": "friend"}, 201)
	owned := assertDebug(created, "room", false)
	call(guest, "POST", "/api/room/join", map[string]any{"code": owned["code"]}, 200)
	guestSettings := call(guest, "POST", "/api/settings", map[string]bool{"debugEnabled": true}, 200)
	assertDebug(guestSettings, "user", true)
	assertDebug(guestSettings, "room", false)
	assertDebug(call(owner, "GET", "/api/session", nil, 200), "user", false)
	ownerSettings := call(owner, "POST", "/api/settings", map[string]bool{"debugEnabled": true}, 200)
	assertDebug(ownerSettings, "user", true)
	owned = assertDebug(ownerSettings, "room", true)
	assertDebug(call(guest, "GET", "/api/room", nil, 200), "room", true)
	updated := assertDebug(call(owner, "POST", "/api/settings", map[string]int{"aiDelayMs": 3000, "aiDifficulty": aiExpert}, 200), "user", true)
	if updated["aiDelayMs"] != float64(3000) || updated["aiDifficulty"] != float64(aiExpert) {
		t.Fatal("AI 设置和调试开关应各自保存")
	}
	call(owner, "POST", "/api/room/action", map[string]any{"action": "end-game", "code": owned["code"], "revision": owned["revision"]}, 200)
	call(owner, "POST", "/api/logout", map[string]any{}, 204)
	owner = adminClient(t, host)
	assertDebug(call(owner, "POST", "/api/login", ownerLogin, 200), "user", true)
	assertDebug(call(owner, "GET", "/api/session", nil, 200), "user", true)
	assertDebug(call(owner, "POST", "/api/room", map[string]any{"mode": "solo", "debugEnabled": false}, 201), "room", true)
	closed := call(owner, "POST", "/api/settings", map[string]bool{"debugEnabled": false}, 200)
	assertDebug(closed, "user", false)
	owned = assertDebug(closed, "room", false)
	call(owner, "POST", "/api/room/action", map[string]any{"action": "leave", "code": owned["code"], "revision": owned["revision"]}, 200)
	assertDebug(call(owner, "POST", "/api/room", map[string]string{"mode": "3v3"}, 201), "room", false)
	assertDebug(call(guest, "POST", "/api/room", map[string]string{"mode": "hulao"}, 201), "room", true)
}

func TestDebugPreferenceMigratesFromOwnedRoom(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := openDatabase(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `ALTER TABLE user_settings DROP COLUMN debug_enabled;
		INSERT INTO users(id, name, login_name, salt, password_hash) VALUES
			(1, '房主', 'host', X'00', X'00'), (2, '房客', 'guest', X'00', X'00');
		INSERT INTO user_settings(user_id, ai_delay_ms, ai_difficulty) VALUES (1, 3200, 3);
		INSERT INTO rooms(code, state) VALUES ('ABC234', CAST('{"OwnerID":1,"DebugEnabled":true,"Players":[{"ID":2},{"ID":1}]}' AS BLOB));
		INSERT INTO room_seats(user_id, room_code, seat) VALUES (1, 'ABC234', 1), (2, 'ABC234', 0);`)
	if err != nil {
		db.Close()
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
	var owner, guest bool
	var delay, difficulty int
	if err := db.QueryRowContext(ctx, `SELECT debug_enabled, ai_delay_ms, ai_difficulty,
		COALESCE((SELECT debug_enabled FROM user_settings WHERE user_id = 2), 0)
		FROM user_settings WHERE user_id = 1`).Scan(&owner, &delay, &difficulty, &guest); err != nil {
		t.Fatal(err)
	}
	if !owner || guest || delay != 3200 || difficulty != aiHell {
		t.Fatalf("只继承房主的调试开关，并保留现有 AI 设置: %v %v %d %d", owner, guest, delay, difficulty)
	}
}

func TestPausedDebugThreeVThreeCanAdvanceRound(t *testing.T) {
	pausedAt := time.Now().Add(-time.Hour)
	state := room{Phase: playing, Turn: 5, DebugEnabled: true, DebugPausedAt: pausedAt.UnixMilli(),
		ThreeVThree: &threeVThree{Round: 1}}
	for i := range state.Players {
		state.Players[i] = player{ID: int64(i + 1), Role: "zhangfei", HP: 4, MaxHP: 4}
	}
	if seat := state.nextTurnSeat(5); seat != 0 || state.Phase != playing || state.ThreeVThree.Round != 2 ||
		state.DebugPausedAt != pausedAt.UnixMilli() {
		t.Fatal("调试中手动交接回合应计入下一轮并保持暂停")
	}
}

func TestDebugDisableResumesThreeVThree(t *testing.T) {
	start := time.Unix(1800000000, 0)
	state := room{Phase: playing, DebugEnabled: true, OwnerID: 1,
		Players: [seatLimit]player{{ID: 1}}, ThreeVThree: &threeVThree{Round: 1}}
	if err := state.applyDebug(0, move{Action: "debug-pause"}, start, aiStandard); err != nil {
		t.Fatal(err)
	}
	if err := state.applyDebug(0, move{Action: "debug-disable"}, start.Add(time.Hour), aiStandard); err != nil {
		t.Fatal(err)
	}
	if state.DebugEnabled || state.DebugPausedAt != 0 || state.Phase != playing || state.ThreeVThree.Round != 1 {
		t.Fatal("关闭调试模式后应恢复当前轮")
	}
}
