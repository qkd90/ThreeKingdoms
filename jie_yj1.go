package main

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

/* ---------------------------------------------------------------------------
   界限突破 · 一将成名武将（批次 jie_yj1）
   顺序：技能文本 → 武将名册 → 触发器 → 主动技 → 询问的结算。
   引擎里结算与官方一致的旧技能直接引用：智迟、纵适、绝情、伤逝、落英。
   状态只放在 player.Counters（键以 yj1- 开头）、player.Chun 与排队步骤的 promptSpec 里。
--------------------------------------------------------------------------- */

func init() {
	registerPackSkills(map[string]skillInfo{
		"xuanfeng_jie":   {ID: "xuanfeng_jie", Name: "旋风", Text: "当你失去装备区里的牌后，或一次性失去至少两张牌后，你可以依次弃置至多两名其他角色共计至多两张牌。"},
		"mingce_jie":     {ID: "mingce_jie", Name: "明策", Text: "出牌阶段限一次，你可以交给一名其他角色一张【杀】或装备牌，然后其选择一项： 1.视为对你选择的另一名角色使用一张【杀】，若造成伤害，执行另一项； 2.你与其各摸一张牌。"},
		"jiangchi_jie":   {ID: "jiangchi_jie", Name: "将驰", Text: "摸牌阶段结束时，你可以选择一项： 1.摸一张牌，你本回合使用【杀】的次数-1，且【杀】不计入手牌上限； 2.重铸一张牌，且本回合使用【杀】的次数+1，【杀】无距离限制。"},
		"qiaoshuo_jie":   {ID: "qiaoshuo_jie", Name: "巧说", Text: "出牌阶段，你可以拼点：•若你赢，你本回合使用的下一张牌目标可+1或-1（至少指定一个目标）；•若你没赢，此技能失效且你不能使用锦囊牌直到回合结束。"},
		"zongxuan_jie":   {ID: "zongxuan_jie", Name: "纵玄", Text: "当你的牌因弃置而置入弃牌堆后，或你上家的牌于每回合首次因弃置而置入弃牌堆后，你可以将其中任意张牌置于牌堆顶。"},
		"zhiyan_jie":     {ID: "zhiyan_jie", Name: "直言", Text: "你上家或你的结束阶段，你可以令一名角色摸一张牌并展示之，若为装备牌，其使用之并回复1点体力。若为非装备牌且其体力值不等于你，其失去1点体力。"},
		"xianzhen_jie":   {ID: "xianzhen_jie", Name: "陷阵", Text: "出牌阶段限一次，你可以与一名角色拼点：•若你赢，你本回合对其使用牌无距离和次数限制且无视其防具，你使用【杀】或普通锦囊牌能多指定其为目标；•若你没赢，你本回合不能对其使用【杀】且你的【杀】不计入手牌上限。"},
		"jinjiu_jie":     {ID: "jinjiu_jie", Name: "禁酒", Text: "锁定技，你的【酒】视为点数K的【杀】。其他角色不能于你的回合使用【酒】。"},
		"xuanhuo_jie":    {ID: "xuanhuo_jie", Name: "眩惑", Text: "摸牌阶段结束时，你可以交给一名其他角色两张牌，令其选择一项： 1.对你指定的另一名角色使用一张【杀】； 2.你观看其手牌并获得其两张牌。"},
		"enyuan_jie":     {ID: "enyuan_jie", Name: "恩怨", Text: "当你获得一名其他角色至少两张牌后，你可以令其摸一张牌。当你受到1点伤害后，你可以令伤害来源选择一项： 1.交给你一张红色手牌； 2.失去1点体力。"},
		"lihuo_jie":      {ID: "lihuo_jie", Name: "疠火", Text: "你使用的非火【杀】可以改为火【杀】使用，此牌结算后，若其造成伤害，你弃置一张牌或失去1体力。你使用的火【杀】可以多指定一个目标。"},
		"chunlao_jie":    {ID: "chunlao_jie", Name: "醇醪", Text: "你或你相邻角色的【杀】因弃置置入弃牌堆后，将之置于你的武将牌上，称为“醇”（至多为9）。当一名角色处于濒死状态时，你可以移去X张“醇”视为其使用一张【酒】(X为本轮以此法使用【酒】的次数)。"},
		"zhenlie_jie":    {ID: "zhenlie_jie", Name: "贞烈", Text: "当你成为其他角色【杀】或普通锦囊牌的目标后，你可以失去1点体力令此牌对你无效，然后你可以选择一项： 1.获得使用者一张牌； 2.本回合结束阶段，发动一次“秘计”。"},
		"miji_jie":       {ID: "miji_jie", Name: "秘计", Text: "结束阶段，你可以摸X张牌（X为你已损失的体力值），然后你可以交给其他角色至多X张牌。"},
		"jianmie_jie":    {ID: "jianmie_jie", Name: "翦灭", Text: "出牌阶段限一次，你可与一名其他角色同时选择一种颜色，你与其弃置各自选择颜色的手牌，然后弃置牌较多的角色视为对另一角色使用【决斗】。"},
		"zishou_jie":     {ID: "zishou_jie", Name: "自守", Text: "摸牌阶段，你可以多摸X张牌，你以此法摸牌的结束阶段，若你本回合使用过伤害牌，你弃置X张牌（X为全场势力数）。"},
		"zongshi_jie":    {ID: "zongshi_jie", Name: "宗室", Text: "锁定技，全场每有一个势力，你的手牌上限便+1。其他角色对你造成伤害时，防止此伤害改为令其获得你区域内的一张牌，每个势力限一次。"},
		"xianzhou_jie":   {ID: "xianzhou_jie", Name: "献州", Text: "限定技，出牌阶段，你可以将你装备区里的所有牌交给一名其他角色，然后其选择一项： 1.令你回复X点体力； 2.对其攻击范围内至多X名角色各造成1点伤害。 （X为你给出的牌数）"},
		"qieting_jie":    {ID: "qieting_jie", Name: "窃听", Text: "其他角色的回合结束后，若其本回合未对其他角色造成伤害，你可以选择一项；若其本回合未对其他角色使用过牌，你可以选择两项； 1.将其装备区里的一张牌置入你的装备区； 2.摸一张牌。"},
		"chengxiang_jie": {ID: "chengxiang_jie", Name: "称象", Text: "当你受到1点伤害后，你可以亮出牌堆顶四张牌，获得其中任意张点数和小于等于13的牌；若获得的牌点数和恰好为13，你下次发动“称象”多亮出一张牌。"},
		"renxin_jie":     {ID: "renxin_jie", Name: "仁心", Text: "当一名其他角色进入濒死时，你可以弃置一张装备牌并翻面，然后令其回复至1点体力。"},
		"jiushi_jie":     {ID: "jiushi_jie", Name: "酒诗", Text: "你可以将武将牌翻至背面，视为使用一张【酒】。若你的武将牌背面朝上，你使用的“落英”牌无距离限制且不能被响应。当你受到伤害后，或回合外累计获得至少X张“落英”牌后（X为你体力值上限），若你的武将牌背面朝上，你可以翻至正面。"},
		"ganlu_jie":      {ID: "ganlu_jie", Name: "甘露", Text: "出牌阶段限一次，你可以令两名角色交换装备区里的牌。若X大于你已损失的体力值，你须在选择角色时弃置X张牌（X为其装备区里的牌数之差）。"},
		"buyi_jie":       {ID: "buyi_jie", Name: "补益", Text: "当一名角色进入濒死状态时，你可以选择其一张牌，若此牌不为基本牌，则其弃置此牌，然后回复1点体力。"},
		"dangxian_jie":   {ID: "dangxian_jie", Name: "当先", Text: "回合开始时，你执行一个额外的出牌阶段。此阶段开始时，你可以从牌堆或弃牌堆中获得一张无距离限制的【杀】，然后若你未于此阶段造成过伤害，阶段结束时你对自己造成1点伤害。"},
		"fuli_jie":       {ID: "fuli_jie", Name: "伏枥", Text: "限定技，当你处于濒死状态时，你可以将体力回复至X点且手牌摸至X张（X为全场势力数）。然后若X大于你造成的伤害数，你翻面。"},
	})
	for _, role := range []packRole{
		{role: general("jie_lingtong", "界凌统", packJie, "wu", "male", 4, "xuanfeng_jie")},
		{role: general("jie_chengong", "界陈宫", packJie, "qun", "male", 3, "zhichi", "mingce_jie")},
		{role: general("jie_caozhang", "界曹彰", packJie, "wei", "male", 4, "jiangchi_jie")},
		{role: general("jie_jianyong", "界简雍", packJie, "shu", "male", 3, "zongshi_jianyong", "qiaoshuo_jie")},
		{role: general("jie_yufan", "界虞翻", packJie, "wu", "male", 3, "zongxuan_jie", "zhiyan_jie")},
		{role: general("jie_gaoshun", "界高顺", packJie, "qun", "male", 4, "xianzhen_jie", "jinjiu_jie"), locked: []string{"jinjiu_jie"}},
		{role: general("jie_fazheng", "界法正", packJie, "shu", "male", 3, "xuanhuo_jie", "enyuan_jie")},
		{role: general("jie_chengpu", "界程普", packJie, "wu", "male", 4, "lihuo_jie", "chunlao_jie")},
		{role: general("jie_wangyi", "界王异", packJie, "wei", "female", 3, "zhenlie_jie", "miji_jie")},
		{role: general("jie_zhangchunhua", "界张春华", packJie, "wei", "female", 3, "jueqing", "shangshi", "jianmie_jie")},
		{role: general("jie_liubiao", "界刘表", packJie, "qun", "male", 3, "zishou_jie", "zongshi_jie"), locked: []string{"zongshi_jie"}},
		{role: general("jie_caifuren", "界蔡夫人", packJie, "qun", "female", 3, "xianzhou_jie", "qieting_jie"), noClone: []string{"xianzhou_jie"}},
		{role: general("jie_caochong", "界曹冲", packJie, "wei", "male", 3, "chengxiang_jie", "renxin_jie")},
		{role: general("jie_caozhi", "界曹植", packJie, "wei", "male", 3, "luoying", "jiushi_jie")},
		{role: general("jie_wuguotai", "界吴国太", packJie, "wu", "female", 3, "ganlu_jie", "buyi_jie")},
		{role: general("jie_liaohua", "界廖化", packJie, "shu", "male", 4, "dangxian_jie", "fuli_jie"), locked: []string{"dangxian_jie"}, noClone: []string{"fuli_jie"}},
	} {
		role.register()
	}

	/* ---------- 通用：伤害计数、回合与轮次清理、阵亡清理 ---------- */

	// 一次伤害结算完毕后：累计每名角色造成的伤害数与次数，并依次询问伤害相关技能。
	packOnDamagePrompts(func(g *room, step pendingState) []promptSpec {
		var specs []promptSpec
		if source := step.Source; source >= 0 && source < g.seatCount() && source != step.Target {
			attacker := &g.Players[source]
			attacker.mark("yj1-dmg-points", attacker.Counters["yj1-dmg-points"]+step.Damage)
			attacker.mark("yj1-dmg-events", attacker.Counters["yj1-dmg-events"]+1)
			if attacker.Counters["yj1-lihuo-live"] != 0 {
				attacker.mark("yj1-lihuo-hit", 1)
			}
			if attacker.Counters["yj1-dx-extra"] == g.TurnNumber+1 {
				attacker.mark("yj1-dx-hit", 1)
			}
			// 恩怨：每受到 1 点伤害后，令伤害来源交出红色手牌或失去体力。
			if g.alive(source) && g.yj1Has(step.Target, "enyuan_jie") {
				for range step.Damage {
					specs = append(specs, promptSpec{Key: "enyuan_jie", Name: "恩怨", Seat: step.Target, Source: step.Target, Aim: source, Skip: true,
						Text: fmt.Sprintf("是否令 %s 交给你一张红色手牌或失去 1 点体力？", g.battleLogName(source))})
				}
			}
		}
		if g.alive(step.Target) {
			// 称象：每受到 1 点伤害后各询问一次。
			if g.yj1Has(step.Target, "chengxiang_jie") && len(g.Deck)+len(g.Discard) > 0 {
				for range step.Damage {
					specs = append(specs, promptSpec{Key: "chengxiang_jie", Name: "称象", Seat: step.Target, Source: step.Target, Skip: true,
						Text: "是否亮出牌堆顶的牌，获得点数之和不超过 13 的牌？"})
				}
			}
			// 酒诗：受到伤害后，背面朝上时可以翻至正面。
			if g.Players[step.Target].FaceDown && g.yj1Has(step.Target, "jiushi_jie") {
				specs = append(specs, promptSpec{Key: "jiushi_jie-flip", Name: "酒诗", Seat: step.Target, Source: step.Target, Skip: true,
					Text: "是否发动「酒诗」，将武将牌翻至正面？"})
			}
			// 界张春华的伤逝：受到伤害后也检查手牌数。
			if g.Players[step.Target].Role == "jie_zhangchunhua" && g.hasSkill(step.Target, "shangshi") {
				specs = append(specs, promptSpec{Key: "yj1-shangshi", Name: "伤逝", Seat: step.Target, Source: step.Target, Automatic: true})
			}
		}
		return specs
	})
	registerPrompt("yj1-shangshi", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			g.shangshi(a.Seat)
		}
	}})
	// 失去体力后已损失体力值增加，伤逝需要重新检查。
	packOnHPLoss(func(g *room, seat, count int) {
		if count > 0 && g.Players[seat].Role == "jie_zhangchunhua" && g.hasSkill(seat, "shangshi") {
			g.shangshi(seat)
		}
	})

	packOnTurnReset(func(g *room, seat int) {
		p := &g.Players[seat]
		for _, key := range []string{"yj1-jc-less", "yj1-xz-turn", "yj1-xz-block", "yj1-zl-miji", "yj1-zishou", "yj1-zishou-x", "yj1-zishou-dmg",
			"yj1-dx-extra", "yj1-dx-hit", "yj1-lihuo-live", "yj1-lihuo-hit", "yj1-ganlu-a", "yj1-ganlu-b"} {
			delete(p.Counters, key)
		}
	})
	packOnRoundReset(func(g *room, seat int) {
		delete(g.Players[seat].Counters, "yj1-chun")
	})
	packOnDeathCleanup(func(g *room, target int) {
		p := &g.Players[target]
		for key := range p.Counters {
			if strings.HasPrefix(key, "yj1-") {
				delete(p.Counters, key)
			}
		}
	})
	// 失去的牌不再是被标记的“落英”牌、当先获得的【杀】。
	packOnCardLost(func(g *room, seat int, c card) {
		if c.ID <= 0 {
			return
		}
		delete(g.Players[seat].Counters, "yj1-ly:"+strconv.Itoa(c.ID))
		delete(g.Players[seat].Counters, "yj1-dx-card:"+strconv.Itoa(c.ID))
	})

	/* ---------- 界凌统 · 旋风 ---------- */

	// 逐张结算的失去：把手牌或装备区的牌记入同一次结算的计数，稍后统一判断是否达到两张。
	packOnCardLost(func(g *room, seat int, c card) {
		if c.ID <= 0 {
			return
		}
		// 旋风弃置的牌由引擎的选牌窗口结算，该窗口不通知“因弃置进入弃牌堆”的技能，这里补上。
		if !g.Pending && g.PendingKind == "area-pick" && g.PendingDeclared == "xuanfeng_jie" {
			g.luoying(seat, c)
			g.yj1OnDiscarded(seat, []card{c})
			return
		}
		if g.hasSkill(seat, "xuanfeng_jie") {
			g.yj1NoteXuanfeng(seat, false, c.ID)
		}
	})

	/* ---------- 界简雍 · 巧说（下一张牌为装备牌或延时锦囊时效果作废） ---------- */

	packOnCardUsed(func(g *room, seat int, c card) {
		p := &g.Players[seat]
		if g.Turn == seat && p.QiaoshuoReady && g.hasSkill(seat, "qiaoshuo_jie") && (isEquipKind(c.Kind) || isDelayedKind(c.Kind)) {
			p.QiaoshuoReady = false
			g.record("「巧说」：这张牌没有可以增减的目标，效果作废")
		}
	})

	/* ---------- 界虞翻 · 纵玄 / 界程普 · 醇醪 / 界凌统 · 旋风（整批弃置） ---------- */

	packOnDiscard(func(g *room, seat int, cards []card) { g.yj1OnDiscarded(seat, cards) })

	/* ---------- 界虞翻 · 直言 / 界王异 · 秘计 / 界刘表 · 自守 / 界蔡夫人 · 窃听 ---------- */

	packOn("end", "zhiyan_jie", func(g *room, seat int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, "zhiyan_jie") && (i == seat || g.yj1PrevSeat(i) == seat)
		}) {
			specs = append(specs, promptSpec{Key: "zhiyan_jie", Name: "直言", Seat: owner, Source: owner, Aim: seat,
				Eligible: g.livingTargets(func(int) bool { return true }), MinTargets: 1, MaxTargets: 1, Skip: true,
				Text: "可令一名角色摸一张牌并展示：装备牌则使用并回复 1 点体力；非装备牌且体力值不等于你，其失去 1 点体力"})
		}
		return specs
	})
	packOn("end", "miji_jie", func(g *room, seat int) []promptSpec {
		lost := g.Players[seat].MaxHP - g.Players[seat].HP
		if !g.yj1Has(seat, "miji_jie") || lost <= 0 {
			return nil
		}
		return []promptSpec{{Key: "miji_jie", Name: "秘计", Seat: seat, Source: seat, Aim: seat, Amount: lost, Skip: true,
			Text: fmt.Sprintf("是否摸 %d 张牌（已损失的体力值），然后交给其他角色至多 %d 张牌？", lost, lost)}}
	})
	// 贞烈选择的“本回合结束阶段发动一次秘计”。
	packOn("end", "zhenlie_jie", func(g *room, seat int) []promptSpec {
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool {
			return g.hasSkill(i, "zhenlie_jie") && g.Players[i].Counters["yj1-zl-miji"] == g.TurnNumber+1
		}) {
			lost := g.Players[owner].MaxHP - g.Players[owner].HP
			if lost <= 0 || !g.hasSkill(owner, "miji_jie") {
				continue
			}
			specs = append(specs, promptSpec{Key: "miji_jie", Name: "秘计", Tag: "zhenlie", Seat: owner, Source: owner, Aim: owner, Amount: lost,
				Text: fmt.Sprintf("「贞烈」：发动「秘计」摸 %d 张牌，然后可交给其他角色至多 %d 张牌", lost, lost)})
		}
		return specs
	})
	packOn("end", "zishou_jie", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if g.Turn != seat || p.Counters["yj1-zishou"] != g.TurnNumber+1 || p.Counters["yj1-zishou-dmg"] != g.TurnNumber+1 {
			return nil
		}
		x := p.Counters["yj1-zishou-x"]
		cards := p.handAndGear()
		if x <= 0 || len(cards) == 0 {
			return nil
		}
		n := min(x, len(cards))
		return []promptSpec{{Key: "zishou_jie-discard", Name: "自守", Seat: seat, Source: seat, Aim: seat, Amount: x, Equipment: true,
			MinCards: n, MaxCards: n, Text: fmt.Sprintf("本回合使用过伤害牌，须弃置 %d 张牌", x)}}
	})
	packOn("turn-end", "qieting_jie", func(g *room, seat int) []promptSpec {
		turn := &g.Players[seat]
		if turn.DealtDamage {
			return nil
		}
		oneChoice := turn.Counters["used-on-other"] != 0
		gear := turn.equipment()
		var specs []promptSpec
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "qieting_jie") && i != seat }) {
			spec := promptSpec{Key: "qieting_jie", Name: "窃听", Seat: owner, Source: owner, Aim: seat, Skip: true, MaxCards: 1,
				Options: []string{"摸一张牌"}, OptionCards: map[string]int{"摸一张牌": 0}}
			if len(gear) > 0 {
				spec.Pool = slices.Clone(gear)
				if oneChoice {
					spec.Options = append(spec.Options, "移动装备")
					spec.OptionCards["移动装备"] = 1
				} else {
					spec.Options = append(spec.Options, "摸牌并移动装备")
					spec.OptionCards["摸牌并移动装备"] = 1
				}
			}
			if oneChoice {
				spec.Text = fmt.Sprintf("%s 本回合未对其他角色造成伤害，可摸一张牌或将其一张装备移入你的装备区", g.battleLogName(seat))
			} else {
				spec.Text = fmt.Sprintf("%s 本回合未对其他角色造成伤害且未对其使用过牌，可摸一张牌并将其一张装备移入你的装备区", g.battleLogName(seat))
			}
			specs = append(specs, spec)
		}
		return specs
	})

	/* ---------- 界高顺 · 陷阵（没赢）/ 禁酒 / 界廖化 · 当先获得的【杀】 / 界曹植 · 酒诗 ---------- */

	packOnTargetBlocked(func(g *room, seat int, played card, other int) bool {
		return isSlashKind(played.Kind) && g.yj1XianzhenBlocked(seat, other)
	})
	packOnSlashDivert(func(g *room, source, target int, used *card, damage int) bool {
		if used == nil || !isSlashKind(used.Kind) || !g.yj1XianzhenBlocked(source, target) {
			return false
		}
		g.record(fmt.Sprintf("%s 因「陷阵」本回合不能对 %s 使用【杀】，此【杀】无效", g.battleLogName(source), g.battleLogName(target)))
		g.recordCombat(combatEvent{Type: "blocked", Source: source, Target: target, Card: "slash", Detail: "陷阵"})
		return true
	})
	packOnDiscardExempt(func(g *room, seat, cardID int) bool {
		p := &g.Players[seat]
		if g.hasSkill(seat, "jiangchi_jie") && p.Counters["yj1-jc-less"] == g.TurnNumber+1 && g.yj1HandSlash(seat, cardID) {
			return true
		}
		return g.hasSkill(seat, "xianzhen_jie") && p.Counters["yj1-xz-turn"] == g.TurnNumber+1 && g.yj1HandSlash(seat, cardID)
	})
	packOnWine(false, func(g *room, seat int) (bool, string) {
		if g.Turn != seat && g.alive(g.Turn) && g.hasSkill(g.Turn, "jinjiu_jie") {
			return true, "「禁酒」：不能在高顺的回合使用【酒】"
		}
		return false, ""
	})
	// 疠火：使用的火【杀】可以多指定一个目标。
	packOnSlashTargets(func(g *room, seat int, kind string) int {
		if kind == "fire_slash" && g.hasSkill(seat, "lihuo_jie") {
			return 1
		}
		return 0
	})
	packOnCardNoRange(func(g *room, seat int, c card) bool {
		if c.ID <= 0 {
			return false
		}
		p := &g.Players[seat]
		return g.hasSkill(seat, "dangxian_jie") && p.Counters["yj1-dx-card:"+strconv.Itoa(c.ID)] != 0 ||
			p.FaceDown && g.yj1LuoyingCard(seat, c)
	})
	// 酒诗：背面朝上时使用的“落英”牌不能被【闪】抵消，锦囊不能被无懈响应。
	packOnSlashNoCancel(func(g *room, source, target int, used *card) bool {
		return used != nil && used.ID > 0 && g.Players[source].FaceDown && g.yj1LuoyingCard(source, *used)
	})
	packOnNullifyBlocked(func(g *room, source int) bool {
		return g.LastDamageCard != nil && g.LastDamageCard.ID > 0 && g.Players[source].FaceDown && g.yj1LuoyingCard(source, *g.LastDamageCard)
	})

	/* ---------- 界法正 · 眩惑 / 界曹彰 · 将驰（摸牌阶段结束时） ---------- */

	packOn("draw-end", "xuanhuo_jie", func(g *room, seat int) []promptSpec {
		p := &g.Players[seat]
		if !g.yj1Has(seat, "xuanhuo_jie") || len(p.Hand)+len(p.equipment()) < 2 || !g.hasOtherSeat(seat, func(int) bool { return true }) {
			return nil
		}
		return []promptSpec{{Key: "xuanhuo_jie", Name: "眩惑", Seat: seat, Source: seat, Equipment: true, Skip: true,
			Eligible: g.livingTargets(func(i int) bool { return i != seat }), MinTargets: 1, MaxTargets: 1, MinCards: 2, MaxCards: 2,
			Text: "可交给一名其他角色两张牌，令其对你指定的角色使用【杀】，或由你观看其手牌并获得两张牌"}}
	})
	packOn("draw-end", "jiangchi_jie", func(g *room, seat int) []promptSpec {
		if !g.yj1Has(seat, "jiangchi_jie") {
			return nil
		}
		options := []string{"摸牌"}
		cards := map[string]int{"摸牌": 0}
		if len(g.Players[seat].Hand) > 0 {
			options = append(options, "重铸")
			cards["重铸"] = 1
		}
		return []promptSpec{{Key: "jiangchi_jie", Name: "将驰", Seat: seat, Source: seat, Skip: true, Options: options, OptionCards: cards, MaxCards: 1,
			Text: "摸一张牌且本回合使用【杀】的次数 -1（【杀】不计入手牌上限），或重铸一张手牌且本回合使用【杀】的次数 +1、无距离限制"}}
	})

	/* ---------- 界刘表 · 宗室 / 自守记录 ---------- */

	packOnHandLimit(func(g *room, seat int) int {
		if g.hasSkill(seat, "zongshi_jie") {
			return g.kingdomCount()
		}
		return 0
	})
	packOnDamageTaken(func(g *room, e *packDamageEvent) (bool, []promptSpec) {
		if e.Source < 0 || e.Source >= g.seatCount() || e.Source == e.Target || e.Amount <= 0 || !g.yj1Has(e.Target, "zongshi_jie") || !g.alive(e.Source) {
			return false, nil
		}
		role := roleByID(g.Players[e.Source].Role)
		if role == nil || g.Players[e.Target].Counters["yj1-zs-"+role.Kingdom] != 0 {
			return false, nil
		}
		spec, ok := g.yj1PickSpec("zongshi_jie", "宗室", e.Source, e.Target,
			fmt.Sprintf("%s 的「宗室」防止了此伤害，请选择获得其区域内的一张牌", g.battleLogName(e.Target)), false)
		if !ok {
			return false, nil
		}
		spec.Tag = role.Kingdom
		g.Players[e.Target].mark("yj1-zs-"+role.Kingdom, 1)
		return false, []promptSpec{spec}
	})

	/* ---------- 濒死时的询问：醇醪、仁心、补益 ---------- */

	packOnDying(func(g *room, source, target int) []pendingState {
		var steps []pendingState
		dying := &g.Players[target]
		wineBlocked := g.hasSkill(target, "jinjiu") || g.hasSkill(target, "jinjiu_jie")
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "chunlao_jie") }) {
			need := g.Players[owner].Counters["yj1-chun"] + 1
			if wineBlocked || len(g.Players[owner].Chun) < need {
				continue
			}
			spec := promptSpec{Key: "chunlao_jie", Tag: "dying", Name: "醇醪", Seat: owner, Source: owner, Aim: target, Amount: need, Skip: true,
				Text: fmt.Sprintf("是否移去 %d 张“醇”，令 %s 视为使用一张【酒】？", need, g.battleLogName(target))}
			steps = append(steps, pendingState{Kind: "skill-prompt", SkillPrompt: &spec})
		}
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "renxin_jie") && i != target }) {
			ids := skillCardIDs(g.Players[owner].handAndGear(), func(c card) bool { return isEquipKind(c.Kind) })
			if len(ids) == 0 {
				continue
			}
			spec := promptSpec{Key: "renxin_jie", Tag: "dying", Name: "仁心", Seat: owner, Source: owner, Aim: target, AllowedCards: ids,
				Equipment: true, MinCards: 1, MaxCards: 1, Skip: true,
				Text: fmt.Sprintf("可弃置一张装备牌并翻面，令 %s 回复至 1 点体力", g.battleLogName(target))}
			steps = append(steps, pendingState{Kind: "skill-prompt", SkillPrompt: &spec})
		}
		for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "buyi_jie") }) {
			text := fmt.Sprintf("可选择 %s 的一张牌，若为非基本牌，其弃置此牌并回复 1 点体力", g.battleLogName(target))
			var spec promptSpec
			if owner == target {
				cards := append(dying.handAndGear(), dying.Delayed...)
				if len(cards) == 0 {
					continue
				}
				spec = promptSpec{Key: "buyi_jie", Name: "补益", Pool: cards, MinCards: 1, MaxCards: 1, Text: text}
			} else {
				var ok bool
				if spec, ok = g.yj1PickSpec("buyi_jie", "补益", owner, target, text, true); !ok {
					continue
				}
			}
			spec.Tag, spec.Skip = "dying", true
			spec.Seat, spec.Source, spec.Aim = owner, owner, target
			steps = append(steps, pendingState{Kind: "skill-prompt", SkillPrompt: &spec})
		}
		return steps
	})
	// 伏枥、濒死时的酒诗：不靠手牌的救援手段，让濒死窗口得以打开。
	packOnCanSave(func(g *room, seat, dying int) bool {
		if seat != dying || !g.alive(seat) {
			return false
		}
		return g.yj1CanFuli(seat) || g.hasSkill(seat, "jiushi_jie") && !g.Players[seat].FaceDown
	})

	/* ---------- 界廖化 · 当先：回合开始时执行额外的出牌阶段 ---------- */

	packOnTurnStart(func(g *room, seat int) bool {
		if !g.yj1Has(seat, "dangxian_jie") {
			return false
		}
		p := &g.Players[seat]
		g.DangxianPlay = true
		g.setTablePhase("play")
		g.announceSkill(seat, "dangxian_jie")
		g.record(fmt.Sprintf("%s 发动「当先」，执行一个额外的出牌阶段", g.battleLogName(seat)))
		p.mark("yj1-dx-extra", g.TurnNumber+1)
		p.mark("yj1-dx-hit", 0)
		if spec, ok := g.yj1DangxianSpec(seat); ok {
			g.askPrompt(spec)
		}
		return true
	})
	// 额外出牌阶段结束后紧接准备阶段（awaken 在准备阶段开头调用）：未造成伤害则对自己造成 1 点伤害。
	packOnAwaken(func(g *room, seat int) {
		p := &g.Players[seat]
		if p.Counters["yj1-dx-extra"] != g.TurnNumber+1 {
			return
		}
		p.mark("yj1-dx-extra", 0)
		hit := p.Counters["yj1-dx-hit"]
		p.mark("yj1-dx-hit", 0)
		if hit != 0 || !g.alive(seat) || g.Phase != playing {
			return
		}
		g.announceSkill(seat, "dangxian_jie")
		g.record(fmt.Sprintf("%s 未在「当先」的出牌阶段造成伤害，对自己造成 1 点伤害", g.battleLogName(seat)))
		g.LastDamageCard, g.LastSlashCard = nil, nil
		g.damage(seat, seat, 1, "skill")
	})

	/* ---------- 主动技 ---------- */

	// 巧说：拼点结果沿用引擎的 QiaoshuoReady / QiaoshuoLost。
	registerPindian("qiaoshuo_jie", func(g *room, source, _ int, _, _ card, win bool) {
		p := &g.Players[source]
		p.QiaoshuoReady, p.QiaoshuoLost = win, !win
		if win {
			g.record(fmt.Sprintf("%s 拼点获胜，因「巧说」本回合使用的下一张牌可增减一个目标", g.battleLogName(source)))
		} else {
			g.record(fmt.Sprintf("%s 拼点没赢，「巧说」本回合失效且不能使用锦囊牌", g.battleLogName(source)))
		}
	})
	registerPackSkill("qiaoshuo_jie", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.yj1Has(seat, "qiaoshuo_jie") || p.QiaoshuoLost || len(p.Hand) == 0 {
				return nil
			}
			action := actionFor("qiaoshuo_jie", "", 1, "eligible")
			action.EligibleTargets = g.livingTargets(func(i int) bool { return i != seat && len(g.Players[i].Hand) > 0 })
			if len(action.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{action}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, selected []card, targets []int) error {
			if !g.startPindian("qiaoshuo_jie", seat, targets[0], selected[0]) {
				return requestError{http.StatusConflict, "当前无法拼点"}
			}
			return nil
		},
		// 拼点牌的增减目标由电脑在通用评分里按局面选择，这里只保证用点数最大的牌去拼。
		Cards: yj1HighCardIDs,
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) || len(g.Players[t.seat].Hand) < 2 {
				return 0, false
			}
			best, ok := yj1HighCard(g, t.seat)
			if !ok || best.rank() < 10 {
				return 0, false
			}
			m.CardIDs = []int{best.ID}
			return 2 + 0.4*float64(best.rank()-9), true
		},
	})

	// 陷阵：拼点赢时沿用引擎的 XianzhenTarget（无距离次数限制、无视防具、多指定目标）。
	registerPindian("xianzhen_jie", func(g *room, source, target int, _, _ card, win bool) {
		p := &g.Players[source]
		if win {
			p.XianzhenTarget = target + 1
			g.record(fmt.Sprintf("「陷阵」：%s 本回合对 %s 用牌无距离和次数限制、无视其防具，且可多指定其为目标", g.battleLogName(source), g.battleLogName(target)))
		} else {
			p.mark("yj1-xz-block", target+1)
			p.mark("yj1-xz-turn", g.TurnNumber+1)
			g.record(fmt.Sprintf("「陷阵」：%s 本回合不能对 %s 使用【杀】，其【杀】不计入手牌上限", g.battleLogName(source), g.battleLogName(target)))
		}
	})
	registerPackSkill("xianzhen_jie", packSkill{
		Once: true,
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.yj1Has(seat, "xianzhen_jie") || slices.Contains(p.UsedSkills, "xianzhen_jie") || len(p.Hand) == 0 {
				return nil
			}
			action := actionFor("xianzhen_jie", "", 1, "eligible")
			action.EligibleTargets = g.livingTargets(func(i int) bool { return i != seat && len(g.Players[i].Hand) > 0 })
			if len(action.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{action}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, selected []card, targets []int) error {
			if !g.startPindian("xianzhen_jie", seat, targets[0], selected[0]) {
				return requestError{http.StatusConflict, "当前无法拼点"}
			}
			return nil
		},
		Cards: yj1HighCardIDs,
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) || len(g.Players[t.seat].Hand) < 2 {
				return 0, false
			}
			best, ok := yj1HighCard(g, t.seat)
			if !ok || best.rank() < 9 {
				return 0, false
			}
			m.CardIDs = []int{best.ID}
			return 2.5 + 0.4*float64(best.rank()-8), true
		},
	})

	// 明策：交给一名其他角色一张【杀】或装备牌，其选择视为使用【杀】（造成伤害则双方各摸一张牌）或双方各摸一张牌。
	registerPackSkill("mingce_jie", packSkill{
		Once: true,
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.yj1Has(seat, "mingce_jie") || slices.Contains(p.UsedSkills, "mingce_jie") || !g.hasOtherSeat(seat, func(int) bool { return true }) {
				return nil
			}
			ids := skillCardIDs(p.handAndGear(), func(c card) bool { return isSlashKind(c.Kind) || isEquipKind(c.Kind) })
			if len(ids) == 0 {
				return nil
			}
			action := actionFor("mingce_jie", "", 1, "other")
			action.Equipment, action.AllowedCards = true, ids
			return []skillAction{action}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, selected []card, targets []int) error {
			target := targets[0]
			c := selected[0]
			g.removeCard(seat, c)
			g.receiveCards(target, c)
			g.onCardLost(seat, c)
			g.recordCombat(combatEvent{Type: "give", Source: seat, Target: target, Skill: "mingce_jie", Count: 1}, c)
			g.record(fmt.Sprintf("%s 将%s%s交给 %s", g.battleLogName(seat), suitName(c.suit()), rankName(c.rank()), g.battleLogName(target)))
			g.askPrompt(g.yj1MingceChoice(seat, target))
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, selected []card, m *move) (float64, bool) {
			if !g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			return 5 - 0.45*float64(aiCardValue(selected[0])), true
		},
	})

	// 疠火：非火【杀】当火【杀】使用；结算后造成过伤害须弃一张牌或失去 1 点体力。
	registerPackSkill("lihuo_jie", packSkill{
		Keep: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.yj1Has(seat, "lihuo_jie") || !g.canStrike(seat) {
				return nil
			}
			ids := skillCardIDs(p.Hand, func(c card) bool {
				return (c.Kind == "slash" || c.Kind == "thunder_slash") && g.canPlay(seat, c)
			})
			if len(ids) == 0 {
				return nil
			}
			action := actionFor("lihuo_jie", "fire_slash", 1, "eligible")
			action.Name, action.AllowedCards = "疠火·当火杀使用", ids
			action.EligibleTargets = g.livingTargets(func(i int) bool {
				if i == seat {
					return false
				}
				target, err := g.cardTarget(seat, card{Kind: "fire_slash"}, i)
				return err == nil && target == i
			})
			if len(action.EligibleTargets) == 0 {
				return nil
			}
			action.Targets, action.MinTargets = min(g.maxSlashTargets(seat, "fire_slash"), len(action.EligibleTargets)), 1
			return []skillAction{action}
		},
		Use: func(g *room, seat int, action move, _ skillAction, selected []card, _ []int) error {
			p := &g.Players[seat]
			p.mark("yj1-lihuo-live", 1)
			p.mark("yj1-lihuo-hit", 0)
			g.queuePrompt(promptSpec{Key: "lihuo_jie-after", Name: "疠火", Seat: seat, Source: seat, Automatic: true})
			converted := selected[0]
			converted.OriginalKind, converted.Kind, converted.ConvertedBy = converted.Kind, "fire_slash", "lihuo_jie"
			if err := g.playEffectiveCard(seat, action, converted, selected); err != nil {
				p.mark("yj1-lihuo-live", 0)
				g.PendingQueue = slices.DeleteFunc(g.PendingQueue, func(next pendingState) bool {
					return next.SkillPrompt != nil && next.SkillPrompt.Key == "lihuo_jie-after"
				})
				return err
			}
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, selected []card, m *move) (float64, bool) {
			seat, target := t.seat, m.Target
			if g.sameTeam(seat, target) {
				return 0, false
			}
			fire, plain := selected[0], selected[0]
			fire.Kind = "fire_slash"
			score := t.slashValue(&fire, target, 1) - t.slashValue(&plain, target, 1)
			if g.Players[target].Chained {
				score += 1.5
			}
			m.Targets = []int{target}
			for _, other := range info.EligibleTargets {
				if other != target && !g.sameTeam(seat, other) && len(m.Targets) < info.Targets {
					if value := t.slashValue(&fire, other, 1); value > 1.5 {
						m.Targets = append(m.Targets, other)
						score += value
					}
				}
			}
			cost := 2.0
			if g.Players[seat].HP <= 2 {
				cost += 1.5
			}
			return score - cost, score-cost > 1
		},
	})

	// 自守：摸牌阶段多摸 X 张牌；本回合使用过伤害牌时，结束阶段弃置 X 张。
	registerPackSkill("zishou_jie", packSkill{
		Draw: true,
		Actions: func(g *room, seat int) []skillAction {
			if g.DrawCount <= 0 || !g.yj1Has(seat, "zishou_jie") {
				return nil
			}
			return []skillAction{actionFor("zishou_jie", "draw", 0, "")}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, _ []int) error {
			p := &g.Players[seat]
			x := g.kingdomCount()
			g.AwaitingDraw = false
			drawing := g.DrawingSeat
			g.DrawingSeat = seat + 1
			g.draw(seat, g.DrawCount+x)
			g.DrawingSeat = drawing
			p.mark("yj1-zishou", g.TurnNumber+1)
			p.mark("yj1-zishou-x", x)
			g.record(fmt.Sprintf("%s 发动「自守」，多摸 %d 张牌（全场势力数）", g.battleLogName(seat), x))
			g.enterPlayPhase(seat)
			return nil
		},
		Score: func(g *room, _ aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) {
			return 3, true
		},
	})
	packOnCardUsed(func(g *room, seat int, c card) {
		p := &g.Players[seat]
		if g.Turn == seat && p.Counters["yj1-zishou"] == g.TurnNumber+1 && g.hasSkill(seat, "zishou_jie") && yj1DamageCard(c.Kind) {
			p.mark("yj1-zishou-dmg", g.TurnNumber+1)
		}
	})

	// 翦灭：与一名其他角色各选一种颜色并弃置该颜色手牌，弃得多者视为对另一角色使用【决斗】。
	registerPackSkill("jianmie_jie", packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.yj1Has(seat, "jianmie_jie") || slices.Contains(g.Players[seat].UsedSkills, "jianmie_jie") {
				return nil
			}
			action := actionFor("jianmie_jie", "", 0, "eligible")
			action.EligibleTargets = g.livingTargets(func(i int) bool { return i != seat })
			if len(action.EligibleTargets) == 0 {
				return nil
			}
			return []skillAction{action}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			g.askPrompt(promptSpec{Key: "jianmie_jie-color", Name: "翦灭", Seat: seat, Source: seat, Aim: targets[0],
				Options: []string{"红色", "黑色"},
				Text:    fmt.Sprintf("选择一种颜色：你与 %s 各弃置此颜色的手牌，弃置牌较多者视为对另一角色使用【决斗】", g.battleLogName(targets[0]))})
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			if g.sameTeam(t.seat, m.Target) {
				return 0, false
			}
			surplus := len(g.Players[t.seat].Hand) - g.handLimitFor(t.seat)
			if surplus < 2 {
				return 0, false
			}
			return 2 + 0.5*float64(surplus), true
		},
	})

	// 献州：把装备区的所有牌交给一名其他角色，其令你回复体力或对其攻击范围内的角色造成伤害。
	registerPackSkill("xianzhou_jie", packSkill{
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.yj1Has(seat, "xianzhou_jie") || slices.Contains(p.LimitedSkills, "xianzhou_jie") || len(p.equipment()) == 0 ||
				!g.hasOtherSeat(seat, func(int) bool { return true }) {
				return nil
			}
			return []skillAction{actionFor("xianzhou_jie", "", 0, "other")}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			p := &g.Players[seat]
			target := targets[0]
			p.LimitedSkills = append(p.LimitedSkills, "xianzhou_jie")
			gear := p.equipment()
			for _, c := range gear {
				g.takeSlot(seat, c)
				g.onCardLost(seat, c)
			}
			g.receiveCards(target, gear...)
			g.receivedFrom(target, seat, len(gear))
			g.recordCombat(combatEvent{Type: "give", Source: seat, Target: target, Skill: "xianzhou_jie", Count: len(gear)}, gear...)
			g.record(fmt.Sprintf("%s 发动限定技「献州」，将 %d 张装备交给 %s", g.battleLogName(seat), len(gear), g.battleLogName(target)))
			inRange := g.livingTargets(func(i int) bool { return i != target && g.distance(target, i) <= g.attackRange(target) })
			spec := promptSpec{Key: "xianzhou_jie-choice", Name: "献州", Seat: target, Source: seat, Aim: seat, Amount: len(gear),
				Options: []string{"令其回复体力"}, Text: fmt.Sprintf("令 %s 回复 %d 点体力", g.battleLogName(seat), len(gear))}
			if len(inRange) > 0 {
				spec.Options = append(spec.Options, "对其造成伤害")
				spec.Eligible, spec.MaxTargets = inRange, min(len(gear), len(inRange))
				spec.OptionTargets = map[string]int{"令其回复体力": 0}
				spec.Text = fmt.Sprintf("令 %s 回复 %d 点体力，或对其攻击范围内至多 %d 名角色各造成 1 点伤害", g.battleLogName(seat), len(gear), spec.MaxTargets)
			}
			g.askPrompt(spec)
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, m *move) (float64, bool) {
			seat := t.seat
			self, target := &g.Players[seat], m.Target
			if !g.sameTeam(seat, target) || len(self.equipment()) == 0 {
				return 0, false
			}
			x := len(self.equipment())
			heal := min(x, self.MaxHP-self.HP)
			enemies := g.livingTargets(func(i int) bool {
				return i != target && i != seat && !g.sameTeam(seat, i) && g.distance(target, i) <= g.attackRange(target)
			})
			score := 1 + 1.8*float64(heal) + 1.2*float64(min(len(enemies), x-heal)) - 0.8*float64(x)
			return score, score > 1
		},
	})

	// 甘露：令两名角色交换装备区里的牌；装备数之差超过已损失体力值时须先弃置等量的牌。
	registerPackSkill("ganlu_jie", packSkill{
		Once: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.yj1Has(seat, "ganlu_jie") || slices.Contains(g.Players[seat].UsedSkills, "ganlu_jie") {
				return nil
			}
			action := actionFor("ganlu_jie", "", 0, "eligible")
			action.EligibleTargets = g.livingTargets(func(int) bool { return true })
			if len(action.EligibleTargets) < 2 {
				return nil
			}
			action.Targets, action.MinTargets = 2, 2
			return []skillAction{action}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, targets []int) error {
			p := &g.Players[seat]
			first, second := targets[0], targets[1]
			x := g.yj1GearGap(first, second)
			if x <= p.MaxHP-p.HP {
				g.yj1SwapEquipment(first, second)
				g.record(fmt.Sprintf("「甘露」：%s 与 %s 交换装备区里的牌", g.battleLogName(first), g.battleLogName(second)))
				return nil
			}
			if len(p.handAndGear()) < x {
				return requestError{http.StatusConflict, "「甘露」：两名角色装备数之差超过你已损失的体力值，须弃置等量的牌"}
			}
			p.mark("yj1-ganlu-a", first+1)
			p.mark("yj1-ganlu-b", second+1)
			g.askPrompt(promptSpec{Key: "ganlu_jie-cost", Name: "甘露", Seat: seat, Source: seat, Aim: first, Amount: x, Equipment: true,
				MinCards: x, MaxCards: x, Text: fmt.Sprintf("两名角色装备数之差为 %d，须先弃置 %d 张牌再交换装备", x, x)})
			return nil
		},
		Score: func(g *room, t aiTactics, info skillAction, _ []card, m *move) (float64, bool) {
			seat := t.seat
			self := &g.Players[seat]
			bestScore, bestOther := 0.0, -1
			for _, other := range info.EligibleTargets {
				if other == m.Target {
					continue
				}
				// 令装备更多的敌方角色与己方角色交换装备。
				gap := len(g.Players[other].equipment()) - len(g.Players[m.Target].equipment())
				if gap <= 0 || !g.sameTeam(seat, m.Target) || g.sameTeam(seat, other) {
					continue
				}
				// 装备数之差超过已损失体力值时须弃置等量的牌，弃不够就不选这一对。
				need := max(0, gap-(self.MaxHP-self.HP))
				if need > 0 && len(self.handAndGear()) < gap {
					continue
				}
				if score := 3 + 1.6*float64(gap) - 2.4*float64(need); score > bestScore {
					bestScore, bestOther = score, other
				}
			}
			if bestOther < 0 {
				return 0, false
			}
			m.Targets = []int{m.Target, bestOther}
			return bestScore, bestScore > 1
		},
	})

	// 酒诗：出牌阶段将武将牌翻至背面视为使用【酒】；濒死时也可这样自救。
	registerPackSkill("jiushi_jie", packSkill{
		Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.yj1Has(seat, "jiushi_jie") || p.FaceDown {
				return nil
			}
			if g.Pending {
				if g.PendingKind != "dying" || g.PendingAim != seat || g.yj1CanSelfRescue(seat) {
					return nil
				}
			} else if g.wineBlockReason(seat) != "" || g.Turn != seat {
				return nil
			}
			return []skillAction{actionFor("jiushi_jie", "", 0, "")}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, _ []int) error {
			p := &g.Players[seat]
			if g.Pending && g.PendingKind == "dying" && g.PendingAim == seat {
				g.record(fmt.Sprintf("%s 发动「酒诗」，翻至背面并视为使用一张【酒】自救", g.battleLogName(seat)))
				p.FaceDown = true
				g.heal(seat, 1)
				g.finishDyingRescue(seat)
				return nil
			}
			p.FaceDown = true
			p.Drunk = true
			p.mark("used:analeptic", g.TurnNumber+1)
			g.record(fmt.Sprintf("%s 发动「酒诗」，翻至背面并视为使用一张【酒】", g.battleLogName(seat)))
			return nil
		},
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) {
			// 翻面会跳过下个回合：只在能借此击杀对手时发动。
			seat := t.seat
			if g.Turn != seat || g.Players[seat].Drunk || len(g.Players[seat].Hand) == 0 {
				return 0, false
			}
			for _, c := range g.Players[seat].Hand {
				if !isSlashKind(g.effectiveCard(seat, c).Kind) || !g.canPlay(seat, c) {
					continue
				}
				for _, foe := range g.enemies(seat) {
					if target, err := g.cardTarget(seat, c, foe); err == nil && target == foe && g.Players[foe].HP <= 2 && t.slashValue(&c, foe, 2) > 6 {
						return 2, true
					}
				}
			}
			return 0, false
		},
	})

	// 伏枥：濒死时把体力回复至 X 点、手牌摸至 X 张；X 大于累计造成的伤害数时翻面。
	registerPackSkill("fuli_jie", packSkill{
		Respond: true,
		Actions: func(g *room, seat int) []skillAction {
			if !g.Pending || g.PendingKind != "dying" || g.PendingAim != seat || !g.yj1CanFuli(seat) || g.yj1CanSelfRescue(seat) {
				return nil
			}
			return []skillAction{actionFor("fuli_jie", "", 0, "")}
		},
		Use: func(g *room, seat int, _ move, _ skillAction, _ []card, _ []int) error {
			p := &g.Players[seat]
			p.LimitedSkills = append(p.LimitedSkills, "fuli_jie")
			x := g.kingdomCount()
			g.record(fmt.Sprintf("%s 发动限定技「伏枥」，将体力回复至 %d 点、手牌摸至 %d 张（全场势力数）", g.battleLogName(seat), x, x))
			if p.HP < x {
				g.heal(seat, x-p.HP)
			}
			if len(p.Hand) < x {
				g.draw(seat, x-len(p.Hand))
			}
			dealt := p.Counters["yj1-dmg-points"]
			if x > dealt {
				g.flip(seat)
				g.record(fmt.Sprintf("%s 发动「伏枥」时造成的伤害数（%d）小于 %d，翻面", g.battleLogName(seat), dealt, x))
			} else {
				g.record(fmt.Sprintf("%s 发动「伏枥」时造成的伤害数（%d）不小于 %d，不翻面", g.battleLogName(seat), dealt, x))
			}
			g.finishDyingRescue(seat)
			return nil
		},
		// 濒死窗口里的按钮由电脑按“先用手牌自救”的顺序选择；评分只在濒死时为正。
		Score: func(g *room, t aiTactics, _ skillAction, _ []card, _ *move) (float64, bool) {
			if g.Pending && g.PendingKind == "dying" && g.PendingAim == t.seat && g.yj1CanFuli(t.seat) {
				return 100, true
			}
			return 0, false
		},
	})

	/* ---------- 询问的结算 ---------- */

	// 旋风
	registerPrompt("xuanfeng_jie-check", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || (a.Tag != "equip" && a.Amount < 2) || !g.yj1Has(a.Seat, "xuanfeng_jie") {
			return
		}
		others := g.livingTargets(func(i int) bool {
			return i != a.Seat && len(g.areaPickActions(a.Seat, i, "xuanfeng_jie")) > 0
		})
		if len(others) == 0 {
			return
		}
		cause := "一次性失去了至少两张牌"
		if a.Tag == "equip" {
			cause = "失去了装备区里的牌"
		}
		g.askPrompt(promptSpec{Key: "xuanfeng_jie", Name: "旋风", Seat: a.Seat, Source: a.Seat, Eligible: others,
			MinTargets: 1, MaxTargets: min(2, len(others)), Skip: true,
			Text: fmt.Sprintf("%s，可依次弃置至多两名其他角色共计至多两张牌", cause)})
	}})
	registerPrompt("xuanfeng_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			// 回到旧询问时，目标的牌区可能已经变化。
			steps := make([]pendingState, 0, len(a.Targets))
			for _, target := range a.Targets {
				if len(g.areaPickActions(a.Seat, target, "xuanfeng_jie")) == 0 {
					continue
				}
				steps = append(steps, pendingState{Kind: "area-pick", Source: a.Seat, Target: a.Seat, Aim: target, Declared: "xuanfeng_jie", AreaSeed: rand.Uint64()})
			}
			if len(steps) == 0 {
				return
			}
			g.announceSkill(a.Seat, "xuanfeng_jie")
			g.record(fmt.Sprintf("%s 发动「旋风」，选择 %d 名角色各弃置一张牌", g.battleLogName(a.Seat), len(steps)))
			g.PendingQueue = append(steps, g.PendingQueue...)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(s)
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) && len(a.Targets) < 2 {
					a.Targets = append(a.Targets, target)
				}
			}
			a.Declined = len(a.Targets) == 0
			return a, true
		},
	})

	// 将驰
	registerPrompt("jiangchi_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			p := &g.Players[a.Seat]
			g.announceSkill(a.Seat, "jiangchi_jie")
			switch a.Option {
			case "摸牌":
				g.draw(a.Seat, 1)
				p.ExtraSlash--
				p.mark("yj1-jc-less", g.TurnNumber+1)
				g.record(fmt.Sprintf("%s 发动「将驰」，摸一张牌，本回合使用【杀】的次数 -1 且【杀】不计入手牌上限", g.battleLogName(a.Seat)))
			case "重铸":
				c := a.Cards[0]
				g.removeCard(a.Seat, c)
				g.discardPublic(c)
				g.recordCombat(combatEvent{Type: "discard", Source: a.Seat, Target: a.Seat, Detail: "重铸"}, c)
				g.afterHandLost(a.Seat)
				p.ExtraSlash++
				p.SlashNoDistance = true
				g.record(fmt.Sprintf("%s 发动「将驰」，重铸一张牌，本回合使用【杀】的次数 +1 且无距离限制", g.battleLogName(a.Seat)))
				g.draw(a.Seat, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(s)
			hand := slices.Clone(g.Players[s.Seat].Hand)
			if !slices.ContainsFunc(hand, func(c card) bool { return isSlashKind(c.Kind) }) {
				a.Option = "摸牌"
				return a, true
			}
			slices.SortStableFunc(hand, func(x, y card) int { return aiCardValue(x) - aiCardValue(y) })
			for _, c := range hand {
				if !isSlashKind(c.Kind) {
					a.Option, a.Cards = "重铸", []card{c}
					return a, true
				}
			}
			// 只有【杀】可弃时保留出杀的机会，不发动。
			a.Declined = true
			return a, true
		},
	})

	// 纵玄
	registerPrompt("zongxuan_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			placed := 0
			for i := len(a.Cards) - 1; i >= 0; i-- {
				c := a.Cards[i]
				if j := slices.IndexFunc(g.Discard, func(d card) bool { return d.ID == c.ID }); j >= 0 {
					g.Deck = append(g.Deck, g.Discard[j])
					g.Discard = slices.Delete(g.Discard, j, j+1)
					delete(g.PublicDiscards, c.ID)
					placed++
				}
			}
			if placed > 0 {
				g.announceSkill(a.Seat, "zongxuan_jie")
				g.record(fmt.Sprintf("%s 发动「纵玄」，将 %d 张弃牌置于牌堆顶", g.battleLogName(a.Seat), placed))
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(s)
			drawer := g.nextAliveSeat(g.Turn)
			// 只有接下来轮到己方摸牌时才把好牌放上牌堆顶。
			if s.Seat == g.Turn || drawer < 0 || !g.sameTeam(s.Seat, drawer) || g.TablePhase != "discard" && g.TablePhase != "end" {
				a.Declined = true
				return a, true
			}
			pool := slices.Clone(s.Pool)
			slices.SortStableFunc(pool, func(x, y card) int { return aiCardValue(y) - aiCardValue(x) })
			a.Cards = pool[:min(2, len(pool))]
			return a, true
		},
	})

	// 直言
	registerPrompt("zhiyan_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) == 0 || !g.alive(a.Seat) {
				return
			}
			target := a.Targets[0]
			if !g.alive(target) || len(g.Deck)+len(g.Discard) == 0 {
				return
			}
			c, ok := g.takeTop()
			if !ok {
				return
			}
			g.announceSkill(a.Seat, "zhiyan_jie")
			g.recordCombat(combatEvent{Type: "draw", Source: -1, Target: target, Count: 1})
			g.recordCombat(combatEvent{Type: "reveal", Source: target, Target: target, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: "zhiyan_jie"}, c)
			if isEquipKind(c.Kind) {
				g.equipCard(target, c)
				if g.alive(target) {
					g.heal(target, 1)
				}
				g.record(fmt.Sprintf("%s 发动「直言」：%s 使用「%s」并回复 1 点体力", g.battleLogName(a.Seat), g.battleLogName(target), cardByID(c.Kind).Name))
				return
			}
			g.receiveCards(target, c)
			if g.alive(target) && g.Players[target].HP != g.Players[a.Seat].HP {
				g.record(fmt.Sprintf("%s 发动「直言」：%s 的体力值与其不同，失去 1 点体力", g.battleLogName(a.Seat), g.battleLogName(target)))
				g.loseHP(target, 1)
			} else {
				g.record(fmt.Sprintf("%s 发动「直言」，令 %s 摸一张牌", g.battleLogName(a.Seat), g.battleLogName(target)))
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			mine := g.Players[s.Seat].HP
			best, bestScore := -1, 0.0
			for _, seat := range s.Eligible {
				p := &g.Players[seat]
				switch {
				case g.sameTeam(s.Seat, seat) && p.HP == mine:
					if 3.5 > bestScore {
						best, bestScore = seat, 3.5
					}
				case !g.sameTeam(s.Seat, seat) && p.HP != mine:
					if 1.5 > bestScore {
						best, bestScore = seat, 1.5
					}
				}
			}
			if best < 0 {
				return promptAnswer{Declined: true}.base(s), true
			}
			return promptAnswer{Targets: []int{best}}.base(s), true
		},
	})

	// 明策：收到牌的角色选择，陈宫再指定【杀】的目标；造成伤害后双方各摸一张牌。
	registerPrompt("mingce_jie-choice", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			receiver := &g.Players[a.Seat]
			if a.Option == "视为使用杀" && g.alive(a.Source) && !receiver.NoSlash && !receiver.NoStrike && len(g.yj1SlashTargets(a.Seat)) > 0 {
				g.askPrompt(promptSpec{Key: "mingce_jie-aim", Name: "明策", Seat: a.Source, Source: a.Source, Aim: a.Seat,
					Eligible: g.yj1SlashTargets(a.Seat), MinTargets: 1, MaxTargets: 1,
					Text: fmt.Sprintf("指定一名角色，令 %s 视为对其使用一张【杀】", g.battleLogName(a.Seat))})
				return
			}
			g.record(fmt.Sprintf("%s 选择了「明策」的另一项：%s 与 %s 各摸一张牌", g.battleLogName(a.Seat), g.battleLogName(a.Seat), g.battleLogName(a.Source)))
			if g.alive(a.Seat) {
				g.draw(a.Seat, 1)
			}
			if g.alive(a.Source) {
				g.draw(a.Source, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Option: "你与其各摸一张牌"}.base(s)
			if g.sameTeam(s.Seat, s.Source) {
				for _, target := range g.yj1SlashTargets(s.Seat) {
					if !g.sameTeam(s.Seat, target) {
						a.Option = "视为使用杀"
						break
					}
				}
			}
			return a, true
		},
	})
	registerPrompt("mingce_jie-aim", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) == 0 || !g.alive(a.Source) || !g.alive(a.Aim) || !g.alive(a.Targets[0]) {
				return
			}
			receiver := &g.Players[a.Aim]
			aim := a.Targets[0]
			if receiver.NoSlash || receiver.NoStrike {
				return
			}
			c := card{Kind: "slash", Suit: "none"}
			g.record(fmt.Sprintf("%s 因「明策」视为对 %s 使用【杀】", g.battleLogName(a.Aim), g.battleLogName(aim)))
			g.recordCombat(combatEvent{Source: a.Aim, Target: aim, Card: c.Kind, Suit: "none", Skill: "mingce_jie"}, c)
			g.queuePrompt(promptSpec{Key: "mingce_jie-after", Name: "明策", Seat: a.Source, Source: a.Source, Aim: a.Aim,
				Amount: receiver.Counters["yj1-dmg-events"], Automatic: true})
			g.startAttack(a.Aim, aim, &c)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					return promptAnswer{Targets: []int{target}}.base(s), true
				}
			}
			return promptAnswer{Targets: []int{s.Eligible[0]}}.base(s), true
		},
	})
	registerPrompt("mingce_jie-after", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined || g.Players[a.Aim].Counters["yj1-dmg-events"] == a.Amount {
			return
		}
		g.record("「明策」的【杀】造成了伤害，双方各摸一张牌")
		if g.alive(a.Source) {
			g.draw(a.Source, 1)
		}
		if g.alive(a.Aim) {
			g.draw(a.Aim, 1)
		}
	}})

	// 眩惑：法正交给一名其他角色两张牌。
	registerPrompt("xuanhuo_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) == 0 || !g.alive(a.Seat) || !g.alive(a.Targets[0]) || len(a.Cards) == 0 {
				return
			}
			target := a.Targets[0]
			for _, c := range a.Cards {
				g.removeCard(a.Seat, c)
				g.receiveCards(target, c)
				g.onCardLost(a.Seat, c)
			}
			g.record(fmt.Sprintf("%s 发动「眩惑」，交给 %s 两张牌", g.battleLogName(a.Seat), g.battleLogName(target)))
			g.askPrompt(g.yj1XuanhuoChoice(a.Seat, target))
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(s)
			cards := g.Players[s.Seat].handAndGear()
			if len(cards) < 2 {
				return a, true
			}
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) {
					slices.SortStableFunc(cards, func(x, y card) int { return aiCardValue(x) - aiCardValue(y) })
					a.Declined, a.Targets, a.Cards = false, []int{target}, slices.Clone(cards[:2])
					break
				}
			}
			return a, true
		},
	})
	registerPrompt("xuanhuo_jie-choice", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Source) {
				return
			}
			if a.Option == "使用杀" && !g.Players[a.Seat].NoSlash && !g.Players[a.Seat].NoStrike {
				if slashes := g.yj1XuanhuoSlashes(a.Seat); len(slashes) > 0 {
					g.askPrompt(promptSpec{Key: "xuanhuo_jie-slash", Name: "眩惑", Seat: a.Seat, Source: a.Source, Aim: a.Source,
						AllowedCards: slashes, MinCards: 1, MaxCards: 1, Text: "选择一张【杀】，对法正指定的角色使用"})
					return
				}
			}
			g.yj1XuanhuoTake(a.Source, a.Seat)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			// 只有能借此打到敌人时才使用杀，否则让法正拿走两张牌。
			a := promptAnswer{Option: "你观看其手牌并获得其两张牌"}.base(s)
			if g.sameTeam(s.Seat, s.Source) {
				for _, id := range g.yj1XuanhuoSlashes(s.Seat) {
					c, ok := g.yj1HandCard(s.Seat, id)
					if !ok {
						continue
					}
					for _, aim := range g.yj1SlashAims(s.Seat, g.effectiveCard(s.Seat, c)) {
						if !g.sameTeam(s.Seat, aim) {
							return promptAnswer{Option: "使用杀"}.base(s), true
						}
					}
				}
			}
			return a, true
		},
	})
	registerPrompt("xuanhuo_jie-slash", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Source) || len(a.Cards) != 1 {
				return
			}
			aims := g.yj1SlashAims(a.Seat, a.Cards[0])
			if len(aims) == 0 {
				g.yj1XuanhuoTake(a.Source, a.Seat)
				return
			}
			g.askPrompt(promptSpec{Key: "xuanhuo_jie-aim", Name: "眩惑", Seat: a.Source, Source: a.Source, Aim: a.Seat,
				CardID: a.Cards[0].ID, Eligible: aims, MinTargets: 1, MaxTargets: 1,
				Text: fmt.Sprintf("指定一名角色，令 %s 对其使用【杀】", g.battleLogName(a.Seat))})
		},
	})
	registerPrompt("xuanhuo_jie-aim", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Targets) == 0 || !g.alive(a.Source) || !g.alive(a.Aim) || !g.alive(a.Targets[0]) {
				return
			}
			aim := a.Targets[0]
			c, ok := g.yj1HandCard(a.Aim, a.CardID)
			if !ok || g.Players[a.Aim].NoSlash || g.Players[a.Aim].NoStrike {
				return
			}
			if target, err := g.cardTarget(a.Aim, c, aim); err != nil || target != aim {
				return
			}
			g.record(fmt.Sprintf("%s 因「眩惑」对 %s 使用【杀】", g.battleLogName(a.Aim), g.battleLogName(aim)))
			if err := g.playEffectiveCard(a.Aim, move{Action: "play", Target: aim, Targets: []int{aim}}, g.effectiveCard(a.Aim, c), []card{c}); err != nil {
				g.record("「眩惑」的【杀】未能使用")
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			// 优先打敌人；只剩己方角色时由法正自己承担这一杀。
			a := promptAnswer{Declined: true}.base(s)
			pick := -1
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) {
					pick = target
					break
				}
				if target == s.Seat || pick < 0 {
					pick = target
				}
			}
			if pick >= 0 {
				a.Declined, a.Targets = false, []int{pick}
			}
			return a, true
		},
	})
	registerPrompt("xuanhuo_jie-take", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) || len(a.Cards) == 0 {
				return
			}
			var names []string
			for _, c := range a.Cards {
				if !g.removeCard(a.Aim, c) {
					continue
				}
				g.receiveCards(a.Seat, c)
				g.onCardLost(a.Aim, c)
				names = append(names, cardByID(c.Kind).Name)
			}
			if len(names) == 0 {
				return
			}
			g.record(fmt.Sprintf("%s 观看 %s 的手牌并获得 %s", g.battleLogName(a.Seat), g.battleLogName(a.Aim), strings.Join(names, "、")))
			g.receivedFrom(a.Seat, a.Aim, len(names))
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			pool := slices.Clone(s.Pool)
			slices.SortStableFunc(pool, func(x, y card) int { return aiCardValue(x) - aiCardValue(y) })
			return promptAnswer{Cards: slices.Clone(pool[:min(s.MaxCards, len(pool))])}.base(s), true
		},
	})

	// 恩怨
	registerPrompt("enyuan_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			g.announceSkill(a.Seat, "enyuan_jie")
			spec := promptSpec{Key: "enyuan_jie-reply", Name: "恩怨", Seat: a.Aim, Source: a.Seat, Aim: a.Seat, Options: []string{"失去1点体力"},
				Text: fmt.Sprintf("交给 %s 一张红色手牌，或失去 1 点体力", g.battleLogName(a.Seat))}
			if red := skillCardIDs(g.Players[a.Aim].Hand, func(c card) bool { return g.isRed(a.Aim, c) }); len(red) > 0 {
				spec.Options = []string{"交出红色手牌", "失去1点体力"}
				spec.AllowedCards, spec.MaxCards = red, 1
				spec.OptionCards = map[string]int{"交出红色手牌": 1, "失去1点体力": 0}
			}
			g.askPrompt(spec)
		},
	})
	registerPrompt("enyuan_jie-reply", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Option == "交出红色手牌" && len(a.Cards) == 1 && g.alive(a.Seat) && g.alive(a.Aim) {
				c := a.Cards[0]
				g.removeCard(a.Seat, c)
				g.receiveCards(a.Aim, c)
				g.onCardLost(a.Seat, c)
				g.recordCombat(combatEvent{Type: "give", Source: a.Seat, Target: a.Aim, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: "enyuan_jie", Count: 1}, c)
				g.record(fmt.Sprintf("%s 因「恩怨」交给 %s 一张红色手牌", g.battleLogName(a.Seat), g.battleLogName(a.Aim)))
			} else if !a.Declined && g.alive(a.Seat) {
				g.record(fmt.Sprintf("%s 因「恩怨」失去 1 点体力", g.battleLogName(a.Seat)))
				g.loseHP(a.Seat, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Option: "失去1点体力"}.base(s)
			// 有多余的红桃或方块非救命牌时交牌，否则失去体力更划算。
			self := &g.Players[s.Seat]
			var pick card
			for _, c := range self.Hand {
				if !g.isRed(s.Seat, c) || c.Kind == "peach" || c.Kind == "jink" && self.HP > 1 {
					continue
				}
				if pick.ID == 0 || aiCardValue(c) < aiCardValue(pick) {
					pick = c
				}
			}
			if pick.ID != 0 && (self.HP <= 2 || aiCardValue(pick) <= 4) {
				a.Option, a.Cards = "交出红色手牌", []card{pick}
			}
			return a, true
		},
	})
	registerPrompt("enyuan_jie-draw", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Aim) {
				return
			}
			g.announceSkill(a.Seat, "enyuan_jie")
			g.record(fmt.Sprintf("%s 发动「恩怨」，令 %s 摸一张牌", g.battleLogName(a.Seat), g.battleLogName(a.Aim)))
			g.draw(a.Aim, 1)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !g.sameTeam(s.Seat, s.Aim)}.base(s), true
		},
	})

	// 疠火结算后的代价
	registerPrompt("lihuo_jie-after", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		live, hit := p.Counters["yj1-lihuo-live"], p.Counters["yj1-lihuo-hit"]
		p.mark("yj1-lihuo-live", 0)
		p.mark("yj1-lihuo-hit", 0)
		if live == 0 || hit == 0 || !g.yj1Has(a.Seat, "lihuo_jie") {
			return
		}
		g.announceSkill(a.Seat, "lihuo_jie")
		g.record(fmt.Sprintf("%s 的「疠火」【杀】造成了伤害，须弃置一张牌或失去 1 点体力", g.battleLogName(a.Seat)))
		if len(p.handAndGear()) == 0 {
			g.loseHP(a.Seat, 1)
			return
		}
		g.askPrompt(promptSpec{Key: "lihuo_jie-cost", Name: "疠火", Seat: a.Seat, Source: a.Seat, Equipment: true, MaxCards: 1,
			Options: []string{"弃置一张牌", "失去1点体力"}, OptionCards: map[string]int{"弃置一张牌": 1, "失去1点体力": 0},
			Text: "此【杀】造成了伤害，请弃置一张牌或失去 1 点体力"})
	}})
	registerPrompt("lihuo_jie-cost", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			if a.Option == "弃置一张牌" && len(a.Cards) == 1 {
				g.takeSkillCards(a.Seat, a.Cards)
				g.record(fmt.Sprintf("%s 因「疠火」弃置一张牌", g.battleLogName(a.Seat)))
			} else {
				g.record(fmt.Sprintf("%s 因「疠火」失去 1 点体力", g.battleLogName(a.Seat)))
				g.loseHP(a.Seat, 1)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Option: "失去1点体力"}.base(s)
			p := &g.Players[s.Seat]
			if p.HP < 3 || len(p.Hand) == 0 && len(p.equipment()) == 0 {
				return a, true
			}
			a.Option, a.Cards = "弃置一张牌", g.yj1Cheapest(s.Seat, skillCardIDs(p.handAndGear(), func(card) bool { return true }))
			return a, true
		},
	})

	// 醇醪：濒死时移去“醇”视为使用【酒】，本轮第 n 次使用须移去 n 张。
	registerPrompt("chunlao_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			dying := &g.Players[a.Aim]
			if a.Declined || !g.alive(a.Aim) || dying.HP > 0 || len(p.Chun) < a.Amount {
				return
			}
			cost := slices.Clone(p.Chun[:a.Amount])
			p.Chun = slices.Clone(p.Chun[a.Amount:])
			g.discardPublic(cost...)
			p.mark("yj1-chun", p.Counters["yj1-chun"]+1)
			g.announceSkill(a.Seat, "chunlao_jie")
			g.recordCombat(combatEvent{Source: a.Aim, Target: a.Aim, Card: "analeptic", Suit: "none", Skill: "chunlao_jie", Response: true})
			g.record(fmt.Sprintf("%s 移去 %d 张“醇”，令 %s 视为使用一张【酒】", g.battleLogName(a.Seat), a.Amount, g.battleLogName(a.Aim)))
			g.heal(a.Aim, 1)
			// 仍在濒死：可以继续发动，代价累加。
			if need := p.Counters["yj1-chun"] + 1; g.alive(a.Seat) && g.alive(a.Aim) && dying.HP <= 0 && len(p.Chun) >= need {
				spec := promptSpec{Key: "chunlao_jie", Tag: "dying", Name: "醇醪", Seat: a.Seat, Source: a.Seat, Aim: a.Aim, Amount: need, Skip: true,
					Text: fmt.Sprintf("%s 仍处于濒死状态，是否再移去 %d 张“醇”令其视为使用一张【酒】？", g.battleLogName(a.Aim), need)}
				g.PendingQueue = append([]pendingState{{Kind: "skill-prompt", SkillPrompt: &spec}}, g.PendingQueue...)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Declined: !g.sameTeam(s.Seat, s.Aim)}.base(s), true
		},
	})

	// 贞烈
	registerPrompt("zhenlie_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || len(g.PendingQueue) == 0 || !g.hasSkill(a.Seat, "zhenlie_jie") {
				return
			}
			// 放弃时这一步仍留在队列里，按原结算继续；发动则移除这张牌对本人的结算。
			next := g.PendingQueue[0]
			g.PendingQueue = g.PendingQueue[1:]
			if next.Kind == "trick-check" && len(g.PendingQueue) > 0 && g.PendingQueue[0].Followup && g.PendingQueue[0].Target == a.Seat {
				g.PendingQueue = g.PendingQueue[1:]
			}
			g.announceSkill(a.Seat, "zhenlie_jie")
			g.recordCombat(combatEvent{Type: "blocked", Source: a.Source, Target: a.Seat, Card: a.CardKind, Detail: "贞烈使此牌无效"})
			g.record(fmt.Sprintf("%s 发动「贞烈」，令 %s 的牌对其无效", g.battleLogName(a.Seat), g.battleLogName(a.Source)))
			options := []string{"本回合结束阶段发动秘计"}
			if g.alive(a.Source) && g.areaCardCount(a.Source) > 0 {
				options = append([]string{"获得使用者一张牌"}, options...)
			}
			g.queuePrompt(promptSpec{Key: "zhenlie_jie-choice", Name: "贞烈", Seat: a.Seat, Source: a.Source, Aim: a.Seat, Options: options,
				Text: "失去 1 点体力后，可获得使用者一张牌，或于本回合结束阶段发动一次「秘计」"})
			g.loseHP(a.Seat, 1)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			beneficial := s.CardKind == "god_salvation" || s.CardKind == "amazing_grace"
			return promptAnswer{Declined: g.Players[s.Seat].HP < 2 || beneficial}.base(s), true
		},
	})
	registerPrompt("zhenlie_jie-choice", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			if a.Option != "获得使用者一张牌" {
				g.Players[a.Seat].mark("yj1-zl-miji", g.TurnNumber+1)
				g.record(fmt.Sprintf("%s 将于本回合结束阶段发动一次「秘计」", g.battleLogName(a.Seat)))
				return
			}
			if spec, ok := g.yj1PickSpec("zhenlie_jie-take", "贞烈", a.Seat, a.Source, "选择获得使用者的一张牌", false); ok {
				g.askPrompt(spec)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Option: "本回合结束阶段发动秘计"}.base(s)
			if slices.Contains(s.Options, "获得使用者一张牌") && g.alive(s.Source) && g.areaCardCount(s.Source) > 0 {
				a.Option = "获得使用者一张牌"
			}
			return a, true
		},
	})
	registerPrompt("zhenlie_jie-take", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) {
				return
			}
			if c, ok := g.yj1Picked(a.Aim, a.Option); ok {
				g.yj1GainFrom(a.Seat, a.Aim, c, "zhenlie_jie")
				g.record(fmt.Sprintf("%s 因「贞烈」获得 %s 的一张牌", g.battleLogName(a.Seat), g.battleLogName(a.Aim)))
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return g.yj1PickAnswer(s), true },
	})

	// 秘计：摸 X 张牌，然后可以把至多 X 张牌分次交给其他角色。
	registerPrompt("miji_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.announceSkill(a.Seat, "miji_jie")
			g.record(fmt.Sprintf("%s 发动「秘计」，摸 %d 张牌", g.battleLogName(a.Seat), a.Amount))
			g.draw(a.Seat, a.Amount)
			g.yj1AskMijiGive(a.Seat, min(a.Amount, len(g.Players[a.Seat].Hand)))
		},
		AI: func(g *room, _ promptSpec) (promptAnswer, bool) {
			// 摸牌总是有收益，直接发动。
			return promptAnswer{}, true
		},
	})
	registerPrompt("miji_jie-give", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			target := a.Targets[0]
			for _, c := range a.Cards {
				if !g.removeCard(a.Seat, c) {
					continue
				}
				g.receiveCards(target, c)
				g.onCardLost(a.Seat, c)
			}
			if len(a.Cards) == 0 {
				return
			}
			g.record(fmt.Sprintf("「秘计」：%s 将 %d 张牌交给 %s", g.battleLogName(a.Seat), len(a.Cards), g.battleLogName(target)))
			g.yj1AskMijiGive(a.Seat, a.Amount-len(a.Cards))
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(s)
			best, bestCards := -1, 0
			for _, target := range s.Eligible {
				if g.sameTeam(s.Seat, target) && (best < 0 || len(g.Players[target].Hand) < bestCards) {
					best, bestCards = target, len(g.Players[target].Hand)
				}
			}
			hand := slices.Clone(g.Players[s.Seat].Hand)
			if best < 0 || len(hand) == 0 || g.handLimitFor(s.Seat) >= len(hand) && bestCards >= 2 {
				return a, true
			}
			slices.SortStableFunc(hand, func(x, y card) int { return aiCardValue(x) - aiCardValue(y) })
			a.Declined = false
			a.Targets, a.Cards = []int{best}, hand[:min(s.MaxCards, len(hand))]
			return a, true
		},
	})

	// 翦灭
	registerPrompt("jianmie_jie-color", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			color := 1
			if a.Option == "黑色" {
				color = 2
			}
			if a.Declined || !g.alive(a.Source) {
				return
			}
			if a.Seat == a.Source {
				g.Players[a.Seat].mark("yj1-jm-mine", color)
				if g.alive(a.Aim) {
					g.askPrompt(promptSpec{Key: "jianmie_jie-color", Name: "翦灭", Seat: a.Aim, Source: a.Source, Aim: a.Aim, Tag: "target",
						Options: []string{"红色", "黑色"}, Text: fmt.Sprintf("%s 发动「翦灭」，请选择一种颜色", g.battleLogName(a.Source))})
				}
				return
			}
			g.jieYj1JianmieResolve(a.Source, a.Seat, color)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			hand := g.Players[s.Seat].Hand
			red := 0
			for _, c := range hand {
				if g.isRed(s.Seat, c) {
					red++
				}
			}
			more, fewer := "红色", "黑色"
			if red*2 < len(hand) {
				more, fewer = "黑色", "红色"
			}
			// 对手弃少的颜色；张春华手牌超过上限时弃多的颜色换取决斗，其余情况也弃少的颜色。
			option := fewer
			if s.Seat == s.Source && len(hand) > g.handLimitFor(s.Seat) {
				option = more
			}
			return promptAnswer{Option: option}.base(s), true
		},
	})

	// 自守：结束阶段弃牌
	registerPrompt("zishou_jie-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.record(fmt.Sprintf("%s 本回合使用过伤害牌，因「自守」弃置 %d 张牌", g.battleLogName(a.Seat), len(a.Cards)))
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			return promptAnswer{Cards: g.yj1Cheapest(s.Seat, skillCardIDs(g.Players[s.Seat].handAndGear(), func(card) bool { return true }), s.Amount)}.base(s), true
		},
	})

	// 宗室：伤害来源选择获得刘表区域内的一张牌，伤害防止。
	registerPrompt("zongshi_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) || !g.alive(a.Aim) || g.areaCardCount(a.Aim) == 0 {
				return
			}
			c, ok := g.yj1Picked(a.Aim, a.Option)
			if !ok {
				c, ok = g.areaCard(a.Aim)
			}
			if ok {
				g.yj1GainFrom(a.Seat, a.Aim, c, "zongshi_jie")
			}
			g.announceSkill(a.Aim, "zongshi_jie")
			g.record(fmt.Sprintf("%s 的「宗室」防止了伤害，%s 获得其区域内的一张牌", g.battleLogName(a.Aim), g.battleLogName(a.Seat)))
			g.packCancelDamage()
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) { return g.yj1PickAnswer(s), true },
	})

	// 献州：收到装备的角色选择
	registerPrompt("xianzhou_jie-choice", promptHandler{
		Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
			if (a.Option == "令其回复体力") != (len(a.Targets) == 0) {
				return promptError("选择造成伤害时才需要指定目标")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			if a.Option == "令其回复体力" {
				if g.alive(a.Aim) {
					g.heal(a.Aim, a.Amount)
					g.record(fmt.Sprintf("%s 选择令 %s 回复 %d 点体力", g.battleLogName(a.Seat), g.battleLogName(a.Aim), a.Amount))
				}
				return
			}
			g.record(fmt.Sprintf("%s 选择对 %d 名角色各造成 1 点伤害", g.battleLogName(a.Seat), len(a.Targets)))
			for i := len(a.Targets) - 1; i >= 0; i-- {
				g.PendingQueue = append([]pendingState{{Kind: "skill-damage", Source: a.Seat, Target: a.Targets[i], Damage: 1}}, g.PendingQueue...)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Option: "令其回复体力"}.base(s)
			heal := 0
			if g.alive(s.Aim) && g.sameTeam(s.Seat, s.Aim) {
				heal = min(s.Amount, g.Players[s.Aim].MaxHP-g.Players[s.Aim].HP)
			}
			var foes []int
			for _, target := range s.Eligible {
				if !g.sameTeam(s.Seat, target) && len(foes) < s.MaxTargets {
					foes = append(foes, target)
				}
			}
			if len(foes) > 0 && 1.5*float64(len(foes)) > 1.8*float64(heal) {
				a.Option, a.Targets = "对其造成伤害", foes
			}
			return a, true
		},
	})

	// 窃听
	registerPrompt("qieting_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined {
				return
			}
			g.announceSkill(a.Seat, "qieting_jie")
			if strings.Contains(a.Option, "摸") {
				g.draw(a.Seat, 1)
				g.record(fmt.Sprintf("%s 发动「窃听」，摸一张牌", g.battleLogName(a.Seat)))
			}
			if strings.Contains(a.Option, "移动装备") && g.alive(a.Aim) && len(a.Cards) == 1 && g.takeSlot(a.Aim, a.Cards[0]) {
				g.equipCard(a.Seat, a.Cards[0])
				g.onCardLost(a.Aim, a.Cards[0])
				g.record(fmt.Sprintf("%s 发动「窃听」，将 %s 的「%s」置入自己的装备区", g.battleLogName(a.Seat), g.battleLogName(a.Aim), cardByID(a.Cards[0].Kind).Name))
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(s)
			self := &g.Players[s.Seat]
			both := slices.Contains(s.Options, "摸牌并移动装备")
			if !both && !slices.Contains(s.Options, "移动装备") {
				a.Option = "摸一张牌"
				return a, true
			}
			// 只移动到自己空着的装备栏里的装备。
			free := -1
			for i, c := range s.Pool {
				if slot := self.slot(c.Kind); slot != nil && *slot == nil && (free < 0 || aiCardValue(c) > aiCardValue(s.Pool[free])) {
					free = i
				}
			}
			switch {
			case both:
				a.Option, a.Cards = "摸牌并移动装备", []card{s.Pool[max(0, free)]}
			case free >= 0:
				a.Option, a.Cards = "移动装备", []card{s.Pool[free]}
			default:
				a.Option = "摸一张牌"
			}
			return a, true
		},
	})

	// 称象：亮出牌堆顶四张牌（上次恰好 13 点时多一张），获得点数之和不超过 13 的牌。
	registerPrompt("chengxiang_jie", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if a.Declined {
			return
		}
		p := &g.Players[a.Seat]
		count := 4 + min(1, p.Counters["yj1-cx-bonus"])
		p.mark("yj1-cx-bonus", 0)
		var pool []card
		for range count {
			c, ok := g.takeTop()
			if !ok {
				break
			}
			pool = append(pool, c)
		}
		if len(pool) == 0 {
			return
		}
		g.announceSkill(a.Seat, "chengxiang_jie")
		g.recordCombat(combatEvent{Type: "reveal", Source: a.Seat, Target: a.Seat, Skill: "chengxiang_jie", Detail: "展示牌堆顶的牌"}, pool...)
		g.askPrompt(promptSpec{Key: "chengxiang_jie-pick", Name: "称象", Seat: a.Seat, Source: a.Seat, Pool: pool, PoolOwned: true,
			MinCards: 0, MaxCards: len(pool), Skip: true, Text: "选择点数之和不超过 13 的牌获得"})
	}})
	registerPrompt("chengxiang_jie-pick", promptHandler{
		Validate: func(_ *room, _ promptSpec, a promptAnswer) error {
			if yj1RankSum(a.Cards) > 13 {
				return promptError("选择的牌点数和不能超过 13")
			}
			return nil
		},
		Resolve: func(g *room, a promptAnswer) {
			g.receiveCards(a.Seat, a.Cards...)
			for _, c := range a.Pool {
				if !slices.ContainsFunc(a.Cards, func(picked card) bool { return picked.ID == c.ID }) {
					g.discardPublic(c)
				}
			}
			if total := yj1RankSum(a.Cards); total > 0 {
				g.record(fmt.Sprintf("%s 发动「称象」，获得 %d 张点数和为 %d 的牌", g.battleLogName(a.Seat), len(a.Cards), total))
				if total == 13 {
					g.Players[a.Seat].mark("yj1-cx-bonus", 1)
					g.record("点数和恰好为 13，下次发动「称象」多亮出一张牌")
				}
			}
		},
		AI: func(_ *room, s promptSpec) (promptAnswer, bool) {
			var best []card
			bestValue := 0
			for mask := 1; mask < 1<<len(s.Pool); mask++ {
				var picked []card
				total, value := 0, 0
				for i, c := range s.Pool {
					if mask&(1<<i) != 0 {
						total, value = total+c.rank(), value+aiCardValue(c)
						picked = append(picked, c)
					}
				}
				if total <= 13 && value > bestValue {
					best, bestValue = picked, value
				}
			}
			return promptAnswer{Cards: best}.base(s), true
		},
	})

	// 仁心：濒死时弃置一张装备牌并翻面，令其回复至 1 点体力。
	registerPrompt("renxin_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) == 0 || !g.alive(a.Aim) || g.Players[a.Aim].HP > 0 {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.flip(a.Seat)
			g.announceSkill(a.Seat, "renxin_jie")
			g.record(fmt.Sprintf("%s 发动「仁心」，弃置一张装备牌并翻面，令 %s 回复至 1 点体力", g.battleLogName(a.Seat), g.battleLogName(a.Aim)))
			if g.alive(a.Aim) && g.Players[a.Aim].HP < 1 {
				g.heal(a.Aim, 1-g.Players[a.Aim].HP)
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(s)
			if g.sameTeam(s.Seat, s.Aim) {
				a.Declined, a.Cards = false, g.yj1Cheapest(s.Seat, s.AllowedCards)
			}
			return a, true
		},
	})

	// 酒诗：翻至正面
	registerPrompt("jiushi_jie-flip", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			if a.Declined || !g.alive(a.Seat) || !p.FaceDown || !g.hasSkill(a.Seat, "jiushi_jie") {
				return
			}
			p.mark("yj1-ly-n", 0)
			g.announceSkill(a.Seat, "jiushi_jie")
			g.flip(a.Seat)
			g.record(fmt.Sprintf("%s 发动「酒诗」，翻至正面", g.battleLogName(a.Seat)))
		},
	})

	// 甘露：须弃牌时的代价
	registerPrompt("ganlu_jie-cost", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			p := &g.Players[a.Seat]
			first, second := p.Counters["yj1-ganlu-a"]-1, p.Counters["yj1-ganlu-b"]-1
			p.mark("yj1-ganlu-a", 0)
			p.mark("yj1-ganlu-b", 0)
			if a.Declined || len(a.Cards) != a.Amount || first < 0 || second < 0 || !g.alive(first) || !g.alive(second) {
				return
			}
			g.takeSkillCards(a.Seat, a.Cards)
			g.record(fmt.Sprintf("%s 因「甘露」弃置 %d 张牌", g.battleLogName(a.Seat), len(a.Cards)))
			g.yj1SwapEquipment(first, second)
			g.record(fmt.Sprintf("「甘露」：%s 与 %s 交换装备区里的牌", g.battleLogName(first), g.battleLogName(second)))
		},
	})

	// 补益：濒死角色的牌不为基本牌时弃置并回复 1 点体力。
	registerPrompt("buyi_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Aim) || g.Players[a.Aim].HP > 0 {
				return
			}
			var c card
			if a.Seat == a.Aim {
				if len(a.Cards) == 0 {
					return
				}
				c = a.Cards[0]
			} else if picked, ok := g.yj1Picked(a.Aim, a.Option); ok {
				c = picked
			} else {
				return
			}
			g.announceSkill(a.Seat, "buyi_jie")
			kind := c.delayedKind()
			g.recordCombat(combatEvent{Type: "reveal", Source: a.Aim, Target: a.Aim, Card: kind, Suit: g.effectiveSuit(a.Aim, c), Rank: c.rank(), Skill: "buyi_jie"}, c)
			g.record(fmt.Sprintf("「补益」展示了 %s 的%s%s「%s」", g.battleLogName(a.Aim), suitName(g.effectiveSuit(a.Aim, c)), rankName(c.rank()), cardByID(kind).Name))
			if isBasicKind(kind) {
				return
			}
			if !g.yj1DiscardFromDelayed(a.Aim, c) {
				g.takeSkillCards(a.Aim, []card{c})
			}
			if g.alive(a.Aim) {
				g.heal(a.Aim, 1)
				g.record(fmt.Sprintf("%s 因「补益」弃置此牌并回复 1 点体力", g.battleLogName(a.Aim)))
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{Declined: true}.base(s)
			if s.Seat != s.Aim && !g.sameTeam(s.Seat, s.Aim) {
				return a, true
			}
			if s.Seat == s.Aim {
				if ids := skillCardIDs(s.Pool, func(c card) bool { return !isBasicKind(c.delayedKind()) }); len(ids) > 0 {
					a.Declined, a.Cards = false, g.yj1Cheapest(s.Seat, ids)
				}
				return a, true
			}
			// 优先拿确定不是基本牌的装备牌或判定区的牌，否则随机取手牌。
			pick, value := "", 0
			for _, c := range g.Players[s.Aim].equipment() {
				if option := "装备·" + cardByID(c.Kind).Name; slices.Contains(s.Options, option) && (pick == "" || aiCardValue(c) < value) {
					pick, value = option, aiCardValue(c)
				}
			}
			for _, c := range g.Players[s.Aim].Delayed {
				if option := "判定区·" + cardByID(c.delayedKind()).Name; slices.Contains(s.Options, option) && pick == "" {
					pick = option
				}
			}
			if pick == "" && slices.Contains(s.Options, yj1HandOption) {
				pick = yj1HandOption
			}
			if pick == "" {
				return a, true
			}
			a.Declined, a.Option = false, pick
			return a, true
		},
	})

	// 当先：从牌堆或弃牌堆获得一张无距离限制的【杀】
	registerPrompt("dangxian_jie", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || !g.alive(a.Seat) {
				return
			}
			if a.Option != "从牌堆获得" {
				pool := g.yj1SlashInDiscard()
				if len(pool) == 0 {
					return
				}
				g.askPrompt(promptSpec{Key: "dangxian_jie-pick", Name: "当先", Seat: a.Seat, Source: a.Seat, Pool: pool, MinCards: 1, MaxCards: 1,
					Text: "选择弃牌堆中的一张【杀】获得"})
				return
			}
			if len(g.Deck) == 0 && !g.reshuffleDeck() {
				return
			}
			positions := g.yj1SlashPositions()
			if len(positions) == 0 {
				return
			}
			i := positions[rand.IntN(len(positions))]
			c := g.Deck[i]
			g.Deck = slices.Delete(g.Deck, i, i+1)
			g.yj1GainDangxianSlash(a.Seat, c, true)
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			a := promptAnswer{}.base(s)
			switch {
			case slices.Contains(s.Options, "从弃牌堆获得"):
				a.Option = "从弃牌堆获得"
			case slices.Contains(s.Options, "从牌堆获得"):
				a.Option = "从牌堆获得"
			default:
				a.Declined = true
			}
			return a, true
		},
	})
	registerPrompt("dangxian_jie-pick", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || len(a.Cards) == 0 {
				return
			}
			if i := slices.IndexFunc(g.Discard, func(d card) bool { return d.ID == a.Cards[0].ID }); i >= 0 {
				c := g.Discard[i]
				if g.removeDiscard(c) {
					g.yj1GainDangxianSlash(a.Seat, c, false)
				}
			}
		},
		AI: func(g *room, s promptSpec) (promptAnswer, bool) {
			best := s.Pool[0]
			for _, c := range s.Pool {
				if aiCardValue(c) > aiCardValue(best) {
					best = c
				}
			}
			return promptAnswer{Cards: []card{best}}.base(s), true
		},
	})
}

