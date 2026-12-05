package main

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"time"
)

const (
	waiting      = "waiting"
	choosing     = "choosing"
	playing      = "playing"
	finished     = "finished"
	computerID   = -1
	computerName = "电脑对手"
	seatLimit    = 6
	roomVersion  = 2
)

type card struct {
	ID        int    `json:"id"`
	Kind      string `json:"kind"`
	Suit      string `json:"suit,omitempty"`
	Rank      int    `json:"rank,omitempty"`
	DelayedAs string `json:"delayedAs,omitempty"`
}

func (c card) suit() string {
	if c.Suit != "" {
		return c.Suit
	}
	return []string{spade, heart, club, diamond}[(c.ID-1)%4]
}

func (c card) rank() int {
	if c.Rank != 0 {
		return c.Rank
	}
	return (c.ID-1)%13 + 1
}

func (c card) delayedKind() string {
	if c.DelayedAs != "" {
		return c.DelayedAs
	}
	return c.Kind
}

type combatEvent struct {
	ID       int    `json:"id"`
	Type     string `json:"type,omitempty"`
	Source   int    `json:"source"`
	Target   int    `json:"target"`
	Card     string `json:"card,omitempty"`
	Suit     string `json:"suit,omitempty"`
	Rank     int    `json:"rank,omitempty"`
	Skill    string `json:"skill,omitempty"`
	Response bool   `json:"response,omitempty"`
}

type player struct {
	ID               int64
	Name             string
	Role             string
	Skin             string `json:"-"`
	LobbyAvatar      int    `json:",omitempty"`
	HP               int
	MaxHP            int
	Hand             []card
	Weapon           *card `json:",omitempty"`
	Armor            *card `json:",omitempty"`
	HorsePlus        *card `json:",omitempty"`
	HorseMinus       *card `json:",omitempty"`
	Fields           []card
	Buqu             []card
	Delayed          []card
	UsedSkills       []string
	YijiangUsedTurn  int `json:",omitempty"`
	LimitedSkills    []string
	AcquiredSkills   []string
	Incarnations     []string
	IncarnationSkill string
	FaceDown         bool
	Chained          bool `json:",omitempty"`
	Broken           bool
	SlashUsed        int
	ExtraSlash       int
	NoStrike         bool
	TianyiWon        bool  `json:",omitempty"`
	YijueTurn        int   `json:",omitempty"`
	TiejiTurn        int   `json:",omitempty"`
	QingjianTurn     int   `json:",omitempty"`
	QiangxiTargets   []int `json:",omitempty"`
	Drunk            bool
	Luoyi            bool
	Zhaxiang         bool
	SkipDiscard      bool
	SkipPlay         bool
	SkipDraw         bool
	Jushou           bool
	ExtraTurn        bool
	Shuangxiong      bool
	JudgementColor   string
	HandGiven        int
	SlashPlayed      bool
	TishenHP         int
	Rematch          bool
	Dead             bool
	DealtDamage      bool
	PaoxiaoBonus     bool
	LuoshenFree      bool  `json:",omitempty"`
	LuoshenCards     []int `json:",omitempty"`
	ShizhanUsed      int
}

func (p *player) slot(kind string) **card {
	switch cardByID(kind).Type {
	case typeWeapon:
		return &p.Weapon
	case typeArmor:
		return &p.Armor
	case typeHorseUp:
		return &p.HorsePlus
	case typeHorseDown:
		return &p.HorseMinus
	}
	return nil
}

func (p *player) hasEquip(kind string) bool {
	slot := p.slot(kind)
	if slot != nil {
		return *slot != nil
	}
	return false
}

func (p *player) equipment() []card {
	var list []card
	for _, slot := range []*card{p.Weapon, p.Armor, p.HorsePlus, p.HorseMinus} {
		if slot != nil {
			list = append(list, *slot)
		}
	}
	return list
}

func (p *player) weaponRange() int {
	if p.Weapon != nil {
		return weaponRange(p.Weapon.Kind)
	}
	return 1
}

func (p *player) removeDelayed(kind string) (card, bool) {
	for i, c := range p.Delayed {
		if c.delayedKind() == kind {
			p.Delayed = slices.Delete(p.Delayed, i, i+1)
			c.DelayedAs = ""
			return c, true
		}
	}
	return card{}, false
}

func (p *player) hasDelayed(kind string) bool {
	return slices.ContainsFunc(p.Delayed, func(c card) bool { return c.delayedKind() == kind })
}

type pendingState struct {
	Kind       string
	Source     int
	Target     int
	Aim        int
	Damage     int
	Guard      int
	Declared   string
	Card       *card
	DamageCard *card `json:",omitempty"`
	Propagated bool  `json:",omitempty"`
	Followup   bool
}

type room struct {
	Version           int
	Code              string
	Revision          int
	Phase             string
	OwnerID           int64               `json:",omitempty"`
	Choices           [seatLimit][]string `json:",omitempty"`
	DisabledHeroes    []string            `json:",omitempty"`
	Solo              bool
	TwoVTwo           bool
	ThreeVThree       *threeVThree `json:",omitempty"`
	Hulao             *hulaoBattle `json:",omitempty"`
	Players           [seatLimit]player
	Turn              int
	TurnNumber        int
	Pending           bool
	PendingKind       string
	PendingSource     int
	PendingTarget     int
	PendingAim        int
	PendingDamage     int
	PendingGuard      int
	PendingPropagated bool `json:",omitempty"`
	PendingCard       *card
	PendingDeclared   string
	PendingNullCount  int
	PendingNullPasses uint8          `json:",omitempty"`
	PendingNullJudge  bool           `json:",omitempty"`
	PendingQueue      []pendingState `json:",omitempty"`
	JudgmentStep      int            `json:",omitempty"`
	AwaitingDraw      bool
	DrawCount         int
	Deck              []card
	Discard           []card
	PublicDiscards    map[int]string                `json:",omitempty"`
	PublicPasses      map[int]map[string]publicPass `json:",omitempty"`
	TurnDiscards      []card
	LastDamageCard    *card  `json:",omitempty"`
	LastSlashCard     *card  `json:",omitempty"`
	CollateralVictim  int    `json:",omitempty"`
	GracePool         []card `json:",omitempty"`
	ResumeEnd         bool
	ResumeDiscard     []int `json:",omitempty"`
	ResumeNextTurn    bool  `json:",omitempty"`
	QingjianQueue     []int `json:",omitempty"`
	QingjianBonus     int   `json:",omitempty"`
	DrawingSeat       int   `json:"-"`
	ZhuhaiDone        bool
	ExtraTurnTarget   int   `json:",omitempty"`
	ExtraTurnReturns  []int `json:",omitempty"`
	Log               []string
	CombatEvents      []combatEvent `json:",omitempty"`
	AINextAt          int64         `json:",omitempty"`
	DebugEnabled      bool          `json:",omitempty"`
	DebugPausedAt     int64         `json:",omitempty"`
	DebugEnded        bool          `json:",omitempty"`
	Winner            int
	Surrendered       bool
	Closed            bool
}

type move struct {
	Code      string   `json:"code"`
	Revision  int      `json:"revision"`
	Action    string   `json:"action"`
	Role      string   `json:"role"`
	Roles     []string `json:"roles,omitempty"`
	CardID    int      `json:"cardId"`
	CardIDs   []int    `json:"cardIds"`
	DiscardID []int    `json:"discardIds"`
	Skill     string   `json:"skill"`
	Choice    string   `json:"choice"`
	Direction string   `json:"direction,omitempty"`
	Target    int      `json:"target"`
	Targets   []int    `json:"targets,omitempty"`
}

func (g *room) ownerID() int64 {
	if g.OwnerID != 0 {
		return g.OwnerID
	}
	return g.Players[0].ID
}

func (g *room) seatCount() int {
	if g.Hulao != nil {
		return hulaoBossSeat + 1
	}
	return 2 * g.teamSize()
}

func (g *room) teamSize() int {
	if g.ThreeVThree != nil {
		return threeVThreeTeamSize
	}
	if g.TwoVTwo {
		return 2
	}
	return 1
}

func (g *room) teamIndex(seat int) int {
	if g.Hulao != nil {
		return seat / hulaoBossSeat
	}
	return seat / g.teamSize()
}

func (g *room) sameTeam(a, b int) bool {
	return a >= 0 && b >= 0 && g.teamIndex(a) == g.teamIndex(b)
}

func (g *room) alive(seat int) bool {
	if seat < 0 || seat >= g.seatCount() {
		return false
	}
	return !g.Players[seat].Dead
}

