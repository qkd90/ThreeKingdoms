package server

import "slices"

const guhuoJieHidden = 1 << 14

type jieGuhuoUse struct {
	Seat       int
	Target     int
	Targeted   bool
	Move       move
	Material   card
	Kind       string
	Original   *pendingState
	Slash      *card
	SlashDrunk bool
	NullJudge  bool
	NullCount  int
	NullPasses uint8
	NullCaster int
	NullPlayed *card
	Challenged []int
	Revealed   bool
}

func init() {
	registerPackSkills(map[string]skillInfo{
		"guhuo_jie":    {ID: "guhuo_jie", Name: "蛊惑", Text: "每回合限一次。扣置一张手牌，声明为基本牌或普通锦囊使用或打出。其他角色各自决定是否质疑，之后统一公布。被质疑且为假时声明作废，质疑者摸一张。为真时质疑者获得缠怨，再弃置一张牌或失去一点体力。"},
		"chanyuan_jie": {ID: "chanyuan_jie", Name: "缠怨", Text: "锁定技。不能质疑蛊惑。体力不大于一点时，其他技能失效。"},
	})
	packRole{role: general("jie_yuji", "界于吉", packJie, "qun", "male", 3, "guhuo_jie"), locked: []string{"chanyuan_jie"}}.registerWithPortrait("yuji")
	registerPackSkill("guhuo_jie", packSkill{
		Keep: true, Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.hasSkill(seat, "guhuo_jie") || packTurnMark(g, seat, "guhuo-jie-used") || g.JieGuhuo != nil {
				return nil
			}
			allowed := skillCardIDs(g.Players[seat].Hand, func(c card) bool { return !g.qianxiBlocked(seat, c) })
			if len(allowed) == 0 {
				return nil
			}
			var actions []skillAction
			for _, info := range cards {
				if !isBasicKind(info.ID) && !isTrickKind(info.ID) {
					continue
				}
				c := card{Kind: info.ID, ConvertedBy: "guhuo_jie", Suit: "none"}
				if a, ok := g.declaredCardAction(seat, c, true, 1, allowed); ok {
					a.Equipment = false
					actions = append(actions, a)
				}
			}
			return actions
		},
		Cards: func(g *room, seat int, a skillAction) []int {
			hand := jieHillCheapest(g.Players[seat].Hand, len(g.Players[seat].Hand))
			for _, c := range hand {
				if c.Kind == a.Choice && slices.Contains(a.AllowedCards, c.ID) {
					return []int{c.ID}
				}
			}
			return g.aiSkillCards(seat, a)
		},
		Use: func(g *room, seat int, m move, _ skillAction, cards []card, targets []int) error {
			bluff := &jieGuhuoUse{Seat: seat, Target: -1, Move: m, Material: cards[0], Kind: m.Choice}
			if len(targets) > 0 {
				bluff.Targeted, bluff.Target = true, targets[0]
			}
			if g.Pending {
				step := g.currentSpec()
				step.Card, step.DamageCard = g.PendingCard, g.LastDamageCard
				bluff.Original = &step
				bluff.Slash, bluff.SlashDrunk = g.LastSlashCard, g.LastSlashDrunk
				bluff.NullJudge, bluff.NullCount, bluff.NullPasses = g.PendingNullJudge, g.PendingNullCount, g.PendingNullPasses
				bluff.NullCaster, bluff.NullPlayed = g.PendingNullCaster, g.PendingNullPlayed
				g.PendingCard = nil
				g.Pending = false
			}
			g.JieGuhuo = bluff
			packMarkTurn(g, seat, "guhuo-jie-used")
			g.recordCombat(combatEvent{Type: "declare", Source: seat, Target: bluff.Target, Skill: "guhuo_jie", Card: m.Choice, Suit: "none"})
			var specs []promptSpec
			for offset := 1; offset < g.seatCount(); offset++ {
				i := (seat + offset) % g.seatCount()
				if !g.alive(i) || g.hasSkill(i, "chanyuan_jie") {
					continue
				}
				specs = append(specs, promptSpec{Key: "guhuo_jie-question", Name: "蛊惑", Text: "是否质疑此牌。所有人的选择将在询问结束后公布",
					Seat: i, Source: seat, Aim: bluff.Target, CardKind: bluff.Kind, Options: []string{"质疑"}, Skip: true})
			}
			finish := promptSpec{Key: "guhuo_jie-check", Seat: seat, Source: seat, Automatic: true}
			if len(specs) == 0 {
				g.askPrompt(finish)
			} else {
				g.startPromptChain(append(specs, finish))
			}
			return nil
		},
		Score: func(g *room, t aiTactics, a skillAction, selected []card, m *move) (float64, bool) {
			if a.Choice == "ex_nihilo" || a.Choice == "peach" {
				return 5.0 - .25*float64(aiCardValue(selected[0])), selected[0].Kind != "peach" && (g.Players[t.seat].HP <= 2 || selected[0].Kind == a.Choice)
			}
			return 3.5, selected[0].Kind == a.Choice && m.Target >= 0 && !g.sameTeam(t.seat, m.Target)
		},
	})
	packOnCanSave(func(g *room, seat, _ int) bool {
		return g.alive(seat) && g.hasSkill(seat, "guhuo_jie") && g.JieGuhuo == nil && !packTurnMark(g, seat, "guhuo-jie-used") &&
			slices.ContainsFunc(g.Players[seat].Hand, func(c card) bool { return !g.qianxiBlocked(seat, c) })
	})
	registerPrompt("guhuo_jie-question", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined && g.JieGuhuo != nil {
			g.JieGuhuo.Challenged = append(g.JieGuhuo.Challenged, a.Seat)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		if g.sameTeam(s.Seat, s.Source) || g.Players[s.Seat].HP <= 2 {
			return promptAnswer{}.base(s).withDecline(), true
		}
		return promptAnswer{Option: "质疑"}.base(s), true
	}})
	registerPrompt("guhuo_jie-check", promptHandler{Resolve: func(g *room, a promptAnswer) {
		bluff := g.JieGuhuo
		if bluff == nil {
			return
		}
		if len(bluff.Challenged) == 0 {
			g.finishJieGuhuo()
			return
		}
		bluff.Revealed = true
		g.recordCombat(combatEvent{Type: "reveal", Source: bluff.Seat, Target: bluff.Seat, Targets: bluff.Challenged,
			Skill: "guhuo_jie", Detail: "质疑后翻开"}, bluff.Material)
		if bluff.Material.Kind != bluff.Kind {
			g.JieGuhuo = nil
			if g.removeCard(bluff.Seat, bluff.Material) {
				g.discardPublic(bluff.Material)
				g.onCardLost(bluff.Seat, bluff.Material)
			}
			for _, who := range bluff.Challenged {
				if g.alive(who) {
					g.draw(who, 1)
				}
			}
			g.record("「蛊惑」被质疑，声明作废")
			g.restoreJieGuhuoResponse(bluff)
			return
		}
		var steps []pendingState
		for _, i := range bluff.Challenged {
			if !g.alive(i) {
				continue
			}
			p := &g.Players[i]
			if !slices.Contains(p.AcquiredSkills, "chanyuan_jie") {
				p.AcquiredSkills = append(p.AcquiredSkills, "chanyuan_jie")
			}
			s := promptSpec{Key: "guhuo_jie-penalty", Name: "蛊惑", Text: "牌为真。你获得缠怨，选择弃牌或失去一点体力",
				Seat: i, Source: bluff.Seat, Aim: i, Options: []string{"失去体力"}, Equipment: true}
			if len(p.handAndGear()) > 0 {
				s.MaxCards = 1
				s.Options = append(s.Options, "弃置一张")
				s.OptionCards = map[string]int{"失去体力": 0, "弃置一张": 1}
			}
			steps = append(steps, pendingState{Kind: "skill-prompt", SkillPrompt: &s})
		}
		done := promptSpec{Key: "guhuo_jie-use", Seat: bluff.Seat, Source: bluff.Seat, Automatic: true, AllowDead: true}
		steps = append(steps, pendingState{Kind: "skill-prompt", SkillPrompt: &done})
		g.PendingQueue = append(steps, g.PendingQueue...)
	}})
	registerPrompt("guhuo_jie-penalty", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		if a.Option == "弃置一张" {
			g.takeSkillCards(a.Seat, a.Cards)
		} else {
			g.loseHP(a.Seat, 1)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		cards := jieHillCheapest(g.Players[s.Seat].handAndGear(), 1)
		if len(cards) > 0 {
			return promptAnswer{Option: "弃置一张", Cards: cards}.base(s), true
		}
		return promptAnswer{Option: "失去体力"}.base(s), true
	}})
	registerPrompt("guhuo_jie-use", promptHandler{Resolve: func(g *room, _ promptAnswer) { g.finishJieGuhuo() }})
}

