package server

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

const (
	kwAwaitCard    = "await_exhausted"
	kwKnownCard    = "known_both"
	kwBefriendCard = "befriend_attacking"
	kwTripleCard   = "sanjian_blade"
	kwWuLiuCard    = "wu_liu_sword"

	kwAwaitDrawStep    = "kw-await-draw"
	kwAwaitDiscardStep = "kw-await-discard-step"
)

func kingdomWarHoldsTrickPayment(kind string) bool {
	return kind == kwAwaitCard || kind == kwKnownCard || kind == kwBefriendCard
}

// kingdomWarAwaitTargets 固定本次以逸待劳的目标与顺序。暗置的自己仍是合法目标，
// 其他角色则必须已经确定同势力；野心家通过 sameTeam 始终保持独立。
func (g *room) kingdomWarAwaitTargets(source int, played card) []int {
	self := &g.Players[source]
	var targets []int
	for offset := range g.seatCount() {
		target := (source + offset) % g.seatCount()
		if !g.alive(target) || !g.sameTeam(source, target) {
			continue
		}
		if target == source && self.Counters["caishi-self"] == g.TurnNumber+1 ||
			target != source && self.SelfOnlyTurn == g.TurnNumber+1 ||
			g.Players[target].Counters["juexiang-shield"] > 0 && g.isClub(source, played) ||
			g.isBlack(source, played) && g.hasSkill(target, "weimu") ||
			g.packTargetBlocked(source, played, target) {
			continue
		}
		targets = append(targets, target)
	}
	return targets
}

func kingdomWarAwaitMark(seed uint64) string {
	return "kw-await:" + strconv.FormatUint(seed, 10)
}

// startKingdomWarAwaiting 先逐目标进行无懈与摸牌，全部摸牌步骤结束后才依次弃牌。
// 被无懈的目标没有摸牌标记，因此后面的弃牌步骤会自动跳过。
func (g *room) startKingdomWarAwaiting(source int, targets []int) {
	g.GroupNullPasses = 0
	g.AttackSequence++
	seed := uint64(g.AttackSequence)
	damageCard := g.LastDamageCard
	var steps []pendingState
	for _, target := range targets {
		if !g.alive(target) {
			continue
		}
		steps = append(steps,
			pendingState{Kind: "trick-check", Source: source, Target: target, Aim: target, Declared: kwAwaitCard, DamageCard: damageCard},
			pendingState{Kind: kwAwaitDrawStep, Source: source, Target: target, Aim: target, Declared: kwAwaitCard,
				DamageCard: damageCard, Followup: true, AreaSeed: seed})
	}
	for _, target := range targets {
		steps = append(steps, pendingState{Kind: kwAwaitDiscardStep, Source: source, Target: target, Aim: target,
			Declared: kwAwaitCard, AreaSeed: seed})
	}
	g.PendingQueue = append(steps, g.PendingQueue...)
	g.Pending = false
	g.advancePending()
}

// advanceKingdomWarCardStep 返回 handled 表示已消费该步骤，stop 表示需要等待新的响应或对局已结束。
func (g *room) advanceKingdomWarCardStep(next pendingState) (handled, stop bool) {
	switch next.Kind {
	case kwAwaitDrawStep:
		g.Pending = false
		if g.alive(next.Target) {
			g.Players[next.Target].mark(kingdomWarAwaitMark(next.AreaSeed), 1)
			g.draw(next.Target, 2)
		}
		return true, g.Pending || g.Phase != playing
	case kwAwaitDiscardStep:
		g.Pending = false
		if !g.alive(next.Target) {
			return true, false
		}
		p := &g.Players[next.Target]
		key := kingdomWarAwaitMark(next.AreaSeed)
		if p.Counters[key] == 0 {
			return true, false
		}
		delete(p.Counters, key)
		count := min(2, len(p.Hand)+len(p.equipment()))
		if count > 0 {
			g.askPrompt(promptSpec{Key: "kw-await-discard", Name: "以逸待劳",
				Text: "摸两张牌后，须弃置两张牌（不足则全弃）", Seat: next.Target, Source: next.Source, Aim: next.Target,
				Equipment: true, MinCards: count, MaxCards: count})
		}
		return true, g.Pending || g.Phase != playing
	}
	return false, false
}

