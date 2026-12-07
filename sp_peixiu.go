package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

type atlasRoute struct {
	Map       int
	Position  int
	Visited   uint8
	UsedPhase int `json:",omitempty"`
}

type mapAtlas struct {
	Routes     []atlasRoute
	Candidates []string
	Granted    string `json:",omitempty"`
	GrantTurn  int    `json:",omitempty"`
}

type atlasCity struct {
	name, reward, skill string
	x, y, amount        int
}

type atlasMap struct {
	name, skill string
	cities      []atlasCity
}

var atlasMaps = []atlasMap{
	{"荆州", "yingzi", []atlasCity{{"江陵", "draw", "kurou", 1, 0, 1}, {"江夏", "draw", "qicai", 2, 1, 1}, {"襄阳", "heal", "qingnang", 1, 2, 1}}},
	{"徐州", "zhiheng", []atlasCity{{"下邳", "draw", "qixi", 0, 1, 1}, {"彭城", "draw", "ganlu", 1, 0, 1}, {"广陵", "draw", "gongqi", 2, 2, 1}}},
	{"豫州", "rende", []atlasCity{{"汝南", "draw", "jizhi", 2, 1, 1}, {"颍川", "heal", "jijiu", 0, 0, 1}, {"谯县", "draw", "yiji", 2, 2, 1}}},
	{"冀州", "keji", []atlasCity{{"邺城", "draw", "jianxiong", 0, 1, 1}, {"邯郸", "draw", "guose", 1, 2, 2}, {"中山", "heal", "lianying", 2, 0, 1}}},
	{"青州", "qicai", []atlasCity{{"临淄", "draw", "zishou", 1, 0, 1}, {"北海", "heal", "qingnang", 2, 0, 1}, {"东莱", "draw", "rende", 2, 2, 1}, {"济南", "draw", "tuxi", 0, 2, 1}}},
	{"兖州", "qixi", []atlasCity{{"濮阳", "draw", "ganglie", 1, 0, 1}, {"东郡", "draw", "tuxi", 0, 0, 1}, {"陈留", "heal", "jianxiong", 2, 2, 1}}},
	{"司州", "luoshen", []atlasCity{{"洛阳", "draw", "fankui", 1, 2, 1}, {"河内", "draw", "shensu", 2, 2, 1}, {"弘农", "heal", "guicai", 0, 0, 1}}},
	{"宁州", "mashu", []atlasCity{{"建宁", "draw", "wusheng", 0, 2, 1}, {"永昌", "heal", "yiji", 0, 0, 1}, {"越巂", "draw", "longdan", 1, 1, 1}}},
	{"凉州", "qixi", []atlasCity{{"武威", "draw", "tieji", 0, 1, 1}, {"金城", "draw", "wusheng", 2, 1, 1}, {"张掖", "draw", "mashu", 2, 0, 1}, {"敦煌", "heal", "paoxiao", 0, 2, 1}}},
	{"并州", "paoxiao", []atlasCity{{"太原", "draw", "mengjin", 1, 0, 1}, {"上党", "heal", "longdan", 0, 2, 1}, {"雁门", "draw", "tieji", 2, 2, 1}}},
	{"幽州", "yicong", []atlasCity{{"涿郡", "draw", "jizhi", 2, 1, 1}, {"渔阳", "draw", "qiangxi", 2, 2, 2}, {"右北平", "heal", "paoxiao", 0, 0, 1}}},
	{"雍州", "shensu", []atlasCity{{"长安", "draw", "guicai", 1, 2, 1}, {"扶风", "draw", "jianxiong", 0, 2, 1}, {"冯翊", "heal", "yingzi", 2, 0, 1}}},
	{"梁州", "lianhuan", []atlasCity{{"汉中", "draw", "guanxing", 0, 1, 1}, {"武都", "draw", "duanliang", 0, 0, 1}, {"巴西", "heal", "qicai", 2, 2, 1}}},
	{"益州", "guanxing", []atlasCity{{"成都", "draw", "qicai", 1, 0, 1}, {"广汉", "draw", "longdan", 2, 0, 1}, {"犍为", "heal", "rende", 0, 2, 1}}},
	{"秦州", "mashu", []atlasCity{{"天水", "draw", "tieji", 1, 2, 1}, {"陇西", "heal", "shensu", 2, 2, 1}, {"南安", "draw", "wusheng", 0, 0, 1}}},
	{"扬州", "yingzi", []atlasCity{{"建业", "draw", "zhiheng", 2, 1, 2}, {"吴郡", "heal", "jieyin", 2, 0, 1}, {"会稽", "draw", "qixi", 0, 2, 1}}},
}