/* ---------- 供核心流程调用的挂接点（各一行，不相关时为空操作） ---------- */

// jieYj1OnEquipLost 在装备区的牌离开装备区后调用（弃置、被获得与替换装备都会经过 equipmentLost）。
func (g *room) jieYj1OnEquipLost(seat int) {
	if g.Phase == playing && g.hasSkill(seat, "xuanfeng_jie") {
		g.yj1NoteXuanfeng(seat, true)
	}
}

// jieYj1OnEffectiveCard 界高顺的【酒】视为【杀】，写法与引擎对旧「禁酒」的处理一致。
func (g *room) jieYj1OnEffectiveCard(seat int, c *card) {
	if c.Kind == "analeptic" && g.hasSkill(seat, "jinjiu_jie") {
		c.OriginalKind, c.Kind = c.Kind, "slash"
	}
}

// jieYj1OnReceivedFrom 一名角色从另一名角色处获得至少两张牌后调用。
func (g *room) jieYj1OnReceivedFrom(seat, giver, count int) {
	if count < 2 || seat == giver || !g.yj1Has(seat, "enyuan_jie") || !g.alive(giver) {
		return
	}
	g.queuePrompt(promptSpec{Key: "enyuan_jie-draw", Name: "恩怨", Seat: seat, Source: seat, Aim: giver, Skip: true,
		Text: fmt.Sprintf("获得了 %s 的至少两张牌，是否令其摸一张牌？", g.battleLogName(giver))})
}