func (g *room) applyKingdomWarTrickEffect(source, target int, kind string) bool {
	switch kind {
	case kwBefriendCard:
		// 目标已确定势力是使用条件；效果被无懈抵消时不会进入这里，双方均不摸牌。
		if g.Players[source].Faction == "" || g.Players[target].Faction == "" || g.sameTeam(source, target) {
			return true
		}
		if g.alive(target) {
			g.draw(target, 1)
		}
		if g.alive(source) {
			g.draw(source, 3)
		}
		return true
	case kwKnownCard:
		g.kingdomWarKnownEffect(source, target)
		return true
	}
	return false
}

func kingdomWarHiddenRoles(p *player) []struct {
	id       string
	position string
} {
	var hidden []struct {
		id       string
		position string
	}
	if !p.MainRevealed && p.Role != "" {
		hidden = append(hidden, struct {
			id       string
			position string
		}{p.Role, "主将"})
	}
	if !p.SubRevealed && p.SubRole != "" {
		hidden = append(hidden, struct {
			id       string
			position string
		}{p.SubRole, "副将"})
	}
	return hidden
}

func (g *room) kingdomWarKnownEffect(source, target int) {
	if !g.alive(source) || !g.alive(target) {
		return
	}
	p := &g.Players[target]
	var options []string
	if len(p.Hand) > 0 {
		options = append(options, "观看手牌")
	}
	if len(kingdomWarHiddenRoles(p)) > 0 {
		options = append(options, "观看暗将")
	}
	if len(options) == 0 {
		g.record("【知己知彼】：目标没有可供观看的手牌或暗置武将牌")
		return
	}
	if len(options) == 1 {
		g.resolveKingdomWarKnownChoice(source, target, options[0])
		return
	}
	g.askPrompt(promptSpec{Key: "kw-known-choice", Name: "知己知彼", Text: "请选择观看其手牌，或随机观看一张暗置武将牌",
		Seat: source, Source: source, Aim: target, Options: options})
}

func kingdomWarPrivateCardList(cards []card) string {
	faces := make([]string, 0, len(cards))
	for _, c := range cards {
		faces = append(faces, battleLogFace("「"+cardByID(c.Kind).Name+"」", c.suit(), c.rank()))
	}
	return strings.Join(faces, "、")
}

func (g *room) resolveKingdomWarKnownChoice(source, target int, choice string) {
	if !g.alive(source) || !g.alive(target) {
		return
	}
	p := &g.Players[target]
	switch choice {
	case "观看手牌":
		if len(p.Hand) == 0 {
			return
		}
		g.record(fmt.Sprintf("%s 通过【知己知彼】观看 %s 的手牌", g.battleLogName(source), g.battleLogName(target)))
		g.PrivateLog = append(g.PrivateLog, privateLogEntry{Seat: source, After: g.LogOffset + len(g.Log),
			Message: fmt.Sprintf("你看到 %s 的手牌是 %s（仅自己可见）", g.battleLogName(target), kingdomWarPrivateCardList(p.Hand))})
	case "观看暗将":
		hidden := kingdomWarHiddenRoles(p)
		if len(hidden) == 0 {
			return
		}
		selected := hidden[rand.IntN(len(hidden))]
		role := roleByID(selected.id)
		if role == nil {
			return
		}
		g.record(fmt.Sprintf("%s 通过【知己知彼】观看 %s 的一张暗置武将牌", g.battleLogName(source), g.battleLogName(target)))
		g.PrivateLog = append(g.PrivateLog, privateLogEntry{Seat: source, After: g.LogOffset + len(g.Log),
			Message: fmt.Sprintf("你看到 %s 的暗置%s是 %s（仅自己可见）", g.battleLogName(target), selected.position, role.Name)})
	}
}

