package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"image/jpeg"
	"io/fs"
	"path"
	"slices"
	"testing"
)

// 每名武将应有默认立绘，界和 SP 武将的立绘统一存为 600×760 JPEG。
func TestRolesHavePortraits(t *testing.T) {
	portraits := map[[sha256.Size]byte]string{}
	for _, role := range roles {
		data, err := webFiles.ReadFile(path.Join("web/assets/generals", role.ID+".jpg"))
		if err != nil {
			t.Errorf("%s 缺少立绘 %s.jpg：%v", role.Name, role.ID, err)
			continue
		}
		if role.PortraitRole != role.ID {
			t.Errorf("%s 应使用自己的默认立绘，实际为 %q", role.Name, role.PortraitRole)
		}
		if role.Pack != packJie && role.Pack != packSP {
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

func TestRolesHaveVoices(t *testing.T) {
	const voiceRoot = "web/assets/sfx/generals"
	type clip struct{ File string }
	var manifest map[string]struct {
		Skills map[string][]clip
		Death  []clip
	}
	data, err := webFiles.ReadFile(voiceRoot + "/voices.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	for _, role := range roles {
		voice := manifest[role.ID]
		if len(voice.Death) == 0 || !slices.ContainsFunc(role.Skills, func(skill skillInfo) bool { return len(voice.Skills[skill.ID]) > 0 }) {
			t.Errorf("%s 缺少技能或阵亡语音", role.Name)
		}
		clips := slices.Clone(voice.Death)
		for _, group := range voice.Skills {
			clips = append(clips, group...)
		}
		for _, clip := range clips {
			info, err := fs.Stat(webFiles, path.Join(voiceRoot, role.ID, clip.File))
			if err != nil || info.IsDir() || info.Size() == 0 {
				t.Errorf("%s 缺少录音 %s（%v）", role.Name, clip.File, err)
			}
		}
	}
}
