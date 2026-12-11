package server

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

// 国战蜀基础包使用独立的 guo 技能 ID。只有文本、牌区、目标和结算均一致的
// 技能才在初始化时登记旧技别名，避免把身份局的额外效果带进国战。
const (
	kwShuRende     = "guo_2015_1"
	kwShuWusheng   = "guo_2016_1"
	kwShuPaoxiao   = "guo_2017_1"
	kwShuGuanxing  = "guo_2018_1"
	kwShuKongcheng = "guo_2018_2"
	kwShuLongdan   = "guo_2019_1"
	kwShuMashu     = "guo_2020_1"
	kwShuTieji     = "guo_2020_2"
	kwShuJizhi     = "guo_2021_1"
	kwShuQicai     = "guo_2021_2"
	kwShuLiegong   = "guo_2022_1"
	kwShuKuanggu   = "guo_2023_1"
	kwShuLianhuan  = "guo_2024_1"
	kwShuNiepan    = "guo_2024_2"
	kwShuBazhen    = "guo_2025_1"
	kwShuHuoji     = "guo_2025_2"
	kwShuKanpo     = "guo_2025_3"
	kwShuXiangle   = "guo_2026_1"
	kwShuFangquan  = "guo_2026_2"
	kwShuHuoshou   = "guo_2027_1"
	kwShuZaiqi     = "guo_2027_2"
	kwShuJuxiang   = "guo_2028_1"
	kwShuLieren    = "guo_2028_2"
	kwShuShushen   = "guo_2029_1"
	kwShuShenzhi   = "guo_2029_2"
)

// kwShuSkill 在通用明置检查之外，再落实铁骑“仅所选武将牌失效”。
// 锁定技不受铁骑影响；其它旧版通用失效标记仍由 hasSkill 处理。
func (g *room) kwShuSkill(seat int, id string) bool {
	if g.KingdomWar == nil || seat < 0 || seat >= g.seatCount() || !g.hasSkill(seat, id) {
		return false
	}
	if lockedSkills[id] {
		return true
	}
	p := &g.Players[seat]
	for _, roleID := range []string{p.Role, p.SubRole} {
		role := roleByID(roleID)
		if role != nil && slices.ContainsFunc(role.Skills, func(skill skillInfo) bool { return skill.ID == id }) &&
			p.Counters[kwShuTieji+":"+roleID] == g.TurnNumber+1 {
			return false
		}
	}
	return true
}

func (g *room) kwShuHiddenNiepan(seat int) bool {
	if g.KingdomWar == nil || seat < 0 || seat >= g.seatCount() {
		return false
	}
	p := &g.Players[seat]
	if p.Broken || p.HP > 0 || slices.Contains(p.LimitedSkills, kwShuNiepan) {
		return false
	}
	for _, pair := range []struct {
		id       string
		revealed bool
	}{{p.Role, p.MainRevealed}, {p.SubRole, p.SubRevealed}} {
		if pair.revealed {
			continue
		}
		if role := roleByID(pair.id); role != nil && slices.ContainsFunc(role.Skills, func(skill skillInfo) bool {
			return skill.ID == kwShuNiepan
		}) {
			return true
		}
	}
	return false
}

func (g *room) kwShuContinueAfterDraw(seat int) {
	if g.Phase != playing || !g.alive(seat) {
		return
	}
	if g.Pending || len(g.PendingQueue) > 0 || len(g.PromptChain) > 0 {
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-play-start", Target: seat})
		return
	}
	g.enterPlayPhase(seat)
}

func kwShuUseID(used *card) int {
	if used == nil {
		return 0
	}
	return used.UseID
}

func kwShuSlashKey(skill string, source, target, useID int) string {
	return fmt.Sprintf("%s:%d:%d:%d", skill, source, target, useID)
}

func kwShuClearSlashMarks(g *room, source, target int, used *card) {
	p := &g.Players[source]
	useID := kwShuUseID(used)
	for _, id := range []string{kwShuTieji, kwShuLiegong, kwShuKongcheng, kwShuXiangle} {
		delete(p.Counters, kwShuSlashKey(id, source, target, useID))
	}
	delete(g.Players[target].Counters, kwShuSlashKey(kwShuKongcheng, source, target, useID))
	delete(g.Players[target].Counters, kwShuSlashKey(kwShuXiangle, source, target, useID))
}

func kwShuSlashNoJink(g *room, source, target int, used *card) bool {
	p := &g.Players[source]
	for _, id := range []string{kwShuTieji, kwShuLiegong} {
		if p.Counters[kwShuSlashKey(id, source, target, kwShuUseID(used))] == g.TurnNumber+1 {
			return true
		}
	}
	return false
}

// kwShuPlayConverted 让转化牌继续经过统一的目标、支付、使用记录和响应队列。
// playEffectiveCard 只自动移除手牌，因此这里先核验并移出转化所用的装备。
func (g *room) kwShuPlayConverted(seat int, action move, converted card, payment []card) error {
	p := &g.Players[seat]
	for _, c := range payment {
		if slices.ContainsFunc(p.Hand, func(hand card) bool { return hand.ID == c.ID }) {
			continue
		}
		if !slices.ContainsFunc(p.equipment(), func(equipment card) bool { return equipment.ID == c.ID }) {
			return promptError("用于转化的牌已不在你的手牌或装备区")
		}
	}
	for _, c := range payment {
		if slices.ContainsFunc(p.Hand, func(hand card) bool { return hand.ID == c.ID }) {
			continue
		}
		if g.takeSlot(seat, c) {
			g.onCardLost(seat, c)
		}
	}
	return g.playEffectiveCard(seat, action, converted, payment)
}

func kwShuPaymentIDs(g *room, seat int, info skillAction) []int {
	p := &g.Players[seat]
	pool := slices.Clone(p.Hand)
	if info.Equipment {
		pool = append(pool, p.equipment()...)
	}
	pool = slices.DeleteFunc(pool, func(c card) bool {
		return info.AllowedCards != nil && !slices.Contains(info.AllowedCards, c.ID)
	})
	slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
	if len(pool) == 0 {
		return nil
	}
	return []int{pool[0].ID}
}

func kwShuConversionMatch(g *room, seat int, id, choice string, c card) bool {
	if g.qianxiBlocked(seat, c) || g.fuhunJieBlocked(seat, c) {
		return false
	}
	switch id {
	case kwShuWusheng:
		return choice == "slash" && g.isRed(seat, c)
	case kwShuLongdan:
		if choice == "jink" {
			return isSlashKind(c.Kind)
		}
		return choice == "slash" && c.Kind == "jink"
	}
	return false
}

func kwShuConversionTargets(g *room, seat int, id string, cost card) []int {
	converted := cost
	converted.Kind, converted.OriginalKind, converted.ConvertedBy = "slash", cost.Kind, id
	converted.Material = &[]card{cost}
	return g.livingTargets(func(other int) bool {
		resolved, err := g.cardTarget(seat, converted, other)
		return err == nil && resolved == other
	})
}

