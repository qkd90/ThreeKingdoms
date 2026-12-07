package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

/* ============================================================================
   界限突破 · jie_hill 批次（14 名武将）
   结构：技能文本与名册 → 核心文件里的一行挂接 → 公共工具 → 各武将
   （触发器、询问的结算、主动技）。只在本文件与 jie_hill_test.go 里改动；
   核心文件里新增的三行调用见 jie_hill_HOOKS.md。
   ============================================================================ */

// 本批次用到的计数键（只放在 player.Counters 里，随牌局存读）。
const (
	jieHillTiaoxinTarget = "jie_hill_tiaoxin_target"
	jieHillTiaoxinHit    = "jie_hill_tiaoxin_hit"
	jieHillTiaoxinAgain  = "jie_hill_tiaoxin_again" // 上一次挑衅以弃置对方牌告终，本阶段限两次
	jieHillChangbiaoDraw = "jie_hill_changbiao_draw"
	jieHillHaoshiGift    = "jie_hill_haoshi_gift"
	jieHillHaoshiBusy    = "jie_hill_haoshi_busy" // 这张锦囊的好施交牌询问已经发起过
	jieHillDimengX       = "jie_hill_dimeng_x"
	jieHillShuangColor   = "jie_hill_shuangxiong_color"
	jieHillJiuchiOff     = "jie_hill_jiuchi_off"
	jieHillHurt          = "jie_hill_hurt" // 每回合受到伤害的次数，回合开始时清空
	jieHillZi            = "jie_hill_zi"   // 「辎」标记
	jieHillZaiqiRed      = "jie_hill_zaiqi_red"
	jieHillZaiqiLeft     = "jie_hill_zaiqi_left"
	jieHillGuzhengPhase  = "jie_hill_guzheng_phase"
	jieHillQiaobianReady = "jie_hill_qiaobian_ready" // 已补过开局应得的「变」
	jieHillQiaobianMarks = "jie_hill_qiaobian_marks"
	jieHillQiaobianHands = "jie_hill_qiaobian_hand_count"
	jieHillSkipPrefix    = "jie_hill_qiaobian_skip_" // 之后接阶段名：本回合已跳过的阶段
	jieHillHandPrefix    = "jie_hill_qiaobian_hand_" // 之后接序号：以往各回合结束阶段的手牌数，整局保留
	jieHillDmgPrefix     = "jie_hill_shuangxiong_dmg_"
	jieHillUsePrefix     = "jie_hill_uses_"           // 之后接技能 ID：本阶段已发动次数
	jieHillQiangxiPrefix = "jie_hill_qiangxi_target_" // 之后接席位：本回合强袭指定过的角色
)

func init() {
	registerPackSkills(map[string]skillInfo{
		"benghuai_jie":    {ID: "benghuai_jie", Name: "崩坏", Text: "锁定技，结束阶段，若你不是体力值最小的角色，你失去1点体力或减少1点体力上限。"},
		"jiuchi_jie":      {ID: "jiuchi_jie", Name: "酒池", Text: "你可以将一张黑桃手牌当【酒】使用。你使用【酒】无次数限制。当你使用【酒】【杀】造成伤害后，本回合“崩坏”失效。"},
		"tuntian_jie":     {ID: "tuntian_jie", Name: "屯田", Text: "当你于回合外失去牌后，或你于回合内弃置【杀】后，你可以判定，若结果不为红桃，将判定牌置于你的武将牌上，称为“田”。你每有一张“田”，你计算与其他角色的距离便-1。"},
		"zaoxian_jie":     {ID: "zaoxian_jie", Name: "凿险", Text: "觉醒技，准备阶段，若“田”的数量大于等于3，你减少1点体力上限，然后获得“急袭”，你于本回合结束后执行一个额外回合。"},
		"lieren_jie":      {ID: "lieren_jie", Name: "烈刃", Text: "当你使用【杀】对目标角色造成伤害后，你可以与其拼点：若你赢，你获得其一张牌。"},
		"changbiao_jie":   {ID: "changbiao_jie", Name: "长标", Text: "出牌阶段限一次，你可以将任意张手牌当无距离限制的【杀】使用（计入使用次数），若此【杀】对目标角色造成伤害，本阶段结束时，你摸等量张牌。"},
		"tiaoxin_jie":     {ID: "tiaoxin_jie", Name: "挑衅", Text: "出牌阶段限一次，你可以选择一名攻击范围内包含你的角色，然后除非其对你使用一张【杀】且此【杀】对你造成伤害，否则你弃置其一张牌，然后本阶段本技能限两次。"},
		"zhiji_jie":       {ID: "zhiji_jie", Name: "志继", Text: "觉醒技，准备阶段或结束阶段，若你没有手牌，你回复1点体力或摸两张牌，然后减少1点体力上限，获得“观星”。"},
		"weimu_jie":       {ID: "weimu_jie", Name: "帷幕", Text: "锁定技，你不能成为黑色锦囊牌的目标。你防止回合内受到的伤害并摸所防止伤害值两倍数量的牌。"},
		"luanwu_jie":      {ID: "luanwu_jie", Name: "乱武", Text: "限定技，出牌阶段，你可以令所有其他角色依次选择一项： 1.对其距离最小的另一名角色使用一张【杀】； 2.失去1点体力。所有角色结算完毕后，你可以视为使用一张无距离限制的【杀】。"},
		"wansha_jie":      {ID: "wansha_jie", Name: "完杀", Text: "锁定技，在你的回合内：只有你和处于濒死状态的角色才能使用【桃】；任意角色的濒死结算中，除你和濒死角色外的其他角色的非锁定技失效。"},
		"haoshi_jie":      {ID: "haoshi_jie", Name: "好施", Text: "摸牌阶段，你可以多摸两张牌，然后若你的手牌数大于5，你将一半的手牌（向下取整）交给手牌最少的一名其他角色，然后直到你的下回合开始，当你成为【杀】或普通锦囊牌的目标后，其可以交给你一张手牌。"},
		"dimeng_jie":      {ID: "dimeng_jie", Name: "缔盟", Text: "出牌阶段限一次，你可以令两名其他角色交换手牌（两者手牌数之差不大于你的牌数量），若如此做，出牌阶段结束时，你弃置X张牌（X为这两名角色手牌数之差）。"},
		"qiaobian_jie":    {ID: "qiaobian_jie", Name: "巧变", Text: "游戏开始时，你获得2枚“变”标记。你可以弃置一张牌或移除1枚“变”，跳过你的一个阶段(准备阶段和结束阶段除外)，若跳过：•摸牌阶段，你可以获得至多两名角色各一张手牌；•出牌阶段，你可以移动场上的一张牌。结束阶段，若你的手牌数与之前你每回合结束阶段的手牌数均不相等，你获得1枚“变”。"},
		"zaiqi_jie":       {ID: "zaiqi_jie", Name: "再起", Text: "结束阶段，本回合每有一张红色牌置入弃牌堆，你便可以令一名角色选择一项： 1.摸一张牌； 2.令你回复1点体力。"},
		"duanliang_jie":   {ID: "duanliang_jie", Name: "断粮", Text: "你可以将一张黑色基本牌或黑色装备牌当【兵粮寸断】使用。若你本回合未造成过伤害，你使用【兵粮寸断】无距离限制。"},
		"jiezhi_jie":      {ID: "jiezhi_jie", Name: "截辎", Text: "当一名角色跳过摸牌阶段后，你可以选择一名角色，若其手牌数全场最少且没有“辎”，其获得“辎”标记，否则其摸一张牌。有“辎”的角色于其摸牌阶段结束时移除“辎”，然后执行一个额外的摸牌阶段。"},
		"beige_jie":       {ID: "beige_jie", Name: "悲歌", Text: "当一名角色受到【杀】的伤害后，若你有牌，你可以令其判定，然后你可以弃置一张牌，根据判定结果执行：•红桃，其回复1点体力；•方片，其摸两张牌；•梅花，伤害来源弃置两张牌；•黑桃，伤害来源翻面。若判定牌与你弃置的牌：•花色相同，你获得判定牌；•点数相同，你获得你弃置的牌。"},
		"jieming_jie":     {ID: "jieming_jie", Name: "节命", Text: "当你受到1点伤害后或死亡时，你可以令一名角色摸X张牌，然后将手牌弃至X张（X为其体力上限且至多为5）。"},
		"qiangxi_jie":     {ID: "qiangxi_jie", Name: "强袭", Text: "出牌阶段限两次，你可以受到1点伤害或弃置一张武器牌，对一名本回合内未以此法指定过的其他角色造成1点伤害。"},
		"ninge_jie":       {ID: "ninge_jie", Name: "狞恶", Text: "锁定技，当一名角色每回合第二次受到伤害后，若其为你或伤害来源为你，你摸一张牌并弃置其场上一张牌。"},
		"shuangxiong_jie": {ID: "shuangxiong_jie", Name: "双雄", Text: "摸牌阶段结束时，你可以弃置一张牌，然后你本回合可以将一张与之颜色不同的牌当【决斗】使用。结束阶段，你获得本回合对你造成过伤害的牌。"},
		"zhijian_jie":     {ID: "zhijian_jie", Name: "直谏", Text: "出牌阶段，你可以将一张装备牌置于其他角色的装备区（替换原装备），然后摸一张牌。"},
		"guzheng_jie":     {ID: "guzheng_jie", Name: "固政", Text: "每阶段限一次，当其他角色的至少两张牌因弃置置入弃牌堆后，你可以令其获得其中一张牌，然后你可以获得剩余牌。"},
	})
	for _, role := range []packRole{
		{role: general("jie_dongzhuo", "界董卓", packJie, "qun", "male", 8, "roulin", "benghuai_jie", "jiuchi_jie", "baonue"),
			locked: []string{"benghuai_jie"}, noClone: []string{"baonue"}},
		{role: general("jie_dengai", "界邓艾", packJie, "wei", "male", 4, "tuntian_jie", "zaoxian_jie"), noClone: []string{"zaoxian_jie"}},
		{role: general("jie_zhurong", "界祝融", packJie, "shu", "female", 4, "juxiang", "lieren_jie", "changbiao_jie")},
		{role: general("jie_jiangwei", "界姜维", packJie, "shu", "male", 4, "tiaoxin_jie", "zhiji_jie"), noClone: []string{"zhiji_jie"}},
		{role: general("jie_jiaxu", "界贾诩", packJie, "qun", "male", 3, "weimu_jie", "luanwu_jie", "wansha_jie"),
			locked: []string{"weimu_jie", "wansha_jie"}, noClone: []string{"luanwu_jie"}},
		{role: general("jie_lusu", "界鲁肃", packJie, "wu", "male", 3, "haoshi_jie", "dimeng_jie")},
		{role: general("jie_zhanghe", "界张郃", packJie, "wei", "male", 4, "qiaobian_jie")},
		{role: general("jie_menghuo", "界孟获", packJie, "shu", "male", 4, "huoshou", "zaiqi_jie")},
		{role: general("jie_xuhuang", "界徐晃", packJie, "wei", "male", 4, "duanliang_jie", "jiezhi_jie")},
		{role: general("jie_caiwenji", "界蔡文姬", packJie, "qun", "female", 3, "duanchang", "beige_jie")},
		{role: general("jie_xunyu", "界荀彧", packJie, "wei", "male", 3, "quhu", "jieming_jie")},
		{role: general("jie_dianwei", "界典韦", packJie, "wei", "male", 4, "qiangxi_jie", "ninge_jie"), locked: []string{"ninge_jie"}},
		{role: general("jie_yanliangwenchou", "界颜良文丑", packJie, "qun", "male", 4, "shuangxiong_jie")},
		{role: general("jie_erzhang", "界张昭张纮", packJie, "wu", "male", 3, "zhijian_jie", "guzheng_jie")},
	} {
		role.register()
	}
	packOnTurnReset(func(g *room, seat int) { g.jieHillTurnReset(seat) })
}

/* ---------- 核心文件里的一行挂接 ---------- */

// jieHillSkillAliases 列出「界版沿用普通版全部被动判定」的对应关系：引擎里按普通版技能 ID
// 写死的判定（帷幕的不可被黑色锦囊指定、完杀的濒死求桃范围）对界版同样成立。
var jieHillSkillAliases = map[string]string{"weimu": "weimu_jie", "wansha": "wansha_jie"}

// jieHillOnHasSkill 由 hasSkill 调用（在断肠、义绝、铁骑的失效判断之后）。
// on 为 true 表示所问的普通版技能判定对界版成立；off 为 true 表示该技能此刻失效——
// 界贾诩的回合内，任意角色的濒死结算中，除贾诩与濒死角色外其他角色的非锁定技失效。
func (g *room) jieHillOnHasSkill(seat int, id string) (on, off bool) {
	if id == "weimu" || id == "wansha" {
		return g.hasSkill(seat, jieHillSkillAliases[id]), false
	}
	// 先用便宜的条件排除绝大多数牌局，再按完整规则确认回合角色是否拥有界完杀。
	if g.Turn < 0 || g.Turn == seat || g.Turn >= g.seatCount() || id == "wansha_jie" {
		return false, false
	}
	turn := &g.Players[g.Turn]
	if turn.Role != "jie_jiaxu" && turn.IncarnationSkill != "wansha_jie" && !slices.Contains(turn.AcquiredSkills, "wansha_jie") {
		return false, false
	}
	if lockedSkills[id] || seat < 0 || seat >= g.seatCount() || !g.hasSkill(g.Turn, "wansha_jie") {
		return false, false
	}
	for i := range g.seatCount() {
		if p := &g.Players[i]; !p.Dead && p.HP <= 0 && len(p.Buqu) == 0 {
			return false, i != seat
		}
	}
	return false, false
}

