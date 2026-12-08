package server

const yijiangPack = "yijiang"

func init() {
	for _, entry := range yijiangRoster {
		roles = append(roles, general(entry.id, entry.name, yijiangPack, entry.kingdom, entry.gender, entry.hp, yijiangReworked[entry.id]...))
	}
}
