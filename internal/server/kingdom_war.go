package server

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
)

const (
	kingdomWarSeatCount = 8
	kingdomWarChoices   = 7
)

type kingdomWar struct {
	FirstReveal bool `json:",omitempty"`
	Battlefield bool `json:",omitempty"`
}

type kingdomWarView struct {
	Battlefield bool `json:"battlefield,omitempty"`
}

func (g *room) seatKingdomWarMembers() {
	players := make([]player, 0, kingdomWarSeatCount)
	for i := range g.seatCount() {
		p := g.Players[i]
		players = append(players, player{ID: p.ID, Name: p.Name, LobbyAvatar: p.LobbyAvatar})
	}
	rand.Shuffle(len(players), func(i, j int) { players[i], players[j] = players[j], players[i] })
	copy(g.Players[:], players)
	g.First, g.Dice = 0, [2]int{}
	g.record("八席已随机分座，一号位开始首个回合；所有武将保持暗置")
}

func (g *room) chooseKingdomWarRoles(seat int, ids []string) error {
	if len(ids) != 2 || ids[0] == ids[1] {
		return requestError{http.StatusBadRequest, "国战请依次选择不同的主将和副将"}
	}
	main, sub := roleByID(ids[0]), roleByID(ids[1])
	if main == nil || sub == nil || main.Pack != "kingdom" || sub.Pack != "kingdom" || roleRulesPending(main) || roleRulesPending(sub) {
		return requestError{http.StatusBadRequest, "请选择有效的国战武将"}
	}
	if !slices.Contains(g.Choices[seat], ids[0]) || !slices.Contains(g.Choices[seat], ids[1]) {
		return requestError{http.StatusBadRequest, "请从本次分发的候选武将中选择"}
	}
	if main.Kingdom != sub.Kingdom {
		return requestError{http.StatusBadRequest, "主将与副将必须属于同一势力"}
	}
	hp, _ := kingdomWarMaxHP(main, sub)
	p := &g.Players[seat]
	p.Role, p.SubRole = main.ID, sub.ID
	p.Concealed = true
	for _, role := range []*roleInfo{main, sub} {
		for _, skill := range role.Skills {
			p.PrelightSkills = append(p.PrelightSkills, skill.ID)
		}
	}
	p.HP, p.MaxHP = hp, hp
	g.record(fmt.Sprintf("%s 已选定双将", p.Name))
	g.maybeStartGame()
	return nil
}

func (g *room) chooseKingdomWarAI(seat int) error {
	choices := slices.Clone(g.Choices[seat])
	rand.Shuffle(len(choices), func(i, j int) { choices[i], choices[j] = choices[j], choices[i] })
	for i, mainID := range choices {
		main := roleByID(mainID)
		for _, subID := range choices[i+1:] {
			if sub := roleByID(subID); main != nil && sub != nil && main.Kingdom == sub.Kingdom {
				return g.apply(seat, move{Action: "choose", Roles: []string{mainID, subID}})
			}
		}
	}
	return requestError{http.StatusConflict, "候选武将中没有同势力双将组合"}
}

func (g *room) fillKingdomWarChoices() {
	available := g.availableHeroes()
	for i := range g.seatCount() {
		p := &g.Players[i]
		if p.Role != "" {
			available = removeHeroIDs(available, p.Role, p.SubRole)
		}
	}
	kept := make(map[int][]string)
	for i := range g.seatCount() {
		if g.Players[i].ID == 0 || g.Players[i].Role != "" {
			continue
		}
		for _, id := range g.Choices[i] {
			if slices.Contains(available, id) && !slices.Contains(kept[i], id) {
				kept[i] = append(kept[i], id)
				available = removeHeroIDs(available, id)
			}
		}
	}
	rand.Shuffle(len(available), func(i, j int) { available[i], available[j] = available[j], available[i] })
	for i := range g.seatCount() {
		if g.Players[i].ID == 0 || g.Players[i].Role != "" {
			continue
		}
		choices := kept[i]
		if !kingdomWarHasPair(choices) {
			byKingdom := map[string][]string{}
			for _, id := range available {
				byKingdom[roleByID(id).Kingdom] = append(byKingdom[roleByID(id).Kingdom], id)
			}
			var kingdoms []string
			for kingdom, ids := range byKingdom {
				if len(ids) >= 2 {
					kingdoms = append(kingdoms, kingdom)
				}
			}
			if len(kingdoms) == 0 {
				continue
			}
			pair := byKingdom[kingdoms[rand.IntN(len(kingdoms))]][:2]
			choices = append(slices.Clone(pair), choices...)
			available = removeHeroIDs(available, pair...)
		}
		for len(choices) < kingdomWarChoices && len(available) > 0 {
			choices = append(choices, available[0])
			available = available[1:]
		}
		if len(choices) > kingdomWarChoices {
			choices = choices[:kingdomWarChoices]
		}
		rand.Shuffle(len(choices), func(i, j int) { choices[i], choices[j] = choices[j], choices[i] })
		g.Choices[i] = choices
	}
}

