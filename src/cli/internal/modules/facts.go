package modules

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type goStatistics struct {
	Packages          int `json:"packages"`
	UncoveredPackages int `json:"uncoveredPackages"`
	Dependencies      int `json:"dependencies"`
}

func (s statistics) MarshalJSON() ([]byte, error) {
	if s.goStats != nil {
		return json.Marshal(s.goStats)
	}
	type jvmStats statistics
	return json.Marshal(jvmStats(s))
}

type statistics struct {
	goStats          *goStatistics
	Classes          int `json:"classes"`
	UncoveredClasses int `json:"uncoveredClasses"`
	Dependencies     int `json:"dependencies"`
}

// The inventory contains only application classes. A library can be an edge
// target, but never owns an application class or contributes a source file.
func (d *Declaration) checkFacts(input io.Reader) ([]diagnostic, statistics, error) {
	classes := map[string]codeElement{}
	dependencies := dependencyGraph{}
	var issues []diagnostic
	uncovered := 0
	stats, err := readFacts(input, func(name, pkg string) {
		class := d.classify(name, pkg)
		classes[name] = class
		if class.owner == nil && class.pkg != d.base {
			uncovered++
		}
	}, func(edge dependencyFact) error {
		source, target := classes[edge.from], classes[edge.to]
		if pkg := edge.externalPackage; pkg != "" {
			owner := d.layout.owner(d.external, pkg)
			if owner == nil {
				return fmt.Errorf("необъявленная внешняя цель в отчёте ArchUnit: %s", edge.to)
			}
			target = codeElement{name: edge.to, pkg: pkg, owner: owner, exported: d.layout.exportsPackage(owner, pkg)}
		}
		issues = d.checkDependency(dependencies, moduleDependency{at: edge.at, source: source, target: target, evidence: edge.evidence}, issues)
		return nil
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
	_, err := readFacts(bytes.NewReader(facts), nil, func(edge dependencyFact) error {
		if edge.externalPackage != "" {
			return nil
		}
		return writer.Write([]string{edge.from, edge.to})
	})
	if err != nil {
		return nil, err
	}
	writer.Flush()
	return out.Bytes(), writer.Error()
}

type dependencyFact struct {
	from, to        string
	at              location
	evidence        string
	externalPackage string
}

func parseDependency(row []string, classes map[string]bool) (dependencyFact, error) {
	line, err := strconv.Atoi(row[4])
	edge := dependencyFact{from: row[1], to: row[2], at: location{File: row[3], Line: line}, evidence: row[5]}
	validTarget := classes[edge.to]
	if row[0] == "external" {
		dot := strings.LastIndexByte(edge.to, '.')
		validTarget = !classes[edge.to] && dot > 0 && dot < len(edge.to)-1
		if validTarget {
			edge.externalPackage = edge.to[:dot]
		}
	}
	if !classes[edge.from] || !validTarget || err != nil || line < 0 {
		return dependencyFact{}, fmt.Errorf("некорректная JVM-ссылка %s → %s", edge.from, edge.to)
	}
	return edge, nil
}

func readFacts(input io.Reader, onClass func(string, string), onEdge func(dependencyFact) error) (statistics, error) {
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
		case (row[0] == "dependency" || row[0] == "external") && len(row) == 6:
			edge, err := parseDependency(row, classes)
			if err != nil {
				return stats, err
			}
			stats.Dependencies++
			if err := onEdge(edge); err != nil {
				return stats, err
			}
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
