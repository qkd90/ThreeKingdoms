package server

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

// 本文件实现官网国战 gid 2083--2099。技能 ID 与身份局隔离；只有甘露的
// 目标限制、次数和交换流程与身份局完全相同，才在文末登记同规则别名。
const (
	kwJinXijue     = "guo_2083_1"
	kwJinYishi     = "guo_2084_1"
	kwJinShidu     = "guo_2084_2"
	kwJinYimie     = "guo_2085_1"
	kwJinTairan    = "guo_2085_2"
	kwJinYingshi   = "guo_2086_1"
	kwJinXiongzhi  = "guo_2086_2"
	kwJinQuanbian  = "guo_2086_3"
	kwJinChoufa    = "guo_2087_1"
	kwJinZhaoran   = "guo_2087_2"
	kwJinYanxi     = "guo_2088_1"
	kwJinSanchen   = "guo_2089_1"
	kwJinHuishi    = "guo_2090_1"
	kwJinQingleng  = "guo_2090_2"
	kwJinCiwei     = "guo_2091_1"
	kwJinCaiyuan   = "guo_2091_2"
	kwShuZhiman    = "guo_2092_1"
	kwShuSanyao    = "guo_2092_2"
	kwWuKeshou     = "guo_2093_1"
	kwWuZhuwei     = "guo_2093_2"
	kwQunYigui     = "guo_2094_1"
	kwQunJihun     = "guo_2094_2"
	kwJinZhuosheng = "guo_2095_1"
	kwJinNaxiang   = "guo_2096_1"
	kwJinCaiwang   = "guo_2096_2"
	kwWeiYuejian   = "guo_2097_1"
	kwWeiWanwei    = "guo_2097_2"
	kwWuGanlu      = "guo_2098_1"
	kwWuBuyi       = "guo_2098_2"
	kwShuJianglve  = "guo_2099_1"
)

const (
	kwJinHandMark     = "kwj-hand:"
	kwJinDiscardMark  = "kwj-discard:"
	kwJinTairanMark   = "kwj-tairan-card:"
	kwJinJianglveMark = "kwj-jianlve-seat:"
	kwJinIceSlashFlag = 1 << 28
)

func kwJinHasRole(p *player, id string) bool {
	return p.Role == id || p.SubRole == id
}

func kwJinDifferentFaction(g *room, a, b int) bool {
	if a < 0 || b < 0 || a >= g.seatCount() || b >= g.seatCount() {
		return false
	}
	pa, pb := &g.Players[a], &g.Players[b]
	return pa.Faction != "" && pb.Faction != "" && !g.kingdomWarSameTeam(a, b)
}

func kwJinRevealed(p *player) bool { return p.MainRevealed || p.SubRevealed }

func kwJinLowestCards(g *room, seat int, equipment bool, allowed []int, count int) []card {
	pool := slices.Clone(g.Players[seat].Hand)
	if equipment {
		pool = append(pool, g.Players[seat].equipment()...)
	}
	pool = slices.DeleteFunc(pool, func(c card) bool {
		return allowed != nil && !slices.Contains(allowed, c.ID)
	})
	slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
	if len(pool) > count {
		pool = pool[:count]
	}
	return pool
}

func kwJinCardText(c card) string {
	return fmt.Sprintf("%s%s【%s】", suitName(c.suit()), rankName(c.rank()), cardByID(c.Kind).Name)
}

// 牌的使用钩子拿不到原牌区。用手牌快照区别手牌、装备区和虚拟牌；快照只用于
// 国战技能，不参与任何身份局化身或手牌展示逻辑。
func kwJinHandRemember(p *player, c card) {
	if c.ID <= 0 {
		return
	}
	mark := kwJinHandMark + strconv.Itoa(c.ID)
	if !slices.Contains(p.MoshiCards, mark) {
		p.MoshiCards = append(p.MoshiCards, mark)
	}
}

func kwJinHandKnown(p *player, id int) bool {
	return slices.Contains(p.MoshiCards, kwJinHandMark+strconv.Itoa(id))
}

func kwJinHandForget(p *player, id int) {
	mark := kwJinHandMark + strconv.Itoa(id)
	p.MoshiCards = slices.DeleteFunc(p.MoshiCards, func(s string) bool { return s == mark })
}

func kwJinHandRefresh(p *player) {
	p.MoshiCards = slices.DeleteFunc(p.MoshiCards, func(s string) bool { return strings.HasPrefix(s, kwJinHandMark) })
	for _, c := range p.Hand {
		kwJinHandRemember(p, c)
	}
}

func kwJinTop(g *room, count int) []card {
	if count <= 0 || len(g.Deck) == 0 {
		return nil
	}
	count = min(count, len(g.Deck))
	return slices.Clone(g.Deck[len(g.Deck)-count:])
}

func kwJinPrivateCards(g *room, seat int, title string, cards []card) {
	parts := make([]string, 0, len(cards))
	for _, c := range cards {
		parts = append(parts, kwJinCardText(c))
	}
	g.PrivateLog = append(g.PrivateLog, privateLogEntry{Seat: seat, After: g.LogOffset + len(g.Log),
		Message: title + strings.Join(parts, "、") + "（仅自己可见）"})
}

func kwJinRemoveDiscard(g *room, c card) bool {
	for i := range g.Discard {
		if g.Discard[i].ID == c.ID {
			g.Discard = slices.Delete(g.Discard, i, i+1)
			return true
		}
	}
	return false
}

func kwJinHeal(g *room, seat, count int) {
	if count <= 0 || !g.alive(seat) {
		return
	}
	p := &g.Players[seat]
	if p.Counters["kwj-military-noheal"] == g.TurnNumber+1 {
		g.record(g.battleLogName(seat) + " 因军令效果取消本次回复")
		return
	}
	g.heal(seat, count)
}

func (g *room) kwJinAnnounce(seat int, id string) {
	g.announceSkill(seat, id)
	g.record(fmt.Sprintf("%s 发动「%s」", g.battleLogName(seat), skillCatalog[id].Name))
}

func kwJinTuxiContinue(g *room, seat int) {
	if g.Phase != playing || !g.alive(seat) {
		return
	}
	if g.Pending || len(g.PendingQueue) > 0 || len(g.PromptChain) > 0 {
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "resume-play-start", Target: seat})
		return
	}
	g.enterPlayPhase(seat)
}

/* ---------- 张虎乐綝 · 袭爵 ---------- */

func kwJinXijueTargets(g *room, seat int) []int {
	return g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].Hand) > 0 })
}

func kwJinRegister2083() {
	registerPackSkill(kwJinXijue, packSkill{
		Draw: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if g.KingdomWar == nil || !g.hasSkill(seat, kwJinXijue) || p.Counters["kwj-jue"] <= 0 {
				return nil
			}
			targets := kwJinXijueTargets(g, seat)
			if len(targets) == 0 {
				return nil
			}
			a := actionFor(kwJinXijue, "tuxi", 0, "eligible")
			a.Name, a.EligibleTargets = "袭爵·移除1枚爵发动突袭", targets
			a.Targets, a.MinTargets = min(2, len(targets)), 0
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			if p.Counters["kwj-jue"] <= 0 || len(targets) > 2 {
				return promptError("袭爵需要一枚爵，且突袭至多选择两名角色")
			}
			for _, target := range targets {
				if !slices.Contains(kwJinXijueTargets(g, seat), target) {
					return promptError("突袭目标必须有手牌")
				}
			}
			p.mark("kwj-jue", p.Counters["kwj-jue"]-1)
			g.AwaitingDraw, g.DrawCount = false, 0
			g.announceSkill(seat, kwJinXijue)
			obtained := 0
			for _, target := range targets {
				hand := g.Players[target].Hand
				if len(hand) == 0 {
					continue
				}
				c := hand[rand.IntN(len(hand))]
				if !g.removeCard(target, c) {
					continue
				}
				g.receiveCards(seat, c)
				g.onCardLost(target, c)
				obtained++
				g.recordCombat(combatEvent{Type: "give", Source: target, Target: seat, Skill: kwJinXijue, Count: 1})
			}
			g.record(fmt.Sprintf("%s 移除1枚爵发动「突袭」，获得 %d 张手牌", g.battleLogName(seat), obtained))
			kwJinTuxiContinue(g, seat)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			var foes []int
			for _, target := range info.EligibleTargets {
				if !g.sameTeam(t.seat, target) {
					foes = append(foes, target)
				}
			}
			if len(foes) == 0 {
				return 0, false
			}
			slices.SortStableFunc(foes, func(a, b int) int { return len(g.Players[a].Hand) - len(g.Players[b].Hand) })
			foes = foes[:min(2, len(foes))]
			m.Targets, m.Target = foes, foes[0]
			return 2.2 * float64(len(foes)), true
		},
	})

	packOnGameStart(func(g *room) {
		if g.KingdomWar == nil {
			return
		}
		for seat := range g.seatCount() {
			p := &g.Players[seat]
			if kwJinHasRole(p, "guo_2083") {
				p.mark("kwj-jue", 4)
			}
			kwJinHandRefresh(p)
		}
	})
	packOn("end", kwJinXijue+"-gain", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.hasSkill(seat, kwJinXijue) || p.Counters["kwj-xijue-damage"] <= 0 {
			return nil
		}
		return []promptSpec{{Key: kwJinXijue + "-gain", Name: "袭爵", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt(kwJinXijue+"-gain", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		count := p.Counters["kwj-xijue-damage"]
		delete(p.Counters, "kwj-xijue-damage")
		if count <= 0 || !g.hasSkill(a.Seat, kwJinXijue) {
			return
		}
		p.mark("kwj-jue", p.Counters["kwj-jue"]+count)
		g.record(fmt.Sprintf("%s 的「袭爵」因本回合造成 %d 点伤害获得 %d 枚爵", g.battleLogName(a.Seat), count, count))
	}})

	packOn("end", kwJinXijue+"-xiaoguo", func(g *room, seat int) []promptSpec {
		var specs []promptSpec
		for owner := range g.seatCount() {
			p := &g.Players[owner]
			if owner == seat || !g.alive(owner) || !g.hasSkill(owner, kwJinXijue) || p.Counters["kwj-jue"] <= 0 {
				continue
			}
			ids := skillCardIDs(p.Hand, func(c card) bool { return isBasic(c.Kind) })
			if len(ids) == 0 {
				continue
			}
			specs = append(specs, promptSpec{Key: kwJinXijue + "-xiaoguo", Name: "袭爵·骁果", Seat: owner, Source: owner, Aim: seat,
				AllowedCards: ids, MinCards: 1, MaxCards: 1, Skip: true,
				Text: "可移除1枚爵并弃置一张基本牌，发动一次骁果"})
		}
		return specs
	})
	registerPrompt(kwJinXijue+"-xiaoguo", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			if a.Declined {
				return
			}
			if len(a.Cards) != 1 || !isBasic(a.Cards[0].Kind) || p.Counters["kwj-jue"] <= 0 || !g.hasSkill(a.Seat, kwJinXijue) || !g.alive(a.Aim) {
				return
			}
			p.mark("kwj-jue", p.Counters["kwj-jue"]-1)
			g.takeSkillCards(a.Seat, a.Cards)
			g.kwJinAnnounce(a.Seat, kwJinXijue)
			g.kwWeiXiaoguoChoice(a.Seat, a.Aim)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			if g.sameTeam(spec.Seat, spec.Aim) {
				return answer, true
			}
			costs := kwJinLowestCards(g, spec.Seat, false, spec.AllowedCards, 1)
			if len(costs) == 1 {
				answer.Declined, answer.Cards = false, costs
			}
			return answer, true
		},
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Source >= 0 && step.Source == g.Turn && step.Damage > 0 {
			p := &g.Players[step.Source]
			p.mark("kwj-xijue-damage", p.Counters["kwj-xijue-damage"]+step.Damage)
		}
		return nil
	})
	packOnTurnReset(func(g *room, seat int) { delete(g.Players[seat].Counters, "kwj-xijue-damage") })
}

/* ---------- 夏侯徽 · 宜室 / 识度 ---------- */

func kwJinRegister2084() {
	packOnCardLost(func(g *room, seat int, c card) {
		p := &g.Players[seat]
		wasHand := kwJinHandKnown(p, c.ID)
		if wasHand && g.Turn == seat && g.TablePhase == "play" {
			mark := fmt.Sprintf("%s%d:%d", kwJinDiscardMark, g.TurnNumber+1, c.ID)
			p.MoshiCards = append(p.MoshiCards, mark)
		}
		kwJinLostCommon(g, seat, c, wasHand)
		kwJinHandForget(p, c.ID)
	})
	packOnGain(func(g *room, seat int, cards []card) {
		p := &g.Players[seat]
		for _, c := range cards {
			kwJinHandRemember(p, c)
			p.MoshiCards = slices.DeleteFunc(p.MoshiCards, func(s string) bool {
				return s == fmt.Sprintf("%s%d:%d", kwJinDiscardMark, g.TurnNumber+1, c.ID)
			})
		}
		kwJinGainCommon(g, seat, cards)
	})
	packOnDiscard(func(g *room, seat int, cards []card) {
		if g.KingdomWar == nil || g.Turn != seat || g.TablePhase != "play" {
			return
		}
		p := &g.Players[seat]
		var pool []card
		for _, c := range cards {
			mark := fmt.Sprintf("%s%d:%d", kwJinDiscardMark, g.TurnNumber+1, c.ID)
			if slices.Contains(p.MoshiCards, mark) && slices.ContainsFunc(g.Discard, func(d card) bool { return d.ID == c.ID }) {
				pool = append(pool, c)
			}
			p.MoshiCards = slices.DeleteFunc(p.MoshiCards, func(s string) bool { return s == mark })
		}
		if len(pool) == 0 {
			return
		}
		for owner := range g.seatCount() {
			if owner == seat || !g.alive(owner) || !g.hasSkill(owner, kwJinYishi) || packTurnMark(g, owner, "kwj-yishi") {
				continue
			}
			g.queuePrompt(promptSpec{Key: kwJinYishi, Name: "宜室", Seat: owner, Source: owner, Aim: seat,
				Pool: pool, PoolOwned: true, MinCards: 1, MaxCards: 1, Skip: true,
				Text: "可令弃牌角色获得其中一张牌，你获得剩余牌"})
		}
	})
	registerPrompt(kwJinYishi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				delete(g.Players[a.Seat].Counters, "kwj-yishi")
				return
			}
			if len(a.Cards) != 1 || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwJinYishi) || !g.alive(a.Aim) || packMarkTurn(g, a.Seat, "kwj-yishi") {
				return
			}
			chosen := a.Cards[0]
			var rest []card
			for _, c := range a.Pool {
				if c.ID != chosen.ID {
					rest = append(rest, c)
				}
			}
			if !kwJinRemoveDiscard(g, chosen) {
				return
			}
			for _, c := range rest {
				kwJinRemoveDiscard(g, c)
			}
			g.kwJinAnnounce(a.Seat, kwJinYishi)
			g.receiveCards(a.Aim, chosen)
			g.receiveCards(a.Seat, rest...)
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Skill: kwJinYishi, Count: 1})
			g.record(fmt.Sprintf("「宜室」令 %s 收回一张牌，%s 获得其余 %d 张", g.battleLogName(a.Aim), g.battleLogName(a.Seat), len(rest)))
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			pool := slices.Clone(spec.Pool)
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			if len(pool) > 0 && (len(pool) > 1 || g.sameTeam(spec.Seat, spec.Aim)) {
				answer.Declined, answer.Cards = false, pool[:1]
			}
			return answer, true
		},
	})

	registerPackSkill(kwJinShidu, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, kwJinShidu) || len(g.Players[seat].Hand) == 0 {
				return nil
			}
			a := actionFor(kwJinShidu, "", 0, "eligible")
			a.EligibleTargets = g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].Hand) > 0 })
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) != 1 || !g.startPindian(kwJinShidu, seat, targets[0]) {
				return promptError("识度须与一名有手牌的其他角色拼点")
			}
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if m.Target < 0 || len(g.Players[t.seat].Hand) == 0 {
				return 0, false
			}
			best := slices.MaxFunc(slices.Clone(g.Players[t.seat].Hand), func(a, b card) int { return a.rank() - b.rank() })
			if best.rank() < 10 {
				return 0, false
			}
			return 3 + float64(len(g.Players[m.Target].Hand)), true
		},
	})
	registerPindian(kwJinShidu, func(g *room, source, target int, _, _ card, won bool) {
		if !won || !g.alive(source) || !g.alive(target) {
			return
		}
		g.kwJinAnnounce(source, kwJinShidu)
		cards := slices.Clone(g.Players[target].Hand)
		g.Players[target].Hand = nil
		g.receiveCards(source, cards...)
		for _, c := range cards {
			g.onCardLost(target, c)
		}
		count := len(g.Players[source].Hand) / 2
		g.record(fmt.Sprintf("「识度」拼点获胜，获得 %s 的全部手牌并须交回 %d 张", g.battleLogName(target), count))
		if count > 0 {
			g.askPrompt(promptSpec{Key: kwJinShidu + "-return", Name: "识度", Seat: source, Source: source, Aim: target,
				Amount: count, MinCards: count, MaxCards: count, Text: fmt.Sprintf("选择 %d 张手牌交给被拼点者", count)})
		}
	})
	registerPrompt(kwJinShidu+"-return", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != a.Amount || !g.alive(a.Aim) {
				return
			}
			for _, c := range a.Cards {
				if g.removeCard(a.Seat, c) {
					g.receiveCards(a.Aim, c)
					g.onCardLost(a.Seat, c)
				}
			}
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Skill: kwJinShidu, Count: len(a.Cards)})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: kwJinLowestCards(g, spec.Seat, false, nil, spec.Amount)}.base(spec), true
		},
	})
}

