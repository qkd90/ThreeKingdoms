package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

// seatedLobby 建一个全部由不同真人入座的等待房间，成员 ID 依次为 1 到席位数。
func seatedLobby(mode string) *room {
	g := &room{Version: roomVersion, Phase: waiting, Solo: mode == "solo", TwoVTwo: mode == "team", OwnerID: 1}
	if mode == "3v3" {
		g.ThreeVThree = &threeVThree{}
	} else if mode == "hulao" {
		g.resetHulaoLobby()
	}
	for seat := range g.seatCount() {
		if g.Hulao != nil && seat == hulaoLobbyBossSeat {
			continue
		}
		g.Players[seat] = player{ID: int64(seat + 1), Name: fmt.Sprintf("成员%d", seat+1)}
	}
	return g
}

// checkSeating 核对开局分座的规则：成员和阵营不变，两方沿座位环交叉，先手方坐单号位点数更大。
func checkSeating(t *testing.T, g *room, before map[int64]int, ids []int64) {
	t.Helper()
	var seated []int64
	for seat := range g.seatCount() {
		p := g.Players[seat]
		if p.ID == 0 {
			t.Fatalf("%d 号位分座后无人", seat+1)
		}
		seated = append(seated, p.ID)
		if g.teamIndex(seat) != before[p.ID] || g.teamIndex(seat) != seatTeam(seat, g.First) {
			t.Fatalf("成员 %d 原属 %d 方，分座到 %d 号位后属于 %d 方，与交叉入座不一致", p.ID, before[p.ID], seat+1, g.teamIndex(seat))
		}
	}
	slices.Sort(seated)
	if !slices.Equal(seated, ids) {
		t.Fatalf("分座前后成员不一致: %v → %v", ids, seated)
	}
	if g.Dice[0] < 1 || g.Dice[0] > 6 || g.Dice[1] < 1 || g.Dice[1] > 6 || g.Dice[0] == g.Dice[1] ||
		g.Dice[g.First] < g.Dice[1-g.First] || g.First < 0 || g.First > 1 {
		t.Fatalf("掷骰结果与先手方不一致: %+v", g.Dice)
	}
}

func lobbyTeams(g *room) (map[int64]int, []int64) {
	teams := map[int64]int{}
	var ids []int64
	for i := range g.seatCount() {
		if p := g.Players[i]; p.ID > 0 {
			teams[p.ID] = g.lobbyTeam(i)
			ids = append(ids, p.ID)
		}
	}
	slices.Sort(ids)
	return teams, ids
}

func lineupKey(g *room) string {
	key := fmt.Sprint(g.First)
	for seat := range g.seatCount() {
		if g.Hulao != nil && seat == g.Hulao.bossSeat() {
			continue
		}
		key += fmt.Sprint(" ", g.Players[seat].ID)
	}
	return key
}

func TestSeatingRollsDiceAndInterleavesTeams(t *testing.T) {
	for _, tc := range []struct {
		mode         string
		lineups, min int
	}{
		{"friend", 2, 2},
		{"team", 8, 8},
		// 3v3 共 72 种座位安排，重复开局后应几乎都出现过。
		{"3v3", 72, 60},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			first := map[int]int{}
			lineups := map[string]bool{}
			const trials = 600
			for range trials {
				g := seatedLobby(tc.mode)
				before, ids := lobbyTeams(g)
				if err := g.startRoom(0); err != nil {
					t.Fatal(err)
				}
				checkSeating(t, g, before, ids)
				first[g.First]++
				lineups[lineupKey(g)] = true
			}
			if first[0]+first[1] != trials || first[0] < trials/4 || first[1] < trials/4 {
				t.Fatalf("掷骰应让两方都有接近一半的机会先出: %v", first)
			}
			if len(lineups) < tc.min || len(lineups) > tc.lineups {
				t.Fatalf("%d 次开局应覆盖 %d 种以上座位安排，实际 %d 种（上限 %d）", trials, tc.min, len(lineups), tc.lineups)
			}
		})
	}
}

