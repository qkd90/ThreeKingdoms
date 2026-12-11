package server

import (
	"encoding/json"
	"slices"
)

func aiHiddenCards(count int) []card {
	cards := make([]card, count)
	for i := range cards {
		cards[i].ID = -(i + 1)
	}
	return cards
}

// aiDecisionRoom 是电脑决策专用的脱敏副本，apply 仍由原房间执行。
func (g *room) aiDecisionRoom(seat int) *room {
	data, err := json.Marshal(g)
	if err != nil {
		panic(err)
	}
	var view room
	if err := json.Unmarshal(data, &view); err != nil {
		panic(err)
	}
	view.aiOrigin = g
	view.aiKnowledge = g.aiKnowledge
	view.PrivateLog = slices.DeleteFunc(view.PrivateLog, func(entry privateLogEntry) bool { return entry.Seat != seat })
	for i := range view.Players {
		if view.KingdomWar != nil && i != seat {
			view.Choices[i] = nil
			view.Players[i].PrelightSkills = nil
			if !view.Players[i].MainRevealed {
				view.Players[i].Role, view.Players[i].Skin = "", ""
			}
			if !view.Players[i].SubRevealed {
				view.Players[i].SubRole = ""
			}
		}
		// 攻心已经明确展示了目标手牌，其余席位只保留张数。
		if i == seat || g.PendingKind == "gongxin" && g.PendingAim == i {
			continue
		}
		view.Players[i].Hand = aiHiddenCards(len(view.Players[i].Hand))
	}
	view.Deck = aiHiddenCards(len(view.Deck))
	if view.PendingCard != nil && !view.PendingNullJudge {
		// 蛊惑等未公开的实体牌只保留存在性，不能泄露牌面。
		view.PendingCard = &card{ID: -1}
	}
	return &view
}

func (g *room) noteAIUsedSkill(seat int, id string) {
	for _, current := range []*room{g, g.aiOrigin} {
		if current == nil {
			continue
		}
		p := &current.Players[seat]
		if !slices.Contains(p.UsedSkills, id) {
			p.UsedSkills = append(p.UsedSkills, id)
		}
	}
}