// jieYj1OnZhenlie 承接界王异的「贞烈」：【杀】、单体锦囊与群体锦囊指定目标后询问。
func (g *room) jieYj1OnZhenlie(next pendingState) bool {
	if next.Source < 0 || next.Source == next.Target || !g.yj1Has(next.Target, "zhenlie_jie") {
		return false
	}
	next.Prompted = true
	g.PendingQueue = append([]pendingState{next}, g.PendingQueue...)
	name := "杀"
	if next.Kind != "slash-target" {
		name = "【" + cardByID(next.Declared).Name + "】"
	}
	g.askPrompt(promptSpec{Key: "zhenlie_jie", Name: "贞烈", Tag: next.Kind, Seat: next.Target, Source: next.Source, Aim: next.Target,
		CardKind: next.Declared, Skip: true,
		Text: fmt.Sprintf("可失去 1 点体力令 %s 使用的%s对你无效，然后获得其一张牌或于本回合结束阶段发动「秘计」", g.battleLogName(next.Source), name)})
	return true
}

// jieYj1OnLuoying 记下“落英”获得的牌：背面朝上时这些牌无距离限制且不能被响应；回合外的累计可用来翻回正面。
func (g *room) jieYj1OnLuoying(seat int, cards []card) {
	if !g.hasSkill(seat, "jiushi_jie") {
		return
	}
	p := &g.Players[seat]
	for _, c := range cards {
		p.mark("yj1-ly:"+strconv.Itoa(c.ID), 1)
	}
	if g.Turn == seat {
		return
	}
	p.mark("yj1-ly-n", p.Counters["yj1-ly-n"]+len(cards))
	if !p.FaceDown || p.Counters["yj1-ly-n"] < p.MaxHP {
		return
	}
	g.queuePrompt(promptSpec{Key: "jiushi_jie-flip", Name: "酒诗", Seat: seat, Source: seat, Skip: true,
		Text: "回合外累计获得的“落英”牌已达到体力值上限，是否翻至正面？"})
}

