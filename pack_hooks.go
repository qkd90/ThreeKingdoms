package main

import (
	"maps"
	"net/http"
	"slices"
)

/* ---------------------------------------------------------------------------
   界限突破 / SP 武将包的挂接点

   各包在自己的文件里登记武将、技能与触发器（在 init 中调用本文件的登记函数），
   核心流程只调用这里的分发函数，每个调用点一行。写法范例见 jie_batch1a.go。

   登记速查：
     registerPackSkills(技能文本) → packRole{...}.register() → registerPackSkill(主动技)
     → packOn(阶段询问) / packOn<事件>(触发器) / registerPrompt(询问的结算)

   约定：
   - 技能 ID 在全工程内唯一；界版技能用「原名_jie」，SP 版用「sp_原名」，不要复用旧 ID。
   - 需要跨请求保存的状态只放在导出字段里：计数用 player.Counters，武将牌上的牌用 player.Fields，
     移出游戏用 exileCard。房间会整体存成 JSON 再读回，未导出字段会丢失。
   - 触发器一律先判断 g.hasSkill(seat, "技能ID") 再判断条件，不满足时立即返回。
   --------------------------------------------------------------------------- */

const (
	packJie = "jie"
	packSP  = "sp"
)

/* ---------- 名册与技能目录 ---------- */

var packSkillTexts = map[string]bool{}

// registerPackSkills 把技能文本并入技能目录；重复 ID 会 panic，避免悄悄覆盖已有技能。
func registerPackSkills(entries map[string]skillInfo) {
	for _, id := range slices.Sorted(maps.Keys(entries)) {
		if _, exists := skillCatalog[id]; exists {
			panic("pack: 重复的技能 ID " + id)
		}
		if entries[id].Name == "" {
			panic("pack: 技能 " + id + " 缺少名称")
		}
		skillCatalog[id] = entries[id]
		packSkillTexts[id] = true
	}
}

// packRole 登记一名武将：locked 为锁定技，noClone 为限定技、觉醒技、主公技等不可被化身继承的技能。
type packRole struct {
	role         roleInfo
	locked       []string
	noClone      []string
	mediaPending bool
}

func (r packRole) register() {
	if roleByID(r.role.ID) != nil {
		panic("pack: 重复的武将 ID " + r.role.ID)
	}
	for _, skill := range r.role.Skills {
		if _, ok := skillCatalog[skill.ID]; !ok {
			panic("pack: 武将 " + r.role.ID + " 引用了未登记的技能 " + skill.ID)
		}
	}
	for _, id := range slices.Concat(r.locked, r.noClone) {
		if _, ok := skillCatalog[id]; !ok {
			panic("pack: 武将 " + r.role.ID + " 引用了未登记的技能 " + id)
		}
	}
	for _, id := range r.locked {
		lockedSkills[id] = true
	}
	for _, id := range r.noClone {
		incarnationExcluded[id] = true
	}
	r.role.MediaPending = r.mediaPending
	roles = append(roles, r.role)
}

// pendingArt 记录需要沿用同一武将立绘、但来源武将尚未登记（inits 先于一将成名名册执行）的武将。
var pendingArt []struct{ role, base string }

// registerWithPortrait 在专属素材到位前，沿用仓库里同一武将已有的立绘和皮肤。
// 来源武将可能由别的文件在稍后的 init 里登记，此时先记下来，由 zz_pack_art.go 的 init 补齐。
func (r packRole) registerWithPortrait(base string) {
	original := roleByID(base)
	r.register()
	if original == nil {
		pendingArt = append(pendingArt, struct{ role, base string }{r.role.ID, base})
		return
	}
	role := roleByID(r.role.ID)
	role.ArtRole = original.ArtRole
	if role.ArtRole == "" {
		role.ArtRole = original.ID
	}
	role.Skins = original.Skins
}

/* ---------- 主动技（按钮） ---------- */

// packSkill 是一个通过按钮发动的技能。
type packSkill struct {
	// Actions 给出当前可发动的按钮，由它自行判断 hasSkill 与发动条件；不满足时返回 nil。
	Actions func(g *room, seat int) []skillAction
	// Use 结算一次发动。targets 已按 Aim / Targets / EligibleTargets 校验并解析；selected 为支付的牌。
	Use func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error
	// Valid 在通用校验之后追加校验支付牌，返回 false 表示所选牌不合法。
	Valid func(g *room, seat int, info skillAction, selected []card) bool
	// Cards 为电脑挑选支付牌；缺省时取手牌中价值最低的若干张。数量可变的技能必须提供。
	Cards func(g *room, seat int, info skillAction) []int
	// Score 为电脑评估一次发动：返回收益，ok 为 false 表示不主动发动。可修改 m 补充多目标等信息。
	Score func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool)
	// Once：发动后记入 UsedSkills，本回合不再出现在按钮里（出牌阶段限一次）。
	Once bool
	// Keep：支付的牌不弃置，由 Use 自行处理（交给别人、置于武将牌上等）。
	Keep bool
	// Discard：支付的牌按「弃置」处理（触发弃牌相关技能）；缺省按「使用」处理。
	Discard bool
	// Draw：摸牌阶段的替换类技能，只在摸牌阶段出现。
	Draw bool
	// Respond：待响应时也可以发动。
	Respond bool
}

