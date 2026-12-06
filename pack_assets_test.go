package main

import (
	"bytes"
	"crypto/sha256"
	"image/jpeg"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// 界 / SP 武将的立绘取自官网武将库，统一存为 600×760 JPEG（scripts/fetch-heroes.py）。
func TestPackRolesHavePortraits(t *testing.T) {
	portraits := map[[sha256.Size]byte]string{}
	packRoles := slices.DeleteFunc(slices.Clone(roles), func(role roleInfo) bool {
		return role.Pack != packJie && role.Pack != packSP || role.ArtRole != ""
	})
	if len(packRoles) == 0 {
		t.Fatal("名册里没有界 / SP 武将")
	}
	for _, role := range slices.SortedFunc(slices.Values(packRoles), func(a, b roleInfo) int { return strings.Compare(a.ID, b.ID) }) {
		data, err := os.ReadFile(filepath.Join("web", "assets", "generals", role.ID+".jpg"))
		if err != nil {
			t.Errorf("%s 缺少立绘 %s.jpg：%v", role.Name, role.ID, err)
			continue
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width != 600 || cfg.Height != 760 {
			t.Errorf("%s 的立绘应为 600×760 JPEG，实际 %d×%d（%v）", role.Name, cfg.Width, cfg.Height, err)
		}
		hash := sha256.Sum256(data)
		if previous, exists := portraits[hash]; exists {
			t.Errorf("%s 与 %s 使用了相同的立绘", role.Name, previous)
		}
		portraits[hash] = role.Name
	}
}
