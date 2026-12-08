package server

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

/* ---------------------------------------------------------------------------
   界限突破 / SP 既有武将的结算对齐（批次 jie_align）

   项目里已有的 11 名界 / SP 武将大多沿用旧版实现。这里把与官网文本有出入的技能按官网重新实现：
   玩家可选的地方做成询问，电脑会回答；规则一致的技能（倾国、突袭、替身、制衡、博图、离间、耀武、
   势斩、SP 赵云的龙胆）继续引用名册里的旧 ID，不在这里重写。

   旧实现写死在核心文件里、按旧技能 ID 生效，所以对齐后的技能一律用新 ID：
     界版用「原名_jie」；旧 ID 本身已经是「原名_jie」的，改用「原名_jie2」；SP 版用「sp_原名」。
   --------------------------------------------------------------------------- */

const (
	jieAlignHandOption  = "手牌（随机一张）"
	jieAlignEquipPrefix = "装备区·"
	jieAlignJudgePrefix = "判定区·"
	jieAlignQinxueHeal  = "回复1点体力"
	jieAlignQinxueDraw  = "摸两张牌"
)

// jieAlignPauseKeys 是「回合外使用或打出手牌时」「发动龙胆时」排出的询问。
// 它们必须先于当前响应链的后续结算，见 jieAlignPauseForResponse。
var jieAlignPauseKeys = []string{"yajiao_jie", "sp_chongzhen"}

// jieAlignNewSkills 是本批次新写的技能；其余技能沿用名册里已有的旧 ID。
var jieAlignNewSkills = []string{
	"yajiao_jie", "longdan_jie", "jianxiong_jie2", "hujia_jie", "fankui_jie2", "luoshen_jie2",
	"paoxiao_jie2", "jiuyuan_jie", "keji_jie", "qinxue_jie", "biyue_jie2", "sp_chongzhen",
}

// jieAlignRoster 是本批次武将对齐后的技能。generals.go 的名册在包初始化阶段求值，早于 init()，
// 那时这些技能文本还没登记；所以名册行先写新 ID，这里登记文本后再按同一份 ID 回填 Skills，
// 武将在名册中的位置不变。
var jieAlignRoster = []struct {
	role    string
	skills  []string
	locked  []string
	noClone []string
}{
	{role: "jie_zhaoyun", skills: []string{"yajiao_jie", "longdan_jie"}},
	{role: "jie_caocao", skills: []string{"jianxiong_jie2", "hujia_jie"}, noClone: []string{"hujia_jie"}},
	{role: "jie_simayi", skills: []string{"fankui_jie2", "guicai_jie"}},
	{role: "jie_zhangliao", skills: []string{"tuxi_jie"}},
	{role: "jie_zhenji", skills: []string{"qingguo", "luoshen_jie2"}},
	{role: "jie_zhangfei", skills: []string{"tishen_jie", "paoxiao_jie2"}, locked: []string{"paoxiao_jie2"}, noClone: []string{"tishen_jie"}},
	{role: "jie_sunquan", skills: []string{"zhiheng_jie", "jiuyuan_jie"}, noClone: []string{"jiuyuan_jie"}},
	{role: "jie_lvmeng", skills: []string{"keji_jie", "qinxue_jie", "botu"}, noClone: []string{"qinxue_jie"}},
	{role: "jie_diaochan", skills: []string{"lijian", "biyue_jie2"}},
	{role: "jie_huaxiong", skills: []string{"yaowu_jie", "shizhan"}},
	{role: "sp_zhaoyun", skills: []string{"longdan", "sp_chongzhen"}},
}

