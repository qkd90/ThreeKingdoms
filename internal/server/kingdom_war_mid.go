package server

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

// 国战中段武将使用独立技能 ID。只有文本与既有结算完全一致的技能才登记别名。
const (
	kwMidShengxi   = "guo_2061_1"
	kwMidShoucheng = "guo_2061_2"
	kwMidXunxun    = "guo_2062_1"
	kwMidWangxi    = "guo_2062_2"
	kwMidYicheng   = "guo_2063_1"
	kwMidMashu     = "guo_2064_1"
	kwMidQianxi    = "guo_2064_2"
	kwMidTuntian   = "guo_2065_1"
	kwMidZiliang   = "guo_2065_2"
	kwMidJixi      = "guo_2065_3"
	kwMidJiang     = "guo_2066_1"
	kwMidYingyang  = "guo_2066_2"
	kwMidHunshang  = "guo_2066_3"
	kwMidHengzheng = "guo_2067_1"
	kwMidBaoling   = "guo_2067_2"
	kwMidQianhuan  = "guo_2068_1"
	kwMidHengjiang = "guo_2069_1"
	kwMidGuixiu    = "guo_2070_1"
	kwMidCunsi     = "guo_2070_2"
	kwMidDuanxie   = "guo_2071_1"
	kwMidFenming   = "guo_2071_2"
	kwMidChuanxin  = "guo_2072_1"
	kwMidFengshi   = "guo_2072_2"
	kwMidHuyuan    = "guo_2073_1"
	kwMidHeyi      = "guo_2073_2"
	kwMidShangyi   = "guo_2074_1"
	kwMidNiaoxiang = "guo_2074_2"
	kwMidTiaoxin   = "guo_2075_1"
	kwMidYizhi     = "guo_2075_2"
	kwMidTianfu    = "guo_2075_3"
	kwMidXiongsuan = "guo_2076_1"
	kwMidZhiyu     = "guo_2077_1"
	kwMidQice      = "guo_2077_2"
	kwMidJili      = "guo_2078_1"
	kwMidDiaodu    = "guo_2079_1"
	kwMidDiancai   = "guo_2079_2"
	kwMidXuanhuo   = "guo_2080_1"
	kwMidEnyuan    = "guo_2080_2"
	kwMidFudi      = "guo_2081_1"
	kwMidCongjian  = "guo_2081_2"
	kwMidXuanlve   = "guo_2082_1"
	kwMidYongjin   = "guo_2082_2"

	kwMidYongjue = "guo_2070_yongjue"

	kwMidRemovedMain = "guo_mid_removed_main"
	kwMidRemovedSub  = "guo_mid_removed_sub"
)

const (
	kwMidHandCount = "kw-mid-hand-count"
	kwMidHandOnly  = "kw-mid-hand-only"
	kwMidZone      = "kw-mid-zone:"
	kwMidLossPhase = "kw-mid-loss-phase"
	kwMidLossCount = "kw-mid-loss-count"
	kwMidLossSeen  = "kw-mid-loss-seen:"
	kwMidJiliTurn  = "kw-mid-jili-turn"
	kwMidJiliCount = "kw-mid-jili-count"
	kwMidJiliSeen  = "kw-mid-jili-seen:"
)

func kwMidSkill(g *room, seat int, id string) bool {
	return g.KingdomWar != nil && seat >= 0 && seat < g.seatCount() && g.alive(seat) && g.kwShuSkill(seat, id)
}

// 主将技、副将技不能因另一张武将牌或获得技能而错位生效。
func kwMidRoleSkill(g *room, seat int, roleID, skillID string, secondary bool) bool {
	if g.KingdomWar == nil || seat < 0 || seat >= g.seatCount() || !g.alive(seat) || !kwMidSkill(g, seat, skillID) {
		return false
	}
	p := &g.Players[seat]
	if secondary {
		return p.SubRole == roleID && p.SubRevealed
	}
	return p.Role == roleID && p.MainRevealed
}

func kwMidHasRole(p *player, id string) bool { return p.Role == id || p.SubRole == id }

func kwMidHasSub(p *player) bool {
	return p.SubRole != "" && p.SubRole != kwMidRemovedSub && p.Counters["kw-mid-removed-sub"] == 0 && roleByID(p.SubRole) != nil
}

func kwMidHasMain(p *player) bool {
	return p.Role != "" && p.Role != kwMidRemovedMain && p.Counters["kw-mid-removed-main"] == 0 && roleByID(p.Role) != nil
}

func kwMidZoneKey(id int) string { return kwMidZone + strconv.Itoa(id) }

// 核心失牌钩子不直接携带原区域。这里保存上一动作的公开/私有牌区快照，
// 旋略因此只响应装备区失牌，不会把从手中使用或弃置装备误算进去。
func kwMidSyncZones(g *room, seat int) {
	if seat < 0 || seat >= g.seatCount() {
		return
	}
	p := &g.Players[seat]
	for key := range p.Counters {
		if strings.HasPrefix(key, kwMidZone) {
			delete(p.Counters, key)
		}
	}
	for _, c := range p.Hand {
		p.mark(kwMidZoneKey(c.ID), 1)
	}
	for _, c := range p.equipment() {
		p.mark(kwMidZoneKey(c.ID), 2)
	}
	for _, c := range p.Delayed {
		p.mark(kwMidZoneKey(c.ID), 3)
	}
}

func kwMidSyncAllZones(g *room) {
	for seat := range g.seatCount() {
		kwMidSyncZones(g, seat)
	}
}

func kwMidOfferShoucheng(g *room, lostSeat int) {
	if g.Turn == lostSeat || !g.alive(lostSeat) {
		return
	}
	for _, holder := range g.livingTargets(func(seat int) bool {
		return kwMidSkill(g, seat, kwMidShoucheng) && g.kingdomWarSameTeam(seat, lostSeat)
	}) {
		g.queuePrompt(promptSpec{Key: kwMidShoucheng, Name: "守成", Seat: holder, Source: holder, Aim: lostSeat, Skip: true,
			Text: fmt.Sprintf("%s 于回合外失去最后的手牌，可令其摸一张牌", g.battleLogName(lostSeat))})
	}
}

// 旧手牌编号用于识别“失去最后手牌后立即由连营等效果摸牌”的情形。
func kwMidTrackHand(g *room, seat, lostID int) {
	if seat < 0 || seat >= g.seatCount() {
		return
	}
	p := &g.Players[seat]
	before := p.Counters[kwMidHandCount] - 1
	zone := p.Counters[kwMidZoneKey(lostID)]
	oldRemaining := 0
	for _, c := range p.Hand {
		if p.Counters[kwMidZoneKey(c.ID)] == 1 {
			oldRemaining++
		}
	}
	lostLast := lostID > 0 && before > 0 && (zone == 1 || zone == 0 && len(p.Hand) == 0) && oldRemaining == 0
	if lostID > 0 && before == 1 && p.Counters[kwMidHandOnly] > 0 && len(p.Hand) > 0 &&
		!slices.ContainsFunc(p.Hand, func(c card) bool { return c.ID == p.Counters[kwMidHandOnly] }) {
		lostLast = true
	}
	p.mark(kwMidHandCount, len(p.Hand)+1)
	if len(p.Hand) == 1 {
		p.mark(kwMidHandOnly, p.Hand[0].ID)
	} else {
		p.mark(kwMidHandOnly, 0)
	}
	if lostID > 0 {
		p.mark(kwMidZoneKey(lostID), 0)
	}
	for _, c := range p.Hand {
		p.mark(kwMidZoneKey(c.ID), 1)
	}
	if lostLast {
		kwMidOfferShoucheng(g, seat)
	}
}

func kwMidNotePhaseLoss(g *room, seat int, cards ...card) {
	if g.KingdomWar == nil || seat < 0 || seat >= g.seatCount() || g.TablePhase != "play" {
		return
	}
	p := &g.Players[seat]
	phase := g.PhaseNumber + 1
	if p.Counters[kwMidLossPhase] != phase {
		p.mark(kwMidLossPhase, phase)
		p.mark(kwMidLossCount, 0)
	}
	for _, c := range cards {
		if c.ID <= 0 {
			continue
		}
		key := kwMidLossSeen + strconv.Itoa(c.ID)
		if p.Counters[key] == phase {
			continue
		}
		p.mark(key, phase)
		p.mark(kwMidLossCount, p.Counters[kwMidLossCount]+1)
	}
}

func kwMidCardsText(g *room, seat int, cards []card) string {
	faces := make([]string, 0, len(cards))
	for _, c := range cards {
		faces = append(faces, battleLogFace("「"+cardByID(c.Kind).Name+"」", g.effectiveSuit(seat, c), c.rank()))
	}
	return strings.Join(faces, "、")
}

func kwMidPrivate(g *room, seat int, message string) {
	g.PrivateLog = append(g.PrivateLog, privateLogEntry{Seat: seat, After: g.LogOffset + len(g.Log), Message: message + "（仅自己可见）"})
}

func kwMidCheapest(cards []card, count int) []card {
	pool := slices.Clone(cards)
	slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
	return pool[:min(count, len(pool))]
}

func kwMidLowestPrompt(g *room, spec promptSpec) []card {
	return g.aiPromptMaterial(spec, max(1, spec.MinCards), false)
}

func kwMidDrawable(g *room) bool { return len(g.Deck)+len(g.Discard) > 0 }

func kwMidContinueDraw(g *room, seat int) {
	if g.Phase != playing || !g.alive(seat) {
		return
	}
	if g.Pending || len(g.PendingQueue) > 0 || len(g.PromptChain) > 0 {
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-play-start", Target: seat})
		return
	}
	g.enterPlayPhase(seat)
}

// 交给牌也遵守国战空城：回合外获得的牌先置于武将牌上。
func kwMidGive(g *room, from, to int, skill string, cards ...card) {
	if len(cards) == 0 || from < 0 || to < 0 || !g.alive(to) {
		return
	}
	if g.Turn != to && g.kwShuSkill(to, kwShuKongcheng) {
		stored := make([]card, 0, len(cards))
		for _, c := range cards {
			c = c.physical()
			c.ConvertedBy = kwShuKongcheng
			stored = append(stored, c)
		}
		g.Players[to].Fields = append(g.Players[to].Fields, stored...)
		g.recordCombat(combatEvent{Type: "reveal", Source: to, Target: to, Skill: kwShuKongcheng, Detail: "回合外获得的牌置于武将牌上"}, stored...)
	} else {
		g.receiveCards(to, cards...)
	}
	g.receivedFrom(to, from, len(cards))
	g.recordCombat(combatEvent{Type: "give", Source: from, Target: to, Skill: skill, Count: len(cards)})
	kwMidSyncAllZones(g)
}

func kwMidRemoveFromOwner(g *room, owner, target int, c card) bool {
	if !g.removeAreaCard(target, c) {
		return false
	}
	g.discardCards(owner, target, c)
	g.onCardLost(target, c)
	g.luoying(target, c)
	g.noteDiscarded(target, c)
	kwMidSyncZones(g, target)
	return true
}

// 对别人的手牌只提供随机选项；自己的牌则可以选择具体牌，避免泄露手牌。
func kwMidDiscardSpec(g *room, owner, target int, key, skill string, optional bool) (promptSpec, bool) {
	if owner < 0 || target < 0 || !g.alive(owner) || !g.alive(target) {
		return promptSpec{}, false
	}
	p := &g.Players[target]
	spec := promptSpec{Key: key, Name: skill, Seat: owner, Source: owner, Aim: target, Skip: optional,
		Text: fmt.Sprintf("选择弃置 %s 的一张牌", g.battleLogName(target))}
	if owner == target {
		if len(p.handAndGear()) == 0 {
			return promptSpec{}, false
		}
		spec.Equipment, spec.MinCards, spec.MaxCards = true, 1, 1
		return spec, true
	}
	if len(p.Hand) > 0 {
		spec.Options = append(spec.Options, "随机弃置手牌")
	}
	for _, c := range p.equipment() {
		if !g.discardProtected(owner, target, c) {
			spec.Options = append(spec.Options, "弃置装备:"+strconv.Itoa(c.ID))
		}
	}
	if len(spec.Options) == 0 {
		return promptSpec{}, false
	}
	spec.OptionCards = make(map[string]int)
	for _, option := range spec.Options {
		spec.OptionCards[option] = 0
	}
	return spec, true
}

func kwMidDiscardAnswer(g *room, a promptAnswer, skill string) bool {
	if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) {
		return false
	}
	owner, target := a.Seat, a.Aim
	if owner == target {
		if len(a.Cards) != 1 {
			return false
		}
		g.takeSkillCards(owner, a.Cards)
		g.record(fmt.Sprintf("%s 因「%s」弃置自己的一张牌", g.battleLogName(owner), skill))
		kwMidSyncZones(g, owner)
		return true
	}
	p := &g.Players[target]
	var c card
	switch {
	case a.Option == "随机弃置手牌" && len(p.Hand) > 0:
		c = p.Hand[rand.IntN(len(p.Hand))]
	case strings.HasPrefix(a.Option, "弃置装备:"):
		id, err := strconv.Atoi(strings.TrimPrefix(a.Option, "弃置装备:"))
		if err != nil {
			return false
		}
		index := slices.IndexFunc(p.equipment(), func(equipment card) bool { return equipment.ID == id })
		if index < 0 || g.discardProtected(owner, target, p.equipment()[index]) {
			return false
		}
		c = p.equipment()[index]
	default:
		return false
	}
	if kwMidRemoveFromOwner(g, owner, target, c) {
		g.record(fmt.Sprintf("%s 因「%s」弃置 %s 的一张牌", g.battleLogName(owner), skill, g.battleLogName(target)))
		return true
	}
	return false
}

func kwMidDiscardAI(g *room, spec promptSpec) promptAnswer {
	a := promptAnswer{Declined: spec.Skip && spec.Seat != spec.Aim && g.sameTeam(spec.Seat, spec.Aim)}.base(spec)
	if a.Declined {
		return a
	}
	if spec.Seat == spec.Aim {
		a.Cards = kwMidLowestPrompt(g, spec)
		return a
	}
	bestValue := -1
	for _, option := range spec.Options {
		if !strings.HasPrefix(option, "弃置装备:") {
			continue
		}
		id, _ := strconv.Atoi(strings.TrimPrefix(option, "弃置装备:"))
		for _, c := range g.Players[spec.Aim].equipment() {
			if c.ID != id {
				continue
			}
			value := aiCardValue(c)
			if g.sameTeam(spec.Seat, spec.Aim) {
				value = -value
			}
			if bestValue < 0 || value > bestValue {
				bestValue = value
				a.Option = option
			}
		}
	}
	if a.Option == "" && slices.Contains(spec.Options, "随机弃置手牌") {
		a.Option = "随机弃置手牌"
	}
	return a
}

// 队列是存活角色行动顺序上相连的同势力角色，且至少包含两名角色。
func kwMidQueue(g *room, holder, member int) bool {
	if holder < 0 || member < 0 || !g.alive(holder) || !g.alive(member) || !g.kingdomWarSameTeam(holder, member) {
		return false
	}
	hasAdjacent := g.alive(g.nextAliveSeat(holder)) && g.kingdomWarSameTeam(holder, g.nextAliveSeat(holder)) ||
		g.alive(g.yj1PrevSeat(holder)) && g.kingdomWarSameTeam(holder, g.yj1PrevSeat(holder))
	if !hasAdjacent {
		return false
	}
	if holder == member {
		return true
	}
	for _, step := range []func(int) int{g.nextAliveSeat, g.yj1PrevSeat} {
		current := holder
		for range g.seatCount() {
			current = step(current)
			if current < 0 || current == holder || !g.kingdomWarSameTeam(holder, current) {
				break
			}
			if current == member {
				return true
			}
		}
	}
	return false
}

func kwMidSiege(g *room, holder, source, target int) bool {
	if holder < 0 || source < 0 || target < 0 || !g.alive(target) {
		return false
	}
	left, right := g.yj1PrevSeat(target), g.nextAliveSeat(target)
	if left < 0 || right < 0 || left == right || !g.kingdomWarSameTeam(left, right) || g.kingdomWarSameTeam(left, target) {
		return false
	}
	return (holder == left || holder == right) && (source == left || source == right)
}

