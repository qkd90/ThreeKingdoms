package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

const (
	sessionCookie   = "jiangguan_session"
	sessionDuration = 7 * 24 * time.Hour
)

var validName = regexp.MustCompile(`^[\p{L}\p{N}_-]{2,20}$`)

type user struct {
	ID   int64  `json:"-"`
	Name string `json:"name"`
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
		account := user{Name: name}
		salt := make([]byte, 16)
		var expected []byte
		if register {
			rand.Read(salt)
		} else {
			err := s.db.QueryRowContext(ctx, `SELECT id, name, salt, password_hash FROM users WHERE login_name = ?`, loginName).
				Scan(&account.ID, &account.Name, &salt, &expected)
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
	err = s.db.QueryRowContext(r.Context(), `SELECT u.id, u.name FROM sessions s
		JOIN users u ON u.id = s.user_id WHERE s.token_hash = ? AND s.expires_at > ?`, hash[:], time.Now().Unix()).
		Scan(&result.ID, &result.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &result, nil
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
	}{User: account, Roles: roles, Cards: cards})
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
