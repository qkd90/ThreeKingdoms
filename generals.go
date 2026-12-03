package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

type skillInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Text string `json:"text"`
}

type roleInfo struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Pack    string      `json:"pack"`
	Kingdom string      `json:"kingdom"`
	Gender  string      `json:"gender"`
	HP      int         `json:"hp"`
	Skills  []skillInfo `json:"skills"`
}

var skillCatalog = map[string]skillInfo{
	// 标准包 · 魏
	"jianxiong": {ID: "jianxiong", Name: "奸雄", Text: "每当你受到伤害后，你可以获得对你造成伤害的牌；若没有来源牌，改为摸一张牌。"},
	"hujia":     {ID: "hujia", Name: "护驾", Text: "主公技。本作不设置主公，本技能不启用。"},
	"fankui":    {ID: "fankui", Name: "反馈", Text: "每当你受到 1 点伤害后，你可以获得伤害来源的一张牌。"},
	"guicai":    {ID: "guicai", Name: "鬼才", Text: "每当一名角色的判定牌生效前，你可以打出一张手牌替换之。"},
	"ganglie":   {ID: "ganglie", Name: "刚烈", Text: "每当你受到 1 点伤害后，你可以进行判定：红色，你对伤害来源造成 1 点伤害；黑色，你弃置伤害来源一张牌。"},
	"qingjian":  {ID: "qingjian", Name: "清俭", Text: "每当你于摸牌阶段外获得手牌后，你可以将其中至少一张牌分配给其他角色。本作自动保留获得的牌。"},
	"tuxi":      {ID: "tuxi", Name: "突袭", Text: "摸牌阶段，你可以少摸一张牌，改为获得一名有手牌角色的一张手牌。"},
	"luoyi":     {ID: "luoyi", Name: "裸衣", Text: "摸牌阶段，你可以放弃摸牌并亮出牌堆顶三张牌，获得其中的基本牌、武器牌与决斗，直到你的下回合开始，你的杀或决斗造成的伤害 +1。"},
	"tiandu":    {ID: "tiandu", Name: "天妒", Text: "每当你的判定牌生效后，你可以获得之。"},
	"yiji":      {ID: "yiji", Name: "遗计", Text: "每当你受到 1 点伤害后，你可以摸两张牌；2v2 中可将其中一张交给受伤的队友。"},
	"luoshen":   {ID: "luoshen", Name: "洛神", Text: "准备阶段开始时，你可以进行判定：若为黑色，你获得判定牌并可以再次发动，直到出现红色。"},
	"qingguo":   {ID: "qingguo", Name: "倾国", Text: "你可以将一张黑色手牌当闪使用或打出。"},

	// 标准包 · 蜀
	"rende":   {ID: "rende", Name: "仁德", Text: "出牌阶段限一次，你可以将至少一张手牌交给其他角色；本阶段累计给出两张或更多后，你回复 1 点体力。"},
	"jijiang": {ID: "jijiang", Name: "激将", Text: "主公技。本作不设置主公，本技能不启用。"},
	"wusheng": {ID: "wusheng", Name: "武圣", Text: "你可以将一张红色牌当普通杀使用或打出。"},
	"yijue":   {ID: "yijue", Name: "义绝", Text: "出牌阶段限一次，你可以与一名其他角色拼点：若你赢，该角色本回合不能使用或打出手牌；若你没赢，你可以令该角色回复 1 点体力。"},
	"paoxiao": {ID: "paoxiao", Name: "咆哮", Text: "锁定技。出牌阶段，你使用杀无次数限制。"},
	"tishen":  {ID: "tishen", Name: "替身", Text: "限定技。准备阶段开始时，若你的体力值小于上回合结束时的体力值，你回复至该数值，然后每以此法回复 1 点体力，你摸一张牌。"},
	"longdan": {ID: "longdan", Name: "龙胆", Text: "你可以将一张杀当闪、将一张闪当杀使用或打出。"},
	"yajiao":  {ID: "yajiao", Name: "涯角", Text: "每当你于回合外使用或打出手牌时，你可以展示牌堆顶一张牌：若类别相同，你获得之；否则置入弃牌堆。"},
	"tieji":   {ID: "tieji", Name: "铁骑", Text: "每当你使用杀指定目标后，你可以判定：该角色须弃置一张与判定牌花色相同的牌，否则不能使用闪响应此杀。"},
	"kongcheng": {ID: "kongcheng", Name: "空城",
		Text: "锁定技。若你没有手牌，你不能成为杀或决斗的目标。"},
	"jizhi": {ID: "jizhi", Name: "集智", Text: "每当你使用一张非延时锦囊牌时，你可以展示牌堆顶一张牌：若为基本牌，置入弃牌堆；否则获得之。"},
	"qicai": {ID: "qicai", Name: "奇才", Text: "锁定技。你使用锦囊牌无距离限制。"},

	// 标准包 · 吴
	"zhiheng": {ID: "zhiheng", Name: "制衡", Text: "出牌阶段限一次，你可以弃置至少一张牌，然后摸等量的牌。"},
	"jiuyuan": {ID: "jiuyuan", Name: "救援", Text: "主公技。本作不设置主公，本技能不启用。"},
	"qixi":    {ID: "qixi", Name: "奇袭", Text: "你可以将一张黑色牌当过河拆桥使用。"},
	"fenwei":  {ID: "fenwei", Name: "奋威", Text: "限定技。当一张锦囊牌指定至少两名目标时，你可以令此牌对其中一名目标无效。"},
	"keji":    {ID: "keji", Name: "克己", Text: "若你未于出牌阶段内使用或打出杀，你可以跳过弃牌阶段。"},
	"qinxue":  {ID: "qinxue", Name: "勤学", Text: "觉醒技。准备阶段开始时，若你的手牌数比体力值多 3 或更多，你减 1 点体力上限，然后获得攻心。"},
	"gongxin": {ID: "gongxin", Name: "攻心", Text: "出牌阶段限一次，你可以观看一名其他角色的一张手牌，若为红桃则弃置之。"},
	"kurou":   {ID: "kurou", Name: "苦肉", Text: "出牌阶段限一次，你可以弃置一张牌，然后失去 1 点体力。"},
	"zhaxiang": {ID: "zhaxiang", Name: "诈降",
		Text: "锁定技。每当你失去 1 点体力后，你摸三张牌；若在你的回合内，本回合你可以额外使用一张杀，红色杀无距离限制且不能被闪响应。"},
	"fanjian": {ID: "fanjian", Name: "反间", Text: "出牌阶段限一次，你可以选择一种花色并交给一名其他角色一张该花色手牌；该角色须弃置所有该花色手牌，否则失去 1 点体力。"},
	"guose":   {ID: "guose", Name: "国色", Text: "你可以将一张方块牌当乐不思蜀使用。"},
	"liuli":   {ID: "liuli", Name: "流离", Text: "每当你成为杀的目标时，你可以弃置一张牌，将此杀转移给你攻击范围内的一名其他角色（不能是杀的使用者）。"},
	"qianxun": {ID: "qianxun", Name: "谦逊", Text: "锁定技。你不能成为其他角色的顺手牵羊、过河拆桥、借刀杀人、乐不思蜀或兵粮寸断的目标。"},
	"lianying": {ID: "lianying", Name: "连营",
		Text: "每当你失去最后一张手牌时，你可以摸一张牌。"},
	"jieyin": {ID: "jieyin", Name: "结姻", Text: "出牌阶段限一次，你可以弃置两张手牌，令你与一名已受伤的男性角色各回复 1 点体力。"},
	"xiaoji": {ID: "xiaoji", Name: "枭姬", Text: "每当你失去装备区里的一张牌后，你可以摸两张牌。"},

	// 标准包 · 群
	"chuli": {ID: "chuli", Name: "除疠", Text: "出牌阶段限一次，若你有牌，你可以弃置你与一名有牌角色各一张牌；以此法弃置黑桃牌的角色摸一张牌。"},
	"jijiu": {ID: "jijiu", Name: "急救", Text: "你的回合外，你可以将一张红色牌当桃使用。"},
	"wushuang": {ID: "wushuang", Name: "无双",
		Text: "锁定技。你使用杀指定目标后，目标须使用两张闪才能抵消；决斗中与你决斗的角色每次须连续打出两张杀。"},
	"liyu":   {ID: "liyu", Name: "利驭", Text: "每当你使用杀对一名其他角色造成伤害后，该角色可以令你获得其一张牌；若如此做，视为你对其选择的另一名角色使用一张决斗。本作目标自动放弃此选择。"},
	"lijian": {ID: "lijian", Name: "离间", Text: "出牌阶段限一次，你可以弃置一张牌并选择两名男性角色，视为其中一名对另一名使用一张决斗。需要场上至少有两名其他男性角色。"},
	"biyue":  {ID: "biyue", Name: "闭月", Text: "结束阶段开始时，你可以摸一张牌。"},

	// 风包
	"shensu":  {ID: "shensu", Name: "神速", Text: "摸牌阶段可放弃摸牌，视为免费使用一张杀。"},
	"jushou":  {ID: "jushou", Name: "据守", Text: "出牌阶段可摸三张牌；本回合结束后将武将牌翻面，翻面期间跳过整个回合。"},
	"liegong": {ID: "liegong", Name: "烈弓", Text: "使用杀时，若目标手牌数不小于你的体力，或不大于你的攻击范围，此杀不可被闪响应。"},
	"kuanggu": {ID: "kuanggu", Name: "狂骨", Text: "锁定技，每对对手造成 1 点伤害，回复 1 点体力。"},
	"leiji":   {ID: "leiji", Name: "雷击", Text: "使用闪抵消杀或万箭后自动判定，若为黑桃，对伤害来源造成 2 点雷电伤害。"},
	"guidao":  {ID: "guidao", Name: "鬼道", Text: "判定牌生效前，自动用能改善己方结果的黑色手牌替换之，并获得原判定牌。"},
	"huangtian": {ID: "huangtian", Name: "黄天",
		Text: "主公技。本作不设置主公，本技能不启用。"},
	"hongyan":   {ID: "hongyan", Name: "红颜", Text: "锁定技，你的黑桃牌均视为红桃牌。"},
	"tianxiang": {ID: "tianxiang", Name: "天香", Text: "受到伤害时，若有红桃手牌则自动弃置一张并转移伤害；承受转移伤害者随后摸等同于其已损失体力值的牌。"},
	"buqu":      {ID: "buqu", Name: "不屈", Text: "体力降至 0 时自动亮出牌堆顶一张牌置于武将牌上；点数不与既有不屈牌重复便继续存活，体力恢复为正数时将不屈牌放入弃牌堆。"},
	"guhuo":     {ID: "guhuo", Name: "蛊惑", Text: "盖放一张手牌并公开声明要使用的牌。对手可让声明直接生效，也可质疑并翻开底牌。质疑真牌失去 1 点体力，识破假牌摸一张牌；被质疑后仅红桃真牌可继续结算。"},

	// 林包
	"xingshang": {ID: "xingshang", Name: "行殇", Text: "对手阵亡时，获得其全部手牌和装备。"},
	"fangzhu":   {ID: "fangzhu", Name: "放逐", Text: "受到伤害后，对手摸等同于你已损失体力值的牌，然后将武将牌翻面。"},
	"songwei":   {ID: "songwei", Name: "颂威", Text: "主公技。本作不设置主公，本技能不启用。"},
	"duanliang": {ID: "duanliang", Name: "断粮", Text: "可将一张黑色基本牌或黑色装备牌当兵粮寸断使用；判定不为梅花时，目标下回合跳过摸牌。"},
	"huoshou":   {ID: "huoshou", Name: "祸首", Text: "锁定技，南蛮入侵对你无效。"},
	"zaiqi":     {ID: "zaiqi", Name: "再起", Text: "受伤后，摸牌阶段可放弃摸牌，亮出等同于已损失体力值的牌；每张红桃回复 1 点体力，其余牌收入手牌。"},
	"juxiang":   {ID: "juxiang", Name: "巨象", Text: "锁定技，南蛮入侵对你无效；对手使用的南蛮入侵结算后由你获得。"},
	"lieren":    {ID: "lieren", Name: "烈刃", Text: "使用杀造成伤害后自动与对手拼点；若你赢，获得对手一张牌。"},
	"yinghun":   {ID: "yinghun", Name: "英魂", Text: "回合开始时若已受伤，令对手摸一张牌，再随机弃置等同于你已损失体力值的牌。"},
	"haoshi":    {ID: "haoshi", Name: "好施", Text: "摸牌阶段可额外摸两张牌；若此时手牌超过五张，将一半（向下取整）交给队友。"},
	"dimeng":    {ID: "dimeng", Name: "缔盟", Text: "需要两名其他角色交换手牌，本作不启用。"},
	"wansha":    {ID: "wansha", Name: "完杀", Text: "锁定技。濒死时其他角色不能使用桃救援，沿用当前结算。"},
	"weimu":     {ID: "weimu", Name: "帷幕", Text: "锁定技，黑色锦囊牌不能指定你为目标。"},
	"luanwu":    {ID: "luanwu", Name: "乱武", Text: "限定技，出牌阶段令对手选择打出一张杀，或失去 1 点体力。"},
	"jiuchi":    {ID: "jiuchi", Name: "酒池", Text: "可将一张黑桃手牌当酒使用，使本回合下一张杀的伤害 +1。"},
	"roulin":    {ID: "roulin", Name: "肉林", Text: "锁定技，你与女性角色互相使用杀时，须连续使用两张闪才能抵消。"},
	"benghuai":  {ID: "benghuai", Name: "崩坏", Text: "锁定技，回合结束时若体力高于对手，失去 1 点体力；体力为 1 时改为减 1 点体力上限。"},
	"baonue":    {ID: "baonue", Name: "暴虐", Text: "主公技。本作不设置主公，本技能不启用。"},

	// 火包
	"quhu":    {ID: "quhu", Name: "驱虎", Text: "出牌阶段限一次，可与体力高于你的对手拼点；若你赢，对其造成 1 点伤害，否则其对你造成 1 点伤害。"},
	"jieming": {ID: "jieming", Name: "节命", Text: "每受到 1 点伤害，自动将手牌补至体力上限（至多五张）。"},
	"qiangxi": {ID: "qiangxi", Name: "强袭", Text: "出牌阶段限一次，可失去 1 点体力或弃置一张武器牌，对攻击范围内的一名角色造成 1 点伤害。"},
	"bazhen":  {ID: "bazhen", Name: "八阵", Text: "需要闪抵消杀时自动判定，若为红色，视为使用了闪。"},
	"huoji":   {ID: "huoji", Name: "火计", Text: "可弃置一张红色手牌并展示对手一张手牌；若再弃置一张同花色手牌，对其造成 1 点火焰伤害。"},
	"kanpo":   {ID: "kanpo", Name: "看破", Text: "可将一张黑色手牌当无懈可击使用。"},
	"lianhuan": {ID: "lianhuan", Name: "连环",
		Text: "可弃置一张梅花手牌，重铸并摸一张牌。"},
	"niepan": {ID: "niepan", Name: "涅槃", Text: "限定技，濒死时自动弃置所有牌，翻至正面并将体力回复至 3 点，再摸三张牌。"},
	"tianyi": {ID: "tianyi", Name: "天义", Text: "出牌阶段限一次，与对手拼点；获胜后本回合最多使用两张杀，第二张不计次数，未获胜则本回合不能使用杀。"},
	"luanji": {ID: "luanji", Name: "乱击", Text: "可将两张相同花色的手牌当万箭齐发使用，对手须打出闪，否则受到 1 点伤害。"},
	"xueyi":  {ID: "xueyi", Name: "血裔", Text: "主公技。本作不设置主公，本技能不启用。"},
	"shuangxiong": {ID: "shuangxiong", Name: "双雄",
		Text: "摸牌阶段可放弃摸牌，判定并获得判定牌；本回合可将与判定牌颜色不同的手牌当决斗使用。"},
	"mengjin": {ID: "mengjin", Name: "猛进", Text: "使用的杀被闪抵消后，随机弃置对手一张牌。"},
	"mashu":   {ID: "mashu", Name: "马术", Text: "锁定技。你与其他角色的距离 -1。"},
	"spear":   {ID: "spear", Name: "丈八蛇矛", Text: "你可以将两张手牌当杀使用或打出。"},

	// 山包
	"qiaobian": {ID: "qiaobian", Name: "巧变", Text: "摸牌阶段可弃一张手牌，跳过摸牌并获得对手一张牌；出牌阶段也可弃一张手牌，跳过本回合弃牌阶段。"},
	"tuntian":  {ID: "tuntian", Name: "屯田", Text: "回合外失去牌时自动判定，非红桃判定牌置于武将牌上称为田。"},
	"zaoxian":  {ID: "zaoxian", Name: "凿险", Text: "觉醒技。自己的准备阶段开始时，若田不少于三张，失去 1 点体力上限并获得急袭。"},
	"jixi":     {ID: "jixi", Name: "急袭", Text: "出牌阶段可将一张田当顺手牵羊使用，获得对手一张牌。"},
	"xiangle":  {ID: "xiangle", Name: "享乐", Text: "锁定技，成为杀的目标时，使用者须额外弃置一张基本牌，否则此杀无效；有可弃牌时自动弃置。"},
	"fangquan": {ID: "fangquan", Name: "放权", Text: "出牌阶段可弃一张手牌并跳过本回合，令对手连续进行两个回合。"},
	"ruoyu":    {ID: "ruoyu", Name: "若愚", Text: "主公技、觉醒技。本作不设置主公，本技能不启用。"},
	"tiaoxin":  {ID: "tiaoxin", Name: "挑衅", Text: "出牌阶段限一次，令对手打出一张杀，否则你随机弃置其一张牌。"},
	"zhiji":    {ID: "zhiji", Name: "志继", Text: "觉醒技，回合开始若没有手牌，减 1 点体力上限；受伤时回复 1 点体力，否则摸两张牌，并获得观星。"},
	"guanxing": {ID: "guanxing", Name: "观星", Text: "正常摸牌前自动整理牌堆顶至多五张（不超过存活人数）的牌，优先获得当前可用的牌。"},
	"jiang":    {ID: "jiang", Name: "激昂", Text: "使用红色杀或决斗，或成为决斗目标时，摸一张牌。"},
	"hunzi":    {ID: "hunzi", Name: "魂姿", Text: "觉醒技，回合开始若体力为 1，减 1 点体力上限并获得英姿和英魂。"},
	"yingzi":   {ID: "yingzi", Name: "英姿", Text: "锁定技，摸牌阶段额外摸一张牌；你的手牌上限等于体力上限。"},
	"zhiba":    {ID: "zhiba", Name: "制霸", Text: "主公技。本作不设置主公，本技能不启用。"},
	"zhijian":  {ID: "zhijian", Name: "直谏", Text: "出牌阶段可将一张装备牌置入一名其他角色的装备区，然后摸一张牌。"},
	"guzheng":  {ID: "guzheng", Name: "固政", Text: "对手弃牌阶段弃牌后，自动将其中一张返还给对手，你获得其余牌。"},
	"beige":    {ID: "beige", Name: "悲歌", Text: "一名角色受到杀的伤害后，自动弃一张牌并令其判定：红桃回复、方块摸牌、梅花令来源弃牌、黑桃令来源翻面。"},
	"duanchang": {ID: "duanchang", Name: "断肠",
		Text: "锁定技，杀死你的角色失去全部武将技能。"},
	"huashen":  {ID: "huashen", Name: "化身", Text: "开局获得两张化身；回合开始和结束时自动更换化身，并获得其一个非限定、非觉醒、非主公技能。"},
	"xinsheng": {ID: "xinsheng", Name: "新生", Text: "每受到 1 点伤害，随机获得一张新的化身。"},
}