func TestHulaoSeatingShufflesAlliesAndKeepsBoss(t *testing.T) {
	positions := map[int]int{}
	lineups := map[string]bool{}
	for range 300 {
		g := seatedLobby("hulao")
		before, ids := lobbyTeams(g)
		if err := g.startRoom(0); err != nil {
			t.Fatal(err)
		}
		if boss := g.Hulao.bossSeat(); g.Dice != [2]int{} || g.First != 0 || boss != hulaoBattleBossSeat || g.teamIndex(boss) != 1 || !g.isComputer(boss) {
			t.Fatalf("虎牢关应由联军先行，吕布守在二号位: 守将 %d 号位，掷骰 %v，先手 %d", boss+1, g.Dice, g.First)
		}
		var allies []int64
		for seat := range g.seatCount() {
			if seat == hulaoBattleBossSeat {
				continue
			}
			p := g.Players[seat]
			if g.teamIndex(seat) != 0 || before[p.ID] != 0 {
				t.Fatalf("联军的阵营不应改变: %+v", p)
			}
			allies = append(allies, p.ID)
		}
		slices.Sort(allies)
		if !slices.Equal(allies, ids) {
			t.Fatalf("联军成员前后不一致: %v → %v", ids, allies)
		}
		positions[g.seatOf(1)]++
		lineups[lineupKey(g)] = true
		g.returnToLobby("已回到等待房间")
		if _, available := lobbyTeams(g); !slices.Equal(ids, available) || g.Hulao.bossSeat() != hulaoLobbyBossSeat {
			t.Fatalf("再战应保留所有联军成员: %v → %v", ids, available)
		}
	}
	if len(positions) != hulaoAllyCount || len(lineups) != 6 {
		t.Fatalf("三名联军的座位应在开局时随机排列，房主出现过的位置 %v，共 %d 种排列", positions, len(lineups))
	}
}

func TestLobbySeatChangesOnlyAcrossTeams(t *testing.T) {
	// 3v3：同队不区分位置，只能换到另一方的空位。
	g := seatedLobby("3v3")
	if err := g.apply(0, move{Action: moveRoomSeat, Target: 1}); err == nil {
		t.Fatal("同队成员之间不应换位")
	}
	// 另一方的席位全满时，换队只能通过与对方真人互换，并等待对方确认。
	if err := g.apply(0, move{Action: moveRoomSeat, Target: 3}); err != nil {
		t.Fatal(err)
	}
	if g.seatOf(1) != 0 || g.SeatSwap == nil || g.SeatSwap.From != 0 || g.SeatSwap.To != 3 {
		t.Fatalf("对方席位已满时应发出换队请求并留在原阵营: %+v", g.Players)
	}
	g.Players[4] = player{}
	if err := g.apply(0, move{Action: moveRoomSeat, Target: 4}); err != nil {
		t.Fatal(err)
	}
	if g.teamIndex(4) != 1 || g.seatOf(1) != 4 || g.Phase != waiting || g.SeatSwap != nil {
		t.Fatalf("应能换到另一方的空位，并撤回尚未处理的换队请求: %+v", g.Players)
	}
	// 满员时与另一方的真人互换需要对方同意。
	if err := g.apply(5, move{Action: moveRoomSeat, Target: 1}); err != nil {
		t.Fatal(err)
	}
	if g.SeatSwap == nil || g.SeatSwap.From != 5 || g.SeatSwap.To != 1 {
		t.Fatalf("换队请求应等待对方确认: %+v", g.SeatSwap)
	}
	if err := g.apply(1, move{Action: moveRoomSeat, Choice: "accept"}); err != nil {
		t.Fatal(err)
	}
	if g.seatOf(6) != 1 || g.seatOf(2) != 5 || g.teamIndex(1) != 0 || g.teamIndex(5) != 1 || g.SeatSwap != nil {
		t.Fatalf("同意后双方互换阵营: %+v", g.Players)
	}

	// 2v2：真人只在暖方，冷方席位只安排电脑。
	team := seatedLobby("team")
	if err := team.apply(0, move{Action: moveRoomSeat, Target: 1}); err == nil {
		t.Fatal("暖方队友之间不应换位")
	}
	if err := team.apply(0, move{Action: moveRoomSeat, Target: 2}); err == nil {
		t.Fatal("2v2 的冷方席位只安排电脑")
	}

	// 1v1：双方各在一方，互换需要对方同意。
	duel := seatedLobby("friend")
	if err := duel.apply(0, move{Action: moveRoomSeat, Target: 1}); err != nil {
		t.Fatal(err)
	}
	if duel.seatOf(1) != 0 || duel.SeatSwap == nil {
		t.Fatalf("1v1 换队应先征得对方同意: %+v", duel.Players)
	}
}