var (
	packSkills     = map[string]*packSkill{}
	packSkillOrder []string
)

func registerPackSkill(id string, skill packSkill) {
	if _, exists := packSkills[id]; exists {
		panic("pack: 重复登记技能 " + id)
	}
	if !packSkillTexts[id] {
		panic("pack: 技能 " + id + " 须先经 registerPackSkills 登记文本")
	}
	packSkills[id] = &skill
	packSkillOrder = append(packSkillOrder, id)
}

// packActions 汇总当前可发动的按钮：kind 为 "play"（出牌阶段）、"draw"（摸牌阶段）或 "respond"（待响应）。
func (g *room) packActions(seat int, kind string) []skillAction {
	var actions []skillAction
	for _, id := range packSkillOrder {
		skill := packSkills[id]
		if skill.Actions == nil || skill.Once && slices.Contains(g.Players[seat].UsedSkills, id) ||
			kind == "draw" && !skill.Draw || kind == "play" && skill.Draw || kind == "respond" && !skill.Respond {
			continue
		}
		actions = append(actions, skill.Actions(g, seat)...)
	}
	return actions
}

// packResolveTargets 按 Aim / Targets / EligibleTargets 校验并解析目标，规则与 useSkill 一致。
func (g *room) packResolveTargets(seat int, info skillAction, action move) ([]int, error) {
	if info.Targets > 0 {
		minTargets := info.Targets
		if info.MinTargets > 0 {
			minTargets = info.MinTargets
		}
		if len(action.Targets) < minTargets || len(action.Targets) > info.Targets {
			return nil, requestError{http.StatusBadRequest, "请选择正确数量的目标"}
		}
		for i, candidate := range action.Targets {
			if slices.Contains(action.Targets[:i], candidate) ||
				len(info.EligibleTargets) > 0 && !slices.Contains(info.EligibleTargets, candidate) ||
				len(info.EligibleTargets) == 0 && (candidate == seat || !g.alive(candidate)) {
				return nil, requestError{http.StatusBadRequest, "请选择不同且合法的目标"}
			}
		}
		return action.Targets, nil
	}
	target := -1
	switch info.Aim {
	case "":
		return nil, nil
	case "eligible":
		if !slices.Contains(info.EligibleTargets, action.Target) {
			return nil, requestError{http.StatusBadRequest, "所选角色不满足技能条件"}
		}
		target = action.Target
	default:
		var err error
		switch info.Aim {
		case "enemy":
			target, err = g.targetEnemy(seat, action.Target)
		case "other":
			target, err = g.targetOther(seat, action.Target)
		case "male":
			target, err = g.targetMale(seat, action.Target)
		case "any":
			target, err = g.targetAny(seat, action.Target)
		}
		if err != nil {
			return nil, err
		}
	}
	return []int{target}, nil
}

// usePackSkill 校验、支付并结算一次按钮发动。
func (g *room) usePackSkill(seat int, skill *packSkill, action move, info skillAction) error {
	p := &g.Players[seat]
	if skill.Once && slices.Contains(p.UsedSkills, info.ID) {
		return requestError{http.StatusConflict, "本阶段此技能已发动过"}
	}
	selected, valid := g.validSkillCards(seat, info, action.CardIDs)
	if !valid || skill.Valid != nil && !skill.Valid(g, seat, info, selected) {
		return requestError{http.StatusBadRequest, "所选牌不符合技能要求"}
	}
	targets, err := g.packResolveTargets(seat, info, action)
	if err != nil {
		return err
	}
	g.announceSkill(seat, info.ID)
	g.record(p.battleLogName() + " 发动「" + info.Name + "」")
	switch {
	case skill.Keep:
	case skill.Discard:
		g.takeSkillCards(seat, selected)
	default:
		g.takeSkillCards(seat, selected, true)
	}
	if skill.Once {
		p.UsedSkills = append(p.UsedSkills, info.ID)
	}
	return skill.Use(g, seat, action, info, selected, targets)
}

// packAICards 为按钮挑选支付牌。
func (g *room) packAICards(seat int, info skillAction) []int {
	if skill := packSkills[info.ID]; skill != nil && skill.Cards != nil {
		return skill.Cards(g, seat, info)
	}
	return g.aiSkillCards(seat, info)
}

// packSkillScore 是 aiTactics.play 的评分入口：没有评分函数的按钮不主动发动。
func (g *room) packSkillScore(t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
	if skill := packSkills[info.ID]; skill != nil && skill.Score != nil {
		return skill.Score(g, t, info, selected, m)
	}
	return 0, false
}