func removeHeroIDs(ids []string, removed ...string) []string {
	return slices.DeleteFunc(ids, func(id string) bool { return slices.Contains(removed, id) })
}

func kingdomWarHasPair(ids []string) bool {
	for i, id := range ids {
		main := roleByID(id)
		for _, otherID := range ids[i+1:] {
			if other := roleByID(otherID); main != nil && other != nil && main.Kingdom == other.Kingdom {
				return true
			}
		}
	}
	return false
}

var kingdomWarRevealGuards []func(g *room, seat int, secondary bool) error

func registerKingdomWarRevealGuard(guard func(g *room, seat int, secondary bool) error) {
	kingdomWarRevealGuards = append(kingdomWarRevealGuards, guard)
}

var kingdomWarSkillAliases = map[string]string{}

func registerKingdomWarSkillAliases(entries map[string]string) {
	for id, existing := range entries {
		if _, duplicate := kingdomWarSkillAliases[id]; duplicate {
			panic("重复的国战技能别名 " + id)
		}
		kingdomWarSkillAliases[id] = existing
	}
}

func roleRulesPending(role *roleInfo) bool {
	if officialVersionUnavailable(role.ID) {
		return true
	}
	if strings.HasPrefix(role.ID, "ol_") {
		return !officialImplemented[role.ID]
	}
	if role.Pack == "kingdom" {
		return !kingdomWarImplemented[role.ID]
	}
	return role.RulesPending
}

func kingdomWarMaxHP(main, sub *roleInfo) (int, bool) {
	fish := func(role *roleInfo) int {
		if role.HPFish > 0 {
			return role.HPFish
		}
		return role.HP
	}
	total := fish(main) + fish(sub)
	return total / 2, total%2 != 0
}

func (g *room) kingdomWarRoleRevealed(p *player, roleID string) bool {
	if g.KingdomWar == nil {
		return true
	}
	return roleID != "" && (roleID == p.Role && p.MainRevealed || roleID == p.SubRole && p.SubRevealed)
}

func (g *room) kingdomWarSkills(seat int) []skillInfo {
	p := &g.Players[seat]
	var skills []skillInfo
	for _, pair := range []struct {
		id       string
		revealed bool
	}{{p.Role, p.MainRevealed}, {p.SubRole, p.SubRevealed}} {
		if !pair.revealed {
			continue
		}
		if role := roleByID(pair.id); role != nil {
			skills = append(skills, role.Skills...)
		}
	}
	return skills
}

func (g *room) kingdomWarSelfSkills(seat int) []skillInfo {
	p := &g.Players[seat]
	var skills []skillInfo
	for _, pair := range []struct {
		id       string
		revealed bool
		position string
	}{{p.Role, p.MainRevealed, "主将"}, {p.SubRole, p.SubRevealed, "副将"}} {
		role := roleByID(pair.id)
		if role == nil {
			continue
		}
		for _, skill := range role.Skills {
			if !pair.revealed {
				skill.Text = "【" + pair.position + "暗置】" + skill.Text
			}
			skills = append(skills, skill)
		}
	}
	return skills
}

func (g *room) kingdomWarSameTeam(a, b int) bool {
	if a == b {
		return a >= 0 && b >= 0
	}
	if a < 0 || b < 0 {
		return false
	}
	first, second := &g.Players[a], &g.Players[b]
	return first.Faction != "" && first.Faction == second.Faction && !first.Ambitious && !second.Ambitious
}

func (g *room) kingdomWarSetFaction(seat int, kingdom string, onDeath bool) {
	p := &g.Players[seat]
	if p.Faction != "" {
		return
	}
	p.Faction = kingdom
	count := 0
	for i := range g.seatCount() {
		other := &g.Players[i]
		if i != seat && other.FactionCounted && other.Faction == kingdom && !other.Ambitious {
			count++
		}
	}
	p.Ambitious = count >= g.seatCount()/2
	if onDeath {
		return
	}
	p.FactionCounted = true
}