func (g *room) finishJieGuhuo() {
	bluff := g.JieGuhuo
	if bluff == nil {
		return
	}
	g.JieGuhuo = nil
	g.restoreJieGuhuoResponse(bluff)
	if bluff.Original != nil && !g.Pending {
		return
	}
	if !g.alive(bluff.Seat) || !slices.Contains(g.Players[bluff.Seat].Hand, bluff.Material) {
		return
	}
	payment := []card{bluff.Material}
	declared := card{Kind: bluff.Kind, ConvertedBy: "guhuo_jie", Suit: "none", Material: &payment, UseFlags: guhuoJieHidden}
	if bluff.Revealed {
		declared = bluff.Material
		declared.OriginalKind, declared.Kind, declared.ConvertedBy, declared.Material = declared.Kind, bluff.Kind, "guhuo_jie", &payment
	}
	if bluff.Original != nil {
		g.removeCard(bluff.Seat, bluff.Material)
		g.onCardLost(bluff.Seat, bluff.Material)
		display := payment
		if bluff.Revealed {
			g.discardPublic(bluff.Material)
		} else {
			g.putInDiscard(bluff.Material)
			display = nil
		}
		if err := g.resolveDeclaredResponse(bluff.Seat, bluff.Move, declared, display...); err != nil {
			g.record("「蛊惑」未能响应：" + err.Error())
		}
		return
	}
	var targets []int
	if bluff.Targeted {
		targets = []int{bluff.Target}
	}
	if err := g.useDeclaredPlaying(bluff.Seat, bluff.Move, declared, payment, targets); err != nil {
		g.record("「蛊惑」未能使用：" + err.Error())
	}
}

func (g *room) restoreJieGuhuoResponse(bluff *jieGuhuoUse) {
	step := bluff.Original
	if step == nil {
		return
	}
	if g.alive(step.Target) && (step.Kind != "dying" || g.alive(step.Aim) && g.Players[step.Aim].HP <= 0) {
		g.LastSlashCard, g.LastSlashDrunk = bluff.Slash, bluff.SlashDrunk
		g.PendingNullJudge, g.PendingNullCount, g.PendingNullPasses = bluff.NullJudge, bluff.NullCount, bluff.NullPasses
		g.PendingNullCaster, g.PendingNullPlayed = bluff.NullCaster, bluff.NullPlayed
		g.setPending(*step)
	} else if step.Kind == "nullify" && step.Card != nil {
		g.discardPublic(*step.Card)
	}
}
