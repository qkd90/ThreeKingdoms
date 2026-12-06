package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRoleSkinsHaveAssets(t *testing.T) {
	for _, role := range roles {
		if len(role.Skins) == 0 && !role.MediaPending {
			t.Fatalf("%s 没有皮肤，请重新运行 python scripts/fetch-skins.py", role.ID)
		}
		for _, skin := range role.Skins {
			if _, err := os.Stat(filepath.Join("web", "assets", "skins", cmp.Or(role.ArtRole, role.ID)+"-"+skin.Key+".jpg")); err != nil {
				t.Fatalf("%s 的皮肤 %s 缺少立绘: %v", role.ID, skin.Key, err)
			}
		}
	}
}

func TestSkinChoiceIsSharedWithRoom(t *testing.T) {
	db, err := openDatabase(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	host := httptest.NewServer((&server{db: db, authSlots: make(chan struct{}, 4)}).routes())
	defer host.Close()

	newClient := func() *http.Client {
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Client{Jar: jar, Timeout: 5 * time.Second}
	}
	decode := func(res *http.Response, status int) *roomView {
		t.Helper()
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			t.Fatalf("状态码 %d，期望 %d，响应 %s", res.StatusCode, status, data)
		}
		var output roomResponse
		if len(data) != 0 {
			if err := json.Unmarshal(data, &output); err != nil {
				t.Fatal(err)
			}
		}
		return output.Room
	}
	post := func(client *http.Client, path string, value any, status int) *roomView {
		t.Helper()
		body, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		res, err := client.Post(host.URL+path, "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		return decode(res, status)
	}
	get := func(client *http.Client) *roomView {
		t.Helper()
		res, err := client.Get(host.URL + "/api/room")
		if err != nil {
			t.Fatal(err)
		}
		return decode(res, http.StatusOK)
	}
	seatSkin := func(state *roomView, name string) string {
		t.Helper()
		for _, item := range state.Seats {
			if item.Name == name {
				return item.Skin
			}
		}
		t.Fatalf("房间视图里没有 %s: %+v", name, state.Seats)
		return ""
	}

	owner, guest := newClient(), newClient()
	for _, signup := range []struct {
		client *http.Client
		name   string
	}{{owner, "守关人"}, {guest, "渡江人"}} {
		post(signup.client, "/api/register", map[string]string{"name": signup.name, "password": "sample-credential"}, http.StatusCreated)
	}
	open := post(owner, "/api/room", nil, http.StatusCreated)
	post(guest, "/api/room/join", map[string]string{"code": open.Code}, http.StatusOK)
	ready := get(owner)
	post(owner, "/api/room/action", move{Code: ready.Code, Revision: ready.Revision, Action: startRoomAction}, http.StatusOK)
	choose := func(client *http.Client, state *roomView) *roomView {
		t.Helper()
		return post(client, "/api/room/action", move{Code: state.Code, Revision: state.Revision, Action: "choose", Role: state.Choices[0]}, http.StatusOK)
	}
	choose(owner, get(owner))
	guestState := choose(guest, get(guest))
	if guestState.Phase != playing {
		t.Fatalf("双方选将后应开局: %+v", guestState)
	}

	role := get(owner).You.Role
	skin := roleByID(role).Skins[0].Key
	if seatSkin(guestState, "守关人") != "" {
		t.Fatal("未选择皮肤时不应带皮肤")
	}
	post(owner, "/api/skin", map[string]string{"role": role, "skin": "not-a-skin"}, http.StatusBadRequest)
	post(owner, "/api/skin", map[string]string{"role": "not-a-role", "skin": skin}, http.StatusBadRequest)
	if seen := seatSkin(post(owner, "/api/skin", map[string]string{"role": role, "skin": skin}, http.StatusOK), "守关人"); seen != skin {
		t.Fatalf("自己应看到新皮肤，实际 %q", seen)
	}
	if seen := seatSkin(get(guest), "守关人"); seen != skin {
		t.Fatalf("对手应看到新皮肤，实际 %q", seen)
	}
	if seen := seatSkin(post(owner, "/api/skin", map[string]string{"role": role, "skin": ""}, http.StatusOK), "守关人"); seen != "" {
		t.Fatalf("恢复默认立绘后不应带皮肤，实际 %q", seen)
	}
}