// kingdomWarTripleOffer 只响应原杀目标仍存活的真实杀伤害；传导或天香给非原目标的伤害不触发。
func (g *room) kingdomWarTripleOffer(step pendingState) (promptSpec, bool) {
	source, target := step.Source, step.Target
	if step.Damage <= 0 || step.Propagated || step.Transferred || !g.alive(source) || !g.alive(target) ||
		g.Players[source].Weapon == nil || g.Players[source].Weapon.Kind != kwTripleCard || len(g.Players[source].Hand) == 0 {
		return promptSpec{}, false
	}
	slash := step.Card
	if slash == nil {
		slash = step.DamageCard
	}
	if slash == nil || !isSlashKind(slash.Kind) || slash.UseID == 0 || slash.AffectedSeats&(1<<target) == 0 {
		return promptSpec{}, false
	}
	var eligible []int
	for other := range g.seatCount() {
		if other != target && g.alive(other) && g.distance(target, other) == 1 {
			eligible = append(eligible, other)
		}
	}
	if len(eligible) == 0 {
		return promptSpec{}, false
	}
	return promptSpec{Key: "kw-triple-invoke", Name: "三尖两刃刀", Seat: source, Source: source, Aim: target, CardID: slash.UseID,
		Text: "可弃置一张手牌，对距离原目标为 1 的另一名角色造成 1 点伤害", Eligible: eligible,
		MinCards: 1, MaxCards: 1, MinTargets: 1, MaxTargets: 1, Skip: true}, true
}

func (g *room) kingdomWarTripleValid(source, originalTarget int) bool {
	return g.Phase == playing && g.alive(source) && g.alive(originalTarget) &&
		g.Players[source].Weapon != nil && g.Players[source].Weapon.Kind == kwTripleCard
}

func (g *room) kingdomWarAttackRangeBonus(seat int) int {
	if g.KingdomWar == nil || !g.alive(seat) {
		return 0
	}
	bonus := 0
	for holder := range g.seatCount() {
		if holder == seat || !g.alive(holder) || !g.sameTeam(holder, seat) {
			continue
		}
		if weapon := g.Players[holder].Weapon; weapon != nil && weapon.Kind == kwWuLiuCard {
			bonus++
		}
	}
	return bonus
}

func (g *room) kingdomWarAIWantsNullify(seat int) (bool, bool) {
	if g.KingdomWar == nil || g.PendingKind != "nullify" {
		return false, false
	}
	var wantEffect bool
	switch g.PendingDeclared {
	case kwAwaitCard:
		wantEffect = g.sameTeam(seat, g.PendingAim)
	case kwKnownCard, kwBefriendCard:
		wantEffect = g.sameTeam(seat, g.PendingSource)
	default:
		return false, false
	}
	return wantEffect != (g.PendingNullCount%2 == 0), true
}

