package main

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
)

type skillInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Text string `json:"text"`
}

type skillGrantPreview struct {
	Source string      `json:"source"`
	When   string      `json:"when"`
	Skills []skillInfo `json:"skills"`
}

type roleInfo struct {
	ID           string              `json:"id"`
	Name         string              `json:"name"`
	Pack         string              `json:"pack"`
	Kingdom      string              `json:"kingdom"`
	Gender       string              `json:"gender"`
	HP           int                 `json:"hp"`
	Skills       []skillInfo         `json:"skills"`
	FutureSkills []skillGrantPreview `json:"futureSkills,omitempty"`
	Skins        []skinInfo          `json:"skins,omitempty"`
	ArtRole      string              `json:"artRole,omitempty"`
	MediaPending bool                `json:"mediaPending,omitempty"`
}

var skillCatalog = map[string]skillInfo{
	// 虎牢关场景动作
	hulaoRecast: {ID: hulaoRecast, Name: "重铸武器", Text: "弃置一张手牌中的武器牌，然后摸一张牌。"},
	hulaoRally:  {ID: hulaoRally, Name: "救回队友", Text: "弃置两张手牌，令一名阵亡的联军以至多 2 点体力和两张手牌返回。每局联军共用一次。"},
	// 标准包 · 魏
	"jianxiong": {ID: "jianxiong", Name: "奸雄", Text: "受到伤害并存活后，若造成伤害的实体牌仍在弃牌堆，自动获得该牌。"},
	"hujia":     {ID: "hujia", Name: "护驾", Text: "主公技。本作不设置主公，本技能不启用。"},
	"fankui":    {ID: "fankui", Name: "反馈", Text: "每次受到伤害后，自动获得存活伤害来源的一张手牌或装备。"},
	"guicai":    {ID: "guicai", Name: "鬼才", Text: "每当一名角色的判定牌生效前，你可以打出一张手牌替换之。"},
	"ganglie":   {ID: "ganglie", Name: "刚烈", Text: "每当你受到 1 点伤害后，你可以进行判定：红色，你对伤害来源造成 1 点伤害；黑色，你弃置伤害来源一张牌。"},
	"qingjian":  {ID: "qingjian", Name: "清俭", Text: "每回合限一次。摸牌阶段外获得牌后，可以展示并交给另一名角色任意张牌。每种牌类使当前回合角色的手牌上限加 1。"},
	"tuxi":      {ID: "tuxi", Name: "突袭", Text: "摸牌阶段，你可以少摸一张牌，改为获得一名有手牌角色的一张手牌。"},
	"luoyi":     {ID: "luoyi", Name: "裸衣", Text: "摸牌阶段，你可以放弃摸牌并亮出牌堆顶三张牌，获得其中的基本牌、武器牌与决斗，直到你的下回合开始，你的杀或决斗造成的伤害 +1。"},
	"tiandu":    {ID: "tiandu", Name: "天妒", Text: "每当你的判定牌生效后，你可以获得之。"},
	"yiji":      {ID: "yiji", Name: "遗计", Text: "每当你受到 1 点伤害后，你可以摸两张牌；2v2 中可将其中一张交给受伤的队友。"},
	"luoshen":   {ID: "luoshen", Name: "洛神", Text: "准备阶段开始时，你可以进行判定：若为黑色，你获得判定牌并可以再次发动，直到出现红色。"},
	"qingguo":   {ID: "qingguo", Name: "倾国", Text: "你可以将一张黑色手牌当闪使用或打出。"},

	// 标准包 · 蜀
	"rende":   {ID: "rende", Name: "仁德", Text: "出牌阶段可以多次将任意张手牌交给其他角色。累计交出第二张时回复 1 点体力。"},
	"jijiang": {ID: "jijiang", Name: "激将", Text: "主公技。本作不设置主公，本技能不启用。"},
	"wusheng": {ID: "wusheng", Name: "武圣", Text: "可以将一张红色手牌或装备当杀使用或打出。方块杀无距离限制。"},
	"yijue":   {ID: "yijue", Name: "义绝", Text: "出牌阶段限一次。弃一张牌并令另一名角色亮出一张手牌。黑牌令其本回合不能使用或打出手牌且非锁定技失效，你的红桃杀对其伤害加 1。红牌归你，并可令其回复 1 点体力。"},
	"paoxiao": {ID: "paoxiao", Name: "咆哮", Text: "锁定技。出牌阶段，你使用杀无次数限制。"},
	"tishen":  {ID: "tishen", Name: "替身", Text: "限定技。准备阶段开始时，若你的体力值小于上回合结束时的体力值，你可以回复至该数值，再按实际回复的体力值摸等量的牌。"},
	"longdan": {ID: "longdan", Name: "龙胆", Text: "你可以将一张杀当闪、将一张闪当杀使用或打出。"},
	"yajiao":  {ID: "yajiao", Name: "涯角", Text: "每当你于回合外使用或打出手牌时，你可以展示牌堆顶一张牌：若类别相同，你获得之；否则置入弃牌堆。"},
	"tieji":   {ID: "tieji", Name: "铁骑", Text: "使用杀指定目标后，令其本回合非锁定技失效并判定。若其不能弃置与判定牌同花色的牌，不能使用闪抵消。"},
	"kongcheng": {ID: "kongcheng", Name: "空城",
		Text: "锁定技。若你没有手牌，你不能成为杀或决斗的目标。"},
	"jizhi": {ID: "jizhi", Name: "集智", Text: "每当你使用一张非延时锦囊牌时，你可以展示牌堆顶一张牌：若为基本牌，置入弃牌堆；否则获得之。"},
	"qicai": {ID: "qicai", Name: "奇才", Text: "锁定技。你使用锦囊牌无距离限制。"},

	// 标准包 · 吴
	"zhiheng": {ID: "zhiheng", Name: "制衡", Text: "出牌阶段限一次，你可以弃置至少一张牌，然后摸等量的牌。"},
	"jiuyuan": {ID: "jiuyuan", Name: "救援", Text: "主公技。本作不设置主公，本技能不启用。"},
	"qixi":    {ID: "qixi", Name: "奇袭", Text: "你可以将一张黑色牌当过河拆桥使用。"},
	"fenwei":  {ID: "fenwei", Name: "奋威", Text: "限定技。群体锦囊指定多名目标后，可以任选其中的一名或多名角色，令锦囊对其无效。"},
	"keji":    {ID: "keji", Name: "克己", Text: "若你未于出牌阶段内使用或打出杀，你可以跳过弃牌阶段。"},
	"qinxue":  {ID: "qinxue", Name: "勤学", Text: "觉醒技。准备或结束阶段，若手牌数比体力值至少多 2，减 1 点体力上限并获得攻心。已受伤则回复 1 点体力，否则摸两张牌。"},
	"gongxin": {ID: "gongxin", Name: "攻心", Text: "出牌阶段限一次。可以私下查看另一名角色的手牌，并任选一张红桃牌展示后弃置或置于牌堆顶。"},
	"botu":    {ID: "botu", Name: "博图", Text: "回合结束时，若本回合进入弃牌堆的牌集齐四种花色，可以再行动一回合。每轮发动次数至多为存活角色数，最多三次。"},
	"kurou":   {ID: "kurou", Name: "苦肉", Text: "出牌阶段限一次，你可以弃置一张牌，然后失去 1 点体力。"},
	"zhaxiang": {ID: "zhaxiang", Name: "诈降",
		Text: "锁定技。每当你失去 1 点体力后，你摸三张牌；若在你的回合内，本回合你可以额外使用一张杀，红色杀无距离限制且不能被闪响应。"},
	"fanjian": {ID: "fanjian", Name: "反间", Text: "出牌阶段限一次。展示并交给另一名角色一张手牌，目标选择展示全部手牌并弃置同花色牌，或失去 1 点体力。"},
	"guose":   {ID: "guose", Name: "国色", Text: "你可以将一张方块牌当乐不思蜀使用。"},
	"liuli":   {ID: "liuli", Name: "流离", Text: "每当你成为杀的目标时，你可以弃置一张牌，将此杀转移给你攻击范围内的一名其他角色（不能是杀的使用者）。"},
	"qianxun": {ID: "qianxun", Name: "谦逊", Text: "锁定技。你不能成为其他角色的顺手牵羊、过河拆桥、借刀杀人、乐不思蜀或兵粮寸断的目标。"},
	"lianying": {ID: "lianying", Name: "连营",
		Text: "每当你失去最后一张手牌时，你可以摸一张牌。"},
	"jieyin": {ID: "jieyin", Name: "结姻", Text: "出牌阶段限一次。弃两张手牌，令一名已受伤的其他男性角色与你各回复 1 点体力。"},
	"xiaoji": {ID: "xiaoji", Name: "枭姬", Text: "每当你失去装备区里的一张牌后，你可以摸两张牌。"},

	// 标准包 · 群
	"chuli": {ID: "chuli", Name: "除疠", Text: "出牌阶段限一次。选一至数名势力互不相同的其他角色，弃置你和这些角色各一张牌。弃置黑桃牌者各摸一张。"},
	"jijiu": {ID: "jijiu", Name: "急救", Text: "你的回合外，你可以将一张红色牌当桃使用。"},
	"wushuang": {ID: "wushuang", Name: "无双",
		Text: "锁定技。你使用杀指定目标后，目标须使用两张闪才能抵消；决斗中与你决斗的角色每次须连续打出两张杀。"},
	"liyu":   {ID: "liyu", Name: "利驭", Text: "杀造成伤害后，可以获得受伤角色区域里的一张牌。若取到装备，由受伤角色指定你与另一名角色决斗。否则受伤角色摸一张。"},
	"lijian": {ID: "lijian", Name: "离间", Text: "出牌阶段限一次。弃一张牌并按顺序选择两名其他男性角色。第一名角色对第二名角色发起不能被无懈可击抵消的决斗。"},
	"biyue":  {ID: "biyue", Name: "闭月", Text: "结束阶段开始时，你可以摸一张牌。"},

	// 风包
	"shensu":  {ID: "shensu", Name: "神速", Text: "你可以跳过判定和摸牌，弃置一张装备牌并跳过出牌，或翻面并跳过弃牌。每选择一项，视为使用一张无距离限制的杀。"},
	"jushou":  {ID: "jushou", Name: "据守", Text: "结束阶段，可以翻面并摸四张牌，再选择一张手牌。若选择装备牌则使用它，否则弃置所选牌。"},
	"liegong": {ID: "liegong", Name: "烈弓", Text: "使用杀时，若目标手牌数不小于你的体力，或不大于你的攻击范围，此杀不可被闪响应。"},
	"kuanggu": {ID: "kuanggu", Name: "狂骨", Text: "对距离 1 以内的角色每造成 1 点伤害，受伤时回复 1 点体力，满体力时摸一张牌。"},
	"leiji":   {ID: "leiji", Name: "雷击", Text: "使用闪抵消杀或万箭后自动判定，若为黑桃，对伤害来源造成 2 点雷电伤害。"},
	"guidao":  {ID: "guidao", Name: "鬼道", Text: "判定牌生效前，自动用能改善己方结果的黑色手牌替换之，并获得原判定牌。"},
	"huangtian": {ID: "huangtian", Name: "黄天",
		Text: "主公技。本作不设置主公，本技能不启用。"},
	"hongyan":   {ID: "hongyan", Name: "红颜", Text: "锁定技，你的黑桃牌均视为红桃牌。"},
	"tianxiang": {ID: "tianxiang", Name: "天香", Text: "将受到伤害时，可以弃一张红桃手牌防止伤害并选择另一名角色。令其受到原来源造成的 1 点伤害并按已损失体力摸至多五张牌，或令其失去 1 点体力并获得弃置的牌。"},
	"buqu":      {ID: "buqu", Name: "不屈", Text: "体力降至 0 时自动亮出牌堆顶一张牌置于武将牌上；点数不与既有不屈牌重复便继续存活，体力恢复为正数时将不屈牌放入弃牌堆。"},
	"guhuo":     {ID: "guhuo", Name: "蛊惑", Text: "盖放一张手牌并公开声明要使用的牌。对手可让声明直接生效，也可质疑并翻开底牌。质疑真牌失去 1 点体力，识破假牌摸一张牌；被质疑后仅红桃真牌可继续结算。"},

	// 林包
	"xingshang": {ID: "xingshang", Name: "行殇", Text: "其他角色阵亡时，自动获得其全部手牌和装备。"},
	"fangzhu":   {ID: "fangzhu", Name: "放逐", Text: "受到伤害后，可以令另一名角色翻面并摸等同于你已损失体力值的牌。"},
	"songwei":   {ID: "songwei", Name: "颂威", Text: "主公技。本作不设置主公，本技能不启用。"},
	"duanliang": {ID: "duanliang", Name: "断粮", Text: "将一张黑色基本牌或装备牌当兵粮寸断使用。对手牌数不小于你的角色使用兵粮寸断时无距离限制。"},
	"huoshou":   {ID: "huoshou", Name: "祸首", Text: "锁定技。南蛮入侵对你无效。其他角色使用南蛮入侵时，你代替其成为伤害来源。"},
	"zaiqi":     {ID: "zaiqi", Name: "再起", Text: "已受伤时，摸牌阶段可改为亮出等于已损失体力加一的牌。每张红桃回复 1 点体力，其余牌收入手牌。"},
	"juxiang":   {ID: "juxiang", Name: "巨象", Text: "锁定技，南蛮入侵对你无效；对手使用的南蛮入侵结算后由你获得。"},
	"lieren":    {ID: "lieren", Name: "烈刃", Text: "使用杀造成伤害后自动与对手拼点；若你赢，获得对手一张牌。"},
	"yinghun":   {ID: "yinghun", Name: "英魂", Text: "回合开始时若已受伤，令对手摸一张牌，再随机弃置等同于你已损失体力值的牌。"},
	"haoshi":    {ID: "haoshi", Name: "好施", Text: "摸牌阶段，你可以多摸两张牌。摸完后若手牌超过 5 张，须选一半手牌（向下取整），交给其他存活角色中手牌数最少的一人。若有并列，由你选择其中一人。"},
	"dimeng":    {ID: "dimeng", Name: "缔盟", Text: "出牌阶段限一次，弃置等同于两名其他角色手牌数差的牌（可为装备牌），令这两名角色交换手牌。"},
	"wansha":    {ID: "wansha", Name: "完杀", Text: "锁定技。在你的回合内，发起濒死求桃时只有你和当前濒死者可以用桃。"},
	"weimu":     {ID: "weimu", Name: "帷幕", Text: "锁定技，黑色锦囊牌不能指定你为目标。"},
	"luanwu":    {ID: "luanwu", Name: "乱武", Text: "限定技。出牌阶段，你可以令其他角色依次选择对距离最近的合法目标使用一张杀，或失去 1 点体力。"},
	"jiuchi":    {ID: "jiuchi", Name: "酒池", Text: "可将一张黑桃手牌当酒使用，使本回合下一张杀的伤害 +1。"},
	"roulin":    {ID: "roulin", Name: "肉林", Text: "锁定技，你与女性角色互相使用杀时，须连续使用两张闪才能抵消。"},
	"benghuai":  {ID: "benghuai", Name: "崩坏", Text: "锁定技。结束阶段，若有其他角色的体力值比你低，选择失去 1 点体力或减少 1 点体力上限。"},
	"baonue":    {ID: "baonue", Name: "暴虐", Text: "主公技。本作不设置主公，本技能不启用。"},

	// 火包
	"quhu":    {ID: "quhu", Name: "驱虎", Text: "出牌阶段限一次。与体力比你高的一名角色拼点。若赢，令其对其攻击范围内由你选的一名角色造成 1 点伤害。若没赢，由其对你造成 1 点伤害。"},
	"jieming": {ID: "jieming", Name: "节命", Text: "每受到 1 点伤害后，可以令一名角色将手牌补至其体力上限，最多补到五张。"},
	"qiangxi": {ID: "qiangxi", Name: "强袭", Text: "出牌阶段最多两次，目标不能重复。可以失去 1 点体力或弃一张武器，对所选的另一名角色造成 1 点伤害。"},
	"bazhen":  {ID: "bazhen", Name: "八阵", Text: "锁定技。没有装备防具时视为装备八卦阵。需要打出闪时，你可选择判定，红色视为打出一张闪。"},
	"huoji":   {ID: "huoji", Name: "火计", Text: "出牌阶段，可将一张红色手牌当火攻，对有手牌的对手使用。"},
	"kanpo":   {ID: "kanpo", Name: "看破", Text: "可将一张黑色手牌当无懈可击使用。"},
	"lianhuan": {ID: "lianhuan", Name: "连环",
		Text: "一张梅花手牌可重铸并摸一张牌，也可当铁索连环令一至两名角色切换连环状态。"},
	"niepan": {ID: "niepan", Name: "涅槃", Text: "限定技。自己濒死且轮到自己救援时，你可以弃置手牌、装备区和判定区里的所有牌，解除连环并翻至正面，回复至 3 点体力（不超过体力上限），再摸三张牌。"},
	"tianyi": {ID: "tianyi", Name: "天义", Text: "出牌阶段限一次。拼点获胜后，本回合可多用一张杀且不受距离限制，普通杀可多选一个目标。未获胜则本回合不能使用杀。"},
	"luanji": {ID: "luanji", Name: "乱击", Text: "可将两张相同花色的手牌当万箭齐发使用，对手须打出闪，否则受到 1 点伤害。"},
	"xueyi":  {ID: "xueyi", Name: "血裔", Text: "主公技。本作不设置主公，本技能不启用。"},
	"shuangxiong": {ID: "shuangxiong", Name: "双雄",
		Text: "摸牌阶段可放弃摸牌，判定并获得判定牌；本回合可将与判定牌颜色不同的手牌当决斗使用。"},
	"mashu": {ID: "mashu", Name: "马术", Text: "锁定技。你与其他角色的距离 -1。"},
	"spear": {ID: "spear", Name: "丈八蛇矛", Text: "你可以将两张手牌当杀使用或打出。"},

	// 山包
	"qiaobian": {ID: "qiaobian", Name: "巧变", Text: "可弃一张手牌跳过判定、摸牌、出牌或弃牌阶段。跳过摸牌时可取至多两名角色的各一张手牌。跳过出牌时可移动场上一张牌。"},
	"tuntian":  {ID: "tuntian", Name: "屯田", Text: "回合外失去牌时自动判定，非红桃判定牌置为田。每有一张田，你计算与其他角色的距离减 1。"},
	"zaoxian":  {ID: "zaoxian", Name: "凿险", Text: "觉醒技。自己的准备阶段开始时，若田不少于三张，失去 1 点体力上限并获得急袭。"},
	"jixi":     {ID: "jixi", Name: "急袭", Text: "出牌阶段可以选择一张田当顺手牵羊，对合法目标使用。"},
	"xiangle":  {ID: "xiangle", Name: "享乐", Text: "锁定技，成为杀的目标时，使用者须额外弃置一张基本牌，否则此杀无效；有可弃牌时自动弃置。"},
	"fangquan": {ID: "fangquan", Name: "放权", Text: "出牌阶段可以弃一张手牌并结束出牌，令另一名角色在当前回合结束后立即插入一个额外回合。"},
	"ruoyu":    {ID: "ruoyu", Name: "若愚", Text: "主公技、觉醒技。本作不设置主公，本技能不启用。"},
	"tiaoxin":  {ID: "tiaoxin", Name: "挑衅", Text: "出牌阶段限一次，令一名攻击范围内包含你的角色对你使用一张杀，否则弃置其一张牌。"},
	"zhiji":    {ID: "zhiji", Name: "志继", Text: "觉醒技，回合开始若没有手牌，减 1 点体力上限；受伤时回复 1 点体力，否则摸两张牌，并获得观星。"},
	"guanxing": {ID: "guanxing", Name: "观星", Text: "正常摸牌前自动整理牌堆顶至多五张（不超过存活人数）的牌，优先获得当前可用的牌。"},
	"jiang":    {ID: "jiang", Name: "激昂", Text: "使用红色杀或决斗指定目标后，或成为红色杀或决斗的目标后，自动摸一张牌。"},
	"hunzi":    {ID: "hunzi", Name: "魂姿", Text: "觉醒技，回合开始若体力为 1，减 1 点体力上限并获得英姿和英魂。"},
	"yingzi":   {ID: "yingzi", Name: "英姿", Text: "锁定技，摸牌阶段额外摸一张牌；你的手牌上限等于体力上限。"},
	"zhiba":    {ID: "zhiba", Name: "制霸", Text: "主公技。本作不设置主公，本技能不启用。"},
	"zhijian":  {ID: "zhijian", Name: "直谏", Text: "出牌阶段可将一张装备牌置入一名其他角色的装备区，然后摸一张牌。"},
	"guzheng":  {ID: "guzheng", Name: "固政", Text: "对手弃牌阶段弃牌后，自动将其中一张返还给对手，你获得其余牌。"},
	"beige":    {ID: "beige", Name: "悲歌", Text: "一名角色受到杀的伤害后，自动弃一张手牌并令其判定：红桃回复、方块摸牌、梅花令来源弃牌、黑桃令来源翻面。电脑在己方受到敌方的杀伤害时发动。"},
	"duanchang": {ID: "duanchang", Name: "断肠",
		Text: "锁定技，杀死你的角色失去全部武将技能。"},
	"huashen":  {ID: "huashen", Name: "化身", Text: "开局获得两张化身；回合开始和结束时自动更换化身，并获得其一个非限定、非觉醒、非主公技能。"},
	"xinsheng": {ID: "xinsheng", Name: "新生", Text: "每受到 1 点伤害，随机获得一张新的化身。"},

	// 标准包补充 · 李典
	"xunxun": {ID: "xunxun", Name: "恂恂", Text: "摸牌阶段开始时，你可以放弃摸牌并观看牌堆顶的四张牌：若如此做，你获得其中的两张牌，然后将其余的牌置于牌堆底。本作自动获得其中价值最高的两张。"},
	"wangxi": {ID: "wangxi", Name: "忘隙", Text: "每当你对其他角色造成 1 点伤害后，或你受到其他角色的 1 点伤害后，若该角色存活，你可以与其各摸一张牌。本作自动发动。"},

	// 标准包补充 · 华雄、袁术、公孙瓒
	"yaowu": {ID: "yaowu", Name: "耀武", Text: "锁定技。每当你受到红色【杀】的伤害时，伤害来源选择一项：回复 1 点体力，或摸一张牌。本作由伤害来源自动选择：已受伤则回复，否则摸牌。"},
	"qiaomeng": {ID: "qiaomeng", Name: "趫猛",
		Text: "每当你的杀造成伤害后，可弃置受伤角色区域里的一张牌，系统优先选坐骑。若弃的是坐骑，则获得之。"},
	"yicong": {ID: "yicong", Name: "义从", Text: "锁定技。你计算与其他角色的距离减 1。你的体力不大于 2 时，其他角色计算与你的距离另加 1。"},

	// SP
	"chongzhen": {ID: "chongzhen", Name: "冲阵", Text: "每当你发动「龙胆」使用或打出一张手牌时，你可以获得对方的一张手牌。本作自动发动。"},

	// 界限突破 · 标准包
	"paoxiao_jie":   {ID: "paoxiao_jie", Name: "咆哮", Text: "锁定技。你使用【杀】无次数限制。当你使用的【杀】被抵消后，你本回合下一次【杀】造成的伤害 +1。"},
	"jianxiong_jie": {ID: "jianxiong_jie", Name: "奸雄", Text: "当你受到伤害后，你可以摸一张牌，并获得造成此伤害的牌。"},
	"fankui_jie":    {ID: "fankui_jie", Name: "反馈", Text: "每受到 1 点伤害后，可以获得伤害来源的一张牌。"},
	"tishen_jie":    {ID: "tishen_jie", Name: "替身", Text: "限定技。准备阶段，你可以回复至体力上限，并摸等同于回复体力值的牌。"},
	"biyue_jie":     {ID: "biyue_jie", Name: "闭月", Text: "结束阶段，若你没有手牌，你可以摸两张牌，否则你可以摸一张牌。"},
	"luoshen_jie":   {ID: "luoshen_jie", Name: "洛神", Text: "准备阶段，你可以判定，若结果为黑色，你获得此牌，然后你可以重复此流程。以此法获得的牌本回合不计入手牌上限。"},
	"guicai_jie":    {ID: "guicai_jie", Name: "鬼才", Text: "当一张判定牌生效前，你可以用一张牌（手牌或装备）代替之。"},
	"yaowu_jie":     {ID: "yaowu_jie", Name: "耀武", Text: "锁定技。当你受到伤害时，若造成伤害的牌为红色，伤害来源摸一张牌；否则你摸一张牌。"},
	"shizhan":       {ID: "shizhan", Name: "势斩", Text: "出牌阶段限两次，你可以令一名其他角色视为对你使用一张【决斗】。"},
	"zhiheng_jie":   {ID: "zhiheng_jie", Name: "制衡", Text: "出牌阶段限一次，你可以弃置任意张牌，然后摸等量张牌；若你以此法弃置了所有手牌，你额外摸一张牌。"},
	"tuxi_jie":      {ID: "tuxi_jie", Name: "突袭", Text: "摸牌阶段，你可以少摸任意张牌并获得等量其他角色的各一张手牌。"},

	// 一将成名 · 官方技能
	"jueqing":  {ID: "jueqing", Name: "绝情", Text: "锁定技，你即将造成的伤害视为失去体力。"},
	"shangshi": {ID: "shangshi", Name: "伤逝", Text: "当你的手牌数小于X后，你可以将手牌摸至X张。（X为你已损失体力值）"},
	"xuanfeng": {ID: "xuanfeng", Name: "旋风", Text: "当你于弃牌阶段弃置过至少两张牌，或失去装备区里的牌后，你可以弃置至多两名其他角色共计至多两张牌。"},
	"luoying":  {ID: "luoying", Name: "落英", Text: "当其他角色的梅花牌因弃置或判定而置入弃牌堆后，你可以获得其中任意张牌。"},
	"jiushi":   {ID: "jiushi", Name: "酒诗", Text: "你可以将武将牌翻至背面，视为使用一张【酒】。当你受到伤害时，若你的武将牌背面朝上，你可以于受到此伤害后翻至正面。"},
	"qianxi":   {ID: "qianxi", Name: "潜袭", Text: "准备阶段，你可以摸一张牌并弃置一张牌，然后令距离为1的一名角色本回合不能使用或打出与你弃置牌颜色相同的手牌。"},
	"wuyan":    {ID: "wuyan", Name: "无言", Text: "锁定技，防止你使用和受到的锦囊牌造成的伤害。"},
	"jujian":   {ID: "jujian", Name: "举荐", Text: "结束阶段，你可以弃置一张非基本牌并令一名其他角色选择一项：1.摸两张牌；2.回复1点体力；3.复原其武将牌。本作自动发动并优先选择队友。"},
	"shiyong":  {ID: "shiyong", Name: "恃勇", Text: "锁定技，当你受到红色【杀】或【酒】【杀】造成的伤害后，你减少1点体力上限。"},
	"pojun":    {ID: "pojun", Name: "破军", Text: "当你于出牌阶段使用【杀】指定目标后，你可以将其至多X张牌移出游戏直到回合结束（X为其体力值）。"},
	"jiangchi": {ID: "jiangchi", Name: "将驰", Text: "摸牌阶段结束时，你可以选择一项：1.摸一张牌，本回合不能使用或打出【杀】且【杀】不计入手牌上限；2.弃置一张牌，本回合使用【杀】的限制次数+1且无距离限制。"},
	"yaoming":  {ID: "yaoming", Name: "邀名", Text: "每回合限一次，当你造成或受到伤害后，你可以选择一项：1.弃置手牌数大于你的一名角色一张手牌；2.令手牌数小于你的一名角色摸一张牌。"},
	"zishou":   {ID: "zishou", Name: "自守", Text: "摸牌阶段，你可以多摸X张牌（X为全场势力数），然后防止你本回合对其他角色造成的伤害。"},
	"zongshi":  {ID: "zongshi", Name: "宗室", Text: "锁定技，全场每有一个势力，你的手牌上限便+1。"},
	"jingce":   {ID: "jingce", Name: "精策", Text: "你每于回合内使用一种花色的手牌，本回合手牌上限便+1。出牌阶段结束时，你可以摸X张牌（X为你本回合使用过牌的类型数）。"},
	"quanji":   {ID: "quanji", Name: "权计", Text: "当你受到1点伤害后，你可以摸一张牌，然后将一张手牌置于你的武将牌上，称为「权」。你每有一张「权」，你的手牌上限便+1。"},
	"zili":     {ID: "zili", Name: "自立", Text: "觉醒技，准备阶段，若你「权」的数量大于等于3，你回复1点体力或摸两张牌，然后减少1点体力上限，获得「排异」。"},
	"paiyi":    {ID: "paiyi", Name: "排异", Text: "出牌阶段限一次，可将一张「权」放入弃牌堆，再令一名角色摸两张牌。若此后其手牌多于你，你对其造成1点伤害。"},

	// 风林火山 · 官方技能补充
	"yongsi":  {ID: "yongsi", Name: "庸肆", Text: "锁定技，摸牌阶段，你多摸X张牌；弃牌阶段开始时，你弃置X张牌。（X为全场势力数）"},
	"weidi":   {ID: "weidi", Name: "伪帝", Text: "锁定技，你视为拥有主公的主公技。本作不设置主公，本技能不启用。"},
	"jiewei":  {ID: "jiewei", Name: "解围", Text: "你可以将装备区里的牌当【无懈可击】使用。当你从背面翻至正面时，你可以弃置一张牌，然后移动场上一张牌。"},
	"qimou":   {ID: "qimou", Name: "奇谋", Text: "限定技，出牌阶段，你可以失去任意点体力，然后你本回合计算与其他角色的距离-X且使用【杀】的限制次数+X（X为你以此法失去的体力值）。"},
	"fenji":   {ID: "fenji", Name: "奋激", Text: "当一名角色的手牌被弃置或获得后，你可以失去1点体力令其摸两张牌。"},
	"jiezhi":  {ID: "jiezhi", Name: "截辎", Text: "锁定技，当其他角色跳过摸牌阶段后，你摸一张牌。"},
	"jianchu": {ID: "jianchu", Name: "鞬出", Text: "当你使用【杀】指定目标后，你可以弃置其一张牌，若弃置牌为：装备牌，其不能抵消此【杀】；非装备牌，其获得此【杀】。"},

	"xianzhen": {ID: "xianzhen", Name: "陷阵", Text: "出牌阶段限一次，与一名角色拼点。赢：本回合对其用牌无距离和次数限制且无视防具，使用【杀】或普通锦囊仅指定一个目标时可额外指定其。未赢：本回合不能使用【杀】，手牌中的【杀】不计入手牌上限。"},
	"jinjiu":   {ID: "jinjiu", Name: "禁酒", Text: "锁定技，你的【酒】视为【杀】。"},
	"mingce":   {ID: "mingce", Name: "明策", Text: "出牌阶段限一次，交给一名其他角色一张【杀】或装备牌。其选择摸一张牌，或视为对其攻击范围内你指定的另一名角色使用【杀】。"},
	"zhichi":   {ID: "zhichi", Name: "智迟", Text: "锁定技，回合外受到伤害后，本回合【杀】和普通锦囊牌对你无效。"},
	"sanyao":   {ID: "sanyao", Name: "散谣", Text: "出牌阶段各限一次，弃置一张牌，对一名全场体力值最高或手牌数最多的角色造成 1 点伤害。"},
	"zhiman":   {ID: "zhiman", Name: "制蛮", Text: "对其他角色造成伤害前，可以防止此次伤害，随后获得其区域里的一张牌。"},
	"ganlu":    {ID: "ganlu", Name: "甘露", Text: "出牌阶段限一次，交换两名角色装备区里的牌。两者装备数量之差不超过你已损失的体力值，且至少一方有装备。"},
	"buyi":     {ID: "buyi", Name: "补益", Text: "一名角色进入濒死时，可以展示其一张手牌。若为非基本牌，其弃置之并回复 1 点体力。"},
	"zhenjun":  {ID: "zhenjun", Name: "镇军", Text: "准备阶段，可以弃置一名角色 X 张手牌或装备（X 为其手牌数减体力值，至少为 1）。按其中非装备牌的数量，你选择弃置等量牌，或令其摸等量牌。"},
	"qice":     {ID: "qice", Name: "奇策", Text: "出牌阶段限一次，将所有手牌当一张普通锦囊牌使用。"},
	"zhiyu":    {ID: "zhiyu", Name: "智愚", Text: "受到伤害后，可以摸一张牌并展示全部手牌。若颜色相同，伤害来源弃置一张手牌。"},
	"dangxian": {ID: "dangxian", Name: "当先", Text: "锁定技，回合开始时执行一个额外的出牌阶段。"},
	"fuli":     {ID: "fuli", Name: "伏枥", Text: "限定技，自己濒死时，可以将体力回复至场上存活角色的势力数并翻面。"},
	"anxu":     {ID: "anxu", Name: "安恤", Text: "出牌阶段限一次，令手牌较少的一名其他角色选择、展示并获得手牌较多的一名其他角色的一张手牌。若不是黑桃，你摸一张牌。"},
	"zhuiyi":   {ID: "zhuiyi", Name: "追忆", Text: "阵亡时，可以令除击杀者外的一名存活角色摸三张牌并回复 1 点体力。"},
	"lihuo":    {ID: "lihuo", Name: "疠火", Text: "可以将普通【杀】当火【杀】使用。若这张转化的牌造成过伤害，整张牌结算完后你失去 1 点体力。你使用火【杀】时可额外指定一名目标。"},
	"chunlao":  {ID: "chunlao", Name: "醇醪", Text: "结束阶段，若没有「醇」，可以将任意张手牌中的【杀】置于武将牌上成为「醇」。一名角色处于濒死状态时，可以移去一张「醇」令其视为使用【酒】。"},
	"gongqi":   {ID: "gongqi", Name: "弓骑", Text: "出牌阶段限一次，弃置一张牌令本回合攻击范围无限。若弃置的是装备牌，可以再弃置一名其他角色的一张牌。"},
	"jiefan":   {ID: "jiefan", Name: "解烦", Text: "限定技。出牌阶段，你可以选择一名角色。攻击范围内包含其的角色依次选择弃置一张武器牌，或令其摸一张牌。"},

	"chengxiang":       {ID: "chengxiang", Name: "称象", Text: "受到伤害后，可亮出牌堆顶四张牌，获得点数和不大于 13 的任意张。"},
	"renxin":           {ID: "renxin", Name: "仁心", Text: "一名体力为 1 的其他角色受到伤害时，可弃置一张装备牌并翻面，防止此次伤害。"},
	"junxing":          {ID: "junxing", Name: "峻刑", Text: "出牌阶段限一次，弃置任意张手牌并选择一名其他角色。其弃置一张类别均不同的手牌，或翻面并摸等量牌。"},
	"yuce":             {ID: "yuce", Name: "御策", Text: "受到伤害后，可展示一张手牌。伤害来源弃置一张类别不同的手牌，或令你回复一点体力。"},
	"longyin":          {ID: "longyin", Name: "龙吟", Text: "角色在其出牌阶段用【杀】时，可弃置一张牌使此杀不计次数。若为红色，再摸一张牌。"},
	"qiaoshuo":         {ID: "qiaoshuo", Name: "巧说", Text: "出牌阶段开始时可拼点。赢：下一次用牌可增减一个目标；未赢：本回合不能使用锦囊牌。"},
	"zongshi_jianyong": {ID: "zongshi_jianyong", Name: "纵适", Text: "拼点赢时可获得点数较小的拼点牌；未赢时可获得自己的拼点牌。"},
	"xiansi":           {ID: "xiansi", Name: "陷嗣", Text: "准备阶段，可把至多两名角色各一张手牌或装备置为「逆」。其他角色可移去两张「逆」对你使用一张【杀】。"},
	"duodao":           {ID: "duodao", Name: "夺刀", Text: "其他角色使用【杀】对你造成伤害后，可弃置一张牌获得其已装备武器。"},
	"anjian":           {ID: "anjian", Name: "暗箭", Text: "锁定技，你用【杀】造成伤害时，若你不在目标的攻击范围内，伤害 +1。"},
	"zongxuan":         {ID: "zongxuan", Name: "纵玄", Text: "你的牌因弃置而置入弃牌堆后，可将其中任意张依次置于牌堆顶。"},
	"zhiyan":           {ID: "zhiyan", Name: "直言", Text: "结束阶段，可令一名角色摸牌并展示。若为装备牌，其使用之并回复一点体力。"},
	"danshou":          {ID: "danshou", Name: "胆守", Text: "出牌阶段第 X 次发动时弃置 X 张牌并选攻击范围内的一名其他角色。依次为弃置其一张牌、其交给你一张牌、造成一点伤害、双方各摸两张牌。"},
	"zhuikong":         {ID: "zhuikong", Name: "惴恐", Text: "其他角色回合开始时，若你已受伤且双方都有手牌，可与其拼点。若你赢，其本回合只能对自己使用牌。若你没赢，其本回合到你的距离视为 1。"},
	"qiuyuan":          {ID: "qiuyuan", Name: "求援", Text: "成为【杀】的目标时，可令另一名角色交给你一张【闪】，或也成为此杀的目标。"},
	"mieji":            {ID: "mieji", Name: "灭计", Text: "出牌阶段限一次，将一张黑色锦囊置于牌堆顶。目标弃置一张锦囊，或弃置两张非锦囊。"},
	"juece":            {ID: "juece", Name: "绝策", Text: "结束阶段，可对一名没有手牌的其他角色造成一点伤害。"},
	"fencheng":         {ID: "fencheng", Name: "焚城", Text: "限定技。出牌阶段，你可以令其他角色依次弃置比上一位更多的牌，或受到两点火焰伤害。"},
	"enyuan":           {ID: "enyuan", Name: "恩怨", Text: "从其他角色获得至少两张牌后，可令其摸一张牌。每受到一点伤害后，可令伤害来源交你一张手牌或失去一点体力。"},
	"xuanhuo":          {ID: "xuanhuo", Name: "眩惑", Text: "摸牌阶段可改为令另一名角色摸两张牌。其视为对你选定的目标出杀，或交给你两张牌。"},

	"zhenlie":   {ID: "zhenlie", Name: "贞烈", Text: "成为【杀】或普通锦囊牌的目标后，可失去一点体力令此牌对你无效，再弃置来源一张牌。"},
	"miji":      {ID: "miji", Name: "秘计", Text: "结束阶段，可摸等同已损失体力的牌，再将等量手牌交给其他角色。"},
	"fuhun":     {ID: "fuhun", Name: "父魂", Text: "可将两张手牌当【杀】使用或打出。若在你的出牌阶段因此造成伤害，本回合获得武圣与咆哮。"},
	"sidi":      {ID: "sidi", Name: "司敌", Text: "他人出牌阶段开始时，可弃一张颜色与己方装备重合的非基本牌，禁其用同色牌。其本阶段未使用杀时，视为对其使用一张杀。"},
	"shenduan":  {ID: "shenduan", Name: "慎断", Text: "黑色基本牌因弃置进入弃牌堆后，可当无距离限制的兵粮寸断使用。"},
	"yonglve":   {ID: "yonglve", Name: "勇略", Text: "其他角色判定阶段开始时，可弃其判定区一张牌并视为使用杀。此杀未造成伤害时，摸一张牌。"},
	"pindi":     {ID: "pindi", Name: "品第", Text: "每阶段各牌类别及目标限一次，弃一张牌，令另一角色按本回合发动次数摸牌或弃牌。若其受伤，你横置。"},
	"faen":      {ID: "faen", Name: "法恩", Text: "角色翻至正面或横置后，可令其摸一张牌。"},
	"benxi":     {ID: "benxi", Name: "奔袭", Text: "回合内每使用一张牌，到其他角色的距离减一。若对其他角色距离均为 1，单目标杀或普通锦囊可依次加上最多两项效果。"},
	"zhongyong": {ID: "zhongyong", Name: "忠勇", Text: "使用【杀】结算后，可将此杀或响应的闪交给其他角色。其中有红牌时，其可向你攻击范围内的角色使用杀。"},
	"qiangshi":  {ID: "qiangshi", Name: "强识", Text: "出牌阶段开始时可展示他人一张手牌。本阶段用同类牌时，可以摸一张牌。"},
	"xiantu":    {ID: "xiantu", Name: "献图", Text: "他人出牌阶段开始时，可摸两张牌再交其两张牌。若其该阶段未杀死角色，你失去一点体力。"},
	"zenhui":    {ID: "zenhui", Name: "谮毁", Text: "出牌阶段限一次，单目标杀或黑色普通锦囊可令另一个合法目标交牌并代替你用牌，或成为额外目标。"},
	"jiaojin":   {ID: "jiaojin", Name: "骄矜", Text: "男性角色对你造成伤害时，可弃置一张装备牌令伤害减一。"},
	"fenli":     {ID: "fenli", Name: "奋励", Text: "手牌数、体力、装备数分别为全场最多时，可以分别跳过摸牌、出牌、弃牌阶段。跳过弃牌需有装备。"},
	"pingkou":   {ID: "pingkou", Name: "平寇", Text: "回合结束后，本回合每跳过一个阶段，可对一名其他角色造成一点伤害。"},
	"shenxing":  {ID: "shenxing", Name: "慎行", Text: "出牌阶段可弃两张牌，然后摸一张牌。"},
	"bingyi":    {ID: "bingyi", Name: "秉壹", Text: "每阶段限一次，弃牌后可展示全部手牌。颜色相同则你与至多等同手牌数的其他角色各摸一张。"},
	"jianying":  {ID: "jianying", Name: "渐营", Text: "出牌阶段使用的牌与上一张点数或花色相同时，可摸一张牌。"},
	"shibei":    {ID: "shibei", Name: "矢北", Text: "锁定技，每回合首次受到伤害后回复一点体力。该回合再次受到伤害后失去一点体力。"},
	"qieting":   {ID: "qieting", Name: "窃听", Text: "他人回合结束后，若其未对其他角色使用过牌，可摸一张牌或将其一张装备移入你的装备区。"},
	"xianzhou":  {ID: "xianzhou", Name: "献州", Text: "限定技。出牌阶段，你可以将全部装备交给一名其他角色。其选择令你按装备数回复体力，或对攻击范围内至多等量角色各造成一点伤害。"},

	"huituo":    {ID: "huituo", Name: "恢拓", Text: "受伤后可令一名角色判定，红色回复一点体力，黑色摸等同伤害值的牌。"},
	"mingjian":  {ID: "mingjian", Name: "明鉴", Text: "出牌阶段限一次，交给一名其他角色所有手牌。其下回合手牌上限和杀次数各加一。"},
	"xingshuai": {ID: "xingshuai", Name: "兴衰", Text: "主公技。本作各模式无主公。"},
	"qianju":    {ID: "qianju", Name: "千驹", Text: "锁定技，每损失一点体力，你到其他角色的距离减一。"},
	"qingxi":    {ID: "qingxi", Name: "倾袭", Text: "用杀造成伤害前可令目标弃置等同武器攻击范围的手牌并弃掉你的武器，否则此伤害加一。"},
	"huomo":     {ID: "huomo", Name: "活墨", Text: "可将一张黑色非基本牌置于牌堆顶，视为使用本回合未使用过牌名的一张基本牌。"},
	"zuoding":   {ID: "zuoding", Name: "佐定", Text: "其他角色的出牌阶段，在尚未造成伤害时使用黑桃牌，可以令其中一名目标摸一张牌。"},
	"zhanjue":   {ID: "zhanjue", Name: "战绝", Text: "可将所有手牌当决斗使用。决斗造成伤害后你与受伤角色各摸一张，你本阶段因此摸满两张即失效。"},
	"qinwang":   {ID: "qinwang", Name: "勤王", Text: "主公技。本作各模式无主公。"},
	"qiaoshi":   {ID: "qiaoshi", Name: "樵拾", Text: "他人结束阶段，若你与其手牌数相等，可与其各摸一张。"},
	"yanyu":     {ID: "yanyu", Name: "燕语", Text: "出牌阶段可以重铸杀。本阶段重铸过至少两次时，可令一名男性角色摸两张牌。"},
	"wurong":    {ID: "wurong", Name: "怃戎", Text: "出牌阶段限一次，与另一名角色同时展示手牌。你亮杀且对方未亮闪则弃此牌造成伤害，你未亮杀而对方亮闪则弃此牌获得其一张牌。"},
	"shizhi":    {ID: "shizhi", Name: "矢志", Text: "锁定技，体力为 1 时，你的闪视为杀。"},
	"yanzhu":    {ID: "yanzhu", Name: "宴诛", Text: "出牌阶段限一次，令另一名角色弃置一张牌，或交给你全部装备并令你失去宴诛、修改兴学。"},
	"xingxue":   {ID: "xingxue", Name: "兴学", Text: "结束阶段可令至多等于你体力值的角色各摸一张并置一张牌于牌堆顶。失去宴诛后以体力上限计。"},
	"zhaofu":    {ID: "zhaofu", Name: "诏缚", Text: "主公技。本作各模式无主公。"},
	"anguo":     {ID: "anguo", Name: "安国", Text: "出牌阶段限一次，目标若是手牌、体力、装备数量的最低者，分别摸牌、回血、随机使用装备。其未满足而你满足的效果由你执行。"},
	"huaiyi":    {ID: "huaiyi", Name: "怀异", Text: "出牌阶段限一次，展示手牌并弃置一种颜色的牌，按弃牌数从至多等量的其他角色各获得一张。获得至少两张后失去一点体力。"},
	"jigong":    {ID: "jigong", Name: "急攻", Text: "出牌阶段开始时，可摸两张牌。本回合手牌上限改为本阶段造成的伤害值。"},
	"shifei":    {ID: "shifei", Name: "饰非", Text: "需使用或打出闪时，可令回合角色摸一张。如果其并非手牌唯一最多，弃置手牌最多者的一张牌，视为打出闪。"},

	"jiaozhao": {ID: "jiaozhao", Name: "矫诏", Text: "出牌阶段限一次，展示一张手牌并令最近的其他角色声明一种基本牌。本回合可将展示牌当声明牌使用，目标不能是自己。"},
	"danxin":   {ID: "danxin", Name: "殚心", Text: "受到伤害后可摸一张牌，或依次升级矫诏的声明范围和声明者。"},
	"duliang":  {ID: "duliang", Name: "督粮", Text: "出牌阶段限一次，获得另一名角色一张手牌。可令其获得牌堆顶两张中的基本牌，或下回合摸牌时多摸一张。"},
	"fulin":    {ID: "fulin", Name: "腹鳞", Text: "锁定技，本回合获得的牌不计入手牌上限。"},
	"kuangbi":  {ID: "kuangbi", Name: "匡弼", Text: "出牌阶段限一次，令另一名角色选择至多三张牌作为匡弼。你下回合开始时获得这些牌，该角色摸等量牌。"},
	"zhige":    {ID: "zhige", Name: "止戈", Text: "出牌阶段限一次，手牌数大于体力时，可令攻击范围内包含你的角色使用一张杀，或交给你装备区的一张牌。"},
	"zongzuo":  {ID: "zongzuo", Name: "宗祚", Text: "锁定技，开局按场上势力数增加体力上限及体力。一个势力最后一人阵亡时，减少一点体力上限。"},
	"jishe":    {ID: "jishe", Name: "极奢", Text: "出牌阶段手牌上限大于零时，可摸一张并令本回合手牌上限减一。结束阶段若没有手牌，可按体力数选择角色横置。"},
	"lianhuo":  {ID: "lianhuo", Name: "链祸", Text: "锁定技，自身作为连环传导起点而受到火焰伤害时，伤害加一。"},
	"guizao":   {ID: "guizao", Name: "瑰藻", Text: "弃牌阶段弃置至少两张且花色均不同，可摸一张牌或回复一点体力。"},
	"jiyu":     {ID: "jiyu", Name: "讥谀", Text: "出牌阶段，每名目标限一次。若你有可用手牌，令其弃一张手牌，你本回合禁止使用同花色牌。若为黑桃，其失去一点体力，你翻面。"},
	"qinqing":  {ID: "qinqing", Name: "寝情", Text: "需以主公为参照。本作各模式无主公。"},
	"huisheng": {ID: "huisheng", Name: "贿生", Text: "受到他人伤害时，可私下向来源展示牌。其可取得一张以防止伤害，或弃置等量牌。前者成功后你本局不能再对其发动。"},
	"taoluan":  {ID: "taoluan", Name: "滔乱", Text: "无人濒死时可将一张牌当任意基本牌或普通锦囊使用，各牌名限一次。随后一名角色交给你一张异类别的牌，否则你失去一点体力且本回合技能失效。"},

	"zhongjian": {ID: "zhongjian", Name: "忠鉴", Text: "展示你和目标的手牌，按颜色相同、点数相同分别结算奖励与次数。两者都不符时手牌上限减一。"},
	"caishi":    {ID: "caishi", Name: "才识", Text: "摸牌阶段开始时，可令手牌上限加一，或回复一点体力并在本回合禁止对自己用牌。"},
	"fumian":    {ID: "fumian", Name: "福绵", Text: "准备阶段，可增加摸牌数量或给一张红色基本牌、普通锦囊增加目标。换选另一项时数量加一。"},
	"daiyan":    {ID: "daiyan", Name: "怠宴", Text: "结束阶段，可令一名其他角色获得牌堆中一张红桃基本牌。上回合也以此法选择过此人时，其失去一点体力。"},
	"wengua":    {ID: "wengua", Name: "问卦", Text: "每名角色出牌阶段限一次，可交给徐氏一张牌。徐氏可将其置顶或置底，双方各从相反一端摸一张。"},
	"fuzhu":     {ID: "fuzhu", Name: "伏诛", Text: "男性角色结束阶段，若牌堆剩余不超过你体力的十倍，可依次对其使用牌堆里的杀，至多等于游戏人数。然后洗牌。"},
	"shouxi":    {ID: "shouxi", Name: "守玺", Text: "成为杀的目标后，可声明本局未声明过的非装备牌。使用者选择弃相应牌并获得你的一张牌，或令此杀对你无效。"},
	"huimin":    {ID: "huimin", Name: "惠民", Text: "结束阶段，可按手牌少于体力的角色数摸牌，再展示等量手牌，由这些角色从你指定的席位起依次各取一张。"},
	"qingxian":  {ID: "qingxian", Name: "清弦", Text: "伤后或回血后，无濒死时可令伤害来源或另一名角色选择扣血并随机装备，或回血并弃装备。若该牌是梅花，你摸一张。"},
	"juexiang":  {ID: "juexiang", Name: "绝响", Text: "阵亡时，可令另一名角色随机获得四种弦技之一，并令其下回合前免于被其他角色的梅花牌指定。"},
	"jianzheng": {ID: "jianzheng", Name: "谏征", Text: "他人出杀时，若你在使用者的攻击范围内，可将一张手牌置顶以取消原目标。非黑色杀改为你承受。"},
	"zhuandui":  {ID: "zhuandui", Name: "专对", Text: "你出杀或成为杀的目标后，可与另一方拼点。进攻时赢使其不能响应，防守时赢令此杀无效。"},
	"tianbian":  {ID: "tianbian", Name: "天辩", Text: "拼点时可使用牌堆顶，红桃拼点牌视为 K。"},
	"funan":     {ID: "funan", Name: "复难", Text: "其他角色响应你使用的牌时，可令其获得原牌且本回合不能使用或打出，并获得其响应牌。"},
	"jiexun":    {ID: "jiexun", Name: "诫训", Text: "结束阶段，可令其他角色按场上方块牌数摸牌，再按你此前发动次数弃牌。若因此失去所有牌，你失去诫训并升级复难。"},
	"bizhuan":   {ID: "bizhuan", Name: "辟撰", Text: "你使用黑桃牌或成为其他角色的黑桃牌目标后，可将一张牌堆顶牌作为书。书至多四张，各增加一点手牌上限。"},
	"tongbo":    {ID: "tongbo", Name: "通博", Text: "摸牌结束后，可用牌替换等量书。书包含全部四种花色时，交给任意名其他角色。"},
	"jixian":    {ID: "jixian", Name: "激弦", Text: "受伤后可令伤害来源失去一点体力并随机装备。"},
	"liexian":   {ID: "liexian", Name: "烈弦", Text: "回复体力后可令一名其他角色失去一点体力并随机装备。"},
	"rouxian":   {ID: "rouxian", Name: "柔弦", Text: "受伤后可令伤害来源回复一点体力并弃置一张装备。"},
	"hexian":    {ID: "hexian", Name: "和弦", Text: "回复体力后可令一名其他角色回复一点体力并弃置一张装备。"},
}

