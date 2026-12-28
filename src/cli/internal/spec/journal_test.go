package spec

import (
	"testing"
)

func TestEventContract(t *testing.T) {
	for _, data := range []string{
		`{"actor":"user","type":"decision","context":"Question","question_id":"Q-1","decision":"Lost answer"}`,
		`{"actor":"orchestrator","type":"decision","context":"Code","decision":"Extract","scope":"Module"}`,
		`{"actor":"user","type":"decision","context":"Choice","question_id":"Q-1","answer":"Decide","decision":"Delegate","scope":"Order","delegates":[]}`,
		`{"actor":"orchestrator","type":"note","context":"CLI check","supersedes":"J-1"}`,
		`{"actor":"architect","type":"decision","context":"Code","decision":"Extract","reason":"Reuse","scope":"Order"}`,
		firstEvent + firstEvent,
	} {
		if _, err := parseEvent([]byte(data)); err == nil {
			t.Fatal(data)
		}
	}
	for _, data := range []string{
		`{"actor":"user","type":"decision","context":"Choice","question_id":"Q-1","answer":"Decide","decision":"Delegate","scope":"Order","delegates":["Q-2","Q-3"]}`,
		`{"actor":"orchestrator","type":"decision","context":"Code","decision":"Extract","reason":"Reuse","scope":"Order"}`,
		`{"actor":"orchestrator","type":"note","context":"CLI check"}`,
	} {
		if _, err := parseEvent([]byte(data)); err != nil {
			t.Fatal(err)
		}
	}
}