// packAIPlay 为低难度电脑和摸牌阶段挑选一个值得发动的按钮；ok 为 false 表示都不值得。
func (g *room) packAIPlay(t aiTactics, actions []skillAction) (move, bool) {
	g, seat := t.game, t.seat
	best, bestScore := move{}, 1.0
	for _, info := range actions {
		skill := packSkills[info.ID]
		if skill == nil || skill.Score == nil || skill.Once && slices.Contains(g.Players[seat].UsedSkills, info.ID) {
			continue
		}
		ids := g.packAICards(seat, info)
		selected, valid := g.validSkillCards(seat, info, ids)
		if !valid || skill.Valid != nil && !skill.Valid(g, seat, info, selected) {
			continue
		}
		m := move{Action: "skill", Skill: info.ID, Choice: info.Choice, CardIDs: ids, Target: -1}
		candidates := info.EligibleTargets
		if info.Targets > 0 {
			if len(candidates) == 0 {
				candidates = g.livingTargets(func(other int) bool { return other != seat })
			}
			count := info.Targets
			if info.MinTargets > 0 {
				count = info.MinTargets
			}
			if len(candidates) < count {
				continue
			}
			m.Targets = slices.Clone(candidates[:count])
			candidates = candidates[:1]
		} else if len(candidates) == 0 {
			candidates = []int{g.aiSkillTarget(seat, info)}
		}
		for _, target := range candidates {
			option := m
			option.Target = target
			if score, ok := skill.Score(g, t, info, selected, &option); ok && score > bestScore {
				if _, err := g.packResolveTargets(seat, info, option); err == nil {
					best, bestScore = option, score
				}
			}
		}
	}
	return best, best.Action != ""
}

/* ---------- 触发器登记 ---------- */

// packHooks 是同一挂接点上的处理函数列表，按登记顺序依次调用。
type packHooks[H any] struct{ list []H }

func (h *packHooks[H]) add(fn H) { h.list = append(h.list, fn) }

/* ---------- 阶段询问 ---------- */

// 阶段询问在固定时点依次问「是否发动」。phase 与调用点：
//
//	prepare     准备阶段（自立、镇军等已有询问之后）
//	draw-start  摸牌阶段开始时
//	draw-end    摸牌阶段结束时、进入出牌阶段前
//	play-start  出牌阶段开始时（与其他技能排成询问链）
//	end         结束阶段（询问链）
//	turn-start  回合开始时、准备阶段之前（询问链）
//	turn-end    回合结束后、下一名角色行动前（询问链）
//
// 本回合内同一技能只询问一次，标记记在回合角色的 UsedSkills 上。
type packOffer struct {
	phase string
	skill string
	offer func(g *room, seat int) []promptSpec
}

var packOffers []*packOffer

func packOn(phase, skill string, offer func(g *room, seat int) []promptSpec) {
	packOffers = append(packOffers, &packOffer{phase: phase, skill: skill, offer: offer})
}

// packPhaseOffers 收集某个时点所有可发动的询问，用于排成询问链。
func (g *room) packPhaseOffers(phase string, seat int) []promptSpec {
	p := &g.Players[seat]
	var specs []promptSpec
	for _, offer := range packOffers {
		tag := phase + ":" + offer.skill
		if offer.phase != phase || slices.Contains(p.UsedSkills, tag) {
			continue
		}
		p.UsedSkills = append(p.UsedSkills, tag)
		specs = append(specs, offer.offer(g, seat)...)
	}
	return specs
}

// packPhaseOffer 取下一个还没问过的阶段技能；它返回的其余询问排在这次询问之后依次进行。
func (g *room) packPhaseOffer(phase string, seat int) (promptSpec, bool) {
	p := &g.Players[seat]
	for _, offer := range packOffers {
		tag := phase + ":" + offer.skill
		if offer.phase != phase || slices.Contains(p.UsedSkills, tag) {
			continue
		}
		p.UsedSkills = append(p.UsedSkills, tag)
		specs := offer.offer(g, seat)
		if len(specs) == 0 {
			continue
		}
		g.PromptChain = append(slices.Clone(specs[1:]), g.PromptChain...)
		return specs[0], true
	}
	return promptSpec{}, false
}

/* ---------- 回合与阶段流转 ---------- */

var packTurnStartHooks packHooks[func(g *room, seat int) bool]

// packOnTurnStart 登记回合开始时的效果。返回 true 表示接管了后续流程（例如插入一个额外的出牌阶段），
// 处理函数须自己继续到 beginPreparation。
func packOnTurnStart(fn func(g *room, seat int) bool) { packTurnStartHooks.add(fn) }

func (g *room) packTurnStart(seat int) bool {
	for _, fn := range packTurnStartHooks.list {
		if fn(g, seat) {
			return true
		}
	}
	return false
}

var packTurnResetHooks packHooks[func(g *room, seat int)]

// packOnTurnReset 登记回合开始时的状态清理（在核心清理之后调用）。
func packOnTurnReset(fn func(g *room, seat int)) { packTurnResetHooks.add(fn) }

func (g *room) packTurnReset(seat int) {
	for _, fn := range packTurnResetHooks.list {
		fn(g, seat)
	}
}