func kwMidRoleFish(roleID string, secondary bool) int {
	role := roleByID(roleID)
	if role == nil || roleID == kwMidRemovedMain || roleID == kwMidRemovedSub {
		return 0
	}
	fish := role.HPFish
	if fish <= 0 {
		fish = role.HP
	}
	if roleID == "guo_2065" && !secondary || (roleID == "guo_2066" || roleID == "guo_2075") && secondary {
		fish--
	}
	return fish
}

func kwMidSyncFishBlock(p *player) {
	mainRole, subRole := roleByID(p.Role), roleByID(p.SubRole)
	if mainRole == nil || subRole == nil || p.Role == kwMidRemovedMain || p.SubRole == kwMidRemovedSub {
		return
	}
	_, staticHalf := kingdomWarMaxHP(mainRole, subRole)
	modifiedHalf := (kwMidRoleFish(p.Role, false)+kwMidRoleFish(p.SubRole, true))%2 != 0
	blocked := staticHalf && !modifiedHalf
	if blocked && !p.YinYangFishEarned {
		// 阻止核心按未考虑主副将技的静态文本误发阴阳鱼。
		p.YinYangFishEarned = true
		p.YinYangFish = false
		p.mark("kw-mid-fish-blocked", 1)
	} else if !blocked && p.Counters["kw-mid-fish-blocked"] != 0 {
		p.YinYangFishEarned = false
		delete(p.Counters, "kw-mid-fish-blocked")
	}
}

func kwMidSyncFishReveal(p *player) {
	if p.YinYangFishEarned || !p.MainRevealed || !p.SubRevealed || !kwMidHasMain(p) || !kwMidHasSub(p) {
		return
	}
	if (kwMidRoleFish(p.Role, false)+kwMidRoleFish(p.SubRole, true))%2 != 0 {
		p.YinYangFish, p.YinYangFishEarned = true, true
	}
}

func kwMidSyncInitialHP(g *room) {
	if g.KingdomWar == nil {
		return
	}
	for seat := range g.seatCount() {
		p := &g.Players[seat]
		if p.ID == 0 || !kwMidHasMain(p) || !kwMidHasSub(p) {
			continue
		}
		fish := kwMidRoleFish(p.Role, false) + kwMidRoleFish(p.SubRole, true)
		p.MaxHP = max(1, fish/2)
		p.HP = p.MaxHP
		kwMidSyncFishBlock(p)
	}
}

func kwMidClearRolePrelight(p *player, roleID string) {
	role := roleByID(roleID)
	if role == nil {
		return
	}
	for _, skill := range role.Skills {
		p.PrelightSkills = slices.DeleteFunc(p.PrelightSkills, func(id string) bool { return id == skill.ID })
	}
}

// 移除后以无技能、已明置的内部占位保留存档结构；技能、预亮和“有副将”检查均视其为不存在。
func kwMidRemoveRole(g *room, seat int, secondary bool, skill string) string {
	p := &g.Players[seat]
	roleID, position := p.Role, "主将"
	if secondary {
		roleID, position = p.SubRole, "副将"
	}
	if roleByID(roleID) == nil || roleID == kwMidRemovedMain || roleID == kwMidRemovedSub {
		return ""
	}
	kwMidClearRolePrelight(p, roleID)
	if secondary {
		p.SubRole, p.SubRevealed = kwMidRemovedSub, true
		p.mark("kw-mid-removed-sub", 1)
	} else {
		p.Role, p.MainRevealed = kwMidRemovedMain, true
		p.mark("kw-mid-removed-main", 1)
	}
	g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Role: roleID, Skill: skill, Detail: "移除" + position})
	g.record(fmt.Sprintf("%s 因「%s」移除%s %s", g.battleLogName(seat), skillCatalog[skill].Name, position, roleByID(roleID).Name))
	return roleID
}

func kwMidOfferGuixiuRemove(g *room, seat int, removedRole string) {
	if removedRole != "guo_2070" || !g.alive(seat) {
		return
	}
	g.askPrompt(promptSpec{Key: kwMidGuixiu + "-remove", Name: "闺秀", Seat: seat, Source: seat, Skip: true,
		Text: "此武将牌被移除，可回复1点体力"})
}

func kwMidChangeCandidates(g *room, seat int) []string {
	p := &g.Players[seat]
	if !kwMidHasSub(p) {
		return nil
	}
	kingdom := p.Faction
	if kingdom == "" {
		if main := roleByID(p.Role); main != nil {
			kingdom = main.Kingdom
		}
	}
	var candidates []string
	for _, id := range g.availableHeroes() {
		role := roleByID(id)
		if role == nil || role.Kingdom != kingdom {
			continue
		}
		used := false
		for other := range g.seatCount() {
			if g.Players[other].Role == id || g.Players[other].SubRole == id {
				used = true
				break
			}
		}
		if !used {
			candidates = append(candidates, id)
		}
	}
	rand.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
	return candidates[:min(3, len(candidates))]
}

func kwMidOfferChange(g *room, seat, source int, skill string) {
	candidates := kwMidChangeCandidates(g, seat)
	if len(candidates) == 0 {
		return
	}
	spec := promptSpec{Key: "kw-mid-change-sub", Name: "变更副将", Seat: seat, Source: source, CardKind: skill,
		Text: "选择一名同势力武将作为新的暗置副将"}
	for key := range g.Players[seat].Counters {
		if strings.HasPrefix(key, "kw-mid-change-option:") {
			delete(g.Players[seat].Counters, key)
		}
	}
	for _, id := range candidates {
		spec.Options = append(spec.Options, roleByID(id).Name+"|"+id)
		g.Players[seat].mark("kw-mid-change-option:"+id, 1)
	}
	g.askPrompt(spec)
}

func kwMidOfferOptionalChange(g *room, seat, source int, skill string) {
	if len(kwMidChangeCandidates(g, seat)) == 0 {
		return
	}
	g.askPrompt(promptSpec{Key: "kw-mid-change-offer", Name: skillCatalog[skill].Name, Seat: seat, Source: source, CardKind: skill,
		Options: []string{"变更副将"}, OptionCards: map[string]int{"变更副将": 0}, Skip: true, Text: "可以变更副将"})
}

func kwMidChangeSub(g *room, seat int, option string) bool {
	parts := strings.Split(option, "|")
	id := parts[len(parts)-1]
	role := roleByID(id)
	p := &g.Players[seat]
	if role == nil || p.Counters["kw-mid-change-option:"+id] == 0 {
		return false
	}
	oldID := p.SubRole
	oldFish := kwMidRoleFish(p.Role, false) + kwMidRoleFish(oldID, true)
	newFish := kwMidRoleFish(p.Role, false) + kwMidRoleFish(id, true)
	oldMax := max(1, oldFish/2)
	newMax := max(1, newFish/2)
	kwMidClearRolePrelight(p, oldID)
	p.SubRole, p.SubRevealed = id, false
	for _, skill := range role.Skills {
		p.PrelightSkills = append(p.PrelightSkills, skill.ID)
	}
	p.MaxHP = max(1, p.MaxHP+newMax-oldMax)
	p.HP = min(p.HP, p.MaxHP)
	kwMidSyncFishBlock(p)
	for key := range p.Counters {
		if strings.HasPrefix(key, "kw-mid-change-option:") {
			delete(p.Counters, key)
		}
	}
	g.record(fmt.Sprintf("%s 将副将变更为暗置的 %s", g.battleLogName(seat), role.Name))
	g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Role: id, Detail: "变更副将"})
	return true
}

/* ---------- 蒋琬费祎：生息、守成 ---------- */

func kwMidRegisterJiangwan() {
	packOn("discard", kwMidShengxi, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !kwMidSkill(g, seat, kwMidShengxi) || p.Counters["kw-mid-damage-turn"] == g.TurnNumber+1 {
			return nil
		}
		return []promptSpec{{Key: kwMidShengxi, Name: "生息", Seat: seat, Source: seat, Skip: true,
			Text: "本回合未造成伤害，可在弃牌阶段开始时摸两张牌"}}
	})
	registerPrompt(kwMidShengxi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwMidSkill(g, a.Seat, kwMidShengxi) || g.Players[a.Seat].Counters["kw-mid-damage-turn"] == g.TurnNumber+1 {
				return
			}
			g.announceSkill(a.Seat, kwMidShengxi)
			g.draw(a.Seat, 2)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !kwMidDrawable(g)}.base(spec), true
		},
	})
	registerPrompt(kwMidShoucheng, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwMidSkill(g, a.Seat, kwMidShoucheng) || !g.alive(a.Aim) || g.Turn == a.Aim ||
				!g.kingdomWarSameTeam(a.Seat, a.Aim) {
				return
			}
			g.announceSkill(a.Seat, kwMidShoucheng)
			g.draw(a.Aim, 1)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !kwMidDrawable(g)}.base(spec), true
		},
	})
}

/* ---------- 李典：恂恂、忘隙 ---------- */

func kwMidXunxunPlace(g *room, seat int, pool []card, top int) {
	if len(pool) == 0 || !g.alive(seat) {
		return
	}
	spec := promptSpec{Key: kwMidXunxun + "-place", Name: "恂恂", Seat: seat, Source: seat, Pool: pool, PoolOwned: true,
		Amount: top, MinCards: 1, MaxCards: 1, Text: "依次将两张牌置于牌堆顶，其余牌置于牌堆底；后置于顶的牌更靠近牌堆顶"}
	remainingTop := 2 - top
	if top < 2 {
		spec.Options = append(spec.Options, "置于牌堆顶")
	}
	if len(pool) > remainingTop {
		spec.Options = append(spec.Options, "置于牌堆底")
	}
	spec.OptionCards = map[string]int{}
	for _, option := range spec.Options {
		spec.OptionCards[option] = 1
	}
	g.askPrompt(spec)
}

func kwMidRegisterLidian() {
	packOn("draw-start", kwMidXunxun, func(g *room, seat int) []promptSpec {
		if !kwMidSkill(g, seat, kwMidXunxun) || len(g.Deck)+len(g.Discard) == 0 {
			return nil
		}
		return []promptSpec{{Key: kwMidXunxun, Name: "恂恂", Seat: seat, Source: seat, Skip: true,
			Text: "可观看牌堆顶四张牌，将其中两张置于牌堆顶，其余置于牌堆底，然后正常摸牌"}}
	})
	registerPrompt(kwMidXunxun, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwMidSkill(g, a.Seat, kwMidXunxun) {
				return
			}
			var pool []card
			for range 4 {
				c, ok := g.takeTop()
				if !ok {
					break
				}
				pool = append(pool, c)
			}
			if len(pool) == 0 {
				return
			}
			g.announceSkill(a.Seat, kwMidXunxun)
			g.record(fmt.Sprintf("%s 发动「恂恂」，观看牌堆顶 %d 张牌", g.battleLogName(a.Seat), len(pool)))
			kwMidPrivate(g, a.Seat, "恂恂观看："+kwMidCardsText(g, a.Seat, pool))
			kwMidXunxunPlace(g, a.Seat, pool, 0)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(spec), true },
	})
	registerPrompt(kwMidXunxun+"-place", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 {
				return
			}
			c := a.Cards[0]
			top := a.Amount
			switch a.Option {
			case "置于牌堆顶":
				if top >= 2 {
					return
				}
				g.Deck = append(g.Deck, c)
				top++
			case "置于牌堆底":
				if len(a.Pool) <= 2-top {
					return
				}
				g.Deck = append([]card{c}, g.Deck...)
			default:
				return
			}
			rest := slices.DeleteFunc(slices.Clone(a.Pool), func(other card) bool { return other.ID == c.ID })
			kwMidXunxunPlace(g, a.Seat, rest, top)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			pool := slices.Clone(spec.Pool)
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			a := promptAnswer{}.base(spec)
			if len(pool) == 0 {
				return a, false
			}
			if slices.Contains(spec.Options, "置于牌堆底") {
				a.Option, a.Cards = "置于牌堆底", pool[:1]
			} else {
				a.Option, a.Cards = "置于牌堆顶", pool[len(pool)-1:]
			}
			return a, true
		},
	})
	registerPrompt(kwMidWangxi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwMidSkill(g, a.Seat, kwMidWangxi) || a.Aim < 0 || a.Aim == a.Seat || !g.alive(a.Aim) {
				return
			}
			g.announceSkill(a.Seat, kwMidWangxi)
			g.draw(a.Seat, 1)
			g.draw(a.Aim, 1)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			need := g.aiCardNeed(spec.Seat)
			other := g.aiCardNeed(spec.Aim)
			invoke := kwMidDrawable(g) && (g.sameTeam(spec.Seat, spec.Aim) || need >= other+.35)
			return promptAnswer{Declined: !invoke}.base(spec), true
		},
	})
}

/* ---------- 徐盛：疑城；马岱：马术、潜袭 ---------- */

func kwMidRegisterXushengMadai() {
	registerPrompt(kwMidYicheng, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwMidSkill(g, a.Seat, kwMidYicheng) || !g.alive(a.Aim) || !g.kingdomWarSameTeam(a.Seat, a.Aim) {
				return
			}
			g.announceSkill(a.Seat, kwMidYicheng)
			g.draw(a.Aim, 1)
			if len(g.Players[a.Aim].handAndGear()) > 0 {
				g.askPrompt(promptSpec{Key: kwMidYicheng + "-discard", Name: "疑城", Seat: a.Aim, Source: a.Seat, Aim: a.Aim,
					Equipment: true, MinCards: 1, MaxCards: 1, Text: "疑城摸牌后，须弃置一张牌"})
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !kwMidDrawable(g) && len(g.Players[spec.Aim].handAndGear()) > 0}.base(spec), true
		},
	})
	registerPrompt(kwMidYicheng+"-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && len(a.Cards) == 1 {
				g.takeSkillCards(a.Seat, a.Cards)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: kwMidLowestPrompt(g, spec)}.base(spec), true
		},
	})
	packOn("prepare", kwMidQianxi, func(g *room, seat int) []promptSpec {
		if !kwMidSkill(g, seat, kwMidQianxi) {
			return nil
		}
		targets := g.livingTargets(func(other int) bool { return g.distance(seat, other) == 1 })
		if len(targets) == 0 || !kwMidDrawable(g) {
			return nil
		}
		return []promptSpec{{Key: kwMidQianxi, Name: "潜袭", Seat: seat, Source: seat, Skip: true,
			Text: "可判定，然后令距离为1的一名角色本回合不能使用或打出与判定结果颜色相同的手牌"}}
	})
	registerPrompt(kwMidQianxi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwMidSkill(g, a.Seat, kwMidQianxi) {
				return
			}
			judged, ok := g.judge(a.Seat, "none")
			if !ok {
				return
			}
			g.announceSkill(a.Seat, kwMidQianxi)
			red := g.isRed(a.Seat, judged)
			g.finishJudge(a.Seat, judged)
			targets := g.livingTargets(func(other int) bool { return g.distance(a.Seat, other) == 1 })
			if len(targets) == 0 {
				return
			}
			g.askPrompt(promptSpec{Key: kwMidQianxi + "-target", Name: "潜袭", Seat: a.Seat, Source: a.Seat,
				CardKind: map[bool]string{true: "red", false: "black"}[red], Eligible: targets, MinTargets: 1, MaxTargets: 1,
				Text: fmt.Sprintf("判定为%s色，选择距离为1的一名角色", map[bool]string{true: "红", false: "黑"}[red])})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			invoke := slices.ContainsFunc(g.enemies(spec.Seat), func(target int) bool { return g.distance(spec.Seat, target) == 1 })
			return promptAnswer{Declined: !invoke}.base(spec), true
		},
	})
	registerPrompt(kwMidQianxi+"-target", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Targets[0]) || g.distance(a.Seat, a.Targets[0]) != 1 {
				return
			}
			target := &g.Players[a.Targets[0]]
			target.QianxiTurn, target.QianxiRed = g.TurnNumber+1, a.CardKind == "red"
			g.record(fmt.Sprintf("%s 的「潜袭」令 %s 本回合不能使用或打出%s色手牌",
				g.battleLogName(a.Seat), g.battleLogName(a.Targets[0]), map[bool]string{true: "红", false: "黑"}[target.QianxiRed]))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			best, cards := -1, -1
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) && len(g.Players[target].Hand) > cards {
					best, cards = target, len(g.Players[target].Hand)
				}
			}
			if best < 0 && len(spec.Eligible) > 0 {
				best = spec.Eligible[0]
			}
			if best >= 0 {
				a.Targets = []int{best}
			}
			return a, len(a.Targets) == 1
		},
	})
}