/* ---------- 工具 ---------- */

// yj1Has 判断席位是否存活且拥有技能。
func (g *room) yj1Has(seat int, id string) bool {
	return seat >= 0 && seat < g.seatCount() && g.alive(seat) && g.hasSkill(seat, id)
}

// yj1PrevSeat 返回上家（行动顺序上的上一名存活角色）。
func (g *room) yj1PrevSeat(seat int) int {
	n := g.seatCount()
	for i := 1; i < n; i++ {
		if prev := ((seat-i)%n + n) % n; g.alive(prev) {
			return prev
		}
	}
	return -1
}

func (g *room) yj1Adjacent(a, b int) bool {
	return g.nextAliveSeat(a) == b || g.yj1PrevSeat(a) == b
}

// yj1NoteXuanfeng 把一次结算里的失去记入排队的检查步骤：步骤被丢弃时计数一并丢弃，不会残留。
func (g *room) yj1NoteXuanfeng(seat int, equip bool, ids ...int) {
	var spec *promptSpec
	for i := range g.PendingQueue {
		if next := g.PendingQueue[i].SkillPrompt; next != nil && next.Key == "xuanfeng_jie-check" && next.Seat == seat {
			spec = next
			break
		}
	}
	if spec == nil {
		g.queuePrompt(promptSpec{Key: "xuanfeng_jie-check", Name: "旋风", Seat: seat, Source: seat, Automatic: true})
		spec = g.PendingQueue[0].SkillPrompt
	}
	if equip {
		spec.Tag = "equip"
	}
	for _, id := range ids {
		if !slices.Contains(spec.Eligible, id) {
			spec.Eligible = append(spec.Eligible, id)
			spec.Amount++
		}
	}
}

