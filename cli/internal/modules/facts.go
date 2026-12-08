package modules

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
)

type statistics struct {
	Classes          int `json:"classes"`
	UncoveredClasses int `json:"uncoveredClasses"`
	Dependencies     int `json:"dependencies"`
}

// Read the inventory before checking any edges. Uncovered application classes
// are deliberately in this inventory; library classes are outside the model.
func (d *Declaration) checkFacts(input io.Reader) ([]diagnostic, statistics, error) {
	classes := map[string]jvmClass{}
	dependencies := dependencyGraph{}
	var issues []diagnostic
	uncovered := 0
	stats, err := readFacts(input, func(name, pkg string) {
		class := d.classify(name, pkg)
		classes[name] = class
		if class.owner == nil && class.pkg != d.base {
			uncovered++
		}
	}, func(from, to, file string, line int, evidence string) {
		source, target := classes[from], classes[to]
		at := location{File: file, Line: line}
		dependencies.addReference(moduleDependency{at: at, source: source, target: target, evidence: evidence})
		if v := d.boundary(source, target); v != nil {
			v.Location = &at
			v.Evidence = evidence
			issues = append(issues, *v)
		}
	})
	stats.UncoveredClasses = uncovered
	if err != nil {
		return nil, stats, err
	}
	return append(issues, dependencies.cycles()...), stats, nil
}

// DependencyReport exports application class pairs in the audit import format.
func DependencyReport(facts []byte) ([]byte, error) {
	var out bytes.Buffer
	writer := csv.NewWriter(&out)
	writer.Write([]string{"from", "to"})
	_, err := readFacts(bytes.NewReader(facts), nil, func(from, to, _ string, _ int, _ string) {
		writer.Write([]string{from, to})
	})
	if err != nil {
		return nil, err
	}
	writer.Flush()
	return out.Bytes(), writer.Error()
}

func readFacts(input io.Reader, onClass func(string, string), onEdge func(string, string, string, int, string)) (statistics, error) {
	reader := csv.NewReader(input)
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil || len(header) != 2 || header[0] != "sdd-archunit" || header[1] != "1" {
		return statistics{}, fmt.Errorf("неизвестный формат результата ArchUnit")
	}
	classes := map[string]bool{}
	var stats statistics
	for {
		row, err := reader.Read()
		if err != nil {
			return stats, fmt.Errorf("неполный результат ArchUnit: %w", err)
		}
		switch {
		case row[0] == "class" && len(row) == 3:
			if _, exists := classes[row[1]]; exists || row[1] == "" || stats.Dependencies > 0 {
				return stats, fmt.Errorf("некорректная запись класса %q", row[1])
			}
			classes[row[1]] = true
			stats.Classes++
			if onClass != nil {
				onClass(row[1], row[2])
			}
		case row[0] == "dependency" && len(row) == 6:
			line, err := strconv.Atoi(row[4])
			if !classes[row[1]] || !classes[row[2]] || err != nil || line < 0 {
				return stats, fmt.Errorf("некорректная JVM-ссылка %s → %s", row[1], row[2])
			}
			stats.Dependencies++
			onEdge(row[1], row[2], row[3], line, row[5])
		case row[0] == "end" && len(row) == 3:
			if stats.Classes == 0 || strconv.Itoa(stats.Classes) != row[1] || strconv.Itoa(stats.Dependencies) != row[2] {
				return stats, fmt.Errorf("число классов или ссылок в отчёте ArchUnit не совпадает с итогом")
			}
			if _, err := reader.Read(); err != io.EOF {
				return stats, fmt.Errorf("лишние данные после итога ArchUnit")
			}
			return stats, nil
		default:
			return stats, fmt.Errorf("неизвестная запись ArchUnit %q", row[0])
		}
	}
}
