package server

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

func init() {
	registerPackSkills(map[string]skillInfo{
		"zhuhai_jie":   {ID: "zhuhai_jie", Name: "诛害", Text: "其他角色的结束阶段，若其本回合造成过伤害，你可以对其使用一张杀。"},
		"qianxin_jie":  {ID: "qianxin_jie", Name: "潜心", Text: "觉醒技。造成伤害后，若你已受伤，减一点体力上限并获得荐言。"},
		"jianyan_jie":  {ID: "jianyan_jie", Name: "荐言", Text: "出牌阶段限一次。声明一种牌的类别或颜色，从牌堆顶找到第一张符合的牌，将其交给一名男性角色。"},
		"qiaoshi_jie":  {ID: "qiaoshi_jie", Name: "樵拾", Text: "每个结束阶段，可以让你和当前回合角色各摸一张牌。然后若你们手牌数不同，本轮不能再发动。"},
		"yanyu_jie":    {ID: "yanyu_jie", Name: "燕语", Text: "出牌阶段，可以重铸手中的杀。若此阶段累计失去至少两张杀，阶段结束时可令一名男性角色摸两张。"},
		"mieji_jie":    {ID: "mieji_jie", Name: "灭计", Text: "出牌阶段限一次。将一张锦囊置于牌堆顶，令一名有手牌的其他角色选择弃一张锦囊或依次弃两张牌。"},
		"fencheng_jie": {ID: "fencheng_jie", Name: "焚城", Text: "限定技。选择起始角色，其余角色按座次依次弃置比前一次更多的牌，或受到两点火焰伤害。"},
		"juece_jie":    {ID: "juece_jie", Name: "绝策", Text: "结束阶段，可对手牌数不多于你的另一名角色造成一点伤害。"},
		"quanji_jie":   {ID: "quanji_jie", Name: "权计", Text: "每造成或受到一点伤害后，可摸一张牌。当前回合角色将一张手牌放在你的武将牌上作为权。然后若你手牌数为场上最多之一，你再放一张手牌作为权。每张权增加一点手牌上限。"},
		"zili_jie":     {ID: "zili_jie", Name: "自立", Text: "觉醒技。准备阶段若有至少三张权，可在回复一点体力和摸两张牌之间选择，然后获得排异。"},
		"paiyi_jie":    {ID: "paiyi_jie", Name: "排异", Text: "出牌阶段限一次。移去一半的权（向上取整），选择令一名角色摸两张或对其造成一点伤害。若其手牌多于你，再执行另一项并将此阶段发动上限改为两次。"},
		"anxu_jie":     {ID: "anxu_jie", Name: "安恤", Text: "出牌阶段限一次。获得两名角色各一张牌，再展示一张手牌并交给两人中手牌较少者。给出的牌不是黑桃时，你摸一张。"},
		"zhuiyi_jie":   {ID: "zhuiyi_jie", Name: "追忆", Text: "限定技。结束阶段可让另一名角色摸三张并回复一点体力。你阵亡时可以对同一人再发动一次。"},
	})
	for _, r := range []packRole{
		{role: general("jie_xushu", "界徐庶", packJie, "shu", "male", 4, "zhuhai_jie", "qianxin_jie"), noClone: []string{"qianxin_jie"}},
		{role: general("jie_xiahoushi", "界夏侯氏", packJie, "shu", "female", 3, "qiaoshi_jie", "yanyu_jie")},
		{role: general("jie_liru", "界李儒", packJie, "qun", "male", 3, "mieji_jie", "fencheng_jie", "juece_jie"), noClone: []string{"fencheng_jie"}},
		{role: general("jie_zhonghui", "界钟会", packJie, "wei", "male", 4, "quanji_jie", "zili_jie"), noClone: []string{"zili_jie"}},
		{role: general("jie_bulianshi", "界步练师", packJie, "wu", "female", 3, "anxu_jie", "zhuiyi_jie"), noClone: []string{"zhuiyi_jie"}},
	} {
		r.registerWithPortrait(draftHeroKey(r.role.ID))
	}

	packOn("end", "zhuhai_jie", func(g *room, seat int) []promptSpec {
		var specs []promptSpec
		if !g.Players[seat].DealtDamage {
			return nil
		}
		for _, owner := range g.livingTargets(func(i int) bool { return i != seat && g.hasSkill(i, "zhuhai_jie") }) {
			cards := skillCardIDs(g.Players[owner].Hand, func(c card) bool {
				if !isSlashKind(c.Kind) || g.qianxiBlocked(owner, c) {
					return false
				}
				target, err := g.cardTarget(owner, c, seat)
				return err == nil && target == seat
			})
			if len(cards) > 0 {
				specs = append(specs, promptSpec{Key: "zhuhai_jie", Name: "诛害", Seat: owner, Source: owner, Aim: seat,
					AllowedCards: cards, MinCards: 1, MaxCards: 1, Skip: true, Text: "可对此回合造成过伤害的角色使用一张杀"})
			}
		}
		return specs
	})
	registerPrompt("zhuhai_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		c := a.Cards[0]
		if target, err := g.cardTarget(a.Seat, c, a.Aim); err != nil || target != a.Aim {
			return
		}
		g.announceSkill(a.Seat, a.Key)
		g.removeCard(a.Seat, c)
		g.onCardLost(a.Seat, c)
		g.discardPublic(c)
		g.noteUsedCard(a.Seat, c)
		g.recordCombat(combatEvent{Source: a.Seat, Target: a.Aim, Skill: a.Key, Card: c.Kind}, c)
		g.startAttack(a.Seat, a.Aim, &c)
	}})
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		seat := step.Source
		if !g.alive(seat) || step.Damage < 1 || !g.hasSkill(seat, "qianxin_jie") {
			return nil
		}
		p := &g.Players[seat]
		if p.HP < p.MaxHP && !slices.Contains(p.AcquiredSkills, "jianyan_jie") {
			p.MaxHP = max(1, p.MaxHP-1)
			p.HP = min(p.HP, p.MaxHP)
			p.AcquiredSkills = append(p.AcquiredSkills, "jianyan_jie")
			g.announceSkill(seat, "qianxin_jie")
		}
		return nil
	})
	registerPackSkill("jianyan_jie", packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "jianyan_jie") || len(g.Deck)+len(g.Discard) == 0 {
				return nil
			}
			var actions []skillAction
			for _, choice := range []string{"基本牌", "锦囊牌", "装备牌", "红色", "黑色"} {
				a := actionFor("jianyan_jie", choice, 0, "")
				a.Name = "荐言·" + choice
				actions = append(actions, a)
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, _ []int) error {
			targets := g.livingTargets(func(i int) bool {
				r := g.effectiveRole(i)
				return r != nil && r.Gender == "male"
			})
			typ := map[string]string{"基本牌": "basic", "锦囊牌": "trick", "装备牌": "equip"}[m.Choice]
			var looked []card
			for len(targets) > 0 {
				c, ok := g.takeTop()
				if !ok {
					break
				}
				if typ != "" && cardType(c.Kind) == typ || m.Choice == "红色" && g.isRed(seat, c) || m.Choice == "黑色" && g.isBlack(seat, c) {
					g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Skill: "jianyan_jie"}, c)
					g.askPrompt(promptSpec{Key: "jianyan_jie-give", Name: "荐言", Text: "选择一名男性角色获得亮出的牌",
						Seat: seat, Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: 1, Pool: []card{c}, PoolOwned: true})
					break
				}
				looked = append(looked, c)
			}
			g.discardPublic(looked...)
			return nil
		},
		Score: func(_ *room, _ aiTactics, a skillAction, _ []card, _ *move) (float64, bool) {
			return 5, a.Choice == "锦囊牌"
		},
	})
	registerPrompt("jianyan_jie-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				g.discardPublic(a.Pool...)
				return
			}
			g.receiveCards(a.Targets[0], a.Pool...)
			g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Targets[0], Skill: "jianyan_jie", Count: 1})
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if g.alive(target) && g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{}, false
		},
	})

	packOn("end", "qiaoshi_jie", func(g *room, seat int) []promptSpec {
		var specs []promptSpec
		for _, i := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, "qiaoshi_jie") && g.Players[i].Counters["qiaoshi-jie-disabled"] == 0
		}) {
			specs = append(specs, promptSpec{Key: "qiaoshi_jie", Name: "樵拾", Seat: i, Source: i, Aim: seat, Skip: true,
				Text: "可与你和当前回合角色各摸一张牌"})
		}
		return specs
	})
	registerPrompt("qiaoshi_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.alive(a.Aim) {
			g.announceSkill(a.Seat, a.Key)
			g.draw(a.Seat, 1)
			g.draw(a.Aim, 1)
			if len(g.Players[a.Seat].Hand) != len(g.Players[a.Aim].Hand) {
				g.Players[a.Seat].mark("qiaoshi-jie-disabled", 1)
			}
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		return promptAnswer{}.base(s), g.sameTeam(s.Seat, s.Aim) || len(g.Players[s.Seat].Hand) <= 1
	}})
	packOnRoundReset(func(g *room, seat int) { delete(g.Players[seat].Counters, "qiaoshi-jie-disabled") })
	registerPackSkill("yanyu_jie", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "yanyu_jie") || len(g.Deck)+len(g.Discard) == 0 {
				return nil
			}
			cards := skillCardIDs(g.Players[seat].Hand, func(c card) bool { return isSlashKind(c.Kind) })
			if len(cards) == 0 {
				return nil
			}
			a := actionFor("yanyu_jie", "", 1, "")
			a.AllowedCards = cards
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, cards []card, _ []int) error {
			g.yijiang2015Active(seat, seat, "yanyu", cards)
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) {
			n := 0
			for _, c := range g.Players[t.seat].Hand {
				if isSlashKind(c.Kind) {
					n++
				}
			}
			return 3.5, n > 1 || g.aiAttackTarget(t.seat) < 0
		},
	})
	packOnCardLost(func(g *room, seat int, c card) {
		if isSlashKind(c.Kind) && g.Turn == seat && g.TablePhase == "play" && g.hasSkill(seat, "yanyu_jie") {
			p := &g.Players[seat]
			if p.Counters["yanyu-jie-phase"] != g.PhaseNumber+1 {
				p.mark("yanyu-jie-phase", g.PhaseNumber+1)
				p.mark("yanyu-jie-lost", 0)
			}
			p.mark("yanyu-jie-lost", p.Counters["yanyu-jie-lost"]+1)
		}
	})
	packOnPlayEnd(func(g *room, seat int) {
		p := &g.Players[seat]
		if !g.hasSkill(seat, "yanyu_jie") || p.Counters["yanyu-jie-phase"] != g.PhaseNumber+1 || p.Counters["yanyu-jie-lost"] < 2 {
			return
		}
		targets := g.livingTargets(func(i int) bool {
			r := g.effectiveRole(i)
			return r != nil && r.Gender == "male"
		})
		if len(targets) > 0 {
			g.queuePrompt(promptSpec{Key: "choose-draw", Tag: "yanyu_jie", Name: "燕语", Text: "可令一名男性角色摸两张",
				Seat: seat, Source: seat, Amount: 2, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true})
		}
	})

	registerPackSkill("mieji_jie", packSkill{
		Once: true, Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "mieji_jie") {
				return nil
			}
			targets := g.livingTargets(func(i int) bool { return i != seat && len(g.Players[i].Hand) > 0 })
			cards := skillCardIDs(g.Players[seat].Hand, func(c card) bool { return cardType(c.Kind) == "trick" })
			if len(cards) == 0 || len(targets) == 0 {
				return nil
			}
			a := actionFor("mieji_jie", "", 1, "eligible")
			a.AllowedCards, a.EligibleTargets = cards, targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, cards []card, targets []int) error {
			c, target := cards[0], targets[0]
			g.removeCard(seat, c)
			g.Deck = append(g.Deck, c)
			g.onCardLost(seat, c)
			g.recordCombat(combatEvent{Type: "move", Source: seat, Target: -1, Skill: "mieji_jie"}, c)
			pool := g.Players[target].handAndGear()
			options := []string{"依次弃牌"}
			if slices.ContainsFunc(pool, func(c card) bool { return cardType(c.Kind) == "trick" }) {
				options = append(options, "弃置锦囊")
			}
			g.askPrompt(promptSpec{Key: "mieji_jie", Name: "灭计", Text: "选择弃一张锦囊，或依次选择两张牌弃置",
				Seat: target, Source: seat, Equipment: true, MinCards: 1, MaxCards: 1, Options: options})
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, cards []card, m *move) (float64, bool) {
			return 4.8 - .28*float64(aiCardValue(cards[0])), !g.sameTeam(t.seat, m.Target)
		},
	})
	registerPrompt("mieji_jie", promptHandler{
		Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
			if a.Option == "弃置锦囊" && cardType(a.Cards[0].Kind) != "trick" {
				return promptError("请选一张锦囊")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			if a.Option == "依次弃牌" && len(g.Players[a.Seat].handAndGear()) > 0 {
				g.askPrompt(promptSpec{Key: "mieji_jie-second", Name: "灭计", Text: "再弃置一张牌", Seat: a.Seat,
					Source: a.Source, Equipment: true, MinCards: 1, MaxCards: 1})
			}
		},
	})
	registerPrompt("mieji_jie-second", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.takeSkillCards(a.Seat, a.Cards)
		}
	}})
	registerPackSkill("fencheng_jie", packSkill{
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "fencheng_jie") || slices.Contains(g.Players[seat].LimitedSkills, "fencheng_jie") {
				return nil
			}
			return []skillAction{actionFor("fencheng_jie", "", 0, "other")}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			p := &g.Players[seat]
			p.LimitedSkills = append(p.LimitedSkills, "fencheng_jie")
			g.fenchengNext(seat, targets[0], 0, g.seatCount())
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			score := 0.0
			for _, i := range g.livingTargets(func(other int) bool { return other != t.seat }) {
				value := t.damageValue(i, 2)
				if len(g.Players[i].handAndGear()) > 0 {
					value *= .45
				}
				if g.sameTeam(t.seat, i) {
					score -= value
				} else {
					score += value
				}
			}
			return score - 3, !g.sameTeam(t.seat, m.Target)
		},
	})
	packOn("end", "juece_jie", func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, "juece_jie") {
			return nil
		}
		hand := len(g.Players[seat].Hand)
		targets := g.livingTargets(func(i int) bool { return i != seat && len(g.Players[i].Hand) <= hand })
		if len(targets) == 0 {
			return nil
		}
		return []promptSpec{{Key: "juece", Tag: "juece_jie", Name: "绝策", Text: "可对手牌数不多于你的另一名角色造成一点伤害",
			Seat: seat, Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true}}
	})

	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		var specs []promptSpec
		for _, seat := range g.livingTargets(func(i int) bool {
			return (i == step.Source || i == step.Target) && g.hasSkill(i, "quanji_jie")
		}) {
			count := step.Damage
			if step.Source == step.Target {
				count *= 2
			}
			for range count {
				specs = append(specs, promptSpec{Key: "quanji_jie", Name: "权计", Text: "可摸一张牌并令当前回合角色置权",
					Seat: seat, Source: seat, Aim: g.Turn, Skip: true})
			}
		}
		return specs
	})
	registerPrompt("quanji_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.announceSkill(a.Seat, a.Key)
			g.draw(a.Seat, 1)
			if g.alive(a.Aim) && len(g.Players[a.Aim].Hand) > 0 {
				g.askPrompt(promptSpec{Key: "quanji_jie-place", Name: "权计", Text: "选一张手牌置为界钟会的权",
					Seat: a.Aim, Source: a.Seat, Tag: "current", MinCards: 1, MaxCards: 1})
			} else {
				g.offerJieQuanjiExtra(a.Seat)
			}
		}
	}, AI: func(_ *room, s promptSpec) (promptAnswer, bool) { return promptAnswer{}.base(s), true }})
	registerPrompt("quanji_jie-place", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.alive(a.Source) && g.removeCard(a.Seat, a.Cards[0]) {
			c := a.Cards[0]
			p := &g.Players[a.Source]
			p.Fields = append(p.Fields, c)
			g.onCardLost(a.Seat, c)
			g.recordCombat(combatEvent{Type: "move", Source: a.Seat, Target: a.Source, Skill: "quanji_jie", Detail: "置为权"}, c)
		}
		if a.Tag == "current" && g.alive(a.Source) {
			g.offerJieQuanjiExtra(a.Source)
		}
	}})
	packOnHandLimit(func(g *room, seat int) int {
		if g.hasSkill(seat, "quanji_jie") {
			return len(g.Players[seat].Fields)
		}
		return 0
	})
	packOn("prepare", "zili_jie", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.hasSkill(seat, "zili_jie") || len(p.Fields) < 3 || slices.Contains(p.AcquiredSkills, "paiyi_jie") {
			return nil
		}
		return []promptSpec{{Key: "zili_jie", Name: "自立", Text: "选择回复一点体力或摸两张，再获得排异",
			Seat: seat, Source: seat, Options: []string{"回复体力", "摸两张牌"}}}
	})
	registerPrompt("zili_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.announceSkill(a.Seat, a.Key)
			p := &g.Players[a.Seat]
			p.AcquiredSkills = append(p.AcquiredSkills, "paiyi_jie")
			if a.Option == "回复体力" {
				g.heal(a.Seat, 1)
			} else {
				g.draw(a.Seat, 2)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			option := "摸两张牌"
			if g.Players[s.Seat].HP < g.Players[s.Seat].MaxHP {
				option = "回复体力"
			}
			return promptAnswer{Option: option}.base(s), true
		},
	})
	registerPackSkill("paiyi_jie", packSkill{
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "paiyi_jie") || len(p.Fields) == 0 || p.Counters["paiyi-jie-phase"] == g.PhaseNumber+1 &&
				p.Counters["paiyi-jie-used"] >= max(1, p.Counters["paiyi-jie-plus"]) {
				return nil
			}
			return []skillAction{actionFor("paiyi_jie", "摸牌", 0, "any"), actionFor("paiyi_jie", "伤害", 0, "any")}
		},
		Use: func(g *room, seat int, m move, _ skillAction, _ []card, targets []int) error {
			p := &g.Players[seat]
			n := (len(p.Fields) + 1) / 2
			g.askPrompt(promptSpec{Key: "paiyi_jie", Name: "排异", Tag: m.Choice, Text: fmt.Sprintf("选择移去 %d 张权", n),
				Seat: seat, Source: seat, Aim: targets[0], Pool: slices.Clone(p.Fields), MinCards: n, MaxCards: n})
			return nil
		},
		Score: func(g *room, t aiTactics, a skillAction, _ []card, m *move) (float64, bool) {
			return 4.0, (a.Choice == "摸牌") == g.sameTeam(t.seat, m.Target)
		},
	})
	registerPrompt("paiyi_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || !g.alive(a.Aim) {
			return
		}
		p := &g.Players[a.Seat]
		if p.Counters["paiyi-jie-phase"] != g.PhaseNumber+1 {
			p.mark("paiyi-jie-phase", g.PhaseNumber+1)
			p.mark("paiyi-jie-used", 0)
			p.mark("paiyi-jie-plus", 1)
		}
		p.mark("paiyi-jie-used", p.Counters["paiyi-jie-used"]+1)
		p.Fields = slices.DeleteFunc(p.Fields, func(c card) bool { return slices.Contains(a.Cards, c) })
		g.discardPublic(a.Cards...)
		g.queuePrompt(promptSpec{Key: "paiyi_jie-other", Seat: a.Seat, Source: a.Seat, Aim: a.Aim, Tag: a.Tag, Automatic: true})
		if a.Tag == "摸牌" {
			g.draw(a.Aim, 2)
		} else {
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.damage(a.Seat, a.Aim, 1, "skill")
		}
	}})
	registerPrompt("paiyi_jie-other", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !g.alive(a.Aim) || len(g.Players[a.Aim].Hand) <= len(g.Players[a.Seat].Hand) {
			return
		}
		g.Players[a.Seat].mark("paiyi-jie-plus", 2)
		if a.Tag == "摸牌" {
			g.LastDamageCard, g.LastSlashCard = nil, nil
			g.damage(a.Seat, a.Aim, 1, "skill")
		} else {
			g.draw(a.Aim, 2)
		}
	}})

	registerPackSkill("anxu_jie", packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "anxu_jie") {
				return nil
			}
			targets := g.livingTargets(func(i int) bool { return g.areaCardCount(i) > 0 })
			if len(targets) < 2 {
				return nil
			}
			a := actionFor("anxu_jie", "", 0, "eligible")
			a.Targets, a.EligibleTargets = 2, targets
			return []skillAction{a}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			g.queuePrompt(promptSpec{Key: "anxu_jie-after-take", Seat: seat, Source: targets[0], Aim: targets[1], Automatic: true})
			for i := len(targets) - 1; i >= 0; i-- {
				spec := pendingState{Kind: "area-pick", Source: seat, Target: seat, Aim: targets[i], Declared: "anxu_jie", AreaSeed: rand.Uint64()}
				g.PendingQueue = append([]pendingState{spec}, g.PendingQueue...)
			}
			g.advancePending()
			return nil
		},
		Score: func(g *room, t aiTactics, a skillAction, _ []card, m *move) (float64, bool) {
			targets := slices.Clone(a.EligibleTargets)
			slices.SortStableFunc(targets, func(a, b int) int {
				score := func(i int) int {
					s := g.areaCardCount(i)
					if !g.sameTeam(t.seat, i) {
						s += 5
					}
					return s
				}
				return score(b) - score(a)
			})
			m.Targets = targets[:2]
			return 4.5, !g.sameTeam(t.seat, targets[0])
		},
	})
	registerPrompt("anxu_jie-after-take", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if len(g.Players[a.Seat].Hand) == 0 {
			return
		}
		left, right := len(g.Players[a.Source].Hand), len(g.Players[a.Aim].Hand)
		var targets []int
		if g.alive(a.Source) && (!g.alive(a.Aim) || left <= right) {
			targets = append(targets, a.Source)
		}
		if g.alive(a.Aim) && (!g.alive(a.Source) || right <= left) {
			targets = append(targets, a.Aim)
		}
		if len(targets) > 0 {
			g.askPrompt(promptSpec{Key: "anxu_jie-give", Name: "安恤", Text: "选择一张手牌并交给手牌较少的一方",
				Seat: a.Seat, Source: a.Seat, Eligible: targets, MinTargets: 1, MaxTargets: 1, MinCards: 1, MaxCards: 1})
		}
	}})
	registerPrompt("anxu_jie-give", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		c, target := a.Cards[0], a.Targets[0]
		g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: target, Skill: "anxu_jie"}, c)
		if target != a.Seat {
			g.removeCard(a.Seat, c)
			g.onCardLost(a.Seat, c)
			g.receiveCards(target, c)
		}
		if g.effectiveSuit(a.Seat, c) != spade {
			g.draw(a.Seat, 1)
		}
	}})
	packOn("end", "zhuiyi_jie", func(g *room, seat int) []promptSpec {
		if !g.hasSkill(seat, "zhuiyi_jie") || slices.Contains(g.Players[seat].LimitedSkills, "zhuiyi_jie") {
			return nil
		}
		targets := g.livingTargets(func(i int) bool { return i != seat })
		if len(targets) == 0 {
			return nil
		}
		return []promptSpec{{Key: "zhuiyi_jie", Name: "追忆", Text: "可令一名其他角色摸三张并回复一点体力", Seat: seat,
			Source: seat, Eligible: targets, MinTargets: 1, MaxTargets: 1, Skip: true}}
	})
	packOnDeath(func(g *room, killer, target int) bool {
		receiver := g.Players[target].Counters["zhuiyi-jie-target"] - 1
		if !g.hasSkill(target, "zhuiyi_jie") || !g.alive(receiver) {
			return false
		}
		g.PendingQueue = append([]pendingState{{Kind: "finish-death", Source: killer, Target: target}}, g.PendingQueue...)
		g.askPrompt(promptSpec{Key: "zhuiyi_jie", Name: "追忆", Text: "可对先前选择的角色再次发动追忆",
			Seat: target, Source: target, Aim: receiver, AllowDead: true, Skip: true})
		return true
	})
	registerPrompt("zhuiyi_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			target := a.Aim
			if len(a.Targets) > 0 {
				target = a.Targets[0]
				p := &g.Players[a.Seat]
				p.LimitedSkills = append(p.LimitedSkills, a.Key)
				p.mark("zhuiyi-jie-target", target+1)
			}
			if g.alive(target) {
				g.announceSkill(a.Seat, a.Key)
				g.draw(target, 3)
				g.heal(target, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			if s.AllowDead {
				return promptAnswer{Declined: !g.sameTeam(s.Seat, s.Aim)}.base(s), true
			}
			if targets := g.aiSupplyTargets(s.Seat, s.Eligible); len(targets) > 0 {
				return promptAnswer{Targets: targets[:1]}.base(s), true
			}
			return promptAnswer{}, false
		},
	})
}

func (g *room) offerJieQuanjiExtra(seat int) {
	n := len(g.Players[seat].Hand)
	if n == 0 || g.hasOtherSeat(seat, func(i int) bool { return len(g.Players[i].Hand) > n }) {
		return
	}
	g.askPrompt(promptSpec{Key: "quanji_jie-place", Name: "权计", Text: "你的手牌数为全场最多之一，再选一张手牌置为权",
		Seat: seat, Source: seat, MinCards: 1, MaxCards: 1})
}