/* ---------- 司马师 · 夷灭 / 泰然 ---------- */

func kwJinTairanDiscard(g *room, seat int) {
	p := &g.Players[seat]
	var cards []card
	p.MoshiCards = slices.DeleteFunc(p.MoshiCards, func(s string) bool {
		if !strings.HasPrefix(s, kwJinTairanMark) {
			return false
		}
		id, _ := strconv.Atoi(strings.TrimPrefix(s, kwJinTairanMark))
		if index := slices.IndexFunc(p.Hand, func(c card) bool { return c.ID == id }); index >= 0 {
			cards = append(cards, p.Hand[index])
		}
		return true
	})
	if len(cards) > 0 {
		g.takeSkillCards(seat, cards)
		g.record(fmt.Sprintf("%s 的「泰然」弃置此前获得的 %d 张手牌", g.battleLogName(seat), len(cards)))
	}
}

func kwJinRegister2085() {
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Source < 0 || e.Source == e.Target || e.Amount <= 0 || !g.alive(e.Source) || !g.hasSkill(e.Source, kwJinYimie) ||
			packTurnMark(g, e.Source, "kwj-yimie") || e.Target < 0 {
			return false, nil
		}
		x := g.Players[e.Target].HP - e.Amount
		if x <= 0 {
			return false, nil
		}
		return false, []promptSpec{{Key: kwJinYimie, Name: "夷灭", Seat: e.Source, Source: e.Source, Aim: e.Target, Amount: x, Skip: true,
			Text: fmt.Sprintf("可失去1点体力，令此伤害+%d；造成伤害后目标回复%d点体力", x, x)}}
	})
	registerPrompt(kwJinYimie, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwJinYimie) || packMarkTurn(g, a.Seat, "kwj-yimie") {
				return
			}
			g.kwJinAnnounce(a.Seat, kwJinYimie)
			for i, next := range g.PendingQueue {
				if next.Kind == "damage-final" && next.Source == a.Seat && next.Target == a.Aim {
					g.PendingQueue[i].Damage += a.Amount
					g.Players[a.Aim].mark("kwj-yimie-heal", g.Players[a.Aim].Counters["kwj-yimie-heal"]+a.Amount)
					g.record(fmt.Sprintf("「夷灭」令此次伤害+%d", a.Amount))
					break
				}
			}
			g.loseHP(a.Seat, 1)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			p := &g.Players[spec.Seat]
			accept := p.HP > 1 && !g.sameTeam(spec.Seat, spec.Aim)
			return promptAnswer{Declined: !accept}.base(spec), true
		},
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		p := &g.Players[step.Target]
		x := p.Counters["kwj-yimie-heal"]
		delete(p.Counters, "kwj-yimie-heal")
		if x <= 0 || step.Damage <= 0 {
			return nil
		}
		return []promptSpec{{Key: kwJinYimie + "-heal", Name: "夷灭", Seat: step.Target, Source: step.Source, Aim: step.Target,
			Amount: x, Automatic: true}}
	})
	registerPrompt(kwJinYimie+"-heal", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if g.alive(a.Aim) {
			kwJinHeal(g, a.Aim, a.Amount)
			g.record(fmt.Sprintf("「夷灭」令 %s 回复 %d 点体力", g.battleLogName(a.Aim), a.Amount))
		}
	}})

	packOn("end", kwJinTairan, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, kwJinTairan) {
			return nil
		}
		return []promptSpec{{Key: kwJinTairan, Name: "泰然", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt(kwJinTairan, promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwJinTairan) {
			return
		}
		p := &g.Players[a.Seat]
		before := p.HP
		kwJinHeal(g, a.Seat, p.MaxHP-p.HP)
		healed := p.HP - before
		p.mark("kwj-tairan-heal", healed)
		old := make(map[int]bool)
		for _, c := range p.Hand {
			old[c.ID] = true
		}
		g.draw(a.Seat, max(0, p.MaxHP-len(p.Hand)))
		for _, c := range p.Hand {
			if !old[c.ID] {
				p.MoshiCards = append(p.MoshiCards, kwJinTairanMark+strconv.Itoa(c.ID))
			}
		}
		g.announceSkill(a.Seat, kwJinTairan)
		g.record(fmt.Sprintf("%s 的「泰然」回复 %d 点体力并将手牌补至体力上限", g.battleLogName(a.Seat), healed))
	}})
	packOn("play-start", kwJinTairan, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if p.Counters["kwj-tairan-heal"] == 0 && !slices.ContainsFunc(p.MoshiCards, func(s string) bool { return strings.HasPrefix(s, kwJinTairanMark) }) {
			return nil
		}
		return []promptSpec{{Key: kwJinTairan + "-start", Name: "泰然", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt(kwJinTairan+"-start", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		loss := p.Counters["kwj-tairan-heal"]
		delete(p.Counters, "kwj-tairan-heal")
		if loss > 0 && g.alive(a.Seat) {
			g.record(fmt.Sprintf("%s 的「泰然」失去此前回复的 %d 点体力", g.battleLogName(a.Seat), loss))
			g.loseHP(a.Seat, loss)
			if g.Pending {
				g.queuePrompt(promptSpec{Key: kwJinTairan + "-discard", Name: "泰然", Seat: a.Seat, Source: a.Seat, Automatic: true})
				return
			}
		}
		if g.alive(a.Seat) {
			kwJinTairanDiscard(g, a.Seat)
		}
	}})
	registerPrompt(kwJinTairan+"-discard", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if g.alive(a.Seat) {
			kwJinTairanDiscard(g, a.Seat)
		}
	}})
}

/* ---------- 晋司马懿 · 鹰视 / 雄志 / 权变 ---------- */

func kwJinSoulCanTarget(g *room, played card, target int) bool {
	kingdom := strings.TrimPrefix(played.DelayedAs, "yigui:")
	if !strings.HasPrefix(played.DelayedAs, "yigui:") || target < 0 || target >= g.seatCount() {
		return true
	}
	other := &g.Players[target]
	return other.Faction == "" || other.Faction == kingdom
}

func kwJinCardPlan(g *room, seat int, played card) (eligible []int, minTargets, maxTargets int, ok bool) {
	if played.Kind == "jink" || played.Kind == "nullification" {
		return nil, 0, 0, false
	}
	if played.Kind == "peach" || played.Kind == "analeptic" || played.Kind == "ex_nihilo" {
		if played.Kind == "peach" && g.Players[seat].HP >= g.Players[seat].MaxHP ||
			played.Kind == "analeptic" && g.wineBlockReason(seat) != "" || !kwJinSoulCanTarget(g, played, seat) {
			return nil, 0, 0, false
		}
		return nil, 0, 0, true
	}
	if slices.Contains([]string{"savage_assault", "archery_attack", "god_salvation", "amazing_grace"}, played.Kind) {
		victims := g.areaVictims(seat, played.Kind, g.isBlack(seat, played), false)
		if len(victims) == 0 {
			return nil, 0, 0, false
		}
		for _, target := range victims {
			if !kwJinSoulCanTarget(g, played, target) {
				return nil, 0, 0, false
			}
		}
		return nil, 0, 0, true
	}
	for target := range g.seatCount() {
		if !g.alive(target) || !kwJinSoulCanTarget(g, played, target) {
			continue
		}
		resolved, err := g.cardTarget(seat, played, target)
		if err == nil && resolved == target {
			eligible = append(eligible, target)
		}
	}
	if len(eligible) == 0 {
		return nil, 0, 0, false
	}
	minTargets, maxTargets = 1, 1
	if isSlashKind(played.Kind) {
		maxTargets = min(g.maxSlashTargets(seat, played.Kind), len(eligible))
	} else if played.Kind == "iron_chain" {
		maxTargets = min(g.maxChainTargets(seat), len(eligible))
	}
	return eligible, minTargets, maxTargets, true
}

func kwJinUpdateYingshi(g *room) {
	if g.KingdomWar == nil {
		return
	}
	for seat := range g.seatCount() {
		p := &g.Players[seat]
		if !kwJinHasRole(p, "guo_2086") {
			continue
		}
		if !g.alive(seat) || !g.hasSkill(seat, kwJinYingshi) || g.Turn != seat || g.TablePhase != "play" {
			p.Xuan = nil
			delete(p.Counters, "kwj-yingshi-signature")
			continue
		}
		cards := kwJinTop(g, p.MaxHP)
		signature := g.TurnNumber*131 + g.PhaseNumber*17 + len(cards)
		for _, c := range cards {
			signature = signature*33 + c.ID
		}
		p.Xuan = cards
		if p.Counters["kwj-yingshi-signature"] != signature {
			p.mark("kwj-yingshi-signature", signature)
			if len(cards) > 0 {
				ordered := slices.Clone(cards)
				slices.Reverse(ordered)
				kwJinPrivateCards(g, seat, "鹰视（牌堆顶由顶到底）：", ordered)
			}
		}
	}
}

func kwJinQuanbianRestore(g *room, seat int) {
	p := &g.Players[seat]
	if p.Counters["kwj-quanbian-cap"] == 0 {
		return
	}
	p.NoSlash = p.Counters["kwj-quanbian-old-noslash"] != 0
	p.QiaoshuoLost = p.Counters["kwj-quanbian-old-qiaoshuo"] != 0
	if p.Counters["kwj-quanbian-old-caishi"] == 0 {
		delete(p.Counters, "caishi-self")
	}
	for _, key := range []string{"kwj-quanbian-cap", "kwj-quanbian-old-noslash", "kwj-quanbian-old-qiaoshuo", "kwj-quanbian-old-caishi", "kwj-quanbian-count"} {
		delete(p.Counters, key)
	}
}

func kwJinQuanbianCap(g *room, seat int) {
	p := &g.Players[seat]
	if p.Counters["kwj-quanbian-cap"] == g.PhaseNumber+1 {
		return
	}
	p.mark("kwj-quanbian-old-noslash", map[bool]int{false: 0, true: 1}[p.NoSlash])
	p.mark("kwj-quanbian-old-qiaoshuo", map[bool]int{false: 0, true: 1}[p.QiaoshuoLost])
	p.mark("kwj-quanbian-old-caishi", map[bool]int{false: 0, true: 1}[p.Counters["caishi-self"] == g.TurnNumber+1])
	p.mark("kwj-quanbian-cap", g.PhaseNumber+1)
	// 通用引擎分别用这些字段封锁杀、锦囊、自用手牌与酒；手牌装备则由
	// 下方的权变专用按钮正常使用，不把身份局技能失效效果带进来。
	p.NoSlash, p.QiaoshuoLost = true, true
	p.mark("caishi-self", g.TurnNumber+1)
	g.record(g.battleLogName(seat) + " 的「权变」达到本阶段非装备手牌使用上限")
}

func kwJinQuanbianUsed(g *room, seat int, c card, wasHand bool) {
	if !wasHand || g.Turn != seat || g.TablePhase != "play" || !g.hasSkill(seat, kwJinQuanbian) {
		return
	}
	p := &g.Players[seat]
	suit := g.effectiveSuit(seat, c)
	if suit != "" && suit != "none" && p.Counters["kwj-quanbian-suit:"+suit] != g.PhaseNumber+1 {
		p.mark("kwj-quanbian-suit:"+suit, g.PhaseNumber+1)
		top := kwJinTop(g, p.MaxHP)
		canGain := slices.ContainsFunc(top, func(candidate card) bool { return g.effectiveSuit(seat, candidate) != suit })
		if canGain {
			g.queuePrompt(promptSpec{Key: kwJinQuanbian, Name: "权变", Seat: seat, Source: seat, Tag: suit, Skip: true,
				Text: fmt.Sprintf("首次失去%s手牌，可从牌堆顶%d张牌中获得一张不同花色的牌", suit, len(top))})
		}
	}
	if !isEquipKind(c.Kind) {
		p.mark("kwj-quanbian-count", p.Counters["kwj-quanbian-count"]+1)
		if p.Counters["kwj-quanbian-count"] >= p.MaxHP {
			kwJinQuanbianCap(g, seat)
		}
	}
}

func kwJinXiongzhiNext(g *room, seat int) {
	if g.Phase != playing || !g.alive(seat) || g.Turn != seat || g.TablePhase != "play" || !g.hasSkill(seat, kwJinXiongzhi) {
		return
	}
	if len(g.Deck) == 0 && len(g.Discard) > 0 {
		c, ok := g.takeTop()
		if ok {
			g.Deck = append(g.Deck, c)
		}
	}
	top := kwJinTop(g, 1)
	if len(top) == 0 {
		g.record("「雄志」因牌堆没有牌而结束")
		return
	}
	c := top[0]
	played := c.physical()
	played.ConvertedBy = kwJinXiongzhi
	eligible, minTargets, maxTargets, ok := kwJinCardPlan(g, seat, played)
	if !ok {
		g.record("「雄志」因牌堆顶的【" + cardByID(c.Kind).Name + "】不能使用而结束")
		return
	}
	g.record(g.battleLogName(seat) + " 的「雄志」观看牌堆顶【" + cardByID(c.Kind).Name + "】")
	g.askPrompt(promptSpec{Key: kwJinXiongzhi + "-use", Name: "雄志", Seat: seat, Source: seat,
		CardID: c.ID, CardKind: c.Kind, Pool: []card{c}, Options: []string{"使用"}, Eligible: eligible,
		MinTargets: minTargets, MaxTargets: maxTargets, Text: "使用牌堆顶的这张牌；杀仍受使用次数限制"})
}

