package spec2

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"syscall"
	"unicode/utf8"
)

type decisionEvent struct {
	ID         string   `json:"id"`
	Type       string   `json:"type"`
	Actor      string   `json:"actor"`
	RecordedBy string   `json:"recorded_by"`
	QuestionID string   `json:"question_id,omitempty"`
	Context    string   `json:"context"`
	Answer     string   `json:"answer,omitempty"`
	Decision   string   `json:"decision,omitempty"`
	Reason     string   `json:"reason,omitempty"`
	Scope      string   `json:"scope,omitempty"`
	Delegates  []string `json:"delegates,omitempty"`
	Supersedes string   `json:"supersedes,omitempty"`
}

func parseEvent(data []byte) (*decisionEvent, error) {
	var e decisionEvent
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("event must be UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&e); err != nil {
		return nil, err
	}
	if decoder.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("expected one JSON event")
	}
	if blank(e.Context) {
		return nil, fmt.Errorf("event requires context")
	}
	switch e.Type {
	case "revision", "cancellation":
		if !eventID.MatchString(e.Supersedes) {
			return nil, fmt.Errorf("%s requires supersedes (J-number)", e.Type)
		}
	case "decision", "note":
		if e.Supersedes != "" {
			return nil, fmt.Errorf("only revision and cancellation accept supersedes")
		}
	default:
		return nil, fmt.Errorf("expected decision, revision, cancellation or note")
	}
	if e.Type != "note" && blank(e.Decision) {
		return nil, fmt.Errorf("expected decision text")
	}
	if e.QuestionID != "" && !questionID.MatchString(e.QuestionID) {
		return nil, fmt.Errorf("invalid question_id %q", e.QuestionID)
	}
	switch e.Actor {
	case "user":
		if e.Type == "note" || e.QuestionID == "" || blank(e.Answer) {
			return nil, fmt.Errorf("record a user decision with question_id and verbatim answer")
		}
	case "architect", "orchestrator":
		if e.Answer != "" || e.Delegates != nil || (e.Type != "note" && (blank(e.Reason) || blank(e.Scope))) {
			return nil, fmt.Errorf("agent choices require reason and scope, without user answer or delegates")
		}
	default:
		return nil, fmt.Errorf("actor must be user, architect or orchestrator")
	}
	if e.Delegates != nil {
		if len(e.Delegates) == 0 || blank(e.Scope) || e.Type == "cancellation" {
			return nil, fmt.Errorf("delegation requires a scope and a nonempty list of questions")
		}
		seen := map[string]bool{}
		for _, id := range e.Delegates {
			if !questionID.MatchString(id) || seen[id] {
				return nil, fmt.Errorf("invalid or duplicate delegated question %q", id)
			}
			seen[id] = true
		}
	}
	return &e, nil
}

type decisionJournal struct {
	last       string
	decisions  map[string]bool
	superseded map[string]string
}

func readJournal(data []byte) (*decisionJournal, error) {
	return scanJournal(data, nil)
}

func scanJournal(data []byte, visit func(*decisionEvent)) (*decisionJournal, error) {
	journal := &decisionJournal{decisions: map[string]bool{}, superseded: map[string]string{}}
	for line := 1; len(data) > 0; line++ {
		raw, rest, ok := bytes.Cut(data, []byte("\n"))
		if !ok {
			return nil, fmt.Errorf("incomplete journal line %d", line)
		}
		data = rest
		e, err := parseEvent(raw)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if e.ID != fmt.Sprintf("J-%d", line) || e.RecordedBy != "orchestrator" {
			return nil, fmt.Errorf("line %d: expected J-%d recorded by orchestrator", line, line)
		}
		if e.Supersedes != "" {
			// Multiple new decisions may replace the same compound predecessor.
			if !journal.decisions[e.Supersedes] {
				return nil, fmt.Errorf("%s: no earlier decision %s", e.ID, e.Supersedes)
			}
			journal.superseded[e.Supersedes] = e.ID
		}
		journal.last = e.ID
		journal.decisions[e.ID] = e.Type == "decision" || e.Type == "revision"
		if visit != nil {
			visit(e)
		}
	}
	return journal, nil
}

// Most appends only need the last event, even with a long journal. Read more
// than one block only if the last verbatim answer spans a block boundary.
func lastEvent(file *os.File) (string, error) {
	info, err := file.Stat()
	if err != nil || info.Size() == 0 {
		return "", err
	}
	size := info.Size()
	for n := int64(4096); ; n *= 2 {
		n = min(n, size)
		buf := make([]byte, n)
		if _, err := file.ReadAt(buf, size-n); err != nil {
			return "", err
		}
		if buf[n-1] != '\n' {
			return "", fmt.Errorf("incomplete last journal line")
		}
		pos := bytes.LastIndexByte(buf[:n-1], '\n')
		if pos == -1 && n < size {
			continue
		}
		e, err := parseEvent(buf[pos+1:])
		if err != nil {
			return "", err
		}
		if !eventID.MatchString(e.ID) {
			return "", fmt.Errorf("invalid last event ID %q", e.ID)
		}
		return e.ID, nil
	}
}

func appendEvent(path string, data []byte) (*decisionEvent, error) {
	e, err := parseEvent(data)
	if err != nil {
		return nil, err
	}
	if e.ID != "" || e.RecordedBy != "" {
		return nil, fmt.Errorf("id and recorded_by are assigned by append-event")
	}
	flags := os.O_RDWR | os.O_APPEND
	if e.Supersedes == "" {
		flags |= os.O_CREATE
	}
	f, err := os.OpenFile(path, flags, 0600)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return nil, fmt.Errorf("lock journal: %w", err)
	}
	var last string
	if e.Supersedes != "" {
		history, err := io.ReadAll(f)
		if err != nil {
			return nil, err
		}
		journal, err := readJournal(history)
		if err != nil {
			return nil, err
		}
		if !journal.decisions[e.Supersedes] {
			return nil, fmt.Errorf("no decision %s in journal", e.Supersedes)
		}
		last = journal.last
	} else {
		last, err = lastEvent(f)
		if err != nil {
			return nil, err
		}
	}
	previous := 0
	if last != "" {
		previous, err = strconv.Atoi(last[2:])
		if err != nil {
			return nil, err
		}
	}
	e.ID, e.RecordedBy = fmt.Sprintf("J-%d", previous+1), "orchestrator"
	if err := json.NewEncoder(f).Encode(e); err != nil {
		return nil, err
	}
	return e, f.Sync()
}