func init() {
	registerPackSkills(map[string]skillInfo{
		"yajiao_jie":  {ID: "yajiao_jie", Name: "涯角", Text: "当你于回合外使用或打出手牌时，你可以展示牌堆顶一张牌，若这两张牌类型：•相同，你可以令一名角色获得展示牌；•不同，你可以弃置攻击范围内包含你的一名角色区域里的一张牌。"},
		"longdan_jie": {ID: "longdan_jie", Name: "龙胆", Text: "你可以将一张【杀】当【闪】、【闪】当【杀】、【酒】当【桃】、【桃】当【酒】使用或打出。"},
		"jianxiong_jie2": {ID: "jianxiong_jie2", Name: "奸雄",
			Text: "当你受到伤害后，你可以摸一张牌，并获得造成此伤害的牌。"},
		"hujia_jie": {ID: "hujia_jie", Name: "护驾",
			Text: "主公技，其他魏势力角色可以在你需要时代替你使用或打出【闪】（然后视为由你使用或打出）。每回合限一次，当其他魏势力角色于其回合外使用或打出【闪】时，其可以令你摸一张牌。（本作不设置主公，此主公技不启用。）"},
		"fankui_jie2": {ID: "fankui_jie2", Name: "反馈", Text: "当你受到1点伤害后，你可以获得伤害来源的一张牌。"},
		"luoshen_jie2": {ID: "luoshen_jie2", Name: "洛神",
			Text: "准备阶段，你可以判定，若结果为黑色，你获得此牌，然后你可以重复此流程。以此法获得的牌本回合不计入手牌上限。"},
		"paoxiao_jie2": {ID: "paoxiao_jie2", Name: "咆哮",
			Text: "锁定技，你使用【杀】无次数限制。当你使用的【杀】被抵消后，你本回合下一次【杀】造成的伤害+1。"},
		"jiuyuan_jie": {ID: "jiuyuan_jie", Name: "救援",
			Text: "主公技，其他吴势力角色于其回合内回复体力时，若其体力值大于等于你，则其可以改为令你回复1点体力，然后其摸一张牌。（本作不设置主公，此主公技不启用。）"},
		"keji_jie": {ID: "keji_jie", Name: "克己", Text: "若你未于本回合出牌阶段使用或打出过【杀】，你可以跳过弃牌阶段。"},
		"qinxue_jie": {ID: "qinxue_jie", Name: "勤学",
			Text: "觉醒技，准备阶段或结束阶段，若你的手牌数比体力值多2或更多，你减少1点体力上限，回复1点体力或摸两张牌，然后获得“攻心”。"},
		"biyue_jie2": {ID: "biyue_jie2", Name: "闭月", Text: "结束阶段，若你没有手牌，你可以摸两张牌，否则你可以摸一张牌。"},
		"sp_chongzhen": {ID: "sp_chongzhen", Name: "冲阵",
			Text: "当你发动“龙胆”时，你可以获得对方的一张手牌。"},
	})
	for _, entry := range jieAlignRoster {
		role := roleByID(entry.role)
		if role == nil {
			panic("jie_align: 找不到武将 " + entry.role)
		}
		if len(role.Skills) != len(entry.skills) {
			panic("jie_align: " + entry.role + " 的名册技能与本批次登记的不一致")
		}
		for i, id := range entry.skills {
			info, ok := skillCatalog[id]
			if !ok || info.ID != id || info.Name == "" {
				panic("jie_align: " + entry.role + " 引用了未登记的技能 " + id)
			}
			role.Skills[i] = info
		}
	}
	for _, entry := range jieAlignRoster {
		for _, id := range entry.locked {
			lockedSkills[id] = true
		}
		for _, id := range entry.noClone {
			incarnationExcluded[id] = true
		}
	}

	jieAlignRegisterLongdan()
	jieAlignRegisterChongzhen()
	jieAlignRegisterYajiao()
	jieAlignRegisterJianxiong()
	jieAlignRegisterFankui()
	jieAlignRegisterLuoshen()
	jieAlignRegisterPaoxiao()
	jieAlignRegisterKeji()
	jieAlignRegisterQinxue()
	jieAlignRegisterBiyue()
}

/* ---------- 区域里选牌（反馈、涯角共用） ---------- */

// jieAlignAreaOptions 列出角色区域里可供选择的牌：手牌只能暗选一张，装备区与判定区的牌逐张列出。
func jieAlignAreaOptions(p *player) []string {
	options := make([]string, 0, 7)
	if len(p.Hand) > 0 {
		options = append(options, jieAlignHandOption)
	}
	for _, c := range p.equipment() {
		options = append(options, jieAlignEquipPrefix+cardByID(c.Kind).Name)
	}
	for _, c := range p.Delayed {
		options = append(options, jieAlignJudgePrefix+cardByID(c.delayedKind()).Name)
	}
	return options
}

// jieAlignAreaPick 按选项名找出区域里的牌（手牌随机取一张），不移出区域。
func jieAlignAreaPick(p *player, option string) (card, bool) {
	if option == jieAlignHandOption && len(p.Hand) > 0 {
		return p.Hand[rand.IntN(len(p.Hand))], true
	}
	for _, c := range p.equipment() {
		if option == jieAlignEquipPrefix+cardByID(c.Kind).Name {
			return c, true
		}
	}
	for _, c := range p.Delayed {
		if option == jieAlignJudgePrefix+cardByID(c.delayedKind()).Name {
			return c, true
		}
	}
	return card{}, false
}

// jieAlignFoePick 是电脑从对面角色区域里挑牌的选择：优先最值钱的装备，其次手牌；
// 对方只剩判定区里的牌时不去动（拆掉对方背着的延时锦囊反而帮了对方）。
func jieAlignFoePick(p *player) (string, bool) {
	best, bestValue := "", 0
	for _, c := range p.equipment() {
		if value := aiCardValue(c); value > bestValue {
			best, bestValue = jieAlignEquipPrefix+cardByID(c.Kind).Name, value
		}
	}
	if best != "" {
		return best, true
	}
	if len(p.Hand) > 0 {
		return jieAlignHandOption, true
	}
	return "", false
}

/* ---------- 回合外的使用与打出：涯角、冲阵、咆哮的共用时点 ----------
   核心文件 flow.go 的 applyPending 里有两行挂接：
   1. jieAlignOnResponse：响应者亮明所打的牌之后、支付之前；
   2. jieAlignPauseForResponse：这张牌的响应结算完之后。 */

