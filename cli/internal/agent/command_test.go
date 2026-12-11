package agent

import (
	"slices"
	"testing"
)

func TestParseCommand(t *testing.T) {
	for _, fields := range []object{
		{"cli": "/path/to/agent"}, {"cli": "agent --fast"}, {"cli": ""},
		{"cli": "agent", "model": "other"}, {"cli": "agent", "effort": "low"},
		{"cli": "codex", "args": []any{"--quiet"}},
		{"cli": "agent", "args": nil}, {"cli": "agent", "args": "--quiet"},
		{"cli": "agent", "args": []any{42}}, {"cli": "agent", "args": []any{nil}},
		{"cli": "agent", "args": []any{"a\x00b"}},
	} {
		if _, err := ParseCommand(fields); err == nil {
			t.Fatalf("accepted invalid command %#v", fields)
		}
	}
	for _, fields := range []object{{"cli": "agent"}, {"cli": "agent", "args": []any{}}} {
		command, err := ParseCommand(fields)
		if err != nil || len(command.Args) != 0 {
			t.Fatal(command, err)
		}
	}
	command, err := ParseCommand(object{"cli": "agent", "args": []any{"", "--", " a\nb ", "a'b", "*.go"}})
	if err != nil || !slices.Equal(command.Args, []string{"", "--", " a\nb ", "a'b", "*.go"}) {
		t.Fatal(command, err)
	}
}
