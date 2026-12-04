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
	if !withComputer.Solo || withComputer.Code != open.Code || withComputer.Phase != choosing || withComputer.Rival == nil || !withComputer.Rival.Ready {
		t.Fatalf("房主添加电脑后应保留房间并进入选将: %+v", withComputer)
	}
	call(guest, "POST", "/api/room/join", entry, 409, "")
	withoutComputer := act(owner, withComputer, move{Action: "remove-ai"}, 200)
	if withoutComputer.Solo || withoutComputer.Code != open.Code || withoutComputer.Phase != waiting || withoutComputer.Rival != nil {
		t.Fatalf("移除电脑后应释放原房间席位: %+v", withoutComputer)
	}
	together, _ := call(guest, "POST", "/api/room/join", entry, 200, "")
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
	// 开局手牌断言固定为普通摸牌，跳过可能从技能额外获得牌的武将。
	ordinaryOpening := func(choices []string) string {
		t.Helper()
		for _, role := range choices {
			rule := yijiangSkills[yijiangSkillPrefix+role]
			if rule.event == yjPrepare || rule.event == yjDrawPhase {
				continue
			}
			if role != "zhouyu" && role != "zhenji" && role != "zuoci" {
				return role
			}
		}
		t.Fatal("没有普通开局摸牌的候选武将")
		return ""
	}
	ownerPick := get(owner)
	if len(ownerPick.Choices) != 7 {
		t.Fatalf("选将阶段应分发 7 名候选武将: %+v", ownerPick.Choices)
	}
	act(owner, ownerPick, move{Action: "choose", Role: ordinaryOpening(ownerPick.Choices)}, 200)
	guestView := get(guest)
	if !guestView.Rival.Ready || guestView.Rival.Role != "" || guestView.Rival.HP != 0 {
		t.Fatalf("开局前泄露了对手所选角色: %+v", guestView.Rival)
	}
	if len(guestView.Choices) != 7 {
		t.Fatalf("每位玩家应有自己的 7 名候选: %+v", guestView.Choices)
	}
	act(guest, guestView, move{Action: "choose", Role: ordinaryOpening(guestView.Choices)}, 200)
	ownerView, headers := call(owner, "GET", "/api/room", nil, 200, "")
	guestView = get(guest)
	if etag := headers.Get("ETag"); etag != "" {
		call(owner, "GET", "/api/room", nil, 304, etag)
	} else {
		t.Fatal("房间查询缺少版本标记")
	}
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
			case "benghuai":
				view = act(client, view, move{Action: "skill", Skill: "benghuai", Choice: "max-hp"}, 200)
			default:
				return view
			}
		}
		t.Fatal("阶段提示未结束")
		return nil
	}
	if ownerView.YourTurn {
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
	secondView = get(second)
	if !secondView.YourTurn || secondView.TurnNumber != 2 {
		t.Fatal("回合交接错误")
	}
	secondView = finishPhasePrompts(second, secondView)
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
	if next.Phase != choosing || next.You.Ready || next.Rival.Ready || len(next.Hand) != 0 {
		t.Fatalf("再战没有清除上一局状态: %+v", next)
	}
	act(guest, get(guest), move{Action: "leave"}, 200)
	if state := get(owner); state.Phase != waiting || state.Rival != nil {
		t.Fatalf("客人离开后没有释放席位: %+v", state)
	}
	call(guest, "POST", "/api/room/join", entry, 200, "")
	ownerAgain := get(owner)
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
	if !solo.Solo || solo.Phase != choosing || solo.Rival == nil || solo.Rival.Name != "电脑对手" {
		t.Fatalf("单人房间创建错误: %+v", solo)
	}
	call(guest, "POST", "/api/room/join", map[string]string{"code": solo.Code}, 409, "")
	solo = act(owner, solo, move{Action: "choose", Role: solo.Choices[0]}, 200)
	if solo.Phase != playing || solo.Rival.Role == "" {
		t.Fatalf("电脑没有自动选角并开局: %+v", solo)
	}
	// 固定电脑可用的牌，避免随机击杀遮住本用例要检查的行动间隔和回合交接。
	if _, err := db.Exec(`UPDATE rooms SET state = CAST(json_set(CAST(state AS TEXT),
		'$.Deck', json('[]'), '$.Discard', json('[]'), '$.Players[1].Hand', json('[]')) AS BLOB) WHERE code = ?`, solo.Code); err != nil {
		t.Fatal(err)
	}
	solo = finishPhasePrompts(owner, get(owner))
	if solo.YourTurn && solo.TurnNumber == 1 {
		solo = endWithDiscards(owner, solo)
	}
	checkedPace := false
	for steps := 0; steps < 80 && (solo.AIWaitMS != nil || solo.Responding); steps++ {
		if solo.AIWaitMS != nil {
			if !checkedPace {
				if *solo.AIWaitMS <= int64(defaultAIDelayMS) || *solo.AIWaitMS > int64(maxAIDelayMS) {
					t.Fatalf("重启后未应用房主保存的电脑间隔: %d 毫秒", *solo.AIWaitMS)
				}
				if early := act(owner, solo, move{Action: "advance-ai"}, 200); early.Revision != solo.Revision {
					t.Fatal("等待结束前不应推进电脑行动")
				}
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
		response := move{Action: "accept"}
		for _, c := range solo.Hand {
			if c.Playable {
				response = move{Action: "play", CardID: c.ID}
				break
			}
		}
		solo = act(owner, solo, response, 200)
	}
	if !checkedPace || solo.Phase != playing || solo.Pending || !solo.YourTurn || solo.TurnNumber < 2 {
		t.Fatalf("电脑回合或响应后没有交还行动权: %+v", solo)
	}
	solo = act(owner, solo, move{Action: "surrender"}, 200)
	if solo.Phase != finished || solo.Winner != "电脑对手" {
		t.Fatalf("单人认输结算错误: %+v", solo)
	}
	solo = act(owner, solo, move{Action: "rematch"}, 200)
	if solo.Phase != choosing || solo.You.Ready || !solo.Rival.Ready {
		t.Fatalf("电脑没有自动接受再战: %+v", solo)
	}
	act(owner, solo, move{Action: "leave"}, 200)
	if state := get(owner); state != nil {
		t.Fatalf("离开单人房后仍占用牌局: %+v", state)
	}
}