// jieAlignOnResponse 的返回值是战报事件应标注的转化技能（界赵云以「龙胆」转化时为 longdan_jie），
// 并把「回合外使用或打出手牌时」（涯角）与「发动龙胆时」（冲阵）的询问排进队列。
func (g *room) jieAlignOnResponse(seat int, played card, eff, convertedBy string, target int, fromHand bool) string {
	if g.Phase != playing || !g.alive(seat) {
		return convertedBy
	}
	skill := convertedBy
	// 核心认不出是谁把杀当闪、闪当杀时，会按「倾国」「武圣」兜底标注；界赵云的这两种转化都是龙胆。
	if eff != played.Kind && g.hasSkill(seat, "longdan_jie") &&
		(isSlashKind(played.Kind) && eff == "jink" || played.Kind == "jink" && eff == "slash") &&
		slices.Contains([]string{"", "qingguo", "wusheng"}, skill) {
		skill = "longdan_jie"
	}
	// 咆哮：这张闪抵消了杀（还要再出一张闪的不算）。
	if eff == "jink" && g.PendingKind == "strike" && g.PendingGuard <= 1 {
		g.jieAlignPaoxiaoOffset(g.PendingSource)
	}
	// 决斗、借刀、挑衅只收杀；核心会拒绝其他响应，此时不能留下排队的询问。
	if slices.Contains([]string{"duel", "collateral", "blade", "tiaoxin"}, g.PendingKind) && eff != "slash" {
		return skill
	}
	if skill == "longdan" && g.hasSkill(seat, "sp_chongzhen") {
		// 「对方」沿用项目的既有约定：出闪时是杀的使用者；打出杀时是当前响应的来源；
		// 借刀杀人打出的杀指向被攻击者，仍从借刀的使用者处取牌。
		other := target
		if g.PendingKind == "collateral" {
			other = g.PendingSource
		}
		if other >= 0 && other != seat && g.alive(other) && len(g.Players[other].Hand) > 0 {
			g.queuePrompt(promptSpec{Key: "sp_chongzhen", Name: "冲阵", Seat: seat, Source: seat, Aim: other, Skip: true,
				Text: fmt.Sprintf("是否发动「冲阵」，获得 %s 的一张手牌？", g.battleLogName(other))})
		}
	}
	if fromHand && eff != "discard" && g.Turn != seat && g.hasSkill(seat, "yajiao_jie") && len(g.Deck)+len(g.Discard) > 0 {
		spec := promptSpec{Key: "yajiao_jie", Name: "涯角", Seat: seat, Source: seat, Skip: true, CardKind: eff,
			Text: "是否展示牌堆顶一张牌？类型相同可令一名角色获得展示牌，类型不同可弃置攻击范围内包含你的一名角色区域里的一张牌"}
		if g.PendingKind == "nullify" {
			// 无懈的结算靠队首的后续步骤判断这张锦囊是否生效，询问只能排在它后面。
			jieAlignQueueAfterFollowup(g, spec, g.PendingAim)
		} else {
			g.queuePrompt(spec)
		}
	}
	return skill
}

func jieAlignQueueAfterFollowup(g *room, spec promptSpec, aim int) {
	i := 0
	for i < len(g.PendingQueue) && g.PendingQueue[i].Followup && g.PendingQueue[i].Target == aim {
		i++
	}
	g.PendingQueue = slices.Insert(g.PendingQueue, i, pendingState{Kind: "skill-prompt", SkillPrompt: &spec})
}

// jieAlignPauseForResponse 在响应结算完后调用：如果结算还要等别人（决斗轮到对方、借刀 / 挑衅打出的杀
// 开始结算、濒死的下一位），而队列里排着响应者刚才排出的询问，就先保存当前待响应状态、改问这次询问，
// 答完再恢复原来的响应链。
func (g *room) jieAlignPauseForResponse(seat int) {
	// 贯石斧、青龙偃月刀是杀伤抵消后立即结算的武器窗口：先让使用者结算武器，再问涯角。
	// 否则涯角可能先弃掉这件武器，武器窗口再结算时就会出错。
	if g.Phase != playing || !g.Pending || g.PendingKind == promptKind || len(g.PendingQueue) == 0 ||
		slices.Contains([]string{"axe", "blade"}, g.PendingKind) {
		return
	}
	i := slices.IndexFunc(g.PendingQueue, func(step pendingState) bool {
		return step.Kind == "skill-prompt" && step.SkillPrompt != nil && step.SkillPrompt.Seat == seat &&
			slices.Contains(jieAlignPauseKeys, step.SkillPrompt.Key)
	})
	if i < 0 {
		return
	}
	spec := *g.PendingQueue[i].SkillPrompt
	saved := g.currentSpec()
	g.PendingQueue = append([]pendingState{saved}, slices.Delete(g.PendingQueue, i, i+1)...)
	g.Pending = false
	g.askPrompt(spec)
	if !g.Pending {
		// 询问被直接跳过（被询问者已阵亡）时，恢复原来的响应窗口。
		g.setPending(saved)
	}
}

/* ---------- 界赵云 · 龙胆 ---------- */

func (g *room) jieAlignLongdanTargets(seat int) []int {
	var targets []int
	for other := range g.seatCount() {
		if other == seat || g.sameTeam(seat, other) {
			continue
		}
		if target, err := g.cardTarget(seat, card{Kind: "slash"}, other); err == nil && target == other {
			targets = append(targets, other)
		}
	}
	return targets
}

