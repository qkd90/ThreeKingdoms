package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

func startAdminServer(t *testing.T, admins string) (*httptest.Server, *sql.DB) {
	t.Helper()
	db, err := openDatabase(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	app := &server{db: db, authSlots: make(chan struct{}, 4), adminNames: parseAdminNames(admins)}
	host := httptest.NewServer(app.routes())
	t.Cleanup(func() {
		host.Close()
		db.Close()
	})
	return host, db
}

func adminClient(t *testing.T, host *httptest.Server) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar, Timeout: 5 * time.Second}
}

func adminCall(t *testing.T, client *http.Client, host *httptest.Server, method, path string, value any) (int, map[string]any) {
	t.Helper()
	var body *bytes.Reader
	if value == nil {
		body = bytes.NewReader(nil)
	} else {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, host.URL+path, body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	decoded := map[string]any{}
	_ = json.NewDecoder(res.Body).Decode(&decoded)
	return res.StatusCode, decoded
}

func adminSignIn(t *testing.T, client *http.Client, host *httptest.Server, name, password string) int {
	t.Helper()
	status, _ := adminCall(t, client, host, http.MethodPost, "/api/register", map[string]string{"name": name, "password": password})
	return status
}

func adminUserID(t *testing.T, admin *http.Client, host *httptest.Server, name string) int64 {
	t.Helper()
	status, body := adminCall(t, admin, host, http.MethodGet, "/api/admin/users", nil)
	if status != http.StatusOK {
		t.Fatalf("读取用户列表返回 %d", status)
	}
	users, _ := body["users"].([]any)
	for _, raw := range users {
		user, _ := raw.(map[string]any)
		if user["name"] == name {
			id, _ := user["id"].(float64)
			return int64(id)
		}
	}
	t.Fatalf("用户列表中找不到 %s", name)
	return 0
}

func TestAdminRequiresConfiguredName(t *testing.T) {
	host, _ := startAdminServer(t, "keeper")
	admin := adminClient(t, host)
	guest := adminClient(t, host)
	adminSignIn(t, admin, host, "keeper", "keeper12345")
	adminSignIn(t, guest, host, "guest", "guest12345")

	if status, _ := adminCall(t, adminClient(t, host), host, http.MethodGet, "/api/admin/users", nil); status != http.StatusUnauthorized {
		t.Fatalf("未登录访问后台应返回 401，实际 %d", status)
	}
	if status, _ := adminCall(t, guest, host, http.MethodGet, "/api/admin/users", nil); status != http.StatusForbidden {
		t.Fatalf("非管理员访问后台应返回 403，实际 %d", status)
	}
	status, body := adminCall(t, admin, host, http.MethodGet, "/api/admin/users", nil)
	if status != http.StatusOK {
		t.Fatalf("管理员读取用户列表返回 %d", status)
	}
	users, _ := body["users"].([]any)
	if len(users) != 2 {
		t.Fatalf("用户列表应有 2 名用户: %+v", body)
	}
	first, _ := users[0].(map[string]any)
	if first["name"] != "keeper" || first["isSelf"] != true {
		t.Fatalf("列表应标记当前管理员账号: %+v", first)
	}
}

func TestAdminHeroToggleUpdatesUnchosenCandidates(t *testing.T) {
	host, db := startAdminServer(t, "keeper")
	admin := adminClient(t, host)
	player := adminClient(t, host)
	adminSignIn(t, admin, host, "keeper", "keeper12345")
	adminSignIn(t, player, host, "player", "player12345")

	const heroPath = "/api/admin/heroes"
	heroState := func(client *http.Client, id string, enabled bool, want int) {
		t.Helper()
		code, body := adminCall(t, client, host, http.MethodPost, heroPath+"/"+id, map[string]bool{"enabled": enabled})
		if code != want {
			t.Fatalf("保存武将 %s 状态返回 %d，期望 %d: %+v", id, code, want, body)
		}
	}
	roomCall := func(method, path string, input any, want int) *roomView {
		t.Helper()
		code, body := adminCall(t, player, host, method, path, input)
		if code != want {
			t.Fatalf("%s %s 返回 %d，期望 %d: %+v", method, path, code, want, body)
		}
		if want >= 400 {
			return nil
		}
		data, err := json.Marshal(body["room"])
		if err != nil {
			t.Fatal(err)
		}
		var state *roomView
		if err := json.Unmarshal(data, &state); err != nil {
			t.Fatal(err)
		}
		return state
	}
	const roomPath = "/api/room"
	state := roomCall(http.MethodPost, roomPath, map[string]string{"mode": "solo"}, http.StatusCreated)
	act := func(action move, want int) *roomView {
		t.Helper()
		action.Code, action.Revision = state.Code, state.Revision
		return roomCall(http.MethodPost, roomPath+"/action", action, want)
	}
	state = act(move{Action: startRoomAction}, http.StatusOK)
	humanChoice := state.Choices[0]
	var saved []byte
	if err := db.QueryRow(`SELECT state FROM rooms WHERE code = ?`, state.Code).Scan(&saved); err != nil {
		t.Fatal(err)
	}
	var match room
	if err := json.Unmarshal(saved, &match); err != nil {
		t.Fatal(err)
	}
	// 开局掷骰决定真人坐一号位还是二号位，电脑在另一席。
	human := match.seatOf(match.ownerID())
	if human < 0 || match.seatOf(computerID) < 0 || match.Dice[0] == match.Dice[1] || match.Dice[match.First] < match.Dice[1-match.First] {
		t.Fatalf("单人房间应掷骰分座: %+v", match.Players)
	}
	botChoice := match.Players[1-human].Role
	heroState(adminClient(t, host), humanChoice, false, http.StatusUnauthorized)
	heroState(player, humanChoice, false, http.StatusForbidden)
	heroState(admin, "no_such_hero", false, http.StatusNotFound)
	if code, _ := adminCall(t, admin, host, http.MethodPost, heroPath+"/"+humanChoice, map[string]bool{}); code != http.StatusBadRequest {
		t.Fatalf("缺少启停状态应返回 400，实际 %d", code)
	}
	heroState(admin, humanChoice, false, http.StatusOK)
	heroState(admin, botChoice, false, http.StatusOK)
	refreshed := roomCall(http.MethodGet, roomPath, nil, http.StatusOK)
	if refreshed.Revision <= state.Revision || len(refreshed.Choices) != maxHeroChoices || slices.Contains(refreshed.Choices, humanChoice) {
		t.Fatalf("停用后应替换尚未选定的候选: %+v", refreshed.Choices)
	}
	heroState(admin, humanChoice, false, http.StatusOK)
	state = roomCall(http.MethodGet, roomPath, nil, http.StatusOK)
	if state.Revision != refreshed.Revision || !slices.Equal(state.Choices, refreshed.Choices) {
		t.Fatal("重复停用已停用武将不应刷新房间")
	}
	act(move{Action: "choose", Role: humanChoice}, http.StatusConflict)
	state = act(move{Action: "choose", Role: state.Choices[0]}, http.StatusOK)
	if state.Phase != playing || state.Rival == nil || state.Rival.Role != botChoice || state.Rival.Role == humanChoice {
		t.Fatal("电脑已锁定的武将应继续完成对局")
	}
	alreadyChosen := state.You.Role
	heroState(admin, alreadyChosen, false, http.StatusOK)
	state = roomCall(http.MethodGet, roomPath, nil, http.StatusOK)
	if state.Phase != playing || state.You.Role != alreadyChosen {
		t.Fatal("停用武将应保留进行中牌局已经选定的武将")
	}
	act(move{Action: "end-game"}, http.StatusOK)

	state = roomCall(http.MethodPost, roomPath, map[string]string{"mode": "3v3"}, http.StatusCreated)
	state = act(move{Action: "add-ai"}, http.StatusOK)
	state = act(move{Action: startThree}, http.StatusOK)
	if state.Phase != choosing || len(state.Choices) != maxHeroChoices || slices.Contains(state.Choices, humanChoice) ||
		slices.Contains(state.Choices, botChoice) || slices.Contains(state.Choices, alreadyChosen) {
		t.Fatal("新开的 3v3 应过滤所有停用武将")
	}
	draftChoice, secondChoice, keepChoice := state.Choices[0], state.Choices[1], state.Choices[2]
	if code, body := adminCall(t, admin, host, http.MethodPost, heroPath,
		map[string]any{"ids": []string{draftChoice, secondChoice}, "enabled": false}); code != http.StatusOK {
		t.Fatalf("批量停用返回 %d: %+v", code, body)
	}
	refreshed = roomCall(http.MethodGet, roomPath, nil, http.StatusOK)
	if refreshed.Revision != state.Revision+1 || len(refreshed.Choices) != maxHeroChoices ||
		slices.Contains(refreshed.Choices, draftChoice) || slices.Contains(refreshed.Choices, secondChoice) ||
		!slices.Contains(refreshed.Choices, keepChoice) {
		t.Fatalf("批量停用应只刷新一次并保留未停用的候选: %+v", refreshed.Choices)
	}
	heroState(admin, humanChoice, true, http.StatusOK)
	var filename string
	if err := db.QueryRow(`SELECT file FROM pragma_database_list WHERE name = 'main'`).Scan(&filename); err != nil {
		t.Fatal(err)
	}
	reopened, err := openDatabase(t.Context(), filepath.Dir(filename))
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	disabled, err := loadDisabledHeroes(t.Context(), reopened)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(disabled, humanChoice) || !slices.Contains(disabled, botChoice) || !slices.Contains(disabled, draftChoice) ||
		!slices.Contains(disabled, secondChoice) || slices.Contains(disabled, keepChoice) {
		t.Fatalf("重新打开 SQLite 后应保留启停状态: %v", disabled)
	}
}

func TestAdminOnlyUpdatesSelectedHeroes(t *testing.T) {
	host, db := startAdminServer(t, "keeper")
	admin := adminClient(t, host)
	guest := adminClient(t, host)
	adminSignIn(t, admin, host, "keeper", "keeper12345")
	adminSignIn(t, guest, host, "guest", "guest12345")

	const path = "/api/admin/heroes"
	post := func(client *http.Client, route string, input any, status int, want ...string) {
		t.Helper()
		got, body := adminCall(t, client, host, http.MethodPost, route, input)
		if got != status {
			t.Fatalf("%s 返回 %d，预期 %d: %+v", route, got, status, body)
		}
		disabled, err := loadDisabledHeroes(t.Context(), db)
		if err != nil || !slices.Equal(disabled, want) {
			t.Fatalf("停用名单应为 %v，实际 %v，错误 %v", want, disabled, err)
		}
		if got == http.StatusOK {
			response, ok := body["disabledHeroes"].([]any)
			if !ok || len(response) != len(want) {
				t.Fatalf("响应应返回完整停用名单 %v: %+v", want, body)
			}
			for i, id := range want {
				if response[i] != id {
					t.Fatalf("响应应返回完整停用名单 %v，实际 %v", want, response)
				}
			}
		}
	}
	post(admin, path, map[string]any{"ids": []string{"huaxiong"}, "enabled": false}, http.StatusOK, "huaxiong")
	post(guest, path, map[string]any{"ids": []string{"caocao"}, "enabled": false}, http.StatusForbidden, "huaxiong")
	post(admin, path, map[string]any{"ids": []string{"caocao", "no_such_hero"}, "enabled": false}, http.StatusNotFound, "huaxiong")
	post(admin, path, map[string]any{"ids": []string{}, "enabled": false}, http.StatusBadRequest, "huaxiong")
	post(admin, path+"/caocao", map[string]any{"ids": []string{"guanyu"}, "enabled": false}, http.StatusBadRequest, "huaxiong")
	batch := map[string]any{"ids": []string{"guanyu", "caocao", "guanyu"}, "enabled": false}
	post(admin, path, batch, http.StatusOK, "caocao", "guanyu", "huaxiong")
	post(admin, path, batch, http.StatusOK, "caocao", "guanyu", "huaxiong")
	post(admin, path, map[string]any{"ids": []string{"huaxiong"}, "enabled": true}, http.StatusOK, "caocao", "guanyu")
	post(admin, path+"/caocao", map[string]bool{"enabled": true}, http.StatusOK, "guanyu")
}

func TestHeroCandidatesUseAvailablePool(t *testing.T) {
	g := room{Phase: waiting, TwoVTwo: true}
	for i := range g.seatCount() {
		g.Players[i].ID = int64(i + 1)
	}
	for _, role := range roles {
		if role.ID != "zhangfei" && role.ID != "jie_zhangfei" && role.ID != "guanyu" && role.ID != hulaoBossRole {
			g.DisabledHeroes = append(g.DisabledHeroes, role.ID)
		}
	}
	if err := g.startRoom(0); err == nil {
		t.Fatal("四个版本只覆盖三组不同武将，不能开始四席选将")
	}
	g.Phase = choosing
	g.dealChoices()
	seen := map[string]bool{}
	for i := range g.seatCount() {
		for _, id := range g.Choices[i] {
			if len(g.Choices[i]) != 1 || seen[id] || slices.Contains(g.DisabledHeroes, id) {
				t.Fatalf("候选不足时应优先分给不同席位: %+v", g.Choices)
			}
			seen[id] = true
		}
	}
	if len(seen) != 3 || len(g.Choices[3]) != 0 {
		t.Fatalf("应只使用启用的三个武将组: %+v", g.Choices)
	}
	seat := slices.IndexFunc(g.Choices[:], func(ids []string) bool { return slices.Contains(ids, "zhangfei") })
	if seat == -1 || !slices.Equal(g.view(seat).ChoiceVariants["zhangfei"], []string{"jie_zhangfei"}) {
		t.Fatal("张飞与界张飞应共用一个候选名额")
	}
	g.DisabledHeroes = append(g.DisabledHeroes, "zhangfei")
	g.fillChoices()
	if !slices.Equal(g.Choices[seat], []string{"jie_zhangfei"}) {
		t.Fatal("停用普通版后，已启用的界版应保留该候选名额")
	}
	if err := g.apply(3, move{Action: "choose", Role: "zhangfei"}); err == nil {
		t.Fatal("空候选席位应拒绝直接提交武将")
	}
	g.TwoVTwo = false
	g.Hulao = &hulaoBattle{}
	g.resetHulaoLobby()
	g.dealChoices()
	if g.Players[hulaoLobbyBossSeat].Role != hulaoBossRole || slices.Contains(g.availableHeroes(), hulaoBossRole) {
		t.Fatal("吕布应由虎牢关固定安排，联军候选不应含吕布")
	}
}

func TestAdminDeletesUserWithRooms(t *testing.T) {
	host, db := startAdminServer(t, "keeper")
	admin := adminClient(t, host)
	member := adminClient(t, host)
	adminSignIn(t, admin, host, "keeper", "keeper12345")
	adminSignIn(t, member, host, "member", "member12345")
	memberID := adminUserID(t, admin, host, "member")

	if status, _ := adminCall(t, member, host, http.MethodPost, "/api/room", map[string]string{"mode": "solo"}); status != http.StatusCreated {
		t.Fatalf("创建房间返回 %d", status)
	}
	if status, _ := adminCall(t, admin, host, http.MethodDelete, "/api/admin/users/1", nil); status != http.StatusConflict {
		t.Fatalf("删除当前登录账号应返回 409，实际 %d", status)
	}
	if status, _ := adminCall(t, admin, host, http.MethodDelete, "/api/admin/users/999", nil); status != http.StatusNotFound {
		t.Fatalf("删除不存在的用户应返回 404，实际 %d", status)
	}
	if status, _ := adminCall(t, admin, host, http.MethodDelete, "/api/admin/users/"+strconv.FormatInt(memberID, 10), nil); status != http.StatusNoContent {
		t.Fatalf("删除用户应返回 204，实际 %d", status)
	}
	var users, rooms, seats, sessions int
	if err := db.QueryRow(`SELECT (SELECT COUNT(*) FROM users), (SELECT COUNT(*) FROM rooms), (SELECT COUNT(*) FROM room_seats), (SELECT COUNT(*) FROM sessions)`).
		Scan(&users, &rooms, &seats, &sessions); err != nil {
		t.Fatal(err)
	}
	if users != 1 || rooms != 0 || seats != 0 || sessions != 1 {
		t.Fatalf("删除后应只剩管理员及其会话: 用户 %d 房间 %d 席位 %d 会话 %d", users, rooms, seats, sessions)
	}
	if status, _ := adminCall(t, member, host, http.MethodGet, "/api/session", nil); status != http.StatusOK {
		t.Fatalf("被删除账号的请求不应崩溃: %d", status)
	}
	status, body := adminCall(t, member, host, http.MethodGet, "/api/session", nil)
	if status != http.StatusOK || body["user"] != nil {
		t.Fatalf("被删除账号应视为未登录: %d %+v", status, body["user"])
	}
}

func TestAdminResetsPasswordAndRevokesSessions(t *testing.T) {
	host, _ := startAdminServer(t, "keeper")
	admin := adminClient(t, host)
	member := adminClient(t, host)
	adminSignIn(t, admin, host, "keeper", "keeper12345")
	adminSignIn(t, member, host, "member", "member12345")
	memberID := adminUserID(t, admin, host, "member")

	if status, _ := adminCall(t, admin, host, http.MethodPost, "/api/admin/users/"+strconv.FormatInt(memberID, 10)+"/password", map[string]string{"password": "short"}); status != http.StatusBadRequest {
		t.Fatalf("过短的密码应返回 400，实际 %d", status)
	}
	if status, _ := adminCall(t, admin, host, http.MethodPost, "/api/admin/users/"+strconv.FormatInt(memberID, 10)+"/password", map[string]string{"password": "fresh12345"}); status != http.StatusOK {
		t.Fatalf("重置密码应返回 200，实际 %d", status)
	}
	if status, body := adminCall(t, member, host, http.MethodGet, "/api/session", nil); status != http.StatusOK || body["user"] != nil {
		t.Fatalf("重置后原有会话应失效: %d %+v", status, body["user"])
	}
	if status, _ := adminCall(t, member, host, http.MethodPost, "/api/login", map[string]string{"name": "member", "password": "member12345"}); status != http.StatusUnauthorized {
		t.Fatalf("旧密码应无法登录，实际 %d", status)
	}
	if status, _ := adminCall(t, member, host, http.MethodPost, "/api/login", map[string]string{"name": "member", "password": "fresh12345"}); status != http.StatusOK {
		t.Fatalf("新密码应可以登录，实际 %d", status)
	}
}

func TestAdminNameParsing(t *testing.T) {
	names := parseAdminNames(" Keeper , ,ADMIN ,")
	if !names["keeper"] || !names["admin"] || len(names) != 2 {
		t.Fatalf("管理员名单解析结果不符: %+v", names)
	}
	if len(parseAdminNames("  ")) != 0 {
		t.Fatal("空名单应不包含任何管理员")
	}
}

func TestRyanIsSeededAdmin(t *testing.T) {
	host, _ := startAdminServer(t, "")
	ryan := adminClient(t, host)
	adminSignIn(t, ryan, host, "ryan", "ryan12345")
	if status, _ := adminCall(t, ryan, host, http.MethodGet, "/api/admin/users", nil); status != http.StatusOK {
		t.Fatalf("ryan 应默认具备后台权限，实际返回 %d", status)
	}
	other := adminClient(t, host)
	adminSignIn(t, other, host, "someone", "someone12345")
	if status, _ := adminCall(t, other, host, http.MethodGet, "/api/admin/users", nil); status != http.StatusForbidden {
		t.Fatalf("其他账号不应有后台权限，实际返回 %d", status)
	}
}

func TestEndGameDissolvesRoom(t *testing.T) {
	host, db := startAdminServer(t, "")
	player := adminClient(t, host)
	adminSignIn(t, player, host, "ender", "ender12345")
	if status, _ := adminCall(t, player, host, http.MethodPost, "/api/room", map[string]string{"mode": "solo"}); status != http.StatusCreated {
		t.Fatal("创建房间失败")
	}
	_, body := adminCall(t, player, host, http.MethodGet, "/api/room", nil)
	room, _ := body["room"].(map[string]any)
	code, _ := room["code"].(string)
	revision := int(room["revision"].(float64))
	status, _ := adminCall(t, player, host, http.MethodPost, "/api/room/action", map[string]any{
		"code": code, "revision": revision, "action": "end-game",
	})
	if status != http.StatusOK {
		t.Fatalf("结束牌局应返回 200，实际 %d", status)
	}
	var rooms, seats int
	if err := db.QueryRow(`SELECT (SELECT COUNT(*) FROM rooms), (SELECT COUNT(*) FROM room_seats)`).Scan(&rooms, &seats); err != nil {
		t.Fatal(err)
	}
	if rooms != 0 || seats != 0 {
		t.Fatalf("结束后房间与席位应被清空: 房间 %d 席位 %d", rooms, seats)
	}
	if _, after := adminCall(t, player, host, http.MethodGet, "/api/room", nil); after["room"] != nil {
		t.Fatalf("结束后不应再返回房间: %+v", after["room"])
	}
}
