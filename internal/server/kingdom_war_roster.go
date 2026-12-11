package server

import "fmt"

// kingdomWarImplemented is the per-general acceptance gate for kingdom-war rules.
// A general stays RulesPending until its official skills have real implementations.
var kingdomWarImplemented = map[string]bool{}

type kingdomWarRosterSkill struct {
	name string
	text string
}

type kingdomWarRosterGeneral struct {
	gid     int
	name    string
	kingdom string
	gender  string
	hp      float64
	skills  []kingdomWarRosterSkill
}

// kingdomWarRoster is the official OL roster from scripts/heroes.json (genre 国战).
// Names, kingdoms, HP and skill text come from https://www.sanguosha.com/hero.
// Genders were checked against https://wiki.xiaochao.org/generals/<gid>/.
// Skill IDs are deliberately distinct from identity-mode skills. This file registers
// catalog data only: no empty or substitute skill handlers are installed.
var kingdomWarRoster = []kingdomWarRosterGeneral{
	{gid: 2000, name: "国战曹操", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"奸雄", "当你受到伤害后，你可以获得造成此伤害的牌。"},
	}},
	{gid: 2001, name: "国战司马懿", kingdom: "wei", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"反馈", "当你受到伤害后，你可以获得伤害来源的一张牌。"},
		{"鬼才", "当一张判定牌生效前，你可以用一张手牌代替之。"},
	}},
	{gid: 2002, name: "国战夏侯惇", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"刚烈", "当你受到伤害后，你可以判定，若结果不为红桃，伤害来源选择弃置两张手牌或受到1点伤害。"},
	}},
	{gid: 2003, name: "国战张辽", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"突袭", "摸牌阶段，你可以改为获得至多两名角色的各一张手牌。"},
	}},
	{gid: 2004, name: "国战许褚", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"裸衣", "摸牌阶段，你可以少摸一张牌，然后你本回合使用【杀】或【决斗】造成的伤害+1。"},
	}},
	{gid: 2005, name: "国战郭嘉", kingdom: "wei", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"天妒", "当你的判定牌生效后，你可以获得此牌。"},
		{"遗计", "当你受到1点伤害后，你可以观看牌堆顶的两张牌，然后将这些牌交给任意角色。"},
	}},
	{gid: 2006, name: "国战甄姬", kingdom: "wei", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"洛神", "准备阶段，你可以判定，若结果为黑色，你获得此牌，然后你可以重复此流程。"},
		{"倾国", "你可以将一张黑色手牌当【闪】使用或打出。"},
	}},
	{gid: 2007, name: "国战夏侯渊", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"神速", "你可以：\u00a01.跳过判定阶段和摸牌阶段；\u00a02.跳过出牌阶段并弃置一张装备牌。当你执行以上一项后，你视为使用一张无距离限制的【杀】。"},
	}},
	{gid: 2008, name: "国战张郃", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"巧变", "你可以弃置一张手牌并跳过一个阶段（准备阶段和结束阶段除外），若为：•摸牌阶段：你可以获得至多两名角色各一张手牌；•出牌阶段：你可以移动场上一张牌。"},
	}},
	{gid: 2009, name: "国战徐晃", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"断粮", "你可以将一张黑色基本牌或黑色装备牌当【兵粮寸断】使用；你可以对距离为2的角色使用【兵粮寸断】。"},
	}},
	{gid: 2010, name: "国战曹仁", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"据守", "结束阶段，你可以摸X张牌（X为已亮明势力数），并选择一项：1.弃置手中一张非装备牌；2.使用一张装备牌。若X大于2，你翻面。"},
	}},
	{gid: 2011, name: "国战典韦", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"强袭", "出牌阶段限一次，你可以失去1点体力或弃置一张武器牌，并对你攻击范围内的一名其他角色造成1点伤害。"},
	}},
	{gid: 2012, name: "国战荀彧", kingdom: "wei", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"驱虎", "出牌阶段限一次，你可以与体力值大于你的一名角色拼点：•若你赢，其对其攻击范围内一名由你选择的角色造成1点伤害；•若你没赢，其对你造成1点伤害。"},
		{"节命", "当你受到1点伤害后，你可以令一名角色将手牌摸至X张（X为其体力上限且至多为5）。"},
	}},
	{gid: 2013, name: "国战曹丕", kingdom: "wei", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"行殇", "当其他角色死亡时，你可以获得其所有牌。"},
		{"放逐", "当你受到伤害后，你可以令一名其他角色翻面，并令其摸X张牌（X为你已损失体力值）。"},
	}},
	{gid: 2014, name: "国战乐进", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"骁果", "其他角色的结束阶段，你可以弃置一张基本牌，令其选择一项：\u00a01.弃置一张装备牌，你摸一张牌；\u00a02.你对其造成1点伤害。"},
	}},
	{gid: 2015, name: "国战刘备", kingdom: "shu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"仁德", "出牌阶段，每名角色限一次，你可以交给一名其他角色任意张手牌。当你本阶段以此法给出第二张牌时，你可以视为使用一张基本牌（使用【杀】有次数限制）。"},
	}},
	{gid: 2016, name: "国战关羽", kingdom: "shu", gender: "male", hp: 2.5, skills: []kingdomWarRosterSkill{
		{"武圣", "你可以将一张红色牌当【杀】使用或打出。"},
	}},
	{gid: 2017, name: "国战张飞", kingdom: "shu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"咆哮", "锁定技，你使用【杀】无次数限制。"},
	}},
	{gid: 2018, name: "国战诸葛亮", kingdom: "shu", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"观星", "准备阶段，你可以观看牌堆顶的X张牌（X为存活角色数且至多为5），然后以任意顺序置于牌堆顶或牌堆底。"},
		{"空城", "锁定技，当你成为【杀】或【决斗】的目标时，若你没有手牌，你取消此目标。你回合外其他角色交给你的牌正面朝上置于你的武将牌上，摸牌阶段开始时，你获得武将牌上的这些牌。"},
	}},
	{gid: 2019, name: "国战赵云", kingdom: "shu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"龙胆", "你可以将一张【杀】当【闪】、【闪】当【杀】使用或打出。"},
	}},
	{gid: 2020, name: "国战马超", kingdom: "shu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"马术", "锁定技，你计算与其他角色的距离-1。"},
		{"铁骑", "当你使用【杀】指定一个目标后，你可以判定，选择其一张明置的武将牌，令此武将牌上的所有非锁定技于本回合失效。然后除非其弃置与判定结果花色相同的一张牌，否则其不能使用【闪】响应此【杀】。"},
	}},
	{gid: 2021, name: "国战黄月英", kingdom: "shu", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"集智", "当你使用普通锦囊牌时，你可以摸一张牌。"},
		{"奇才", "锁定技，你使用锦囊牌无距离限制。"},
	}},
	{gid: 2022, name: "国战黄忠", kingdom: "shu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"烈弓", "你使用【杀】的攻击范围等于此【杀】点数。当你于出牌阶段内使用【杀】指定目标后，若其手牌数大于等于你的体力值或小于等于你的攻击范围，你可以令其不能使用【闪】响应此【杀】。"},
	}},
	{gid: 2023, name: "国战魏延", kingdom: "shu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"狂骨", "锁定技，当你对距离1以内的一名角色造成1点伤害后，你回复1点体力。"},
	}},
	{gid: 2024, name: "国战庞统", kingdom: "shu", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"连环", "你可以将一张梅花手牌当【铁索连环】使用或重铸。"},
		{"涅槃", "限定技，当你处于濒死状态时，你可以弃置你区域内里的所有牌，复原你的武将牌，摸三张牌，回复至3点体力。"},
	}},
	{gid: 2025, name: "国战卧龙诸葛亮", kingdom: "shu", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"八阵", "锁定技，若你的装备区里没有防具牌，你视为装备着【八卦阵】。"},
		{"火计", "你可以将一张红色手牌当【火攻】使用。"},
		{"看破", "你可以将一张黑色手牌当【无懈可击】使用。"},
	}},
	{gid: 2026, name: "国战刘禅", kingdom: "shu", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"享乐", "锁定技，当你成为一名角色使用【杀】的目标后，除非其弃置一张基本牌，否则令此【杀】对你无效。"},
		{"放权", "你可以跳过出牌阶段，然后本回合结束时，你可以弃置一张手牌并令一名其他角色执行一个额外的回合。"},
	}},
	{gid: 2027, name: "国战孟获", kingdom: "shu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"祸首", "锁定技，【南蛮入侵】对你无效。当其他角色使用【南蛮入侵】指定目标后，你代替其成为此牌的伤害来源。"},
		{"再起", "摸牌阶段，你可以改为亮出牌堆顶X张牌（X为你已损失体力值），回复与其中红桃牌数等量的体力，弃置这些红桃牌并获得剩余牌。"},
	}},
	{gid: 2028, name: "国战祝融", kingdom: "shu", gender: "female", hp: 2, skills: []kingdomWarRosterSkill{
		{"巨象", "锁定技，【南蛮入侵】对你无效。当其他角色使用的【南蛮入侵】结算结束后，你获得之。"},
		{"烈刃", "当你使用【杀】对目标角色造成伤害后，你可以与其拼点：若你赢，你获得其一张牌。"},
	}},
	{gid: 2029, name: "国战甘夫人", kingdom: "shu", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"淑慎", "当你回复1点体力后，你可以令一名其他角色摸一张牌。"},
		{"神智", "准备阶段，你可以弃置所有手牌，若你以此法弃置的手牌数大于等于你的体力值，你回复1点体力。"},
	}},
	{gid: 2030, name: "国战孙权", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"制衡", "出牌阶段限一次，你可以弃置任意张牌，然后摸等量张牌。"},
	}},
	{gid: 2031, name: "国战甘宁", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"奇袭", "你可以将一张黑色牌当【过河拆桥】使用。"},
	}},
	{gid: 2032, name: "国战吕蒙", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"克己", "锁定技，弃牌阶段开始时，若你未于出牌阶段使用过颜色不同的牌或出牌阶段被跳过，你本回合手牌上限+4。"},
		{"谋断", "结束阶段，若你于出牌阶段使用过四种花色或三种类型的牌，你可以移动场上一张牌。"},
	}},
	{gid: 2033, name: "国战黄盖", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"苦肉", "出牌阶段限一次，你可以弃置一张牌。若如此做，你失去1点体力，然后摸三张牌，本阶段使用【杀】的限制次数+1。"},
	}},
	{gid: 2034, name: "国战周瑜", kingdom: "wu", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"英姿", "锁定技，摸牌阶段，你多摸一张牌。你的手牌上限为你的体力上限。"},
		{"反间", "出牌阶段限一次，你可以展示并交给一名其他角色一张手牌，其选择一项：\u00a01.展示所有手牌，弃置与此牌相同花色的牌；\u00a02.失去1点体力。"},
	}},
	{gid: 2035, name: "国战大乔", kingdom: "wu", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"国色", "你可以将一张方片牌当【乐不思蜀】使用。"},
		{"流离", "当你成为【杀】的目标时，你可以弃置一张牌并将此【杀】转移给你攻击范围内的一名其他角色。"},
	}},
	{gid: 2036, name: "国战陆逊", kingdom: "wu", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"谦逊", "锁定技，当你成为【顺手牵羊】或【乐不思蜀】的目标时，你取消之。"},
		{"度势", "出牌阶段限四次，你可以将一张红色手牌当【以逸待劳】使用。"},
	}},
	{gid: 2037, name: "国战孙尚香", kingdom: "wu", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"枭姬", "当你失去装备区里的一张牌后，你可以摸两张牌。"},
		{"结姻", "出牌阶段限一次，你可以弃置两张手牌，令一名已受伤的男性角色与你各回复1点体力。"},
	}},
	{gid: 2038, name: "国战孙坚", kingdom: "wu", gender: "male", hp: 2.5, skills: []kingdomWarRosterSkill{
		{"英魂", "准备阶段，若你已受伤，你可以选择一名其他角色并选择一项：\u00a01.令其摸X张牌，然后弃置一张牌；\u00a02.令其摸一张牌，然后弃置X张牌。（X为你已损失体力值）"},
	}},
	{gid: 2039, name: "国战小乔", kingdom: "wu", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"红颜", "锁定技，你的黑桃牌视为红桃牌。"},
		{"天香", "当你受到伤害时，你可以弃置一张红桃手牌，防止此伤害并选择一名其他角色，你选择令其：\u00a01.受到伤害来源的1点伤害并摸X张牌（X为其已损失体力值且至多为5）；\u00a02.失去1点体力并获得你弃置的牌。"},
	}},
	{gid: 2040, name: "国战太史慈", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"天义", "出牌阶段限一次，你可以拼点：•若你赢，你本回合使用【杀】的次数+1、无距离限制且可以多指定一个目标；•若你没赢，你本回合不能使用【杀】。"},
	}},
	{gid: 2041, name: "国战周泰", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"不屈", "锁定技，当你处于濒死状态时，你将牌堆顶的一张牌置于你的武将牌上，称为“创”，若此牌点数与其他“创”均不同，你回复至1点体力，否则移去此牌。若你的武将牌上有“创”，你的手牌上限为“创”的数量。"},
		{"奋激", "每名角色的结束阶段，若其没有手牌，你可以令其摸两张牌，然后你失去1点体力。"},
	}},
	{gid: 2042, name: "国战鲁肃", kingdom: "wu", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"好施", "摸牌阶段，你可以多摸两张牌，然后若你的手牌数大于5，你将一半的手牌（向下取整）交给手牌最少的一名其他角色。"},
		{"缔盟", "出牌阶段限一次，你可以选择两名其他角色并弃置X张牌（X为两者手牌数之差），然后交换两者手牌。"},
	}},
	{gid: 2043, name: "国战张昭张纮", kingdom: "wu", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"直谏", "出牌阶段，你可以将手牌中一张装备牌置入一名其他角色的装备区，然后摸一张牌。"},
		{"固政", "其他角色弃牌阶段结束时，你可以令其获得一张此阶段因弃置进入弃牌堆的牌，然后你可以获得剩余牌。"},
	}},
	{gid: 2044, name: "国战丁奉", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"短兵", "你使用【杀】可以多指定一名距离为1的角色为目标。"},
		{"奋迅", "出牌阶段限一次，你可以弃置一张牌并选择一名其他角色，然后你本回合计算与其的距离视为1。"},
	}},
	{gid: 2045, name: "国战华佗", kingdom: "qun", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"急救", "在你的回合外，你可以将一张红色牌当【桃】使用。"},
		{"除疠", "出牌阶段限一次，你可以选择任意名势力各不相同的其他角色，弃置你和这些角色的各一张牌，然后被弃置黑桃牌的角色各摸一张牌。"},
	}},
	{gid: 2046, name: "国战吕布", kingdom: "qun", gender: "male", hp: 2.5, skills: []kingdomWarRosterSkill{
		{"无双", "锁定技，你使用的【杀】需两张【闪】才能抵消；与你【决斗】的角色每次需打出两张【杀】。"},
	}},
	{gid: 2047, name: "国战貂蝉", kingdom: "qun", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"闭月", "结束阶段，你可以摸一张牌。"},
		{"离间", "出牌阶段限一次，你可以弃置一张牌令一名男性角色视为对另一名男性角色使用一张不能被抵消的【决斗】。"},
	}},
	{gid: 2048, name: "国战袁绍", kingdom: "qun", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"乱击", "你可以将两张手牌当【万箭齐发】使用（不能使用本回合此前发动本技能时已用过的花色）。若如此做，其他与你同势力角色打出【闪】响应此【万箭齐发】时，其可摸一张牌。"},
	}},
	{gid: 2049, name: "国战颜良文丑", kingdom: "qun", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"双雄", "摸牌阶段，你可以改为进行一次判定，你获得判定牌且本回合可以将一张与之颜色不同的手牌当【决斗】使用。"},
	}},
	{gid: 2050, name: "国战贾诩", kingdom: "qun", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"完杀", "锁定技，在你的回合内，不处于濒死状态的其他角色不能使用【桃】。"},
		{"乱武", "限定技，出牌阶段，你可以令所有其他角色依次选择一项：\u00a01.对其距离最近的另一名角色使用一张【杀】；\u00a02.失去1点体力。"},
		{"帷幕", "锁定技，当你成为黑色锦囊牌的目标时，你取消之。"},
	}},
	{gid: 2051, name: "国战庞德", kingdom: "qun", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"马术", "锁定技，你计算与其他角色的距离-1。"},
		{"鞬出", "当你使用【杀】指定目标后，你可以弃置其一张牌，若弃置牌为：•装备牌，其不能抵消此【杀】；•非装备牌，其获得此【杀】。"},
	}},
	{gid: 2052, name: "国战张角", kingdom: "qun", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"雷击", "当你使用或打出【闪】时，你可以令一名其他角色判定，若结果为黑桃，你对其造成2点雷电伤害。"},
		{"鬼道", "当一张判定牌生效前，你可以用一张黑色牌替换之。"},
	}},
	{gid: 2053, name: "国战蔡文姬", kingdom: "qun", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"悲歌", "当一名角色受到【杀】的伤害后，你可以弃置一张牌令其判定，若结果为：•红桃，其回复1点体力；•方片，其摸两张牌；•梅花，伤害来源弃置两张牌；•黑桃，伤害来源翻面。"},
		{"断肠", "锁定技，当你死亡时，杀死你的角色失去所有技能。"},
	}},
	{gid: 2054, name: "国战马腾", kingdom: "qun", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"马术", "锁定技，你计算与其他角色的距离-1。"},
		{"雄异", "限定技，出牌阶段，你可以令与你势力相同的所有角色各摸三张牌，然后若你的势力是全场角色最少的势力，你回复1点体力。"},
	}},
	{gid: 2055, name: "国战孔融", kingdom: "qun", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"名士", "锁定技，当你受到伤害时，若伤害来源有暗置的武将牌，此伤害-1。"},
		{"礼让", "当你的牌因弃置而置入弃牌堆时，你可以将其中的任意张牌交给其他角色。"},
	}},
	{gid: 2056, name: "国战纪灵", kingdom: "qun", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"双刃", "出牌阶段开始时，你可以拼点：若你赢，你视为对被拼点者或与其势力相同的另一名角色使用一张【杀】；若你没赢，你结束出牌阶段。"},
	}},
	{gid: 2057, name: "国战田丰", kingdom: "qun", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"死谏", "当你失去最后的手牌时，你可以弃置一名其他角色的一张牌。"},
		{"随势", "锁定技，当其他角色进入濒死状态时，若伤害来源与你势力相同，你摸一张牌。当其他角色死亡时，若其与你势力相同，你失去1点体力。"},
	}},
	{gid: 2058, name: "国战潘凤", kingdom: "qun", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"狂斧", "当你使用【杀】对目标角色造成伤害后，你可以将其装备区里的一张牌置入你的装备区或弃置之。"},
	}},
	{gid: 2059, name: "国战邹氏", kingdom: "qun", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"祸水", "锁定技，你的回合内，其他角色不能明置武将牌。"},
		{"倾城", "出牌阶段，你可以弃置一张黑色牌并选择一名武将牌均明置的其他角色，然后你暗置其一张武将牌。然后若你以此法弃置的牌是黑色装备牌，则你可以再选择另一名武将牌均明置的其他角色，暗置其一张武将牌。"},
	}},
	{gid: 2060, name: "国战何太后", kingdom: "qun", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"鸩毒", "每名角色出牌阶段开始时，你可以弃置一张手牌，然后其视为使用一张【酒】，若其不是你，你对其造成1点伤害。"},
		{"戚乱", "每回合结束后，你可以摸与本回合死亡角色数等量张牌，每有一名角色被你杀死，你额外摸两张牌。"},
	}},
	{gid: 2061, name: "国战蒋琬费祎", kingdom: "shu", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"生息", "弃牌阶段开始时，若你本回合未造成伤害，你可以摸两张牌。"},
		{"守成", "当与你势力相同的一名角色于其回合外失去最后手牌时，你可以令其摸一张牌。"},
	}},
	{gid: 2062, name: "国战李典", kingdom: "wei", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"恂恂", "摸牌阶段开始时，你可以观看牌堆顶的四张牌，然后将其中两张牌置于牌堆顶，将剩余牌置于牌堆底。"},
		{"忘隙", "当你对其他角色造成1点伤害后，或受到其他角色的1点伤害后，你可以与其各摸一张牌。"},
	}},
	{gid: 2063, name: "国战徐盛", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"疑城", "当与你势力相同的一名角色成为【杀】的目标后，你可以令其摸一张牌然后弃置一张牌。"},
	}},
	{gid: 2064, name: "国战马岱", kingdom: "shu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"马术", "锁定技，你计算与其他角色的距离-1。"},
		{"潜袭", "准备阶段，你可以判定，然后选择距离为1的一名角色，其本回合不能使用或打出与判定结果颜色相同的手牌。"},
	}},
	{gid: 2065, name: "国战邓艾", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"屯田", "当你于回合外失去牌后，你可以判定，当非红桃判定牌生效后，你将此牌置于你的武将牌上，称为“田”。你每有一张“田”，你计算与其他角色的距离便-1。"},
		{"资粮", "副将技，当与你势力相同的一名角色受到伤害后，你可以交给其一张“田”。"},
		{"急袭", "主将技，此武将牌减少半个阴阳鱼。你可以将一张“田”当【顺手牵羊】使用。"},
	}},
	{gid: 2066, name: "国战孙策", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"激昂", "当你使用【决斗】或红色【杀】指定目标后，或成为【决斗】或红色【杀】的目标后，你可以摸一张牌。"},
		{"鹰扬", "当你拼点的牌亮出后，你可以令此牌的点数+3或-3。"},
		{"魂殇", "副将技，锁定技，此武将牌减少半个阴阳鱼。准备阶段，若你的体力值小于等于1，你本回合获得“英姿”“英魂”。"},
	}},
	{gid: 2067, name: "国战董卓", kingdom: "qun", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"横征", "摸牌阶段，若你的体力值为1或你没有手牌，你可以改为获得每名其他角色区域里的一张牌。"},
		{"暴凌", "主将技，锁定技，出牌阶段结束时，若你有副将，则你移除副将，然后增加3点体力上限，回复3点体力，并获得“崩坏”。"},
	}},
	{gid: 2068, name: "国战于吉", kingdom: "qun", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"千幻", "当与你势力相同的一名角色受到伤害后，你可以将一张与你武将牌上牌花色均不同的牌置于你的武将牌上。当与你势力相同的角色成为非装备牌的唯一目标时，你可以移去一张“千幻”牌取消之。"},
	}},
	{gid: 2069, name: "国战臧霸", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"横江", "当你受到1点伤害后，你可以令当前回合角色本回合手牌上限-1。然后此回合结束时，若其弃牌阶段没有弃牌，你摸一张牌。"},
	}},
	{gid: 2070, name: "国战糜夫人", kingdom: "shu", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"闺秀", "当你明置此武将牌时，你可以摸两张牌；当你移除此武将牌时，你可以回复1点体力。"},
		{"存嗣", "出牌阶段，你可以移除此武将牌并令一名角色获得“勇决”，若其非你，其摸两张牌。"},
	}},
	{gid: 2071, name: "国战陈武董袭", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"断绁", "出牌阶段限一次，你可以令一名其他角色进入连环状态，然后你进入连环状态。"},
		{"奋命", "结束阶段，若你处于连环状态，你可以弃置所有处于连环状态的角色各一张牌。"},
	}},
	{gid: 2072, name: "国战张任", kingdom: "qun", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"穿心", "当你于出牌阶段使用【杀】或【决斗】对目标角色造成伤害时，若其与你势力不同且有副将，你可以防止此伤害，若如此做，其选择一项：1.弃置装备区里的所有牌，若如此做，其失去1点体力；2.移除副将。"},
		{"锋矢", "阵法技，围攻：围攻角色使用【杀】指定被围攻角色为目标后，被围攻角色弃置装备区里的一张牌。"},
	}},
	{gid: 2073, name: "国战曹洪", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"护援", "结束阶段，你可以将一张装备牌置入一名角色的装备区，然后你可以弃置其距离为1的一名角色的一张牌。"},
		{"鹤翼", "阵法技，队列：队列中的其他角色视为拥有“飞影”。"},
	}},
	{gid: 2074, name: "国战蒋钦", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"尚义", "出牌阶段限一次，你可以令一名其他角色观看你的手牌，若如此做，你选择一项：1.观看其手牌并可以弃置其中一张黑色牌；2.观看其所有暗置的武将牌。"},
		{"鸟翔", "阵法技，围攻：围攻角色对被围攻角色使用的【杀】，被围攻角色需使用两张【闪】抵消。"},
	}},
	{gid: 2075, name: "国战姜维", kingdom: "shu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"挑衅", "出牌阶段限一次，你可以令一名攻击范围内包含你的角色对你使用一张【杀】，否则你弃置其一张牌。"},
		{"遗志", "副将技，锁定技，此武将牌减少半个阴阳鱼。若你的主将拥有“观星”，将其描述中的X改为5；若你的主将没有“观星”，你视为拥有“观星”。"},
		{"天覆", "主将技，阵法技，队列：此队列角色的回合内，你视为拥有“看破”。"},
	}},
	{gid: 2076, name: "国战李傕郭汜", kingdom: "qun", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"凶算", "限定技，出牌阶段，你可以弃置一张手牌并选择与你势力相同的一名角色，对其造成1点伤害，然后你摸三张牌。若其有已发动的限定技，你选择其一个限定技，此结束阶段视为此限定技未发动过。"},
	}},
	{gid: 2077, name: "国战荀攸", kingdom: "wei", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"智愚", "当你受到伤害后，你可以摸一张牌，然后展示所有手牌，若颜色均相同，伤害来源弃置一张手牌。"},
		{"奇策", "出牌阶段限一次，你可以将所有手牌当任意普通锦囊牌使用，你不能以此法使用目标数超过X的牌（X为你的手牌数），然后你可以变更副将。"},
	}},
	{gid: 2078, name: "国战沙摩柯", kingdom: "shu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"蒺藜", "当你每回合使用或打出第X张牌时，你可以摸X张牌。（X为你的攻击范围）"},
	}},
	{gid: 2079, name: "国战吕范", kingdom: "wu", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"调度", "当每回合首次有与你势力相同的角色使用装备牌时，其可以摸一张牌。出牌阶段开始时，你可以获得与你势力相同的一名角色装备区里的一张牌，然后可以将此牌交给另一名角色。"},
		{"典财", "其他角色出牌阶段结束时，若你此阶段失去了至少X张牌（X为你的体力值），你可以将手牌摸至体力上限，然后你可以变更副将。"},
	}},
	{gid: 2080, name: "国战法正", kingdom: "shu", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"眩惑", "与你势力相同的其他角色的出牌阶段限一次，其可以交给你一张手牌并弃置一张牌，然后其本回合获得“武圣”“咆哮”“龙胆”“铁骑”“烈弓”“狂骨”中的一个（不能选择全场已有的技能）。"},
		{"恩怨", "锁定技，当其他角色对你使用【桃】时，其摸一张牌。当你受到其他角色造成的伤害后，伤害来源选择交给你一张手牌或失去1点体力。"},
	}},
	{gid: 2081, name: "国战张绣", kingdom: "qun", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"附敌", "当你受到伤害后，你可以交给伤害来源一张手牌。若如此做，你对与其势力相同的角色中体力值最多且大于等于你的一名角色造成1点伤害。"},
		{"从谏", "锁定技，当你于回合外造成伤害时或于回合内受到伤害时，此伤害+1。"},
	}},
	{gid: 2082, name: "国战凌统", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"旋略", "当你失去装备区里的牌后，你可以弃置一名其他角色的一张牌。"},
		{"勇进", "限定技，出牌阶段，你可以移动场上至多三张装备牌。"},
	}},
	{gid: 2083, name: "国战张虎乐綝", kingdom: "jin", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"袭爵", "游戏开始时，你获得4枚“爵”标记；结束阶段，你本回合每造成1点伤害，你便获得1枚“爵”。摸牌阶段开始时，你可以移除1枚“爵”发动“突袭”；其他角色的结束阶段，你可以移除1枚“爵”发动“骁果”。"},
	}},
	{gid: 2084, name: "国战夏侯徽", kingdom: "jin", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"宜室", "每回合限一次，当其他角色于其出牌阶段弃置手牌后，你可以令其获得其中的一张牌，你获得剩余牌。"},
		{"识度", "出牌阶段限一次，你可以拼点：若你赢，你获得被拼点者的所有手牌，然后交给其你一半的手牌（向下取整）。"},
	}},
	{gid: 2085, name: "国战司马师", kingdom: "jin", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"夷灭", "每回合限一次，当你对其他角色造成伤害时，你可以失去1点体力，令此伤害+X（X为其体力值减本次伤害值），造成伤害后，其回复X点体力。"},
		{"泰然", "锁定技，结束阶段，你回复所有体力，将手牌摸至体力上限。出牌阶段开始时，你失去以此法回复的体力，弃置你以此法获得的手牌。"},
	}},
	{gid: 2086, name: "国战晋司马懿", kingdom: "jin", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"鹰视", "锁定技，出牌阶段，牌堆顶X张牌始终对你可见（X为你的体力上限）。"},
		{"雄志", "限定技，出牌阶段，你可以观看牌堆顶的牌并使用之，重复至不能使用（使用【杀】有次数限制）。"},
		{"权变", "出牌阶段，当你首次使用或打出一种花色的手牌时，你可以从牌堆顶的X张牌中选择获得一张花色不同的牌，并将剩余牌以任意顺序置于牌堆顶。出牌阶段，你至多能使用X张非装备手牌。（X为你的体力上限）"},
	}},
	{gid: 2087, name: "国战司马昭", kingdom: "jin", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"筹伐", "出牌阶段限一次，你可以展示一名其他角色一张手牌，其当前手牌区内与此牌类型不同的牌均视为【杀】直到其回合结束。"},
		{"昭然", "出牌阶段开始时，你可以令你的手牌本阶段对所有角色可见，然后当你于本阶段失去任意花色的最后一张手牌时（每种花色限一次），你摸一张牌或弃置一名其他角色一张牌。"},
	}},
	{gid: 2088, name: "国战王元姬", kingdom: "jin", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"宴戏", "出牌阶段限一次，你可以令一名其他角色的随机一张手牌与牌堆顶的两张牌混合，你猜测来自其手牌的牌：•若猜对，你获得全部三张牌；•若猜错，你获得选中的牌。你以此法获得的牌本回合不计入手牌上限。"},
	}},
	{gid: 2089, name: "国战杜预", kingdom: "jin", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"三陈", "出牌阶段限一次，你可以令一名角色摸三张牌，然后弃置三张牌。若其以此法弃置的牌类型均不同，其摸一张牌，本技能视为未发动且本回合不能指定其为目标。"},
	}},
	{gid: 2090, name: "国战张春华", kingdom: "jin", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"慧识", "摸牌阶段，你可以改为观看牌堆顶的X张牌（X为牌堆中牌数的个位数），获得其中的一半（向下取整），然后将剩余牌置入牌堆底。"},
		{"清冷", "每名角色的结束阶段，若其体力值与手牌数之和大于等于X（X为牌堆中牌数的个位数），你可以将一张牌当无距离限制的冰【杀】对其使用。当你首次对一名角色发动本技能时，你摸一张牌。"},
	}},
	{gid: 2091, name: "国战羊徽瑜", kingdom: "jin", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"慈威", "当其他角色于其回合内使用第二张牌时，若此牌为基本牌或普通锦囊牌，你可以弃置一张牌令此牌无效。"},
		{"才媛", "锁定技，结束阶段，若你于上回合结束至今未扣减过体力，你摸两张牌。"},
	}},
	{gid: 2092, name: "国战马谡", kingdom: "shu", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"制蛮", "当你对其他角色造成伤害时，你可以防止此伤害，并获得其场上一张牌，然后若你与其势力相同，其可以变更副将（限一次）。"},
		{"散谣", "出牌阶段限一次，你可以弃置一张牌对一名手牌数或体力值大于你的其他角色造成1点伤害。"},
	}},
	{gid: 2093, name: "国战陆抗", kingdom: "wu", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"恪守", "当你受到伤害时，你可以弃置两张颜色相同的牌，令此伤害-1，若没有与你势力相同的其他角色，你判定，若结果为红色，你摸一张牌。"},
		{"筑围", "当你的判定牌生效后，若此牌为【杀】或伤害锦囊牌，你可以获得之，然后你可以令当前回合角色本回合手牌上限+1、使用【杀】的限制次数+1。"},
	}},
	{gid: 2094, name: "国战左慈", kingdom: "qun", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"役鬼", "当你首次明置此武将牌后，你随机将剩余武将牌堆中的两张牌暗置于你的武将牌上，称为“魂”。你可以移去一张“魂”牌，视为使用一张本回合未以此法使用过的基本牌或普通锦囊牌（不能指定与此“魂”牌势力不同的角色为目标）。"},
		{"汲魂", "当你受到伤害后，或与你势力不同的角色脱离濒死状态后，你可以随机将剩余武将牌堆中的一张牌作为“魂”暗置于你的武将牌上。"},
	}},
	{gid: 2095, name: "国战石苞", kingdom: "jin", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"擢升", "当一名与你势力相同的角色受到伤害后，你可以令其摸一张牌，然后直到其下个结束阶段前，其使用此牌根据类型执行以下效果：•基本牌，无距离和次数限制；•普通锦囊牌，可以令此牌目标+1或-1；•装备牌，其可以摸一张牌。"},
	}},
	{gid: 2096, name: "国战司马伷", kingdom: "jin", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"纳降", "锁定技，当其他角色对你造成伤害或受到你的伤害后，你对其发动“才望”的“弃置”修改为“获得”直到你的回合开始。"},
		{"才望", "当你使用/打出牌响应其他角色使用的牌，或其他角色使用/打出牌响应你使用的牌后，若牌的颜色相同，你可以弃置其一张牌。"},
	}},
	{gid: 2097, name: "国战卞夫人", kingdom: "wei", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"约俭", "锁定技，与你势力相同角色的弃牌阶段开始时，若其本回合处于明置状态时未使用牌指定过其他势力的角色为目标，其本回合手牌上限等于其体力上限。"},
		{"挽危", "每回合限一次，当你的牌被其他角色弃置或获得后，你可以从牌堆获得一张同名牌（无同名牌则改为摸一张牌）。"},
	}},
	{gid: 2098, name: "国战吴国太", kingdom: "wu", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"甘露", "出牌阶段限一次，你可以交换两名角色装备区里的牌（两者装备区里牌数之差，且小于等于你已损失体力值，且牌数之和大于等于1）。"},
		{"补益", "每回合限一次，当与你势力相同的角色脱离濒死状态后，你可以对本次伤害来源发起一次“军令”，若其不执行，此濒死角色回复1点体力。"},
	}},
	{gid: 2099, name: "国战王平", kingdom: "shu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"将略", "限定技，出牌阶段，你可以选择一个“军令”，与你势力相同的其他角色均可执行该军令。你和每一个执行军令的角色体力上限+1且回复1点体力，然后每有一名角色因此回复体力，你便摸一张牌。"},
	}},
	{gid: 2100, name: "国战于禁", kingdom: "wei", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"节钺", "准备阶段，你可以交给不是魏势力的一名角色一张手牌，然后对其发起一次“军令”。若其执行，你摸一张牌；若其不执行，你本回合摸牌阶段多摸三张牌。"},
	}},
	{gid: 2101, name: "国战崔琰毛玠", kingdom: "wei", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"征辟", "出牌阶段开始时，你可以选择一项：\u00a01.选择一名未确定势力的角色，若其本阶段明置了武将牌，本阶段结束时你获得其一张手牌和一张装备区里的牌；\u00a02.交给一名有明置武将牌的其他角色一张基本牌，令其交给你一张非基本牌或两张基本牌。"},
		{"奉迎", "限定技，出牌阶段，你可以：弃置所有手牌，然后本回合结束后，你执行一个额外的回合。此额外回合开始时，若你所属势力的角色数是全场唯一最多的，你将手牌摸至体力上限。"},
	}},
	{gid: 2102, name: "国战袁术", kingdom: "qun", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"伪帝", "出牌阶段限一次，你可以对一名本回合从牌堆获得过牌的其他角色发起一次“军令”，若其不执行，你获得其所有手牌并交给其等量张牌。"},
		{"庸肆", "锁定技，若场上没有【玉玺】，你视为装备着【玉玺】。当你成为【知己知彼】的目标时，你展示所有手牌。"},
	}},
	{gid: 2115, name: "国战王荣", kingdom: "qun", gender: "female", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"丰姿", "出牌阶段限一次，当你使用基本牌或普通锦囊牌时，你可以弃置一张类型相同的手牌令此牌的效果额外结算一次。"},
		{"吉占", "摸牌阶段开始时，你可以改为展示牌堆顶的一张牌，猜测牌堆顶下一张牌点数大于或小于此牌，然后展示之，若猜对你继续猜测，最后你获得以此法展示的牌。"},
		{"赋颂", "当你死亡时，你可以令一名体力上限大于你的角色选择获得“丰姿”或“吉占”。"},
	}},
	{gid: 2116, name: "国战界徐盛", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"破军", "当你使用【杀】指定目标后，你可以将其至多X张牌移出游戏直到回合结束（X为其体力值）。你使用的【杀】对手牌区与装备区内牌数皆小于等于你的角色造成的伤害+1。"},
	}},
	{gid: 2117, name: "国战界吕布", kingdom: "qun", gender: "male", hp: 2.5, skills: []kingdomWarRosterSkill{
		{"无双", "锁定技，你使用的【杀】需两张【闪】才能抵消；与你【决斗】的角色每次需打出两张【杀】。"},
		{"利驭", "当你使用【杀】对其他角色造成伤害后，你可以获得其区域里的一张牌，若获得的牌：•不为装备牌，其摸一张牌；•为装备牌，你视为对由其指定的另一名角色使用一张【决斗】。"},
	}},
	{gid: 2118, name: "国战界太史慈", kingdom: "wu", gender: "male", hp: 2, skills: []kingdomWarRosterSkill{
		{"天义", "出牌阶段限一次，你可以拼点：•若你赢，你本回合使用【杀】的次数+1、无距离限制且可以多指定一个目标；•若你没赢，你本回合不能使用【杀】。"},
		{"酣战", "当你拼点前，你可以令对方用随机手牌拼点。当你拼点后，你可以获得拼点牌中点数最大的【杀】。"},
	}},
	{gid: 2119, name: "国战马云騄", kingdom: "shu", gender: "female", hp: 2, skills: []kingdomWarRosterSkill{
		{"马术", "锁定技，你计算与其他角色的距离-1。"},
		{"凤魄", "当你在回合内首次使用【杀】或【决斗】指定一个目标后，你可以选择一项：\u00a01.摸X张牌；2.令此牌伤害+X。（X为目标角色方片手牌数）"},
	}},
	{gid: 2120, name: "国战蒋干", kingdom: "wei", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"伪诚", "当其他角色获得你的手牌后，若你的手牌数小于体力值，你可以摸一张牌。"},
		{"盗书", "出牌阶段限一次，你可以选择一种花色并获得一名角色一张手牌，若此牌花色与你选择的花色：•相同，你对其造成1点伤害且本技能视为未发动；•不同，你交给其一张与此牌花色不同的手牌（若没有，你展示所有手牌）。"},
	}},
	{gid: 2121, name: "国战鲁芝", kingdom: "wei", gender: "male", hp: 1.5, skills: []kingdomWarRosterSkill{
		{"清忠", "出牌阶段开始时，你可以摸两张牌，若如此做，本阶段结束时，你与手牌数最少的角色交换手牌。"},
		{"卫境", "每轮限一次，你可以视为使用一张【杀】或【闪】。"},
	}},
}

func init() {
	skillTexts := make(map[string]skillInfo)
	roleSkillIDs := make(map[int][]string, len(kingdomWarRoster))
	for _, entry := range kingdomWarRoster {
		for i, skill := range entry.skills {
			id := fmt.Sprintf("guo_%d_%d", entry.gid, i+1)
			skillTexts[id] = skillInfo{ID: id, Name: skill.name, Text: skill.text}
			roleSkillIDs[entry.gid] = append(roleSkillIDs[entry.gid], id)
		}
	}
	registerPackSkills(skillTexts)

	for _, entry := range kingdomWarRoster {
		roleID := fmt.Sprintf("guo_%d", entry.gid)
		role := general(roleID, entry.name, "kingdom", entry.kingdom, entry.gender,
			int(entry.hp+0.5), roleSkillIDs[entry.gid]...)
		role.HPFish = int(entry.hp * 2)
		role.RulesPending = true
		packRole{role: role}.register()
	}
}