func jieAlignRegisterLongdan() {
	// 回合外（以及响应窗口里）的杀当闪、闪当杀：直接点手牌即可，与标准版赵云一致。
	packOnPlayableAs(true, func(g *room, seat int, c card) string {
		if !g.hasSkill(seat, "longdan_jie") {
			return ""
		}
		switch g.PendingKind {
		case "strike", "archery":
			if isSlashKind(c.Kind) {
				return "jink"
			}
		case "savage", "duel", "luanwu", "tiaoxin", "collateral", "blade":
			if c.Kind != "jink" {
				return ""
			}
			p := &g.Players[seat]
			switch {
			case p.NoSlash:
				return ""
			case p.XianzhenLost && g.Turn == seat && g.PendingKind != "savage" && g.PendingKind != "duel":
				return ""
			case g.PendingKind == "luanwu" && len(g.chaosTargets(seat)) == 0:
				return ""
			}
			return "slash"
		case "dying":
			if c.Kind == "analeptic" {
				return "peach"
			}
		}
		return ""
	})
	registerPackSkill("longdan_jie", packSkill{
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "longdan_jie") || g.Phase != playing || g.Turn != seat || g.Pending || g.AwaitingDraw || p.SkipPlay {
				return nil
			}
			var actions []skillAction
			if !p.NoSlash && g.canStrike(seat) {
				jinks := skillCardIDs(p.Hand, func(c card) bool { return c.Kind == "jink" })
				if targets := g.jieAlignLongdanTargets(seat); len(jinks) > 0 && len(targets) > 0 {
					a := actionFor("longdan_jie", "slash", 1, "eligible")
					a.Name, a.AllowedCards, a.EligibleTargets = "龙胆·闪当杀", jinks, targets
					actions = append(actions, a)
				}
			}
			if g.wineBlockReason(seat) == "" {
				if peaches := skillCardIDs(p.Hand, func(c card) bool { return c.Kind == "peach" }); len(peaches) > 0 {
					a := actionFor("longdan_jie", "wine", 1, "")
					a.Name, a.AllowedCards = "龙胆·桃当酒", peaches
					actions = append(actions, a)
				}
			}
			if p.HP < p.MaxHP {
				if wines := skillCardIDs(p.Hand, func(c card) bool { return c.Kind == "analeptic" }); len(wines) > 0 {
					a := actionFor("longdan_jie", "peach", 1, "")
					a.Name, a.AllowedCards = "龙胆·酒当桃", wines
					actions = append(actions, a)
				}
			}
			return actions
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "longdan_jie") || g.Phase != playing || g.Turn != seat || g.Pending || g.AwaitingDraw || p.SkipPlay || len(selected) != 1 {
				return false
			}
			switch info.Choice {
			case "slash":
				// 目标由 Aim "eligible" 在支付前校验，这里只看支付的牌。
				return selected[0].Kind == "jink" && !p.NoSlash && g.canStrike(seat)
			case "wine":
				return selected[0].Kind == "peach" && g.wineBlockReason(seat) == ""
			case "peach":
				return selected[0].Kind == "analeptic" && p.HP < p.MaxHP
			}
			return false
		},
		Cards: func(g *room, seat int, info skillAction) []int {
			hand := slices.Clone(g.Players[seat].Hand)
			slices.SortStableFunc(hand, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			for _, c := range hand {
				if slices.Contains(info.AllowedCards, c.ID) {
					return []int{c.ID}
				}
			}
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			p := &g.Players[t.seat]
			switch info.Choice {
			case "slash":
				target := m.Target
				if target < 0 || g.sameTeam(t.seat, target) || !g.alive(target) {
					return 0, false
				}
				used := card{Kind: "slash", Suit: selected[0].suit(), Rank: selected[0].rank()}
				// 闪比杀值钱，这一杀足够划算时才转化。
				return t.slashValue(&used, target, 1) - 2.2, true
			case "wine":
				// 只有后面还出得了杀、且加伤确实有收益时才把桃当酒。
				best := 0.0
				for i, c := range p.Hand {
					if c.ID == selected[0].ID || !isSlashKind(c.Kind) || !g.canPlay(t.seat, p.Hand[i]) {
						continue
					}
					slash := g.effectiveCard(t.seat, p.Hand[i])
					for _, foe := range g.enemies(t.seat) {
						if resolved, err := g.cardTarget(t.seat, slash, foe); err == nil && resolved == foe {
							best = max(best, t.slashValue(&slash, foe, 2)-t.slashValue(&slash, foe, 1))
						}
					}
				}
				return best - 3.6, best > 3.6
			}
			// 酒当桃：体力越低越值得；体力充足时不浪费酒。
			return 0.15 + 2*float64(max(0, 3-p.HP)), true
		},
		Use: func(g *room, seat int, _ move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			used := card{Kind: "slash", Suit: selected[0].suit(), Rank: selected[0].rank(), ConvertedBy: "longdan_jie", Material: &selected}
			switch info.Choice {
			case "slash":
				target := targets[0]
				p.SlashUsed++
				p.SlashPlayed = true
				g.LastDamageCard = nil
				g.noteUsedCard(seat, used)
				g.recordCombat(combatEvent{Source: seat, Target: target, Card: "slash", Skill: "longdan_jie"}, selected[0])
				g.startAttack(seat, target, &used)
			case "wine":
				used.Kind = "analeptic"
				g.noteUsedCard(seat, used)
				g.recordCombat(combatEvent{Source: seat, Target: seat, Card: "analeptic", Skill: "longdan_jie"}, selected[0])
				p.Drunk = true
				g.record(p.Name + " 将桃当【酒】使用，本回合下一张杀伤害 +1")
			case "peach":
				used.Kind = "peach"
				g.noteUsedCard(seat, used)
				g.recordCombat(combatEvent{Source: seat, Target: seat, Card: "peach", Skill: "longdan_jie"}, selected[0])
				g.heal(seat, 1)
			}
			return nil
		},
	})
	// 判断是否开启救援时，濒死响应还未建立。
	packOnCanSave(func(g *room, seat, dying int) bool {
		if seat == dying || !g.hasSkill(seat, "longdan_jie") {
			return false
		}
		return slices.ContainsFunc(g.Players[seat].Hand, func(c card) bool { return c.Kind == "analeptic" })
	})
}