/* ---------- 邓艾：屯田、资粮、急袭 ---------- */

func kwMidFields(p *player, skill string) []card {
	return slices.DeleteFunc(slices.Clone(p.Fields), func(c card) bool { return c.ConvertedBy != skill })
}

func kwMidFieldIndex(p *player, id int, skill string) int {
	return slices.IndexFunc(p.Fields, func(c card) bool { return c.ID == id && c.ConvertedBy == skill })
}

func kwMidRegisterDengai() {
	registerPrompt(kwMidTuntian, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwMidSkill(g, a.Seat, kwMidTuntian) || g.Turn == a.Seat {
				return
			}
			judged, ok := g.judge(a.Seat, "notHeart")
			if !ok {
				return
			}
			g.announceSkill(a.Seat, kwMidTuntian)
			if g.effectiveSuit(a.Seat, judged) == heart {
				g.finishJudge(a.Seat, judged)
				return
			}
			judged.ConvertedBy = kwMidTuntian
			g.Players[a.Seat].Fields = append(g.Players[a.Seat].Fields, judged)
			g.record(fmt.Sprintf("%s 发动「屯田」，将非红桃判定牌置为第 %d 张田", g.battleLogName(a.Seat), len(kwMidFields(&g.Players[a.Seat], kwMidTuntian))))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !kwMidDrawable(g)}.base(spec), true
		},
	})
	registerPrompt(kwMidZiliang, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !kwMidRoleSkill(g, a.Seat, "guo_2065", kwMidZiliang, true) || !g.alive(a.Aim) {
				return
			}
			p := &g.Players[a.Seat]
			index := kwMidFieldIndex(p, a.Cards[0].ID, kwMidTuntian)
			if index < 0 {
				return
			}
			field := p.Fields[index].physical()
			p.Fields = slices.Delete(p.Fields, index, index+1)
			g.announceSkill(a.Seat, kwMidZiliang)
			kwMidGive(g, a.Seat, a.Aim, kwMidZiliang, field)
			g.record(fmt.Sprintf("%s 发动「资粮」，将一张田交给 %s", g.battleLogName(a.Seat), g.battleLogName(a.Aim)))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !g.sameTeam(spec.Seat, spec.Aim) || len(spec.Pool) == 0, Cards: spec.Pool[:min(1, len(spec.Pool))]}.base(spec), true
		},
	})
	packSkillTexts[kwMidJixi] = true
	registerPackSkill(kwMidJixi, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if !kwMidRoleSkill(g, seat, "guo_2065", kwMidJixi, false) || g.Players[seat].QiaoshuoLost {
				return nil
			}
			var actions []skillAction
			for _, field := range kwMidFields(&g.Players[seat], kwMidTuntian) {
				converted := field
				converted.Kind, converted.OriginalKind, converted.ConvertedBy = "snatch", field.Kind, kwMidJixi
				a := actionFor(kwMidJixi, strconv.Itoa(field.ID), 0, "eligible")
				a.Name = fmt.Sprintf("急袭·%s%s田当顺手牵羊", suitName(field.suit()), rankName(field.rank()))
				for _, target := range g.livingTargets(func(other int) bool {
					resolved, err := g.cardTarget(seat, converted, other)
					return err == nil && resolved == other
				}) {
					a.EligibleTargets = append(a.EligibleTargets, target)
				}
				if len(a.EligibleTargets) > 0 {
					actions = append(actions, a)
				}
			}
			return actions
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) != 1 || !kwMidRoleSkill(g, seat, "guo_2065", kwMidJixi, false) {
				return promptError("急袭须选择一名合法目标")
			}
			id, err := strconv.Atoi(info.Choice)
			if err != nil {
				return promptError("请选择一张田")
			}
			p := &g.Players[seat]
			index := kwMidFieldIndex(p, id, kwMidTuntian)
			if index < 0 {
				return promptError("这张田已不存在")
			}
			field := p.Fields[index]
			played := field
			played.Kind, played.OriginalKind, played.ConvertedBy = "snatch", field.Kind, kwMidJixi
			resolved, err := g.cardTarget(seat, played, targets[0])
			if err != nil || resolved != targets[0] {
				return promptError("该角色不能成为急袭的目标")
			}
			p.Fields = slices.Delete(p.Fields, index, index+1)
			g.discardPublic(field.physical())
			g.noteUsedCard(seat, played)
			g.recordCombat(combatEvent{Source: seat, Target: targets[0], Card: "snatch", Suit: field.suit(), Rank: field.rank(), Skill: kwMidJixi}, field)
			g.onTrickUsed(seat, "snatch")
			g.LastDamageCard = &played
			g.startTrick(seat, targets[0], "snatch")
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if m.Target < 0 || g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			return 4 + g.aiCardNeed(t.seat), true
		},
	})
	packOnDistance(func(g *room, from, to int) int {
		if kwMidSkill(g, from, kwMidTuntian) {
			return -len(kwMidFields(&g.Players[from], kwMidTuntian))
		}
		return 0
	})
}

/* ---------- 董卓：横征、暴凌 ---------- */

func kwMidRegisterDongzhuo() {
	packSkillTexts[kwMidHengzheng] = true
	registerPackSkill(kwMidHengzheng, packSkill{
		Draw: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !kwMidSkill(g, seat, kwMidHengzheng) || p.HP != 1 && len(p.Hand) > 0 {
				return nil
			}
			if !g.hasOtherSeat(seat, func(other int) bool { return g.areaCardCount(other) > 0 }) {
				return nil
			}
			return []skillAction{actionFor(kwMidHengzheng, "draw", 0, "")}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			if p.HP != 1 && len(p.Hand) > 0 {
				return promptError("当前不满足横征条件")
			}
			g.AwaitingDraw, g.DrawCount = false, 0
			g.announceSkill(seat, kwMidHengzheng)
			count := 0
			for other := range g.seatCount() {
				if other == seat || !g.alive(other) {
					continue
				}
				c, ok := g.areaCard(other)
				if !ok || !g.removeAreaCard(other, c) {
					continue
				}
				g.receiveCards(seat, c)
				g.onCardLost(other, c)
				count++
			}
			g.record(fmt.Sprintf("%s 发动「横征」，改为获得每名其他角色区域里的一张牌，共 %d 张", g.battleLogName(seat), count))
			kwMidSyncAllZones(g)
			kwMidContinueDraw(g, seat)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			count := 0
			for _, target := range g.enemies(t.seat) {
				if g.areaCardCount(target) > 0 {
					count++
				}
			}
			return 1.8 * float64(count), count > 0
		},
	})
}

/* ---------- 孙策：激昂、魂殇（鹰扬受核心拼点时点限制） ---------- */

func kwMidRemoveAcquired(p *player, id string) {
	if index := slices.Index(p.AcquiredSkills, id); index >= 0 {
		p.AcquiredSkills = slices.Delete(p.AcquiredSkills, index, index+1)
	}
}

func kwMidClearHunshang(g *room, seat int) {
	p := &g.Players[seat]
	if p.Counters["kw-mid-hunshang-yinghun"] != 0 {
		kwMidRemoveAcquired(p, kwWuYinghun)
	}
	delete(p.Counters, "kw-mid-hunshang-yinghun")
	delete(p.Counters, "kw-mid-hunshang-turn")
}

func kwMidRegisterSunce() {
	packOn("prepare", kwMidHunshang, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !kwMidRoleSkill(g, seat, "guo_2066", kwMidHunshang, true) || p.HP > 1 {
			return nil
		}
		return []promptSpec{{Key: kwMidHunshang, Name: "魂殇", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt(kwMidHunshang, promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		if !kwMidRoleSkill(g, a.Seat, "guo_2066", kwMidHunshang, true) || p.HP > 1 {
			return
		}
		p.mark("kw-mid-hunshang-turn", g.TurnNumber+1)
		if !g.hasSkill(a.Seat, kwWuYinghun) && !slices.Contains(p.AcquiredSkills, kwWuYinghun) {
			p.AcquiredSkills = append(p.AcquiredSkills, kwWuYinghun)
			p.mark("kw-mid-hunshang-yinghun", 1)
		}
		g.announceSkill(a.Seat, kwMidHunshang)
		g.record(g.battleLogName(a.Seat) + " 的「魂殇」令本回合获得「英姿」「英魂」")
	}})
	packOn("turn-end", "kw-mid-hunshang-clean", func(g *room, seat int) []promptSpec {
		if g.Players[seat].Counters["kw-mid-hunshang-turn"] == 0 {
			return nil
		}
		return []promptSpec{{Key: "kw-mid-hunshang-clean", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt("kw-mid-hunshang-clean", promptHandler{Resolve: func(g *room, a promptAnswer) {
		kwMidClearHunshang(g, a.Seat)
	}})
	packOnDrawBonus(func(g *room, seat int) int {
		p := &g.Players[seat]
		if p.Counters["kw-mid-hunshang-turn"] == g.TurnNumber+1 && kwMidRoleSkill(g, seat, "guo_2066", kwMidHunshang, true) &&
			!g.hasSkill(seat, "yingzi") {
			return 1
		}
		return 0
	})
	packOnHandLimit(func(g *room, seat int) int {
		p := &g.Players[seat]
		if p.Counters["kw-mid-hunshang-turn"] == g.TurnNumber+1 && kwMidRoleSkill(g, seat, "guo_2066", kwMidHunshang, true) &&
			!g.hasSkill(seat, "yingzi") {
			return max(0, p.MaxHP-p.HP)
		}
		return 0
	})
	// 鹰扬必须在两张拼点牌亮出后、比较大小前选择点数 +/-3。
	// resolvePindian 当前在同一不可中断调用中亮牌并比较，不能安全地事后改结果，故不设置 2066 验收标记。
}

/* ---------- 于吉：千幻（杀与单体锦囊完整接入；其它唯一目标时点见验收说明） ---------- */

func kwMidQianhuanCards(p *player) []card { return kwMidFields(p, kwMidQianhuan) }

func kwMidQianhuanOffer(g *room, holder, source, target int, useID int, kind, tag string) bool {
	pool := kwMidQianhuanCards(&g.Players[holder])
	if len(pool) == 0 {
		return false
	}
	g.askPrompt(promptSpec{Key: kwMidQianhuan + "-cancel", Name: "千幻", Seat: holder, Source: source, Aim: target,
		CardID: useID, CardKind: kind, Tag: tag, Pool: pool, MinCards: 1, MaxCards: 1, Skip: true,
		Text: fmt.Sprintf("可移去一张千幻牌，取消 %s 成为此牌的唯一目标", g.battleLogName(target))})
	return true
}

func kwMidQianhuanSlashMark(source, target, useID int) string {
	return fmt.Sprintf("kw-mid-qianhuan-cancel:%d:%d:%d", source, target, useID)
}

func kwMidResumeQianhuanTrick(g *room, source, target int, kind string) {
	if !g.alive(target) {
		return
	}
	if (g.LastDamageCard == nil || g.LastDamageCard.UseFlags&benxiCannotCancel == 0) && g.startNullify(source, target, kind) {
		return
	}
	g.applyTrickEffect(source, target, kind)
}

func kwMidRegisterYuji() {
	registerPrompt(kwMidQianhuan, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !kwMidSkill(g, a.Seat, kwMidQianhuan) {
				return
			}
			p := &g.Players[a.Seat]
			c := a.Cards[0]
			suit := g.effectiveSuit(a.Seat, c)
			if slices.ContainsFunc(p.Fields, func(field card) bool { return g.effectiveSuit(a.Seat, field) == suit }) ||
				!slices.ContainsFunc(p.handAndGear(), func(current card) bool { return current.ID == c.ID }) {
				return
			}
			if !g.removeAreaCard(a.Seat, c) {
				return
			}
			g.onCardLost(a.Seat, c)
			c = c.physical()
			c.ConvertedBy = kwMidQianhuan
			p.Fields = append(p.Fields, c)
			g.announceSkill(a.Seat, kwMidQianhuan)
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Skill: kwMidQianhuan, Detail: "千幻置牌"}, c)
			kwMidSyncZones(g, a.Seat)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: kwMidLowestPrompt(g, spec)}.base(spec), true
		},
	})
	registerPrompt(kwMidQianhuan+"-cancel", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				if a.Tag == "trick" {
					kwMidResumeQianhuanTrick(g, a.Source, a.Aim, a.CardKind)
				}
				return
			}
			if len(a.Cards) != 1 || !kwMidSkill(g, a.Seat, kwMidQianhuan) {
				return
			}
			p := &g.Players[a.Seat]
			index := kwMidFieldIndex(p, a.Cards[0].ID, kwMidQianhuan)
			if index < 0 {
				return
			}
			c := p.Fields[index].physical()
			p.Fields = slices.Delete(p.Fields, index, index+1)
			g.discardPublic(c)
			g.announceSkill(a.Seat, kwMidQianhuan)
			g.record(fmt.Sprintf("%s 发动「千幻」，移去一张牌并取消 %s 的目标", g.battleLogName(a.Seat), g.battleLogName(a.Aim)))
			g.recordCombat(combatEvent{Type: "blocked", Source: a.Source, Target: a.Aim, Card: a.CardKind, Skill: kwMidQianhuan, Detail: "千幻取消唯一目标"})
			if a.Tag == "slash" {
				g.Players[a.Aim].mark(kwMidQianhuanSlashMark(a.Source, a.Aim, a.CardID), 1)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			beneficial := spec.CardKind == "peach" || spec.CardKind == "ex_nihilo" || spec.CardKind == "god_salvation" || spec.CardKind == "amazing_grace"
			invoke := !beneficial && len(spec.Pool) > 0
			return promptAnswer{Declined: !invoke, Cards: spec.Pool[:min(1, len(spec.Pool))]}.base(spec), true
		},
	})
}

/* ---------- 臧霸：横江 ---------- */

func kwMidHengjiangCount(holder, turnSeat int) string {
	return fmt.Sprintf("kw-mid-hengjiang:%d:%d", holder, turnSeat)
}

func kwMidRegisterZangba() {
	registerPrompt(kwMidHengjiang, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwMidSkill(g, a.Seat, kwMidHengjiang) || !g.alive(g.Turn) {
				return
			}
			turn := &g.Players[g.Turn]
			turn.mark("kw-mid-hengjiang-penalty", turn.Counters["kw-mid-hengjiang-penalty"]+1)
			p := &g.Players[a.Seat]
			key := kwMidHengjiangCount(a.Seat, g.Turn)
			p.mark(key, p.Counters[key]+1)
			g.announceSkill(a.Seat, kwMidHengjiang)
			g.record(fmt.Sprintf("%s 的「横江」令 %s 本回合手牌上限-1", g.battleLogName(a.Seat), g.battleLogName(g.Turn)))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(spec.Seat, g.Turn)}.base(spec), true
		},
	})
	packOnHandLimit(func(g *room, seat int) int {
		if g.KingdomWar != nil && g.Turn == seat {
			return -g.Players[seat].Counters["kw-mid-hengjiang-penalty"]
		}
		return 0
	})
	packOn("turn-end", kwMidHengjiang, func(g *room, seat int) []promptSpec {
		if g.Players[seat].Counters["kw-mid-discard-phase"] != 0 {
			return nil
		}
		var specs []promptSpec
		for _, holder := range g.livingTargets(func(owner int) bool { return kwMidSkill(g, owner, kwMidHengjiang) }) {
			if count := g.Players[holder].Counters[kwMidHengjiangCount(holder, seat)]; count > 0 {
				specs = append(specs, promptSpec{Key: kwMidHengjiang + "-draw", Name: "横江", Seat: holder, Source: holder, Aim: seat,
					Amount: count, Automatic: true})
			}
		}
		return specs
	})
	registerPrompt(kwMidHengjiang+"-draw", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if kwMidSkill(g, a.Seat, kwMidHengjiang) && a.Amount > 0 {
			g.draw(a.Seat, a.Amount)
			g.record(fmt.Sprintf("%s 的「横江」因本回合弃牌阶段没有弃牌摸 %d 张牌", g.battleLogName(a.Seat), a.Amount))
		}
	}})
}

