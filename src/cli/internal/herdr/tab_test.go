package herdr

import "testing"

func TestFileTabUsesOnlyOpeningAgent(t *testing.T) {
	for _, tab := range []struct{ mod, name, path, stack string }{
		{"sdd-spec", "orders", "/work/sdd/changes/orders/spec.md", ""},
		{"sdd-modules", "Модули · orders", "/work/orders/modules.yaml", "python"},
	} {
		t.Run(tab.mod, func(t *testing.T) {
			checkOpeningAgent(t, tab.mod, tab.name, tab.path, tab.stack)
		})
	}
}

func checkOpeningAgent(t *testing.T, mod, name, path, stack string) {
	const fields = `"address":"t7","created_ms":123,"pid":71,"labels":{"herdr.space":"sp3"}`
	const agent = `{` + fields + `,"state":"live","status":{"app":"codex"}}`
	for _, tc := range []struct {
		address, info, space string
		pid                  int
	}{
		{"t7", agent, "sp3", 71},
		{"t7", `{` + fields + `,"state":"live","status":{"app":"codex"},"foreground":{"pid":82}}`, "sp3", 82},
		{"t7", `{` + fields + `,"state":"live","status":{"app":"codex"},"foreground":{"pid":0}}`, "sp3", 0},
		{"t7", `{` + fields + `,"state":"live"}`, "sp3", 0},
		{"t7", `{` + fields + `,"state":"finished","status":{"app":"codex"}}`, "", 0},
		{"t7", `{"address":"t7","state":"live","status":{"app":"codex"}}`, "", 0},
		{"t9", agent, "", 0},
		{"", agent, "", 0},
		{"t7", "unavailable", "", 0},
	} {
		tab := fileTab(mod, name, path, stack, tc.address, []byte(tc.info))
		props := tab["props"].(map[string]any)
		space, _ := tab["space"].(string)
		var want any
		if tc.pid != 0 {
			want = openingAgent{"t7", "sp3", "codex", 123, tc.pid}
		}
		gotStack, _ := props["stack"].(string)
		if gotStack != stack || props["file"] != path || tab["name"] != name || tab["mod"] != mod ||
			space != tc.space || props["agent"] != want {
			t.Fatalf("unexpected tab for %s %q: %v", tc.address, tc.info, tab)
		}
	}
}