func (g *room) kwShuConversionActions(seat int, id string) []skillAction {
	if !g.kwShuSkill(seat, id) {
		return nil
	}
	p := &g.Players[seat]
	choice, equipment := "slash", id == kwShuWusheng
	if g.Pending {
		if id == kwShuLongdan && (g.PendingKind == "strike" || g.PendingKind == "archery") {
			choice = "jink"
		} else if !slices.Contains([]string{"savage", "duel", "luanwu", "tiaoxin", "collateral", "blade"}, g.PendingKind) {
			return nil
		}
		if p.NoSlash && choice == "slash" {
			return nil
		}
	} else if p.NoSlash || p.NoStrike || !g.canStrike(seat) {
		return nil
	}
	pool := slices.Clone(p.Hand)
	if equipment {
		pool = append(pool, p.equipment()...)
	}
	allowed := skillCardIDs(pool, func(c card) bool { return kwShuConversionMatch(g, seat, id, choice, c) })
	if len(allowed) == 0 {
		return nil
	}
	a := actionFor(id, choice, 1, "")
	a.AllowedCards, a.Equipment = allowed, equipment
	if id == kwShuLongdan {
		if choice == "jink" {
			a.Name = "龙胆·杀当闪"
		} else {
			a.Name = "龙胆·闪当杀"
		}
	} else {
		a.Name = "武圣·红色牌当杀"
	}
	if g.Pending {
		if g.PendingKind == "luanwu" {
			a.Aim, a.EligibleTargets = "eligible", g.chaosTargets(seat)
			if len(a.EligibleTargets) == 0 {
				return nil
			}
		}
		return []skillAction{a}
	}
	var costs, targets []int
	for _, c := range pool {
		if !slices.Contains(allowed, c.ID) {
			continue
		}
		valid := kwShuConversionTargets(g, seat, id, c)
		if len(valid) == 0 {
			continue
		}
		costs = append(costs, c.ID)
		for _, target := range valid {
			if !slices.Contains(targets, target) {
				targets = append(targets, target)
			}
		}
	}
	if len(costs) == 0 || len(targets) == 0 {
		return nil
	}
	a.AllowedCards, a.EligibleTargets = costs, targets
	a.Targets, a.MinTargets = min(g.maxSlashTargets(seat, "slash"), len(targets)), 1
	return []skillAction{a}
}

func (g *room) kwShuConversionValid(seat int, info skillAction, selected []card) bool {
	return len(selected) == 1 && g.kwShuSkill(seat, info.ID) &&
		kwShuConversionMatch(g, seat, info.ID, info.Choice, selected[0])
}

func (g *room) kwShuConversionUse(seat int, action move, info skillAction, selected []card, targets []int) error {
	if len(selected) != 1 {
		return promptError("转化技须选择一张牌")
	}
	converted := selected[0]
	converted.Kind, converted.OriginalKind, converted.ConvertedBy = info.Choice, selected[0].Kind, info.ID
	converted.Material = &selected
	if g.Pending {
		if info.Choice == "slash" && g.Players[seat].NoSlash {
			return promptError("本回合不能使用或打出杀")
		}
		if len(targets) > 0 {
			action.Target, action.Targets = targets[0], targets
		}
		g.takeSkillCards(seat, selected, true)
		if info.Choice == "jink" {
			return g.resolveDeclaredResponse(seat, action, converted, selected...)
		}
		return g.resolveSkillSlashResponse(seat, action, converted, selected...)
	}
	if len(targets) == 0 {
		return promptError("请选择杀的合法目标")
	}
	converted.Kind = "slash"
	for _, target := range targets {
		resolved, err := g.cardTarget(seat, converted, target)
		if err != nil || resolved != target {
			return promptError("所选角色不能成为这张杀的目标")
		}
	}
	action.Target, action.Targets = targets[0], targets
	return g.kwShuPlayConverted(seat, action, converted, selected)
}

func kwShuConversionScore(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
	if g.Pending || len(selected) != 1 || m.Target < 0 || g.sameTeam(t.seat, m.Target) {
		return 0, false
	}
	converted := selected[0]
	converted.Kind, converted.OriginalKind, converted.ConvertedBy = "slash", selected[0].Kind, info.ID
	converted.Material = &selected
	m.Targets = []int{m.Target}
	score := t.slashValue(&converted, m.Target, 1) - .45*float64(aiCardValue(selected[0]))
	for _, target := range info.EligibleTargets {
		if len(m.Targets) >= info.Targets || target == m.Target || g.sameTeam(t.seat, target) {
			continue
		}
		if resolved, err := g.cardTarget(t.seat, converted, target); err != nil || resolved != target {
			continue
		}
		if value := t.slashValue(&converted, target, 1); value > 0 {
			m.Targets = append(m.Targets, target)
			score += value
		}
	}
	return score, score > 0
}

func kwShuRendeOptions(g *room, seat int) []string {
	p := &g.Players[seat]
	var options []string
	if p.HP < p.MaxHP && p.Counters["caishi-self"] != g.TurnNumber+1 {
		options = append(options, "桃")
	}
	if g.wineBlockReason(seat) == "" {
		options = append(options, "酒")
	}
	for _, kind := range []string{"slash", "fire_slash", "thunder_slash"} {
		converted := card{Kind: kind, Suit: "none", ConvertedBy: kwShuRende}
		if _, err := g.cardTarget(seat, converted, -1); err == nil {
			options = append(options, cardByID(kind).Name)
		}
	}
	return options
}

func kwShuBasicKind(option string) string {
	return map[string]string{"桃": "peach", "酒": "analeptic", "杀": "slash", "火杀": "fire_slash", "雷杀": "thunder_slash"}[option]
}

func kwShuCardList(cards []card) string {
	faces := make([]string, 0, len(cards))
	for _, c := range cards {
		faces = append(faces, fmt.Sprintf("「%s」%s%s", cardByID(c.Kind).Name, suitName(c.suit()), rankName(c.rank())))
	}
	return strings.Join(faces, "、")
}

func (g *room) kwShuGuanxingPlace(seat int, pool []card) {
	if len(pool) == 0 {
		return
	}
	g.askPrompt(promptSpec{Key: kwShuGuanxing + "-place", Name: "观星", Seat: seat, Source: seat,
		Pool: pool, PoolOwned: true, Options: []string{"置于牌堆顶", "置于牌堆底"}, MinCards: 1, MaxCards: 1,
		Text: "依次选择一张牌置于牌堆顶或牌堆底；后置于牌堆顶的牌更靠近牌堆顶"})
}

func (g *room) kwShuTiejiApply(a promptAnswer) {
	if !g.alive(a.Seat) || !g.alive(a.Aim) || !g.kwShuSkill(a.Seat, kwShuTieji) {
		return
	}
	target := &g.Players[a.Aim]
	roleID, position := target.Role, "主将"
	if a.Option == "副将" {
		roleID, position = target.SubRole, "副将"
		if !target.SubRevealed {
			return
		}
	} else if a.Option != "主将" || !target.MainRevealed {
		return
	}
	role := roleByID(roleID)
	if role == nil {
		return
	}
	g.announceSkill(a.Seat, kwShuTieji)
	target.mark(kwShuTieji+":"+roleID, g.TurnNumber+1)
	key := kwShuSlashKey(kwShuTieji, a.Seat, a.Aim, a.CardID)
	g.Players[a.Seat].mark(key, g.TurnNumber+1)
	g.record(fmt.Sprintf("%s 发动「铁骑」，判定为%s，%s 的%s %s 上的非锁定技本回合失效",
		g.battleLogName(a.Seat), suitName(a.CardKind), g.battleLogName(a.Aim), position, role.Name))
	allowed := skillCardIDs(target.handAndGear(), func(c card) bool { return g.effectiveSuit(a.Aim, c) == a.CardKind })
	if len(allowed) > 0 {
		g.askPrompt(promptSpec{Key: kwShuTieji + "-discard", Name: "铁骑", Seat: a.Aim, Source: a.Seat, Aim: a.Aim,
			CardID: a.CardID, CardKind: a.CardKind, AllowedCards: allowed, MinCards: 1, MaxCards: 1, Equipment: true, Skip: true,
			Text: "可弃置一张与判定结果花色相同的牌；否则不能使用闪响应此杀"})
	} else {
		g.record(g.battleLogName(a.Aim) + " 没有同花色牌可弃置，不能使用闪响应此杀")
	}
}