// jieHillOnDiscardPile 由 putInDiscard 调用：记下本回合置入弃牌堆的红色牌张数（界孟获·再起）。
func (g *room) jieHillOnDiscardPile(cards ...card) {
	if g.Phase != playing || g.Turn < 0 || g.Turn >= g.seatCount() {
		return
	}
	red := 0
	for _, c := range cards {
		if suit := c.suit(); suit == heart || suit == diamond {
			red++
		}
	}
	if red == 0 {
		return
	}
	p := &g.Players[g.Turn]
	p.mark(jieHillZaiqiRed, p.Counters[jieHillZaiqiRed]+red)
}

// jieHillOnTrickTarget 由 startNullify 调用：普通锦囊指定「好施」状态下的鲁肃为目标后、询问无懈之前，
// 先问使用者是否交给鲁肃一张手牌。返回 true 表示已发起询问并接管了这次无懈入口：
// 询问结束后排在前面的续程步骤（haoshi_jie-resume）会重新进入无懈询问并继续结算。
func (g *room) jieHillOnTrickTarget(source, aim int, kind string) bool {
	if source == aim || kind == "nullification" || !isTrickKind(kind) || !g.alive(source) || !g.alive(aim) ||
		g.Players[aim].Counters[jieHillHaoshiGift] == 0 || len(g.Players[source].Hand) == 0 {
		return false
	}
	// 续程步骤会重新调用 startNullify；用鲁肃身上的「处理中」标记保证每张锦囊只问一次。
	if g.Players[aim].Counters[jieHillHaoshiBusy] != 0 {
		return false
	}
	g.Players[aim].mark(jieHillHaoshiBusy, 1)
	// 群体锦囊的效果步骤已经排在队列里（Followup）；单体锦囊要在无懈询问结束后自行结算效果。
	resume := promptSpec{Key: "haoshi_jie-resume", Name: "好施", Seat: source, Source: source, Aim: aim, CardKind: kind, Automatic: true}
	if len(g.PendingQueue) > 0 && g.PendingQueue[0].Followup && g.PendingQueue[0].Target == aim {
		resume.Amount = 1
	}
	g.PendingQueue = append([]pendingState{{Kind: "skill-prompt", SkillPrompt: &resume}}, g.PendingQueue...)
	g.askPrompt(g.jieHillGiftSpec(source, aim))
	return true
}

/* ---------- 公共工具 ---------- */

// jieHillTurnReset 清掉只在一名角色回合内有效的计数。
func (g *room) jieHillTurnReset(seat int) {
	for i := range g.seatCount() {
		delete(g.Players[i].Counters, jieHillHurt)
	}
	p := &g.Players[seat]
	for _, key := range []string{jieHillTiaoxinTarget, jieHillTiaoxinHit, jieHillTiaoxinAgain, jieHillChangbiaoDraw, jieHillHaoshiGift, jieHillHaoshiBusy, jieHillDimengX,
		jieHillShuangColor, jieHillJiuchiOff, jieHillZaiqiRed, jieHillZaiqiLeft, jieHillDmgPrefix + "count",
		jieHillSkipPrefix + "judge", jieHillSkipPrefix + "draw", jieHillSkipPrefix + "play", jieHillSkipPrefix + "discard"} {
		delete(p.Counters, key)
	}
	for key := range p.Counters {
		if strings.HasPrefix(key, jieHillDmgPrefix) || strings.HasPrefix(key, jieHillUsePrefix) ||
			strings.HasPrefix(key, jieHillQiangxiPrefix) {
			delete(p.Counters, key)
		}
	}
}

// jieHillUses 数出本回合已发动过几次。
func jieHillUses(p *player, id string) int {
	return p.Counters[jieHillUsePrefix+id]
}

// jieHillMarkUse 记一次发动（「本阶段限两次」这类用次数计数的技能）。
func jieHillMarkUse(p *player, id string) {
	p.mark(jieHillUsePrefix+id, jieHillUses(p, id)+1)
}

// jieHillFewestHand 返回手牌数最少的角色；exclude 为 true 时不含 seat 自己。
func (g *room) jieHillFewestHand(seat int, exclude bool) []int {
	var fewest []int
	for i := range g.seatCount() {
		if !g.alive(i) || exclude && i == seat {
			continue
		}
		switch {
		case len(fewest) == 0:
			fewest = []int{i}
		case len(g.Players[i].Hand) < len(g.Players[fewest[0]].Hand):
			fewest = []int{i}
		case len(g.Players[i].Hand) == len(g.Players[fewest[0]].Hand):
			fewest = append(fewest, i)
		}
	}
	return fewest
}

// jieHillSlashIDs 列出 seat 现在可以当【杀】打出的牌（杀，以及龙胆、武圣、禁酒等的转化）。
func (g *room) jieHillSlashIDs(seat int, equipment bool) []int {
	p := &g.Players[seat]
	if p.NoSlash || g.Turn == seat && (p.NoStrike || p.XianzhenLost) {
		return nil
	}
	cards := p.Hand
	if equipment {
		cards = append(slices.Clone(p.Hand), p.equipment()...)
	}
	return skillCardIDs(cards, func(c card) bool {
		if isSlashKind(g.effectiveCard(seat, c).Kind) {
			return true
		}
		return g.hasSkill(seat, "longdan") && c.Kind == "jink" || g.hasSkill(seat, "wusheng") && g.isRed(seat, c)
	})
}

// jieHillCheapest 取出价值最低的至多 n 张牌。
func jieHillCheapest(cards []card, n int) []card {
	pool := slices.Clone(cards)
	slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
	return pool[:min(n, len(pool))]
}

// jieHillZoneCard 是目标区域里的一张可选牌；label 是询问里的选项名。
type jieHillZoneCard struct {
	label string
	card  card
	value int
}

func jieHillEquipValue(kind string) int {
	switch cardByID(kind).Type {
	case typeArmor:
		return 6
	case typeWeapon:
		return 4
	}
	return 3
}

// jieHillZoneCards 列出 target 区域里可被选中的牌：手牌（随机一张）、装备区与判定区。
func jieHillZoneCards(g *room, target int) []jieHillZoneCard {
	p := &g.Players[target]
	var list []jieHillZoneCard
	if len(p.Hand) > 0 {
		list = append(list, jieHillZoneCard{label: "手牌", value: 4})
	}
	for _, c := range p.equipment() {
		list = append(list, jieHillZoneCard{label: "装备区·" + cardByID(c.Kind).Name, card: c, value: jieHillEquipValue(c.Kind)})
	}
	for _, c := range p.Delayed {
		list = append(list, jieHillZoneCard{label: "判定区·" + cardByID(c.delayedKind()).Name, card: c, value: 2})
	}
	return list
}

// jieHillBestZone 是电脑的选择：获得时优先装备，弃置时不去动对方的判定区。
func jieHillBestZone(list []jieHillZoneCard, obtain bool) int {
	best := -1
	for i, choice := range list {
		value := choice.value
		if !obtain && strings.HasPrefix(choice.label, "判定区·") {
			value = -6
		}
		if best < 0 || value > list[best].value {
			best = i
		}
	}
	return best
}

// jieHillPickSpec 构造「选择目标区域里的一张牌」的询问。
func (g *room) jieHillPickSpec(key, name, text string, seat, target int, skip bool) (promptSpec, bool) {
	list := jieHillZoneCards(g, target)
	if len(list) == 0 {
		return promptSpec{}, false
	}
	spec := promptSpec{Key: key, Name: name, Text: text, Seat: seat, Source: seat, Aim: target, Skip: skip}
	for _, choice := range list {
		spec.Options = append(spec.Options, choice.label)
	}
	return spec, true
}

// jieHillPickAnswer 是电脑对「选其区域里一张牌」的回答。
func jieHillPickAnswer(g *room, spec promptSpec, obtain bool) promptAnswer {
	answer := promptAnswer{}.base(spec)
	list := jieHillZoneCards(g, spec.Aim)
	if best := jieHillBestZone(list, obtain); best >= 0 {
		answer.Option = list[best].label
	}
	return answer
}

// jieHillPicked 按选项取回目标当前区域里的那张牌（手牌随机）。
func (g *room) jieHillPicked(target int, label string) (card, bool) {
	for _, choice := range jieHillZoneCards(g, target) {
		if choice.label != label {
			continue
		}
		if choice.card.ID != 0 {
			return choice.card, true
		}
		hand := g.Players[target].Hand
		if len(hand) == 0 {
			return card{}, false
		}
		return hand[rand.IntN(len(hand))], true
	}
	return card{}, false
}

// jieHillTakeFrom 令 chooser 从 target 区域里取一张牌（获得或弃置）；只有一个选项时直接结算。
func (g *room) jieHillTakeFrom(chooser, target int, key, name, text string, obtain bool) {
	spec, ok := g.jieHillPickSpec(key, name, text, chooser, target, false)
	if !ok {
		return
	}
	if len(spec.Options) > 1 {
		g.askPrompt(spec)
		return
	}
	g.jieHillTakeCard(chooser, target, spec.Options[0], key, name, obtain)
}

// jieHillTakeCard 结算从 target 区域取走一张牌。
func (g *room) jieHillTakeCard(chooser, target int, label, key, name string, obtain bool) {
	c, ok := g.jieHillPicked(target, label)
	if !ok || !g.removeAreaCard(target, c) {
		return
	}
	g.announceSkill(chooser, key)
	if obtain {
		g.receiveCards(chooser, c)
		g.recordCombat(combatEvent{Type: "give", Source: target, Target: chooser, Count: 1, Skill: key})
		g.record(fmt.Sprintf("%s 发动「%s」，获得 %s 的一张牌", g.Players[chooser].Name, name, g.Players[target].Name))
	} else {
		g.discardCards(chooser, target, c)
		g.luoying(target, c)
		g.noteDiscarded(target, c)
		g.record(fmt.Sprintf("%s 发动「%s」，弃置 %s 的一张牌", g.Players[chooser].Name, name, g.Players[target].Name))
	}
	g.onCardLost(target, c)
}

/* ---------- 界邓艾 · 屯田、凿险 ---------- */

// jieHillTuntianOffer 排入一次屯田的判定询问。
func (g *room) jieHillTuntianOffer(seat int) {
	if !g.alive(seat) || !g.hasSkill(seat, "tuntian_jie") {
		return
	}
	g.queuePrompt(promptSpec{Key: "tuntian_jie", Name: "屯田", Seat: seat, Source: seat, Aim: seat, Skip: true,
		Text: "是否判定？若结果不为红桃，将判定牌置于武将牌上称为「田」"})
}

func init() {
	packOnDistance(func(g *room, from, to int) int {
		if g.hasSkill(from, "tuntian_jie") {
			return -len(g.Players[from].Fields)
		}
		return 0
	})
	packOnCardLost(func(g *room, seat int, c card) {
		if g.Turn != seat {
			g.jieHillTuntianOffer(seat)
		}
	})
	packOnDiscard(func(g *room, seat int, cards []card) {
		if g.Turn != seat {
			return
		}
		for _, c := range cards {
			if isSlashKind(g.effectiveCard(seat, c).Kind) {
				g.jieHillTuntianOffer(seat)
			}
		}
	})
	packOnAwaken(func(g *room, seat int) {
		p := &g.Players[seat]
		if !g.hasSkill(seat, "zaoxian_jie") || len(p.Fields) < zaoxianFieldThreshold || slices.Contains(p.AcquiredSkills, "jixi") {
			return
		}
		p.MaxHP--
		p.HP = min(p.HP, p.MaxHP)
		p.AcquiredSkills = append(p.AcquiredSkills, "jixi")
		p.ExtraTurn = true
		g.announceSkill(seat, "zaoxian_jie")
		g.record(fmt.Sprintf("%s 发动觉醒技「凿险」，减少 1 点体力上限并获得「急袭」，本回合结束后执行一个额外回合", p.Name))
		g.checkDeath(-1, seat)
	})
	registerPrompt("tuntian_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, "tuntian_jie") {
				return
			}
			judged, ok := g.judge(a.Seat, "notHeart")
			if !ok {
				return
			}
			p := &g.Players[a.Seat]
			if g.effectiveSuit(a.Seat, judged) == heart {
				g.finishJudge(a.Seat, judged)
				g.record(p.Name + " 发动「屯田」判定为红桃")
				return
			}
			g.announceSkill(a.Seat, "tuntian_jie")
			p.Fields = append(p.Fields, judged)
			g.record(fmt.Sprintf("%s 发动「屯田」，获得第 %d 张田", p.Name, len(p.Fields)))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{}.base(spec), true
		},
	})
}

/* ---------- 界姜维 · 挑衅、志继 ---------- */

// jieHillTiaoxinAsk 请目标选择是否对姜维使用【杀】。
func (g *room) jieHillTiaoxinAsk(owner, target int) {
	ids := []int(nil)
	if g.alive(target) && g.alive(owner) {
		ids = g.jieHillSlashIDs(target, true)
	}
	if len(ids) == 0 {
		g.jieHillTiaoxinCheck(owner)
		return
	}
	g.askPrompt(promptSpec{Key: "tiaoxin_jie-use", Name: "挑衅", Seat: target, Source: owner, Aim: owner, Equipment: true, MaxCards: 1,
		Options: []string{"使用杀", "不使用"}, OptionCards: map[string]int{"使用杀": 1, "不使用": 0}, AllowedCards: ids,
		Text: fmt.Sprintf("对 %s 使用一张【杀】并对其造成伤害，否则其弃置你一张牌", g.Players[owner].Name)})
}

