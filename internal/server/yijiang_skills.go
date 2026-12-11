package server

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// 一将成名的武将与对局技能。
var yijiangReworked = map[string][]string{
	"xinxianying":      {"zhongjian", "caishi"},
	"wuxian":           {"fumian", "daiyan"},
	"xushi":            {"wengua", "fuzhu"},
	"caojie":           {"shouxi", "huimin"},
	"jikang":           {"qingxian", "juexiang"},
	"qinmi":            {"jianzheng", "zhuandui", "tianbian"},
	"xuezong":          {"funan", "jiexun"},
	"caiyong":          {"bizhuan", "tongbo"},
	"guohuanghou":      {"jiaozhao", "danxin"},
	"liyan":            {"duliang", "fulin"},
	"sundeng":          {"kuangbi"},
	"liuyu":            {"zhige", "zongzuo"},
	"cenhun":           {"jishe", "lianhuo"},
	"sunziliufang":     {"guizao", "jiyu"},
	"huanghao":         {"qinqing", "huisheng"},
	"zhangrang":        {"taoluan"},
	"caorui":           {"huituo", "mingjian", "xingshuai"},
	"caoxiu":           {"qianju", "qingxi"},
	"zhongyao":         {"huomo", "zuoding"},
	"liuchen":          {"zhanjue", "qinwang"},
	"xiahoushi":        {"qiaoshi", "yanyu"},
	"zhangni":          {"wurong", "shizhi"},
	"sunxiu":           {"yanzhu", "xingxue", "zhaofu"},
	"zhuzhi":           {"anguo"},
	"gongsunyuan":      {"huaiyi"},
	"guotufengji":      {"jigong", "shifei"},
	"wangyi":           {"zhenlie", "miji"},
	"guanxingzhangbao": {"fuhun"},
	"caozhen":          {"sidi"},
	"hanhaoshihuan":    {"shenduan", "yonglve"},
	"chenqun":          {"pindi", "faen"},
	"wuyi":             {"benxi"},
	"zhoucang":         {"zhongyong"},
	"zhangsong":        {"qiangshi", "xiantu"},
	"sunluban":         {"zenhui", "jiaojin"},
	"zhuhuan":          {"fenli", "pingkou"},
	"guyong":           {"shenxing", "bingyi"},
	"jushou":           {"jianying", "shibei"},
	"caifuren":         {"qieting", "xianzhou"},
	"caochong":         {"chengxiang", "renxin"},
	"manchong":         {"junxing", "yuce"},
	"guanping":         {"longyin"},
	"jianyong":         {"qiaoshuo", "zongshi_jianyong"},
	"liufeng":          {"xiansi"},
	"panzhangmazhong":  {"duodao", "anjian"},
	"yufan":            {"zongxuan", "zhiyan"},
	"zhuran":           {"danshou"},
	"fuhuanghou":       {"zhuikong", "qiuyuan"},
	"liru":             {"mieji", "juece", "fencheng"},
	"fazheng":          {"enyuan", "xuanhuo"},
	"gaoshun":          {"xianzhen", "jinjiu"},
	"chengong":         {"mingce", "zhichi"},
	"masu":             {"sanyao", "zhiman"},
	"wuguotai":         {"ganlu", "buyi"},
	"yujin":            {"zhenjun"},
	"xunyou":           {"qice", "zhiyu"},
	"liaohua":          {"dangxian", "fuli"},
	"bulianshi":        {"anxu", "zhuiyi"},
	"chengpu":          {"lihuo", "chunlao"},
	"handang":          {"gongqi", "jiefan"},
	"zhangchunhua":     {"jueqing", "shangshi"},
	"lingtong":         {"xuanfeng"},
	"caozhi":           {"luoying", "jiushi"},
	"madai":            {"mashu", "qianxi"},
	"xushu":            {"wuyan", "jujian"},
	"jianghuaxiong":    {"shiyong"},
	"xusheng":          {"pojun"},
	"caozhang":         {"jiangchi"},
	"quancong":         {"yaoming"},
	"liubiao":          {"zishou", "zongshi"},
	"guohuai":          {"jingce"},
	"zhonghui":         {"quanji", "zili"},
}

/* ---------- 绝情 ---------- */

// 绝情把伤害改成失去体力，伤害结算与后续的伤害触发都不再进行。
func (g *room) jueqingApplies(source int) bool {
	return source >= 0 && g.hasSkill(source, "jueqing")
}

/* ---------- 伤逝 ---------- */

