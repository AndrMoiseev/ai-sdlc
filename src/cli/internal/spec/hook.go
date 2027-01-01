package spec

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
	"github.com/google/uuid"
)

// Only selected metadata can reach the log. Never marshal the hook input,
// error messages, transcript paths, prompts, arguments or tool output.
type codexHook struct {
	Name     string                     `json:"hook_event_name"`
	Session  string                     `json:"session_id"`
	Thread   string                     `json:"thread_id"`
	Turn     string                     `json:"turn_id"`
	ToolUse  string                     `json:"tool_use_id"`
	Model    string                     `json:"model"`
	Agent    string                     `json:"agent_id"`
	Status   string                     `json:"status"`
	Source   string                     `json:"source"`
	Trigger  string                     `json:"trigger"`
	Reason   string                     `json:"reason"`
	Prompt   *string                    `json:"prompt"`
	Message  *string                    `json:"last_assistant_message"`
	Stop     *bool                      `json:"stop_hook_active"`
	Tool     string                     `json:"tool_name"`
	Response json.RawMessage            `json:"tool_response"`
	ExitCode *int                       `json:"exit_code"`
	Usage    map[string]json.RawMessage `json:"token_usage"`
}

func (h codexHook) metadata() object {
	data := object{}
	put := func(key, value string) {
		if value != "" {
			data[key] = value
		}
	}
	switch h.Name {
	case "SessionStart", "SessionEnd", "Interrupt":
		put("source", h.Source)
		put("reason", h.Reason)
		put("model", h.Model)
	case "UserPromptSubmit":
		if h.Prompt != nil {
			data["message_bytes"] = len(*h.Prompt)
		}
	case "Stop":
		if h.Message != nil {
			data["message_bytes"] = len(*h.Message)
		}
		if h.Stop != nil {
			data["stop_hook_active"] = *h.Stop
		}
	case "PreToolUse", "PermissionRequest", "PostToolUse":
		put("tool_name", h.Tool)
		if h.Name == "PostToolUse" {
			if len(h.Response) > 0 && string(h.Response) != "null" {
				var s string
				if json.Unmarshal(h.Response, &s) == nil {
					data["response_bytes"] = len(s)
				} else {
					data["response_bytes"] = len(h.Response)
					var out struct {
						Code *int `json:"exit_code"`
					}
					if json.Unmarshal(h.Response, &out) == nil && h.ExitCode == nil {
						h.ExitCode = out.Code
					}
				}
			}
			if h.ExitCode != nil {
				data["exit_code"] = *h.ExitCode
			}
		}
	case "PreModelRequest", "PostModelRequest":
		put("model", h.Model)
		put("agent_id", h.Agent)
		if h.Name == "PostModelRequest" {
			put("status", h.Status)
			counts := map[string]int64{}
			for _, key := range []string{"input_tokens", "cached_input_tokens", "output_tokens", "reasoning_output_tokens", "total_tokens", "input", "cached_input", "output", "reasoning_output", "total"} {
				var n *int64
				if json.Unmarshal(h.Usage[key], &n) == nil && n != nil {
					counts[key] = *n
				}
			}
			data["token_usage"] = nil
			if len(counts) > 0 {
				data["token_usage"] = counts
			}
		}
	case "PreCompact", "PostCompact":
		put("trigger", h.Trigger)
	default:
		return nil
	}
	return data
}

// SessionStart arrives before the first assignment, sometimes even before
// Herdr returns the terminal address. Later calls can reuse its identity.
func (c *caller) identifyWorker(db processlog.Reader, session string) error {
	if c.worker != "" || c.process != "" || session == "" {
		return nil
	}
	err := db.QueryRow(`SELECT process_session_id,worker_id FROM events
		WHERE session_id=? AND source='codex' AND type='SessionStart' AND worker_id IS NOT NULL
		ORDER BY id DESC LIMIT 1`, session).Scan(&c.process, &c.worker)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}

func CodexHook(stdin io.Reader) error {
	now := processlog.Now()
	var h codexHook
	dec := json.NewDecoder(stdin)
	if err := dec.Decode(&h); err != nil || dec.Decode(new(any)) != io.EOF || blank(h.Name) || blank(h.Session) {
		return fmt.Errorf("expected a Codex hook event with session_id")
	}
	data := h.metadata()
	if data == nil {
		return nil
	}
	db, err := processlog.Open(false, true)
	if err != nil || db == nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	c := currentCaller()
	if err := c.identifyWorker(tx, h.Session); err != nil {
		return err
	}
	if (c.worker == "") != (c.process == "") {
		return nil
	}
	key, err := bound(tx, "session:"+h.Session, c.process)
	if err != nil || key.Change == "" {
		return err
	}
	p, err := load(tx, key)
	if err != nil {
		return err
	}
	ctx := processlog.Context{Key: key, ProcessSessionID: p.session, Stage: p.stage, Role: "orchestrator",
		SessionID: h.Session, ThreadID: h.Thread, TurnID: h.Turn, ToolUseID: h.ToolUse}
	if c.worker != "" {
		w := p.worker(c.worker)
		if w == nil || w.Closed || w.Session != c.process || w.Session != p.session {
			return nil
		}
		ctx.WorkerID, ctx.Role, ctx.AssignmentID = w.ID, w.Role, w.Current
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	event := processlog.Event{Context: ctx, OccurredAt: now, ActionID: uuid.NewString(), Type: h.Name, Source: "codex", Data: raw}
	if err := event.Append(tx); err != nil {
		return err
	}
	return tx.Commit()
}