func (g *room) revealKingdomWarRole(seat int, secondary, onDeath bool) bool {
	if g.KingdomWar == nil || seat < 0 || seat >= g.seatCount() {
		return false
	}
	p := &g.Players[seat]
	roleID, revealed := p.Role, &p.MainRevealed
	position := "主将"
	if secondary {
		roleID, revealed, position = p.SubRole, &p.SubRevealed, "副将"
	}
	role := roleByID(roleID)
	if role == nil || *revealed {
		return false
	}
	*revealed = true
	g.kingdomWarSetFaction(seat, role.Kingdom, onDeath)
	faction := role.Kingdom
	if p.Ambitious {
		faction = "野心家"
	}
	g.record(fmt.Sprintf("%s 明置%s %s（%s）", p.Name, position, role.Name, kingdomName(faction)))
	g.recordCombat(combatEvent{Type: "reveal", Source: seat, Target: seat, Role: roleID, Detail: position})
	if !onDeath && !g.KingdomWar.FirstReveal {
		g.KingdomWar.FirstReveal = true
		p.Pioneer = true
		g.record(p.Name + " 获得「先驱」标记")
	}
	if !onDeath && p.MainRevealed && p.SubRevealed {
		main, sub := roleByID(p.Role), roleByID(p.SubRole)
		_, halfFish := kingdomWarMaxHP(main, sub)
		if halfFish && !p.YinYangFishEarned {
			p.YinYangFish, p.YinYangFishEarned = true, true
			g.record(p.Name + " 获得「阴阳鱼」标记")
		}
		if kingdomWarCompanions(p.Role, p.SubRole) && !p.PearlEarned {
			p.Pearl, p.PearlEarned = true, true
			g.record(p.Name + " 获得「珠联璧合」标记")
		}
	}
	return true
}

func (g *room) revealKingdomWarOnDeath(seat int) {
	g.revealKingdomWarRole(seat, false, true)
	g.revealKingdomWarRole(seat, true, true)
}

func kingdomWarCompanions(main, sub string) bool {
	if main > sub {
		main, sub = sub, main
	}
	return slices.Contains(kingdomWarCompanionPairs, main+"|"+sub)
}

var kingdomWarCompanionPairs = []string{
	// 魏
	"guo_2000|guo_2004", "guo_2000|guo_2011", "guo_2000|guo_2097",
	"guo_2002|guo_2007", "guo_2002|guo_2100", "guo_2003|guo_2069",
	"guo_2006|guo_2013", "guo_2010|guo_2073", "guo_2012|guo_2077",
	"guo_2013|guo_2101", "guo_2014|guo_2062",
	// 蜀
	"guo_2015|guo_2016", "guo_2015|guo_2017", "guo_2015|guo_2029",
	"guo_2015|guo_2080", "guo_2018|guo_2021", "guo_2019|guo_2026",
	"guo_2019|guo_2119", "guo_2020|guo_2064", "guo_2020|guo_2119",
	"guo_2021|guo_2025", "guo_2022|guo_2023", "guo_2024|guo_2025",
	"guo_2027|guo_2028", "guo_2061|guo_2099",
	// 吴
	"guo_2030|guo_2041", "guo_2031|guo_2082", "guo_2033|guo_2034",
	"guo_2034|guo_2039", "guo_2034|guo_2066", "guo_2035|guo_2039",
	"guo_2035|guo_2066", "guo_2036|guo_2093", "guo_2038|guo_2098",
	"guo_2040|guo_2066", "guo_2041|guo_2074", "guo_2044|guo_2063",
	"guo_2044|guo_2116", "guo_2066|guo_2118",
	// 群
	"guo_2046|guo_2047", "guo_2047|guo_2117", "guo_2048|guo_2049",
	"guo_2050|guo_2076", "guo_2050|guo_2081", "guo_2056|guo_2102",
	"guo_2068|guo_2094",
	// 晋
	"guo_2084|guo_2085", "guo_2085|guo_2091", "guo_2086|guo_2090",
	"guo_2086|guo_2095", "guo_2087|guo_2088",
}

func kingdomName(id string) string {
	if name, ok := map[string]string{"wei": "魏", "shu": "蜀", "wu": "吴", "qun": "群", "jin": "晋", "god": "神", "野心家": "野心家"}[id]; ok {
		return name
	}
	return id
}

