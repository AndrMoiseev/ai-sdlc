package formats

import (
	"embed"
	"fmt"
	"path"
	"slices"
	"strings"
)

//go:embed agent/*.md checkpoint/*.md documents/*.md documents/*.json presentation/*.md setup/*.md setup/*.json
var references embed.FS

func topicFiles(section string) map[string]string {
	files, _ := references.ReadDir(section)
	topics := make(map[string]string, len(files))
	for _, file := range files {
		name := file.Name()
		topics[strings.TrimSuffix(name, path.Ext(name))] = section + "/" + name
	}
	return topics
}

func Topics(section string) []string {
	var names []string
	for name := range topicFiles(section) {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// Resolve the whole request before printing. A schema or example must remain
// valid JSON on stdout, so it can only be requested on its own.
func Instructions(section string, topics []string) (string, error) {
	files := topicFiles(section)
	var parts []string
	seen := make(map[string]bool)
	for _, topic := range topics {
		file, ok := files[topic]
		if !ok {
			return "", fmt.Errorf("unknown %s topic %q. Available topics: %s", section, topic, strings.Join(Topics(section), ", "))
		}
		if seen[topic] {
			continue
		}
		seen[topic] = true
		if path.Ext(file) == ".json" && len(topics) > 1 {
			return "", fmt.Errorf("request JSON topic %q separately", topic)
		}
		data, err := references.ReadFile(file)
		if err != nil {
			return "", err
		}
		parts = append(parts, strings.TrimSpace(string(data)))
	}
	return strings.Join(parts, "\n\n") + "\n", nil
}
