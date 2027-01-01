package gradle

import "strings"

// LogTail bounds the diagnostics kept in memory during a Gradle build.
type LogTail struct {
	Limit int
	data  []byte
}

func (tail *LogTail) Write(p []byte) (int, error) {
	n := len(p)
	if n >= tail.Limit {
		tail.data = append(tail.data[:0], p[n-tail.Limit:]...)
	} else {
		keep := min(len(tail.data), tail.Limit-n)
		tail.data = append(tail.data[len(tail.data)-keep:], p...)
	}
	return n, nil
}

func (tail *LogTail) String() string {
	return strings.ToValidUTF8(string(tail.data), "�")
}
