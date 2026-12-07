package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

const (
	sessionCookie    = "jiangguan_session"
	sessionDuration  = 7 * 24 * time.Hour
	defaultAIDelayMS = 2600
	minAIDelayMS     = 1200
	maxAIDelayMS     = 4000
	aiDelayStepMS    = 200
	aiStandard       = 1
	aiExpert         = 2
	aiHell           = 3
)

var validName = regexp.MustCompile(`^[\p{L}\p{N}_-]{2,20}$`)

type user struct {
	ID           int64  `json:"-"`
	Name         string `json:"name"`
	AIDelayMS    int    `json:"aiDelayMs"`
	AIDifficulty int    `json:"aiDifficulty"`
	DebugEnabled bool   `json:"debugEnabled"`
	IsAdmin      bool   `json:"isAdmin,omitempty"`
}

func (s *server) signIn(register bool) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		var input struct {
			Name     string `json:"name"`
			Password string `json:"password"`
		}
		if err := readJSON(w, r, &input); err != nil {
			return err
		}
		name := strings.TrimSpace(input.Name)
		passwordLength := utf8.RuneCountInString(input.Password)
		if !validName.MatchString(name) || passwordLength < 8 || passwordLength > 64 {
			return requestError{http.StatusBadRequest, "用户名需为 2–20 个汉字、字母、数字、下划线或短横线，密码需为 8–64 个字符"}
		}
		select {
		case s.authSlots <- struct{}{}:
			defer func() { <-s.authSlots }()
		default:
			return requestError{http.StatusTooManyRequests, "登录请求较多，请稍后重试"}
		}
		ctx := r.Context()
		loginName := strings.ToLower(name)
		account := user{Name: name, AIDelayMS: defaultAIDelayMS, AIDifficulty: aiStandard}
		salt := make([]byte, 16)
		var expected []byte
		if register {
			rand.Read(salt)
		} else {
			err := s.db.QueryRowContext(ctx, `SELECT u.id, u.name, u.salt, u.password_hash,
				COALESCE(p.ai_delay_ms, ?), COALESCE(p.ai_difficulty, ?), COALESCE(p.debug_enabled, 0)
				FROM users u LEFT JOIN user_settings p ON p.user_id = u.id WHERE u.login_name = ?`, defaultAIDelayMS, aiStandard, loginName).
				Scan(&account.ID, &account.Name, &salt, &expected, &account.AIDelayMS, &account.AIDifficulty, &account.DebugEnabled)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		digest, err := pbkdf2.Key(sha256.New, input.Password, salt, 600_000, 32)
		if err != nil {
			return err
		}
		if !register && (account.ID == 0 || subtle.ConstantTimeCompare(digest, expected) != 1) {
			return requestError{http.StatusUnauthorized, "用户名或密码有误"}
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if register {
			err := tx.QueryRowContext(ctx, `INSERT INTO users(name, login_name, salt, password_hash) VALUES (?, ?, ?, ?)
				ON CONFLICT(login_name) DO NOTHING RETURNING id`, name, loginName, salt, digest).Scan(&account.ID)
			if errors.Is(err, sql.ErrNoRows) {
				return requestError{http.StatusConflict, "这个用户名已被使用"}
			}
			if err != nil {
				return err
			}
		}
		now := time.Now()
		if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, now.Unix()); err != nil {
			return err
		}
		if cookie, err := r.Cookie(sessionCookie); err == nil {
			oldToken := sha256.Sum256([]byte(cookie.Value))
			if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, oldToken[:]); err != nil {
				return err
			}
		}
		token := rand.Text()
		tokenHash := sha256.Sum256([]byte(token))
		expires := now.Add(sessionDuration)
		if _, err := tx.ExecContext(ctx, `INSERT INTO sessions(token_hash, user_id, expires_at) VALUES (?, ?, ?)`, tokenHash[:], account.ID, expires.Unix()); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		http.SetCookie(w, &http.Cookie{
			Name: sessionCookie, Value: token, Expires: expires, MaxAge: int(sessionDuration / time.Second), Path: "/",
			HttpOnly: true, Secure: s.secureCookie || r.TLS != nil, SameSite: http.SameSiteLaxMode,
		})
		status := http.StatusOK
		if register {
			status = http.StatusCreated
		}
		account.IsAdmin = s.isAdmin(ctx, account)
		writeJSON(w, status, map[string]user{"user": account})
		return nil
	}
}