func (g *room) enemies(seat int) []int {
	seats := make([]int, 0, 3)
	for i := range g.seatCount() {
		if i != seat && g.alive(i) && !g.sameTeam(i, seat) {
			seats = append(seats, i)
		}
	}
	return seats
}

func (g *room) allies(seat int) []int {
	seats := make([]int, 0, 1)
	for i := range g.seatCount() {
		if i != seat && g.alive(i) && g.sameTeam(i, seat) {
			seats = append(seats, i)
		}
	}
	return seats
}

func (g *room) defaultEnemy(seat int) int {
	best, bestHP := -1, 0
	for _, i := range g.enemies(seat) {
		hp := g.Players[i].HP
		if best < 0 || hp < bestHP {
			best, bestHP = i, hp
		}
	}
	return best
}

func (g *room) targetEnemy(seat, requested int) (int, error) {
	foes := g.enemies(seat)
	if len(foes) == 0 {
		return -1, requestError{http.StatusConflict, "当前没有可选的目标"}
	}
	if slices.Contains(foes, requested) {
		return requested, nil
	}
	return foes[0], nil
}

func (g *room) targetOther(seat, requested int) (int, error) {
	others := make([]int, 0, 3)
	for i := range g.seatCount() {
		if i != seat && g.alive(i) {
			others = append(others, i)
		}
	}
	if len(others) == 0 {
		return -1, requestError{http.StatusConflict, "当前没有可选的目标"}
	}
	if slices.Contains(others, requested) {
		return requested, nil
	}
	if mates := g.allies(seat); len(mates) > 0 {
		return mates[0], nil
	}
	return others[0], nil
}

func (g *room) allyTarget(seat int) int {
	if mates := g.allies(seat); len(mates) > 0 {
		return mates[0]
	}
	if foes := g.enemies(seat); len(foes) > 0 {
		return foes[0]
	}
	return -1
}

// targetMale 解析「一名男性角色」目标，允许选择自己。
func (g *room) targetMale(seat, requested int) (int, error) {
	males := make([]int, 0, seatLimit)
	for i := range g.seatCount() {
		if !g.alive(i) {
			continue
		}
		if role := roleByID(g.Players[i].Role); role != nil && role.Gender == "male" {
			males = append(males, i)
		}
	}
	if len(males) == 0 {
		return -1, requestError{http.StatusConflict, "场上没有男性角色"}
	}
	if slices.Contains(males, requested) {
		return requested, nil
	}
	if slices.Contains(males, seat) {
		return seat, nil
	}
	return males[0], nil
}

// targetAny 解析「一名其他角色」目标，允许选择队友；未指定时优先选择敌方。
func (g *room) targetAny(seat, requested int) (int, error) {
	others := make([]int, 0, 3)
	for i := range g.seatCount() {
		if i != seat && g.alive(i) {
			others = append(others, i)
		}
	}
	if len(others) == 0 {
		return -1, requestError{http.StatusConflict, "当前没有可选的目标"}
	}
	if slices.Contains(others, requested) {
		return requested, nil
	}
	if foe := g.defaultEnemy(seat); foe >= 0 {
		return foe, nil
	}
	return others[0], nil
}

// collateralVictims 返回被借刀者攻击范围内可以成为此杀目标的角色。
func (g *room) collateralVictims(holder int) []int {
	valid := make([]int, 0, 3)
	for i := range g.seatCount() {
		if i == holder || !g.alive(i) {
			continue
		}
		if g.distance(holder, i) > g.attackRange(holder) {
			continue
		}
		if g.hasSkill(i, "kongcheng") && len(g.Players[i].Hand) == 0 {
			continue
		}
		if g.slashProhibited(holder, i) {
			continue
		}
		valid = append(valid, i)
	}
	return valid
}

// collateralVictim 解析借刀杀人由使用者指定的被攻击者，未指定时优先选择使用者的敌人。
func (g *room) collateralVictim(seat, holder, requested int) int {
	valid := g.collateralVictims(holder)
	if len(valid) == 0 {
		return -1
	}
	if slices.Contains(valid, requested) {
		return requested
	}
	for _, candidate := range valid {
		if !g.sameTeam(candidate, seat) {
			return candidate
		}
	}
	return valid[0]
}

// slashProhibited 同疾：手牌数大于体力值且在出牌者攻击范围内的角色，禁止该【杀】指定其他目标。
func (g *room) slashProhibited(source, target int) bool {
	for i := range g.seatCount() {
		if i == source || i == target || !g.alive(i) || !g.hasSkill(i, "tongji") {
			continue
		}
		p := &g.Players[i]
		if len(p.Hand) <= p.HP {
			continue
		}
		if g.distance(source, i) > g.attackRange(source) {
			continue
		}
		return true
	}
	return false
}

func (g *room) teamAlive(seat int) bool {
	for i := range g.seatCount() {
		if g.alive(i) && g.sameTeam(i, seat) {
			return true
		}
	}
	return false
}

// 2v2 座次按 0 → 2 → 1 → 3 交替两队行动。
func (g *room) nextSeat(seat int) int {
	if g.Hulao != nil {
		return (seat + 1) % g.seatCount()
	}
	if g.ThreeVThree != nil {
		return threeVThreeOrder(seat, false)[1]
	}
	if !g.TwoVTwo {
		return 1 - seat
	}
	switch seat {
	case 0:
		return 2
	case 2:
		return 1
	case 1:
		return 3
	default:
		return 0
	}
}

func (g *room) nextAliveSeat(seat int) int {
	next := g.nextSeat(seat)
	for range g.seatCount() {
		if g.alive(next) {
			return next
		}
		next = g.nextSeat(next)
	}
	return -1
}

func (g *room) nextTurnSeat(seat int) int {
	next := g.nextSeat(seat)
	dynamicOrder := g.ThreeVThree != nil || g.Hulao != nil
	if dynamicOrder {
		// 暂缓分配下一次普通行动，直到额外回合全部执行完毕。
		next = -1
	}
	if count := len(g.ExtraTurnReturns); count > 0 {
		next = g.ExtraTurnReturns[count-1]
		g.ExtraTurnReturns = g.ExtraTurnReturns[:count-1]
	}
	if g.Players[seat].ExtraTurn {
		g.Players[seat].ExtraTurn = false
		if !dynamicOrder {
			next = seat
		} else if g.alive(seat) {
			g.ExtraTurnReturns = append(g.ExtraTurnReturns, next)
			next = seat
		}
	}
	if target := g.ExtraTurnTarget - 1; target >= 0 {
		g.ExtraTurnTarget = 0
		if g.alive(target) {
			g.ExtraTurnReturns = append(g.ExtraTurnReturns, next)
			next = target
		}
	}
	return next
}

func (g *room) victorySeat(defeated int) int {
	if g.ThreeVThree != nil {
		return (1 - g.teamIndex(defeated)) * threeVThreeTeamSize
	}
	for i := range g.seatCount() {
		if g.alive(i) && !g.sameTeam(i, defeated) {
			return i
		}
	}
	if g.TwoVTwo {
		if defeated < 2 {
			return 2
		}
		return 0
	}
	if g.Hulao != nil {
		if defeated == hulaoBossSeat {
			return 0
		}
		return hulaoBossSeat
	}
	return 1 - defeated
}

func (g *room) ringDistance(a, b int) int {
	if g.Hulao != nil && a != b && (a == hulaoBossSeat || b == hulaoBossSeat) {
		return 1
	}
	if g.ThreeVThree != nil && a != b {
		clockwise, counterclockwise := 1, 1
		pastTarget := false
		order := threeVThreeOrder(a, false)
		for _, seat := range order[1:] {
			switch {
			case seat == b:
				pastTarget = true
			case g.alive(seat) && pastTarget:
				counterclockwise++
			case g.alive(seat):
				clockwise++
			}
		}
		return min(clockwise, counterclockwise)
	}
	n := g.seatCount()
	d := a - b
	if d < 0 {
		d = -d
	}
	if n-d < d {
		d = n - d
	}
	// 四席模式的两个对座之间，任一侧的中间角色阵亡后都可直接相邻。
	if g.TwoVTwo && d == 2 && (!g.alive((a+1)%n) || !g.alive((b+1)%n)) {
		return 1
	}
	return d
}

func (g *room) distance(from, to int) int {
	d := g.ringDistance(from, to)
	if g.hasSkill(from, "mashu") {
		d--
	}
	if g.hasSkill(from, "yicong") {
		d--
	}
	if g.hasSkill(from, "tuntian") {
		d -= len(g.Players[from].Fields)
	}
	if g.Players[from].HorseMinus != nil {
		d--
	}
	if g.Players[to].HorsePlus != nil {
		d++
	}
	if g.hasSkill(to, "yicong") && g.Players[to].HP <= 2 {
		d++
	}
	if d < 1 {
		d = 1
	}
	return d
}