var packRoundResetHooks packHooks[func(g *room, seat int)]

// packOnRoundReset 登记新一轮开始时的清理（每轮限次的计数在这里清零）。
func packOnRoundReset(fn func(g *room, seat int)) { packRoundResetHooks.add(fn) }

func (g *room) packRoundReset(seat int) {
	for _, fn := range packRoundResetHooks.list {
		fn(g, seat)
	}
}

var packGameStartHooks packHooks[func(g *room)]

// packOnGameStart 登记游戏开始时的自动效果。这里不能发起询问（随后 startTurn 会清掉待响应状态），
// 需要选择的效果改用 packOn("turn-start", ...) 在自己的第一个回合询问。
func packOnGameStart(fn func(g *room)) { packGameStartHooks.add(fn) }

func (g *room) packGameStart() {
	for _, fn := range packGameStartHooks.list {
		fn(g)
	}
}

var packPlayEndHooks packHooks[func(g *room, seat int)]

// packOnPlayEnd 登记出牌阶段结束时的效果。处理函数可以用 queuePrompt / setPending 发起询问或结算，
// 弃牌阶段会在它们完成后自动继续。
func packOnPlayEnd(fn func(g *room, seat int)) { packPlayEndHooks.add(fn) }

func (g *room) packPlayEnd(seat int) {
	for _, fn := range packPlayEndHooks.list {
		fn(g, seat)
	}
}

var packAwakenHooks packHooks[func(g *room, seat int)]

// packOnAwaken 登记准备阶段的觉醒技（在核心觉醒技之后调用）。
func packOnAwaken(fn func(g *room, seat int)) { packAwakenHooks.add(fn) }

func (g *room) packAwaken(seat int) {
	for _, fn := range packAwakenHooks.list {
		fn(g, seat)
	}
}

var packDrawBonusHooks packHooks[func(g *room, seat int) int]

// packOnDrawBonus 登记摸牌阶段的摸牌数增减。
func packOnDrawBonus(fn func(g *room, seat int) int) { packDrawBonusHooks.add(fn) }

func (g *room) packDrawBonus(seat int) int {
	sum := 0
	for _, fn := range packDrawBonusHooks.list {
		sum += fn(g, seat)
	}
	return sum
}

/* ---------- 伤害与体力 ---------- */

// packDamageEvent 描述一次即将结算的伤害，在扣减体力之前发出。
type packDamageEvent struct {
	Source     int
	Target     int
	Amount     int
	Kind       string // "strike"（杀）、"fire"、"thunder"、"savage"、"archery"、"duel"、"skill" 等
	DamageCard *card  // 造成伤害的牌；杀为 nil
	SlashCard  *card  // 造成伤害的杀
	Step       pendingState
}

var packDamageTakenHooks packHooks[func(g *room, e *packDamageEvent) (blocked bool, specs []promptSpec)]

// packOnDamageTaken 登记「当你受到伤害时」的效果。blocked 为 true 表示这次伤害被防止或改成了别的结算；
// specs 为可选发动的询问，全部答完后若仍未防止，这次伤害继续结算。
func packOnDamageTaken(fn func(g *room, e *packDamageEvent) (blocked bool, specs []promptSpec)) {
	packDamageTakenHooks.add(fn)
}

// packDamageGate 是 applyDamage 的入口：返回 true 表示这次伤害已被防止或改成了别的结算。
func (g *room) packDamageGate(e *packDamageEvent, offers *[]promptSpec) bool {
	for _, fn := range packDamageTakenHooks.list {
		blocked, specs := fn(g, e)
		*offers = append(*offers, specs...)
		if blocked {
			if !g.Pending && len(g.PendingQueue) > 0 && g.Phase == playing {
				g.advancePending()
			}
			return true
		}
	}
	return false
}

var packDamagePointHooks packHooks[func(g *room, step pendingState, point int, fresh bool) bool]

// packOnDamagePoint 登记「每受到 1 点伤害后」的自动效果，按伤害点数逐点调用。
// fresh 为 false 表示这一点在被打断后续算，不要重复触发。返回 true 表示打断了结算：
// 先用 packResumeDamage 排好续算，再把自己发起的步骤排到队首。
func packOnDamagePoint(fn func(g *room, step pendingState, point int, fresh bool) bool) {
	packDamagePointHooks.add(fn)
}

func (g *room) packDamagePoint(step pendingState, point int, fresh bool) bool {
	for _, fn := range packDamagePointHooks.list {
		if fn(g, step, point, fresh) {
			return true
		}
	}
	return false
}

// packCancelDamage 取消排队等待结算的这次伤害（伤害时的技能防止了伤害）。
func (g *room) packCancelDamage() {
	if i := slices.IndexFunc(g.PendingQueue, func(next pendingState) bool { return next.Kind == "damage-final" }); i >= 0 {
		g.PendingQueue = g.PendingQueue[i+1:]
	}
}

