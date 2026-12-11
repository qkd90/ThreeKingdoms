package server

import (
	"fmt"
	"net/http"
	"slices"
)

const promptKind = "prompt"

// promptSpec 描述一次技能询问：是否发动、选哪些牌、选哪些目标或选哪一项。
// 询问期间房间处于 pending 状态，只有 spec.Seat 能作答；Skip 为真时可以用「不发动」跳过。
type promptSpec struct {
	Key           string         `json:"key"`
	Tag           string         `json:"tag,omitempty"`
	Name          string         `json:"name"`
	Text          string         `json:"text"`
	Seat          int            `json:"seat"`
	Source        int            `json:"source"`
	Aim           int            `json:"aim"`
	Amount        int            `json:"amount,omitempty"`
	Options       []string       `json:"options,omitempty"`
	MinCards      int            `json:"minCards,omitempty"`
	MaxCards      int            `json:"maxCards,omitempty"`
	Equipment     bool           `json:"equipment,omitempty"`
	MinTargets    int            `json:"minTargets,omitempty"`
	MaxTargets    int            `json:"maxTargets,omitempty"`
	OptionTargets map[string]int `json:"optionTargets,omitempty"`
	Eligible      []int          `json:"eligible,omitempty"`
	AllowedCards  []int          `json:"allowedCards,omitempty"`
	OptionCards   map[string]int `json:"optionCards,omitempty"`
	Pool          []card         `json:"pool,omitempty"`
	PoolOwned     bool           `json:"poolOwned,omitempty"`
	CardID        int            `json:"cardId,omitempty"`
	CardKind      string         `json:"cardKind,omitempty"`
	Skip          bool           `json:"skip,omitempty"`
	AllowDead     bool           `json:"allowDead,omitempty"`
	Automatic     bool           `json:"automatic,omitempty"`
}

type promptAnswer struct {
	Key      string
	Tag      string
	Seat     int
	Source   int
	Aim      int
	Amount   int
	Option   string
	Cards    []card
	Targets  []int
	CardID   int
	CardKind string
	Declined bool
	Pool     []card
	spec     promptSpec
}

type promptHandler struct {
	// Validate 在改动任何状态前校验答案；返回错误时询问保持原样。
	Validate func(g *room, spec promptSpec, answer promptAnswer) error
	Resolve  func(g *room, answer promptAnswer)
	AI       func(g *room, spec promptSpec) (promptAnswer, bool)
}

var promptHandlers = map[string]promptHandler{}

func registerPrompt(key string, handler promptHandler) {
	promptHandlers[key] = handler
}

func (a promptAnswer) base(spec promptSpec) promptAnswer {
	a.spec = spec
	a.Key, a.Tag, a.Seat = spec.Key, spec.Tag, spec.Seat
	a.Source, a.Aim, a.Amount = spec.Source, spec.Aim, spec.Amount
	a.CardID, a.CardKind = spec.CardID, spec.CardKind
	a.Pool = spec.Pool
	return a
}

// askPrompt 发起询问。被询问者已阵亡时直接按不发动结算，避免对局卡住。
func (g *room) askPrompt(spec promptSpec) {
	spec = *g.refreshHuashenPrompt(&spec)
	if spec.Name == "" {
		spec.Name = "技能询问"
	}
	handler, known := promptHandlers[spec.Key]
	if spec.Automatic && g.alive(spec.Seat) {
		if known && handler.Resolve != nil {
			handler.Resolve(g, promptAnswer{}.base(spec))
		}
		return
	}
	if !g.alive(spec.Seat) && !spec.AllowDead {
		if known && handler.Resolve != nil {
			handler.Resolve(g, promptAnswer{}.base(spec).withDecline())
		}
		if !g.Pending && len(g.PromptChain) > 0 {
			next := g.PromptChain[0]
			g.PromptChain = g.PromptChain[1:]
			g.askPrompt(next)
		}
		return
	}
	g.Prompt = &spec
	g.setPending(pendingState{Kind: promptKind, Source: spec.Source, Target: spec.Seat, Aim: spec.Aim, Declared: spec.Key})
}

func (a promptAnswer) withDecline() promptAnswer {
	a.Declined = true
	return a
}