func (g *room) attackRange(seat int) int {
	return g.Players[seat].weaponRange()
}

func (g *room) startGame(first int) {
	g.Deck = nil
	g.PublicDiscards = nil
	g.PublicPasses = nil
	for _, entry := range standardDeck {
		if g.ThreeVThree != nil && entry.kind == "lightning" {
			continue
		}
		g.Deck = append(g.Deck, card{ID: len(g.Deck) + 1, Kind: entry.kind, Suit: entry.suit, Rank: entry.rank})
	}
	rand.Shuffle(len(g.Deck), func(i, j int) { g.Deck[i], g.Deck[j] = g.Deck[j], g.Deck[i] })
	for i := range g.seatCount() {
		count := 4
		if g.Hulao != nil && i == hulaoBossSeat {
			count = 7
		}
		g.draw(i, count)
	}
	g.Phase = playing
	if g.Hulao != nil {
		g.record("联军抵达虎牢关，守关阶段开始")
	} else if g.ThreeVThree != nil {
		g.record("六席对战开始")
	} else if g.TwoVTwo {
		g.record("四方入席，对战开始")
	} else {
		g.record("双方已选定武将，对战开始")
	}
	g.startTurn(first)
}

// normalizeRoom 把旧版存档迁移到当前规则；旧牌局无法兼容时回到等待或选将。
func normalizeRoom(g *room) {
	defer g.assignThreeLobbyAvatars()
	if g.Version == roomVersion {
		// 旧存档的国色和断粮只保存了实体牌，花色可区分当时使用的锦囊。
		for i := range g.seatCount() {
			for j := range g.Players[i].Delayed {
				c := &g.Players[i].Delayed[j]
				if isDelayedKind(c.delayedKind()) {
					continue
				}
				if c.suit() == diamond {
					c.DelayedAs = "indulgence"
				} else if (c.suit() == spade || c.suit() == club) && (isBasicKind(c.Kind) || isEquipKind(c.Kind)) {
					c.DelayedAs = "supply_shortage"
				}
			}
		}
		if g.ThreeVThree != nil && g.OwnerID == 0 {
			g.OwnerID = g.ownerID()
		}
		// 旧版 3v3 等待认领行动权的状态无法继续，回到大厅由房主重新开始。
		if g.ThreeVThree != nil && g.Pending && g.PendingKind == "team-turn" {
			players := [seatLimit]player{}
			for i := range seatLimit {
				if p := &g.Players[i]; p.ID != 0 {
					players[i] = player{ID: p.ID, Name: p.Name, LobbyAvatar: p.LobbyAvatar}
				}
			}
			*g = room{Version: roomVersion, Code: g.Code, Revision: g.Revision + 1, Phase: waiting, OwnerID: g.OwnerID,
				ThreeVThree: &threeVThree{}, DebugEnabled: g.DebugEnabled, DisabledHeroes: g.DisabledHeroes, Players: players,
				Log: []string{"行动规则已更新，请房主重新开始"}}
			return
		}
		// 旧版 3v3 的团队选将已改为各自选将，未选定武将的房间回到大厅重新开始。
		if g.ThreeVThree != nil && g.Phase == choosing {
			for i := range g.seatCount() {
				if p := &g.Players[i]; p.ID != 0 && p.Role == "" && len(g.Choices[i]) == 0 {
					g.Phase, g.ThreeVThree, g.Choices = waiting, &threeVThree{}, [seatLimit][]string{}
					g.record("选将规则已更新，请房主重新开始")
					g.Revision++
					break
				}
			}
		}
		if g.Phase == choosing && g.ThreeVThree == nil && len(g.DisabledHeroes) == 0 {
			need := false
			for i := range g.seatCount() {
				if p := g.Players[i]; p.ID != 0 && p.Role == "" && len(g.Choices[i]) == 0 {
					need = true
					break
				}
			}
			if need {
				g.dealChoices()
			}
		}
		queue := g.PendingQueue[:0]
		for _, spec := range g.PendingQueue {
			if spec.Target >= 0 && spec.Target < g.seatCount() && g.alive(spec.Target) {
				queue = append(queue, spec)
			}
		}
		g.PendingQueue = queue
		if len(g.PendingQueue) == 0 {
			g.PendingQueue = nil
		}
		// 旧版反无懈以交换来源和响应席表示，新版始终保留原锦囊来源。
		if g.PendingKind == "nullify" && g.PendingNullCount%2 == 1 && g.PendingNullPasses == 0 {
			g.PendingNullPasses = 1 << g.PendingSource
			g.PendingSource = g.PendingTarget
		}
		if g.Pending && (g.PendingTarget < 0 || g.PendingTarget >= g.seatCount() || !g.alive(g.PendingTarget)) {
			g.advancePending()
		}
		if g.AwaitingDraw && g.DrawCount == 0 {
			g.AwaitingDraw = false
		}
		return
	}
	players := [seatLimit]player{}
	occupied := 0
	for i := range seatLimit {
		if p := &g.Players[i]; p.ID != 0 {
			players[i] = player{ID: p.ID, Name: p.Name, LobbyAvatar: p.LobbyAvatar}
			occupied++
		}
	}
	solo, team := g.Solo, g.TwoVTwo
	phase := waiting
	switch {
	case solo:
		phase = choosing
	case occupied == g.seatCount():
		phase = choosing
	}
	*g = room{Version: roomVersion, Code: g.Code, Revision: g.Revision, Phase: phase, Solo: solo, TwoVTwo: team, DisabledHeroes: g.DisabledHeroes, DebugEnabled: g.DebugEnabled,
		Players: players, Log: []string{"牌局已按新版规则重置，请重新选择武将"}}
	if phase == choosing {
		g.dealChoices()
	}
}

func (g *room) maybeStartGame() {
	if g.Phase != choosing {
		return
	}
	if g.maybeStartThreeVThree() {
		return
	}
	if g.TwoVTwo || g.Hulao != nil {
		for i := range g.seatCount() {
			if g.Players[i].ID == 0 || g.Players[i].Role == "" {
				return
			}
		}
		if g.Hulao != nil {
			g.Hulao.Stage, g.Hulao.NextAlly = 1, 1
			g.startGame(0)
			return
		}
		g.startGame(rand.IntN(g.seatCount()))
		return
	}
	if g.Players[0].Role != "" && g.Players[1].Role != "" {
		g.startGame(rand.IntN(2))
	}
}

func (g *room) maybeStartChoosing() {
	if g.Phase != waiting || g.ThreeVThree != nil || g.seatCount() == 2 {
		return
	}
	for i := range g.seatCount() {
		if g.Players[i].ID == 0 {
			return
		}
	}
	g.Phase = choosing
	g.dealChoices()
	if g.Hulao != nil {
		g.record("三名联军已入席，请从候选武将中选择")
	} else {
		g.record("四方入席，请从候选武将中选择")
	}
}

func (g *room) availableHeroes() []string {
	pool := make([]string, 0, len(roles))
	for _, role := range roles {
		if slices.Contains(g.DisabledHeroes, role.ID) || g.Hulao != nil && role.ID == hulaoBossRole {
			continue
		}
		pool = append(pool, role.ID)
	}
	return pool
}

func (g *room) dealChoices() {
	g.Choices = [seatLimit][]string{}
	g.fillChoices()
}

// 只为未锁定席位分发候选，优先保留已发放且仍启用的武将。
func (g *room) fillChoices() {
	pool := g.availableHeroes()
	available := make(map[string]bool, len(pool))
	for _, id := range pool {
		available[id] = true
	}
	var seats []int
	for i := range g.seatCount() {
		p := &g.Players[i]
		if p.Role != "" {
			delete(available, p.Role)
		} else if p.ID != 0 {
			seats = append(seats, i)
		}
	}
	if len(seats) == 0 {
		return
	}
	total := min(len(available), 7*len(seats))
	limit := total / len(seats)
	var counts [seatLimit]int
	for i, seat := range seats {
		counts[seat] = limit
		if i < total%len(seats) {
			counts[seat]++
		}
		var kept []string
		for _, id := range g.Choices[seat] {
			if len(kept) == counts[seat] {
				break
			}
			if available[id] {
				kept = append(kept, id)
				delete(available, id)
			}
		}
		g.Choices[seat] = kept
	}
	pool = slices.DeleteFunc(pool, func(id string) bool { return !available[id] })
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	for _, seat := range seats {
		count := counts[seat] - len(g.Choices[seat])
		g.Choices[seat] = append(g.Choices[seat], pool[:count]...)
		pool = pool[count:]
	}
}