func (g *room) yj1XianzhenBlocked(seat, other int) bool {
	p := &g.Players[seat]
	return g.Turn == seat && g.hasSkill(seat, "xianzhen_jie") && p.Counters["yj1-xz-turn"] == g.TurnNumber+1 && p.Counters["yj1-xz-block"] == other+1
}

func (g *room) yj1HandSlash(seat, cardID int) bool {
	return slices.ContainsFunc(g.Players[seat].Hand, func(c card) bool { return c.ID == cardID && isSlashKind(g.effectiveCard(seat, c).Kind) })
}

func (g *room) yj1LuoyingCard(seat int, c card) bool {
	return g.hasSkill(seat, "jiushi_jie") && g.Players[seat].Counters["yj1-ly:"+strconv.Itoa(c.ID)] != 0
}

// yj1SlashTargets 视为使用【杀】时可以指定的角色：使用者以外的存活角色，不受攻击范围限制，不含空城的无手牌角色。
func (g *room) yj1SlashTargets(user int) []int {
	if g.Players[user].SelfOnlyTurn == g.TurnNumber+1 {
		return nil
	}
	return g.livingTargets(func(i int) bool {
		return i != user && !(g.hasSkill(i, "kongcheng") && len(g.Players[i].Hand) == 0) &&
			!g.packTargetBlocked(user, card{Kind: "slash"}, i)
	})
}

