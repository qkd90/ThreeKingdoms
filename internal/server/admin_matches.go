package server

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const matchPageSize = 30
const matchColumns = `id, room_code, mode, players, started_at, ended_at, status, result, partial, step_count`

type matchSummary struct {
	ID        int64    `json:"id"`
	RoomCode  string   `json:"roomCode"`
	Mode      string   `json:"mode"`
	Players   []string `json:"players"`
	StartedAt int64    `json:"startedAt"`
	EndedAt   int64    `json:"endedAt"`
	Status    string   `json:"status"`
	Result    string   `json:"result"`
	Partial   bool     `json:"partial,omitempty"`
	StepCount int      `json:"stepCount"`
}

func (m *matchSummary) scan(row interface{ Scan(...any) error }) error {
	var players string
	if err := row.Scan(&m.ID, &m.RoomCode, &m.Mode, &players, &m.StartedAt, &m.EndedAt,
		&m.Status, &m.Result, &m.Partial, &m.StepCount); err != nil {
		return err
	}
	return json.Unmarshal([]byte(players), &m.Players)
}

func matchNumber(value string) (int64, error) {
	if value == "" {
		return 0, nil
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		return 0, requestError{http.StatusBadRequest, "请输入有效的对局 ID 或分页位置"}
	}
	return id, nil
}

func (s *server) adminMatches(w http.ResponseWriter, r *http.Request, _ user) error {
	id, err := matchNumber(r.URL.Query().Get("id"))
	if err != nil {
		return err
	}
	before, err := matchNumber(r.URL.Query().Get("before"))
	if err != nil {
		return err
	}
	rows, err := s.db.QueryContext(r.Context(), `SELECT `+matchColumns+` FROM match_records
		WHERE ended_at > 0 AND (? = 0 OR id = ?) AND (? = 0 OR id < ?)
		ORDER BY id DESC LIMIT ?`, id, id, before, before, matchPageSize+1)
	if err != nil {
		return err
	}
	defer rows.Close()
	response := struct {
		Matches    []matchSummary `json:"matches"`
		NextBefore int64          `json:"nextBefore,omitempty"`
	}{Matches: make([]matchSummary, 0, matchPageSize)}
	for rows.Next() {
		if len(response.Matches) == matchPageSize {
			response.NextBefore = response.Matches[matchPageSize-1].ID
			break
		}
		var match matchSummary
		if err := match.scan(rows); err != nil {
			return err
		}
		response.Matches = append(response.Matches, match)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, response)
	return nil
}

func finishedMatch(ctx context.Context, tx *sql.Tx, value string) (matchSummary, error) {
	var match matchSummary
	id, err := matchNumber(value)
	if err != nil {
		return match, err
	}
	err = match.scan(tx.QueryRowContext(ctx, `SELECT `+matchColumns+` FROM match_records WHERE id = ? AND ended_at > 0`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return match, requestError{http.StatusNotFound, "没有找到已结束的对局记录"}
	}
	return match, err
}

func (s *server) adminMatchDetails(w http.ResponseWriter, r *http.Request, _ user) error {
	ctx := r.Context()
	after, err := matchNumber(r.URL.Query().Get("after"))
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	match, err := finishedMatch(ctx, tx, r.PathValue("id"))
	if err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT payload FROM match_steps WHERE match_id = ? AND revision > ?
		ORDER BY revision LIMIT ?`, match.ID, after, matchPageSize+1)
	if err != nil {
		return err
	}
	defer rows.Close()
	response := struct {
		Match     matchSummary `json:"match"`
		Steps     []matchStep  `json:"steps"`
		NextAfter int          `json:"nextAfter,omitempty"`
	}{Match: match, Steps: make([]matchStep, 0, matchPageSize)}
	for rows.Next() {
		if len(response.Steps) == matchPageSize {
			response.NextAfter = response.Steps[matchPageSize-1].Revision
			break
		}
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return err
		}
		reader, err := gzip.NewReader(bytes.NewReader(payload))
		if err != nil {
			return err
		}
		var step matchStep
		err = json.NewDecoder(reader).Decode(&step)
		reader.Close()
		if err != nil {
			return err
		}
		step.State = nil
		response.Steps = append(response.Steps, step)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, response)
	return nil
}

func (s *server) adminExportMatch(w http.ResponseWriter, r *http.Request, _ user) error {
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	match, err := finishedMatch(ctx, tx, r.PathValue("id"))
	if err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT payload FROM match_steps WHERE match_id = ? ORDER BY revision`, match.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	metadata, err := json.Marshal(match)
	if err != nil {
		return err
	}
	// 先生成下载文件并释放 SQLite 连接，下载较慢时也能继续对局。
	file, err := os.CreateTemp(s.dataDir, ".jiangguan-match-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if _, err := fmt.Fprintf(file, `{"formatVersion":1,"match":%s,"steps":[`, metadata); err != nil {
		return err
	}
	separator := ""
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return err
		}
		reader, err := gzip.NewReader(bytes.NewReader(payload))
		if err != nil {
			return err
		}
		if _, err := io.WriteString(file, separator); err != nil {
			reader.Close()
			return err
		}
		_, err = io.Copy(file, reader)
		reader.Close()
		if err != nil {
			return err
		}
		separator = ","
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if _, err := io.WriteString(file, "]}\n"); err != nil {
		return err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="jiangguan-match-%d.json"`, match.ID))
	http.ServeContent(w, r, file.Name(), time.Time{}, file)
	return nil
}

func (s *server) adminDeleteMatches(w http.ResponseWriter, r *http.Request, _ user) error {
	var input struct {
		IDs []int64 `json:"ids"`
	}
	if err := readJSON(w, r, &input); err != nil {
		return err
	}
	if len(input.IDs) == 0 || len(input.IDs) > 100 {
		return requestError{http.StatusBadRequest, "请选择 1 至 100 局对局记录"}
	}
	args := make([]any, len(input.IDs))
	for i, id := range input.IDs {
		if id <= 0 {
			return requestError{http.StatusBadRequest, "对局 ID 无效"}
		}
		args[i] = id
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(args)), ",")
	result, err := s.db.ExecContext(r.Context(), `DELETE FROM match_records WHERE ended_at > 0 AND id IN (`+placeholders+`)`, args...)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]int64{"deleted": count})
	return nil
}