func (g *room) humanLocked() bool {
	for i := range g.seatCount() {
		p := &g.Players[i]
		if p.ID > 0 && p.ID != computerID && p.Role != "" {
			return true
		}
	}
	return false
}

func (g *room) addComputer(seat int, action move) error {
	conflict := func(message string) error { return requestError{http.StatusConflict, message} }
	if g.Players[seat].ID != g.ownerID() {
		return conflict("只有房主可以添加电脑")
	}
	if g.ThreeVThree != nil || g.Hulao != nil {
		if g.Phase != waiting || action.Target < 0 || action.Target >= g.seatCount() {
			return conflict("只能在等待时为有效的空席添加电脑")
		}
		all := action.Target == 0 && action.Choice != "seat"
		if !all && g.Players[action.Target].ID != 0 {
			return conflict("该席位已有角色")
		}
		for i := range g.seatCount() {
			if g.Players[i].ID == 0 && (all || action.Target == i) {
				name := fmt.Sprintf("电脑%d号", i+1)
				for n := 1; slices.ContainsFunc(g.Players[:], func(p player) bool { return p.ID == computerID && p.Name == name }); n++ {
					name = fmt.Sprintf("电脑%d号", n)
				}
				g.Players[i] = player{ID: computerID, Name: name}
			}
		}
		g.record("电脑已入席")
		g.maybeStartChoosing()
		return nil
	}
	if g.TwoVTwo {
		if g.Phase != waiting && g.Phase != choosing {
			return conflict("当前无法添加电脑")
		}
		if g.humanLocked() {
			return conflict("开局前可添加电脑")
		}
		targets := []int{2, 3}
		if action.Target >= 1 && action.Target <= 3 {
			targets = []int{action.Target}
		}
		for _, i := range targets {
			if g.Players[i].ID != 0 {
				if len(targets) == 1 {
					return conflict("该席位已有角色")
				}
				continue
			}
			name := "电脑队友"
			if i >= 2 {
				name = computerName
			}
			g.Players[i] = player{ID: computerID, Name: name}
		}
		g.record("电脑已入席")
		g.maybeStartChoosing()
		return nil
	}
	if g.Phase != waiting || g.Players[1].ID != 0 {
		return conflict("房主可在席位空闲时添加电脑")
	}
	g.Solo, g.Phase = true, choosing
	g.Players[1] = player{ID: computerID, Name: computerName}
	g.dealChoices()
	g.record("电脑对手已入席，请从候选武将中选择")
	return nil
}

func (g *room) removeComputer(seat int, action move) error {
	conflict := func(message string) error { return requestError{http.StatusConflict, message} }
	if g.Players[seat].ID != g.ownerID() {
		return conflict("只有房主可以移除电脑")
	}
	if g.ThreeVThree != nil || g.Hulao != nil {
		if (g.Phase != waiting && g.Phase != choosing) || action.Target < 0 || action.Target >= g.seatCount() {
			return conflict("只能在开局前移除电脑")
		}
		removed := false
		all := action.Target == 0 && action.Choice != "seat"
		for i := range g.seatCount() {
			if g.Hulao != nil && i == hulaoBossSeat {
				continue
			}
			if g.isComputer(i) && (all || action.Target == i) {
				g.Players[i] = player{}
				removed = true
			}
		}
		if !removed {
			return conflict("席位上没有电脑")
		}
		if g.Hulao != nil {
			g.resetHulaoLobby()
			g.record("电脑队友已离席，补齐后重新选将")
		} else {
			g.Phase, g.ThreeVThree = waiting, &threeVThree{}
			g.record("电脑已离席，请补齐席位")
		}
		return nil
	}
	if g.TwoVTwo {
		if g.Phase != waiting && g.Phase != choosing {
			return conflict("开局前可移除电脑")
		}
		if g.humanLocked() {
			return conflict("开局前可移除电脑")
		}
		targets := []int{1, 2, 3}
		if action.Target >= 1 && action.Target <= 3 {
			targets = []int{action.Target}
		}
		removed := false
		for _, i := range targets {
			if g.Players[i].ID == computerID {
				g.Players[i] = player{}
				removed = true
			}
		}
		if !removed {
			return conflict("席位上没有电脑")
		}
		g.Phase = waiting
		g.record("电脑已离席")
		return nil
	}
	if !g.Solo || g.Phase != choosing || g.Players[1].ID != computerID {
		return conflict("开局前可移除电脑")
	}
	host := g.Players[0]
	*g = room{Version: roomVersion, Code: g.Code, Revision: g.Revision, Phase: waiting, DebugEnabled: g.DebugEnabled,
		Players: [seatLimit]player{{ID: host.ID, Name: host.Name}}, Log: []string{"电脑已离席，等待好友加入"}}
	return nil
}

func (g *room) apply(seat int, action move) error {
	err := g.applyAction(seat, action)
	if err == nil {
		g.offerQingjian()
		if g.startHulaoFinale() {
			return nil
		}
	}
	if err == nil && g.Phase == playing && !g.Pending && g.ResumeEnd {
		g.ResumeEnd = false
		ids := g.ResumeDiscard
		g.ResumeDiscard = nil
		if g.alive(g.Turn) {
			if err = g.endTurn(g.Turn, ids); err != nil {
				err = g.endTurn(g.Turn, g.autoDiscardIDs(g.Turn))
			}
		}
	}
	if err == nil && g.Phase == playing && !g.Pending && g.ResumeNextTurn {
		if g.alive(g.Turn) {
			g.changeIncarnation(g.Turn)
		}
		g.startTurn(g.nextTurnSeat(g.Turn))
		g.offerQingjian()
	}
	if err == nil && g.Phase == playing && !g.Pending && g.Turn >= 0 && g.Turn < seatLimit && !g.alive(g.Turn) {
		g.startTurn(g.nextTurnSeat(g.Turn))
		g.offerQingjian()
	}
	return err
}