func (g *room) kwShuLierenTake(source, target int) {
	if !g.alive(source) || !g.alive(target) {
		return
	}
	p := &g.Players[target]
	var options []string
	if len(p.Hand) > 0 {
		options = append(options, "随机获得一张手牌")
	}
	for _, c := range p.equipment() {
		options = append(options, "获得装备:"+strconv.Itoa(c.ID))
	}
	if len(options) == 0 {
		return
	}
	g.askPrompt(promptSpec{Key: kwShuLieren + "-take", Name: "烈刃", Seat: source, Source: source, Aim: target,
		Options: options, Text: "烈刃拼点获胜：获得对方一张手牌（随机）或一张已装备的牌"})
}

func init() {
	registerKingdomWarSkillAliases(map[string]string{
		kwShuPaoxiao: "paoxiao",
		kwShuMashu:   "mashu",
		kwShuQicai:   "qicai",
		kwShuBazhen:  "bazhen",
		kwShuKanpo:   "kanpo",
		kwShuHuoshou: "huoshou",
		kwShuJuxiang: "juxiang",
	})
	for _, id := range []string{kwShuPaoxiao, kwShuKongcheng, kwShuMashu, kwShuQicai, kwShuKuanggu,
		kwShuBazhen, kwShuXiangle, kwShuHuoshou, kwShuJuxiang} {
		lockedSkills[id] = true
	}

	/* ---------- 刘备 · 仁德 ---------- */
	registerPackSkill(kwShuRende, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.kwShuSkill(seat, kwShuRende) || len(p.Hand) == 0 {
				return nil
			}
			phase := g.PhaseNumber + 1
			targets := g.livingTargets(func(other int) bool {
				return other != seat && p.Counters[fmt.Sprintf("%s:target:%d", kwShuRende, other)] != phase
			})
			if len(targets) == 0 {
				return nil
			}
			a := actionFor(kwShuRende, "", 0, "eligible")
			a.Min, a.Max, a.EligibleTargets = 1, len(p.Hand), targets
			return []skillAction{a}
		},
		Cards: func(g *room, seat int, info skillAction) []int {
			p := &g.Players[seat]
			pool := slices.Clone(p.Hand)
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			if len(pool) == 0 {
				return nil
			}
			want := 1
			phase := g.PhaseNumber + 1
			count := p.Counters[kwShuRende+":count"]
			if p.Counters[kwShuRende+":phase"] != phase {
				count = 0
			}
			if count < 2 && len(pool) >= 2-count {
				want = 2 - count
			}
			return skillCardIDs(pool[:want], func(card) bool { return true })
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) != 1 || len(selected) == 0 {
				return promptError("仁德须交给一名其他角色至少一张手牌")
			}
			p, target := &g.Players[seat], targets[0]
			phase := g.PhaseNumber + 1
			if p.Counters[fmt.Sprintf("%s:target:%d", kwShuRende, target)] == phase {
				return promptError("本阶段已对该角色发动过仁德")
			}
			p.mark(fmt.Sprintf("%s:target:%d", kwShuRende, target), phase)
			if p.Counters[kwShuRende+":phase"] != phase {
				p.mark(kwShuRende+":phase", phase)
				p.mark(kwShuRende+":count", 0)
			}
			before := p.Counters[kwShuRende+":count"]
			p.mark(kwShuRende+":count", before+len(selected))
			for _, c := range selected {
				if !g.removeCard(seat, c) {
					return promptError("用于仁德的牌已不在手中")
				}
				g.onCardLost(seat, c)
			}
			if g.Turn != target && g.kwShuSkill(target, kwShuKongcheng) {
				stored := make([]card, 0, len(selected))
				for _, c := range selected {
					c = c.physical()
					c.ConvertedBy = kwShuKongcheng
					stored = append(stored, c)
				}
				g.Players[target].Fields = append(g.Players[target].Fields, stored...)
				g.announceSkill(target, kwShuKongcheng)
				g.recordCombat(combatEvent{Type: "reveal", Source: target, Target: target, Skill: kwShuKongcheng,
					Detail: "回合外获得的牌正面朝上置于武将牌上"}, stored...)
				g.record(fmt.Sprintf("「空城」将 %s 交给的 %d 张牌置于武将牌上", g.battleLogName(seat), len(stored)))
			} else {
				g.receiveCards(target, selected...)
			}
			g.receivedFrom(target, seat, len(selected))
			g.recordCombat(combatEvent{Type: "give", Source: seat, Target: target, Skill: kwShuRende, Count: len(selected)})
			g.record(fmt.Sprintf("%s 发动「仁德」，将 %d 张手牌交给 %s", g.battleLogName(seat), len(selected), g.battleLogName(target)))
			if before < 2 && before+len(selected) >= 2 {
				if options := kwShuRendeOptions(g, seat); len(options) > 0 {
					g.askPrompt(promptSpec{Key: kwShuRende + "-basic", Name: "仁德", Seat: seat, Source: seat,
						Options: options, Skip: true, Text: "本阶段以此法给出第二张牌，可视为使用一张基本牌；杀仍有次数限制"})
				}
			}
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) == 0 || !g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			p := &g.Players[t.seat]
			cost := 0.0
			for _, c := range selected {
				cost += .3 * float64(aiCardValue(c))
			}
			need := g.aiCardNeed(m.Target)
			bonus := 0.0
			phase := g.PhaseNumber + 1
			count := p.Counters[kwShuRende+":count"]
			if p.Counters[kwShuRende+":phase"] != phase {
				count = 0
			}
			if count < 2 && count+len(selected) >= 2 {
				bonus = 3.5
			}
			return 2.2*need*float64(len(selected)) + bonus - cost, len(selected) > 0
		},
	})
	registerPrompt(kwShuRende+"-basic", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.kwShuSkill(a.Seat, kwShuRende) {
				return
			}
			kind := kwShuBasicKind(a.Option)
			if kind == "" {
				return
			}
			converted := card{Kind: kind, Suit: "none", ConvertedBy: kwShuRende}
			if !isSlashKind(kind) {
				if err := g.playEffectiveCard(a.Seat, move{Action: "play", Target: a.Seat}, converted, nil); err != nil {
					g.record("「仁德」未能使用基本牌：" + err.Error())
				}
				return
			}
			targets := g.livingTargets(func(other int) bool {
				resolved, err := g.cardTarget(a.Seat, converted, other)
				return err == nil && resolved == other
			})
			if len(targets) > 0 {
				g.askPrompt(promptSpec{Key: kwShuRende + "-slash", Name: "仁德", Seat: a.Seat, Source: a.Seat,
					CardKind: kind, Eligible: targets, MinTargets: 1, MaxTargets: min(g.maxSlashTargets(a.Seat, kind), len(targets)),
					Skip: true, Text: "选择仁德视为使用的杀的目标"})
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			if g.Players[spec.Seat].HP < g.Players[spec.Seat].MaxHP && slices.Contains(spec.Options, "桃") {
				a.Option = "桃"
				return a, true
			}
			for _, option := range []string{"火杀", "雷杀", "杀"} {
				if slices.Contains(spec.Options, option) {
					a.Option = option
					return a, true
				}
			}
			a.Declined = true
			return a, true
		},
	})
	registerPrompt(kwShuRende+"-slash", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) == 0 || !isSlashKind(a.CardKind) {
				return
			}
			converted := card{Kind: a.CardKind, Suit: "none", ConvertedBy: kwShuRende}
			if err := g.playEffectiveCard(a.Seat, move{Action: "play", Target: a.Targets[0], Targets: a.Targets}, converted, nil); err != nil {
				g.record("「仁德」未能使用杀：" + err.Error())
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(spec)
			t := g.aiTactics(spec.Seat, aiExpert)
			converted := card{Kind: spec.CardKind, Suit: "none", ConvertedBy: kwShuRende}
			best, bestScore := -1, 0.0
			for _, target := range spec.Eligible {
				if g.sameTeam(spec.Seat, target) {
					continue
				}
				if score := t.slashValue(&converted, target, 1); score > bestScore {
					best, bestScore = target, score
				}
			}
			if best >= 0 {
				a.Declined, a.Targets = false, []int{best}
			}
			return a, true
		},
	})

	/* ---------- 关羽 · 武圣；赵云 · 龙胆 ---------- */
	for _, id := range []string{kwShuWusheng, kwShuLongdan} {
		id := id
		registerPackSkill(id, packSkill{
			Keep: true, Respond: true,
			Actions: func(g *room, seat int) []skillAction { return g.kwShuConversionActions(seat, id) },
			Valid: func(g *room, seat int, info skillAction, selected []card) bool {
				return g.kwShuConversionValid(seat, info, selected)
			},
			Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
				return g.kwShuConversionUse(seat, action, info, selected, targets)
			},
			Cards: kwShuPaymentIDs,
			Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
				return kwShuConversionScore(g, t, info, selected, m)
			},
		})
	}

	/* ---------- 诸葛亮 · 观星、空城 ---------- */
	packOn("prepare", kwShuGuanxing, func(g *room, seat int) []promptSpec {
		if !g.kwShuSkill(seat, kwShuGuanxing) || len(g.Deck)+len(g.Discard) == 0 {
			return nil
		}
		count := min(5, len(g.livingTargets(func(int) bool { return true })))
		return []promptSpec{{Key: kwShuGuanxing, Name: "观星", Seat: seat, Source: seat, Amount: count,
			Options: []string{"发动"}, Skip: true, Text: fmt.Sprintf("可观看牌堆顶至多 %d 张牌，并以任意顺序置于牌堆顶或牌堆底", count)}}
	})
	registerPrompt(kwShuGuanxing, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.kwShuSkill(a.Seat, kwShuGuanxing) {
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
			g.announceSkill(a.Seat, kwShuGuanxing)
			g.record(fmt.Sprintf("%s 发动「观星」，观看牌堆顶 %d 张牌", g.battleLogName(a.Seat), len(pool)))
			g.PrivateLog = append(g.PrivateLog, privateLogEntry{Seat: a.Seat, After: g.LogOffset + len(g.Log),
				Message: "观星观看：" + kwShuCardList(pool) + "（仅自己可见）"})
			g.kwShuGuanxingPlace(a.Seat, pool)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: "发动"}.base(spec), true
		},
	})
	registerPrompt(kwShuGuanxing+"-place", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 {
				return
			}
			c := a.Cards[0]
			if a.Option == "置于牌堆顶" {
				g.Deck = append(g.Deck, c)
			} else if a.Option == "置于牌堆底" {
				g.Deck = append([]card{c}, g.Deck...)
			} else {
				return
			}
			rest := slices.DeleteFunc(slices.Clone(a.Pool), func(other card) bool { return other.ID == c.ID })
			g.PrivateLog = append(g.PrivateLog, privateLogEntry{Seat: a.Seat, After: g.LogOffset + len(g.Log),
				Message: fmt.Sprintf("观星：将「%s」%s（仅自己可见）", cardByID(c.Kind).Name, a.Option)})
			g.kwShuGuanxingPlace(a.Seat, rest)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			pool := slices.Clone(spec.Pool)
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			a := promptAnswer{Option: "置于牌堆底"}.base(spec)
			if len(pool) > 0 {
				a.Cards = pool[:1]
				if aiCardValue(pool[0]) >= 6 {
					a.Option = "置于牌堆顶"
				}
			}
			return a, true
		},
	})
	packOnTargetBlocked(func(g *room, seat int, played card, other int) bool {
		return (isSlashKind(played.Kind) || played.Kind == "duel") && g.kwShuSkill(other, kwShuKongcheng) && len(g.Players[other].Hand) == 0
	})
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		kwShuClearSlashMarks(g, source, target, used)
		if !g.kwShuSkill(target, kwShuKongcheng) || len(g.Players[target].Hand) != 0 {
			return nil
		}
		return []promptSpec{{Key: kwShuKongcheng + "-cancel", Name: "空城", Seat: target, Source: source, Aim: target,
			CardID: kwShuUseID(used), Automatic: true}}
	})
	registerPrompt(kwShuKongcheng+"-cancel", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !g.alive(a.Seat) || len(g.Players[a.Seat].Hand) != 0 || !g.kwShuSkill(a.Seat, kwShuKongcheng) {
			return
		}
		g.announceSkill(a.Seat, kwShuKongcheng)
		g.Players[a.Seat].mark(kwShuSlashKey(kwShuKongcheng, a.Source, a.Seat, a.CardID), g.TurnNumber+1)
		g.record(g.battleLogName(a.Seat) + " 发动「空城」，取消此杀的目标")
	}})
	packOnSlashDivert(func(g *room, source, target int, used *card, damage int) bool {
		p := &g.Players[target]
		if p.Counters[kwShuSlashKey(kwShuKongcheng, source, target, kwShuUseID(used))] != g.TurnNumber+1 {
			return false
		}
		delete(p.Counters, kwShuSlashKey(kwShuKongcheng, source, target, kwShuUseID(used)))
		g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Card: usedKind(used), Skill: kwShuKongcheng, Detail: "空城取消目标"})
		return true
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		if kind != "duel" || !g.kwShuSkill(target, kwShuKongcheng) || len(g.Players[target].Hand) != 0 {
			return false
		}
		g.announceSkill(target, kwShuKongcheng)
		g.record(g.battleLogName(target) + " 发动「空城」，取消决斗的目标")
		g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Card: kind, Skill: kwShuKongcheng, Detail: "空城取消目标"})
		return true
	})
	packOn("draw-start", kwShuKongcheng+"-take", func(g *room, seat int) []promptSpec {
		if !g.kwShuSkill(seat, kwShuKongcheng) || !slices.ContainsFunc(g.Players[seat].Fields, func(c card) bool {
			return c.ConvertedBy == kwShuKongcheng
		}) {
			return nil
		}
		return []promptSpec{{Key: kwShuKongcheng + "-take", Name: "空城", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt(kwShuKongcheng+"-take", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !g.alive(a.Seat) || !g.kwShuSkill(a.Seat, kwShuKongcheng) {
			return
		}
		p := &g.Players[a.Seat]
		var cards, kept []card
		for _, c := range p.Fields {
			if c.ConvertedBy == kwShuKongcheng {
				cards = append(cards, c.physical())
			} else {
				kept = append(kept, c)
			}
		}
		if len(cards) == 0 {
			return
		}
		p.Fields = kept
		g.announceSkill(a.Seat, kwShuKongcheng)
		g.receiveCards(a.Seat, cards...)
		g.record(fmt.Sprintf("%s 在摸牌阶段开始时获得武将牌上的 %d 张牌", g.battleLogName(a.Seat), len(cards)))
	}})

	/* ---------- 马超 · 铁骑 ---------- */
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if !g.kwShuSkill(source, kwShuTieji) || !g.alive(target) || len(g.Deck)+len(g.Discard) == 0 {
			return nil
		}
		p := &g.Players[target]
		var options []string
		if p.MainRevealed && roleByID(p.Role) != nil {
			options = append(options, "主将")
		}
		if p.SubRevealed && roleByID(p.SubRole) != nil {
			options = append(options, "副将")
		}
		if len(options) == 0 {
			return nil
		}
		return []promptSpec{{Key: kwShuTieji, Name: "铁骑", Seat: source, Source: source, Aim: target,
			CardID: kwShuUseID(used), Options: []string{"发动"}, Skip: true,
			Text: "可判定并选择目标的一张明置武将牌；该武将牌上的非锁定技本回合失效，目标须弃置同花色牌，否则不能使用闪"}}
	})
	registerPrompt(kwShuTieji, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) || !g.kwShuSkill(a.Seat, kwShuTieji) {
				return
			}
			judged, ok := g.judge(a.Seat, "none")
			if !ok {
				return
			}
			suit := g.effectiveSuit(a.Seat, judged)
			g.finishJudge(a.Seat, judged)
			target := &g.Players[a.Aim]
			var options []string
			if target.MainRevealed && roleByID(target.Role) != nil {
				options = append(options, "主将")
			}
			if target.SubRevealed && roleByID(target.SubRole) != nil {
				options = append(options, "副将")
			}
			if len(options) > 0 {
				g.askPrompt(promptSpec{Key: kwShuTieji + "-role", Name: "铁骑", Seat: a.Seat, Source: a.Seat, Aim: a.Aim,
					CardID: a.CardID, CardKind: suit, Options: options, Text: "选择一张明置的武将牌，令其上的非锁定技本回合失效"})
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(spec.Seat, spec.Aim), Option: "发动"}.base(spec), true
		},
	})
	registerPrompt(kwShuTieji+"-role", promptHandler{
		Resolve: func(g *room, a promptAnswer) { g.kwShuTiejiApply(a) },
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			best, bestScore := "", -1
			p := &g.Players[spec.Aim]
			for _, pair := range []struct {
				option   string
				id       string
				revealed bool
			}{{"主将", p.Role, p.MainRevealed}, {"副将", p.SubRole, p.SubRevealed}} {
				if !pair.revealed || roleByID(pair.id) == nil || !slices.Contains(spec.Options, pair.option) {
					continue
				}
				score := 0
				for _, skill := range roleByID(pair.id).Skills {
					if !lockedSkills[skill.ID] && !strings.Contains(skill.Text, "锁定技") && g.hasSkill(spec.Aim, skill.ID) {
						score++
					}
				}
				if score > bestScore {
					best, bestScore = pair.option, score
				}
			}
			a.Option = best
			return a, best != ""
		},
	})
	registerPrompt(kwShuTieji+"-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			key := kwShuSlashKey(kwShuTieji, a.Source, a.Seat, a.CardID)
			if a.Declined || len(a.Cards) != 1 || g.effectiveSuit(a.Seat, a.Cards[0]) != a.CardKind {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			delete(g.Players[a.Source].Counters, key)
			g.record(g.battleLogName(a.Seat) + " 弃置同花色牌，仍可使用闪响应此杀")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(spec)
			pool := g.Players[spec.Seat].handAndGear()
			pool = slices.DeleteFunc(pool, func(c card) bool { return !slices.Contains(spec.AllowedCards, c.ID) })
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			if len(pool) > 0 {
				a.Declined, a.Cards = false, pool[:1]
			}
			return a, true
		},
	})

	/* ---------- 黄月英 · 集智 ---------- */
	kwShuJizhiOffer := func(g *room, seat int) {
		if g.kwShuSkill(seat, kwShuJizhi) {
			g.queuePrompt(promptSpec{Key: kwShuJizhi, Name: "集智", Seat: seat, Source: seat, Skip: true, Text: "使用普通锦囊牌，可摸一张牌"})
		}
	}
	packOnCardUsed(func(g *room, seat int, c card) {
		if isTrickKind(c.Kind) {
			kwShuJizhiOffer(g, seat)
		}
	})
	// 旧看破的响应通道在 packCardUsed 之前只记录实体黑牌；此处只补这类转化无懈，
	// 实体无懈和其余普通锦囊已由上面的统一用牌钩子处理，不会重复发动。
	packOnCardLost(func(g *room, seat int, c card) {
		if g.Pending && g.PendingKind == "nullify" && g.PendingTarget == seat && c.Kind != "nullification" &&
			g.isBlack(seat, c) && g.kwShuSkill(seat, kwShuKanpo) {
			kwShuJizhiOffer(g, seat)
		}
	})
	registerPrompt(kwShuJizhi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.kwShuSkill(a.Seat, kwShuJizhi) {
				return
			}
			g.announceSkill(a.Seat, kwShuJizhi)
			g.draw(a.Seat, 1)
			g.record(g.battleLogName(a.Seat) + " 发动「集智」，摸一张牌")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(spec), true },
	})

	/* ---------- 黄忠 · 烈弓 ---------- */
	packOnSlashRange(func(g *room, seat int, played card, other int) (bool, bool) {
		if !g.kwShuSkill(seat, kwShuLiegong) || !isSlashKind(played.Kind) {
			return false, false
		}
		return g.distance(seat, other) <= cardRank(played), true
	})
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if g.Turn != source || g.TablePhase != "play" || !g.kwShuSkill(source, kwShuLiegong) || !g.alive(target) {
			return nil
		}
		attacker, defender := &g.Players[source], &g.Players[target]
		if len(defender.Hand) < attacker.HP && len(defender.Hand) > g.attackRange(source) {
			return nil
		}
		return []promptSpec{{Key: kwShuLiegong, Name: "烈弓", Seat: source, Source: source, Aim: target,
			CardID: kwShuUseID(used), Skip: true, Text: "目标手牌数符合烈弓条件，可令其不能使用闪响应此杀"}}
	})
	registerPrompt(kwShuLiegong, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) || !g.kwShuSkill(a.Seat, kwShuLiegong) {
				return
			}
			g.Players[a.Seat].mark(kwShuSlashKey(kwShuLiegong, a.Seat, a.Aim, a.CardID), g.TurnNumber+1)
			g.announceSkill(a.Seat, kwShuLiegong)
			g.record(g.battleLogName(a.Seat) + " 发动「烈弓」，目标不能使用闪响应此杀")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(spec.Seat, spec.Aim)}.base(spec), true
		},
	})
	packOnSlashNoCancel(func(g *room, source, target int, used *card) bool {
		return kwShuSlashNoJink(g, source, target, used)
	})

	/* ---------- 魏延 · 狂骨 ---------- */
	packOnDamagePoint(func(g *room, step pendingState, point int, fresh bool) bool {
		if !fresh || step.Damage <= 0 || step.Source < 0 || step.Source == step.Target || !step.Adjacent ||
			!g.alive(step.Source) || !g.kwShuSkill(step.Source, kwShuKuanggu) {
			return false
		}
		g.announceSkill(step.Source, kwShuKuanggu)
		g.heal(step.Source, 1)
		g.record(g.battleLogName(step.Source) + " 发动「狂骨」，回复 1 点体力")
		return false
	})

	/* ---------- 庞统 · 连环、涅槃 ---------- */
	registerPackSkill(kwShuLianhuan, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.kwShuSkill(seat, kwShuLianhuan) {
				return nil
			}
			costs := skillCardIDs(p.Hand, func(c card) bool {
				return g.effectiveSuit(seat, c) == club && !g.qianxiBlocked(seat, c) && !g.fuhunJieBlocked(seat, c)
			})
			if len(costs) == 0 {
				return nil
			}
			recast := actionFor(kwShuLianhuan, "重铸", 1, "")
			recast.Name, recast.AllowedCards = "连环·重铸", costs
			actions := []skillAction{recast}
			if !p.QiaoshuoLost {
				var targets []int
				for _, c := range p.Hand {
					if !slices.Contains(costs, c.ID) {
						continue
					}
					converted := c
					converted.Kind, converted.OriginalKind, converted.ConvertedBy = "iron_chain", c.Kind, kwShuLianhuan
					for _, target := range g.livingTargets(func(other int) bool {
						resolved, err := g.cardTarget(seat, converted, other)
						return err == nil && resolved == other
					}) {
						if !slices.Contains(targets, target) {
							targets = append(targets, target)
						}
					}
				}
				if len(targets) > 0 {
					chain := actionFor(kwShuLianhuan, "iron_chain", 1, "eligible")
					chain.Name, chain.AllowedCards, chain.EligibleTargets = "连环·铁索连环", costs, targets
					chain.Targets, chain.MinTargets = min(2, len(targets)), 1
					actions = append(actions, chain)
				}
			}
			return actions
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			return len(selected) == 1 && g.effectiveSuit(seat, selected[0]) == club &&
				!g.qianxiBlocked(seat, selected[0]) && !g.fuhunJieBlocked(seat, selected[0])
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(selected) != 1 {
				return promptError("连环须选择一张梅花手牌")
			}
			c := selected[0]
			if action.Choice == "重铸" {
				if !g.removeCard(seat, c) {
					return promptError("用于重铸的牌已不在手中")
				}
				g.discardPublic(c)
				g.onCardLost(seat, c)
				g.recordCombat(combatEvent{Type: "discard", Source: seat, Target: seat, Skill: kwShuLianhuan, Detail: "重铸"}, c)
				g.draw(seat, 1)
				return nil
			}
			if len(targets) == 0 || g.Players[seat].QiaoshuoLost {
				return promptError("请选择铁索连环的合法目标")
			}
			converted := c
			converted.Kind, converted.OriginalKind, converted.ConvertedBy, converted.Material = "iron_chain", c.Kind, kwShuLianhuan, &selected
			for _, target := range targets {
				resolved, err := g.cardTarget(seat, converted, target)
				if err != nil || resolved != target {
					return promptError("所选角色不能成为铁索连环的目标")
				}
			}
			action.Target, action.Targets = targets[0], targets
			return g.kwShuPlayConverted(seat, action, converted, selected)
		},
		Cards: kwShuPaymentIDs,
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) != 1 {
				return 0, false
			}
			if info.Choice == "重铸" {
				return 2.5 - .25*float64(aiCardValue(selected[0])), aiCardValue(selected[0]) <= 4 && len(g.Deck)+len(g.Discard) > 0
			}
			var targets []int
			for _, target := range info.EligibleTargets {
				if g.Players[target].Chained == g.sameTeam(t.seat, target) {
					targets = append(targets, target)
				}
			}
			if len(targets) == 0 {
				return 0, false
			}
			m.Targets = targets[:min(2, len(targets))]
			m.Target = m.Targets[0]
			return 1.5*float64(len(m.Targets)) - .2*float64(aiCardValue(selected[0])), true
		},
	})
	packOnCanSave(func(g *room, seat, dying int) bool {
		if seat != dying {
			return false
		}
		p := &g.Players[seat]
		return p.HP <= 0 && p.MaxHP > 0 && !slices.Contains(p.LimitedSkills, kwShuNiepan) &&
			(g.kwShuSkill(seat, kwShuNiepan) || g.kwShuHiddenNiepan(seat))
	})
	registerPackSkill(kwShuNiepan, packSkill{
		Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if g.PendingKind != "dying" || g.PendingAim != seat || p.HP > 0 || p.MaxHP <= 0 ||
				!g.kwShuSkill(seat, kwShuNiepan) || slices.Contains(p.LimitedSkills, kwShuNiepan) {
				return nil
			}
			return []skillAction{actionFor(kwShuNiepan, "", 0, "")}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			if p.HP > 0 || slices.Contains(p.LimitedSkills, kwShuNiepan) || !g.kwShuSkill(seat, kwShuNiepan) {
				return promptError("当前不能发动涅槃")
			}
			p.LimitedSkills = append(p.LimitedSkills, kwShuNiepan)
			all := append(p.handAndGear(), p.Delayed...)
			g.discardCards(seat, seat, all...)
			p.Hand, p.Delayed = nil, nil
			p.Weapon, p.Armor, p.HorsePlus, p.HorseMinus = nil, nil, nil, nil
			p.FaceDown, p.Chained = false, false
			g.announceSkill(seat, kwShuNiepan)
			g.recordCombat(combatEvent{Type: "discard", Source: seat, Target: seat, Skill: kwShuNiepan, Detail: "弃置区域内所有牌"}, all...)
			g.draw(seat, 3)
			g.heal(seat, 3-p.HP)
			g.record(fmt.Sprintf("「涅槃」：%s 复原武将牌，摸三张牌并回复至 %d 点体力", g.battleLogName(seat), p.HP))
			g.finishDyingRescue(seat)
			return nil
		},
	})

	/* ---------- 卧龙诸葛亮 · 火计（八阵、看破为严格同规则别名） ---------- */
	registerPackSkill(kwShuHuoji, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.kwShuSkill(seat, kwShuHuoji) || p.QiaoshuoLost {
				return nil
			}
			costs := skillCardIDs(p.Hand, func(c card) bool {
				return g.isRed(seat, c) && !g.qianxiBlocked(seat, c) && !g.fuhunJieBlocked(seat, c)
			})
			var targets []int
			for _, c := range p.Hand {
				if !slices.Contains(costs, c.ID) {
					continue
				}
				converted := c
				converted.Kind, converted.OriginalKind, converted.ConvertedBy = "fire_attack", c.Kind, kwShuHuoji
				for _, target := range g.livingTargets(func(other int) bool {
					resolved, err := g.cardTarget(seat, converted, other)
					return err == nil && resolved == other
				}) {
					if !slices.Contains(targets, target) {
						targets = append(targets, target)
					}
				}
			}
			if len(costs) == 0 || len(targets) == 0 {
				return nil
			}
			a := actionFor(kwShuHuoji, "fire_attack", 1, "eligible")
			a.Name, a.AllowedCards, a.EligibleTargets = "火计·红色手牌当火攻", costs, targets
			return []skillAction{a}
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			return len(selected) == 1 && g.isRed(seat, selected[0]) &&
				!g.qianxiBlocked(seat, selected[0]) && !g.fuhunJieBlocked(seat, selected[0])
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(selected) != 1 || len(targets) != 1 {
				return promptError("火计须选择一张红色手牌和一名有手牌的其他角色")
			}
			c, target := selected[0], targets[0]
			converted := c
			converted.Kind, converted.OriginalKind, converted.ConvertedBy, converted.Material = "fire_attack", c.Kind, kwShuHuoji, &selected
			resolved, err := g.cardTarget(seat, converted, target)
			if err != nil || resolved != target {
				return promptError("该角色不能成为火攻的目标")
			}
			action.Target = target
			return g.kwShuPlayConverted(seat, action, converted, selected)
		},
		Cards: kwShuPaymentIDs,
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) != 1 || m.Target < 0 || g.sameTeam(t.seat, m.Target) || len(g.Players[m.Target].Hand) == 0 {
				return 0, false
			}
			suits := make(map[string]bool)
			cheapest := 0
			for _, c := range g.Players[t.seat].Hand {
				if c.ID == selected[0].ID {
					continue
				}
				suits[g.effectiveSuit(t.seat, c)] = true
				if cheapest == 0 || aiCardValue(c) < cheapest {
					cheapest = aiCardValue(c)
				}
			}
			score := float64(len(suits))/4*t.attackValue(m.Target, 1) - .4*float64(aiCardValue(selected[0])+cheapest)
			return score, score > 0
		},
	})

	/* ---------- 刘禅 · 享乐、放权 ---------- */
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if !g.kwShuSkill(target, kwShuXiangle) || !g.alive(source) {
			return nil
		}
		g.announceSkill(target, kwShuXiangle)
		allowed := skillCardIDs(g.Players[source].Hand, func(c card) bool { return isBasic(c.Kind) })
		spec := promptSpec{Key: kwShuXiangle, Name: "享乐", Seat: source, Source: source, Aim: target,
			CardID: kwShuUseID(used), Skip: true, Text: "享乐：弃置一张基本牌，否则此杀对刘禅无效"}
		if len(allowed) == 0 {
			spec.Automatic, spec.Skip = true, false
		} else {
			spec.Options = []string{"弃置一张基本牌"}
			spec.AllowedCards, spec.MinCards, spec.MaxCards = allowed, 1, 1
		}
		return []promptSpec{spec}
	})
	registerPrompt(kwShuXiangle, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && a.Option == "弃置一张基本牌" && len(a.Cards) == 1 && isBasic(a.Cards[0].Kind) {
				g.takeSkillCards(a.Seat, a.Cards)
				g.record(g.battleLogName(a.Seat) + " 为「享乐」弃置一张基本牌")
				return
			}
			if !g.alive(a.Aim) {
				return
			}
			g.Players[a.Aim].mark(kwShuSlashKey(kwShuXiangle, a.Seat, a.Aim, a.CardID), g.TurnNumber+1)
			g.record(g.battleLogName(a.Aim) + " 的「享乐」令此杀对其无效")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(spec)
			if g.sameTeam(spec.Seat, spec.Aim) {
				return a, true
			}
			pool := slices.Clone(g.Players[spec.Seat].Hand)
			pool = slices.DeleteFunc(pool, func(c card) bool { return !slices.Contains(spec.AllowedCards, c.ID) })
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			if len(pool) > 0 && aiCardValue(pool[0]) <= 9 {
				a.Declined, a.Option, a.Cards = false, "弃置一张基本牌", pool[:1]
			}
			return a, true
		},
	})
	packOnSlashDivert(func(g *room, source, target int, used *card, damage int) bool {
		p := &g.Players[target]
		key := kwShuSlashKey(kwShuXiangle, source, target, kwShuUseID(used))
		if p.Counters[key] != g.TurnNumber+1 {
			return false
		}
		delete(p.Counters, key)
		g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Card: usedKind(used), Skill: kwShuXiangle, Detail: "享乐令杀无效"})
		return true
	})
	packOn("play-start", kwShuFangquan, func(g *room, seat int) []promptSpec {
		if !g.kwShuSkill(seat, kwShuFangquan) || g.Players[seat].SkipPlay {
			return nil
		}
		return []promptSpec{{Key: kwShuFangquan, Name: "放权", Seat: seat, Source: seat,
			Options: []string{"跳过出牌阶段"}, Skip: true, Text: "可跳过出牌阶段；本回合结束时可弃置一张手牌，令一名其他角色执行额外回合"}}
	})
	registerPrompt(kwShuFangquan, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.kwShuSkill(a.Seat, kwShuFangquan) {
				return
			}
			p := &g.Players[a.Seat]
			p.SkipPlay = true
			p.mark(kwShuFangquan+":skipped", g.TurnNumber+1)
			g.announceSkill(a.Seat, kwShuFangquan)
			g.record(g.battleLogName(a.Seat) + " 发动「放权」，跳过出牌阶段")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			invoke := len(g.allies(spec.Seat)) > 0 && len(g.Players[spec.Seat].Hand) >= 2
			a := promptAnswer{Declined: !invoke}.base(spec)
			if invoke {
				a.Option = "跳过出牌阶段"
			}
			return a, true
		},
	})
	packOn("turn-end", kwShuFangquan, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if p.Counters[kwShuFangquan+":skipped"] != g.TurnNumber+1 || len(p.Hand) == 0 || !g.kwShuSkill(seat, kwShuFangquan) {
			return nil
		}
		targets := g.livingTargets(func(other int) bool { return other != seat })
		if len(targets) == 0 {
			return nil
		}
		return []promptSpec{{Key: kwShuFangquan + "-give", Name: "放权", Seat: seat, Source: seat,
			MinCards: 1, MaxCards: 1, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true,
			Text: "本回合结束，可弃置一张手牌并令一名其他角色执行一个额外回合"}}
	})
	registerPrompt(kwShuFangquan+"-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || len(a.Targets) != 1 || !g.alive(a.Targets[0]) ||
				!g.kwShuSkill(a.Seat, kwShuFangquan) {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.ExtraTurnTarget = a.Targets[0] + 1
			g.announceSkill(a.Seat, kwShuFangquan)
			g.record(fmt.Sprintf("%s 发动「放权」，令 %s 执行一个额外回合", g.battleLogName(a.Seat), g.battleLogName(a.Targets[0])))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(spec)
			targets := g.aiSupplyTargets(spec.Seat, spec.Eligible)
			if len(targets) > 0 {
				pool := slices.Clone(g.Players[spec.Seat].Hand)
				slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
				a.Declined, a.Targets = false, targets[:1]
				a.Cards = pool[:1]
			}
			return a, true
		},
	})

	/* ---------- 孟获 · 再起（祸首为严格同规则别名） ---------- */
	registerPackSkill(kwShuZaiqi, packSkill{
		Draw: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.kwShuSkill(seat, kwShuZaiqi) || p.HP >= p.MaxHP || g.DrawCount <= 0 {
				return nil
			}
			a := actionFor(kwShuZaiqi, "draw", 0, "")
			a.Name = fmt.Sprintf("再起·亮出 %d 张牌", p.MaxHP-p.HP)
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			count := p.MaxHP - p.HP
			if count <= 0 {
				return promptError("未受伤时不能发动再起")
			}
			g.AwaitingDraw, g.DrawCount = false, 0
			g.announceSkill(seat, kwShuZaiqi)
			var revealed, hearts, rest []card
			for range count {
				c, ok := g.takeTop()
				if !ok {
					break
				}
				revealed = append(revealed, c)
				if g.effectiveSuit(seat, c) == heart {
					hearts = append(hearts, c)
				} else {
					rest = append(rest, c)
				}
			}
			if len(revealed) > 0 {
				g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Skill: kwShuZaiqi, Detail: "再起亮出牌堆顶"}, revealed...)
			}
			g.heal(seat, len(hearts))
			g.discardPublic(hearts...)
			g.receiveCards(seat, rest...)
			g.record(fmt.Sprintf("%s 发动「再起」，亮出 %d 张牌，其中 %d 张红桃；回复 %d 点体力并获得其余 %d 张牌",
				g.battleLogName(seat), len(revealed), len(hearts), len(hearts), len(rest)))
			g.kwShuContinueAfterDraw(seat)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			p := &g.Players[t.seat]
			lost := p.MaxHP - p.HP
			drawable := len(g.Deck) + len(g.Discard)
			shown := min(lost, drawable)
			heal := min(float64(lost), float64(shown)/4)
			value := .75*float64(shown) + 1.6*heal
			return value, value > float64(min(g.DrawCount, drawable))
		},
	})

	/* ---------- 祝融 · 烈刃（巨象为严格同规则别名） ---------- */
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		slash := step.Card != nil || step.DamageCard != nil && isSlashKind(step.DamageCard.Kind)
		if step.Damage <= 0 || !slash || step.Source < 0 || step.Source == step.Target ||
			!g.alive(step.Source) || !g.alive(step.Target) || !g.kwShuSkill(step.Source, kwShuLieren) ||
			len(g.Players[step.Source].Hand) == 0 || len(g.Players[step.Target].Hand) == 0 {
			return nil
		}
		return []promptSpec{{Key: kwShuLieren, Name: "烈刃", Seat: step.Source, Source: step.Source, Aim: step.Target,
			Skip: true, Text: "使用杀造成伤害后，可与目标拼点；若你赢，获得其一张牌"}}
	})
	registerPrompt(kwShuLieren, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) || !g.kwShuSkill(a.Seat, kwShuLieren) {
				return
			}
			g.announceSkill(a.Seat, kwShuLieren)
			g.startPindian(kwShuLieren, a.Seat, a.Aim)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(spec.Seat, spec.Aim)}.base(spec), true
		},
	})
	registerPindian(kwShuLieren, func(g *room, source, target int, ca, cb card, won bool) {
		if won {
			g.kwShuLierenTake(source, target)
		}
	})
	registerPrompt(kwShuLieren+"-take", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			p := &g.Players[a.Aim]
			var c card
			fromHand := false
			if a.Option == "随机获得一张手牌" && len(p.Hand) > 0 {
				c, fromHand = p.Hand[rand.IntN(len(p.Hand))], true
			} else if idText, ok := strings.CutPrefix(a.Option, "获得装备:"); ok {
				id, err := strconv.Atoi(idText)
				if err != nil {
					return
				}
				index := slices.IndexFunc(p.equipment(), func(equipment card) bool { return equipment.ID == id })
				if index < 0 {
					return
				}
				c = p.equipment()[index]
			} else {
				return
			}
			if !g.removeCard(a.Aim, c) {
				return
			}
			g.receiveCards(a.Seat, c)
			g.onCardLost(a.Aim, c)
			event := combatEvent{Type: "give", Source: a.Aim, Target: a.Seat, Skill: kwShuLieren, Count: 1}
			if !fromHand {
				event.Card, event.Suit, event.Rank = c.Kind, c.suit(), c.rank()
			}
			g.recordCombat(event)
			g.record(fmt.Sprintf("%s 的「烈刃」拼点获胜，获得 %s 的一张牌", g.battleLogName(a.Seat), g.battleLogName(a.Aim)))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(spec)
			bestValue := 0
			for _, c := range g.Players[spec.Aim].equipment() {
				option := "获得装备:" + strconv.Itoa(c.ID)
				if slices.Contains(spec.Options, option) && aiCardValue(c) > bestValue {
					a.Option, bestValue = option, aiCardValue(c)
				}
			}
			if a.Option == "" && slices.Contains(spec.Options, "随机获得一张手牌") {
				a.Option = "随机获得一张手牌"
			}
			return a, a.Option != ""
		},
	})

	/* ---------- 甘夫人 · 淑慎、神智 ---------- */
	packOnHeal(func(g *room, seat int) {
		if !g.alive(seat) || !g.kwShuSkill(seat, kwShuShushen) {
			return
		}
		count := 1
		if n := len(g.CombatEvents); n > 0 {
			event := g.CombatEvents[n-1]
			if event.Type == "heal" && event.Target == seat {
				count = max(1, event.Count)
			}
		}
		targets := g.livingTargets(func(other int) bool { return other != seat })
		if len(targets) == 0 {
			return
		}
		for range count {
			g.queuePrompt(promptSpec{Key: kwShuShushen, Name: "淑慎", Seat: seat, Source: seat,
				Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true, Text: "你回复 1 点体力后，可令一名其他角色摸一张牌"})
		}
	})
	registerPrompt(kwShuShushen, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || a.Targets[0] == a.Seat || !g.alive(a.Targets[0]) ||
				!g.kwShuSkill(a.Seat, kwShuShushen) {
				return
			}
			g.announceSkill(a.Seat, kwShuShushen)
			g.draw(a.Targets[0], 1)
			g.record(fmt.Sprintf("%s 发动「淑慎」，令 %s 摸一张牌", g.battleLogName(a.Seat), g.battleLogName(a.Targets[0])))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(spec)
			targets := g.aiSupplyTargets(spec.Seat, spec.Eligible)
			if len(targets) > 0 {
				a.Declined, a.Targets = false, targets[:1]
			}
			return a, true
		},
	})
	packOn("prepare", kwShuShenzhi, func(g *room, seat int) []promptSpec {
		if !g.kwShuSkill(seat, kwShuShenzhi) || len(g.Players[seat].Hand) == 0 {
			return nil
		}
		return []promptSpec{{Key: kwShuShenzhi, Name: "神智", Seat: seat, Source: seat,
			Options: []string{"弃置所有手牌"}, Skip: true, Text: "可弃置所有手牌；若弃置数大于等于当前体力值，回复 1 点体力"}}
	})
	registerPrompt(kwShuShenzhi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.kwShuSkill(a.Seat, kwShuShenzhi) {
				return
			}
			p := &g.Players[a.Seat]
			cards := slices.Clone(p.Hand)
			if len(cards) == 0 {
				return
			}
			g.announceSkill(a.Seat, kwShuShenzhi)
			g.takeSkillCards(a.Seat, cards)
			g.record(fmt.Sprintf("%s 发动「神智」，弃置全部 %d 张手牌", g.battleLogName(a.Seat), len(cards)))
			if len(cards) >= p.HP {
				g.heal(a.Seat, 1)
				g.record(g.battleLogName(a.Seat) + " 的「神智」回复 1 点体力")
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			p := &g.Players[spec.Seat]
			invoke := p.HP < p.MaxHP && len(p.Hand) >= p.HP
			a := promptAnswer{Declined: !invoke}.base(spec)
			if invoke {
				a.Option = "弃置所有手牌"
			}
			return a, true
		},
	})

	// 2015–2029 每名武将的全部官方技能均已实现或登记严格同规则别名。
	for gid := 2015; gid <= 2029; gid++ {
		kingdomWarImplemented[fmt.Sprintf("guo_%d", gid)] = true
	}
}
