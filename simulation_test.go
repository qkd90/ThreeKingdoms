package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"
)

// 每种难度轮换整个将池，让每名可选武将都在模式的每个合法席位打完一局。
func TestFullModeSimulation(t *testing.T) {
	if testing.Short() {
		t.Skip("全量模式与武将模拟")
	}
	for _, mode := range []string{"solo", "friend", "team", "3v3", "hulao"} {
		for difficulty := aiStandard; difficulty <= aiHell; difficulty++ {
			t.Run(fmt.Sprintf("%s/AI%d", mode, difficulty), func(t *testing.T) {
				probe := simulationLobby(mode)
				pool := probe.availableHeroes()
				deck := standardDeck
				if probe.ThreeVThree != nil {
					deck = slices.DeleteFunc(slices.Clone(deck), func(entry deckEntry) bool { return entry.kind == "lightning" })
				}
				steps, completed := 0, 0
				var wins [3]int
				failures := map[string]int{}
				examples := map[string]string{}
				for trial := range pool {
					g := simulationLobby(mode)
					used, reason, detail := simulateMatch(g, pool, deck, trial, difficulty)
					steps += used
					if reason != "" {
						failures[reason]++
						if examples[reason] == "" {
							lineup := make([]string, g.seatCount())
							for seat := range lineup {
								lineup[seat] = g.Players[seat].Role
							}
							examples[reason] = fmt.Sprintf("第 %d 步，席位 %v，%s，日志 %v", used, lineup, detail, g.Log[max(0, len(g.Log)-7):])
						}
						continue
					}
					completed++
					if g.Winner < 0 {
						wins[2]++
					} else {
						wins[g.teamIndex(g.Winner)]++
					}
				}
				for reason, count := range failures {
					t.Errorf("%s (%d 局): %s", reason, count, examples[reason])
				}
				t.Logf("打完 %d/%d 局，%d 步，双方胜局/平局 %v", completed, len(pool), steps, wins)
			})
		}
	}
}

func simulationLobby(mode string) *room {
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
		if g.Solo && seat == 1 || g.TwoVTwo && seat >= 2 || (g.ThreeVThree != nil || g.Hulao != nil) && seat%2 == 1 {
			id = computerID
		}
		g.Players[seat] = player{ID: id, Name: fmt.Sprintf("%d 号位", seat)}
	}
	return g
}