func (g *room) applyAction(seat int, action move) error {
	conflict := func(message string) error { return requestError{http.StatusConflict, message} }
	self := &g.Players[seat]
	switch action.Action {
	case "add-ai":
		return g.addComputer(seat, action)
	case "remove-ai":
		return g.removeComputer(seat, action)
	case moveThreeSeat:
		return g.moveThreeVThreeSeat(seat, action.Target)
	case startThree:
		return g.startThreeVThree(seat)
	case "choose":
		if g.Phase != choosing || self.Role != "" {
			return conflict("当前无法更换武将")
		}
		role := roleByID(action.Role)
		if role == nil {
			return conflict("请选择有效武将")
		}
		if slices.Contains(g.DisabledHeroes, role.ID) {
			return conflict("该武将已停用，请重新选择")
		}
		if !slices.Contains(g.Choices[seat], role.ID) {
			return requestError{http.StatusBadRequest, "请从本次分发的候选武将中选择"}
		}
		self.Role = role.ID
		self.HP, self.MaxHP = role.HP, role.HP
		if g.hasSkill(seat, "huashen") {
			g.addIncarnations(seat, 2)
		}
		g.maybeStartGame()
		return nil
	case "rematch":
		if g.Phase != finished || g.Closed || self.Rematch {
			return conflict("当前无法发起再战")
		}
		self.Rematch = true
		if g.Solo {
			g.Players[1].Rematch = true
		}
		if g.seatCount() > 2 {
			for i := range g.seatCount() {
				p := &g.Players[i]
				if p.ID > 0 && p.ID != computerID && !p.Rematch {
					return nil
				}
			}
			players := [seatLimit]player{}
			for i := range g.seatCount() {
				if p := &g.Players[i]; p.ID != 0 {
					players[i] = player{ID: p.ID, Name: p.Name, LobbyAvatar: p.LobbyAvatar}
				}
			}
			three := g.ThreeVThree != nil
			hulao := g.Hulao != nil
			*g = room{Version: roomVersion, Code: g.Code, Revision: g.Revision, Phase: choosing, TwoVTwo: g.TwoVTwo, OwnerID: g.OwnerID, DisabledHeroes: g.DisabledHeroes,
				DebugEnabled: g.DebugEnabled, Players: players, Log: []string{"双方同意再战，请选择武将"}}
			if hulao {
				g.resetHulaoLobby()
				g.Log = []string{"联军同意再战"}
				g.maybeStartChoosing()
			} else if three {
				g.Phase, g.ThreeVThree = waiting, &threeVThree{}
				g.Log = []string{"双方同意再战，等待房主开始"}
			} else {
				g.dealChoices()
			}
			return nil
		}
		if g.Players[1-seat].Rematch {
			*g = room{
				Version: roomVersion, Code: g.Code, Revision: g.Revision, Phase: choosing, Solo: g.Solo, DisabledHeroes: g.DisabledHeroes,
				DebugEnabled: g.DebugEnabled,
				Players:      [seatLimit]player{{ID: g.Players[0].ID, Name: g.Players[0].Name}, {ID: g.Players[1].ID, Name: g.Players[1].Name}},
				Log:          []string{"双方同意再战，请选择武将"},
			}
			g.dealChoices()
		}
		return nil
	case "surrender":
		if g.Phase != playing {
			return conflict("当前没有进行中的对战")
		}
		if g.Hulao != nil {
			if seat != 0 {
				return conflict("只有房主可以代表联军认输")
			}
			g.Surrendered = true
			g.record("联军认输")
			g.finish(hulaoBossSeat, seat)
			return nil
		}
		if !g.alive(seat) {
			return conflict("你已阵亡，只能观战")
		}
		if g.ThreeVThree != nil {
			g.Surrendered = true
			g.record(threeVThreeTeamNames[g.teamIndex(seat)] + "认输")
			g.finish(g.victorySeat(seat), seat)
			return nil
		}
		g.clearPending()
		g.Phase, g.Surrendered = finished, true
		g.Winner = g.victorySeat(seat)
		g.record(fmt.Sprintf("%s 认输", self.Name))
		g.record(fmt.Sprintf("%s 所在的队伍获胜", g.Players[g.Winner].Name))
		return nil
	}
	if g.Phase != playing {
		return conflict("对战尚未开始或已经结束")
	}
	if !g.alive(seat) {
		return conflict("你已阵亡，只能观战")
	}
	if g.Pending {
		return g.applyPending(seat, action)
	}
	if seat != g.Turn {
		return conflict("还没轮到你出牌")
	}
	if g.AwaitingDraw {
		switch action.Action {
		case "draw":
			g.normalDraw(seat)
			return nil
		case "skill":
			return g.useSkill(seat, action)
		default:
			return conflict("请先选择摸牌或发动阶段技能")
		}
	}

	switch action.Action {
	case "play":
		return g.playCard(seat, action)
	case "skill":
		return g.useSkill(seat, action)
	case "end":
		return g.endTurn(seat, action.DiscardID)
	default:
		return requestError{http.StatusBadRequest, "未知的对战操作"}
	}
}

func (g *room) playCard(seat int, action move) error {
	self := &g.Players[seat]
	index := slices.IndexFunc(self.Hand, func(c card) bool { return c.ID == action.CardID })
	if index < 0 {
		return requestError{http.StatusBadRequest, "这张牌不在你的手牌中"}
	}
	played := self.Hand[index]
	if !g.canPlay(seat, played) {
		return requestError{http.StatusConflict, "当前不能使用这张牌"}
	}
	if g.ThreeVThree != nil && action.Direction != "" && action.Direction != "clockwise" && action.Direction != "counterclockwise" {
		return requestError{http.StatusBadRequest, "请选择有效的结算方向"}
	}
	reverse := action.Direction == "counterclockwise"
	info := cardByID(played.Kind)
	target := seat
	requested, targets := action.Target, action.Targets
	chooseTargets := g.ThreeVThree != nil || g.Hulao != nil || len(targets) > 0
	if len(targets) > 0 && (played.Kind == "slash" || played.Kind == "collateral") {
		requested = targets[0]
	}
	switch played.Kind {
	case "slash", "snatch", "dismantlement", "duel", "collateral", "indulgence", "supply_shortage":
		resolved, err := g.cardTarget(seat, played, requested)
		if err != nil {
			return err
		}
		if chooseTargets && !g.isComputer(seat) && resolved != requested {
			return requestError{http.StatusBadRequest, "指定的角色不能成为这张牌的目标"}
		}
		target = resolved
	}
	var extraSlashTargets []int
	if played.Kind == "slash" && len(targets) > 0 {
		if len(targets) > g.maxSlashTargets(seat) {
			return requestError{http.StatusBadRequest, "请选择正确数量的不同杀目标"}
		}
		for i, candidate := range targets {
			if slices.Contains(targets[:i], candidate) {
				return requestError{http.StatusBadRequest, "请选择不同的杀目标"}
			}
			if resolved, err := g.cardTarget(seat, played, candidate); err != nil || resolved != candidate {
				return requestError{http.StatusConflict, "指定的角色不能成为此杀的目标"}
			}
		}
		target, extraSlashTargets = targets[0], targets[1:]
	}
	if played.Kind == "collateral" {
		if len(targets) > 0 && len(targets) != 2 {
			return requestError{http.StatusBadRequest, "请选择持刀者和被攻击者"}
		}
		requestedVictim := -1
		if len(targets) > 1 {
			requestedVictim = targets[1]
		}
		victim := g.collateralVictim(seat, target, requestedVictim)
		if chooseTargets && !g.isComputer(seat) && (victim < 0 || victim != requestedVictim) {
			return requestError{http.StatusBadRequest, "请选择被借刀者攻击范围内的角色"}
		}
		g.CollateralVictim = victim
	}
	self.Hand = slices.Delete(self.Hand, index, index+1)
	g.afterHandLost(seat)
	g.record(fmt.Sprintf("%s 使用「%s」", self.Name, info.Name))
	g.recordCombat(combatEvent{Source: seat, Target: target, Card: played.Kind, Suit: played.suit(), Rank: played.rank()})
	switch played.Kind {
	case "slash":
		g.discardPublic(played)
		self.SlashUsed++
		self.SlashPlayed = true
		g.startAttack(seat, target, &played, extraSlashTargets...)
	case "peach":
		g.discardPublic(played)
		g.heal(seat, 1)
	case "jink", "nullification":
		g.discardPublic(played)
	default:
		if isEquipKind(played.Kind) {
			g.record(self.Name + " 装备了「" + info.Name + "」")
			g.equipCard(seat, played)
		} else if isDelayedKind(played.Kind) {
			g.placeDelayed(target, played, played.Kind)
		} else if isTrickKind(played.Kind) {
			g.onTrickUsed(seat, played.Kind)
			g.triggerYijiang(seat, yjTrick, yijiangContext{card: &played})
			g.LastDamageCard = &played
			switch played.Kind {
			case "savage_assault", "archery_attack", "god_salvation":
				g.discardPublic(played)
				g.startAreaTrick(seat, played.Kind, g.areaVictims(seat, played.Kind, false, reverse))
			case "amazing_grace":
				g.discardPublic(played)
				g.startAmazingGrace(seat, reverse)
			default:
				g.discardPublic(played)
				g.startTrick(seat, target, played.Kind)
			}
		}
	}
	return nil
}

func (g *room) maxSlashTargets(seat int) int {
	p := &g.Players[seat]
	limit := 1
	if p.TianyiWon {
		limit++
	}
	if p.Weapon != nil && p.Weapon.Kind == "halberd" && len(p.Hand) == 1 {
		limit += 2
	}
	return limit
}

// cardTarget 校验出牌目标并处理不合法目标。
func (g *room) cardTarget(seat int, played card, requested int) (int, error) {
	blackTrick := (isTrickKind(played.Kind) || isDelayedKind(played.Kind)) && g.isBlack(seat, played)
	others := func(pred func(other int) bool) []int {
		valid := make([]int, 0, 3)
		for i := range g.seatCount() {
			if i == seat || !g.alive(i) || (blackTrick && g.hasSkill(i, "weimu")) || !pred(i) {
				continue
			}
			valid = append(valid, i)
		}
		return valid
	}
	resolve := func(valid []int, message string) (int, error) {
		if len(valid) == 0 {
			return -1, requestError{http.StatusConflict, message}
		}
		if slices.Contains(valid, requested) {
			return requested, nil
		}
		if foe := g.defaultEnemy(seat); slices.Contains(valid, foe) {
			return foe, nil
		}
		return valid[0], nil
	}
	switch played.Kind {
	case "slash":
		p := &g.Players[seat]
		ignoreRange := g.Turn == seat && p.TianyiWon || p.Zhaxiang && g.hasSkill(seat, "zhaxiang") && g.isRed(seat, played) ||
			(g.hasSkill(seat, "wusheng") && g.effectiveSuit(seat, played) == diamond)
		return resolve(others(func(other int) bool {
			if !ignoreRange && g.distance(seat, other) > g.attackRange(seat) {
				return false
			}
			if g.hasSkill(other, "kongcheng") && len(g.Players[other].Hand) == 0 {
				return false
			}
			return !g.slashProhibited(seat, other)
		}), "攻击范围内没有可选的目标")
	case "duel":
		return resolve(others(func(other int) bool {
			return !(g.hasSkill(other, "kongcheng") && len(g.Players[other].Hand) == 0)
		}), "当前没有可选的目标")
	case "indulgence":
		return resolve(others(func(other int) bool { return g.canIndulge(seat, other) }), "当前没有可选的目标")
	case "supply_shortage":
		return resolve(others(func(other int) bool { return g.canSupplyShortage(seat, other) }), "当前没有可选的目标")
	case "snatch":
		return resolve(others(func(other int) bool { return g.canSnatch(seat, other) }), "当前没有可选的目标")
	case "dismantlement":
		return resolve(others(func(other int) bool { return g.canDismantle(seat, other) }), "当前没有可选的目标")
	case "collateral":
		return resolve(others(func(other int) bool {
			return g.Players[other].Weapon != nil && !g.hasSkill(other, "qianxun") && len(g.collateralVictims(other)) > 0
		}), "没有装备武器且有合法被杀目标的角色")
	}
	return seat, nil
}