/* ---------- SP 赵云 · 冲阵 ---------- */

func jieAlignRegisterChongzhen() {
	// 出牌阶段把闪当杀使用：核心的龙胆直接把闪的原牌当作杀传入（未标 ConvertedBy、Kind 仍是闪）。
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if !g.hasSkill(source, "sp_chongzhen") || used == nil || used.UseID == 0 ||
			!(used.Kind == "jink" || used.ConvertedBy == "longdan") {
			return nil
		}
		// 方天画戟等多目标的杀只算发动一次龙胆。
		if g.Players[source].Counters["chongzhen-use"] == used.UseID {
			return nil
		}
		g.Players[source].mark("chongzhen-use", used.UseID)
		if target == source || !g.alive(target) || len(g.Players[target].Hand) == 0 {
			return nil
		}
		return []promptSpec{{Key: "sp_chongzhen", Name: "冲阵", Seat: source, Source: source, Aim: target, Skip: true,
			Text: fmt.Sprintf("是否发动「冲阵」，获得 %s 的一张手牌？", g.battleLogName(target))}}
	})
	// 回合外及响应窗口里的杀当闪、闪当杀在 jieAlignOnResponse 里排出询问。
	registerPrompt("sp_chongzhen", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			other := a.Aim
			if a.Declined || !g.alive(a.Seat) || other < 0 || other == a.Seat || !g.alive(other) {
				return
			}
			hand := g.Players[other].Hand
			if len(hand) == 0 {
				return
			}
			c := hand[rand.IntN(len(hand))]
			g.removeCard(other, c)
			g.receiveCards(a.Seat, c)
			g.onCardLost(other, c)
			g.announceSkill(a.Seat, "sp_chongzhen")
			g.record(fmt.Sprintf("%s 发动「冲阵」，获得 %s 的一张手牌", g.battleLogName(a.Seat), g.battleLogName(other)))
			g.recordCombat(combatEvent{Type: "give", Source: other, Target: a.Seat, Count: 1, Skill: "sp_chongzhen"})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(s.Seat, s.Aim)}.base(s), true
		},
	})
}

/* ---------- 界赵云 · 涯角 ---------- */

func jieAlignRegisterYajiao() {
	start := func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, "yajiao_jie") {
			return
		}
		revealed, ok := g.takeTop()
		if !ok {
			return
		}
		seat := a.Seat
		g.announceSkill(seat, "yajiao_jie")
		g.record(g.battleLogName(seat) + " 发动「涯角」，展示牌堆顶一张牌")
		g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Card: revealed.Kind, Skill: "yajiao_jie"}, revealed)
		g.jieAlignYajiaoShow(seat, a.CardKind, revealed)
	}
	accept := func(g *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true }
	registerPrompt("yajiao_jie", promptHandler{Resolve: start, AI: accept})
	registerPrompt("yajiao_jie-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			revealed := a.Pool[0]
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Targets[0]) {
				g.jieAlignYajiaoDrop(a.Seat, revealed)
				return
			}
			receiver := a.Targets[0]
			g.receiveCards(receiver, revealed)
			event := combatEvent{Type: "give", Source: a.Seat, Target: receiver, Card: revealed.Kind, Skill: "yajiao_jie", Count: 1}
			if receiver == a.Seat {
				event.Type = "take"
			}
			g.recordCombat(event, revealed)
			g.record(fmt.Sprintf("「涯角」：%s 获得%s%s「%s」", g.battleLogName(receiver), suitName(revealed.suit()), rankName(revealed.rank()), cardByID(revealed.Kind).Name))
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Targets: []int{s.Seat}}.base(s), true
		},
	})
	registerPrompt("yajiao_jie-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			revealed := a.Pool[0]
			victim := -1
			if !a.Declined && len(a.Targets) == 1 && g.alive(a.Targets[0]) && g.areaCardCount(a.Targets[0]) > 0 {
				victim = a.Targets[0]
			}
			if victim < 0 {
				g.jieAlignYajiaoDrop(a.Seat, revealed)
				return
			}
			g.askPrompt(promptSpec{Key: "yajiao_jie-take", Name: "涯角", Seat: a.Seat, Source: a.Seat, Aim: victim,
				Pool: []card{revealed}, PoolOwned: true, Options: jieAlignAreaOptions(&g.Players[victim]), Skip: true,
				Text: fmt.Sprintf("弃置 %s 区域里的一张牌（不发动则展示牌直接置入弃牌堆）", g.battleLogName(victim))})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, candidate := range s.Eligible {
				if g.sameTeam(s.Seat, candidate) || g.areaCardCount(candidate) == 0 {
					continue
				}
				if _, ok := jieAlignFoePick(&g.Players[candidate]); ok {
					return promptAnswer{Targets: []int{candidate}}.base(s), true
				}
			}
			return promptAnswer{Declined: true}.base(s), true
		},
	})
	registerPrompt("yajiao_jie-take", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			revealed := a.Pool[0]
			if !a.Declined && g.alive(a.Aim) {
				if c, ok := jieAlignAreaPick(&g.Players[a.Aim], a.Option); ok && g.removeAreaCard(a.Aim, c) {
					g.discardCards(a.Seat, a.Aim, c)
					g.luoying(a.Aim, c)
					g.noteDiscarded(a.Aim, c)
					g.onCardLost(a.Aim, c)
					g.record(fmt.Sprintf("「涯角」：%s 弃置 %s 的%s", g.battleLogName(a.Seat), g.battleLogName(a.Aim), jieAlignCardLabel(c)))
				}
			}
			g.jieAlignYajiaoDrop(a.Seat, revealed)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			option, ok := jieAlignFoePick(&g.Players[s.Aim])
			if !ok || g.sameTeam(s.Seat, s.Aim) {
				return promptAnswer{Declined: true}.base(s), true
			}
			return promptAnswer{Option: option}.base(s), true
		},
	})
}