// jieHillTiaoxinCheck 在目标的抉择与【杀】结算完毕后判断：未造成伤害就弃置其一张牌。
func (g *room) jieHillTiaoxinCheck(owner int) {
	p := &g.Players[owner]
	target, hit := p.Counters[jieHillTiaoxinTarget]-1, p.Counters[jieHillTiaoxinHit]
	delete(p.Counters, jieHillTiaoxinTarget)
	delete(p.Counters, jieHillTiaoxinHit)
	if hit > 0 || !g.alive(owner) || !g.alive(target) {
		return
	}
	// 目标没能用【杀】造成伤害：弃置其一张牌，本阶段本技能改为限两次。
	p.mark(jieHillTiaoxinAgain, 1)
	g.record(fmt.Sprintf("%s 的【杀】未对 %s 造成伤害，「挑衅」弃置其一张牌", g.Players[target].Name, p.Name))
	g.jieHillTakeFrom(owner, target, "tiaoxin_jie-discard", "挑衅", "请选择弃置其一张牌", false)
}

func (g *room) jieHillZhijiSpec(seat int) []promptSpec {
	p := &g.Players[seat]
	if !g.alive(seat) || !g.hasSkill(seat, "zhiji_jie") || len(p.Hand) != 0 || slices.Contains(p.AcquiredSkills, "guanxing") {
		return nil
	}
	opts := []string{"摸两张牌"}
	if p.HP < p.MaxHP {
		opts = append([]string{"回复1点体力"}, opts...)
	}
	return []promptSpec{{Key: "zhiji_jie", Name: "志继", Seat: seat, Source: seat, Aim: seat, Options: opts,
		Text: "觉醒技：回复 1 点体力或摸两张牌，然后减少 1 点体力上限并获得「观星」"}}
}

func init() {
	for _, phase := range []string{"prepare", "end"} {
		packOn(phase, "zhiji_jie", func(g *room, seat int) []promptSpec { return g.jieHillZhijiSpec(seat) })
	}
	registerPackSkill("tiaoxin_jie", packSkill{
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			// 限一次；上一次挑衅以弃置对方牌告终时，本阶段改为限两次。
			uses := jieHillUses(p, "tiaoxin_jie")
			if !g.hasSkill(seat, "tiaoxin_jie") || uses >= 2 || uses == 1 && p.Counters[jieHillTiaoxinAgain] == 0 {
				return nil
			}
			targets := g.livingTargets(func(other int) bool { return other != seat && g.distance(other, seat) <= g.attackRange(other) })
			if len(targets) == 0 {
				return nil
			}
			a := actionFor("tiaoxin_jie", "", 0, "eligible")
			a.EligibleTargets = targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			target := targets[0]
			p := &g.Players[seat]
			jieHillMarkUse(p, "tiaoxin_jie")
			delete(p.Counters, jieHillTiaoxinHit)
			delete(p.Counters, jieHillTiaoxinAgain)
			p.mark(jieHillTiaoxinTarget, target+1)
			g.jieHillTiaoxinAsk(seat, target)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) || g.areaCardCount(m.Target) == 0 {
				return 0, false
			}
			attack := t.responseChance(m.Target, "slash", 1)
			score := 4.5 * (1 - attack)
			if t.responseChance(t.seat, "jink", 1) == 0 {
				score -= attack * t.damageValue(t.seat, 1)
			}
			return score, score > 0
		},
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		// 挑衅要求的【杀】造成了伤害：不再弃置目标的牌。
		if step.Card != nil && step.Source >= 0 && g.Players[step.Target].Counters[jieHillTiaoxinTarget] == step.Source+1 &&
			g.hasSkill(step.Target, "tiaoxin_jie") {
			g.Players[step.Target].mark(jieHillTiaoxinHit, 1)
		}
		return nil
	})
	registerPrompt("tiaoxin_jie-use", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			owner := a.Aim
			if a.Option != "使用杀" || len(a.Cards) != 1 || !g.alive(owner) || !g.alive(a.Seat) {
				g.jieHillTiaoxinCheck(owner)
				return
			}
			user := a.Seat
			c := a.Cards[0]
			slash := g.effectiveCard(user, c)
			if !isSlashKind(slash.Kind) {
				slash.Kind = "slash"
			}
			if !g.removeCard(user, c) {
				g.jieHillTiaoxinCheck(owner)
				return
			}
			g.Players[user].mark("used:slash", g.TurnNumber+1)
			g.recordCombat(combatEvent{Source: user, Target: owner, Card: "slash", Suit: g.effectiveSuit(user, c), Rank: c.rank(),
				Against: "tiaoxin_jie", Response: true}, c)
			g.discardPublic(c)
			// 这张杀结算完后回到挑衅：没造成伤害就弃置目标的牌。
			check := promptSpec{Key: "tiaoxin_jie-check", Name: "挑衅", Seat: owner, Source: owner, Aim: owner, Automatic: true}
			g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-prompt", SkillPrompt: &check})
			g.onCardLost(user, c)
			g.startAttack(user, owner, &slash)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			answer.Option = "不使用"
			if g.sameTeam(spec.Seat, spec.Aim) || len(g.Players[spec.Seat].Hand) < 3 {
				return answer, true
			}
			pool := slices.DeleteFunc(slices.Clone(g.Players[spec.Seat].handAndGear()), func(c card) bool {
				return !slices.Contains(spec.AllowedCards, c.ID)
			})
			if cards := jieHillCheapest(pool, 1); len(cards) > 0 {
				answer.Option, answer.Cards = "使用杀", cards
			}
			return answer, true
		},
	})
	registerPrompt("tiaoxin_jie-check", promptHandler{
		Resolve: func(g *room, a promptAnswer) { g.jieHillTiaoxinCheck(a.Seat) },
	})
	registerPrompt("tiaoxin_jie-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			g.jieHillTakeCard(a.Seat, a.Aim, a.Option, "tiaoxin_jie", "挑衅", false)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return jieHillPickAnswer(g, spec, false), true },
	})
	registerPrompt("zhiji_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			if !g.alive(a.Seat) || len(p.Hand) != 0 || slices.Contains(p.AcquiredSkills, "guanxing") {
				return
			}
			g.announceSkill(a.Seat, "zhiji_jie")
			if a.Option == "回复1点体力" {
				g.heal(a.Seat, 1)
			} else {
				g.draw(a.Seat, 2)
			}
			p.MaxHP--
			p.HP = min(p.HP, p.MaxHP)
			p.AcquiredSkills = append(p.AcquiredSkills, "guanxing")
			g.record(fmt.Sprintf("%s 发动觉醒技「志继」，减少 1 点体力上限并获得「观星」", p.Name))
			g.checkDeath(-1, a.Seat)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			p := &g.Players[spec.Seat]
			answer.Option = "摸两张牌"
			if p.HP < p.MaxHP && (p.HP <= 2 || p.MaxHP-p.HP >= 2) {
				answer.Option = "回复1点体力"
			}
			return answer, true
		},
	})
}

/* ---------- 界徐晃 · 断粮、截辎 ---------- */

func init() {
	// 本回合未造成过伤害时，使用【兵粮寸断】无距离限制（含真正的兵粮寸断牌）。
	packOnCardNoRange(func(g *room, seat int, c card) bool {
		return c.Kind == "supply_shortage" && g.hasSkill(seat, "duanliang_jie") && !g.Players[seat].DealtDamage
	})
	registerPackSkill("duanliang_jie", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "duanliang_jie") || p.QiaoshuoLost {
				return nil
			}
			var costs, targets []int
			for _, c := range p.handAndGear() {
				if !g.isBlack(seat, c) || !isBasic(c.Kind) && !isEquipKind(c.Kind) {
					continue
				}
				eligible := g.livingTargets(func(other int) bool { return g.jieHillDuanliangCanTarget(seat, other, c) })
				if len(eligible) > 0 {
					costs = append(costs, c.ID)
					for _, other := range eligible {
						if !slices.Contains(targets, other) {
							targets = append(targets, other)
						}
					}
				}
			}
			if len(costs) == 0 || len(targets) == 0 {
				return nil
			}
			a := actionFor("duanliang_jie", "supply_shortage", 1, "eligible")
			a.Equipment, a.AllowedCards, a.EligibleTargets = true, costs, targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			target := targets[0]
			c := selected[0]
			if !g.jieHillDuanliangCanTarget(seat, target, c) {
				return promptError("该目标不能成为兵粮寸断的目标")
			}
			if !g.removeCard(seat, c) {
				return promptError("用于转化的牌已不在你的牌区")
			}
			g.onCardLost(seat, c)
			g.recordCombat(combatEvent{Source: seat, Target: target, Card: "supply_shortage", Suit: c.suit(), Rank: c.rank(), Skill: "duanliang_jie"}, c)
			g.placeDelayed(target, c, "supply_shortage")
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) || !g.jieHillDuanliangCanTarget(t.seat, m.Target, selected[0]) {
				return 0, false
			}
			score := 4.5 - 0.45*float64(aiCardValue(selected[0]))
			return score, score > 0
		},
	})
	packOn("draw-end", "jiezhi_jie", func(g *room, seat int) []promptSpec {
		var specs []promptSpec
		// 有「辎」的角色于其摸牌阶段结束时移除「辎」，然后执行一个额外的摸牌阶段。
		if p := &g.Players[seat]; g.alive(seat) && p.Counters[jieHillZi] > 0 && g.DrawCount > 0 {
			delete(p.Counters, jieHillZi)
			count := 2
			if g.hasSkill(seat, "yingzi") {
				count++
			}
			if g.hasSkill(seat, "yongsi") {
				count += g.kingdomCount()
			}
			count += g.packDrawBonus(seat)
			g.announceSkill(seat, "jiezhi_jie")
			g.record(fmt.Sprintf("%s 移除「辎」，执行一个额外的摸牌阶段，摸 %d 张牌", p.Name, count))
			g.draw(seat, count)
		}
		// 摸牌阶段被跳过：DrawCount 在跳过时归零，正常的摸牌阶段不会是 0。
		if g.DrawCount != 0 {
			return specs
		}
		for _, holder := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "jiezhi_jie") }) {
			specs = append(specs, promptSpec{Key: "jiezhi_jie", Name: "截辎", Seat: holder, Source: holder, Aim: seat, Skip: true,
				Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1,
				Text: fmt.Sprintf("%s 跳过了摸牌阶段，是否发动「截辎」选择一名角色？", g.Players[seat].Name)})
		}
		return specs
	})
	registerPrompt("jiezhi_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Targets[0]) {
				return
			}
			target := a.Targets[0]
			p := &g.Players[target]
			g.announceSkill(a.Seat, "jiezhi_jie")
			if slices.Contains(g.jieHillFewestHand(-1, false), target) && p.Counters[jieHillZi] == 0 {
				p.mark(jieHillZi, 1)
				g.record(fmt.Sprintf("%s 发动「截辎」，%s 获得「辎」标记", g.Players[a.Seat].Name, p.Name))
			} else {
				g.draw(target, 1)
				g.record(fmt.Sprintf("%s 发动「截辎」，%s 摸一张牌", g.Players[a.Seat].Name, p.Name))
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			best, fewest := -1, seatLimit+1
			for _, target := range spec.Eligible {
				// 把「辎」留给自己或队友，优先手牌最少者；不资敌。
				if !g.alive(target) || !g.sameTeam(spec.Seat, target) || len(g.Players[target].Hand) >= fewest {
					continue
				}
				best, fewest = target, len(g.Players[target].Hand)
			}
			if best >= 0 {
				answer.Targets = []int{best}
			} else {
				answer.Declined = true
			}
			return answer, true
		},
	})
}

// jieHillDuanliangCanTarget 按转化材料与目标校验兵粮寸断。
func (g *room) jieHillDuanliangCanTarget(seat, target int, cost card) bool {
	p := &g.Players[seat]
	if horse := p.HorseMinus; horse != nil && horse.ID == cost.ID {
		// 坐骑用作转化材料时，不能再用它缩短本次距离。
		p.HorseMinus = nil
		defer func() { p.HorseMinus = horse }()
	}
	played := cost
	played.Kind = "supply_shortage"
	actual, err := g.cardTarget(seat, played, target)
	return err == nil && actual == target
}

/* ---------- 界孟获 · 再起（祸首沿用旧实现） ---------- */

func (g *room) jieHillZaiqiSpec(seat, left int) promptSpec {
	return promptSpec{Key: "zaiqi_jie", Name: "再起", Seat: seat, Source: seat, Aim: seat, Amount: left, Skip: true,
		Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1,
		Text: fmt.Sprintf("可令一名角色选择：摸一张牌，或令你回复1点体力（还可发动 %d 次）", left)}
}

// jieHillZaiqiChoice 令 target 在摸牌与回复体力之间选择，然后继续剩余的次数。
func (g *room) jieHillZaiqiChoice(owner, target int) {
	p := &g.Players[owner]
	opts := []string{"摸一张牌"}
	if g.alive(owner) && p.HP < p.MaxHP {
		opts = append(opts, "令你回复1点体力")
	}
	if len(opts) > 1 && g.alive(target) {
		g.askPrompt(promptSpec{Key: "zaiqi_jie-choice", Name: "再起", Seat: target, Source: owner, Aim: owner, Options: opts,
			Text: "选择一项：摸一张牌，或令孟获回复 1 点体力"})
		return
	}
	if g.alive(target) {
		g.announceSkill(owner, "zaiqi_jie")
		g.draw(target, 1)
		g.record(fmt.Sprintf("「再起」令 %s 摸一张牌", g.Players[target].Name))
	}
	g.jieHillZaiqiNext(owner)
}

func (g *room) jieHillZaiqiNext(owner int) {
	p := &g.Players[owner]
	left := max(0, p.Counters[jieHillZaiqiLeft]-1)
	p.mark(jieHillZaiqiLeft, left)
	if left > 0 && g.alive(owner) && g.hasSkill(owner, "zaiqi_jie") {
		g.askPrompt(g.jieHillZaiqiSpec(owner, left))
	}
}

