package server

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
)

// executeRoomAction 是房间动作用例的唯一事务入口，HTTP 层只负责解码和响应。
func (s *server) executeRoomAction(ctx context.Context, account user, action move, response *roomResponse) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	game, seat, err := findMembership(ctx, tx, account)
	if err != nil {
		return err
	}
	aiStep := action.Action == "advance-ai"
	stepSeat := -1
	forcedResponse := false
	if aiStep {
		var current *roomView
		if game != nil && game.Code == action.Code && game.Revision == action.Revision {
			forcedResponse = game.canAutoPassResponse()
			if forcedResponse {
				stepSeat = game.PendingTarget
			} else if game.AINextAt <= time.Now().UnixMilli() {
				stepSeat = game.timedAISeat()
			}
		}
		// 两名玩家可能同时请求推进行动。只结算一次，其他请求同步最新牌局。
		if stepSeat < 0 {
			if game != nil {
				current = game.view(seat)
			}
			*response = roomResponse{Room: current}
			return nil
		}
	} else if game == nil || game.Code != action.Code {
		return requestError{http.StatusNotFound, "你已不在这个房间"}
	} else if game.Revision != action.Revision {
		return requestError{http.StatusConflict, "牌局已更新，请在同步后重试"}
	}
	game.matchTrace = new([]matchEvent)
	command := matchCommand{Action: action.Action, Seat: seat, Input: &action, Context: game.PendingKind}
	if game.Prompt != nil {
		command.Context = game.Prompt.Key
	}
	if aiStep {
		command.Seat = stepSeat
		if forcedResponse {
			command.Action = "auto-response"
		}
	}
	if action.Action == "end-game" {
		if (game.ThreeVThree != nil || game.Hulao != nil || game.KingdomWar != nil) && account.ID != game.ownerID() {
			return requestError{http.StatusConflict, "只有房主可以解散房间"}
		}
		if err := game.archiveDisband(ctx, tx, command, "房间已解散"); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM rooms WHERE code = ?`, game.Code); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		*response = roomResponse{MatchID: game.MatchID}
		return nil
	}
	if action.Action == "leave" {
		if game.Phase == playing {
			return requestError{http.StatusConflict, "进行中的对战可以稍后重连，也可以认输后离开"}
		}
		if game.Solo || game.Closed || (account.ID == game.ownerID() && game.Phase != finished) {
			if game.Phase == choosing {
				if err := game.archiveDisband(ctx, tx, command, "选将时离开房间"); err != nil {
					return err
				}
				response.MatchID = game.MatchID
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM rooms WHERE code = ?`, game.Code); err != nil {
				return err
			}
		} else {
			if game.Phase == choosing {
				response.MatchID = game.MatchID
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM room_seats WHERE user_id = ?`, account.ID); err != nil {
				return err
			}
			if game.Phase == waiting || game.Phase == choosing {
				game.Players[seat] = player{}
				if swap := game.SeatSwap; swap != nil && (swap.From == seat || swap.To == seat) {
					game.SeatSwap = nil
				}
				if game.Phase == choosing {
					game.returnToLobby(account.Name + " 已离席，等待补齐席位")
					if err := storeRoomSeats(ctx, tx, game); err != nil {
						return err
					}
				} else {
					game.record(account.Name + " 已离席")
				}
			} else {
				game.Closed = true
				game.record(game.battleLogName(seat) + " 已返回大厅")
			}
			if err := game.save(ctx, tx, command); err != nil {
				return err
			}
		}
	} else {
		debugAction := strings.HasPrefix(action.Action, "debug-")
		if (game.Phase != playing && !debugAction) || action.Action == "debug-change-hero" {
			game.DisabledHeroes, err = loadDisabledHeroes(ctx, tx)
			if err != nil {
				return err
			}
		}
		difficulty := aiStandard
		if aiStep && !forcedResponse || action.Action == "debug-step-response" {
			if err := tx.QueryRowContext(ctx, `SELECT COALESCE(
				(SELECT ai_difficulty FROM user_settings WHERE user_id = ?), ?)`,
				game.ownerID(), aiStandard).Scan(&difficulty); err != nil {
				return err
			}
			command.AIDifficulty = difficulty
		}
		if debugAction {
			if err := game.applyDebug(seat, action, time.Now(), difficulty); err != nil {
				return err
			}
			if action.Action == "debug-enable" || action.Action == "debug-disable" {
				if err := saveDebugPreference(ctx, tx, account.ID, game.DebugEnabled); err != nil {
					return err
				}
			}
			if action.Action == "debug-change-hero" {
				if err := loadSeatSkins(ctx, tx, game); err != nil {
					return err
				}
			}
		} else if aiStep && !forcedResponse {
			if err := loadAIKnowledge(ctx, tx, game); err != nil {
				return err
			}
			if err := game.stepAI(stepSeat, difficulty); err != nil {
				return err
			}
		} else if !aiStep {
			if game.DebugPausedAt != 0 {
				if !game.canPlayWhilePaused(seat) {
					return requestError{http.StatusConflict, "对局已暂停，请等待房主继续"}
				}
				switch action.Action {
				case "play", "recast", "skill", "draw", "end", "accept", "grace", "question":
				default:
					return requestError{http.StatusConflict, "暂停期间仅可操作自己的回合或响应"}
				}
			}
			if err := game.apply(seat, action); err != nil {
				return err
			}
			// 开局分座、换队或再战会改写席位下标：按账号重新定位本席，并同步座次表。
			if seat = game.seatOf(account.ID); seat < 0 {
				return errors.New("分座后找不到玩家席位")
			}
			if game.Phase == waiting || seatingAction(action.Action) {
				if err := storeRoomSeats(ctx, tx, game); err != nil {
					return err
				}
			}
			if err := game.chooseAI(); err != nil {
				return err
			}
		}
		if !debugAction {
			if err := game.passUnavailableResponses(); err != nil {
				return err
			}
		}
		if err := game.save(ctx, tx, command); err != nil {
			return err
		}
		response.Room = game.view(seat)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}