var atlasDirections = map[string]string{spade: "东", heart: "西", club: "南", diamond: "北"}

func init() {
	registerPackSkills(map[string]skillInfo{
		"maozhu":  {ID: "maozhu", Name: "茂著", Text: "回合开始或绘完全图时，将手牌补齐四种花色并展开新图。回合结束选择一项本回合解锁的地图技能，保留至你下回合结束。"},
		"jinlan":  {ID: "jinlan", Name: "尽览", Text: "自己回合用牌后，可按花色在所有已展开地图分别向东、西、南、北移动一格，首次抵达城市时执行城市效果。"},
		"caifeng": {ID: "caifeng", Name: "采风", Text: "每幅地图在出牌阶段可使用一次。弃任意张牌，优先从牌堆、再从弃牌堆随机取得等量其他花色牌。"},
	})
	packRole{role: general("peixiu", "裴秀", packSP, "wei", "male", 4, "maozhu", "jinlan", "caifeng"), locked: []string{"maozhu"}, mediaPending: true}.register()
	packOn("turn-start", "maozhu-open", func(g *room, seat int) []promptSpec {
		if g.hasSkill(seat, "maozhu") {
			return []promptSpec{{Key: "maozhu-open", Seat: seat, Source: seat, Automatic: true}}
		}
		return nil
	})
	registerPrompt("maozhu-open", promptHandler{Resolve: func(g *room, a promptAnswer) {
		if !a.Declined {
			if atlas := g.Players[a.Seat].Atlas; atlas != nil {
				atlas.Candidates = nil
			}
			g.openAtlas(a.Seat)
		}
	}})
	registerPrompt("jinlan", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		if a.Declined || p.Atlas == nil {
			return
		}
		g.announceSkill(a.Seat, "jinlan")
		atlas := p.Atlas
		finished := 0
		for i := range atlas.Routes {
			route := &atlas.Routes[i]
			layout := atlasMaps[route.Map]
			if next, ok := atlasNext(route.Position, a.Tag); ok {
				route.Position = next
				for j, city := range layout.cities {
					if city.x+3*city.y != next || route.Visited&(1<<j) != 0 {
						continue
					}
					route.Visited |= 1 << j
					atlas.Candidates = append(atlas.Candidates, city.skill)
					g.record(p.battleLogName() + " 绘制了「" + layout.name + " · " + city.name + "」")
					if city.reward == "draw" {
						g.draw(a.Seat, city.amount)
					} else {
						g.heal(a.Seat, city.amount)
					}
				}
			}
			if int(route.Visited) == 1<<len(layout.cities)-1 {
				finished++
			}
		}
		atlas.Routes = slices.DeleteFunc(atlas.Routes, func(route atlasRoute) bool {
			return int(route.Visited) == 1<<len(atlasMaps[route.Map].cities)-1
		})
		for range finished {
			g.openAtlas(a.Seat)
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		return promptAnswer{Declined: g.aiAtlasGain(s.Seat, s.Tag) < 0}.base(s), true
	}})
	packOn("end", "maozhu-skill", func(g *room, seat int) []promptSpec {
		if g.Players[seat].Atlas != nil {
			return []promptSpec{{Key: "maozhu-skill", Seat: seat, Source: seat, Automatic: true}}
		}
		return nil
	})
	registerPrompt("maozhu-skill", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		atlas := p.Atlas
		if a.Declined || atlas == nil {
			return
		}
		if atlas.Granted != "" && p.Counters["own-turns"] >= atlas.GrantTurn {
			p.AcquiredSkills = slices.DeleteFunc(p.AcquiredSkills, func(id string) bool { return id == atlas.Granted })
			atlas.Granted = ""
		}
		var options []string
		for _, id := range atlas.Candidates {
			if name := skillCatalog[id].Name; name != "" && !g.hasSkill(a.Seat, id) && !slices.Contains(options, name) {
				options = append(options, name)
			}
		}
		if len(options) > 0 && g.hasSkill(a.Seat, "maozhu") {
			rand.Shuffle(len(options), func(i, j int) { options[i], options[j] = options[j], options[i] })
			g.askPrompt(promptSpec{Key: "maozhu-choose", Name: "茂著", Text: "选择一项地图技能，保留至下回合结束",
				Seat: a.Seat, Source: a.Seat, Options: options[:min(3, len(options))]})
		}
	}})
	registerPrompt("maozhu-choose", promptHandler{Resolve: func(g *room, a promptAnswer) {
		p := &g.Players[a.Seat]
		if a.Declined || p.Atlas == nil {
			return
		}
		for _, id := range p.Atlas.Candidates {
			if skillCatalog[id].Name == a.Option && !g.hasSkill(a.Seat, id) {
				p.Atlas.Granted, p.Atlas.GrantTurn = id, p.Counters["own-turns"]+1
				p.AcquiredSkills = append(p.AcquiredSkills, id)
				g.record(p.battleLogName() + " 通过「茂著」获得「" + a.Option + "」")
				return
			}
		}
	}, AI: func(g *room, s promptSpec) (promptAnswer, bool) {
		atlas := g.Players[s.Seat].Atlas
		if atlas == nil {
			return promptAnswer{}, false
		}
		answer, best := promptAnswer{}.base(s), -1
		for _, id := range atlas.Candidates {
			name := skillCatalog[id].Name
			if !slices.Contains(s.Options, name) || g.hasSkill(s.Seat, id) {
				continue
			}
			score := 1
			switch id {
			case "yingzi", "luoshen", "jizhi", "tuxi", "zhiheng":
				score = 4
			case "yiji", "fankui", "jianxiong", "lianying", "zishou":
				score = 3
			case "rende", "jijiu", "jieyin", "ganlu":
				if len(g.allies(s.Seat)) > 0 {
					score = 3
				}
			}
			if score > best {
				answer.Option, best = name, score
			}
		}
		return answer, answer.Option != ""
	}})
	registerPackSkill("caifeng", packSkill{
		Discard: true,
		Actions: func(g *room, seat int) []skillAction {
			p := &g.Players[seat]
			if !g.hasSkill(seat, "caifeng") || p.Atlas == nil || len(p.handAndGear()) == 0 {
				return nil
			}
			var actions []skillAction
			for _, route := range p.Atlas.Routes {
				if route.UsedPhase != g.PhaseNumber+1 {
					a := actionFor("caifeng", strconv.Itoa(route.Map), 0, "")
					a.Name, a.Min, a.Max, a.Equipment = "采风 · "+atlasMaps[route.Map].name, 1, len(p.handAndGear()), true
					actions = append(actions, a)
				}
			}
			return actions
		},
		Use: func(g *room, seat int, m move, _ skillAction, cards []card, _ []int) error {
			id, _ := strconv.Atoi(m.Choice)
			p := &g.Players[seat]
			for i := range p.Atlas.Routes {
				if route := &p.Atlas.Routes[i]; route.Map == id {
					route.UsedPhase = g.PhaseNumber + 1
				}
			}
			exclude := make(map[string]bool)
			for _, c := range cards {
				exclude[g.effectiveSuit(seat, c)] = true
			}
			g.receiveCards(seat, g.findCardsInPiles(len(cards), func(c card) bool { return !exclude[g.effectiveSuit(seat, c)] })...)
			return nil
		},
		Score: func(g *room, t aiTactics, a skillAction, cards []card, m *move) (float64, bool) {
			if len(cards) == 0 || aiCardValue(cards[0]) > 4 || len(g.Deck)+len(g.Discard) == 0 {
				return 0, false
			}
			suit := g.effectiveSuit(t.seat, cards[0])
			// 牌堆较薄时，只有公开弃牌足够才多换，避免同花色的牌换不回等量资源。
			limit := 1
			if len(g.Deck) >= 6 {
				limit = 3
			} else {
				for _, c := range g.Discard {
					if _, visible := g.PublicDiscards[c.ID]; visible && g.effectiveSuit(t.seat, c) != suit {
						limit++
					}
				}
			}
			ids := slices.Clone(m.CardIDs)
			for _, c := range g.Players[t.seat].Hand {
				if len(ids) >= min(limit, 3, a.Max) {
					break
				}
				if !slices.Contains(ids, c.ID) && aiCardValue(c) <= 4 && g.effectiveSuit(t.seat, c) == suit {
					ids = append(ids, c.ID)
				}
			}
			if _, valid := g.validSkillCards(t.seat, a, ids); !valid {
				return 0, false
			}
			m.CardIDs = ids
			return 2.6 + .5*float64(len(ids)-1), true
		},
	})
}