func init() {
	packOn("end", "zaiqi_jie", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.alive(seat) || !g.hasSkill(seat, "zaiqi_jie") || p.Counters[jieHillZaiqiRed] <= 0 {
			return nil
		}
		left := p.Counters[jieHillZaiqiRed]
		delete(p.Counters, jieHillZaiqiRed)
		p.mark(jieHillZaiqiLeft, left)
		return []promptSpec{g.jieHillZaiqiSpec(seat, left)}
	})
	registerPrompt("zaiqi_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Seat) {
				g.Players[a.Seat].mark(jieHillZaiqiLeft, 0)
				return
			}
			g.jieHillZaiqiChoice(a.Seat, a.Targets[0])
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			answer.Targets = []int{spec.Seat}
			return answer, true
		},
	})
	registerPrompt("zaiqi_jie-choice", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Option == "令你回复1点体力" && g.alive(a.Aim) {
				g.announceSkill(a.Aim, "zaiqi_jie")
				g.heal(a.Aim, 1)
				g.record(fmt.Sprintf("「再起」令 %s 回复 1 点体力", g.Players[a.Aim].Name))
			} else if g.alive(a.Seat) {
				g.announceSkill(a.Aim, "zaiqi_jie")
				g.draw(a.Seat, 1)
				g.record(fmt.Sprintf("「再起」令 %s 摸一张牌", g.Players[a.Seat].Name))
			}
			g.jieHillZaiqiNext(a.Aim)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			answer.Option = "摸一张牌"
			// 队友或孟获自己来选：孟获缺血时优先回复。
			if g.sameTeam(spec.Seat, spec.Aim) && g.Players[spec.Aim].HP <= 2 {
				answer.Option = "令你回复1点体力"
			}
			return answer, true
		},
	})
}

/* ---------- 界董卓 · 崩坏、酒池（肉林、暴虐沿用旧实现） ---------- */

func init() {
	packOn("end", "benghuai_jie", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.alive(seat) || !g.hasSkill(seat, "benghuai_jie") || p.Counters[jieHillJiuchiOff] == g.TurnNumber+1 ||
			!g.hasOtherSeat(seat, func(other int) bool { return g.Players[other].HP < p.HP }) {
			return nil
		}
		return []promptSpec{{Key: "benghuai_jie", Name: "崩坏", Seat: seat, Source: seat, Aim: seat,
			Options: []string{"失去1点体力", "减少1点体力上限"}, Text: "你不是体力值最小的角色，须选择一项"}}
	})
	registerPrompt("benghuai_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			if !g.alive(a.Seat) {
				return
			}
			g.announceSkill(a.Seat, "benghuai_jie")
			if a.Option == "减少1点体力上限" {
				p.MaxHP--
				p.HP = min(p.HP, p.MaxHP)
				g.record(fmt.Sprintf("%s 发动「崩坏」，减少 1 点体力上限", p.Name))
				g.checkDeath(-1, a.Seat)
				return
			}
			g.record(fmt.Sprintf("%s 发动「崩坏」，失去 1 点体力", p.Name))
			g.loseHP(a.Seat, 1)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			p := &g.Players[spec.Seat]
			answer := promptAnswer{}.base(spec)
			answer.Option = "失去1点体力"
			if p.HP < p.MaxHP {
				answer.Option = "减少1点体力上限"
			}
			return answer, true
		},
	})
	packOnWine(true, func(g *room, seat int) (bool, string) { return g.hasSkill(seat, "jiuchi_jie"), "" })
	// 濒死时也可以把黑桃手牌当【酒】自救。
	packOnPlayableAs(true, func(g *room, seat int, c card) string {
		if !g.Pending || g.PendingKind != "dying" || g.PendingAim != seat || !g.hasSkill(seat, "jiuchi_jie") ||
			g.effectiveSuit(seat, c) != spade || !slices.ContainsFunc(g.Players[seat].Hand, func(h card) bool { return h.ID == c.ID }) {
			return ""
		}
		return "analeptic"
	})
	packOnCanSave(func(g *room, seat, dying int) bool {
		return seat == dying && g.hasSkill(seat, "jiuchi_jie") && g.jieHillSpadeHand(seat) > 0
	})
	// 酒杀造成伤害后，本回合崩坏失效。
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Card != nil && step.SlashDrunk && g.alive(step.Source) && g.hasSkill(step.Source, "jiuchi_jie") {
			g.Players[step.Source].mark(jieHillJiuchiOff, g.TurnNumber+1)
			g.record(g.Players[step.Source].Name + " 的酒杀造成伤害，本回合「崩坏」失效")
		}
		return nil
	})
	registerPackSkill("jiuchi_jie", packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "jiuchi_jie") || g.wineBlockReason(seat) != "" {
				return nil
			}
			ids := skillCardIDs(g.Players[seat].Hand, func(c card) bool { return g.effectiveSuit(seat, c) == spade })
			if len(ids) == 0 {
				return nil
			}
			a := actionFor("jiuchi_jie", "analeptic", 1, "")
			a.Name, a.AllowedCards = "酒池·当酒使用", ids
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			converted := selected[0]
			converted.OriginalKind, converted.Kind, converted.ConvertedBy = converted.Kind, "analeptic", "jiuchi_jie"
			action.Target, action.Targets = seat, nil
			return g.playEffectiveCard(seat, action, converted, selected)
		},
		Keep: true,
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			best := 0.0
			for _, foe := range g.enemies(t.seat) {
				for _, c := range g.Players[t.seat].Hand {
					if c.ID == selected[0].ID || !isSlashKind(c.Kind) || !g.canPlay(t.seat, c) {
						continue
					}
					if resolved, err := g.cardTarget(t.seat, c, foe); err == nil && resolved == foe {
						best = max(best, t.slashValue(&c, foe, 2))
					}
				}
			}
			score := best - 0.45*float64(aiCardValue(selected[0]))
			return score, score > 0
		},
	})
}

// jieHillSpadeHand 数出手里的黑桃牌。
func (g *room) jieHillSpadeHand(seat int) int {
	return len(skillCardIDs(g.Players[seat].Hand, func(c card) bool { return g.effectiveSuit(seat, c) == spade }))
}

/* ---------- 界祝融 · 烈刃、长标（巨象沿用旧实现） ---------- */

func init() {
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		source, target := step.Source, step.Target
		if step.Card == nil || source == target || !g.alive(source) || !g.alive(target) || !g.hasSkill(source, "lieren_jie") ||
			len(g.Players[source].Hand) == 0 || len(g.Players[target].Hand) == 0 || g.areaCardCount(target) == 0 {
			return nil
		}
		return []promptSpec{{Key: "lieren_jie", Name: "烈刃", Seat: source, Source: source, Aim: target, Skip: true,
			Text: fmt.Sprintf("是否与 %s 拼点？若你赢，获得其一张牌", g.Players[target].Name)}}
	})
	registerPrompt("lieren_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && g.alive(a.Seat) && g.alive(a.Aim) {
				g.startPindian("lieren_jie", a.Seat, a.Aim)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			hand := g.Players[spec.Seat].Hand
			return promptAnswer{Declined: len(hand) < 2 || !slices.ContainsFunc(hand, func(c card) bool { return cardRank(c) >= 9 })}.base(spec), true
		},
	})
	registerPindian("lieren_jie", func(g *room, source, target int, ca, cb card, win bool) {
		if !win || !g.alive(source) || !g.alive(target) {
			return
		}
		g.record(fmt.Sprintf("「烈刃」：%s 拼点获胜", g.Players[source].Name))
		g.jieHillTakeFrom(source, target, "lieren_jie-take", "烈刃", "获得其一张牌", true)
	})
	registerPrompt("lieren_jie-take", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			g.jieHillTakeCard(a.Seat, a.Aim, a.Option, "lieren_jie", "烈刃", true)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return jieHillPickAnswer(g, spec, true), true },
	})

	// 长标：无距离限制；此杀造成伤害后记下所用牌数，出牌阶段结束时等量摸牌。
	packOnCardNoRange(func(g *room, seat int, c card) bool {
		return c.ConvertedBy == "changbiao_jie" && g.hasSkill(seat, "changbiao_jie")
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Card == nil || step.Card.ConvertedBy != "changbiao_jie" || step.Card.Material == nil || !g.alive(step.Source) ||
			!g.hasSkill(step.Source, "changbiao_jie") {
			return nil
		}
		g.Players[step.Source].mark(jieHillChangbiaoDraw, len(*step.Card.Material))
		return nil
	})
	packOnPlayEnd(func(g *room, seat int) {
		p := &g.Players[seat]
		n := p.Counters[jieHillChangbiaoDraw]
		delete(p.Counters, jieHillChangbiaoDraw)
		if n > 0 && g.alive(seat) && g.Phase == playing {
			g.announceSkill(seat, "changbiao_jie")
			g.record(fmt.Sprintf("「长标」的【杀】造成过伤害，%s 摸 %d 张牌", p.Name, n))
			g.draw(seat, n)
		}
	})
	registerPackSkill("changbiao_jie", packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "changbiao_jie") || slices.Contains(p.UsedSkills, "changbiao_jie") || !g.canStrike(seat) || len(p.Hand) == 0 {
				return nil
			}
			a := actionFor("changbiao_jie", "slash", 0, "eligible")
			a.Name, a.Min, a.Max = "长标·任意张手牌当杀", 1, len(p.Hand)
			a.EligibleTargets = g.livingTargets(func(other int) bool {
				resolved, err := g.cardTarget(seat, card{Kind: "slash", ConvertedBy: "changbiao_jie"}, other)
				return err == nil && resolved == other
			})
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			delete(p.Counters, jieHillChangbiaoDraw)
			c := card{Kind: "slash", ConvertedBy: "changbiao_jie", Material: &selected}
			color := g.colorOf(seat, selected[0])
			for _, material := range selected[1:] {
				if g.colorOf(seat, material) != color {
					color = ""
					break
				}
			}
			if color != "" {
				c.Suit = color
			}
			action.Target, action.Targets = targets[0], nil
			return g.playEffectiveCard(seat, action, c, selected)
		},
		Keep: true,
		Cards: func(g *room, seat int, info skillAction) []int {
			p := &g.Players[seat]
			var ids []int
			for _, c := range jieHillCheapest(p.Hand, len(p.Hand)) {
				if isSlashKind(c.Kind) && g.canPlay(seat, c) {
					continue
				}
				if ids = append(ids, c.ID); len(ids) == 3 {
					break
				}
			}
			return ids
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) || aiCardValue(selected[0]) >= 7 && len(g.Players[t.seat].Hand) <= 2 {
				return 0, false
			}
			cost := 0.0
			for _, c := range selected {
				cost += 0.35 * float64(aiCardValue(c))
			}
			score := t.slashValue(nil, m.Target, 1) - cost + (1-t.responseChance(m.Target, "jink", 1))*0.8*float64(len(selected))
			return score, score > 0
		},
	})
}

/* ---------- 界颜良文丑 · 双雄 ---------- */

func init() {
	packOn("draw-end", "shuangxiong_jie", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.alive(seat) || !g.hasSkill(seat, "shuangxiong_jie") || len(p.Hand)+len(p.equipment()) == 0 {
			return nil
		}
		return []promptSpec{{Key: "shuangxiong_jie", Name: "双雄", Seat: seat, Source: seat, Aim: seat, Equipment: true,
			MinCards: 1, MaxCards: 1, Skip: true, Text: "是否弃置一张牌？本回合你可以将与之颜色不同的牌当【决斗】使用"}}
	})
	registerPrompt("shuangxiong_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !g.alive(a.Seat) {
				return
			}
			p := &g.Players[a.Seat]
			color := "black"
			if g.isRed(a.Seat, a.Cards[0]) {
				color = "red"
			}
			g.announceSkill(a.Seat, "shuangxiong_jie")
			g.takeSkillCards(a.Seat, a.Cards)
			p.mark(jieHillShuangColor, 1)
			if color == "black" {
				p.mark(jieHillShuangColor, 2)
			}
			g.record(fmt.Sprintf("%s 发动「双雄」弃置一张%s色牌，本回合可将另一颜色的牌当【决斗】使用", p.Name,
				map[string]string{"red": "红", "black": "黑"}[color]))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			p := &g.Players[spec.Seat]
			for _, c := range jieHillCheapest(p.handAndGear(), len(p.handAndGear())) {
				if aiCardValue(c) >= 7 {
					continue
				}
				color := "black"
				if g.isRed(spec.Seat, c) {
					color = "red"
				}
				for _, other := range p.Hand {
					if other.ID != c.ID && g.colorOf(spec.Seat, other) != color {
						answer.Cards = []card{c}
						return answer, true
					}
				}
			}
			answer.Declined = true
			return answer, true
		},
	})
	// 结束阶段获得本回合对自己造成过伤害的牌。
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if !g.alive(step.Target) || !g.hasSkill(step.Target, "shuangxiong_jie") {
			return nil
		}
		p := &g.Players[step.Target]
		cards := jieHillMaterials(step.Card)
		if len(cards) == 0 {
			cards = jieHillMaterials(step.DamageCard)
		}
		for _, c := range cards {
			p.mark(fmt.Sprintf("%s%d", jieHillDmgPrefix, p.Counters[jieHillDmgPrefix+"count"]), c.ID)
			p.mark(jieHillDmgPrefix+"count", p.Counters[jieHillDmgPrefix+"count"]+1)
		}
		return nil
	})
	packOn("end", "shuangxiong_jie-gain", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.alive(seat) || !g.hasSkill(seat, "shuangxiong_jie") || g.Phase != playing {
			return nil
		}
		var gained []card
		for i := p.Counters[jieHillDmgPrefix+"count"]; i > 0; i-- {
			if c, ok := g.jieHillDiscardCard(p.Counters[fmt.Sprintf("%s%d", jieHillDmgPrefix, i-1)]); ok && g.removeDiscard(c) {
				gained = append(gained, c)
			}
		}
		for key := range p.Counters {
			if strings.HasPrefix(key, jieHillDmgPrefix) {
				delete(p.Counters, key)
			}
		}
		if len(gained) == 0 {
			return nil
		}
		g.announceSkill(seat, "shuangxiong_jie")
		g.receiveCards(seat, gained...)
		g.record(fmt.Sprintf("%s 发动「双雄」，获得本回合对自己造成过伤害的 %d 张牌", p.Name, len(gained)))
		return nil
	})
	registerPackSkill("shuangxiong_jie", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			color := p.Counters[jieHillShuangColor]
			if !g.hasSkill(seat, "shuangxiong_jie") || color == 0 || p.QiaoshuoLost {
				return nil
			}
			var ids, targets []int
			for _, c := range p.Hand {
				if g.isRed(seat, c) == (color == 1) {
					continue
				}
				probe := c
				probe.Kind = "duel"
				eligible := g.livingTargets(func(other int) bool {
					resolved, err := g.cardTarget(seat, probe, other)
					return err == nil && resolved == other
				})
				if len(eligible) > 0 {
					ids = append(ids, c.ID)
					for _, other := range eligible {
						if !slices.Contains(targets, other) {
							targets = append(targets, other)
						}
					}
				}
			}
			if len(ids) == 0 {
				return nil
			}
			a := actionFor("shuangxiong_jie", "play", 1, "eligible")
			a.Name, a.AllowedCards = "双雄·当决斗使用", ids
			a.EligibleTargets = targets
			return []skillAction{a}
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			color := g.Players[seat].Counters[jieHillShuangColor]
			return len(selected) == 1 && g.isRed(seat, selected[0]) != (color == 1)
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			converted := selected[0]
			converted.OriginalKind, converted.Kind, converted.ConvertedBy = converted.Kind, "duel", "shuangxiong_jie"
			if resolved, err := g.cardTarget(seat, converted, targets[0]); err != nil || resolved != targets[0] {
				return promptError("所选角色不能成为这张决斗的目标")
			}
			action.Target, action.Targets = targets[0], nil
			return g.playEffectiveCard(seat, action, converted, selected)
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			probe := selected[0]
			probe.Kind = "duel"
			resolved, err := g.cardTarget(t.seat, probe, m.Target)
			if err != nil || resolved != m.Target || g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			block := t.responseChance(m.Target, "slash", 1)
			if len(g.Players[m.Target].Hand) > 0 && block >= 0.45 {
				return 0, false
			}
			score := t.attackValue(m.Target, 1)*(1-block) - 0.45*float64(aiCardValue(selected[0]))
			return score, score > 0
		},
	})
}