func (g *room) promptActions(seat int) []skillAction {
	if !g.Pending || g.PendingKind != promptKind || g.Prompt == nil || g.Prompt.Seat != seat {
		return nil
	}
	spec := *g.Prompt
	options := spec.Options
	if len(options) == 0 {
		options = []string{""}
	}
	p := &g.Players[seat]
	available := p.Hand
	if spec.Pool != nil {
		available = spec.Pool
	} else if spec.Equipment {
		available = append(slices.Clone(p.Hand), p.equipment()...)
	}
	var cardCount, targetCount int
	for _, c := range available {
		if spec.AllowedCards == nil || slices.Contains(spec.AllowedCards, c.ID) {
			cardCount++
		}
	}
	for _, target := range spec.Eligible {
		if g.alive(target) {
			targetCount++
		}
	}
	actions := make([]skillAction, 0, len(options))
	for _, option := range options {
		name := "发动「" + spec.Name + "」"
		if option != "" {
			name = spec.Name + " · " + option
		}
		action := skillAction{ID: promptKind, Choice: option, Name: name, Text: spec.Text,
			Cards: spec.MinCards, Min: spec.MinCards, Max: spec.MaxCards, Equipment: spec.Equipment}
		if n, ok := spec.OptionCards[option]; ok {
			action.Cards, action.Min, action.Max = n, n, n
		}
		action.AllowedCards = spec.AllowedCards
		if spec.Pool != nil {
			action.AllowedCards = make([]int, 0, len(spec.Pool))
			for _, c := range spec.Pool {
				action.AllowedCards = append(action.AllowedCards, c.ID)
			}
		}
		maxTargets, minTargets := spec.MaxTargets, spec.MinTargets
		if n, ok := spec.OptionTargets[option]; ok {
			maxTargets, minTargets = n, n
		}
		if action.Cards > cardCount || minTargets > targetCount {
			continue
		}
		if maxTargets > 0 {
			action.Aim = "eligible"
			action.Targets, action.MinTargets = maxTargets, minTargets
			action.AllowNoTargets = minTargets == 0
			action.EligibleTargets = slices.Clone(spec.Eligible)
		}
		actions = append(actions, action)
	}
	return actions
}

func (g *room) promptCards(seat int, spec promptSpec, ids []int) ([]card, error) {
	if len(ids) < spec.MinCards || len(ids) > spec.MaxCards {
		return nil, requestError{http.StatusBadRequest, "请选择正确数量的牌"}
	}
	p := &g.Players[seat]
	available := p.Hand
	if spec.Equipment {
		available = append(slices.Clone(p.Hand), p.equipment()...)
	}
	if spec.Pool != nil {
		available = spec.Pool
	}
	selected := make([]card, 0, len(ids))
	for _, id := range ids {
		if slices.ContainsFunc(selected, func(c card) bool { return c.ID == id }) {
			return nil, requestError{http.StatusBadRequest, "所选牌包含重复的牌"}
		}
		index := slices.IndexFunc(available, func(c card) bool { return c.ID == id })
		if index < 0 || spec.AllowedCards != nil && !slices.Contains(spec.AllowedCards, id) {
			return nil, requestError{http.StatusBadRequest, "所选牌不在可用的范围内"}
		}
		selected = append(selected, available[index])
	}
	return selected, nil
}

func (g *room) promptTargets(spec promptSpec, targets []int) error {
	if spec.MaxTargets == 0 {
		if len(targets) > 0 {
			return requestError{http.StatusBadRequest, "此技能不需要选择目标"}
		}
		return nil
	}
	if len(targets) < spec.MinTargets || len(targets) > spec.MaxTargets {
		return requestError{http.StatusBadRequest, "请选择正确数量的目标"}
	}
	seen := make([]int, 0, len(targets))
	for _, target := range targets {
		if !slices.Contains(spec.Eligible, target) || !g.alive(target) || slices.Contains(seen, target) {
			return requestError{http.StatusBadRequest, "请选择不同且合法的目标"}
		}
		seen = append(seen, target)
	}
	return nil
}