func TestRematchKeepsTeamsAndReseats(t *testing.T) {
	g := seatedLobby("3v3")
	if err := g.startRoom(0); err != nil {
		t.Fatal(err)
	}
	teams := map[int64]int{}
	for seat := range g.seatCount() {
		teams[g.Players[seat].ID] = g.teamIndex(seat)
	}
	g.returnToLobby("已同意再战，等待房主开始")
	if g.Phase != waiting || g.First != 0 || g.Dice != [2]int{} {
		t.Fatalf("再战应回到等待房间并清除上一局的分座: 阶段 %s 先手 %d 掷骰 %v", g.Phase, g.First, g.Dice)
	}
	for seat := range g.seatCount() {
		p := g.Players[seat]
		if p.ID == 0 || g.teamIndex(seat) != teams[p.ID] || seat/g.teamSize() != teams[p.ID] {
			t.Fatalf("再战后成员 %d 应回到己方的等待席位，实际在 %d 号位: %+v", p.ID, seat+1, g.Players)
		}
	}
	before, ids := lobbyTeams(g)
	if err := g.startRoom(g.seatOf(1)); err != nil {
		t.Fatal(err)
	}
	checkSeating(t, g, before, ids)
	for seat := range g.seatCount() {
		if g.teamIndex(seat) != teams[g.Players[seat].ID] {
			t.Fatalf("再次开局后成员 %d 的阵营改变", g.Players[seat].ID)
		}
	}
}

// TestSeatRingRunsCounterClockwiseAndSkipsTheDead 座位号沿逆时针（行动顺序）递增：下家即座位号加一。
func TestSeatRingRunsCounterClockwiseAndSkipsTheDead(t *testing.T) {
	for _, mode := range []string{"friend", "team", "3v3"} {
		g := seatedLobby(mode)
		n := g.seatCount()
		for seat := range n {
			if g.nextSeat(seat) != (seat+1)%n {
				t.Fatalf("%s: %d 号位的下家应是 %d 号位", mode, seat+1, (seat+1)%n+1)
			}
		}
		// 相邻距离 1，对座取较短一侧。
		for a := range n {
			for b := range n {
				want := min((b-a+n)%n, (a-b+n)%n)
				if a == b {
					want = 0
				}
				if got := g.ringDistance(a, b); got != want {
					t.Fatalf("%s: %d 与 %d 号位的基础距离应为 %d，实际 %d", mode, a+1, b+1, want, got)
				}
			}
		}
		// 阵亡席位不再占座：两侧的存活角色变为相邻。
		for dead := 1; dead < n-1; dead++ {
			g := seatedLobby(mode)
			for seat := 1; seat < dead; seat++ {
				g.Players[seat].Dead = true
			}
			if got := g.ringDistance(0, dead); got != 1 {
				t.Fatalf("%s: %d 号位之前的席位阵亡后，它与一号位应相邻，实际距离 %d", mode, dead+1, got)
			}
			if got := g.nextAliveSeat(0); got != dead {
				t.Fatalf("%s: 一号位之后应轮到 %d 号位，实际 %d", mode, dead+1, got+1)
			}
		}
	}
}

