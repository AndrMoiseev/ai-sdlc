package apply

import (
	"slices"
	"testing"
)

func TestWavesAndLaunchChecks(t *testing.T) {
	base := newTask(mapping{"id": "TASK-base", "number": 1})
	load := newTask(mapping{"id": "TASK-import", "number": 2, "depends_on": []string{"TASK-base"}})
	save := newTask(mapping{"id": "TASK-export", "number": 3, "depends_on": []string{"TASK-base"}})
	state := mapping{"status": "active", "tasks": mapping{
		"TASK-base": base, "TASK-import": load, "TASK-export": save,
	}}
	if got := available(state); !slices.Equal(got, []string{"TASK-base"}) {
		t.Fatalf("before acceptance: %v", got)
	}
	base["status"] = "accepted"
	load["status"] = "running"
	for _, task := range []mapping{load, save} {
		task["paths"] = []string{"orders.go"}
		task["worktree"] = mapping{"resources": []string{"orders-db"}}
	}

	data, err := dashboardProjection(state, "")
	if err != nil {
		t.Fatal(err)
	}
	waves := array(data["waves"])
	if len(waves) != 2 || !slices.Equal(stringArray(object(waves[1])["tasks"]), []string{"TASK-import", "TASK-export"}) {
		t.Fatalf("tasks with the same dependencies should share a wave: %v", waves)
	}
	if got := stringArray(data["next"]); !slices.Equal(got, []string{"TASK-export"}) {
		t.Fatalf("eligible by dependency: %v", got)
	}
	waiting := array(object(array(data["tasks"])[2])["waiting"])
	if len(waiting) != 2 || object(waiting[0])["kind"] != "files" || object(waiting[1])["kind"] != "resources" {
		t.Fatalf("expected separate file and resource waits: %v", waiting)
	}
}
