package architect

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// git log emits NUL-delimited fields so tabs and newlines in names survive.
// Renames in one commit all refer to the same (newer) tree.
func historyReport(data []byte, config record, since, until time.Time) ([]byte, error) {
	commits := []record{}
	aliases := map[string]string{}
	fields := strings.Split(strings.TrimSuffix(string(data), "\x00"), "\x00")
	roots, excluded := stringsOf(config["source_roots"]), stringsOf(config["exclude_paths"])
	production := func(path string) bool {
		if !strings.HasSuffix(path, ".kt") || matchesAny(path, excluded) {
			return false
		}
		for _, root := range roots {
			if root == "." || strings.HasPrefix(path, strings.TrimRight(root, "/")+"/") {
				return true
			}
		}
		return false
	}
	for i := 0; len(data) > 0 && i < len(fields); {
		if fields[i] != "" || i+2 >= len(fields) {
			return nil, fmt.Errorf("invalid Git commit header")
		}
		revision, date := fields[i+1], fields[i+2]
		i += 3
		changes := record{}
		renames := map[string]string{}
		var renamedTo []string
		count := 0
		for i < len(fields) && fields[i] != "" {
			parts := strings.SplitN(strings.TrimPrefix(fields[i], "\n"), "\t", 3)
			i++
			if len(parts) != 3 {
				return nil, fmt.Errorf("invalid Git numstat for %s", revision)
			}
			name := parts[2]
			var old string
			if name == "" {
				if i+1 >= len(fields) {
					return nil, fmt.Errorf("incomplete rename in %s", revision)
				}
				old, name = fields[i], fields[i+1]
				i += 2
			}
			current := name
			if a, ok := aliases[name]; ok {
				current = a
			}
			if _, exists := changes[current]; exists {
				return nil, fmt.Errorf("ambiguous rename for %s in %s", current, revision)
			}
			if old != "" {
				renames[old] = current
				renamedTo = append(renamedTo, name)
			}
			if production(old) || production(name) {
				count++
			}
			binary := parts[0] == "-" && parts[1] == "-"
			change := record{"added": nil, "deleted": nil, "binary": binary}
			if !binary {
				for n, key := range []string{"added", "deleted"} {
					v, err := strconv.Atoi(parts[n])
					if err != nil || v < 0 {
						return nil, fmt.Errorf("invalid Git count for %s", name)
					}
					change[key] = v
				}
			}
			changes[current] = change
		}
		for _, name := range renamedTo {
			delete(aliases, name)
		}
		for old, current := range renames {
			aliases[old] = current
		}
		commits = append(commits, record{"revision": revision, "date": date, "author": "", "changes": changes, "production_files": count})
	}
	return encodeJSON(record{"format": "git-history", "first_parent": true, "renames": true, "since": since.Format(time.DateOnly), "until": until.Format(time.DateOnly), "commits": commits}, false)
}