// kingdomWarAICardAction 让电脑完成专属锦囊的使用与重铸；装备仍走通用装备评分。
func (g *room) kingdomWarAICardAction(seat int) (move, bool) {
	if g.KingdomWar == nil || g.Pending || g.Turn != seat || g.AwaitingDraw {
		return move{}, false
	}
	self := &g.Players[seat]
	tactics := g.aiTactics(seat, aiStandard)
	for _, c := range self.Hand {
		if c.Kind != kwBefriendCard || !g.canPlay(seat, c) {
			continue
		}
		best, bestScore := -1, 0.0
		for target := range g.seatCount() {
			resolved, err := g.cardTarget(seat, c, target)
			if err != nil || resolved != target {
				continue
			}
			score := tactics.attackValue(target, 1) + float64(len(g.Players[target].Hand))
			if best < 0 || score < bestScore {
				best, bestScore = target, score
			}
		}
		if best >= 0 {
			return move{Action: "play", CardID: c.ID, Target: best}, true
		}
	}
	for _, c := range self.Hand {
		if c.Kind == kwAwaitCard && g.canPlay(seat, c) {
			return move{Action: "play", CardID: c.ID}, true
		}
	}
	for _, c := range self.Hand {
		if c.Kind != kwKnownCard {
			continue
		}
		if g.canPlay(seat, c) {
			best := -1
			for target := range g.seatCount() {
				resolved, err := g.cardTarget(seat, c, target)
				other := &g.Players[target]
				if err != nil || resolved != target || other.MainRevealed && other.SubRevealed {
					continue
				}
				if best < 0 || g.Players[target].HP < g.Players[best].HP {
					best = target
				}
			}
			if best >= 0 {
				return move{Action: "play", CardID: c.ID, Target: best}, true
			}
		}
		if g.canRecast(seat, c) {
			return move{Action: "recast", CardID: c.ID}, true
		}
	}
	return move{}, false
}

func init() {
	registerPrompt("kw-await-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			count := min(2, len(g.Players[a.Seat].Hand)+len(g.Players[a.Seat].equipment()))
			if len(a.Cards) != count {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			p := &g.Players[spec.Seat]
			pool := append(slices.Clone(p.Hand), p.equipment()...)
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			count := min(spec.MinCards, len(pool))
			return promptAnswer{Cards: pool[:count]}.base(spec), true
		},
	})

	registerPrompt("kw-known-choice", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				g.resolveKingdomWarKnownChoice(a.Seat, a.Aim, a.Option)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			option := "观看手牌"
			if slices.Contains(spec.Options, "观看暗将") {
				option = "观看暗将"
			}
			return promptAnswer{Option: option}.base(spec), true
		},
	})

	registerPrompt("kw-triple-invoke", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			if a.Declined {
				return nil
			}
			if !g.kingdomWarTripleValid(a.Seat, a.Aim) || len(a.Cards) != 1 || len(a.Targets) != 1 {
				return promptError("当前不能发动三尖两刃刀")
			}
			victim := a.Targets[0]
			if victim == a.Aim || !g.alive(victim) || g.distance(a.Aim, victim) != 1 {
				return promptError("请选择距离原杀目标为 1 的另一名角色")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.kingdomWarTripleValid(a.Seat, a.Aim) || len(a.Cards) != 1 || len(a.Targets) != 1 {
				return
			}
			victim := a.Targets[0]
			if victim == a.Aim || !g.alive(victim) || g.distance(a.Aim, victim) != 1 {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.recordCombat(combatEvent{Type: "effect", Source: a.Seat, Target: victim, Card: kwTripleCard, Detail: "三尖两刃刀"})
			g.record(fmt.Sprintf("%s 发动【三尖两刃刀】，对 %s 造成 1 点伤害", g.battleLogName(a.Seat), g.battleLogName(victim)))
			g.LastDamageCard, g.LastSlashCard, g.LastSlashDrunk = nil, nil, false
			g.damage(a.Seat, victim, 1, "skill")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			tactics := g.aiTactics(spec.Seat, aiStandard)
			best, bestScore := -1, 0.0
			for _, target := range spec.Eligible {
				if g.sameTeam(spec.Seat, target) {
					continue
				}
				if score := tactics.attackValue(target, 1); best < 0 || score > bestScore {
					best, bestScore = target, score
				}
			}
			if best < 0 || len(g.Players[spec.Seat].Hand) == 0 {
				return answer, true
			}
			cards := slices.Clone(g.Players[spec.Seat].Hand)
			slices.SortStableFunc(cards, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			answer.Declined, answer.Targets, answer.Cards = false, []int{best}, cards[:1]
			return answer, true
		},
	})
}