/* ---------- 糜夫人：闺秀、存嗣、勇决 ---------- */

func kwMidOfferGuixiuReveal(g *room, seat int, secondary bool) {
	p := &g.Players[seat]
	roleID, revealed := p.Role, p.MainRevealed
	key := "kw-mid-guixiu-main"
	tag := "main"
	if secondary {
		roleID, revealed, key, tag = p.SubRole, p.SubRevealed, "kw-mid-guixiu-sub", "sub"
	}
	if roleID != "guo_2070" || !revealed || p.Counters[key] != 0 {
		return
	}
	p.mark(key, 1)
	g.askPrompt(promptSpec{Key: kwMidGuixiu + "-reveal", Name: "闺秀", Seat: seat, Source: seat, Tag: tag, Skip: true,
		Text: "明置此武将牌，可摸两张牌"})
}

func kwMidRegisterMifuren() {
	registerPackSkills(map[string]skillInfo{
		kwMidYongjue: {ID: kwMidYongjue, Name: "勇决", Text: "当一名角色于其出牌阶段使用【杀】后，若其与你势力相同且此【杀】为其于此阶段使用的第一张牌，其可以获得之。"},
	})
	registerPrompt(kwMidGuixiu+"-reveal", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && g.alive(a.Seat) {
				g.announceSkill(a.Seat, kwMidGuixiu)
				g.draw(a.Seat, 2)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !kwMidDrawable(g)}.base(spec), true
		},
	})
	registerPrompt(kwMidGuixiu+"-remove", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && g.alive(a.Seat) {
				g.announceSkill(a.Seat, kwMidGuixiu)
				g.heal(a.Seat, 1)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			p := &g.Players[spec.Seat]
			return promptAnswer{Declined: p.HP >= p.MaxHP}.base(spec), true
		},
	})
	packSkillTexts[kwMidCunsi] = true
	registerPackSkill(kwMidCunsi, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if !kwMidSkill(g, seat, kwMidCunsi) {
				return nil
			}
			a := actionFor(kwMidCunsi, "", 0, "any")
			a.Name = "存嗣·移除此武将牌并授予勇决"
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) != 1 || !kwMidSkill(g, seat, kwMidCunsi) {
				return promptError("存嗣须选择一名角色")
			}
			p := &g.Players[seat]
			secondary := p.SubRole == "guo_2070"
			if p.Role != "guo_2070" && !secondary {
				return promptError("糜夫人已不在武将牌上")
			}
			target := targets[0]
			removed := kwMidRemoveRole(g, seat, secondary, kwMidCunsi)
			if removed == "" {
				return promptError("此武将牌已经被移除")
			}
			if !slices.Contains(g.Players[target].AcquiredSkills, kwMidYongjue) {
				g.Players[target].AcquiredSkills = append(g.Players[target].AcquiredSkills, kwMidYongjue)
			}
			g.record(fmt.Sprintf("%s 令 %s 获得「勇决」", g.battleLogName(seat), g.battleLogName(target)))
			if target != seat {
				g.draw(target, 2)
			}
			kwMidOfferGuixiuRemove(g, seat, removed)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if m.Target < 0 || !g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			score := 2.0
			if m.Target != t.seat {
				score += 3.5
			}
			return score, true
		},
	})
	registerPrompt(kwMidYongjue, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !kwMidSkill(g, a.Source, kwMidYongjue) || !g.kingdomWarSameTeam(a.Seat, a.Source) {
				return
			}
			var gained []card
			for _, c := range a.Pool {
				if g.removeDiscard(c) {
					gained = append(gained, c.physical())
				}
			}
			if len(gained) == 0 {
				return
			}
			g.announceSkill(a.Source, kwMidYongjue)
			g.receiveCards(a.Seat, gained...)
			g.recordCombat(combatEvent{Type: "give", Source: a.Source, Target: a.Seat, Skill: kwMidYongjue, Count: len(gained)})
			g.record(fmt.Sprintf("%s 因「勇决」获得本阶段使用的第一张牌（杀）", g.battleLogName(a.Seat)))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{}.base(spec), true
		},
	})
}

/* ---------- 陈武董袭：断绁、奋命 ---------- */

func kwMidFenmingNext(g *room, owner, mask int) {
	if mask == 0 || !g.alive(owner) {
		return
	}
	for target := range g.seatCount() {
		if mask&(1<<target) == 0 {
			continue
		}
		spec, ok := kwMidDiscardSpec(g, owner, target, kwMidFenming+"-discard", "奋命", false)
		if !ok {
			kwMidFenmingNext(g, owner, mask&^(1<<target))
			return
		}
		spec.Amount = mask
		g.askPrompt(spec)
		return
	}
}

func kwMidRegisterChenwu() {
	packSkillTexts[kwMidDuanxie] = true
	registerPackSkill(kwMidDuanxie, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !kwMidSkill(g, seat, kwMidDuanxie) {
				return nil
			}
			a := actionFor(kwMidDuanxie, "", 0, "other")
			a.Name = "断绁·双方进入连环状态"
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) != 1 || targets[0] == seat || !g.alive(targets[0]) {
				return promptError("断绁须选择一名其他角色")
			}
			g.setChained(targets[0], true)
			g.setChained(seat, true)
			g.record(fmt.Sprintf("%s 发动「断绁」，%s 与其进入连环状态", g.battleLogName(seat), g.battleLogName(targets[0])))
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if m.Target < 0 || g.sameTeam(t.seat, m.Target) || g.Players[m.Target].Chained {
				return 0, false
			}
			return 2.2, true
		},
	})
	packOn("end", kwMidFenming, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !kwMidSkill(g, seat, kwMidFenming) || !p.Chained {
			return nil
		}
		mask := 0
		for target := range g.seatCount() {
			if g.alive(target) && g.Players[target].Chained && len(g.Players[target].handAndGear()) > 0 {
				mask |= 1 << target
			}
		}
		if mask == 0 {
			return nil
		}
		return []promptSpec{{Key: kwMidFenming, Name: "奋命", Seat: seat, Source: seat, Amount: mask, Skip: true,
			Text: "可弃置所有处于连环状态的角色各一张牌"}}
	})
	registerPrompt(kwMidFenming, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwMidSkill(g, a.Seat, kwMidFenming) || !g.Players[a.Seat].Chained {
				return
			}
			g.announceSkill(a.Seat, kwMidFenming)
			kwMidFenmingNext(g, a.Seat, a.Amount)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			invoke := false
			for target := range g.seatCount() {
				if spec.Amount&(1<<target) != 0 && !g.sameTeam(spec.Seat, target) {
					invoke = true
					break
				}
			}
			return promptAnswer{Declined: !invoke}.base(spec), true
		},
	})
	registerPrompt(kwMidFenming+"-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			kwMidDiscardAnswer(g, a, "奋命")
			kwMidFenmingNext(g, a.Seat, a.Amount&^(1<<a.Aim))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return kwMidDiscardAI(g, spec), true },
	})
}

/* ---------- 张任：穿心、锋矢 ---------- */

func kwMidChuanxinApplies(g *room, e *packDamageEvent) bool {
	if e == nil || e.Source < 0 || e.Source == e.Target || g.Turn != e.Source || g.TablePhase != "play" ||
		!kwMidSkill(g, e.Source, kwMidChuanxin) || !g.alive(e.Target) || g.kingdomWarSameTeam(e.Source, e.Target) || !kwMidHasSub(&g.Players[e.Target]) {
		return false
	}
	slash := e.SlashCard != nil && (e.Kind == "strike" || e.Kind == "fire" || e.Kind == "thunder")
	duel := e.Kind == "duel" || e.DamageCard != nil && e.DamageCard.Kind == "duel"
	return slash || duel
}

func kwMidRegisterZhangren() {
	registerPrompt(kwMidChuanxin, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwMidSkill(g, a.Seat, kwMidChuanxin) || !g.alive(a.Aim) || !kwMidHasSub(&g.Players[a.Aim]) ||
				g.Turn != a.Seat || g.TablePhase != "play" || g.kingdomWarSameTeam(a.Seat, a.Aim) {
				return
			}
			g.announceSkill(a.Seat, kwMidChuanxin)
			g.packCancelDamage()
			g.recordCombat(combatEvent{Type: "blocked", Source: a.Seat, Target: a.Aim, Skill: kwMidChuanxin, Detail: "穿心防止伤害"})
			g.askPrompt(promptSpec{Key: kwMidChuanxin + "-choice", Name: "穿心", Seat: a.Aim, Source: a.Seat, Aim: a.Aim,
				Options: []string{"弃置所有装备并失去1点体力", "移除副将"}, Text: "穿心防止了伤害，须选择一项"})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(spec.Seat, spec.Aim)}.base(spec), true
		},
	})
	registerPrompt(kwMidChuanxin+"-choice", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			switch a.Option {
			case "弃置所有装备并失去1点体力":
				equipment := g.Players[a.Seat].equipment()
				if len(equipment) > 0 {
					g.takeSkillCards(a.Seat, equipment)
					kwMidSyncZones(g, a.Seat)
				}
				g.loseHP(a.Seat, 1)
			case "移除副将":
				removed := kwMidRemoveRole(g, a.Seat, true, kwMidChuanxin)
				kwMidOfferGuixiuRemove(g, a.Seat, removed)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			p := &g.Players[spec.Seat]
			option := "移除副将"
			if p.HP > 1 && (len(p.equipment()) > 0 || roleByID(p.SubRole) != nil && len(roleByID(p.SubRole).Skills) > 1) {
				option = "弃置所有装备并失去1点体力"
			}
			return promptAnswer{Option: option}.base(spec), true
		},
	})
	registerPrompt(kwMidFengshi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !slices.ContainsFunc(g.Players[a.Seat].equipment(), func(c card) bool { return c.ID == a.Cards[0].ID }) {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.record(g.battleLogName(a.Seat) + " 因「锋矢」弃置装备区里的一张牌")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: kwMidLowestPrompt(g, spec)}.base(spec), true
		},
	})
}

/* ---------- 曹洪：护援、鹤翼 ---------- */

func kwMidRegisterCaohong() {
	packOn("end", kwMidHuyuan, func(g *room, seat int) []promptSpec {
		if !kwMidSkill(g, seat, kwMidHuyuan) {
			return nil
		}
		allowed := skillCardIDs(g.Players[seat].Hand, func(c card) bool { return isEquipKind(c.Kind) })
		if len(allowed) == 0 {
			return nil
		}
		return []promptSpec{{Key: kwMidHuyuan, Name: "护援", Seat: seat, Source: seat, AllowedCards: allowed,
			Equipment: true, MinCards: 1, MaxCards: 1, Eligible: g.livingTargets(func(int) bool { return true }),
			MinTargets: 1, MaxTargets: 1, Skip: true, Text: "可将手中一张装备牌置入一名角色的装备区"}}
	})
	registerPrompt(kwMidHuyuan, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || len(a.Targets) != 1 || !kwMidSkill(g, a.Seat, kwMidHuyuan) || !g.alive(a.Targets[0]) {
				return
			}
			c, target := a.Cards[0], a.Targets[0]
			if !isEquipKind(c.Kind) || !slices.ContainsFunc(g.Players[a.Seat].Hand, func(hand card) bool { return hand.ID == c.ID }) {
				return
			}
			if !g.removeCard(a.Seat, c) {
				return
			}
			g.onCardLost(a.Seat, c)
			g.equipCard(target, c)
			g.announceSkill(a.Seat, kwMidHuyuan)
			g.recordCombat(combatEvent{Type: "move", Source: a.Seat, Target: target, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: kwMidHuyuan})
			kwMidSyncAllZones(g)
			eligible := g.livingTargets(func(other int) bool {
				return other != target && g.distance(target, other) == 1 && len(g.Players[other].handAndGear()) > 0
			})
			if len(eligible) > 0 {
				g.askPrompt(promptSpec{Key: kwMidHuyuan + "-target", Name: "护援", Seat: a.Seat, Source: a.Seat, Aim: target,
					Eligible: eligible, MinTargets: 1, MaxTargets: 1, Skip: true, Text: "可弃置其距离为1的一名角色的一张牌"})
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			cards := kwMidLowestPrompt(g, spec)
			if len(cards) == 0 {
				a.Declined = true
				return a, true
			}
			a.Cards = cards
			targets := g.aiSupplyTargets(spec.Seat, spec.Eligible)
			if len(targets) == 0 && slices.Contains(spec.Eligible, spec.Seat) {
				targets = []int{spec.Seat}
			}
			if len(targets) == 0 {
				a.Declined = true
			} else {
				a.Targets = targets[:1]
			}
			return a, true
		},
	})
	registerPrompt(kwMidHuyuan+"-target", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Aim) || g.distance(a.Aim, a.Targets[0]) != 1 {
				return
			}
			if spec, ok := kwMidDiscardSpec(g, a.Seat, a.Targets[0], kwMidHuyuan+"-discard", "护援", false); ok {
				g.askPrompt(spec)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(spec)
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) {
					a.Declined, a.Targets = false, []int{target}
					break
				}
			}
			return a, true
		},
	})
	registerPrompt(kwMidHuyuan+"-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) { kwMidDiscardAnswer(g, a, "护援") },
		AI:      func(g *room, spec promptSpec) (promptAnswer, bool) { return kwMidDiscardAI(g, spec), true },
	})
	packOnDistance(func(g *room, from, to int) int {
		if g.KingdomWar == nil || from == to {
			return 0
		}
		for _, holder := range g.livingTargets(func(seat int) bool { return kwMidSkill(g, seat, kwMidHeyi) }) {
			if holder != to && kwMidQueue(g, holder, to) {
				return 1
			}
		}
		return 0
	})
}

/* ---------- 蒋钦：尚义、鸟翔 ---------- */

func kwMidHiddenRoleText(p *player) string {
	var names []string
	if !p.MainRevealed {
		if role := roleByID(p.Role); role != nil {
			names = append(names, "主将:"+role.Name)
		}
	}
	if !p.SubRevealed {
		if role := roleByID(p.SubRole); role != nil {
			names = append(names, "副将:"+role.Name)
		}
	}
	return strings.Join(names, "、")
}

func kwMidClearNiaoxiang(g *room, source int) {
	if source < 0 || source >= g.seatCount() {
		return
	}
	p := &g.Players[source]
	if p.Counters["kw-mid-niaoxiang-use"] == 0 {
		return
	}
	kwMidRemoveAcquired(p, "wushuang")
	delete(p.Counters, "kw-mid-niaoxiang-use")
}

func kwMidNiaoxiangTarget(g *room, source, target int, used *card) {
	if used == nil || source < 0 || target < 0 {
		return
	}
	useID := used.UseID
	if g.Players[source].Counters["kw-mid-niaoxiang-use"] != 0 && g.Players[source].Counters["kw-mid-niaoxiang-use"] != useID {
		kwMidClearNiaoxiang(g, source)
	}
	applicable := false
	for _, holder := range g.livingTargets(func(seat int) bool { return kwMidSkill(g, seat, kwMidNiaoxiang) }) {
		if kwMidSiege(g, holder, source, target) {
			applicable = true
			g.announceSkill(holder, kwMidNiaoxiang)
			break
		}
	}
	if !applicable {
		if g.Players[source].Counters["kw-mid-niaoxiang-use"] == useID {
			kwMidClearNiaoxiang(g, source)
		}
		return
	}
	if !g.hasSkill(source, "wushuang") {
		p := &g.Players[source]
		p.AcquiredSkills = append(p.AcquiredSkills, "wushuang")
		p.mark("kw-mid-niaoxiang-use", useID)
		g.record(fmt.Sprintf("「鸟翔」：%s 对被围攻角色使用的杀需两张闪抵消", g.battleLogName(source)))
	}
}

