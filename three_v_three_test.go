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

// accountTeams 是 TestThreeVThreeRoomChooseAndReconnect 里六个账号最终的阵营。
var accountTeams = [seatLimit]int{0, 0, 0, 1, 1, 1}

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
	// 等待房间只按阵营入座，不指定位次；房间里的下标只用于选择另一方的空位。
	state := call(app.createRoom, 0, map[string]string{"mode": "3v3"}, http.StatusCreated)
	join := map[string]string{"code": state.Code}
	hostAvatar := state.Seats[0].LobbyAvatar
	act(0, move{Action: startThree}, http.StatusConflict)
	state = act(0, move{Action: moveRoomSeat, Target: 5}, http.StatusOK)
	if hostAvatar < 1 || !state.IsHost || state.YourTeam != 1 || len(state.Seats) != 1 ||
		!state.Seats[0].IsYou || state.Seats[0].Seat != 5 || state.Seats[0].LobbyAvatar != hostAvatar {
		t.Fatalf("房主应能换到冷方并保留头像和权限，席位为 %+v", state.Seats)
	}
	state = call(app.joinRoom, 3, join, http.StatusOK)
	guestAvatar := state.Seats[0].LobbyAvatar
	state = act(3, move{Action: moveRoomSeat, Target: 2}, http.StatusOK)
	if state.IsHost || state.YourTeam != 0 || !slices.ContainsFunc(state.Seats, func(v seatView) bool {
		return v.IsYou && v.Seat == 2 && v.LobbyAvatar == guestAvatar && guestAvatar != hostAvatar
	}) {
		t.Fatalf("好友应能换到暖方并保留自己的头像，席位为 %+v", state.Seats)
	}
	act(0, move{Action: moveRoomSeat, Target: seatLimit}, http.StatusBadRequest)
	act(0, move{Action: moveRoomSeat, Target: 4}, http.StatusConflict)
	for _, joiner := range []struct{ account, seat int }{{4, 3}, {1, 1}, {5, 4}, {2, 0}} {
		state = call(app.joinRoom, joiner.account, join, http.StatusOK)
		if !slices.ContainsFunc(state.Seats, func(v seatView) bool { return v.IsYou && v.Seat == joiner.seat }) {
			t.Fatalf("玩家未入座 %d，席位为 %+v", joiner.seat, state.Seats)
		}
	}
	if state.Phase != waiting || len(state.Choices) != 0 || state.Seating != nil {
		t.Fatalf("六席齐备后应留在大厅等待房主开始，状态为 %+v", state)
	}
	state = act(0, move{Action: moveRoomSeat, Target: 2}, http.StatusOK)
	if state.SeatSwap == nil || state.SeatSwap.From != 5 || state.SeatSwap.To != 2 || !state.Seats[5].IsYou || get(1).SeatSwap != nil {
		t.Fatal("满桌时换队需对方确认，其他席位不应收到请求")
	}
	act(1, move{Action: moveRoomSeat, Choice: "accept"}, http.StatusConflict)
	act(3, move{Action: moveRoomSeat, Choice: "decline"}, http.StatusOK)
	if after := get(0); after.SeatSwap != nil || !after.Seats[5].IsYou {
		t.Fatal("拒绝换队应清空请求并保留原阵营")
	}
	act(0, move{Action: moveRoomSeat, Target: 2}, http.StatusOK)
	state = act(3, move{Action: moveRoomSeat, Choice: "accept"}, http.StatusOK)
	if state.SeatSwap != nil || !state.Seats[5].IsYou || !get(0).Seats[2].IsYou {
		t.Fatal("同意换队后双方应在新的阵营同步")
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
	if !state.IsHost || state.Phase != choosing || len(state.Choices) != maxHeroChoices || state.TurnNumber != 0 || len(state.Hand) != 0 {
		t.Fatalf("房主开始后应进入各自选将，状态为 %+v", state)
	}
	if state.Seating == nil || state.Seating.Dice[0] == state.Seating.Dice[1] ||
		state.Seating.Dice[1-state.Seating.First] >= state.Seating.Dice[state.Seating.First] {
		t.Fatalf("开局应掷骰分出先手，先手方的点数更大，结果为 %+v", state.Seating)
	}
	var accountAt [seatLimit]int
	var taken [seatLimit]bool
	var offered []string
	for i, account := range players {
		view := get(i)
		index := slices.IndexFunc(view.Seats, func(v seatView) bool { return v.IsYou })
		if index < 0 || view.Seats[index].Name != account.Name || view.YourTeam != accountTeams[i] || view.IsHost != (i == 0) {
			t.Fatalf("换队后应按账号保留房主与阵营，账号 %d 看到 %+v", i, view)
		}
		seat := view.Seats[index]
		// 两方交叉入座：单号位属于先手方，双号位属于另一方，同队成员随机分布在己方的席位上。
		if seat.Team != accountTeams[i] || seatTeam(seat.Seat, view.Seating.First) != accountTeams[i] ||
			len(view.Choices) != maxHeroChoices || taken[seat.Seat] {
			t.Fatalf("牌桌阵营与候选应与分座结果一致: %+v", seat)
		}
		taken[seat.Seat] = true
		accountAt[seat.Seat] = i
		for _, id := range view.Choices {
			offered = append(offered, draftHeroKey(id))
		}
		// 座次表随分座同步，重新读取时仍回到同一席位。
		if stored, at, err := findMembership(t.Context(), app.db, account); err != nil || stored == nil || at != seat.Seat {
			t.Fatalf("座次表应与分座一致，账号 %d 读到 %d，期望 %d，错误 %v", i, at, seat.Seat, err)
		}
	}
	if slices.Contains(taken[:], false) {
		t.Fatal("六个座位号应各不相同")
	}
	if len(slices.Compact(slices.Sorted(slices.Values(offered)))) != len(offered) {
		t.Fatal("六席候选武将应互不重复")
	}
	act(0, move{Action: startThree}, http.StatusConflict)
	act(1, move{Action: moveRoomSeat, Target: 3}, http.StatusConflict)
	lockedRole := get(1).Choices[0]
	act(1, move{Action: "choose", Role: lockedRole}, http.StatusOK)
	if after := get(1); after.Phase != choosing || !after.You.Ready || len(after.Hand) != 0 {
		t.Fatal("锁定武将后应等待其余席位")
	}
	stored, lockedSeat, err := findMembership(t.Context(), app.db, players[1])
	if err != nil || stored == nil || lockedSeat < 0 {
		t.Fatalf("读取已锁将的席位失败: %v", err)
	}
	stored.Players[lockedSeat].Skin = "123"
	for i, account := range players {
		wantRole, wantSkin := "", ""
		if accountTeams[i] == accountTeams[1] {
			wantRole, wantSkin = lockedRole, "123"
		}
		if shown := get(i).Seats[lockedSeat]; !shown.Ready || shown.Role != wantRole {
			t.Fatalf("选将期间账号 %d 看到的锁将席位错误: %+v，期望武将 %q", i, shown, wantRole)
		}
		viewer := stored.seatOf(account.ID)
		if skin := stored.view(viewer).Seats[lockedSeat].Skin; skin != wantSkin || (stored.skinTag(viewer) != "") != (wantSkin != "") {
			t.Fatalf("选将期间账号 %d 的皮肤可见性错误: %q，期望 %q", i, skin, wantSkin)
		}
	}
	act(1, move{Action: "choose", Role: get(1).Choices[1]}, http.StatusConflict)
	for account := 2; account < len(players); account++ {
		state = act(account, move{Action: "choose", Role: get(account).Choices[0]}, http.StatusOK)
	}
	state = act(0, move{Action: "choose", Role: get(0).Choices[0]}, http.StatusOK)
	if state.Phase != playing || state.ThreeVThree.Round != 1 {
		t.Fatalf("六席锁定后应进入第一轮，状态为 %+v", state.ThreeVThree)
	}
	kingdoms := map[string]bool{}
	for _, seat := range state.Seats {
		kingdoms[roleByID(seat.Role).Kingdom] = true
	}
	for _, seat := range state.Seats {
		// 宗祚按场上势力数增加体力上限，属于武将技能而不是 3v3 的席位加成。
		expected := roleByID(seat.Role).HP
		if slices.ContainsFunc(roleByID(seat.Role).Skills, func(skill skillInfo) bool { return skill.ID == "zongzuo" }) {
			expected += len(kingdoms)
		}
		if seat.MaxHP != expected {
			t.Fatalf("3v3 所有席位平等，不应有额外体力: %+v", seat)
		}
	}
	// 回合开始时的技能询问可能先于出牌，因此按行动席位判断先手。
	if first := get(accountAt[0]); !first.Seats[0].InTurn || first.TurnNumber != 1 {
		t.Fatalf("应由一号位开始第一个回合，一号位的视图为 %+v", first)
	}
	act(accountAt[3], move{Action: "play", CardID: 0}, http.StatusConflict)
	if err := app.db.Close(); err != nil {
		t.Fatal(err)
	}
	app.db, err = openDatabase(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if after := get(0); after.Phase != playing || after.Revision != state.Revision ||
		after.ThreeVThree.Round != state.ThreeVThree.Round || after.TurnNumber != state.TurnNumber {
		t.Fatal("重新打开数据库后应恢复对局、轮次和回合")
	}
	state = act(3, move{Action: "surrender"}, http.StatusOK)
	if state.Phase != finished || state.Winner != "暖方" || !get(2).Won || get(4).Won || !get(0).Won || get(5).Won {
		t.Fatal("任一成员认输都应按阵营判胜负")
	}
	for account := range players {
		state = act(account, move{Action: "rematch"}, http.StatusOK)
	}
	if state.Phase != waiting || len(state.Seats) != 6 || len(state.Choices) != 0 || state.Seating != nil {
		t.Fatal("六人同意后应保留阵营回到房间，等待房主重新掷骰分座")
	}
	for _, seat := range state.Seats {
		account := slices.IndexFunc(players[:], func(u user) bool { return u.Name == seat.Name })
		if account < 0 || seat.Team != accountTeams[account] || seat.LobbyAvatar != avatars[seat.Name] {
			t.Fatalf("再战应保留阵营和头像，席位为 %+v", seat)
		}
		if stored, at, err := findMembership(t.Context(), app.db, players[account]); err != nil || stored == nil || at != seat.Seat {
			t.Fatalf("再战后座次表应回到房间里的位置，席位为 %+v", seat)
		}
	}
	act(1, move{Action: "leave"}, http.StatusOK)
	refilled := call(app.joinRoom, 1, join, http.StatusOK)
	if refilled.Phase != waiting || refilled.YourTeam != 0 || len(refilled.Seats) != 6 {
		t.Fatal("重新加入时应能补回暖方空位")
	}
	for account := 2; account < len(players); account++ {
		act(account, move{Action: "leave"}, http.StatusOK)
	}
	state = act(0, move{Action: "add-ai"}, http.StatusOK)
	for _, seat := range state.Seats {
		if seat.LobbyAvatar < 1 || seat.LobbyAvatar > seatLimit {
			t.Fatalf("电脑补位后应有头像，席位为 %+v", seat)
		}
	}
	state = act(0, move{Action: startThree}, http.StatusOK)
	if state.Phase != choosing || len(state.Choices) != maxHeroChoices {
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
	g := &room{Phase: playing, TurnNumber: 1, ThreeVThree: &threeVThree{Round: 1}}
	for i := range g.Players {
		g.Players[i] = player{ID: int64(i + 1), Name: fmt.Sprint(i), Role: "zhangfei", HP: 4, MaxHP: 4}
	}
	return g
}

func TestThreeVThreeTurnOrderAndExtraTurn(t *testing.T) {
	g := threeVThreeBattle()
	end := func(want int) {
		t.Helper()
		if err := g.apply(g.Turn, move{Action: "end"}); err != nil {
			t.Fatal(err)
		}
		if g.Pending {
			t.Fatalf("行动应按座位号自动交接，当前待响应 %s", g.PendingKind)
		}
		if g.Turn != want {
			t.Fatalf("应轮到 %d，当前 %d", want, g.Turn)
		}
	}
	// 按座位号逆时针（行动顺序）行动：0 → 1 → 2 → 3 → 4 → 5，额外回合结束后回到原来的下一个席位。
	g.ExtraTurnTarget = 5
	end(4)
	end(1)
	end(2)
	end(3)
	g.Players[2].Dead = true
	end(4)
	end(5)
	if g.ThreeVThree.Round != 1 {
		t.Fatalf("本轮尚未结束，当前第 %d 轮", g.ThreeVThree.Round)
	}
	end(0)
	if g.ThreeVThree.Round != 2 {
		t.Fatalf("末位之后应回到一号位并进入下一轮，当前第 %d 轮", g.ThreeVThree.Round)
	}
	g.Players[0].ExtraTurn = true
	end(0)
	end(1)
	if g.ThreeVThree.Round != 2 {
		t.Fatal("额外回合不应被计为新一轮")
	}
	if g.ringDistance(0, 5) != 1 || g.ringDistance(0, 3) != 2 {
		t.Fatal("距离应跳过阵亡成员，并沿存活座位取较短一侧")
	}

	g = threeVThreeBattle()
	g.startTurn(5)
	g.Players[5].ExtraTurn = true
	end(5)
	if g.ThreeVThree.Round != 1 {
		t.Fatal("末位的额外回合仍应属于当前轮")
	}
	end(0)
	if g.ThreeVThree.Round != 2 {
		t.Fatal("额外回合结束并回到一号位后才进入下一轮")
	}
}

func TestThreeVThreeDirectedTrickAndRescue(t *testing.T) {
	g := threeVThreeBattle()
	g.Players[0].Hand = []card{{ID: 1, Kind: "archery_attack"}}
	g.Players[5].HP, g.Players[3].HP = 1, 1
	g.Players[1].Hand = []card{{ID: 2, Kind: "peach"}}
	g.Deck = []card{{ID: 3, Kind: "slash"}, {ID: 4, Kind: "jink"}, {ID: 5, Kind: "slash"}}
	// 顺时针从使用者的上家起按座位号递减，依次是 5、4、3、2、1。
	if err := g.apply(0, move{Action: "play", CardID: 1, Direction: "clockwise"}); err != nil {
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
	// 濒死救援沿逆时针（行动顺序），从当前回合角色起依次是 0、1、2、3、4、5。
	accept(5, "archery")
	for _, seat := range []int{0, 1, 2, 3, 4, 5} {
		accept(seat, "dying")
	}
	if !g.Players[5].Dead || len(g.Players[0].Hand) != 3 || g.Phase != playing {
		t.Fatal("击杀奖励三张牌，敌方未全灭时对局继续")
	}
	accept(4, "archery")
	accept(3, "archery")
	// 持桃的 1 号位排在当前回合角色之后，沿行动顺序轮到时救回 3 号位。
	accept(0, "dying")
	if err := g.apply(1, move{Action: "play", CardID: 2}); err != nil {
		t.Fatal(err)
	}
	if g.Players[3].HP != 1 || g.Players[3].Dead {
		t.Fatal("沿逆时针轮到持桃的角色时应用桃救回")
	}
	accept(2, "archery")
	accept(1, "archery")
	g.damage(0, 3, 1, "skill")
	if !g.Players[3].Dead || g.Phase != playing {
		t.Fatal("敌方仍有存活成员时对局应继续")
	}
}

// 沿用官方规则集的用语，逆时针即行动顺序：出牌和结算都按座位号递增进行，
// 3v3 的改判、连环传导和濒死救援从当前回合角色起沿此顺序询问。
func TestThreeVThreeSettlementRunsCounterClockwise(t *testing.T) {
	// 群体锦囊默认沿逆时针结算，显式选逆时针的结果相同。
	for _, direction := range []string{"", "counterclockwise"} {
		g := threeVThreeBattle()
		g.Players[0].Hand = []card{{ID: 1, Kind: "archery_attack"}}
		testApply(t, g, 0, move{Action: "play", CardID: 1, Direction: direction})
		if event := g.view(0).CombatEvents[0]; !slices.Equal(event.Targets, []int{1, 2, 3, 4, 5}) || g.PendingTarget != 1 {
			t.Fatalf("方向 %q 应沿逆时针从下家起结算: %+v，待响应 %d", direction, event, g.PendingTarget)
		}
	}
	// 连环传导从当前回合角色的下家起按座位号递增。
	g := threeVThreeBattle()
	g.Turn = 2
	for i := range g.seatCount() {
		g.Players[i].Chained = true
	}
	g.damage(0, 2, 1, "fire")
	var hurt []int
	for _, event := range g.CombatEvents {
		if event.Type == "damage" {
			hurt = append(hurt, event.Target)
		}
	}
	if !slices.Equal(hurt, []int{2, 3, 4, 5, 0, 1}) {
		t.Fatalf("连环传导应沿逆时针进行: %v", hurt)
	}
	// 改判沿行动顺序询问，当前回合角色的下家先于上家发动鬼才。
	g = threeVThreeBattle()
	g.Turn = 2
	g.Players[4].Role, g.Players[0].Role = "simayi", "simayi"
	g.Players[4].Hand = []card{{ID: 41, Kind: "jink", Suit: heart, Rank: 5}}
	g.Players[0].Hand = []card{{ID: 1, Kind: "jink", Suit: heart, Rank: 6}}
	g.Deck = []card{{ID: 9, Kind: "slash", Suit: spade, Rank: 9}}
	judged, ok := g.judge(2, "red")
	if !ok || judged.ID != 41 || len(g.Players[0].Hand) != 1 || len(g.Players[4].Hand) != 0 {
		t.Fatalf("4 号位应先于 1 号位改判: %+v", judged)
	}
}

func TestCombatAreaUsesActualTargetsAndResolutionOrder(t *testing.T) {
	g := threeVThreeBattle()
	g.Players[0].Hand = []card{{ID: 1, Kind: "savage_assault", Suit: spade, Rank: 7}}
	g.Players[5].Hand = []card{{ID: 2, Kind: "nullification"}}
	g.Players[3].Hand = []card{{ID: 3, Kind: "slash"}}
	g.Players[2].Dead = true
	g.Players[4].Role = "zhurong"
	// 顺时针从使用者的上家起按座位号递减：5、4（阵亡）、3、2（阵亡）、1。
	testApply(t, g, 0, move{Action: "play", CardID: 1, Direction: "clockwise"})
	for _, seat := range []int{0, 5, 3} {
		event := g.view(seat).CombatEvents[0]
		if event.Type != "area" || event.Card != "savage_assault" || event.Source != 0 || !slices.Equal(event.Targets, []int{5, 3, 1}) {
			t.Fatalf("席位 %d 应看到相同的合法目标和顺时针顺序: %+v", seat, event)
		}
	}
	testApply(t, g, 5, move{Action: "play", CardID: 2})
	testApply(t, g, 3, move{Action: "play", CardID: 3})
	testApply(t, g, 1, move{Action: "accept"})
	events := g.view(3).CombatEvents
	if len(events) != 8 || events[1].Card != "nullification" || events[2].Type != "blocked" || events[2].Target != 5 ||
		events[3].Type != "effect" || events[3].Target != 3 || events[4].Against != "savage_assault" || events[4].Source != 3 ||
		events[5].Type != "effect" || events[5].Target != 1 || events[6].Type != "damage" || events[6].Target != 1 ||
		events[6].HP == nil || *events[6].HP != 3 || events[7].Type != "skill" || events[7].Skill != "juxiang" || events[7].Source != 4 {
		t.Fatalf("应按顺序展示抵消、响应和实际伤害: %+v", events)
	}
	for _, stage := range []int{0, 3, 5} {
		if event := events[stage]; event.Suit != spade || event.Rank != 7 {
			t.Fatalf("南蛮入侵的出牌与逐席结算都应携带同一张黑桃 7: %+v", event)
		}
	}
}

func TestThreeVThreeEliminationAndKillReward(t *testing.T) {
	g := threeVThreeBattle()
	g.Deck = []card{
		{ID: 1, Kind: "slash"}, {ID: 2, Kind: "slash"}, {ID: 3, Kind: "slash"},
		{ID: 4, Kind: "slash"}, {ID: 5, Kind: "slash"}, {ID: 6, Kind: "slash"},
	}
	// 未掷骰的牌局里单号位属于暖方，双号位属于冷方。
	for _, target := range []int{1, 3, 5} {
		g.Players[target].HP = 1
	}
	for _, target := range []int{1, 3} {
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
	if !g.view(2).Won || g.view(5).Won {
		t.Fatal("胜负应按阵营判定")
	}
}

func TestThreeVThreeDeckDrawAndHalberd(t *testing.T) {
	g := threeVThreeBattle()
	g.TurnNumber = 0
	g.startGame()
	if len(g.Deck) != 132 || len(g.Players[0].Hand) != 6 {
		t.Fatal("158 张牌应先发 24 张起手牌，一号位首回合再摸两张")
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

func TestThreeVThreeIgnoresLegacyDeadline(t *testing.T) {
	for _, scenario := range []struct {
		name    string
		elapsed time.Duration
	}{
		{"曾在加时内", time.Minute},
		{"超过原最终时限", time.Hour},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			ctx := t.Context()
			db, err := openDatabase(ctx, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			g := threeVThreeBattle()
			g.Code, g.Version, g.Revision, g.Turn = "ABC234", roomVersion, 8, 5
			g.Players[0].HP--
			data, err := json.Marshal(g)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.ExecContext(ctx, `INSERT INTO users(id, name, login_name, salt, password_hash)
				VALUES (6, '玩家', 'player', x'00', x'00');
				INSERT INTO rooms(code, state)
				VALUES ('ABC234', CAST(json_set(CAST(? AS TEXT), '$.ThreeVThree.OvertimeAt', ?) AS BLOB));
				INSERT INTO room_seats VALUES (6, 'ABC234', 5);`, data, time.Now().Add(-scenario.elapsed).UnixMilli()); err != nil {
				t.Fatal(err)
			}
			srv := &server{db: db}
			account := user{ID: 6}
			res := httptest.NewRecorder()
			if err := srv.currentRoom(res, httptest.NewRequest(http.MethodGet, "/api/room", nil), account); err != nil {
				t.Fatal(err)
			}
			var current roomResponse
			if err := json.Unmarshal(res.Body.Bytes(), &current); err != nil {
				t.Fatal(err)
			}
			if view := current.Room; res.Code != http.StatusOK || view == nil || view.Phase != playing ||
				view.Revision != 8 || !view.YourTurn {
				t.Fatalf("读取旧存档应继续当前回合: %s", res.Body.String())
			}
			body := bytes.NewBufferString(`{"action":"end","code":"ABC234","revision":8}`)
			res = httptest.NewRecorder()
			if err := srv.roomAction(res, httptest.NewRequest(http.MethodPost, "/api/room/action", body), account); err != nil {
				t.Fatal(err)
			}
			stored, _, err := findMembership(ctx, db, account)
			if err != nil || stored == nil || stored.Phase != playing || stored.Revision != 9 ||
				stored.Turn != 0 || stored.ThreeVThree.Round != 2 {
				t.Fatalf("旧存档应正常保存到下一轮: %s，读取错误 %v", res.Body.String(), err)
			}
			if bytes.Contains(res.Body.Bytes(), []byte(`"overtimeAt"`)) ||
				bytes.Contains(res.Body.Bytes(), []byte(`"deadlineAt"`)) {
				t.Fatal("牌桌响应仍含有限时字段")
			}
		})
	}
}

func TestThreeVThreeKeepsLegacyTimeoutResult(t *testing.T) {
	g := threeVThreeBattle()
	g.Phase, g.Winner, g.ThreeVThree.TimedOut = finished, -1, true
	if view := g.view(0); !view.ThreeVThree.TimedOut || view.WinnerTeam != nil || view.Won {
		t.Fatal("旧版已经结算的平局应可正常查看")
	}
}

func TestUpgradeRoomSeatsPreservesExistingMembership(t *testing.T) {
	dir := t.TempDir()
	db, err := openDatabase(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	stored := fmt.Sprintf(`{"Version":%d,"Phase":"playing","Players":[{"ID":1},{"ID":2},{},{}]}`, roomVersion)
	if _, err := db.ExecContext(t.Context(), fmt.Sprintf(`DROP TABLE room_seats;
		CREATE TABLE room_seats (
			user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
			room_code TEXT NOT NULL REFERENCES rooms(code) ON DELETE CASCADE,
			seat INTEGER NOT NULL CHECK (seat IN (0, 1)), UNIQUE(room_code, seat)
		);
		PRAGMA user_version = 0;
		INSERT INTO users(id, name, login_name, salt, password_hash)
			VALUES (1, '玩家一', 'one', x'00', x'00'), (2, '玩家二', 'two', x'00', x'00');
		INSERT INTO rooms(code, state) VALUES ('ABC234', '%s');
		INSERT INTO room_seats VALUES (1, 'ABC234', 0);`, stored)); err != nil {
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