func kwJinXiongzhiPlay(g *room, a promptAnswer) {
	if !g.alive(a.Seat) || len(g.Deck) == 0 {
		return
	}
	index := slices.IndexFunc(g.Deck, func(c card) bool { return c.ID == a.CardID })
	if index < 0 {
		return
	}
	c := g.Deck[index]
	played := c.physical()
	played.ConvertedBy = kwJinXiongzhi
	targets := slices.Clone(a.Targets)
	if played.Kind == "collateral" && a.Key == kwJinXiongzhi+"-use" {
		if len(targets) != 1 {
			return
		}
		victims := g.collateralVictims(targets[0])
		if len(victims) == 0 {
			return
		}
		g.askPrompt(promptSpec{Key: kwJinXiongzhi + "-collateral", Name: "雄志", Seat: a.Seat, Source: a.Seat, Aim: targets[0],
			CardID: c.ID, CardKind: c.Kind, Pool: []card{c}, Options: []string{"使用"}, Eligible: victims, MinTargets: 1, MaxTargets: 1,
			Text: "选择借刀杀人的被杀目标"})
		return
	}
	if played.Kind == "collateral" {
		if len(targets) != 1 {
			return
		}
		targets = []int{a.Aim, targets[0]}
	}
	g.Deck = slices.Delete(g.Deck, index, index+1)
	mv := move{Action: "play", Target: -1}
	if len(targets) > 0 {
		mv.Target, mv.Targets = targets[0], targets
	}
	g.record(g.battleLogName(a.Seat) + " 以「雄志」使用牌堆中的【" + cardByID(played.Kind).Name + "】")
	err := g.playEffectiveCard(a.Seat, mv, played, []card{c})
	if err != nil {
		g.Deck = append(g.Deck, c)
		g.record("「雄志」使用失败：" + err.Error())
		return
	}
	next := promptSpec{Key: kwJinXiongzhi + "-next", Name: "雄志", Seat: a.Seat, Source: a.Seat, Automatic: true}
	g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-prompt", SkillPrompt: &next})
}

func kwJinRegister2086() {
	lockedSkills[kwJinYingshi] = true
	incarnationExcluded[kwJinXiongzhi] = true

	registerPackSkill(kwJinXiongzhi, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, kwJinXiongzhi) || slices.Contains(g.Players[seat].LimitedSkills, kwJinXiongzhi) || len(g.Deck)+len(g.Discard) == 0 {
				return nil
			}
			return []skillAction{actionFor(kwJinXiongzhi, "", 0, "")}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			if slices.Contains(p.LimitedSkills, kwJinXiongzhi) {
				return promptError("雄志已发动过")
			}
			p.LimitedSkills = append(p.LimitedSkills, kwJinXiongzhi)
			kwJinXiongzhiNext(g, seat)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			top := kwJinTop(g, 1)
			if len(top) == 0 {
				return 4, len(g.Discard) > 0
			}
			played := top[0].physical()
			played.ConvertedBy = kwJinXiongzhi
			_, _, _, ok := kwJinCardPlan(g, t.seat, played)
			return 5 + float64(aiCardValue(top[0]))/4, ok
		},
	})
	registerPrompt(kwJinXiongzhi+"-next", promptHandler{Resolve: func(g *room, a promptAnswer) { kwJinXiongzhiNext(g, a.Seat) }})
	registerPrompt(kwJinXiongzhi+"-use", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Option == "使用" {
				kwJinXiongzhiPlay(g, a)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Option: "使用"}.base(spec)
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) {
					answer.Targets = []int{target}
					break
				}
			}
			if len(answer.Targets) == 0 && spec.MinTargets > 0 && len(spec.Eligible) > 0 {
				answer.Targets = spec.Eligible[:spec.MinTargets]
			}
			return answer, true
		},
	})
	registerPrompt(kwJinXiongzhi+"-collateral", promptHandler{
		Resolve: func(g *room, a promptAnswer) { kwJinXiongzhiPlay(g, a) },
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Option: "使用"}.base(spec)
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) {
					answer.Targets = []int{target}
					return answer, true
				}
			}
			if len(spec.Eligible) > 0 {
				answer.Targets = spec.Eligible[:1]
			}
			return answer, true
		},
	})

	registerPrompt(kwJinQuanbian, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwJinQuanbian) {
				return
			}
			p := &g.Players[a.Seat]
			var pool []card
			for range p.MaxHP {
				c, ok := g.takeTop()
				if !ok {
					break
				}
				pool = append(pool, c)
			}
			var allowed []int
			for _, c := range pool {
				if g.effectiveSuit(a.Seat, c) != a.Tag {
					allowed = append(allowed, c.ID)
				}
			}
			if len(allowed) == 0 {
				g.Deck = append(g.Deck, pool...)
				return
			}
			g.kwJinAnnounce(a.Seat, kwJinQuanbian)
			g.askPrompt(promptSpec{Key: kwJinQuanbian + "-gain", Name: "权变", Seat: a.Seat, Source: a.Seat, Tag: a.Tag,
				Pool: pool, AllowedCards: allowed, MinCards: 1, MaxCards: 1, Text: "选择一张不同花色的牌获得"})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(spec), true },
	})
	registerPrompt(kwJinQuanbian+"-gain", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != 1 || g.effectiveSuit(a.Seat, a.Cards[0]) == a.Tag {
				return
			}
			chosen := a.Cards[0]
			rest := slices.DeleteFunc(slices.Clone(a.Pool), func(c card) bool { return c.ID == chosen.ID })
			g.receiveCards(a.Seat, chosen)
			g.recordCombat(combatEvent{Type: "take", Source: a.Seat, Target: a.Seat, Skill: kwJinQuanbian, Count: 1})
			if len(rest) == 0 {
				return
			}
			g.askPrompt(promptSpec{Key: kwJinQuanbian + "-order", Name: "权变", Seat: a.Seat, Source: a.Seat,
				Pool: rest, MinCards: len(rest), MaxCards: len(rest), Text: "按从牌堆顶到牌堆下的顺序依次选择剩余牌"})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			pool := slices.Clone(spec.Pool)
			pool = slices.DeleteFunc(pool, func(c card) bool { return !slices.Contains(spec.AllowedCards, c.ID) })
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
			if len(pool) > 0 {
				return promptAnswer{Cards: pool[:1]}.base(spec), true
			}
			return promptAnswer{Declined: true}.base(spec), true
		},
	})
	registerPrompt(kwJinQuanbian+"-order", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != len(a.Pool) {
				return
			}
			for i := len(a.Cards) - 1; i >= 0; i-- {
				g.Deck = append(g.Deck, a.Cards[i])
			}
			kwJinUpdateYingshi(g)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			pool := slices.Clone(spec.Pool)
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
			return promptAnswer{Cards: pool}.base(spec), true
		},
	})

	// 达到上限后，手牌装备仍须能使用；该按钮只改变装备区，不计非装备牌数。
	registerPackSkill(kwJinQuanbian, packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, kwJinQuanbian) || p.Counters["kwj-quanbian-cap"] != g.PhaseNumber+1 {
				return nil
			}
			var actions []skillAction
			for _, c := range p.Hand {
				if !isEquipKind(c.Kind) {
					continue
				}
				a := actionFor(kwJinQuanbian, "equip:"+strconv.Itoa(c.ID), 1, "")
				a.Name, a.AllowedCards = "权变·使用装备【"+cardByID(c.Kind).Name+"】", []int{c.ID}
				actions = append(actions, a)
			}
			return actions
		},
		Valid: func(g *room, seat int, info skillAction, selected []card) bool {
			return len(selected) == 1 && isEquipKind(selected[0].Kind) && info.Choice == "equip:"+strconv.Itoa(selected[0].ID)
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(selected) != 1 || !g.removeCard(seat, selected[0]) {
				return promptError("权变只能使用仍在手牌中的装备")
			}
			c := selected[0]
			g.noteUsedCard(seat, c)
			g.equipCard(seat, c)
			g.recordCombat(combatEvent{Source: seat, Target: seat, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: kwJinQuanbian}, c)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) != 1 {
				return 0, false
			}
			return t.equipScore(selected[0]), t.equipScore(selected[0]) > 0
		},
	})
	packOn("play-start", kwJinYingshi, func(g *room, seat int) []promptSpec {
		kwJinQuanbianRestore(g, seat)
		if !g.hasSkill(seat, kwJinYingshi) {
			return nil
		}
		return []promptSpec{{Key: kwJinYingshi, Name: "鹰视", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt(kwJinYingshi, promptHandler{Resolve: func(g *room, a promptAnswer) { kwJinUpdateYingshi(g) }})
	packOnPlayEnd(func(g *room, seat int) {
		kwJinQuanbianRestore(g, seat)
		if kwJinHasRole(&g.Players[seat], "guo_2086") {
			g.Players[seat].Xuan = nil
		}
	})
	packOnTurnReset(func(g *room, seat int) {
		kwJinQuanbianRestore(g, seat)
		if kwJinHasRole(&g.Players[seat], "guo_2086") {
			g.Players[seat].Xuan = nil
		}
	})
	packOnWine(false, func(g *room, seat int) (bool, string) {
		if g.Players[seat].Counters["kwj-quanbian-cap"] == g.PhaseNumber+1 {
			return false, "权变已达到本阶段非装备手牌使用上限"
		}
		return false, ""
	})
}

/* ---------- 司马昭 · 筹伐 / 昭然 ---------- */

func kwJinChoufaRestore(g *room, seat int) {
	p := &g.Players[seat]
	for i, c := range p.Hand {
		if c.ConvertedBy == kwJinChoufa {
			p.Hand[i] = c.physical()
		}
	}
	delete(p.Counters, "kwj-choufa-active")
}

func kwJinZhaoranPublic(g *room, seat int, cards []card) {
	if len(cards) == 0 {
		return
	}
	g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Skill: kwJinZhaoran, Detail: "昭然公开手牌"}, cards...)
}

func kwJinZhaoranLost(g *room, seat int, c card, wasHand bool) {
	p := &g.Players[seat]
	if !wasHand || p.Counters["kwj-zhaoran-phase"] != g.PhaseNumber+1 || g.Turn != seat || g.TablePhase != "play" {
		return
	}
	suit := g.effectiveSuit(seat, c)
	if suit == "" || suit == "none" || p.Counters["kwj-zhaoran-suit:"+suit] == g.PhaseNumber+1 {
		return
	}
	if slices.ContainsFunc(p.Hand, func(other card) bool { return g.effectiveSuit(seat, other) == suit }) {
		return
	}
	p.mark("kwj-zhaoran-suit:"+suit, g.PhaseNumber+1)
	spec := promptSpec{Key: kwJinZhaoran + "-reward", Name: "昭然", Seat: seat, Source: seat, Tag: suit,
		Options: []string{"摸一张牌"}, OptionCards: map[string]int{"摸一张牌": 0}, Skip: true,
		Text: fmt.Sprintf("失去了本阶段最后一张%s手牌，可摸一张牌或弃置一名其他角色一张牌", suit)}
	eligible := g.livingTargets(func(other int) bool { return other != seat && g.areaCardCount(other) > 0 })
	if len(eligible) > 0 {
		spec.Options = append(spec.Options, "弃置一张牌")
		spec.OptionCards["弃置一张牌"] = 0
		spec.Eligible = eligible
		spec.OptionTargets = map[string]int{"摸一张牌": 0, "弃置一张牌": 1}
	}
	g.queuePrompt(spec)
}

func kwJinRegister2087() {
	registerPackSkill(kwJinChoufa, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, kwJinChoufa) {
				return nil
			}
			a := actionFor(kwJinChoufa, "", 0, "eligible")
			a.EligibleTargets = g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].Hand) > 0 })
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) != 1 {
				return promptError("筹伐须选择一名有手牌的其他角色")
			}
			target := targets[0]
			hand := g.Players[target].Hand
			if len(hand) == 0 {
				return promptError("目标没有手牌")
			}
			shown := hand[rand.IntN(len(hand))]
			g.kwJinAnnounce(seat, kwJinChoufa)
			g.recordCombat(combatEvent{Type: "reveal", Source: target, Target: seat, Card: shown.Kind, Suit: shown.suit(), Rank: shown.rank(), Skill: kwJinChoufa})
			typeShown := cardType(shown.Kind)
			count := 0
			for i, c := range g.Players[target].Hand {
				if cardType(c.Kind) == typeShown {
					continue
				}
				c.OriginalKind, c.Kind, c.ConvertedBy = c.Kind, "slash", kwJinChoufa
				g.Players[target].Hand[i] = c
				count++
			}
			g.Players[target].mark("kwj-choufa-active", 1)
			g.record(fmt.Sprintf("「筹伐」令 %s 当前手牌中 %d 张不同类别的牌视为杀，直到其回合结束", g.battleLogName(target), count))
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if m.Target < 0 || g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			return 2 + float64(len(g.Players[m.Target].Hand))/2, true
		},
	})
	packOn("turn-end", kwJinChoufa+"-restore", func(g *room, seat int) []promptSpec {
		if g.Players[seat].Counters["kwj-choufa-active"] == 0 {
			return nil
		}
		return []promptSpec{{Key: kwJinChoufa + "-restore", Name: "筹伐", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt(kwJinChoufa+"-restore", promptHandler{Resolve: func(g *room, a promptAnswer) { kwJinChoufaRestore(g, a.Seat) }})

	packOn("play-start", kwJinZhaoran, func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, kwJinZhaoran) {
			return nil
		}
		return []promptSpec{{Key: kwJinZhaoran, Name: "昭然", Seat: seat, Source: seat, Skip: true,
			Text: "可令你的手牌本阶段对所有角色可见；每种花色首次失去最后一张手牌时获得奖励"}}
	})
	registerPrompt(kwJinZhaoran, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.hasSkill(a.Seat, kwJinZhaoran) {
				return
			}
			p := &g.Players[a.Seat]
			p.mark("kwj-zhaoran-phase", g.PhaseNumber+1)
			g.kwJinAnnounce(a.Seat, kwJinZhaoran)
			kwJinZhaoranPublic(g, a.Seat, p.Hand)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: len(g.Players[spec.Seat].Hand) <= 1}.base(spec), true
		},
	})
	registerPrompt(kwJinZhaoran+"-reward", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			g.announceSkill(a.Seat, kwJinZhaoran)
			if a.Option == "弃置一张牌" && len(a.Targets) == 1 && g.alive(a.Targets[0]) {
				g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Targets[0], Declared: kwJinZhaoran, AreaSeed: rand.Uint64()})
				return
			}
			g.draw(a.Seat, 1)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Option: "摸一张牌"}.base(spec)
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) && g.areaCardCount(target) > 0 {
					answer.Option, answer.Targets = "弃置一张牌", []int{target}
					break
				}
			}
			return answer, true
		},
	})
}

/* ---------- 王元姬 · 宴戏 ---------- */