// jieHillMaterials 展开一张造成伤害的牌（转化牌含全部实体牌）。
func jieHillMaterials(c *card) []card {
	if c == nil {
		return nil
	}
	if c.Material != nil {
		return slices.Clone(*c.Material)
	}
	if c.ID <= 0 {
		return nil
	}
	return []card{c.physical()}
}

// jieHillDiscardCard 按 ID 取出弃牌堆里的那张牌。
func (g *room) jieHillDiscardCard(id int) (card, bool) {
	if id <= 0 {
		return card{}, false
	}
	if index := slices.IndexFunc(g.Discard, func(c card) bool { return c.ID == id }); index >= 0 {
		return g.Discard[index], true
	}
	return card{}, false
}

/* ---------- 界张昭张纮 · 直谏、固政 ---------- */

func init() {
	packOnDiscard(func(g *room, seat int, cards []card) {
		if len(cards) < 2 {
			return
		}
		for _, holder := range g.livingTargets(func(i int) bool {
			return i != seat && g.hasSkill(i, "guzheng_jie") && g.Players[i].Counters[jieHillGuzhengPhase] != g.PhaseNumber
		}) {
			g.queuePrompt(promptSpec{Key: "guzheng_jie", Name: "固政", Seat: holder, Source: holder, Aim: seat, Pool: slices.Clone(cards), Skip: true,
				Text: fmt.Sprintf("%s 因弃置置入弃牌堆 %d 张牌，是否发动「固政」？", g.Players[seat].Name, len(cards))})
		}
	})
	registerPrompt("guzheng_jie", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			if !a.Declined && g.Players[spec.Seat].Counters[jieHillGuzhengPhase] == g.PhaseNumber {
				return promptError("本阶段已发动过固政")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) || p.Counters[jieHillGuzhengPhase] == g.PhaseNumber {
				return
			}
			p.mark(jieHillGuzhengPhase, g.PhaseNumber)
			g.announceSkill(a.Seat, "guzheng_jie")
			pool := g.jieHillInDiscard(a.Pool)
			if len(pool) == 0 {
				return
			}
			if len(pool) == 1 {
				g.jieHillGuzhengGive(a.Seat, a.Aim, pool[0])
				return
			}
			g.askPrompt(promptSpec{Key: "guzheng_jie-give", Name: "固政", Seat: a.Seat, Source: a.Seat, Aim: a.Aim, Pool: pool,
				MinCards: 1, MaxCards: 1, Text: "选择其中一张牌令 " + g.Players[a.Aim].Name + " 获得"})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			if g.sameTeam(spec.Seat, spec.Aim) {
				// 队友弃掉的桃、闪等值得还回去。
				answer.Declined = !slices.ContainsFunc(spec.Pool, func(c card) bool { return aiCardValue(c) >= 7 })
			}
			return answer, true
		},
	})
	registerPrompt("guzheng_jie-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != 1 || !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			g.jieHillGuzhengGive(a.Seat, a.Aim, a.Cards[0])
			g.jieHillGuzhengRest(a.Seat, a.Pool)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			// 还给对手最差的牌，还给队友最好的牌。
			pool := jieHillCheapest(spec.Pool, len(spec.Pool))
			answer.Cards = pool[:1]
			if g.sameTeam(spec.Seat, spec.Aim) {
				answer.Cards = pool[len(pool)-1:]
			}
			return answer, true
		},
	})
	registerPrompt("guzheng_jie-take", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			var gained []card
			for _, c := range a.Cards {
				if g.removeDiscard(c) {
					gained = append(gained, c)
				}
			}
			if len(gained) > 0 {
				g.receiveCards(a.Seat, gained...)
				g.record(fmt.Sprintf("%s 发动「固政」，获得其余 %d 张牌", g.Players[a.Seat].Name, len(gained)))
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			var cards []card
			for _, c := range spec.Pool {
				if aiCardValue(c) >= 5 {
					cards = append(cards, c)
				}
			}
			if len(cards) == 0 {
				answer.Declined = true
			}
			answer.Cards = cards
			return answer, true
		},
	})
	registerPackSkill("zhijian_jie", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "zhijian_jie") || !g.hasOtherSeat(seat, func(int) bool { return true }) {
				return nil
			}
			costs := skillCardIDs(p.Hand, func(c card) bool { return isEquipKind(c.Kind) })
			if len(costs) == 0 {
				return nil
			}
			a := actionFor("zhijian_jie", "", 1, "eligible")
			a.Name = "直谏·置入其装备区"
			a.AllowedCards, a.EligibleTargets = costs, g.livingTargets(func(other int) bool { return other != seat })
			return []skillAction{a}
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			return len(selected) == 1 && isEquipKind(selected[0].Kind)
		},
		Cards: func(g *room, seat int, info skillAction) []int {
			for _, c := range jieHillCheapest(g.Players[seat].Hand, len(g.Players[seat].Hand)) {
				if isEquipKind(c.Kind) {
					return []int{c.ID}
				}
			}
			return nil
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			target := targets[0]
			c := selected[0]
			g.removeCard(seat, c)
			g.onCardLost(seat, c)
			g.equipCard(target, c)
			g.recordCombat(combatEvent{Type: "give", Source: seat, Target: target, Card: c.Kind, Skill: "zhijian_jie", Count: 1}, c)
			g.record(fmt.Sprintf("「直谏」：%s 将「%s」置于 %s 的装备区", g.Players[seat].Name, cardByID(c.Kind).Name, g.Players[target].Name))
			g.draw(seat, 1)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if !g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			score := 4.0 - 0.225*float64(aiCardValue(selected[0]))
			if !g.Players[m.Target].hasEquip(selected[0].Kind) {
				score += 2
			}
			return score, score > 1
		},
	})
}

// jieHillInDiscard 筛出仍在弃牌堆里的牌。
func (g *room) jieHillInDiscard(cards []card) []card {
	var pool []card
	for _, c := range cards {
		if _, ok := g.jieHillDiscardCard(c.ID); ok {
			pool = append(pool, c)
		}
	}
	return pool
}

// jieHillGuzhengGive 把一张弃牌交给弃置者，然后询问是否获得剩余牌。
func (g *room) jieHillGuzhengGive(holder, discarder int, c card) {
	if !g.removeDiscard(c) {
		return
	}
	g.receiveCards(discarder, c)
	g.recordCombat(combatEvent{Type: "give", Source: holder, Target: discarder, Card: c.Kind, Skill: "guzheng_jie", Count: 1})
	g.record(fmt.Sprintf("「固政」：%s 获得 %s 弃置的「%s」", g.Players[discarder].Name, g.Players[holder].Name, cardByID(c.Kind).Name))
}

func (g *room) jieHillGuzhengRest(holder int, pool []card) {
	var rest []card
	for _, c := range pool {
		if _, ok := g.jieHillDiscardCard(c.ID); ok {
			rest = append(rest, c)
		}
	}
	if len(rest) == 0 || !g.alive(holder) {
		return
	}
	g.askPrompt(promptSpec{Key: "guzheng_jie-take", Name: "固政", Seat: holder, Source: holder, Aim: holder, Pool: rest,
		MinCards: 1, MaxCards: len(rest), Skip: true, Text: "是否获得剩余的弃牌？"})
}

/* ---------- 界荀彧 · 节命（驱虎沿用旧实现） ---------- */

// jieHillJieming 令 target 摸 X 张牌，然后把不用的手牌弃掉，将手牌数收至 X（X 为其体力上限且至多为 5）。
func (g *room) jieHillJieming(target int) {
	x := min(5, g.Players[target].MaxHP)
	if x <= 0 {
		return
	}
	g.draw(target, x)
	if excess := len(g.Players[target].Hand) - x; excess > 0 {
		g.askPrompt(promptSpec{Key: "jieming_jie-discard", Name: "节命", Seat: target, Source: target, Aim: target, Amount: x,
			MinCards: excess, MaxCards: excess, Text: fmt.Sprintf("「节命」：请选择 %d 张手牌弃置，将手牌弃至 %d 张", excess, x)})
	}
}

func init() {
	// 节命：每受到 1 点伤害后询问一次。
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Damage <= 0 || !g.alive(step.Target) || !g.hasSkill(step.Target, "jieming_jie") {
			return nil
		}
		specs := make([]promptSpec, 0, step.Damage)
		for range step.Damage {
			specs = append(specs, promptSpec{Key: "jieming_jie", Name: "节命", Seat: step.Target, Source: step.Source, Aim: step.Target, Skip: true,
				Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1,
				Text: "可令一名角色摸 X 张牌，然后将手牌弃至 X 张（X 为其体力上限且至多为 5）"})
		}
		return specs
	})
	// 节命：死亡时同样可以发动；阵亡清理等这次询问答完再继续。
	packOnDeath(func(g *room, killer, target int) bool {
		if !g.hasSkill(target, "jieming_jie") || !g.hasOtherSeat(target, func(int) bool { return true }) {
			return false
		}
		g.PendingQueue = append([]pendingState{{Kind: "finish-death", Source: killer, Target: target}}, g.PendingQueue...)
		g.askPrompt(promptSpec{Key: "jieming_jie", Name: "节命", Seat: target, Source: target, Aim: target, AllowDead: true, Skip: true,
			Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1,
			Text: "你死亡时，可令一名角色摸 X 张牌，然后将手牌弃至 X 张（X 为其体力上限且至多为 5）"})
		return true
	})
	registerPrompt("jieming_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Targets[0]) {
				return
			}
			g.announceSkill(a.Seat, "jieming_jie")
			g.record(fmt.Sprintf("%s 发动「节命」，令 %s 摸牌并将手牌弃至其体力上限", g.Players[a.Seat].Name, g.Players[a.Targets[0]].Name))
			g.jieHillJieming(a.Targets[0])
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			best, bestGain := -1, 0.0
			for _, target := range spec.Eligible {
				if !g.alive(target) {
					continue
				}
				p := &g.Players[target]
				// 摸牌后要弃至体力上限：手牌不足上限才有收益，队友受益、敌人不选。
				x := min(5, p.MaxHP)
				gain := 1.5*float64(max(0, x-len(p.Hand))) - 0.6*float64(max(0, len(p.Hand)-x))
				if !g.sameTeam(spec.Seat, target) {
					gain = -gain
				}
				if gain > bestGain {
					best, bestGain = target, gain
				}
			}
			if best >= 0 {
				answer.Targets = []int{best}
			} else {
				answer.Declined = true
			}
			return answer, true
		},
	})
	registerPrompt("jieming_jie-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) > 0 {
				g.takeSkillCards(a.Seat, a.Cards)
			}
		},
	})
}

/* ---------- 界典韦 · 强袭、狞恶 ---------- */

