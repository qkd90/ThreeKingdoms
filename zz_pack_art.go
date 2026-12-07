package main

import "io/fs"

// init 在所有名册文件之后执行：解析共用素材，并优先使用各版本自己的默认立绘。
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
	for i := range roles {
		role := &roles[i]
		if info, err := fs.Stat(webFiles, "web/assets/generals/"+role.ID+".jpg"); err == nil && !info.IsDir() {
			role.PortraitRole = role.ID
		}
	}
}
