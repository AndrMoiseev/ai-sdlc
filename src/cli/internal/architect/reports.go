package architect

import (
	"encoding/csv"
	"fmt"
	"regexp"
	"strings"
)

type edge struct{ from, to string }
type edgeWeights map[edge]int

var jdepsEdge = regexp.MustCompile(`(?m)^\s+(\S+)\s+->\s+(\S+)`)

func csvRows(text string) ([]string, []map[string]string, error) {
	reader := csv.NewReader(strings.NewReader(text))
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) == 0 {
		return nil, nil, err
	}
	headers := rows[0]
	var result []map[string]string
	for _, row := range rows[1:] {
		entry := map[string]string{}
		for i := 0; i < min(len(row), len(headers)); i++ {
			entry[headers[i]] = row[i]
		}
		result = append(result, entry)
	}
	return headers, result, nil
}

func parseDependencies(text, format string, prefixes, excludes []string) (edgeWeights, error) {
	if len(prefixes) == 0 {
		return nil, fmt.Errorf("package_prefixes is required for dependency scope")
	}
	result := edgeWeights{}
	add := func(from, to string) {
		if from != to && permittedClass(from, prefixes, excludes) && permittedClass(to, prefixes, excludes) {
			result[edge{from, to}] = 1
		}
	}
	if format == "jdeps" {
		for _, row := range jdepsEdge.FindAllStringSubmatch(text, -1) {
			add(row[1], row[2])
		}
	} else {
		headers, rows, err := csvRows(text)
		if err != nil {
			return nil, err
		}
		if !contains(headers, "from") || !contains(headers, "to") {
			return nil, fmt.Errorf("Dependencies CSV requires from,to headers")
		}
		for _, row := range rows {
			add(row["from"], row["to"])
		}
	}
	return result, nil
}