func init() {
	registerPackSkill("qiangxi_jie", packSkill{
		Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "qiangxi_jie") || jieHillUses(p, "qiangxi_jie") >= 2 {
				return nil
			}
			targets := g.livingTargets(func(other int) bool {
				return other != seat && p.Counters[jieHillQiangxiPrefix+strconv.Itoa(other)] == 0
			})
			if len(targets) == 0 {
				return nil
			}
			damage := actionFor("qiangxi_jie", "hp", 0, "eligible")
			damage.Name, damage.EligibleTargets = "强袭·受到1点伤害", targets
			actions := []skillAction{damage}
			weapons := skillCardIDs(p.handAndGear(), func(c card) bool { return cardByID(c.Kind).Type == typeWeapon })
			if len(weapons) > 0 {
				discard := actionFor("qiangxi_jie", "weapon", 1, "eligible")
				discard.Name, discard.Equipment, discard.AllowedCards = "强袭·弃置一张武器牌", true, weapons
				discard.EligibleTargets = targets
				actions = append(actions, discard)
			}
			return actions
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			return info.Choice != "weapon" || len(selected) == 1 && cardByID(selected[0].Kind).Type == typeWeapon
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			target := targets[0]
			p := &g.Players[seat]
			jieHillMarkUse(p, "qiangxi_jie")
			p.mark(jieHillQiangxiPrefix+strconv.Itoa(target), 1)
			if info.Choice == "weapon" {
				g.damage(seat, target, 1, "skill")
				return nil
			}
			// 先无来源地受到 1 点伤害；濒死或触发其他结算时，等它们结算完再对目标造成伤害。
			g.record(p.Name + " 发动「强袭」，受到 1 点伤害")
			g.damage(-1, seat, 1, "skill")
			if g.Phase != playing || !g.alive(seat) {
				return nil
			}
			if g.Pending || len(g.PendingQueue) > 0 {
				g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-damage", Source: seat, Target: target, Damage: 1})
				return nil
			}
			g.damage(seat, target, 1, "skill")
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			score := t.attackValue(m.Target, 1)
			if info.Choice == "hp" {
				if g.Players[t.seat].HP <= 2 {
					return 0, false
				}
				score -= t.damageValue(t.seat, 1) + 1
			} else {
				score -= 0.45 * float64(aiCardValue(selected[0]))
			}
			return score, score > 0
		},
	})
	// 狞恶：锁定技。每名角色每回合第二次受到伤害后，受伤的是典韦或伤害来源是典韦时，典韦摸一张牌并弃置其场上一张牌。
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		victim := &g.Players[step.Target]
		victim.mark(jieHillHurt, victim.Counters[jieHillHurt]+1)
		if victim.Counters[jieHillHurt] != 2 || !g.alive(step.Target) {
			return nil
		}
		var specs []promptSpec
		for owner := range g.seatCount() {
			if !g.alive(owner) || !g.hasSkill(owner, "ninge_jie") || owner != step.Target && owner != step.Source {
				continue
			}
			spec := promptSpec{Key: "ninge_jie", Name: "狞恶", Seat: owner, Source: step.Source, Aim: step.Target,
				Text: "锁定技：摸一张牌，然后弃置其场上一张牌"}
			for _, choice := range jieHillZoneCards(g, step.Target) {
				spec.Options = append(spec.Options, choice.label)
			}
			specs = append(specs, spec)
		}
		return specs
	})
	registerPrompt("ninge_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !g.alive(a.Seat) {
				return
			}
			g.announceSkill(a.Seat, "ninge_jie")
			g.draw(a.Seat, 1)
			g.record(fmt.Sprintf("%s 发动「狞恶」，摸一张牌", g.Players[a.Seat].Name))
			if a.Option != "" {
				g.jieHillTakeCard(a.Seat, a.Aim, a.Option, "ninge_jie", "狞恶", false)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			if spec.Seat != spec.Aim {
				return jieHillPickAnswer(g, spec, false), true
			}
			// 弃的是自己场上的牌：先弃判定区里的延时锦囊。
			answer := promptAnswer{}.base(spec)
			for _, choice := range jieHillZoneCards(g, spec.Aim) {
				if strings.HasPrefix(choice.label, "判定区·") {
					answer.Option = choice.label
					return answer, true
				}
			}
			return jieHillPickAnswer(g, spec, true), true
		},
	})
}

/* ---------- 界蔡文姬 · 悲歌（断肠沿用旧实现） ---------- */

// jieHillBeigeSettle 结算悲歌：按判定牌花色执行效果，再处理弃置牌与判定牌花色、点数相同的奖励。
// 调用时判定牌已从暂存区取出、不在任何区域；cost 是蔡文姬弃置的牌（已在弃牌堆，ID 为 0 表示没有弃牌）。
func (g *room) jieHillBeigeSettle(wenji, source, victim int, judged, cost card) {
	switch g.effectiveSuit(victim, judged) {
	case heart:
		if g.alive(victim) {
			g.heal(victim, 1)
			g.record(fmt.Sprintf("「悲歌」判定为红桃，%s 回复 1 点体力", g.Players[victim].Name))
		}
	case diamond:
		if g.alive(victim) {
			g.draw(victim, 2)
			g.record(fmt.Sprintf("「悲歌」判定为方片，%s 摸两张牌", g.Players[victim].Name))
		}
	case spade:
		if g.alive(source) {
			g.flip(source)
			g.record(fmt.Sprintf("「悲歌」判定为黑桃，%s 翻面", g.Players[source].Name))
		}
	}
	kept := false
	if cost.ID != 0 && g.alive(wenji) {
		if g.effectiveSuit(wenji, judged) == g.effectiveSuit(wenji, cost) {
			g.receiveCards(wenji, judged)
			kept = true
			g.record(fmt.Sprintf("「悲歌」弃置牌与判定牌花色相同，%s 获得判定牌", g.Players[wenji].Name))
		}
		if cardRank(judged) == cardRank(cost) && g.removeDiscard(cost) {
			g.receiveCards(wenji, cost)
			g.record(fmt.Sprintf("「悲歌」弃置牌与判定牌点数相同，%s 收回弃置的牌", g.Players[wenji].Name))
		}
	}
	if !kept {
		g.finishJudge(victim, judged)
	}
}

func init() {
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Card == nil || !g.alive(step.Target) || len(g.Deck)+len(g.Discard) == 0 {
			return nil
		}
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, "beige_jie") && len(g.Players[i].Hand)+len(g.Players[i].equipment()) > 0
		}) {
			specs = append(specs, promptSpec{Key: "beige_jie", Name: "悲歌", Seat: owner, Source: step.Source, Aim: step.Target, Skip: true,
				Text: fmt.Sprintf("%s 受到了【杀】的伤害，是否令其判定？", g.Players[step.Target].Name)})
		}
		return specs
	})
	registerPrompt("beige_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) || g.PendingCard != nil {
				return
			}
			judged, ok := g.judge(a.Aim, "none")
			if !ok {
				return
			}
			g.announceSkill(a.Seat, "beige_jie")
			g.record(fmt.Sprintf("%s 发动「悲歌」，令 %s 判定", g.Players[a.Seat].Name, g.Players[a.Aim].Name))
			// 之后的询问里判定牌先放在暂存区（PendingCard），结算时再决定去向。
			g.PendingCard = &judged
			g.askPrompt(promptSpec{Key: "beige_jie-discard", Name: "悲歌", Seat: a.Seat, Source: a.Source, Aim: a.Aim, CardID: judged.ID,
				Equipment: true, MinCards: 0, MaxCards: 1, Skip: true,
				Text: fmt.Sprintf("判定牌为%s%s。可弃置一张牌：与判定牌花色相同则获得判定牌，点数相同则获得弃置的牌",
					suitName(g.effectiveSuit(a.Aim, judged)), rankName(cardRank(judged)))})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			// 受伤的是队友，或出【杀】的是敌人（且受伤的不是队友）时才值得发动。
			worth := g.sameTeam(spec.Seat, spec.Aim) || spec.Source >= 0 && !g.sameTeam(spec.Seat, spec.Source) &&
				!g.sameTeam(spec.Seat, spec.Aim)
			return promptAnswer{Declined: !worth}.base(spec), true
		},
	})
	registerPrompt("beige_jie-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			held := g.PendingCard
			if held == nil {
				return
			}
			judged := *held
			cost := card{}
			if !a.Declined && len(a.Cards) == 1 && g.alive(a.Seat) {
				cost = a.Cards[0]
				g.takeSkillCards(a.Seat, []card{cost})
			}
			// 梅花：伤害来源弃置两张牌。弃牌需要询问，判定牌继续留在暂存区，弃置的牌按 ID 带过去。
			if g.effectiveSuit(a.Aim, judged) == club && g.alive(a.Source) {
				if n := min(2, len(g.Players[a.Source].Hand)+len(g.Players[a.Source].equipment())); n > 0 {
					g.askPrompt(promptSpec{Key: "beige_jie-cost", Name: "悲歌", Seat: a.Source, Source: a.Seat, Aim: a.Aim, CardID: cost.ID,
						Amount: n, MinCards: n, MaxCards: n, Equipment: true, Text: "「悲歌」判定为梅花，请弃置两张牌"})
					return
				}
			}
			g.PendingCard = nil
			g.jieHillBeigeSettle(a.Seat, a.Source, a.Aim, judged, cost)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			if g.PendingCard == nil {
				answer.Declined = true
				return answer, true
			}
			judged := *g.PendingCard
			p := &g.Players[spec.Seat]
			var sameRank, sameSuit []card
			for _, c := range jieHillCheapest(p.handAndGear(), len(p.handAndGear())) {
				switch {
				case cardRank(c) == cardRank(judged):
					sameRank = append(sameRank, c)
				case g.effectiveSuit(spec.Seat, c) == g.effectiveSuit(spec.Seat, judged):
					sameSuit = append(sameSuit, c)
				}
			}
			switch {
			case len(sameRank) > 0:
				answer.Cards = sameRank[:1] // 点数相同：弃掉的牌会回到手里，稳赚
			case len(sameSuit) > 0 && aiCardValue(sameSuit[0]) <= 5:
				answer.Cards = sameSuit[:1] // 花色相同：用一张闲牌换判定牌
			default:
				answer.Declined = true
			}
			return answer, true
		},
	})
	registerPrompt("beige_jie-cost", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			held := g.PendingCard
			g.PendingCard = nil
			if held == nil {
				return
			}
			if len(a.Cards) > 0 {
				g.takeSkillCards(a.Seat, a.Cards)
			}
			cost, _ := g.jieHillDiscardCard(a.CardID)
			g.jieHillBeigeSettle(a.Source, a.Seat, a.Aim, *held, cost)
		},
	})
}

/* ---------- 界鲁肃 · 好施、缔盟 ---------- */

// jieHillGiftReady 判断用牌者能否交给「好施」状态下的鲁肃一张手牌。
func (g *room) jieHillGiftReady(source, target int) bool {
	return source != target && g.alive(source) && g.alive(target) && g.Players[target].Counters[jieHillHaoshiGift] > 0 &&
		len(g.Players[source].Hand) > 0
}

func (g *room) jieHillGiftSpec(source, target int) promptSpec {
	return promptSpec{Key: "haoshi_jie-gift", Name: "好施", Seat: source, Source: source, Aim: target, MinCards: 1, MaxCards: 1, Skip: true,
		Text: fmt.Sprintf("是否交给 %s 一张手牌？", g.Players[target].Name)}
}