func simulateMatch(g *room, pool []string, deck []deckEntry, trial, difficulty int) (steps int, reason, detail string) {
	defer func() {
		if err := recover(); err != nil {
			reason, detail = "模拟出现 panic", fmt.Sprintf("%v；%s", err, detail)
		}
	}()
	if g.ThreeVThree != nil {
		if err := g.apply(0, move{Action: startThree}); err != nil {
			return 0, "无法开始选将", err.Error()
		}
	} else if g.seatCount() > 2 {
		g.maybeStartChoosing()
	} else {
		g.Phase = choosing
		g.dealChoices()
	}
	if g.Phase != choosing {
		return 0, "没有进入选将阶段", g.Phase
	}
	var lineup [seatLimit]string
	for seat := range g.seatCount() {
		if g.Hulao != nil && seat == hulaoBossSeat {
			lineup[seat] = hulaoBossRole
			continue
		}
		if len(g.Choices[seat]) != 7 {
			return 0, "选将候选数错误", fmt.Sprintf("席位 %d 有 %d 名", seat, len(g.Choices[seat]))
		}
		lineup[seat] = pool[(trial+seat*(len(pool)/g.seatCount())+difficulty*11)%len(pool)]
		g.Choices[seat] = []string{lineup[seat]}
	}
	for seat := range g.seatCount() {
		if !g.isComputer(seat) {
			if err := g.apply(seat, move{Action: "choose", Role: lineup[seat]}); err != nil {
				return 0, "真人选将失败", err.Error()
			}
		}
	}
	if err := g.chooseAI(); err != nil {
		return 0, "电脑选将失败", err.Error()
	}
	if g.Phase != playing {
		return 0, "选将后没有开战", g.Phase
	}
	for seat := range g.seatCount() {
		if g.Players[seat].Role != lineup[seat] {
			return 0, "实际武将与覆盖目标不符", fmt.Sprintf("席位 %d 要求 %s", seat, lineup[seat])
		}
	}
	const stepLimit = 2400
	for steps = 0; steps < stepLimit; steps++ {
		if problem := simulationStateError(g, deck); problem != "" {
			return steps, problem, detail
		}
		if g.Phase == finished {
			return steps, "", ""
		}
		if steps > 0 && steps%31 == 0 {
			saved, err := json.Marshal(g)
			if err != nil {
				return steps, "牌局不能保存", err.Error()
			}
			*g = room{}
			if err := json.Unmarshal(saved, g); err != nil {
				return steps, "牌局不能读回", err.Error()
			}
			normalizeRoom(g)
			if problem := simulationStateError(g, deck); problem != "" {
				return steps, problem, "读回后 " + detail
			}
		}
		// 用默认每步两秒推进虚拟时间，复用正式比赛的 40 分钟与加时判定。
		if g.ThreeVThree != nil && steps >= 1200 {
			now := time.Now()
			if steps == 1200 {
				g.ThreeVThree.OvertimeAt = now.UnixMilli()
			}
			if g.threeVThreeExpired(now.Add(time.Duration(steps-1200) * 2 * time.Second)) {
				g.finishThreeVThreeOnTime()
				continue
			}
		}
		seat := g.Turn
		if g.Pending {
			seat = g.PendingTarget
		}
		wantAISeat := -1
		if g.isComputer(seat) {
			wantAISeat = seat
		}
		if g.timedAISeat() != wantAISeat {
			return steps, "行动席位定时调度错误", fmt.Sprintf("期望 %d，实际 %d", wantAISeat, g.timedAISeat())
		}
		detail = fmt.Sprintf("行动 %d/%s，回合 %d，待响应 %s (%d→%d)", seat, g.Players[seat].Role, g.TurnNumber, g.PendingKind, g.PendingSource, g.PendingAim)
		if err := g.stepAI(seat, difficulty); err != nil {
			return steps, "电脑动作被拒绝: " + err.Error(), detail
		}
	}
	detail += fmt.Sprintf("，牌堆剩 %d 张，弃牌堆 %d 张", len(g.Deck), len(g.Discard))
	for seat := range g.seatCount() {
		if g.alive(seat) {
			p := &g.Players[seat]
			detail += fmt.Sprintf("，席位 %d 有 %d 点体力、%d 张手牌、%d 点攻击范围", seat, p.HP, len(p.Hand), p.weaponRange())
		}
	}
	return steps, "对局超过模拟步数仍未结束", detail
}

func simulationStateError(g *room, deck []deckEntry) string {
	if g.Phase == finished {
		if g.Pending || len(g.PendingQueue) != 0 || g.PendingCard != nil {
			return "已结束但仍有待响应结算"
		}
		if g.Winner >= g.seatCount() || g.Winner < -1 || g.Winner == -1 && (g.ThreeVThree == nil || !g.ThreeVThree.TimedOut) {
			return "胜负结果不合法"
		}
	} else if g.Phase != playing || g.Pending && !g.alive(g.PendingTarget) || !g.Pending && !g.alive(g.Turn) {
		return "牌局无法推进到存活的行动席位"
	}
	limit := len(deck)
	var seen [109]bool
	count := 0
	validZone := func(cards []card, judgmentZone bool) bool {
		for _, c := range cards {
			if c.ID <= 0 || c.ID > limit || seen[c.ID] {
				return false
			}
			if original := deck[c.ID-1]; c.Kind != original.kind || c.Suit != original.suit || c.Rank != original.rank {
				return false
			}
			if judgmentZone && !isDelayedKind(c.delayedKind()) || !judgmentZone && c.DelayedAs != "" {
				return false
			}
			seen[c.ID] = true
			count++
		}
		return true
	}
	if !validZone(g.Deck, false) || !validZone(g.Discard, false) || !validZone(g.GracePool, false) || g.PendingCard != nil && !validZone([]card{*g.PendingCard}, false) {
		return "牌堆、弃牌堆或结算区的实体牌重复或牌面异常"
	}
	for seat := range g.seatCount() {
		p := &g.Players[seat]
		if p.HP > p.MaxHP {
			return "角色体力超过上限"
		}
		if p.Dead && (len(p.Fields) > 0 || len(p.Buqu) > 0) {
			return "阵亡后仍占用田或不屈牌"
		}
		if !validZone(p.Hand, false) || !validZone(p.equipment(), false) || !validZone(p.Delayed, true) || !validZone(p.Fields, false) || !validZone(p.Buqu, false) {
			return "手牌、装备、判定或武将牌区的实体牌重复或牌面异常"
		}
	}
	if count != limit {
		return fmt.Sprintf("实体牌数量异常：%d/%d（缺 %d）", count, limit, slices.Index(seen[1:limit+1], false)+1)
	}
	return ""
}