// packReduceDamage 令排队等待结算的这次伤害减少 n 点，减到 0 时取消。
func (g *room) packReduceDamage(n int) {
	for i, next := range g.PendingQueue {
		if next.Kind != "damage-final" {
			continue
		}
		if next.Damage -= n; next.Damage <= 0 {
			g.PendingQueue = g.PendingQueue[i+1:]
		}
		return
	}
}

// packResumeDamage 在伤害的逐点结算被打断时排好续算，之后继续后面的点数与伤害后询问。
func (g *room) packResumeDamage(step pendingState, point int) {
	rest := step
	rest.Kind, rest.DamagePoint = afterRetaliationStep, point
	g.PendingQueue = append([]pendingState{rest}, g.PendingQueue...)
}

var packDamagePromptHooks packHooks[func(g *room, step pendingState) []promptSpec]

// packOnDamagePrompts 登记一次伤害结算完毕后的询问（「受到伤害后」「造成伤害后」），依次排成询问链。
func packOnDamagePrompts(fn func(g *room, step pendingState) []promptSpec) {
	packDamagePromptHooks.add(fn)
}

func (g *room) packDamagePrompts(step pendingState) []promptSpec {
	var specs []promptSpec
	for _, fn := range packDamagePromptHooks.list {
		specs = append(specs, fn(g, step)...)
	}
	return specs
}

var packHPLossHooks packHooks[func(g *room, seat, count int)]

// packOnHPLoss 登记「失去体力后」的效果（濒死结算之后）。
func packOnHPLoss(fn func(g *room, seat, count int)) { packHPLossHooks.add(fn) }

func (g *room) packHPLoss(seat, count int) {
	for _, fn := range packHPLossHooks.list {
		fn(g, seat, count)
	}
}

var packHealHooks packHooks[func(g *room, seat int)]

// packOnHeal 登记「回复体力后」的效果。
func packOnHeal(fn func(g *room, seat int)) { packHealHooks.add(fn) }

func (g *room) packHeal(seat int) {
	for _, fn := range packHealHooks.list {
		fn(g, seat)
	}
}

/* ---------- 牌的移动 ---------- */

var packGainHooks packHooks[func(g *room, seat int, cards []card)]

// packOnGain 登记「获得牌后」的效果。摸牌阶段的正常摸牌时 g.DrawingSeat == seat+1。
func packOnGain(fn func(g *room, seat int, cards []card)) { packGainHooks.add(fn) }

func (g *room) packGain(seat int, cards []card) {
	for _, fn := range packGainHooks.list {
		fn(g, seat, cards)
	}
}

var packCardLostHooks packHooks[func(g *room, seat int, c card)]

// packOnCardLost 登记「失去一张牌后」的效果，弃置、被拿走、被弃置装备区时都会调用。
func packOnCardLost(fn func(g *room, seat int, c card)) { packCardLostHooks.add(fn) }

func (g *room) packCardLost(seat int, c card) {
	for _, fn := range packCardLostHooks.list {
		fn(g, seat, c)
	}
}

var packHandLostHooks packHooks[func(g *room, seat int)]

// packOnHandLost 登记手牌数变化后的效果（连营、伤逝这类「失去手牌后」）。
func packOnHandLost(fn func(g *room, seat int)) { packHandLostHooks.add(fn) }

func (g *room) packHandLost(seat int) {
	for _, fn := range packHandLostHooks.list {
		fn(g, seat)
	}
}

var packCardUsedHooks packHooks[func(g *room, seat int, c card)]

// packOnCardUsed 登记「使用牌时」的记录，c 为生效后的牌（转化牌已换成转化的牌名）。
func packOnCardUsed(fn func(g *room, seat int, c card)) { packCardUsedHooks.add(fn) }

func (g *room) packCardUsed(seat int, c card) {
	for _, fn := range packCardUsedHooks.list {
		fn(g, seat, c)
	}
}

var packDiscardHooks packHooks[func(g *room, seat int, cards []card)]

// packOnDiscard 登记「牌因弃置进入弃牌堆后」的效果。
func packOnDiscard(fn func(g *room, seat int, cards []card)) { packDiscardHooks.add(fn) }

func (g *room) packDiscard(seat int, cards []card) {
	for _, fn := range packDiscardHooks.list {
		fn(g, seat, cards)
	}
}

/* ---------- 杀与锦囊指定目标 ---------- */

var packSlashDivertHooks packHooks[func(g *room, source, target int, used *card, damage int) bool]

// packOnSlashDivert 登记「当你成为杀的目标时」这类可以改写目标的效果。返回 true 表示接管了后续结算：
// 处理函数须自己用 startSlash(source, 新目标, used, damage) 或排回 "slash-target" 步骤继续。
func packOnSlashDivert(fn func(g *room, source, target int, used *card, damage int) bool) {
	packSlashDivertHooks.add(fn)
}

func (g *room) packSlashDivert(source, target int, used *card, damage int) bool {
	for _, fn := range packSlashDivertHooks.list {
		if fn(g, source, target, used, damage) {
			return true
		}
	}
	return false
}

var packSlashTargetedHooks packHooks[func(g *room, source, target int, used *card) []promptSpec]