func init() {
	registerPackSkill("haoshi_jie", packSkill{
		Draw: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "haoshi_jie") || g.DrawCount <= 0 {
				return nil
			}
			a := actionFor("haoshi_jie", "", 0, "")
			a.Name = "好施·多摸两张牌"
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			g.AwaitingDraw = false
			g.DrawCount += 2
			g.draw(seat, g.DrawCount)
			p.mark(jieHillHaoshiGift, 1)
			g.record(fmt.Sprintf("%s 发动「好施」，多摸两张牌；直到他的下回合开始，用牌指定其为目标后可以交给其一张手牌", p.Name))
			g.PendingQueue = append([]pendingState{{Kind: "resume-play", Target: seat}}, g.PendingQueue...)
			// 手牌超过五张：一半（向下取整）交给手牌最少的一名其他角色，最少者并列时由鲁肃选择。
			if len(p.Hand) > 5 && g.hasOtherSeat(seat, func(int) bool { return true }) {
				g.askPrompt(promptSpec{Key: "haoshi_jie-give", Name: "好施", Seat: seat, Source: seat, Aim: seat, Amount: len(p.Hand) / 2,
					MinCards: len(p.Hand) / 2, MaxCards: len(p.Hand) / 2, Eligible: g.jieHillFewestHand(seat, true), MinTargets: 1, MaxTargets: 1,
					Text: "请选择一半的手牌（向下取整），交给手牌最少的一名其他角色"})
			}
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			p := &g.Players[t.seat]
			drawable := len(g.Deck) + len(g.Discard)
			draw := min(g.DrawCount+2, drawable)
			if draw <= min(g.DrawCount, drawable) {
				return 0, false
			}
			if total := len(p.Hand) + draw; total > 5 {
				fewest := g.jieHillFewestHand(t.seat, true)
				if len(fewest) > 0 && len(g.aiSupplyTargets(t.seat, fewest)) == 0 {
					return 0, false
				}
			}
			return 3, true
		},
	})
	// 成为【杀】的目标后：用牌者可以交给鲁肃一张手牌。
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		if used == nil || !isSlashKind(used.Kind) || !g.jieHillGiftReady(source, target) {
			return nil
		}
		return []promptSpec{g.jieHillGiftSpec(source, target)}
	})
	// 成为普通锦囊牌的目标后同理；入口在 startNullify 的一行挂接里（见 jieHillOnTrickTarget）。
	registerPrompt("haoshi_jie-resume", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			// 先保留「处理中」标记再重新进入无懈询问，避免同一张锦囊反复触发好施询问。
			defer delete(g.Players[a.Aim].Counters, jieHillHaoshiBusy)
			if a.Amount == 0 {
				// 单体锦囊：与 startTrick 的结尾一致，无懈询问结束后结算效果。
				if !g.startNullify(a.Source, a.Aim, a.CardKind) {
					g.applyTrickEffect(a.Source, a.Aim, a.CardKind)
				}
				return
			}
			// 群体锦囊：效果步骤排在队列后面，这里只补上无懈询问。
			if g.alive(a.Aim) {
				g.startNullify(a.Source, a.Aim, a.CardKind)
			}
		},
	})
	registerPrompt("haoshi_jie-gift", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			c := a.Cards[0]
			if !g.removeCard(a.Seat, c) {
				return
			}
			g.receiveCards(a.Aim, c)
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Count: 1, Skill: "haoshi_jie"})
			g.record(fmt.Sprintf("「好施」：%s 交给 %s 一张手牌", g.Players[a.Seat].Name, g.Players[a.Aim].Name))
			g.afterHandLost(a.Seat)
			g.onCardLost(a.Seat, c)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			// 只照顾队友，给最不值钱的手牌。
			answer := promptAnswer{Declined: !g.sameTeam(spec.Seat, spec.Aim)}.base(spec)
			if !answer.Declined {
				answer.Cards = jieHillCheapest(g.Players[spec.Seat].Hand, 1)
			}
			return answer, true
		},
	})
	registerPrompt("haoshi_jie-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) != 1 || len(a.Cards) == 0 || !g.alive(a.Seat) || !g.alive(a.Targets[0]) {
				return
			}
			receiver := a.Targets[0]
			for _, c := range a.Cards {
				if g.removeCard(a.Seat, c) {
					g.receiveCards(receiver, c)
					g.onCardLost(a.Seat, c)
				}
			}
			g.afterHandLost(a.Seat)
			g.receivedFrom(receiver, a.Seat, len(a.Cards))
			g.record(fmt.Sprintf("「好施」：%s 将 %d 张手牌交给 %s", g.Players[a.Seat].Name, len(a.Cards), g.Players[receiver].Name))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			receiver := -1
			for _, target := range spec.Eligible {
				if receiver < 0 || g.sameTeam(spec.Seat, target) && !g.sameTeam(spec.Seat, receiver) {
					receiver = target
				}
			}
			if receiver < 0 {
				return answer, false
			}
			answer.Targets = []int{receiver}
			answer.Cards = jieHillCheapest(g.Players[spec.Seat].Hand, spec.Amount)
			return answer, true
		},
	})

	registerPackSkill("dimeng_jie", packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "dimeng_jie") {
				return nil
			}
			others := g.livingTargets(func(other int) bool { return other != seat })
			// 两名角色手牌数之差须不大于鲁肃的牌数量。
			mine, feasible := len(p.Hand)+len(p.equipment()), false
			for i, first := range others {
				for _, second := range others[i+1:] {
					diff := len(g.Players[first].Hand) - len(g.Players[second].Hand)
					if max(diff, -diff) <= mine {
						feasible = true
					}
				}
			}
			if !feasible {
				return nil
			}
			a := actionFor("dimeng_jie", "", 0, "eligible")
			a.Name, a.EligibleTargets = "缔盟·交换两人手牌", others
			a.Targets, a.MinTargets = 2, 2
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			first, second := targets[0], targets[1]
			p := &g.Players[seat]
			diff := len(g.Players[first].Hand) - len(g.Players[second].Hand)
			if x := max(diff, -diff); x > len(p.Hand)+len(p.equipment()) {
				// 这对目标不合法：撤回框架记下的「已发动」，让玩家可以重选。
				p.UsedSkills = slices.DeleteFunc(p.UsedSkills, func(id string) bool { return id == "dimeng_jie" })
				return promptError("这两名角色的手牌数之差大于你的牌数量")
			} else {
				p.mark(jieHillDimengX, max(diff, -diff))
			}
			firstHand, secondHand := g.Players[first].Hand, g.Players[second].Hand
			g.Players[first].Hand, g.Players[second].Hand = nil, nil
			g.receiveCards(first, secondHand...)
			g.receiveCards(second, firstHand...)
			g.receivedFrom(first, second, len(secondHand))
			g.receivedFrom(second, first, len(firstHand))
			g.record(fmt.Sprintf("「缔盟」：%s（原 %d 张）与 %s（原 %d 张）交换手牌，出牌阶段结束时 %s 弃置 %d 张牌",
				g.Players[first].Name, len(firstHand), g.Players[second].Name, len(secondHand), p.Name, max(diff, -diff)))
			g.afterHandLost(first)
			g.afterHandLost(second)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			mine := len(g.Players[t.seat].Hand) + len(g.Players[t.seat].equipment())
			first, best := m.Target, 0.0
			for _, second := range info.EligibleTargets {
				if second == first {
					continue
				}
				a, b := len(g.Players[first].Hand), len(g.Players[second].Hand)
				diff := max(a-b, b-a)
				if diff > mine {
					continue
				}
				// 让队友多拿牌、让敌人少拿牌才有收益；出牌阶段结束还要弃 diff 张。
				gain := 0.0
				switch {
				case g.sameTeam(t.seat, first) && g.sameTeam(t.seat, second):
					gain = -1
				case g.sameTeam(t.seat, first):
					gain = 1.2 * float64(a-b)
				case g.sameTeam(t.seat, second):
					gain = 1.2 * float64(b-a)
				}
				if score := gain - 0.8*float64(diff) - 0.5; score > best {
					best = score
					m.Targets = []int{first, second}
				}
			}
			return best, best > 0
		},
	})
	// 缔盟：出牌阶段结束时弃置 X 张牌。弃牌阶段等这次询问答完再继续。
	packOnPlayEnd(func(g *room, seat int) {
		p := &g.Players[seat]
		x := p.Counters[jieHillDimengX]
		if x <= 0 || !g.alive(seat) || g.Phase != playing || g.Pending {
			return
		}
		delete(p.Counters, jieHillDimengX)
		if n := min(x, len(p.Hand)+len(p.equipment())); n > 0 {
			g.askPrompt(promptSpec{Key: "dimeng_jie-discard", Name: "缔盟", Seat: seat, Source: seat, Aim: seat, Amount: x,
				MinCards: n, MaxCards: n, Equipment: true, Text: fmt.Sprintf("出牌阶段结束：「缔盟」须弃置 %d 张牌", x)})
		}
	})
	registerPrompt("dimeng_jie-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) > 0 {
				g.takeSkillCards(a.Seat, a.Cards)
			}
		},
	})
}

/* ---------- 界张郃 · 巧变 ---------- */

// jieHillQiaobianInit 在张郃第一次被问到巧变时补上开局应得的 2 枚「变」（开局挂接之外的入口，读回的牌局也适用）。
func jieHillQiaobianInit(p *player) {
	if p.Counters[jieHillQiaobianReady] != 0 {
		return
	}
	p.mark(jieHillQiaobianReady, 1)
	p.mark(jieHillQiaobianMarks, max(2, p.Counters[jieHillQiaobianMarks]))
}

// jieHillQiaobianCost 构造巧变的支付询问：弃置一张牌，或移除 1 枚「变」。
func (g *room) jieHillQiaobianCost(seat int, phase, text string) (promptSpec, bool) {
	p := &g.Players[seat]
	jieHillQiaobianInit(p)
	spec := promptSpec{Key: "qiaobian_jie-" + phase, Name: "巧变", Tag: phase, Seat: seat, Source: seat, Aim: seat, Skip: true, Text: text}
	if len(p.Hand)+len(p.equipment()) > 0 {
		spec.Options = append(spec.Options, "弃置一张牌")
		spec.OptionCards = map[string]int{"弃置一张牌": 1}
	}
	if p.Counters[jieHillQiaobianMarks] > 0 {
		spec.Options = append(spec.Options, "移除1枚变")
		if spec.OptionCards == nil {
			spec.OptionCards = map[string]int{}
		}
		spec.OptionCards["移除1枚变"] = 0
	}
	return spec, len(spec.Options) > 0
}

// jieHillQiaobianAI 是电脑对巧变支付询问的回答：want 为 false 时放弃，否则优先移除「变」，其次弃置价值最低的牌。
func (g *room) jieHillQiaobianAI(spec promptSpec, want bool) promptAnswer {
	answer := promptAnswer{Declined: !want}.base(spec)
	if answer.Declined {
		return answer
	}
	if slices.Contains(spec.Options, "移除1枚变") {
		answer.Option = "移除1枚变"
		return answer
	}
	if cards := jieHillCheapest(g.Players[spec.Seat].handAndGear(), 1); len(cards) > 0 {
		answer.Option, answer.Cards = "弃置一张牌", cards
	}
	return answer
}

// jieHillQiaobianWorth 是电脑对「这次跳过是否划算」的判断。
func (g *room) jieHillQiaobianWorth(seat int, phase string) bool {
	p := &g.Players[seat]
	switch phase {
	case "judge":
		// 判定区里有闪电、乐不思蜀或兵粮寸断时才会被问到，跳过总是划算的。
		return true
	case "draw":
		// 放弃摸两张牌去换敌人的手牌：至少要能换到两名有牌的敌人，并且用「变」支付。
		if p.Counters[jieHillQiaobianMarks] == 0 {
			return false
		}
		foes := 0
		for _, foe := range g.enemies(seat) {
			if len(g.Players[foe].Hand) > 0 {
				foes++
			}
		}
		return foes >= 2
	case "play":
		// 手牌多就正常出牌；只有明显的收益（把延时锦囊挪给敌人、把敌人的装备挪给队友）才值得放弃出牌阶段。
		if len(p.Hand) > 2 {
			return false
		}
		best := 0.0
		for _, entry := range g.jieHillQiaobianField() {
			for _, to := range g.jieHillQiaobianReceivers(entry.from, entry.card) {
				best = max(best, g.jieHillQiaobianMoveValue(seat, entry.from, to, entry.card))
			}
		}
		return best >= 5
	case "discard":
		return len(p.Hand)-g.handLimitFor(seat) >= 2
	}
	return false
}

// jieHillQiaobianPay 按回答支付巧变的代价。
func (g *room) jieHillQiaobianPay(a promptAnswer) bool {
	p := &g.Players[a.Seat]
	switch {
	case a.Option == "弃置一张牌" && len(a.Cards) == 1:
		g.takeSkillCards(a.Seat, a.Cards)
		g.record(fmt.Sprintf("%s 弃置一张牌发动「巧变」", p.Name))
	case a.Option == "移除1枚变" && p.Counters[jieHillQiaobianMarks] > 0:
		p.mark(jieHillQiaobianMarks, p.Counters[jieHillQiaobianMarks]-1)
		g.record(fmt.Sprintf("%s 移除 1 枚「变」发动「巧变」", p.Name))
	default:
		return false
	}
	g.announceSkill(a.Seat, "qiaobian_jie")
	return true
}

// jieHillQiaobianReceivers 列出能接收 from 场上这张牌的其他角色：装备栏须空着，延时锦囊须能被指定且对方没有同名牌。
func (g *room) jieHillQiaobianReceivers(from int, c card) []int {
	kind := c.delayedKind()
	return g.livingTargets(func(to int) bool {
		if to == from {
			return false
		}
		receiver := &g.Players[to]
		if isEquipKind(kind) {
			slot := receiver.slot(kind)
			return slot != nil && *slot == nil
		}
		return !receiver.hasDelayed(kind) && !(g.hasSkill(to, "weimu") && g.isBlack(from, c)) &&
			!((kind == "indulgence" || kind == "supply_shortage") && g.hasSkill(to, "qianxun"))
	})
}

// jieHillFieldCard 是场上一张可以移动的牌；label 是询问里的选项名。
type jieHillFieldCard struct {
	from  int
	card  card
	label string
}

// jieHillQiaobianField 列出场上能移动的牌（各角色的装备区与判定区）。
func (g *room) jieHillQiaobianField() []jieHillFieldCard {
	var list []jieHillFieldCard
	for from := range g.seatCount() {
		if !g.alive(from) {
			continue
		}
		owner := &g.Players[from]
		for _, c := range append(owner.equipment(), owner.Delayed...) {
			if len(g.jieHillQiaobianReceivers(from, c)) == 0 {
				continue
			}
			list = append(list, jieHillFieldCard{from: from, card: c, label: owner.Name + "的" + cardByID(c.delayedKind()).Name})
		}
	}
	return list
}

// jieHillQiaobianMoveValue 估算把一张牌从 from 移到 to 对 seat 一方的收益：装备牌落到谁手里谁受益，延时锦囊则相反。
func (g *room) jieHillQiaobianMoveValue(seat, from, to int, c card) float64 {
	kind := c.delayedKind()
	ally := func(i int) bool { return g.sameTeam(seat, i) }
	if isEquipKind(kind) {
		if ally(from) == ally(to) {
			return 0
		}
		value := float64(jieHillEquipValue(kind) + 1)
		if ally(to) {
			return value
		}
		return -value
	}
	harm := 4.0
	if kind == "lightning" {
		harm = 1.5
	}
	before, after := 0.0, 0.0
	if !ally(from) {
		before = harm
	}
	if !ally(to) {
		after = harm
	}
	return after - before
}

// jieHillQiaobianMove 询问张郃是否移动场上的一张牌。
func (g *room) jieHillQiaobianMove(seat int) {
	if !g.alive(seat) {
		return
	}
	list := g.jieHillQiaobianField()
	if len(list) == 0 {
		return
	}
	spec := promptSpec{Key: "qiaobian_jie-move", Name: "巧变", Seat: seat, Source: seat, Aim: seat, Skip: true, Text: "是否移动场上的一张牌？"}
	for _, entry := range list {
		spec.Options = append(spec.Options, entry.label)
	}
	g.askPrompt(spec)
}

