package main

// init 在所有名册文件之后执行：把 registerWithPortrait 延后解析的立绘来源补齐。
func init() {
	for _, entry := range pendingArt {
		original := roleByID(entry.base)
		role := roleByID(entry.role)
		if original == nil || role == nil {
			panic("pack: 缺少立绘来源 " + entry.base)
		}
		role.ArtRole = original.ArtRole
		if role.ArtRole == "" {
			role.ArtRole = original.ID
		}
		role.Skins = original.Skins
	}
	pendingArt = nil
}
