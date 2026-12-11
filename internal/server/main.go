package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"jiangguan-duel/web"
)

var webFiles = web.Files

type server struct {
	db           *sql.DB
	dataDir      string
	secureCookie bool
	authSlots    chan struct{}
	origin       *http.CrossOriginProtection
	adminNames   map[string]bool
}

type requestError struct {
	status  int
	message string
}

func (e requestError) Error() string { return e.message }

// Main 按进程参数启动服务或执行健康检查。
func Main() {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":28647"
	}
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		_, port, err := net.SplitHostPort(addr)
		if err != nil {
			log.Fatal(err)
		}
		client := &http.Client{Timeout: 3 * time.Second}
		res, err := client.Get("http://" + net.JoinHostPort("127.0.0.1", port) + "/healthz")
		if err != nil {
			log.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			log.Fatalf("健康检查返回 %s", res.Status)
		}
		return
	}
	if err := run(addr); err != nil {
		log.Fatal(err)
	}
}

func run(addr string) error {
	origin := http.NewCrossOriginProtection()
	if trusted := strings.TrimSpace(os.Getenv("TRUSTED_ORIGIN")); trusted != "" {
		if err := origin.AddTrustedOrigin(trusted); err != nil {
			return fmt.Errorf("TRUSTED_ORIGIN 无效: %w", err)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "data"
	}
	db, err := openDatabase(ctx, dir)
	if err != nil {
		return err
	}
	defer db.Close()
	maintenanceDone := make(chan struct{})
	go func() {
		defer close(maintenanceDone)
		runMatchRetention(ctx, db)
	}()
	defer func() {
		stop()
		<-maintenanceDone
	}()
	s := &server{db: db, dataDir: dir, secureCookie: os.Getenv("COOKIE_SECURE") == "1", authSlots: make(chan struct{}, 4), origin: origin,
		adminNames: parseAdminNames(os.Getenv("ADMIN_NAMES"))}
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           s.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	shutdown := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		shutdown <- httpServer.Shutdown(shutdownCtx)
	}()
	log.Printf("江关对弈监听 %s", addr)
	if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return <-shutdown
}

func openDatabase(ctx context.Context, dir string) (*sql.DB, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path, err := filepath.Abs(filepath.Join(dir, "jiangguan.sqlite"))
	if err != nil {
		return nil, err
	}
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	params := url.Values{"_pragma": {"busy_timeout(5000)", "foreign_keys(1)", "journal_mode(WAL)"}}
	dsn := url.URL{Scheme: "file", Path: path, RawQuery: params.Encode()}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	// 同一进程内串行访问 SQLite，避免房间读写事务互相抢占写锁。
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if _, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			login_name TEXT NOT NULL UNIQUE,
			salt BLOB NOT NULL,
			password_hash BLOB NOT NULL
		);
		CREATE TABLE IF NOT EXISTS user_settings (
			user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
			ai_delay_ms INTEGER NOT NULL,
			ai_difficulty INTEGER NOT NULL DEFAULT 1 CHECK (ai_difficulty BETWEEN 1 AND 3),
			debug_enabled INTEGER NOT NULL DEFAULT 0 CHECK (debug_enabled IN (0, 1))
		);
		CREATE TABLE IF NOT EXISTS user_skins (
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			role_id TEXT NOT NULL,
			skin TEXT NOT NULL,
			PRIMARY KEY (user_id, role_id)
		);
		CREATE TABLE IF NOT EXISTS sessions (
			token_hash BLOB PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			expires_at INTEGER NOT NULL
		);
		CREATE INDEX IF NOT EXISTS sessions_expires_at ON sessions(expires_at);
		CREATE TABLE IF NOT EXISTS rooms (
			code TEXT PRIMARY KEY,
			state BLOB NOT NULL
		);
		CREATE TABLE IF NOT EXISTS admins (
			login_name TEXT PRIMARY KEY
		);
		CREATE TABLE IF NOT EXISTS disabled_heroes (
			role_id TEXT PRIMARY KEY NOT NULL
		);
		CREATE TABLE IF NOT EXISTS match_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			room_code TEXT NOT NULL,
			mode TEXT NOT NULL,
			players TEXT NOT NULL,
			started_at INTEGER NOT NULL,
			ended_at INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL,
			result TEXT NOT NULL DEFAULT '',
			partial INTEGER NOT NULL DEFAULT 0,
			step_count INTEGER NOT NULL DEFAULT 0
		);
		CREATE INDEX IF NOT EXISTS match_records_ended ON match_records(ended_at) WHERE ended_at > 0;
		CREATE TABLE IF NOT EXISTS match_steps (
			match_id INTEGER NOT NULL REFERENCES match_records(id) ON DELETE CASCADE,
			revision INTEGER NOT NULL,
			payload BLOB NOT NULL,
			PRIMARY KEY (match_id, revision)
		) WITHOUT ROWID;
		CREATE TABLE IF NOT EXISTS match_retention (
			month TEXT PRIMARY KEY
		);
		CREATE TABLE IF NOT EXISTS ai_learning (
			subject TEXT NOT NULL,
			choice TEXT NOT NULL,
			samples INTEGER NOT NULL DEFAULT 0,
			chosen INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL,
			PRIMARY KEY (subject, choice)
		);
		CREATE TABLE IF NOT EXISTS ai_learning_matches (
			match_id INTEGER PRIMARY KEY,
			learned_at INTEGER NOT NULL
		);
	`); err != nil {
		db.Close()
		return nil, fmt.Errorf("初始化 SQLite: %w", err)
	}
	if err := upgradeRoomSeats(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("迁移房间席位: %w", err)
	}
	if err := upgradeUserSettings(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("迁移用户设置: %w", err)
	}
	if err := upgradeRoomRoster(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("迁移房间武将名册: %w", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT OR IGNORE INTO admins(login_name) VALUES ('ryan')`); err != nil {
		db.Close()
		return nil, fmt.Errorf("初始化管理员: %w", err)
	}
	return db, nil
}

