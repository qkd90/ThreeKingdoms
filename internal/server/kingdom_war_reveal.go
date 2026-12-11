package server

import "fmt"

const kingdomWarRevealPrompt = "kw-skill-reveal"

type kingdomWarRevealContinuation func(g *room, spec promptSpec, accepted bool)

var kingdomWarRevealContinuations = map[string]kingdomWarRevealContinuation{}

func registerKingdomWarRevealContinuation(key string, continuation kingdomWarRevealContinuation) {
	if key == "" || continuation == nil || kingdomWarRevealContinuations[key] != nil {
		panic("无效或重复的暗将续算入口 " + key)
	}
	kingdomWarRevealContinuations[key] = continuation
}

func kingdomWarRoleForSkill(p *player, skillID string) (roleID string, secondary bool, ok bool) {
	for _, pair := range []struct {
		id        string
		secondary bool
		revealed  bool
	}{{p.Role, false, p.MainRevealed}, {p.SubRole, true, p.SubRevealed}} {
		role := roleByID(pair.id)
		if role == nil || pair.revealed {
			continue
		}
		for _, skill := range role.Skills {
			if skill.ID == skillID {
				return pair.id, pair.secondary, true
			}
		}
	}
	return "", false, false
}

// offerKingdomWarReveal 只给技能拥有者显示通用明置询问，续算入口负责恢复原事件。
func (g *room) offerKingdomWarReveal(spec promptSpec, roleID, skillID, continuation string) bool {
	if g.KingdomWar == nil || kingdomWarRevealContinuations[continuation] == nil {
		return false
	}
	p := &g.Players[spec.Seat]
	secondary := false
	if roleID == p.SubRole {
		secondary = true
	} else if roleID != p.Role {
		return false
	}
	if secondary && p.SubRevealed || !secondary && p.MainRevealed {
		return false
	}
	role := roleByID(roleID)
	if role == nil || !slicesContainsSkill(role.Skills, skillID) || !slicesContainsString(p.PrelightSkills, skillID) {
		return false
	}
	spec.Key = kingdomWarRevealPrompt
	spec.Tag = continuation
	spec.CardKind = roleID
	spec.Name = "预亮技能"
	spec.Text = "可明置对应武将并发动当前预亮技能；不发动则保持暗置"
	spec.Options = []string{"明置并发动"}
	spec.Skip = true
	g.askPrompt(spec)
	return true
}

func slicesContainsSkill(skills []skillInfo, id string) bool {
	for _, skill := range skills {
		if skill.ID == id {
			return true
		}
	}
	return false
}

func slicesContainsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func init() {
	registerPrompt(kingdomWarRevealPrompt, promptHandler{
		Validate: func(g *room, spec promptSpec, answer promptAnswer) error {
			if answer.Declined {
				return nil
			}
			p := &g.Players[spec.Seat]
			secondary := spec.CardKind == p.SubRole
			if secondary && p.SubRole != spec.CardKind || !secondary && p.Role != spec.CardKind {
				return fmt.Errorf("明置武将已发生变化")
			}
			for _, guard := range kingdomWarRevealGuards {
				if err := guard(g, spec.Seat, secondary); err != nil {
					return err
				}
			}
			return nil
		},
		Resolve: func(g *room, answer promptAnswer) {
			continuation := kingdomWarRevealContinuations[answer.Tag]
			if continuation == nil {
				return
			}
			accepted := !answer.Declined
			if accepted {
				secondary := answer.CardKind == g.Players[answer.Seat].SubRole
				g.revealKingdomWarRole(answer.Seat, secondary, false)
			}
			continuation(g, answer.spec, accepted)
		},
		AI: func(_ *room, spec promptSpec) (promptAnswer, bool) {
			return promptAnswer{Option: "明置并发动"}.base(spec), true
		},
	})
}
