package setup

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

var steps = []string{"ktlint", "detekt"}

func progress(args arguments) (object, error) {
	return projectProgress(".", args)
}

func projectProgress(root string, args arguments) (object, error) {
	project, _, err := settingsRoots(root)
	if err != nil {
		return nil, err
	}
	complete, failed := args.value("complete"), args.value("failed")
	reset := args.values("reset")
	applicable := steps
	if args.has("applicable") {
		applicable = args.values("applicable")
	}
	if complete != "" && !slices.Contains(applicable, complete) {
		return nil, errors.New("Cannot complete a step outside the applicable scope")
	}
	codes := repeated(args, "check-exit-code")
	if complete != "" {
		if len(codes) == 0 {
			return nil, fmt.Errorf("Provide --check-exit-code for each project %s check", complete)
		}
		for _, code := range codes {
			number, _ := strconv.Atoi(code)
			if number != 0 {
				failed, complete = complete, ""
				break
			}
		}
	} else if len(codes) != 0 {
		return nil, errors.New("--check-exit-code belongs to completion of ktlint or detekt")
	}
	if failed != "" && !slices.Contains(applicable, failed) {
		return nil, errors.New("Failed step outside the applicable scope")
	}
	if slices.Contains(reset, "all") && len(reset) != 1 {
		return nil, errors.New("Use 'all' alone or name known steps")
	}

	completed := []string{}
	var reconfigure bool
	var applyErr error
	readOrWrite := func() error {
		file, err := settingsFile(project)
		if err != nil {
			return err
		}
		reconfigure = file.Reconfigure
		applyErr = file.ApplyError
		blocked := reconfigure || applyErr != nil
		for _, step := range file.CompletedSteps {
			remove := slices.Contains(reset, "all") || slices.Contains(reset, step)
			if slices.Contains(steps, step) && (blocked || !remove) {
				completed = append(completed, step)
			}
		}
		if blocked {
			return nil
		}
		if complete != "" && !slices.Contains(completed, complete) {
			completed = append(completed, complete)
		}
		if (complete != "" || reset != nil) && !slices.Equal(completed, file.CompletedSteps) {
			setup := asObject(file.data["setup"])
			if setup == nil {
				setup = object{}
				file.data["setup"] = setup
			}
			setup["completed_steps"] = completed
			return replaceFile(file.path, []byte(jsonText(file.data, true, file.order)+"\n"))
		}
		return nil
	}
	if complete != "" || reset != nil {
		err = withLock(project, "progress", readOrWrite)
	} else {
		err = readOrWrite()
	}
	if err != nil {
		return nil, err
	}
	pending := []string{}
	for _, step := range steps {
		if slices.Contains(applicable, step) && !slices.Contains(completed, step) {
			pending = append(pending, step)
		}
	}
	var next any
	if len(pending) != 0 {
		next = pending[0]
	}
	result := object{"completed_steps": completed, "pending_steps": pending, "next_step": next,
		"failed_step": optionalText(failed), "stop": failed != "" || len(pending) == 0}
	if reconfigure {
		result["reconfigure_profiles"] = []string{"project"}
	}
	if applyErr != nil {
		result["apply_error"] = applyErr.Error()
	}
	return result, nil
}
