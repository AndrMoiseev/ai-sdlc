package agent

import (
	"strings"
	"testing"
)

func TestApplySettingsAreIndependentOfProfiles(t *testing.T) {
	for _, tc := range []struct {
		settings string
		want     ApplySettings
	}{
		{`{"schema_version":1}`, ApplySettings{3, "default", 30, "default"}},
		{`{"schema_version":1,"apply":{"max_cycles":3}}`, ApplySettings{3, "project", 30, "default"}},
		{`{"schema_version":1,"apply":{"timeout_minutes":153722867}}`, ApplySettings{3, "default", 153722867, "project"}},
		{`{"schema_version":1,"apply":{"max_cycles":1,"timeout_minutes":45}}`, ApplySettings{1, "project", 45, "project"}},
	} {
		s := ParseSettings(fromJSON([]byte(tc.settings)))
		if s.Apply != tc.want || s.ApplyError != nil || s.Reconfigure {
			t.Errorf("%s: %+v", tc.settings, s)
		}
	}
	badProfile := ParseSettings(fromJSON([]byte(`{"schema_version":1,"apply":{"max_cycles":1},"subagents":false}`)))
	if !badProfile.Reconfigure || badProfile.ApplyError != nil || badProfile.Apply.MaxCycles != 1 {
		t.Fatalf("profile error affected limits: %+v", badProfile)
	}
	for _, tc := range []struct{ raw, field string }{
		{`null`, "apply"}, {`[]`, "apply"}, {`{"cycles":3}`, "apply.cycles"},
		{`{"max_cycles":1.5}`, "apply.max_cycles"}, {`{"max_cycles":null}`, "apply.max_cycles"},
		{`{"max_cycles":9223372036854775808}`, "apply.max_cycles"},
		{`{"timeout_minutes":"45"}`, "apply.timeout_minutes"},
		{`{"timeout_minutes":153722868}`, "apply.timeout_minutes"},
	} {
		raw := `{"schema_version":1,"subagents":{"profiles":{"sdd-executor":{"cli":"custom"}}},"apply":` + tc.raw + "}"
		s := ParseSettings(fromJSON([]byte(raw)))
		if s.ApplyError == nil || !strings.Contains(s.ApplyError.Error(), tc.field) ||
			s.Reconfigure || s.Profiles["sdd-executor"].CLI != "custom" {
			t.Errorf("%s: %+v", tc.raw, s)
		}
	}
}
