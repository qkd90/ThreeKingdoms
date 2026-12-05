package main

import (
	"fmt"
	"net/http"
	"slices"
	"time"
)

const (
	threeVThreeTeamSize = 3
	threeVThreeRegular  = 40 * time.Minute
	threeVThreeOvertime = 5 * time.Minute
	// 每次行动权最多由本方两名成员连续行动，随后交出行动权。
	threeVThreeRightTurns = 2

	startThree    = "start-3v3"
	moveThreeSeat = "move-seat"
)

// 席位编号按阵营分组，牌桌方向按顺时针的环形座次计算。
var threeVThreeSeats = [seatLimit]int{0, 1, 4, 3, 5, 2}
var threeVThreeTeamNames = [...]string{"暖方", "冷方"}

type threeVThree struct {
	Round       int
	RoundFirst  int
	RegularSeat int
	RightTurns  int
	Acted       [seatLimit]bool
	OvertimeAt  int64 `json:",omitempty"`
	TimedOut    bool  `json:",omitempty"`
}

type threeVThreeView struct {
	SeatOrder  [seatLimit]int `json:"seatOrder"`
	Round      int            `json:"round,omitempty"`
	OvertimeAt int64          `json:"overtimeAt,omitempty"`
	DeadlineAt int64          `json:"deadlineAt,omitempty"`
	TimedOut   bool           `json:"timedOut,omitempty"`
}

func threeVThreeOrder(start int, reverse bool) [seatLimit]int {
	var order [seatLimit]int
	index := slices.Index(threeVThreeSeats[:], start)
	step := 1
	if reverse {
		step = -1
	}
	for i := range order {
		order[i] = threeVThreeSeats[(index+i*step+seatLimit)%seatLimit]
	}
	return order
}

func (g *room) assignThreeLobbyAvatars() {
	if g.ThreeVThree == nil || g.Phase != waiting {
		return
	}
	// 先保留已分配的头像，再为新入席玩家和旧存档补齐头像。
	var used [seatLimit + 1]bool
	for i := range g.Players {
		p := &g.Players[i]
		if p.ID == 0 {
			continue
		}
		avatar := p.LobbyAvatar
		if avatar < 1 || avatar > seatLimit || used[avatar] {
			p.LobbyAvatar = 0
			continue
		}
		used[avatar] = true
	}
	next := 1
	for i := range g.Players {
		p := &g.Players[i]
		if p.ID == 0 || p.LobbyAvatar != 0 {
			continue
		}
		for used[next] {
			next++
		}
		p.LobbyAvatar = next
		next++
	}
}

func (g *room) moveThreeVThreeSeat(seat, target int) error {
	if g.ThreeVThree == nil || g.Phase != waiting || g.Players[seat].ID <= 0 {
		return requestError{http.StatusConflict, "只能在 3v3 等待房间换座"}
	}
	if target < 0 || target >= g.seatCount() {
		return requestError{http.StatusBadRequest, "请选择有效的空席"}
	}
	if g.Players[target].ID != 0 {
		return requestError{http.StatusConflict, "该席位已被占用，请选择其他空席"}
	}
	g.OwnerID = g.ownerID()
	g.Players[target], g.Players[seat] = g.Players[seat], player{}
	g.record(fmt.Sprintf("%s 换到%s %d 号位", g.Players[target].Name, threeVThreeTeamNames[g.teamIndex(target)], target%threeVThreeTeamSize+1))
	return nil
}

func (g *room) startThreeVThree(seat int) error {
	if g.ThreeVThree == nil || g.Phase != waiting {
		return requestError{http.StatusConflict, "当前无法开始 3v3 对战"}
	}
	if g.Players[seat].ID != g.ownerID() {
		return requestError{http.StatusConflict, "只有房主可以开始对战"}
	}
	for _, p := range g.Players {
		if p.ID == 0 {
			return requestError{http.StatusConflict, "六名玩家入席后才能开始"}
		}
	}
	if len(g.availableHeroes()) < g.seatCount() {
		return requestError{http.StatusConflict, fmt.Sprintf("3v3 选将至少需要启用 %d 名武将", g.seatCount())}
	}
	g.OwnerID = g.ownerID()
	g.Phase = choosing
	g.ThreeVThree = &threeVThree{}
	g.dealChoices()
	g.record("六席已就座，请各自选择武将")
	return nil
}