func (g *room) answerPrompt(seat int, action move) error {
	spec := g.Prompt
	if spec == nil || spec.Seat != seat {
		return requestError{http.StatusConflict, "当前没有需要你回答的技能"}
	}
	option := action.Choice
	if len(spec.Options) == 0 {
		if option != "" {
			return requestError{http.StatusBadRequest, "请选择有效的选项"}
		}
	} else if !slices.Contains(spec.Options, option) {
		return requestError{http.StatusBadRequest, "请选择有效的选项"}
	}
	if n, ok := spec.OptionCards[option]; ok && len(action.CardIDs) != n {
		return promptError("请选择 %d 张牌", n)
	}
	cards, err := g.promptCards(seat, *spec, action.CardIDs)
	if err != nil {
		return err
	}
	targets := action.Targets
	targetSpec := *spec
	if n, ok := spec.OptionTargets[option]; ok {
		targetSpec.MinTargets, targetSpec.MaxTargets = n, n
	}
	if len(targets) == 0 && action.Target >= 0 && targetSpec.MaxTargets > 0 && targetSpec.MinTargets > 0 {
		targets = []int{action.Target}
	}
	if err := g.promptTargets(targetSpec, targets); err != nil {
		return err
	}
	handler, ok := promptHandlers[spec.Key]
	if !ok {
		return requestError{http.StatusConflict, "该技能暂未实现"}
	}
	answer := promptAnswer{Option: option, Cards: cards, Targets: targets}.base(*spec)
	if handler.Validate != nil {
		if err := handler.Validate(g, *spec, answer); err != nil {
			return err
		}
	}
	g.finishPrompt(handler, answer)
	return nil
}

func (g *room) declinePrompt(seat int) error {
	spec := g.Prompt
	if spec == nil || spec.Seat != seat {
		return requestError{http.StatusConflict, "当前没有需要你回答的技能"}
	}
	if !spec.Skip {
		return requestError{http.StatusConflict, "请先完成当前选择"}
	}
	handler, ok := promptHandlers[spec.Key]
	if !ok {
		return requestError{http.StatusConflict, "该技能暂未实现"}
	}
	g.finishPrompt(handler, promptAnswer{}.base(*spec).withDecline())
	return nil
}

func (g *room) finishPrompt(handler promptHandler, answer promptAnswer) {
	g.Prompt = nil
	g.Pending = false
	g.PendingKind = ""
	if handler.Resolve != nil {
		handler.Resolve(g, answer)
	}
	if !g.Pending && len(g.PromptChain) > 0 {
		next := g.PromptChain[0]
		g.PromptChain = g.PromptChain[1:]
		g.askPrompt(next)
	}
	if !g.Pending && g.Phase == playing {
		g.advancePending()
	}
}

// startPromptChain 将技能询问排在后续卡牌效果前，允许其中某项暂时进入救援等结算。
func (g *room) startPromptChain(specs []promptSpec) {
	if len(specs) == 0 {
		return
	}
	steps := make([]pendingState, 0, len(specs))
	for i := range specs {
		steps = append(steps, pendingState{Kind: "skill-prompt", SkillPrompt: &specs[i]})
	}
	if g.Pending {
		g.PendingQueue = append(steps, g.PendingQueue...)
		return
	}
	g.PendingQueue = append(steps[1:], g.PendingQueue...)
	g.askPrompt(specs[0])
}

// aiPromptAnswer 让电脑席位回答询问：优先用技能自己的判断，否则按通用规则挑一个合法答案。
func (g *room) aiPromptAnswer(seat int) (move, bool) {
	spec := g.Prompt
	if spec == nil || spec.Seat != seat {
		return move{}, false
	}
	handler, ok := promptHandlers[spec.Key]
	if !ok {
		return move{Action: "accept"}, true
	}
	if answer, decided := g.aiSupportPrompt(*spec); decided {
		if action, valid := g.promptMove(*spec, handler, answer); valid {
			return action, true
		}
	}
	if handler.AI != nil {
		if answer, decided := handler.AI(g, *spec); decided {
			if action, valid := g.promptMove(*spec, handler, answer); valid {
				return action, true
			}
		}
	}
	if action, decided := g.aiPromptByValue(seat); decided {
		return action, true
	}
	for _, answer := range g.aiPromptCandidates(*spec) {
		if action, valid := g.promptMove(*spec, handler, answer); valid {
			return action, true
		}
	}
	return move{Action: "accept"}, true
}