func (g *room) kingdomWarFactionSize(seat int) int {
	p := &g.Players[seat]
	if p.Ambitious {
		return 1
	}
	count := 0
	for i := range g.seatCount() {
		other := &g.Players[i]
		if (g.alive(i) || i == seat) && other.Faction != "" && other.Faction == p.Faction && !other.Ambitious {
			count++
		}
	}
	return count
}

func (g *room) kingdomWarWinner() int {
	alive := g.livingTargets(func(int) bool { return true })
	if len(alive) == 0 {
		return -1
	}
	if len(alive) == 1 {
		if g.Players[alive[0]].Faction == "" {
			return -1
		}
		return alive[0]
	}
	winner := -1
	faction := ""
	for _, seat := range alive {
		p := &g.Players[seat]
		if p.Faction == "" || p.Ambitious {
			return -1
		}
		if faction == "" {
			faction, winner = p.Faction, seat
		} else if p.Faction != faction {
			return -1
		}
	}
	return winner
}

func (g *room) finishKingdomWarElimination(killer, target int) {
	if killer >= 0 && g.alive(killer) {
		p, dead := &g.Players[killer], &g.Players[target]
		switch {
		case p.Ambitious:
			g.draw(killer, 3)
			g.record(fmt.Sprintf("%s 以野心家身份击杀 %s，摸三张牌", g.battleLogName(killer), g.battleLogName(target)))
		case p.Faction != "" && g.kingdomWarSameTeam(killer, target):
			cards := append(slices.Clone(p.Hand), p.equipment()...)
			g.takeSkillCards(killer, cards)
			g.record(fmt.Sprintf("%s 击杀同势力的 %s，弃置所有手牌和装备", g.battleLogName(killer), g.battleLogName(target)))
		case p.Faction != "" && dead.Faction != "":
			count := g.kingdomWarFactionSize(target)
			g.draw(killer, count)
			g.record(fmt.Sprintf("%s 击杀不同势力的 %s，摸 %d 张牌", g.battleLogName(killer), g.battleLogName(target), count))
		}
	}
	if winner := g.kingdomWarWinner(); winner >= 0 {
		g.finish(winner, target)
		return
	}
	if len(g.livingTargets(func(int) bool { return true })) == 0 {
		g.finish(-1, target)
		return
	}
	if g.Pending && g.PendingTarget == target {
		g.advancePending()
	}
}

func (g *room) updateKingdomWarBattlefield() {
	if g.KingdomWar == nil || g.KingdomWar.Battlefield {
		return
	}
	alive := g.livingTargets(func(int) bool { return true })
	if len(alive) > 4 {
		return
	}
	counts := map[string]int{}
	for _, seat := range alive {
		p := &g.Players[seat]
		if p.Faction != "" && !p.Ambitious {
			counts[p.Faction]++
		}
	}
	for _, count := range counts {
		if count > 1 {
			return
		}
	}
	g.KingdomWar.Battlefield = true
	g.record("进入鏖战：桃只能当杀或闪使用或打出")
}

func init() {
	for id, info := range map[string]skillInfo{
		"kw-reveal":       {ID: "kw-reveal", Name: "明置武将", Text: "在合法时机明置一张暗置的武将牌。"},
		"kw-prelight":     {ID: "kw-prelight", Name: "预亮技能", Text: "切换暗置武将技能的预亮状态；取消预亮后，该技能触发时不会询问发动。"},
		"kw-pioneer":      {ID: "kw-pioneer", Name: "先驱", Text: "出牌阶段，弃置此标记，将手牌补至四张，并观看一名其他角色的一张暗置武将牌。"},
		"kw-pearl-draw":   {ID: "kw-pearl-draw", Name: "珠联璧合·摸牌", Text: "出牌阶段，弃置此标记，摸两张牌。"},
		"kw-pearl-heal":   {ID: "kw-pearl-heal", Name: "珠联璧合·桃", Text: "你处于濒死状态时，弃置此标记，视为使用一张桃。"},
		"kw-fish-draw":    {ID: "kw-fish-draw", Name: "阴阳鱼·摸牌", Text: "出牌阶段，弃置此标记，摸一张牌。"},
		"kw-fish-discard": {ID: "kw-fish-discard", Name: "阴阳鱼·手牌上限", Text: "弃牌阶段，弃置此标记，本回合手牌上限+2。"},
	} {
		skillCatalog[id] = info
	}
	registerPrompt("kw-reveal-start", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if !a.Declined && a.Option == "明置" {
				g.revealKingdomWarRole(a.Seat, a.Tag == "sub", false)
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: "明置"}.base(spec), true
		},
	})
	registerPrompt("kw-fish-discard", promptHandler{
		Resolve: func(g *room, a promptAnswer) {
			if a.Declined || a.Option == "" {
				return
			}
			p := &g.Players[a.Seat]
			if p.YinYangFish {
				p.YinYangFish = false
				p.mark("kw-fish-hand-limit", g.TurnNumber+1)
				g.record(g.battleLogName(a.Seat) + " 弃置「阴阳鱼」，本回合手牌上限+2")
			}
		},
		AI: func(g *room, spec promptSpec) (promptAnswer, bool) {
			answer := promptAnswer{}.base(spec)
			if len(g.Players[spec.Seat].Hand) > g.handLimitFor(spec.Seat) {
				answer.Option = "本回合手牌上限+2"
			}
			if answer.Option == "" {
				answer.Declined = true
			}
			return answer, true
		},
	})
}

