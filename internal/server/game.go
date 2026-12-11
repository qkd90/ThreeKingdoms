package server

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	waiting         = "waiting"
	choosing        = "choosing"
	playing         = "playing"
	finished        = "finished"
	computerID      = -1
	computerName    = "电脑对手"
	seatLimit       = 8
	maxHeroChoices  = 10
	roomVersion     = 3
	moveRoomSeat    = "move-seat"
	startRoomAction = "start-room"
)

type card struct {
	ID            int             `json:"id"`
	Kind          string          `json:"kind"`
	Suit          string          `json:"suit,omitempty"`
	Rank          int             `json:"rank,omitempty"`
	DelayedAs     string          `json:"delayedAs,omitempty"`
	OriginalKind  string          `json:"originalKind,omitempty"`
	ConvertedBy   string          `json:"convertedBy,omitempty"`
	UseFlags      int             `json:"useFlags,omitempty"`
	UseID         int             `json:"useId,omitempty"`
	AffectedSeats uint8           `json:"affectedSeats,omitempty"`
	Caster        int             `json:"caster,omitempty"`
	Material      *[]card         `json:"material,omitempty"`
	CollateralTo  *[seatLimit]int `json:"collateralTo,omitempty"`
}

func (c card) suit() string {
	if c.Suit != "" {
		return c.Suit
	}
	if c.ID <= 0 {
		return "none"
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

func (c card) physical() card {
	if c.OriginalKind != "" {
		c.Kind, c.OriginalKind = c.OriginalKind, ""
	}
	c.DelayedAs = ""
	c.ConvertedBy = ""
	c.UseFlags, c.UseID, c.Caster = 0, 0, 0
	c.AffectedSeats = 0
	c.Material, c.CollateralTo = nil, nil
	return c
}

type combatEvent struct {
	ID      int    `json:"id"`
	Type    string `json:"type,omitempty"`
	Source  int    `json:"source"`
	Target  int    `json:"target"`
	Targets []int  `json:"targets,omitempty"`
	// 出牌时 Card 用于提示和音效，Cards 保存公开的实体牌面。
	Card        string           `json:"card,omitempty"`
	CardID      int              `json:"cardId,omitempty"`
	Cards       []combatCardFace `json:"cards,omitempty"`
	Suit        string           `json:"suit,omitempty"`
	Rank        int              `json:"rank,omitempty"`
	Skill       string           `json:"skill,omitempty"`
	Role        string           `json:"role,omitempty"`
	VoiceRole   string           `json:"voiceRole,omitempty"`
	VoiceGender string           `json:"voiceGender,omitempty"`
	Response    bool             `json:"response,omitempty"`
	Against     string           `json:"against,omitempty"`
	Count       int              `json:"count,omitempty"`
	HP          *int             `json:"hp,omitempty"`
	Detail      string           `json:"detail,omitempty"`
	DurationMS  int              `json:"durationMs,omitempty"`
}

type combatCardFace struct {
	ID   int    `json:"id,omitempty"`
	Kind string `json:"kind"`
	Suit string `json:"suit"`
	Rank int    `json:"rank"`
}

type player struct {
	ID                int64
	Name              string
	Role              string
	SubRole           string   `json:",omitempty"`
	PrelightSkills    []string `json:",omitempty"`
	Concealed         bool     `json:",omitempty"`
	MainRevealed      bool     `json:",omitempty"`
	SubRevealed       bool     `json:",omitempty"`
	Faction           string   `json:",omitempty"`
	FactionCounted    bool     `json:",omitempty"`
	Ambitious         bool     `json:",omitempty"`
	Pioneer           bool     `json:",omitempty"`
	Pearl             bool     `json:",omitempty"`
	YinYangFish       bool     `json:",omitempty"`
	PearlEarned       bool     `json:",omitempty"`
	YinYangFishEarned bool     `json:",omitempty"`
	Skin              string   `json:"-"`
	LobbyAvatar       int      `json:",omitempty"`
	HP                int
	MaxHP             int
	Hand              []card
	Weapon            *card `json:",omitempty"`
	Armor             *card `json:",omitempty"`
	HorsePlus         *card `json:",omitempty"`
	HorseMinus        *card `json:",omitempty"`
	Fields            []card
	Buqu              []card
	Delayed           []card
	UsedSkills        []string
	LimitedSkills     []string
	AcquiredSkills    []string
	Incarnations      []string
	IncarnationSkills []incarnationSkillCard `json:",omitempty"`
	IncarnationSkill  string
	IncarnationRole   string `json:",omitempty"`
	FaceDown          bool
	Chained           bool `json:",omitempty"`
	Broken            bool
	SlashUsed         int
	ExtraSlash        int
	NoStrike          bool
	TianyiWon         bool  `json:",omitempty"`
	YijueTurn         int   `json:",omitempty"`
	TiejiTurn         int   `json:",omitempty"`
	QianxiTurn        int   `json:",omitempty"`
	QianxiRed         bool  `json:",omitempty"`
	QimouBonus        int   `json:",omitempty"`
	QingjianTurn      int   `json:",omitempty"`
	QiangxiTargets    []int `json:",omitempty"`
	Drunk             bool
	Luoyi             bool
	Zhaxiang          bool
	SkipDiscard       bool
	SkipPlay          bool
	SkipDraw          bool
	Jushou            bool
	ExtraTurn         bool
	Shuangxiong       bool
	JudgementColor    string
	HandGiven         int
	SlashPlayed       bool
	TishenHP          int
	Rematch           bool
	Dead              bool
	DealtDamage       bool
	PaoxiaoBonus      bool
	LuoshenFree       bool  `json:",omitempty"`
	LuoshenCards      []int `json:",omitempty"`
	ShizhanUsed       int
	NoSlash           bool           `json:",omitempty"`
	SlashNoDistance   bool           `json:",omitempty"`
	JiangchiTurn      int            `json:",omitempty"`
	ZishouTurn        int            `json:",omitempty"`
	YaomingTurn       int            `json:",omitempty"`
	PojunLeft         int            `json:",omitempty"`
	PojunCardID       int            `json:",omitempty"`
	QuanjiLeft        int            `json:",omitempty"`
	JingceSuits       []string       `json:",omitempty"`
	JingceTypes       []string       `json:",omitempty"`
	XianzhenTarget    int            `json:",omitempty"`
	XianzhenLost      bool           `json:",omitempty"`
	ZhichiTurn        int            `json:",omitempty"`
	GongqiTurn        int            `json:",omitempty"`
	Chun              []card         `json:",omitempty"`
	Ni                []card         `json:",omitempty"`
	QiaoshuoReady     bool           `json:",omitempty"`
	QiaoshuoLost      bool           `json:",omitempty"`
	SelfOnlyTurn      int            `json:",omitempty"`
	ZhuikongNear      int            `json:",omitempty"`
	Counters          map[string]int `json:",omitempty"`
	ShownType         string         `json:",omitempty"`
	LastPlaySuit      string         `json:",omitempty"`
	LastPlayRank      int            `json:",omitempty"`
	SidiColor         string         `json:",omitempty"`
	JiaozhaoCard      int            `json:",omitempty"`
	JiaozhaoKind      string         `json:",omitempty"`
	Kuangbi           []card         `json:",omitempty"`
	GainedThisTurn    []int          `json:",omitempty"`
	Shu               []card         `json:",omitempty"`
	TongboCost        []card         `json:",omitempty"`
	Huimin            []card         `json:",omitempty"`
	HuiminTargets     []int          `json:",omitempty"`
	Xuan              []card         `json:",omitempty"`
	MoshiCards        []string       `json:",omitempty"`
	Shield            int            `json:",omitempty"`
}

func (p *player) mark(key string, value int) {
	if p.Counters == nil {
		p.Counters = make(map[string]int)
	}
	p.Counters[key] = value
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
	Kind                 string
	Source               int
	Target               int
	Aim                  int
	Damage               int
	Guard                int
	Declared             string
	Card                 *card
	DamageCard           *card `json:",omitempty"`
	Propagated           bool  `json:",omitempty"`
	Transferred          bool  `json:",omitempty"`
	ArmorTried           bool  `json:",omitempty"`
	ShifeiUsed           bool  `json:",omitempty"`
	Followup             bool
	Nature               string      `json:",omitempty"`
	ShifeiDodge          bool        `json:",omitempty"`
	SlashDrunk           bool        `json:",omitempty"`
	Adjacent             bool        `json:",omitempty"`
	DamagePoint          int         `json:",omitempty"`
	Prompted             bool        `json:",omitempty"`
	EquipmentPrompted    bool        `json:",omitempty"`
	UniqueTargetPrompted bool        `json:",omitempty"`
	SkillPrompt          *promptSpec `json:",omitempty"`
	AllowTransfer        bool        `json:",omitempty"`
	AreaSeed             uint64      `json:",omitempty"`
	PlayedCards          []card      `json:",omitempty"`
	HiddenCards          bool        `json:",omitempty"`
}

type room struct {
	Version        int
	Code           string
	Revision       int
	Phase          string
	MatchID        int64               `json:",omitempty"`
	OwnerID        int64               `json:",omitempty"`
	SeatSwap       *lobbySeatSwap      `json:",omitempty"`
	Choices        [seatLimit][]string `json:",omitempty"`
	DisabledHeroes []string            `json:",omitempty"`
	Solo           bool
	TwoVTwo        bool
	ThreeVThree    *threeVThree `json:",omitempty"`
	Hulao          *hulaoBattle `json:",omitempty"`
	KingdomWar     *kingdomWar  `json:",omitempty"`
	// First 是开局掷骰获胜的阵营，坐单号位并先出；Dice 保存两方的点数。
	First                    int    `json:",omitempty"`
	Dice                     [2]int `json:",omitempty"`
	Players                  [seatLimit]player
	Turn                     int
	TurnNumber               int
	Pending                  bool
	PendingKind              string
	PendingSource            int
	PendingTarget            int
	PendingAim               int
	PendingDamage            int
	PendingGuard             int
	PendingPropagated        bool   `json:",omitempty"`
	PendingArmorTried        bool   `json:",omitempty"`
	PendingShifeiUsed        bool   `json:",omitempty"`
	PendingEquipmentPrompted bool   `json:",omitempty"`
	PendingNature            string `json:",omitempty"`
	PendingAreaSeed          uint64 `json:",omitempty"`
	PendingCard              *card
	PendingDeclared          string
	PendingNullCount         int
	PendingNullPasses        uint8           `json:",omitempty"`
	GroupNullPasses          uint8           `json:",omitempty"`
	PendingNullJudge         bool            `json:",omitempty"`
	PendingNullCaster        int             `json:",omitempty"`
	PendingNullPlayed        *card           `json:",omitempty"`
	PendingQueue             []pendingState  `json:",omitempty"`
	Prompt                   *promptSpec     `json:",omitempty"`
	PromptChain              []promptSpec    `json:",omitempty"`
	Exiled                   []exiledCard    `json:",omitempty"`
	PindianKey               string          `json:",omitempty"`
	PindianSource            int             `json:",omitempty"`
	PindianTarget            int             `json:",omitempty"`
	PindianCard              *card           `json:",omitempty"`
	PindianFromTop           bool            `json:",omitempty"`
	PindianRandom            uint8           `json:",omitempty"`
	PindianResult            *pendingState   `json:",omitempty"`
	UsedRoundKinds           map[string]bool `json:",omitempty"`
	JieGuhuo                 *jieGuhuoUse    `json:",omitempty"`
	JudgmentStep             int             `json:",omitempty"`
	AwaitingDraw             bool
	DrawCount                int
	Deck                     []card
	Discard                  []card
	PublicDiscards           map[int]string                `json:",omitempty"`
	PublicPasses             map[int]map[string]publicPass `json:",omitempty"`
	TurnDiscards             []card
	TurnDiscardSuits         []string `json:",omitempty"`
	LastRegularSeat          int      `json:",omitempty"`
	LastDamageCard           *card    `json:",omitempty"`
	LastSlashCard            *card    `json:",omitempty"`
	LastSlashDrunk           bool     `json:",omitempty"`
	CollateralVictim         int      `json:",omitempty"`
	GracePool                []card   `json:",omitempty"`
	ResumeEnd                bool
	ResumeDiscard            []int          `json:",omitempty"`
	ResumeNextTurn           bool           `json:",omitempty"`
	DangxianPlay             bool           `json:",omitempty"`
	LongyinUsed              bool           `json:",omitempty"`
	DeferredPlay             *cardUseChoice `json:",omitempty"`
	DeferredSlash            *pendingState  `json:",omitempty"`
	TablePhase               string         `json:",omitempty"`
	PhaseNumber              int            `json:",omitempty"`
	AttackSequence           int            `json:",omitempty"`
	DamagePhase              int            `json:",omitempty"`
	QingjianQueue            []int          `json:",omitempty"`
	QingjianBonus            int            `json:",omitempty"`
	DrawingSeat              int            `json:"-"`
	ExtraTurnTarget          int            `json:",omitempty"`
	ExtraTurnReturns         []int          `json:",omitempty"`
	Log                      []string
	LogOffset                int               `json:",omitempty"`
	PrivateLog               []privateLogEntry `json:",omitempty"`
	CombatEvents             []combatEvent     `json:",omitempty"`
	combatPaceMS             int
	ActionDelayMS            int `json:",omitempty"`
	xuanfengDepth            int
	aiKnowledge              map[string]aiLearningStat
	aiOrigin                 *room
	matchTrace               *[]matchEvent
	AINextAt                 int64 `json:",omitempty"`
	DebugEnabled             bool  `json:",omitempty"`
	DebugPausedAt            int64 `json:",omitempty"`
	DebugEnded               bool  `json:",omitempty"`
	Winner                   int
	Surrendered              bool
	Closed                   bool
}

type move struct {
	adjustedTargets []int
	sourceOverride  *int
	preUseChecked   bool
	autoPass        bool
	Code            string   `json:"code"`
	Revision        int      `json:"revision"`
	Action          string   `json:"action"`
	Role            string   `json:"role"`
	Roles           []string `json:"roles,omitempty"`
	CardID          int      `json:"cardId"`
	CardIDs         []int    `json:"cardIds"`
	DiscardID       []int    `json:"discardIds"`
	Skill           string   `json:"skill"`
	Choice          string   `json:"choice"`
	Direction       string   `json:"direction,omitempty"`
	Target          int      `json:"target"`
	Targets         []int    `json:"targets,omitempty"`
}

type lobbySeatSwap struct {
	From int `json:"from"`
	To   int `json:"to"`
}

func (g *room) ownerID() int64 {
	if g.OwnerID != 0 {
		return g.OwnerID
	}
	return g.Players[0].ID
}

func (g *room) seatCount() int {
	if g.KingdomWar != nil {
		return kingdomWarSeatCount
	}
	if g.Hulao != nil {
		return hulaoAllyCount + 1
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

// teamIndex 等待房间里下标只是阵营内的位置。开局分座后下标加一即座位号，
// 先手方坐单号位，另一方坐双号位。
func (g *room) teamIndex(seat int) int {
	if g.KingdomWar != nil {
		return seat
	}
	if g.Phase == waiting {
		return g.lobbyTeam(seat)
	}
	if g.Hulao != nil {
		if seat == g.Hulao.bossSeat() {
			return 1
		}
		return 0
	}
	return seatTeam(seat, g.First)
}

func (g *room) sameTeam(a, b int) bool {
	if g.KingdomWar != nil {
		return g.kingdomWarSameTeam(a, b)
	}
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
		if role := g.effectiveRole(i); role != nil && role.Gender == "male" {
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
	if g.Players[holder].SelfOnlyTurn == g.TurnNumber+1 {
		return nil
	}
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

func (g *room) slashProhibited(source, target int) bool {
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

// nextSeat 下家的座位：座位号沿逆时针（行动顺序）递增，末位之后回到一号位。所有模式共用。
func (g *room) nextSeat(seat int) int {
	return (seat + 1) % g.seatCount()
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

// nextTurnSeat 给出当前回合结束后的下一个回合，额外回合优先于按座位的普通回合。
func (g *room) nextTurnSeat(seat int) int {
	next := g.nextSeat(seat)
	if g.Hulao.legacyTurns() {
		// 旧版虎牢关在额外回合全部执行完毕后，再决定下一名普通行动角色。
		next = -1
	}
	if count := len(g.ExtraTurnReturns); count > 0 {
		next = g.ExtraTurnReturns[count-1]
		g.ExtraTurnReturns = g.ExtraTurnReturns[:count-1]
	}
	if g.Players[seat].ExtraTurn {
		g.Players[seat].ExtraTurn = false
		if g.alive(seat) {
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
	if g.ThreeVThree != nil && len(g.ExtraTurnReturns) == 0 {
		previous := seat
		if g.LastRegularSeat > 0 {
			previous = g.LastRegularSeat - 1
		}
		g.closeThreeVThreeRound(previous)
	}
	return next
}

// victorySeat 击败 defeated 所在阵营后获胜的代表席位，优先取存活的对手。
func (g *room) victorySeat(defeated int) int {
	for i := range g.seatCount() {
		if g.alive(i) && !g.sameTeam(i, defeated) {
			return i
		}
	}
	// 对方无人存活时，使用对方阵营里座位号最小的席位代表结算结果。
	for i := range g.seatCount() {
		if !g.sameTeam(i, defeated) {
			return i
		}
	}
	return -1
}

// ringDistance 基础距离沿座位环取较短的一侧，阵亡席位不计入。
// 虎牢关的吕布与每名联军都视为相邻。
func (g *room) ringDistance(a, b int) int {
	if a == b {
		return 0
	}
	if boss := g.Hulao.bossSeat(); g.Hulao != nil && (a == boss || b == boss) {
		return 1
	}
	n := g.seatCount()
	if a < 0 || b < 0 || a >= n || b >= n {
		return max(1, min(n-1, b-a, a-b))
	}
	walk := func(step int) int {
		steps := 1
		for seat, i := (a+step+n)%n, 0; seat != b && i < n; seat, i = (seat+step+n)%n, i+1 {
			if g.alive(seat) {
				steps++
			}
		}
		return steps
	}
	return min(walk(1), walk(-1))
}

func (g *room) distance(from, to int) int {
	if g.Turn == from && g.Players[from].ZhuikongNear == to+1 {
		return 1
	}
	if from != to && g.alive(to) && g.hasSkill(from, "sp_zhuiji") && g.Players[to].HP <= g.Players[from].HP {
		return 1
	}
	if p := &g.Players[from]; p.Counters["sp-weikui-turn"] == g.TurnNumber+1 && p.Counters["sp-weikui-target"] == to+1 {
		return 1
	}
	d := g.ringDistance(from, to)
	if g.Turn == from && g.hasSkill(from, "benxi") {
		d -= g.Players[from].Counters["benxi"]
	}
	if g.hasSkill(from, "mashu") {
		d--
	}
	if g.hasSkill(from, "yicong") {
		d--
	}
	if g.hasSkill(from, "tuntian") {
		d -= len(g.Players[from].Fields)
	}
	d -= g.Players[from].QimouBonus
	if g.hasSkill(from, "qianju") {
		d -= max(0, g.Players[from].MaxHP-g.Players[from].HP)
	}
	d += g.packDistance(from, to)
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
	value := g.Players[seat].weaponRange()
	if overridden, ok := g.packAttackRange(seat); ok {
		value = overridden
	} else if g.Players[seat].GongqiTurn == g.TurnNumber+1 {
		value = seatLimit
	}
	if value < seatLimit {
		value += g.kingdomWarAttackRangeBonus(seat)
	}
	return value
}

// startGame 洗牌并发起手牌，随后由一号位开始第一个回合。
func (g *room) startGame() {
	// 牌桌战报从起手发牌开始，入席和选将仍保存在对局步骤中。
	g.Log, g.LogOffset, g.PrivateLog = nil, 0, nil
	g.Deck = nil
	g.PublicDiscards = nil
	g.PublicPasses = nil
	deck := fullDeck
	if g.KingdomWar != nil {
		deck = kingdomWarDeck
	}
	for _, entry := range deck {
		if g.ThreeVThree != nil && entry.kind == "lightning" {
			continue
		}
		g.Deck = append(g.Deck, card{ID: len(g.Deck) + 1, Kind: entry.kind, Suit: entry.suit, Rank: entry.rank})
	}
	rand.Shuffle(len(g.Deck), func(i, j int) { g.Deck[i], g.Deck[j] = g.Deck[j], g.Deck[i] })
	for i := range g.seatCount() {
		count := 4
		if g.Hulao != nil && i == g.Hulao.bossSeat() {
			count = 7
		}
		g.draw(i, count)
	}
	g.Phase = playing
	g.packGameStart()
	for _, seat := range g.livingTargets(func(i int) bool { return g.hasSkill(i, "zongzuo") }) {
		count := g.kingdomCount()
		g.Players[seat].MaxHP += count
		g.heal(seat, count)
		g.announceSkill(seat, "zongzuo")
	}
	if g.KingdomWar != nil {
		g.record("八人国战开始，所有角色双将暗置")
	} else if g.Hulao != nil {
		g.record("联军抵达虎牢关，守关阶段开始")
	} else if g.ThreeVThree != nil {
		g.record("六席对战开始")
	} else if g.TwoVTwo {
		g.record("四方入席，对战开始")
	} else {
		g.record("双方已选定武将，对战开始")
	}
	g.startTurn(0)
}

// normalizeRoom 把旧版存档迁移到当前规则；旧牌局无法兼容时回到等待或选将。
func normalizeRoom(g *room) {
	defer g.assignLobbyAvatars()
	for i := range g.Exiled {
		g.Exiled[i].Card = g.Exiled[i].Card.physical()
	}
	if g.Version == roomVersion {
		if g.KingdomWar != nil && g.Phase == playing {
			for i := range g.seatCount() {
				if p := &g.Players[i]; p.ID != 0 && (p.Role == "" || p.SubRole == "") {
					g.returnToLobby("国战存档缺少双将，已返回房间重新开始")
					return
				}
			}
		}
		if spec := g.Prompt; spec != nil && spec.Amount == 0 && (spec.Key == "yongsi" || spec.Key == "hand-discard") {
			spec.Amount = spec.MaxCards
			if !g.isComputer(spec.Seat) {
				spec.MinCards = 1
			}
		}
		// 旧存档的国色和断粮只保存了实体牌，花色可区分当时使用的锦囊。
		for i := range g.seatCount() {
			g.Players[i].migrateHuashenSkills()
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
		if g.Pending && g.PendingKind == promptKind && g.Prompt != nil {
			if updated := g.refreshHuashenPrompt(g.Prompt); updated != g.Prompt {
				g.Prompt, g.PendingDeclared = updated, updated.Key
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
			if spec.Kind == "skill-prompt" {
				if spec.SkillPrompt != nil && spec.SkillPrompt.Seat >= 0 && spec.SkillPrompt.Seat < g.seatCount() {
					queue = append(queue, spec)
				}
				continue
			}
			if spec.Kind == finishTrickStep || spec.Target >= 0 && spec.Target < g.seatCount() &&
				(g.alive(spec.Target) || spec.Kind == afterDamageStep || spec.Kind == afterRetaliationStep || spec.Kind == "finish-death" ||
					spec.Kind == "fencheng-next" || spec.Kind == "fuzhu-next") {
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
		if g.Pending && (g.PendingTarget < 0 || g.PendingTarget >= g.seatCount() ||
			!g.alive(g.PendingTarget) && !(g.PendingKind == promptKind && g.Prompt != nil && g.Prompt.AllowDead)) {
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
	hulao, three := g.Hulao != nil, g.ThreeVThree != nil
	kingdom := g.KingdomWar != nil
	// 单人房间和席位齐全的好友对战直接重新掷骰分座、选将，其余模式回到等待房间由房主重新开始。
	phase, note := waiting, "房间已按新版座位规则重置，请房主重新开始"
	if solo || !team && !hulao && !three && !kingdom && occupied == g.seatCount() {
		phase, note = choosing, "牌局已按新版座位规则重置，请重新选择武将"
	}
	*g = room{Version: roomVersion, Code: g.Code, Revision: g.Revision, Phase: phase, Solo: solo, TwoVTwo: team, Hulao: g.Hulao, OwnerID: g.OwnerID, DisabledHeroes: g.DisabledHeroes, DebugEnabled: g.DebugEnabled,
		Players: players, Log: []string{note}}
	if hulao {
		g.resetHulaoLobby()
		return
	}
	if three {
		g.ThreeVThree = &threeVThree{}
	}
	if kingdom {
		g.KingdomWar = &kingdomWar{}
	}
	if phase == choosing {
		g.seatMembers()
		g.dealChoices()
	}
}

// maybeStartGame 所有席位锁定武将后开战。所有模式都由一号位先出。
func (g *room) maybeStartGame() {
	if g.Phase != choosing {
		return
	}
	if g.maybeStartThreeVThree() {
		return
	}
	for i := range g.seatCount() {
		if g.Players[i].ID == 0 || g.Players[i].Role == "" {
			return
		}
	}
	if g.Hulao != nil {
		g.Hulao.Stage = 1
		if g.Hulao.legacyTurns() {
			g.Hulao.NextAlly = 1
		}
	}
	g.startGame()
}

func (g *room) availableHeroes() []string {
	pool := make([]string, 0, len(roles))
	for _, role := range roles {
		if roleRulesPending(&role) || g.KingdomWar != nil && role.Pack != "kingdom" || g.KingdomWar == nil && role.Pack == "kingdom" ||
			slices.Contains(g.DisabledHeroes, role.ID) || g.Hulao != nil && draftHeroKey(role.ID) == hulaoBossRole {
			continue
		}
		pool = append(pool, role.ID)
	}
	return pool
}

func draftHeroKey(id string) string {
	if base, ok := strings.CutPrefix(id, "jie_"); ok {
		return base
	}
	return strings.TrimPrefix(id, "sp_")
}

// 同一武将的各版本共用一个候选名额，普通版启用时优先作为候选显示。
func (g *room) draftPool() map[string][]string {
	pool := make(map[string][]string, len(roles))
	for _, id := range g.availableHeroes() {
		key := draftHeroKey(id)
		if id == key {
			pool[key] = slices.Insert(pool[key], 0, id)
		} else {
			pool[key] = append(pool[key], id)
		}
	}
	return pool
}

func (g *room) dealChoices() {
	g.Choices = [seatLimit][]string{}
	if g.KingdomWar != nil {
		for range 64 {
			g.fillKingdomWarChoices()
			valid := true
			for seat := range g.seatCount() {
				if len(g.Choices[seat]) != kingdomWarChoices || !kingdomWarHasPair(g.Choices[seat]) {
					valid = false
					break
				}
			}
			if valid {
				return
			}
			g.Choices = [seatLimit][]string{}
		}
		return
	}
	g.fillChoices()
}

// 只为未锁定席位分发候选，优先保留已发放且仍启用的武将。
func (g *room) fillChoices() {
	if g.KingdomWar != nil {
		g.fillKingdomWarChoices()
		return
	}
	available := g.draftPool()
	var seats []int
	for i := range g.seatCount() {
		p := &g.Players[i]
		if p.Role != "" {
			delete(available, draftHeroKey(p.Role))
		} else if p.ID != 0 {
			seats = append(seats, i)
		}
	}
	if len(seats) == 0 {
		return
	}
	perSeat := maxHeroChoices
	if g.KingdomWar != nil {
		perSeat = kingdomWarChoices
	}
	total := min(len(available), perSeat*len(seats))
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
			key := draftHeroKey(id)
			versions := available[key]
			if len(versions) == 0 {
				continue
			}
			if !slices.Contains(versions, id) {
				id = versions[0]
			}
			kept = append(kept, id)
			delete(available, key)
		}
		g.Choices[seat] = kept
	}
	pool := make([]string, 0, len(available))
	for _, versions := range available {
		pool = append(pool, versions[0])
	}
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	for _, seat := range seats {
		count := counts[seat] - len(g.Choices[seat])
		g.Choices[seat] = append(g.Choices[seat], pool[:count]...)
		pool = pool[count:]
	}
}

func (g *room) choiceVariants(seat int) map[string][]string {
	if g.KingdomWar != nil {
		return nil
	}
	if g.Phase != choosing || g.Players[seat].Role != "" || len(g.Choices[seat]) == 0 {
		return nil
	}
	// 已发放的旧候选可能包含独立分发的界版或 SP 版，仍由原席位选择。
	reserved := make(map[string]bool)
	for i := range g.seatCount() {
		if id := g.Players[i].Role; id != "" {
			reserved[id] = true
			continue
		}
		for _, id := range g.Choices[i] {
			reserved[id] = true
		}
	}
	pool := g.draftPool()
	variants := make(map[string][]string)
	for _, id := range g.Choices[seat] {
		versions := pool[draftHeroKey(id)]
		if !slices.Contains(versions, id) {
			continue
		}
		for _, option := range versions {
			if !reserved[option] {
				variants[id] = append(variants[id], option)
			}
		}
	}
	return variants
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
	if g.Phase != waiting || action.Target < 0 || action.Target >= g.seatCount() {
		return conflict("只能在等待时为有效的空席添加电脑")
	}
	all := action.Choice == "fill" || action.Target == 0 && action.Choice != "seat"
	first := 0
	if g.TwoVTwo && all && action.Choice != "fill" {
		// 旧客户端的默认补位只添加冷方电脑。
		first = g.teamSize()
	}
	added := false
	for i := first; i < g.seatCount(); i++ {
		if g.Players[i].ID != 0 || !all && action.Target != i {
			continue
		}
		name := computerName
		if g.ThreeVThree != nil || g.Hulao != nil || g.KingdomWar != nil {
			name = fmt.Sprintf("电脑%d号", i+1)
			for n := 1; slices.ContainsFunc(g.Players[:], func(p player) bool { return p.ID == computerID && p.Name == name }); n++ {
				name = fmt.Sprintf("电脑%d号", n)
			}
		} else if g.TwoVTwo && g.teamIndex(i) == 0 {
			name = "电脑队友"
		}
		g.Players[i] = player{ID: computerID, Name: name}
		added = true
	}
	if !added {
		return conflict("没有可补位的空席")
	}
	if g.seatCount() == 2 {
		g.Solo = true
	}
	g.record("电脑已入席")
	return nil
}

func (g *room) removeComputer(seat int, action move) error {
	conflict := func(message string) error { return requestError{http.StatusConflict, message} }
	if g.Players[seat].ID != g.ownerID() {
		return conflict("只有房主可以移除电脑")
	}
	if (g.Phase != waiting && g.Phase != choosing) || action.Target < 0 || action.Target >= g.seatCount() || g.TwoVTwo && g.humanLocked() {
		return conflict("只能在开局前移除电脑")
	}
	removed := false
	all := action.Target == 0 && action.Choice != "seat"
	for i := range g.seatCount() {
		if g.Hulao != nil && i == g.Hulao.bossSeat() {
			continue
		}
		if g.isComputer(i) && (all || action.Target == i) {
			g.Players[i] = player{}
			removed = true
		}
	}
	if !removed {
		return conflict("席位上没有可移除的电脑")
	}
	if g.seatCount() == 2 {
		g.Solo = false
	}
	if g.Phase == choosing {
		g.returnToLobby("电脑已离席，请补齐席位")
	} else {
		g.record("电脑已离席")
	}
	return nil
}

func (g *room) apply(seat int, action move) error {
	if g.aiOrigin == nil {
		return g.applyMove(seat, action)
	}
	origin := g.aiOrigin
	err := origin.applyMove(seat, action)
	if err == nil {
		refreshed := origin.aiDecisionRoom(seat)
		refreshed.aiOrigin = origin
		*g = *refreshed
	}
	return err
}

func (g *room) applyMove(seat int, action move) error {
	trace := g.matchTrace
	if trace != nil && g.isComputer(seat) {
		*trace = append(*trace, matchEvent{Seat: &seat, Move: &action})
	}
	err := g.applyAction(seat, action)
	g.matchTrace = trace
	if err == nil {
		if !g.Pending && len(g.PendingQueue) > 0 && g.Phase == playing {
			g.advancePending()
		}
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
				err = g.endTurn(g.Turn, nil)
			}
		}
	}
	if err == nil && g.Phase == playing && !g.Pending && g.ResumeNextTurn {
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
	case moveRoomSeat:
		return g.moveLobbySeat(seat, action)
	case startRoomAction, startThree, "start-team":
		return g.startRoom(seat)
	case "choose":
		if g.Phase != choosing || self.Role != "" {
			return conflict("当前无法更换武将")
		}
		if g.KingdomWar != nil {
			return g.chooseKingdomWarRoles(seat, action.Roles)
		}
		role := roleByID(action.Role)
		if role == nil {
			return conflict("请选择有效武将")
		}
		if slices.Contains(g.DisabledHeroes, role.ID) {
			return conflict("该武将已停用，请重新选择")
		}
		offered := slices.Contains(g.Choices[seat], role.ID)
		if !offered {
			for _, options := range g.choiceVariants(seat) {
				if slices.Contains(options, role.ID) {
					offered = true
					break
				}
			}
		}
		if !offered {
			return requestError{http.StatusBadRequest, "请从本次分发的候选武将中选择"}
		}
		self.Role = role.ID
		self.HP, self.MaxHP = role.HP, role.HP
		g.maybeStartGame()
		return nil
	case "rematch":
		if g.Phase != finished || g.Closed || self.Rematch {
			return conflict("当前无法发起再战")
		}
		self.Rematch = true
		for i := range g.seatCount() {
			if p := &g.Players[i]; p.ID > 0 && !p.Rematch {
				return nil
			}
		}
		g.returnToLobby("已同意再战，等待房主开始")
		return nil
	case "surrender":
		if g.Phase != playing {
			return conflict("当前没有进行中的对战")
		}
		if g.KingdomWar != nil {
			g.record(self.Name + " 认输，揭晓双将并阵亡")
			g.eliminate(-1, seat)
			return nil
		}
		if g.Hulao != nil {
			if self.ID != g.ownerID() {
				return conflict("只有房主可以代表联军认输")
			}
			g.Surrendered = true
			g.record("联军认输")
			g.finish(g.Hulao.bossSeat(), seat)
			return nil
		}
		if !g.alive(seat) {
			return conflict("你已阵亡，只能观战")
		}
		if g.ThreeVThree != nil {
			g.Surrendered = true
			g.record(teamNames[g.teamIndex(seat)] + "认输")
			g.finish(g.victorySeat(seat), seat)
			return nil
		}
		g.clearPending()
		g.Phase, g.Surrendered = finished, true
		g.Winner = g.victorySeat(seat)
		g.record(fmt.Sprintf("%s 认输", self.battleLogName()))
		g.record(fmt.Sprintf("%s 所在的队伍获胜", g.battleLogName(g.Winner)))
		return nil
	}
	if g.Phase != playing {
		return conflict("对战尚未开始或已经结束")
	}
	if !g.alive(seat) && !(g.PendingKind == promptKind && g.Prompt != nil && g.Prompt.AllowDead && g.PendingTarget == seat) {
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
	case "play", "recast":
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
	original := self.Hand[index]
	if action.Action == "recast" {
		if !g.canRecast(seat, original) {
			return requestError{http.StatusConflict, "当前不能重铸这张牌"}
		}
		if len(action.Targets) != 0 || action.Target != 0 {
			return requestError{http.StatusBadRequest, "重铸时不指定目标"}
		}
		self.Hand = slices.Delete(self.Hand, index, index+1)
		g.discardPublic(original)
		g.recordCombat(combatEvent{Type: "discard", Source: seat, Target: seat, Detail: "重铸"}, original)
		g.afterHandLost(seat)
		g.draw(seat, 1)
		return nil
	}
	played := g.effectiveCard(seat, original)
	if !g.canPlay(seat, original) {
		if played.Kind == "analeptic" {
			if reason := g.wineBlockReason(seat); reason != "" {
				return requestError{http.StatusConflict, reason}
			}
		}
		return requestError{http.StatusConflict, "当前不能使用这张牌"}
	}
	return g.playEffectiveCard(seat, action, played, []card{original})
}

// playEffectiveCard 校验声明后的牌及目标，再统一支付实体牌并推进结算。
func (g *room) playEffectiveCard(seat int, action move, played card, payment []card) error {
	self := &g.Players[seat]
	if played.Kind == "analeptic" {
		if reason := g.wineBlockReason(seat); reason != "" && !(played.ConvertedBy == "sp_zhujiu" && reason == "本回合已使用过酒") {
			return requestError{http.StatusConflict, reason}
		}
		// 旧存档的目标调整可能包含其他角色，恢复时仍按酒的固定目标结算。
		if action.adjustedTargets != nil {
			action.adjustedTargets = []int{seat}
		}
	}
	if g.ThreeVThree != nil && action.Direction != "" && action.Direction != "clockwise" && action.Direction != "counterclockwise" {
		return requestError{http.StatusBadRequest, "请选择有效的结算方向"}
	}
	// 结算方向沿用官方规则集的用语：逆时针即行动顺序（座位号递增），不选或选逆时针都按此结算；
	// 选顺时针则从使用者的上家起按座位号递减结算。
	clockwise := action.Direction == "clockwise"
	target := seat
	requested, targets := action.Target, action.Targets
	chooseTargets := g.ThreeVThree != nil || g.Hulao != nil || g.KingdomWar != nil || len(targets) > 0
	if len(targets) > 0 {
		requested = targets[0]
	}
	switch {
	case isSlashKind(played.Kind), played.Kind == "snatch", played.Kind == "dismantlement", played.Kind == "duel",
		played.Kind == "collateral", played.Kind == "indulgence", played.Kind == "supply_shortage",
		played.Kind == "fire_attack", played.Kind == "iron_chain", played.Kind == kwKnownCard, played.Kind == kwBefriendCard:
		resolved, err := g.cardTarget(seat, played, requested)
		if err != nil {
			return err
		}
		if chooseTargets && !g.isComputer(seat) && resolved != requested {
			return requestError{http.StatusBadRequest, "指定的角色不能成为这张牌的目标"}
		}
		target = resolved
	}
	chainTargets := []int{target}
	if played.Kind == "iron_chain" {
		if maxTargets := g.maxChainTargets(seat); len(targets) > maxTargets {
			return requestError{http.StatusBadRequest, fmt.Sprintf("铁索连环至多指定%d名角色", maxTargets)}
		}
		for i, candidate := range targets {
			if resolved, err := g.cardTarget(seat, played, candidate); err != nil || resolved != candidate || slices.Contains(targets[:i], candidate) {
				return requestError{http.StatusBadRequest, "请选择不同且合法的铁索连环目标"}
			}
		}
		if len(targets) > 0 {
			chainTargets = targets
		}
	}
	var extraSlashTargets []int
	if isSlashKind(played.Kind) && len(targets) > 0 {
		if len(targets) > g.maxSlashTargets(seat, played.Kind) {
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
		if len(targets) > g.slashTargetLimit(seat, played.Kind) && !slices.Contains(targets, self.XianzhenTarget-1) {
			return promptError("额外目标须是「陷阵」拼点获胜指定的角色")
		}
		target, extraSlashTargets = targets[0], targets[1:]
	}
	var extraTrickTargets []int
	if len(targets) > 1 && played.Kind != "collateral" && played.Kind != "iron_chain" && isTrickKind(played.Kind) {
		if len(targets) != 2 || (!g.xianzhenAgainst(seat, targets[0]) && !g.xianzhenAgainst(seat, targets[1])) || targets[0] == targets[1] ||
			!g.xianzhenExtraTrick(played.Kind) {
			return promptError("只能用「陷阵」额外指定拼点获胜的目标")
		}
		if resolved, err := g.cardTarget(seat, played, targets[1]); err != nil || resolved != targets[1] {
			return promptError("该角色不能成为这张锦囊的额外目标")
		}
		extraTrickTargets = targets[1:]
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
	actualTargets := []int{target}
	switch played.Kind {
	case "savage_assault", "archery_attack", "god_salvation", "amazing_grace":
		actualTargets = g.areaVictims(seat, played.Kind, g.isBlack(seat, played), clockwise)
	case "iron_chain":
		actualTargets = chainTargets
	case kwAwaitCard:
		actualTargets = g.kingdomWarAwaitTargets(seat, played)
	default:
		actualTargets = append(actualTargets, extraSlashTargets...)
		actualTargets = append(actualTargets, extraTrickTargets...)
	}
	if action.adjustedTargets != nil {
		actualTargets = action.adjustedTargets
		if len(actualTargets) > 0 {
			target = actualTargets[0]
		}
	} else if played.Kind == "archery_attack" && g.hasSkill(seat, "luanji_jie") && len(actualTargets) > 0 {
		g.DeferredPlay = &cardUseChoice{Move: action, Card: played, Payment: payment, Targets: actualTargets}
		g.askPrompt(promptSpec{Key: "luanji_jie-omit", Name: "乱击", Text: "可移除万箭齐发的一个目标",
			Seat: seat, Source: seat, Eligible: slices.Clone(actualTargets), MinTargets: 1, MaxTargets: 1, Skip: true})
		return nil
	} else if played.Kind == "collateral" && self.XianzhenTarget != 0 && !self.QiaoshuoReady {
		other := self.XianzhenTarget - 1
		if other != target {
			if resolved, err := g.cardTarget(seat, played, other); err == nil && resolved == other {
				g.DeferredPlay = &cardUseChoice{Move: action, Card: played, Payment: payment, Targets: actualTargets, Add: []int{other}}
				g.askPrompt(promptSpec{Key: "xianzhen-collateral", Name: "陷阵", Text: "可额外指定拼点目标为持刀者",
					Seat: seat, Source: seat, Aim: other, Skip: true})
				return nil
			}
		}
	} else if self.QiaoshuoReady && (isBasicKind(played.Kind) || isTrickKind(played.Kind)) {
		self.QiaoshuoReady = false
		if g.offerQiaoshuoTargets(seat, action, played, payment, actualTargets) {
			return nil
		}
	}
	if played.ConvertedBy == "jiaozhao" && slices.Contains(actualTargets, seat) {
		switch played.Kind {
		case "god_salvation", "amazing_grace":
			actualTargets = slices.DeleteFunc(slices.Clone(actualTargets), func(i int) bool { return i == seat })
		default:
			return promptError("不能对自己使用矫诏牌")
		}
	}
	if action.adjustedTargets == nil && g.offer2014CardChange(seat, action, played, payment, actualTargets) {
		return nil
	}
	if action.adjustedTargets == nil && g.offerFumianTargets(seat, action, played, payment, actualTargets) {
		return nil
	}
	if !action.preUseChecked && g.offerZuoding(seat, action, played, payment, actualTargets) {
		return nil
	}
	if len(actualTargets) > 1 {
		played.UseFlags |= trickMultipleTargets
	}
	source := seat
	if action.sourceOverride != nil && g.alive(*action.sourceOverride) {
		source = *action.sourceOverride
	}
	beforeHand := len(self.Hand)
	self.Hand = slices.DeleteFunc(self.Hand, func(c card) bool {
		return slices.ContainsFunc(payment, func(p card) bool { return p.ID == c.ID })
	})
	switch played.ConvertedBy {
	case "taoluan", "fuhun_jie", "huoji_jie", "lianhuan_jie", "qinling_jie", "sp_zhujiu", "sp_xixiang", "sp_zhubei", "jiaozhao_jie", "jianying_jie":
		for _, c := range payment {
			g.takeSlot(seat, c)
			g.onCardLost(seat, c)
		}
		if played.ConvertedBy == "taoluan" {
			g.queueTaoluan(seat, played.Kind)
		}
	}
	if played.ConvertedBy == "huomo" {
		for _, c := range payment {
			g.takeSlot(seat, c)
			g.Deck = append(g.Deck, c)
			g.onCardLost(seat, c)
		}
		payment = nil
	}
	if g.hasSkill(seat, "yanyu_jie") && !slices.Contains([]string{"taoluan", "fuhun_jie", "huoji_jie", "lianhuan_jie", "qinling_jie",
		"sp_zhujiu", "sp_xixiang", "sp_zhubei", "jiaozhao_jie", "jianying_jie"}, played.ConvertedBy) {
		for _, c := range payment {
			g.packCardLost(seat, c)
		}
	}
	if played.ConvertedBy != "" {
		g.announceSkill(seat, played.ConvertedBy)
		if played.ConvertedBy == "qice" {
			self.UsedSkills = append(self.UsedSkills, "qice")
		}
	}
	if (played.Kind == "snatch" || played.Kind == "supply_shortage") && slices.ContainsFunc(actualTargets, func(aim int) bool {
		return g.distance(seat, aim) > 1 && !g.xianzhenAgainst(seat, aim)
	}) {
		if g.hasSkill(seat, "qicai_jie") {
			g.announceSkill(seat, "qicai_jie")
		} else if g.hasSkill(seat, "qicai") {
			g.announceSkill(seat, "qicai")
		}
	}
	if isSlashKind(played.Kind) && len(actualTargets) > 1 && g.hasSkill(seat, "sp_shichou") {
		g.announceSkill(seat, "sp_shichou")
	}
	if isTrickKind(played.Kind) && g.hasSkill(source, "sp_zhenlue") {
		g.announceSkill(source, "sp_zhenlue")
	}
	g.noteUsedCard(seat, played)
	switch played.ConvertedBy {
	case "sp_xixiang":
		g.queuePrompt(promptSpec{Key: "sp_xixiang-end", Seat: seat, Source: seat, Aim: target, Automatic: true})
	case "sp_zhubei":
		g.queuePrompt(promptSpec{Key: "sp_zhubei-end", Seat: target, Source: target, Aim: seat, Pool: payment, Automatic: true})
	}
	if slices.ContainsFunc(actualTargets, func(i int) bool { return i != seat }) {
		self.mark("used-on-other", 1)
	}
	event := combatEvent{Source: source, Target: target, Card: played.Kind, Suit: g.effectiveSuit(seat, played), Rank: played.rank(), Skill: played.ConvertedBy}
	if event.Skill == "" && played.OriginalKind == "analeptic" && isSlashKind(played.Kind) {
		if g.hasSkill(seat, "jinjiu_jie") {
			event.Skill = "jinjiu_jie"
		} else if g.hasSkill(seat, "jinjiu") {
			event.Skill = "jinjiu"
		}
	}
	switch {
	case played.Kind == "savage_assault" || played.Kind == "archery_attack" || played.Kind == "god_salvation" || played.Kind == "amazing_grace" || played.Kind == kwAwaitCard:
		event.Type = "area"
		event.Targets = actualTargets
	case isSlashKind(played.Kind):
		if len(actualTargets) > 1 {
			event.Targets = actualTargets
		}
	case played.Kind == "iron_chain":
		event.Targets = actualTargets
	case played.Kind == "collateral":
		if played.CollateralTo == nil {
			played.CollateralTo = &[seatLimit]int{}
		}
		played.CollateralTo[target] = g.CollateralVictim + 1
		for _, holder := range actualTargets {
			if victim := played.CollateralTo[holder] - 1; victim >= 0 {
				event.Targets = append(event.Targets, holder, victim)
			}
		}
	default:
		if len(actualTargets) > 1 {
			event.Targets = actualTargets
		}
	}
	hiddenPayment := played.UseFlags&guhuoJieHidden != 0
	if hiddenPayment {
		g.recordCombat(event)
	} else {
		g.recordCombat(event, payment...)
	}
	if g.effectiveSuit(seat, played) == spade {
		for _, owner := range g.livingTargets(func(i int) bool {
			return (i == seat || slices.Contains(actualTargets, i)) && g.hasSkill(i, "bizhuan") && len(g.Players[i].Shu) < 4
		}) {
			g.queuePrompt(promptSpec{Key: "bizhuan", Name: "辟撰", Text: "是否将牌堆顶一张牌置为书", Seat: owner, Source: owner, Skip: true})
		}
	}
	g.afterHandLost(seat, beforeHand-len(self.Hand))
	discardPayment := func() {
		if hiddenPayment {
			g.putInDiscard(payment...)
		} else {
			g.discardPublic(payment...)
		}
	}
	switch {
	case isSlashKind(played.Kind):
		discardPayment()
		if !g.slashFree(seat, played) {
			self.SlashUsed++
		}
		self.SlashPlayed = true
		g.startAttack(source, actualTargets[0], &played, actualTargets[1:]...)
	case played.Kind == "peach":
		discardPayment()
		for _, receiver := range actualTargets {
			g.heal(receiver, 1)
		}
	case played.Kind == "analeptic":
		discardPayment()
		self.Drunk = true
		g.record(g.battleLogName(seat) + " 使用了酒，本回合下一张杀伤害 +1")
		g.offerSPJinglei()
	case played.Kind == "iron_chain":
		g.onTrickUsed(source, played.Kind)
		discardPayment()
		g.LastDamageCard = &played
		g.startAreaTrick(source, "iron_chain", actualTargets)
	default:
		if isEquipKind(played.Kind) {
			g.equipCard(seat, played)
		} else if isDelayedKind(played.Kind) {
			g.placeDelayed(target, played, played.Kind)
		} else if isTrickKind(played.Kind) {
			g.onTrickUsed(source, played.Kind)
			g.LastDamageCard = &played
			if played.Kind == "ex_nihilo" || played.Kind == "amazing_grace" || kingdomWarHoldsTrickPayment(played.Kind) {
				// 摸牌、亮牌或观看期间，正在结算的锦囊实体牌不能参与重洗。
				g.PendingQueue = append([]pendingState{{Kind: finishTrickStep, PlayedCards: payment, HiddenCards: hiddenPayment}}, g.PendingQueue...)
			} else {
				discardPayment()
			}
			switch played.Kind {
			case kwAwaitCard:
				g.startKingdomWarAwaiting(source, event.Targets)
			case "savage_assault", "archery_attack", "god_salvation":
				g.startAreaTrick(source, played.Kind, event.Targets)
			case "amazing_grace":
				g.startAmazingGrace(source, event.Targets)
			case "ex_nihilo":
				other := self.XianzhenTarget - 1
				if len(actualTargets) > 1 {
					g.startAreaTrick(source, played.Kind, actualTargets)
				} else if g.alive(other) && g.xianzhenAgainst(seat, other) && !(g.isBlack(seat, played) && g.hasSkill(other, "weimu")) {
					g.askPrompt(promptSpec{Key: "xianzhen-nihilo", Name: "陷阵", Seat: seat, Source: seat, Aim: other, Skip: true,
						Text: fmt.Sprintf("是否令 %s 也成为【无中生有】的目标", g.Players[other].Name)})
				} else {
					g.startTrick(source, target, played.Kind)
				}
			default:
				if len(actualTargets) > 1 {
					g.startAreaTrick(source, played.Kind, actualTargets)
				} else {
					g.startTrick(source, target, played.Kind)
				}
			}
		}
	}
	return nil
}

func (g *room) maxSlashTargets(seat int, kind string) int {
	limit := g.slashTargetLimit(seat, kind)
	if target := g.Players[seat].XianzhenTarget - 1; g.alive(target) && g.xianzhenAgainst(seat, target) && limit == 1 {
		limit++
	}
	return limit
}

func (g *room) slashTargetLimit(seat int, kind string) int {
	p := &g.Players[seat]
	limit := 1
	if p.TianyiWon {
		limit++
	}
	if p.Weapon != nil && p.Weapon.Kind == "halberd" && len(p.Hand) == 1 {
		limit += 2
	}
	if kind == "fire_slash" && g.hasSkill(seat, "lihuo") {
		limit++
	}
	return limit + g.packSlashTargets(seat, kind)
}

// cardTarget 校验出牌目标并处理不合法目标。
func (g *room) cardTarget(seat int, played card, requested int) (int, error) {
	blackTrick := (isTrickKind(played.Kind) || isDelayedKind(played.Kind)) && g.isBlack(seat, played)
	others := func(pred func(other int) bool) []int {
		valid := make([]int, 0, 3)
		for i := range g.seatCount() {
			if i == seat || !g.alive(i) || g.Players[seat].SelfOnlyTurn == g.TurnNumber+1 ||
				(g.Players[i].Counters["juexiang-shield"] > 0 && g.isClub(seat, played)) || (blackTrick && g.hasSkill(i, "weimu")) || !pred(i) || g.packTargetBlocked(seat, played, i) {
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
	switch {
	case isSlashKind(played.Kind):
		p := &g.Players[seat]
		ignoreRange := g.Turn == seat && p.TianyiWon || p.Zhaxiang && g.hasSkill(seat, "zhaxiang") && g.isRed(seat, played) ||
			(g.hasSkill(seat, "wusheng") && g.effectiveSuit(seat, played) == diamond) || p.SlashNoDistance || g.packCardNoRange(seat, played)
		return resolve(others(func(other int) bool {
			xianzhen := g.xianzhenAgainst(seat, other)
			if g.Turn == seat && !g.Pending && !g.canStrike(seat, played) && !xianzhen {
				return false
			}
			if inRange, ruled := g.packSlashRange(seat, played, other); !ignoreRange && !xianzhen && (!ruled && g.distance(seat, other) > g.attackRange(seat) || ruled && !inRange) {
				return false
			}
			if g.hasSkill(other, "kongcheng") && len(g.Players[other].Hand) == 0 {
				return false
			}
			return !g.slashProhibited(seat, other)
		}), "攻击范围内没有可选的目标")
	case played.Kind == "duel":
		return resolve(others(func(other int) bool {
			return !(g.hasSkill(other, "kongcheng") && len(g.Players[other].Hand) == 0)
		}), "当前没有可选的目标")
	case played.Kind == "fire_attack":
		return resolve(others(func(other int) bool { return len(g.Players[other].Hand) > 0 }), "当前没有有手牌的目标")
	case played.Kind == "iron_chain":
		valid := make([]int, 0, 3)
		self := &g.Players[seat]
		for i := range g.seatCount() {
			blockedSelf := i == seat && self.Counters["caishi-self"] == g.TurnNumber+1
			blockedOther := i != seat && (self.SelfOnlyTurn == g.TurnNumber+1 ||
				g.Players[i].Counters["juexiang-shield"] > 0 && g.isClub(seat, played))
			if g.alive(i) && !blockedSelf && !blockedOther && !(blackTrick && g.hasSkill(i, "weimu")) && !g.packTargetBlocked(seat, played, i) {
				valid = append(valid, i)
			}
		}
		return resolve(valid, "当前没有可选的目标")
	case played.Kind == "indulgence":
		return resolve(others(func(other int) bool { return g.canIndulge(seat, other) }), "当前没有可选的目标")
	case played.Kind == "supply_shortage":
		return resolve(others(func(other int) bool { return g.canSupplyShortage(seat, other) }), "当前没有可选的目标")
	case played.Kind == "snatch":
		return resolve(others(func(other int) bool { return g.canSnatch(seat, other) }), "当前没有可选的目标")
	case played.Kind == "dismantlement":
		return resolve(others(func(other int) bool { return g.canDismantle(seat, other) }), "当前没有可选的目标")
	case played.Kind == "collateral":
		return resolve(others(func(other int) bool {
			return g.Players[other].Weapon != nil && !g.hasSkill(other, "qianxun") && len(g.collateralVictims(other)) > 0
		}), "没有装备武器且有合法被杀目标的角色")
	case played.Kind == kwKnownCard:
		return resolve(others(func(other int) bool { return true }), "当前没有可选的知己知彼目标")
	case played.Kind == kwBefriendCard:
		return resolve(others(func(other int) bool {
			return g.Players[seat].Faction != "" && g.Players[other].Faction != "" && !g.sameTeam(seat, other)
		}), "远交近攻需要你与目标均已确定势力，且双方势力不同")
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
	if !g.hasSkill(seat, "qicai") && !g.xianzhenAgainst(seat, target) && !g.packCardNoRange(seat, card{Kind: "snatch"}) && g.distance(seat, target) > 1 {
		return false
	}
	return true
}

func (g *room) canDismantle(seat, target int) bool {
	if g.hasSkill(target, "qianxun") {
		return false
	}
	p := &g.Players[target]
	count := g.areaCardCount(target)
	if p.Armor != nil && g.discardProtected(seat, target, *p.Armor) {
		count--
	}
	return count > 0
}

func (g *room) canIndulge(seat, target int) bool {
	return !g.hasSkill(target, "qianxun") && !g.Players[target].hasDelayed("indulgence")
}

func (g *room) canSupplyShortage(seat, target int) bool {
	if g.hasSkill(target, "qianxun") || g.hasSkill(target, "weimu") || g.Players[target].hasDelayed("supply_shortage") {
		return false
	}
	if !g.hasSkill(seat, "qicai") && !g.xianzhenAgainst(seat, target) && !(g.hasSkill(seat, "duanliang") && len(g.Players[target].Hand) >= len(g.Players[seat].Hand)) && !g.packCardNoRange(seat, card{Kind: "supply_shortage"}) &&
		g.distance(seat, target) > 1 {
		return false
	}
	return true
}

func (g *room) wineBlockReason(seat int) string {
	p := &g.Players[seat]
	if p.Counters["caishi-self"] == g.TurnNumber+1 {
		return "才识回复体力后，本回合不能对自己使用牌"
	}
	if reason := g.packWineBlocked(seat); reason != "" {
		return reason
	}
	if p.Drunk || p.Counters["used:analeptic"] == g.TurnNumber+1 && !g.packWineUnlimited(seat) {
		return "本回合已使用过酒"
	}
	return ""
}

func (g *room) playableAs(seat int, c card) string {
	c = g.effectiveCard(seat, c)
	p := &g.Players[seat]
	if p.Counters[fmt.Sprintf("funan:%d", c.ID)] == g.TurnNumber+1 {
		return ""
	}
	if p.Counters["caishi-self"] == g.TurnNumber+1 &&
		(!g.Pending && (c.Kind == "peach" || c.Kind == "ex_nihilo" || c.Kind == "lightning" || isEquipKind(c.Kind)) ||
			g.PendingKind == "dying" && g.PendingAim == seat) {
		return ""
	}
	if p.Counters["jiyu:"+g.effectiveSuit(seat, c)] == g.TurnNumber+1 &&
		(!g.Pending || g.PendingKind != "duel" && g.PendingKind != "savage") {
		return ""
	}
	if g.Turn == seat && p.SidiColor != "" && p.SidiColor == g.colorOf(seat, c) {
		return ""
	}
	if g.Turn == seat && g.Players[seat].QiaoshuoLost && (isTrickKind(c.Kind) || isDelayedKind(c.Kind)) {
		return ""
	}
	if g.Players[seat].SelfOnlyTurn == g.TurnNumber+1 && (c.Kind == "savage_assault" || c.Kind == "archery_attack") {
		return ""
	}
	if g.qianxiBlocked(seat, c) || g.fuhunJieBlocked(seat, c) {
		return ""
	}
	if g.Players[seat].NoSlash && (isSlashKind(c.Kind) ||
		(c.Kind == "jink" && g.hasSkill(seat, "longdan")) ||
		(g.hasSkill(seat, "wusheng") && g.isRed(seat, c))) {
		return ""
	}
	if g.Pending && g.PendingKind == "yijue" {
		return c.Kind
	}
	if g.Players[seat].YijueTurn == g.TurnNumber+1 {
		return ""
	}
	if kind := g.packPlayableAs(false, seat, c); kind != "" {
		return kind
	}
	if !g.Pending {
		switch {
		case isSlashKind(c.Kind):
			if g.canStrike(seat, c) || g.canUseXianzhenSlash(seat) {
				return c.Kind
			}
		case c.Kind == "analeptic":
			if g.wineBlockReason(seat) == "" {
				return "analeptic"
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
			c.Kind == "god_salvation", c.Kind == "amazing_grace", c.Kind == "fire_attack", c.Kind == "iron_chain",
			c.Kind == kwAwaitCard, c.Kind == kwKnownCard, c.Kind == kwBefriendCard:
			return c.Kind
		}
		return ""
	}
	switch g.PendingKind {
	case "strike", "archery":
		if c.Kind == "jink" {
			return "jink"
		}
		if g.hasSkill(seat, "longdan") && isSlashKind(c.Kind) {
			return "jink"
		}
		if g.hasSkill(seat, "qingguo") && g.isBlack(seat, c) {
			return "jink"
		}
	case "savage", "duel", "luanwu", "tiaoxin", "collateral", "blade":
		if g.Players[seat].XianzhenLost && g.Turn == seat && g.PendingKind != "savage" && g.PendingKind != "duel" {
			return ""
		}
		if g.PendingKind == "luanwu" && len(g.chaosTargets(seat)) == 0 {
			return ""
		}
		if isSlashKind(c.Kind) || c.Kind == "strike" {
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
		if g.hasSkill(seat, "jiewei") {
			if slot := p.slot(c.Kind); slot != nil && *slot != nil && (*slot).ID == c.ID {
				return "nullification"
			}
		}
	case "dying":
		if c.Kind == "peach" && (g.KingdomWar == nil || !g.KingdomWar.Battlefield) || c.Kind == "analeptic" && g.PendingAim == seat {
			return c.Kind
		}
		if g.hasSkill(seat, "jijiu") && g.Turn != seat && g.isRed(seat, c) {
			return "peach"
		}
	case "double_sword":
		return "discard"
	}
	return g.packPlayableAs(true, seat, c)
}

func (g *room) canRespondWithEquipment(seat int, c card) bool {
	switch g.PendingKind {
	case "dying":
		return g.playableAs(seat, c) == "peach"
	case "savage", "duel", "luanwu", "tiaoxin", "collateral":
		return g.playableAs(seat, c) == "slash"
	case "blade":
		return c.Kind != "blade" && g.playableAs(seat, c) == "slash"
	case "nullify":
		return (g.hasSkill(seat, "jiewei") || g.hasSkill(seat, "kanpo_jie")) && g.playableAs(seat, c) == "nullification"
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
	c = g.effectiveCard(seat, c)
	switch c.Kind {
	case "slash", "fire_slash", "thunder_slash", "duel", "indulgence", "supply_shortage",
		"snatch", "dismantlement", "collateral", "fire_attack", "iron_chain", kwKnownCard, kwBefriendCard:
		_, err := g.cardTarget(seat, c, -1)
		return err == nil
	case kwAwaitCard:
		return len(g.kingdomWarAwaitTargets(seat, c)) > 0
	case "lightning":
		return !p.hasDelayed("lightning") && !(g.hasSkill(seat, "weimu") && g.isBlack(seat, c))
	}
	return true
}

func (g *room) canRecast(seat int, c card) bool {
	recastable := c.Kind == "iron_chain" || c.Kind == kwKnownCard && g.KingdomWar != nil
	return recastable && g.Phase == playing && g.Turn == seat && g.alive(seat) &&
		!g.Pending && !g.AwaitingDraw && !g.Players[seat].SkipPlay
}

func (g *room) canStrike(seat int, cards ...card) bool {
	p := &g.Players[seat]
	if p.NoStrike || p.NoSlash || g.Turn == seat && p.XianzhenLost {
		return false
	}
	if g.hasSkill(seat, "paoxiao") || g.hasSkill(seat, "paoxiao_jie") || (p.Weapon != nil && p.Weapon.Kind == "crossbow") {
		return true
	}
	if g.packUnlimitedSlash(seat) {
		return true
	}
	if len(cards) > 0 && g.slashFree(seat, cards[0]) {
		return true
	}
	return p.SlashUsed < 1+p.ExtraSlash
}

func (g *room) slashFree(seat int, c card) bool {
	if c.ConvertedBy == "sp_xixiang" || c.ConvertedBy == "sp_zhubei" {
		return true
	}
	if c.ConvertedBy == "sp_moshi" && g.TablePhase == "end" || packTurnMark(g, seat, "gongqi-jie:"+g.effectiveSuit(seat, c)) {
		return true
	}
	if g.hasSkill(seat, "sp_nuzhan") && c.ConvertedBy != "" {
		if c.Material != nil && len(*c.Material) == 1 {
			return cardType((*c.Material)[0].Kind) == "trick"
		}
		return cardType(c.OriginalKind) == "trick"
	}
	return false
}

func (g *room) handLimitFor(seat int) int {
	p := &g.Players[seat]
	fishBonus := 0
	if p.Counters["kw-fish-hand-limit"] == g.TurnNumber+1 {
		fishBonus = 2
	}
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
	if g.hasSkill(seat, "zongshi") {
		limit += g.kingdomCount()
	}
	if g.hasSkill(seat, "quanji") {
		limit += len(p.Fields)
	}
	if g.hasSkill(seat, "bizhuan") {
		limit += len(p.Shu)
	}
	limit += g.packHandLimit(seat)
	if g.Turn == seat {
		if p.Counters["jigong"] == g.TurnNumber+1 {
			return max(0, p.Counters["phase-damage"]+fishBonus)
		}
		limit += p.Counters["mingjian-current"]
		limit -= p.Counters["jishe"] + p.Counters["zhongjian-limit"]
		limit += p.Counters["caishi-limit"]
		limit += g.QingjianBonus
		if g.hasSkill(seat, "jingce") {
			limit += len(p.JingceSuits)
		}
		for _, c := range p.Hand {
			if g.discardExempt(seat, c.ID) {
				limit++
			}
		}
	}
	return max(0, limit+fishBonus)
}

func (g *room) discardExempt(seat, cardID int) bool {
	p := &g.Players[seat]
	if g.Turn != seat {
		return false
	}
	if slices.Contains(p.LuoshenCards, cardID) || g.hasSkill(seat, "fulin") && slices.Contains(p.GainedThisTurn, cardID) {
		return true
	}
	if p.JiangchiTurn == g.TurnNumber && p.NoSlash || p.XianzhenLost {
		for _, c := range p.Hand {
			if c.ID == cardID && isSlashKind(g.effectiveCard(seat, c).Kind) {
				return true
			}
		}
	}
	return g.packDiscardExempt(seat, cardID)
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
		for i := range g.seatCount() {
			if g.Players[i].ID == computerID && g.Players[i].Role == "" {
				return i
			}
		}
	case playing:
		if g.Pending {
			t := g.PendingTarget
			if !g.alive(t) && !(g.PendingKind == promptKind && g.Prompt != nil && g.Prompt.AllowDead) {
				return -1
			}
			if g.isComputer(t) {
				return t
			}
			return -1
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

type heroPileView struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Cards []pileCardView `json:"cards"`
}

type incarnationView struct {
	Role   string      `json:"role"`
	Skills []skillInfo `json:"skills,omitempty"`
	Choice string      `json:"choice,omitempty"`
}

type areaPickView struct {
	HandCount int            `json:"handCount"`
	Hand      []pileCardView `json:"hand,omitempty"`
	Equipment []pileCardView `json:"equipment,omitempty"`
	Delayed   []pileCardView `json:"delayed,omitempty"`
}

type playerView struct {
	Name             string         `json:"name"`
	Role             string         `json:"role,omitempty"`
	SubRole          string         `json:"subRole,omitempty"`
	MainRevealed     bool           `json:"mainRevealed,omitempty"`
	SubRevealed      bool           `json:"subRevealed,omitempty"`
	PrelightSkills   []string       `json:"prelightSkills,omitempty"`
	Faction          string         `json:"faction,omitempty"`
	Ambitious        bool           `json:"ambitious,omitempty"`
	Pioneer          bool           `json:"pioneer,omitempty"`
	Pearl            bool           `json:"pearl,omitempty"`
	YinYangFish      bool           `json:"yinYangFish,omitempty"`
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
	ShuCards         []pileCardView `json:"shuCards,omitempty"`
	Delayed          []string       `json:"delayed,omitempty"`
	FaceDown         bool           `json:"faceDown"`
	Broken           bool           `json:"broken"`
	Drunk            bool           `json:"drunk"`
	IncarnationSkill string         `json:"incarnationSkill,omitempty"`
	Rematch          bool           `json:"rematch"`
	Dead             bool           `json:"dead,omitempty"`

	Incarnations []incarnationView `json:"incarnations,omitempty"`
	Skills       []skillInfo       `json:"skills"`
}

type seatView struct {
	Seat              int            `json:"seat"`
	Name              string         `json:"name"`
	Role              string         `json:"role,omitempty"`
	SubRole           string         `json:"subRole,omitempty"`
	MainRevealed      bool           `json:"mainRevealed,omitempty"`
	SubRevealed       bool           `json:"subRevealed,omitempty"`
	Faction           string         `json:"faction,omitempty"`
	Ambitious         bool           `json:"ambitious,omitempty"`
	Pioneer           bool           `json:"pioneer,omitempty"`
	Pearl             bool           `json:"pearl,omitempty"`
	YinYangFish       bool           `json:"yinYangFish,omitempty"`
	Skin              string         `json:"skin,omitempty"`
	LobbyAvatar       int            `json:"lobbyAvatar,omitempty"`
	Ready             bool           `json:"ready"`
	HP                int            `json:"hp"`
	MaxHP             int            `json:"maxHp"`
	Shield            int            `json:"shield,omitempty"`
	IncarnationRole   string         `json:"incarnationRole,omitempty"`
	Skills            []skillInfo    `json:"skills"`
	HandCount         int            `json:"handCount"`
	Gear              []string       `json:"gear,omitempty"`
	GearCards         []pileCardView `json:"gearCards,omitempty"`
	Fields            int            `json:"fields,omitempty"`
	FieldCards        []pileCardView `json:"fieldCards,omitempty"`
	Zaoxian           string         `json:"zaoxian,omitempty"`
	Buqu              int            `json:"buqu,omitempty"`
	BuquCards         []pileCardView `json:"buquCards,omitempty"`
	ShuCards          []pileCardView `json:"shuCards,omitempty"`
	Piles             []heroPileView `json:"piles,omitempty"`
	IncarnationCount  int            `json:"incarnationCount,omitempty"`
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
	Distance          int            `json:"distance,omitempty"`
	CollateralTargets []int          `json:"collateralTargets,omitempty"`
}

type handView struct {
	card
	DiscardExempt   bool   `json:"discardExempt,omitempty"`
	Suit            string `json:"suit"`
	Rank            int    `json:"rank"`
	Playable        bool   `json:"playable"`
	CanRecast       bool   `json:"canRecast,omitempty"`
	BlockedReason   string `json:"blockedReason,omitempty"`
	EligibleTargets []int  `json:"eligibleTargets,omitempty"`
	MaxTargets      int    `json:"maxTargets,omitempty"`
	ExtraTarget     *int   `json:"extraTarget,omitempty"`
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
	ExcludedCard    int    `json:"excludedCard,omitempty"`
	AllowedCards    []int  `json:"allowedCards,omitempty"`
	AllowNoTargets  bool   `json:"allowNoTargets,omitempty"`
}

type roomView struct {
	Code        string           `json:"code"`
	Revision    int              `json:"revision"`
	Phase       string           `json:"phase"`
	MatchID     int64            `json:"matchId,omitempty"`
	IsHost      bool             `json:"isHost"`
	Solo        bool             `json:"solo"`
	TwoVTwo     bool             `json:"twoVTwo,omitempty"`
	ThreeVThree *threeVThreeView `json:"threeVThree,omitempty"`
	Hulao       *hulaoView       `json:"hulao,omitempty"`
	KingdomWar  *kingdomWarView  `json:"kingdomWar,omitempty"`
	Seating     *seatingView     `json:"seating,omitempty"`

	Choices        []string            `json:"choices,omitempty"`
	ChoiceVariants map[string][]string `json:"choiceVariants,omitempty"`

	Seats               []seatView     `json:"seats"`
	SeatCount           int            `json:"seatCount"`
	SeatSwap            *lobbySeatSwap `json:"seatSwap,omitempty"`
	You                 playerView     `json:"you"`
	Rival               *playerView    `json:"rival"`
	YourTeam            int            `json:"yourTeam"`
	Hand                []handView     `json:"hand"`
	ResponseEquipment   []int          `json:"responseEquipment,omitempty"`
	TurnNumber          int            `json:"turnNumber"`
	YourTurn            bool           `json:"yourTurn"`
	Pending             bool           `json:"pending"`
	PendingKind         string         `json:"pendingKind,omitempty"`
	PendingDeclared     string         `json:"pendingDeclared,omitempty"`
	PendingName         string         `json:"pendingName,omitempty"`
	PendingTrickBlocked bool           `json:"pendingTrickBlocked,omitempty"`
	CanSkipGroupNullify bool           `json:"canSkipGroupNullify,omitempty"`
	AutoPass            bool           `json:"autoPass,omitempty"`
	PendingDamage       int            `json:"pendingDamage,omitempty"`
	PendingGuards       int            `json:"pendingGuards,omitempty"`
	PendingTargets      []int          `json:"pendingTargets,omitempty"`
	PendingSourceSeat   int            `json:"pendingSourceSeat"`
	PendingTargetSeat   int            `json:"pendingTargetSeat"`
	PendingAimSeat      int            `json:"pendingAimSeat"`
	PromptText          string         `json:"promptText,omitempty"`
	PromptPool          []pileCardView `json:"promptPool,omitempty"`
	PromptName          string         `json:"promptName,omitempty"`
	PromptSkip          bool           `json:"promptSkip,omitempty"`
	ExiledCount         int            `json:"exiledCount,omitempty"`
	Responding          bool           `json:"responding"`
	CanQuestion         bool           `json:"canQuestion"`
	CanDraw             bool           `json:"canDraw"`
	TianyiWon           bool           `json:"tianyiWon,omitempty"`
	Skills              []skillAction  `json:"skills"`
	AreaPick            *areaPickView  `json:"areaPick,omitempty"`
	GracePool           []pileCardView `json:"gracePool,omitempty"`
	RevealedHand        []pileCardView `json:"revealedHand,omitempty"`
	HandLimit           int            `json:"handLimit"`
	YongsiDiscard       bool           `json:"yongsiDiscard,omitempty"`
	SkipPlay            bool           `json:"skipPlay,omitempty"`
	EarlyPlay           bool           `json:"earlyPlay,omitempty"`
	DeckCount           int            `json:"deckCount"`
	DiscardCount        int            `json:"discardCount"`
	LastDiscard         string         `json:"lastDiscard,omitempty"`
	Winner              string         `json:"winner,omitempty"`
	WinnerTeam          *int           `json:"winnerTeam,omitempty"`
	Won                 bool           `json:"won"`
	Surrendered         bool           `json:"surrendered"`
	Closed              bool           `json:"closed"`
	DebugEnabled        bool           `json:"debugEnabled,omitempty"`
	DebugPausedAt       int64          `json:"debugPausedAt,omitempty"`
	DebugCanStep        bool           `json:"debugCanStep,omitempty"`
	DebugEnded          bool           `json:"debugEnded,omitempty"`
	DebugCards          []pileCardView `json:"debugCards,omitempty"`
	Log                 []string       `json:"log"`
	CombatEvents        []combatEvent  `json:"combatEvents,omitempty"`
	ActionDelayMS       int            `json:"actionDelayMs"`
	AIWaitMS            *int64         `json:"aiWaitMs,omitempty"`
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

func (g *room) gongxinHand(seat int) []pileCardView {
	hand := g.Players[seat].Hand
	shown := pileCards(hand)
	for i, c := range hand {
		shown[i].Suit = g.effectiveSuit(seat, c)
	}
	return shown
}

func (g *room) showHeroPiles(seat int, view *seatView) {
	p := &g.Players[seat]
	view.FieldCards, view.BuquCards, view.ShuCards = pileCards(p.Fields), pileCards(p.Buqu), pileCards(p.Shu)
	fieldName := "田／权"
	if role := roleByID(p.Role); role != nil {
		for _, skill := range role.Skills {
			switch skill.ID {
			case "tuntian", "tuntian_jie":
				fieldName = "田"
			case "quanji", "quanji_jie":
				fieldName = "权"
			}
		}
	}
	var exiled, hidden, xuan []card
	for _, entry := range g.Exiled {
		if entry.Owner == seat {
			if entry.Hidden {
				if view.IsYou {
					hidden = append(hidden, entry.Card)
				}
			} else {
				exiled = append(exiled, entry.Card)
			}
		}
	}
	if view.IsYou {
		xuan = p.Xuan
	}
	for _, pile := range []heroPileView{
		{ID: "xuan", Name: "旋", Cards: pileCards(xuan)},
		{ID: "qianxun_jie", Name: "谦逊", Cards: pileCards(hidden)},
		{ID: "ni", Name: "逆", Cards: pileCards(p.Ni)},
		{ID: "shu", Name: "书", Cards: view.ShuCards},
		{ID: "fields", Name: fieldName, Cards: view.FieldCards},
		{ID: "buqu", Name: "不屈", Cards: view.BuquCards},
		{ID: "chun", Name: "醇", Cards: pileCards(p.Chun)},
		{ID: "kuangbi", Name: "匡弼", Cards: pileCards(p.Kuangbi)},
		{ID: "pojun", Name: "破军", Cards: pileCards(exiled)},
	} {
		if len(pile.Cards) > 0 {
			view.Piles = append(view.Piles, pile)
		}
	}
}

func (g *room) canSeeSeatRole(viewer, seat int) bool {
	return viewer == seat || g.Phase == playing || g.Phase == finished ||
		(g.Hulao != nil && seat == g.Hulao.bossSeat()) ||
		(g.Phase == choosing && g.Players[seat].Role != "" && g.sameTeam(viewer, seat))
}

// skinTag 只纳入本席可见的皮肤，以便同步皮肤变化。
func (g *room) skinTag(viewer int) string {
	var tag string
	for i := range g.seatCount() {
		if skin := g.Players[i].Skin; skin != "" && g.canSeeSeatRole(viewer, i) {
			tag += fmt.Sprintf("%d%s", i, skin)
		}
	}
	return tag
}

func (g *room) view(seat int) *roomView {
	public := func(p player, showRole bool) playerView {
		v := playerView{Name: p.Name, Ready: p.Role != "", HandCount: len(p.Hand), Rematch: p.Rematch, Dead: p.Dead}
		if showRole {
			v.Role, v.SubRole, v.HP, v.MaxHP = p.Role, p.SubRole, p.HP, p.MaxHP
			v.MainRevealed, v.SubRevealed = p.MainRevealed, p.SubRevealed
			v.PrelightSkills = slices.Clone(p.PrelightSkills)
			v.Faction, v.Ambitious = p.Faction, p.Ambitious
			v.Pioneer, v.Pearl, v.YinYangFish = p.Pioneer, p.Pearl, p.YinYangFish
			v.Fields, v.Buqu = len(p.Fields), len(p.Buqu)
			v.FieldCards = pileCards(p.Fields)
			v.BuquCards = pileCards(p.Buqu)
			v.ShuCards = pileCards(p.Shu)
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
	nullify := g.Pending && g.PendingKind == "nullify"
	privateWait := nullify && !responding
	v := &roomView{
		Code: g.Code, Revision: g.Revision, Phase: g.Phase, MatchID: g.MatchID, Solo: g.Solo, TwoVTwo: g.TwoVTwo, You: public(self, true),
		IsHost: self.ID == g.ownerID(), SeatCount: g.seatCount(),
		Hand:       make([]handView, 0, len(self.Hand)),
		TurnNumber: g.TurnNumber, YourTurn: yourTurn, Pending: g.Pending, PendingKind: g.PendingKind,
		Responding: responding, CanQuestion: responding && g.PendingKind == "guhuo",
		CanDraw:   yourTurn && g.AwaitingDraw,
		TianyiWon: g.Turn == seat && self.TianyiWon,
		Skills:    []skillAction{}, HandLimit: g.handLimitFor(seat),
		YongsiDiscard: yourTurn && !self.SkipDiscard && g.hasSkill(seat, "yongsi"),
		Choices:       g.Choices[seat], ChoiceVariants: g.choiceVariants(seat),
		GracePool: pileCards(g.GracePool),
		SkipPlay:  g.Phase == playing && g.Turn == seat && self.SkipPlay,
		EarlyPlay: yourTurn && g.DangxianPlay,
		DeckCount: len(g.Deck), DiscardCount: len(g.Discard), Surrendered: g.Surrendered, Closed: g.Closed, Log: g.battleLogFor(seat),
		DebugEnabled: g.DebugEnabled, DebugPausedAt: g.DebugPausedAt, DebugEnded: g.DebugEnded,
		ActionDelayMS: g.actionDelayMS(),
	}
	if privateWait {
		v.PendingKind = ""
		v.PendingSourceSeat, v.PendingTargetSeat, v.PendingAimSeat = -1, -1, -1
	}
	if canAct {
		v.Skills = g.skillActions(seat)
	}
	onTable := g.Phase == playing || g.Phase == finished
	if onTable {
		// 化身名册只发给持有者，桌上其他席位可以看到张数。
		for _, c := range self.IncarnationSkills {
			if choice := c.choice(); choice != "" {
				v.You.Incarnations = append(v.You.Incarnations, incarnationView{Role: c.Role, Skills: []skillInfo{skillCatalog[c.Skill]}, Choice: choice})
			}
		}
		v.You.Skills = g.currentHeroSkills(seat)
		if g.KingdomWar != nil {
			v.You.Skills = g.kingdomWarSelfSkills(seat)
		}
	}
	if v.IsHost && g.DebugEnabled && g.Phase == playing {
		// 仅房主可挑选剩余牌，按牌 ID 排序以免显示真实牌堆顺序。
		v.DebugCards = pileCards(g.Deck)
		slices.SortFunc(v.DebugCards, func(a, b pileCardView) int { return a.ID - b.ID })
		v.DebugCanStep = g.canStepAIResponse()
	}
	if g.canAutoPassResponse() {
		v.AutoPass = responding
		if !nullify {
			wait := int64(0)
			v.AIWaitMS = &wait
		}
	} else if !nullify && g.timedAISeat() >= 0 {
		wait := max(0, g.AINextAt-time.Now().UnixMilli())
		v.AIWaitMS = &wait
	}
	if teamBattle {
		v.YourTeam = g.teamIndex(seat)
	}
	if swap := g.SeatSwap; g.Phase == waiting && swap != nil && (swap.From == seat || swap.To == seat) {
		v.SeatSwap = swap
	}
	if g.ThreeVThree != nil {
		v.ThreeVThree = g.threeVThreeView()
	}
	if g.KingdomWar != nil {
		v.KingdomWar = &kingdomWarView{Battlefield: g.KingdomWar.Battlefield}
	}
	if g.Dice[0] != 0 {
		v.Seating = &seatingView{First: g.First, Dice: g.Dice}
	}
	if m := g.Hulao; m != nil {
		v.Hulao = &hulaoView{Stage: m.Stage, BossSeat: m.bossSeat(), Reshuffles: m.Reshuffles, RallyUsed: m.RallyUsed, SupplyEnded: m.SupplyEnded}
	}
	for i := range g.seatCount() {
		p := &g.Players[i]
		if p.ID == 0 {
			continue
		}
		sv := seatView{Seat: i, Name: p.Name, Ready: p.Role != "", HandCount: len(p.Hand), Dead: p.Dead,
			IsYou: i == seat, IsAlly: i != seat && g.sameTeam(i, seat), Bot: p.ID == computerID, Rematch: p.Rematch,
			Owner:  p.ID != 0 && p.ID == g.ownerID(),
			InTurn: g.Phase == playing && g.Turn == i, Responding: g.Pending && g.PendingTarget == i && !nullify,
		}
		if g.canSeeSeatRole(seat, i) {
			sv.Role, sv.SubRole, sv.HP, sv.MaxHP, sv.Skin = p.Role, p.SubRole, p.HP, p.MaxHP, p.Skin
			sv.MainRevealed, sv.SubRevealed = p.MainRevealed, p.SubRevealed
			sv.Faction, sv.Ambitious = p.Faction, p.Ambitious
			sv.Pioneer, sv.Pearl, sv.YinYangFish = p.Pioneer, p.Pearl, p.YinYangFish
			sv.Shield = p.Shield
			sv.IncarnationRole = p.IncarnationRole
			sv.Fields, sv.Buqu = len(p.Fields), len(p.Buqu)
			g.showHeroPiles(i, &sv)
			if onTable {
				sv.IncarnationCount = len(p.IncarnationSkills)
				if i == seat {
					sv.Skills = v.You.Skills
				} else {
					sv.Skills = g.currentHeroSkills(i)
				}
			}
			if slices.Contains(p.AcquiredSkills, "jixi") {
				sv.Zaoxian = "awakened"
			} else if g.Phase == playing && !p.Dead && sv.Fields >= zaoxianFieldThreshold && g.hasSkill(i, "zaoxian") {
				sv.Zaoxian = "ready"
			}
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
		if g.KingdomWar != nil && seat != i && g.Phase != finished {
			if !p.MainRevealed {
				sv.Role, sv.Skin = "", ""
			}
			if !p.SubRevealed {
				sv.SubRole = ""
			}
		}
		sv.Team = g.teamIndex(i)
		if g.Phase == waiting {
			sv.LobbyAvatar = p.LobbyAvatar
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
		// 旧房间存档可能仍有署名的无懈放弃记录。
		if (event.Type == "pass" || event.Type == "auto-pass") &&
			(event.Against == "nullify" || event.Detail == "放弃使用无懈可击") {
			continue
		}
		if !teamBattle {
			if event.Source >= 0 {
				event.Source ^= seat
			}
			if event.Target >= 0 {
				event.Target ^= seat
			}
			event.Targets = slices.Clone(event.Targets)
			for i := range event.Targets {
				event.Targets[i] ^= seat
			}
		}
		v.CombatEvents = append(v.CombatEvents, event)
	}
	if g.Pending && !privateWait {
		v.PendingDeclared, v.PendingDamage = g.PendingDeclared, g.PendingDamage
		v.PendingSourceSeat, v.PendingTargetSeat, v.PendingAimSeat = g.PendingSource, g.PendingTarget, g.PendingAim
		v.ExiledCount = len(g.Exiled)
		switch g.PendingKind {
		case "nullify":
			v.PendingName = "无懈可击"
			v.PendingTrickBlocked = g.PendingNullCount%2 == 1
			v.CanSkipGroupNullify = v.Responding && isGroupTrick(g.PendingDeclared)
		case "dying":
			v.PendingName = "濒死求桃"
		case promptKind:
			if g.Prompt != nil {
				v.PendingName, v.PromptName, v.PromptText, v.PromptSkip = g.Prompt.Name, g.Prompt.Name, g.Prompt.Text, g.Prompt.Skip
				if v.Responding {
					v.PromptPool = pileCards(g.Prompt.Pool)
				}
			}
		default:
			if g.PendingDeclared != "" {
				v.PendingName = cardByID(g.PendingDeclared).Name
				if skill, ok := skillCatalog[g.PendingDeclared]; ok {
					v.PendingName = skill.Name
				}
			}
		}
		if g.PendingKind == "strike" || g.PendingKind == "archery" {
			v.PendingGuards = g.PendingGuard
		}
		if v.Responding {
			if g.PendingKind == "area-pick" {
				target := &g.Players[g.PendingAim]
				equip, delayed := areaPickPublicZones(g.PendingDeclared)
				v.AreaPick = &areaPickView{
					HandCount: len(target.Hand),
				}
				if g.PendingAim == seat {
					v.AreaPick.Hand, v.AreaPick.HandCount = pileCards(target.Hand), 0
				}
				if equip {
					v.AreaPick.Equipment = pileCards(target.equipment())
				}
				if delayed {
					v.AreaPick.Delayed = pileCards(target.Delayed)
					for i, c := range target.Delayed {
						v.AreaPick.Delayed[i].Kind = c.delayedKind()
					}
				}
			}
			if g.PendingKind == "luanwu" {
				v.PendingTargets = g.chaosTargets(seat)
			}
			if g.PendingKind == "gongxin" {
				v.RevealedHand = g.gongxinHand(g.PendingAim)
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
			CanRecast: canAct && g.canRecast(seat, c), DiscardExempt: g.discardExempt(seat, c.ID)}
		c = g.effectiveCard(seat, c)
		h.Kind = c.Kind
		if !h.Playable && yourTurn && !v.CanDraw && c.Kind == "analeptic" {
			h.BlockedReason = g.wineBlockReason(seat)
		}
		if h.Playable && !g.Pending {
			switch c.Kind {
			case "slash", "fire_slash", "thunder_slash", "snatch", "dismantlement", "duel", "collateral", "indulgence", "supply_shortage", "fire_attack", "iron_chain", kwKnownCard, kwBefriendCard:
				for candidate := range g.seatCount() {
					if target, err := g.cardTarget(seat, c, candidate); err == nil && target == candidate {
						h.EligibleTargets = append(h.EligibleTargets, candidate)
					}
				}
				if isSlashKind(c.Kind) {
					h.MaxTargets = min(g.maxSlashTargets(seat, c.Kind), len(h.EligibleTargets))
				}
				if c.Kind == "iron_chain" {
					h.MaxTargets = min(g.maxChainTargets(seat), len(h.EligibleTargets))
				}
				if g.xianzhenExtraTrick(c.Kind) && len(h.EligibleTargets) >= 2 && slices.Contains(h.EligibleTargets, self.XianzhenTarget-1) &&
					g.xianzhenAgainst(seat, self.XianzhenTarget-1) {
					h.MaxTargets = 2
				}
				if h.MaxTargets > 1 && (g.xianzhenExtraTrick(c.Kind) || isSlashKind(c.Kind) && h.MaxTargets > g.slashTargetLimit(seat, c.Kind)) {
					target := self.XianzhenTarget - 1
					h.ExtraTarget = &target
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
		if g.KingdomWar != nil {
			winner := &g.Players[g.Winner]
			v.Won = g.sameTeam(g.Winner, seat)
			v.Winner = kingdomName(winner.Faction) + "势力"
			if winner.Ambitious {
				v.Winner = "野心家 " + winner.Name
			}
		} else if teamBattle {
			team := g.teamIndex(g.Winner)
			v.WinnerTeam = &team
			v.Won = g.sameTeam(g.Winner, seat)
			if g.ThreeVThree != nil {
				v.Winner = teamNames[team]
			} else if g.Hulao != nil && team == 0 {
				v.Winner = "联军"
			}
		}
	}
	return v
}
