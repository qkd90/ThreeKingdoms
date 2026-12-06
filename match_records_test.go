package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMatchRecordsSurviveRematchRoomDeletionAndRestart(t *testing.T) {
	dir := t.TempDir()
	db, err := openDatabase(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()
	newHandler := func() http.Handler {
		return (&server{db: db, dataDir: dir, authSlots: make(chan struct{}, 4), adminNames: parseAdminNames("record-admin")}).routes()
	}
	handler := newHandler()
	call := func(cookie *http.Cookie, method, path string, payload any, status int) *httptest.ResponseRecorder {
		t.Helper()
		var body bytes.Buffer
		if payload != nil {
			if err := json.NewEncoder(&body).Encode(payload); err != nil {
				t.Fatal(err)
			}
		}
		req := httptest.NewRequestWithContext(t.Context(), method, path, &body)
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, req)
		if out.Code != status {
			t.Fatalf("%s %s 返回 %d，预期 %d: %s", method, path, out.Code, status, out.Body.String())
		}
		return out
	}
	decode := func(out *httptest.ResponseRecorder, dest any) {
		t.Helper()
		if err := json.Unmarshal(out.Body.Bytes(), dest); err != nil {
			t.Fatal(err)
		}
	}
	register := func(name string) *http.Cookie {
		t.Helper()
		out := call(nil, "POST", "/api/register", map[string]string{"name": name, "password": "archive-test-only"}, 201)
		return out.Result().Cookies()[0]
	}
	owner, outsider := register("record-admin"), register("record-guest")
	var state roomResponse
	decode(call(owner, "POST", "/api/room", map[string]any{"mode": "solo", "debugEnabled": true}, 201), &state)
	code := state.Room.Code
	if state.Room.MatchID != 0 {
		t.Fatal("等待房间不应提前分配对局 ID")
	}
	act := func(action move) {
		t.Helper()
		action.Code, action.Revision = state.Room.Code, state.Room.Revision
		state = roomResponse{}
		decode(call(owner, "POST", "/api/room/action", action, 200), &state)
	}
	act(move{Action: startRoomAction})
	firstID := state.Room.MatchID
	if firstID != 1 {
		t.Fatalf("首局应得到短 ID 1，得到 %d", firstID)
	}
	botSeat := slices.IndexFunc(state.Room.Seats, func(seat seatView) bool { return seat.Bot })
	if botSeat < 0 {
		t.Fatal("开始选将时必须已有电脑入座")
	}
	act(move{Action: "choose", Role: state.Room.Choices[0]})
	if state.Room.Phase != playing || len(state.Room.DebugCards) == 0 {
		t.Fatal("准备牌局失败")
	}
	firstPath := fmt.Sprintf("/api/admin/matches/%d", firstID)
	call(outsider, "GET", "/api/admin/matches", nil, 403)
	call(owner, "GET", firstPath+"/export", nil, 404)
	var deleted map[string]int
	deletePath := "/api/admin/matches/delete"
	decode(call(owner, "POST", deletePath, map[string][]int64{"ids": {firstID}}, 200), &deleted)
	if deleted["deleted"] != 0 {
		t.Fatal("进行中的对局不能清理")
	}
	dealt := state.Room.DebugCards[0].ID
	act(move{Action: "debug-deal", Target: 0, CardIDs: []int{dealt}})
	act(move{Action: "debug-end"})
	if state.Room.Phase != finished || state.Room.MatchID != firstID {
		t.Fatal("结算页应使用开局时分配的 ID")
	}
	act(move{Action: "rematch"})
	if state.Room.Code != code || state.Room.Phase != waiting || state.Room.MatchID != 0 {
		t.Fatal("再战应先回到原房间等待开始")
	}
	act(move{Action: startRoomAction})
	secondID := state.Room.MatchID
	if secondID != firstID+1 || state.Room.Code != code || state.Room.Phase != choosing {
		t.Fatal("同房间再战应另存一局")
	}
	act(move{Action: "end-game"})
	if state.Room != nil || state.MatchID != secondID {
		t.Fatal("解散房间应返回当前已记录的 ID")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openDatabase(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	db = reopened
	handler = newHandler()

	var listing struct{ Matches []matchSummary }
	decode(call(owner, "GET", "/api/admin/matches?id=1", nil, 200), &listing)
	if len(listing.Matches) != 1 || listing.Matches[0].ID != firstID || listing.Matches[0].StepCount != 4 {
		t.Fatalf("应从新开的数据库找到首局的四个步骤: %+v", listing)
	}
	var replay struct {
		Match matchSummary
		Steps []matchStep
	}
	call(outsider, "GET", firstPath+"/export", nil, 403)
	out := call(owner, "GET", firstPath+"/export", nil, 200)
	if !strings.Contains(out.Header().Get("Content-Disposition"), "jiangguan-match-1.json") {
		t.Fatal("导出文件应含简短编号")
	}
	decode(out, &replay)
	if replay.Match.ID != firstID || len(replay.Steps) != 4 {
		t.Fatal("导出漏记步骤")
	}
	for i, name := range []string{startRoomAction, "choose", "debug-deal", "debug-end"} {
		if replay.Steps[i].Revision != i+2 || replay.Steps[i].Command.Action != name || len(replay.Steps[i].State) == 0 {
			t.Fatalf("存档应按提交顺序保存命令和完整快照，步骤 %d", i+1)
		}
	}
	if !slices.ContainsFunc(replay.Steps[0].Events, func(e matchEvent) bool {
		return e.Move != nil && e.Move.Action == "choose" && e.Seat != nil && *e.Seat == botSeat
	}) || !slices.ContainsFunc(replay.Steps[1].Events, func(e matchEvent) bool {
		return e.Effect != nil && e.Effect.Type == "opening-draw"
	}) {
		t.Fatal("应保存电脑实际选将及开局发牌事件")
	}
	var snapshot room
	if err := json.Unmarshal(replay.Steps[2].State, &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.MatchID != firstID || len(snapshot.Deck) == 0 || !slices.ContainsFunc(snapshot.Players[0].Hand, func(c card) bool { return c.ID == dealt }) {
		t.Fatal("发牌步骤须保存真实手牌和牌堆")
	}
	replay.Steps = nil
	decode(call(owner, "GET", firstPath+"?after=3", nil, 200), &replay)
	if len(replay.Steps) != 2 || replay.Steps[0].Revision != 4 || replay.Steps[0].State != nil {
		t.Fatal("浏览步骤应支持游标并按顺序返回")
	}
	decode(call(owner, "GET", "/api/admin/matches/2", nil, 200), &replay)
	if replay.Match.Status != matchAborted || replay.Steps[len(replay.Steps)-1].Command.Action != "end-game" {
		t.Fatal("解散房间前应保存结束步骤")
	}
	ids := map[string][]int64{"ids": {firstID, secondID}}
	call(outsider, "POST", deletePath, ids, 403)
	decode(call(owner, "POST", deletePath, ids, 200), &deleted)
	var steps int
	if err := db.QueryRow(`SELECT COUNT(*) FROM match_steps`).Scan(&steps); err != nil || steps != 0 || deleted["deleted"] != 2 {
		t.Fatalf("批量清理应连同两局的步骤删除，剩余 %d 步，错误 %v", steps, err)
	}
	call(owner, "GET", firstPath, nil, 404)
	decode(call(owner, "POST", "/api/room", map[string]string{"mode": "solo"}, 201), &state)
	act(move{Action: startRoomAction})
	if state.Room.MatchID != secondID+1 {
		t.Fatal("清理后不能复用旧编号")
	}
}

func TestMatchRetentionUsesChinaCalendarAndKeepsOpenMatches(t *testing.T) {
	db, err := openDatabase(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// 中国时间 1 月 1 日 00:00，保留 12 月起结束的对局。
	now := time.Date(2026, 12, 31, 16, 0, 0, 0, time.UTC)
	cutoff := time.Date(2026, 11, 30, 16, 0, 0, 0, time.UTC).UnixMilli()
	insert := func(end int64) int64 {
		t.Helper()
		var id int64
		if err := db.QueryRow(`INSERT INTO match_records(room_code, mode, players, started_at, ended_at, status)
			VALUES ('ABCDE2', 'solo', '[]', 1, ?, 'test') RETURNING id`, end).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO match_steps(match_id, revision, payload) VALUES (?, 1, X'00')`, id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	old, recent, active := insert(cutoff-1), insert(cutoff), insert(0)
	if n, err := cleanExpiredMatches(t.Context(), db, now); err != nil || n != 1 {
		t.Fatalf("月初应清理一局: %d %v", n, err)
	}
	late := insert(cutoff - 2)
	if n, err := cleanExpiredMatches(t.Context(), db, now.Add(time.Hour)); err != nil || n != 0 {
		t.Fatalf("同月重启后不应再次清理: %d %v", n, err)
	}
	for id, want := range map[int64]int{old: 0, recent: 1, active: 1, late: 1} {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM match_steps WHERE match_id = ?`, id).Scan(&count); err != nil || count != want {
			t.Fatalf("对局 %d 应有 %d 步，实际 %d，错误 %v", id, want, count, err)
		}
	}
	if n, err := cleanExpiredMatches(t.Context(), db, now.AddDate(0, 1, 0)); err != nil || n != 2 {
		t.Fatalf("下月应继续清理满期的两局: %d %v", n, err)
	}
}