func (g *room) skillActions(seat int) []skillAction {
	actions := g.modeSkillActions(seat)
	if g.KingdomWar != nil {
		actions = append(actions, g.kingdomWarActions(seat)...)
	}
	return actions
}

func kingdomWarRoleHasLocked(role *roleInfo) bool {
	if role == nil {
		return false
	}
	return slices.ContainsFunc(role.Skills, func(skill skillInfo) bool {
		return lockedSkills[skill.ID] || strings.Contains(skill.Text, "锁定技")
	})
}

func (g *room) kingdomWarActions(seat int) []skillAction {
	if g.Phase != playing || !g.alive(seat) {
		return nil
	}
	p := &g.Players[seat]
	var actions []skillAction
	reveal := func(secondary bool) {
		roleID, hidden := p.Role, !p.MainRevealed
		choice, position := "main", "主将"
		if secondary {
			roleID, hidden, choice, position = p.SubRole, !p.SubRevealed, "sub", "副将"
		}
		if !hidden || roleByID(roleID) == nil {
			return
		}
		role := roleByID(roleID)
		prelit := slices.ContainsFunc(role.Skills, func(skill skillInfo) bool { return slices.Contains(p.PrelightSkills, skill.ID) })
		allowed := g.Pending && g.PendingTarget == seat && g.PendingKind != promptKind && prelit
		if g.Turn == seat && !g.Pending && g.TablePhase == "play" && kingdomWarRoleHasLocked(role) {
			allowed = true
		}
		if allowed {
			action := actionFor("kw-reveal", choice, 0, "")
			action.Name = "明置" + position
			actions = append(actions, action)
		}
	}
	reveal(false)
	reveal(true)
	if !g.Pending && g.Turn == seat || g.Pending && g.PendingTarget == seat && g.PendingKind != promptKind {
		for _, pair := range []struct {
			id       string
			revealed bool
		}{{p.Role, p.MainRevealed}, {p.SubRole, p.SubRevealed}} {
			if pair.revealed {
				continue
			}
			role := roleByID(pair.id)
			if role == nil {
				continue
			}
			for _, skill := range role.Skills {
				action := actionFor("kw-prelight", skill.ID, 0, "")
				if slices.Contains(p.PrelightSkills, skill.ID) {
					action.Name = "取消预亮·" + skill.Name
				} else {
					action.Name = "预亮·" + skill.Name
				}
				action.Text = skill.Text
				actions = append(actions, action)
			}
		}
	}
	if g.Pending && g.PendingKind == "dying" && g.PendingAim == seat && g.PendingTarget == seat && p.Pearl {
		actions = append(actions, actionFor("kw-pearl-heal", "", 0, ""))
	}
	if g.Pending || g.Turn != seat || g.TablePhase != "play" {
		return actions
	}
	if p.Pioneer {
		action := actionFor("kw-pioneer", "", 0, "eligible")
		for i := range g.seatCount() {
			other := &g.Players[i]
			if i != seat && g.alive(i) && !other.MainRevealed || i != seat && g.alive(i) && !other.SubRevealed {
				action.EligibleTargets = append(action.EligibleTargets, i)
			}
		}
		if len(action.EligibleTargets) > 0 {
			action.Targets, action.MinTargets = 1, 1
			actions = append(actions, action)
		}
	}
	if p.Pearl {
		actions = append(actions, actionFor("kw-pearl-draw", "", 0, ""))
	}
	if p.YinYangFish {
		actions = append(actions, actionFor("kw-fish-draw", "", 0, ""))
	}
	return actions
}

