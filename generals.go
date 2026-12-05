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
	Skins   []skinInfo  `json:"skins,omitempty"`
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
	"tishen":  {ID: "tishen", Name: "替身", Text: "限定技。准备阶段开始时，若你的体力值小于上回合结束时的体力值，你回复至该数值，然后每以此法回复 1 点体力，你摸一张牌。"},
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
	"haoshi":    {ID: "haoshi", Name: "好施", Text: "摸牌阶段可额外摸两张牌；若此时手牌超过五张，将一半（向下取整）交给队友。"},
	"dimeng":    {ID: "dimeng", Name: "缔盟", Text: "出牌阶段限一次，弃置等同于两名其他角色手牌数差的牌（可为装备牌），令这两名角色交换手牌。"},
	"wansha":    {ID: "wansha", Name: "完杀", Text: "锁定技。在你的回合内，发起濒死求桃时只有你和当前濒死者可以用桃。"},
	"weimu":     {ID: "weimu", Name: "帷幕", Text: "锁定技，黑色锦囊牌不能指定你为目标。"},
	"luanwu":    {ID: "luanwu", Name: "乱武", Text: "限定技。出牌阶段令其他角色依次选择对距离最近的合法目标使用一张杀，或失去 1 点体力。"},
	"jiuchi":    {ID: "jiuchi", Name: "酒池", Text: "可将一张黑桃手牌当酒使用，使本回合下一张杀的伤害 +1。"},
	"roulin":    {ID: "roulin", Name: "肉林", Text: "锁定技，你与女性角色互相使用杀时，须连续使用两张闪才能抵消。"},
	"benghuai":  {ID: "benghuai", Name: "崩坏", Text: "锁定技。结束阶段，若有其他角色的体力值比你低，选择失去 1 点体力或减少 1 点体力上限。"},
	"baonue":    {ID: "baonue", Name: "暴虐", Text: "主公技。本作不设置主公，本技能不启用。"},

	// 火包
	"quhu":    {ID: "quhu", Name: "驱虎", Text: "出牌阶段限一次。与体力比你高的一名角色拼点。若赢，令其对其攻击范围内由你选的一名角色造成 1 点伤害。若没赢，由其对你造成 1 点伤害。"},
	"jieming": {ID: "jieming", Name: "节命", Text: "每受到 1 点伤害后，可以令一名角色将手牌补至其体力上限，最多补到五张。"},
	"qiangxi": {ID: "qiangxi", Name: "强袭", Text: "出牌阶段最多两次，目标不能重复。可以失去 1 点体力或弃一张武器，对所选的另一名角色造成 1 点伤害。"},
	"bazhen":  {ID: "bazhen", Name: "八阵", Text: "锁定技。没有装备防具时，视为装备八卦阵。需要闪抵消杀时，红色判定可抵一次闪。"},
	"huoji":   {ID: "huoji", Name: "火计", Text: "可弃置一张红色手牌并展示对手一张手牌；若再弃置一张同花色手牌，对其造成 1 点火焰伤害。"},
	"kanpo":   {ID: "kanpo", Name: "看破", Text: "可将一张黑色手牌当无懈可击使用。"},
	"lianhuan": {ID: "lianhuan", Name: "连环",
		Text: "一张梅花手牌可重铸并摸一张牌，也可当铁索连环令一至两名角色切换连环状态。"},
	"niepan": {ID: "niepan", Name: "涅槃", Text: "限定技，濒死时自动弃置所有牌，翻至正面并将体力回复至 3 点，再摸三张牌。"},
	"tianyi": {ID: "tianyi", Name: "天义", Text: "出牌阶段限一次。拼点获胜后，本回合可多用一张杀且不受距离限制，普通杀可多选一个目标。未获胜则本回合不能使用杀。"},
	"luanji": {ID: "luanji", Name: "乱击", Text: "可将两张相同花色的手牌当万箭齐发使用，对手须打出闪，否则受到 1 点伤害。"},
	"xueyi":  {ID: "xueyi", Name: "血裔", Text: "主公技。本作不设置主公，本技能不启用。"},
	"shuangxiong": {ID: "shuangxiong", Name: "双雄",
		Text: "摸牌阶段可放弃摸牌，判定并获得判定牌；本回合可将与判定牌颜色不同的手牌当决斗使用。"},
	"mengjin": {ID: "mengjin", Name: "猛进", Text: "使用的杀被闪抵消后，随机弃置对手一张牌。"},
	"mashu":   {ID: "mashu", Name: "马术", Text: "锁定技。你与其他角色的距离 -1。"},
	"spear":   {ID: "spear", Name: "丈八蛇矛", Text: "你可以将两张手牌当杀使用或打出。"},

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
	"beige":    {ID: "beige", Name: "悲歌", Text: "一名角色受到杀的伤害后，自动弃一张牌并令其判定：红桃回复、方块摸牌、梅花令来源弃牌、黑桃令来源翻面。"},
	"duanchang": {ID: "duanchang", Name: "断肠",
		Text: "锁定技，杀死你的角色失去全部武将技能。"},
	"huashen":  {ID: "huashen", Name: "化身", Text: "开局获得两张化身；回合开始和结束时自动更换化身，并获得其一个非限定、非觉醒、非主公技能。"},
	"xinsheng": {ID: "xinsheng", Name: "新生", Text: "每受到 1 点伤害，随机获得一张新的化身。"},

	// 标准包补充 · 李典
	"xunxun": {ID: "xunxun", Name: "恂恂", Text: "摸牌阶段开始时，你可以放弃摸牌并观看牌堆顶的四张牌：若如此做，你获得其中的两张牌，然后将其余的牌置于牌堆底。本作自动获得其中价值最高的两张。"},
	"wangxi": {ID: "wangxi", Name: "忘隙", Text: "每当你对其他角色造成 1 点伤害后，或你受到其他角色的 1 点伤害后，若该角色存活，你可以与其各摸一张牌。本作自动发动。"},

	// 标准包补充 · 徐庶
	"zhuhai":  {ID: "zhuhai", Name: "诛害", Text: "一名其他角色的结束阶段开始时，若该角色本回合造成过伤害，你可以对其使用一张无距离限制的【杀】。本作在你有【杀】时自动发动。"},
	"qianxin": {ID: "qianxin", Name: "潜心", Text: "觉醒技。每当你造成伤害后，若你已受伤，你失去 1 点体力上限，然后获得「荐言」（阶段技。你可以选择一种牌的类别或颜色，然后你依次亮出牌堆顶的牌直到与你的选择相符，然后你令一名男性角色获得此牌，再将亮出的牌置入弃牌堆）。"},
	"jianyan": {ID: "jianyan", Name: "荐言", Text: "阶段技。你可以选择一种牌的类别或颜色，然后你依次亮出牌堆顶的牌直到与你的选择相符，然后你令一名男性角色获得此牌，再将亮出的牌置入弃牌堆。"},

	// 标准包补充 · 华雄、袁术、公孙瓒
	"yaowu":   {ID: "yaowu", Name: "耀武", Text: "锁定技。每当你受到红色【杀】的伤害时，伤害来源选择一项：回复 1 点体力，或摸一张牌。本作由伤害来源自动选择：已受伤则回复，否则摸牌。"},
	"wangzun": {ID: "wangzun", Name: "妄尊", Text: "主公的准备阶段开始时，你可以摸一张牌，然后主公本回合手牌上限 -1。本作不设置主公，本技能不启用。"},
	"tongji":  {ID: "tongji", Name: "同疾", Text: "锁定技。若你的手牌数大于你的体力值，且你在一名角色的攻击范围内，则其他角色不能被选择为该角色的【杀】的目标。"},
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
}