func (g *room) shangshi(seat int) {
	p := &g.Players[seat]
	if g.Phase != playing || !g.alive(seat) || !g.hasSkill(seat, "shangshi") {
		return
	}
	want := p.MaxHP - p.HP
	if want <= len(p.Hand) {
		return
	}
	g.announceSkill(seat, "shangshi")
	g.draw(seat, want-len(p.Hand))
	g.record(fmt.Sprintf("%s 发动「伤逝」，将手牌摸至 %d 张", p.battleLogName(), want))
}

/* ---------- 旋风 ---------- */

func (g *room) xuanfeng(seat int) {
	if g.Phase != playing || !g.alive(seat) || !g.hasSkill(seat, "xuanfeng") || g.xuanfengDepth > 0 {
		return
	}
	g.xuanfengDepth++
	defer func() { g.xuanfengDepth-- }()
	g.announceSkill(seat, "xuanfeng")
	discarded := 0
	for _, other := range g.enemies(seat) {
		if discarded == 2 {
			break
		}
		if g.alive(other) && g.randomDiscard(seat, other) {
			discarded++
		}
	}
	g.record(fmt.Sprintf("%s 发动「旋风」，弃置了 %d 张牌", g.battleLogName(seat), discarded))
}

/* ---------- 落英 ---------- */

// 落英在其他角色的梅花牌因弃置或判定进入弃牌堆后触发，owner 是这些牌原来的持有者。
func (g *room) luoying(owner int, cards ...card) {
	if g.Phase != playing || owner < 0 || len(cards) == 0 {
		return
	}
	seat := -1
	for i := range g.seatCount() {
		if i != owner && g.alive(i) && g.hasSkill(i, "luoying") {
			seat = i
			break
		}
	}
	if seat < 0 {
		return
	}
	var picked []card
	for _, c := range cards {
		if g.effectiveSuit(owner, c) == club && g.removeDiscard(c) {
			picked = append(picked, c)
		}
	}
	if len(picked) == 0 {
		return
	}
	g.announceSkill(seat, "luoying")
	g.receiveCards(seat, picked...)
	g.jieYj1OnLuoying(seat, picked)
	g.record(fmt.Sprintf("%s 发动「落英」，获得 %d 张梅花牌", g.battleLogName(seat), len(picked)))
}

/* ---------- 酒诗 ---------- */

// 酒诗受伤后翻回正面，在伤害结算完成且角色存活时调用。
func (g *room) jiushiFlip(seat int) {
	p := &g.Players[seat]
	if g.Phase != playing || p.Dead || !p.FaceDown || !g.hasSkill(seat, "jiushi") {
		return
	}
	g.announceSkill(seat, "jiushi")
	g.flip(seat)
	g.record(p.battleLogName() + " 发动「酒诗」，翻至正面")
}

/* ---------- 潜袭 ---------- */

func (g *room) qianxi(seat int) {
	p := &g.Players[seat]
	if g.Phase != playing || !g.alive(seat) || !g.hasSkill(seat, "qianxi") || len(p.Hand) == 0 {
		return
	}
	g.announceSkill(seat, "qianxi")
	g.draw(seat, 1)
	c := p.Hand[rand.IntN(len(p.Hand))]
	g.removeCard(seat, c)
	g.discardCards(seat, seat, c)
	red := g.isRed(seat, c)
	g.luoying(seat, c)
	g.record(fmt.Sprintf("%s 发动「潜袭」，弃置 %s%s", p.battleLogName(), suitName(c.suit()), rankName(cardRank(c))))
	for _, other := range g.enemies(seat) {
		if !g.alive(other) || g.distance(seat, other) != 1 {
			continue
		}
		victim := &g.Players[other]
		victim.QianxiTurn, victim.QianxiRed = g.TurnNumber+1, red
		g.record(fmt.Sprintf("%s 本回合不能使用或打出%s色手牌", victim.battleLogName(), map[bool]string{true: "红", false: "黑"}[red]))
		break
	}
}

// 潜袭只限制手牌，装备区的牌仍可用于响应。
func (g *room) qianxiBlocked(seat int, c card) bool {
	if packTurnMark(g, seat, "qianxi-jie:"+g.colorOf(seat, c)) &&
		slices.ContainsFunc(g.Players[seat].Hand, func(hand card) bool { return hand.ID == c.ID }) {
		return true
	}
	p := &g.Players[seat]
	if p.QianxiTurn != g.TurnNumber+1 {
		return false
	}
	if !slices.ContainsFunc(p.Hand, func(x card) bool { return x.ID == c.ID }) {
		return false
	}
	return g.isRed(seat, c) == p.QianxiRed
}

/* ---------- 风林火山补充技能 ---------- */

