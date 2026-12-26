package architect

import (
	"fmt"
	"io/fs"
	"strings"
	"time"
)

// Use NUL-separated names so tabs and newlines in paths survive. All renames
// in a commit refer to the same newer tree, including swaps of two names.
func gitChanges(data string) ([]record, error) {
	commits := []record{}
	if data == "" {
		return commits, nil
	}
	if !strings.HasSuffix(data, "\x00") {
		return nil, fmt.Errorf("truncated Git log")
	}
	aliases := map[string]string{}
	fields := strings.Split(strings.TrimSuffix(data, "\x00"), "\x00")
	for i := 0; i < len(fields); {
		if fields[i] != "" || i+2 >= len(fields) {
			return nil, fmt.Errorf("invalid Git commit header")
		}
		revision, date := fields[i+1], fields[i+2]
		i += 3
		changes, renames := map[string]bool{}, map[string]string{}
		var destinations []string
		for i < len(fields) && fields[i] != "" {
			status := strings.TrimPrefix(fields[i], "\n")
			i++
			if i == len(fields) || status == "" || !strings.ContainsAny(status[:1], "ADMRT") {
				return nil, fmt.Errorf("invalid Git name-status for %s", revision)
			}
			name := fields[i]
			i++
			old := ""
			if status[0] == 'R' {
				if i == len(fields) {
					return nil, fmt.Errorf("incomplete rename in %s", revision)
				}
				old, name = name, fields[i]
				i++
			}
			current, ok := aliases[name]
			if !ok {
				current = name
			}
			if changes[current] {
				return nil, fmt.Errorf("ambiguous rename for %s in %s", current, revision)
			}
			if old != "" {
				renames[old] = current
				destinations = append(destinations, name)
			}
			changes[current] = true
		}
		for _, name := range destinations {
			delete(aliases, name)
		}
		for old, current := range renames {
			aliases[old] = current
		}
		commits = append(commits, record{"revision": revision, "date": date, "files": keys(changes)})
	}
	return commits, nil
}

func historyReport(data []byte, since, until time.Time) ([]byte, error) {
	commits, err := gitChanges(string(data))
	if err != nil {
		return nil, err
	}
	return encodeJSON(record{"format": "git-history", "first_parent": true, "renames": true, "since": since.Format(time.DateOnly), "until": until.Format(time.DateOnly), "commits": commits}, false)
}

func parseHistory(text string, meta record) ([]record, error) {
	var result []record
	switch meta["format"] {
	case "git-history":
		parsed, err := parseJSONValue([]byte(text))
		if err != nil {
			return nil, err
		}
		history := object(parsed)
		if history["format"] != "git-history" || history["first_parent"] != true || history["renames"] != true || items(history["commits"]) == nil {
			return nil, fmt.Errorf("History requires first-parent commits with rename tracking")
		}
		start, err := time.Parse(time.DateOnly, str(history["since"]))
		end, endErr := time.Parse(time.DateOnly, str(history["until"]))
		if err != nil || endErr != nil || start.After(end) {
			return nil, fmt.Errorf("Invalid history window")
		}
		meta["since"], meta["until"] = history["since"], history["until"]
		for _, v := range items(history["commits"]) {
			commit := object(v)
			if items(commit["files"]) == nil || !stringItems(items(commit["files"])) {
				return nil, fmt.Errorf("Expected commit paths")
			}
			result = append(result, commit)
		}
	case "git-log":
		var err error
		result, err = gitChanges(text)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("Unknown history format")
	}
	seen := map[string]bool{}
	for _, commit := range result {
		id := str(commit["revision"])
		if id == "" || seen[id] {
			return nil, fmt.Errorf("History requires unique revision IDs")
		}
		seen[id] = true
		if _, err := time.Parse(time.DateOnly, str(commit["date"])); err != nil {
			return nil, err
		}
		files := map[string]bool{}
		for _, path := range stringsOf(commit["files"]) {
			if !fs.ValidPath(path) || path == "." || strings.IndexByte(path, 0) >= 0 {
				return nil, fmt.Errorf("Invalid relative Git path in commit %s", id)
			}
			if files[path] {
				return nil, fmt.Errorf("Duplicate path in commit %s", id)
			}
			files[path] = true
		}
		commit["files"] = keys(files)
	}
	return result, nil
}
