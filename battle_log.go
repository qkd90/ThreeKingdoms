package main

import (
	"fmt"
	"strings"
)

func (g *room) battleLogName(seat int) string {
	if seat < 0 || seat >= g.seatCount() {
		return ""
	}
	return g.Players[seat].battleLogName()
}

func (p *player) battleLogName() string {
	if role := roleByID(p.Role); role != nil {
		return role.Name
	}
	return p.Name
}

// 战报沿用结算事件公开的牌面，摸牌和暗取只读取张数。
func (g *room) recordCombatLog(event combatEvent) {
	switch event.Type {
	case "skill", "turn", "effect", "blocked", "pass", "auto-pass", "stage", "lightning", "defeat", "deal", "move":
		return
	}
	label := func(id string) string {
		if name := skillCatalog[id].Name; name != "" {
			return "「" + name + "」"
		}
		if name := cardByID(id).Name; name != id {
			return "「" + name + "」"
		}
		return ""
	}
	face := func(kind, suit string, rank int) string {
		name := label(kind)
		if suit := suitName(suit); rank >= 1 && rank <= 13 && suit != "" {
			return name + suit + rankName(rank)
		}
		return name
	}
	source, target := g.battleLogName(event.Source), g.battleLogName(event.Target)
	if source == "" && target == "" {
		return
	}
	cardLabel := label(event.Card)
	cards := make([]string, 0, len(event.Cards))
	for _, c := range event.Cards {
		cards = append(cards, face(c.Kind, c.Suit, c.Rank))
	}
	shown := face(event.Card, event.Suit, event.Rank)
	if len(cards) > 0 {
		shown = strings.Join(cards, "、")
	}
	visible := shown
	if visible == "" {
		visible = fmt.Sprintf("%d 张牌", event.Count)
	}
	skill := label(event.Skill)
	var message string
	switch event.Type {
	case "opening-draw":
		message = fmt.Sprintf("%s 从牌堆获得 %d 张起始手牌", target, event.Count)
	case "draw":
		message = fmt.Sprintf("%s 从牌堆摸了 %d 张牌", target, event.Count)
	case "discard":
		switch {
		case event.Detail == "重铸":
			message = fmt.Sprintf("%s 重铸了%s", source, visible)
		case event.Detail == "移去「逆」":
			message = fmt.Sprintf("%s 移去了 %s 的「逆」%s", source, target, visible)
		case event.Source == event.Target || source == "":
			message = fmt.Sprintf("%s 弃置了 %s", target, visible)
		default:
			message = fmt.Sprintf("%s 弃置了 %s 的 %s", source, target, visible)
		}
	case "give":
		switch event.Skill {
		case "rende", "qingjian", "miji", "mingce", "haoshi":
			message = fmt.Sprintf("%s 以%s交给 %s %s", source, skill, target, visible)
		case "xiansi":
			message = fmt.Sprintf("%s 将 %s 的 %s 置为「逆」", target, source, visible)
		case "kuangbi":
			message = fmt.Sprintf("%s 以%s将 %s 的 %s 置于武将牌上", target, skill, source, visible)
		default:
			message = fmt.Sprintf("%s 获得 %s 的 %s", target, source, visible)
			if cause := label(event.Against); cause != "" {
				message += "（" + cause + "）"
			} else if skill != "" {
				message += "（" + skill + "）"
			}
		}
	case "take":
		message = fmt.Sprintf("%s 获得 %s", target, visible)
		if event.Against == "amazing_grace" {
			message = fmt.Sprintf("%s 从「五谷丰登」选取了 %s", target, visible)
		}
	case "pool":
		message = fmt.Sprintf("%s 为%s亮出 %s", source, cardLabel, visible)
	case "grace-clear":
		message = fmt.Sprintf("「五谷丰登」剩余 %d 张牌进入弃牌堆", event.Count)
	case "judge":
		message = fmt.Sprintf("%s 的判定牌为 %s", target, visible)
	case "replace":
		message = fmt.Sprintf("%s 将 %s 的判定牌改为 %s", source, target, visible)
	case "reveal":
		switch {
		case event.Detail == "拼点":
			message = fmt.Sprintf("%s 拼点亮出 %s", source, visible)
		case event.Against == "fire_attack":
			message = fmt.Sprintf("%s 为「火攻」展示 %s", source, visible)
		case event.Detail == "质疑蛊惑并翻开牌面":
			message = fmt.Sprintf("%s 质疑「蛊惑」，翻出 %s", source, visible)
		case skill != "":
			message = fmt.Sprintf("%s 以%s展示 %s", source, skill, visible)
		default:
			message = fmt.Sprintf("%s 展示了 %s", source, visible)
		}
	case "damage", "loss", "heal":
		switch event.Type {
		case "damage":
			kind := "伤害"
			if event.Card == "fire" {
				kind = "火焰伤害"
			} else if event.Card == "thunder" {
				kind = "雷电伤害"
			}
			message = fmt.Sprintf("%s 受到 %d 点%s", target, event.Count, kind)
			if cardLabel != "" {
				message += "（" + cardLabel + "）"
			}
			if source != "" && event.Source != event.Target {
				message += "，来源 " + source
			}
		case "loss":
			message = fmt.Sprintf("%s 失去 %d 点体力", target, event.Count)
		case "heal":
			message = fmt.Sprintf("%s 回复 %d 点体力", target, event.Count)
		}
		if event.HP != nil {
			message += fmt.Sprintf("，当前体力 %d", *event.HP)
		}
	case "declare":
		message = fmt.Sprintf("%s 以%s声明%s", source, skill, cardLabel)
	case "", "area":
		if cardLabel == "" || event.Detail != "" {
			return
		}
		play := cardLabel
		switch {
		case len(event.Cards) == 1 && event.Cards[0].Kind == event.Card, len(event.Cards) == 0 && event.Rank > 0:
			play = shown
		case len(event.Cards) > 0:
			play += "（原牌 " + shown + "）"
		}
		actor := source
		if skill != "" {
			actor += " 以" + skill
		}
		if event.Response {
			message = fmt.Sprintf("%s 打出 %s", actor, play)
			against := event.Against
			switch against {
			case "strike", "blade":
				against = "slash"
			case "archery":
				against = "archery_attack"
			case "savage":
				against = "savage_assault"
			}
			if replyTo := label(against); replyTo != "" {
				message += "，响应" + replyTo
			}
			if target != "" && event.Source != event.Target {
				message += "（" + target + "）"
			}
			break
		}
		verb := "使用"
		if isEquipKind(event.Card) {
			verb = "装备"
		}
		targets := make([]string, 0, len(event.Targets))
		for _, seat := range event.Targets {
			if name := g.battleLogName(seat); name != "" {
				targets = append(targets, name)
			}
		}
		if len(targets) == 0 && target != "" && event.Source != event.Target {
			targets = append(targets, target)
		}
		if len(targets) > 0 {
			actor += " 对 " + strings.Join(targets, "、")
		}
		message = fmt.Sprintf("%s %s%s", actor, verb, play)
	}
	if message != "" {
		g.record(message)
	}
}