func kwMidRegisterJiangqin() {
	packSkillTexts[kwMidShangyi] = true
	registerPackSkill(kwMidShangyi, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !kwMidSkill(g, seat, kwMidShangyi) {
				return nil
			}
			a := actionFor(kwMidShangyi, "", 0, "other")
			a.Name = "尚义·互看并选择情报"
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) != 1 || targets[0] == seat || !g.alive(targets[0]) {
				return promptError("尚义须选择一名其他角色")
			}
			target := targets[0]
			g.announceSkill(seat, kwMidShangyi)
			kwMidPrivate(g, target, fmt.Sprintf("%s 的「尚义」令你看到其手牌：%s", g.battleLogName(seat), kwMidCardsText(g, seat, g.Players[seat].Hand)))
			options := []string{"观看手牌并可弃置黑色牌"}
			if kwMidHiddenRoleText(&g.Players[target]) != "" {
				options = append(options, "观看所有暗置武将牌")
			}
			g.askPrompt(promptSpec{Key: kwMidShangyi + "-choice", Name: "尚义", Seat: seat, Source: seat, Aim: target,
				Options: options, Text: "对方已观看你的手牌，选择一项"})
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			return 3.2, m.Target >= 0 && !g.sameTeam(t.seat, m.Target)
		},
	})
	registerPrompt(kwMidShangyi+"-choice", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Aim) {
				return
			}
			switch a.Option {
			case "观看手牌并可弃置黑色牌":
				kwMidPrivate(g, a.Seat, fmt.Sprintf("尚义观看 %s 的手牌：%s", g.battleLogName(a.Aim), kwMidCardsText(g, a.Aim, g.Players[a.Aim].Hand)))
				allowed := skillCardIDs(g.Players[a.Aim].Hand, func(c card) bool { return g.isBlack(a.Aim, c) })
				if len(allowed) > 0 {
					g.askPrompt(promptSpec{Key: kwMidShangyi + "-discard", Name: "尚义", Seat: a.Seat, Source: a.Seat, Aim: a.Aim,
						Pool: slices.Clone(g.Players[a.Aim].Hand), AllowedCards: allowed, MinCards: 0, MaxCards: 1, Skip: true,
						Text: "可弃置其中一张黑色牌"})
				}
			case "观看所有暗置武将牌":
				if text := kwMidHiddenRoleText(&g.Players[a.Aim]); text != "" {
					kwMidPrivate(g, a.Seat, fmt.Sprintf("尚义观看 %s 的暗置武将：%s", g.battleLogName(a.Aim), text))
				}
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			option := spec.Options[0]
			black := slices.ContainsFunc(g.Players[spec.Aim].Hand, func(c card) bool { return g.isBlack(spec.Aim, c) })
			if !black && slices.Contains(spec.Options, "观看所有暗置武将牌") {
				option = "观看所有暗置武将牌"
			}
			return promptAnswer{Option: option}.base(spec), true
		},
	})
	registerPrompt(kwMidShangyi+"-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) == 0 {
				return
			}
			c := a.Cards[0]
			if !slices.ContainsFunc(g.Players[a.Aim].Hand, func(hand card) bool { return hand.ID == c.ID }) || !g.isBlack(a.Aim, c) {
				return
			}
			kwMidRemoveFromOwner(g, a.Seat, a.Aim, c)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			pool := slices.DeleteFunc(slices.Clone(spec.Pool), func(c card) bool { return !slices.Contains(spec.AllowedCards, c.ID) })
			return promptAnswer{Cards: kwMidCheapest(pool, 1)}.base(spec), true
		},
	})
}

/* ---------- 姜维：挑衅、遗志、天覆 ---------- */

func kwMidRoleHasSkill(roleID, skillID string) bool {
	role := roleByID(roleID)
	return role != nil && slices.ContainsFunc(role.Skills, func(skill skillInfo) bool { return skill.ID == skillID })
}

func kwMidSetTianfu(g *room, holder int, active bool) {
	p := &g.Players[holder]
	if active {
		if p.Counters["kw-mid-tianfu-kanpo"] == 0 {
			p.AcquiredSkills = append(p.AcquiredSkills, "kanpo")
			p.mark("kw-mid-tianfu-kanpo", 1)
		}
		return
	}
	if p.Counters["kw-mid-tianfu-kanpo"] != 0 {
		kwMidRemoveAcquired(p, "kanpo")
		delete(p.Counters, "kw-mid-tianfu-kanpo")
	}
}

func kwMidSyncTianfu(g *room, current int) {
	if g.KingdomWar == nil || current < 0 || current >= g.seatCount() {
		return
	}
	for holder := range g.seatCount() {
		active := kwMidRoleSkill(g, holder, "guo_2075", kwMidTianfu, false) && kwMidQueue(g, holder, current)
		kwMidSetTianfu(g, holder, active)
	}
}

func kwMidRegisterJiangwei() {
	packOn("prepare", kwMidYizhi, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !kwMidRoleSkill(g, seat, "guo_2075", kwMidYizhi, true) || !kwMidDrawable(g) {
			return nil
		}
		mainHas := kwMidRoleHasSkill(p.Role, kwShuGuanxing)
		count := min(5, len(g.livingTargets(func(int) bool { return true })))
		if mainHas {
			if !p.MainRevealed || !g.kwShuSkill(seat, kwShuGuanxing) {
				return nil
			}
			count = 5
		}
		// 阻止主将原有的观星在同一准备阶段再问一次。
		p.UsedSkills = append(p.UsedSkills, "prepare:"+kwShuGuanxing)
		return []promptSpec{{Key: kwMidYizhi + "-guanxing", Name: "观星", Seat: seat, Source: seat, Amount: count,
			Options: []string{"发动"}, Skip: true, Text: fmt.Sprintf("遗志观星：观看牌堆顶至多 %d 张牌并任意置于牌堆顶或牌堆底", count)}}
	})
	registerPrompt(kwMidYizhi+"-guanxing", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwMidRoleSkill(g, a.Seat, "guo_2075", kwMidYizhi, true) {
				return
			}
			var pool []card
			for range a.Amount {
				c, ok := g.takeTop()
				if !ok {
					break
				}
				pool = append(pool, c)
			}
			if len(pool) == 0 {
				return
			}
			g.announceSkill(a.Seat, kwMidYizhi)
			g.record(fmt.Sprintf("%s 的「遗志」发动观星，观看牌堆顶 %d 张牌", g.battleLogName(a.Seat), len(pool)))
			kwMidPrivate(g, a.Seat, "观星观看："+kwMidCardsText(g, a.Seat, pool))
			g.kwShuGuanxingPlace(a.Seat, pool)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: "发动"}.base(spec), true
		},
	})
}

/* ---------- 李傕郭汜：凶算 ---------- */

func kwMidXiongsuanRestoreMarker(target int, skill string) string {
	return fmt.Sprintf("kw-mid-xiongsuan-restore:%d:%s", target, skill)
}

func kwMidRegisterLijue() {
	packSkillTexts[kwMidXiongsuan] = true
	registerPackSkill(kwMidXiongsuan, packSkill{
		Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !kwMidSkill(g, seat, kwMidXiongsuan) || len(p.Hand) == 0 || slices.Contains(p.LimitedSkills, kwMidXiongsuan) {
				return nil
			}
			a := actionFor(kwMidXiongsuan, "", 1, "eligible")
			a.Name = "凶算·限定技"
			a.EligibleTargets = g.livingTargets(func(target int) bool { return g.kingdomWarSameTeam(seat, target) })
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			if len(targets) != 1 || slices.Contains(p.LimitedSkills, kwMidXiongsuan) || !g.kingdomWarSameTeam(seat, targets[0]) {
				return promptError("凶算须选择与你势力相同的一名角色")
			}
			p.LimitedSkills = append(p.LimitedSkills, kwMidXiongsuan)
			g.record(fmt.Sprintf("%s 发动限定技「凶算」，对 %s 造成1点伤害", g.battleLogName(seat), g.battleLogName(targets[0])))
			after := promptSpec{Key: kwMidXiongsuan + "-after", Name: "凶算", Seat: seat, Source: seat, Aim: targets[0], Automatic: true}
			g.PendingQueue = append([]pendingState{{Kind: "skill-damage", Source: seat, Target: targets[0], Damage: 1},
				{Kind: "skill-prompt", SkillPrompt: &after}}, g.PendingQueue...)
			g.advancePending()
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if m.Target < 0 || !g.kingdomWarSameTeam(t.seat, m.Target) || len(selected) != 1 {
				return 0, false
			}
			p := g.Players[m.Target]
			restore := len(p.LimitedSkills) > 0
			if p.HP <= 1 && !restore {
				return 0, false
			}
			score := 5.0 - .4*float64(aiCardValue(selected[0]))
			if restore {
				score += 3
			}
			if m.Target != t.seat {
				score -= 2
			}
			return score, score > 1
		},
	})
	registerPrompt(kwMidXiongsuan+"-after", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !g.alive(a.Seat) {
			return
		}
		g.draw(a.Seat, 3)
		if a.Aim < 0 || a.Aim >= g.seatCount() {
			return
		}
		limited := g.Players[a.Aim].LimitedSkills
		if len(limited) == 0 {
			return
		}
		spec := promptSpec{Key: kwMidXiongsuan + "-restore", Name: "凶算", Seat: a.Seat, Source: a.Seat, Aim: a.Aim,
			Text: "选择其一个已发动的限定技，此结束阶段视为未发动过"}
		for _, id := range limited {
			name := skillCatalog[id].Name
			if name == "" {
				name = id
			}
			spec.Options = append(spec.Options, name+"|"+id)
		}
		g.askPrompt(spec)
	}})
	registerPrompt(kwMidXiongsuan+"-restore", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			parts := strings.Split(a.Option, "|")
			id := parts[len(parts)-1]
			if !slices.Contains(g.Players[a.Aim].LimitedSkills, id) {
				return
			}
			g.Players[a.Seat].UsedSkills = append(g.Players[a.Seat].UsedSkills, kwMidXiongsuanRestoreMarker(a.Aim, id))
			g.record(fmt.Sprintf("「凶算」将在本结束阶段复原 %s 的「%s」", g.battleLogName(a.Aim), skillCatalog[id].Name))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			for _, option := range spec.Options {
				if !strings.HasSuffix(option, "|"+kwMidXiongsuan) {
					a.Option = option
					break
				}
			}
			if a.Option == "" && len(spec.Options) > 0 {
				a.Option = spec.Options[0]
			}
			return a, a.Option != ""
		},
	})
	packOn("turn-end", "kw-mid-xiongsuan-restore", func(g *room, seat int) []promptSpec {
		if !slices.ContainsFunc(g.Players[seat].UsedSkills, func(entry string) bool { return strings.HasPrefix(entry, "kw-mid-xiongsuan-restore:") }) {
			return nil
		}
		return []promptSpec{{Key: "kw-mid-xiongsuan-restore-end", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt("kw-mid-xiongsuan-restore-end", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		for _, entry := range slices.Clone(p.UsedSkills) {
			if !strings.HasPrefix(entry, "kw-mid-xiongsuan-restore:") {
				continue
			}
			rest := strings.TrimPrefix(entry, "kw-mid-xiongsuan-restore:")
			targetText, id, ok := strings.Cut(rest, ":")
			target, err := strconv.Atoi(targetText)
			if !ok || err != nil || target < 0 || target >= g.seatCount() {
				continue
			}
			g.Players[target].LimitedSkills = slices.DeleteFunc(g.Players[target].LimitedSkills, func(current string) bool { return current == id })
			g.record(fmt.Sprintf("「凶算」令 %s 的限定技「%s」视为未发动过", g.battleLogName(target), skillCatalog[id].Name))
		}
		p.UsedSkills = slices.DeleteFunc(p.UsedSkills, func(entry string) bool { return strings.HasPrefix(entry, "kw-mid-xiongsuan-restore:") })
	}})
}

/* ---------- 荀攸：智愚、奇策 ---------- */

func kwMidQiceCard(g *room, seat int, kind string) card {
	material := slices.Clone(g.Players[seat].Hand)
	played := card{Kind: kind, ConvertedBy: kwMidQice, Suit: "none", Material: &material, Caster: seat + 1}
	if len(material) == 1 {
		played.Suit, played.Rank = g.effectiveSuit(seat, material[0]), material[0].rank()
	} else if len(material) > 1 {
		if !slices.ContainsFunc(material, func(c card) bool { return !g.isRed(seat, c) }) {
			played.Suit = "red"
		} else if !slices.ContainsFunc(material, func(c card) bool { return !g.isBlack(seat, c) }) {
			played.Suit = "black"
		}
	}
	return played
}

func kwMidQiceAction(g *room, seat int, kind string) (skillAction, bool) {
	x := len(g.Players[seat].Hand)
	if x == 0 || slices.ContainsFunc(g.Players[seat].Hand, func(c card) bool { return g.qianxiBlocked(seat, c) || g.fuhunJieBlocked(seat, c) }) {
		return skillAction{}, false
	}
	played := kwMidQiceCard(g, seat, kind)
	a := actionFor(kwMidQice, kind, 0, "")
	a.Name = "奇策·" + cardByID(kind).Name
	count := 1
	switch kind {
	case "duel", "snatch", "dismantlement", "fire_attack":
		a.Aim = "eligible"
		for _, target := range g.livingTargets(func(other int) bool {
			resolved, err := g.cardTarget(seat, played, other)
			return err == nil && resolved == other
		}) {
			a.EligibleTargets = append(a.EligibleTargets, target)
		}
		if len(a.EligibleTargets) == 0 {
			return skillAction{}, false
		}
	case "collateral":
		count = 2
		a.Targets, a.MinTargets = 2, 2
		a.EligibleTargets = g.livingTargets(func(int) bool { return true })
	case "iron_chain":
		for _, target := range g.livingTargets(func(other int) bool {
			resolved, err := g.cardTarget(seat, played, other)
			return err == nil && resolved == other
		}) {
			a.EligibleTargets = append(a.EligibleTargets, target)
		}
		a.Targets, a.MinTargets = min(2, x, len(a.EligibleTargets)), 1
		if a.Targets == 0 {
			return skillAction{}, false
		}
	case "savage_assault", "archery_attack", "god_salvation", "amazing_grace":
		count = len(g.areaVictims(seat, kind, g.isBlack(seat, played), false))
	case "ex_nihilo":
		count = 1
	default:
		return skillAction{}, false
	}
	if count > x {
		return skillAction{}, false
	}
	return a, true
}

func kwMidQiceValidate(g *room, seat int, info skillAction, action move) error {
	x := len(g.Players[seat].Hand)
	if x == 0 {
		return promptError("奇策当前不能发动")
	}
	if _, ok := kwMidQiceAction(g, seat, info.Choice); !ok {
		return promptError("该锦囊的目标数超过当前手牌数，或没有合法目标")
	}
	kind := info.Choice
	switch kind {
	case "duel", "snatch", "dismantlement", "fire_attack":
		target := action.Target
		if len(action.Targets) > 0 {
			if len(action.Targets) != 1 {
				return promptError("此锦囊只能选择一个目标")
			}
			target = action.Targets[0]
		}
		if !slices.Contains(info.EligibleTargets, target) {
			return promptError("奇策目标不合法")
		}
	case "collateral":
		if len(action.Targets) != 2 || action.Targets[0] == action.Targets[1] ||
			g.collateralVictim(seat, action.Targets[0], action.Targets[1]) != action.Targets[1] {
			return promptError("请选择合法的持刀者和被攻击者")
		}
	case "iron_chain":
		if len(action.Targets) < 1 || len(action.Targets) > min(2, x) {
			return promptError("铁索连环目标数不合法")
		}
	}
	return nil
}

func kwMidQiceCost(g *room, seat int) float64 {
	cost := 0.0
	for _, c := range g.Players[seat].Hand {
		cost += float64(aiCardValue(c))
	}
	return .24 * cost
}

func kwMidRegisterXunyou() {
	packSkillTexts[kwMidQice] = true
	registerPackSkill(kwMidQice, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !kwMidSkill(g, seat, kwMidQice) || g.Players[seat].QiaoshuoLost {
				return nil
			}
			var actions []skillAction
			for _, kind := range qiceTricks {
				if action, ok := kwMidQiceAction(g, seat, kind); ok {
					actions = append(actions, action)
				}
			}
			return actions
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if err := kwMidQiceValidate(g, seat, info, action); err != nil {
				return err
			}
			played := kwMidQiceCard(g, seat, info.Choice)
			if len(targets) > 0 {
				action.Target, action.Targets = targets[0], targets
			}
			if err := g.playEffectiveCard(seat, action, played, *played.Material); err != nil {
				return err
			}
			change := promptSpec{Key: kwMidQice + "-change", Name: "奇策", Seat: seat, Source: seat,
				Options: []string{"变更副将"}, Skip: true, Text: "奇策结算后，可以变更副将"}
			if g.Pending || len(g.PendingQueue) > 0 {
				g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-prompt", SkillPrompt: &change})
			} else if len(kwMidChangeCandidates(g, seat)) > 0 {
				g.askPrompt(change)
			}
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			cost := kwMidQiceCost(g, t.seat)
			score := 0.0
			switch info.Choice {
			case "ex_nihilo":
				score = 4.2
			case "savage_assault", "archery_attack", "god_salvation", "amazing_grace":
				score = t.areaValue(info.Choice, false, false)
			case "iron_chain":
				var targets []int
				for _, target := range info.EligibleTargets {
					if g.Players[target].Chained == g.sameTeam(t.seat, target) {
						targets = append(targets, target)
					}
				}
				if len(targets) == 0 {
					return 0, false
				}
				m.Targets = targets[:min(info.Targets, len(targets))]
				m.Target = m.Targets[0]
				score = 1.8 * float64(len(m.Targets))
			case "collateral":
				best := 0.0
				for _, holder := range g.livingTargets(func(target int) bool { return target != t.seat && g.Players[target].Weapon != nil }) {
					for _, victim := range g.collateralVictims(holder) {
						if !g.sameTeam(t.seat, holder) || g.sameTeam(t.seat, victim) {
							continue
						}
						if value := t.attackValue(victim, 1) + 1; value > best {
							best, m.Targets = value, []int{holder, victim}
							m.Target = holder
						}
					}
				}
				if len(m.Targets) != 2 {
					return 0, false
				}
				score = best
			default:
				if m.Target < 0 || g.sameTeam(t.seat, m.Target) {
					return 0, false
				}
				if info.Choice == "duel" {
					score = t.attackValue(m.Target, 1)
				} else {
					score = 3.8
				}
			}
			if len(kwMidChangeCandidates(g, t.seat)) > 0 {
				score += .7
			}
			return score - cost, score-cost > 1
		},
	})
	registerPrompt(kwMidQice+"-change", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && a.Option == "变更副将" && kwMidSkill(g, a.Seat, kwMidQice) {
				kwMidOfferChange(g, a.Seat, a.Seat, kwMidQice)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: "变更副将", Declined: len(kwMidChangeCandidates(g, spec.Seat)) == 0}.base(spec), true
		},
	})
}