func kwJinRegister2088() {
	registerPackSkill(kwJinYanxi, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, kwJinYanxi) || len(g.Deck)+len(g.Discard) < 2 {
				return nil
			}
			a := actionFor(kwJinYanxi, "", 0, "eligible")
			a.EligibleTargets = g.livingTargets(func(other int) bool { return other != seat && len(g.Players[other].Hand) > 0 })
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) != 1 || len(g.Players[targets[0]].Hand) == 0 {
				return promptError("宴戏须选择一名有手牌的其他角色")
			}
			target := targets[0]
			var deckCards []card
			for range 2 {
				c, ok := g.takeTop()
				if !ok {
					break
				}
				deckCards = append(deckCards, c)
			}
			if len(deckCards) != 2 {
				g.Deck = append(g.Deck, deckCards...)
				return promptError("牌堆不足两张")
			}
			hand := g.Players[target].Hand
			fromHand := hand[rand.IntN(len(hand))]
			g.Players[target].Hand = slices.DeleteFunc(g.Players[target].Hand, func(c card) bool { return c.ID == fromHand.ID })
			pool := append(deckCards, fromHand)
			rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
			g.kwJinAnnounce(seat, kwJinYanxi)
			g.askPrompt(promptSpec{Key: kwJinYanxi, Name: "宴戏", Seat: seat, Source: seat, Aim: target, CardID: fromHand.ID,
				Pool: pool, MinCards: 1, MaxCards: 1, Text: "猜测哪张牌来自目标手牌；猜对获得全部三张，猜错获得所选牌"})
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if m.Target < 0 {
				return 0, false
			}
			return 4 + 1.5/float64(len(g.Players[m.Target].Hand)), true
		},
	})
	registerPrompt(kwJinYanxi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != 1 || !g.alive(a.Seat) {
				return
			}
			var fromHand card
			for _, c := range a.Pool {
				if c.ID == a.CardID {
					fromHand = c
				}
			}
			if fromHand.ID == 0 {
				return
			}
			chosen := a.Cards[0]
			correct := chosen.ID == fromHand.ID
			p := &g.Players[a.Seat]
			if correct {
				g.receiveCards(a.Seat, a.Pool...)
				for _, c := range a.Pool {
					p.mark(fmt.Sprintf("kwj-yanxi-exempt:%d", c.ID), g.TurnNumber+1)
				}
				if g.alive(a.Aim) {
					g.afterHandLost(a.Aim)
					g.onCardLost(a.Aim, fromHand)
				}
				g.record("「宴戏」猜中来自手牌的牌，获得全部三张牌")
			} else {
				g.receiveCards(a.Seat, chosen)
				p.mark(fmt.Sprintf("kwj-yanxi-exempt:%d", chosen.ID), g.TurnNumber+1)
				if g.alive(a.Aim) {
					g.Players[a.Aim].Hand = append(g.Players[a.Aim].Hand, fromHand)
					kwJinHandRemember(&g.Players[a.Aim], fromHand)
				}
				for _, c := range a.Pool {
					if c.ID != chosen.ID && c.ID != fromHand.ID {
						g.Deck = append(g.Deck, c)
					}
				}
				g.record("「宴戏」未猜中，仅获得选中的牌，其余牌各归原处")
			}
			g.recordCombat(combatEvent{Type: "take", Source: a.Seat, Target: a.Aim, Skill: kwJinYanxi, Count: map[bool]int{false: 1, true: 3}[correct]})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			// 不读取 spec.CardID，避免电脑利用玩家不可见的答案。
			pool := slices.Clone(spec.Pool)
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
			answer := promptAnswer{}.base(spec)
			if len(pool) > 0 {
				answer.Cards = pool[:1]
			}
			return answer, true
		},
	})
	packOnDiscardExempt(func(g *room, seat, cardID int) bool {
		return g.Players[seat].Counters[fmt.Sprintf("kwj-yanxi-exempt:%d", cardID)] == g.TurnNumber+1
	})
}

/* ---------- 杜预 · 三陈 ---------- */

func kwJinSanchenTargets(g *room, seat int) []int {
	return g.livingTargets(func(target int) bool {
		return g.Players[seat].Counters[fmt.Sprintf("kwj-sanchen-block:%d", target)] != g.TurnNumber+1 &&
			len(g.Players[target].Hand)+len(g.Deck)+len(g.Discard) >= 3
	})
}

func kwJinRegister2089() {
	registerPackSkill(kwJinSanchen, packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, kwJinSanchen) {
				return nil
			}
			a := actionFor(kwJinSanchen, "", 0, "eligible")
			a.EligibleTargets = kwJinSanchenTargets(g, seat)
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(targets) != 1 || !slices.Contains(kwJinSanchenTargets(g, seat), targets[0]) {
				return promptError("三陈目标不合法")
			}
			target := targets[0]
			g.kwJinAnnounce(seat, kwJinSanchen)
			g.draw(target, 3)
			if len(g.Players[target].Hand)+len(g.Players[target].equipment()) < 3 {
				return promptError("三陈目标没有三张牌可弃")
			}
			g.askPrompt(promptSpec{Key: kwJinSanchen + "-discard", Name: "三陈", Seat: target, Source: seat, Aim: target,
				Equipment: true, MinCards: 3, MaxCards: 3, Text: "弃置三张牌；若类别均不同，你摸一张牌且杜预可再次发动三陈"})
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if m.Target < 0 || !g.sameTeam(t.seat, m.Target) && m.Target != t.seat {
				return 0, false
			}
			return 2.5, true
		},
	})
	registerPrompt(kwJinSanchen+"-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != 3 {
				return
			}
			types := map[string]bool{}
			for _, c := range a.Cards {
				types[cardType(c.Kind)] = true
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.record(g.battleLogName(a.Seat) + " 因「三陈」弃置三张牌")
			if len(types) != 3 || !g.alive(a.Source) {
				return
			}
			g.draw(a.Seat, 1)
			owner := &g.Players[a.Source]
			owner.UsedSkills = slices.DeleteFunc(owner.UsedSkills, func(id string) bool { return id == kwJinSanchen })
			owner.mark(fmt.Sprintf("kwj-sanchen-block:%d", a.Seat), g.TurnNumber+1)
			g.record("「三陈」弃置牌类别均不同，目标摸一张牌且本技能视为未发动")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			p := &g.Players[spec.Seat]
			pool := append(slices.Clone(p.Hand), p.equipment()...)
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			answer := promptAnswer{}.base(spec)
			if g.sameTeam(spec.Seat, spec.Source) || spec.Seat == spec.Source {
				var chosen []card
				used := map[string]bool{}
				for _, c := range pool {
					t := cardType(c.Kind)
					if !used[t] {
						chosen, used[t] = append(chosen, c), true
					}
				}
				if len(chosen) == 3 {
					answer.Cards = chosen
					return answer, true
				}
			}
			answer.Cards = pool[:min(3, len(pool))]
			return answer, true
		},
	})
}

/* ---------- 张春华 · 慧识 / 清冷 ---------- */

func kwJinRegister2090() {
	registerPackSkill(kwJinHuishi, packSkill{
		Draw: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, kwJinHuishi) {
				return nil
			}
			return []skillAction{actionFor(kwJinHuishi, "draw", 0, "")}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			x := len(g.Deck) % 10
			g.AwaitingDraw, g.DrawCount = false, 0
			g.kwJinAnnounce(seat, kwJinHuishi)
			var pool []card
			for range x {
				c, ok := g.takeTop()
				if !ok {
					break
				}
				pool = append(pool, c)
			}
			if len(pool) > 0 {
				kwJinPrivateCards(g, seat, "慧识观看：", pool)
			}
			count := len(pool) / 2
			if count == 0 {
				g.Deck = append(slices.Clone(pool), g.Deck...)
				kwJinTuxiContinue(g, seat)
				return nil
			}
			g.askPrompt(promptSpec{Key: kwJinHuishi + "-gain", Name: "慧识", Seat: seat, Source: seat, Pool: pool,
				MinCards: count, MaxCards: count, Text: fmt.Sprintf("选择其中 %d 张牌获得，其余牌置于牌堆底", count)})
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			count := len(g.Deck) % 10 / 2
			return float64(count) * 1.2, count >= 2
		},
	})
	registerPrompt(kwJinHuishi+"-gain", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != len(a.Pool)/2 {
				kwJinTuxiContinue(g, a.Seat)
				return
			}
			chosen := make(map[int]bool)
			for _, c := range a.Cards {
				chosen[c.ID] = true
			}
			var rest []card
			for _, c := range a.Pool {
				if !chosen[c.ID] {
					rest = append(rest, c)
				}
			}
			g.receiveCards(a.Seat, a.Cards...)
			slices.Reverse(rest)
			g.Deck = append(rest, g.Deck...)
			g.record(fmt.Sprintf("「慧识」获得 %d 张牌，其余 %d 张置于牌堆底", len(a.Cards), len(rest)))
			kwJinTuxiContinue(g, a.Seat)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			pool := slices.Clone(spec.Pool)
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
			return promptAnswer{Cards: pool[:len(spec.Pool)/2]}.base(spec), true
		},
	})

	packOn("end", kwJinQingleng, func(g *room, seat int) []promptSpec {
		x := len(g.Deck) % 10
		if g.Players[seat].HP+len(g.Players[seat].Hand) < x {
			return nil
		}
		var specs []promptSpec
		for owner := range g.seatCount() {
			if !g.alive(owner) || !g.hasSkill(owner, kwJinQingleng) {
				continue
			}
			ids := skillCardIDs(g.Players[owner].handAndGear(), func(c card) bool { return true })
			if len(ids) == 0 {
				continue
			}
			specs = append(specs, promptSpec{Key: kwJinQingleng, Name: "清冷", Seat: owner, Source: owner, Aim: seat,
				Equipment: true, AllowedCards: ids, MinCards: 1, MaxCards: 1, Skip: true,
				Text: "可将一张牌当无距离限制的冰杀对当前回合角色使用；首次对其发动时摸一张牌"})
		}
		return specs
	})
	registerPrompt(kwJinQingleng, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwJinQingleng) || !g.alive(a.Aim) {
				return
			}
			if g.Players[a.Aim].HP+len(g.Players[a.Aim].Hand) < len(g.Deck)%10 {
				return
			}
			cost := a.Cards[0]
			g.takeSkillCards(a.Seat, a.Cards)
			g.kwJinAnnounce(a.Seat, kwJinQingleng)
			key := "kwj-qingleng-first:" + strconv.Itoa(a.Aim)
			if g.Players[a.Seat].Counters[key] == 0 {
				g.Players[a.Seat].mark(key, 1)
				g.draw(a.Seat, 1)
			}
			played := card{Kind: "slash", Suit: cost.suit(), Rank: cost.rank(), ConvertedBy: kwJinQingleng, UseFlags: kwJinIceSlashFlag}
			if err := g.playEffectiveCard(a.Seat, move{Action: "play", Target: a.Aim, Targets: []int{a.Aim}}, played, nil); err != nil {
				g.record("「清冷」使用冰杀失败：" + err.Error())
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			if g.sameTeam(spec.Seat, spec.Aim) {
				return answer, true
			}
			costs := kwJinLowestCards(g, spec.Seat, true, spec.AllowedCards, 1)
			if len(costs) == 1 {
				answer.Declined, answer.Cards = false, costs
			}
			return answer, true
		},
	})
	packOnCardNoRange(func(g *room, seat int, c card) bool { return c.ConvertedBy == kwJinQingleng })
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.SlashCard == nil || e.SlashCard.UseFlags&kwJinIceSlashFlag == 0 || e.Source < 0 || e.Target < 0 ||
			len(g.Players[e.Target].handAndGear()) < 2 {
			return false, nil
		}
		return false, []promptSpec{{Key: kwJinQingleng + "-ice", Name: "冰杀", Seat: e.Source, Source: e.Source, Aim: e.Target, Skip: true,
			Text: "可防止此次伤害，然后依次弃置目标两张牌"}}
	})
	registerPrompt(kwJinQingleng+"-ice", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Aim) {
				return
			}
			g.packCancelDamage()
			g.recordCombat(combatEvent{Type: "blocked", Source: a.Seat, Target: a.Aim, Skill: kwJinQingleng, Detail: "冰杀防止伤害"})
			for range 2 {
				if !g.randomDiscard(a.Seat, a.Aim) {
					break
				}
			}
			g.record("「冰杀」防止伤害并弃置目标至多两张牌")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: g.sameTeam(spec.Seat, spec.Aim)}.base(spec), true
		},
	})
}

/* ---------- 羊徽瑜 · 慈威 / 才媛 ---------- */

func kwJinCiweiSpecs(g *room, user int, kind, tag string, useID, aim, oldHP, oldDrunk int) []promptSpec {
	var specs []promptSpec
	for owner := range g.seatCount() {
		if owner == user || !g.alive(owner) || !g.hasSkill(owner, kwJinCiwei) {
			continue
		}
		ids := skillCardIDs(g.Players[owner].handAndGear(), func(c card) bool { return true })
		if len(ids) == 0 {
			continue
		}
		cardID := useID
		if tag == "basic" {
			cardID = oldDrunk
		}
		specs = append(specs, promptSpec{Key: kwJinCiwei, Name: "慈威", Seat: owner, Source: user, Aim: aim,
			CardKind: kind, Tag: tag, CardID: cardID, Amount: oldHP,
			Equipment: true, AllowedCards: ids, MinCards: 1, MaxCards: 1, Skip: true,
			Text: "其他角色在其回合内使用第二张【" + cardByID(kind).Name + "】，可弃置一张牌令此牌无效"})
	}
	return specs
}

func kwJinCiweiCancelled(p *player, tag string, useID int) bool {
	if tag == "basic" {
		return p.Counters["kwj-ciwei-cancel-basic"] == 1
	}
	if tag == "slash" {
		return p.Counters["kwj-ciwei-cancel-slash:"+strconv.Itoa(useID)] != 0
	}
	return p.Counters["kwj-ciwei-cancel-trick"] == 1
}

func kwJinRegister2091() {
	packOnCardUsed(func(g *room, seat int, c card) {
		if g.KingdomWar == nil || seat < 0 || seat >= g.seatCount() {
			return
		}
		p := &g.Players[seat]
		wasHand := kwJinHandKnown(p, c.ID)
		if c.Material != nil {
			for _, material := range *c.Material {
				wasHand = wasHand || kwJinHandKnown(p, material.ID)
			}
		}
		if !g.Pending {
			kwJinQuanbianUsed(g, seat, c, wasHand)
			kwJinZhaoranLost(g, seat, c, wasHand)
		}
		kwJinHandForget(p, c.ID)
		if c.Material != nil {
			for _, material := range *c.Material {
				kwJinHandForget(p, material.ID)
			}
		}
		if g.Turn == seat {
			p.mark("kwj-ciwei-count", p.Counters["kwj-ciwei-count"]+1)
			if p.Counters["kwj-ciwei-count"] == 2 && (c.Kind == "peach" || c.Kind == "analeptic") {
				specs := kwJinCiweiSpecs(g, seat, c.Kind, "basic", 0, seat, p.HP, map[bool]int{false: 0, true: 1}[p.Drunk])
				g.startPromptChain(specs)
			}
		}
		kwJinZhuoshengUsed(g, seat, c)
		kwJinUpdateYingshi(g)
	})
	packOnSlashDivert(func(g *room, source, target int, used *card, damage int) bool {
		if used == nil || g.Turn != source || g.Players[source].Counters["kwj-ciwei-count"] != 2 {
			return false
		}
		useID := used.UseID
		mark := "kwj-ciwei-slash-prompt:" + strconv.Itoa(useID)
		if g.Players[source].Counters[mark] != 0 {
			return false
		}
		specs := kwJinCiweiSpecs(g, source, used.Kind, "slash", useID, target, 0, 0)
		if len(specs) == 0 {
			return false
		}
		g.Players[source].mark(mark, 1)
		g.PendingQueue = append([]pendingState{{Kind: "slash-target", Source: source, Target: target, Card: used, Damage: damage,
			SlashDrunk: g.LastSlashDrunk, Prompted: true}}, g.PendingQueue...)
		g.startPromptChain(specs)
		return true
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		p := &g.Players[source]
		if g.Turn != source || p.Counters["kwj-ciwei-count"] != 2 || p.Counters["kwj-ciwei-trick-prompt"] == g.TurnNumber+1 {
			return false
		}
		specs := kwJinCiweiSpecs(g, source, kind, "trick", 0, target, 0, 0)
		if len(specs) == 0 {
			return false
		}
		p.mark("kwj-ciwei-trick-prompt", g.TurnNumber+1)
		g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind,
			DamageCard: g.LastDamageCard}}, g.PendingQueue...)
		g.startPromptChain(specs)
		return true
	})
	registerPrompt(kwJinCiwei, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) != 1 || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwJinCiwei) {
				return
			}
			user := &g.Players[a.Source]
			if kwJinCiweiCancelled(user, a.Tag, a.CardID) {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.kwJinAnnounce(a.Seat, kwJinCiwei)
			switch a.Tag {
			case "basic":
				user.mark("kwj-ciwei-cancel-basic", 1)
				if a.CardKind == "peach" {
					user.HP = a.Amount
				} else if a.CardKind == "analeptic" {
					user.Drunk = a.CardID != 0
				}
			case "slash":
				user.mark("kwj-ciwei-cancel-slash:"+strconv.Itoa(a.CardID), 1)
				g.PendingQueue = slices.DeleteFunc(g.PendingQueue, func(step pendingState) bool {
					return (step.Kind == "slash-target" || step.Kind == "slash-finish") && step.Card != nil && step.Card.UseID == a.CardID ||
						step.Kind == "skill-prompt" && step.SkillPrompt != nil && step.SkillPrompt.Key == kwJinCiwei && step.SkillPrompt.Tag == "slash" && step.SkillPrompt.CardID == a.CardID
				})
			case "trick":
				user.mark("kwj-ciwei-cancel-trick", 1)
				g.PendingQueue = slices.DeleteFunc(g.PendingQueue, func(step pendingState) bool {
					return (step.Kind == "trick-start" || step.Kind == "trick-check" || step.Kind == "effect") && step.Source == a.Source && step.Declared == a.CardKind ||
						step.Kind == "skill-prompt" && step.SkillPrompt != nil && step.SkillPrompt.Key == kwJinCiwei && step.SkillPrompt.Tag == "trick"
				})
			}
			g.recordCombat(combatEvent{Type: "blocked", Source: a.Seat, Target: a.Source, Skill: kwJinCiwei, Detail: "令第二张牌无效"})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			if g.sameTeam(spec.Seat, spec.Source) {
				return answer, true
			}
			costs := kwJinLowestCards(g, spec.Seat, true, spec.AllowedCards, 1)
			if len(costs) == 1 {
				answer.Declined, answer.Cards = false, costs
			}
			return answer, true
		},
	})

	packOnDamagePoint(func(g *room, step pendingState, point int, fresh bool) bool {
		if fresh && step.Damage > 0 && kwJinHasRole(&g.Players[step.Target], "guo_2091") {
			g.Players[step.Target].mark("kwj-caiyuan-lost", 1)
		}
		return false
	})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Damage > 0 && step.Target >= 0 && kwJinHasRole(&g.Players[step.Target], "guo_2091") {
			g.Players[step.Target].mark("kwj-caiyuan-lost", 1)
		}
		return nil
	})
	packOnHPLoss(func(g *room, seat, count int) {
		if count > 0 && kwJinHasRole(&g.Players[seat], "guo_2091") {
			g.Players[seat].mark("kwj-caiyuan-lost", 1)
		}
	})
	packOn("end", kwJinCaiyuan, func(g *room, seat int) []promptSpec {
		if !kwJinHasRole(&g.Players[seat], "guo_2091") {
			return nil
		}
		return []promptSpec{{Key: kwJinCaiyuan, Name: "才媛", Seat: seat, Source: seat, Automatic: true}}
	})
	registerPrompt(kwJinCaiyuan, promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		lost := p.Counters["kwj-caiyuan-lost"] != 0
		delete(p.Counters, "kwj-caiyuan-lost")
		if !lost && g.alive(a.Seat) && g.hasSkill(a.Seat, kwJinCaiyuan) {
			g.announceSkill(a.Seat, kwJinCaiyuan)
			g.draw(a.Seat, 2)
			g.record(g.battleLogName(a.Seat) + " 的「才媛」摸两张牌")
		}
	}})
	packOnTurnReset(func(g *room, seat int) {
		p := &g.Players[seat]
		for key := range p.Counters {
			if strings.HasPrefix(key, "kwj-ciwei-") {
				delete(p.Counters, key)
			}
		}
	})
}