func TestTurnStartsFromSeatOneInEveryMode(t *testing.T) {
	for _, mode := range []string{"solo", "friend", "team", "3v3", "hulao"} {
		t.Run(mode, func(t *testing.T) {
			g := simulationLobby(mode)
			if err := g.apply(0, move{Action: startRoomAction}); err != nil {
				t.Fatal(err)
			}
			for seat := range g.seatCount() {
				if g.Hulao != nil && seat == g.Hulao.bossSeat() {
					continue
				}
				id := g.Choices[seat][0]
				g.Choices[seat] = []string{id}
				if err := g.apply(seat, move{Action: "choose", Role: id}); err != nil {
					t.Fatal(err)
				}
			}
			// 回合开始时的技能询问可以先于出牌出现，这里只核对行动席位。
			if g.Phase != playing || g.Turn != 0 || g.TurnNumber != 1 {
				t.Fatalf("%s 应由一号位开始第一个回合: 阶段 %s，轮到 %d，第 %d 回合", mode, g.Phase, g.Turn+1, g.TurnNumber)
			}
			view := g.view(0)
			if mode == "hulao" {
				if view.Seating != nil {
					t.Fatal("虎牢关不掷骰")
				}
				return
			}
			if view.Seating == nil || view.Seating.First != g.teamIndex(0) {
				t.Fatalf("%s: 一号位应属于先手方: %+v", mode, view.Seating)
			}
		})
	}
}