func (g *room) openAtlas(seat int) {
	p := &g.Players[seat]
	if p.Atlas == nil {
		p.Atlas = &mapAtlas{}
	}
	g.announceSkill(seat, "maozhu")
	for _, suit := range []string{spade, heart, club, diamond} {
		if !slices.ContainsFunc(p.Hand, func(c card) bool { return g.effectiveSuit(seat, c) == suit }) {
			g.receiveCards(seat, g.findCardsInPiles(1, func(c card) bool { return g.effectiveSuit(seat, c) == suit })...)
		}
	}
	for _, idx := range rand.Perm(len(atlasMaps)) {
		if !slices.ContainsFunc(p.Atlas.Routes, func(route atlasRoute) bool { return route.Map == idx }) {
			p.Atlas.Routes = append(p.Atlas.Routes, atlasRoute{Map: idx, Position: 4})
			p.Atlas.Candidates = append(p.Atlas.Candidates, atlasMaps[idx].skill)
			g.record(p.battleLogName() + " 展开「" + atlasMaps[idx].name + "」地图")
			return
		}
	}
}

func atlasNext(pos int, suit string) (int, bool) {
	var dx, dy int
	switch suit {
	case spade:
		dx = 1
	case heart:
		dx = -1
	case club:
		dy = 1
	case diamond:
		dy = -1
	default:
		return pos, false
	}
	x, y := pos%3+dx, pos/3+dy
	return x + 3*y, x >= 0 && x < 3 && y >= 0 && y < 3
}