// maybeStartThreeVThree 六席都锁定武将后开战，由暖方先获得行动权。
func (g *room) maybeStartThreeVThree() bool {
	if g.ThreeVThree == nil || g.Phase != choosing {
		return false
	}
	for i := range g.seatCount() {
		if g.Players[i].ID == 0 || g.Players[i].Role == "" {
			return true
		}
	}
	*g.ThreeVThree = threeVThree{Round: 1, OvertimeAt: time.Now().Add(threeVThreeRegular).UnixMilli()}
	g.record("六席选定武将，" + threeVThreeTeamNames[0] + "先行动")
	g.startGame(-1)
	return true
}

func (g *room) threeVThreeAvailable(team int) []int {
	var available []int
	for offset := range threeVThreeTeamSize {
		seat := team*threeVThreeTeamSize + offset
		if g.alive(seat) && !g.ThreeVThree.Acted[seat] {
			available = append(available, seat)
		}
	}
	return available
}

// 普通回合消耗轮内的行动机会，额外回合结束后回到原行动顺序。
// 行动权内按席位顺序自动安排，任何人都不能替其他成员行动。
func (g *room) nextThreeVThreeTurn() int {
	m := g.ThreeVThree
	team := g.teamIndex(m.RegularSeat)
	if m.RightTurns < threeVThreeRightTurns {
		if choices := g.threeVThreeAvailable(team); len(choices) > 0 {
			return g.assignThreeVThreeTurn(choices[0])
		}
	}
	choices := g.threeVThreeAvailable(1 - team)
	if len(choices) == 0 {
		// 对方已无人可行动，行动权交回本方。
		if remaining := g.threeVThreeAvailable(team); len(remaining) > 0 {
			m.RightTurns = 0
			return g.assignThreeVThreeTurn(remaining[0])
		}
		now := g.DebugPausedAt
		if now == 0 {
			now = time.Now().UnixMilli()
		}
		if m.OvertimeAt != 0 && now >= m.OvertimeAt {
			g.finishThreeVThreeOnTime()
			return -1
		}
		m.Round++
		m.RoundFirst = 1 - m.RoundFirst
		m.Acted = [seatLimit]bool{}
		choices = g.threeVThreeAvailable(m.RoundFirst)
		g.record(fmt.Sprintf("第 %d 轮，%s先行动", m.Round, threeVThreeTeamNames[m.RoundFirst]))
	}
	m.RightTurns = 0
	return g.assignThreeVThreeTurn(choices[0])
}

func (g *room) assignThreeVThreeTurn(seat int) int {
	m := g.ThreeVThree
	m.RegularSeat, m.Acted[seat], m.RightTurns = seat, true, m.RightTurns+1
	return seat
}

func (g *room) threeVThreeExpired(now time.Time) bool {
	return g.Phase == playing && g.DebugPausedAt == 0 && g.ThreeVThree != nil && g.ThreeVThree.OvertimeAt != 0 &&
		now.UnixMilli() >= g.ThreeVThree.OvertimeAt+threeVThreeOvertime.Milliseconds()
}

func (g *room) finishThreeVThreeOnTime() {
	var survivors, lost [2]int
	for i := range g.seatCount() {
		team := g.teamIndex(i)
		p := &g.Players[i]
		if g.alive(i) {
			survivors[team]++
			lost[team] += max(0, p.MaxHP-max(0, p.HP))
		} else {
			lost[team] += p.MaxHP
		}
	}
	g.ThreeVThree.TimedOut = true
	g.record(fmt.Sprintf("限时裁定：暖方存活 %d 人、损失 %d 点体力，冷方存活 %d 人、损失 %d 点体力",
		survivors[0], lost[0], survivors[1], lost[1]))
	switch {
	case survivors[0] > survivors[1] || survivors[0] == survivors[1] && lost[0] < lost[1]:
		g.finish(0, threeVThreeTeamSize)
	case survivors[0] < survivors[1] || survivors[0] == survivors[1] && lost[0] > lost[1]:
		g.finish(threeVThreeTeamSize, 0)
	default:
		g.finish(-1, -1)
	}
}

func (g *room) threeVThreeView() *threeVThreeView {
	m := g.ThreeVThree
	v := &threeVThreeView{SeatOrder: threeVThreeSeats, Round: m.Round, OvertimeAt: m.OvertimeAt, TimedOut: m.TimedOut}
	if m.OvertimeAt > 0 {
		v.DeadlineAt = m.OvertimeAt + threeVThreeOvertime.Milliseconds()
	}
	return v
}