/* ---------- 变更副将共用流程 ---------- */

func kwJinRemainingHeroes(g *room, playableOnly bool) []string {
	used := make(map[string]bool)
	for seat := range g.seatCount() {
		p := &g.Players[seat]
		used[p.Role], used[p.SubRole] = true, true
		for _, soul := range p.IncarnationSkills {
			used[soul.Role] = true
		}
	}
	var ids []string
	for _, role := range roles {
		if role.Pack != "kingdom" || used[role.ID] || slices.Contains(g.DisabledHeroes, role.ID) || playableOnly && !kingdomWarImplemented[role.ID] {
			continue
		}
		ids = append(ids, role.ID)
	}
	return ids
}

func kwJinOfferChangeSub(g *room, seat int) {
	p := &g.Players[seat]
	if !g.alive(seat) || p.Counters["kwj-change-sub"] != 0 || p.SubRole == "" {
		return
	}
	kingdom := p.Faction
	if kingdom == "" {
		if main := roleByID(p.Role); main != nil {
			kingdom = main.Kingdom
		}
	}
	var candidates []string
	for _, id := range kwJinRemainingHeroes(g, true) {
		if role := roleByID(id); role != nil && role.Kingdom == kingdom {
			candidates = append(candidates, id)
		}
	}
	if len(candidates) == 0 {
		return
	}
	rand.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
	if len(candidates) > 3 {
		candidates = candidates[:3]
	}
	spec := promptSpec{Key: kwShuZhiman + "-change", Name: "变更副将", Seat: seat, Source: seat,
		CardKind: strings.Join(candidates, ","), Skip: true, Text: "可选择一名同势力武将变更副将（每局限一次）"}
	for _, id := range candidates {
		spec.Options = append(spec.Options, id+"·"+roleByID(id).Name)
	}
	g.queuePrompt(spec)
}

func kwJinRegister2092() {
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Source < 0 || e.Target < 0 || e.Source == e.Target || e.Amount <= 0 || !g.alive(e.Source) || !g.hasSkill(e.Source, kwShuZhiman) ||
			len(g.Players[e.Target].equipment())+len(g.Players[e.Target].Delayed) == 0 {
			return false, nil
		}
		return false, []promptSpec{{Key: kwShuZhiman, Name: "制蛮", Seat: e.Source, Source: e.Source, Aim: e.Target, Skip: true,
			Text: "可防止此伤害并获得目标场上一张牌；若与其同势力，其可变更副将（限一次）"}}
	})
	registerPrompt(kwShuZhiman, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwShuZhiman) || !g.alive(a.Aim) {
				return
			}
			pool := append(g.Players[a.Aim].equipment(), g.Players[a.Aim].Delayed...)
			if len(pool) == 0 {
				return
			}
			g.packCancelDamage()
			delete(g.Players[a.Aim].Counters, "kwj-yimie-heal")
			g.kwJinAnnounce(a.Seat, kwShuZhiman)
			g.recordCombat(combatEvent{Type: "blocked", Source: a.Seat, Target: a.Aim, Skill: kwShuZhiman, Detail: "制蛮防止伤害"})
			g.askPrompt(promptSpec{Key: kwShuZhiman + "-take", Name: "制蛮", Seat: a.Seat, Source: a.Seat, Aim: a.Aim,
				Pool: pool, MinCards: 1, MaxCards: 1, Text: "选择目标场上的一张牌获得"})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			accept := g.sameTeam(spec.Seat, spec.Aim)
			if !accept {
				for _, c := range g.Players[spec.Aim].equipment() {
					accept = accept || aiCardValue(c) >= 8
				}
			}
			return promptAnswer{Declined: !accept}.base(spec), true
		},
	})
	registerPrompt(kwShuZhiman+"-take", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != 1 || !g.alive(a.Aim) || !g.removeAreaCard(a.Aim, a.Cards[0]) {
				return
			}
			c := a.Cards[0]
			g.receiveCards(a.Seat, c)
			g.onCardLost(a.Aim, c)
			g.recordCombat(combatEvent{Type: "give", Source: a.Aim, Target: a.Seat, Skill: kwShuZhiman, Count: 1})
			if g.kingdomWarSameTeam(a.Seat, a.Aim) {
				kwJinOfferChangeSub(g, a.Aim)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			pool := slices.Clone(spec.Pool)
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(b) - aiCardValue(a) })
			return promptAnswer{Cards: pool[:1]}.base(spec), true
		},
	})
	registerPrompt(kwShuZhiman+"-change", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			if a.Declined || p.Counters["kwj-change-sub"] != 0 {
				return
			}
			id, _, _ := strings.Cut(a.Option, "·")
			newRole := roleByID(id)
			if newRole == nil || !slices.Contains(strings.Split(a.CardKind, ","), id) {
				return
			}
			oldSub := p.SubRole
			if old := roleByID(oldSub); old != nil {
				for _, skill := range old.Skills {
					p.PrelightSkills = slices.DeleteFunc(p.PrelightSkills, func(id string) bool { return id == skill.ID })
				}
			}
			p.SubRole = id
			p.mark("kwj-change-sub", 1)
			if !p.SubRevealed {
				for _, skill := range newRole.Skills {
					p.PrelightSkills = append(p.PrelightSkills, skill.ID)
				}
			}
			if main := roleByID(p.Role); main != nil {
				p.MaxHP, _ = kingdomWarMaxHP(main, newRole)
				p.HP = min(p.HP, p.MaxHP)
			}
			if p.SubRevealed {
				g.record(fmt.Sprintf("%s 的副将由 %s 变更为 %s", p.Name, roleByID(oldSub).Name, newRole.Name))
				g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Role: id, Skill: kwShuZhiman, Detail: "变更副将"})
			} else {
				g.record(p.Name + " 变更了一张暗置副将")
				g.PrivateLog = append(g.PrivateLog, privateLogEntry{Seat: a.Seat, After: g.LogOffset + len(g.Log), Message: "你的新副将是 " + newRole.Name})
			}
			kwJinEnsureSouls(g, a.Seat)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: true}.base(spec), true
		},
	})

	registerPackSkill(kwShuSanyao, packSkill{
		Once: true, Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, kwShuSanyao) || len(p.handAndGear()) == 0 {
				return nil
			}
			a := actionFor(kwShuSanyao, "", 1, "eligible")
			a.Equipment = true
			a.EligibleTargets = g.livingTargets(func(other int) bool {
				return other != seat && (len(g.Players[other].Hand) > len(p.Hand) || g.Players[other].HP > p.HP)
			})
			if len(a.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{a}
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			if len(selected) != 1 || len(targets) != 1 {
				return promptError("散谣须弃置一张牌并选择一名目标")
			}
			p, target := &g.Players[seat], targets[0]
			if target == seat || len(g.Players[target].Hand) <= len(p.Hand) && g.Players[target].HP <= p.HP {
				return promptError("散谣目标的手牌数或体力值须大于你")
			}
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.damage(seat, target, 1, "skill")
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			if len(selected) != 1 || m.Target < 0 || g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			score := t.attackValue(m.Target, 1) - .45*float64(aiCardValue(selected[0]))
			return score, score > 1
		},
	})
}

/* ---------- 陆抗 · 恪守 / 筑围 ---------- */

func kwJinKeshouPair(g *room, seat int, cards []card) bool {
	return len(cards) == 2 && g.colorOf(seat, cards[0]) == g.colorOf(seat, cards[1])
}

func kwJinRegister2093() {
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Target < 0 || e.Amount <= 0 || !g.alive(e.Target) || !g.hasSkill(e.Target, kwWuKeshou) {
			return false, nil
		}
		p := &g.Players[e.Target]
		var ids []int
		pool := p.handAndGear()
		for i, c := range pool {
			for _, other := range pool[i+1:] {
				if g.colorOf(e.Target, c) == g.colorOf(e.Target, other) {
					ids = append(ids, c.ID, other.ID)
				}
			}
		}
		if len(ids) == 0 {
			return false, nil
		}
		slices.Sort(ids)
		ids = slices.Compact(ids)
		return false, []promptSpec{{Key: kwWuKeshou, Name: "恪守", Seat: e.Target, Source: e.Source, Aim: e.Target, Amount: e.Amount,
			Equipment: true, AllowedCards: ids, MinCards: 2, MaxCards: 2, Skip: true,
			Text: "可弃置两张颜色相同的牌，令此伤害-1；若没有其他同势力角色，判定为红色则摸一张牌"}}
	})
	registerPrompt(kwWuKeshou, promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			if !a.Declined && !kwJinKeshouPair(g, a.Seat, a.Cards) {
				return promptError("恪守须弃置两张颜色相同的牌")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !kwJinKeshouPair(g, a.Seat, a.Cards) || !g.hasSkill(a.Seat, kwWuKeshou) {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.kwJinAnnounce(a.Seat, kwWuKeshou)
			g.packReduceDamage(1)
			stillDamage := slices.ContainsFunc(g.PendingQueue, func(step pendingState) bool { return step.Kind == "damage-final" && step.Target == a.Seat })
			if !stillDamage {
				delete(g.Players[a.Seat].Counters, "kwj-yimie-heal")
			}
			alone := !g.hasOtherSeat(a.Seat, func(other int) bool { return g.kingdomWarSameTeam(a.Seat, other) })
			if alone {
				judged, ok := g.judge(a.Seat, "red")
				if ok {
					red := g.isRed(a.Seat, judged)
					g.finishJudge(a.Seat, judged)
					g.record(fmt.Sprintf("「恪守」判定为%s", map[bool]string{true: "红色", false: "黑色"}[red]))
					if red {
						g.draw(a.Seat, 1)
					}
				}
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Declined: true}.base(spec)
			pool := g.Players[spec.Seat].handAndGear()
			slices.SortStableFunc(pool, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
			for i, c := range pool {
				for _, other := range pool[i+1:] {
					if g.colorOf(spec.Seat, c) == g.colorOf(spec.Seat, other) {
						answer.Declined, answer.Cards = false, []card{c, other}
						return answer, true
					}
				}
			}
			return answer, true
		},
	})
	packOnJudgeDone(func(g *room, seat int, judged card) bool {
		if !g.alive(seat) || !g.hasSkill(seat, kwWuZhuwei) || !isDamageCard(judged.Kind) {
			return false
		}
		spec := promptSpec{Key: kwWuZhuwei, Name: "筑围", Seat: seat, Source: seat, Aim: g.Turn, Pool: []card{judged},
			Options: []string{"仅获得判定牌"}, OptionCards: map[string]int{"仅获得判定牌": 0}, Skip: true,
			Text: "可获得此判定牌，并可令当前回合角色本回合手牌上限与杀次数各+1"}
		if g.Turn >= 0 && g.alive(g.Turn) {
			spec.Options = append(spec.Options, "获得并增益当前回合角色")
			spec.OptionCards["获得并增益当前回合角色"] = 0
		}
		g.queuePrompt(spec)
		return true
	})
	registerPrompt(kwWuZhuwei, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Pool) != 1 {
				return
			}
			judged := a.Pool[0]
			if a.Declined {
				g.putInDiscard(judged)
				g.luoying(a.Seat, judged)
				return
			}
			g.kwJinAnnounce(a.Seat, kwWuZhuwei)
			g.receiveCards(a.Seat, judged)
			g.recordCombat(combatEvent{Type: "take", Source: a.Seat, Target: a.Seat, Skill: kwWuZhuwei, Card: judged.Kind, Suit: judged.suit(), Rank: judged.rank()})
			if a.Option == "获得并增益当前回合角色" && g.alive(a.Aim) {
				p := &g.Players[a.Aim]
				p.mark("kwj-zhuwei-hand", g.TurnNumber+1)
				p.ExtraSlash++
				g.record(fmt.Sprintf("「筑围」令 %s 本回合手牌上限+1、杀次数+1", g.battleLogName(a.Aim)))
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Option: "仅获得判定牌"}.base(spec)
			if g.sameTeam(spec.Seat, spec.Aim) && slices.Contains(spec.Options, "获得并增益当前回合角色") {
				answer.Option = "获得并增益当前回合角色"
			}
			return answer, true
		},
	})
	packOnHandLimit(func(g *room, seat int) int {
		if g.Players[seat].Counters["kwj-zhuwei-hand"] == g.TurnNumber+1 {
			return 1
		}
		return 0
	})
}

/* ---------- 左慈 · 役鬼 / 汲魂 ---------- */

func kwJinAddSouls(g *room, seat, count int) {
	p := &g.Players[seat]
	var added []string
	for range count {
		candidates := kwJinRemainingHeroes(g, false)
		if len(candidates) == 0 {
			break
		}
		id := candidates[rand.IntN(len(candidates))]
		role := roleByID(id)
		soul := incarnationSkillCard{Role: id}
		if len(role.Skills) > 0 {
			soul.Skill = role.Skills[0].ID
		}
		p.IncarnationSkills = append(p.IncarnationSkills, soul)
		added = append(added, role.Name)
	}
	if len(added) > 0 {
		g.record(fmt.Sprintf("%s 将剩余武将牌堆的 %d 张武将牌暗置为魂", g.battleLogName(seat), len(added)))
		g.PrivateLog = append(g.PrivateLog, privateLogEntry{Seat: seat, After: g.LogOffset + len(g.Log),
			Message: "你获得魂：" + strings.Join(added, "、") + "（仅自己可见）"})
	}
}

