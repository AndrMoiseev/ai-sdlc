package spec

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

var stages = []string{"brief", "requirements", "acceptance", "design", "plan"}
var questionID = regexp.MustCompile(`^Q-[1-9][0-9]*$`)
var eventID = regexp.MustCompile(`^J-[1-9][0-9]*$`)

func decodeYAML(data []byte, target any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected one YAML document")
	}
	return nil
}

func blank(value string) bool { return strings.TrimSpace(value) == "" }