// packOnSlashTargeted 登记「当你使用杀指定目标后」的询问。对每名目标在指定目标时询问一轮，
// 返回的询问排在杀的结算之前，全部答完后继续结算这张杀。
func packOnSlashTargeted(fn func(g *room, source, target int, used *card) []promptSpec) {
	packSlashTargetedHooks.add(fn)
}

func (g *room) packSlashTargeted(source, target int, used *card) []promptSpec {
	var specs []promptSpec
	for _, fn := range packSlashTargetedHooks.list {
		specs = append(specs, fn(g, source, target, used)...)
	}
	return specs
}

// packSlashOffers 是 startSlash 的入口：先问可以改写目标的技能，再排「指定目标后」的询问。
// 返回 true 表示已接管后续结算或已发起询问（答完后排回的 "slash-target" 步骤会继续结算这张杀）。
func (g *room) packSlashOffers(source, target int, used *card, damage int) bool {
	if used == nil {
		return false
	}
	if g.packSlashDivert(source, target, used, damage) {
		return true
	}
	specs := g.packSlashTargeted(source, target, used)
	if len(specs) == 0 {
		return false
	}
	g.PendingQueue = append([]pendingState{{Kind: "slash-target", Source: source, Target: target, Card: used, Damage: damage,
		SlashDrunk: g.LastSlashDrunk, Prompted: true}}, g.PendingQueue...)
	g.startPromptChain(specs)
	return true
}

var packSlashDamageHooks packHooks[func(g *room, source, target int, used *card) int]

// packOnSlashDamage 登记杀的伤害增减。
func packOnSlashDamage(fn func(g *room, source, target int, used *card) int) {
	packSlashDamageHooks.add(fn)
}

func (g *room) packSlashDamage(source, target int, used *card) int {
	sum := 0
	for _, fn := range packSlashDamageHooks.list {
		sum += fn(g, source, target, used)
	}
	return sum
}

var packSlashNoCancelHooks packHooks[func(g *room, source, target int, used *card) bool]

// packOnSlashNoCancel 登记令杀不能被抵消的效果。
func packOnSlashNoCancel(fn func(g *room, source, target int, used *card) bool) {
	packSlashNoCancelHooks.add(fn)
}

func (g *room) packSlashNoCancel(source, target int, used *card) bool {
	for _, fn := range packSlashNoCancelHooks.list {
		if fn(g, source, target, used) {
			return true
		}
	}
	return false
}

var packIgnoreArmorHooks packHooks[func(g *room, source, target int) bool]

// packOnIgnoreArmor 登记令杀无视防具的效果。
func packOnIgnoreArmor(fn func(g *room, source, target int) bool) { packIgnoreArmorHooks.add(fn) }

func (g *room) packIgnoreArmor(source, target int) bool {
	for _, fn := range packIgnoreArmorHooks.list {
		if fn(g, source, target) {
			return true
		}
	}
	return false
}

var packTrickDivertHooks packHooks[func(g *room, source, target int, kind string) bool]

// packOnTrickDivert 登记普通锦囊牌指定目标时可以改写结算的效果（令其无效、转移等）。
// 返回 true 表示接管了后续结算，处理函数须自己继续或终止这张锦囊。
func packOnTrickDivert(fn func(g *room, source, target int, kind string) bool) {
	packTrickDivertHooks.add(fn)
}

func (g *room) packTrickDivert(source, target int, kind string) bool {
	for _, fn := range packTrickDivertHooks.list {
		if fn(g, source, target, kind) {
			return true
		}
	}
	return false
}

var packDodgeHooks packHooks[func(g *room, source, target int)]

// packOnDodge 登记杀被抵消后的效果（雷击这类「当你打出发时」）。
func packOnDodge(fn func(g *room, source, target int)) { packDodgeHooks.add(fn) }

func (g *room) packDodge(source, target int) {
	for _, fn := range packDodgeHooks.list {
		fn(g, source, target)
	}
}

var packNullifyBlockedHooks packHooks[func(g *room, source int) bool]

// packOnNullifyBlocked 登记「锦囊牌不能被抵消」的效果，source 为锦囊的使用者。
func packOnNullifyBlocked(fn func(g *room, source int) bool) { packNullifyBlockedHooks.add(fn) }

func (g *room) packNullifyBlocked(source int) bool {
	for _, fn := range packNullifyBlockedHooks.list {
		if fn(g, source) {
			return true
		}
	}
	return false
}

/* ---------- 判定 ---------- */

var packJudgeReplacedHooks packHooks[func(g *room, owner, seat int, c card)]

// packOnJudgeReplaced 登记改判后的效果：owner 用 c 替换了 seat 的判定牌。
func packOnJudgeReplaced(fn func(g *room, owner, seat int, c card)) { packJudgeReplacedHooks.add(fn) }

func (g *room) packJudgeReplaced(owner, seat int, c card) {
	for _, fn := range packJudgeReplacedHooks.list {
		fn(g, owner, seat, c)
	}
}

var packJudgeDoneHooks packHooks[func(g *room, seat int, judged card) bool]

