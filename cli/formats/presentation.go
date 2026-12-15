package formats

import (
	"embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed presentation/*.md
var presentation embed.FS

func PresentationTopics() []string {
	files, _ := presentation.ReadDir("presentation")
	var names []string
	for _, file := range files {
		names = append(names, strings.TrimSuffix(file.Name(), ".md"))
	}
	return names
}

// PresentationInstructions resolves the entire request before the caller
// prints anything. Keep the order in which the author selected the topics.
func PresentationInstructions(topics []string) (string, error) {
	if len(topics) == 0 {
		topics = []string{"overview"}
	}
	available := PresentationTopics()
	seen := make(map[string]bool)
	var parts []string
	for _, name := range topics {
		if !slices.Contains(available, name) {
			return "", fmt.Errorf("unknown presentation topic %q. Available topics: %s", name, strings.Join(available, ", "))
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		data, err := presentation.ReadFile("presentation/" + name + ".md")
		if err != nil {
			return "", err
		}
		parts = append(parts, strings.TrimSpace(string(data)))
	}
	return strings.Join(parts, "\n\n") + "\n", nil
}
