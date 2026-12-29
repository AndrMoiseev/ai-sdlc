// Package processlog stores ordered facts shared by SDD commands and hooks.
// There is deliberately no mutable table of sessions or current state.
package processlog

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const schema = `CREATE TABLE IF NOT EXISTS events (
 id INTEGER PRIMARY KEY, action_id TEXT NOT NULL, occurred_at TEXT NOT NULL, recorded_at TEXT NOT NULL,
 project TEXT NOT NULL, "change" TEXT NOT NULL, skill TEXT NOT NULL, process_session_id TEXT NOT NULL,
 stage TEXT NOT NULL, role TEXT NOT NULL, worker_id TEXT, assignment_id TEXT,
 session_id TEXT, thread_id TEXT, turn_id TEXT, tool_use_id TEXT,
 source TEXT NOT NULL, type TEXT NOT NULL, data TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS history ON events(project, "change", skill, id);
CREATE INDEX IF NOT EXISTS sessions ON events(process_session_id, type);
CREATE INDEX IF NOT EXISTS callers ON events(session_id, type);
CREATE INDEX IF NOT EXISTS authors ON events(json_extract(data,'$.author'), id) WHERE type='session_started';`

// Open returns nil without creating anything when there is no local history.
// Writers take the lock before reading the facts that decide the next IDs.
func Open(create, write bool) (*sql.DB, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".sdd", "events.db")
	if create {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, err
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			if err = f.Close(); err != nil {
				return nil, err
			}
		} else if !os.IsExist(err) {
			return nil, err
		}
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("expected regular file: %s", path)
	}
	dsn := url.URL{Scheme: "file", Path: path}
	opts := "mode=ro"
	if write {
		opts = "mode=rw&_txlock=immediate"
	}
	db, err := sql.Open("sqlite", dsn.String()+"?"+opts+"&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if create {
		if _, err = db.Exec(schema); err != nil {
			db.Close()
			return nil, err
		}
	}
	return db, nil
}

type Key struct {
	Project string `json:"project"`
	Change  string `json:"change"`
	Skill   string `json:"skill"`
}

type Context struct {
	Key
	ProcessSessionID string `json:"process_session_id"`
	Stage            string `json:"stage"`
	Role             string `json:"role"`
	WorkerID         string `json:"worker_id,omitempty"`
	AssignmentID     string `json:"assignment_id,omitempty"`
	SessionID        string `json:"session_id,omitempty"`
	ThreadID         string `json:"thread_id,omitempty"`
	TurnID           string `json:"turn_id,omitempty"`
	ToolUseID        string `json:"tool_use_id,omitempty"`
}

type Event struct {
	ID         int64  `json:"id"`
	ActionID   string `json:"action_id"`
	OccurredAt string `json:"occurred_at"`
	RecordedAt string `json:"recorded_at"`
	Context
	Source string          `json:"source"`
	Type   string          `json:"type"`
	Data   json.RawMessage `json:"data"`
}

const columns = `action_id, occurred_at, recorded_at, project, "change", skill, process_session_id, stage, role,
worker_id, assignment_id, session_id, thread_id, turn_id, tool_use_id, source, type, data`

func Now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func (e *Event) Append(tx *sql.Tx) error {
	e.RecordedAt = Now()
	if e.OccurredAt == "" {
		e.OccurredAt = e.RecordedAt
	}
	result, err := tx.Exec(`INSERT INTO events (`+columns+`) VALUES (?,?,?,?,?,?,?,?,?,
        nullif(?,''),nullif(?,''),nullif(?,''),nullif(?,''),nullif(?,''),nullif(?,''),?,?,?)`,
		e.ActionID, e.OccurredAt, e.RecordedAt, e.Project, e.Change, e.Skill, e.ProcessSessionID, e.Stage, e.Role,
		e.WorkerID, e.AssignmentID, e.SessionID, e.ThreadID, e.TurnID, e.ToolUseID, e.Source, e.Type, string(e.Data))
	if err != nil {
		return err
	}
	e.ID, err = result.LastInsertId()
	return err
}

type Reader interface {
	Query(string, ...any) (*sql.Rows, error)
	QueryRow(string, ...any) *sql.Row
}

func History(db Reader, key Key, after int64, includeHooks bool) ([]Event, error) {
	return ordered(db, key, after, includeHooks, key.Skill)
}

// ChangeHistory merges preparation and execution without joining on agent IDs,
// which are scoped to one workflow.
func ChangeHistory(db Reader, key Key, after int64) ([]Event, error) {
	return ordered(db, key, after, true, "sdd-spec", "sdd-apply")
}

func ordered(db Reader, key Key, after int64, includeHooks bool, skills ...string) ([]Event, error) {
	query := `SELECT id, ` + columns + ` FROM events WHERE project=? AND "change"=? AND id>? AND (skill=?`
	args := []any{key.Project, key.Change, after, skills[0]}
	for _, name := range skills[1:] {
		query += " OR skill=?"
		args = append(args, name)
	}
	query += ")"
	if !includeHooks {
		query += " AND source!='codex'"
	}
	rows, err := db.Query(query+" ORDER BY id", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []Event{}
	for rows.Next() {
		var e Event
		var worker, assignment, session, thread, turn, tool sql.NullString
		var data string
		if err = rows.Scan(&e.ID, &e.ActionID, &e.OccurredAt, &e.RecordedAt, &e.Project, &e.Change, &e.Skill, &e.ProcessSessionID,
			&e.Stage, &e.Role, &worker, &assignment, &session, &thread, &turn, &tool, &e.Source, &e.Type, &data); err != nil {
			return nil, err
		}
		e.WorkerID, e.AssignmentID = worker.String, assignment.String
		e.SessionID, e.ThreadID, e.TurnID, e.ToolUseID = session.String, thread.String, turn.String, tool.String
		e.Data = json.RawMessage(data)
		events = append(events, e)
	}
	return events, rows.Err()
}
