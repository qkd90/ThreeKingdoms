package main

type cardInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Type  string `json:"type"`
	Text  string `json:"text"`
	Range int    `json:"range,omitempty"`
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
	{ID: "slash", Name: "杀", Type: typeBasic, Text: "出牌阶段，对你攻击范围内的一名其他角色使用，你对该角色造成 1 点伤害。"},
	{ID: "jink", Name: "闪", Type: typeBasic, Text: "以你为目标的【杀】生效前，对此【杀】使用，抵消此【杀】。"},
	{ID: "peach", Name: "桃", Type: typeBasic, Text: "出牌阶段，对已受伤的你使用，令你回复 1 点体力；当一名角色处于濒死状态时，对该角色使用，令其回复 1 点体力。"},
	{ID: "duel", Name: "决斗", Type: typeTrick, Text: "出牌阶段，对一名其他角色使用，由该角色开始，你与其轮流打出一张【杀】，然后首先未打出【杀】的角色受到另一名角色造成的 1 点伤害。"},
	{ID: "ex_nihilo", Name: "无中生有", Type: typeTrick, Text: "出牌阶段，对你使用。你摸两张牌。"},
	{ID: "snatch", Name: "顺手牵羊", Type: typeTrick, Text: "出牌阶段，对距离为 1 的一名区域里有牌的其他角色使用，你获得其区域里的一张牌。"},
	{ID: "dismantlement", Name: "过河拆桥", Type: typeTrick, Text: "出牌阶段，对一名区域里有牌的其他角色使用，你弃置其区域里的一张牌。"},
	{ID: "collateral", Name: "借刀杀人", Type: typeTrick, Text: "出牌阶段，对一名装备区里有武器牌的其他角色使用，除非该角色对其攻击范围内、由你选择的另一名角色使用一张【杀】，否则其将装备区里的武器牌交给你。"},
	{ID: "nullification", Name: "无懈可击", Type: typeTrick, Text: "当一张锦囊牌对一名角色生效前或一张【无懈可击】生效前，对此牌使用，抵消此牌对该角色或该【无懈可击】的效果。"},
	{ID: "amazing_grace", Name: "五谷丰登", Type: typeTrick, Text: "出牌阶段，对所有角色使用，你亮出牌堆顶等同于目标角色数的牌。每名目标角色获得其中的一张。"},
	{ID: "god_salvation", Name: "桃园结义", Type: typeTrick, Text: "出牌阶段，对所有角色使用，每名目标角色回复 1 点体力。"},
	{ID: "savage_assault", Name: "南蛮入侵", Type: typeTrick, Text: "出牌阶段，对所有其他角色使用，每名目标角色需打出一张【杀】，否则受到你造成的 1 点伤害。"},
	{ID: "archery_attack", Name: "万箭齐发", Type: typeTrick, Text: "出牌阶段，对所有其他角色使用，每名目标角色需打出一张【闪】，否则受到你造成的 1 点伤害。"},
	{ID: "iron_chain", Name: "铁索连环", Type: typeTrick, Text: "令一至两名角色各自切换连环状态。连环中的角色受到火焰或雷电伤害后，会解除连环并将这次伤害传给其他连环角色。"},
	{ID: "indulgence", Name: "乐不思蜀", Type: typeDelayed, Text: "出牌阶段，对一名其他角色使用，将【乐不思蜀】置入该角色的判定区，若判定结果不为红桃，则其跳过出牌阶段。"},
	{ID: "lightning", Name: "闪电", Type: typeDelayed, Text: "出牌阶段，对你使用；将【闪电】置入你的判定区，若判定结果为黑桃 2~9，则目标角色受到 3 点雷电伤害；若判定不为此结果，将之置入其下家的判定区。"},
	{ID: "supply_shortage", Name: "兵粮寸断", Type: typeDelayed, Text: "出牌阶段，对距离为 1 的一名其他角色使用，将【兵粮寸断】置入该角色的判定区，若判定结果不为梅花，则其跳过摸牌阶段。"},
	{ID: "crossbow", Name: "诸葛连弩", Type: typeWeapon, Text: "攻击范围：1；锁定技，你使用【杀】无次数限制。"},
	{ID: "double_sword", Name: "雌雄双股剑", Type: typeWeapon, Text: "攻击范围：2；当你使用【杀】指定与你性别不同的一个目标后，你可以令其选择一项：1. 弃置一张手牌；2. 令你摸一张牌。"},
	{ID: "qinggang_sword", Name: "青釭剑", Type: typeWeapon, Text: "攻击范围：2；锁定技，当你使用【杀】指定目标后，你令其防具对此【杀】无效。"},
	{ID: "ice_sword", Name: "寒冰剑", Type: typeWeapon, Text: "攻击范围：2；当你使用【杀】将造成伤害时，若目标体力大于 1 且手牌与装备合计至少两张，系统防止此伤害并随机弃置其中两张牌。"},
	{ID: "blade", Name: "青龙偃月刀", Type: typeWeapon, Text: "攻击范围：3；当你使用的【杀】被目标角色使用的【闪】抵消后，你可以对其使用一张【杀】。"},
	{ID: "spear", Name: "丈八蛇矛", Type: typeWeapon, Text: "攻击范围：3；你可以将两张手牌当【杀】使用或打出。"},
	{ID: "axe", Name: "贯石斧", Type: typeWeapon, Text: "攻击范围：3；当你使用的【杀】被目标角色使用的【闪】抵消后，你可以弃置两张牌，若如此做，此【杀】依然会造成伤害。"},
	{ID: "halberd", Name: "方天画戟", Type: typeWeapon, Text: "攻击范围：4；锁定技，若你使用的【杀】是你最后的手牌，则此【杀】可以多选择两个目标。"},
	{ID: "kylin_bow", Name: "麒麟弓", Type: typeWeapon, Text: "攻击范围：5；当你使用【杀】对目标角色造成伤害时，你可以弃置其装备区里的一张坐骑牌。"},
	{ID: "eight_diagram", Name: "八卦阵", Type: typeArmor, Text: "锁定技，当你需要使用或打出【闪】时，你可以进行判定，若判定结果为红色，则你视为使用或打出一张【闪】。"},
	{ID: "renwang_shield", Name: "仁王盾", Type: typeArmor, Text: "锁定技，黑色的【杀】对你无效。"},
	{ID: "jueying", Name: "绝影", Type: typeHorseUp, Text: "装备后，其他角色计算与你的距离 +1。"},
	{ID: "dilu", Name: "的卢", Type: typeHorseUp, Text: "装备后，其他角色计算与你的距离 +1。"},
	{ID: "zhuahuangfeidian", Name: "爪黄飞电", Type: typeHorseUp, Text: "装备后，其他角色计算与你的距离 +1。"},
	{ID: "chitu", Name: "赤兔", Type: typeHorseDown, Text: "装备后，你计算与其他角色的距离 -1。"},
	{ID: "dayuan", Name: "大宛", Type: typeHorseDown, Text: "装备后，你计算与其他角色的距离 -1。"},
	{ID: "zixing", Name: "紫骍", Type: typeHorseDown, Text: "装备后，你计算与其他角色的距离 -1。"},
}

var suitOrder = map[string]int{"spade": 0, "heart": 1, "club": 2, "diamond": 3}

func init() {
	for i := range cards {
		if cards[i].Type == typeWeapon {
			cards[i].Range = weaponRange(cards[i].ID)
		}
	}
}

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

func isHorseKind(kind string) bool {
	switch cardByID(kind).Type {
	case typeHorseUp, typeHorseDown:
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