// packOnJudgeDone 登记判定牌结算时的效果。返回 true 表示这张判定牌已被处理（获得、置于他处）。
func packOnJudgeDone(fn func(g *room, seat int, judged card) bool) { packJudgeDoneHooks.add(fn) }

func (g *room) packJudgeDone(seat int, judged card) bool {
	for _, fn := range packJudgeDoneHooks.list {
		if fn(g, seat, judged) {
			return true
		}
	}
	return false
}

/* ---------- 濒死与阵亡 ---------- */

var packDyingHooks packHooks[func(g *room, source, target int) []pendingState]

// packOnDying 登记濒死时、桃的救援窗口之前的询问（由其他角色发动的补益、仁心等）。
// 返回 {Kind: "skill-prompt", SkillPrompt: &spec} 形式的步骤。
func packOnDying(fn func(g *room, source, target int) []pendingState) { packDyingHooks.add(fn) }

func (g *room) packDying(source, target int) []pendingState {
	var steps []pendingState
	for _, fn := range packDyingHooks.list {
		steps = append(steps, fn(g, source, target)...)
	}
	return steps
}

var packCanSaveHooks packHooks[func(g *room, seat, dying int) bool]

// packOnCanSave 登记不靠手牌的救援手段（涅槃、伏枥这类由自己发动的限定技）。
// 配套的按钮用 registerPackSkill 登记并在 Actions 里判断 g.PendingKind == "dying"。
func packOnCanSave(fn func(g *room, seat, dying int) bool) { packCanSaveHooks.add(fn) }

func (g *room) packCanSave(seat, dying int) bool {
	for _, fn := range packCanSaveHooks.list {
		if fn(g, seat, dying) {
			return true
		}
	}
	return false
}

var packDeathCleanupHooks packHooks[func(g *room, target int)]

// packOnDeathCleanup 登记角色阵亡时的清理（回收与他相关的标记和牌），总会全部执行。
func packOnDeathCleanup(fn func(g *room, target int)) { packDeathCleanupHooks.add(fn) }

func (g *room) packDeathCleanup(target int) {
	for _, fn := range packDeathCleanupHooks.list {
		fn(g, target)
	}
}

var packDeathHooks packHooks[func(g *room, killer, target int) bool]

// packOnDeath 登记阵亡时的询问（节命、追忆这类）。返回 true 表示已发起询问并接管了后续结算：
// 处理函数须把 {Kind: "finish-death", Source: killer, Target: target} 排在队首，
// 并用 AllowDead 的 askPrompt 询问阵亡角色。第一个接管的生效。
func packOnDeath(fn func(g *room, killer, target int) bool) { packDeathHooks.add(fn) }

func (g *room) packDeath(killer, target int) bool {
	for _, fn := range packDeathHooks.list {
		if fn(g, killer, target) {
			return true
		}
	}
	return false
}

/* ---------- 数值修正 ---------- */

var packDistanceHooks packHooks[func(g *room, from, to int) int]

// packOnDistance 登记距离增减，结果累加后再受「最小为 1」的限制。
func packOnDistance(fn func(g *room, from, to int) int) { packDistanceHooks.add(fn) }

func (g *room) packDistance(from, to int) int {
	sum := 0
	for _, fn := range packDistanceHooks.list {
		sum += fn(g, from, to)
	}
	return sum
}

var packSlashRangeHooks packHooks[func(g *room, seat int, played card, other int) (inRange, ruled bool)]

// packOnSlashRange 登记「这张杀的攻击范围」的改写。ruled 为 true 表示由这条规则决定是否在范围内（inRange），
// 此时不再按武器范围与距离判断；ruled 为 false 时沿用标准规则。
func packOnSlashRange(fn func(g *room, seat int, played card, other int) (inRange, ruled bool)) {
	packSlashRangeHooks.add(fn)
}

// packSlashRange 返回 (是否在攻击范围内, 是否已有规则判定)。
func (g *room) packSlashRange(seat int, played card, other int) (bool, bool) {
	for _, fn := range packSlashRangeHooks.list {
		if inRange, ruled := fn(g, seat, played, other); ruled {
			return inRange, true
		}
	}
	return false, false
}

var packSlashTargetsHooks packHooks[func(g *room, seat int, kind string) int]

// packOnSlashTargets 登记使用杀时可额外指定的目标数。
func packOnSlashTargets(fn func(g *room, seat int, kind string) int) { packSlashTargetsHooks.add(fn) }

func (g *room) packSlashTargets(seat int, kind string) int {
	sum := 0
	for _, fn := range packSlashTargetsHooks.list {
		sum += fn(g, seat, kind)
	}
	return sum
}

var packTargetBlockedHooks packHooks[func(g *room, seat int, played card, other int) bool]

// packOnTargetBlocked 登记「某角色不能成为某牌的目标」。played 为生效后的牌。
func packOnTargetBlocked(fn func(g *room, seat int, played card, other int) bool) {
	packTargetBlockedHooks.add(fn)
}

