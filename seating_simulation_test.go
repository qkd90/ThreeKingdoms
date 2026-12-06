package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
)

// seatRulePool 选用标准包武将，精确核对行动顺序：标准包没有额外回合，也没有跳过整个回合的技能，
// 因此每次交接都应轮到下一名存活角色，即沿逆时针（行动顺序）按座位号递增。
var seatRulePool = func() []string {
	var pool []string
	for _, role := range roles {
		if role.Pack == "standard" && role.ID != hulaoBossRole {
			pool = append(pool, role.ID)
		}
	}
	slices.Sort(pool)
	return pool
}()

// seatingSimLobby 按各模式正式的等待房间布局入座，真人和电脑的名互不重复。
func seatingSimLobby(mode string) *room {
	g := &room{Version: roomVersion, Phase: waiting, Solo: mode == "solo", TwoVTwo: mode == "team", OwnerID: 1}
	if mode == "3v3" {
		g.ThreeVThree = &threeVThree{}
	} else if mode == "hulao" {
		g.resetHulaoLobby()
	}
	for seat := range g.seatCount() {
		if g.Hulao != nil && seat == hulaoBossSeat {
			continue
		}
		id := int64(seat + 1)
		if mode == "solo" && seat == 1 || mode == "team" && seat >= 2 || (mode == "3v3" || mode == "hulao") && seat%2 == 1 {
			id = computerID
		}
		g.Players[seat] = player{ID: id, Name: fmt.Sprintf("成员%d", seat+1)}
	}
	return g
}

// seatRuleProblem 核对牌局自开局起的座位规则，返回第一处不符合规则的地方。
func seatRuleProblem(g *room, lobby map[string]int) string {
	if g.Hulao == nil {
		if g.Dice[0] < 1 || g.Dice[0] > 6 || g.Dice[1] < 1 || g.Dice[1] > 6 || g.Dice[0] == g.Dice[1] ||
			g.Dice[g.First] < g.Dice[1-g.First] {
			return fmt.Sprintf("掷骰 %v 与先手方 %d 不符", g.Dice, g.First)
		}
	} else if g.Dice != [2]int{} {
		return "虎牢关不应掷骰"
	}
	seen := map[string]bool{}
	for seat := range g.seatCount() {
		p := g.Players[seat]
		if p.ID == 0 || seen[p.Name] {
			return fmt.Sprintf("%d 号位无人或成员重复", seat+1)
		}
		seen[p.Name] = true
		team, known := lobby[p.Name]
		if !known {
			return fmt.Sprintf("出现了等待房间里没有的成员 %s", p.Name)
		}
		// 两方沿座位环交叉：先手方坐单号位，另一方坐双号位，各成员保持原来的阵营。
		if g.Hulao == nil {
			team = seatTeam(seat, g.First)
		}
		if g.teamIndex(seat) != team || g.Hulao == nil && lobby[p.Name] != team {
			return fmt.Sprintf("%s 原属 %d 方，坐在 %d 号位，现属 %d 方", p.Name, lobby[p.Name], seat+1, g.teamIndex(seat))
		}
	}
	if g.Hulao != nil && !g.isComputer(hulaoBossSeat) {
		return "吕布应固定在末席"
	}
	// 基础距离沿存活座位取较短一侧，两个方向计算的结果应一致。
	n := g.seatCount()
	for a := range n {
		for b := range a {
			if !g.alive(a) || !g.alive(b) || g.Hulao != nil && (a == hulaoBossSeat || b == hulaoBossSeat) {
				continue
			}
			shortest := n
			for _, step := range []int{1, -1} {
				steps := 1
				for s := (a + step + n) % n; s != b; s = (s + step + n) % n {
					if g.alive(s) {
						steps++
					}
				}
				shortest = min(shortest, steps)
			}
			if d := g.ringDistance(a, b); d != shortest || d != g.ringDistance(b, a) {
				return fmt.Sprintf("%d 号位到 %d 号位的基础距离为 %d，按存活座位应为 %d", a+1, b+1, d, shortest)
			}
		}
	}
	return ""
}

// simTurn 记录行动前的回合，用于核对回合结束后的交接。
type simTurn struct {
	seat, number, stage, nextAlly int
}

// expectedTurn 给出上一行动席位结束回合后，按规则应轮到的席位。
func expectedTurn(g *room, mode string, before simTurn) int {
	if mode == "hulao" && before.stage == 1 {
		// 守关阶段每名联军行动后轮到吕布，吕布之后是下一名存活的联军。
		if before.seat == hulaoBossSeat {
			for offset := range hulaoBossSeat {
				if candidate := (before.nextAlly + offset) % hulaoBossSeat; g.alive(candidate) {
					return candidate
				}
			}
		}
		return hulaoBossSeat
	}
	return g.nextAliveSeat(before.seat)
}