// jieHillQiaobianSkip 结算「跳过一个阶段」：先支付，再按阶段生效。phase 为 judge / draw / play / discard。
func (g *room) jieHillQiaobianSkip(a promptAnswer, phase string) {
	p := &g.Players[a.Seat]
	if !g.alive(a.Seat) || !g.jieHillQiaobianPay(a) {
		return
	}
	names := map[string]string{"judge": "判定阶段", "draw": "摸牌阶段", "play": "出牌阶段", "discard": "弃牌阶段"}
	p.mark(jieHillSkipPrefix+phase, 1)
	g.record(fmt.Sprintf("%s 发动「巧变」，跳过本回合的%s", p.Name, names[phase]))
	switch phase {
	case "judge":
		// 判定阶段依次处理闪电、乐不思蜀、兵粮寸断；把进度拨到末尾即跳过。
		g.JudgmentStep = 3
		p.mark("skipped", p.Counters["skipped"]+1)
	case "draw":
		// 摸牌阶段被跳过后，可以获得至多两名角色各一张手牌。
		p.SkipDraw = true
		if targets := g.livingTargets(func(other int) bool { return other != a.Seat && len(g.Players[other].Hand) > 0 }); len(targets) > 0 {
			g.askPrompt(promptSpec{Key: "qiaobian_jie-take", Name: "巧变", Seat: a.Seat, Source: a.Seat, Aim: a.Seat, Eligible: targets,
				MinTargets: 0, MaxTargets: 2, Skip: true, Text: "可获得至多两名角色各一张手牌"})
		}
	case "play":
		// 出牌阶段被跳过后，可以移动场上的一张牌。
		p.SkipPlay = true
		g.jieHillQiaobianMove(a.Seat)
	case "discard":
		p.SkipDiscard = true
	}
}

func init() {
	packOnGameStart(func(g *room) {
		for seat := range g.seatCount() {
			if g.alive(seat) && g.hasSkill(seat, "qiaobian_jie") {
				jieHillQiaobianInit(&g.Players[seat])
			}
		}
	})
	// 判定阶段：准备阶段询问。判定区里没有牌时跳过没有意义。
	packOn("prepare", "qiaobian_jie-judge", func(g *room, seat int) []promptSpec {
		if !g.alive(seat) || !g.hasSkill(seat, "qiaobian_jie") || len(g.Players[seat].Delayed) == 0 {
			return nil
		}
		spec, ok := g.jieHillQiaobianCost(seat, "judge", "是否发动「巧变」跳过判定阶段？")
		if !ok {
			return nil
		}
		return []promptSpec{spec}
	})
	packOn("draw-start", "qiaobian_jie-draw", func(g *room, seat int) []promptSpec {
		if !g.alive(seat) || !g.hasSkill(seat, "qiaobian_jie") {
			return nil
		}
		spec, ok := g.jieHillQiaobianCost(seat, "draw", "是否发动「巧变」跳过摸牌阶段？")
		if !ok {
			return nil
		}
		return []promptSpec{spec}
	})
	// 出牌阶段：在摸牌阶段结束、即将进入出牌阶段时询问。
	packOn("draw-end", "qiaobian_jie-play", func(g *room, seat int) []promptSpec {
		if !g.alive(seat) || !g.hasSkill(seat, "qiaobian_jie") || g.Players[seat].SkipPlay {
			return nil
		}
		spec, ok := g.jieHillQiaobianCost(seat, "play", "是否发动「巧变」跳过出牌阶段？跳过后可以移动场上的一张牌")
		if !ok {
			return nil
		}
		return []promptSpec{spec}
	})
	// 弃牌阶段：出牌阶段结束、弃牌阶段开始前询问；没有牌要弃时不问。
	packOnPlayEnd(func(g *room, seat int) {
		p := &g.Players[seat]
		if !g.alive(seat) || g.Pending || !g.hasSkill(seat, "qiaobian_jie") || p.SkipDiscard || len(p.Hand) <= g.handLimitFor(seat) {
			return
		}
		spec, ok := g.jieHillQiaobianCost(seat, "discard",
			fmt.Sprintf("是否发动「巧变」跳过弃牌阶段？（本须弃置 %d 张牌）", len(p.Hand)-g.handLimitFor(seat)))
		if !ok {
			return
		}
		g.askPrompt(spec)
	})
	for _, phase := range []string{"judge", "draw", "play", "discard"} {
		registerPrompt("qiaobian_jie-"+phase, promptHandler{
			Resolve: func(g *room, a promptAnswer) {
				if !a.Declined {
					g.jieHillQiaobianSkip(a, a.Tag)
				}
			},
			AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
				return g.jieHillQiaobianAI(spec, g.jieHillQiaobianWorth(spec.Seat, spec.Tag)), true
			},
		})
	}
	// 结束阶段：手牌数与以往每回合结束阶段的手牌数都不相同时，获得 1 枚「变」。
	packOn("end", "qiaobian_jie-gain", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.alive(seat) || !g.hasSkill(seat, "qiaobian_jie") {
			return nil
		}
		jieHillQiaobianInit(p)
		records := p.Counters[jieHillQiaobianHands]
		same := false
		for i := range records {
			if p.Counters[jieHillHandPrefix+strconv.Itoa(i)] == len(p.Hand) {
				same = true
				break
			}
		}
		p.mark(jieHillHandPrefix+strconv.Itoa(records), len(p.Hand))
		p.mark(jieHillQiaobianHands, records+1)
		if !same {
			p.mark(jieHillQiaobianMarks, p.Counters[jieHillQiaobianMarks]+1)
			g.announceSkill(seat, "qiaobian_jie")
			g.record(fmt.Sprintf("%s 结束阶段的手牌数与以往各回合都不相同，获得 1 枚「变」（共 %d 枚）", p.Name, p.Counters[jieHillQiaobianMarks]))
		}
		return nil
	})
	registerPrompt("qiaobian_jie-take", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			for _, target := range a.Targets {
				hand := g.Players[target].Hand
				if target == a.Seat || !g.alive(target) || len(hand) == 0 {
					continue
				}
				c := hand[rand.IntN(len(hand))]
				g.removeCard(target, c)
				g.receiveCards(a.Seat, c)
				g.onCardLost(target, c)
				g.recordCombat(combatEvent{Type: "give", Source: target, Target: a.Seat, Count: 1, Skill: "qiaobian_jie"})
				g.record(fmt.Sprintf("「巧变」：%s 获得 %s 的一张手牌", g.Players[a.Seat].Name, g.Players[target].Name))
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			for _, target := range spec.Eligible {
				if g.alive(target) && !g.sameTeam(spec.Seat, target) && len(answer.Targets) < 2 {
					answer.Targets = append(answer.Targets, target)
				}
			}
			answer.Declined = len(answer.Targets) == 0
			return answer, true
		},
	})
	registerPrompt("qiaobian_jie-move", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			for _, entry := range g.jieHillQiaobianField() {
				if entry.label != a.Option {
					continue
				}
				g.askPrompt(promptSpec{Key: "qiaobian_jie-move-to", Name: "巧变", Seat: a.Seat, Source: entry.from, Aim: a.Seat, CardID: entry.card.ID,
					Eligible: g.jieHillQiaobianReceivers(entry.from, entry.card), MinTargets: 1, MaxTargets: 1,
					Text: "将 " + entry.label + " 移动到谁的场上？"})
				return
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			best, bestValue := "", 0.0
			for _, entry := range g.jieHillQiaobianField() {
				for _, to := range g.jieHillQiaobianReceivers(entry.from, entry.card) {
					if value := g.jieHillQiaobianMoveValue(spec.Seat, entry.from, to, entry.card); value > bestValue {
						best, bestValue = entry.label, value
					}
				}
			}
			answer.Option = best
			return answer, true
		},
	})
	registerPrompt("qiaobian_jie-move-to", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			if !slices.ContainsFunc(append(g.Players[spec.Source].equipment(), g.Players[spec.Source].Delayed...), func(c card) bool {
				return c.ID == spec.CardID
			}) {
				return promptError("这张牌已经不在场上了")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) != 1 || !g.alive(a.Seat) {
				return
			}
			to := a.Targets[0]
			owner := &g.Players[a.Source]
			zone := append(owner.equipment(), owner.Delayed...)
			index := slices.IndexFunc(zone, func(c card) bool { return c.ID == a.CardID })
			if index < 0 || !g.alive(to) || !slices.Contains(g.jieHillQiaobianReceivers(a.Source, zone[index]), to) {
				return
			}
			c := zone[index]
			kind := c.delayedKind()
			g.removeAreaCard(a.Source, c)
			if isEquipKind(kind) {
				g.equipCard(to, c)
			} else {
				g.Players[to].Delayed = append(g.Players[to].Delayed, c)
			}
			g.onCardLost(a.Source, c)
			g.record(fmt.Sprintf("「巧变」：%s 将 %s 的「%s」移入 %s 的场上", g.Players[a.Seat].Name, owner.Name, cardByID(kind).Name, g.Players[to].Name))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			best, bestValue := -1, 0.0
			for _, c := range append(g.Players[spec.Source].equipment(), g.Players[spec.Source].Delayed...) {
				if c.ID != spec.CardID {
					continue
				}
				for _, to := range spec.Eligible {
					if !g.alive(to) {
						continue
					}
					if value := g.jieHillQiaobianMoveValue(spec.Seat, spec.Source, to, c); best < 0 || value > bestValue {
						best, bestValue = to, value
					}
				}
			}
			if best >= 0 {
				answer.Targets = []int{best}
			}
			return answer, true
		},
	})
}

/* ---------- 界贾诩 · 帷幕、乱武（完杀的濒死求桃范围沿用引擎判定，见 jieHillOnHasSkill） ---------- */

func init() {
	// 帷幕：防止自己回合内受到的伤害，并摸所防止伤害值两倍的牌。
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Target != g.Turn || e.Amount <= 0 || !g.hasSkill(e.Target, "weimu_jie") {
			return false, nil
		}
		p := &g.Players[e.Target]
		g.announceSkill(e.Target, "weimu_jie")
		g.record(fmt.Sprintf("%s 的「帷幕」防止了本回合受到的 %d 点伤害，摸 %d 张牌", p.Name, e.Amount, e.Amount*2))
		g.recordCombat(combatEvent{Type: "blocked", Source: e.Source, Target: e.Target, Detail: "帷幕防止伤害"})
		g.draw(e.Target, e.Amount*2)
		return true, nil
	})
	registerPackSkill("luanwu_jie", packSkill{
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "luanwu_jie") || slices.Contains(p.LimitedSkills, "luanwu_jie") ||
				!g.hasOtherSeat(seat, func(int) bool { return true }) {
				return nil
			}
			a := actionFor("luanwu_jie", "", 0, "")
			a.Name = "乱武"
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			p.LimitedSkills = append(p.LimitedSkills, "luanwu_jie")
			// 其他角色按行动顺序（从贾诩的下家起）依次结算。
			ordered := make([]int, 0, g.seatCount())
			for offset := 1; offset < g.seatCount(); offset++ {
				if other := (seat + offset) % g.seatCount(); g.alive(other) {
					ordered = append(ordered, other)
				}
			}
			g.record(fmt.Sprintf("%s 发动「乱武」，其他角色须依次对距离最小的角色使用【杀】，否则失去 1 点体力", p.Name))
			// 沿用引擎的 luanwu 响应窗口（选择杀或失去体力）；全部结算完后询问是否视为使用一张【杀】。
			g.startPendingMulti("luanwu", seat, ordered, 0)
			after := promptSpec{Key: "luanwu_jie-after", Name: "乱武", Seat: seat, Source: seat, Aim: seat, Skip: true,
				Eligible: ordered, MinTargets: 0, MaxTargets: 1, Text: "所有角色结算完毕，是否视为使用一张无距离限制的【杀】？"}
			g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-prompt", SkillPrompt: &after})
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			score := 0.0
			for other := range g.seatCount() {
				if other == t.seat || !g.alive(other) {
					continue
				}
				strike := 0.0
				if len(g.chaosTargets(other)) > 0 {
					strike = t.responseChance(other, "slash", 1)
				}
				damage := t.damageValue(other, 1) * (1 - strike)
				if g.sameTeam(t.seat, other) {
					score -= 1.35 * damage
				} else {
					score += damage - strike*t.damageValue(t.seat, 1)
				}
			}
			return score, score > 1
		},
	})
	registerPrompt("luanwu_jie-after", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) != 1 || !g.alive(a.Seat) || !g.alive(a.Targets[0]) || g.Players[a.Seat].NoSlash {
				return
			}
			target := a.Targets[0]
			if resolved, err := g.cardTarget(a.Seat, card{Kind: "slash"}, target); err != nil || resolved != target {
				return
			}
			c := card{Kind: "slash", Suit: "none"}
			g.announceSkill(a.Seat, "luanwu_jie")
			g.record(fmt.Sprintf("%s 发动「乱武」，视为对 %s 使用一张无距离限制的【杀】", g.Players[a.Seat].Name, g.Players[target].Name))
			g.recordCombat(combatEvent{Source: a.Seat, Target: target, Card: c.Kind, Skill: "luanwu_jie"}, c)
			g.startAttack(a.Seat, target, &c)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			t := g.aiTactics(spec.Seat, aiStandard)
			best, bestValue := -1, 0.0
			for _, target := range spec.Eligible {
				if g.alive(target) && !g.sameTeam(spec.Seat, target) {
					if resolved, err := g.cardTarget(spec.Seat, card{Kind: "slash"}, target); err == nil && resolved == target {
						if value := t.slashValue(nil, target, 1); value > bestValue {
							best, bestValue = target, value
						}
					}
				}
			}
			if best >= 0 {
				answer.Targets = []int{best}
			} else {
				answer.Declined = true
			}
			return answer, true
		},
	})
}
