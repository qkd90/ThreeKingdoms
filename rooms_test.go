package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestTrustedProxyOrigin(t *testing.T) {
	protection := http.NewCrossOriginProtection()
	if err := protection.AddTrustedOrigin("https://game.example.test"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		origin string
		status int
	}{
		{"https://game.example.test", http.StatusBadRequest},
		{"http://backend.example.test", http.StatusBadRequest},
		{"https://other.example.test", http.StatusForbidden},
	} {
		req := httptest.NewRequest(http.MethodPost, "http://backend.example.test/api/login", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", tc.origin)
		res := httptest.NewRecorder()
		(&server{origin: protection}).routes().ServeHTTP(res, req)
		if res.Code != tc.status {
			t.Errorf("来源 %s 返回 %d，期望 %d", tc.origin, res.Code, tc.status)
		}
	}
}

func TestRoomAutoPassStopsAtLegalRescue(t *testing.T) {
	db, err := openDatabase(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	app := &server{db: db}
	state := testRoom("caocao", "zhangfei")
	state.Code, state.Revision, state.OwnerID = "TEST23", 1, 1
	state.Players[0].ID, state.Players[1].ID, state.Players[1].HP = 1, 2, 1
	slash, peach := testCard("slash", spade, 7), testCard("peach", heart, 3)
	state.Players[0].Hand = []card{slash, peach}
	state.Players[1].Hand = []card{testCard("slash", club, 8)}
	payload, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO users(id, name, login_name, salt, password_hash) VALUES
		(1, '甲', 'player_a', X'00', X'00'), (2, '乙', 'player_b', X'00', X'00')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO rooms(code, state) VALUES (?, ?)`, state.Code, payload); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO room_seats(user_id, room_code, seat) VALUES (1, ?, 0), (2, ?, 1)`, state.Code, state.Code); err != nil {
		t.Fatal(err)
	}
	call := func(account int64, revision int, action move) *roomView {
		t.Helper()
		action.Code, action.Revision = state.Code, revision
		body, err := json.Marshal(action)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/room/action", bytes.NewReader(body))
		res := httptest.NewRecorder()
		serve(func(w http.ResponseWriter, r *http.Request) error { return app.roomAction(w, r, user{ID: account}) })(res, req)
		var response roomResponse
		if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil || res.Code != http.StatusOK || response.Room == nil {
			t.Fatalf("%s 失败: %d %s", action.Action, res.Code, res.Body.String())
		}
		return response.Room
	}
	rescue := call(1, 1, move{Action: "play", CardID: slash.ID, Target: 1})
	if rescue.PendingKind != "dying" || rescue.PendingTargetSeat != 0 || !rescue.Responding || rescue.AutoPass ||
		len(rescue.Hand) != 1 || rescue.Hand[0].ID != peach.ID || !rescue.Hand[0].Playable {
		t.Fatalf("自动跳过没有闪和救援牌的对手后，应保留本席的用桃选择: %+v", rescue)
	}
	var skips []string
	for _, event := range rescue.CombatEvents {
		if event.Type == "auto-pass" && event.Source == 1 {
			skips = append(skips, event.Against)
		}
	}
	if !slices.Equal(skips, []string{"strike", "dying"}) {
		t.Fatalf("应按顺序展示自动跳过闪和求桃: %v", skips)
	}
	if retry := call(2, rescue.Revision, move{Action: "advance-ai"}); retry.Revision != rescue.Revision || retry.PendingTargetSeat != 0 {
		t.Fatal("其他席位不能替拥有可用桃的玩家选跳过")
	}
	if saved := call(1, rescue.Revision, move{Action: "play", CardID: peach.ID}); saved.Pending || saved.Rival.HP != 1 {
		t.Fatal("使用桃后应结束救援并恢复目标体力")
	}

	// 旧牌局可能已经保存了一次没有合法选择的求桃响应。
	state.Revision = 20
	state.Players[0].Hand = nil
	state.Players[1].HP = 0
	state.setPending(pendingState{Kind: "dying", Source: 0, Target: 1, Aim: 1})
	state.PendingQueue = []pendingState{{Kind: "dying", Source: 0, Target: 0, Aim: 1}}
	payload, err = json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE rooms SET state = ? WHERE code = ?`, payload, state.Code); err != nil {
		t.Fatal(err)
	}
	completed := call(1, state.Revision, move{Action: "advance-ai"})
	if completed.Pending || completed.Phase != finished || !completed.Rival.Dead {
		t.Fatalf("重连后应推进只能放弃的求桃响应: %+v", completed)
	}
	if retry := call(2, state.Revision, move{Action: "advance-ai"}); retry.Revision != completed.Revision {
		t.Fatal("重复推进同一版本只应返回已经结算的牌局")
	}
}

func TestRoomsAndDuelPersistAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	start := func() (*httptest.Server, *sql.DB, func()) {
		t.Helper()
		db, err := openDatabase(context.Background(), dir)
		if err != nil {
			t.Fatal(err)
		}
		app := &server{db: db, authSlots: make(chan struct{}, 4)}
		host := httptest.NewServer(app.routes())
		close := func() {
			host.Close()
			db.Close()
		}
		t.Cleanup(close)
		return host, db, close
	}
	host, db, close := start()
	newClient := func() *http.Client {
		t.Helper()
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Client{Jar: jar, Timeout: 5 * time.Second}
	}
	call := func(client *http.Client, method, path string, value any, status int, tag string) (*roomView, http.Header) {
		t.Helper()
		body, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequest(method, host.URL+path, bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if tag != "" {
			req.Header.Set("If-None-Match", tag)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			t.Fatalf("%s %s: 状态码 %d，期望 %d，响应 %s", method, path, res.StatusCode, status, data)
		}
		var output roomResponse
		if res.StatusCode < 300 && len(data) != 0 {
			if err := json.Unmarshal(data, &output); err != nil {
				t.Fatal(err)
			}
		}
		return output.Room, res.Header
	}
	get := func(client *http.Client) *roomView {
		state, _ := call(client, "GET", "/api/room", nil, http.StatusOK, "")
		return state
	}
	act := func(client *http.Client, state *roomView, action move, status int) *roomView {
		t.Helper()
		action.Code, action.Revision = state.Code, state.Revision
		next, _ := call(client, "POST", "/api/room/action", action, status, "")
		return next
	}
	owner, guest, stranger := newClient(), newClient(), newClient()
	call(owner, "GET", "/api/room", nil, 401, "")
	call(owner, "POST", "/api/settings", map[string]int{"aiDelayMs": maxAIDelayMS}, 401, "")
	for _, signup := range []struct {
		client *http.Client
		name   string
	}{{owner, "守关人"}, {guest, "渡江人"}, {stranger, "试牌人"}} {
		_, headers := call(signup.client, "POST", "/api/register", map[string]string{"name": signup.name, "password": "sample-credential"}, 201, "")
		if !strings.Contains(headers.Get("Set-Cookie"), "HttpOnly") {
			t.Fatal("会话 Cookie 缺少 HttpOnly")
		}
	}
	call(owner, "POST", "/api/settings", map[string]int{"aiDelayMs": minAIDelayMS - 1}, 400, "")
	call(owner, "POST", "/api/settings", map[string]int{"aiDelayMs": defaultAIDelayMS + 1}, 400, "")
	call(owner, "POST", "/api/settings", map[string]int{"aiDelayMs": maxAIDelayMS}, 200, "")
	call(guest, "POST", "/api/settings", map[string]int{"aiDelayMs": minAIDelayMS}, 200, "")
	open, _ := call(owner, "POST", "/api/room", nil, 201, "")
	entry := map[string]string{"code": strings.ToLower(open.Code)}
	withComputer := act(owner, open, move{Action: "add-ai"}, 200)
	if !withComputer.Solo || withComputer.Code != open.Code || withComputer.Phase != waiting || withComputer.Rival == nil || withComputer.MatchID != 0 {
		t.Fatalf("房主添加电脑后应在原房间等待开始: %+v", withComputer)
	}
	call(guest, "POST", "/api/room/join", entry, 409, "")
	withoutComputer := act(owner, withComputer, move{Action: "remove-ai"}, 200)
	if withoutComputer.Solo || withoutComputer.Code != open.Code || withoutComputer.Phase != waiting || withoutComputer.Rival != nil {
		t.Fatalf("移除电脑后应释放原房间席位: %+v", withoutComputer)
	}
	together, _ := call(guest, "POST", "/api/room/join", entry, 200, "")
	if together.Phase != waiting || together.MatchID != 0 || len(together.Choices) > 0 {
		t.Fatal("好友入席后应等待房主开始")
	}
	act(guest, together, move{Action: startRoomAction}, 409)
	act(owner, together, move{Action: "add-ai"}, 409)
	call(stranger, "POST", "/api/room/join", entry, 409, "")
	if get(stranger) != nil {
		t.Fatal("第三个账号可以读到对战房间")
	}
	otherRoom, _ := call(stranger, "POST", "/api/room", nil, 201, "")
	if otherRoom.Code == open.Code || otherRoom.Phase != waiting {
		t.Fatal("并行房间受到影响")
	}
	act(stranger, together, move{Action: "surrender"}, 404)
	act(owner, open, move{Action: "choose", Role: "dianwei"}, 409)
	// 流程用例把启用的武将固定下来，随机分座和发牌仍由正式流程处理。
	// 每次房间操作都会从后台的停用名单重新加载，所以要写进名单。只改房间存档会被覆盖，抽到额外摸牌的武将会让开局手牌数不定。
	restrictHeroes := func(enabled ...string) {
		t.Helper()
		var disabled []any
		for _, role := range roles {
			if !slices.Contains(enabled, role.ID) {
				disabled = append(disabled, role.ID)
			}
		}
		query := "INSERT OR IGNORE INTO disabled_heroes(role_id) VALUES " + strings.TrimSuffix(strings.Repeat("(?),", len(disabled)), ",")
		if _, err := db.Exec(query, disabled...); err != nil {
			t.Fatal(err)
		}
	}
	restrictHeroes("caocao", "simayi", "xiahoudun", "zhangliao", "xuchu", "guojia",
		"liubei", "guanyu", "zhangfei", "zhaoyun", "machao", "huangyueying", "sunquan", "ganning",
		"huanggai", "daqiao", "luxun", "sunshangxiang", "huatuo", "lvbu", "huaxiong", "gongsunzan")
	ownerPick := act(owner, get(owner), move{Action: startRoomAction}, 200)
	if len(ownerPick.Choices) != maxHeroChoices {
		t.Fatalf("选将阶段应分发 %d 名候选武将: %+v", maxHeroChoices, ownerPick.Choices)
	}
	act(owner, ownerPick, move{Action: "choose", Role: ownerPick.Choices[0]}, 200)
	guestView := get(guest)
	if !guestView.Rival.Ready || guestView.Rival.Role != "" || guestView.Rival.HP != 0 {
		t.Fatalf("开局前泄露了对手所选角色: %+v", guestView.Rival)
	}
	if len(guestView.Choices) != maxHeroChoices {
		t.Fatalf("每位玩家应有自己的 %d 名候选: %+v", maxHeroChoices, guestView.Choices)
	}
	act(guest, guestView, move{Action: "choose", Role: guestView.Choices[0]}, 200)
	ownerView, headers := call(owner, "GET", "/api/room", nil, 200, "")
	guestView, guestHeaders := call(guest, "GET", "/api/room", nil, 200, "")
	if ownerView.ActionDelayMS != maxAIDelayMS || guestView.ActionDelayMS != maxAIDelayMS {
		t.Fatal("好友对弈应共用房主速度")
	}
	call(guest, "POST", "/api/settings", map[string]int{"aiDelayMs": defaultAIDelayMS}, 200, "")
	call(guest, "GET", "/api/room", nil, 304, guestHeaders.Get("ETag"))
	if etag := headers.Get("ETag"); etag != "" {
		call(owner, "GET", "/api/room", nil, 304, etag)
	} else {
		t.Fatal("房间查询缺少版本标记")
	}
	call(owner, "POST", "/api/settings", map[string]int{"aiDelayMs": minAIDelayMS}, 200, "")
	updatedGuest, _ := call(guest, "GET", "/api/room", nil, 200, guestHeaders.Get("ETag"))
	if updatedGuest.Revision != guestView.Revision || updatedGuest.ActionDelayMS != minAIDelayMS {
		t.Fatal("房主改速度后，其他席位应在同一牌局版本收到新速度")
	}
	call(owner, "POST", "/api/settings", map[string]int{"aiDelayMs": maxAIDelayMS}, 200, "")
	// 流程测试直接完成阶段提示，技能的发动与效果由各技能测试覆盖。
	finishPhasePrompts := func(client *http.Client, view *roomView) *roomView {
		t.Helper()
		for range 10 {
			if view.CanDraw {
				view = act(client, view, move{Action: "draw"}, 200)
				continue
			}
			if !view.Responding {
				return view
			}
			switch view.PendingKind {
			case "shensu-judge", "shensu-play", "shensu-discard", "qiaobian-judge", "qiaobian-play", "qiaobian-discard", "jushou-offer", "qingjian":
				view = act(client, view, move{Action: "accept"}, 200)
			case promptKind:
				if !view.PromptSkip {
					return view
				}
				view = act(client, view, move{Action: "accept"}, 200)
			case "benghuai":
				view = act(client, view, move{Action: "skill", Skill: "benghuai", Choice: "max-hp"}, 200)
			default:
				return view
			}
		}
		t.Fatal("阶段提示未结束")
		return nil
	}
	if ownerView.YourTurn || ownerView.Responding {
		ownerView = finishPhasePrompts(owner, ownerView)
		guestView = get(guest)
	} else {
		guestView = finishPhasePrompts(guest, guestView)
		ownerView = get(owner)
	}
	if ownerView.Phase != playing || ownerView.YourTurn == guestView.YourTurn || len(ownerView.Hand)+len(guestView.Hand) != 9 {
		t.Fatalf("开局手牌、阶段或先手错误，房主 %s/%d 张，好友 %s/%d 张，阶段 %s，待响应 %s",
			ownerView.You.Role, len(ownerView.Hand), guestView.You.Role, len(guestView.Hand), ownerView.Phase, ownerView.PendingKind)
	}
	for _, a := range ownerView.Hand {
		for _, b := range guestView.Hand {
			if a.ID == b.ID {
				t.Fatalf("两位玩家收到同一张牌 %d", a.ID)
			}
		}
	}
	first, second := owner, guest
	firstView, secondView := ownerView, guestView
	if guestView.YourTurn {
		first, second = guest, owner
		firstView, secondView = guestView, ownerView
	}
	endWithDiscards := func(client *http.Client, view *roomView) *roomView {
		t.Helper()
		excess := len(view.Hand) - view.HandLimit
		ids := make([]int, 0, max(0, excess))
		for i := 0; i < excess; i++ {
			ids = append(ids, view.Hand[i].ID)
		}
		return finishPhasePrompts(client, act(client, view, move{Action: "end", DiscardID: ids}, 200))
	}
	act(second, secondView, move{Action: "end"}, 409)
	endWithDiscards(first, firstView)
	secondView = finishPhasePrompts(second, get(second))
	if !secondView.YourTurn || secondView.TurnNumber != 2 {
		t.Fatal("回合交接错误")
	}
	excess := len(secondView.Hand) - secondView.HandLimit
	if excess > 0 && secondView.You.Role != "zhanghe" && secondView.You.Role != "xiahouyuan" {
		act(second, secondView, move{Action: "end"}, 409)
		bad := make([]int, excess)
		for i := range bad {
			bad[i] = 999
		}
		act(second, secondView, move{Action: "end", DiscardID: bad}, 400)
	}
	endWithDiscards(second, secondView)
	prior := get(owner)
	close()
	host, db, _ = start()
	if resumed := get(owner); !reflect.DeepEqual(prior, resumed) {
		t.Fatalf("重启后牌局变化: %+v", resumed)
	}
	call(guest, "POST", "/api/logout", struct{}{}, 204, "")
	call(guest, "GET", "/api/room", nil, 401, "")
	call(guest, "POST", "/api/login", map[string]string{"name": "渡江人", "password": "sample-credential"}, 200, "")
	guestView = get(guest)
	result := act(guest, guestView, move{Action: "surrender"}, 200)
	if result.Phase != finished || result.Winner != "守关人" || result.Won || !get(owner).Won {
		t.Fatalf("认输结算错误: %+v", result)
	}
	act(guest, result, move{Action: "rematch"}, 200)
	next := act(owner, get(owner), move{Action: "rematch"}, 200)
	if next.Phase != waiting || next.You.Ready || next.Rival.Ready || len(next.Hand) != 0 {
		t.Fatalf("再战没有清除上一局状态: %+v", next)
	}
	act(guest, get(guest), move{Action: "leave"}, 200)
	if state := get(owner); state.Phase != waiting || state.Rival != nil {
		t.Fatalf("客人离开后没有释放席位: %+v", state)
	}
	call(guest, "POST", "/api/room/join", entry, 200, "")
	ownerAgain := act(owner, get(owner), move{Action: startRoomAction}, 200)
	act(owner, ownerAgain, move{Action: "choose", Role: ownerAgain.Choices[0]}, 200)
	guestAgain := get(guest)
	act(guest, guestAgain, move{Action: "choose", Role: guestAgain.Choices[0]}, 200)
	act(guest, get(guest), move{Action: "surrender"}, 200)
	act(guest, get(guest), move{Action: "leave"}, 200)
	closed := get(owner)
	if !closed.Closed || !closed.Won {
		t.Fatal("对手离开后仍应可以查看结果")
	}
	act(owner, closed, move{Action: "leave"}, 200)
	call(guest, "POST", "/api/room/join", entry, 404, "")

	call(owner, "POST", "/api/room", map[string]string{"mode": "unknown"}, 400, "")
	solo, _ := call(owner, "POST", "/api/room", map[string]string{"mode": "solo"}, 201, "")
	if !solo.Solo || solo.Phase != waiting || solo.Rival == nil || solo.Rival.Name != "电脑对手" {
		t.Fatalf("单人房间创建错误: %+v", solo)
	}
	call(guest, "POST", "/api/room/join", map[string]string{"code": solo.Code}, 409, "")
	avatar := solo.Seats[0].LobbyAvatar
	solo = act(owner, solo, move{Action: moveRoomSeat, Target: 1}, 200)
	if !solo.IsHost || !solo.Seats[0].Bot || !solo.Seats[1].IsYou || solo.Seats[1].LobbyAvatar != avatar {
		t.Fatalf("与电脑换座后应按账号保留房主权限和头像: %+v", solo.Seats)
	}
	restrictHeroes("caocao", "zhaoyun")
	solo = act(owner, solo, move{Action: startRoomAction}, 200)
	solo = act(owner, solo, move{Action: "choose", Role: solo.Choices[0]}, 200)
	if solo.Phase != playing || solo.Rival.Role == "" {
		t.Fatalf("电脑没有自动选角并开局: %+v", solo)
	}
	// 固定一次杀与闪的交互，避免弃牌重洗后引入额外技能询问。
	var hands [2][]card
	for _, seat := range solo.Seats {
		if seat.Bot {
			hands[seat.Seat] = []card{testCard("slash", heart, 7)}
		} else {
			hands[seat.Seat] = []card{testCard("jink", diamond, 2)}
		}
	}
	firstHand, err := json.Marshal(hands[0])
	if err != nil {
		t.Fatal(err)
	}
	secondHand, err := json.Marshal(hands[1])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE rooms SET state = CAST(json_set(CAST(state AS TEXT),
		'$.Deck', json('[]'), '$.Discard', json('[]'), '$.Players[0].Hand', json(?), '$.Players[1].Hand', json(?)) AS BLOB)
		WHERE code = ?`, string(firstHand), string(secondHand), solo.Code); err != nil {
		t.Fatal(err)
	}
	solo = finishPhasePrompts(owner, get(owner))
	previousEventID := 0
	if solo.YourTurn && solo.TurnNumber == 1 {
		if n := len(solo.CombatEvents); n > 0 {
			previousEventID = solo.CombatEvents[n-1].ID
		}
		solo = endWithDiscards(owner, solo)
	}
	checkedPace := false
	answeredStrike := false
	for steps := 0; steps < 80 && (solo.AIWaitMS != nil || solo.Responding); steps++ {
		if solo.AIWaitMS != nil {
			if !checkedPace {
				var playbackMS int64
				for _, event := range solo.CombatEvents {
					if event.ID > previousEventID {
						playbackMS += int64(event.DurationMS)
					}
				}
				if solo.ActionDelayMS != maxAIDelayMS {
					t.Fatalf("重启后房主的行动间隔为 %d 毫秒，期望 %d", solo.ActionDelayMS, maxAIDelayMS)
				}
				playbackMS = playbackMS * int64(solo.ActionDelayMS) / defaultAIDelayMS
				maxWait := max(int64(solo.ActionDelayMS), playbackMS+500)
				if *solo.AIWaitMS <= int64(defaultAIDelayMS) || *solo.AIWaitMS > maxWait {
					t.Fatalf("重启后未按房主设置和播放时长推进行动: %d 毫秒，最大间隔 %d 毫秒", *solo.AIWaitMS, maxWait)
				}
				if early := act(owner, solo, move{Action: "advance-ai"}, 200); early.Revision != solo.Revision {
					t.Fatal("等待结束前不应推进电脑行动")
				}
				faster, _ := call(owner, "POST", "/api/settings", map[string]int{"aiDelayMs": minAIDelayMS}, 200, "")
				if faster == nil || faster.Revision != solo.Revision || faster.ActionDelayMS != minAIDelayMS ||
					faster.AIWaitMS == nil || *faster.AIWaitMS <= 0 || *faster.AIWaitMS > *solo.AIWaitMS*minAIDelayMS/maxAIDelayMS {
					t.Fatalf("更改速度应同步缩短当前电脑等待，原等待 %d 毫秒", *solo.AIWaitMS)
				}
				solo, _ = call(owner, "POST", "/api/settings", map[string]int{"aiDelayMs": maxAIDelayMS}, 200, "")
			}
			// 让当前等待到期，避免房间流程测试依赖实际睡眠。
			if _, err := db.Exec(`UPDATE rooms SET state = CAST(json_set(CAST(state AS TEXT), '$.AINextAt', 0) AS BLOB)
				WHERE code = ?`, solo.Code); err != nil {
				t.Fatal(err)
			}
			next := act(owner, solo, move{Action: "advance-ai"}, 200)
			if next.Revision != solo.Revision+1 {
				t.Fatalf("到期的电脑行动应恰好推进一个版本: %d → %d", solo.Revision, next.Revision)
			}
			if !checkedPace {
				if duplicate := act(owner, solo, move{Action: "advance-ai"}, 200); duplicate.Revision != next.Revision {
					t.Fatal("重复推进请求不应再次执行电脑行动")
				}
				checkedPace = true
			}
			solo = next
			continue
		}
		if solo.PendingKind != "strike" {
			t.Fatalf("本用例预期收到杀的响应，实际为 %s %s", solo.PendingKind, solo.PromptText)
		}
		response := move{Action: "accept"}
		for _, c := range solo.Hand {
			if c.Playable {
				response = move{Action: "play", CardID: c.ID}
				break
			}
		}
		solo = act(owner, solo, response, 200)
		answeredStrike = response.Action == "play"
	}
	if !checkedPace || !answeredStrike || solo.Phase != playing || solo.Pending || !solo.YourTurn || solo.TurnNumber < 2 {
		t.Fatalf("电脑回合或响应后没有交还行动权: %+v", solo)
	}
	solo = act(owner, solo, move{Action: "surrender"}, 200)
	if solo.Phase != finished || solo.Winner != "电脑对手" {
		t.Fatalf("单人认输结算错误: %+v", solo)
	}
	solo = act(owner, solo, move{Action: "rematch"}, 200)
	if solo.Phase != waiting || solo.You.Ready || solo.Rival.Ready || !solo.Seats[1].IsYou {
		t.Fatalf("电脑没有自动接受再战: %+v", solo)
	}
	act(owner, solo, move{Action: "leave"}, 200)
	if state := get(owner); state != nil {
		t.Fatalf("离开单人房后仍占用牌局: %+v", state)
	}
}