func (g *room) packTargetBlocked(seat int, played card, other int) bool {
	for _, fn := range packTargetBlockedHooks.list {
		if fn(g, seat, played, other) {
			return true
		}
	}
	return false
}

var packCardNoRangeHooks packHooks[func(g *room, seat int, c card) bool]

// packOnCardNoRange 登记「使用的牌无距离限制」。
func packOnCardNoRange(fn func(g *room, seat int, c card) bool) { packCardNoRangeHooks.add(fn) }

func (g *room) packCardNoRange(seat int, c card) bool {
	for _, fn := range packCardNoRangeHooks.list {
		if fn(g, seat, c) {
			return true
		}
	}
	return false
}

var (
	packPlayableHooks    packHooks[func(g *room, seat int, c card) string]
	packPlayableFallback packHooks[func(g *room, seat int, c card) string]
)

// packOnPlayableAs 登记牌的转化用法，在标准规则之前判断；返回 "" 表示按标准规则处理。
// fallback 为 true 时改为在标准规则不能用之后才判断。
func packOnPlayableAs(fallback bool, fn func(g *room, seat int, c card) string) {
	if fallback {
		packPlayableFallback.add(fn)
		return
	}
	packPlayableHooks.add(fn)
}

func (g *room) packPlayableAs(fallback bool, seat int, c card) string {
	hooks := &packPlayableHooks
	if fallback {
		hooks = &packPlayableFallback
	}
	for _, fn := range hooks.list {
		if kind := fn(g, seat, c); kind != "" {
			return kind
		}
	}
	return ""
}

var packHandLimitHooks packHooks[func(g *room, seat int) int]

// packOnHandLimit 登记手牌上限增减。
func packOnHandLimit(fn func(g *room, seat int) int) { packHandLimitHooks.add(fn) }

func (g *room) packHandLimit(seat int) int {
	sum := 0
	for _, fn := range packHandLimitHooks.list {
		sum += fn(g, seat)
	}
	return sum
}

var packDiscardExemptHooks packHooks[func(g *room, seat, cardID int) bool]

// packOnDiscardExempt 登记弃牌阶段不计入手牌上限的牌。
func packOnDiscardExempt(fn func(g *room, seat, cardID int) bool) { packDiscardExemptHooks.add(fn) }

func (g *room) packDiscardExempt(seat, cardID int) bool {
	for _, fn := range packDiscardExemptHooks.list {
		if fn(g, seat, cardID) {
			return true
		}
	}
	return false
}

var packUnlimitedSlashHooks packHooks[func(g *room, seat int) bool]

// packOnUnlimitedSlash 登记令使用杀无次数限制的效果。
func packOnUnlimitedSlash(fn func(g *room, seat int) bool) { packUnlimitedSlashHooks.add(fn) }

func (g *room) packUnlimitedSlash(seat int) bool {
	for _, fn := range packUnlimitedSlashHooks.list {
		if fn(g, seat) {
			return true
		}
	}
	return false
}

var packAttackRangeHooks packHooks[func(g *room, seat int) (int, bool)]

// packOnAttackRange 登记攻击范围的改写，返回 ok 为 true 时采用该值（seatLimit 表示无限）。
func packOnAttackRange(fn func(g *room, seat int) (int, bool)) { packAttackRangeHooks.add(fn) }

func (g *room) packAttackRange(seat int) (int, bool) {
	for _, fn := range packAttackRangeHooks.list {
		if value, ok := fn(g, seat); ok {
			return value, true
		}
	}
	return 0, false
}

var (
	packWineUnlimitedHooks packHooks[func(g *room, seat int) (bool, string)]
	packWineBlockedHooks   packHooks[func(g *room, seat int) (bool, string)]
)

// packOnWine 登记酒的使用限制：unlimited 为 true 表示使用酒无次数限制；reason 非空表示当前不能使用酒。
func packOnWine(unlimited bool, fn func(g *room, seat int) (bool, string)) {
	if unlimited {
		packWineUnlimitedHooks.add(fn)
		return
	}
	packWineBlockedHooks.add(fn)
}

func (g *room) packWineUnlimited(seat int) bool {
	for _, fn := range packWineUnlimitedHooks.list {
		if ok, _ := fn(g, seat); ok {
			return true
		}
	}
	return false
}

func (g *room) packWineBlocked(seat int) string {
	for _, fn := range packWineBlockedHooks.list {
		if _, reason := fn(g, seat); reason != "" {
			return reason
		}
	}
	return ""
}

// packTag 是本回合内「每回合限一次」的计数写法：counters 记住 TurnNumber+1，与本回合比较。
func packTurnMark(g *room, seat int, key string) bool {
	return g.Players[seat].Counters[key] == g.TurnNumber+1
}

// packMarkTurn 记下本回合已发动过，返回之前是否已经记过。
func packMarkTurn(g *room, seat int, key string) bool {
	p := &g.Players[seat]
	if packTurnMark(g, seat, key) {
		return true
	}
	p.mark(key, g.TurnNumber+1)
	return false
}