func general(id, name, pack, kingdom, gender string, hp int, ids ...string) roleInfo {
	skills := make([]skillInfo, 0, len(ids))
	for _, skillID := range ids {
		skills = append(skills, skillCatalog[skillID])
	}
	artRole := ""
	if id == "jie_lvmeng" {
		artRole = "lvmeng"
	}
	return roleInfo{ID: id, Name: name, Pack: pack, Kingdom: kingdom, Gender: gender, HP: hp,
		Skills: skills, Skins: roleSkins[cmp.Or(artRole, id)], ArtRole: artRole}
}

func hasSkin(id, key string) bool {
	role := roleByID(id)
	return role != nil && slices.ContainsFunc(role.Skins, func(skin skinInfo) bool { return skin.Key == key })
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
	general("lidian", "李典", "standard", "wei", "male", 3, "xunxun", "wangxi"),
	// 标准包 · 蜀
	general("liubei", "刘备", "standard", "shu", "male", 4, "rende", "jijiang"),
	general("guanyu", "关羽", "standard", "shu", "male", 4, "wusheng", "yijue"),
	general("zhangfei", "张飞", "standard", "shu", "male", 4, "paoxiao", "tishen"),
	general("zhugeliang", "诸葛亮", "standard", "shu", "male", 3, "guanxing", "kongcheng"),
	general("zhaoyun", "赵云", "standard", "shu", "male", 4, "longdan"),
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
	general("huaxiong", "华雄", "standard", "qun", "male", 6, "yaowu"),
	general("gongsunzan", "公孙瓒", "standard", "qun", "male", 4, "qiaomeng", "yicong"),

	// 界限突破
	general("jie_zhaoyun", "界赵云", "jie", "shu", "male", 4, "yajiao_jie", "longdan_jie"),
	general("jie_caocao", "界曹操", "jie", "wei", "male", 4, "jianxiong_jie2", "hujia_jie"),
	general("jie_simayi", "界司马懿", "jie", "wei", "male", 3, "fankui_jie2", "guicai_jie"),
	general("jie_zhangliao", "界张辽", "jie", "wei", "male", 4, "tuxi_jie"),
	general("jie_zhenji", "界甄姬", "jie", "wei", "female", 3, "qingguo", "luoshen_jie2"),
	general("jie_zhangfei", "界张飞", "jie", "shu", "male", 4, "tishen_jie", "paoxiao_jie2"),
	general("jie_sunquan", "界孙权", "jie", "wu", "male", 4, "zhiheng_jie", "jiuyuan_jie"),
	general("jie_lvmeng", "界吕蒙", "jie", "wu", "male", 4, "keji_jie", "qinxue_jie", "botu"),
	general("jie_diaochan", "界貂蝉", "jie", "qun", "female", 3, "lijian", "biyue_jie2"),
	general("jie_huaxiong", "界华雄", "jie", "qun", "male", 6, "yaowu_jie", "shizhan"),
	// SP
	general("sp_zhaoyun", "SP赵云", "sp", "qun", "male", 3, "longdan", "sp_chongzhen"),

	// 风包
	general("xiahouyuan", "夏侯渊", "wind", "wei", "male", 4, "shensu"),
	general("caoren", "曹仁", "wind", "wei", "male", 4, "jushou", "jiewei"),
	general("yuanshu", "袁术", "wind", "qun", "male", 4, "yongsi", "weidi"),
	general("huangzhong", "黄忠", "wind", "shu", "male", 4, "liegong"),
	general("weiyan", "魏延", "wind", "shu", "male", 4, "kuanggu", "qimou"),
	general("zhangjiao", "张角", "wind", "qun", "male", 3, "leiji", "guidao", "huangtian"),
	general("xiaoqiao", "小乔", "wind", "wu", "female", 3, "hongyan", "tianxiang"),
	general("zhoutai", "周泰", "wind", "wu", "male", 4, "buqu", "fenji"),
	general("yuji", "于吉", "wind", "qun", "male", 3, "guhuo"),
	// 林包
	general("caopi", "曹丕", "woods", "wei", "male", 3, "xingshang", "fangzhu", "songwei"),
	general("xuhuang", "徐晃", "woods", "wei", "male", 4, "duanliang", "jiezhi"),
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
	general("pangde", "庞德", "fire", "qun", "male", 4, "jianchu", "mashu"),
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

var draftSkillGrants = map[string]struct {
	when string
	ids  []string
}{
	"zaoxian":      {"觉醒后获得", []string{"jixi"}},
	"zaoxian_jie":  {"觉醒后获得", []string{"jixi"}},
	"zhiji":        {"觉醒后获得", []string{"guanxing"}},
	"zhiji_jie":    {"觉醒后获得", []string{"guanxing"}},
	"hunzi":        {"觉醒后获得", []string{"yingzi", "yinghun"}},
	"hunzi_jie":    {"觉醒后获得", []string{"yingzi", "yinghun"}},
	"qinxue":       {"觉醒后获得", []string{"gongxin"}},
	"qinxue_jie":   {"觉醒后获得", []string{"gongxin"}},
	"zili":         {"觉醒后获得", []string{"paiyi"}},
	"zili_jie":     {"觉醒后获得", []string{"paiyi_jie"}},
	"qianxin_jie":  {"觉醒后获得", []string{"jianyan_jie"}},
	"sp_fanxiang":  {"觉醒后获得", []string{"xiaoji"}},
	"sp_aige":      {"觉醒后获得", []string{"sp_zhubei"}},
	"sp_danqi":     {"觉醒后获得", []string{"mashu", "sp_nuzhan"}},
	"sp_fengliang": {"结算后获得", []string{"tiaoxin_jie"}},
	"sp_songsang":  {"发动后获得", []string{"sp_zhanji"}},
	"sp_manwang":   {"结算第一项时获得", []string{"sp_panqin"}},
	"fuhun":        {"满足条件后本回合获得", []string{"wusheng", "paoxiao"}},
	"fuhun_jie":    {"满足条件后本回合获得", []string{"wusheng", "paoxiao"}},
	"sp_linglong":  {"无宝物时拥有", []string{"qicai"}},
	"niepan_jie":   {"发动后选择一项获得", []string{"bazhen", "huoji_jie", "kanpo_jie"}},
	"guhuo_jie":    {"的真牌被质疑时，由质疑者获得", []string{"chanyuan_jie"}},
	"juexiang":     {"发动后，目标随机获得一项", []string{"jixian", "liexian", "rouxian", "hexian"}},
	"tianhou":      {"按展示牌的花色授予目标一项", []string{weatherSkills[heart], weatherSkills[diamond], weatherSkills[spade], weatherSkills[club]}},
	"shilun":       {"随机给出候选，选择一项临时获得", assessmentPools["play"]},
	"zhuoming":     {"按伤害时机随机给出候选，由目标选一项获得", slices.Concat(assessmentPools["caused"], assessmentPools["damaged"])},
}

func draftRoleCatalog() []roleInfo {
	catalog := slices.Clone(roles)
	for i := range catalog {
		for _, source := range catalog[i].Skills {
			grant, ok := draftSkillGrants[source.ID]
			if !ok {
				continue
			}
			preview := skillGrantPreview{Source: source.Name, When: grant.when}
			for _, id := range grant.ids {
				if skill, ok := skillCatalog[id]; ok {
					preview.Skills = append(preview.Skills, skill)
				}
			}
			if len(preview.Skills) > 0 {
				catalog[i].FutureSkills = append(catalog[i].FutureSkills, preview)
			}
		}
	}
	return catalog
}

var lockedSkills = map[string]bool{
	"paoxiao": true, "kongcheng": true, "mashu": true, "qicai": true,
	"zhaxiang": true, "qianxun": true, "wushuang": true, "hongyan": true,
	"buqu": true, "huoshou": true, "juxiang": true, "wansha": true,
	"weimu": true, "roulin": true, "benghuai": true, "bazhen": true,
	"xiangle": true, "yingzi": true, "duanchang": true, "yaowu": true,
	"yicong":      true,
	"paoxiao_jie": true, "yaowu_jie": true, "jueqing": true,
	"yongsi": true, "jiezhi": true, "jinjiu": true, "zhichi": true, "dangxian": true, "anjian": true,
	"benxi": true, "shibei": true, "qianju": true, "shizhi": true,
	"fulin": true, "zongzuo": true, "lianhuo": true,
}

func (g *room) hasSkill(seat int, id string) bool {
	p := &g.Players[seat]
	if id != "chanyuan_jie" && p.HP <= 1 && slices.Contains(p.AcquiredSkills, "chanyuan_jie") {
		return false
	}
	if id == "jiexun" && p.Counters["funan-upgraded"] > 0 {
		return false
	}
	if id == "yanzhu" && p.Counters["xingxue-upgraded"] > 0 {
		return false
	}
	if p.Broken || p.Role == "" || ((p.YijueTurn == g.TurnNumber+1 || p.TiejiTurn == g.TurnNumber+1) && !lockedSkills[id]) {
		return false
	}
	if p.Counters["fuhun-turn"] == g.TurnNumber+1 && (id == "paoxiao" || id == "wusheng") {
		return true
	}
	if id == "sp_liangzhu" && p.Counters["sp-fanxiang"] > 0 {
		return false
	}
	if id == "sp_xixiang" && p.Counters["sp-aige-awake"] > 0 {
		return false
	}
	if id == "qicai" && g.hasSkill(seat, "qicai_jie") {
		return true
	}
	if id == "kanpo" && g.hasSkill(seat, "kanpo_jie") {
		return true
	}
	if id == "jianying" && g.hasSkill(seat, "jianying_jie") || id == "shibei" && g.hasSkill(seat, "shibei_jie") {
		return true
	}
	if (id == "qicai" || id == "bazhen" && p.Armor == nil) && g.hasSkill(seat, "sp_linglong") {
		return true
	}
	if on, off := g.jieHillOnHasSkill(seat, id); on || off {
		return on
	}
	role := roleByID(p.Role)
	if role != nil && slices.ContainsFunc(role.Skills, func(skill skillInfo) bool { return skill.ID == id }) {
		return true
	}
	return slices.Contains(p.AcquiredSkills, id) || p.IncarnationSkill == id
}

func (g *room) currentHeroSkills(seat int) []skillInfo {
	p := &g.Players[seat]
	skills := make([]skillInfo, 0)
	add := func(id string) {
		skill, ok := skillCatalog[id]
		if !ok || !g.hasSkill(seat, id) || slices.ContainsFunc(skills, func(s skillInfo) bool { return s.ID == id }) {
			return
		}
		if id == "funan" && p.Counters["funan-upgraded"] > 0 {
			skill.Text = "其他角色响应你使用的牌时，你可以获得其响应牌。"
		}
		if id == "xingxue" && p.Counters["xingxue-upgraded"] > 0 {
			skill.Text = "结束阶段可令至多等于你体力上限的角色各摸一张牌，再各置一张牌于牌堆顶。"
		}
		skills = append(skills, skill)
	}
	if role := roleByID(p.Role); role != nil {
		for _, skill := range role.Skills {
			add(skill.ID)
		}
	}
	for _, id := range p.AcquiredSkills {
		add(id)
	}
	add(p.IncarnationSkill)
	if p.Counters["fuhun-turn"] == g.TurnNumber+1 {
		add("wusheng")
		add("paoxiao")
	}
	if g.hasSkill(seat, "sp_linglong") {
		add("qicai")
	}
	return skills
}

var incarnationExcluded = map[string]bool{
	"huangtian": true, "songwei": true, "baonue": true, "xueyi": true, "ruoyu": true, "zhiba": true,
	"hujia": true, "jijiang": true, "jiuyuan": true, "weidi": true,
	"dimeng": true, "luanwu": true, "niepan": true, "zaoxian": true, "zhiji": true, "hunzi": true,
	"qinxue": true, "tishen": true, "fenwei": true, "liyu": true,
	"huashen": true, "xinsheng": true, "jixi": true, "guanxing": true, "yingzi": true, "mashu": true, "wansha": true,
	"fuli": true, "jiefan": true,
	"xingshuai": true, "qinwang": true, "zhaofu": true,
}

func (g *room) addIncarnations(seat, count int) {
	p := &g.Players[seat]
	before := len(p.Incarnations)
	for range count {
		for range 20 {
			role := roles[rand.IntN(len(roles))]
			if draftHeroKey(role.ID) == "zuoci" || slices.Contains(p.Incarnations, role.ID) {
				continue
			}
			if p.Role == "jie_zuoci" && (slices.Contains(g.DisabledHeroes, role.ID) || !slices.ContainsFunc(role.Skills, func(s skillInfo) bool {
				return !incarnationExcluded[s.ID]
			}) || g.hasOtherSeat(seat, func(other int) bool { return g.Players[other].Role == role.ID })) {
				continue
			}
			p.Incarnations = append(p.Incarnations, role.ID)
			break
		}
	}
	name := p.Name
	if g.Phase == playing {
		name = p.battleLogName()
	}
	g.record(fmt.Sprintf("%s 获得 %d 张化身", name, len(p.Incarnations)-before))
}

func (g *room) effectiveRole(seat int) *roleInfo {
	p := &g.Players[seat]
	if p.IncarnationRole != "" && !p.Broken {
		if r := roleByID(p.IncarnationRole); r != nil {
			return r
		}
	}
	return roleByID(p.Role)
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
	g.announceSkill(seat, "huashen")
	g.record(p.battleLogName() + " 发动「化身」，获得「" + skill.Name + "」")
}
