package main

type cardInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	Text string `json:"text"`
}

const (
	typeBasic     = "basic"
	typeTrick     = "trick"
	typeDelayed   = "delayed"
	typeWeapon    = "weapon"
	typeArmor     = "armor"
	typeHorseUp   = "horse+1"
	typeHorseDown = "horse-1"
)

var cards = []cardInfo{
	{ID: "slash", Name: "杀", Type: typeBasic, Text: "出牌阶段，对攻击范围内的一名其他角色使用，对其造成 1 点伤害；每回合限用一次。"},
	{ID: "jink", Name: "闪", Type: typeBasic, Text: "抵消杀或万箭齐发；部分技能可将其他牌当闪使用。"},
	{ID: "peach", Name: "桃", Type: typeBasic, Text: "出牌阶段回复 1 点体力；濒死时可使用桃自救。"},
	{ID: "duel", Name: "决斗", Type: typeTrick, Text: "目标与你轮流打出杀，首先不出杀的一方受到另一方造成的 1 点伤害。"},
	{ID: "ex_nihilo", Name: "无中生有", Type: typeTrick, Text: "摸两张牌。"},
	{ID: "snatch", Name: "顺手牵羊", Type: typeTrick, Text: "获得距离 1 以内一名角色的一张牌。"},
	{ID: "dismantlement", Name: "过河拆桥", Type: typeTrick, Text: "弃置距离 1 以内一名角色的一张牌。"},
	{ID: "collateral", Name: "借刀杀人", Type: typeTrick, Text: "令一名装备武器的角色对其攻击范围内你指定的角色使用一张杀，否则获得其武器。"},
	{ID: "nullification", Name: "无懈可击", Type: typeTrick, Text: "在锦囊牌生效前抵消之。"},
	{ID: "amazing_grace", Name: "五谷丰登", Type: typeTrick, Text: "每名存活角色各摸一张牌。"},
	{ID: "god_salvation", Name: "桃园结义", Type: typeTrick, Text: "所有已受伤的角色各回复 1 点体力。"},
	{ID: "savage_assault", Name: "南蛮入侵", Type: typeTrick, Text: "其他角色须打出一张杀，否则受到 1 点伤害。"},
	{ID: "archery_attack", Name: "万箭齐发", Type: typeTrick, Text: "其他角色须打出一张闪，否则受到 1 点伤害。"},
	{ID: "indulgence", Name: "乐不思蜀", Type: typeDelayed, Text: "判定区。判定阶段判定，若不为红桃则跳过出牌阶段。"},
	{ID: "lightning", Name: "闪电", Type: typeDelayed, Text: "判定区。判定阶段判定，若为黑桃 2–9 则受到 3 点雷电伤害，否则移动到下家的判定区。"},
	{ID: "supply_shortage", Name: "兵粮寸断", Type: typeDelayed, Text: "判定区。判定阶段判定，若不为梅花则跳过摸牌阶段。"},
	{ID: "crossbow", Name: "诸葛连弩", Type: typeWeapon, Text: "攻击范围 1。锁定技，出牌阶段你使用杀无次数限制。"},
	{ID: "double_sword", Name: "雌雄双股剑", Type: typeWeapon, Text: "攻击范围 2。使用杀指定异性目标后，目标弃一张手牌，否则你摸一张牌。"},
	{ID: "qinggang_sword", Name: "青釭剑", Type: typeWeapon, Text: "攻击范围 2。锁定技，你使用杀时无视目标防具。"},
	{ID: "ice_sword", Name: "寒冰剑", Type: typeWeapon, Text: "攻击范围 2。杀造成伤害时，可防止此伤害，改为弃置目标两张牌。"},
	{ID: "blade", Name: "青龙偃月刀", Type: typeWeapon, Text: "攻击范围 3。杀被闪抵消后，可对同一目标再使用一张杀。"},
	{ID: "spear", Name: "丈八蛇矛", Type: typeWeapon, Text: "攻击范围 3。你可以将两张手牌当杀使用或打出。"},
	{ID: "axe", Name: "贯石斧", Type: typeWeapon, Text: "攻击范围 3。杀被闪抵消后，可弃置两张牌使此杀依然造成伤害。"},
	{ID: "halberd", Name: "方天画戟", Type: typeWeapon, Text: "攻击范围 4。使用的杀为你最后的手牌时，可额外指定至多两名目标。"},
	{ID: "kylin_bow", Name: "麒麟弓", Type: typeWeapon, Text: "攻击范围 5。杀造成伤害时，可弃置目标的坐骑牌。"},
	{ID: "eight_diagram", Name: "八卦阵", Type: typeArmor, Text: "防具。需要闪时自动判定，若为红色视为使用了闪。"},
	{ID: "renwang_shield", Name: "仁王盾", Type: typeArmor, Text: "防具。锁定技，黑色的杀对你无效。"},
	{ID: "jueying", Name: "绝影", Type: typeHorseUp, Text: "+1 坐骑。其他角色计算与你的距离 +1。"},
	{ID: "dilu", Name: "的卢", Type: typeHorseUp, Text: "+1 坐骑。其他角色计算与你的距离 +1。"},
	{ID: "zhuahuangfeidian", Name: "爪黄飞电", Type: typeHorseUp, Text: "+1 坐骑。其他角色计算与你的距离 +1。"},
	{ID: "chitu", Name: "赤兔", Type: typeHorseDown, Text: "-1 坐骑。你计算与其他角色的距离 -1。"},
	{ID: "dayuan", Name: "大宛", Type: typeHorseDown, Text: "-1 坐骑。你计算与其他角色的距离 -1。"},
	{ID: "zixing", Name: "紫骍", Type: typeHorseDown, Text: "-1 坐骑。你计算与其他角色的距离 -1。"},
}