// yj1SlashAims user 使用杀 c 时可以合法指定的角色。
func (g *room) yj1SlashAims(user int, c card) []int {
	return g.livingTargets(func(i int) bool {
		if i == user {
			return false
		}
		target, err := g.cardTarget(user, c, i)
		return err == nil && target == i
	})
}

func (g *room) yj1HandCard(seat int, id int) (card, bool) {
	if i := slices.IndexFunc(g.Players[seat].Hand, func(c card) bool { return c.ID == id }); i >= 0 {
		return g.Players[seat].Hand[i], true
	}
	return card{}, false
}

// yj1XuanhuoSlashes 眩惑的角色手里可以使用的【杀】。
func (g *room) yj1XuanhuoSlashes(receiver int) []int {
	p := &g.Players[receiver]
	if p.NoSlash || p.NoStrike {
		return nil
	}
	return skillCardIDs(p.Hand, func(c card) bool {
		return isSlashKind(c.Kind) && len(g.yj1SlashAims(receiver, g.effectiveCard(receiver, c))) > 0
	})
}

func yj1DamageCard(kind string) bool {
	switch kind {
	case "slash", "fire_slash", "thunder_slash", "duel", "savage_assault", "archery_attack", "fire_attack":
		return true
	}
	return false
}

func yj1RankSum(cards []card) int {
	total := 0
	for _, c := range cards {
		total += c.rank()
	}
	return total
}

