package spec

import "testing"

func TestDecisionProjection(t *testing.T) {
	for _, data := range []string{
		`{"id":"J-1","actor":"user","type":"decision","context":"Question","question_id":"Q-1","decision":"Lost answer"}`,
		`{"id":"J-1","actor":"orchestrator","type":"decision","context":"Code","decision":"Extract","scope":"Module"}`,
		`{"id":"J-1","actor":"user","type":"decision","context":"Choice","question_id":"Q-1","answer":"Decide","decision":"Delegate","scope":"Order","delegates":[]}`,
		`{"id":"J-1","actor":"orchestrator","type":"decision","context":"Code","decision":"Extract","reason":"Reuse","scope":"Order","supersedes":"J-1"}`,
		`{"id":"J-1","actor":"architect","type":"decision","context":"Code","decision":"Extract","reason":"Reuse","scope":"Order"}`,
		`{"id":"J-2","actor":"user","type":"decision","context":"Choice","answer":"Yes","decision":"Export"}`,
	} {
		if _, _, err := parseProjection([]byte(data + "\n")); err == nil {
			t.Fatal(data)
		}
	}
	for _, data := range []string{
		`{"id":"J-1","actor":"user","type":"decision","context":"Choice","question_id":"Q-1","answer":"Decide","decision":"Delegate","scope":"Order","delegates":["Q-2","Q-3"]}`,
		`{"id":"J-1","actor":"orchestrator","type":"decision","context":"Code","decision":"Extract","reason":"Reuse","scope":"Order"}`,
	} {
		if _, _, err := parseProjection([]byte(data + "\n")); err != nil {
			t.Fatal(err)
		}
	}
}