func (g *room) canSnatch(seat, target int) bool {
	if g.hasSkill(target, "qianxun") {
		return false
	}
	if g.areaCardCount(target) == 0 {
		return false
	}
	if !g.hasSkill(seat, "qicai") && g.distance(seat, target) > 1 {
		return false
	}
	return true
}

func (g *room) canDismantle(seat, target int) bool {
	if g.hasSkill(target, "qianxun") {
		return false
	}
	return g.areaCardCount(target) > 0
}

func (g *room) canIndulge(seat, target int) bool {
	return !g.hasSkill(target, "qianxun") && !g.Players[target].hasDelayed("indulgence")
}

func (g *room) canSupplyShortage(seat, target int) bool {
	if g.hasSkill(target, "qianxun") || g.hasSkill(target, "weimu") || g.Players[target].hasDelayed("supply_shortage") {
		return false
	}
	if !g.hasSkill(seat, "qicai") && !(g.hasSkill(seat, "duanliang") && len(g.Players[target].Hand) >= len(g.Players[seat].Hand)) &&
		g.distance(seat, target) > 1 {
		return false
	}
	return true
}

func (g *room) playableAs(seat int, c card) string {
	if g.Pending && g.PendingKind == "yijue" {
		return c.Kind
	}
	if g.Players[seat].YijueTurn == g.TurnNumber+1 {
		return ""
	}
	if !g.Pending {
		switch {
		case c.Kind == "slash":
			if g.canStrike(seat) {
				return "slash"
			}
		case c.Kind == "peach":
			if p := &g.Players[seat]; p.HP < p.MaxHP {
				return "peach"
			}
		case isEquipKind(c.Kind):
			return c.Kind
		case c.Kind == "jink" || c.Kind == "nullification":
			return ""
		case c.Kind == "duel", c.Kind == "snatch", c.Kind == "dismantlement", c.Kind == "collateral":
			return c.Kind
		case c.Kind == "indulgence", c.Kind == "lightning", c.Kind == "supply_shortage":
			return c.Kind
		case c.Kind == "savage_assault", c.Kind == "archery_attack", c.Kind == "ex_nihilo",
			c.Kind == "god_salvation", c.Kind == "amazing_grace":
			return c.Kind
		}
		return ""
	}
	switch g.PendingKind {
	case "strike", "archery":
		if c.Kind == "jink" {
			return "jink"
		}
		if g.hasSkill(seat, "longdan") && c.Kind == "slash" {
			return "jink"
		}
		if g.hasSkill(seat, "qingguo") && g.isBlack(seat, c) {
			return "jink"
		}
	case "savage", "duel", "luanwu", "tiaoxin", "collateral":
		if g.PendingKind == "luanwu" && len(g.chaosTargets(seat)) == 0 {
			return ""
		}
		if c.Kind == "slash" || c.Kind == "strike" {
			return "slash"
		}
		if g.hasSkill(seat, "longdan") && c.Kind == "jink" {
			return "slash"
		}
		if g.hasSkill(seat, "wusheng") && g.isRed(seat, c) {
			return "slash"
		}
	case "nullify":
		if c.Kind == "nullification" {
			return "nullification"
		}
		if g.hasSkill(seat, "kanpo") && g.isBlack(seat, c) {
			return "nullification"
		}
	case "dying":
		if c.Kind == "peach" {
			return "peach"
		}
		if g.hasSkill(seat, "jijiu") && g.Turn != seat && g.isRed(seat, c) {
			return "peach"
		}
	case "double_sword":
		return "discard"
	}
	return ""
}

func (g *room) canRespondWithEquipment(seat int, c card) bool {
	switch g.PendingKind {
	case "dying":
		return g.playableAs(seat, c) == "peach"
	case "savage", "duel", "luanwu", "tiaoxin", "collateral":
		return g.playableAs(seat, c) == "slash"
	}
	return false
}

func (g *room) canPlay(seat int, c card) bool {
	if g.Phase != playing || g.Players[seat].Dead {
		return false
	}
	if g.Pending {
		if seat != g.PendingTarget {
			return false
		}
		return g.playableAs(seat, c) != ""
	}
	if seat != g.Turn || g.AwaitingDraw || g.Players[seat].SkipPlay {
		return false
	}
	p := &g.Players[seat]
	if g.playableAs(seat, c) == "" {
		return false
	}
	switch c.Kind {
	case "slash", "duel", "indulgence", "supply_shortage", "snatch", "dismantlement", "collateral":
		_, err := g.cardTarget(seat, c, -1)
		return err == nil
	case "lightning":
		return !p.hasDelayed("lightning") && !(g.hasSkill(seat, "weimu") && g.isBlack(seat, c))
	}
	return true
}

func (g *room) canStrike(seat int) bool {
	p := &g.Players[seat]
	if p.NoStrike {
		return false
	}
	if g.hasSkill(seat, "paoxiao") || g.hasSkill(seat, "paoxiao_jie") || (p.Weapon != nil && p.Weapon.Kind == "crossbow") {
		return true
	}
	return p.SlashUsed < 1+p.ExtraSlash
}

func (g *room) handLimitFor(seat int) int {
	p := &g.Players[seat]
	if p.SkipDiscard || p.LuoshenFree {
		return max(0, len(p.Hand))
	}
	if g.hasSkill(seat, "keji") && !p.SlashPlayed {
		return max(0, len(p.Hand))
	}
	limit := max(0, p.HP)
	if g.hasSkill(seat, "yingzi") {
		limit = max(0, p.MaxHP)
	}
	if g.Turn == seat {
		limit += g.QingjianBonus
		for _, c := range p.Hand {
			if g.discardExempt(seat, c.ID) {
				limit++
			}
		}
	}
	return limit
}

func (g *room) discardExempt(seat, cardID int) bool {
	return g.Turn == seat && slices.Contains(g.Players[seat].LuoshenCards, cardID)
}

func cardSuit(c card) string { return c.suit() }

func cardRank(c card) int { return c.rank() }

func isBasic(kind string) bool { return isBasicKind(kind) }

func (g *room) isComputer(seat int) bool {
	return seat >= 0 && seat < seatLimit && g.Players[seat].ID == computerID
}

func (g *room) aiSeat() int {
	switch g.Phase {
	case choosing:
		if g.Solo {
			if g.Players[1].Role == "" {
				return 1
			}
			return -1
		}
		for i := range g.seatCount() {
			if g.Players[i].ID == computerID && g.Players[i].Role == "" {
				return i
			}
		}
	case playing:
		if g.Pending {
			t := g.PendingTarget
			if !g.alive(t) {
				return -1
			}
			if g.isComputer(t) || (g.Solo && t == 1) {
				return t
			}
			return -1
		}
		if g.Solo && g.Turn == 1 && g.alive(1) {
			return 1
		}
		if g.isComputer(g.Turn) && g.alive(g.Turn) {
			return g.Turn
		}
	}
	return -1
}

func (g *room) timedAISeat() int {
	if g.Phase == playing && g.DebugPausedAt == 0 {
		return g.aiSeat()
	}
	return -1
}

func hostileCard(kind string) bool {
	switch kind {
	case "slash", "snatch", "dismantlement", "duel", "savage_assault", "archery_attack", "collateral", "indulgence":
		return true
	}
	return false
}

