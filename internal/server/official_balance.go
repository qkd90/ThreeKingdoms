package server

var excludedOfficialVersions = map[string]string{
	"ol_575":   "中流与求心的自我刷新和免费用牌存在循环裁定风险",
	"ol_7002":  "夷灭以一点体力将任意已造成伤害推至目标濒死，需暂缓处决组合",
	"guo_2085": "国战双将中的夷灭与强命、限制响应或补牌组合存在同类处决风险",
}

var officialImplemented = map[string]bool{}
var officialSkillAliases = map[string]string{}

func registerOfficialSkillAliases(entries map[string]string) {
	for id, existing := range entries {
		if _, duplicate := officialSkillAliases[id]; duplicate {
			panic("重复的官网技能别名 " + id)
		}
		officialSkillAliases[id] = existing
	}
}

func officialVersionUnavailable(roleID string) bool {
	_, excluded := excludedOfficialVersions[roleID]
	return excluded
}