func kwJinEnsureSouls(g *room, seat int) {
	p := &g.Players[seat]
	if !kwJinHasRole(p, "guo_2094") || p.Counters["kwj-yigui-init"] != 0 || !g.kingdomWarRoleRevealed(p, "guo_2094") {
		return
	}
	p.mark("kwj-yigui-init", 1)
	kwJinAddSouls(g, seat, 2)
	g.announceSkill(seat, kwQunYigui)
}

func kwJinYiguiPlayed(roleID, kind string) card {
	kingdom := ""
	if role := roleByID(roleID); role != nil {
		kingdom = role.Kingdom
	}
	return card{Kind: kind, Suit: "none", ConvertedBy: kwQunYigui, DelayedAs: "yigui:" + kingdom}
}

func kwJinYiguiResponseTarget(g *room, seat int, played card, action move) bool {
	target := -1
	switch g.PendingKind {
	case "duel", "tiaoxin":
		target = g.PendingSource
	case "luanwu":
		target = action.Target
	case "collateral", "blade":
		target = g.PendingAim
	case "dying":
		target = g.PendingAim
	}
	return target < 0 || kwJinSoulCanTarget(g, played, target)
}

func kwJinYiguiActions(g *room, seat int) []skillAction {
	if !g.hasSkill(seat, kwQunYigui) {
		return nil
	}
	p := &g.Players[seat]
	var kinds []string
	if g.Pending {
		switch g.PendingKind {
		case "strike", "archery":
			kinds = []string{"jink"}
		case "savage", "duel", "luanwu", "tiaoxin", "collateral", "blade":
			if !p.NoSlash {
				kinds = []string{"slash", "fire_slash", "thunder_slash"}
			}
		case "dying":
			kinds = []string{"peach"}
			if g.PendingAim == seat {
				kinds = append(kinds, "analeptic")
			}
		case "nullify":
			kinds = []string{"nullification"}
		}
	} else {
		kinds = []string{"slash", "fire_slash", "thunder_slash", "peach", "analeptic", "duel", "ex_nihilo", "snatch",
			"dismantlement", "collateral", "amazing_grace", "god_salvation", "savage_assault", "archery_attack", "fire_attack", "iron_chain"}
	}
	var actions []skillAction
	for _, soul := range p.IncarnationSkills {
		if roleByID(soul.Role) == nil {
			continue
		}
		for _, kind := range kinds {
			if p.Counters["kwj-yigui-kind:"+cardNameKey(kind)] == g.TurnNumber+1 {
				continue
			}
			played := kwJinYiguiPlayed(soul.Role, kind)
			choice := soul.Role + "|" + kind
			if g.Pending {
				if !kwJinYiguiResponseTarget(g, seat, played, move{Target: g.PendingSource}) {
					continue
				}
				a := actionFor(kwQunYigui, choice, 0, "")
				a.Name = "役鬼·" + roleByID(soul.Role).Name + "当【" + cardByID(kind).Name + "】"
				if g.PendingKind == "luanwu" {
					a.Aim = "eligible"
					for _, target := range g.chaosTargets(seat) {
						if kwJinSoulCanTarget(g, played, target) {
							a.EligibleTargets = append(a.EligibleTargets, target)
						}
					}
					if len(a.EligibleTargets) == 0 {
						continue
					}
				}
				actions = append(actions, a)
				continue
			}
			eligible, minTargets, maxTargets, ok := kwJinCardPlan(g, seat, played)
			if !ok {
				continue
			}
			if kind == "collateral" {
				seen := append(slices.Clone(eligible), []int{}...)
				for _, holder := range eligible {
					for _, victim := range g.collateralVictims(holder) {
						if kwJinSoulCanTarget(g, played, victim) && !slices.Contains(seen, victim) {
							seen = append(seen, victim)
						}
					}
				}
				eligible, minTargets, maxTargets = seen, 2, 2
			}
			a := actionFor(kwQunYigui, choice, 0, "")
			a.Name = "役鬼·" + roleByID(soul.Role).Name + "当【" + cardByID(kind).Name + "】"
			if maxTargets > 0 {
				a.Aim, a.EligibleTargets, a.Targets, a.MinTargets = "eligible", eligible, maxTargets, minTargets
			}
			actions = append(actions, a)
		}
	}
	return actions
}

func kwJinYiguiUse(g *room, seat int, action move, info skillAction, targets []int) error {
	roleID, kind, ok := strings.Cut(info.Choice, "|")
	if !ok {
		return promptError("役鬼须选择一张魂和一种牌")
	}
	p := &g.Players[seat]
	index := slices.IndexFunc(p.IncarnationSkills, func(soul incarnationSkillCard) bool { return soul.Role == roleID })
	key := "kwj-yigui-kind:" + cardNameKey(kind)
	if index < 0 || p.Counters[key] == g.TurnNumber+1 {
		return promptError("该魂已移去或此牌名本回合已使用")
	}
	played := kwJinYiguiPlayed(roleID, kind)
	if g.Pending {
		if !kwJinYiguiResponseTarget(g, seat, played, action) {
			return promptError("役鬼不能指定与该魂势力不同的角色")
		}
	} else {
		eligible, minTargets, maxTargets, valid := kwJinCardPlan(g, seat, played)
		if !valid {
			return promptError("当前不能使用这种牌")
		}
		if kind == "collateral" {
			if len(targets) != 2 || g.collateralVictim(seat, targets[0], targets[1]) != targets[1] ||
				!kwJinSoulCanTarget(g, played, targets[0]) || !kwJinSoulCanTarget(g, played, targets[1]) {
				return promptError("借刀杀人须选择合法持刀者和被杀目标")
			}
		} else {
			if len(targets) < minTargets || len(targets) > maxTargets {
				return promptError("役鬼目标数量不正确")
			}
			for _, target := range targets {
				if !slices.Contains(eligible, target) {
					return promptError("役鬼目标不合法")
				}
			}
		}
	}
	soul := p.IncarnationSkills[index]
	p.IncarnationSkills = slices.Delete(p.IncarnationSkills, index, index+1)
	p.mark(key, g.TurnNumber+1)
	g.record(g.battleLogName(seat) + " 移去一张魂，视为使用【" + cardByID(kind).Name + "】")
	restore := func(err error) error {
		if err != nil {
			p.IncarnationSkills = slices.Insert(p.IncarnationSkills, min(index, len(p.IncarnationSkills)), soul)
			delete(p.Counters, key)
		}
		return err
	}
	if g.Pending {
		if len(targets) > 0 {
			action.Target, action.Targets = targets[0], targets
		}
		if isSlashKind(kind) {
			return restore(g.resolveSkillSlashResponse(seat, action, played))
		}
		if kind == "nullification" {
			g.noteUsedCard(seat, played)
		}
		return restore(g.resolveDeclaredResponse(seat, action, played))
	}
	mv := move{Action: "play", Target: -1}
	if len(targets) > 0 {
		mv.Target, mv.Targets = targets[0], targets
	}
	return restore(g.playEffectiveCard(seat, mv, played, nil))
}

func kwJinRegister2094() {
	registerKingdomWarRevealGuard(func(g *room, seat int, secondary bool) error {
		p := &g.Players[seat]
		roleID, revealed := p.Role, p.MainRevealed
		if secondary {
			roleID, revealed = p.SubRole, p.SubRevealed
		}
		if roleID == "guo_2094" && !revealed && p.Counters["kwj-yigui-init"] == 0 {
			p.mark("kwj-yigui-init", 1)
			kwJinAddSouls(g, seat, 2)
		}
		return nil
	})
	packOn("prepare", kwQunYigui+"-reveal", func(g *room, seat int) []promptSpec {
		kwJinEnsureSouls(g, seat)
		return nil
	})
	registerPackSkill(kwQunYigui, packSkill{
		Keep: true, Respond: true,
		Actions: kwJinYiguiActions,
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			return kwJinYiguiUse(g, seat, action, info, targets)
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			_, kind, _ := strings.Cut(info.Choice, "|")
			if kind == "peach" {
				return 5, g.Players[t.seat].HP < g.Players[t.seat].MaxHP
			}
			if kind == "ex_nihilo" {
				return 7, true
			}
			if kind == "analeptic" {
				return 2, slices.ContainsFunc(g.Players[t.seat].Hand, func(c card) bool { return isSlashKind(c.Kind) })
			}
			if kind == "god_salvation" || kind == "amazing_grace" || kind == "savage_assault" || kind == "archery_attack" {
				return 4, true
			}
			if m.Target < 0 {
				return 0, false
			}
			if kind == "collateral" {
				for _, holder := range info.EligibleTargets {
					for _, victim := range g.collateralVictims(holder) {
						if !g.sameTeam(t.seat, victim) {
							m.Targets, m.Target = []int{holder, victim}, holder
							return 4.5, true
						}
					}
				}
				return 0, false
			}
			if !g.sameTeam(t.seat, m.Target) {
				m.Targets = []int{m.Target}
				return 4, true
			}
			return 0, false
		},
	})
	packOnTargetBlocked(func(g *room, seat int, played card, other int) bool {
		return strings.HasPrefix(played.DelayedAs, "yigui:") && !kwJinSoulCanTarget(g, played, other)
	})

	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Damage <= 0 || !g.alive(step.Target) || !g.hasSkill(step.Target, kwQunJihun) || len(kwJinRemainingHeroes(g, false)) == 0 {
			return nil
		}
		return []promptSpec{{Key: kwQunJihun, Name: "汲魂", Seat: step.Target, Source: step.Target, Skip: true,
			Text: "受到伤害后，可随机将剩余武将牌堆中的一张牌作为魂"}}
	})
	registerPrompt(kwQunJihun, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && g.alive(a.Seat) && g.hasSkill(a.Seat, kwQunJihun) {
				g.kwJinAnnounce(a.Seat, kwQunJihun)
				kwJinAddSouls(g, a.Seat, 1)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(spec), true },
	})
	packOnHeal(func(g *room, seat int) {
		if g.KingdomWar == nil || !g.Pending || g.PendingKind != "dying" || g.PendingAim != seat || g.Players[seat].HP <= 0 {
			return
		}
		for owner := range g.seatCount() {
			if owner != seat && g.alive(owner) && g.hasSkill(owner, kwQunJihun) && kwJinDifferentFaction(g, owner, seat) {
				g.queuePrompt(promptSpec{Key: kwQunJihun, Name: "汲魂", Seat: owner, Source: owner, Aim: seat, Skip: true,
					Text: "不同势力角色脱离濒死，可随机获得一张魂"})
			}
		}
	})
}

/* ---------- 石苞 · 擢升 ---------- */

func kwJinZhuoshengCard(c card, id int) bool {
	if c.ID == id {
		return true
	}
	return c.Material != nil && slices.ContainsFunc(*c.Material, func(material card) bool { return material.ID == id })
}

func kwJinZhuoshengSlash(g *room, seat int) bool {
	for _, c := range g.Players[seat].Hand {
		if isSlashKind(c.Kind) && g.Players[seat].Counters["kwj-zhuosheng:"+strconv.Itoa(c.ID)] != 0 {
			return true
		}
	}
	return false
}

func kwJinZhuoshengUsed(g *room, seat int, c card) {
	p := &g.Players[seat]
	var id int
	for key := range p.Counters {
		if !strings.HasPrefix(key, "kwj-zhuosheng:") {
			continue
		}
		candidate, _ := strconv.Atoi(strings.TrimPrefix(key, "kwj-zhuosheng:"))
		if kwJinZhuoshengCard(c, candidate) {
			id = candidate
			break
		}
	}
	if id == 0 {
		return
	}
	if isTrickKind(c.Kind) {
		p.mark("kwj-zhuosheng-active-trick", id)
		g.record("「擢升」允许此普通锦囊调整一个目标")
		return
	}
	delete(p.Counters, "kwj-zhuosheng:"+strconv.Itoa(id))
	switch {
	case isSlashKind(c.Kind):
		p.SlashUsed--
		g.record("「擢升」令此杀不计入使用次数")
	case isEquipKind(c.Kind):
		g.queuePrompt(promptSpec{Key: kwJinZhuosheng + "-draw", Name: "擢升", Seat: seat, Source: seat, Skip: true,
			Text: "使用了擢升装备牌，可摸一张牌"})
	}
}