func general(id, name, pack, kingdom, gender string, hp int, ids ...string) roleInfo {
	skills := make([]skillInfo, 0, len(ids))
	for _, skillID := range ids {
		skills = append(skills, skillCatalog[skillID])
	}
	return roleInfo{ID: id, Name: name, Pack: pack, Kingdom: kingdom, Gender: gender, HP: hp, Skills: skills, Skins: roleSkins[id]}
}

func hasSkin(role, key string) bool {
	return slices.ContainsFunc(roleSkins[role], func(skin skinInfo) bool { return skin.Key == key })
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
	general("xushu", "徐庶", "standard", "shu", "male", 4, "zhuhai", "qianxin"),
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
	general("yuanshu", "袁术", "standard", "qun", "male", 4, "wangzun", "tongji"),
	general("gongsunzan", "公孙瓒", "standard", "qun", "male", 4, "qiaomeng", "yicong"),

	// 界限突破
	general("jie_zhaoyun", "界赵云", "jie", "shu", "male", 4, "longdan", "yajiao"),
	general("jie_caocao", "界曹操", "jie", "wei", "male", 4, "jianxiong_jie", "hujia"),
	general("jie_simayi", "界司马懿", "jie", "wei", "male", 3, "fankui_jie", "guicai_jie"),
	general("jie_zhangliao", "界张辽", "jie", "wei", "male", 4, "tuxi_jie"),
	general("jie_zhenji", "界甄姬", "jie", "wei", "female", 3, "qingguo", "luoshen_jie"),
	general("jie_zhangfei", "界张飞", "jie", "shu", "male", 4, "tishen_jie", "paoxiao_jie"),
	general("jie_sunquan", "界孙权", "jie", "wu", "male", 4, "zhiheng_jie", "jiuyuan"),
	general("jie_diaochan", "界貂蝉", "jie", "qun", "female", 3, "lijian", "biyue_jie"),
	general("jie_huaxiong", "界华雄", "jie", "qun", "male", 6, "yaowu_jie", "shizhan"),
	// SP
	general("sp_zhaoyun", "SP赵云", "sp", "qun", "male", 3, "longdan", "chongzhen"),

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

var lockedSkills = map[string]bool{
	"paoxiao": true, "kongcheng": true, "mashu": true, "qicai": true,
	"zhaxiang": true, "qianxun": true, "wushuang": true, "hongyan": true,
	"buqu": true, "huoshou": true, "juxiang": true, "wansha": true,
	"weimu": true, "roulin": true, "benghuai": true, "bazhen": true,
	"xiangle": true, "yingzi": true, "duanchang": true, "yaowu": true,
	"tongji": true, "yicong": true,
	"paoxiao_jie": true, "yaowu_jie": true,
}

func (g *room) hasSkill(seat int, id string) bool {
	p := &g.Players[seat]
	if p.Broken || p.Role == "" || ((p.YijueTurn == g.TurnNumber+1 || p.TiejiTurn == g.TurnNumber+1) && !lockedSkills[id]) {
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
	"hujia": true, "jijiang": true, "jiuyuan": true, "wangzun": true,
	"dimeng": true, "luanwu": true, "niepan": true, "zaoxian": true, "zhiji": true, "hunzi": true,
	"qinxue": true, "tishen": true, "fenwei": true, "liyu": true, "qianxin": true, "jianyan": true,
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