// areaProblem 核对群体锦囊的结算方向。结算和出牌一样沿逆时针即座位号递增：五谷丰登和 3v3 的群体锦囊
// 从出牌者所在席位起算，3v3 另可选顺时针；其余模式的南蛮入侵、万箭齐发和桃园结义从一号位起算。
func areaProblem(g *room, event combatEvent, mode string) string {
	switch event.Card {
	case "savage_assault", "archery_attack", "god_salvation", "amazing_grace":
	default:
		return ""
	}
	n := g.seatCount()
	start := 0
	if event.Card == "amazing_grace" || mode == "3v3" {
		start = event.Source
	}
	// 沿该方向走过一圈，留下事件里出现的席位，顺序应与事件完全一致。
	keep := func(step int) []int {
		var kept []int
		for offset := range n {
			if seat := ((start+step*offset)%n + n) % n; slices.Contains(event.Targets, seat) {
				kept = append(kept, seat)
			}
		}
		return kept
	}
	if slices.Equal(keep(1), event.Targets) || mode == "3v3" && event.Card != "amazing_grace" && slices.Equal(keep(-1), event.Targets) {
		return ""
	}
	return fmt.Sprintf("%d 号位使用「%s」的结算顺序为 %v", event.Source+1, event.Card, event.Targets)
}

// simOutcome 是一局模拟的结果。FirstWon 为 1 表示先手方获胜，0 表示落败，-1 表示平局或未能打完。
type simOutcome struct {
	FirstWon  int
	AreaCards int    // 已核对结算方向的群体锦囊次数
	Problem   string // 未能打完的原因
	Violation bool   // 原因是否违反座位规则；其余中断与座位无关，单独列出
}

// simulateSeatingGame 从等待房间开局打完一局，逐步核对座位和行动顺序。
func simulateSeatingGame(mode string, trial, difficulty int) (out simOutcome) {
	fail := func(violation bool, format string, args ...any) simOutcome {
		return simOutcome{FirstWon: -1, Problem: fmt.Sprintf(format, args...), Violation: violation}
	}
	defer func() {
		if p := recover(); p != nil {
			out = fail(false, "模拟出现 panic: %v", p)
		}
	}()
	g := seatingSimLobby(mode)
	lobby := map[string]int{}
	for seat := range g.seatCount() {
		if p := g.Players[seat]; p.ID != 0 {
			lobby[p.Name] = g.lobbyTeam(seat)
		}
	}
	if err := g.apply(0, move{Action: startRoomAction}); err != nil {
		return fail(false, "无法开始选将: %v", err)
	}
	if problem := seatRuleProblem(g, lobby); problem != "" {
		return fail(true, "开局分座违规: %s", problem)
	}
	for seat := range g.seatCount() {
		if g.Hulao != nil && seat == hulaoBossSeat {
			continue
		}
		id := seatRulePool[(trial*7+seat*11)%len(seatRulePool)]
		g.Choices[seat] = []string{id}
		if err := g.apply(seat, move{Action: "choose", Role: id}); err != nil {
			return fail(false, "选将失败: %v", err)
		}
	}
	if g.Phase != playing {
		return fail(false, "选将后没有开战: %s", g.Phase)
	}
	// 所有模式都由一号位开始第一个回合。
	if g.Turn != 0 || g.TurnNumber != 1 {
		return fail(true, "首个回合在 %d 号位，应在一号位", g.Turn+1)
	}
	if problem := seatRuleProblem(g, lobby); problem != "" {
		return fail(true, "开战后违规: %s", problem)
	}
	first, wraps, areaCards := g.First, 0, 0
	for steps := 0; steps < 9000; steps++ {
		if g.Phase == finished {
			switch {
			case g.Winner < 0:
				return simOutcome{FirstWon: -1, AreaCards: areaCards}
			case g.teamIndex(g.Winner) == first:
				return simOutcome{FirstWon: 1, AreaCards: areaCards}
			default:
				return simOutcome{AreaCards: areaCards}
			}
		}
		if problem := seatRuleProblem(g, lobby); problem != "" {
			return fail(true, "第 %d 步违规: %s", steps, problem)
		}
		if steps > 0 && steps%47 == 0 {
			// 保存再读回不应改变座位、阵营和正在进行的回合。
			saved, err := json.Marshal(g)
			if err != nil {
				return fail(false, "牌局不能保存: %v", err)
			}
			turn, number := g.Turn, g.TurnNumber
			*g = room{}
			if err := json.Unmarshal(saved, g); err != nil {
				return fail(false, "牌局不能读回: %v", err)
			}
			normalizeRoom(g)
			if g.Turn != turn || g.TurnNumber != number {
				return fail(true, "读回后行动席位改变")
			}
			if problem := seatRuleProblem(g, lobby); problem != "" {
				return fail(true, "读回后违规: %s", problem)
			}
		}
		before := simTurn{seat: g.Turn, number: g.TurnNumber}
		if g.Hulao != nil {
			before.stage, before.nextAlly = g.Hulao.Stage, g.Hulao.NextAlly
		}
		seat := g.Turn
		if g.Pending {
			seat = g.PendingTarget
		}
		if !g.alive(seat) {
			return fail(true, "第 %d 步等待已阵亡的 %d 号位行动", steps, seat+1)
		}
		// 只看这一步新产生的牌桌事件，核对群体锦囊的结算方向。
		g.CombatEvents = nil
		if err := g.stepAI(seat, difficulty); err != nil {
			return fail(false, "电脑动作被拒绝: %v", err)
		}
		for _, event := range g.CombatEvents {
			if event.Type != "area" {
				continue
			}
			if problem := areaProblem(g, event, mode); problem != "" {
				return fail(true, "第 %d 步结算方向违规: %s，应沿逆时针", steps, problem)
			}
			areaCards++
		}
		if g.TurnNumber == before.number || g.Phase != playing {
			continue
		}
		if mode == "hulao" && before.stage == 1 && g.Hulao.Stage == 2 {
			// 进入决战时结束原回合，由转阶段条件决定先行动的一方。
			continue
		}
		if want := expectedTurn(g, mode, before); g.Turn != want {
			return fail(true, "第 %d 步行动顺序违规: %d 号位之后轮到 %d 号位，应轮到 %d 号位（第 %d 回合，日志 %v）",
				steps, before.seat+1, g.Turn+1, want+1, g.TurnNumber, g.Log[max(0, len(g.Log)-5):])
		}
		if mode == "3v3" {
			if g.Turn <= before.seat {
				wraps++
			}
			if g.ThreeVThree.Round != 1+wraps {
				return fail(true, "轮次违规: 第 %d 轮，按回到一号位的次数应为第 %d 轮", g.ThreeVThree.Round, 1+wraps)
			}
		}
	}
	return fail(false, "对局超过模拟步数仍未结束")
}

