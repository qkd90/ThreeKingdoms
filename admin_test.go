package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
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