func (g *room) aiAtlasGain(seat int, suit string) float64 {
	p := &g.Players[seat]
	if p.Atlas == nil {
		return 0
	}
	score := 0.0
	for _, route := range p.Atlas.Routes {
		next, ok := atlasNext(route.Position, suit)
		if !ok {
			continue
		}
		nearNow, nearNext := 5, 5
		for i, city := range atlasMaps[route.Map].cities {
			if route.Visited&(1<<i) != 0 {
				continue
			}
			for j, pos := range []int{route.Position, next} {
				dx, dy := pos%3-city.x, pos/3-city.y
				distance := max(dx, -dx) + max(dy, -dy)
				if j == 0 {
					nearNow = min(nearNow, distance)
				} else {
					nearNext = min(nearNext, distance)
				}
			}
			if city.x+3*city.y == next {
				if city.reward == "draw" {
					score += 2 * float64(min(city.amount, len(g.Deck)+len(g.Discard)))
				} else {
					score += 2 * float64(min(city.amount, max(0, p.MaxHP-p.HP)))
				}
			}
		}
		score += .5 * float64(nearNow-nearNext)
	}
	return score
}

func (g *room) offerAtlas(seat int, suit string) {
	if seat != g.Turn || !g.hasSkill(seat, "jinlan") {
		return
	}
	if atlas := g.Players[seat].Atlas; atlas != nil && slices.ContainsFunc(atlas.Routes, func(route atlasRoute) bool {
		_, ok := atlasNext(route.Position, suit)
		return ok
	}) {
		g.queuePrompt(promptSpec{Key: "jinlan", Tag: suit, Name: "尽览", Text: "可让所有地图向" + atlasDirections[suit] + "移动一格。" + atlas.summary(),
			Seat: seat, Source: seat, Skip: true})
	}
}

// 先查牌堆，再从弃牌堆中补足，每张匹配的实体牌只移动一次。
func (g *room) findCardsInPiles(count int, matches func(card) bool) []card {
	var picked []card
	for _, zone := range []struct {
		cards   []card
		discard bool
	}{{g.Deck, false}, {g.Discard, true}} {
		candidates := make([]card, 0, len(zone.cards))
		for _, c := range zone.cards {
			if matches(c) {
				candidates = append(candidates, c)
			}
		}
		for len(picked) < count && len(candidates) > 0 {
			i := rand.IntN(len(candidates))
			c := candidates[i]
			candidates = slices.Delete(candidates, i, i+1)
			if zone.discard {
				g.removeDiscard(c)
			} else {
				index := slices.IndexFunc(g.Deck, func(entry card) bool { return entry.ID == c.ID })
				g.Deck = slices.Delete(g.Deck, index, index+1)
			}
			picked = append(picked, c)
		}
		if len(picked) == count {
			break
		}
	}
	return picked
}

func (atlas *mapAtlas) summary() string {
	var parts []string
	for _, route := range atlas.Routes {
		layout := atlasMaps[route.Map]
		var cities []string
		for i, city := range layout.cities {
			if route.Visited&(1<<i) == 0 {
				cities = append(cities, fmt.Sprintf("%s(%d,%d)", city.name, city.x+1, city.y+1))
			}
		}
		parts = append(parts, fmt.Sprintf("%s 位于(%d,%d)，待绘 %s", layout.name, route.Position%3+1, route.Position/3+1, strings.Join(cities, "、")))
	}
	return strings.Join(parts, "。")
}