func (g *room) aiKingdomWarAction(seat int) (move, bool) {
	for _, action := range g.skillActions(seat) {
		m := move{Action: "skill", Skill: action.ID, Choice: action.Choice}
		switch action.ID {
		case "kw-reveal", "kw-pearl-draw", "kw-fish-draw", "kw-pearl-heal":
			return m, true
		case "kw-pioneer":
			if len(g.Players[seat].Hand) < 4 && len(action.EligibleTargets) > 0 {
				m.Target = action.EligibleTargets[0]
				return m, true
			}
		}
	}
	return move{}, false
}

func (g *room) useKingdomWarAction(seat int, action move, info skillAction) (bool, error) {
	if g.KingdomWar == nil || !strings.HasPrefix(info.ID, "kw-") {
		return false, nil
	}
	p := &g.Players[seat]
	switch info.ID {
	case "kw-reveal":
		secondary := info.Choice == "sub"
		for _, guard := range kingdomWarRevealGuards {
			if err := guard(g, seat, secondary); err != nil {
				return true, err
			}
		}
		g.revealKingdomWarRole(seat, secondary, false)
		if winner := g.kingdomWarWinner(); winner >= 0 {
			g.finish(winner, seat)
		}
	case "kw-prelight":
		if slices.Contains(p.PrelightSkills, info.Choice) {
			p.PrelightSkills = slices.DeleteFunc(p.PrelightSkills, func(id string) bool { return id == info.Choice })
			g.record(g.battleLogName(seat) + " 取消了一项预亮技能")
		} else {
			p.PrelightSkills = append(p.PrelightSkills, info.Choice)
			g.record(g.battleLogName(seat) + " 预亮了一项技能")
		}
	case "kw-pioneer":
		target := action.Target
		if len(action.Targets) > 0 {
			target = action.Targets[0]
		}
		if !p.Pioneer || !slices.Contains(info.EligibleTargets, target) {
			return true, requestError{http.StatusBadRequest, "请选择一名有暗置武将的其他角色"}
		}
		p.Pioneer = false
		g.draw(seat, max(0, 4-len(p.Hand)))
		other := &g.Players[target]
		var hidden []string
		if !other.MainRevealed {
			hidden = append(hidden, other.Role)
		}
		if !other.SubRevealed {
			hidden = append(hidden, other.SubRole)
		}
		roleID := hidden[rand.IntN(len(hidden))]
		role := roleByID(roleID)
		g.record(fmt.Sprintf("%s 弃置「先驱」，观看 %s 的一张暗置武将牌", g.battleLogName(seat), other.Name))
		g.PrivateLog = append(g.PrivateLog, privateLogEntry{Seat: seat, After: g.LogOffset + len(g.Log), Message: fmt.Sprintf("你看到 %s 的暗置武将是 %s（仅自己可见）", other.Name, role.Name)})
	case "kw-pearl-draw":
		p.Pearl = false
		g.draw(seat, 2)
		g.record(g.battleLogName(seat) + " 弃置「珠联璧合」，摸两张牌")
	case "kw-pearl-heal":
		p.Pearl = false
		g.heal(seat, 1)
		g.record(g.battleLogName(seat) + " 弃置「珠联璧合」，视为使用桃")
		g.finishDyingRescue(seat)
	case "kw-fish-draw":
		p.YinYangFish = false
		g.draw(seat, 1)
		g.record(g.battleLogName(seat) + " 弃置「阴阳鱼」，摸一张牌")
	default:
		return true, requestError{http.StatusBadRequest, "未知的国战操作"}
	}
	return true, nil
}

func kingdomWarRoleName(p *player) string {
	if !p.Concealed {
		if role := roleByID(p.Role); role != nil {
			return role.Name
		}
		return p.Name
	}
	var names []string
	for _, pair := range []struct {
		id       string
		revealed bool
	}{{p.Role, p.MainRevealed}, {p.SubRole, p.SubRevealed}} {
		if pair.revealed {
			if role := roleByID(pair.id); role != nil {
				names = append(names, role.Name)
			}
		}
	}
	if len(names) == 0 {
		return p.Name
	}
	return strings.Join(names, "／")
}
