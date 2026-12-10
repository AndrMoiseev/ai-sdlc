package agent

import (
	"encoding/json"
	"errors"
	"reflect"
)

// Re-resolve profile and settings evidence before registering a worker.
func ValidateSelection(s map[string]any, project, role, host string) error {
	if s == nil || host != "herdr" {
		return errors.New("Herdr profile selection is required")
	}
	inputs, ok := s["resolution"].(map[string]any)
	if !ok {
		return errors.New("missing profile resolution inputs")
	}
	actual, err := Resolve(project, role, inputs)
	if err != nil {
		return err
	}
	// Normalize the typed launch profile and the JSON record to the same shape.
	raw, err := json.Marshal(actual)
	if err != nil {
		return err
	}
	expected, err := fromJSON(raw)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(expected, s) {
		return errors.New("role, project or profile changed before registration; reconcile the launch")
	}
	return nil
}
