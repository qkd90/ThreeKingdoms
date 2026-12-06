package main

import (
	"fmt"
	"time"
)

const (
	threeVThreeTeamSize = 3
	threeVThreeRegular  = 40 * time.Minute
	threeVThreeOvertime = 5 * time.Minute

	startThree = "start-3v3"
)

// skills.go 的胜负记录沿用这个名称。
var threeVThreeTeamNames = teamNames

// threeVThree 是本项目自定义的 3v3 规则状态。六席与其他模式一样按座位号顺时针行动，
// 两方交叉入座，这里只记录轮次和限时。
type threeVThree struct {
	Round      int
	OvertimeAt int64 `json:",omitempty"`
	TimedOut   bool  `json:",omitempty"`
}

type threeVThreeView struct {
	Round      int   `json:"round,omitempty"`
	OvertimeAt int64 `json:"overtimeAt,omitempty"`
	DeadlineAt int64 `json:"deadlineAt,omitempty"`
	TimedOut   bool  `json:"timedOut,omitempty"`
}

// threeVThreeOrder 从 start 出发沿所选方向的座位顺序，顺时针即座位号递增。
// 3v3 的群体锦囊可以选方向，濒死救援沿逆时针询问。
func threeVThreeOrder(start int, reverse bool) [seatLimit]int {
	var order [seatLimit]int
	step := 1
	if reverse {
		step = -1
	}
	for i := range order {
		order[i] = ((start+i*step)%seatLimit + seatLimit) % seatLimit
	}
	return order
}

// maybeStartThreeVThree 六席都锁定武将后开战并启动计时，由一号位先出。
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
	g.record("六席选定武将，开始 40 分钟计时")
	g.startGame()
	return true
}

func (g *room) threeVThreeExpired(now time.Time) bool {
	return g.Phase == playing && g.DebugPausedAt == 0 && g.ThreeVThree != nil && g.ThreeVThree.OvertimeAt != 0 &&
		now.UnixMilli() >= g.ThreeVThree.OvertimeAt+threeVThreeOvertime.Milliseconds()
}

// finishThreeVThreeOnTime 按存活人数、再按损失体力裁定胜负。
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
		g.finish(g.teamSeat(0), g.teamSeat(1))
	case survivors[0] < survivors[1] || survivors[0] == survivors[1] && lost[0] > lost[1]:
		g.finish(g.teamSeat(1), g.teamSeat(0))
	default:
		g.finish(-1, -1)
	}
}

func (g *room) threeVThreeView() *threeVThreeView {
	m := g.ThreeVThree
	v := &threeVThreeView{Round: m.Round, OvertimeAt: m.OvertimeAt, TimedOut: m.TimedOut}
	if m.OvertimeAt > 0 {
		v.DeadlineAt = m.OvertimeAt + threeVThreeOvertime.Milliseconds()
	}
	return v
}
