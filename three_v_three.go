package main

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"time"
)

const (
	threeVThreeTeamSize = 3
	threeVThreeDraft    = 23
	threeVThreeRegular  = 40 * time.Minute
	threeVThreeOvertime = 5 * time.Minute

	startThree = "start-3v3"
	draftOrder = "draft-order"
	draftPick  = "draft-pick"
	deployTeam = "deploy"
	openBattle = "opening"
	teamTurn   = "team-turn"
)

// 席位编号按阵营分组，牌桌方向按顺时针的环形座次计算。
var threeVThreeSeats = [seatLimit]int{0, 1, 4, 3, 5, 2}
var threeVThreePickOrder = [...]int{0, 1, 1, 0, 0, 1, 1, 0, 0, 1, 1, 0}
var threeVThreeTeamNames = [...]string{"暖方", "冷方"}

type threeVThree struct {
	Stage       string      `json:",omitempty"`
	Pool        []string    `json:",omitempty"`
	Picks       [2][]string `json:",omitempty"`
	Lineups     [2][]string `json:",omitempty"`
	DraftFirst  int         `json:",omitempty"`
	Round       int         `json:",omitempty"`
	RoundFirst  int         `json:",omitempty"`
	RegularSeat int         `json:",omitempty"`
	Acted       [seatLimit]bool
	OvertimeAt  int64 `json:",omitempty"`
	TimedOut    bool  `json:",omitempty"`
}

type threeVThreeView struct {
	Stage        string         `json:"stage,omitempty"`
	DecisionSeat int            `json:"decisionSeat"`
	Pool         []string       `json:"pool,omitempty"`
	Picks        [2][]string    `json:"picks"`
	Ready        [2]bool        `json:"ready"`
	SeatOrder    [seatLimit]int `json:"seatOrder"`
	TurnChoices  []int          `json:"turnChoices,omitempty"`
	Round        int            `json:"round,omitempty"`
	OvertimeAt   int64          `json:"overtimeAt,omitempty"`
	DeadlineAt   int64          `json:"deadlineAt,omitempty"`
	TimedOut     bool           `json:"timedOut,omitempty"`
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

func (m *threeVThree) decisionSeat() int {
	switch m.Stage {
	case draftOrder:
		return 0
	case draftPick:
		pick := len(m.Picks[0]) + len(m.Picks[1])
		return (m.DraftFirst ^ threeVThreePickOrder[pick]) * threeVThreeTeamSize
	case openBattle:
		return threeVThreeTeamSize
	}
	return -1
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
	pool := g.availableHeroes()
	if len(pool) < len(threeVThreePickOrder) {
		return requestError{http.StatusConflict, fmt.Sprintf("3v3 选将至少需要启用 %d 名武将", len(threeVThreePickOrder))}
	}
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })

	g.OwnerID = g.ownerID()
	for _, base := range []int{0, threeVThreeTeamSize} {
		rand.Shuffle(threeVThreeTeamSize, func(i, j int) {
			g.Players[base+i], g.Players[base+j] = g.Players[base+j], g.Players[base+i]
		})
	}
	g.Phase = choosing
	g.ThreeVThree = &threeVThree{Stage: draftOrder, Pool: slices.Clone(pool[:min(threeVThreeDraft, len(pool))])}
	g.record("双方已分配主帅和前锋，请暖方主帅决定选将先后")
	return nil
}

func (g *room) refreshThreeVThreePool() {
	m := g.ThreeVThree
	if m.Stage != draftOrder && m.Stage != draftPick {
		return
	}
	m.Pool = slices.DeleteFunc(m.Pool, func(id string) bool { return slices.Contains(g.DisabledHeroes, id) })
	missing := threeVThreeDraft - len(m.Picks[0]) - len(m.Picks[1]) - len(m.Pool)
	if missing <= 0 {
		return
	}
	additional := slices.DeleteFunc(g.availableHeroes(), func(id string) bool {
		return slices.Contains(m.Pool, id) || slices.Contains(m.Picks[0], id) || slices.Contains(m.Picks[1], id)
	})
	rand.Shuffle(len(additional), func(i, j int) { additional[i], additional[j] = additional[j], additional[i] })
	m.Pool = append(m.Pool, additional[:min(missing, len(additional))]...)
}

