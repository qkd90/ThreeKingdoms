package main

import (
	"os"
	"strings"
	"testing"
)

// 核心流程里的挂接点都是一行调用，被别的改动冲掉后技能会悄悄失效，这里逐个核对它们还在。
func TestPackHookCallSites(t *testing.T) {
	for file, calls := range map[string][]string{
		"ai.go":             {"packSkillScore"},
		"flow.go":           {"packRoundReset", "packTurnReset", "packPhaseOffers", "packTurnStart", "packPhaseOffer", "packDrawBonus", "packPlayEnd", "packGain", "packAIPlay"},
		"game.go":           {"packDistance", "packAttackRange", "packSlashTargets", "packTargetBlocked", "packCardNoRange", "packWineBlocked", "packWineUnlimited", "packPlayableAs", "packHandLimit", "packDiscardExempt", "packUnlimitedSlash", "packGameStart", "packSlashRange"},
		"skill_actions.go":  {"packActions", "packSlashRange"},
		"skills.go":         {"packSlashOffers", "packIgnoreArmor", "packSlashDamage", "packSlashNoCancel", "packTrickDivert", "packDamageGate", "packDamagePoint", "packHeal", "packHPLoss", "packCanSave", "packDying", "packDeathCleanup", "packDeath", "packHandLost", "packCardLost", "packJudgeReplaced", "packJudgeDone", "packAwaken", "packDodge", "packNullifyBlocked"},
		"yijiang_2013.go":   {"packDiscard"},
		"yijiang_batch1.go": {"packPhaseOffer", "packPhaseOffers", "packCardUsed", "packDamagePrompts"},
	} {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, call := range calls {
			if !strings.Contains(string(source), call+"(") {
				t.Errorf("%s 里缺少挂接点 g.%s(", file, call)
			}
		}
	}
}