func kwJinRegister2095() {
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Damage <= 0 || !g.alive(step.Target) {
			return nil
		}
		var specs []promptSpec
		for owner := range g.seatCount() {
			if g.alive(owner) && g.hasSkill(owner, kwJinZhuosheng) && g.kingdomWarSameTeam(owner, step.Target) {
				specs = append(specs, promptSpec{Key: kwJinZhuosheng, Name: "擢升", Seat: owner, Source: owner, Aim: step.Target, Skip: true,
					Text: "同势力角色受到伤害后，可令其摸一张牌；此牌在其下个结束阶段前获得类型效果"})
			}
		}
		return specs
	})
	registerPrompt(kwJinZhuosheng, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwJinZhuosheng) || !g.alive(a.Aim) {
				return
			}
			p := &g.Players[a.Aim]
			old := make(map[int]bool)
			for _, c := range p.Hand {
				old[c.ID] = true
			}
			g.kwJinAnnounce(a.Seat, kwJinZhuosheng)
			g.draw(a.Aim, 1)
			for _, c := range p.Hand {
				if !old[c.ID] {
					p.mark("kwj-zhuosheng:"+strconv.Itoa(c.ID), 1)
					g.record(fmt.Sprintf("「擢升」标记 %s 摸到的一张%s牌", g.battleLogName(a.Aim), cardByID(c.Kind).Type))
					break
				}
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(spec), true },
	})
	registerPrompt(kwJinZhuosheng+"-draw", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && g.alive(a.Seat) {
				g.draw(a.Seat, 1)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(spec), true },
	})
	packOnCardNoRange(func(g *room, seat int, c card) bool {
		if !isBasicKind(c.Kind) {
			return false
		}
		for key := range g.Players[seat].Counters {
			if strings.HasPrefix(key, "kwj-zhuosheng:") {
				id, _ := strconv.Atoi(strings.TrimPrefix(key, "kwj-zhuosheng:"))
				if kwJinZhuoshengCard(c, id) {
					return true
				}
			}
		}
		return false
	})
	packOnUnlimitedSlash(func(g *room, seat int) bool { return kwJinZhuoshengSlash(g, seat) })
	packOnTargetBlocked(func(g *room, seat int, played card, other int) bool {
		if !isSlashKind(played.Kind) || !kwJinZhuoshengSlash(g, seat) {
			return false
		}
		marked := false
		for key := range g.Players[seat].Counters {
			if strings.HasPrefix(key, "kwj-zhuosheng:") {
				id, _ := strconv.Atoi(strings.TrimPrefix(key, "kwj-zhuosheng:"))
				marked = marked || kwJinZhuoshengCard(played, id)
			}
		}
		p := &g.Players[seat]
		return !marked && p.SlashUsed >= 1+p.ExtraSlash && !g.hasSkill(seat, "paoxiao") && (p.Weapon == nil || p.Weapon.Kind != "crossbow")
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		p := &g.Players[source]
		id := p.Counters["kwj-zhuosheng-active-trick"]
		if id == 0 || g.LastDamageCard == nil || !kwJinZhuoshengCard(*g.LastDamageCard, id) {
			return false
		}
		delete(p.Counters, "kwj-zhuosheng-active-trick")
		delete(p.Counters, "kwj-zhuosheng:"+strconv.Itoa(id))
		used := *g.LastDamageCard
		var current []int
		seen := map[int]bool{}
		addCurrent := func(candidate int) {
			if candidate >= 0 && g.alive(candidate) && !seen[candidate] {
				seen[candidate] = true
				current = append(current, candidate)
			}
		}
		addCurrent(target)
		for _, step := range g.PendingQueue {
			if step.Source == source && step.Declared == kind && (step.Kind == "trick-check" || step.Kind == "trick-start" || step.Kind == "effect") {
				addCurrent(step.Target)
			}
		}
		spec := promptSpec{Key: kwJinZhuosheng + "-targets", Name: "擢升", Seat: source, Source: source, Aim: target,
			Tag: kind, CardID: id, Options: []string{"不调整"}, OptionTargets: map[string]int{"不调整": 0},
			Text: "可令此普通锦囊的目标+1或-1"}
		if len(current) > 0 {
			spec.Options = append(spec.Options, "目标-1")
			spec.OptionTargets["目标-1"] = 1
			spec.Eligible = append(spec.Eligible, current...)
		}
		if !slices.Contains([]string{"savage_assault", "archery_attack", "god_salvation", "amazing_grace"}, kind) {
			for _, candidate := range g.livingTargets(func(int) bool { return true }) {
				if seen[candidate] {
					continue
				}
				if resolved, err := g.cardTarget(source, used, candidate); err == nil && resolved == candidate {
					spec.Eligible = append(spec.Eligible, candidate)
				}
			}
			if len(spec.Eligible) > len(current) {
				spec.Options = append(spec.Options, "目标+1")
				spec.OptionTargets["目标+1"] = 1
			}
		}
		g.PendingQueue = append([]pendingState{{Kind: "trick-start", Source: source, Target: target, Aim: target, Declared: kind,
			DamageCard: g.LastDamageCard}}, g.PendingQueue...)
		g.askPrompt(spec)
		return true
	})
	registerPrompt(kwJinZhuosheng+"-targets", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Option == "不调整" || len(a.Targets) != 1 {
				return
			}
			chosen := a.Targets[0]
			if a.Option == "目标-1" {
				g.PendingQueue = slices.DeleteFunc(g.PendingQueue, func(step pendingState) bool {
					return step.Source == a.Source && step.Declared == a.Tag &&
						(step.Kind == "trick-check" || step.Kind == "trick-start" || step.Kind == "effect") &&
						(step.Target == chosen || step.Aim == chosen)
				})
				g.record("「擢升」令此锦囊减少一个目标")
				return
			}
			if a.Option == "目标+1" {
				for i, step := range g.PendingQueue {
					if step.Kind == "trick-start" && step.Source == a.Source && step.Target == a.Aim && step.Declared == a.Tag {
						g.PendingQueue = slices.Insert(g.PendingQueue, i+1, pendingState{Kind: "trick-start", Source: a.Source, Target: chosen, Aim: chosen,
							Declared: a.Tag, DamageCard: step.DamageCard})
						break
					}
				}
				g.record("「擢升」令此锦囊增加一个目标")
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{Option: "不调整"}.base(spec)
			if isDamageCard(spec.Tag) && g.sameTeam(spec.Seat, spec.Aim) && slices.Contains(spec.Options, "目标-1") {
				answer.Option, answer.Targets = "目标-1", []int{spec.Aim}
				return answer, true
			}
			if isDamageCard(spec.Tag) && slices.Contains(spec.Options, "目标+1") {
				for _, target := range spec.Eligible {
					if !slices.Contains([]int{spec.Aim}, target) && !g.sameTeam(spec.Seat, target) {
						answer.Option, answer.Targets = "目标+1", []int{target}
						break
					}
				}
			}
			return answer, true
		},
	})
	packOn("end", kwJinZhuosheng+"-expire", func(g *room, seat int) []promptSpec {
		for key := range g.Players[seat].Counters {
			if strings.HasPrefix(key, "kwj-zhuosheng:") {
				delete(g.Players[seat].Counters, key)
			}
		}
		return nil
	})
}

/* ---------- 司马伷 · 纳降 / 才望 ---------- */

func kwJinCaiwangResponse(g *room, responder int, response card) {
	if !g.Pending || g.PendingTarget != responder {
		return
	}
	other, used := -1, (*card)(nil)
	switch g.PendingKind {
	case "strike", "archery", "savage", "collateral", "blade":
		other = g.PendingSource
		used = g.LastDamageCard
		if used == nil {
			used = g.LastSlashCard
		}
	case "duel":
		other = g.PendingSource
		used = g.LastDamageCard
		for i := len(g.CombatEvents) - 2; i >= 0; i-- {
			event := g.CombatEvents[i]
			if event.Response && event.Source == other && isSlashKind(event.Card) {
				used = &card{Kind: event.Card, Suit: event.Suit}
				break
			}
		}
	case "nullify":
		if g.PendingNullJudge {
			return
		}
		if g.PendingNullCount > 0 {
			other, used = g.PendingNullCaster-1, g.PendingNullPlayed
		} else {
			other, used = g.PendingSource, g.LastDamageCard
		}
	default:
		return
	}
	if other < 0 || other >= g.seatCount() || used == nil || g.colorOf(responder, response) != g.colorOf(other, *used) {
		return
	}
	for _, owner := range []int{responder, other} {
		target := other
		if owner == other {
			target = responder
		}
		if !g.alive(owner) || !g.hasSkill(owner, kwJinCaiwang) || g.areaCardCount(target) == 0 {
			continue
		}
		gain := owner == responder && g.Players[owner].Counters["kwj-naxiang:"+strconv.Itoa(target)] != 0 ||
			owner != responder && g.Players[owner].Counters["kwj-naxiang:"+strconv.Itoa(target)] != 0
		g.queuePrompt(promptSpec{Key: kwJinCaiwang, Name: "才望", Seat: owner, Source: owner, Aim: target,
			Tag: map[bool]string{true: "gain", false: "discard"}[gain], Skip: true,
			Text: "响应牌颜色相同，可" + map[bool]string{true: "获得", false: "弃置"}[gain] + "对方一张牌"})
	}
}

func kwJinRegister2096() {
	lockedSkills[kwJinNaxiang] = true
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		if step.Damage <= 0 || step.Source < 0 || step.Source == step.Target {
			return nil
		}
		for _, pair := range [][2]int{{step.Source, step.Target}, {step.Target, step.Source}} {
			owner, other := pair[0], pair[1]
			if g.alive(owner) && g.hasSkill(owner, kwJinNaxiang) {
				g.Players[owner].mark("kwj-naxiang:"+strconv.Itoa(other), 1)
				g.announceSkill(owner, kwJinNaxiang)
			}
		}
		return nil
	})
	registerPrompt(kwJinCaiwang, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwJinCaiwang) || !g.alive(a.Aim) || g.areaCardCount(a.Aim) == 0 {
				return
			}
			g.kwJinAnnounce(a.Seat, kwJinCaiwang)
			declared := "dismantlement"
			if a.Tag == "gain" && g.Players[a.Seat].Counters["kwj-naxiang:"+strconv.Itoa(a.Aim)] != 0 {
				declared = "snatch"
			}
			g.setPending(pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: a.Aim, Declared: declared, AreaSeed: rand.Uint64()})
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			gain := spec.Tag == "gain"
			accept := gain && g.sameTeam(spec.Seat, spec.Aim) || !gain && !g.sameTeam(spec.Seat, spec.Aim)
			if gain && !g.sameTeam(spec.Seat, spec.Aim) {
				accept = true
			}
			return promptAnswer{Declined: !accept}.base(spec), true
		},
	})
	packOnTurnReset(func(g *room, seat int) {
		for key := range g.Players[seat].Counters {
			if strings.HasPrefix(key, "kwj-naxiang:") {
				delete(g.Players[seat].Counters, key)
			}
		}
	})
}

/* ---------- 卞夫人 · 约俭 / 挽危 ---------- */

func kwJinYuejianTarget(g *room, source, target int) {
	if g.Turn == source && kwJinRevealed(&g.Players[source]) && kwJinDifferentFaction(g, source, target) {
		g.Players[source].mark("kwj-yuejian-attack", g.TurnNumber+1)
	}
}

func kwJinWanweiActor(g *room, seat int) int {
	if g.PendingKind == "area-pick" && g.PendingAim == seat && g.PendingSource != seat {
		return g.PendingSource
	}
	if len(g.CombatEvents) == 0 {
		return -1
	}
	event := g.CombatEvents[len(g.CombatEvents)-1]
	if event.Type == "give" && event.Source == seat && event.Target != seat {
		return event.Target
	}
	if event.Type == "discard" && event.Target == seat && event.Source != seat {
		return event.Source
	}
	return -1
}

func kwJinWanweiLoss(g *room, seat int, c card) {
	if !g.alive(seat) || !g.hasSkill(seat, kwWeiWanwei) || packTurnMark(g, seat, "kwj-wanwei") {
		return
	}
	actor := kwJinWanweiActor(g, seat)
	if actor < 0 || actor >= g.seatCount() || actor == seat || !g.alive(actor) {
		return
	}
	g.queuePrompt(promptSpec{Key: kwWeiWanwei, Name: "挽危", Seat: seat, Source: actor, Aim: seat, Pool: []card{c}, Skip: true,
		Text: "你的牌被其他角色弃置或获得，可从牌堆获得一张同名牌；没有则摸一张牌"})
}

func kwJinRegister2097() {
	lockedSkills[kwWeiYuejian] = true
	packOnSlashTargeted(func(g *room, source, target int, used *card) []promptSpec {
		kwJinYuejianTarget(g, source, target)
		return nil
	})
	packOnTrickDivert(func(g *room, source, target int, kind string) bool {
		kwJinYuejianTarget(g, source, target)
		return false
	})
	packOn("discard", kwWeiYuejian, func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !kwJinRevealed(p) || p.Counters["kwj-yuejian-attack"] == g.TurnNumber+1 {
			return nil
		}
		for owner := range g.seatCount() {
			if g.alive(owner) && g.hasSkill(owner, kwWeiYuejian) && g.kingdomWarSameTeam(owner, seat) {
				return []promptSpec{{Key: kwWeiYuejian, Name: "约俭", Seat: seat, Source: owner, Automatic: true}}
			}
		}
		return nil
	})
	registerPrompt(kwWeiYuejian, promptHandler{Resolve: func(g *room, a promptAnswer) {
		g.Players[a.Seat].mark("kwj-yuejian", g.TurnNumber+1)
		g.announceSkill(a.Source, kwWeiYuejian)
		g.record(g.battleLogName(a.Seat) + " 的「约俭」令本回合手牌上限等于体力上限")
	}})
	packOnHandLimit(func(g *room, seat int) int {
		p := &g.Players[seat]
		if p.Counters["kwj-yuejian"] != g.TurnNumber+1 {
			return 0
		}
		clone := *g
		clone.Players = g.Players
		clone.Players[seat].Counters = maps.Clone(p.Counters)
		delete(clone.Players[seat].Counters, "kwj-yuejian")
		base := clone.handLimitFor(seat)
		return p.MaxHP - base
	})
	registerPrompt(kwWeiWanwei, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwWeiWanwei) || len(a.Pool) != 1 || packMarkTurn(g, a.Seat, "kwj-wanwei") {
				return
			}
			kind := cardNameKey(a.Pool[0].physical().Kind)
			var matches []int
			for i, c := range g.Deck {
				if cardNameKey(c.Kind) == kind {
					matches = append(matches, i)
				}
			}
			g.kwJinAnnounce(a.Seat, kwWeiWanwei)
			if len(matches) == 0 {
				g.draw(a.Seat, 1)
				g.record("「挽危」牌堆没有同名牌，改为摸一张牌")
				return
			}
			index := matches[rand.IntN(len(matches))]
			c := g.Deck[index]
			g.Deck = slices.Delete(g.Deck, index, index+1)
			g.receiveCards(a.Seat, c)
			g.recordCombat(combatEvent{Type: "take", Source: a.Seat, Target: a.Seat, Skill: kwWeiWanwei, Count: 1})
			g.record("「挽危」从牌堆获得一张同名牌")
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(spec), true },
	})
}

/* ---------- 国战军令共用流程 ---------- */

var kwJinMilitaryOrders = []string{
	"本回合不能使用或打出手牌且所有非锁定技失效",
	"失去1点体力",
	"摸一张牌，然后交给发起者两张牌",
	"对发起者指定的一名角色造成1点伤害",
	"叠置武将牌且本回合回复体力时取消之",
	"保留一张手牌和一张装备区里的牌，弃置其余的牌",
}

func kwJinMilitaryOption(id int) string {
	return strconv.Itoa(id) + ". " + kwJinMilitaryOrders[id-1]
}

func kwJinMilitarySelect(g *room, initiator, executor int, options []int, tag string, context int) {
	spec := promptSpec{Key: "kwj-military-select", Name: "军令", Seat: initiator, Source: initiator, Aim: executor,
		Tag: tag, CardID: context, Text: "选择一项军令令目标决定是否执行"}
	for _, id := range options {
		spec.Options = append(spec.Options, kwJinMilitaryOption(id))
	}
	g.askPrompt(spec)
}

func kwJinMilitaryRandom(g *room, initiator, executor int, tag string, context int) {
	if !g.alive(initiator) || !g.alive(executor) {
		return
	}
	perm := rand.Perm(len(kwJinMilitaryOrders))
	kwJinMilitarySelect(g, initiator, executor, []int{perm[0] + 1, perm[1] + 1}, tag, context)
}

func kwJinMilitaryAskExecute(g *room, initiator, executor, order int, tag string, context int) {
	spec := promptSpec{Key: "kwj-military-execute", Name: "军令", Seat: executor, Source: initiator, Aim: executor,
		Amount: order, Tag: tag, CardID: context, Options: []string{"执行"}, Skip: true,
		Text: "是否执行军令：" + kwJinMilitaryOrders[order-1]}
	g.askPrompt(spec)
}

func kwJinMilitaryDoneLater(g *room, initiator, executor, order int, tag string, context int, executed bool) {
	if g.Phase != playing {
		return
	}
	if g.Pending || len(g.PendingQueue) > 0 {
		seat := initiator
		if !g.alive(seat) {
			seat = executor
		}
		spec := promptSpec{Key: "kwj-military-done", Name: "军令", Seat: seat, Source: initiator, Aim: executor,
			Amount: order, Tag: tag, CardID: context, CardKind: strconv.FormatBool(executed), Automatic: true, AllowDead: true}
		g.PendingQueue = append(g.PendingQueue, pendingState{Kind: "skill-prompt", SkillPrompt: &spec})
		return
	}
	kwJinMilitaryComplete(g, initiator, executor, order, tag, context, executed)
}

func kwJinMilitaryApply(g *room, initiator, executor, order int, tag string, context int) {
	if !g.alive(executor) {
		kwJinMilitaryComplete(g, initiator, executor, order, tag, context, false)
		return
	}
	p := &g.Players[executor]
	g.record(fmt.Sprintf("%s 执行军令：%s", g.battleLogName(executor), kwJinMilitaryOrders[order-1]))
	switch order {
	case 1:
		p.YijueTurn = g.TurnNumber + 1
	case 2:
		g.loseHP(executor, 1)
	case 3:
		g.draw(executor, 1)
		if len(p.Hand) < 2 || !g.alive(initiator) {
			kwJinMilitaryComplete(g, initiator, executor, order, tag, context, false)
			return
		}
		g.askPrompt(promptSpec{Key: "kwj-military-give", Name: "军令", Seat: executor, Source: initiator, Aim: executor,
			Amount: order, Tag: tag, CardID: context, MinCards: 2, MaxCards: 2, Text: "选择两张手牌交给军令发起者"})
		return
	case 4:
		if !g.alive(initiator) {
			kwJinMilitaryComplete(g, initiator, executor, order, tag, context, false)
			return
		}
		g.askPrompt(promptSpec{Key: "kwj-military-damage", Name: "军令", Seat: initiator, Source: initiator, Aim: executor,
			Amount: order, Tag: tag, CardID: context, Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1,
			Text: "指定一名角色，由军令执行者对其造成1点伤害"})
		return
	case 5:
		g.flip(executor)
		p.mark("kwj-military-noheal", g.TurnNumber+1)
	case 6:
		if len(p.Hand)+len(p.equipment()) == 0 {
			break
		}
		spec := promptSpec{Key: "kwj-military-retain", Name: "军令", Seat: executor, Source: initiator, Aim: executor,
			Amount: order, Tag: tag, CardID: context, Equipment: true,
			MinCards: min(1, len(p.Hand)) + min(1, len(p.equipment())),
			Text:     "保留至多一张手牌和一张装备区里的牌，弃置其余牌"}
		spec.MaxCards = spec.MinCards
		g.askPrompt(spec)
		return
	}
	kwJinMilitaryDoneLater(g, initiator, executor, order, tag, context, true)
}