func general(id, name, pack, kingdom, gender string, hp int, ids ...string) roleInfo {
	skills := make([]skillInfo, 0, len(ids))
	for _, skillID := range ids {
		skills = append(skills, skillCatalog[skillID])
	}
	return roleInfo{ID: id, Name: name, Pack: pack, Kingdom: kingdom, Gender: gender, HP: hp, Skills: skills}
}

var roles = []roleInfo{
	// 标准包 · 魏
	general("caocao", "曹操", "standard", "wei", "male", 4, "jianxiong", "hujia"),
	general("simayi", "司马懿", "standard", "wei", "male", 3, "fankui", "guicai"),
	general("xiahoudun", "夏侯惇", "standard", "wei", "male", 4, "ganglie", "qingjian"),
	general("zhangliao", "张辽", "standard", "wei", "male", 4, "tuxi"),
	general("xuchu", "许褚", "standard", "wei", "male", 4, "luoyi"),
	general("guojia", "郭嘉", "standard", "wei", "male", 3, "tiandu", "yiji"),
	general("zhenji", "甄姬", "standard", "wei", "female", 3, "luoshen", "qingguo"),
	// 标准包 · 蜀
	general("liubei", "刘备", "standard", "shu", "male", 4, "rende", "jijiang"),
	general("guanyu", "关羽", "standard", "shu", "male", 4, "wusheng", "yijue"),
	general("zhangfei", "张飞", "standard", "shu", "male", 4, "paoxiao", "tishen"),
	general("zhugeliang", "诸葛亮", "standard", "shu", "male", 3, "guanxing", "kongcheng"),
	general("zhaoyun", "赵云", "standard", "shu", "male", 4, "longdan", "yajiao"),
	general("machao", "马超", "standard", "shu", "male", 4, "mashu", "tieji"),
	general("huangyueying", "黄月英", "standard", "shu", "female", 3, "jizhi", "qicai"),
	// 标准包 · 吴
	general("sunquan", "孙权", "standard", "wu", "male", 4, "zhiheng", "jiuyuan"),
	general("ganning", "甘宁", "standard", "wu", "male", 4, "qixi", "fenwei"),
	general("lvmeng", "吕蒙", "standard", "wu", "male", 4, "keji", "qinxue"),
	general("huanggai", "黄盖", "standard", "wu", "male", 4, "kurou", "zhaxiang"),
	general("zhouyu", "周瑜", "standard", "wu", "male", 3, "yingzi", "fanjian"),
	general("daqiao", "大乔", "standard", "wu", "female", 3, "guose", "liuli"),
	general("luxun", "陆逊", "standard", "wu", "male", 3, "qianxun", "lianying"),
	general("sunshangxiang", "孙尚香", "standard", "wu", "female", 3, "jieyin", "xiaoji"),
	// 标准包 · 群
	general("huatuo", "华佗", "standard", "qun", "male", 3, "chuli", "jijiu"),
	general("lvbu", "吕布", "standard", "qun", "male", 5, "wushuang", "liyu"),
	general("diaochan", "貂蝉", "standard", "qun", "female", 3, "lijian", "biyue"),

	// 风包
	general("xiahouyuan", "夏侯渊", "wind", "wei", "male", 4, "shensu"),
	general("caoren", "曹仁", "wind", "wei", "male", 4, "jushou"),
	general("huangzhong", "黄忠", "wind", "shu", "male", 4, "liegong"),
	general("weiyan", "魏延", "wind", "shu", "male", 4, "kuanggu"),
	general("zhangjiao", "张角", "wind", "qun", "male", 3, "leiji", "guidao", "huangtian"),
	general("xiaoqiao", "小乔", "wind", "wu", "female", 3, "hongyan", "tianxiang"),
	general("zhoutai", "周泰", "wind", "wu", "male", 4, "buqu"),
	general("yuji", "于吉", "wind", "qun", "male", 3, "guhuo"),
	// 林包
	general("caopi", "曹丕", "woods", "wei", "male", 3, "xingshang", "fangzhu", "songwei"),
	general("xuhuang", "徐晃", "woods", "wei", "male", 4, "duanliang"),
	general("menghuo", "孟获", "woods", "shu", "male", 4, "huoshou", "zaiqi"),
	general("zhurong", "祝融", "woods", "shu", "female", 4, "juxiang", "lieren"),
	general("sunjian", "孙坚", "woods", "wu", "male", 4, "yinghun"),
	general("lusu", "鲁肃", "woods", "wu", "male", 3, "haoshi", "dimeng"),
	general("jiaxu", "贾诩", "woods", "qun", "male", 3, "wansha", "weimu", "luanwu"),
	general("dongzhuo", "董卓", "woods", "qun", "male", 8, "jiuchi", "roulin", "benghuai", "baonue"),
	// 火包
	general("xunyu", "荀彧", "fire", "wei", "male", 3, "quhu", "jieming"),
	general("dianwei", "典韦", "fire", "wei", "male", 4, "qiangxi"),
	general("wolong", "卧龙诸葛亮", "fire", "shu", "male", 3, "bazhen", "huoji", "kanpo"),
	general("pangtong", "庞统", "fire", "shu", "male", 3, "lianhuan", "niepan"),
	general("taishici", "太史慈", "fire", "wu", "male", 4, "tianyi"),
	general("yuanshao", "袁绍", "fire", "qun", "male", 4, "luanji", "xueyi"),
	general("yanliangwenchou", "颜良文丑", "fire", "qun", "male", 4, "shuangxiong"),
	general("pangde", "庞德", "fire", "qun", "male", 4, "mengjin", "mashu"),
	// 山包
	general("zhanghe", "张郃", "mountain", "wei", "male", 4, "qiaobian"),
	general("dengai", "邓艾", "mountain", "wei", "male", 4, "tuntian", "zaoxian"),
	general("liushan", "刘禅", "mountain", "shu", "male", 3, "xiangle", "fangquan", "ruoyu"),
	general("jiangwei", "姜维", "mountain", "shu", "male", 4, "tiaoxin", "zhiji"),
	general("sunce", "孙策", "mountain", "wu", "male", 4, "jiang", "hunzi", "zhiba"),
	general("erzhang", "张昭张纮", "mountain", "wu", "male", 3, "zhijian", "guzheng"),
	general("caiwenji", "蔡文姬", "mountain", "qun", "female", 3, "beige", "duanchang"),
	general("zuoci", "左慈", "mountain", "qun", "male", 3, "huashen", "xinsheng"),
}