// jieAlignYajiaoShow 按展示牌与所打牌的类型分支。
func (g *room) jieAlignYajiaoShow(seat int, usedKind string, revealed card) {
	if cardType(revealed.Kind) == cardType(usedKind) {
		g.askPrompt(promptSpec{Key: "yajiao_jie-give", Name: "涯角", Seat: seat, Source: seat, Pool: []card{revealed}, PoolOwned: true,
			Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1, Skip: true,
			Text: "两张牌类型相同，可令一名角色获得展示的" + jieAlignCardLabel(revealed) + "（不发动则置入弃牌堆）"})
		return
	}
	// 官网文本是「一名角色」而不是「其他角色」：自己与自己的距离为 0，也算在攻击范围内。
	var candidates []int
	for i := range g.seatCount() {
		if !g.alive(i) || g.areaCardCount(i) == 0 {
			continue
		}
		if i == seat || g.distance(i, seat) <= g.attackRange(i) {
			candidates = append(candidates, i)
		}
	}
	if len(candidates) == 0 {
		g.jieAlignYajiaoDrop(seat, revealed)
		return
	}
	g.askPrompt(promptSpec{Key: "yajiao_jie-discard", Name: "涯角", Seat: seat, Source: seat, Pool: []card{revealed}, PoolOwned: true,
		Eligible: candidates, MinTargets: 1, MaxTargets: 1, Skip: true,
		Text: "两张牌类型不同，可弃置攻击范围内包含你的一名角色区域里的一张牌（不发动则展示牌置入弃牌堆）"})
}

func (g *room) jieAlignYajiaoDrop(seat int, revealed card) {
	g.discardPublic(revealed)
	g.record(fmt.Sprintf("「涯角」展示的%s置入弃牌堆", jieAlignCardLabel(revealed)))
}

func jieAlignCardLabel(c card) string {
	return fmt.Sprintf("%s%s「%s」", suitName(c.suit()), rankName(c.rank()), cardByID(c.Kind).Name)
}

/* ---------- 界曹操 · 奸雄 ---------- */

// jieAlignDiscarded 返回造成伤害的牌里仍在弃牌堆的实体牌。
func jieAlignDiscarded(g *room, used *card) []card {
	if used == nil {
		return nil
	}
	cards := []card{*used}
	if used.Material != nil {
		cards = *used.Material
	}
	var pool []card
	for _, c := range cards {
		if i := slices.IndexFunc(g.Discard, func(d card) bool { return d.ID == c.ID }); c.ID > 0 && i >= 0 {
			pool = append(pool, g.Discard[i])
		}
	}
	return pool
}

func jieAlignRegisterJianxiong() {
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		target := step.Target
		if !g.alive(target) || !g.hasSkill(target, "jianxiong_jie2") || len(g.Deck)+len(g.Discard) == 0 {
			return nil
		}
		return []promptSpec{{Key: "jianxiong_jie2", Name: "奸雄", Seat: target, Source: target, Skip: true,
			Pool: jieAlignDiscarded(g, step.DamageCard), Text: "受到伤害后，可摸一张牌并获得造成此伤害的牌"}}
	})
	registerPrompt("jianxiong_jie2", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			seat := a.Seat
			g.announceSkill(seat, "jianxiong_jie2")
			if len(g.Deck)+len(g.Discard) > 0 {
				g.draw(seat, 1)
				g.record(g.battleLogName(seat) + " 发动「奸雄」，摸一张牌")
			}
			for _, c := range a.Pool {
				if g.removeDiscard(c) {
					g.receiveCards(seat, c)
					g.record(fmt.Sprintf("%s 发动「奸雄」，获得%s", g.battleLogName(seat), jieAlignCardLabel(c)))
				}
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
}

/* ---------- 界司马懿 · 反馈 ---------- */

// jieAlignFankuiSpec 生成一次反馈询问，left 是包含这一次在内还没结算的伤害点数。
func jieAlignFankuiSpec(g *room, target, source, left int) promptSpec {
	return promptSpec{Key: "fankui_jie2", Name: "反馈", Seat: target, Source: target, Aim: source, Amount: left,
		Options: jieAlignAreaOptions(&g.Players[source]), Skip: true,
		Text: fmt.Sprintf("每受到 1 点伤害可获得 %s 的一张牌，是否发动？", g.battleLogName(source))}
}

func jieAlignRegisterFankui() {
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		target, source := step.Target, step.Source
		if !g.alive(target) || !g.hasSkill(target, "fankui_jie2") || source < 0 || source == target || !g.alive(source) ||
			step.Damage <= 0 || g.areaCardCount(source) == 0 {
			return nil
		}
		// 每受到 1 点伤害后各自询问一次；后面几次的选项等轮到时再按对方当时的区域列出。
		specs := []promptSpec{jieAlignFankuiSpec(g, target, source, step.Damage)}
		for left := step.Damage - 1; left > 0; left-- {
			specs = append(specs, promptSpec{Key: "fankui_jie2-next", Name: "反馈", Seat: target, Source: target, Aim: source,
				Amount: left, Automatic: true})
		}
		return specs
	})
	registerPrompt("fankui_jie2", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			owner := a.Aim
			if a.Declined || !g.alive(a.Seat) || owner < 0 || owner == a.Seat || !g.alive(owner) {
				return
			}
			c, ok := jieAlignAreaPick(&g.Players[owner], a.Option)
			if !ok || !g.removeAreaCard(owner, c) {
				return
			}
			g.receiveCards(a.Seat, c)
			g.onCardLost(owner, c)
			g.announceSkill(a.Seat, "fankui_jie2")
			// 手牌只报「一张牌」，不泄露是哪张；装备区、判定区的牌明置，报出牌名。
			event := combatEvent{Type: "give", Source: owner, Target: a.Seat, Count: 1, Skill: "fankui_jie2"}
			what := "一张牌"
			if a.Option != jieAlignHandOption {
				event.Card, event.Suit, event.Rank = c.Kind, c.suit(), c.rank()
				what = "的" + jieAlignCardLabel(c)
			}
			g.recordCombat(event)
			g.record(fmt.Sprintf("%s 发动「反馈」，获得 %s %s", g.battleLogName(a.Seat), g.battleLogName(owner), what))
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if g.sameTeam(s.Seat, s.Aim) || !g.alive(s.Aim) {
				return promptAnswer{Declined: true}.base(s), true
			}
			option, ok := jieAlignFoePick(&g.Players[s.Aim])
			if !ok || !slices.Contains(s.Options, option) {
				return promptAnswer{Declined: true}.base(s), true
			}
			return promptAnswer{Option: option}.base(s), true
		},
	})
	// 续程步骤：上一次反馈结算完后，为下一点伤害发起询问；对方已经没有牌时不再询问。
	registerPrompt("fankui_jie2-next", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Amount <= 0 || !g.alive(a.Seat) || !g.alive(a.Aim) || g.areaCardCount(a.Aim) == 0 {
				return
			}
			g.askPrompt(jieAlignFankuiSpec(g, a.Seat, a.Aim, a.Amount))
		},
	})
}

