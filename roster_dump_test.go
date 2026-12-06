package main

import (
	"encoding/json"
	"os"
	"testing"
)

// 设置 JIANGUAN_ROSTER_DUMP 为输出路径时，把当前名册（含技能文本）写成 JSON，
// 供 scripts/gen-hero-docs.py 生成武将文档；平时跳过。
//
//	JIANGUAN_ROSTER_DUMP=scripts/roster.json go test -run TestRosterDump .
func TestRosterDump(t *testing.T) {
	target := os.Getenv("JIANGUAN_ROSTER_DUMP")
	if target == "" {
		t.Skip("仅在导出名册时运行")
	}
	data, err := json.MarshalIndent(roles, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
