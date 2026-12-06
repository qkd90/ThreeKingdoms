package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
)

var teamNames = [...]string{"暖方", "冷方"}

// lobbyTeam 等待房间不指定位次，成员按阵营依次排列，下标只是阵营内的位置。
func (g *room) lobbyTeam(slot int) int {
	if g.Hulao != nil {
		return slot / hulaoBossSeat
	}
	return slot / g.teamSize()
}

// seatTeam 分座后各座位归属的阵营：先手方坐单号位，另一方坐双号位，两方沿座位环交叉。
func seatTeam(seat, first int) int {
	if seat%2 == 0 {
		return first
	}
	return 1 - first
}

// seatOf 按账号找到当前席位，不在房间里时返回 -1。
func (g *room) seatOf(id int64) int {
	return slices.IndexFunc(g.Players[:g.seatCount()], func(p player) bool { return p.ID == id })
}

// teamSeat 返回阵营里座位号最小的席位，用作胜负记录里的代表席位。
func (g *room) teamSeat(team int) int {
	for i := range g.seatCount() {
		if g.teamIndex(i) == team {
			return i
		}
	}
	return -1
}

// seatMembers 开局分座，分座后席位下标加一即座位号，行动顺序从一号位起顺时针递增。
// 两方各掷一次骰子，点数大的一方坐单号位并先出，平点重掷；先出牌有优势，
// 由掷骰决定归属。各方成员在己方席位内随机排列。虎牢关的吕布固定守末席，
// 按官方规则由联军一号位先行动，因此不掷骰，只打乱联军的座位。
func (g *room) seatMembers() {
	var teams [2][]player
	for i := range g.seatCount() {
		p := g.Players[i]
		if g.Hulao != nil && i == hulaoBossSeat {
			continue
		}
		team := g.lobbyTeam(i)
		teams[team] = append(teams[team], player{ID: p.ID, Name: p.Name, LobbyAvatar: p.LobbyAvatar})
	}
	first, dice := 0, [2]int{}
	if g.Hulao == nil {
		for dice = rollDice(); dice[0] == dice[1]; dice = rollDice() {
		}
		if dice[1] > dice[0] {
			first = 1
		}
	}
	for _, members := range teams {
		rand.Shuffle(len(members), func(i, j int) { members[i], members[j] = members[j], members[i] })
	}
	var seated [seatLimit]player
	var taken [2]int
	for seat := range g.seatCount() {
		if g.Hulao != nil && seat == hulaoBossSeat {
			seated[seat] = g.Players[seat]
			continue
		}
		team := 0
		if g.Hulao == nil {
			team = seatTeam(seat, first)
		}
		seated[seat] = teams[team][taken[team]]
		taken[team]++
	}
	g.Players, g.First, g.Dice = seated, first, dice
	if g.Hulao == nil {
		g.record(fmt.Sprintf("掷骰定先手：%s %d 点，%s %d 点，%s坐 1 号位先出", teamNames[0], dice[0], teamNames[1], dice[1], teamNames[first]))
	}
	seats := make([]string, 0, g.seatCount())
	for seat := range g.seatCount() {
		who := fmt.Sprintf("%d 号位 %s", seat+1, g.Players[seat].Name)
		if g.Hulao == nil {
			who += fmt.Sprintf("（%s）", teamNames[seatTeam(seat, first)])
		}
		seats = append(seats, who)
	}
	g.record("座位：" + strings.Join(seats, "、"))
}

// rollDice 两方各掷一个六面骰子。
func rollDice() [2]int {
	return [2]int{rand.IntN(6) + 1, rand.IntN(6) + 1}
}

// closeThreeVThreeRound 行动回到本轮起点时进入下一轮。常规时间已到，则在当前轮结束时裁定。
func (g *room) closeThreeVThreeRound(seat int) {
	m := g.ThreeVThree
	if next := g.nextAliveSeat(seat); next < 0 || next > seat {
		return
	}
	m.Round++
	now := g.DebugPausedAt
	if now == 0 {
		now = time.Now().UnixMilli()
	}
	if m.OvertimeAt != 0 && now >= m.OvertimeAt {
		g.finishThreeVThreeOnTime()
	}
}

// seatingView 告诉牌桌开局的掷骰结果和先手方。
type seatingView struct {
	First int    `json:"first"`
	Dice  [2]int `json:"dice"`
}