func (g *room) yj1GearGap(first, second int) int {
	a, b := len(g.Players[first].equipment()), len(g.Players[second].equipment())
	return max(a-b, b-a)
}

// yj1HighCard 挑选点数最大的一张手牌用于拼点。
func yj1HighCard(g *room, seat int) (card, bool) {
	hand := g.Players[seat].Hand
	if len(hand) == 0 {
		return card{}, false
	}
	return slices.MaxFunc(hand, func(a, b card) int { return a.rank() - b.rank() }), true
}

func yj1HighCardIDs(g *room, seat int, _ skillAction) []int {
	if best, ok := yj1HighCard(g, seat); ok {
		return []int{best.ID}
	}
	return nil
}

// yj1Cheapest 从指定牌里按价值从低到高返回至多 want 张（缺省一张），找不到时返回 nil。
func (g *room) yj1Cheapest(seat int, ids []int, want ...int) []card {
	count := 1
	if len(want) > 0 {
		count = want[0]
	}
	var cards []card
	for _, c := range g.Players[seat].handAndGear() {
		if slices.Contains(ids, c.ID) {
			cards = append(cards, c)
		}
	}
	slices.SortStableFunc(cards, func(a, b card) int { return aiCardValue(a) - aiCardValue(b) })
	return cards[:min(count, len(cards))]
}

