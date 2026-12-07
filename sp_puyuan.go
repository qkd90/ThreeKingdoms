package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

const forgeCardIDBase = 10000

var forgeCategories = []struct {
	id, name string
	pool     []string
}{
	{typeWeapon, "武器", []string{"crossbow", "qinggang_sword", "guding_blade", "blade", "fan", "kylin_bow"}},
	{typeArmor, "防具", []string{"eight_diagram", "renwang_shield", "vine", "silver_lion"}},
	{"mount", "坐骑或宝物", []string{"forge_seal", "forge_case", "forge_writ"}},
}

func init() {
	registerPackSkills(map[string]skillInfo{
		"shengong": {ID: "shengong", Name: "神工", Text: "出牌阶段每类限一次，弃一张武器、防具或坐骑及宝物。各角色可助力或妨害，按牌堆亮牌点数给出一至三件候选装备。选一件置入一名角色对应装备区。锻造品进入弃牌堆时销毁，你在该回合结束时摸一张牌。"},
		"qisi":     {ID: "qisi", Name: "奇思", Text: "开局直接装备两张不同类别的普通装备。摸牌阶段可少摸一张，改为从牌堆或弃牌堆取得一张指定类别的普通装备。"},
	})
	packRole{role: general("puyuan", "蒲元", packSP, "shu", "male", 4, "shengong", "qisi"), mediaPending: true}.register()
	packOnGameStart(func(g *room) {
		for _, seat := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "qisi") }) {
			placed := 0
			g.announceSkill(seat, "qisi")
			for _, index := range rand.Perm(len(forgeCategories)) {
				category := forgeCategories[index].id
				if picked := g.findCardsInPiles(1, func(c card) bool { return forgeMaterial(c, category) && c.ForgedBy == 0 }); len(picked) > 0 {
					g.equipCard(seat, picked[0])
					g.recordCombat(combatEvent{Source: seat, Target: seat, Card: picked[0].Kind, Skill: "qisi"}, picked[0])
					placed++
				}
				if placed == 2 {
					break
				}
			}
		}
	})
	registerPackSkill("qisi", packSkill{
		Draw: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "qisi") || g.DrawCount < 1 || packTurnMark(g, seat, "qisi-draw") {
				return nil
			}
			var actions []skillAction
			for _, category := range []struct{ id, name string }{{typeWeapon, "武器"}, {typeArmor, "防具"}, {"mount-only", "坐骑"}, {typeTreasure, "宝物"}} {
				matches := func(c card) bool { return forgeMaterial(c, category.id) && c.ForgedBy == 0 }
				if slices.ContainsFunc(g.Deck, matches) || slices.ContainsFunc(g.Discard, matches) {
					a := actionFor("qisi", category.id, 0, "")
					a.Name = "奇思 · " + category.name
					actions = append(actions, a)
				}
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, _ []int) error {
			packMarkTurn(g, seat, "qisi-draw")
			g.DrawCount--
			g.receiveCards(seat, g.findCardsInPiles(1, func(c card) bool { return forgeMaterial(c, m.Choice) && c.ForgedBy == 0 })...)
			g.normalDraw(seat)
			return nil
		},
		Score: func(g *room, t aiTactics, a skillAction, _ []card, _ *move) (float64, bool) {
			p := &g.Players[t.seat]
			return 3, a.Choice == typeWeapon && p.Weapon == nil || a.Choice == typeArmor && p.Armor == nil ||
				a.Choice == "mount-only" && p.HorsePlus == nil && p.HorseMinus == nil
		},
	})
	registerPackSkill("shengong", packSkill{
		Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "shengong") {
				return nil
			}
			var actions []skillAction
			for _, category := range forgeCategories {
				if p.Counters["shengong-"+category.id] == g.PhaseNumber+1 {
					continue
				}
				allowed := skillCardIDs(p.handAndGear(), func(c card) bool { return forgeMaterial(c, category.id) })
				if len(allowed) > 0 {
					a := actionFor("shengong", category.id, 1, "")
					a.Name, a.Equipment, a.AllowedCards = "神工 · "+category.name, true, allowed
					actions = append(actions, a)
				}
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, _ []int) error {
			g.Players[seat].mark("shengong-"+m.Choice, g.PhaseNumber+1)
			g.ForgeVotes = [seatLimit]int{}
			g.ForgeVotes[seat] = 1
			var asks []promptSpec
			for offset := 1; offset < g.seatCount(); offset++ {
				i := (seat + offset) % g.seatCount()
				if g.alive(i) {
					asks = append(asks, promptSpec{Key: "shengong-vote", Name: "神工", Text: "选择助力、妨害或旁观，投票完成后统一亮牌",
						Seat: i, Source: seat, Options: []string{"助力", "妨害", "旁观"}})
				}
			}
			asks = append(asks, promptSpec{Key: "shengong-result", Tag: m.Choice, Seat: seat, Source: seat, Automatic: true})
			g.startPromptChain(asks)
			return nil
		},
		Score: func(g *room, t aiTactics, a skillAction, cards []card, _ *move) (float64, bool) {
			p := &g.Players[t.seat]
			chosen := cards[0]
			return 3.4, a.Choice == "mount" || slices.Contains(p.Hand, chosen) && p.hasEquip(chosen.Kind)
		},
	})
	registerPrompt("shengong-vote", promptHandler{Resolve: func(g *room, a promptAnswer) {
		switch a.Option {
		case "助力":
			g.ForgeVotes[a.Seat] = 1
		case "妨害":
			g.ForgeVotes[a.Seat] = -1
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		option := "妨害"
		if g.sameTeam(s.Seat, s.Source) {
			option = "助力"
		}
		return promptAnswer{Option: option}.base(s), true
	}})
	registerPrompt("shengong-result", promptHandler{Resolve: func(g *room, a promptAnswer) {
		votes := g.ForgeVotes
		g.ForgeVotes = [seatLimit]int{}
		if a.Declined {
			return
		}
		assistance, opposition, opposed := 0, 0, false
		var revealed []card
		for offset := range g.seatCount() {
			seat := (a.Seat + offset) % g.seatCount()
			vote := votes[seat]
			if vote == 0 || !g.alive(seat) {
				continue
			}
			opposed = opposed || vote < 0
			if c, ok := g.takeTop(); ok {
				revealed = append(revealed, c)
				if vote > 0 {
					assistance += c.rank()
				} else {
					opposition += c.rank()
				}
				g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: a.Seat, Skill: "shengong"}, c)
			}
		}
		g.discardPublic(revealed...)
		count := 3
		if opposed {
			count = 2
			if opposition > assistance {
				count = 1
			}
		}
		for _, category := range forgeCategories {
			if a.Tag != category.id {
				continue
			}
			var options []string
			for _, i := range rand.Perm(len(category.pool))[:min(count, len(category.pool))] {
				options = append(options, cardByID(category.pool[i]).Name)
			}
			g.record(fmt.Sprintf("「神工」助力 %d，妨害 %d，候选 %d 件", assistance, opposition, len(options)))
			g.askPrompt(promptSpec{Key: "shengong-equip", Name: "神工", Tag: a.Tag, Text: "选择装备及接收角色，同类装备会被替换",
				Seat: a.Seat, Source: a.Seat, Options: options, Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1})
			return
		}
	}})
	registerPrompt("shengong-equip", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		for _, info := range cards {
			if info.Name != a.Option || !isEquipKind(info.ID) {
				continue
			}
			g.ForgeSerial++
			c := card{ID: forgeCardIDBase + g.ForgeSerial, Kind: info.ID, Suit: diamond, Rank: 1, ForgedBy: a.Seat + 1}
			if g.ForgedCards == nil {
				g.ForgedCards = make(map[int]card)
			}
			g.ForgedCards[c.ID] = c
			g.equipCard(a.Targets[0], c)
			g.recordCombat(combatEvent{Source: a.Seat, Target: a.Targets[0], Card: c.Kind, Skill: "shengong"}, c)
			return
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		answer := promptAnswer{}.base(s)
		best := -10.0
		for _, target := range g.aiSupplyTargets(s.Seat, s.Eligible) {
			p := &g.Players[target]
			for _, info := range cards {
				if !slices.Contains(s.Options, info.Name) {
					continue
				}
				slot := p.slot(info.ID)
				if slot == nil {
					continue
				}
				score := g.aiCardNeed(target)
				if *slot == nil {
					score += 3
				} else if (*slot).Kind == "forge_case" && info.ID != "forge_case" {
					score -= 4
				}
				if info.ID == "forge_case" && !p.FaceDown && !p.hasDelayed("supply_shortage") {
					score += 2
				}
				if info.Type == typeArmor && p.HP <= 2 {
					score++
				}
				if score > best {
					best, answer.Option, answer.Targets = score, info.Name, []int{target}
				}
			}
		}
		return answer, len(answer.Targets) > 0
	}})
	packOn("turn-end", "shengong-draw", func(g *room, _ int) []promptSpec {
		var specs []promptSpec
		for _, seat := range g.livingTargets(func(i int) bool { return g.Players[i].Counters["shengong-draw"] > 0 }) {
			specs = append(specs, promptSpec{Key: "shengong-draw", Seat: seat, Source: seat, Automatic: true})
		}
		return specs
	})
	registerPrompt("shengong-draw", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		n := p.Counters["shengong-draw"]
		delete(p.Counters, "shengong-draw")
		if !a.Declined && n > 0 {
			g.announceSkill(a.Seat, "shengong")
			g.draw(a.Seat, n)
		}
	}})
	packOnDrawBonus(func(g *room, seat int) int {
		if c := g.Players[seat].Treasure; c != nil && c.Kind == "forge_case" {
			return 1
		}
		return 0
	})
	packOnHandLimit(func(g *room, seat int) int {
		if c := g.Players[seat].Treasure; c != nil && c.Kind == "forge_writ" {
			return 1
		}
		return 0
	})
}

func forgeMaterial(c card, category string) bool {
	switch category {
	case "mount":
		return isHorseKind(c.Kind) || cardByID(c.Kind).Type == typeTreasure
	case "mount-only":
		return isHorseKind(c.Kind)
	default:
		return cardByID(c.Kind).Type == category
	}
}
