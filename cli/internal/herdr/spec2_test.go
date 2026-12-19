package herdr

import "testing"

func TestSpecTabUsesOnlyOpeningAgent(t *testing.T) {
	const path = "/work/sdd/changes/orders/spec.md"
	const fields = `"address":"t7","created_ms":123,"pid":71,"labels":{"herdr.space":"sp3"}`
	const agent = `{` + fields + `,"state":"live","status":{"app":"codex"}}`
	for _, tc := range []struct {
		address, info, space string
		pid                  int
	}{
		{"t7", agent, "sp3", 71},
		{"t7", `{` + fields + `,"state":"live","status":{"app":"codex"},"foreground":{"pid":82}}`, "sp3", 82},
		{"t7", `{` + fields + `,"state":"live"}`, "sp3", 0},
		{"t7", `{` + fields + `,"state":"finished","status":{"app":"codex"}}`, "", 0},
		{"t7", `{"address":"t7","state":"live","status":{"app":"codex"}}`, "", 0},
		{"t9", agent, "", 0},
		{"", agent, "", 0},
		{"t7", "unavailable", "", 0},
	} {
		tab := specTab(path, tc.address, []byte(tc.info))
		props := tab["props"].(map[string]any)
		space, _ := tab["space"].(string)
		var want any
		if tc.pid != 0 {
			want = openingAgent{"t7", "sp3", "codex", 123, tc.pid}
		}
		if props["file"] != path || tab["name"] != "orders" || tab["mod"] != "sdd-spec2" ||
			space != tc.space || props["agent"] != want {
			t.Fatalf("unexpected tab for %s %q: %v", tc.address, tc.info, tab)
		}
	}
}