type pileCardView struct {
	ID   int    `json:"id,omitempty"`
	Kind string `json:"kind"`
	Suit string `json:"suit"`
	Rank int    `json:"rank"`
}

type playerView struct {
	Name             string         `json:"name"`
	Role             string         `json:"role,omitempty"`
	Ready            bool           `json:"ready"`
	HP               int            `json:"hp"`
	MaxHP            int            `json:"maxHp"`
	HandCount        int            `json:"handCount"`
	Gear             []string       `json:"gear,omitempty"`
	GearCards        []pileCardView `json:"gearCards,omitempty"`
	Fields           int            `json:"fields"`
	FieldCards       []pileCardView `json:"fieldCards,omitempty"`
	Buqu             int            `json:"buqu"`
	BuquCards        []pileCardView `json:"buquCards,omitempty"`
	Delayed          []string       `json:"delayed,omitempty"`
	FaceDown         bool           `json:"faceDown"`
	Broken           bool           `json:"broken"`
	Drunk            bool           `json:"drunk"`
	IncarnationSkill string         `json:"incarnationSkill,omitempty"`
	Rematch          bool           `json:"rematch"`
	Dead             bool           `json:"dead,omitempty"`
}

type seatView struct {
	Seat              int            `json:"seat"`
	Name              string         `json:"name"`
	Role              string         `json:"role,omitempty"`
	Skin              string         `json:"skin,omitempty"`
	LobbyAvatar       int            `json:"lobbyAvatar,omitempty"`
	Ready             bool           `json:"ready"`
	HP                int            `json:"hp"`
	MaxHP             int            `json:"maxHp"`
	HandCount         int            `json:"handCount"`
	Gear              []string       `json:"gear,omitempty"`
	GearCards         []pileCardView `json:"gearCards,omitempty"`
	Fields            int            `json:"fields,omitempty"`
	FieldCards        []pileCardView `json:"fieldCards,omitempty"`
	Zaoxian           string         `json:"zaoxian,omitempty"`
	Buqu              int            `json:"buqu,omitempty"`
	BuquCards         []pileCardView `json:"buquCards,omitempty"`
	Delayed           []string       `json:"delayed,omitempty"`
	FaceDown          bool           `json:"faceDown,omitempty"`
	Chained           bool           `json:"chained,omitempty"`
	Broken            bool           `json:"broken,omitempty"`
	Drunk             bool           `json:"drunk,omitempty"`
	Dead              bool           `json:"dead,omitempty"`
	InTurn            bool           `json:"inTurn,omitempty"`
	Responding        bool           `json:"responding,omitempty"`
	IsYou             bool           `json:"isYou,omitempty"`
	IsAlly            bool           `json:"isAlly,omitempty"`
	Owner             bool           `json:"owner,omitempty"`
	Bot               bool           `json:"bot,omitempty"`
	Rematch           bool           `json:"rematch,omitempty"`
	Team              int            `json:"team,omitempty"`
	Acted             bool           `json:"acted,omitempty"`
	Distance          int            `json:"distance,omitempty"`
	CollateralTargets []int          `json:"collateralTargets,omitempty"`
}

type handView struct {
	card
	DiscardExempt   bool   `json:"discardExempt,omitempty"`
	Suit            string `json:"suit"`
	Rank            int    `json:"rank"`
	Playable        bool   `json:"playable"`
	EligibleTargets []int  `json:"eligibleTargets,omitempty"`
	MaxTargets      int    `json:"maxTargets,omitempty"`
}

type skillAction struct {
	ID              string `json:"id"`
	Choice          string `json:"choice,omitempty"`
	Name            string `json:"name"`
	Text            string `json:"text"`
	Cards           int    `json:"cards"`
	Min             int    `json:"min,omitempty"`
	Max             int    `json:"max,omitempty"`
	Aim             string `json:"aim,omitempty"`
	Targets         int    `json:"targets,omitempty"`
	MinTargets      int    `json:"minTargets,omitempty"`
	EligibleTargets []int  `json:"eligibleTargets,omitempty"`
	Equipment       bool   `json:"equipment,omitempty"`
}

type roomView struct {
	Code                string           `json:"code"`
	Revision            int              `json:"revision"`
	Phase               string           `json:"phase"`
	IsHost              bool             `json:"isHost"`
	Solo                bool             `json:"solo"`
	TwoVTwo             bool             `json:"twoVTwo,omitempty"`
	ThreeVThree         *threeVThreeView `json:"threeVThree,omitempty"`
	Hulao               *hulaoView       `json:"hulao,omitempty"`
	Choices             []string         `json:"choices,omitempty"`
	Seats               []seatView       `json:"seats"`
	You                 playerView       `json:"you"`
	Rival               *playerView      `json:"rival"`
	YourTeam            int              `json:"yourTeam"`
	Hand                []handView       `json:"hand"`
	ResponseEquipment   []int            `json:"responseEquipment,omitempty"`
	TurnNumber          int              `json:"turnNumber"`
	YourTurn            bool             `json:"yourTurn"`
	Pending             bool             `json:"pending"`
	PendingKind         string           `json:"pendingKind,omitempty"`
	PendingDeclared     string           `json:"pendingDeclared,omitempty"`
	PendingName         string           `json:"pendingName,omitempty"`
	PendingTrickBlocked bool             `json:"pendingTrickBlocked,omitempty"`
	PendingDamage       int              `json:"pendingDamage,omitempty"`
	PendingGuards       int              `json:"pendingGuards,omitempty"`
	PendingTargets      []int            `json:"pendingTargets,omitempty"`
	PendingSourceSeat   int              `json:"pendingSourceSeat"`
	PendingTargetSeat   int              `json:"pendingTargetSeat"`
	PendingAimSeat      int              `json:"pendingAimSeat"`
	Responding          bool             `json:"responding"`
	CanQuestion         bool             `json:"canQuestion"`
	CanDraw             bool             `json:"canDraw"`
	TianyiWon           bool             `json:"tianyiWon,omitempty"`
	Skills              []skillAction    `json:"skills"`
	GracePool           []pileCardView   `json:"gracePool,omitempty"`
	RevealedHand        []pileCardView   `json:"revealedHand,omitempty"`
	HandLimit           int              `json:"handLimit"`
	SkipPlay            bool             `json:"skipPlay,omitempty"`
	DeckCount           int              `json:"deckCount"`
	DiscardCount        int              `json:"discardCount"`
	LastDiscard         string           `json:"lastDiscard,omitempty"`
	Winner              string           `json:"winner,omitempty"`
	WinnerTeam          *int             `json:"winnerTeam,omitempty"`
	Won                 bool             `json:"won"`
	Surrendered         bool             `json:"surrendered"`
	Closed              bool             `json:"closed"`
	DebugEnabled        bool             `json:"debugEnabled,omitempty"`
	DebugPausedAt       int64            `json:"debugPausedAt,omitempty"`
	DebugCanStep        bool             `json:"debugCanStep,omitempty"`
	DebugEnded          bool             `json:"debugEnded,omitempty"`
	DebugCards          []pileCardView   `json:"debugCards,omitempty"`
	Log                 []string         `json:"log"`
	CombatEvents        []combatEvent    `json:"combatEvents,omitempty"`
	AIWaitMS            *int64           `json:"aiWaitMs,omitempty"`
}

func pileCards(list []card) []pileCardView {
	if len(list) == 0 {
		return nil
	}
	out := make([]pileCardView, 0, len(list))
	for _, c := range list {
		out = append(out, pileCardView{ID: c.ID, Kind: c.Kind, Suit: c.suit(), Rank: c.rank()})
	}
	return out
}

// skinTag 让皮肤变化也能让房间的缓存标记失效。
func (g *room) skinTag() string {
	var tag string
	for i := range g.seatCount() {
		if skin := g.Players[i].Skin; skin != "" {
			tag += fmt.Sprintf("%d%s", i, skin)
		}
	}
	return tag
}

