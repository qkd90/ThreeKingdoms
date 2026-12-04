package main

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type adminUserView struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	RoomCode string `json:"roomCode,omitempty"`
	Sessions int    `json:"sessions"`
	IsSelf   bool   `json:"isSelf,omitempty"`
}

// parseAdminNames 读取 ADMIN_NAMES 环境变量，逗号分隔，匹配时忽略大小写。
func parseAdminNames(raw string) map[string]bool {
	names := make(map[string]bool)
	for _, part := range strings.Split(raw, ",") {
		if name := strings.ToLower(strings.TrimSpace(part)); name != "" {
			names[name] = true
		}
	}
	return names
}

func (s *server) isAdmin(ctx context.Context, account user) bool {
	name := strings.ToLower(account.Name)
	if s.adminNames[name] {
		return true
	}
	var found int
	return s.db.QueryRowContext(ctx, `SELECT 1 FROM admins WHERE login_name = ?`, name).Scan(&found) == nil
}

func (s *server) requireAdmin(handler func(http.ResponseWriter, *http.Request, user) error) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		account, err := s.signedInUser(r)
		if err != nil {
			return err
		}
		if account == nil {
			return requestError{http.StatusUnauthorized, "请先登录"}
		}
		if !s.isAdmin(r.Context(), *account) {
			return requestError{http.StatusForbidden, "没有后台管理权限"}
		}
		return handler(w, r, *account)
	}
}

func adminTargetID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, requestError{http.StatusBadRequest, "用户编号无效"}
	}
	return id, nil
}

func (s *server) adminUsers(w http.ResponseWriter, r *http.Request, account user) error {
	rows, err := s.db.QueryContext(r.Context(), `SELECT u.id, u.name,
		COALESCE((SELECT room_code FROM room_seats WHERE user_id = u.id), ''),
		(SELECT COUNT(*) FROM sessions WHERE user_id = u.id AND expires_at > ?)
		FROM users u ORDER BY u.id`, time.Now().Unix())
	if err != nil {
		return err
	}
	defer rows.Close()
	list := make([]adminUserView, 0)
	for rows.Next() {
		var view adminUserView
		if err := rows.Scan(&view.ID, &view.Name, &view.RoomCode, &view.Sessions); err != nil {
			return err
		}
		view.IsSelf = view.ID == account.ID
		list = append(list, view)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string][]adminUserView{"users": list})
	return nil
}

// adminDeleteUser 删除用户及其数据：所在房间连同其他玩家的席位一起删除，会话与设置随外键级联清除。
func (s *server) adminDeleteUser(w http.ResponseWriter, r *http.Request, account user) error {
	id, err := adminTargetID(r)
	if err != nil {
		return err
	}
	if id == account.ID {
		return requestError{http.StatusConflict, "不能删除当前登录的账号"}
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var name string
	if err := tx.QueryRowContext(ctx, `SELECT name FROM users WHERE id = ?`, id).Scan(&name); errors.Is(err, sql.ErrNoRows) {
		return requestError{http.StatusNotFound, "用户不存在"}
	} else if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM rooms WHERE code IN (SELECT room_code FROM room_seats WHERE user_id = ?)`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// adminResetPassword 为用户设置新密码，并清除其全部会话使其重新登录。
func (s *server) adminResetPassword(w http.ResponseWriter, r *http.Request, account user) error {
	id, err := adminTargetID(r)
	if err != nil {
		return err
	}
	var input struct {
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &input); err != nil {
		return err
	}
	if length := utf8.RuneCountInString(input.Password); length < 8 || length > 64 {
		return requestError{http.StatusBadRequest, "密码需为 8–64 个字符"}
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	digest, err := pbkdf2.Key(sha256.New, input.Password, salt, 600_000, 32)
	if err != nil {
		return err
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE users SET salt = ?, password_hash = ? WHERE id = ?`, salt, digest, id)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated == 0 {
		return requestError{http.StatusNotFound, "用户不存在"}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, id); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}