func upgradeUserSettings(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var hasDifficulty, hasDebug bool
	if err := tx.QueryRowContext(ctx, `SELECT
		EXISTS (SELECT 1 FROM pragma_table_info('user_settings') WHERE name = 'ai_difficulty'),
		EXISTS (SELECT 1 FROM pragma_table_info('user_settings') WHERE name = 'debug_enabled')`).Scan(&hasDifficulty, &hasDebug); err != nil {
		return err
	}
	if !hasDifficulty {
		if _, err := tx.ExecContext(ctx, `ALTER TABLE user_settings ADD COLUMN
			ai_difficulty INTEGER NOT NULL DEFAULT 1 CHECK (ai_difficulty BETWEEN 1 AND 3)`); err != nil {
			return err
		}
	}
	if !hasDebug {
		if _, err := tx.ExecContext(ctx, `ALTER TABLE user_settings ADD COLUMN
			debug_enabled INTEGER NOT NULL DEFAULT 0 CHECK (debug_enabled IN (0, 1))`); err != nil {
			return err
		}
		// 迁移前已打开调试的房间沿用原开关，只有仍在房内的房主继承为账号设置。
		if _, err := tx.ExecContext(ctx, `WITH memberships AS (
			SELECT s.user_id, CASE WHEN json_valid(CAST(r.state AS TEXT)) THEN CAST(r.state AS TEXT) ELSE '{}' END AS state
			FROM room_seats s JOIN rooms r ON r.code = s.room_code
		)
		INSERT INTO user_settings(user_id, ai_delay_ms, debug_enabled)
		SELECT user_id, ?, 1 FROM memberships
		WHERE json_extract(state, '$.DebugEnabled') = 1 AND COALESCE(json_extract(state, '$.Closed'), 0) = 0
			AND user_id = COALESCE(NULLIF(json_extract(state, '$.OwnerID'), 0), json_extract(state, '$.Players[0].ID'))
		ON CONFLICT(user_id) DO UPDATE SET debug_enabled = 1`, defaultAIDelayMS); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func upgradeRoomSeats(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	if version >= 2 {
		return nil
	}
	var legacy bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name = 'room_seats'
	)`).Scan(&legacy); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `CREATE TABLE room_seats_next (
		user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		room_code TEXT NOT NULL REFERENCES rooms(code) ON DELETE CASCADE,
		seat INTEGER NOT NULL CHECK (seat BETWEEN 0 AND 7),
		UNIQUE(room_code, seat)
	)`); err != nil {
		return err
	}
	// 保留原房间成员与座次，整个升级在同一事务内完成。
	if legacy {
		if _, err := tx.ExecContext(ctx, `INSERT INTO room_seats_next(user_id, room_code, seat)
			SELECT user_id, room_code, seat FROM room_seats;
			DROP TABLE room_seats;`); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `ALTER TABLE room_seats_next RENAME TO room_seats;
		PRAGMA user_version = 2;`); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, webFiles, "index.html")
	})
	mux.Handle("GET /assets/", http.FileServerFS(webFiles))
	mux.HandleFunc("GET /healthz", serve(func(w http.ResponseWriter, r *http.Request) error {
		if err := s.db.PingContext(r.Context()); err != nil {
			return requestError{http.StatusServiceUnavailable, "数据库暂不可用"}
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return nil
	}))
	mux.HandleFunc("GET /api/session", serve(s.session))
	mux.HandleFunc("POST /api/register", serve(s.signIn(true)))
	mux.HandleFunc("POST /api/login", serve(s.signIn(false)))
	mux.HandleFunc("POST /api/logout", serve(s.signOut))
	mux.HandleFunc("POST /api/settings", serve(s.requireUser(s.saveSettings)))
	mux.HandleFunc("POST /api/skin", serve(s.requireUser(s.saveSkin)))
	mux.HandleFunc("GET /api/room", serve(s.requireUser(s.currentRoom)))
	mux.HandleFunc("GET /api/room/debug/heroes", serve(s.requireUser(s.debugHeroes)))
	mux.HandleFunc("POST /api/room", serve(s.requireUser(s.createRoom)))
	mux.HandleFunc("POST /api/room/join", serve(s.requireUser(s.joinRoom)))
	mux.HandleFunc("POST /api/room/action", serve(s.requireUser(s.roomAction)))
	mux.HandleFunc("GET /api/admin/heroes", serve(s.requireAdmin(s.adminHeroes)))
	mux.HandleFunc("POST /api/admin/heroes", serve(s.requireAdmin(s.adminSetHeroes)))
	mux.HandleFunc("POST /api/admin/heroes/{id}", serve(s.requireAdmin(s.adminSetHeroes)))
	mux.HandleFunc("GET /api/admin/users", serve(s.requireAdmin(s.adminUsers)))
	mux.HandleFunc("DELETE /api/admin/users/{id}", serve(s.requireAdmin(s.adminDeleteUser)))
	mux.HandleFunc("POST /api/admin/users/{id}/password", serve(s.requireAdmin(s.adminResetPassword)))
	mux.HandleFunc("GET /api/admin/matches", serve(s.requireAdmin(s.adminMatches)))
	mux.HandleFunc("GET /api/admin/matches/{id}", serve(s.requireAdmin(s.adminMatchDetails)))
	mux.HandleFunc("GET /api/admin/matches/{id}/export", serve(s.requireAdmin(s.adminExportMatch)))
	mux.HandleFunc("POST /api/admin/matches/delete", serve(s.requireAdmin(s.adminDeleteMatches)))
	origin := s.origin
	if origin == nil {
		origin = http.NewCrossOriginProtection()
	}
	protected := origin.Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'none'; object-src 'none'; frame-ancestors 'none'; form-action 'self'")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
			if r.Method == http.MethodPost {
				mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
				if mediaType != "application/json" {
					writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "请求必须使用 JSON"})
					return
				}
			}
		}
		protected.ServeHTTP(w, r)
	})
}

func serve(handler func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := handler(w, r); err != nil {
			var public requestError
			if !errors.As(err, &public) {
				if !errors.Is(err, context.Canceled) {
					log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
				}
				public = requestError{http.StatusInternalServerError, "服务器暂不可用，请重试"}
			}
			writeJSON(w, public.status, map[string]string{"error": public.message})
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("发送响应失败: %v", err)
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, dest any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		return requestError{http.StatusBadRequest, "请求内容有误"}
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return requestError{http.StatusBadRequest, "请求内容有误"}
	}
	return nil
}