/* ---------- 界甄姬 · 洛神 ---------- */

func (g *room) jieAlignLuoshenJudge(seat int) {
	if g.Phase != playing || !g.alive(seat) || !g.hasSkill(seat, "luoshen_jie2") {
		return
	}
	judged, ok := g.judge(seat, "black")
	if !ok {
		return
	}
	if !g.isBlack(seat, judged) {
		g.finishJudge(seat, judged)
		return
	}
	p := &g.Players[seat]
	p.LuoshenCards = append(p.LuoshenCards, judged.ID)
	g.receiveCards(seat, judged)
	g.announceSkill(seat, "luoshen_jie2")
	g.record(p.Name + " 发动「洛神」，获得" + jieAlignCardLabel(judged))
	if len(g.Deck)+len(g.Discard) > 0 {
		g.askPrompt(promptSpec{Key: "luoshen_jie2-again", Name: "洛神", Seat: seat, Source: seat, Skip: true,
			Text: "是否重复此流程（再判定一次，黑色则获得判定牌）？"})
	}
}

func jieAlignRegisterLuoshen() {
	packOn("prepare", "luoshen_jie2", func(g *room, seat int) []promptSpec {
		if !g.alive(seat) || !g.hasSkill(seat, "luoshen_jie2") || len(g.Deck)+len(g.Discard) == 0 {
			return nil
		}
		return []promptSpec{{Key: "luoshen_jie2", Name: "洛神", Seat: seat, Source: seat, Skip: true,
			Text: "是否发动「洛神」？判定，若结果为黑色，你获得此牌，然后可以重复此流程"}}
	})
	again := promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.jieAlignLuoshenJudge(a.Seat)
		}
	}}
	registerPrompt("luoshen_jie2", promptHandler{
		Resolve: again.Resolve,
		AI:      func(g *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
	registerPrompt("luoshen_jie2-again", promptHandler{
		Resolve: again.Resolve,
		AI:      func(g *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
}

/* ---------- 界张飞 · 咆哮 ---------- */

func (g *room) jieAlignPaoxiaoOffset(source int) {
	// 「你本回合」：别人的回合里被抵消的杀不记加成。
	if !g.alive(source) || g.Turn != source || !g.hasSkill(source, "paoxiao_jie2") {
		return
	}
	p := &g.Players[source]
	if p.PaoxiaoBonus {
		return
	}
	p.PaoxiaoBonus = true
	p.mark("paoxiao_jie2-turn", g.TurnNumber+1)
	g.record(p.Name + " 的「咆哮」：本回合下一次【杀】伤害 +1")
}

func jieAlignRegisterPaoxiao() {
	packOnUnlimitedSlash(func(g *room, seat int) bool { return g.hasSkill(seat, "paoxiao_jie2") })
	// 杀被闪抵消：手牌的闪在 jieAlignOnResponse 里记下加成；这里补上八卦阵、八阵判定的闪与视为打出闪。
	packOnDodge(func(g *room, source, target int) {
		g.jieAlignPaoxiaoOffset(source)
	})
	packOnJudgeDone(func(g *room, seat int, judged card) bool {
		// 八卦阵、八阵的判定：红色即视为出闪。若使用者还挂着青龙偃月刀、贯石斧，核心会先进武器的窗口，
		// 不会再通知「被抵消后」，所以在判定牌结算时先记下加成。
		if g.Pending && g.PendingKind == "strike" && g.PendingArmorTried && g.PendingGuard <= 1 && seat == g.PendingTarget && g.isRed(seat, judged) {
			g.jieAlignPaoxiaoOffset(g.PendingSource)
		}
		return false
	})
	// 加成只在本回合有效：借刀杀人等让界张飞在别人的回合出杀，被抵消后不能留到下一个回合。
	packOnTurnStart(func(g *room, seat int) bool {
		for i := range g.seatCount() {
			p := &g.Players[i]
			if turn := p.Counters["paoxiao_jie2-turn"]; p.PaoxiaoBonus && turn != 0 && turn != g.TurnNumber+1 {
				p.PaoxiaoBonus = false
			}
		}
		return false
	})
}

/* ---------- 界吕蒙 · 克己 ---------- */

func jieAlignRegisterKeji() {
	packOnPlayEnd(func(g *room, seat int) {
		p := &g.Players[seat]
		if !g.alive(seat) || !g.hasSkill(seat, "keji_jie") || p.SkipDiscard || p.SlashPlayed || g.discardExcess(seat) <= 0 {
			return
		}
		g.askPrompt(promptSpec{Key: "keji_jie", Name: "克己", Seat: seat, Source: seat, Skip: true,
			Text: "本回合出牌阶段没有使用或打出过【杀】，是否跳过弃牌阶段？"})
	})
	registerPrompt("keji_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			if a.Declined || !g.alive(a.Seat) || p.SlashPlayed {
				return
			}
			p.SkipDiscard = true
			g.announceSkill(a.Seat, "keji_jie")
			g.record(p.Name + " 发动「克己」，跳过弃牌阶段")
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
}

/* ---------- 界吕蒙 · 勤学 ---------- */

func jieAlignQinxueReady(g *room, seat int) bool {
	p := &g.Players[seat]
	return g.alive(seat) && g.hasSkill(seat, "qinxue_jie") && !slices.Contains(p.AcquiredSkills, "gongxin") && len(p.Hand)-p.HP >= 2
}

func jieAlignRegisterQinxue() {
	offer := func(g *room, seat int) []promptSpec {
		if !jieAlignQinxueReady(g, seat) {
			return nil
		}
		// 减完体力上限后仍然受伤才谈得上回复：只损 1 点体力时上限减完正好回满，只能摸牌。
		options := []string{jieAlignQinxueDraw}
		if g.Players[seat].MaxHP-g.Players[seat].HP >= 2 {
			options = []string{jieAlignQinxueHeal, jieAlignQinxueDraw}
		}
		return []promptSpec{{Key: "qinxue_jie", Name: "勤学", Seat: seat, Source: seat, Options: options,
			Text: "觉醒技：手牌数比体力值多 2 或更多，减少 1 点体力上限并回复 1 点体力或摸两张牌，然后获得「攻心」"}}
	}
	packOn("prepare", "qinxue_jie", offer)
	packOn("end", "qinxue_jie", offer)
	registerPrompt("qinxue_jie", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			if a.Option == jieAlignQinxueHeal && g.Players[a.Seat].MaxHP-g.Players[a.Seat].HP < 2 {
				return promptError("减少体力上限后体力已满，只能摸两张牌")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			seat := a.Seat
			if !jieAlignQinxueReady(g, seat) {
				return
			}
			p := &g.Players[seat]
			p.MaxHP--
			p.HP = min(p.HP, p.MaxHP)
			if a.Option == jieAlignQinxueHeal && p.HP < p.MaxHP {
				g.heal(seat, 1)
			} else {
				g.draw(seat, 2)
			}
			p.AcquiredSkills = append(p.AcquiredSkills, "gongxin")
			g.announceSkill(seat, "qinxue_jie")
			g.record(p.Name + " 发动觉醒技「勤学」，减少 1 点体力上限并获得「攻心」")
			g.checkDeath(-1, seat)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			option := jieAlignQinxueDraw
			if slices.Contains(s.Options, jieAlignQinxueHeal) && g.Players[s.Seat].HP <= 2 {
				option = jieAlignQinxueHeal
			}
			return promptAnswer{Option: option}.base(s), true
		},
	})
}

/* ---------- 界貂蝉 · 闭月 ---------- */

func jieAlignRegisterBiyue() {
	packOn("end", "biyue_jie2", func(g *room, seat int) []promptSpec {
		if !g.alive(seat) || !g.hasSkill(seat, "biyue_jie2") || len(g.Deck)+len(g.Discard) == 0 {
			return nil
		}
		count := 1
		if len(g.Players[seat].Hand) == 0 {
			count = 2
		}
		return []promptSpec{{Key: "biyue_jie2", Name: "闭月", Seat: seat, Source: seat, Skip: true, Amount: count,
			Text: fmt.Sprintf("结束阶段，是否发动「闭月」摸 %d 张牌？", count)}}
	})
	registerPrompt("biyue_jie2", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || len(g.Deck)+len(g.Discard) == 0 {
				return
			}
			// 「若你没有手牌」以结算时为准。
			count := 1
			if len(g.Players[a.Seat].Hand) == 0 {
				count = 2
			}
			g.announceSkill(a.Seat, "biyue_jie2")
			g.draw(a.Seat, count)
			g.record(fmt.Sprintf("%s 发动「闭月」，摸 %d 张牌", g.battleLogName(a.Seat), count))
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true },
	})
}