func roleByID(id string) *roleInfo {
	for i := range roles {
		if roles[i].ID == id {
			return &roles[i]
		}
	}
	return nil
}

func (g *room) hasSkill(seat int, id string) bool {
	p := &g.Players[seat]
	if p.Broken || p.Role == "" {
		return false
	}
	role := roleByID(p.Role)
	if role != nil && slices.ContainsFunc(role.Skills, func(skill skillInfo) bool { return skill.ID == id }) {
		return true
	}
	return slices.Contains(p.AcquiredSkills, id) || p.IncarnationSkill == id
}

var incarnationExcluded = map[string]bool{
	"huangtian": true, "songwei": true, "baonue": true, "xueyi": true, "ruoyu": true, "zhiba": true,
	"hujia": true, "jijiang": true, "jiuyuan": true,
	"dimeng": true, "luanwu": true, "niepan": true, "zaoxian": true, "zhiji": true, "hunzi": true,
	"qinxue": true, "tishen": true, "fenwei": true, "liyu": true,
	"huashen": true, "xinsheng": true, "jixi": true, "guanxing": true, "yingzi": true, "mashu": true, "wansha": true,
}

func (g *room) addIncarnations(seat, count int) {
	p := &g.Players[seat]
	for range count {
		for range 20 {
			role := roles[rand.IntN(len(roles))]
			if role.ID == "zuoci" || slices.Contains(p.Incarnations, role.ID) {
				continue
			}
			p.Incarnations = append(p.Incarnations, role.ID)
			break
		}
	}
	g.record(fmt.Sprintf("%s 获得 %d 张化身", p.Name, count))
}

func (g *room) changeIncarnation(seat int) {
	p := &g.Players[seat]
	if !g.hasSkill(seat, "huashen") {
		return
	}
	if len(p.Incarnations) < 2 {
		g.addIncarnations(seat, 2-len(p.Incarnations))
	}
	var choices []skillInfo
	for _, roleID := range p.Incarnations {
		role := roleByID(roleID)
		if role == nil {
			continue
		}
		for _, skill := range role.Skills {
			if !incarnationExcluded[skill.ID] {
				choices = append(choices, skill)
			}
		}
	}
	if len(choices) == 0 {
		return
	}
	skill := choices[rand.IntN(len(choices))]
	p.IncarnationSkill = skill.ID
	g.record(p.Name + " 发动「化身」，获得「" + skill.Name + "」")
}