/* ---------- 沙摩柯：蒺藜 ---------- */

func kwMidJiliBump(g *room, seat int, c card) {
	if !kwMidSkill(g, seat, kwMidJili) {
		return
	}
	p := &g.Players[seat]
	if c.ID > 0 {
		seen := kwMidJiliSeen + strconv.Itoa(c.ID)
		if p.Counters[seen] == g.TurnNumber+1 {
			return
		}
		p.mark(seen, g.TurnNumber+1)
	}
	if p.Counters[kwMidJiliTurn] != g.TurnNumber+1 {
		p.mark(kwMidJiliTurn, g.TurnNumber+1)
		p.mark(kwMidJiliCount, 0)
	}
	p.mark(kwMidJiliCount, p.Counters[kwMidJiliCount]+1)
	if rangeNow := g.attackRange(seat); p.Counters[kwMidJiliCount] == rangeNow {
		g.queuePrompt(promptSpec{Key: kwMidJili, Name: "蒺藜", Seat: seat, Source: seat, Amount: rangeNow, Skip: true,
			Text: fmt.Sprintf("本回合使用或打出第 %d 张牌，可摸 %d 张牌", rangeNow, rangeNow)})
	}
}

func kwMidRegisterShamoke() {
	registerPrompt(kwMidJili, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwMidSkill(g, a.Seat, kwMidJili) || a.Amount <= 0 {
				return
			}
			g.announceSkill(a.Seat, kwMidJili)
			g.draw(a.Seat, a.Amount)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !kwMidDrawable(g)}.base(spec), true
		},
	})
}

/* ---------- 吕范：调度、典财 ---------- */

func kwMidEquipmentOwner(g *room, seat, id int) (int, card, bool) {
	for owner := range g.seatCount() {
		if !g.alive(owner) || !g.kingdomWarSameTeam(seat, owner) {
			continue
		}
		for _, c := range g.Players[owner].equipment() {
			if c.ID == id {
				return owner, c, true
			}
		}
	}
	return -1, card{}, false
}

func kwMidRegisterLvfan() {
	registerPrompt(kwMidDiaodu+"-draw", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && g.alive(a.Seat) && g.kingdomWarSameTeam(a.Seat, a.Source) {
				g.announceSkill(a.Source, kwMidDiaodu)
				g.draw(a.Seat, 1)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !kwMidDrawable(g)}.base(spec), true
		},
	})
	packOn("play-start", kwMidDiaodu, func(g *room, seat int) []promptSpec {
		if !kwMidSkill(g, seat, kwMidDiaodu) {
			return nil
		}
		var pool []card
		for owner := range g.seatCount() {
			if g.alive(owner) && g.kingdomWarSameTeam(seat, owner) {
				pool = append(pool, g.Players[owner].equipment()...)
			}
		}
		if len(pool) == 0 {
			return nil
		}
		return []promptSpec{{Key: kwMidDiaodu + "-take", Name: "调度", Seat: seat, Source: seat, Pool: pool,
			MinCards: 1, MaxCards: 1, Skip: true, Text: "可获得与你势力相同的一名角色装备区里的一张牌"}}
	})
	registerPrompt(kwMidDiaodu+"-take", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !kwMidSkill(g, a.Seat, kwMidDiaodu) {
				return
			}
			owner, c, ok := kwMidEquipmentOwner(g, a.Seat, a.Cards[0].ID)
			if !ok || !g.removeAreaCard(owner, c) {
				return
			}
			g.receiveCards(a.Seat, c)
			g.onCardLost(owner, c)
			g.announceSkill(a.Seat, kwMidDiaodu)
			g.recordCombat(combatEvent{Type: "give", Source: owner, Target: a.Seat, Card: c.Kind, Skill: kwMidDiaodu, Count: 1})
			kwMidSyncAllZones(g)
			targets := g.livingTargets(func(other int) bool { return other != a.Seat })
			if len(targets) > 0 {
				g.askPrompt(promptSpec{Key: kwMidDiaodu + "-give", Name: "调度", Seat: a.Seat, Source: a.Seat, CardID: c.ID,
					Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true, Text: "可以将获得的这张装备牌交给另一名角色"})
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(spec)
			best := -1
			for _, c := range spec.Pool {
				owner, _, ok := kwMidEquipmentOwner(g, spec.Seat, c.ID)
				if ok && owner != spec.Seat && !g.Players[spec.Seat].hasEquip(c.Kind) && aiCardValue(c) > best {
					a.Declined, a.Cards, best = false, []card{c}, aiCardValue(c)
				}
			}
			return a, true
		},
	})
	registerPrompt(kwMidDiaodu+"-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Targets[0]) {
				return
			}
			p := &g.Players[a.Seat]
			index := slices.IndexFunc(p.Hand, func(c card) bool { return c.ID == a.CardID })
			if index < 0 {
				return
			}
			c := p.Hand[index]
			if !g.removeCard(a.Seat, c) {
				return
			}
			g.onCardLost(a.Seat, c)
			kwMidGive(g, a.Seat, a.Targets[0], kwMidDiaodu, c)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(spec)
			var c card
			for _, hand := range g.Players[spec.Seat].Hand {
				if hand.ID == spec.CardID {
					c = hand
					break
				}
			}
			if c.ID == 0 || !g.Players[spec.Seat].hasEquip(c.Kind) {
				return a, true
			}
			targets := g.aiSupplyTargets(spec.Seat, spec.Eligible)
			for _, target := range targets {
				if !g.Players[target].hasEquip(c.Kind) {
					a.Declined, a.Targets = false, []int{target}
					break
				}
			}
			return a, true
		},
	})
	registerPrompt(kwMidDiancai, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwMidSkill(g, a.Seat, kwMidDiancai) || a.Source == a.Seat {
				return
			}
			p := &g.Players[a.Seat]
			g.announceSkill(a.Seat, kwMidDiancai)
			g.draw(a.Seat, max(0, p.MaxHP-len(p.Hand)))
			kwMidOfferOptionalChange(g, a.Seat, a.Seat, kwMidDiancai)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			p := &g.Players[spec.Seat]
			invoke := len(p.Hand) < p.MaxHP && kwMidDrawable(g) || len(kwMidChangeCandidates(g, spec.Seat)) > 0
			return promptAnswer{Declined: !invoke}.base(spec), true
		},
	})
}

/* ---------- 法正：眩惑、恩怨 ---------- */

var kwMidXuanhuoSkills = []string{kwShuWusheng, kwShuPaoxiao, kwShuLongdan, kwShuTieji, kwShuLiegong, kwShuKuanggu}

func kwMidSkillAnywhere(g *room, id string) bool {
	for seat := range g.seatCount() {
		p := &g.Players[seat]
		if p.ID == 0 {
			continue
		}
		if slices.Contains(p.AcquiredSkills, id) || kwMidRoleHasSkill(p.Role, id) || kwMidRoleHasSkill(p.SubRole, id) {
			return true
		}
	}
	return false
}

func kwMidXuanhuoOptions(g *room) []string {
	var options []string
	for _, id := range kwMidXuanhuoSkills {
		if !kwMidSkillAnywhere(g, id) {
			options = append(options, skillCatalog[id].Name+"|"+id)
		}
	}
	return options
}

func kwMidXuanhuoHolder(info skillAction) int {
	holder, _ := strconv.Atoi(info.Choice)
	return holder
}

func kwMidRegisterFazheng() {
	packSkillTexts[kwMidXuanhuo] = true
	registerPackSkill(kwMidXuanhuo, packSkill{
		Once: true, Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if len(kwMidXuanhuoOptions(g)) == 0 {
				return nil
			}
			var actions []skillAction
			for _, holder := range g.livingTargets(func(other int) bool {
				return other != seat && kwMidSkill(g, other, kwMidXuanhuo) && g.kingdomWarSameTeam(other, seat)
			}) {
				p := &g.Players[seat]
				if len(p.Hand) == 0 || len(p.handAndGear()) < 2 {
					continue
				}
				a := actionFor(kwMidXuanhuo, strconv.Itoa(holder), 2, "")
				a.Name = fmt.Sprintf("眩惑·交给%s并弃置一张牌", g.battleLogName(holder))
				a.Equipment = true
				actions = append(actions, a)
			}
			return actions
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			return len(selected) == 2 && slices.ContainsFunc(g.Players[seat].Hand, func(c card) bool { return c.ID == selected[0].ID })
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			holder := kwMidXuanhuoHolder(info)
			if len(selected) != 2 || holder < 0 || holder == seat || !kwMidSkill(g, holder, kwMidXuanhuo) ||
				!g.kingdomWarSameTeam(holder, seat) || len(kwMidXuanhuoOptions(g)) == 0 {
				return promptError("当前不能发动眩惑")
			}
			gift, discard := selected[0], selected[1]
			if !slices.ContainsFunc(g.Players[seat].Hand, func(c card) bool { return c.ID == gift.ID }) {
				return promptError("眩惑须先选择一张交给法正的手牌")
			}
			if !g.removeCard(seat, gift) {
				return promptError("用于眩惑的手牌已不存在")
			}
			g.onCardLost(seat, gift)
			kwMidGive(g, seat, holder, kwMidXuanhuo, gift)
			g.takeSkillCards(seat, []card{discard})
			g.announceSkill(holder, kwMidXuanhuo)
			g.askPrompt(promptSpec{Key: kwMidXuanhuo + "-skill", Name: "眩惑", Seat: seat, Source: holder, Aim: holder,
				Options: kwMidXuanhuoOptions(g), Text: "选择本回合获得的一项技能"})
			return nil
		},
		Cards: func(g *room, seat int, info skillAction) []int {
			p := &g.Players[seat]
			hand := kwMidCheapest(p.Hand, 1)
			if len(hand) == 0 {
				return nil
			}
			pool := slices.DeleteFunc(p.handAndGear(), func(c card) bool { return c.ID == hand[0].ID })
			other := kwMidCheapest(pool, 1)
			if len(other) == 0 {
				return nil
			}
			return []int{hand[0].ID, other[0].ID}
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			holder := kwMidXuanhuoHolder(info)
			if len(selected) != 2 || !g.kingdomWarSameTeam(t.seat, holder) || holder == t.seat {
				return 0, false
			}
			score := 5.2 - .35*float64(aiCardValue(selected[0])+aiCardValue(selected[1]))
			return score, score > 1
		},
	})
	registerPrompt(kwMidXuanhuo+"-skill", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			parts := strings.Split(a.Option, "|")
			id := parts[len(parts)-1]
			if a.Declined || !slices.Contains(kwMidXuanhuoSkills, id) || kwMidSkillAnywhere(g, id) {
				return
			}
			p := &g.Players[a.Seat]
			p.AcquiredSkills = append(p.AcquiredSkills, id)
			p.UsedSkills = append(p.UsedSkills, "kw-mid-xuanhuo-grant:"+id)
			g.record(fmt.Sprintf("%s 的「眩惑」令 %s 本回合获得「%s」", g.battleLogName(a.Source), g.battleLogName(a.Seat), skillCatalog[id].Name))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			priority := []string{kwShuPaoxiao, kwShuWusheng, kwShuLongdan, kwShuTieji, kwShuLiegong, kwShuKuanggu}
			for _, id := range priority {
				for _, option := range spec.Options {
					if strings.HasSuffix(option, "|"+id) {
						a.Option = option
						return a, true
					}
				}
			}
			return a, false
		},
	})
	packOn("turn-end", "kw-mid-xuanhuo-clean", func(g *room, seat int) []promptSpec {
		if !slices.ContainsFunc(g.Players[seat].UsedSkills, func(entry string) bool { return strings.HasPrefix(entry, "kw-mid-xuanhuo-grant:") }) {
			return nil
		}
		return []promptSpec{{Key: "kw-mid-xuanhuo-clean-end", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt("kw-mid-xuanhuo-clean-end", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		for _, entry := range p.UsedSkills {
			if id, ok := strings.CutPrefix(entry, "kw-mid-xuanhuo-grant:"); ok {
				kwMidRemoveAcquired(p, id)
			}
		}
		p.UsedSkills = slices.DeleteFunc(p.UsedSkills, func(entry string) bool { return strings.HasPrefix(entry, "kw-mid-xuanhuo-grant:") })
	}})
	registerPrompt(kwMidEnyuan+"-reply", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			g.announceSkill(a.Aim, kwMidEnyuan)
			if a.Option == "交给法正一张手牌" && len(a.Cards) == 1 {
				c := a.Cards[0]
				if !slices.ContainsFunc(g.Players[a.Seat].Hand, func(hand card) bool { return hand.ID == c.ID }) || !g.removeCard(a.Seat, c) {
					return
				}
				g.onCardLost(a.Seat, c)
				kwMidGive(g, a.Seat, a.Aim, kwMidEnyuan, c)
				return
			}
			if a.Option == "失去1点体力" {
				g.loseHP(a.Seat, 1)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Option: "失去1点体力"}.base(spec)
			if slices.Contains(spec.Options, "交给法正一张手牌") {
				pool := kwMidCheapest(g.Players[spec.Seat].Hand, 1)
				if len(pool) > 0 && (g.sameTeam(spec.Seat, spec.Aim) || g.Players[spec.Seat].HP <= 1 || aiCardValue(pool[0]) <= 4) {
					a.Option, a.Cards = "交给法正一张手牌", pool
				}
			}
			return a, true
		},
	})
	packOnHeal(func(g *room, seat int) {
		if !kwMidSkill(g, seat, kwMidEnyuan) || len(g.CombatEvents) < 2 {
			return
		}
		// heal 先记录回复事件，再调用本钩子；前一个事件才是导致回复的桃。
		event := g.CombatEvents[len(g.CombatEvents)-2]
		if event.Card != "peach" || event.Target != seat || event.Source < 0 || event.Source == seat || !g.alive(event.Source) {
			return
		}
		g.announceSkill(seat, kwMidEnyuan)
		g.draw(event.Source, 1)
		g.record(fmt.Sprintf("%s 的「恩怨」令对法正使用桃的 %s 摸一张牌", g.battleLogName(seat), g.battleLogName(event.Source)))
	})
}

