package modules

import (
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
func (d *declaration) checkFacts(input io.Reader) ([]diagnostic, statistics, error) {
	reader := csv.NewReader(input)
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil || len(header) != 2 || header[0] != "sdd-archunit" || header[1] != "1" {
		return nil, statistics{}, fmt.Errorf("неизвестный формат результата ArchUnit")
	}
	classes := make(map[string]jvmClass)
	var stats statistics
	var issues []diagnostic
	for {
		row, err := reader.Read()
		if err != nil {
			return nil, stats, fmt.Errorf("неполный результат ArchUnit: %w", err)
		}
		switch {
		case row[0] == "class" && len(row) == 3:
			if _, exists := classes[row[1]]; exists || row[1] == "" || stats.Dependencies > 0 {
				return nil, stats, fmt.Errorf("некорректная запись класса %q", row[1])
			}
			class := d.classify(row[1], row[2])
			classes[class.name] = class
			stats.Classes++
			if class.owner == nil && class.pkg != d.base {
				stats.UncoveredClasses++
			}
		case row[0] == "dependency" && len(row) == 6:
			from, hasFrom := classes[row[1]]
			to, hasTo := classes[row[2]]
			line, err := strconv.Atoi(row[4])
			if !hasFrom || !hasTo || err != nil || line < 0 {
				return nil, stats, fmt.Errorf("некорректная JVM-ссылка %s → %s", row[1], row[2])
			}
			stats.Dependencies++
			if v := d.boundary(from, to); v != nil {
				v.Location = &location{File: row[3], Line: line}
				v.Evidence = row[5]
				issues = append(issues, *v)
			}
		case row[0] == "end" && len(row) == 3:
			if stats.Classes == 0 || strconv.Itoa(stats.Classes) != row[1] || strconv.Itoa(stats.Dependencies) != row[2] {
				return nil, stats, fmt.Errorf("число классов или ссылок в отчёте ArchUnit не совпадает с итогом")
			}
			if _, err := reader.Read(); err != io.EOF {
				return nil, stats, fmt.Errorf("лишние данные после итога ArchUnit")
			}
			return issues, stats, nil
		default:
			return nil, stats, fmt.Errorf("неизвестная запись ArchUnit %q", row[0])
		}
	}
}