func (s *server) signOut(w http.ResponseWriter, r *http.Request) error {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		hash := sha256.Sum256([]byte(cookie.Value))
		if _, err := s.db.ExecContext(r.Context(), `DELETE FROM sessions WHERE token_hash = ?`, hash[:]); err != nil {
			return err
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, MaxAge: -1, Path: "/", HttpOnly: true,
		Secure: s.secureCookie || r.TLS != nil, SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *server) signedInUser(r *http.Request) (*user, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil, nil
	}
	hash := sha256.Sum256([]byte(cookie.Value))
	var result user
	err = s.db.QueryRowContext(r.Context(), `SELECT u.id, u.name, COALESCE(p.ai_delay_ms, ?), COALESCE(p.ai_difficulty, ?), COALESCE(p.debug_enabled, 0)
		FROM sessions s
		JOIN users u ON u.id = s.user_id LEFT JOIN user_settings p ON p.user_id = u.id
		WHERE s.token_hash = ? AND s.expires_at > ?`, defaultAIDelayMS, aiStandard, hash[:], time.Now().Unix()).
		Scan(&result.ID, &result.Name, &result.AIDelayMS, &result.AIDifficulty, &result.DebugEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	result.IsAdmin = s.isAdmin(r.Context(), result)
	return &result, nil
}

func (s *server) saveSettings(w http.ResponseWriter, r *http.Request, account user) error {
	var input struct {
		AIDelayMS    *int  `json:"aiDelayMs"`
		AIDifficulty *int  `json:"aiDifficulty"`
		DebugEnabled *bool `json:"debugEnabled"`
	}
	if err := readJSON(w, r, &input); err != nil {
		return err
	}
	if input.AIDelayMS == nil && input.AIDifficulty == nil && input.DebugEnabled == nil {
		return requestError{http.StatusBadRequest, "请选择要保存的设置"}
	}
	if input.AIDelayMS != nil {
		delay := *input.AIDelayMS
		if delay < minAIDelayMS || delay > maxAIDelayMS || (delay-minAIDelayMS)%aiDelayStepMS != 0 {
			return requestError{http.StatusBadRequest, "电脑行动间隔须为 1.2 至 4.0 秒，每档 0.2 秒"}
		}
	}
	if input.AIDifficulty != nil && (*input.AIDifficulty < aiStandard || *input.AIDifficulty > aiHell) {
		return requestError{http.StatusBadRequest, "AI 难度须为 1、2 或 3"}
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `INSERT INTO user_settings(user_id, ai_delay_ms, ai_difficulty, debug_enabled)
		VALUES (?, COALESCE(?, ?), COALESCE(?, ?), COALESCE(?, 0))
		ON CONFLICT(user_id) DO UPDATE SET ai_delay_ms = COALESCE(?, user_settings.ai_delay_ms),
			ai_difficulty = COALESCE(?, user_settings.ai_difficulty),
			debug_enabled = COALESCE(?, user_settings.debug_enabled)
		RETURNING ai_delay_ms, ai_difficulty, debug_enabled`, account.ID, input.AIDelayMS, defaultAIDelayMS,
		input.AIDifficulty, aiStandard, input.DebugEnabled, input.AIDelayMS, input.AIDifficulty, input.DebugEnabled).
		Scan(&account.AIDelayMS, &account.AIDifficulty, &account.DebugEnabled)
	if err != nil {
		return err
	}
	var view *roomView
	if input.DebugEnabled != nil || input.AIDelayMS != nil {
		game, seat, err := findMembership(ctx, tx, account)
		if err != nil {
			return err
		}
		if game != nil {
			if !game.Closed && game.ownerID() == account.ID && input.DebugEnabled != nil && game.DebugEnabled != account.DebugEnabled {
				action := move{Action: "debug-disable", Code: game.Code, Revision: game.Revision}
				if account.DebugEnabled {
					action.Action = "debug-enable"
				}
				game.matchTrace = new([]matchEvent)
				if err := game.applyDebug(seat, action, time.Now(), account.AIDifficulty); err != nil {
					return err
				}
				if err := game.save(ctx, tx, matchCommand{Action: action.Action, Seat: seat, Input: &action}); err != nil {
					return err
				}
			} else if !game.Closed && game.ownerID() == account.ID && input.AIDelayMS != nil && game.actionDelayMS() != account.AIDelayMS {
				now := time.Now().UnixMilli()
				oldDelay, newDelay := int64(game.actionDelayMS()), int64(account.AIDelayMS)
				if left := game.AINextAt - now; left > 0 {
					game.AINextAt = now + left*newDelay/oldDelay
				}
				// 倒计时只调整前置的展示时间，出牌限时仍按技能结算。
				if seconds := game.feibianPlaySeconds(); game.FeibianDeadlineAt > 0 && seconds > 0 {
					start := game.FeibianDeadlineAt - int64(seconds*1000)
					if start > now {
						game.FeibianDeadlineAt += (start - now) * (newDelay - oldDelay) / oldDelay
					}
				}
				game.ActionDelayMS = account.AIDelayMS
				state, err := json.Marshal(game)
				if err != nil {
					return err
				}
				if _, err := tx.ExecContext(ctx, `UPDATE rooms SET state = ? WHERE code = ?`, state, game.Code); err != nil {
					return err
				}
			}
			view = game.view(seat)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, struct {
		User user      `json:"user"`
		Room *roomView `json:"room,omitempty"`
	}{User: account, Room: view})
	return nil
}

func (s *server) saveSkin(w http.ResponseWriter, r *http.Request, account user) error {
	var input struct {
		Role string `json:"role"`
		Skin string `json:"skin"`
	}
	if err := readJSON(w, r, &input); err != nil {
		return err
	}
	if roleByID(input.Role) == nil {
		return requestError{http.StatusBadRequest, "未知的武将"}
	}
	if input.Skin != "" && !hasSkin(input.Role, input.Skin) {
		return requestError{http.StatusBadRequest, "这款皮肤尚未收录"}
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if input.Skin == "" {
		_, err = tx.ExecContext(ctx, `DELETE FROM user_skins WHERE user_id = ? AND role_id = ?`, account.ID, input.Role)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO user_skins(user_id, role_id, skin) VALUES (?, ?, ?)
			ON CONFLICT(user_id, role_id) DO UPDATE SET skin = excluded.skin`, account.ID, input.Role, input.Skin)
	}
	if err != nil {
		return err
	}
	game, seat, err := findMembership(ctx, tx, account)
	if err != nil {
		return err
	}
	var response roomResponse
	if game != nil {
		response.Room = game.view(seat)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, response)
	return nil
}

func (s *server) session(w http.ResponseWriter, r *http.Request) error {
	account, err := s.signedInUser(r)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, struct {
		User  *user      `json:"user"`
		Roles []roleInfo `json:"roles"`
		Cards []cardInfo `json:"cards"`
	}{User: account, Roles: draftRoleCatalog(), Cards: cards})
	return nil
}

func (s *server) requireUser(handler func(http.ResponseWriter, *http.Request, user) error) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		account, err := s.signedInUser(r)
		if err != nil {
			return err
		}
		if account == nil {
			return requestError{http.StatusUnauthorized, "请先登录"}
		}
		return handler(w, r, *account)
	}
}