/* ---------- 张绣：附敌、从谏 ---------- */

func kwMidFudiVictims(g *room, owner, source int) []int {
	if owner < 0 || source < 0 || !g.alive(owner) || !g.alive(source) {
		return nil
	}
	maxHP := -1
	var targets []int
	for _, target := range g.livingTargets(func(candidate int) bool {
		return g.kingdomWarSameTeam(source, candidate) && g.Players[candidate].HP >= g.Players[owner].HP
	}) {
		hp := g.Players[target].HP
		if hp > maxHP {
			maxHP, targets = hp, []int{target}
		} else if hp == maxHP {
			targets = append(targets, target)
		}
	}
	return targets
}

func kwMidRegisterZhangxiu() {
	registerPrompt(kwMidFudi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !kwMidSkill(g, a.Seat, kwMidFudi) || !g.alive(a.Aim) || a.Aim == a.Seat {
				return
			}
			c := a.Cards[0]
			if !slices.ContainsFunc(g.Players[a.Seat].Hand, func(hand card) bool { return hand.ID == c.ID }) || !g.removeCard(a.Seat, c) {
				return
			}
			g.onCardLost(a.Seat, c)
			g.announceSkill(a.Seat, kwMidFudi)
			kwMidGive(g, a.Seat, a.Aim, kwMidFudi, c)
			if targets := kwMidFudiVictims(g, a.Seat, a.Aim); len(targets) > 0 {
				g.askPrompt(promptSpec{Key: kwMidFudi + "-damage", Name: "附敌", Seat: a.Seat, Source: a.Seat, Aim: a.Aim,
					Eligible: targets, MinTargets: 1, MaxTargets: 1, Text: "选择伤害来源同势力中体力值最多且不小于你的一名角色"})
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(spec)
			for _, target := range kwMidFudiVictims(g, spec.Seat, spec.Aim) {
				if !g.sameTeam(spec.Seat, target) {
					a.Declined, a.Cards = false, kwMidCheapest(g.Players[spec.Seat].Hand, 1)
					break
				}
			}
			return a, true
		},
	})
	registerPrompt(kwMidFudi+"-damage", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !slices.Contains(kwMidFudiVictims(g, a.Seat, a.Aim), a.Targets[0]) {
				return
			}
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.damage(a.Seat, a.Targets[0], 1, "skill")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) {
					a.Targets = []int{target}
					break
				}
			}
			if len(a.Targets) == 0 && len(spec.Eligible) > 0 {
				a.Targets = spec.Eligible[:1]
			}
			return a, len(a.Targets) == 1
		},
	})
}

/* ---------- 凌统：旋略、勇进 ---------- */

func kwMidYongjinMoved(id int) string { return "kw-mid-yongjin-card:" + strconv.Itoa(id) }

func kwMidYongjinPool(g *room, seat int) []card {
	var pool []card
	for from := range g.seatCount() {
		if !g.alive(from) {
			continue
		}
		for _, c := range g.Players[from].equipment() {
			if slices.Contains(g.Players[seat].UsedSkills, kwMidYongjinMoved(c.ID)) || len(kwWuMoveDestinations(g, seat, from, c)) == 0 {
				continue
			}
			pool = append(pool, c)
		}
	}
	return pool
}

func kwMidYongjinNext(g *room, seat, count int) {
	if count >= 3 || !g.alive(seat) {
		return
	}
	pool := kwMidYongjinPool(g, seat)
	if len(pool) == 0 {
		return
	}
	g.askPrompt(promptSpec{Key: kwMidYongjin + "-card", Name: "勇进", Seat: seat, Source: seat, Amount: count,
		Pool: pool, MinCards: 1, MaxCards: 1, Skip: true, Text: fmt.Sprintf("可继续移动场上装备牌（已移动 %d/3）", count)})
}

func kwMidRegisterLingtong() {
	registerPrompt(kwMidXuanlve, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !kwMidSkill(g, a.Seat, kwMidXuanlve) || !g.alive(a.Targets[0]) {
				return
			}
			g.announceSkill(a.Seat, kwMidXuanlve)
			if spec, ok := kwMidDiscardSpec(g, a.Seat, a.Targets[0], kwMidXuanlve+"-discard", "旋略", false); ok {
				g.askPrompt(spec)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(spec)
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) {
					a.Declined, a.Targets = false, []int{target}
					break
				}
			}
			return a, true
		},
	})
	registerPrompt(kwMidXuanlve+"-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) { kwMidDiscardAnswer(g, a, "旋略") },
		AI:      func(g *room, spec promptSpec) (promptAnswer, bool) { return kwMidDiscardAI(g, spec), true },
	})
	packSkillTexts[kwMidYongjin] = true
	registerPackSkill(kwMidYongjin, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			// 每个操作窗口刷新全场牌区快照，供旋略严格识别装备区失牌。
			kwMidSyncAllZones(g)
			p := &g.Players[seat]
			if !kwMidSkill(g, seat, kwMidYongjin) || slices.Contains(p.LimitedSkills, kwMidYongjin) || len(kwMidYongjinPool(g, seat)) == 0 {
				return nil
			}
			a := actionFor(kwMidYongjin, "", 0, "")
			a.Name = "勇进·限定技（至多移动三张装备）"
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			if slices.Contains(p.LimitedSkills, kwMidYongjin) {
				return promptError("勇进已经发动过")
			}
			p.LimitedSkills = append(p.LimitedSkills, kwMidYongjin)
			p.UsedSkills = slices.DeleteFunc(p.UsedSkills, func(entry string) bool { return strings.HasPrefix(entry, "kw-mid-yongjin-card:") })
			g.announceSkill(seat, kwMidYongjin)
			kwMidYongjinNext(g, seat, 0)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			_, _, score := kwWuBestMove(g, t.seat, kwMidYongjinPool(g, t.seat))
			return score + 1, score > 0
		},
	})
	registerPrompt(kwMidYongjin+"-card", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 {
				return
			}
			from, c, ok := kwWuFieldCard(g, a.Cards[0].ID)
			if !ok || !isEquipKind(c.Kind) {
				return
			}
			destinations := kwWuMoveDestinations(g, a.Seat, from, c)
			if len(destinations) == 0 {
				kwMidYongjinNext(g, a.Seat, a.Amount)
				return
			}
			g.askPrompt(promptSpec{Key: kwMidYongjin + "-to", Name: "勇进", Seat: a.Seat, Source: a.Seat, Amount: a.Amount,
				CardID: c.ID, Eligible: destinations, MinTargets: 1, MaxTargets: 1, Text: "选择这张装备牌的移动目标"})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			c, _, score := kwWuBestMove(g, spec.Seat, spec.Pool)
			return promptAnswer{Cards: []card{c}, Declined: score <= 0}.base(spec), true
		},
	})
	registerPrompt(kwMidYongjin+"-to", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 {
				return
			}
			from, c, ok := kwWuFieldCard(g, a.CardID)
			to := a.Targets[0]
			if !ok || !isEquipKind(c.Kind) || !slices.Contains(kwWuMoveDestinations(g, a.Seat, from, c), to) || !g.removeAreaCard(from, c) {
				return
			}
			g.equipCard(to, c)
			g.onCardLost(from, c)
			g.Players[a.Seat].UsedSkills = append(g.Players[a.Seat].UsedSkills, kwMidYongjinMoved(c.ID))
			g.recordCombat(combatEvent{Type: "move", Source: a.Seat, Target: to, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: kwMidYongjin})
			g.record(fmt.Sprintf("「勇进」：将 %s 的「%s」移动给 %s", g.battleLogName(from), cardByID(c.Kind).Name, g.battleLogName(to)))
			kwMidSyncAllZones(g)
			kwMidYongjinNext(g, a.Seat, a.Amount+1)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			from, c, ok := kwWuFieldCard(g, spec.CardID)
			if !ok {
				return promptAnswer{}, false
			}
			a := promptAnswer{}.base(spec)
			best := 0.0
			for _, to := range spec.Eligible {
				if score := kwWuMoveScore(g, spec.Seat, from, to, c); score > best {
					best, a.Targets = score, []int{to}
				}
			}
			return a, len(a.Targets) == 1
		},
	})
}

/* ---------- 统一事件桥接 ---------- */

func kwMidGuixiuSpec(g *room, seat int, secondary bool) (promptSpec, bool) {
	p := &g.Players[seat]
	roleID, revealed := p.Role, p.MainRevealed
	key, tag := "kw-mid-guixiu-main", "main"
	if secondary {
		roleID, revealed, key, tag = p.SubRole, p.SubRevealed, "kw-mid-guixiu-sub", "sub"
	}
	if roleID != "guo_2070" || !revealed || p.Counters[key] != 0 {
		return promptSpec{}, false
	}
	p.mark(key, 1)
	return promptSpec{Key: kwMidGuixiu + "-reveal", Name: "闺秀", Seat: seat, Source: seat, Tag: tag, Skip: true,
		Text: "明置此武将牌，可摸两张牌"}, true
}

func kwMidJiliResponse(g *room, seat int, c card) {
	if !g.Pending || g.PendingTarget != seat {
		return
	}
	expected := ""
	switch g.PendingKind {
	case "strike", "archery":
		expected = "jink"
	case "savage", "duel", "luanwu", "tiaoxin", "collateral", "blade":
		expected = "slash"
	case "nullify":
		expected = "nullification"
	default:
		return
	}
	// 实体无懈已经在 packCardUsed 记过一次；转化无懈在这里补足。
	if g.PendingKind == "nullify" && c.Kind == "nullification" {
		return
	}
	played := g.effectiveCard(seat, c)
	if played.Kind == expected || g.playableAs(seat, c) == expected {
		kwMidJiliBump(g, seat, c)
	}
}

