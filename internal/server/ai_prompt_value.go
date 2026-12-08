package server

import "encoding/json"

// aiPositionScore 比较同一局面下己方与敌方的综合收益；正数表示对当前席位有利。
func aiPositionScore(g *room, seat int) float64 {
	score := 0.0
	for i := range g.seatCount() {
		p := &g.Players[i]
		if p.ID == 0 {
			continue
		}
		sign := -1.0
		if g.sameTeam(seat, i) {
			sign = 1
		}
		weight := 1.0
		if i == seat {
			weight = 1.25
		}
		score += sign * weight * (4*float64(p.HP) + 1.1*float64(len(p.Hand)) + 0.5*float64(len(p.equipment())))
		if p.Dead {
			score -= sign * 20
		}
		if p.FaceDown {
			score -= sign * 1.5
		}
		score -= sign * 1.5 * float64(len(p.Delayed))
	}
	return score
}

func (g *room) previewPromptMove(seat int, action move) (result *room, ok bool) {
	defer func() {
		if recover() != nil {
			result, ok = nil, false
		}
	}()
	data, err := json.Marshal(g)
	if err != nil {
		return nil, false
	}
	var preview room
	if err := json.Unmarshal(data, &preview); err != nil {
		return nil, false
	}
	if err := preview.apply(seat, action); err != nil {
		return nil, false
	}
	return &preview, true
}

// aiPromptByValue 在房间副本中试答，只有对己方有正收益才发动。
func (g *room) aiPromptByValue(seat int) (move, bool) {
	spec := g.Prompt
	if spec == nil || spec.Seat != seat {
		return move{}, false
	}
	handler, ok := promptHandlers[spec.Key]
	if !ok || handler.Resolve == nil {
		return move{}, false
	}
	candidates := g.aiPromptCandidates(*spec)
	const limit = 96
	if len(candidates) > limit {
		limited := make([]promptAnswer, 0, limit)
		for i := range limit {
			limited = append(limited, candidates[i*len(candidates)/limit])
		}
		candidates = limited
	}
	baseline := aiPositionScore(g, seat)
	bestScore := -1e9
	var best move
	found := false
	for _, answer := range candidates {
		action, valid := g.promptMove(*spec, handler, answer)
		if !valid {
			continue
		}
		preview, ok := g.previewPromptMove(seat, action)
		if !ok {
			continue
		}
		score := aiPositionScore(preview, seat) - baseline
		choice := answer.Option
		if choice == "" {
			choice = "accept"
		}
		score += g.aiLearningBonus("prompt:"+spec.Key, choice)
		if !found || score > bestScore {
			best, bestScore, found = action, score, true
		}
	}
	if found && (bestScore > 0 || !spec.Skip) {
		return best, true
	}
	return move{Action: "accept"}, spec.Skip
}