// TestSeatingRuleSimulation 每个模式按正式开局流程打若干净局，核对掷骰、交叉入座、
// 一号位先出、沿逆时针（座位号递增）交接、群体锦囊的结算方向和距离规则。
// 与座位无关的对局中断单独列出，不计为规则违规。
func TestSeatingRuleSimulation(t *testing.T) {
	if testing.Short() {
		t.Skip("座位与行动顺序的全局模拟")
	}
	const games = 60
	for _, mode := range []string{"solo", "friend", "team", "3v3", "hulao"} {
		t.Run(mode, func(t *testing.T) {
			var violations, interrupted [][2]string
			var dice, result [3]int
			areaCards := 0
			for trial := range games {
				outcome := simulateSeatingGame(mode, trial, aiStandard+trial%3)
				if outcome.Problem != "" {
					entry := [2]string{fmt.Sprint(trial), outcome.Problem}
					if outcome.Violation {
						violations = append(violations, entry)
					} else {
						interrupted = append(interrupted, entry)
					}
					continue
				}
				result[outcome.FirstWon+1]++
				areaCards += outcome.AreaCards
			}
			// 另外重复开局，统计掷骰让哪一方先出。
			for range 400 {
				g := seatingSimLobby(mode)
				if err := g.apply(0, move{Action: startRoomAction}); err != nil {
					t.Fatal(err)
				}
				dice[g.First]++
			}
			for _, v := range violations {
				t.Errorf("%s 第 %s 局违反座位规则: %s", mode, v[0], v[1])
			}
			for _, v := range interrupted {
				t.Logf("%s 第 %s 局未能打完（与座位规则无关）: %s", mode, v[0], v[1])
			}
			// result 的下标是 FirstWon+1：0 平局、1 先手方落败、2 先手方获胜。
			t.Logf("%s：打完 %d/%d 局，规则违规 %d 处，核对群体锦囊结算 %d 次；先手方胜 %d、负 %d、平 %d；重复开局 400 次，暖方先出 %d 次、冷方先出 %d 次",
				mode, result[0]+result[1]+result[2], games, len(violations), areaCards, result[2], result[1], result[0], dice[0], dice[1])
		})
	}
}
