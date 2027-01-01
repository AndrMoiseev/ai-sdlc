package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"
)

// ApplySettings records each limit's source even if an explicit value equals
// the default. The cycle limit belongs to a task, the timeout to an assignment.
type ApplySettings struct {
	MaxCycles            int
	MaxCyclesSource      string
	TimeoutMinutes       int
	TimeoutMinutesSource string
}

// ReadApplySettings reads only the original project's settings. Launch profile
// errors and personal overrides do not affect these limits.
func ReadApplySettings(project string) (ApplySettings, error) {
	settings, err := ReadSettings(project)
	if err != nil {
		return ApplySettings{}, err
	}
	if settings.ApplyError != nil {
		return ApplySettings{}, fmt.Errorf("%s: %w", SettingsPath, settings.ApplyError)
	}
	return settings.Apply, nil
}

// ParseApplySettings validates a decoded apply object, retaining valid fields
// for the setup inspection even when the other limit needs to be corrected.
func ParseApplySettings(fields object) (ApplySettings, error) {
	cycles, cycleSource, cycleErr := applyLimit(fields, "max_cycles", 3, math.MaxInt)
	minutes, timeoutSource, timeoutErr := applyLimit(fields, "timeout_minutes", 30, int(math.MaxInt64/time.Minute))
	issues := []error{cycleErr, timeoutErr}
	names := make([]string, 0, len(fields))
	for key := range fields {
		names = append(names, key)
	}
	slices.Sort(names)
	for _, key := range names {
		if key != "max_cycles" && key != "timeout_minutes" {
			issues = append(issues, fmt.Errorf("unknown setting apply.%s", key))
		}
	}
	return ApplySettings{
		MaxCycles: cycles, MaxCyclesSource: cycleSource,
		TimeoutMinutes: minutes, TimeoutMinutesSource: timeoutSource,
	}, errors.Join(issues...)
}

func applyLimit(fields object, key string, preset, maximum int) (int, string, error) {
	raw, present := fields[key]
	if !present {
		return preset, "default", nil
	}
	number, _ := raw.(json.Number)
	value, err := strconv.Atoi(number.String())
	if err != nil || value < 1 || value > maximum {
		return 0, "", fmt.Errorf("apply.%s must be an integer from 1 to %d", key, maximum)
	}
	return value, "project", nil
}
