package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCleanupOnlyRemovesRecognizedOldPackages(t *testing.T) {
	dist := t.TempDir()
	const old = "jiangguan-duel-20261203-004142-975"
	const userDir = "jiangguan-duel-20261201-120000-001"
	removed := []string{"jiangguan-duel_1.0.0_linux_arm64.tar", "jiangguan-duel_0.1.0_linux_amd64.tar", old + "/" + archiveName, old + "/docker-compose.yml"}
	kept := []string{archiveName, "backup.tar", userDir + "/" + archiveName, userDir + "/笔记.txt"}
	for _, name := range append(removed, kept...) {
		path := filepath.Join(dist, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := cleanOldArchives(dist); err != nil {
		t.Fatal(err)
	}
	for _, name := range append(removed, old) {
		if _, err := os.Stat(filepath.Join(dist, name)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("旧产物 %q 未清理: %v", name, err)
		}
	}
	for _, name := range kept {
		if _, err := os.Stat(filepath.Join(dist, name)); err != nil {
			t.Fatalf("应保留 %q: %v", name, err)
		}
	}
}