var suitOrder = map[string]int{"spade": 0, "heart": 1, "club": 2, "diamond": 3}

type deckEntry struct {
	kind string
	suit string
	rank int
}

const (
	spade   = "spade"
	heart   = "heart"
	club    = "club"
	diamond = "diamond"
)

// standardDeck 对应 QSanguosha-v2 的 standard_cards + standard_ex_cards 两个卡包。
var standardDeck = []deckEntry{
	{"slash", spade, 7}, {"slash", spade, 8}, {"slash", spade, 8}, {"slash", spade, 9}, {"slash", spade, 9}, {"slash", spade, 10}, {"slash", spade, 10},
	{"slash", club, 2}, {"slash", club, 3}, {"slash", club, 4}, {"slash", club, 5}, {"slash", club, 6}, {"slash", club, 7}, {"slash", club, 8}, {"slash", club, 8}, {"slash", club, 9}, {"slash", club, 9}, {"slash", club, 10}, {"slash", club, 10}, {"slash", club, 11}, {"slash", club, 11},
	{"slash", heart, 10}, {"slash", heart, 10}, {"slash", heart, 11},
	{"slash", diamond, 6}, {"slash", diamond, 7}, {"slash", diamond, 8}, {"slash", diamond, 9}, {"slash", diamond, 10}, {"slash", diamond, 13},

	{"jink", heart, 2}, {"jink", heart, 2}, {"jink", heart, 13},
	{"jink", diamond, 2}, {"jink", diamond, 2}, {"jink", diamond, 3}, {"jink", diamond, 4}, {"jink", diamond, 5}, {"jink", diamond, 6}, {"jink", diamond, 7}, {"jink", diamond, 8}, {"jink", diamond, 9}, {"jink", diamond, 10}, {"jink", diamond, 11}, {"jink", diamond, 11},

	{"peach", heart, 3}, {"peach", heart, 4}, {"peach", heart, 6}, {"peach", heart, 7}, {"peach", heart, 8}, {"peach", heart, 9}, {"peach", heart, 12},
	{"peach", diamond, 12},

	{"crossbow", club, 1}, {"crossbow", diamond, 1},
	{"double_sword", spade, 2}, {"qinggang_sword", spade, 6}, {"blade", spade, 5},
	{"spear", heart, 12}, {"axe", diamond, 5}, {"halberd", diamond, 12}, {"kylin_bow", heart, 5},
	{"eight_diagram", spade, 2}, {"eight_diagram", club, 2},
	{"jueying", spade, 5}, {"dilu", club, 5}, {"zhuahuangfeidian", heart, 13},
	{"chitu", heart, 5}, {"dayuan", spade, 13}, {"zixing", diamond, 13},

	{"amazing_grace", heart, 3}, {"amazing_grace", heart, 4},
	{"god_salvation", heart, 1},
	{"savage_assault", spade, 7}, {"savage_assault", spade, 13}, {"savage_assault", club, 7},
	{"archery_attack", heart, 1},
	{"duel", spade, 1}, {"duel", club, 1}, {"duel", diamond, 1},
	{"ex_nihilo", heart, 7}, {"ex_nihilo", heart, 8}, {"ex_nihilo", heart, 9}, {"ex_nihilo", heart, 11},
	{"snatch", spade, 3}, {"snatch", spade, 4}, {"snatch", spade, 11}, {"snatch", diamond, 3}, {"snatch", diamond, 4},
	{"dismantlement", spade, 3}, {"dismantlement", spade, 4}, {"dismantlement", spade, 12}, {"dismantlement", club, 3}, {"dismantlement", club, 4}, {"dismantlement", heart, 12},
	{"collateral", club, 12}, {"collateral", club, 13},
	{"nullification", spade, 11}, {"nullification", club, 12}, {"nullification", club, 13}, {"nullification", diamond, 12},
	{"indulgence", spade, 6}, {"indulgence", club, 6}, {"indulgence", heart, 6},
	{"lightning", spade, 1}, {"lightning", heart, 12},

	{"ice_sword", spade, 2}, {"renwang_shield", club, 2},
}

func cardByID(id string) cardInfo {
	for _, info := range cards {
		if info.ID == id {
			return info
		}
	}
	return cardInfo{ID: id, Name: id, Type: typeTrick}
}

func isBasicKind(kind string) bool {
	return kind == "slash" || kind == "jink" || kind == "peach"
}

func isTrickKind(kind string) bool {
	switch kind {
	case "duel", "ex_nihilo", "snatch", "dismantlement", "collateral", "nullification",
		"amazing_grace", "god_salvation", "savage_assault", "archery_attack":
		return true
	}
	return false
}

func isDelayedKind(kind string) bool {
	return kind == "indulgence" || kind == "lightning" || kind == "supply_shortage"
}

func isEquipKind(kind string) bool {
	switch cardByID(kind).Type {
	case typeWeapon, typeArmor, typeHorseUp, typeHorseDown:
		return true
	}
	return false
}

func weaponRange(kind string) int {
	switch kind {
	case "crossbow":
		return 1
	case "double_sword", "qinggang_sword", "ice_sword":
		return 2
	case "blade", "spear", "axe":
		return 3
	case "halberd":
		return 4
	case "kylin_bow":
		return 5
	}
	return 1
}

func suitName(suit string) string {
	return map[string]string{spade: "黑桃", heart: "红桃", club: "梅花", diamond: "方块"}[suit]
}

func rankName(rank int) string {
	return []string{"", "A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}[rank]
}