// yj1CanSelfRescue 电脑手里还有能自救的牌时，先不用限定技或翻面。
func (g *room) yj1CanSelfRescue(seat int) bool {
	if !g.isComputer(seat) {
		return false
	}
	return slices.ContainsFunc(g.Players[seat].Hand, func(c card) bool { return g.canPlay(seat, c) })
}

const (
	yj1HandOption = "手牌·随机一张"
	yj1GearOption = "装备·"
	yj1ZoneOption = "判定区·"
)

// yj1PickSpec 生成“从一名角色的手牌区、装备区或判定区选一张牌”的询问；手牌只能随机选取。
func (g *room) yj1PickSpec(key, name string, seat, owner int, text string, skip bool) (promptSpec, bool) {
	p := &g.Players[owner]
	spec := promptSpec{Key: key, Name: name, Seat: seat, Source: owner, Aim: owner, Text: text, Skip: skip}
	if len(p.Hand) > 0 {
		spec.Options = append(spec.Options, yj1HandOption)
	}
	for _, c := range p.equipment() {
		spec.Options = append(spec.Options, yj1GearOption+cardByID(c.Kind).Name)
	}
	for _, c := range p.Delayed {
		spec.Options = append(spec.Options, yj1ZoneOption+cardByID(c.delayedKind()).Name)
	}
	return spec, len(spec.Options) > 0
}

func (g *room) yj1Picked(owner int, option string) (card, bool) {
	p := &g.Players[owner]
	switch {
	case option == yj1HandOption:
		if len(p.Hand) == 0 {
			return card{}, false
		}
		return p.Hand[rand.IntN(len(p.Hand))], true
	case strings.HasPrefix(option, yj1GearOption):
		for _, c := range p.equipment() {
			if option == yj1GearOption+cardByID(c.Kind).Name {
				return c, true
			}
		}
	case strings.HasPrefix(option, yj1ZoneOption):
		for _, c := range p.Delayed {
			if option == yj1ZoneOption+cardByID(c.delayedKind()).Name {
				return c, true
			}
		}
	}
	return card{}, false
}

// yj1PickAnswer 电脑优先取价值最高的装备牌，其次判定区的牌，最后随机取手牌。
func (g *room) yj1PickAnswer(s promptSpec) promptAnswer {
	a := promptAnswer{}.base(s)
	best, bestValue := "", 0
	for _, option := range s.Options {
		if kind, ok := strings.CutPrefix(option, yj1GearOption); ok {
			if value := aiCardValue(card{Kind: kind}); value > bestValue {
				best, bestValue = option, value
			}
		}
	}
	if best == "" {
		for _, option := range s.Options {
			if strings.HasPrefix(option, yj1ZoneOption) {
				best = option
				break
			}
		}
	}
	if best == "" && slices.Contains(s.Options, yj1HandOption) {
		best = yj1HandOption
	}
	a.Option = best
	return a
}

// yj1GainFrom 把 owner 区域内的一张牌（手牌、装备区或判定区）交给 gainer。
func (g *room) yj1GainFrom(gainer, owner int, c card, skill string) {
	if !g.removeAreaCard(owner, c) {
		return
	}
	g.receiveCards(gainer, c)
	g.onCardLost(owner, c)
	g.recordCombat(combatEvent{Type: "give", Source: owner, Target: gainer, Card: c.delayedKind(), Suit: c.suit(), Rank: c.rank(), Skill: skill, Count: 1})
}

// yj1DiscardFromDelayed 弃置判定区里的一张牌；牌不在判定区时返回 false。
func (g *room) yj1DiscardFromDelayed(owner int, c card) bool {
	p := &g.Players[owner]
	if i := slices.IndexFunc(p.Delayed, func(x card) bool { return x.ID == c.ID }); i >= 0 {
		p.Delayed = slices.Delete(p.Delayed, i, i+1)
		g.discardPublic(c)
		g.onCardLost(owner, c)
		return true
	}
	return false
}

// yj1SwapEquipment 令两名角色交换装备区里的牌，失去装备的触发照常结算。
func (g *room) yj1SwapEquipment(first, second int) {
	a, b := &g.Players[first], &g.Players[second]
	x, y := a.equipment(), b.equipment()
	a.Weapon, b.Weapon = b.Weapon, a.Weapon
	a.Armor, b.Armor = b.Armor, a.Armor
	a.HorsePlus, b.HorsePlus = b.HorsePlus, a.HorsePlus
	a.HorseMinus, b.HorseMinus = b.HorseMinus, a.HorseMinus
	a.Treasure, b.Treasure = b.Treasure, a.Treasure
	for i, owner := range []int{first, second} {
		for _, c := range [][]card{x, y}[i] {
			g.equipmentLost(owner)
			if c.Kind == "silver_lion" {
				g.heal(owner, 1)
			}
			g.onCardLost(owner, c)
		}
	}
}

// yj1CanFuli 界廖化濒死且限定技未用时可以发动伏枥。
func (g *room) yj1CanFuli(seat int) bool {
	p := &g.Players[seat]
	return p.HP <= 0 && g.alive(seat) && g.hasSkill(seat, "fuli_jie") && !slices.Contains(p.LimitedSkills, "fuli_jie")
}

// yj1MingceChoice 收到明策牌的角色在“视为使用杀”与“各摸一张牌”之间选择。
func (g *room) yj1MingceChoice(seat, target int) promptSpec {
	spec := promptSpec{Key: "mingce_jie-choice", Name: "明策", Seat: target, Source: seat, Aim: seat,
		Options: []string{"你与其各摸一张牌"}, Text: fmt.Sprintf("对 %s 指定的角色视为使用一张【杀】，或你与其各摸一张牌", g.battleLogName(seat))}
	if !g.Players[target].NoSlash && !g.Players[target].NoStrike && len(g.yj1SlashTargets(target)) > 0 {
		spec.Options = []string{"视为使用杀", "你与其各摸一张牌"}
	}
	return spec
}

// yj1XuanhuoChoice 收到眩惑牌的角色在“使用杀”与“被观看并获得两张牌”之间选择。
func (g *room) yj1XuanhuoChoice(seat, target int) promptSpec {
	spec := promptSpec{Key: "xuanhuo_jie-choice", Name: "眩惑", Seat: target, Source: seat, Aim: seat,
		Options: []string{"你观看其手牌并获得其两张牌"}, Text: "对法正指定的角色使用一张【杀】，或由法正观看你的手牌并获得两张牌"}
	if len(g.yj1XuanhuoSlashes(target)) > 0 {
		spec.Options = []string{"使用杀", "你观看其手牌并获得其两张牌"}
	}
	return spec
}

// yj1XuanhuoTake 法正观看获得牌角色的手牌并取两张，算作从该角色获得牌。
func (g *room) yj1XuanhuoTake(seat, target int) {
	if !g.alive(seat) || !g.alive(target) || len(g.Players[target].Hand) == 0 {
		return
	}
	count := min(2, len(g.Players[target].Hand))
	g.askPrompt(promptSpec{Key: "xuanhuo_jie-take", Name: "眩惑", Seat: seat, Source: seat, Aim: target,
		Pool: slices.Clone(g.Players[target].Hand), MinCards: count, MaxCards: count,
		Text: fmt.Sprintf("观看 %s 的手牌并获得其中 %d 张牌", g.battleLogName(target), count)})
}

// yj1AskMijiGive 秘计摸牌后，可以把剩余额度内的手牌分次交给其他角色。
func (g *room) yj1AskMijiGive(seat, count int) {
	p := &g.Players[seat]
	if count <= 0 || !g.alive(seat) || len(p.Hand) == 0 {
		return
	}
	others := g.livingTargets(func(i int) bool { return i != seat })
	if len(others) == 0 {
		return
	}
	limit := min(count, len(p.Hand))
	g.askPrompt(promptSpec{Key: "miji_jie-give", Name: "秘计", Seat: seat, Source: seat, Eligible: others, MinTargets: 1, MaxTargets: 1,
		MinCards: 1, MaxCards: limit, Amount: count, Skip: true, Text: fmt.Sprintf("可将至多 %d 张手牌交给一名其他角色", limit)})
}

// jieYj1JianmieResolve 双方选定颜色后弃牌，弃置牌较多者视为对另一角色使用【决斗】。
func (g *room) jieYj1JianmieResolve(seat, target, theirs int) {
	p := &g.Players[seat]
	g.announceSkill(seat, "jianmie_jie")
	mine := g.yj1DiscardColor(seat, p.Counters["yj1-jm-mine"])
	theirs = g.yj1DiscardColor(target, theirs)
	g.record(fmt.Sprintf("「翦灭」：%s 弃置 %d 张手牌，%s 弃置 %d 张手牌", g.battleLogName(seat), mine, g.battleLogName(target), theirs))
	user, other := -1, -1
	switch {
	case mine > theirs:
		user, other = seat, target
	case theirs > mine:
		user, other = target, seat
	default:
		return
	}
	if !g.alive(user) || !g.alive(other) {
		return
	}
	g.LastDamageCard, g.LastSlashCard = nil, nil
	g.record(fmt.Sprintf("%s 弃置牌较多，视为对 %s 使用【决斗】", g.battleLogName(user), g.battleLogName(other)))
	g.recordCombat(combatEvent{Source: user, Target: other, Card: "duel", Suit: "none", Skill: "jianmie_jie"})
	g.startTrick(user, other, "duel")
}

// yj1DiscardColor 弃置一名角色手牌中指定颜色（1 红 2 黑）的牌，返回张数。
func (g *room) yj1DiscardColor(seat, color int) int {
	cards := slices.DeleteFunc(slices.Clone(g.Players[seat].Hand), func(c card) bool {
		if color == 1 {
			return !g.isRed(seat, c)
		}
		return !g.isBlack(seat, c)
	})
	g.takeSkillCards(seat, cards)
	return len(cards)
}

// yj1SlashInDiscard 弃牌堆里所有的【杀】。
func (g *room) yj1SlashInDiscard() []card {
	var pool []card
	for _, c := range g.Discard {
		if isSlashKind(c.Kind) {
			pool = append(pool, c)
		}
	}
	return pool
}

func (g *room) yj1SlashPositions() []int {
	var positions []int
	for i, c := range g.Deck {
		if isSlashKind(c.Kind) {
			positions = append(positions, i)
		}
	}
	return positions
}

// yj1DangxianSpec 当先的额外出牌阶段开始时，可从牌堆或弃牌堆获得一张【杀】。
func (g *room) yj1DangxianSpec(seat int) (promptSpec, bool) {
	spec := promptSpec{Key: "dangxian_jie", Name: "当先", Seat: seat, Source: seat, Skip: true,
		Text: "此阶段开始时，可从牌堆或弃牌堆获得一张无距离限制的【杀】"}
	if len(g.Deck) == 0 {
		g.reshuffleDeck()
	}
	if len(g.yj1SlashPositions()) > 0 {
		spec.Options = append(spec.Options, "从牌堆获得")
	}
	if len(g.yj1SlashInDiscard()) > 0 {
		spec.Options = append(spec.Options, "从弃牌堆获得")
	}
	return spec, len(spec.Options) > 0
}

// yj1GainDangxianSlash 廖化获得一张【杀】，本回合内它无距离限制。
func (g *room) yj1GainDangxianSlash(seat int, c card, fromDeck bool) {
	c = c.physical()
	g.receiveCards(seat, c)
	g.Players[seat].mark("yj1-dx-card:"+strconv.Itoa(c.ID), 1)
	g.announceSkill(seat, "dangxian_jie")
	g.recordCombat(combatEvent{Type: "take", Source: -1, Target: seat, Card: c.Kind, Suit: c.suit(), Rank: c.rank(), Skill: "dangxian_jie"})
	g.record(fmt.Sprintf("%s 因「当先」从%s获得一张无距离限制的【杀】", g.battleLogName(seat), map[bool]string{true: "牌堆", false: "弃牌堆"}[fromDeck]))
}

// yj1OnDiscarded 处理“seat 的牌因弃置进入弃牌堆后”：醇醪收醇、旋风计数、纵玄询问。
func (g *room) yj1OnDiscarded(seat int, cards []card) {
	if g.Phase != playing || len(cards) == 0 {
		return
	}
	var pool []card
	for _, c := range cards {
		if slices.ContainsFunc(g.Discard, func(d card) bool { return d.ID == c.ID }) {
			pool = append(pool, c)
		}
	}
	if len(pool) == 0 {
		return
	}
	// 醇醪：你或相邻角色的【杀】因弃置进入弃牌堆后直接收为“醇”（至多 9 张）。
	for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "chunlao_jie") && (i == seat || g.yj1Adjacent(i, seat)) }) {
		p := &g.Players[owner]
		var kept []card
		for _, c := range pool {
			if len(p.Chun) < 9 && isSlashKind(c.Kind) && g.removeDiscard(c) {
				kept = append(kept, c.physical())
			}
		}
		if len(kept) > 0 {
			p.Chun = append(p.Chun, kept...)
			g.announceSkill(owner, "chunlao_jie")
			g.record(fmt.Sprintf("%s 发动「醇醪」，将 %d 张【杀】置为“醇”（共 %d 张）", g.battleLogName(owner), len(kept), len(p.Chun)))
		}
	}
	// 旋风：整批弃置的牌一并计入（弃牌阶段的弃置不逐张通知失去）。
	if g.hasSkill(seat, "xuanfeng_jie") {
		for _, c := range pool {
			g.yj1NoteXuanfeng(seat, false, c.ID)
		}
	}
	// 纵玄：自己的弃牌，以及上家每回合首次弃置的牌。
	for _, owner := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "zongxuan_jie") }) {
		if owner == seat {
			g.queuePrompt(promptSpec{Key: "zongxuan_jie", Name: "纵玄", Seat: owner, Source: owner, Aim: seat, Pool: slices.Clone(pool),
				MinCards: 1, MaxCards: len(pool), Skip: true, Text: "你的牌因弃置进入弃牌堆，可将其中任意张置于牌堆顶（先选的牌在最上面）"})
			continue
		}
		if g.yj1PrevSeat(owner) != seat || g.Players[owner].Counters["yj1-zx-up"] == g.TurnNumber+1 {
			continue
		}
		g.Players[owner].mark("yj1-zx-up", g.TurnNumber+1)
		g.queuePrompt(promptSpec{Key: "zongxuan_jie", Name: "纵玄", Seat: owner, Source: owner, Aim: seat, Pool: slices.Clone(pool),
			MinCards: 1, MaxCards: len(pool), Skip: true,
			Text: fmt.Sprintf("上家 %s 本回合首次弃置，可将其中任意张置于牌堆顶（先选的牌在最上面）", g.battleLogName(seat))})
	}
}