func kwMidRegisterShared() {
	registerKingdomWarSkillAliases(map[string]string{
		kwMidMashu:   "mashu",
		kwMidJiang:   "jiang",
		kwMidTiaoxin: "tiaoxin",
		kwMidZhiyu:   "zhiyu",
	})
	for _, id := range []string{kwMidMashu, kwMidHunshang, kwMidBaoling, kwMidYizhi, kwMidEnyuan, kwMidCongjian} {
		lockedSkills[id] = true
	}
	for _, id := range []string{kwMidXiongsuan, kwMidYongjin} {
		incarnationExcluded[id] = true
	}
	packOnUnlimitedSlash(func(g *room, seat int) bool {
		return g.KingdomWar != nil && slices.Contains(g.Players[seat].AcquiredSkills, kwShuPaoxiao) && g.hasSkill(seat, kwShuPaoxiao)
	})

	// 空技能占位不属于任何选将池；RulesPending 同时阻止其进入身份局候选。
	removedMain := general(kwMidRemovedMain, "已移除主将", "kingdom-internal", "", "male", 1)
	removedMain.RulesPending = true
	packRole{role: removedMain}.register()
	removedSub := general(kwMidRemovedSub, "已移除副将", "kingdom-internal", "", "male", 1)
	removedSub.RulesPending = true
	packRole{role: removedSub}.register()

	registerPrompt("kw-mid-change-offer", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && a.Option == "变更副将" {
				kwMidOfferChange(g, a.Seat, a.Source, a.CardKind)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: "变更副将", Declined: len(kwMidChangeCandidates(g, spec.Seat)) == 0}.base(spec), true
		},
	})
	registerPrompt("kw-mid-change-sub", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined {
				kwMidChangeSub(g, a.Seat, a.Option)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			if len(spec.Options) > 0 {
				a.Option = spec.Options[0]
			}
			return a, a.Option != ""
		},
	})
	registerPrompt("kw-mid-after-reveal", promptHandler{Resolve: func(g *room, a promptAnswer) {
		for seat := range g.seatCount() {
			kwMidSyncFishReveal(&g.Players[seat])
		}
		kwMidSyncTianfu(g, g.Turn)
	}})
	registerKingdomWarRevealGuard(func(g *room, seat int, secondary bool) error {
		if g.KingdomWar == nil || seat < 0 || seat >= g.seatCount() {
			return nil
		}
		p := &g.Players[seat]
		roleID := p.Role
		if secondary {
			roleID = p.SubRole
		}
		if roleID == "guo_2070" {
			// 守卫在真正明置之前执行；排队询问会在明置完成后结算。
			if secondary {
				if !p.SubRevealed && p.Counters["kw-mid-guixiu-sub"] == 0 {
					p.mark("kw-mid-guixiu-sub", 1)
					g.queuePrompt(promptSpec{Key: kwMidGuixiu + "-reveal", Name: "闺秀", Seat: seat, Source: seat, Tag: "sub", Skip: true, Text: "明置此武将牌，可摸两张牌"})
				}
			} else if !p.MainRevealed && p.Counters["kw-mid-guixiu-main"] == 0 {
				p.mark("kw-mid-guixiu-main", 1)
				g.queuePrompt(promptSpec{Key: kwMidGuixiu + "-reveal", Name: "闺秀", Seat: seat, Source: seat, Tag: "main", Skip: true, Text: "明置此武将牌，可摸两张牌"})
			}
		}
		if !secondary && roleID == "guo_2075" && !p.MainRevealed {
			kwMidSetTianfu(g, seat, kwMidQueue(g, seat, g.Turn))
		}
		g.queuePrompt(promptSpec{Key: "kw-mid-after-reveal", Seat: seat, Source: seat, Automatic: true})
		return nil
	})
	packOn("prepare", "kw-mid-reveal-sync", func(g *room, seat int) []promptSpec {
		kwMidSyncFishReveal(&g.Players[seat])
		kwMidSyncTianfu(g, seat)
		var specs []promptSpec
		for _, secondary := range []bool{false, true} {
			if spec, ok := kwMidGuixiuSpec(g, seat, secondary); ok {
				specs = append(specs, spec)
			}
		}
		return specs
	})
	packOnGameStart(func(g *room) {
		if g.KingdomWar == nil {
			return
		}
		kwMidSyncInitialHP(g)
		kwMidSyncAllZones(g)
		for seat := range g.seatCount() {
			p := &g.Players[seat]
			p.mark(kwMidHandCount, len(p.Hand)+1)
			if len(p.Hand) == 1 {
				p.mark(kwMidHandOnly, p.Hand[0].ID)
			}
		}
	})
	packOnTurnReset(func(g *room, seat int) {
		delete(g.Players[seat].Counters, "kw-mid-discard-phase")
		delete(g.Players[seat].Counters, "kw-mid-hengjiang-penalty")
		for playerSeat := range g.seatCount() {
			kwMidClearNiaoxiang(g, playerSeat)
			p := &g.Players[playerSeat]
			for key := range p.Counters {
				if strings.HasPrefix(key, kwMidLossSeen) || strings.HasPrefix(key, kwMidJiliSeen) {
					delete(p.Counters, key)
				}
			}
		}
		kwMidSyncTianfu(g, seat)
	})
	packOn("turn-end", "kw-mid-tianfu-clean", func(g *room, seat int) []promptSpec {
		kwMidSyncTianfu(g, -1)
		return nil
	})
	packOnDiscard(func(g *room, seat int, cards []card) {
		if g.KingdomWar == nil {
			return
		}
		if seat == g.Turn && g.TablePhase == "discard" {
			g.Players[seat].mark("kw-mid-discard-phase", 1)
		}
		kwMidNotePhaseLoss(g, seat, cards...)
		for _, c := range cards {
			kwMidTrackHand(g, seat, c.ID)
		}
	})
	packOnGain(func(g *room, seat int, cards []card) {
		if g.KingdomWar == nil {
			return
		}
		p := &g.Players[seat]
		for _, c := range cards {
			delete(p.Counters, kwMidLossSeen+strconv.Itoa(c.ID))
			delete(p.Counters, kwMidJiliSeen+strconv.Itoa(c.ID))
		}
		kwMidTrackHand(g, seat, -1)
		kwMidSyncZones(g, seat)
	})
	packOnCardUsed(func(g *room, seat int, c card) {
		if g.KingdomWar == nil {
			return
		}
		kwMidSyncAllZones(g)
		for other := range g.seatCount() {
			kwMidClearNiaoxiang(g, other)
		}
		kwMidJiliBump(g, seat, c)
		payment := []card{c}
		if c.Material != nil {
			payment = *c.Material
		}
		if g.Turn == seat && g.TablePhase == "play" {
			p := &g.Players[seat]
			phase := g.PhaseNumber + 1
			first := p.Counters["kw-mid-yongjue-phase"] != phase
			p.mark("kw-mid-yongjue-phase", phase)
			physical := slices.DeleteFunc(slices.Clone(payment), func(cost card) bool { return cost.ID <= 0 })
			if first && isSlashKind(c.Kind) && len(physical) > 0 {
				for _, holder := range g.livingTargets(func(owner int) bool {
					return kwMidSkill(g, owner, kwMidYongjue) && g.kingdomWarSameTeam(owner, seat)
				}) {
					g.queuePrompt(promptSpec{Key: kwMidYongjue, Name: "勇决", Seat: seat, Source: holder, Aim: holder,
						Pool: physical, Skip: true, Text: "此杀是你本阶段使用的第一张牌，可以获得之"})
				}
			}
		}
		kwMidNotePhaseLoss(g, seat, payment...)
		for _, cost := range payment {
			kwMidTrackHand(g, seat, cost.ID)
		}
		if isEquipKind(c.Kind) {
			for _, holder := range g.livingTargets(func(owner int) bool {
				return kwMidSkill(g, owner, kwMidDiaodu) && g.kingdomWarSameTeam(owner, seat)
			}) {
				if packMarkTurn(g, holder, "kw-mid-diaodu-equip") {
					continue
				}
				g.queuePrompt(promptSpec{Key: kwMidDiaodu + "-draw", Name: "调度", Seat: seat, Source: holder, Aim: holder, Skip: true,
					Text: "本回合首次有同势力角色使用装备牌，可以摸一张牌"})
			}
		}
	})
	packOnCardLost(func(g *room, seat int, c card) {
		if g.KingdomWar == nil || seat < 0 || seat >= g.seatCount() {
			return
		}
		p := &g.Players[seat]
		zone := p.Counters[kwMidZoneKey(c.ID)]
		kwMidNotePhaseLoss(g, seat, c)
		kwMidTrackHand(g, seat, c.ID)
		kwMidJiliResponse(g, seat, c)
		if g.Turn != seat && kwMidSkill(g, seat, kwMidTuntian) {
			g.queuePrompt(promptSpec{Key: kwMidTuntian, Name: "屯田", Seat: seat, Source: seat, Skip: true,
				Text: "你于回合外失去牌，可判定；非红桃则将判定牌置为田"})
		}
		if zone == 2 && kwMidSkill(g, seat, kwMidXuanlve) {
			targets := g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].handAndGear()) > 0 })
			if len(targets) > 0 {
				g.queuePrompt(promptSpec{Key: kwMidXuanlve, Name: "旋略", Seat: seat, Source: seat, Eligible: targets,
					MinTargets: 1, MaxTargets: 1, Skip: true, Text: "你失去装备区里的牌，可弃置一名其他角色的一张牌"})
			}
		}
		if g.Pending && g.PendingKind == "strike" {
			kwMidClearNiaoxiang(g, g.PendingSource)
		}
		p.mark(kwMidZoneKey(c.ID), 0)
	})
	packOnDodge(func(g *room, source, target int) { kwMidClearNiaoxiang(g, source) })
	packOnJudgeDone(func(g *room, seat int, judged card) bool {
		if g.KingdomWar != nil && g.Pending && (g.PendingKind == "strike" || g.PendingKind == "archery") &&
			g.PendingArmorTried && g.PendingTarget == seat && g.isRed(seat, judged) {
			// 八卦/八阵的红色判定视为打出一张无实体闪，也计入蒺藜。
			kwMidJiliBump(g, seat, card{Kind: "jink", Suit: "none"})
		}
		return false
	})

	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if g.KingdomWar == nil {
			return false, nil
		}
		kwMidSyncAllZones(g)
		kwMidClearNiaoxiang(g, e.Source)
		if e.Amount > 0 {
			deal := e.Source >= 0 && g.Turn != e.Source && kwMidSkill(g, e.Source, kwMidCongjian)
			receive := g.Turn == e.Target && kwMidSkill(g, e.Target, kwMidCongjian)
			if deal || receive {
				// 同一次自伤只加一次，不因“造成伤害”和“受到伤害”重复叠加。
				e.Amount++
				owner := e.Target
				if deal {
					owner = e.Source
				}
				g.announceSkill(owner, kwMidCongjian)
				g.record(g.battleLogName(owner) + " 的「从谏」令此伤害+1")
			}
		}
		if kwMidChuanxinApplies(g, e) {
			return false, []promptSpec{{Key: kwMidChuanxin, Name: "穿心", Seat: e.Source, Source: e.Source, Aim: e.Target, Skip: true,
				Text: "可防止此次杀或决斗伤害，令目标选择弃置所有装备并失去体力，或移除副将"}}
		}
		return false, nil
	})
	packOnDamagePoint(func(g *room, step pendingState, point int, fresh bool) bool {
		if g.KingdomWar == nil || !fresh || step.Damage <= 0 {
			return false
		}
		var specs []promptSpec
		if step.Source >= 0 && step.Source != step.Target && g.alive(step.Source) && g.alive(step.Target) {
			for _, pair := range [][2]int{{step.Source, step.Target}, {step.Target, step.Source}} {
				owner, other := pair[0], pair[1]
				if kwMidSkill(g, owner, kwMidWangxi) {
					specs = append(specs, promptSpec{Key: kwMidWangxi, Name: "忘隙", Seat: owner, Source: owner, Aim: other, Skip: true,
						Text: "造成或受到其他角色的1点伤害后，可与对方各摸一张牌"})
				}
			}
		}
		if kwMidSkill(g, step.Target, kwMidHengjiang) && g.alive(g.Turn) {
			specs = append(specs, promptSpec{Key: kwMidHengjiang, Name: "横江", Seat: step.Target, Source: step.Target, Aim: g.Turn, Skip: true,
				Text: "你受到1点伤害，可令当前回合角色本回合手牌上限-1"})
		}
		if len(specs) == 0 {
			return false
		}
		g.packResumeDamage(step, point)
		g.startPromptChain(specs)
		return true
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if g.KingdomWar == nil || step.Damage <= 0 {
			return nil
		}
		if step.Source >= 0 && step.Source < g.seatCount() {
			g.Players[step.Source].mark("kw-mid-damage-turn", g.TurnNumber+1)
		}
		var specs []promptSpec
		for _, holder := range g.livingTargets(func(owner int) bool { return g.kingdomWarSameTeam(owner, step.Target) }) {
			p := &g.Players[holder]
			if kwMidSkill(g, holder, kwMidQianhuan) {
				allowed := skillCardIDs(p.handAndGear(), func(c card) bool {
					suit := g.effectiveSuit(holder, c)
					return !slices.ContainsFunc(p.Fields, func(field card) bool { return g.effectiveSuit(holder, field) == suit })
				})
				if len(allowed) > 0 {
					specs = append(specs, promptSpec{Key: kwMidQianhuan, Name: "千幻", Seat: holder, Source: holder, Aim: step.Target,
						AllowedCards: allowed, Equipment: true, MinCards: 1, MaxCards: 1, Skip: true,
						Text: "同势力角色受到伤害，可将一张与武将牌上牌花色均不同的牌置于武将牌上"})
				}
			}
			if kwMidRoleSkill(g, holder, "guo_2065", kwMidZiliang, true) {
				if fields := kwMidFields(p, kwMidTuntian); len(fields) > 0 {
					specs = append(specs, promptSpec{Key: kwMidZiliang, Name: "资粮", Seat: holder, Source: holder, Aim: step.Target,
						Pool: fields, MinCards: 1, MaxCards: 1, Skip: true, Text: "可交给受伤的同势力角色一张田"})
				}
			}
		}
		if step.Source >= 0 && step.Source != step.Target && g.alive(step.Source) && g.alive(step.Target) {
			if kwMidSkill(g, step.Target, kwMidEnyuan) {
				spec := promptSpec{Key: kwMidEnyuan + "-reply", Name: "恩怨", Seat: step.Source, Source: step.Target, Aim: step.Target,
					Options: []string{"失去1点体力"}, OptionCards: map[string]int{"失去1点体力": 0},
					Text: "法正的恩怨：交给他一张手牌，或失去1点体力"}
				if len(g.Players[step.Source].Hand) > 0 {
					spec.Options = append([]string{"交给法正一张手牌"}, spec.Options...)
					spec.MinCards, spec.MaxCards = 0, 1
					spec.OptionCards["交给法正一张手牌"] = 1
				}
				specs = append(specs, spec)
			}
			if kwMidSkill(g, step.Target, kwMidFudi) && len(g.Players[step.Target].Hand) > 0 {
				specs = append(specs, promptSpec{Key: kwMidFudi, Name: "附敌", Seat: step.Target, Source: step.Target, Aim: step.Source,
					MinCards: 1, MaxCards: 1, Skip: true, Text: "可交给伤害来源一张手牌，再对其同势力中符合条件的一名角色造成1点伤害"})
			}
		}
		return specs
	})
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if g.KingdomWar == nil || used == nil {
			return nil
		}
		kwMidSyncAllZones(g)
		var specs []promptSpec
		for _, holder := range g.livingTargets(func(owner int) bool {
			return kwMidSkill(g, owner, kwMidYicheng) && g.kingdomWarSameTeam(owner, target)
		}) {
			specs = append(specs, promptSpec{Key: kwMidYicheng, Name: "疑城", Seat: holder, Source: source, Aim: target, Skip: true,
				Text: "同势力角色成为杀的目标，可令其摸一张牌然后弃置一张牌"})
		}
		if bits.OnesCount8(used.AffectedSeats) == 1 {
			for _, holder := range g.livingTargets(func(owner int) bool {
				return kwMidSkill(g, owner, kwMidQianhuan) && g.kingdomWarSameTeam(owner, target) && len(kwMidQianhuanCards(&g.Players[owner])) > 0
			}) {
				specs = append(specs, promptSpec{Key: kwMidQianhuan + "-cancel", Name: "千幻", Seat: holder, Source: source, Aim: target,
					CardID: used.UseID, CardKind: used.Kind, Tag: "slash", Pool: kwMidQianhuanCards(&g.Players[holder]),
					MinCards: 1, MaxCards: 1, Skip: true, Text: "可移去一张千幻牌，取消此杀的唯一目标"})
			}
		}
		if len(g.Players[target].equipment()) > 0 {
			for _, holder := range g.livingTargets(func(owner int) bool { return kwMidSkill(g, owner, kwMidFengshi) }) {
				if kwMidSiege(g, holder, source, target) {
					g.announceSkill(holder, kwMidFengshi)
					specs = append(specs, promptSpec{Key: kwMidFengshi, Name: "锋矢", Seat: target, Source: source, Aim: target,
						Pool: g.Players[target].equipment(), MinCards: 1, MaxCards: 1, Text: "围攻锋矢：须弃置装备区里的一张牌"})
					break
				}
			}
		}
		kwMidNiaoxiangTarget(g, source, target, used)
		return specs
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		if g.KingdomWar == nil || !isTrickKind(kind) {
			return false
		}
		for _, holder := range g.livingTargets(func(owner int) bool {
			return kwMidSkill(g, owner, kwMidQianhuan) && g.kingdomWarSameTeam(owner, target)
		}) {
			if kwMidQianhuanOffer(g, holder, source, target, 0, kind, "trick") {
				return true
			}
		}
		return false
	})
	packOnPlayEnd(func(g *room, seat int) {
		if g.KingdomWar == nil || g.Players[seat].SkipPlay {
			return
		}
		kwMidSyncAllZones(g)
		p := &g.Players[seat]
		if kwMidRoleSkill(g, seat, "guo_2067", kwMidBaoling, false) && kwMidHasSub(p) {
			removed := kwMidRemoveRole(g, seat, true, kwMidBaoling)
			if removed != "" {
				p.MaxHP += 3
				g.heal(seat, 3)
				if !slices.Contains(p.AcquiredSkills, "benghuai") {
					p.AcquiredSkills = append(p.AcquiredSkills, "benghuai")
				}
				g.announceSkill(seat, kwMidBaoling)
				g.record(g.battleLogName(seat) + " 的「暴凌」增加3点体力上限、回复3点体力并获得「崩坏」")
			}
		}
		var specs []promptSpec
		phase := g.PhaseNumber + 1
		for _, holder := range g.livingTargets(func(owner int) bool { return owner != seat && kwMidSkill(g, owner, kwMidDiancai) }) {
			p := &g.Players[holder]
			if p.Counters[kwMidLossPhase] == phase && p.Counters[kwMidLossCount] >= p.HP {
				specs = append(specs, promptSpec{Key: kwMidDiancai, Name: "典财", Seat: holder, Source: seat, Aim: seat, Skip: true,
					Text: fmt.Sprintf("此阶段失去至少 %d 张牌，可将手牌摸至体力上限，然后可以变更副将", p.HP)})
			}
		}
		g.startPromptChain(specs)
	})
}

func init() {
	kwMidRegisterShared()
	kwMidRegisterJiangwan()
	kwMidRegisterLidian()
	kwMidRegisterXushengMadai()
	kwMidRegisterDengai()
	kwMidRegisterSunce()
	kwMidRegisterDongzhuo()
	kwMidRegisterYuji()
	kwMidRegisterZangba()
	kwMidRegisterMifuren()
	kwMidRegisterChenwu()
	kwMidRegisterZhangren()
	kwMidRegisterCaohong()
	kwMidRegisterJiangqin()
	kwMidRegisterJiangwei()
	kwMidRegisterLijue()
	kwMidRegisterXunyou()
	kwMidRegisterShamoke()
	kwMidRegisterLvfan()
	kwMidRegisterFazheng()
	kwMidRegisterZhangxiu()
	kwMidRegisterLingtong()

	// 2066 鹰扬缺少“拼点牌亮出后、比较前”钩子；2068 千幻缺少覆盖桃与单目标群体牌等
	// 所有非装备牌的可中断唯一目标钩子。二者不设完成标记，其余武将全部官方技能均已接入。
	for gid := 2061; gid <= 2082; gid++ {
		if gid == 2066 || gid == 2068 {
			continue
		}
		kingdomWarImplemented[fmt.Sprintf("guo_%d", gid)] = true
	}
}