func (g *room) applyThreeVThreeChoice(seat int, action move) error {
	m := g.ThreeVThree
	if m == nil || g.Phase != choosing || action.Action != m.Stage {
		return requestError{http.StatusConflict, "当前无法进行该选将操作"}
	}
	if (m.Stage == deployTeam && seat%threeVThreeTeamSize != 0) || (m.Stage != deployTeam && m.decisionSeat() != seat) {
		return requestError{http.StatusConflict, "这项操作由指定的主帅完成"}
	}
	team := g.teamIndex(seat)
	switch m.Stage {
	case draftOrder, openBattle:
		first := action.Target
		if first != 0 && first != threeVThreeTeamSize {
			return requestError{http.StatusBadRequest, "请选择暖方或冷方主帅"}
		}
		firstTeam := g.teamIndex(first)
		if m.Stage == draftOrder {
			if len(m.Pool) == 0 {
				return requestError{http.StatusConflict, "暂无可选武将，等待管理员启用武将"}
			}
			m.DraftFirst, m.Stage = firstTeam, draftPick
			g.record(threeVThreeTeamNames[firstTeam] + "先选将")
			return nil
		}
		for team, lineup := range m.Lineups {
			for offset, id := range lineup {
				i := team*threeVThreeTeamSize + offset
				role := roleByID(id)
				p := &g.Players[i]
				p.Role, p.MaxHP = role.ID, role.HP
				if offset == 0 {
					p.MaxHP++
				}
				p.HP = p.MaxHP
				if g.hasSkill(i, "huashen") {
					g.addIncarnations(i, 2)
				}
			}
		}
		*m = threeVThree{Round: 1, RoundFirst: firstTeam, RegularSeat: first,
			OvertimeAt: time.Now().Add(threeVThreeRegular).UnixMilli()}
		m.Acted[first] = true
		g.record(threeVThreeTeamNames[firstTeam] + "主帅先行动")
		g.startGame(first)
	case draftPick:
		if slices.Contains(g.DisabledHeroes, action.Role) {
			return requestError{http.StatusConflict, "该武将已停用，请重新选择"}
		}
		index := slices.Index(m.Pool, action.Role)
		if index < 0 {
			return requestError{http.StatusBadRequest, "请选择尚未被选中的候选武将"}
		}
		m.Pool = slices.Delete(m.Pool, index, index+1)
		m.Picks[team] = append(m.Picks[team], action.Role)
		g.record(threeVThreeTeamNames[team] + "选中 " + roleByID(action.Role).Name)
		if len(m.Picks[0])+len(m.Picks[1]) == len(threeVThreePickOrder) {
			m.Stage, m.Pool = deployTeam, nil
			g.record("选将结束，双方主帅为己方席位布阵")
		}
	case deployTeam:
		if len(m.Lineups[team]) != 0 {
			return requestError{http.StatusConflict, "本方阵容已锁定"}
		}
		if len(action.Roles) != threeVThreeTeamSize {
			return requestError{http.StatusBadRequest, "请为主帅和两名前锋各指定一名武将"}
		}
		for i, id := range action.Roles {
			if !slices.Contains(m.Picks[team], id) || slices.Contains(action.Roles[:i], id) {
				return requestError{http.StatusBadRequest, "请从本方选中的武将中选出三名不同的武将"}
			}
		}
		m.Lineups[team] = slices.Clone(action.Roles)
		g.record(threeVThreeTeamNames[team] + "已锁定阵容")
		if len(m.Lineups[0]) > 0 && len(m.Lineups[1]) > 0 {
			m.Stage = openBattle
			g.record("双方阵容已公布，请冷方主帅决定首回合由哪方主帅行动")
		}
	}
	return nil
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
func (g *room) nextThreeVThreeTurn() int {
	m := g.ThreeVThree
	team := g.teamIndex(m.RegularSeat)
	remaining := g.threeVThreeAvailable(team)
	if m.RegularSeat%threeVThreeTeamSize != 0 {
		for _, seat := range remaining {
			if seat%threeVThreeTeamSize != 0 {
				m.RegularSeat, m.Acted[seat] = seat, true
				return seat
			}
		}
	}
	nextTeam := 1 - team
	choices := g.threeVThreeAvailable(nextTeam)
	if len(choices) == 0 {
		nextTeam, choices = team, remaining
	}
	if len(choices) == 0 {
		if m.OvertimeAt != 0 && time.Now().UnixMilli() >= m.OvertimeAt {
			g.finishThreeVThreeOnTime()
			return -1
		}
		m.Round++
		m.RoundFirst = 1 - m.RoundFirst
		m.Acted = [seatLimit]bool{}
		nextTeam = m.RoundFirst
		choices = g.threeVThreeAvailable(nextTeam)
		g.record(fmt.Sprintf("第 %d 轮，%s先行动", m.Round, threeVThreeTeamNames[nextTeam]))
	}
	if len(choices) == 1 {
		seat := choices[0]
		m.RegularSeat, m.Acted[seat] = seat, true
		return seat
	}
	g.clearPending()
	g.AwaitingDraw, g.ResumeNextTurn = false, false
	captain := nextTeam * threeVThreeTeamSize
	g.setPending(pendingState{Kind: teamTurn, Source: captain, Target: captain, Aim: captain})
	return -1
}

func (g *room) threeVThreeExpired(now time.Time) bool {
	return g.Phase == playing && g.ThreeVThree != nil && g.ThreeVThree.OvertimeAt != 0 &&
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

func (g *room) threeVThreeView(seat int) *threeVThreeView {
	m := g.ThreeVThree
	v := &threeVThreeView{Stage: m.Stage, DecisionSeat: m.decisionSeat(), Pool: m.Pool, Picks: m.Picks,
		SeatOrder: threeVThreeSeats, Round: m.Round, OvertimeAt: m.OvertimeAt, TimedOut: m.TimedOut}
	if m.OvertimeAt > 0 {
		v.DeadlineAt = m.OvertimeAt + threeVThreeOvertime.Milliseconds()
	}
	for team, lineup := range m.Lineups {
		v.Ready[team] = len(lineup) != 0
	}
	if g.Pending && g.PendingKind == teamTurn {
		v.DecisionSeat = g.PendingTarget
		if v.DecisionSeat == seat {
			v.TurnChoices = g.threeVThreeAvailable(g.teamIndex(seat))
		}
	}
	return v
}
