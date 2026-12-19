package spec2

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

var stages = []string{"brief", "requirements", "acceptance", "design", "plan"}
var questionID = regexp.MustCompile(`^Q-[1-9][0-9]*$`)
var eventID = regexp.MustCompile(`^J-[1-9][0-9]*$`)

type state struct {
	Stage         string            `yaml:"stage" json:"stage"`
	Assignment    string            `yaml:"assignment" json:"assignment"`
	Progress      string            `yaml:"progress" json:"progress"`
	NextStep      string            `yaml:"next_step" json:"next_step"`
	OpenQuestions map[string]string `yaml:"open_questions" json:"open_questions"`
	NextQuestion  string            `yaml:"next_question,omitempty" json:"next_question,omitempty"`
	LastEvent     string            `yaml:"last_event" json:"last_event"`
	Trace         map[string]basis  `yaml:"trace,omitempty" json:"trace,omitempty"`
	Sessions      map[string]string `yaml:"sessions,omitempty" json:"-"`
	Checks        string            `yaml:"checks,omitempty" json:"checks,omitempty"`
	Review        string            `yaml:"review,omitempty" json:"review,omitempty"`
}

type basis struct {
	Events    []string            `yaml:"events,omitempty" json:"events,omitempty"`
	Sources   []string            `yaml:"sources,omitempty" json:"sources,omitempty"`
	Decisions []string            `yaml:"decisions,omitempty" json:"decisions,omitempty"`
	DependsOn []string            `yaml:"depends_on,omitempty" json:"depends_on,omitempty"`
	Scenarios map[string][]string `yaml:"scenarios,omitempty" json:"scenarios,omitempty"`
}

func decodeYAML(data []byte, target any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected one YAML document")
	}
	return nil
}

func blank(value string) bool { return strings.TrimSpace(value) == "" }

func readState(data []byte) (*state, error) {
	var s state
	if err := decodeYAML(data, &s); err != nil {
		return nil, err
	}
	if !slices.Contains(stages, s.Stage) {
		return nil, fmt.Errorf("stage must be one of %v", stages)
	}
	if blank(s.Assignment) || blank(s.Progress) || blank(s.NextStep) || !eventID.MatchString(s.LastEvent) {
		return nil, fmt.Errorf("expected assignment, progress, next_step and last_event (J-number)")
	}
	if s.OpenQuestions == nil {
		return nil, fmt.Errorf("open_questions must be a mapping, use {} when empty")
	}
	for id, question := range s.OpenQuestions {
		if !questionID.MatchString(id) || blank(question) {
			return nil, fmt.Errorf("open_questions: expected Q-number and question text, got %q", id)
		}
	}
	if s.NextQuestion != "" && s.OpenQuestions[s.NextQuestion] == "" {
		return nil, fmt.Errorf("next_question %s is not open", s.NextQuestion)
	}
	for id, links := range s.Trace {
		if !elementID.MatchString(id) || strings.HasPrefix(id, "TASK-") {
			return nil, fmt.Errorf("trace: expected REQ- or DEC- name, got %q", id)
		}
		for _, event := range links.Events {
			if !eventID.MatchString(event) {
				return nil, fmt.Errorf("%s: invalid event %q", id, event)
			}
		}
		for _, source := range links.Sources {
			if blank(source) {
				return nil, fmt.Errorf("%s: empty source", id)
			}
		}
		if links.DependsOn != nil && !strings.HasPrefix(id, "DEC-") {
			return nil, fmt.Errorf("%s: depends_on in trace belongs to a DEC- section", id)
		}
		for i, ref := range links.DependsOn {
			if !elementID.MatchString(ref) || !strings.HasPrefix(ref, "DEC-") ||
				ref == id || slices.Contains(links.DependsOn[:i], ref) {
				return nil, fmt.Errorf("%s: invalid or duplicate decision dependency %q", id, ref)
			}
		}
	}
	return &s, nil
}

// Replacing the snapshot must not require loading or rewriting the journal.
func saveState(path string, data []byte) error {
	s, err := readState(data)
	if err != nil {
		return err
	}
	raw, err := yaml.Marshal(s)
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(raw)
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}