func TestRoomSeatsTableFollowsSeating(t *testing.T) {
	ctx := t.Context()
	db, err := openDatabase(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	app := &server{db: db}
	t.Cleanup(func() { app.db.Close() })
	accounts := [2]user{{ID: 1, Name: "甲"}, {ID: 2, Name: "乙"}}
	for _, account := range accounts {
		if _, err := app.db.ExecContext(ctx, `INSERT INTO users(id, name, login_name, salt, password_hash)
			VALUES (?, ?, ?, x'00', x'00')`, account.ID, account.Name, account.Name); err != nil {
			t.Fatal(err)
		}
	}
	type handler func(http.ResponseWriter, *http.Request, user) error
	call := func(handle handler, index int, input any, want int) *roomView {
		t.Helper()
		body, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		res := httptest.NewRecorder()
		serve(func(w http.ResponseWriter, r *http.Request) error { return handle(w, r, accounts[index]) }).ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/api/room", bytes.NewReader(body)))
		if res.Code != want {
			t.Fatalf("账号 %d 请求 %s 返回 %d，期望 %d: %s", index, body, res.Code, want, res.Body.String())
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
	get := func(index int) *roomView {
		return call(app.currentRoom, index, nil, http.StatusOK)
	}
	act := func(index int, action move, want int) *roomView {
		t.Helper()
		action.Code, action.Revision = get(index).Code, get(index).Revision
		return call(app.roomAction, index, action, want)
	}
	// 座次表记录账号在房间里的位置。开局分座和再战都会改写位置，座次表应与房间状态保持一致。
	consistent := func(phase string) {
		t.Helper()
		for i, account := range accounts {
			game, at, err := findMembership(ctx, db, account)
			view := get(i)
			own := slices.IndexFunc(view.Seats, func(seat seatView) bool { return seat.IsYou })
			if err != nil || game == nil || game.Phase != phase || view.Phase != phase || own < 0 || at != view.Seats[own].Seat ||
				game.Players[at].ID != account.ID || game.teamIndex(at) != view.Seats[own].Team {
				t.Fatalf("%s 阶段账号 %d 的座次表与房间不一致: 位置 %d，视图 %+v，错误 %v", phase, i, at, view.Seats, err)
			}
		}
	}
	// 两名账号各在一个阵营；分座后各占一个座位，座位号与阵营相符。
	seated := func(index int) {
		t.Helper()
		view := get(index)
		own := slices.IndexFunc(view.Seats, func(seat seatView) bool { return seat.IsYou })
		other := own ^ 1
		if view.Seating == nil || view.Seating.Dice[0] == view.Seating.Dice[1] || own < 0 ||
			view.Seats[own].Seat != own || view.Seats[own].Team != index || view.Seats[other].Team != 1-index ||
			seatTeam(own, view.Seating.First) != index {
			t.Fatalf("分座结果与掷骰不一致: %+v", view.Seats)
		}
	}
	state := call(app.createRoom, 0, map[string]string{"mode": "friend"}, http.StatusCreated)
	call(app.joinRoom, 1, map[string]string{"code": state.Code}, http.StatusOK)
	consistent(waiting)
	if a, b := get(0), get(1); a.Seating != nil || a.SeatSwap != nil || a.Seats[0].Team != 0 || b.Seats[1].Team != 1 {
		t.Fatalf("等待房间只区分阵营，不显示掷骰和位次: %+v", a.Seats)
	}
	act(0, move{Action: startRoomAction}, http.StatusOK)
	consistent(choosing)
	for i := range accounts {
		seated(i)
		act(i, move{Action: "choose", Role: get(i).Choices[0]}, http.StatusOK)
	}
	consistent(playing)
	if first := get(0); !first.Seats[0].InTurn || first.TurnNumber != 1 {
		t.Fatalf("应由一号位开始第一个回合: %+v", first.Seats)
	}
	act(1, move{Action: "surrender"}, http.StatusOK)
	consistent(finished)
	act(0, move{Action: "rematch"}, http.StatusOK)
	act(1, move{Action: "rematch"}, http.StatusOK)
	consistent(waiting)
	if a := get(0); a.Seating != nil || len(a.Seats) != 2 || a.Seats[0].Team != 0 || a.Seats[1].Team != 1 {
		t.Fatalf("再战应保留阵营并清除上一局的分座: %+v", a.Seats)
	}
	act(0, move{Action: startRoomAction}, http.StatusOK)
	consistent(choosing)
	for i := range accounts {
		seated(i)
	}
}

func TestLegacyRoomsResetUnderSeatRules(t *testing.T) {
	players := [seatLimit]player{{ID: 11, Name: "甲"}, {ID: 12, Name: "乙"}, {ID: 13, Name: "丙"},
		{ID: 14, Name: "丁"}, {ID: 15, Name: "戊"}, {ID: 16, Name: "己"}}
	// 旧版 3v3 按阵营排座，行动顺序也已不同：回到等待房间，保留模式和全部成员。
	three := room{Version: roomVersion - 1, Phase: playing, ThreeVThree: &threeVThree{}, Players: players}
	normalizeRoom(&three)
	if three.Version != roomVersion || three.Phase != waiting || three.ThreeVThree == nil || three.seatCount() != 6 || three.First != 0 || three.Dice != [2]int{} {
		t.Fatalf("旧版 3v3 应回到等待房间: %+v", three.Players)
	}
	for i := range 6 {
		if three.Players[i].ID != players[i].ID || three.teamIndex(i) != i/3 {
			t.Fatalf("旧版 3v3 的成员应按原阵营留在等待房间: %+v", three.Players)
		}
	}
	// 旧版虎牢关回到等待房间，吕布仍在末席。
	gate := room{Version: roomVersion - 1, Phase: playing, Hulao: &hulaoBattle{Stage: 2}, Players: players}
	normalizeRoom(&gate)
	if gate.Phase != waiting || gate.Hulao == nil || gate.Hulao.Stage != 0 || !gate.isComputer(hulaoLobbyBossSeat) ||
		gate.Players[hulaoLobbyBossSeat].Role != hulaoBossRole || gate.seatCount() != 4 || gate.seatOf(11) != 0 {
		t.Fatalf("旧版虎牢关应回到等待房间并保留守将: %+v", gate.Players)
	}
	// 旧版单人房间席位齐全，直接重新掷骰分座并进入选将。
	solo := room{Version: roomVersion - 1, Phase: playing, Solo: true, Players: [seatLimit]player{{ID: 21, Name: "房主", Role: "caocao", HP: 4}, {ID: computerID, Name: "电脑对手"}}}
	normalizeRoom(&solo)
	if solo.Phase != choosing || solo.seatCount() != 2 || solo.seatOf(21) < 0 || !solo.isComputer(solo.seatOf(computerID)) ||
		solo.Dice[0] == solo.Dice[1] || len(solo.Choices[0]) != maxHeroChoices || len(solo.Choices[1]) != maxHeroChoices {
		t.Fatalf("旧版单人房间应重新分座并进入选将: %+v", solo.Players)
	}
}