func (g *room) view(seat int) *roomView {
	public := func(p player, showRole bool) playerView {
		v := playerView{Name: p.Name, Ready: p.Role != "", HandCount: len(p.Hand), Rematch: p.Rematch, Dead: p.Dead}
		if showRole {
			v.Role, v.HP, v.MaxHP = p.Role, p.HP, p.MaxHP
			v.Fields, v.Buqu = len(p.Fields), len(p.Buqu)
			v.FieldCards = pileCards(p.Fields)
			v.BuquCards = pileCards(p.Buqu)
			v.GearCards = pileCards(p.equipment())
			v.FaceDown, v.Broken, v.Drunk, v.IncarnationSkill = p.FaceDown, p.Broken, p.Drunk, p.IncarnationSkill
			for _, c := range p.equipment() {
				v.Gear = append(v.Gear, c.Kind)
			}
			for _, c := range p.Delayed {
				v.Delayed = append(v.Delayed, c.delayedKind())
			}
		}
		return v
	}
	self := g.Players[seat]
	teamBattle := g.seatCount() > 2
	paused := g.DebugPausedAt != 0
	canAct := !paused || g.canPlayWhilePaused(seat)
	yourTurn := g.Phase == playing && g.Turn == seat && !g.Pending && canAct
	responding := g.Pending && g.PendingTarget == seat && canAct
	v := &roomView{
		Code: g.Code, Revision: g.Revision, Phase: g.Phase, Solo: g.Solo, TwoVTwo: g.TwoVTwo, You: public(self, true),
		IsHost:     self.ID == g.ownerID(),
		Hand:       make([]handView, 0, len(self.Hand)),
		TurnNumber: g.TurnNumber, YourTurn: yourTurn, Pending: g.Pending, PendingKind: g.PendingKind,
		Responding: responding, CanQuestion: responding && g.PendingKind == "guhuo",
		CanDraw:   yourTurn && g.AwaitingDraw,
		TianyiWon: g.Turn == seat && self.TianyiWon,
		Skills:    []skillAction{}, HandLimit: g.handLimitFor(seat), Choices: g.Choices[seat],
		GracePool: pileCards(g.GracePool),
		SkipPlay:  g.Phase == playing && g.Turn == seat && self.SkipPlay,
		DeckCount: len(g.Deck), DiscardCount: len(g.Discard), Surrendered: g.Surrendered, Closed: g.Closed, Log: g.Log,
		DebugEnabled: g.DebugEnabled, DebugPausedAt: g.DebugPausedAt, DebugEnded: g.DebugEnded,
	}
	if canAct {
		v.Skills = g.skillActions(seat)
	}
	if v.IsHost && g.DebugEnabled && g.Phase == playing {
		// 仅房主可挑选剩余牌，按牌 ID 排序以免显示真实牌堆顺序。
		v.DebugCards = pileCards(g.Deck)
		slices.SortFunc(v.DebugCards, func(a, b pileCardView) int { return a.ID - b.ID })
		v.DebugCanStep = paused && g.Pending && g.aiSeat() >= 0
	}
	if g.timedAISeat() >= 0 {
		wait := max(0, g.AINextAt-time.Now().UnixMilli())
		v.AIWaitMS = &wait
	}
	if teamBattle {
		v.YourTeam = g.teamIndex(seat)
	}
	if g.ThreeVThree != nil {
		v.ThreeVThree = g.threeVThreeView()
	}
	if m := g.Hulao; m != nil {
		v.Hulao = &hulaoView{Stage: m.Stage, Reshuffles: m.Reshuffles, RallyUsed: m.RallyUsed, SupplyEnded: m.SupplyEnded}
	}
	for i := range g.seatCount() {
		p := &g.Players[i]
		if p.ID == 0 {
			continue
		}
		sv := seatView{Seat: i, Name: p.Name, Ready: p.Role != "", HandCount: len(p.Hand), Dead: p.Dead, Skin: p.Skin,
			IsYou: i == seat, IsAlly: i != seat && g.sameTeam(i, seat), Bot: p.ID == computerID, Rematch: p.Rematch,
			Owner:  p.ID != 0 && p.ID == g.ownerID(),
			InTurn: g.Phase == playing && g.Turn == i, Responding: g.Pending && g.PendingTarget == i,
		}
		showRole := i == seat || g.Phase == playing || g.Phase == finished || g.Hulao != nil || (g.TwoVTwo && g.sameTeam(i, seat))
		if showRole {
			sv.Role, sv.HP, sv.MaxHP = p.Role, p.HP, p.MaxHP
			sv.Fields, sv.Buqu = len(p.Fields), len(p.Buqu)
			sv.FieldCards = pileCards(p.Fields)
			if slices.Contains(p.AcquiredSkills, "jixi") {
				sv.Zaoxian = "awakened"
			} else if g.Phase == playing && !p.Dead && sv.Fields >= zaoxianFieldThreshold && g.hasSkill(i, "zaoxian") {
				sv.Zaoxian = "ready"
			}
			sv.BuquCards = pileCards(p.Buqu)
			sv.GearCards = pileCards(p.equipment())
			sv.FaceDown, sv.Broken, sv.Drunk = p.FaceDown, p.Broken, p.Drunk
			sv.Chained = p.Chained
			for _, c := range p.equipment() {
				sv.Gear = append(sv.Gear, c.Kind)
			}
			for _, c := range p.Delayed {
				sv.Delayed = append(sv.Delayed, c.delayedKind())
			}
		}
		if m := g.ThreeVThree; m != nil {
			sv.Team, sv.Acted = g.teamIndex(i), m.Acted[i]
			if g.Phase == waiting {
				sv.LobbyAvatar = p.LobbyAvatar
			}
		}
		if g.Phase == playing && p.Weapon != nil && g.alive(i) {
			sv.CollateralTargets = g.collateralVictims(i)
		}
		if i != seat && g.Phase == playing && g.alive(i) && g.alive(seat) {
			sv.Distance = g.distance(seat, i)
		}
		v.Seats = append(v.Seats, sv)
	}
	if !teamBattle {
		if other := g.Players[1-seat]; other.ID != 0 {
			rival := public(other, g.Phase != choosing)
			v.Rival = &rival
		}
	}
	// 1v1 对外用 0 表示本方、1 表示对手；组队模式使用绝对座次。
	for _, event := range g.CombatEvents {
		if !teamBattle {
			event.Source ^= seat
			event.Target ^= seat
		}
		v.CombatEvents = append(v.CombatEvents, event)
	}
	if g.Pending {
		v.PendingDeclared, v.PendingDamage = g.PendingDeclared, g.PendingDamage
		v.PendingSourceSeat, v.PendingTargetSeat, v.PendingAimSeat = g.PendingSource, g.PendingTarget, g.PendingAim
		switch g.PendingKind {
		case "nullify":
			v.PendingName = "无懈可击"
			v.PendingTrickBlocked = g.PendingNullCount%2 == 1
		case "dying":
			v.PendingName = "濒死求桃"
		default:
			if g.PendingDeclared != "" {
				v.PendingName = cardByID(g.PendingDeclared).Name
			}
		}
		if g.PendingKind == "strike" || g.PendingKind == "archery" {
			v.PendingGuards = g.PendingGuard
		}
		if v.Responding {
			if g.PendingKind == "luanwu" {
				v.PendingTargets = g.chaosTargets(seat)
			}
			if g.PendingKind == "gongxin" {
				v.RevealedHand = pileCards(g.Players[g.PendingAim].Hand)
				for i, c := range g.Players[g.PendingAim].Hand {
					v.RevealedHand[i].Suit = g.effectiveSuit(g.PendingAim, c)
				}
			}
			for _, equipped := range self.equipment() {
				if g.canRespondWithEquipment(seat, equipped) {
					v.ResponseEquipment = append(v.ResponseEquipment, equipped.ID)
				}
			}
		}
	}
	for _, c := range self.Hand {
		h := handView{card: c, Suit: g.effectiveSuit(seat, c), Rank: c.rank(), Playable: canAct && g.canPlay(seat, c),
			DiscardExempt: g.discardExempt(seat, c.ID)}
		if h.Playable && !g.Pending {
			switch c.Kind {
			case "slash", "snatch", "dismantlement", "duel", "collateral", "indulgence", "supply_shortage":
				for candidate := range g.seatCount() {
					if target, err := g.cardTarget(seat, c, candidate); err == nil && target == candidate {
						h.EligibleTargets = append(h.EligibleTargets, candidate)
					}
				}
				if c.Kind == "slash" {
					h.MaxTargets = min(g.maxSlashTargets(seat), len(h.EligibleTargets))
				}
			}
		}
		v.Hand = append(v.Hand, h)
	}
	if len(g.Discard) != 0 {
		v.LastDiscard = g.Discard[len(g.Discard)-1].Kind
	}
	if g.Phase == finished && g.Winner >= 0 {
		v.Winner = g.Players[g.Winner].Name
		v.Won = g.Winner == seat
		if teamBattle {
			team := g.teamIndex(g.Winner)
			v.WinnerTeam = &team
			v.Won = g.sameTeam(g.Winner, seat)
			if g.ThreeVThree != nil {
				v.Winner = threeVThreeTeamNames[team]
			} else if g.Hulao != nil && team == 0 {
				v.Winner = "联军"
			}
		}
	}
	return v
}