// kingdomCount 统计全场存活角色所属的势力数。
func (g *room) kingdomCount() int {
	seen := map[string]bool{}
	for i := range g.seatCount() {
		if !g.alive(i) {
			continue
		}
		if g.KingdomWar != nil {
			p := &g.Players[i]
			if p.Faction != "" {
				key := p.Faction
				if p.Ambitious {
					key = fmt.Sprintf("ambitious:%d", i)
				}
				seen[key] = true
			}
			continue
		}
		if role := g.effectiveRole(i); role != nil {
			seen[role.Kingdom] = true
		}
	}
	return len(seen)
}

// discardExcess 返回超过手牌上限、需要按弃牌阶段规则弃置的手牌数。
func (g *room) discardExcess(seat int) int {
	if g.DangxianPlay && g.Turn == seat {
		return 0
	}
	return max(0, len(g.Players[seat].Hand)-g.handLimitFor(seat))
}

// 截辎：其他角色跳过摸牌阶段后摸一张牌。
func (g *room) jiezhi(skipped int) {
	if g.Phase != playing || skipped < 0 {
		return
	}
	for i := range g.seatCount() {
		if i == skipped || !g.alive(i) || !g.hasSkill(i, "jiezhi") {
			continue
		}
		g.announceSkill(i, "jiezhi")
		g.draw(i, 1)
		g.record(g.battleLogName(i) + " 发动「截辎」，摸一张牌")
	}
}

// 奋激：其他角色的手牌被弃置或获得后，失去 1 点体力令其摸两张牌。
func (g *room) fenji(seat int) {
	if g.Phase != playing || seat < 0 || !g.alive(seat) {
		return
	}
	for i := range g.seatCount() {
		if i == seat || !g.alive(i) || !g.hasSkill(i, "fenji") || g.Players[i].HP <= 1 {
			continue
		}
		if g.isComputer(i) && (!g.sameTeam(i, seat) || len(g.Deck)+len(g.Discard) < 2 ||
			g.Players[i].HP == 2 && (g.Players[seat].HP > 1 || len(g.Players[seat].Hand) > 0)) {
			continue
		}
		g.announceSkill(i, "fenji")
		g.loseHP(i, 1)
		g.record(fmt.Sprintf("%s 发动「奋激」，令 %s 摸两张牌", g.battleLogName(i), g.battleLogName(seat)))
		g.draw(seat, 2)
		return
	}
}

// 解围：翻至正面时弃一张牌并移动场上一张牌。
func (g *room) jieweiFlip(seat int) {
	p := &g.Players[seat]
	if g.Phase != playing || !g.alive(seat) || !g.hasSkill(seat, "jiewei") || len(p.Hand) == 0 {
		return
	}
	g.announceSkill(seat, "jiewei")
	c := p.Hand[rand.IntN(len(p.Hand))]
	g.removeCard(seat, c)
	g.discardCards(seat, seat, c)
	g.luoying(seat, c)
	g.record(fmt.Sprintf("%s 发动「解围」，弃置「%s」并移动场上一张牌", p.battleLogName(), cardByID(c.Kind).Name))
}

/* ---------- 举荐 ---------- */

// 举荐在结束阶段自动发动，优先选队友；目标按自身需要选择效果。
func (g *room) jujian(seat int) {
	p := &g.Players[seat]
	if g.Phase != playing || !g.alive(seat) || !g.hasSkill(seat, "jujian") {
		return
	}
	index := slices.IndexFunc(p.Hand, func(c card) bool { return !isBasic(c.Kind) })
	if index < 0 {
		return
	}
	target := -1
	for _, candidate := range append(g.allies(seat), g.enemies(seat)...) {
		if candidate != seat && g.alive(candidate) {
			target = candidate
			break
		}
	}
	if target < 0 {
		return
	}
	g.announceSkill(seat, "jujian")
	c := p.Hand[index]
	g.removeCard(seat, c)
	g.discardCards(seat, seat, c)
	g.luoying(seat, c)
	victim := &g.Players[target]
	switch {
	case victim.FaceDown:
		victim.FaceDown = false
		g.record(fmt.Sprintf("%s 发动「举荐」，%s 复原武将牌", p.battleLogName(), victim.battleLogName()))
	case victim.HP < victim.MaxHP:
		g.heal(target, 1)
		g.record(fmt.Sprintf("%s 发动「举荐」，%s 回复 1 点体力", p.battleLogName(), victim.battleLogName()))
	default:
		g.draw(target, 2)
		g.record(fmt.Sprintf("%s 发动「举荐」，%s 摸两张牌", p.battleLogName(), victim.battleLogName()))
	}
}