func kwJinMilitaryAI(g *room, spec promptSpec) promptAnswer {
	answer := promptAnswer{Declined: true}.base(spec)
	order := spec.Amount
	p := &g.Players[spec.Seat]
	accept := false
	switch order {
	case 1:
		accept = len(p.Hand) <= 1
	case 2:
		accept = p.HP > 1
	case 3:
		accept = g.sameTeam(spec.Seat, spec.Source) && len(p.Hand)+1 >= 2
	case 4:
		accept = true
	case 5:
		accept = p.FaceDown && p.HP >= p.MaxHP
	case 6:
		accept = len(p.Hand) <= 1 && len(p.equipment()) <= 1
	}
	if spec.Tag == kwShuJianglve && p.HP < p.MaxHP && order != 2 {
		accept = true
	}
	if accept {
		answer.Declined, answer.Option = false, "执行"
	}
	return answer
}

/* ---------- 吴国太 · 甘露 / 补益 ---------- */

func kwJinRegister2098() {
	packOnHeal(func(g *room, seat int) {
		if g.KingdomWar == nil || !g.Pending || g.PendingKind != "dying" || g.PendingAim != seat || g.Players[seat].HP <= 0 {
			return
		}
		source := g.PendingSource
		if source < 0 || !g.alive(source) {
			return
		}
		for owner := range g.seatCount() {
			if !g.alive(owner) || !g.hasSkill(owner, kwWuBuyi) || !g.kingdomWarSameTeam(owner, seat) || packTurnMark(g, owner, "kwj-buyi") {
				continue
			}
			g.queuePrompt(promptSpec{Key: kwWuBuyi, Name: "补益", Seat: owner, Source: owner, Aim: seat, CardID: source, Skip: true,
				Text: "同势力角色脱离濒死，可对本次伤害来源发起军令；其不执行则该角色回复1点体力"})
		}
	})
	registerPrompt(kwWuBuyi, promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.hasSkill(a.Seat, kwWuBuyi) || packMarkTurn(g, a.Seat, "kwj-buyi") || !g.alive(a.CardID) {
				return
			}
			g.kwJinAnnounce(a.Seat, kwWuBuyi)
			kwJinMilitaryRandom(g, a.Seat, a.CardID, kwWuBuyi, a.Aim)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(spec), true },
	})
	packOnHeal(func(g *room, seat int) {
		p := &g.Players[seat]
		if p.Counters["kwj-military-noheal"] == g.TurnNumber+1 {
			p.HP--
			g.record(g.battleLogName(seat) + " 的军令效果取消此次1点回复")
		}
	})
}

/* ---------- 王平 · 将略 ---------- */

func kwJinJianglveNext(g *room, owner int) {
	p := &g.Players[owner]
	if !g.alive(owner) {
		return
	}
	for {
		var next string
		p.MoshiCards = slices.DeleteFunc(p.MoshiCards, func(s string) bool {
			if next == "" && strings.HasPrefix(s, kwJinJianglveMark) {
				next = s
			}
			return s == next && next != ""
		})
		if next == "" {
			count := p.Counters["kwj-jianlve-healed"]
			delete(p.Counters, "kwj-jianlve-healed")
			delete(p.Counters, "kwj-jianlve-order")
			if count > 0 {
				g.draw(owner, count)
			}
			g.record(fmt.Sprintf("「将略」结算完毕，%s 因回复体力摸 %d 张牌", g.battleLogName(owner), count))
			return
		}
		seat, _ := strconv.Atoi(strings.TrimPrefix(next, kwJinJianglveMark))
		if !g.alive(seat) || !g.kingdomWarSameTeam(owner, seat) || seat == owner {
			continue
		}
		order := p.Counters["kwj-jianlve-order"]
		g.askPrompt(promptSpec{Key: kwShuJianglve + "-ally", Name: "将略", Seat: seat, Source: owner, Aim: seat,
			Amount: order, Options: []string{"执行"}, Skip: true,
			Text: "可执行军令：" + kwJinMilitaryOrders[order-1] + "；执行后你与发起者各加1点体力上限并回复1点体力"})
		return
	}
}

func kwJinJianglveBonus(g *room, owner, executor int) {
	p := &g.Players[owner]
	for _, seat := range []int{owner, executor} {
		if !g.alive(seat) {
			continue
		}
		other := &g.Players[seat]
		other.MaxHP++
		before := other.HP
		kwJinHeal(g, seat, 1)
		if other.HP > before {
			p.mark("kwj-jianlve-healed", p.Counters["kwj-jianlve-healed"]+1)
		}
	}
	g.record(fmt.Sprintf("「将略」令 %s 与 %s 各增加1点体力上限并回复1点体力", g.battleLogName(owner), g.battleLogName(executor)))
}

func kwJinMilitaryComplete(g *room, initiator, executor, order int, tag string, context int, executed bool) {
	if tag == kwWuBuyi && !executed && g.alive(context) {
		kwJinHeal(g, context, 1)
		g.record("「补益」因伤害来源不执行军令，令濒死角色回复1点体力")
	}
	if tag == kwShuJianglve {
		if executed {
			kwJinJianglveBonus(g, initiator, executor)
		}
		kwJinJianglveNext(g, initiator)
	}
}

func kwJinRegister2099() {
	incarnationExcluded[kwShuJianglve] = true
	registerPackSkill(kwShuJianglve, packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, kwShuJianglve) || slices.Contains(g.Players[seat].LimitedSkills, kwShuJianglve) {
				return nil
			}
			var actions []skillAction
			for id := range len(kwJinMilitaryOrders) {
				a := actionFor(kwShuJianglve, strconv.Itoa(id+1), 0, "")
				a.Name = "将略·" + kwJinMilitaryOption(id+1)
				actions = append(actions, a)
			}
			return actions
		},
		Use: func(g *room, seat int, action move, info skillAction, selected []card, targets []int) error {
			p := &g.Players[seat]
			order, _ := strconv.Atoi(info.Choice)
			if order < 1 || order > len(kwJinMilitaryOrders) || slices.Contains(p.LimitedSkills, kwShuJianglve) {
				return promptError("将略已发动过")
			}
			p.LimitedSkills = append(p.LimitedSkills, kwShuJianglve)
			p.mark("kwj-jianlve-order", order)
			p.mark("kwj-jianlve-healed", 0)
			for other := range g.seatCount() {
				if other != seat && g.alive(other) && g.kingdomWarSameTeam(seat, other) {
					p.MoshiCards = append(p.MoshiCards, kwJinJianglveMark+strconv.Itoa(other))
				}
			}
			g.kwJinAnnounce(seat, kwShuJianglve)
			kwJinJianglveNext(g, seat)
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			order, _ := strconv.Atoi(info.Choice)
			values := []int{4, 8, 6, 7, 3, 5}
			score := values[order-1]
			if g.Players[t.seat].HP == g.Players[t.seat].MaxHP {
				score -= 2
			}
			return float64(score), score > 1
		},
	})
	registerPrompt(kwShuJianglve+"-ally", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				kwJinJianglveNext(g, a.Source)
				return
			}
			kwJinMilitaryApply(g, a.Source, a.Seat, a.Amount, kwShuJianglve, 0)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return kwJinMilitaryAI(g, spec), true },
	})
}

func kwJinRegisterMilitaryPrompts() {
	registerPrompt("kwj-military-select", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			for id := range len(kwJinMilitaryOrders) {
				if a.Option == kwJinMilitaryOption(id+1) {
					kwJinMilitaryAskExecute(g, a.Source, a.Aim, id+1, a.Tag, a.CardID)
					return
				}
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			for _, preferred := range []int{4, 2, 6, 1, 3, 5} {
				if slices.Contains(spec.Options, kwJinMilitaryOption(preferred)) {
					answer.Option = kwJinMilitaryOption(preferred)
					break
				}
			}
			return answer, true
		},
	})
	registerPrompt("kwj-military-execute", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				kwJinMilitaryComplete(g, a.Source, a.Seat, a.Amount, a.Tag, a.CardID, false)
				return
			}
			kwJinMilitaryApply(g, a.Source, a.Seat, a.Amount, a.Tag, a.CardID)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) { return kwJinMilitaryAI(g, spec), true },
	})
	registerPrompt("kwj-military-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Cards) != 2 || !g.alive(a.Source) {
				kwJinMilitaryComplete(g, a.Source, a.Seat, a.Amount, a.Tag, a.CardID, false)
				return
			}
			for _, c := range a.Cards {
				if g.removeCard(a.Seat, c) {
					g.receiveCards(a.Source, c)
					g.onCardLost(a.Seat, c)
				}
			}
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Source, Count: 2})
			kwJinMilitaryDoneLater(g, a.Source, a.Seat, a.Amount, a.Tag, a.CardID, true)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: kwJinLowestCards(g, spec.Seat, false, nil, 2)}.base(spec), true
		},
	})
	registerPrompt("kwj-military-damage", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if len(a.Targets) != 1 || !g.alive(a.Aim) {
				kwJinMilitaryComplete(g, a.Source, a.Seat, a.Amount, a.Tag, a.CardID, false)
				return
			}
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.damage(a.Aim, a.Targets[0], 1, "skill")
			kwJinMilitaryDoneLater(g, a.Source, a.Aim, a.Amount, a.Tag, a.CardID, true)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			for _, target := range spec.Eligible {
				if !g.sameTeam(spec.Seat, target) {
					answer.Targets = []int{target}
					return answer, true
				}
			}
			if len(spec.Eligible) > 0 {
				answer.Targets = spec.Eligible[:1]
			}
			return answer, true
		},
	})
	registerPrompt("kwj-military-retain", promptHandler{
		Validate: func(g *room, spec promptSpec, a promptAnswer) error {
			hand, equipment := 0, 0
			for _, c := range a.Cards {
				if slices.ContainsFunc(g.Players[a.Seat].Hand, func(h card) bool { return h.ID == c.ID }) {
					hand++
				} else if slices.ContainsFunc(g.Players[a.Seat].equipment(), func(e card) bool { return e.ID == c.ID }) {
					equipment++
				}
			}
			if hand != min(1, len(g.Players[a.Seat].Hand)) || equipment != min(1, len(g.Players[a.Seat].equipment())) {
				return promptError("军令须保留一张手牌和一张装备区里的牌")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			keep := make(map[int]bool)
			for _, c := range a.Cards {
				keep[c.ID] = true
			}
			var discarded []card
			for _, c := range g.Players[a.Seat].handAndGear() {
				if !keep[c.ID] {
					discarded = append(discarded, c)
				}
			}
			g.takeSkillCards(a.Seat, discarded)
			kwJinMilitaryDoneLater(g, a.Source, a.Seat, a.Amount, a.Tag, a.CardID, true)
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			p := &g.Players[spec.Seat]
			var answer promptAnswer
			answer = promptAnswer{}.base(spec)
			if len(p.Hand) > 0 {
				answer.Cards = append(answer.Cards, kwJinLowestCards(g, spec.Seat, false, nil, 1)...)
			}
			if len(p.equipment()) > 0 {
				gear := slices.Clone(p.equipment())
				slices.SortStableFunc(gear, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
				answer.Cards = append(answer.Cards, gear[0])
			}
			return answer, true
		},
	})
	registerPrompt("kwj-military-done", promptHandler{Resolve: func(g *room, a promptAnswer) {
		executed, _ := strconv.ParseBool(a.CardKind)
		kwJinMilitaryComplete(g, a.Source, a.Seat, a.Amount, a.Tag, a.CardID, executed)
	}})
}

/* ---------- 共用牌移动入口 ---------- */

func kwJinGainCommon(g *room, seat int, cards []card) {
	if g.KingdomWar == nil {
		return
	}
	if g.Players[seat].Counters["kwj-zhaoran-phase"] == g.PhaseNumber+1 && g.Turn == seat && g.TablePhase == "play" {
		kwJinZhaoranPublic(g, seat, cards)
	}
	kwJinUpdateYingshi(g)
}

func kwJinLostCommon(g *room, seat int, c card, wasHand bool) {
	if g.KingdomWar == nil {
		return
	}
	if wasHand && g.Pending && g.PendingTarget == seat && slices.Contains([]string{"strike", "archery", "savage", "duel", "luanwu", "tiaoxin", "collateral", "blade", "nullify", "dying"}, g.PendingKind) {
		kwJinQuanbianUsed(g, seat, c, true)
	}
	kwJinZhaoranLost(g, seat, c, wasHand)
	kwJinCaiwangResponse(g, seat, c)
	kwJinWanweiLoss(g, seat, c)
	delete(g.Players[seat].Counters, "kwj-zhuosheng:"+strconv.Itoa(c.ID))
	kwJinUpdateYingshi(g)
}

func init() {
	// Go 的初始化顺序会先执行本文件，再执行 kingdom_war_roster.go 的 init。
	// 名册变量已完成初始化，因此先只为这些 ID 放行包技能注册；正式 Name/Text
	// 仍由名册随后写入 skillCatalog，游戏开始前不会存在缺文本的技能。
	for _, entry := range kingdomWarRoster {
		if entry.gid < 2083 || entry.gid > 2099 {
			continue
		}
		for i := range entry.skills {
			packSkillTexts[fmt.Sprintf("guo_%d_%d", entry.gid, i+1)] = true
		}
	}
	for _, id := range []string{kwJinTairan, kwJinYingshi, kwJinCaiyuan, kwJinNaxiang, kwWeiYuejian} {
		lockedSkills[id] = true
	}
	kwJinRegister2083()
	kingdomWarImplemented["guo_2083"] = true
	kwJinRegister2084()
	kingdomWarImplemented["guo_2084"] = true
	kwJinRegister2085()

	kwJinRegister2086()
	kingdomWarImplemented["guo_2086"] = true
	kwJinRegister2087()
	kingdomWarImplemented["guo_2087"] = true
	kwJinRegister2088()
	kingdomWarImplemented["guo_2088"] = true
	kwJinRegister2089()
	kingdomWarImplemented["guo_2089"] = true
	kwJinRegister2090()
	kingdomWarImplemented["guo_2090"] = true
	kwJinRegister2091()
	kingdomWarImplemented["guo_2091"] = true
	kwJinRegister2092()
	kingdomWarImplemented["guo_2092"] = true
	kwJinRegister2093()
	kingdomWarImplemented["guo_2093"] = true
	kwJinRegister2094()
	kingdomWarImplemented["guo_2094"] = true
	kwJinRegister2095()
	kingdomWarImplemented["guo_2095"] = true
	kwJinRegister2096()
	kingdomWarImplemented["guo_2096"] = true
	kwJinRegister2097()
	kingdomWarImplemented["guo_2097"] = true
	kwJinRegister2098()
	kingdomWarImplemented["guo_2098"] = true
	kwJinRegisterMilitaryPrompts()
	kwJinRegister2099()
	kingdomWarImplemented["guo_2099"] = true

	// 仅甘露与身份局同为出牌阶段限一次、装备数差不超过已损失体力、
	// 至少一名目标有装备并交换全部装备，故复用同一结算；补益规则不同，不复用。
	registerKingdomWarSkillAliases(map[string]string{kwWuGanlu: "ganlu"})
}