func (g *room) promptMove(spec promptSpec, handler promptHandler, answer promptAnswer) (move, bool) {
	if answer.Declined {
		return move{Action: "accept"}, spec.Skip
	}
	// 电脑给出的选项必须在本次询问的选项里，否则改试下一个候选答案。
	if len(spec.Options) == 0 && answer.Option != "" || len(spec.Options) > 0 && !slices.Contains(spec.Options, answer.Option) {
		return move{}, false
	}
	ids := make([]int, 0, len(answer.Cards))
	for _, c := range answer.Cards {
		ids = append(ids, c.ID)
	}
	if n, ok := spec.OptionCards[answer.Option]; ok && len(ids) != n {
		return move{}, false
	}
	if _, err := g.promptCards(spec.Seat, spec, ids); err != nil {
		return move{Action: "accept"}, false
	}
	targetSpec := spec
	if n, ok := spec.OptionTargets[answer.Option]; ok {
		targetSpec.MinTargets, targetSpec.MaxTargets = n, n
	}
	if err := g.promptTargets(targetSpec, answer.Targets); err != nil {
		return move{}, false
	}
	target := -1
	if len(answer.Targets) > 0 {
		target = answer.Targets[0]
	}
	if handler.Validate != nil && handler.Validate(g, spec, answer) != nil {
		return move{}, false
	}
	return move{Action: "skill", Skill: promptKind, Choice: answer.Option, CardIDs: ids, Target: target, Targets: answer.Targets}, true
}

// aiPromptCandidates 按「先选第一个选项、牌取价值最低、目标优先敌方」的顺序给出候选答案。
func (g *room) aiPromptCandidates(spec promptSpec) []promptAnswer {
	seat := spec.Seat
	options := spec.Options
	if len(options) == 0 {
		options = []string{""}
	}
	cardSets := [][]card{nil}
	if spec.MaxCards > 0 {
		cardSets = nil
		p := &g.Players[seat]
		pool := slices.Clone(p.Hand)
		if spec.Equipment {
			pool = append(pool, p.equipment()...)
		}
		if spec.Pool != nil {
			pool = slices.Clone(spec.Pool)
		}
		if spec.AllowedCards != nil {
			pool = slices.DeleteFunc(pool, func(c card) bool { return !slices.Contains(spec.AllowedCards, c.ID) })
		}
		slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
		for want := max(1, spec.MinCards); want <= min(spec.MaxCards, len(pool)); want++ {
			for i := 0; i+want <= len(pool); i++ {
				cardSets = append(cardSets, pool[i:i+want])
			}
		}
		if spec.MinCards == 0 {
			cardSets = append(cardSets, nil)
		}
	}
	targetSets := [][]int{nil}
	if spec.MaxTargets > 0 {
		targetSets = nil
		eligible := slices.Clone(spec.Eligible)
		slices.SortStableFunc(eligible, func(a, b int) int {
			if g.sameTeam(seat, a) != g.sameTeam(seat, b) {
				if g.sameTeam(seat, a) {
					return 1
				}
				return -1
			}
			return a - b
		})
		want := max(1, spec.MinTargets)
		for i := 0; i+want <= len(eligible); i++ {
			targetSets = append(targetSets, eligible[i:i+want])
		}
		if spec.MinTargets == 0 {
			targetSets = append(targetSets, nil)
		}
	}
	answers := make([]promptAnswer, 0, len(options)*max(1, len(cardSets))*max(1, len(targetSets)))
	for _, option := range options {
		for _, cards := range cardSets {
			if n, ok := spec.OptionCards[option]; ok && len(cards) != n {
				continue
			}
			for _, targets := range targetSets {
				if n, ok := spec.OptionTargets[option]; ok && len(targets) != n {
					continue
				}
				answers = append(answers, promptAnswer{Option: option, Cards: cards, Targets: targets}.base(spec))
			}
		}
	}
	return answers
}

func promptError(format string, args ...any) error {
	return requestError{http.StatusConflict, fmt.Sprintf(format, args...)}
}
