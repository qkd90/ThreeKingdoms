package server

import "fmt"

// officialRosterSkill and officialRosterGeneral contain catalog data only.
// Names, kingdoms, HP and skill text come from https://www.sanguosha.com/hero.
// Genders were checked against https://wiki.xiaochao.org/generals/<gid>/.
// No skill handlers are installed here; every role remains RulesPending.
// The 15 unmapped 风林火山 entries are actually 阴/雷 editions and use pack other.
type officialRosterSkill struct {
	name string
	text string
}

type officialRosterGeneral struct {
	gid     int
	name    string
	pack    string
	kingdom string
	gender  string
	hp      int
	skills  []officialRosterSkill
}

var officialRoster = []officialRosterGeneral{
	{gid: 72, name: "伏完", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "谋溃", text: "当你使用【杀】指定目标后，你可以选择一项： 1.摸一张牌； 2.弃置其一张牌。然后若此【杀】被【闪】抵消，其弃置你一张牌。"},
	}},
	{gid: 73, name: "刘协", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "天命", text: "当你成为【杀】的目标后，你可以：弃置两张牌（不足则全弃），摸两张牌。若全场体力值唯一最大的角色不为你，其可以如此做。"},
		{name: "密诏", text: "出牌阶段限一次，你可以交给一名其他角色所有手牌，然后令其与另一名其他角色拼点：拼点赢的角色视为对没赢的角色使用一张【杀】。"},
	}},
	{gid: 74, name: "灵雎", pack: "other", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "竭缘", text: "当你对其他角色造成伤害时，若其体力值大于等于你，你可以弃置一张黑色手牌令此伤害+1；当其他角色对你造成伤害时，若其体力值大于等于你，你可以弃置一张红色手牌令此伤害-1。"},
		{name: "焚心", text: "锁定技，若全场有已阵亡的：•忠臣，“竭缘”减少伤害无体力值限制；•反贼，“竭缘”增加伤害无体力值限制；•内奸，“竭缘”弃置牌无颜色限制且可以弃置装备区里的牌。"},
	}},
	{gid: 104, name: "杨修", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "啖酪", text: "当你成为锦囊牌的目标后，若你不是此牌的唯一目标，你可以摸一张牌，然后此牌对你无效。"},
		{name: "鸡肋", text: "当你受到伤害后，你可以声明一种牌的类型，伤害来源本回合不能使用、打出或弃置你声明的此类手牌。"},
	}},
	{gid: 113, name: "陈琳", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "笔伐", text: "结束阶段，你可以将一张手牌暗置于一名其他角色的武将牌上，其下回合开始时观看之并选择一项： 1.交给你一张类型相同的手牌并获得此牌； 2.移去此牌并失去1点体力。"},
		{name: "颂词", text: "每名角色限一次，出牌阶段，你可以选择一项： 1.令一名手牌数小于体力值的角色摸两张牌； 2.令一名手牌数大于体力值的角色弃置两张牌。"},
	}},
	{gid: 114, name: "曹洪", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "援护", text: "结束阶段，你可以将一张装备牌置入一名角色的装备区，若为：•武器牌，你弃置其距离为1的一名角色区域里的一张牌；•防具牌，其摸一张牌；•坐骑牌，其回复1点体力。"},
	}},
	{gid: 115, name: "关银屏", pack: "other", kingdom: "shu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "雪恨", text: "出牌阶段限一次，你可以弃置一张红色牌并令至多X名角色（X为你已损失体力值且至少为1）进入连环状态，然后对其中一名角色造成1点火焰伤害。"},
		{name: "虎啸", text: "锁定技，当你对一名角色造成火焰伤害后，其摸一张牌，你本回合对其使用牌无次数限制。"},
		{name: "武继", text: "觉醒技，结束阶段，若你本回合造成了至少3点伤害，你增加1点体力上限并回复1点体力，失去“虎啸”，然后从场上、牌堆或弃牌堆中获得【青龙偃月刀】。"},
	}},
	{gid: 116, name: "夏侯霸", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "豹变", text: "锁定技，若你的体力值：•小于等于3，你视为拥有“挑衅”；•小于等于2，你视为拥有“咆哮”；•为1，你视为拥有“神速”。"},
	}},
	{gid: 117, name: "大乔小乔", pack: "other", kingdom: "wu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "星舞", text: "弃牌阶段开始时，你可以将一张牌置于你的武将牌上，然后你可以移去三张“星舞”牌或翻面并弃置两张手牌，弃置一名其他角色装备区里的所有牌，若其为男性/女性，你对其造成2/1点伤害。"},
		{name: "落雁", text: "锁定技，若你有“星舞”牌，你视为拥有“天香”和“流离”。"},
	}},
	{gid: 118, name: "诸葛恪", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "傲才", text: "当你于回合外需要使用或打出基本牌时，若你有/没有手牌，你可以观看牌堆顶两/四张牌，然后可以使用或打出其中的基本牌。"},
		{name: "黩武", text: "出牌阶段，你可以弃置X张牌对你攻击范围内一名其他角色造成1点伤害（X为其体力值）。若其因此进入濒死状态且于濒死结算后存活，你失去1点体力且本回合本技能失效。"},
	}},
	{gid: 119, name: "张宝", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "咒缚", text: "出牌阶段限一次，你可以将一张牌置于一名其他角色的武将牌上，称为“咒”。当有“咒”的角色判定时，将“咒”作为判定牌。每回合结束时，你令本回合失去过“咒”的角色各失去1点体力。"},
		{name: "影兵", text: "锁定技，有“咒”的角色使用与“咒”颜色相同的牌时，你摸一张牌；若这是你第二次因此“咒”摸牌，你获得此“咒”。"},
	}},
	{gid: 121, name: "乐进", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "骁果", text: "其他角色的结束阶段，你可以弃置一张基本牌，令其选择一项： 1.弃置一张装备牌，你摸一张牌； 2.你对其造成1点伤害。"},
	}},
	{gid: 122, name: "曹昂", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "慷忾", text: "当一名角色成为【杀】的目标后，若你与其距离1以内，你可以摸一张牌，然后展示并交给其一张牌，若为装备牌且其不是你，其可以使用之。"},
	}},
	{gid: 123, name: "诸葛瑾", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "缓释", text: "当一名角色的判定牌生效前，你可以令其观看你的手牌并选择你的一张牌，然后你用此牌代替判定牌。"},
		{name: "弘援", text: "每阶段限一次，当你一次获得至少两张牌后，你可以交给至多两名其他角色各一张牌。"},
		{name: "明哲", text: "锁定技，当你于出牌阶段外失去红色牌后，你展示之并摸一张牌。"},
	}},
	{gid: 124, name: "张星彩", pack: "other", kingdom: "shu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "甚贤", text: "每回合限一次，当其他角色在你的回合外因弃置而失去基本牌后，你可以摸一张牌。"},
		{name: "枪舞", text: "出牌阶段限一次，你可以判定。然后你本回合使用比判定牌点数小的【杀】无距离限制、比判定牌点数大的【杀】无次数限制。"},
	}},
	{gid: 125, name: "祖茂", pack: "other", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "引兵", text: "结束阶段，你可以将任意张非基本牌置于你的武将牌上。当你受到【杀】或【决斗】造成的伤害后，你移去一张“引兵”牌。"},
		{name: "绝地", text: "锁定技，准备阶段，你选择一项： 1.移去所有“引兵”牌，将手牌摸至体力上限； 2.令一名体力值小于等于你的其他角色获得所有“引兵”牌，然后回复1点体力并摸等量张牌。"},
	}},
	{gid: 126, name: "丁奉", pack: "other", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "短兵", text: "你使用【杀】可以多指定一名距离为1的角色为目标。你对距离为1的角色使用【杀】需两张【闪】才能抵消。"},
		{name: "奋迅", text: "出牌阶段限一次，你可以选择一名其他角色，然后你本回合计算与其的距离视为1，若如此做，若你直到结束阶段未对其造成过伤害，结束阶段，你弃置一张牌。"},
	}},
	{gid: 127, name: "潘凤", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "狂斧", text: "出牌阶段限一次，你可以弃置一名角色装备区里的一张牌，视为使用一张无距离限制的【杀】。若此装备牌：•不属于你且未造成伤害，你弃置两张手牌；•属于你且造成了伤害，你摸两张牌。"},
	}},
	{gid: 128, name: "马良", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "自书", text: "锁定技，其他角色的回合结束后，你将此回合获得的手牌置入弃牌堆。当你于回合内不因本技能获得手牌后，你摸一张牌。"},
		{name: "应援", text: "当你于回合内使用牌后，你可以令一名其他角色获得牌堆中一张类型相同的牌。每回合每种类型限一次。"},
	}},
	{gid: 129, name: "诸葛诞", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "功獒", text: "锁定技，当其他角色死亡后，你增加1点体力上限并回复1点体力。"},
		{name: "举义", text: "觉醒技，准备阶段，若你的体力上限大于存活角色数，你摸与你的体力上限等量张牌，并获得“崩坏”和“威重”。"},
	}},
	{gid: 130, name: "程昱", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "设伏", text: "结束阶段，你可以记录一个非装备牌牌名并将一张手牌暗置于你的武将牌上，称为“伏兵”。当其他角色于你回合外使用以此法记录的手牌时，你可以移去一张“伏兵”令此牌无效。"},
		{name: "贲育", text: "当一名角色对你造成伤害后，你可以选择一项： 1.将手牌摸至X张（至多摸至五张）； 2.弃置至少X+1张手牌对其造成1点伤害。（X为其手牌数）"},
	}},
	{gid: 131, name: "何太后", pack: "other", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "鸩毒", text: "每名角色出牌阶段开始时，你可以弃置一张手牌，然后其视为使用一张【酒】，若其不是你，你对其造成1点伤害。"},
		{name: "戚乱", text: "每回合结束后，你可以摸与本回合死亡角色数等量张牌，每有一名角色被你杀死，你额外摸两张牌。"},
	}},
	{gid: 135, name: "孙鲁育", pack: "other", kingdom: "wu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "魅步", text: "其他角色出牌阶段开始时，若你在其攻击范围内，你可以弃置一张牌，令其本回合视为拥有“止息”。若你弃置的牌不是【杀】或黑色锦囊牌，本回合其与你的距离视为1。"},
		{name: "穆穆", text: "出牌阶段开始时，你可以选择一项： 1.弃置一名其他角色装备区里的一张牌； 2.获得一名角色装备区里的一张防具牌，若如此做，你本回合不能使用或打出【杀】。"},
	}},
	{gid: 136, name: "文聘", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "镇卫", text: "当其他角色成为【杀】或黑色锦囊牌的唯一目标时，若其体力值小于你且使用者不为你，你可以弃置一张牌并选择一项： 1.摸一张牌，然后代替其成为此牌目标； 2.令此牌无效并移出游戏直到回合结束。"},
	}},
	{gid: 137, name: "孙皓", pack: "other", kingdom: "wu", gender: "male", hp: 5, skills: []officialRosterSkill{
		{name: "残蚀", text: "摸牌阶段，你可以多摸X张牌（X为已受伤的角色数），然后当你本回合使用【杀】或普通锦囊牌时，弃置一张牌。"},
		{name: "仇海", text: "锁定技，当你受到伤害时，若你没有手牌，此伤害+1。"},
		{name: "归命", text: "主公技，锁定技，其他吴势力角色于你的回合内视为已受伤。"},
	}},
	{gid: 140, name: "兀突骨", pack: "other", kingdom: "qun", gender: "male", hp: 15, skills: []officialRosterSkill{
		{name: "燃殇", text: "锁定技，当你受到1点火焰伤害后，你获得1枚“燃”标记。结束阶段，你每有1枚“燃”，你便失去1点体力。"},
		{name: "悍勇", text: "当你使用【南蛮入侵】或【万箭齐发】时，若你的体力值小于当前轮数，你可以令此牌伤害+1。"},
	}},
	{gid: 201, name: "神关羽", pack: "god", kingdom: "god", gender: "male", hp: 5, skills: []officialRosterSkill{
		{name: "武神", text: "锁定技，你的红桃手牌视为【杀】。你的红桃【杀】无距离和次数限制且不能被抵消。"},
		{name: "武魂", text: "锁定技，当你受到1点伤害后，你令伤害来源获得1枚“梦魇”标记。当你死亡时，你令“梦魇”数最多的一名其他角色判定，若结果不为【桃】或【桃园结义】，你令其死亡。"},
	}},
	{gid: 202, name: "神吕蒙", pack: "god", kingdom: "god", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "涉猎", text: "摸牌阶段，你可以改为亮出牌堆顶的五张牌，然后获得每种花色的牌各一张。"},
		{name: "攻心", text: "出牌阶段限一次，你可以观看一名其他角色的手牌，然后你可以展示其中一张红桃牌并选择一项： 1.弃置此牌；2.将此牌置于牌堆顶。"},
	}},
	{gid: 203, name: "神周瑜", pack: "god", kingdom: "god", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "琴音", text: "弃牌阶段结束时，若你本阶段弃置过至少两张手牌，你可以选择令所有角色： 1.各回复1点体力；2.各失去1点体力。"},
		{name: "业炎", text: "限定技，出牌阶段，你可以选择至多三名角色，对其造成共计至多3点火焰伤害。若你将对一名角色分配至少2点伤害，你须先弃置四张花色各不相同的手牌并失去3点体力。"},
	}},
	{gid: 204, name: "神诸葛亮", pack: "god", kingdom: "god", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "七星", text: "游戏开始时，你将牌堆顶的七张牌暗置于你的武将牌上，称为“星”，然后你可以用任意张手牌替换等量“星”。摸牌阶段结束时，你可以用任意张手牌替换等量“星”。"},
		{name: "狂风", text: "结束阶段，你可以移去一张“星”并选择一名角色，然后直到你的下回合开始，当其受到火焰伤害时，此伤害+1。"},
		{name: "大雾", text: "结束阶段，你可以移去任意张“星”并选择等量角色，然后直到你的下回合开始，当其受到非雷电伤害时，防止此伤害。"},
	}},
	{gid: 205, name: "神曹操", pack: "god", kingdom: "god", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "归心", text: "当你受到1点伤害后，你可以随机获得每名其他角色区域里的一张牌，然后翻面。"},
		{name: "飞影", text: "锁定技，其他角色计算与你的距离+1。"},
	}},
	{gid: 206, name: "神吕布", pack: "god", kingdom: "god", gender: "male", hp: 5, skills: []officialRosterSkill{
		{name: "狂暴", text: "锁定技，游戏开始时，你获得2枚“暴怒”标记。当你造成或受到1点伤害后，你获得1枚“暴怒”标记。"},
		{name: "无谋", text: "锁定技，当你使用普通锦囊牌时，你移除1枚“暴怒”标记或失去1点体力。"},
		{name: "无前", text: "出牌阶段，你可以移除2枚“暴怒”标记并选择一名其他角色，然后你本回合获得“无双”且其防具失效。"},
		{name: "神愤", text: "出牌阶段限一次，你可以移除6枚“暴怒”标记，对所有其他角色各造成1点伤害，令这些角色先各弃置装备区里的所有牌，再弃置四张手牌，然后你翻面。"},
	}},
	{gid: 207, name: "神赵云", pack: "god", kingdom: "god", gender: "male", hp: 2, skills: []officialRosterSkill{
		{name: "绝境", text: "锁定技，你的手牌上限+2。当你进入或脱离濒死状态时，你摸一张牌。"},
		{name: "龙魂", text: "你可以将至多两张花色相同的牌按以下规则使用或打出：•红桃当【桃】;•方片当火【杀】;•梅花当【闪】;•黑桃当【无懈可击】。若你以此法转化使用了两张：•红色牌，此牌回复值或伤害值+1;•黑色牌，你弃置当前回合角色一张牌。"},
	}},
	{gid: 208, name: "神司马懿", pack: "god", kingdom: "god", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "忍戒", text: "锁定技，当你受到1点伤害或于弃牌阶段弃置一张手牌后，你获得1枚“忍”标记。"},
		{name: "拜印", text: "觉醒技，准备阶段，若你“忍”的数量大于等于4，你减少1点体力上限并获得“极略”。"},
		{name: "连破", text: "你杀死过角色的回合结束后，你可以执行一个额外的回合。"},
	}},
	{gid: 215, name: "标袁术", pack: "standard", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "妄尊", text: "主公的准备阶段，你可以摸一张牌，然后令其本回合手牌上限-1。"},
		{name: "同疾", text: "锁定技，若你的手牌数大于体力值，攻击范围内包含你的其他角色使用【杀】不能指定除你外的角色为目标。"},
	}},
	{gid: 220, name: "神刘备", pack: "god", kingdom: "god", gender: "male", hp: 6, skills: []officialRosterSkill{
		{name: "龙怒", text: "转换技，锁定技，出牌阶段开始时： 阳：你失去1点体力并摸一张牌，然后本阶段你的红色手牌均视为火【杀】且无距离限制； 阴：你减少1点体力上限并摸一张牌，然后本阶段你的锦囊牌均视为雷【杀】且无次数限制。###转换技，锁定技，出牌阶段开始时： 阳：你失去1点体力并摸一张牌，然后本阶段你的红色手牌均视为火【杀】且无距离限制； 阴：你减1点体力上限并摸一张牌，然后本阶段你的锦囊牌均视为雷【杀】且无次数限制。###转换技，锁定技，出牌阶段开始时： 阳：你失去1点体力并摸一张牌，然后本阶段你的红色手牌均视为火【杀】且无距离限制； 阴：你减1点体力上限并摸一张牌，然后本阶段你的锦囊牌均视为雷【杀】且无次数限制。"},
		{name: "结营", text: "锁定技，你始终处于连环状态。所有连环状态的角色手牌上限+2。结束阶段，你令一名其他角色进入连环状态。"},
	}},
	{gid: 221, name: "神陆逊", pack: "god", kingdom: "god", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "军略", text: "锁定技，当你受到或造成1点伤害后，你获得1枚“军略”标记。"},
		{name: "摧克", text: "出牌阶段开始时，若“军略”数为：•奇数，你可以对一名角色造成1点伤害；•偶数，你可以弃置一名角色区域里一张牌并令其进入连环状态。然后若大于7，你可以移除所有“军略”并对所有其他角色造成1点伤害。"},
		{name: "绽火", text: "限定技，出牌阶段，你可以移除所有“军略”，令至多等量的连环状态角色弃置所有装备区里的牌，然后对其中一名角色造成1点火焰伤害。"},
	}},
	{gid: 224, name: "神甘宁", pack: "god", kingdom: "god", gender: "male", hp: 6, skills: []officialRosterSkill{
		{name: "魄袭", text: "出牌阶段限一次，你可以观看一名其他角色的手牌并可以弃置你与其手牌中共计四张不同花色的牌，若如此做，你根据弃置牌中你的牌的数量执行效果：•0张，减少1点体力上限；•1张，结束出牌阶段且本回合手牌上限-1；•3张，回复1点体力；•4张，摸四张牌。"},
		{name: "劫营", text: "回合开始时，若全场没有“营”标记，你获得“营”。结束阶段，你可以将“营”置于一名角色的武将牌上。有“营”的角色摸牌阶段多摸一张牌、出牌阶段使用【杀】的限制次数+1、手牌上限+1。有“营”的其他角色回合结束后，你获得其所有手牌和“营”。"},
	}},
	{gid: 225, name: "神张辽", pack: "god", kingdom: "god", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "夺锐", text: "当你于出牌阶段对其他角色造成伤害后，若其技能未因本技能失效，你可以令其武将牌上的一个技能于下回合结束前失效，然后结束出牌阶段。"},
		{name: "止啼", text: "锁定技，你攻击范围内已受伤角色的手牌上限-1。若已受伤角色数大于等于：•1,你的手牌上限+1；•3,你摸牌阶段摸牌数+1；•5,结束阶段，你废除一名其他角色随机一个装备栏。"},
	}},
	{gid: 226, name: "神孙权", pack: "god", kingdom: "god", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "驭衡", text: "锁定技，回合开始时，你弃置任意张花色不同的牌，随机获得等量吴势力武将的技能。回合结束时，你失去以此法获得的技能，摸等量张牌。"},
		{name: "帝力", text: "觉醒技，当你的技能数超过体力上限后，你减少1点体力上限，失去任意个其他技能并获得“圣质”“权道”“持纲”中的前等量个。"},
	}},
	{gid: 227, name: "神张角", pack: "god", kingdom: "god", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "异兆", text: "锁定技，当你使用或打出牌时，你获得此牌点数的“黄”标记，若“黄”的十位数变化，你获得牌堆中一张与变化后十位数点数相同的牌。"},
		{name: "肆军", text: "准备阶段，若“黄”标记数大于牌堆牌数，你可以移除所有“黄”并获得牌堆中若干张点数和为36的牌。"},
		{name: "天劫", text: "牌堆洗过牌的回合结束时，你可以对至多三名其他角色各造成X点雷电伤害（X为其手牌中【闪】的数量且至少为1）。"},
	}},
	{gid: 229, name: "神典韦", pack: "god", kingdom: "god", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "捐甲", text: "锁定技，游戏开始时，你废除防具栏并获得一个额外的武器栏。"},
		{name: "挈挟", text: "锁定技，准备阶段，你从随机五张武将牌中选择任意张当武器牌置于装备区，此类牌：无花色点数、攻击范围为牌上的体力上限、效果为牌上描述中含有“【杀】”的技能（觉醒技、限定技、转换技、主公技除外）、离开装备区时销毁。"},
		{name: "摧决", text: "出牌阶段，你可以弃置一张牌，然后对一名攻击范围内距离最远的其他角色造成1点伤害，每名角色每回合限一次。"},
	}},
	{gid: 230, name: "神黄忠", pack: "god", kingdom: "god", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "神御", text: "出牌阶段开始时，你可视为使用一张无距离限制的【杀】，然后将【赤血刃】置入唯一目标角色的装备区（替换原装备）。每个结束阶段，若你本回合造成过伤害或使用过至少两张伤害牌，且【赤血刃】在其他角色装备区，你可将其移动至你的装备区（替换原装备），获得其和其与你之间角色各随机一张牌。"},
		{name: "化刃", text: "限定技，准备阶段，你可将场上或你的一张武器牌永久移出游戏，摸等同于其攻击范围数量的牌，视为拥有其技能。"},
	}},
	{gid: 343, name: "张鲁", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "义舍", text: "结束阶段，若你没有“米”，你可以摸两张牌，然后将两张牌置于你的武将牌上，称为“米”。当你失去最后一张“米”时，你回复1点体力。"},
		{name: "布施", text: "当你受到1点伤害后，你可以获得一张“米”。当你对其他角色造成1点伤害后，其可以获得一张“米”。"},
		{name: "米道", text: "当一张判定牌生效前，你可以用一张“米”代替之。"},
	}},
	{gid: 344, name: "王荣", pack: "other", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "丰姿", text: "出牌阶段限一次，当你使用基本牌或普通锦囊牌时，你可以弃置一张类型相同的手牌令此牌的效果额外结算一次。"},
		{name: "吉占", text: "摸牌阶段开始时，你可以改为展示牌堆顶的一张牌，猜测牌堆顶下一张牌点数大于或小于此牌，然后展示之，若猜对你继续猜测，最后你获得以此法展示的牌。"},
		{name: "赋颂", text: "当你死亡时，你可以令一名体力上限大于你的角色选择获得“丰姿”或“吉占”。"},
	}},
	{gid: 345, name: "士燮", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "避乱", text: "结束阶段，若有其他角色计算与你的距离为1，你可以弃置一张牌，全场每有一个势力，其他角色计算与你的距离便+1。"},
		{name: "礼下", text: "锁定技，其他角色的结束阶段，若你不在其攻击范围内，你选择一至两项： 1.摸一张牌；2.令其摸两张牌；3.令其回复1点体力。每选择一项，你令其他角色计算与你的距离-1。"},
	}},
	{gid: 346, name: "马云騄", pack: "other", kingdom: "shu", gender: "female", hp: 4, skills: []officialRosterSkill{
		{name: "马术", text: "锁定技，你计算与其他角色的距离-1。"},
		{name: "凤魄", text: "当你在回合内首次使用【杀】或【决斗】指定一个目标后，你可以选择一项： 1.摸X张牌；2.令此牌伤害+X。（X为目标角色方片手牌数）"},
	}},
	{gid: 347, name: "蹋顿", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "乱战", text: "当你造成或受到伤害后，你获得1枚“乱战”标记。当你使用【杀】或黑色普通锦囊牌指定目标后，若目标角色数小于X，你移除一半“乱战”标记（向上取整）。你使用【杀】或黑色普通锦囊牌可以多指定X个目标（X为“乱战”标记数）。"},
	}},
	{gid: 348, name: "严白虎", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "雉盗", text: "锁定技，每回合限一次，当你于出牌阶段对其他角色造成伤害后，你获得其每个区域各一张牌，然后你本回合使用牌不能指定其他角色为目标。"},
		{name: "寄篱", text: "锁定技，当与你的距离为1的其他角色成为红色基本牌或红色普通锦囊牌的目标时，若你不是此牌的使用者或目标，你成为此牌的额外目标。"},
	}},
	{gid: 349, name: "关索", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "征南", text: "当其他角色死亡后，你可以摸三张牌，然后获得“武圣”“当先”“制蛮”中的一个。"},
		{name: "撷芳", text: "锁定技，全场每有一名女性角色，你计算与其他角色的距离便-1。"},
	}},
	{gid: 350, name: "王朗", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "鼓舌", text: "出牌阶段限一次，你可以与至多三名角色同时拼点，没赢的角色弃置一张牌或令你摸一张牌。若你没赢，你获得1枚“饶舌”标记，若标记数为7，你死亡。"},
		{name: "激词", text: "当你亮出拼点牌后，若点数小于等于X，你可以令之点数+X并令“鼓舌”视为未发动（X为你的“饶舌”标记数）。"},
	}},
	{gid: 351, name: "鲍三娘", pack: "other", kingdom: "shu", gender: "female", hp: 4, skills: []officialRosterSkill{
		{name: "武娘", text: "你可将一张非基本牌当无距离限制且不可响应的【杀】使用。然后你获得一名目标角色的一张牌，若不为基本牌，你可失去1点体力然后令所有角色的“镇南”视为未发动过。"},
		{name: "镇南", text: "限定技，准备阶段，你可弃置2张牌，视为使用一张由你指定任意目标的【南蛮入侵】。然后若你对指定目标：•造成了伤害，其随机弃置一张牌；•未造成伤害，你本回合对其使用牌无次数限制。"},
		{name: "许身", text: "限定技，当你进入濒死状态时，你可令一名其他角色选择一项： 1.其失去所有技能获得“征南”； 2.其获得“镇南”。"},
	}},
	{gid: 352, name: "邓芝", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "修好", text: "每回合限一次，当你对其他角色造成伤害，或其他角色对你造成伤害时，你可以防止此伤害，令伤害来源摸两张牌。"},
		{name: "素俭", text: "锁定技，弃牌阶段，你改为以下一项： 1.将所有非本回合获得的手牌分配给其他角色； 2.弃置非本回合获得的手牌，并弃置一名其他角色至多等量张牌。"},
	}},
	{gid: 353, name: "曹婴", pack: "other", kingdom: "wei", gender: "female", hp: 4, skills: []officialRosterSkill{
		{name: "凌人", text: "出牌阶段限一次，当你使用【杀】或伤害锦囊牌时，你可以猜测其中一个目标的手牌中是否有基本牌、锦囊牌或装备牌，若至少猜对：•1项，此牌对其伤害+1；•2项，你摸两张牌；•3项，你获得“奸雄”“行殇”直到你下回合开始。"},
		{name: "伏间", text: "锁定技，结束阶段，你随机观看一名其他角色的X张手牌（X为全场手牌数最少的角色的手牌数）。"},
	}},
	{gid: 354, name: "左棻", pack: "other", kingdom: "jin", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "诏颂", text: "其他角色摸牌阶段结束时，若其没有本技能的标记，你可以令其正面朝上交给你一张手牌，其根据此牌类型获得对应标记：•锦囊牌(\"诔\")：进入濒死时，回复至1点体力并摸一张牌；•装备牌(\"赋\")：出牌阶段开始时，弃置一名角色区域里至多两张牌；•基本牌(\"颂\")：使用【杀】指定唯一目标时，多指定至多两个目标。"},
		{name: "离思", text: "当你于回合外使用牌置入弃牌堆时，你可以令一名手牌数小于等于你的其他角色获得之。"},
	}},
	{gid: 355, name: "董昭", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "先略", text: "主公的回合开始时，你可以记录一张普通锦囊牌。每回合限一次，当其他角色使用记录牌后，你摸两张牌并将之分配给任意角色，然后重新记录一张普通锦囊牌。"},
		{name: "造王", text: "限定技，出牌阶段，你可以令一名角色增加1点体力上限、回复1点体力并摸三张牌，若其为：•忠臣，当主公死亡时与主公交换身份牌；•反贼，当其被主公或忠臣杀死时，主公方获胜。"},
	}},
	{gid: 356, name: "吾彦", pack: "other", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "澜疆", text: "结束阶段，你可以令所有手牌数大于等于你的角色依次选择是否令你摸一张牌。选择完成后，你可以对手牌数等于你的其中一名角色造成1点伤害，然后令手牌数小于你的其中一名角色摸一张牌。"},
	}},
	{gid: 358, name: "宣公主", pack: "other", kingdom: "jin", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "高陵", text: "隐匿。当你于其他角色回合登场时，你可以令一名角色回复1点体力。"},
		{name: "齐眉", text: "准备阶段，你可以选择一名其他角色，然后直到你的下回合开始，你获得以下效果（每回合每项限一次）： 1.当你或其手牌数变化后，若与对方手牌数相等，对方摸一张牌； 2.当你或其体力值变化后，若与对方体力值相等，对方摸一张牌。"},
		{name: "追姬", text: "出牌阶段开始时，你可以选择一项： 1.回复1点体力，然后本阶段结束时弃置两张牌； 2.摸两张牌，然后本阶段结束时失去1点体力。"},
	}},
	{gid: 360, name: "司马朗", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "郡兵", text: "每名角色的结束阶段，若其手牌数小于等于1，其可以摸一张牌并交给你所有手牌，然后你交给其等量张牌。"},
		{name: "去疾", text: "出牌阶段限一次，你可以弃置X张牌令至多X名角色各回复1点体力（X为你已损失体力值），若弃置牌中有黑色牌，你失去1点体力。"},
	}},
	{gid: 362, name: "王基", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "奇制", text: "当你于回合内使用非装备牌指定目标后，你可以弃置另一名角色一张牌，然后令其摸一张牌。"},
		{name: "进趋", text: "结束阶段，你可以摸两张牌，然后将手牌弃至X张（X为你本回合发动“奇制”的次数）。"},
	}},
	{gid: 363, name: "步骘", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "弘德", text: "当你一次获得至少两张手牌或失去至少两张牌后，你可以令一名其他角色摸一张牌。"},
		{name: "定叛", text: "出牌阶段限X次（X为存活反贼数），你可以令一名装备区里有牌的角色摸一张牌并选择一项： 1.你弃置其装备区里一张牌； 2.其获得其装备区里的所有牌并受到1点伤害。"},
	}},
	{gid: 364, name: "李通", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "推锋", text: "当你受到1点伤害后，你可以将一张牌置于你的武将牌上，称为“锋”。准备阶段，你移去所有“锋”，摸两倍数量的牌，你本回合使用【杀】的限制次数+X（X为你本回合移去“锋”的数量）。"},
	}},
	{gid: 365, name: "糜竺", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "资援", text: "出牌阶段限一次，你可以交给一名其他角色任意张点数相加等于13的手牌，然后令其回复1点体力。"},
		{name: "巨贾", text: "锁定技，你的初始手牌和手牌上限+X（X为你的体力上限）。"},
	}},
	{gid: 366, name: "董白", pack: "other", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "连诛", text: "出牌阶段限一次，你可以展示并交给一名其他角色一张牌，若此牌为黑色，其选择一项： 1.你摸两张牌；2.弃置两张牌。"},
		{name: "黠慧", text: "锁定技，你的黑色牌不计入手牌上限。当其他角色获得你的黑色牌时，其不能使用、打出、弃置这些牌直到其体力值减少。"},
	}},
	{gid: 367, name: "赵襄", pack: "other", kingdom: "shu", gender: "female", hp: 4, skills: []officialRosterSkill{
		{name: "芳魂", text: "当你使用【杀】造成伤害或受到【杀】的伤害后，你获得与伤害值等量枚“梅影”标记。你可以移除1枚“梅影”发动“龙胆”并摸一张牌。"},
		{name: "扶汉", text: "限定技，准备阶段，你可以移除所有“梅影”，从五张蜀势力武将牌中选择一张替换你的武将牌，并将体力上限调整为本局累计移除的“梅影”数（至少为2，至多为8），然后回复1点体力。"},
	}},
	{gid: 368, name: "贺齐", pack: "other", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "绮胄", text: "锁定技，若你装备区里牌的花色数大于等于以下值，你视为拥有：1.“短兵”；2.“英姿”；3.“奋威”；4.“澜疆”。"},
		{name: "闪袭", text: "出牌阶段限一次，你可以展示你与一名攻击范围内不包含你的角色共计至多X张手牌（X为你的空装备栏数），然后弃置其中的【闪】，若如此做，你获得其一张未以此法展示的牌。"},
	}},
	{gid: 369, name: "董允", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "秉正", text: "出牌阶段结束时，你可以令手牌数不等于体力值的一名角色弃置一张手牌或摸一张牌。然后若其手牌数等于体力值，你摸一张牌，且可以交给其一张牌。"},
		{name: "舍宴", text: "当你成为一张普通锦囊牌的目标时，你可以令此牌增加一个目标或对一个目标无效（有效目标数至少为1）。"},
	}},
	{gid: 370, name: "马忠", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "抚蛮", text: "出牌阶段，每名角色限一次，你可以交给一名其他角色一张手牌令之视为【杀】。当其使用此【杀】后，你摸一张牌，若造成伤害，你改为摸两张牌。"},
	}},
	{gid: 371, name: "阚泽", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "下书", text: "出牌阶段开始时，你可以交给一名其他角色所有手牌，然后其展示任意张手牌，你选择获得其： 1.以此法展示的牌； 2.未以此法展示的手牌。"},
		{name: "宽释", text: "结束阶段，你可以选择一名角色，当其于你下回合开始前受到大于1点的伤害时，你防止之并跳过下回合摸牌阶段。"},
	}},
	{gid: 372, name: "王允", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "连计", text: "出牌阶段限一次，你可以弃置一张手牌令一名其他角色随机使用牌堆中一张武器牌，然后其选择一项： 1.对你指定的一名角色使用【杀】； 2.你将其装备区的武器交给一名角色。"},
		{name: "谋逞", text: "觉醒技，准备阶段，若你本局“连计”中使用的【杀】造成过伤害，你失去“连计”并获得“矜功”。"},
	}},
	{gid: 373, name: "诸葛果", pack: "other", kingdom: "shu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "祈禳", text: "当你使用装备牌时，你可以获得牌堆中一张锦囊牌，若此牌为：•普通锦囊牌：你使用此牌指定唯一目标时可以多指定一个目标；•延时锦囊牌：你下回合“羽化”观看的牌数+1（至多为5）。"},
		{name: "羽化", text: "锁定技，弃牌阶段，你的锦囊牌和装备牌不计入手牌上限。准备阶段和结束阶段，你观看牌堆顶的一张牌并将其置于牌堆顶或牌堆底。"},
	}},
	{gid: 374, name: "麹义", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "伏骑", text: "锁定技，与你距离为1的其他角色不能使用或打出牌响应你使用的牌。"},
		{name: "骄恣", text: "锁定技，若你的手牌数为全场唯一最多，你造成或受到的伤害值+1。"},
	}},
	{gid: 375, name: "戏志才", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "天妒", text: "当你的判定牌生效后，你可以获得此牌。"},
		{name: "先辅", text: "锁定技，游戏开始时，你选择一名其他角色，在本局中：•当其受到伤害后，你受到等量伤害；•当其回复体力后，你回复等量体力。"},
		{name: "筹策", text: "当你受到1点伤害后，你可以判定，若结果为：•红色，你令一名角色摸一张牌，若其为“先辅”目标，改为摸两张牌；•黑色，你弃置一名角色区域里的一张牌。"},
	}},
	{gid: 376, name: "孙乾", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "谦雅", text: "当你成为锦囊牌的目标后，你可以交给一名其他角色任意张手牌。"},
		{name: "说盟", text: "出牌阶段结束时，你可以拼点：•若你赢，你视为使用【无中生有】；•若你没赢，被拼点者视为对你使用【过河拆桥】。"},
	}},
	{gid: 377, name: "卑弥呼", pack: "other", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "纵傀", text: "回合开始前，你可以令一名没有“傀”标记的其他角色获得“傀”。每轮开始时，体力值最少且没有“傀”的一名其他角色获得“傀”。"},
		{name: "骨疽", text: "锁定技，当有“傀”的角色受到伤害后，你摸一张牌。"},
		{name: "拜假", text: "觉醒技，准备阶段，若你因“骨疽”获得的牌数大于等于7，你增加1点体力上限并回复1点体力，然后令所有没有“傀”的其他角色获得“傀”，最后你失去“骨疽”，获得“蚕食”。"},
	}},
	{gid: 378, name: "刘琦", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "问计", text: "出牌阶段开始时，你可以令一名其他角色交给你一张牌，然后你本回合使用的与此牌同名的牌不能被其他角色响应。"},
		{name: "屯江", text: "结束阶段，若你未跳过本回合的出牌阶段且于此阶段未使用牌指定过其他角色为目标，你可以摸与全场势力数等量张牌。"},
	}},
	{gid: 379, name: "鲁芝", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "清忠", text: "出牌阶段开始时，你可以摸两张牌，若如此做，本阶段结束时，你与手牌数最少的角色交换手牌。"},
		{name: "卫境", text: "每轮限一次，你可以视为使用一张【杀】或【闪】。"},
	}},
	{gid: 400, name: "严颜", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "拒战", text: "转换技： 阳：当你成为其他角色使用【杀】的目标后，你可以与其各摸一张牌，然后其本回合不能再对你使用牌。  阴：当你使用【杀】指定一名角色为目标后，你可以获得其一张牌，然后你本回合不能再对其使用牌。###转换技： 阳：当你成为其他角色使用【杀】的目标后，你可以与其各摸一张牌，然后其本回合不能再对你使用牌。  阴：当你使用【杀】指定一名角色为目标后，你可以获得其一张牌，然后你本回合不能再对其使用牌。###转换技： 阳：当你成为其他角色使用【杀】的目标后，你可以与其各摸一张牌，然后其本回合不能再对你使用牌。  阴：当你使用【杀】指定一名角色为目标后，你可以获得其一张牌，然后你本回合不能再对其使用牌。"},
	}},
	{gid: 401, name: "王平", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "飞军", text: "出牌阶段限一次，你可以弃置一张牌，然后选择一项：1.令一名手牌数大于你的角色交给你一张牌；2.令一名装备区里牌数大于你的角色弃置一张装备区里的牌。"},
		{name: "兵略", text: "锁定技，当你首次对一名角色发动“飞军”时，你摸两张牌。"},
	}},
	{gid: 402, name: "陆绩", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "怀橘", text: "锁定技，游戏开始时，你获得3枚“橘”标记。当有“橘”的角色受到伤害时，防止此伤害并移除1枚“橘”。有“橘”的角色摸牌阶段多摸一张牌。"},
		{name: "遗礼", text: "出牌阶段开始时，你可以失去1点体力或移除1枚“橘”，然后令一名其他角色获得1枚“橘”。"},
		{name: "整论", text: "若你没有“橘”，你可以跳过摸牌阶段并获得1枚“橘”。"},
	}},
	{gid: 403, name: "孙亮", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "溃诛", text: "弃牌阶段结束时，你可以选择一项： 1.令至多X名角色各摸一张牌； 2.对任意名体力值之和为X的角色各造成1点伤害。（X为你本阶段弃置的牌数）"},
		{name: "掣政", text: "锁定技，你防止于你的出牌阶段对攻击范围内不包含你的角色造成的伤害。出牌阶段结束时，若你本阶段使用的牌数小于这些角色数，你弃置其中一名角色一张牌。"},
		{name: "立军", text: "主公技，其他吴势力角色出牌阶段限一次，当其使用【杀】后，其可以令你获得之，然后你可以令其摸一张牌且此回合使用【杀】的限制次数+1。"},
	}},
	{gid: 404, name: "蒯越蒯良", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "荐降", text: "当你成为其他角色使用牌的目标后，你可以令手牌数最少的一名角色摸一张牌。"},
		{name: "审时", text: "转换技： 阳：出牌阶段限一次，你可以交给手牌数最多的其他角色一张牌，并对其造成1点伤害。若其因此死亡，你可以令一名角色将手牌摸至四张。  阴：当其他角色对你造成伤害后，你可以观看其手牌，并交给其一张牌。当前回合结束阶段，若其未失去此牌，你将手牌摸至四张。###转换技： 阳：出牌阶段限一次，你可以交给手牌数最多的其他角色一张牌，并对其造成1点伤害。若其因此死亡，你可以令一名角色将手牌摸至四张。  阴：当其他角色对你造成伤害后，你可以观看其手牌，并交给其一张牌。当前回合结束阶段，若其未失去此牌，你将手牌摸至四张。###转换技： 阳：出牌阶段限一次，你可以交给手牌数最多的其他角色一张牌，并对其造成1点伤害。若其因此死亡，你可以令一名角色将手牌摸至四张。  阴：当其他角色对你造成伤害后，你可以观看其手牌，并交给其一张牌。当前回合结束阶段，若其未失去此牌，你将手牌摸至四张。"},
	}},
	{gid: 406, name: "许攸", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "成略", text: "转换技，出牌阶段限一次： 阳：你可以摸一张牌并弃置两张手牌； 阴：你可以摸两张牌并弃置一张手牌。然后你本阶段使用与弃置牌花色相同的牌无距离和次数限制。###转换技，出牌阶段限一次： 阳：你可以摸一张牌并弃置两张手牌。 阴：你可以摸两张牌并弃置一张手牌。然后你本阶段使用与弃置牌花色相同的牌无距离和次数限制。###转换技，出牌阶段限一次： 阳：你可以摸一张牌并弃置两张手牌。 阴：你可以摸两张牌并弃置一张手牌。然后你本阶段使用与弃置牌花色相同的牌无距离和次数限制。"},
		{name: "恃才", text: "当你每回合首次使用一种类型的牌后，你可以将之置于牌堆顶，然后摸一张牌。"},
		{name: "寸目", text: "锁定技，当你摸牌时，你改为从牌堆底摸牌。"},
	}},
	{gid: 407, name: "卢植", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "明任", text: "游戏开始时，你摸两张牌，然后将你的一张手牌置于你的武将牌上，称为“任”。结束阶段，你可以用手牌替换“任”。"},
		{name: "贞良", text: "转换技： 阳：出牌阶段限一次，你可以选择攻击范围内的一名其他角色，然后弃置一张与“任”颜色相同的牌对其造成1点伤害。 阴：当你于回合外使用或打出的牌置入弃牌堆时，若此牌与“任”颜色相同，你可以令一名角色摸一张牌。<br>###转换技： 阳：出牌阶段限一次，你可以选择攻击范围内的一名其他角色，然后弃置一张与“任”颜色相同的牌对其造成1点伤害。  阴：当你于回合外使用或打出的牌置入弃牌堆时，若此牌与“任”颜色相同，你可以令一名角色摸一张牌。###转换技：  阳：出牌阶段限一次，你可以选择攻击范围内的一名其他角色，然后弃置一张与“任”颜色相同的牌对其造成1点伤害。  阴：当你于回合外使用或打出的牌置入弃牌堆时，若此牌与“任”颜色相同，你可以令一名角色摸一张牌。"},
	}},
	{gid: 408, name: "郝昭", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "镇骨", text: "结束阶段，你可以选择一名其他角色，本回合结束时和其下回合结束时，其将手牌调整至与你手牌数相同（至多摸至五张）。"},
	}},
	{gid: 409, name: "陈到", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "往烈", text: "你出牌阶段使用的首张牌无距离限制。当你于出牌阶段使用基本牌或普通锦囊牌时，你可以令此牌不能被响应，然后你本阶段不能再使用牌。"},
	}},
	{gid: 410, name: "诸葛瞻", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "罪论", text: "结束阶段，你可以观看牌堆顶三张牌，然后你每满足一项条件，便获得其中一张牌，将剩余牌以任意顺序置于牌堆顶（1.本回合造成过伤害；2.本回合未弃置过牌；3.手牌数全场最少）。若均不满足，你与一名其他角色失去1点体力。"},
		{name: "父荫", text: "锁定技，当你每回合首次成为其他角色【杀】或【决斗】的目标后，若其手牌数大于等于你，此牌对你无效。"},
	}},
	{gid: 411, name: "周妃", pack: "other", kingdom: "wu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "良姻", text: "当每回合首次有牌移出/移入游戏后，你可以与一名其他角色各摸/弃置一张牌，然后你可以令其中一名手牌数为X的角色回复1点体力（X为“箜声”牌数）。"},
		{name: "箜声", text: "准备阶段，你可以将任意张牌置于你的武将牌上。结束阶段，你获得“箜声”牌中的非装备牌，然后令一名角色使用剩余“箜声”牌并失去1点体力。"},
	}},
	{gid: 413, name: "毌丘俭", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "征荣", text: "当你使用【杀】或伤害锦囊牌时，你可以选择其中一个手牌数大于等于你的目标角色，将其一张牌置于你的武将牌上，称为“荣”。"},
		{name: "鸿举", text: "觉醒技，准备阶段，若“荣”的数量大于等于3，你用任意手牌替换等量的“荣”，减少1点体力上限并获得“清侧”。"},
	}},
	{gid: 414, name: "陆抗", pack: "other", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "谦节", text: "锁定技，当你进入连环状态时，你防止之。你不能成为延时锦囊牌和其他角色拼点的目标。"},
		{name: "决堰", text: "出牌阶段限一次，你可以废除一个装备栏并于本回合获得对应效果：•武器栏，使用【杀】的限制次数+3；•防具栏，摸三张牌且手牌上限+3；•坐骑栏，使用牌无距离限制；•宝物栏，获得“集智”。"},
		{name: "破势", text: "觉醒技，准备阶段，若你的装备栏均被废除或体力值为1，你减少1点体力上限，将手牌摸至体力上限，失去“决堰”并获得“怀柔”。"},
	}},
	{gid: 415, name: "张绣", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "雄乱", text: "限定技，出牌阶段，你可以指定一名其他角色并废除你的判定区和装备区，然后你本回合对其使用牌无距离和次数限制，其本回合不能使用和打出手牌。"},
		{name: "从谏", text: "当你成为锦囊牌的目标时，若此牌的目标数大于1，你可以交给其中一名目标角色一张牌，然后摸一张牌，若你给出的牌是装备牌，改为摸两张牌。"},
	}},
	{gid: 416, name: "司马徽", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "荐杰", text: "首回合开始时，你依次令两名其他角色获得“龙印”“凤印”标记。出牌阶段限一次（你的第一回合外），或当有“龙印”或“凤印”的角色死亡时，你可以转移“龙印”“凤印”。“龙印”视为拥有“火计”；“凤印”视为拥有“连环”；皆有时，可以弃置“龙印”“凤印”发动“业炎”。"},
		{name: "称好", text: "当一名角色受到属性伤害后，若其处于连环状态且是此伤害传导的起点，你可以观看牌堆顶一张牌并分配给任意角色，全场每有一名角色处于连环状态，便可多观看一张。"},
		{name: "隐士", text: "锁定技，当你受到属性伤害或锦囊牌造成的伤害时，若你没有“龙印”“凤印”且装备区里没有防具牌，你防止此伤害。"},
	}},
	{gid: 417, name: "徐荣", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "凶镬", text: "游戏开始时，你获得3枚“暴戾”标记(标记上限为3)。出牌阶段，你可以交给一名其他角色1枚“暴戾”标记，你对其造成的伤害+1，且其出牌阶段开始时移除“暴戾”标记并随机执行一项： 1.受到1点火焰伤害且本回合不能使用【杀】指定你为目标； 2.失去1点体力且本回合手牌上限-1； 3.你随机获得其一张手牌和一张装备区里的牌。"},
		{name: "杀绝", text: "锁定技，当其他角色进入濒死状态时，你获得1枚“暴戾”标记，然后若其需要超过一张【桃】或【酒】救回，你获得使其进入此濒死状态的牌。"},
	}},
	{gid: 418, name: "李傕", pack: "other", kingdom: "qun", gender: "male", hp: 6, skills: []officialRosterSkill{
		{name: "狼袭", text: "准备阶段，你可以对一名体力值小于等于你的其他角色造成0~2点随机伤害。"},
		{name: "亦算", text: "出牌阶段限一次，当你使用的锦囊牌置入弃牌堆时，你可以减少1点体力上限获得之。"},
	}},
	{gid: 419, name: "张济", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "掠命", text: "出牌阶段限一次，你选择一名装备区里牌数少于你的其他角色，令其选择一个点数，然后你判定，若其选择的点数与判定牌点数：•相同，你对其造成2点伤害；•不同，你随机获得其区域里的一张牌。"},
		{name: "屯军", text: "限定技，出牌阶段，你可以选择一名角色，你每发动过一次“掠命”，其便随机使用牌堆中的一张不同副类型的装备牌。"},
	}},
	{gid: 420, name: "苏飞", pack: "other", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "联翩", text: "每回合限三次，当你于出牌阶段使用牌连续指定同一名角色为目标时，你可以摸一张牌，然后你可以将此牌交给该角色。"},
	}},
	{gid: 421, name: "黄权", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "点虎", text: "锁定技，游戏开始时，你指定一名其他角色，在本局中，当你对其造成伤害或其回复体力后，你摸一张牌。"},
		{name: "谏计", text: "出牌阶段限一次，你可以令一名其他角色摸一张牌，然后其可以使用此牌。"},
	}},
	{gid: 422, name: "唐咨", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "兴棹", text: "锁定技，若全场已受伤角色数大于等于：•1，你视为拥有“恂恂”；•2，当你使用装备牌时，你摸一张牌；•3，你跳过弃牌阶段。"},
	}},
	{gid: 423, name: "樊稠", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "兴乱", text: "出牌阶段限一次，当你使用牌后，你可以选择一项： 1.获得场上一张点数为6的牌； 2.从牌堆中两张点数为6的牌中选择一张获得（没有则摸一张牌）； 3.令一名其他角色弃置一张点数为6的牌或交给你一张牌。"},
	}},
	{gid: 424, name: "郭汜", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "贪狈", text: "出牌阶段限一次，你可以令一名其他角色选择一项： 1.你随机获得其区域里一张牌，本回合不能对其使用牌； 2.你本回合对其使用牌无距离和次数限制。"},
		{name: "伺盗", text: "出牌阶段限一次，当你对一名其他角色连续使用两张牌后，你可以将一张手牌当【顺手牵羊】对其使用（须合法）。"},
	}},
	{gid: 425, name: "张琪瑛", pack: "other", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "法箓", text: "锁定技，当你的牌因弃置置入弃牌堆后，你根据花色获得1枚对应标记：•黑桃“紫微”；•梅花“后土”；•红桃“玉清”；•方片“勾陈”（每种至多1枚）。游戏开始时，你获得以上四种标记。"},
		{name: "真仪", text: "你可以在以下时机移除相应标记并触发效果：•“紫微”：当一张判定牌生效前，你将判定结果改为黑桃5或红桃5；•“后土”：当你处于濒死状态时，你将一张手牌当【桃】使用；•“玉清”：当你造成伤害时，你判定，若为黑色则此伤害+1；•“勾陈”：当你受到属性伤害后，你获得牌堆中三种类型的牌各一张。"},
		{name: "点化", text: "准备阶段或结束阶段，你可以观看牌堆顶的X张牌（X为你“法箓”的标记数），然后将这些牌以任意顺序置于牌堆顶。"},
	}},
	{gid: 426, name: "曹纯", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "缮甲", text: "出牌阶段开始时，你可以摸三张牌，然后弃置3-X张牌（X为你本局失去过的装备牌数），若你未因“缮甲”弃置过牌或仅弃置过装备牌，你可以视为使用一张无距离限制的【杀】。"},
	}},
	{gid: 427, name: "许靖", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "誉虚", text: "当你于出牌阶段使用牌后，你可以摸一张牌，若如此做，当你本阶段使用下一张牌后，你不能以此法摸牌且须弃置一张牌。"},
		{name: "实荐", text: "当其他角色于其回合内使用第二张牌后，你可以弃置一张牌，令其于本回合获得“誉虚”。"},
	}},
	{gid: 428, name: "王粲", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "散文", text: "每回合限一次，当你获得牌后，若你有与这些牌同名的手牌，你可以展示之并弃置获得的同名牌，然后摸弃牌数两倍的牌。"},
		{name: "七哀", text: "限定技，当你进入濒死状态时，你可以令每名其他角色各交给你一张牌。"},
		{name: "登楼", text: "限定技，结束阶段，若你没有手牌，你可以观看牌堆顶的四张牌，然后获得其中的非基本牌，并使用其中的基本牌（不能使用则弃置）。"},
	}},
	{gid: 430, name: "袁谭袁尚", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "内伐", text: "出牌阶段开始时，你可以摸两张牌或获得场上一张牌，然后弃置一张牌。若弃置的牌是：•基本牌，你本回合不能使用锦囊牌和装备牌且【杀】的使用次数+X且目标+1；•非基本牌，你本回合不能使用基本牌，使用普通锦囊牌的目标可+1或-1（含【借刀】），前两次使用装备牌时摸X张牌（X为手牌中因本技能不能使用的牌且至多为5）。"},
	}},
	{gid: 431, name: "沙摩柯", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "蒺藜", text: "当你每回合使用或打出第X张牌时，你可以摸X张牌。（X为你的攻击范围）"},
	}},
	{gid: 432, name: "吕虔", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "威虏", text: "锁定技，当其他角色对你造成伤害后，其在你下回合出牌阶段开始时失去至1点体力，然后此阶段结束时其回复以此法失去的体力。"},
		{name: "赠刀", text: "限定技，出牌阶段，你可以将装备区里任意张牌置于一名其他角色的武将牌上。当其造成伤害时，其移除一张“赠刀”牌令此伤害+1。"},
	}},
	{gid: 433, name: "孙邵", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "弼政", text: "摸牌阶段结束时，你可以令一名其他角色摸两张牌，然后你与其之中手牌数大于体力上限的角色弃置两张牌。"},
		{name: "佚典", text: "当你使用基本牌或普通锦囊牌指定目标时，若此牌在弃牌堆中没有同名牌，你可以为此牌多指定一个目标（无距离限制）。"},
	}},
	{gid: 434, name: "吕旷吕翔", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "齐攻", text: "当你使用的仅指定单一目标的【杀】被【闪】抵消后，你可以令一名角色对此目标再使用一张无距离限制的【杀】，此【杀】不可被响应。"},
		{name: "列侯", text: "出牌阶段限一次，你可以令你攻击范围内一名有手牌的角色交给你一张手牌，若如此做，你将一张手牌交给你攻击范围内的另一名其他角色。"},
	}},
	{gid: 435, name: "辛毗", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "持节", text: "每回合限一次，当你受到其他角色的伤害后，你可以令伤害牌无效；当其他角色对你使用牌后，若此牌未造成伤害，你可以获得之。"},
		{name: "引裾", text: "限定技，出牌阶段，你可以指定一名其他角色，你本回合防止对其造成的伤害并改为令其回复等量体力，且当你本回合使用牌指定其为目标后，你与其各摸一张牌。"},
	}},
	{gid: 436, name: "花鬘", pack: "other", kingdom: "shu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "蛮裔", text: "锁定技，【南蛮入侵】对你无效。"},
		{name: "蛮嗣", text: "出牌阶段限一次，你可以将所有手牌当【南蛮入侵】使用。当一名角色受到【南蛮入侵】的伤害后，你摸一张牌。"},
		{name: "薮影", text: "每回合限一次，当你对其他角色/其他角色对你使用牌指定唯一目标后，若此牌不是你本回合对其/其对你使用的第一张牌，你可以弃置一张牌获得此牌/令此牌对你无效。"},
		{name: "战缘", text: "觉醒技，准备阶段，若你因“蛮嗣”累计获得的牌数大于7，你增加1点体力上限并回复1点体力，且可以选择一名男性角色，你与其获得技能“系力”，然后你失去“蛮嗣”。"},
	}},
	{gid: 437, name: "丁原", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "慈孝", text: "准备阶段，若没有角色有“义子”标记，你可以令一名其他角色获得1枚“义子”标记，否则你可以弃置一张牌转移“义子”标记。有“义子”标记的角色视为拥有“叛弑”。"},
		{name: "先率", text: "锁定技，当一名角色造成伤害后，若此伤害是本轮首次造成伤害，你摸一张牌，若其为你，你对受到伤害的角色造成1点伤害。"},
	}},
	{gid: 438, name: "曹嵩", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "礼赂", text: "摸牌阶段，你可以改为将手牌摸至体力上限（至多摸至五张），然后交给一名其他角色至少一张手牌，若你首次以此法交出牌或交出的牌数大于上次以此法交出的牌数，你增加1点体力上限并回复1点体力。"},
		{name: "翊正", text: "结束阶段，你可以选择一名其他角色，然后直到你的下回合开始，当其造成伤害或回复体力时，若其体力上限小于你，你减少1点体力上限，然后此伤害值或回复值+1。"},
	}},
	{gid: 439, name: "卞夫人", pack: "other", kingdom: "wei", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "挽危", text: "每回合限一次，当你的牌被其他角色弃置或获得后，你可以从牌堆获得一张同名牌（无同名牌则改为摸一张牌）。"},
		{name: "约俭", text: "每回合限两次，当其他角色对你使用的牌置入弃牌堆时，你可以展示所有手牌，若花色与此牌均不同，你获得此牌。"},
	}},
	{gid: 459, name: "审配", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "刚直", text: "锁定技，其他角色对你造成的伤害，和你对其他角色造成的伤害均视为失去体力。"},
		{name: "备战", text: "回合结束后，你可以令一名角色将手牌摸至X张（X为其体力上限且至多为5）。其下回合开始时，若其手牌数全场最多，其此回合使用牌不能指定其他角色为目标。"},
	}},
	{gid: 460, name: "荀谌", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "锋略", text: "出牌阶段开始时，你可以拼点：•若你赢，被拼点者将其每个区域各一张牌交给你；•若你没赢，你交给被拼点者一张牌。拼点结算后你可以令其获得你的拼点牌。"},
		{name: "谋识", text: "出牌阶段限一次，你可以交给一名角色一张手牌，然后当其于其下回合出牌阶段对一名角色首次造成伤害后，你摸一张牌。"},
	}},
	{gid: 461, name: "高览", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "袭营", text: "出牌阶段开始时，你可以弃置手中一张非基本牌，令所有其他角色选择一项： 1.弃置一张牌； 2.本回合不能使用或打出牌。若如此做，结束阶段，若你于本回合出牌阶段造成过伤害，你获得牌堆中一张【杀】或伤害锦囊牌。"},
	}},
	{gid: 464, name: "张陵", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "虎骑", text: "锁定技，你计算与其他角色的距离-1。当你于回合外受到伤害后，你判定，若结果为红色，你视为对伤害来源使用一张【杀】。"},
		{name: "授符", text: "出牌阶段限一次，你可以摸一张牌，然后将一张手牌置于一名没有“箓”的其他角色的武将牌上，称为“箓”，其不能使用和打出与“箓”类型相同的牌。当其受到伤害或于弃牌阶段弃置至少两张与“箓”类型相同的牌后，将“箓”置入弃牌堆。"},
	}},
	{gid: 465, name: "吕凯", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "图南", text: "出牌阶段限一次，你可以令一名其他角色观看牌堆顶的一张牌，然后令其选择一项： 1.使用此牌（无距离限制）； 2.将此牌当普通【杀】使用。"},
		{name: "闭境", text: "结束阶段，你可以将一张手牌标记为“闭境”。若你于回合外失去“闭境”牌，当前回合角色弃牌阶段开始时，其须弃置两张牌。准备阶段，你弃置手中的“闭境”牌。"},
	}},
	{gid: 466, name: "张昌蒲", pack: "other", kingdom: "wei", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "严教", text: "出牌阶段限一次，你可以令一名其他角色亮出牌堆顶4张牌并将之分成点数之和相等的两组，你与其各获得其中一组，若剩余牌数大于1，你本回合手牌上限-1。"},
		{name: "省身", text: "当你受到伤害后，你可以摸随机1~2张牌且令下次“严教”亮出的牌数+X（X为你已损失体力值，至多亮出十张）。"},
	}},
	{gid: 467, name: "蒋干", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "伪诚", text: "当其他角色获得你的手牌后，若你的手牌数小于体力值，你可以摸一张牌。"},
		{name: "盗书", text: "出牌阶段限一次，你可以选择一种花色并获得一名角色一张手牌，若此牌花色与你选择的花色：•相同，你对其造成1点伤害且本技能视为未发动；•不同，你交给其一张与此牌花色不同的手牌（若没有，你展示所有手牌）。"},
	}},
	{gid: 468, name: "周鲂", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "诱敌", text: "结束阶段，你可以令一名其他角色弃置你一张手牌，若不为：•【杀】，你获得其一张牌；•黑色牌，你摸一张牌。"},
		{name: "断发", text: "出牌阶段，你可以弃置任意张黑色牌，然后摸等量张牌。你本阶段以此法弃置的总牌数不能大于你的体力上限。"},
	}},
	{gid: 469, name: "曹爽", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "托孤", text: "当一名角色死亡时，你可以令其选择其武将牌上的一个技能（限定技、觉醒技、主公技和包含隐匿的技能除外），你失去上次以此法获得的技能，然后获得此技能。"},
		{name: "擅专", text: "当你对一名其他角色造成伤害后，若其判定区没有牌，你可以将其一张牌置于其判定区，若此牌不是延时锦囊牌，则红色牌视为【乐不思蜀】，黑色牌视为【兵粮寸断】。结束阶段，若你本回合未造成伤害，你可以摸一张牌。"},
	}},
	{gid: 472, name: "潘濬", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "观微", text: "每回合限一次，每名角色出牌阶段结束时，若其本回合使用过至少两张牌且这些牌花色均相同，你可以弃置一张牌，令其摸两张牌并执行一个额外的出牌阶段。"},
		{name: "公清", text: "锁定技，当你受到伤害时，若伤害来源攻击范围：•小于3，你只受到1点伤害；•大于3，此伤害+1。"},
	}},
	{gid: 473, name: "严畯", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "观潮", text: "出牌阶段开始时，你可以选择一项：1.严格递增；2.严格递减。当你本回合使用牌时，若你本阶段使用过的所有牌的点数满足此项，你摸一张牌。"},
		{name: "逊贤", text: "每回合限一次，当你于回合外使用或打出的牌置入弃牌堆时，你可以将之交给一名手牌比你多的角色。"},
	}},
	{gid: 475, name: "卧龙凤雏", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "游龙", text: "转换技，每轮各限一次，你可以废除你装备区里的一个装备栏，视为使用一张未以此法使用过的： 阳：普通锦囊牌； 阴：基本牌。###转换技， 阳，每轮限一次，你可以废除你装备区里的一个装备栏，视为使用一张未以此法使用过的普通锦囊牌； 阴，每轮限一次，你可以废除你装备区里的一个装备栏，视为使用一张未以此法使用过的基本牌。###转换技， 阳，每轮限一次，你可以废除你装备区里的一个装备栏，视为使用一张未以此法使用过的普通锦囊牌。  阴，每轮限一次，你可以废除你装备区里的一个装备栏，视为使用一张未以此法使用过的基本牌。"},
		{name: "鸾凤", text: "限定技，当一名角色进入濒死状态时，若其体力上限大于等于你，你可以令其回复至3点体力，复原其装备栏，令其将手牌摸至6-X张（X为以此法复原的装备栏数）。若其是你，你复原“游龙”使用过的牌名。"},
	}},
	{gid: 476, name: "曹性", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "流矢", text: "出牌阶段，你可以将一张红桃牌置于牌堆顶，视为对一名角色使用一张无距离和次数限制的【杀】，若此【杀】造成伤害，其手牌上限-1。"},
		{name: "斩腕", text: "锁定技，当受到“流矢”效果影响的角色于弃牌阶段弃牌后，你摸等量张牌并移除其“流矢”效果。"},
	}},
	{gid: 477, name: "黄祖", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "挽弓", text: "锁定技，若你使用的上一张牌是基本牌，你使用【杀】无距离和次数限制且造成的伤害+1。"},
	}},
	{gid: 478, name: "潘淑", pack: "other", kingdom: "wu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "威仪", text: "每名角色限一次，当一名角色受到伤害后，若其体力值：•大于等于你，你可以令其失去1点体力；•小于等于你，你可以令其回复1点体力。"},
		{name: "锦织", text: "当你需要使用或打出基本牌时，你可以弃置X张颜色相同的牌（X为你本轮发动本技能的次数），然后摸一张牌，视为你使用或打出此基本牌。"},
	}},
	{gid: 481, name: "黄承彦", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "观虚", text: "出牌阶段限一次，你可以观看一名其他角色的手牌，并可以将其中一张手牌与牌堆顶五张牌中的一张交换，若如此做，你弃置其手牌中三张花色相同的牌。"},
		{name: "雅士", text: "当你受到伤害后，你可以选择一项： 1.令伤害来源的非锁定技失效直到其下个回合开始； 2.对一名其他角色执行“观虚”的效果。"},
	}},
	{gid: 482, name: "高干", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "拒关", text: "出牌阶段限一次，你可将一张手牌当【杀】或【决斗】使用。若受到此牌伤害的角色未在你的下回合开始前对你造成过伤害，你的下个摸牌阶段摸牌数+2。"},
	}},
	{gid: 483, name: "杜袭", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "驱徙", text: "限定技，出牌阶段结束时，你可以跳过弃牌阶段并翻至背面，选择两名手牌数不同的其他角色，其中手牌少的角色获得另一名角色一张牌并获得“丰”，另一名角色获得“歉”。有“丰”的角色摸牌阶段摸牌数+1，有“歉”的角色摸牌阶段摸牌数-1。当有“丰”或“歉”的角色死亡时，或每轮开始时，你可以转移“丰”“歉”。"},
		{name: "避凶", text: "锁定技，若你于弃牌阶段弃置了手牌，直到你的下回合开始，其他角色不能使用与这些牌花色相同的牌指定你为目标。"},
	}},
	{gid: 487, name: "刘辩", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "诗怨", text: "每回合每项限一次，当你成为其他角色使用牌的目标后： 1.若其体力值比你多，你摸三张牌； 2.若其体力值与你相同，你摸两张牌； 3.若其体力值比你少，你摸一张牌。"},
		{name: "毒逝", text: "锁定技，当你处于濒死状态时，其他角色不能对你使用【桃】。当你死亡时，你令一名其他角色获得“毒逝”。"},
		{name: "余威", text: "主公技，锁定技，其他群雄角色的回合内，你的“诗怨”改为每回合每项限两次。"},
	}},
	{gid: 488, name: "杨仪", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "狷狭", text: "结束阶段，你可以视为对一名其他角色依次使用至多两张不同的仅指定单一目标且目标不为自己的普通锦囊牌，然后其下个结束阶段可以视为对你使用等量张【杀】。"},
		{name: "定措", text: "每回合限一次，当你造成或受到伤害后，你可以摸两张牌，若这两张牌颜色不同，你弃置一张手牌。"},
	}},
	{gid: 489, name: "朱灵", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "急陷", text: "摸牌阶段结束时，你可以视为对满足以下任一条件的目标使用一张【杀】并摸X张牌（X为满足的条件数）：装备区有防具，技能数比你多，未受伤；若此【杀】没有对其造成伤害，你失去1点体力。"},
	}},
	{gid: 490, name: "王双", pack: "other", kingdom: "wei", gender: "male", hp: 8, skills: []officialRosterSkill{
		{name: "追猎", text: "锁定技，你使用【杀】无距离限制。当你使用【杀】指定攻击范围外的角色为目标后，此【杀】无次数限制且你判定，若为武器牌或坐骑牌，此【杀】伤害值等于其体力值，否则你失去1点体力。"},
	}},
	{gid: 491, name: "冯方女", pack: "other", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "妆梳", text: "游戏开始时，你可以将一张“宝梳”置于你的装备区。每回合开始时，你可以弃置一张牌，根据此牌类型将一张“宝梳”置于其宝物区（若场上已有则移动到其宝物区）：•基本牌：【琼梳】；•锦囊牌：【犀梳】；•装备牌：【金梳】。“宝梳”进入非装备区时被销毁。"},
		{name: "垂涕", text: "每回合限一次，当你或装备区里有“宝梳”的角色的一张牌因弃置置入弃牌堆后，若你能使用此牌，你可以使用之（使用【杀】有次数限制）。"},
	}},
	{gid: 493, name: "田豫", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "扫狄", text: "当你使用【杀】或普通锦囊牌仅指定一名其他角色为目标时，你可以令你与其之间的角色均成为此牌的目标。"},
		{name: "追讨", text: "准备阶段，你可以令你与一名未以此法减少距离的其他角色的距离-1。当你对其造成伤害后，失去你以此法对其减少的距离。"},
	}},
	{gid: 494, name: "范疆张达", pack: "other", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "怨仇", text: "锁定技，你使用的黑色【杀】无视目标角色防具，其他角色对你使用的黑色【杀】无视你的防具。"},
		{name: "决生", text: "限定技，你可以视为使用一张伤害为X的【决斗】（X为目标角色本局使用【杀】的数量且至少为1），然后其获得本技能直到其下回合结束。"},
	}},
	{gid: 495, name: "陈登", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "丰积", text: "每轮开始时，你可以令你本轮以下至多两项数值-1： 1.摸牌阶段摸牌数； 2.出牌阶段使用【杀】的限制次数。你每选择一项，令一名其他角色本轮的对应项数值+2。本轮选择完成后，你未选择选项的数值+1。"},
		{name: "旋回", text: "准备阶段，你可以令本轮其他丰积角色与你交换对应丰积项效果，若如此做，本技能失效直到有角色死亡。"},
	}},
	{gid: 497, name: "羊祜", pack: "other", kingdom: "jin", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "怀远", text: "你的初始手牌称为“绥”。当你失去一张“绥”后，你为一名角色选择一项： 1.手牌上限+1；2.攻击范围+1；3.摸一张牌。当你死亡时，你可以令一名其他角色获得你以此法增加的手牌上限和攻击范围。"},
		{name: "崇信", text: "出牌阶段限一次，你可以与一名有手牌的其他角色各重铸一张牌。"},
		{name: "德彰", text: "觉醒技，回合开始时，若你没有“绥”，你减少1点体力上限并获得“卫戍”。"},
	}},
	{gid: 498, name: "清河公主", pack: "other", kingdom: "wei", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "谮构", text: "当你攻击范围内一名角色使用【闪】时，你可以弃置一张非基本牌或失去1点体力令此【闪】无效，然后你获得此【闪】。"},
		{name: "长姬", text: "每名角色的结束阶段，若你于此回合：•造成过伤害，你可以令其摸两张牌；•受到过伤害，你可以令其弃置两张牌。"},
	}},
	{gid: 499, name: "杨婉", pack: "other", kingdom: "shu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "诱言", text: "出牌和弃牌阶段各限一次，当你的牌因弃置置入弃牌堆后，你可以从牌堆中获得与弃置牌花色不同的牌各一张。"},
		{name: "追还", text: "结束阶段，你可以秘密选择一名角色，直到其下个准备阶段，此期间内对其造成过伤害的角色：•若体力值大于其，受到其造成的2点伤害；•若体力值小于等于其，随机弃置两张手牌。"},
	}},
	{gid: 500, name: "滕芳兰", pack: "other", kingdom: "wu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "落宠", text: "准备阶段或当你每回合首次受到伤害后，你可以选择一项，令一名角色： 1.回复1点体力；2.失去1点体力； 3.弃置两张牌； 4.摸两张牌。每轮每项每名角色限一次。"},
		{name: "哀尘", text: "锁定技，当你进入濒死状态时，若“落宠”选项数大于1，你移除其中一项。"},
	}},
	{gid: 501, name: "卫兹", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "援资", text: "每轮限一次，其他角色的准备阶段，你可以交给其所有手牌。若如此做，当其本回合造成伤害后，若其手牌数大于等于你，你可以摸两张牌。"},
		{name: "烈节", text: "当你受到伤害后，你可以弃置至多三张牌并摸等量张牌，然后你可以弃置伤害来源至多X张牌（X为你以此法弃置的红色牌数）。"},
	}},
	{gid: 502, name: "芮姬", pack: "other", kingdom: "wu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "巧力", text: "出牌阶段各限一次： 1.你可以将一张武器牌当【决斗】使用，此牌对目标角色造成伤害后，你摸与之攻击范围等量张牌，然后可以分配其中任意张牌； 2.你可以将一张非武器装备牌当【决斗】使用且不能被响应，然后于结束阶段随机获得一张装备牌。"},
		{name: "清靓", text: "每回合限一次，当你成为其他角色使用的【杀】或伤害锦囊牌的唯一目标时，你可以展示所有手牌并选择一项： 1.你与其各摸一张牌； 2.弃置一种花色的所有手牌，取消此目标。"},
	}},
	{gid: 503, name: "伊籍", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "机捷", text: "出牌阶段限一次，你可以观看牌堆底的一张牌，然后交给任意角色。"},
		{name: "急援", text: "当一名角色进入濒死状态或你交给一名其他角色牌时，你可以令其摸一张牌。"},
	}},
	{gid: 504, name: "唐姬", pack: "other", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "抗歌", text: "你首个回合开始时，选择一名其他角色。在本局中：•当其于其回合外获得牌时，你摸等量张牌（每回合至多三张）；•当其进入濒死状态时，你可以令其回复至1点体力（每轮限一次）；•当其死亡时，你弃置所有牌并失去1点体力。"},
		{name: "节烈", text: "当除“抗歌”角色外的其他角色对你造成伤害时，你可以防止之并选择一种花色，然后你失去X点体力（X为此伤害值），令“抗歌”角色从弃牌堆中随机获得X张此花色的牌。"},
	}},
	{gid: 507, name: "刘宏", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "鬻爵", text: "出牌阶段限一次，你可以废除一个装备栏，然后令一名有手牌的其他角色交给你一张手牌，其直到你的下回合开始获得“执笏。"},
		{name: "图兴", text: "锁定技，当你废除一个装备栏时，你增加1点体力上限并回复1点体力。当你的所有装备栏首次被废除后，你减少4点体力上限，并令你本局造成的伤害+1。"},
	}},
	{gid: 508, name: "郭槐", pack: "other", kingdom: "jin", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "哲妇", text: "当你于回合外使用或打出牌后，你可以令一名有手牌的其他角色选择弃置一张同名牌或受到1点伤害。"},
		{name: "遗毒", text: "当你使用【杀】或伤害锦囊牌后，你可以展示一名未受到此牌伤害的目标角色至多三张手牌，若颜色皆相同，你弃置这些牌。"},
	}},
	{gid: 509, name: "曹宪曹华", pack: "other", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "化木", text: "当你使用与本回合上一张使用的牌颜色不同的手牌后，你可以将之置于你的武将牌上，黑色/红色牌称为“灵杉”/“玉树”。"},
		{name: "前盟", text: "锁定技，当一名角色的“灵杉”“玉树”数量变化后，若两者相等或一项为0，你摸一张牌。"},
		{name: "良缘", text: "每轮各限一次，你可以将全场所有“灵杉”当【酒】、“玉树”当【桃】使用。"},
		{name: "羁肆", text: "限定技，准备阶段，你可以令一名角色获得你武将牌上发动过的一个技能，然后你弃置所有手牌并视为对其使用一张【杀】。"},
	}},
	{gid: 510, name: "蒲元", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "神工", text: "出牌阶段各限一次，你可以弃置一张武器/防具/坐骑或宝物牌，进行一次*锻造*，选择一张武器/防具/宝物牌置于一名角色的装备区（替换原装备）。当以此法获得的装备牌进入弃牌堆时，销毁之，然后此回合结束阶段，你摸一张牌。"},
		{name: "奇思", text: "游戏开始时，你获得两张不同副类型的装备牌并置入你的装备区。摸牌阶段，你可以少摸一张牌，声明武器、防具、坐骑或宝物牌中的一种并从牌堆或弃牌堆中获得之。"},
	}},
	{gid: 511, name: "赵俨", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "同协", text: "出牌阶段开始时，你可以令你与至多两名其他角色直到你的下回合开始称为“同协”角色，然后令其中手牌唯一最少的角色摸一张牌。•当同协角色使用仅指定单一目标的【杀】结算后，其他同协角色可以依次对目标使用一张无距离限制的【杀】。•当同协角色受到伤害时，本回合未失去过体力的其他同协角色可以防止此伤害并失去1点体力。"},
	}},
	{gid: 512, name: "邓忠", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "勘破", text: "当你使用【杀】对目标角色造成伤害后，你可以观看其手牌并获得其中一张与此【杀】花色相同的牌。每回合限一次，你可以将一张手牌当【杀】使用。"},
		{name: "更战", text: "其他角色出牌阶段限一次，当一张【杀】因弃置置入弃牌堆后，你可以获得之。其他角色的结束阶段，若其本回合未使用过【杀】，你下个出牌阶段使用【杀】的限制次数+1。"},
	}},
	{gid: 513, name: "霍峻", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "穷守", text: "锁定技，游戏开始时，你废除所有装备栏并摸四张牌。你的手牌上限+4。"},
		{name: "奋锐", text: "结束阶段，你可以：弃置一张牌并复原一个装备栏，随机使用一张对应装备牌，然后你可以对一名装备区里牌数小于你的角色造成X点伤害（X为你与其装备区里牌数之差），若如此做，你不能再以此法造成伤害。"},
	}},
	{gid: 514, name: "梁兴", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "掳掠", text: "出牌阶段开始时，你可以令一名手牌数小于你且不为0的角色选择一项： 1.交给你所有手牌，然后你翻面； 2.翻面，然后视为对你使用一张【杀】。"},
		{name: "追袭", text: "锁定技，你对翻面状态与你不同的角色造成的伤害+1；翻面状态与你不同的角色对你造成的伤害+1。"},
	}},
	{gid: 516, name: "张芝", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "笔心", text: "每名角色的准备阶段和结束阶段，你可以声明一种牌的类型并摸3张牌（每种类型限1次），将所有此类型手牌当你本轮未使用过的基本牌使用。"},
		{name: "洗墨", text: "锁定技，当你发动“笔心”后，移除其描述的前五个字符，若为第三次发动，交换其描述中的两个数字，你失去本技能并获得“飞白”。"},
	}},
	{gid: 517, name: "文鸯", pack: "other", kingdom: "wei", gender: "male", hp: 5, skills: []officialRosterSkill{
		{name: "膂力", text: "每回合限一次，当你造成伤害后，你可以将手牌摸至与体力值相同或将体力回复至与手牌数相同。"},
		{name: "仇决", text: "觉醒技，每个回合结束时，若你手牌数与体力值之差大于等于3，你减少1点体力上限并获得“背水”，将“膂力”改为“你的回合限两次”。"},
	}},
	{gid: 518, name: "周处", pack: "other", kingdom: "jin", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "善断", text: "锁定技，摸牌/出牌/弃牌阶段开始时，你将本回合摸牌阶段摸牌数/攻击范围/使用【杀】的限制次数/手牌上限的默认值分配数值1、2、3、4。当你于回合外受到伤害后，你下回合以此法分配数值中的最小值+1。"},
		{name: "义烈", text: "你可以将两张颜色相同的手牌当与本轮以此法使用过的牌牌名不同的基本牌使用。"},
	}},
	{gid: 519, name: "夏侯玄", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "宦浮", text: "当你使用【杀】指定目标或成为【杀】的目标后，你可以弃置任意张牌（至多为你的体力上限），若此【杀】结算后对目标角色造成的伤害值为弃牌数，你摸弃牌数两倍的牌。"},
		{name: "清议", text: "出牌阶段限一次，你可以与至多两名其他有牌的角色同时弃置一张牌，若类型相同，你可以重复此流程。结束阶段，你可以获得其中颜色不同的牌各一张。"},
		{name: "迮阅", text: "限定技，准备阶段，你可以令一名你上个回合结束后(首轮为游戏开始后)对你造成过伤害的其他角色失去武将牌上一个技能（锁定技、觉醒技、限定技除外）。每轮开始时，其视为对你使用X张【杀】（X为其已失去此技能的轮数），若此【杀】造成伤害，其获得以此法失去的技能。"},
	}},
	{gid: 520, name: "马日磾", pack: "other", kingdom: "qun", gender: "male", hp: 6, skills: []officialRosterSkill{
		{name: "秉节", text: "出牌阶段开始时，你可以减少1点体力上限，然后当你本回合使用【杀】或普通锦囊牌指定目标后，除你以外的每名目标角色各弃置一张牌。"},
		{name: "正订", text: "锁定技，当你于回合外使用或打出牌响应其他角色的牌时，若两者颜色相同，你增加1点体力上限。"},
	}},
	{gid: 521, name: "阎柔", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "仇讨", text: "当你使用【杀】指定目标后或成为【杀】的目标后，你可以弃置使用者一张牌令此【杀】不能被抵消，若你是使用者，此【杀】无次数限制。"},
		{name: "襄戍", text: "限定技，结束阶段，你可以令一名已受伤角色回复X点体力并摸X张牌（X为你本回合造成的伤害值且至多为5）。"},
	}},
	{gid: 522, name: "族荀淑", pack: "clan", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "蹈节", text: "宗族技，锁定技，当你每回合首次使用非伤害锦囊牌后，你失去1点体力或一个锁定技令一名同族角色获得此牌。"},
		{name: "神君", text: "当一名角色使用【杀】或普通锦囊牌时，你展示所有同名手牌记为“神君”，本阶段结束时，你可以将X张牌当任意“神君”牌使用（X为“神君”牌数）。"},
		{name: "八龙", text: "锁定技，当你每回合体力值首次变化后，若你手牌中锦囊牌为唯一最多的类型，你展示手牌并摸至与存活角色数相同。"},
	}},
	{gid: 523, name: "族荀谌", pack: "clan", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "蹈节", text: "宗族技，锁定技，当你每回合首次使用非伤害锦囊牌后，你失去1点体力或一个锁定技令一名同族角色获得此牌。"},
		{name: "三恇", text: "锁定技，当你每轮首次使用一种类型的牌后，你令一名其他角色交给你至少X张牌，然后获得你使用的牌（X为其满足的项数：1.场上有牌；2.已受伤；3.体力值小于手牌数）。"},
		{name: "卑势", text: "锁定技，当首次被“三恇”的角色失去所有手牌后，你回复1点体力。"},
	}},
	{gid: 524, name: "族荀采", pack: "clan", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "蹈节", text: "宗族技，锁定技，当你每回合首次使用非伤害锦囊牌后，你失去1点体力或一个锁定技令一名同族角色获得此牌。"},
		{name: "烈誓", text: "出牌阶段，你可以选择一项： 1.废除判定区并受到你的1点火焰伤害； 2.弃置所有【闪】； 3.弃置所有【杀】。然后令一名角色选择另一项。"},
		{name: "点盏", text: "锁定技，当你每轮首次使用一种花色的牌后，你令此牌唯一目标进入连环状态并重铸此花色所有手牌，若皆如此做，你摸一张牌。"},
		{name: "还阴", text: "锁定技，当你进入濒死状态时，你将手牌摸至四张。"},
	}},
	{gid: 525, name: "族荀粲", pack: "clan", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "蹈节", text: "宗族技，锁定技，当你每回合首次使用非伤害锦囊牌后，你失去1点体力或一个锁定技令一名同族角色获得此牌。"},
		{name: "熨身", text: "出牌阶段限一次，你可以令一名其他角色回复1点体力并视为你对其或其对你使用一张冰【杀】。"},
		{name: "伤神", text: "当每回合首次有角色受到属性伤害后，你可以进行【闪电】判定并令其将手牌摸至四张。"},
		{name: "分钗", text: "锁定技，若首次成为你武将牌上技能目标的异性存活/死亡，你的判定牌视为红桃/黑桃。"},
	}},
	{gid: 527, name: "朱儁", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "摧破", text: "锁定技，当你每回合使用第X张牌时（X为此牌牌名字数），若为【杀】或伤害锦囊牌，此牌伤害+1，否则你摸一张牌。"},
	}},
	{gid: 528, name: "族吴苋", pack: "clan", kingdom: "shu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "穆荫", text: "宗族技，回合开始时，你可以令一名手牌上限不为全场最大的同族角色手牌上限+1。"},
		{name: "移荣", text: "出牌阶段限两次，你可以将手牌摸/弃至手牌上限并令你手牌上限-1/+1。"},
		{name: "贵相", text: "锁定技，你回合内第X个阶段改为出牌阶段（X为你的手牌上限）。"},
	}},
	{gid: 529, name: "族吴班", pack: "clan", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "穆荫", text: "宗族技，回合开始时，你可以令一名手牌上限不为全场最大的同族角色手牌上限+1。"},
		{name: "斩钉", text: "你可以将任意张牌当【杀】使用并令你手牌上限-1：•若造成伤害，你将手牌调整至手牌上限；•若未造成伤害，此【杀】无次数限制。"},
	}},
	{gid: 531, name: "阿会喃", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "蟨蛮", text: "锁定技，每回合结束时，若本回合前两张基本牌的使用者：•均不为你，你视为使用本回合第三张使用的基本牌；•仅其中之一为你，你摸一张牌。"},
	}},
	{gid: 532, name: "马承", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "马术", text: "锁定技，你计算与其他角色的距离-1。"},
		{name: "骋烈", text: "你使用的【杀】可以多指定至多两个目标，然后展示牌堆顶与目标数等量张牌，秘密将一张手牌与其中一张牌交换，将之分别暗置于目标角色武将牌上直到此【杀】结算结束，其中“骋烈”牌为红色的角色若响应了此【杀】则交给你一张牌，若未响应此【杀】则回复1点体力。"},
	}},
	{gid: 533, name: "傅肜", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "效死", text: "出牌阶段限一次，你可以与一名有手牌的其他角色各弃置一张基本牌（若其不能弃置则你摸一张牌），然后你可以使用其中任意张牌（无距离和次数限制）。"},
	}},
	{gid: 534, name: "胡班", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "晖云", text: "每轮每项限一次，你可以将一张牌当【火攻】使用，结算后选择一项，令目标可以： 1.使用展示牌并重铸所有手牌； 2.使用一张手牌并重铸展示牌； 3.摸一张牌。"},
	}},
	{gid: 535, name: "屈晃", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "切谏", text: "当一名角色失去最后的手牌后，你可以与其各摸一张牌，然后选择一项： 1.弃置你或其场上一张牌； 2.你本轮不能对其发动本技能。"},
		{name: "泥首", text: "锁定技，当你装备区里的牌进入弃牌堆后，你将之当【闪电】使用或于本阶段结束时与手牌数最少的角色交换手牌。"},
	}},
	{gid: 536, name: "刘巴", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "统度", text: "准备阶段，你可以令一名角色交给你一张手牌，然后出牌阶段结束时，你将此牌置于牌堆顶。"},
		{name: "铸币", text: "出牌阶段限X次（X为你的体力上限），你可以令一名角色重铸一张牌，以此法摸的牌称为“币”。有“币”的角色结束阶段，其观看牌堆底五张牌，然后可以用任意“币”交换其中等量张牌。"},
	}},
	{gid: 537, name: "孙弘", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "险诐", text: "出牌阶段限一次，你可以将手牌调整至与一名角色装备区里的牌数相同，每因此弃置一张牌，便随机获得弃牌堆中另一张类型相同的牌。"},
		{name: "谮润", text: "每阶段限一次，当你摸牌时，你可以改为获得一名其他角色等量张牌，然后其选择一项： 1.摸等量张牌； 2.你不能再对其发动武将牌上的技能。"},
	}},
	{gid: 538, name: "马休马铁", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "马术", text: "锁定技，你计算与其他角色的距离-1。"},
		{name: "垦伤", text: "你可以将至少两张牌当【杀】使用，然后可以将目标改为等量名角色。若这些牌数大于此牌造成的伤害，你摸一张牌。"},
	}},
	{gid: 539, name: "卢氏", pack: "other", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "驻颜", text: "结束阶段，你可以将一名角色的体力值或手牌数（每名角色每项限一次）调整至与其上个准备阶段时（若无则改为游戏开始时）相同（至多摸至5张）。"},
		{name: "雷劫", text: "准备阶段，你可以令一名角色判定，若结果为黑桃2~9，你对其造成2点雷电伤害，否则其摸两张牌。"},
	}},
	{gid: 540, name: "谯周", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "知命", text: "准备阶段与弃牌阶段结束时，你摸一张牌，然后你可以将一张牌置于牌堆顶。"},
		{name: "星卜", text: "结束阶段，你可以亮出牌堆顶三张牌，然后你可以根据其中红色牌数令一名其他角色于其下回合获得以下效果：•3，摸牌阶段额外摸两张牌、出牌阶段使用【杀】的限制次数+1；•2，出牌阶段使用【杀】的限制次数-1、跳过弃牌阶段；•1或0，准备阶段弃置一张手牌。"},
	}},
	{gid: 541, name: "张翼", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "殿军", text: "锁定技，回合结束时，你受到1点伤害并执行一个额外的出牌阶段。"},
		{name: "亢锐", text: "当一名角色于其回合内首次受到伤害后，你可以摸一张牌并选择一项： 1.令其回复1点体力； 2.令其此回合下次造成的伤害+1。然后当其此回合造成伤害时，其此回合手牌上限改为0。"},
	}},
	{gid: 542, name: "阎圃", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "缓图", text: "每轮限一次，你攻击范围内其他角色的摸牌阶段开始前，你可以交给其一张牌令其跳过摸牌阶段，若如此做，本回合结束阶段你选择一项： 1. 令其回复1点体力并摸两张牌； 2. 你摸三张牌并交给其两张手牌。"},
		{name: "避祸", text: "限定技，当一名角色脱离濒死状态后，你可以令其摸三张牌，本轮其他角色计算与其的距离时+X（X为存活角色数）。"},
	}},
	{gid: 543, name: "周群", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "天候", text: "锁定技，准备阶段，你观看牌堆顶的牌并选择是否用你的一张手牌交换之，然后展示牌堆顶的牌，令一名角色根据此牌花色获得技能直到你下一准备阶段：•红桃“烈暑”；•方片“凝雾”；•黑桃“骤雨”；•梅花“严霜”。"},
		{name: "谶说", text: "结束阶段，你可以展示一张手牌，然后展示牌堆顶的牌，若两张牌类型/花色/点数/牌名字数中任意项相同且展示牌堆顶牌数小于3，重复此流程，最后你获得以此法展示的牌。"},
	}},
	{gid: 544, name: "张华", pack: "other", kingdom: "jin", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "弼昏", text: "锁定技，当你使用牌指定其他角色为目标时，若你的手牌数大于手牌上限，你取消之并令唯一目标获得此牌。"},
		{name: "穿屋", text: "锁定技，当你造成或受到伤害后，你失去武将牌上前X个技能直到回合结束（X为你的攻击范围），然后摸与失去技能数等量张牌。"},
		{name: "剑合", text: "出牌阶段，每名角色限一次，你可以重铸至少两张同名牌或装备牌，令一名角色选择一项： 1.重铸等量张与之类型相同的牌； 2.受到你的1点雷电伤害。"},
	}},
	{gid: 545, name: "罗宪", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "带砺", text: "每回合结束时，若你有偶数张展示过的手牌，你可以翻面，摸三张牌并展示之。"},
	}},
	{gid: 546, name: "族韩韶", pack: "clan", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "恤民", text: "宗族技，限定技，你可以将一张牌当【五谷丰登】对任意名其他角色使用。"},
		{name: "放赈", text: "出牌阶段开始时，你可以令一名角色进入连环状态并选择一项： 1.摸两张牌并交给其两张牌； 2.令其回复1点体力。第X轮开始时（X为其座次），你失去本技能。"},
		{name: "留驹", text: "出牌阶段结束时，你可以拼点，输的角色可以使用拼点牌中的非基本牌。若你与被拼点者的相互距离因此变化，你视为未发动宗族技。"},
	}},
	{gid: 547, name: "族韩融", pack: "clan", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "恤民", text: "宗族技，限定技，你可以将一张牌当【五谷丰登】对任意名其他角色使用。"},
		{name: "连和", text: "出牌阶段开始时，你可以令两名角色进入连环状态，其下个出牌阶段结束时，若其此阶段未摸牌，其令你摸X+1张牌或交给你X-1张牌（X为其此阶段获得牌数且至多为3）。"},
		{name: "缓颊", text: "出牌阶段结束时，你可以拼点，赢的角色可以使用一张拼点牌。•若未造成伤害，你获得另一张拼点牌；•若造成伤害，你失去一个技能。"},
	}},
	{gid: 548, name: "族钟琰", pack: "clan", kingdom: "jin", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "保族", text: "宗族技，限定技，当同族角色进入濒死状态时，你可以令其进入连环状态并回复1点体力。"},
		{name: "观骨", text: "转换技，出牌阶段限一次， 阳：你可以观看牌堆顶至多四张牌； 阴：你可以观看一名角色至多四张手牌。然后你可以使用其中一张牌。###转换技，出牌阶段限一次， 阳：你可以观看牌堆顶至多四张牌，然后可以使用其中一张牌； 阴：你可以观看一名角色至多四张手牌，然后可以使用其中一张牌。###转换技，出牌阶段限一次， 阳：你可以观看牌堆顶至多四张牌，然后可以使用其中一张牌； 阴：你可以观看一名角色至多四张手牌，然后可以使用其中一张牌。"},
		{name: "啸咏", text: "锁定技，当你回合内首次使用牌名字数为X的牌时（X为上次“观骨”观看牌数），你视为未发动“观骨”。"},
	}},
	{gid: 549, name: "族吴匡", pack: "clan", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "穆荫", text: "宗族技，回合开始时，你可以令一名手牌上限不为全场最大的同族角色手牌上限+1。"},
		{name: "联诛", text: "转换技，每名角色出牌阶段限一次， 阳：其可以与你各重铸一张牌，若颜色相同，你的手牌上限+1； 阴：其可以与你各对由你指定的角色使用一张无距离限制的【杀】，若颜色不同，你的手牌上限-1。###转换技，每名角色出牌阶段限一次， 阳：其可以与你各重铸一张牌，若颜色相同，你的手牌上限+1； 阴：其可以与你各对由你指定的角色使用一张无距离限制的【杀】，若颜色不同，你的手牌上限-1。###转换技，每名角色出牌阶段限一次， 阳：其可以与你各重铸一张牌，若颜色相同，你的手牌上限+1； 阴：其可以与你各对由你指定的角色使用一张无距离限制的【杀】，若颜色不同，你的手牌上限-1。"},
	}},
	{gid: 551, name: "成济成倅", pack: "other", kingdom: "wei", gender: "male", hp: 6, skills: []officialRosterSkill{
		{name: "透髓", text: "你可以将任意张牌置于牌堆底，视为使用需等量张【闪】抵消的【杀】。"},
		{name: "畜鸣", text: "锁定技，当你对其他角色造成伤害或受到其他角色的伤害时，若没有造成伤害的实体牌，此伤害+1，否则其将造成伤害的牌于本回合结束时当【借刀】或【过河拆桥】对你使用。"},
	}},
	{gid: 552, name: "曹羲", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "刚述", text: "当你使用非基本牌后，你可以令你以下一项数值+1直到你抵消牌（至多增加至5）： 1.攻击范围； 2.下个摸牌阶段摸牌数； 3.出牌阶段使用【杀】的限制次数。"},
		{name: "谏旋", text: "当你受到伤害后，你可以令一名角色摸一张牌，若其手牌数等于你“刚述”中的任意项，其重复此流程。"},
	}},
	{gid: 553, name: "王瓘", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "谬焰", text: "转换技， 阳：你可以将一张黑色牌当【火攻】使用，若此牌造成伤害，你获得本阶段展示过的所有手牌； 阴：你可以将一张黑色牌当【火攻】使用，若此牌未造成伤害，本轮本技能失效。###转换技， 阳：你可以将一张黑色牌当【火攻】使用，若造成伤害，你获得本阶段展示过的所有手牌； 阴：你可以将一张黑色牌当【火攻】使用，若未造成伤害，本轮本技能失效。###转换技， 阳：你可以将一张黑色牌当【火攻】使用，若造成伤害，你获得本阶段展示过的所有手牌； 阴：你可以将一张黑色牌当【火攻】使用，若未造成伤害，本轮本技能失效。"},
		{name: "失路", text: "锁定技，当你受到伤害后，你摸与你体力值等量张牌并展示攻击范围内一名其他角色一张手牌，令此牌视为【杀】。"},
	}},
	{gid: 554, name: "杜夫人", pack: "other", kingdom: "wei", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "异色", text: "当其他角色获得你的牌后，若包含：•红色牌，你可以令其回复1点体力；•黑色牌，其下次受到【杀】的伤害+1。"},
		{name: "顺世", text: "准备阶段或当你于回合外受到伤害后，你可以交给除伤害来源之外的一名其他角色一张牌，令你下个摸牌阶段摸牌数、下个出牌阶段使用【杀】的限制次数、下个弃牌阶段的手牌上限+1。"},
	}},
	{gid: 555, name: "族王允", pack: "clan", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "中流", text: "宗族技，锁定技，当你使用牌时，若不为同族角色的手牌，你视为未发动武将牌上的技能。"},
		{name: "解悬", text: "转换技，限定技， 阳：你可以将一张红色牌当【顺手牵羊】使用； 阴：你可以将一张黑色牌当【过河拆桥】使用。###转换技，限定技， 阳：你可以将一张红色牌当【顺手牵羊】使用； 阴：你可以将一张黑色牌当【过河拆桥】使用。###转换技，限定技， 阳：你可以将一张红色牌当【顺手牵羊】使用； 阴：你可以将一张黑色牌当【过河拆桥】使用。"},
		{name: "铭戒", text: "限定技，出牌阶段，你可以选择一名角色：•直到其下回合结束，你使用牌可以多指定其为目标；•其下回合结束时，你可以使用弃牌堆中此回合被使用过的黑桃牌和被抵消过的牌。"},
	}},
	{gid: 556, name: "族王凌", pack: "clan", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "中流", text: "宗族技，锁定技，当你使用牌时，若不为同族角色的手牌，你视为未发动武将牌上的技能。"},
		{name: "驳龙", text: "出牌阶段限一次，你可以令一名其他角色选择一项： 1.你交给其一张牌，视为对其使用一张雷【杀】； 2.交给你与你手牌数等量张牌，视为对你使用一张【酒】。"},
	}},
	{gid: 557, name: "郝普", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "镇荧", text: "出牌阶段限两次，你可以与一名手牌数小于等于你的其他角色同时将手牌数调整至至多两张，然后其中手牌数较少的角色视为对另一名角色使用一张【决斗】。"},
	}},
	{gid: 558, name: "孟达", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "苟得", text: "每回合结束时，若与你势力相同的角色此回合执行过以下项，你可以执行另一项： 1.摸一张牌； 2.弃置一名角色一张手牌； 3.视为使用一张【杀】； 4.变更势力。"},
	}},
	{gid: 559, name: "张世平", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "鸿济", text: "每轮各限一次，每名角色的准备阶段，若其手牌数为全场最少/最多，你可以令其于本回合下个摸牌/出牌阶段结束后执行一个额外的摸牌/出牌阶段。"},
		{name: "行贾", text: "游戏开始时，你将随机三张坐骑牌置于你的武将牌上。结束阶段，你可以将其中一张牌置于一名其他角色的装备区，然后你获得牌堆中一张方片牌。"},
	}},
	{gid: 560, name: "段颎", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "扫谷", text: "转换技，出牌阶段， 阳：你可以弃置两张牌（不能包含你本阶段弃置过的花色），使用其中的【杀】； 阴：你可以摸一张牌。结束阶段，你可以弃置一张牌令一名其他角色执行当前项。###转换技，出牌阶段， 阳：你可以弃置两张牌（不能包含你本阶段弃置过的花色），使用其中的【杀】； 阴：你可以摸一张牌。结束阶段，你可以弃置一张牌令一名其他角色执行当前项。###转换技，出牌阶段， 阳：你可以弃置两张牌（不能包含你本阶段弃置过的花色），使用其中的【杀】； 阴：你可以摸一张牌。结束阶段，你可以弃置一张牌令一名其他角色执行当前项。"},
	}},
	{gid: 561, name: "马玩", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "马术", text: "锁定技，你计算与其他角色的距离-1。"},
		{name: "浑疆", text: "出牌阶段限一次，你可以令攻击范围内任意名其他角色同时选择一项： 1.令你本阶段使用【杀】可以指定其为额外目标； 2.令你摸一张牌。若这些角色皆选择了同一项，也须执行另一项。"},
	}},
	{gid: 562, name: "陆郁生", pack: "other", kingdom: "wu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "藏心", text: "锁定技，摸牌阶段开始时，你展示牌堆底三张牌并摸与其中红桃牌数量等量张牌。当你每回合首次受到伤害时，你展示牌堆底三张牌并弃置其中任意张牌，此伤害-X（X为以此法弃置的红桃牌数）。"},
		{name: "润微", text: "已受伤角色的弃牌阶段开始时，你可以令其摸/弃置一张牌并于此阶段手牌上限-1/+1。"},
	}},
	{gid: 564, name: "族王昶", pack: "clan", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "中流", text: "宗族技，锁定技，当你使用牌时，若不为同族角色的手牌，你视为未发动武将牌上的技能。"},
		{name: "开济", text: "出牌阶段限一次，你可以令一名本轮未以此法指定过的角色弃置你一张手牌，然后你可以使用弃置的牌，若如此做，你摸一张牌。"},
	}},
	{gid: 566, name: "族钟毓", pack: "clan", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "保族", text: "宗族技，限定技，当同族角色进入濒死状态时，你可以令其进入连环状态并回复1点体力。"},
		{name: "捷谏", text: "当你每回合使用第X张牌指定目标后，若不为装备牌，你可以令其中一个目标摸X张牌。（X为此牌牌名字数）"},
		{name: "惶汗", text: "当你受到牌的伤害后，你可以摸X张牌（X为此牌牌名字数）并弃置你已损失体力值张牌，若不为本回合首次发动，你视为未发动宗族技。"},
	}},
	{gid: 567, name: "族钟会", pack: "clan", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "保族", text: "宗族技，限定技，当同族角色进入濒死状态时，你可以令其进入连环状态并回复1点体力。"},
		{name: "迂志", text: "锁定技，每轮开始时，你展示一张手牌并摸X张牌（X为此牌牌名字数）。每轮结束时，你弃置展示的手牌，若你本轮使用牌数或上轮以此法摸牌数小于X，你受到1点雷电伤害或失去宗族技。"},
		{name: "挟术", text: "当你造成或受到牌的伤害后，你可进入连环状态，弃置X张牌（X为此牌牌名字数），摸已损失体力张牌。你以此法摸牌后，若本回合有角色进入过濒死，本技能失效至回合结束。"},
	}},
	{gid: 568, name: "费祎", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "晏如", text: "出牌阶段各限一次，若你的手牌数为：•奇数，你可以摸三张牌并弃置至少半数手牌（向下取整）；•偶数，你可以弃置至少半数手牌并摸三张牌（向下取整）。"},
		{name: "和衷", text: "每回合各限一次，当你的手牌数变为1后，你可以展示之并摸一张牌，然后令你本回合下次使用点数大于/小于此牌点数的锦囊牌各多结算一次。"},
	}},
	{gid: 569, name: "丁尚涴", pack: "other", kingdom: "wei", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "抚悼", text: "游戏开始时，你摸三张牌，交给一名其他角色至多三张手牌，弃置任意张手牌，然后记录你的手牌数。每回合结束时，若当前回合角色手牌数等于此数值，你可以与其各摸一张牌。"},
		{name: "讽言", text: "锁定技，当你受到其他角色的伤害，或响应其他角色的牌后，你选择一项: 1.摸一张牌并交给其一张牌; 2.其摸一张牌并弃置两张牌。"},
	}},
	{gid: 570, name: "文钦", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "犷骜", text: "你使用【杀】可以多指定一个目标，其他角色使用【杀】可以多指定你为目标。若你的手牌数为偶数，你摸一张牌令此【杀】对任意目标无效。"},
		{name: "彗企", text: "觉醒技，每回合结束后，若此回合包括你恰好3名角色成为牌的目标，你回复1点体力并获得“偕举”。"},
	}},
	{gid: 572, name: "彭羕", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "寸目", text: "锁定技，当你摸牌时，你改为从牌堆底摸牌。"},
		{name: "嚣翻", text: "当你需要使用牌时，你可以观看牌堆底X+1张牌，然后可以使用其中你需要的牌并弃置你前X个区域里的牌：1.判定区；2.装备区；3.手牌区。（X为本回合使用过牌的类型数）。"},
		{name: "侻失", text: "锁定技，你不能使用【无懈可击】。你使用点数为字母的牌无效并摸一张牌，且下次对手牌数小于你的角色使用牌无距离和次数限制。任意回合你使用3次伤害牌未造成伤害后，“嚣翻”失效至回合结束。"},
	}},
	{gid: 573, name: "族荀攸", pack: "clan", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "蹈节", text: "宗族技，锁定技，当你每回合首次使用非伤害锦囊牌后，你失去1点体力或一个锁定技令一名同族角色获得此牌。"},
		{name: "百出", text: "锁定技，当你使用牌后，若此牌：•花色和类型组合为你首次使用，你记录一张普通锦囊牌；不为你首次使用，你于本轮获得“奇策”；•牌名以此法记录过，你摸一张牌或回复1点体力。"},
	}},
	{gid: 574, name: "族王浑", pack: "clan", kingdom: "jin", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "中流", text: "宗族技，锁定技，当你使用牌时，若不为同族角色的手牌，你视为未发动武将牌上的技能。"},
		{name: "抚循", text: "出牌阶段限一次，你可以获得或交给一名其他角色一张手牌，若其手牌数与你相同且本阶段仅因此法变化过，你可以将一张牌当任意基本牌使用。"},
		{name: "沉雅", text: "当一名角色发动“出牌阶段限一次”的技能后（须于空闲时点），你可以令其重铸任意张牌名字数为X的牌（X为其手牌数）。"},
	}},
	{gid: 575, name: "族王沦", pack: "clan", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "中流", text: "宗族技，锁定技，当你使用牌时，若不为同族角色的手牌，你视为未发动武将牌上的技能。"},
		{name: "求心", text: "出牌阶段限一次，你可以令一名其他角色声明一项： 1.你对其使用一张【杀】； 2.你对其使用任意普通锦囊牌。你下次执行此项后视为执行另一项。"},
		{name: "简远", text: "当一名角色发动“出牌阶段限一次”的技能后（须于空闲时点），你可以令其重铸任意张牌名字数为X的牌（X为其本阶段使用牌数）。"},
	}},
	{gid: 576, name: "蒋琬", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "蓄发", text: "出牌阶段各限一次，你可以： 1.将至少半数手牌置于武将牌上，称为“蓄发”牌，然后你可以将一张牌当“蓄发”牌中任意普通锦囊牌使用； 2.移去至少半数“蓄发”牌，然后你可以将一张牌当移去牌中的一张普通锦囊牌使用。"},
		{name: "自若", text: "转换技，锁定技，当你使用， 阳：最左侧的手牌时，你摸一张牌； 阴：最右侧的手牌时，你摸一张牌。你以此法摸牌后本回合不能整理手牌。###转换技，锁定技，当你使用， 阳：最左侧的手牌时，你摸一张牌。 阴：最右侧的手牌时，你摸一张牌。你以此法摸牌后本回合不能整理手牌。###转换技，锁定技，当你使用， 阳：最左侧的手牌时，你摸一张牌。 阴：最右侧的手牌时，你摸一张牌。你以此法摸牌后本回合不能整理手牌。"},
	}},
	{gid: 577, name: "李婉", pack: "other", kingdom: "wei", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "联句", text: "结束阶段，你可以令一名其他角色获得弃牌堆中本回合你使用的至多两张颜色相同的牌，然后其下个结束阶段，你可获得弃牌堆中该回合其使用的至多两张另一种颜色的牌。"},
		{name: "思闾", text: "锁定技，因“联句”获得的牌称为“闾”；当你受到伤害后，你摸一张牌并称为“闾”。“闾”因弃置进入弃牌堆后，失去此牌的角色获得之。"},
	}},
	{gid: 578, name: "吕伯奢", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "缚豕", text: "当一名角色使用【杀】后，若你与其距离1以内，你将之置于你的武将牌上。你可以将任意张“缚豕”牌置入弃牌堆并摸等量的牌，视为使用一张具有等量项效果的【杀】： 1.目标数+1； 2.对一个目标造成的伤害-1； 3.对一个目标造成的伤害+1。若目标和选项皆相邻，此【杀】无次数限制。"},
		{name: "东道", text: "转换技， 阳：农民回合结束后，你可以令地主执行一个额外回合； 阴：农民回合结束后，其可以执行一个额外回合。###转换技， 阳：农民回合结束后，你可以令地主执行一个额外回合； 阴：农民回合结束后，其可以执行一个额外回合。###转换技， 阳：农民回合结束后，你可以令地主执行一个额外回合； 阴：农民回合结束后，其可以执行一个额外回合。"},
	}},
	{gid: 579, name: "雅丹", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "倾轧", text: "当你使用【杀】指定唯一目标后，你可以弃置你与其之间的角色各一张手牌，然后可以于本回合下个阶段结束时使用其中一张牌。"},
		{name: "铁轮", text: "锁定技，你计算与其他角色的距离-X（X为你本轮使用的牌数）。"},
	}},
	{gid: 580, name: "牵招", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "威抚", text: "出牌阶段，你可以弃置一张牌并判定，你本回合下次使用与判定牌类型相同的牌无距离限制且可以多指定一个目标，若弃置牌与判定牌类型相同，你摸一张牌。"},
		{name: "款塞", text: "每回合限一次，当一张牌指定目标后，若目标数大于等于你的体力值，你可以令其中一个目标选择一项：1.交给你一张牌；2.令你回复1点体力。"},
	}},
	{gid: 581, name: "张燕", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "肃疾", text: "已受伤角色的出牌阶段开始时，你可以将一张黑色牌当【杀】使用，若其受到此【杀】伤害，你获得其一张牌。"},
		{name: "狼蹈", text: "当你使用【杀】指定唯一目标时，你可以与其同时选择一项，令此【杀】：伤害值+1/目标数+1/不能被响应。若未杀死角色，你移除此次被选择的项。"},
	}},
	{gid: 582, name: "族吴乔", pack: "clan", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "穆荫", text: "宗族技，回合开始时，你可以令一名手牌上限不为全场最大的同族角色手牌上限+1。"},
		{name: "跒倔", text: "摸牌阶段开始时，你可以弃置一张黑色牌并于本阶段结束时展示手牌，若点数和大于30，你的手牌上限-2，否则你执行一个额外的摸牌阶段。"},
	}},
	{gid: 583, name: "何进", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "谋诛", text: "出牌阶段限一次，你可以令一名其他角色交给你一张手牌，若其手牌数小于你，其视为对你使用一张【杀】或【决斗】。"},
		{name: "延祸", text: "当你死亡时，你可以弃置杀死你的角色至多X张牌（X为你的牌数）。"},
	}},
	{gid: 584, name: "牛金", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "挫锐", text: "锁定技，游戏开始时，你将手牌数摸至X张（X为全场角色数）。当你成为延时锦囊牌的目标后，你跳过下个判定阶段。"},
		{name: "裂围", text: "当你杀死一名角色时，你可以摸三张牌。"},
	}},
	{gid: 585, name: "韩遂", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "逆乱", text: "体力值大于你的角色的结束阶段，若其此回合使用过【杀】，你可以将一张黑色牌当【杀】对其使用。"},
		{name: "骁袭", text: "每轮首个回合开始时，你可以视为使用一张无距离限制的【杀】。"},
	}},
	{gid: 586, name: "谋姜维", pack: "mou", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "逐日", text: "你的每个阶段结束时，若你本阶段手牌数变化过，你可以拼点：•若你赢，你可以使用一张拼点牌；•若你没赢，你失去1点体力或失去本技能直到回合结束。"},
		{name: "燃己", text: "限定技，结束阶段，若你本回合使用过牌的阶段数：•大于等于体力值，你可以获得“困奋”；•小于等于体力值，你可以获得“诈降”。若如此做，你将手牌数或体力值调整至上限，然后你不能回复体力直到杀死角色。"},
	}},
	{gid: 590, name: "陆凯", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "玄注", text: "转换技，每回合限一次， 阳：你可以将一张牌移出游戏，视为使用任意基本牌； 阴：你可以将一张牌移出游戏，视为使用仅指定唯一角色为目标的普通锦囊牌。若移出游戏的牌： 不为装备牌，你弃置一张牌； 为装备牌，你重铸以此法移出游戏的牌。###转换技，每回合限一次， 阳：你可以将一张牌移出游戏，视为使用任意基本牌； 阴：你可以将一张牌移出游戏，视为使用仅指定唯一角色为目标的普通锦囊牌。若移出游戏的牌： 不为装备牌，你弃置一张牌； 为装备牌，你重铸所有以此法移出游戏的牌。###转换技，每回合限一次， 阳：你可以将一张牌移出游戏，视为使用任意基本牌； 阴：你可以将一张牌移出游戏，视为使用仅指定唯一角色为目标的普通锦囊牌。若移出游戏的牌： 不为装备牌，你弃置一张牌； 为装备牌，你重铸所有以此法移出游戏的牌。"},
		{name: "謇谔", text: "锁定技，当你对其他角色使用的牌生效后，其本回合不能抵消牌；当你抵消牌后，你本回合不能成为牌的目标。"},
	}},
	{gid: 591, name: "向宠", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "固营", text: "锁定技，每回合限一次，当你于回合外失去一张牌后，当前回合角色选择一项： 1.随机交给你一张牌； 2.你获得此牌，若为装备牌则改为使用之。准备阶段，你弃置X张牌（X为此前此技能发动过的次数），并重置此技能发动次数。"},
		{name: "睦阵", text: "出牌阶段限一次，你可以将两张牌交给一名有装备牌的其他角色，然后获得其装备区里的一张牌；出牌阶段限一次，你可以将一张装备牌置入其他角色的装备区，然后获得其一张手牌。"},
	}},
	{gid: 592, name: "田畴", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "善刀", text: "出牌阶段限一次，你可以将任意角色各一张牌置于牌堆顶，视为对其使用一张【五谷丰登】，然后视为对除其外的其他角色使用一张【万箭齐发】。"},
	}},
	{gid: 593, name: "谋关羽", pack: "mou", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "威临", text: "每回合限一次，你可以将一张牌当【酒】或任意【杀】使用，此牌目标角色与此牌颜色相同的手牌视为【杀】直到回合结束。"},
		{name: "夺首", text: "锁定技，每回合你使用的首张红色牌无距离限制，首张基本牌不计入使用次数，首次造成伤害后摸1张牌。"},
	}},
	{gid: 594, name: "胡金定", pack: "other", kingdom: "shu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "轻缘", text: "锁定技，游戏开始时，你选择一名其他角色。当你首次受到伤害后，你再选择一名其他角色。每回合限一次，当以此法选择的角色获得牌后，你获得其中随机一名角色一张手牌。"},
		{name: "重身", text: "你本轮获得的红色牌可当【闪】使用。"},
	}},
	{gid: 595, name: "族王广", pack: "clan", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "中流", text: "宗族技，锁定技，当你使用牌时，若不为同族角色的手牌，你视为未发动武将牌上的技能。"},
		{name: "离论", text: "出牌阶段限一次，你可以重铸两张同名牌(不能是本回合重铸过的牌名)并使用其中一张牌。"},
		{name: "见机", text: "限定技，每名角色的回合结束时，若其相邻角色此回合：•未使用过牌，你可以与其各摸一张牌；•未成为过牌的目标，你可以视为使用一张【杀】。"},
	}},
	{gid: 596, name: "曹宇", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "恭节", text: "每轮首位角色回合开始时，你可以令任意名其他角色各获得你一张牌，然后你摸X张牌（X为被获得牌的花色数）。"},
		{name: "相胥", text: "当你的手牌数变为全场最少时，你可以于本回合结束时将手牌调整至与当前回合角色相同（至多摸至五张）。你以此法弃置至少两张牌后，回复1点体力。"},
		{name: "襄胙", text: "限定技，当你进入濒死状态时，你可以交给一名其他角色任意张牌，若你对其发动过“恭节”和“相胥”，你回复等量体力。"},
	}},
	{gid: 598, name: "凌操", pack: "other", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "独进", text: "摸牌阶段，你可以多摸X+1张牌（X为装备区里的牌数的一半且向上取整）。"},
	}},
	{gid: 601, name: "谋邓艾", pack: "mou", kingdom: "wei", gender: "male", hp: 5, skills: []officialRosterSkill{
		{name: "积谷", text: "锁定技，一名角色于其出牌阶段外使用的牌置入弃牌堆后，若“谷”数量小于你的体力上限，将其中的非红桃牌置于你的武将牌上，称为“谷”。体力上限与你相同的角色的回合开始时，你用任意张手牌替换等量“谷”。"},
		{name: "解腕", text: "每个准备阶段，你可以减少1点体力上限或移除两张“谷”，将一张手牌当距离为X的【顺手牵羊】使用（X为你“谷”的数量且至少为1）。每个结束阶段，若你的“谷”与手牌数量相同且你的体力上限不为全场唯一最多，你增加1点体力上限。"},
	}},
	{gid: 602, name: "谋太史慈", pack: "mou", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "笃烈", text: "每回合限一次，你成为其他角色基本牌或普通锦囊牌的唯一目标时，你可令此牌的效果额外结算一次，然后你摸X张牌（X为你的攻击范围且至多为5）。"},
		{name: "斗缠", text: "锁定技，准备阶段，你从牌堆中获得一张【决斗】，否则你的攻击范围和出牌阶段使用【杀】的次数+1（增加次数不超过游戏人数）。"},
	}},
	{gid: 605, name: "谋董卓", pack: "mou", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "观变", text: "锁定技，游戏开始时，你的手牌上限、其他角色与你的距离、你与其他角色的距离+X。首轮结束后或你发动“凶逆”或“封赏”后，你失去此技能（X为游戏人数）。"},
		{name: "凶逆", text: "出牌阶段开始时，你可以弃置一张牌，其他每名角色需弃置一张与此牌花色相同的牌，否则受到你的1点伤害。"},
		{name: "封赏", text: "出牌阶段限一次，或有角色进入濒死状态时（每回合限一次），你可以将本回合弃牌堆中两张花色相同牌分配给等量角色（每轮每花色的牌限一次）。若你未以此法获得牌，你视为使用一张不计入次数的【酒】。"},
		{name: "执柄", text: "主公技，锁定技，准备阶段，若其他群雄势力角色累计使用黑色牌达到：•3张，你增加1点体力上限并回复1体力；•6张，你获得“焚城”；•9张，你获得“崩坏”。"},
	}},
	{gid: 606, name: "裴秀", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "茂著", text: "锁定技，回合开始时，或你绘制了一幅“地图”的所有城市，你将手牌中的花色补至4，并展开一幅“地图”。回合结束时，你获得一个本回合已展开的“地图”技能，直到你下回合结束。"},
		{name: "尽览", text: "当你于回合内使用♠/♥/♣/♦牌后，你可以绘制东/西/南/北方位的所有“地图”。你绘制一处城市后，执行对应城市的效果。"},
		{name: "采风", text: "出牌阶段每幅地图限一次，你可以弃置任意张牌，然后从牌堆或弃牌堆中随机获得等量张其余花色的牌。"},
	}},
	{gid: 607, name: "李异", pack: "other", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "缠双", text: "出牌阶段限一次，你可以与一名其他角色同时选择一项执行： 1.重铸一张牌；2.使用一张【杀】；3.弃置两张牌。结束阶段，你依次执行X项（X为你本回合以任意方式执行过的项数）。"},
		{name: "蘸金", text: "锁定技，若你的装备区里没有武器牌，你视为装备着【贯石斧】。"},
	}},
	{gid: 608, name: "族王明山", pack: "clan", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "中流", text: "宗族技，锁定技，当你使用牌时，若不为同族角色的手牌，你视为未发动武将牌上的技能。"},
		{name: "弹雀", text: "每回合限一次，当你使用牌后，你可以对一名体力值或手牌数为X的角色造成1点伤害（X为此牌点数与你上一张使用的牌的点数之差且不为0）。"},
		{name: "剩墨", text: "每轮限一次，当你需要使用基本牌时，你可以获得本回合弃牌堆中的一张牌（不能是以此法选择过的点数）。若此牌点数不为最大或最小，你视为使用未以此法使用过的基本牌。"},
	}},
	{gid: 609, name: "谋孙坚", pack: "mou", kingdom: "wu", gender: "male", hp: 5, skills: []officialRosterSkill{
		{name: "毅魄", text: "你的体力值变化后，若当前体力值大于0且为你首次达到，你可以选择一名角色并选择一项： 1.令其摸X张牌，然后弃置一张牌； 2.令其摸一张牌，然后弃置X张牌。 （X为你已损失体力值且至少为1）"},
		{name: "虎烈", text: "每回合各限一次，你使用【杀】或【决斗】仅指定一名角色为目标后，你可令此牌伤害+1。若此牌未造成伤害，你可令目标角色视为对你使用一张【杀】。"},
	}},
	{gid: 611, name: "刘磐", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "披荆", text: "每回合限一次，当你使用【杀】或普通锦囊牌指定目标后，你可以令至多X名其他角色成为或不成为此牌目标并随机交给你一张牌（X为你已损失体力值且至少为1），这些角色下次使用基本牌或普通锦囊牌指定唯一目标时，可指定你为额外目标或摸一张牌。"},
	}},
	{gid: 612, name: "刘辟", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "易城", text: "出牌阶段限一次，你可以展示牌堆顶X张牌（X为你的体力上限），然后可以用任意张手牌交换其中等量张牌，若展示牌点数之和因此增加，你可以用所有手牌交换展示牌。"},
	}},
	{gid: 619, name: "曹腾", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "拥族", text: "准备阶段，你可以选择一名其他角色，你与其依次选择不同的一项： 1.摸两张牌；2.回复1点体力；3.复原武将牌。若你选择的角色与你势力相同，则增加两个选项： 4.手牌上限+1； 5.根据势力获得“奸雄”或“天命”直到自己下个回合开始。"},
		{name: "清流", text: "锁定技，游戏开始时，你选择群或魏势力加入。你首次进入濒死状态被救回后，更换至另一个势力。"},
	}},
	{gid: 622, name: "谋黄月英", pack: "mou", kingdom: "shu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "并才", text: "每回合第一张基本牌被使用时，你可重铸一张牌，若这两张牌均为伤害牌或非伤害牌，则被使用牌额外结算一次。然后若重铸的牌为锦囊牌，你为“理贤”添加一个牌名：【顺手牵羊】；【过河拆桥】；【铁索连环】。以上牌名均添加完后，“理贤”于你的准备阶段也可发动。"},
		{name: "理贤", text: "当你受到伤害后，你可将一张牌当【无中生有】使用。当你以此法使用过三种不同牌名的锦囊牌后，此技能于你的结束阶段也可发动。"},
	}},
	{gid: 623, name: "谋袁绍", pack: "mou", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "合讨", text: "其他角色使用牌指定大于一个目标后，你可以弃置一张与此牌颜色相同的牌，令此牌仅对其中一名目标生效两次（对其余目标无效）。"},
		{name: "神离", text: "出牌阶段限一次，你使用【杀】指定目标后，可令所有其他角色均成为此【杀】的目标。然后若此【杀】造成的伤害值：•大于你的手牌数，你摸X张牌（X为此【杀】造成的伤害值且至多为5）；•大于你的体力值，你对相同目标再次使用此【杀】。"},
		{name: "玉锋", text: "游戏开始时，将【思召剑】置入你的装备区。"},
		{name: "士首", text: "主公技，若你的装备区没有武器牌，其他群雄势力角色失去装备区的牌后，可将【思召剑】置入你的装备区。"},
	}},
	{gid: 624, name: "郭图", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "趋势", text: "出牌阶段限一次，你可以摸一张牌，然后扣置一张手牌于一名其他角色的武将牌上，称为“趋”。其结束阶段移去“趋”，然后若其本回合使用过与“趋”同类型牌，你摸X张牌(X为其本回合使用牌指定过的目标数且至多为5)。"},
		{name: "诿解", text: "其他角色的回合限一次，当你需要使用或打出基本牌时，你可弃置你距离为1的其他角色一张手牌，若此牌与你需要使用/打出的牌名相同，你视为使用/打出此牌。"},
	}},
	{gid: 630, name: "族钟繇", pack: "clan", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "保族", text: "宗族技，限定技，当同族角色进入濒死状态时，你可以令其进入连环状态并回复1点体力。"},
		{name: "承启", text: "你可将至少两张手牌当一张本回合未使用过的基本牌或普通锦囊牌使用（转化后的牌名字数小于等于转化前牌名字数之和，若恰好相等，你令一名角色摸一张牌）。"},
		{name: "诫厉", text: "结束阶段，你可选择一名角色，观看其牌名字数最多的手牌和牌堆顶的X张牌，然后你用手牌以任意顺序交换牌堆顶等量牌（X为你本回合使用的牌名字数的最大值）。"},
	}},
	{gid: 631, name: "蔡瑁", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "佐练", text: "出牌阶段限一次，你选择至多X名有手牌的角色（X为你的体力值），随机展示其各一张手牌，然后你可将这些牌与牌堆或弃牌堆中的火【杀】或雷【杀】交换。"},
		{name: "精舟", text: "当你受到伤害时，你可选择至多X名角色（X为你的体力值），令其中未连环的角色进入连环状态，已连环的角色解除连环状态。"},
	}},
	{gid: 632, name: "孙茹", pack: "other", kingdom: "wu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "持室", text: "每回合限一次，当前回合角色失去其一个区域内的最后一张牌后，你可以令其摸两张牌且本回合手牌上限+2。"},
		{name: "慰勉", text: "出牌阶段限一次，你可以废除至多三个装备栏，令一名角色选择等量项： 1.恢复一个被废除的装备栏； 2.回复1点体力； 3.弃置所有手牌，摸四张牌。"},
	}},
	{gid: 634, name: "刘焉", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "图射", text: "当你使用非装备牌指定目标后，若你没有基本牌，则你可以摸X张牌（X为此牌指定的目标数）。"},
		{name: "立牧", text: "出牌阶段，你可以将一张方片牌当【乐不思蜀】对自己使用，然后回复1点体力；你的判定区有牌时，你对攻击范围内的其他角色使用牌没有距离和次数限制。"},
	}},
	{gid: 635, name: "谋庞统", pack: "mou", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "鸿图", text: "每阶段结束时，若你于此阶段获得过至少两张牌，你可摸三张牌，展示三张手牌令一名其他角色选择一张使用，随机弃置另一张牌。若使用牌点数于三张牌中：•最大，其获得“飞军”至其下个回合结束；•不为最大和最小，其获得“潜袭”至其下个回合结束；•最小，其手牌上限+2至其下个回合结束。若其未以此法使用牌，你对其与你各造成1点火焰伤害。"},
		{name: "栖梧", text: "每回合你首次受到伤害时，若伤害来源为你或在你攻击范围内，你可弃置一张红色牌，防止此伤害。"},
	}},
	{gid: 636, name: "王匡", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "任侠", text: "出牌阶段限一次，你可以执行一项，并于此阶段结束时执行另一项： 1.弃置两张牌，重复至手牌中没有【杀】或伤害锦囊； 2.摸两张牌，重复至手牌中有【杀】或伤害锦囊。"},
	}},
	{gid: 637, name: "成公英", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "匡襄", text: "准备阶段，你可令一名角色将手牌调整为4，其以此法获得的黑色牌造成的伤害+1，其以此法每获得一张红色牌，其下个摸牌阶段摸牌数-1。"},
	}},
	{gid: 638, name: "轲比能", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "平端", text: "出牌阶段限一次，你可以令一名角色依次执行： 1.使用一张基本牌； 2.重铸一张锦囊牌； 3.可令你获得其装备区一张牌。其每执行一项便摸一张牌。"},
	}},
	{gid: 639, name: "秦朗", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "贤膺", text: "准备阶段或当你受到伤害后，你可以摸两张牌并弃置任意张牌（不能是本轮以此法弃置过的张数），若弃置牌同名，你可以于本回合结束时视为使用之。"},
	}},
	{gid: 643, name: "谋孔融", pack: "mou", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "立文", text: "游戏开始时你获得3个“贤”标记。你每使用或打出一张花色或类型与前一张相同的牌后，你获得一个“贤”。回合结束时，你可将任意“贤”标记分配给等量角色（每名角色至多拥有5个标记），有“贤”的角色按照“贤”数量从高到低顺序依次使用一张牌，若其不使用，移去其“贤”，你摸等量的牌。"},
		{name: "争义", text: "当有“贤”的角色受到非属性伤害时，其他有“贤”的角色同时选择是否失去体力，然后若有角色选择同意，则防止此伤害，同意的角色中体力值最大的角色失去等同于此伤害值的体力。"},
	}},
	{gid: 644, name: "谋华雄", pack: "mou", kingdom: "qun", gender: "male", hp: 6, skills: []officialRosterSkill{
		{name: "搏决", text: "出牌阶段限两次，你可以与一名其他角色同时选择摸或弃置一张牌。若你与其的手牌数之和因此变化数为：•0，你与其弃置对方一张牌；•2，你与其视为对对方使用一张【杀】。"},
		{name: "扬威", text: "锁定技，当你一回合于摸牌阶段外摸至少两张牌后，你下一次造成的伤害+1；当你一回合于弃牌阶段外弃置至少两张牌后，你下一次受到的伤害+1。"},
	}},
	{gid: 646, name: "谋袁术", pack: "mou", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "矜名", text: "锁定技，回合开始时，你选择一项条件：1.回复过1点体力；2.弃置过两张牌；3.使用过三种类别的牌；4.造成过4点伤害。然后此回合结束时，你摸X张牌，若本回合未满足条件，则你删除对应“矜名”选项（X为你上次“矜名”选择的选项序号数）。"},
		{name: "枭噬", text: "出牌阶段限一次，你使用的牌可以额外指定一个目标（无距离限制），若此牌未造成伤害，你失去1点体力或令其中一个目标摸X张牌（X为你上次“矜名”选择的选项序号数）。"},
		{name: "厌粱", text: "主公技，其他群势力角色的出牌阶段限一次，其可以交给你一张装备牌，视为使用一张【酒】。"},
	}},
	{gid: 647, name: "族王沈", pack: "clan", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "中流", text: "宗族技，锁定技，当你使用牌时，若不为同族角色的手牌，你视为未发动武将牌上的技能。"},
		{name: "岸然", text: "出牌阶段开始时或你受到伤害后，你可以选择一项： 1.摸X张牌； 2.令至多X名角色各摸一张牌。然后以此法获得牌的角色本回合使用的下一张牌不能是这些牌（X为此技能发动次数且至多为4）。"},
		{name: "告变", text: "锁定技，其他角色回合结束时，若本回合仅有一名角色受到过伤害，此受伤角色须使用本回合进入弃牌堆的一张【杀】，或失去1点体力。"},
	}},
	{gid: 648, name: "谋公孙瓒", pack: "mou", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "剿狄", text: "锁定技，你的攻击范围始终等于你的当前体力值。当你使用【杀】指定唯一目标时，若目标的攻击范围小于等于你，你令此【杀】伤害+1，然后获得该角色一张手牌；若目标的攻击范围大于等于你，你弃置该角色区域内一张牌，选择一名角色成为此【杀】的额外目标。"},
		{name: "保京", text: "出牌阶段限一次，你可以令一名其他角色的攻击范围+1/-1(最多减为1），直到你的下个出牌阶段开始。"},
	}},
	{gid: 649, name: "陶谦", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "纵乱", text: "准备阶段，你可选择一名角色，其视为使用一张可指定其攻击范围内任意名角色的【杀】，然后你弃置X张牌（X为以此法受到伤害的角色数）。"},
		{name: "招祸", text: "锁定技，一名角色于你的回合内首次受到伤害后，其交给你一张手牌。你不能使用、打出这些牌，且这些牌不计入你的手牌上限直到回合结束。"},
		{name: "温仁", text: "出牌阶段限一次，你可以选择任意名角色，其每满足一项便摸一张牌： 1.没有手牌；2.手牌数小于等于你。"},
	}},
	{gid: 650, name: "武安国", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "历勇", text: "转换技，出牌阶段， 阳：你可以将一张本回合你未使用过的花色的牌当【决斗】使用； 阴：你可以从牌堆中获得一张你本回合使用过的花色的牌，令一名角色视为对你使用一张【决斗】。###转换技，出牌阶段， 阳：你可以将一张本回合你未使用过的花色的牌当【决斗】使用。 阴：你可以从牌堆中获得一张你本回合使用过的花色的牌，令一名角色视为对你使用一张【决斗】。###转换技，出牌阶段， 阳：你可以将一张本回合你未使用过的花色的牌当【决斗】使用。 阴：你可以从牌堆中获得一张你本回合使用过的花色的牌，令一名角色视为对你使用一张【决斗】。"},
	}},
	{gid: 651, name: "韩馥", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "束辎", text: "出牌阶段限一次，你可以交给一名角色两张牌，然后其交给你一张手牌。若此牌牌名与你交给其的牌中牌名相同，你可以选择一项： 1.对其造成1点伤害； 2.将场上一张牌移动至其对应的区域。"},
		{name: "恇守", text: "锁定技，当你受到伤害后，你摸三张牌，然后弃置X张牌（X为本回合受到过伤害的角色数）。"},
	}},
	{gid: 652, name: "袁姬", pack: "other", kingdom: "wu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "节言", text: "一名角色一次性失去了恰好两张手牌后，你可以与其从牌堆两端各摸一张牌并展示，若花色不同，此技能本回合失效。"},
		{name: "镜花", text: "锁定技，每轮开始时，你摸两张牌。回合开始时，你将“镜花”牌置于牌堆底。"},
		{name: "水月", text: "锁定技，回合结束时，你摸两张牌。每轮结束时，你将“水月”牌置于牌堆顶。"},
	}},
	{gid: 653, name: "薛灵芸", pack: "other", kingdom: "wei", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "思泣", text: "你的红色牌进入弃牌堆时，将之置于牌堆底。当你受到伤害后，你可以亮出牌堆底至多3张连续的红色牌，使用其中的【桃】、【无中生有】与装备牌（可指定其他角色为目标），然后摸等同于其中无法使用的牌数的牌。"},
		{name: "巧织", text: "出牌阶段，你可以弃置一张牌并亮出牌堆顶的两张牌，然后获得其中一张，此技能失效直到你失去以此法获得的牌。"},
	}},
	{gid: 654, name: "孔淑", pack: "other", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "累卵", text: "你可以将X张牌当一张你本轮未使用过的基本牌使用（X为已连环的角色数且至少为1）。若你以此法失去最后的手牌，你摸两张牌，从本回合弃牌堆中获得一张普通锦囊牌，然后此技能失效，直到你下次受到伤害后。"},
		{name: "覆巢", text: "锁定技，你使用基本牌后，当前回合角色进入连环状态。每轮结束时，你与已连环的角色各摸一张牌，然后已连环的角色弃置X张牌（X为已连环的角色数且至少为1）。"},
	}},
	{gid: 655, name: "牛辅", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "蓍算", text: "锁定技，你受到伤害后，你重铸一张牌，来源选择一项： 1.失去1点体力； 2.交给你一张装备区里的牌； 3.将武将牌翻面。"},
		{name: "纵掠", text: "出牌阶段限一次，你可以将一张牌当【杀】使用。你使用【杀】对目标角色造成伤害后，若实体牌不为【杀】或没有实体牌，你可以获得其区域各一张牌。"},
	}},
	{gid: 656, name: "董翓", pack: "other", kingdom: "qun", gender: "female", hp: 5, skills: []officialRosterSkill{
		{name: "狡威", text: "锁定技，你的黑色牌不计入手牌上限。若你的手牌数大于体力值，你对体力值小于等于你的角色使用黑色牌无距离限制，且其不能响应。"},
		{name: "鞭御", text: "锁定技，你使用【杀】造成伤害或受到【杀】的伤害后，你选择受伤角色至多X张手牌，这些牌视为无次数限制的【杀】，直到其使用非基本牌（X为其已损体力值）。然后若你或其手牌均为【杀】，你摸两张牌。"},
		{name: "凤瑶", text: "锁定技，当黑桃牌离开一名角色装备区后，你回复1点体力。当你对其他角色造成伤害时，你弃置你或其场上一张黑桃牌，令此伤害+1。"},
	}},
	{gid: 657, name: "阮慧", pack: "other", kingdom: "wei", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "明察", text: "摸牌阶段开始时，你亮出牌堆顶三张牌，然后你可改为获得其中点数小于等于8的牌，若如此做，你可获得一名其他角色随机一张牌。"},
		{name: "敬重", text: "弃牌阶段结束时，若你于此阶段内弃置过至少两张黑色牌，你可以选择一名其他角色，其下个出牌阶段使用的牌进入弃牌堆后，你获得之（每阶段限获得三次）。"},
	}},
	{gid: 659, name: "谋田丰", pack: "mou", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "执谏", text: "出牌阶段限一次，你可以摸3-X张牌并交给一名其他角色一张牌，此牌称为“谏”至其下个回合结束时或其使用了“谏”。然后若其使用的下一张牌不为“谏”，你可再对其发动此技能(X为此技能本回合此前已发动次数)。"},
		{name: "效竭", text: "当你成为【杀】的目标后，你可令你不可响应之。若如此做，你于此【杀】结算完毕后，视为使用你使用的上一张普通锦囊牌或摸一张牌。"},
	}},
	{gid: 662, name: "郭照", pack: "other", kingdom: "wei", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "椒遇", text: "锁定技，每轮开始时，你进行X次判定（X为你空置装备栏数），然后声明一种颜色并获得此颜色的判定牌。你的下回合结束时，你执行一个额外出牌阶段（你不能使用与声明颜色不同的牌），此阶段其他角色不能使用与你装备区牌颜色相同的牌直到有角色受到伤害时。"},
		{name: "内训", text: "锁定技，其他角色于回合内使用第一张非装备牌后，若此牌与你以\"椒遇\"声明的颜色相同/不同，你交给/获得其一张牌，然后失去牌的角色摸一张牌。你以此法获得的牌不计入手牌上限直到你回合结束。"},
	}},
	{gid: 663, name: "谋贾诩", pack: "mou", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "乱朝", text: "限定技，每轮开始时，你可令所有角色依次选择从牌堆获得一张【杀】或【闪】。获得【杀】的角色本轮首次造成的伤害+1。"},
		{name: "完策", text: "出牌阶段限一次，你可指定一名角色并声明一张指定唯一目标的普通锦囊牌，然后其依次将X张手牌当此牌使用（X为游戏轮数且至多为3）。其以此法指定目标时，你可弃置一张牌并更改目标。"},
		{name: "沉智", text: "你每轮受到第X次以后的伤害时，你弃置一张牌防止之（X为游戏轮数且至多为3）。每轮结束时，若你本轮未发动此技能，则你可复原一名角色的一个限定技（每局游戏限一次）。"},
	}},
	{gid: 665, name: "袁涣", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "德辱", text: "出牌阶段限一次，你可以猜测一名其他角色手牌中的基本牌牌名，若你：•有猜对，你回复1点体力；•有猜错，随机获得其一张基本牌；•全部猜对，你将手牌摸至体力值。"},
		{name: "临节", text: "锁定技，你受到伤害后，来源弃置一张手牌，若为【杀】，你摸一张牌。"},
	}},
	{gid: 666, name: "杨阜", pack: "other", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "屏忠", text: "锁定技，你每回合使用的前X张牌能多指定X个目标。你受到伤害后，你摸X张牌（X为没有手牌的角色数+1）。"},
		{name: "肃衣", text: "出牌阶段限一次，你可以令一名其他角色随机使用牌堆中一张装备牌，然后视为对其使用一张【杀】。"},
	}},
	{gid: 667, name: "蔡贞姬", pack: "other", kingdom: "wei", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "柯笛", text: "当你每回合前两次使用的牌结算后，你可令一名角色重铸一张牌。你可无次数限制使用以此法重铸的牌直到你的下回合开始。"},
		{name: "存择", text: "锁定技，所有角色的【桃】双倍计入手牌上限。结束阶段，你选择一名角色并摸X张牌（X为其手牌中【桃】的数量）。直到你下回合开始前，其进入濒死状态时，若为首次，其回复体力至1，否则本次濒死结算中你不能使用【桃】。"},
	}},
	{gid: 668, name: "吴景", pack: "other", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "合击", text: "一名角色使用仅指定唯一目标的【决斗】或红色【杀】后，你可对同目标使用一张【杀】或【决斗】，若你以此法使用的牌不为转化牌，你随机获得一张红色牌。"},
		{name: "流兵", text: "锁定技，你每回合使用的第一张实体【杀】的花色视为方块。若其他角色于其出牌阶段内使用的非黑色【杀】未造成伤害，此牌进入弃牌堆后，你获得之。"},
	}},
	{gid: 669, name: "马元义", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "集兵", text: "摸牌阶段开始时，若你的“兵”数小于全场存活势力数，则你可以改为将牌堆顶的两张牌置于你的武将牌上，称为“兵”。你可以将“兵”当作【闪】或【杀】使用或打出。"},
		{name: "往京", text: "锁定技，当你发动“集兵”使用或打出“兵”时，若对方是全场体力值最高的角色，你摸一张牌。"},
		{name: "谋篡", text: "觉醒技，准备阶段，若你拥有至少X张“兵”（X为全场势力数），你减少1点体力上限，然后获得技能“兵祸”。"},
	}},
	{gid: 675, name: "刘晔", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "平垣", text: "游戏开始时或回合开始时，若你的装备区没有【霹雳车】，你可将之置于装备区(替换原装备)并摸一张牌；若你的装备区有【霹雳车】，你可移动之或视为使用一张【杀】。"},
		{name: "料意", text: "当前回合角色本回合首次对你使用牌时，你可以选择一项：1.摸一张牌；2.令此牌对你无效。然后你不能再对其发动此技能。"},
	}},
	{gid: 679, name: "逢纪", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "愎果", text: "摸牌阶段结束时，你可弃置一张牌，从牌堆中展示并获得每个类型的牌各一张。然后你本回合成为牌的目标后，你可以拼点，没赢的角色本回合不能使用或打出与双方拼点牌类型相同的牌。"},
		{name: "斗誉", text: "你的拼点牌亮出前，你可以与对方交换拼点牌，若你赢，你摸两张牌。"},
	}},
	{gid: 681, name: "谋文丑", pack: "mou", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "轮战", text: "出牌阶段，你可将任意张牌当一张【决斗】使用（至多为5，且本回合不可重复）。若你以此法对唯一目标造成了伤害，你可摸X张牌，然后你本回合不能再对目标角色发动此技能（X为本回合你使用牌指定其为目标的次数）。"},
		{name: "决绝", text: "锁定技，当你于回合内首次使用所有手牌（仅包含手牌）指定仅一名其他角色为目标时，令其弃置X张牌（X为本回合你使用牌指定其为目标的次数）。"},
	}},
	{gid: 682, name: "裴元绍", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "复掠", text: "你使用【杀】或伤害锦囊牌仅指定唯一目标后，你可选择本回合未执行过的一项： 1.此牌造成伤害+1； 2.获得目标角色一张牌。然后若此牌结算完成后，未造成伤害，其可对你使用一张【杀】，并执行“复掠”的另一项。"},
	}},
	{gid: 683, name: "刘璋", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "丰蔚", text: "锁定技，每轮开始时，你摸至多五张牌。若你手牌中有本轮以此法获得的牌，你跳过摸牌阶段；当你受到牌造成的伤害时，若手牌中有本轮以此法获得的牌，此伤害+1。"},
		{name: "宗护", text: "每回合限一次，当你需要使用【杀】或【闪】时，你可将X张牌交给一名其他角色，然后视为你使用之（X为游戏轮数且至多为3）。"},
	}},
	{gid: 687, name: "谋张绣", pack: "mou", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "仇猎", text: "限定技，回合开始时，你可选择一名其他角色。本回合你的每个阶段开始时，你可弃置一张牌视为对其使用一张【杀】。其可弃置一张基本牌或武器牌令此【杀】无效。"},
		{name: "追剿", text: "锁定技，你使用【杀】时，若你使用的上一张牌未造成伤害，则你摸一张牌并令此【杀】伤害+1，此【杀】结算后，若仍未造成伤害，你弃置一张牌。"},
	}},
	{gid: 688, name: "闪赵云", pack: "other", kingdom: "shu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "龙临", text: "当其他角色于其出牌阶段首次使用【杀】指定目标后，你可以弃置一张牌令此【杀】无效，然后其可以视为对你使用一张【决斗】，你以此法造成伤害后，其本阶段使用的下一张牌不能指定其他角色为目标。"},
		{name: "镇胆", text: "你可以将一张非基本手牌当本轮你未使用过的基本牌使用或打出；当你受到伤害后或每轮结束时，你摸X张牌，此技能本轮失效（X为本轮所有角色执行过的回合数且至多为5）。"},
	}},
	{gid: 689, name: "南华老仙", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "青书", text: "锁定技，游戏开始时，你的准备阶段和结束阶段，你书写一册“天书”。"},
		{name: "授术", text: "出牌阶段限一次，你可以将一册未翻开的“天书”交给一名其他角色。"},
		{name: "合道", text: "锁定技，游戏开始时，你可至多拥有两册“天书”。你的首次濒死结算后，你可至多拥有三册“天书”。"},
	}},
	{gid: 691, name: "族杨赐", pack: "clan", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "切议", text: "出牌阶段开始时，你可观看牌堆顶两张牌。然后本回合你首次使用每个花色的牌后，展示牌堆顶的牌。若与你使用牌类型或颜色：•相同，你获得展示牌；•均不同，你将一张牌置于牌堆顶。"},
		{name: "谏直", text: "锁定技，结束阶段，你判定至多X次（X为你本回合发动“切议”次数）。若结果包含：你本回合使用过的花色，你任意分配这些花色的判定牌；你本回合未使用过的花色，你受到1点雷电伤害。"},
		{name: "去惑", text: "宗族技，当你每回合首次不因使用、打出或弃置，失去手牌中的【酒】或装备牌后，你可令一名同族角色回复1点体力。"},
	}},
	{gid: 692, name: "谋卢植", pack: "mou", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "司兵", text: "每回合限一次，当你使用伤害牌指定唯一目标时，你可以弃置任意张红色牌令目标弃置等量红色手牌，否则不能响应该牌；以你为目标的伤害牌结算完成后，若未对你造成伤害，你可以弃置一张黑色牌并视为使用一张【杀】。"},
		{name: "敛策", text: "每轮限一次，当你的手牌数变化后，若为全场最少，你可将手牌摸至体力上限，然后本回合下一次有角色造成伤害时，此伤害+1。"},
	}},
	{gid: 693, name: "李丰", pack: "other", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "集运", text: "游戏开始时，将牌堆中3张类别不同的牌置于你的武将牌上，称为“粮”。准备阶段，你可令至多X名角色各摸一张牌（X为你拥有“粮”的数量且至少为1），每名角色使用其因此获得的牌结算完成后，若“粮”的数量小于3，将此牌置于你的武将牌上，称为“粮”。"},
		{name: "输粮", text: "每回合限一次，你可使用或打出一张“粮”。结束阶段，你可将任意“粮”交给至多等量角色。"},
	}},
	{gid: 694, name: "族杨修", pack: "clan", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "去惑", text: "宗族技，当你每回合首次不因使用、打出或弃置，失去手牌中的【酒】或装备牌后，你可令一名同族角色回复1点体力。"},
		{name: "捷悟", text: "出牌阶段开始时，你可选择一名角色。此阶段其手牌对你可见，且你使用牌指定其他角色为目标后，你可展示“捷悟”角色一张手牌，若：•与使用牌花色相同，你摸一张牌；•本回合因此展示过，你将你与其手牌较多的角色一张手牌置于牌堆顶。"},
		{name: "高视", text: "结束阶段，你可以依次亮出牌堆顶X张牌，直到亮出了本回合你使用过的牌名（X为本回合你发动“捷悟”次数）。然后你可使用亮出牌，若使用了所有牌，你摸两张牌。"},
	}},
	{gid: 697, name: "谋张让", pack: "mou", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "赂存", text: "每轮各限一次，你可视为使用一张有目标角色的基本或普通锦囊牌（未以此法使用），然后目标中手牌最多的随机一名角色将一张手牌置为“赂”。一个回合结束时，随机移去一张“赂\"，你摸一张牌。"},
		{name: "蜕生", text: "限定技，准备阶段或当你进入濒死状态时，你可重置本局使用过的牌名，然后选择一项并回复1点体力：将你所有手牌置为“赂”；你随机从弃牌堆中获得游戏轮数张重置前“赂存”使用牌名的牌。"},
	}},
	{gid: 698, name: "闪刘宏", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "朝争", text: "出牌阶段开始时，你可与所有其他角色进行议事，若议事结果为：•红色，意见为红色的角色各回复1点体力；•黑色，意见为红色的其他角色各失去一点体力。议事完成后，你摸X张牌（X为“议事”意见与你相同的角色数且至多为2）。你参与议事的意见始终视为+1。"},
		{name: "甚宠", text: "限定技，准备阶段，你可令一名其他角色获得“飞扬”、“跋扈”。若如此做，当你死亡时，杀死你的角色弃置所有牌，因此获得技能的角色失去所有技能。"},
		{name: "聚敛", text: "主公技，其他群势力角色的回合限一次，当其于摸牌阶段外不因此技能摸牌后，可摸一张牌；结束阶段，你可以获得所有其他群势力角色各一张手牌。"},
	}},
	{gid: 699, name: "张曼成", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "狂信", text: "锁定技，出牌阶段开始时，你失去任意点体力，摸等量的牌并展示已损失体力值+1张手牌。结束阶段，你调整体力值与上个准备阶段相同。"},
		{name: "雷噬", text: "出牌阶段限X次（X为你上次发动“狂信”展示牌的数量），你使用本回合展示过的牌结算完成后，可进行一次判定并获得判定牌，若判定结果与使用牌的花色：相同，你对一名角色造成1点雷电伤害；不同，你展示一张牌，本回合下次判定时，若此牌在你的手牌区内，将此牌作为判定牌。"},
	}},
	{gid: 700, name: "族杨彪", pack: "clan", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "去惑", text: "宗族技，当你每回合首次不因使用、打出或弃置，失去手牌中的【酒】或装备牌后，你可令一名同族角色回复1点体力。"},
		{name: "间难", text: "出牌阶段开始时，你可以摸两张牌。然后此阶段有角色失去所有“间难”牌或所有手牌后，若没有处于濒死的角色，你令一名角色： 1.弃置两张牌； 2.摸两张牌； 3.重铸所有装备牌； 4.将一张锦囊牌置于牌堆顶或失去1点体力。每回合每项限一次。"},
		{name: "义叱", text: "结束阶段，你可以拼点，若你赢，没赢的角色依次执行“间难”前X项（X为你本回合发动“间难”次数）。"},
	}},
	{gid: 701, name: "管亥", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "卸尾", text: "你可以将两张手牌置于武将牌上，称为“饵”，视为使用一张【杀】或【闪】。"},
		{name: "诱阙", text: "出牌阶段，你可以用点数最小的“饵”拼点。没赢的角色弃置点数大于其拼点牌的所有手牌，视为对赢的角色使用一张【杀】。此【杀】造成伤害后，你摸两张牌，若你没有黑桃的“饵”，此技能此阶段失效。"},
	}},
	{gid: 702, name: "赵忠", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "朋比", text: "你首个回合开始时，你选择获得“隐天”“蔽日”中的一个技能，然后可令一名其他角色获得另一个技能。"},
		{name: "抵慈", text: "出牌阶段限一次，你可以令一名角色交给你一张手牌，然后其回复1点体力并解除连环状态，其相邻角色进入连环状态。“抵慈”角色下次进入连环状态后，其选择： 1.交给你一张手牌； 2.你对其造成1点雷电伤害。"},
	}},
	{gid: 703, name: "族杨众", pack: "clan", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "去惑", text: "宗族技，当你每回合首次不因使用、打出或弃置，失去手牌中的【酒】或装备牌后，你可令一名同族角色回复1点体力。"},
		{name: "绝途", text: "锁定技，弃牌阶段开始时，你改为保留手牌中每个花色各一张，将其余手牌置入弃牌堆。然后你令一名角色弃置一张手牌，若你手牌中没有此花色的牌，你对其造成1点伤害。"},
		{name: "苦渡", text: "限定技，结束阶段，你可以重铸两张牌，令一名角色下X个回合结束时摸一张牌，第X个回合后其执行一个额外回合（X为你重铸牌点数差且至多为5）。"},
	}},
	{gid: 704, name: "族陆绩", pack: "clan", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "该览", text: "锁定技，游戏开始时，你将四张【浑天仪】洗入牌堆。回合开始时，你将牌堆或弃牌堆中一张【浑天仪】置于装备区。"},
		{name: "奋驽", text: "出牌阶段开始时，你可以令至多X名角色各弃置一张牌，将这些牌置于你的武将牌上，称为“逸”（X为你当前体力值）。若你武将牌上有“逸”，你使用牌指定目标时，记录此牌点数。准备阶段，若记录点数大于“逸”的点数和，你清除记录并获得所有“逸”。"},
		{name: "泽烈", text: "宗族技，当同族角色失去其场上的所有牌后，你可令一名角色本回合下一次摸牌/弃牌后，其再摸一张牌/弃一张牌。"},
	}},
	{gid: 705, name: "谋小乔", pack: "mou", kingdom: "wu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "迷落", text: "出牌阶段限一次，你可展示并交给至多两名其他角色各一张牌，这些牌本轮称为“迷落”牌。每轮结束时，你可令其中一名手牌中没有“迷落”牌的角色失去1点体力，或令其中一名手牌中有“迷落”牌的角色回复1点体力。"},
		{name: "绝颜", text: "每轮各限一次，当你需要使用手牌中一张普通锦囊牌或红色基本牌时，可改为展示并视为使用之；你每轮首次展示一种花色的手牌后摸一张牌。"},
	}},
	{gid: 706, name: "族陆景", pack: "clan", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "泽烈", text: "宗族技，当同族角色失去其场上的所有牌后，你可令一名角色本回合下一次摸牌/弃牌后，其再摸一张牌/弃一张牌。"},
		{name: "探锋", text: "出牌阶段限一次，你可对一名角色视为使用一张无视防具的【杀】（不计次数）。若此【杀】造成伤害，你摸X张牌（X为其装备区与你装备区内牌数量的差）；若未造成伤害，其可视为对你使用一张【杀】。"},
		{name: "绝围", text: "每回合限一次，当你使用伤害牌指定目标后，或成为伤害牌的目标后，你可选择一项：重铸一张装备牌，此伤害牌结算完成后，你视为对其中一个除自己外的目标使用此牌；弃置一张装备牌，令此牌无效。"},
	}},
	{gid: 707, name: "孙鸢", pack: "other", kingdom: "wu", gender: "female", hp: 4, skills: []officialRosterSkill{
		{name: "飒影", text: "出牌阶段开始时，你可获得一名其他角色区域内一张牌，然后若你在其攻击范围内，其可对你使用一张【杀】，若你不在其攻击范围内，本轮你与其均视为在对方的攻击范围内。"},
		{name: "恫心", text: "每回合各限一次，当你造成或受到伤害后，你可弃置受伤角色X+1张牌对伤害来源造成一点伤害（X为受伤角色已损失体力值且不足则全弃）。然后你获得其中的【杀】且你使用这些【杀】无次数限制。"},
	}},
	{gid: 709, name: "祢衡", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "狂狷", text: "出牌阶段限X次（X为你的体力上限），你可将手牌调整至与一名其他角色相同，然后摸你弃置牌数的牌。你因此技能获得的牌本回合无次数限制。"},
		{name: "飞辩", text: "锁定技，游戏开始时你令你的出牌时间改为15秒。你于回合内使用一张牌后，或其他角色对你使用一张牌后，使用牌的角色随机弃置一张手牌且本轮出牌时间减一秒（至多减至1秒）。每个回合结束时，本回合出牌超时的角色失去1点体力。"},
	}},
	{gid: 710, name: "魔司马懿", pack: "mo", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "诡伏", text: "每轮开始时或你体力值变化后，你获得一张不计入手牌上限的【闪】。技能或牌造成伤害后，你记录此技能或牌名。你可将因此技能获得的【闪】当做记录的牌名使用（不计入次数限制，每回合每种牌名限一次）。"},
		{name: "谋变", text: "准备阶段，若你“诡伏”记录数至少为3，你可入魔，获得你“诡伏”记录的技能，并获得“骤袭”。"},
	}},
	{gid: 711, name: "魔孙权", pack: "mo", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "权御", text: "锁定技，每轮开始时，所有角色同时选择一项（每人每项限一次），然后若其中有角色与你的“权御”效果相同，你摸X张牌（X为其中与你相同的角色数且至多为3）： 白虹：伤害+1； 青冥：目标+1； 辟邪：无视防具； 紫电：不可响应； 百里：额外结算； 流星：无次数限制。你的【杀】指定唯一目标时，执行你选择的效果。"},
		{name: "天恩", text: "锁定技，每回合每项各限一次，你使用牌指定唯一目标后：若本轮你与其选择的“权御”效果不同，你随机弃置其一张牌，对其发动一次“权御”； 若与你相同，你获得一张不计入手牌上限的【杀】。"},
		{name: "乾纲", text: "出牌阶段，你可失去“天恩”并入魔，然后你的【杀】指定唯一目标时，执行目标选择过的所有“权御”效果。"},
	}},
	{gid: 712, name: "族荀彧", pack: "clan", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "蹈节", text: "宗族技，锁定技，当你每回合首次使用非伤害锦囊牌后，你失去1点体力或一个锁定技令一名同族角色获得此牌。"},
		{name: "定安", text: "锁定技，当一个牌名的牌每回合第二次被使用后，若本回合未有角色进入过濒死状态，你与一名非目标角色各摸一张牌（每回合每名角色限一次），然后你对手牌最多的其他角色造成1点伤害，或令其弃置手牌中最多的同名牌。"},
		{name: "抚宁", text: "每轮你的体力值首次变化后，你可将至少X张牌交给一名角色（X为你已损失体力值）。若交给的牌：颜色均相同，你回复1点体力；数量大于本回合受到过伤害的角色数，你将手牌调整至体力上限。"},
	}},
	{gid: 713, name: "魔曹操", pack: "mo", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "覆载", text: "锁定技，你的装备牌只能当【借刀】或【无中生有】使用。若你的装备区里没有牌，你视为装备着一张武器牌和防具牌。"},
		{name: "霸朝", text: "出牌阶段开始时，你可以令所有其他角色同时选择是否交给你一张牌，然后你可对未以此法交给你非基本牌的一名角色造成1点伤害，若你选择自己，本阶段你使用当前手牌无次数和距离限制并入魔。"},
	}},
	{gid: 714, name: "魔吕布", pack: "mo", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "狂魔", text: "出牌阶段，你可以入魔并选择一名其他角色，你与其成为“狂”角色：•每回合对彼此首次造成的伤害+1；•击败对方后，获得对方所有“炁”。•“狂”角色死亡后，你重新指定。"},
		{name: "夺炁", text: "夺炁[qì]：锁定技，一号位首个回合开始前，你执行一个不能使用延时锦囊牌的额外出牌阶段。所有角色的初始手牌称为“炁”。你每回合对一名角色首次造成伤害后，你获得其一张“炁”。"},
		{name: "罡拳", text: "若你使用的上一张牌为“炁”，你可以将一张装备牌当指定相邻角色为目标的火【杀】使用；否则，你可以将一张锦囊牌当【决斗】使用。"},
	}},
	{gid: 715, name: "魔貂蝉", pack: "mo", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "幻惑", text: "每轮开始时，你摸两张牌，然后弃置至多两张牌并选择等量其他角色。其下回合出牌阶段：强制选中一张可用的手牌；每使用一张牌后随机弃一张牌，直到其使用了两张牌后。"},
		{name: "倾世", text: "准备阶段，你可入魔，令所有角色获得一张单目标伤害牌。其他角色使用此牌指定唯一目标时，你可弃置一张牌，重新指定牌的目标(无距离限制)。这些牌：•造成伤害后，你摸一张牌；•未因使用进入弃牌堆后，你获得之。（准备阶段，若这些牌均离开其手牌区，你再令所有角色获得牌。）"},
	}},
	{gid: 716, name: "吕玲绮", pack: "other", kingdom: "qun", gender: "female", hp: 4, skills: []officialRosterSkill{
		{name: "绮武", text: "出牌阶段限一次，你可弃置任意张牌，视为使用一张无距离、次数限制的【杀】，目标角色须弃置X张牌（X为你弃置牌的花色数）。若你们因此弃置了牌：且包含【闪】，你获得弃置牌中的【闪】，且本回合不计入手牌上限；且不包含【闪】，此【杀】不可响应。"},
		{name: "妆戎", text: "锁定技，回合开始时，将以下随机一件装备置入你的空置装备栏：【束发紫金冠】【玲珑狮蛮带】【红锦百花袍】【无双方天戟】（每件限一次，离开装备区销毁）。当你首次发动这些装备效果达到两次的回合结束时，你增加一点体力上限、回复一点体力。"},
	}},
	{gid: 717, name: "谋诸葛亮", pack: "mou", kingdom: "shu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "知天", text: "出牌阶段，牌堆顶7张牌对你可见。你的【火攻】结算中，你可观看并选择牌堆顶7张牌中的一张牌代替【火攻】弃牌。"},
		{name: "武靖", text: "锁定技，你的回合内，有牌不因使用而进入弃牌堆后，你使用下一张牌无次数限制；每回合首次有不为手牌的牌进入弃牌堆后，你摸一张牌。"},
		{name: "智绝", text: "转换技，出牌阶段， 阳：你可将牌堆顶的一张牌当【火攻】使用； 阴：你可将一种颜色的手牌置入弃牌堆（每种颜色每回合限一次），然后可视为使用其中一张基本或普通锦囊牌。若未造成伤害，你令“知天”可见牌与观看牌数-1（至少为1），然后摸2张牌。###转换技，出牌阶段， 阳：你可将牌堆顶的一张牌当【火攻】使用。 阴：你可将一种颜色的手牌置入弃牌堆（每种颜色每回合限一次），然后可视为使用其中一张基本或普通锦囊牌。若未造成伤害，你令“知天”可见牌与观看牌数-1（至少为1），然后摸2张牌。###转换技，出牌阶段， 阳：你可将牌堆顶的一张牌当【火攻】使用； 阴：你可将一种颜色的手牌置入弃牌堆（每种颜色每回合限一次），然后可视为使用其中一张基本或普通锦囊牌。若未造成伤害，你令“知天”可见牌与观看牌数-1（至少为1），然后摸2张牌。"},
	}},
	{gid: 718, name: "谋鲁肃", pack: "mou", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "独断", text: "回合开始时，你可以摸一张牌，令你本回合跳过判定、摸牌、出牌、弃牌中的一个阶段，然后交换另外两个阶段的顺序（每阶段限跳过一次）。"},
		{name: "英略", text: "出牌阶段各限一次，你可以令一名角色： 1.失去1点体力，下个摸牌阶段摸牌数+2； 2.摸两张牌，下个弃牌阶段手牌上限-2。"},
		{name: "盟势", text: "限定技，结束阶段，你可失去X点体力，然后交换两名其他角色的体力值（X为两者体力值的差）。每个回合结束时，你摸一张牌并回复1点体力，直到“盟势”一方死亡。"},
	}},
	{gid: 719, name: "谋许攸", pack: "mou", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "迁附", text: "转换技，出牌阶段， 阳：你可以将一张黑色牌当【过河拆桥】使用； 阴：你可以将一张红色牌当【火攻】使用。结算后，你可将因此弃置的牌置于牌堆顶。###转换技，出牌阶段， 阳：你可以将一张黑色牌当【过河拆桥】使用； 阴：你可以将一张红色牌当【火攻】使用。结算后，你可将因此弃置的牌置于牌堆顶。###转换技，出牌阶段， 阳：你可以将一张黑色牌当【过河拆桥】使用； 阴：你可以将一张红色牌当【火攻】使用。结算后，你可将因此弃置的牌置于牌堆顶。"},
		{name: "驭势", text: "你造成或受到伤害后，你可令一名：•有转换技的角色切换其转换技状态；•无转换技的角色获得出牌阶段各限一次的“迁附”，直到其失去最后的手牌。每轮前X次，全场有转换技切换状态后，你摸1张牌(X为你的体力上限)。"},
		{name: "焚巢", text: "限定技，结束阶段，你可以令一名角色获得弃牌堆中的伤害牌（不超过存活人数）且令这些牌造成伤害时伤害属性改为火焰。"},
	}},
	{gid: 720, name: "闪朱儁", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "分敌", text: "当你使用【杀】指定唯一目标后，你可以展示该角色的至多X张手牌（X为你的体力上限）。若如此做，直到此【杀】结算结束，其只能使用或打出这些牌，当此【杀】对其造成伤害后，你获得其手牌或弃牌堆中的这些牌。"},
		{name: "拒降", text: "每回合限一次，当你于摸牌阶段外获得牌后，你可以弃置这些牌，你每以此法弃置一张牌，当前回合角色本回合使用【杀】的次数便+1。"},
	}},
	{gid: 721, name: "乔国老", pack: "other", kingdom: "wu", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "媒言", text: "出牌阶段限一次，你可以与所有体力值大于等于你的角色议事，若议事结果为红色，你获得所有红色意见牌；若议事结果为黑色，你与意见为红色的角色各摸一张牌。"},
		{name: "妁语", text: "每回合限一次，你攻击范围内的角色成为【杀】的目标时，你可以与所有体力值小于等于你的角色议事，若议事结果为红色，弃置所有意见牌，将此【杀】转移给一名未参与议事的角色。"},
		{name: "作保", text: "限定技，你参与的议事展示意见时，你可以令此次议事中，所有黑桃意见牌视为红桃。"},
	}},
	{gid: 723, name: "谋戏志才", pack: "mou", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "薪传", text: "当你使用的锦囊牌置入弃牌堆后，你可以令一名角色依次摸X张牌并依次弃置X张牌（X为本回合弃牌堆缺失的花色数），若其手牌数变为体力值，其下家继续执行剩余流程。"},
		{name: "金烬", text: "你可以移出本回合弃牌堆中任意张不同花色的牌并失去本技能，视为使用一张普通锦囊牌，然后你下次受到伤害的回合结束时令一名角色获得移出牌和本技能。"},
	}},
	{gid: 725, name: "闪孙坚", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "平讨", text: "出牌阶段限一次，你可以令一名其他角色选择一项：1.其交给你一张牌，然后你本回合使用的下一张【杀】可以多指定一个目标；2.你视为对其使用一张【杀】（有次数限制）。"},
		{name: "绝烈", text: "当你使用【杀】指定目标后，你可以弃置至多X张牌（X为你的体力值），令目标角色共弃置等量的牌。然后若你的体力值或手牌数最小，此【杀】伤害+1。若你因此【杀】杀死一名角色，你将手牌摸至体力上限。"},
	}},
	{gid: 727, name: "阮瑀", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "兴作", text: "出牌阶段开始时，你可观看牌堆底的三张牌并用任意张手牌替换其中等量的牌。若如此做，结束阶段，你可令一名有手牌的角色用所有手牌替换牌堆底的三张牌。若其换入牌堆底的牌数大于三张，你失去1点体力。"},
		{name: "妙弦", text: "若你手牌中仅有一张黑色牌，你可将此牌当做任意一张普通锦囊牌使用（每回合限一次）；若你的手牌中仅有一张红色牌，你使用此牌时摸一张牌。"},
	}},
	{gid: 728, name: "鲍信", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "募讨", text: "出牌阶段限一次，你可以选择一名角色，令其将手牌中所有的【杀】置于其武将牌上，然后其依次将这些【杀】随机交给由其下家开始的每一名角色，然后其对最后一名角色造成X点伤害（X为最后一名角色手牌中【杀】的数量且至多为2）。"},
		{name: "毅谋", text: "当与你距离1以内的角色受到伤害后，你可以选择一项：1.令其随机获得牌堆中的一张【杀】；2.令其将一张手牌交给另一名角色，然后其摸一张牌。"},
	}},
	{gid: 729, name: "环淑君", pack: "other", kingdom: "wei", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "环佩", text: "每轮限一次，你可将手牌数调整至与体力值相同，视为使用一张基本牌。"},
		{name: "温宜", text: "每局游戏限一次，一名角色于一个回合内体力值变为1后，你可对其使用一张【桃】，或交给其一张装备牌令其使用。然后其复原武将牌。"},
		{name: "妙心", text: "锁定技，当你受到1点伤害后，摸两张牌。若“温宜”可发动次数为零，改为：摸一张牌，令“温宜”可发动次数加一。"},
	}},
	{gid: 732, name: "闪张辽", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "整兵", text: "群势力技，出牌阶段限三次，你可以重铸一张牌，若此牌为：【杀】，你的手牌上限+1；【闪】，你摸一张牌；【桃】或【酒】，此回合结束时，你执行一个额外的出牌阶段。然后若你以此法触发过所有选项，你变更势力至魏。"},
		{name: "突围", text: "魏势力技，出牌阶段开始时，你可以获得攻击范围内任意角色各一张牌，然后回合结束时，其中本回合未受到伤害的角色各获得你一张牌。"},
	}},
	{gid: 734, name: "谋程昱", pack: "mou", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "戾断", text: "你使用【杀】后，令你使用的下一张锦囊牌可以多指定一个目标；你使用锦囊牌后，令你使用的下一张【杀】可以多指定一个目标。"},
		{name: "胆持", text: "每回合限一次，距离1以内的角色受到伤害后，你可令受到伤害的角色选择一个类型。然后伤害来源本回合使用下一张牌后，你视为使用一张【无中生有】，若与“胆持”选择的类型不同，你可额外视为使用一张【杀】。"},
	}},
	{gid: 735, name: "谋董昭", pack: "mou", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "顺机", text: "每轮每名角色限一次，当一名角色受到伤害后，你可摸至多两张牌，然后交给其等量牌。若你因此失去了一个牌名的所有牌（每个牌名限一次），你对其造成一点伤害。"},
		{name: "移势", text: "出牌阶段限一次，你可保留手牌中每个花色各一张并展示，将其余牌置入弃牌堆，然后移动场上一张牌。若你未因此失去手牌，直到你的下个回合开始，你不因使用而失去与移动牌花色相同的牌后，摸一张牌。"},
	}},
	{gid: 736, name: "族陈泰", pack: "clan", kingdom: "wei", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "奋剑", text: "出牌阶段每项限一次，你可以视为对一名角色使用一张【杀】。该角色攻击范围须：1.小于你；2.等于你；3.大于你的角色。若选择角色与上次不同，你须先弃置一张牌。此【杀】造成伤害后，你本回合攻击范围-1（至多减至0）。"},
		{name: "动虚", text: "转换技，阳，你可以将一张装备牌置于其他角色装备区（替换原装备）；阴，你可以将手牌摸至攻击范围（至多为5）。然后视为使用一张【闪】或令你被抵消的【杀】依然造成伤害。###转换技，阳，你可以将一张装备牌置于其他角色装备区（替换原装备）。阴，你可以将手牌摸至攻击范围（至多为5）。然后视为使用一张【闪】或令你被抵消的【杀】依然造成伤害。###转换技，阳，你可以将一张装备牌置于其他角色装备区（替换原装备）；阴，你可以将手牌摸至攻击范围（至多为5）。然后视为使用一张【闪】或令你被抵消的【杀】依然造成伤害。"},
		{name: "士则", text: "宗族技，锁定技，你于回合内使用牌首次被响应后，你令一名同族角色攻击范围+1，直到其下次受到伤害。"},
	}},
	{gid: 737, name: "族陈群", pack: "clan", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "士则", text: "宗族技，锁定技，你于回合内使用牌首次被响应后，你令一名同族角色攻击范围+1，直到其下次受到伤害。"},
		{name: "革制", text: "每回合限一次，当你或你攻击范围内的角色受到其他角色的伤害后，你可弃置你与伤害来源各一张牌，且可任意分配。若弃置类别不同，你与伤害来源本回合只能使用这些类别的牌。"},
		{name: "明典", text: "出牌阶段或当你受到伤害后，你可重铸任意张基本牌（每轮每个牌名限一次）。若重铸了你本回合使用过的牌名，你获得一张未拥有牌名的基本牌。"},
	}},
	{gid: 738, name: "族荀莳", pack: "clan", kingdom: "wei", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "蹈节", text: "宗族技，锁定技，当你每回合首次使用非伤害锦囊牌后，你失去1点体力或一个锁定技令一名同族角色获得此牌。"},
		{name: "清绝", text: "锁定技，你手牌中每个花色仅一张的牌，不计入手牌上限。当你每回合体力值首次变化后，你弃置手牌中任意张花色数量不为一的牌，并执行以下等量项： 1.将这些牌交给一名其他角色； 2.获得手牌中未拥有花色的牌各一张。"},
		{name: "萦香", text: "锁定技，其他角色获得你的牌称为“萦香”。“萦香”被使用后，你和有“萦香”的角色各摸一张牌。若“萦香”不因使用而失去，你发动一次“清绝”（每轮限一次）。"},
	}},
	{gid: 739, name: "崔琰", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "束统", text: "锁定技，你使用一张牌指定目标后，本回合你与目标角色使用的下一张牌不能为此花色。若目标角色均与你体力值相同，你摸一张牌。"},
		{name: "直节", text: "锁定技，每回合结束时，若你此回合使用或打出过牌，且你成为过牌的目标，你对攻击范围内的一名角色造成1点伤害。"},
	}},
	{gid: 740, name: "曹金玉", pack: "other", kingdom: "wei", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "春晖", text: "锁定技，准备阶段或当你受到伤害后，令一名角色交给你一张手牌。若此牌为黑色，本回合你或其下一次成为红色牌的目标时，各弃置一张手牌。"},
		{name: "夏晟", text: "锁定技，若你手牌中：红色牌较多，你使用黑色牌时摸一张牌；黑色牌较多，你使用红色牌可多指定一个目标。"},
		{name: "秋暮", text: "锁定技，本回合成为过你的红色牌目标的角色进入濒死状态时，你将“春晖”“夏晟”或“秋暮”描述中的“红色”改为“黑色”，若描述变化，你获得其所有黑色手牌。"},
	}},
	{gid: 742, name: "魔张角", pack: "mo", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "济宇", text: "锁定技，每当弃牌堆凑齐一组花色或类型后，你获得一张能造成属性伤害的牌（每回合限一次）。你每回合首次受到伤害时，令至多X名角色随机获得一张“济宇”记录花色或类型的牌（X为当前“济宇”记录类型、花色数）。"},
		{name: "天启", text: "出牌阶段，你可重铸一张能造成属性伤害的牌，并获得对应技能。若你因此技能全场最多，你入魔，获得震寰。"},
	}},
	{gid: 743, name: "皇甫嵩", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "焰靖", text: "准备阶段，你可以指定一名其他角色，对其造成1点火焰伤害，然后跳过本回合下X个阶段，跳过其下回合第X个阶段（X为其体力值）。"},
		{name: "奋钺", text: "转换技，每回合结束时，若本回合你受到过伤害，或有角色受到过属性伤害，你可以： 阳：摸两张牌； 阴：使用一张牌。###转换技，每回合结束时，若本回合你受到过伤害，或有角色受到过属性伤害，你可以： 阳：摸两张牌。 阴：使用一张牌。###转换技，每回合结束时，若本回合你受到过伤害，或有角色受到过属性伤害，你可以： 阳：摸两张牌； 阴：使用一张牌。"},
	}},
	{gid: 744, name: "唐棠", pack: "other", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "择行", text: "出牌阶段限一次，你可展示一张牌并选择一名其他角色，令其选择一项： 1.你观看其手牌并获得两张与展示牌花色不同的牌，然后其获得展示牌； 2.其失去1点体力，然后你可重新选择一名其他角色并重复此流程（本回合每名角色限一次）。"},
		{name: "知意", text: "每回合限一次，当你获得牌后或其他角色获得你的牌后，若你手牌中有其他此颜色的牌，你可令一名角色摸一张牌。"},
	}},
	{gid: 748, name: "族荀灌", pack: "clan", kingdom: "qun", gender: "female", hp: 4, skills: []officialRosterSkill{
		{name: "蹈节", text: "宗族技，锁定技，当你每回合首次使用非伤害锦囊牌后，你失去1点体力或一个锁定技令一名同族角色获得此牌。"},
		{name: "遁迹", text: "锁定技，当你每回合首次使用黑色牌后，你令一名角色用一张手牌交换此牌。"},
		{name: "云影", text: "锁定技，每个结束阶段，上次“遁迹”目标角色每满足一项，你便执行一项： 1.本回合扣减过体力，你将所有黑色手牌当无距离限制的【杀】使用； 2.本回合失去过手牌，你将手牌摸至X张（X为本回合弃牌堆中黑色牌数且至多为5）。"},
	}},
	{gid: 750, name: "魔张飞", pack: "mo", kingdom: "shu", gender: "male", hp: 5, skills: []officialRosterSkill{
		{name: "灼魂", text: "锁定技，你的回合内：你的【闪】均视为【杀】；一名角色的勾玉首次变为一个颜色后，你摸一张牌。"},
		{name: "瞋视", text: "锁定技，若其他角色的勾玉颜色与你： 不同，你使用黑色【杀】能额外指定其为目标； 相同，你对其，或其对你使用的黑色【杀】改为【决斗】。 你因【杀】和【决斗】首次造成了或受到了至少3点伤害后，你回复1点体力，修改“灼魂”并入魔。"},
	}},
	{gid: 751, name: "族陆郁生", pack: "clan", kingdom: "wu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "泽烈", text: "宗族技，当同族角色失去其场上的所有牌后，你可令一名角色本回合下一次摸牌/弃牌后，其再摸一张牌/弃一张牌。"},
		{name: "拾昔", text: "你首次使用一个花色的单目标普通锦囊牌时，记录牌名和花色。当你需要使用记录牌时，你可将所有对应花色的牌置入弃牌堆，视为使用之。"},
		{name: "坚白", text: "锁定技，你每回合首次使用一种类型的牌后，你保留一个花色，重铸其余牌。此回合结束时，你交给一名其他角色一张牌并摸X张牌（X为此牌本回合被保留的次数）。"},
	}},
	{gid: 755, name: "董予安", pack: "other", kingdom: "qun", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "和煦", text: "锁定技，你每有一个类别的非伤害牌，你的手牌上限便+1。"},
		{name: "泽光", text: "每回合限一次，当你成为伤害牌的目标后，可重铸三张牌（不足则全部重铸)。然后若此牌造成伤害，你可令一名角色获得重铸牌。"},
		{name: "承恩", text: "每回合结束时，若当前回合角色手牌数小于等于你，你可与一名角色拼点。若你赢，可使用拼点牌（无距离限制）；若你没赢，拼点目标可对你使用一张【杀】。"},
	}},
	{gid: 757, name: "许劭", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "世论", text: "出牌阶段限一次，你可进行“评鉴”并获得对应技能（每回合每个时机限发动一次）。"},
		{name: "濯名", text: "当你每回合首次造成或受到伤害时，可令一名其他角色获得一个“评鉴”技能，直到其发动此技能；有角色失去一个“评鉴”技能后，你摸一张牌。"},
	}},
	{gid: 763, name: "段煨", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "讨怀", text: "转换技，你使用手牌中点数： 阳：最大的牌； 阴：最小的牌。摸一张牌。否则你可弃置一张牌。###转换技，你使用手牌中点数： 阳：最大的牌。 阴：最小的牌。你摸一张牌。否则你可弃置一张牌。###转换技，你使用手牌中点数： 阳：最大的牌； 阴：最小的牌。你摸一张牌。否则你可弃置一张牌。"},
	}},
	{gid: 765, name: "谋祝融", pack: "mou", kingdom: "shu", gender: "female", hp: 4, skills: []officialRosterSkill{
		{name: "刃掣", text: "出牌阶段限X次，你可弃置X张牌并令至多X名其他角色各弃置一张牌（X为本回合弃牌堆中【杀】的数量且至少为1）。每有角色因此弃置牌不为【杀】，你便摸一张牌。"},
		{name: "牙镰", text: "每阶段结束时，若你此阶段失去过【杀】（不因使用），你可以视为对任意名手牌数小于等于X的角色使用一张火【杀】（X为本回合弃牌堆中【杀】的数量且至少为1）。"},
	}},
	{gid: 768, name: "王皑", pack: "other", kingdom: "wei", gender: "female", hp: 4, skills: []officialRosterSkill{
		{name: "勤励", text: "准备阶段或当你受到1点伤害后，你摸一张牌。每回合结束时，你可将所有“勤励”牌置入弃牌堆，对当前回合角色造成1点伤害。若你因此失去所有手牌，改为对其造成等量伤害。"},
	}},
	{gid: 769, name: "谢灵毓", pack: "other", kingdom: "wu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "元嫡", text: "锁定技，当每回合首次有【杀】【闪】【桃】为一组的牌名均进入过弃牌堆后，你摸一张牌。若其中有牌不因使用进入弃牌堆，且剩余牌名大于一，你移除一个牌名。"},
		{name: "心幽", text: "出牌阶段限一次，你可弃置任意张基本牌，然后摸一张牌，并重复此流程，直到你因此获得未弃置基本牌的牌名（至多摸5且本回合不计入手牌上限）。"},
	}},
	{gid: 770, name: "谋周瑜", pack: "mou", kingdom: "wu", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "顾曲", text: "锁定技，你的回合内：被展示过的手牌称为“阙”；手牌中有“阙”的其他角色只能使用“阙”；“阙”只能因“醉锋”转化；当有“阙”被使用后，你摸两张牌。"},
		{name: "醉锋", text: "出牌阶段限X次（X为你的体力上限），你可弃置一个花色的唯一手牌并选择一名角色，你观看其的手牌并展示其中一张。若弃置牌与展示牌花色相同，你对其造成1点火焰伤害。其可将此牌当【酒】对你使用。"},
	}},
	{gid: 774, name: "孙寒华", pack: "other", kingdom: "wu", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "华光", text: "每轮开始时、准备阶段，你可选择:<br>1、将【彩莲】置入一个装备栏；<br>2、修改【彩莲】花色。"},
		{name: "玄白", text: "锁定技，当【彩莲】进入你的一个装备栏后，你切换为不同的形态:<br>武器栏—荡魔<br>防具栏—济惠<br>宝物栏—霞举"},
	}},
	{gid: 7000, name: "张虎乐綝", pack: "other", kingdom: "jin", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "袭爵", text: "游戏开始时，你获得4枚“爵”标记；结束阶段，你本回合每造成1点伤害，你便获得1枚“爵”。摸牌阶段开始时，你可以移除1枚“爵”发动“突袭”；其他角色的结束阶段，你可以移除1枚“爵”发动“骁果”。"},
	}},
	{gid: 7001, name: "夏侯徽", pack: "other", kingdom: "jin", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "宝箧", text: "隐匿。锁定技，你获得牌堆或弃牌堆中的一张宝物牌，然后选择是否使用之。"},
		{name: "宜室", text: "每回合限一次，当其他角色于其出牌阶段弃置手牌后，你可以令其获得其中的一张牌，你获得剩余牌。"},
		{name: "识度", text: "出牌阶段限一次，你可以拼点：若你赢，你获得被拼点者的所有手牌，然后交给其你一半的手牌（向下取整）。"},
	}},
	{gid: 7002, name: "司马师", pack: "other", kingdom: "jin", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "韬隐", text: "隐匿。当你于其他角色的回合登场后，你可以令其本回合手牌上限-2。"},
		{name: "夷灭", text: "每回合限一次，当你对其他角色造成伤害时，你可以失去1点体力，令此伤害+X（X为其体力值减本次伤害值），造成伤害后，其回复X点体力。"},
		{name: "睿略", text: "主公技，其他晋势力角色的出牌阶段限一次，其可以交给你一张【杀】或伤害锦囊牌。"},
		{name: "泰然", text: "锁定技，结束阶段，你回复所有体力，将手牌摸至体力上限。出牌阶段开始时，你失去以此法回复的体力，弃置你以此法获得的手牌。"},
	}},
	{gid: 7003, name: "晋司马懿", pack: "other", kingdom: "jin", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "不臣", text: "隐匿。当你于其他角色的回合登场后，你可以获得其一张牌。"},
		{name: "鹰视", text: "锁定技，出牌阶段，牌堆顶X张牌始终对你可见（X为你的体力上限）。"},
		{name: "雄志", text: "限定技，出牌阶段，你可以观看牌堆顶的牌并使用之，重复至不能使用（使用【杀】有次数限制）。"},
		{name: "权变", text: "出牌阶段，当你首次使用或打出一种花色的手牌时，你可以从牌堆顶的X张牌中选择获得一张花色不同的牌，并将剩余牌以任意顺序置于牌堆顶。出牌阶段，你至多能使用X张非装备手牌。（X为你的体力上限）"},
	}},
	{gid: 7004, name: "司马昭", pack: "other", kingdom: "jin", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "推弑", text: "隐匿。若你于其他角色的回合登场，此回合结束阶段，你可以令其选择一项： 1.对其攻击范围内你选择的一名角色使用【杀】； 2.你对其造成1点伤害。"},
		{name: "筹伐", text: "出牌阶段限一次，你可以展示一名其他角色一张手牌，其当前手牌区内与此牌类型不同的牌均视为【杀】直到其回合结束。"},
		{name: "昭然", text: "出牌阶段开始时，你可以令你的手牌本阶段对所有角色可见，然后当你于本阶段失去任意花色的最后一张手牌时（每种花色限一次），你摸一张牌或弃置一名其他角色一张牌。"},
		{name: "成务", text: "主公技，锁定技，其他晋势力角色攻击范围内的角色均视为在你的攻击范围内。"},
	}},
	{gid: 7005, name: "王元姬", pack: "other", kingdom: "jin", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "识人", text: "隐匿。当你于其他角色的回合登场后，若其有手牌，你可以对其发动“宴戏”。"},
		{name: "宴戏", text: "出牌阶段限一次，你可以令一名其他角色的随机一张手牌与牌堆顶的两张牌混合，你猜测来自其手牌的牌：•若猜对，你获得全部三张牌；•若猜错，你获得选中的牌。你以此法获得的牌本回合不计入手牌上限。"},
	}},
	{gid: 7006, name: "杜预", pack: "other", kingdom: "jin", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "三陈", text: "出牌阶段限一次，你可以令一名角色摸三张牌，然后弃置三张牌。若其以此法弃置的牌类型均不同，其摸一张牌，本技能视为未发动且本回合不能指定其为目标。"},
		{name: "昭讨", text: "觉醒技，准备阶段，若你本局发动过至少3次“三陈”，你减少1点体力上限，并获得“破竹”。"},
	}},
	{gid: 7007, name: "晋张春华", pack: "other", kingdom: "jin", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "慧识", text: "摸牌阶段，你可以改为观看牌堆顶的X张牌（X为牌堆中牌数的个位数），获得其中的一半（向下取整），然后将剩余牌置入牌堆底。"},
		{name: "清冷", text: "每名角色的结束阶段，若其体力值与手牌数之和大于等于X（X为牌堆中牌数的个位数），你可以将一张牌当无距离限制的冰【杀】对其使用。当你首次对一名角色发动本技能时，你摸一张牌。"},
		{name: "宣穆", text: "隐匿。锁定技，当你于其他角色的回合登场时，你本回合防止你受到的伤害。"},
	}},
	{gid: 7008, name: "羊徽瑜", pack: "other", kingdom: "jin", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "慧容", text: "隐匿。锁定技，当你登场时，你令一名角色将手牌调整至体力值（至多摸至五张）。"},
		{name: "慈威", text: "当其他角色于其回合内使用第二张牌时，若此牌为基本牌或普通锦囊牌，你可以弃置一张牌令此牌无效。"},
		{name: "才媛", text: "锁定技，结束阶段，若你于上回合结束至今未扣减过体力，你摸两张牌。"},
	}},
	{gid: 7009, name: "石苞", pack: "other", kingdom: "jin", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "擢升", text: "当你于出牌阶段使用本轮获得的牌时（不因此技能获得），根据类型执行以下效果：•基本牌，无距离和次数限制；•普通锦囊牌，可以令此牌目标+1或-1；•装备牌，你可以摸一张牌。"},
	}},
	{gid: 7010, name: "李肃", pack: "other", kingdom: "qun", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "巧言", text: "锁定技，在你的回合外，当其他角色对你造成伤害时，若你：•没有“珠”，你防止此伤害并摸一张牌，然后将一张牌置于你的武将牌上，称为“珠”；•有“珠”，其获得“珠”。"},
		{name: "献珠", text: "锁定技，出牌阶段开始时，你令一名角色获得“珠”，若其非你，其视为对你攻击范围内你指定的一名角色使用一张【杀】。"},
	}},
	{gid: 7011, name: "司马伷", pack: "other", kingdom: "jin", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "才望", text: "当你使用/打出牌响应其他角色使用的牌，或其他角色使用/打出牌响应你使用的牌后，若牌的颜色相同，你可以弃置其一张牌。你可以将：•最后一张手牌当【闪】使用或打出；•最后一张装备区里的牌当【无懈可击】使用；•最后一张判定区的牌当【杀】使用或打出。"},
		{name: "纳降", text: "锁定技，当其他角色对你造成伤害或受到你的伤害后，你对其发动“才望”的“弃置”修改为“获得”直到你的回合开始。"},
	}},
	{gid: 7012, name: "彻里吉", pack: "other", kingdom: "qun", gender: "male", hp: 4, skills: []officialRosterSkill{
		{name: "车悬", text: "出牌阶段，若你的装备区里没有宝物牌，你可以弃置一张黑色牌，选择一张“舆”置入你的装备区。当你非因使用装备牌失去装备区里的宝物牌后，你可以判定，若结果为黑色，将一张随机的“舆”置入你的装备区。"},
		{name: "羌首", text: "锁定技，若你的装备区里有宝物牌，你与其他角色的距离-1。"},
	}},
	{gid: 7013, name: "卫瓘", pack: "other", kingdom: "jin", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "忠允", text: "锁定技，每回合各限一次，当你受到伤害或回复体力/手牌数变化后，若你的体力值与手牌数相等，你回复1点体力或对你攻击范围内的一名角色造成1点伤害/你摸一张牌或弃置一名其他角色一张牌。"},
		{name: "神品", text: "当一张判定牌生效前，你可以用一张颜色不同的牌代替之。"},
	}},
	{gid: 7014, name: "钟琰", pack: "other", kingdom: "jin", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "博览", text: "出牌阶段开始时，你可以从随机三个“出牌阶段限一次”的技能中选择一个获得直到本阶段结束；其他角色的出牌阶段限一次，其可以失去1点体力，令你从随机三个“出牌阶段限一次”的技能中选择一个，其获得之直到此阶段结束。"},
		{name: "仪法", text: "锁定技，当其他角色使用【杀】或黑色普通锦囊牌指定你为目标后，其手牌上限-1直到其回合结束。"},
	}},
	{gid: 7015, name: "华歆", pack: "other", kingdom: "wei", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "草诏", text: "出牌阶段限一次，你可以展示一张手牌并声明一种未以此法声明过的基本牌或普通锦囊牌，令一名体力值小于等于你的其他角色选择一项： 1.令此牌视为你声明的牌； 2.其失去1点体力。然后若此牌声明成功，你可以将其交给一名其他角色。"},
		{name: "息兵", text: "当其他角色对你造成伤害后，你可以弃置你或其两张牌，然后你与其手牌较少的角色摸两张牌并于此回合不能使用牌指定你为目标。"},
	}},
	{gid: 7016, name: "杨艳", pack: "other", kingdom: "jin", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "娴婉", text: "你可以进入连环状态，视为使用一张【闪】；你可以解除连环状态，视为使用一张【杀】。"},
		{name: "选备", text: "出牌阶段限一次，你可以选择一名其他角色区域内的一张牌，令其将此牌当无距离限制的【杀】对你使用，若此【杀】未对你造成伤害，你摸一张牌，否则你摸两张牌。"},
	}},
	{gid: 7017, name: "杨芷", pack: "other", kingdom: "jin", gender: "female", hp: 3, skills: []officialRosterSkill{
		{name: "埋祸", text: "其他角色非因本技能使用的非转化的【杀】指定你为唯一目标后，若其没有“祸”，你可以令此【杀】对你无效并将之置于其武将牌上，称为“祸”，其下个出牌阶段开始时对你使用此【杀】（须合法且有次数限制，不合法则移去之）。当你对其他角色造成伤害后，你移去其武将牌上的“祸”。"},
		{name: "婉嫕", text: "当你使用【杀】或普通锦囊牌指定唯一其他角色为目标后，你可以将其一张牌置于你的武将牌上，你不能使用、打出、弃置与“婉嫕”牌花色相同的牌。结束阶段或当你受到伤害后，你令一名角色获得一张“婉嫕”牌。"},
	}},
	{gid: 7018, name: "辛敞", pack: "other", kingdom: "jin", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "参谋", text: "当手牌数全场唯一最多的角色使用普通锦囊牌指定目标时，你可以为此锦囊牌多指定一个目标。"},
		{name: "从鉴", text: "当体力值全场唯一最大的其他角色成为普通锦囊牌的唯一目标时，你可以也成为此牌目标，此牌结算后，若此牌对你造成伤害，你摸两张牌。"},
	}},
	{gid: 7019, name: "贾充", pack: "other", kingdom: "jin", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "凶竖", text: "其他角色出牌阶段开始时，你可以：弃置X张牌（X为你本轮此前发动过本技能的次数），展示其一张手牌，你秘密猜测其此阶段是否使用同名牌。此阶段结束时，若你猜对，你对其造成1点伤害；若你猜错，你获得此牌。"},
		{name: "奸回", text: "锁定技，你记录上次对你造成伤害的其他角色。当你对其造成伤害后，你摸一张牌；当其对你造成伤害后，其弃置一张牌。"},
	}},
	{gid: 7020, name: "王祥", pack: "other", kingdom: "jin", gender: "male", hp: 3, skills: []officialRosterSkill{
		{name: "冰心", text: "若你手牌的数量等于体力值且颜色相同，你可以摸一张牌视为使用一张与本回合以此法使用过的牌牌名不同的基本牌。"},
	}},
}

func init() {
	skillTexts := make(map[string]skillInfo)
	roleSkillIDs := make(map[int][]string, len(officialRoster))
	for _, entry := range officialRoster {
		for i, skill := range entry.skills {
			id := fmt.Sprintf("ol_%d_%d", entry.gid, i+1)
			skillTexts[id] = skillInfo{ID: id, Name: skill.name, Text: skill.text}
			roleSkillIDs[entry.gid] = append(roleSkillIDs[entry.gid], id)
		}
	}
	registerPackSkills(skillTexts)

	for _, entry := range officialRoster {
		roleID := fmt.Sprintf("ol_%d", entry.gid)
		role := general(roleID, entry.name, entry.pack, entry.kingdom, entry.gender, entry.hp, roleSkillIDs[entry.gid]...)
		role.RulesPending = true
		packRole{role: role}.register()
	}
}
