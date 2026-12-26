package spec

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestLinksInAllChangeMarkdown(t *testing.T) {
	report := mustCheck(t, example(), "plan")
	project := fstest.MapFS{
		"sdd/changes/x/spec.md":               {Data: []byte("[Раздел](context.md#данные-1) [Критерий](#AC-export-1) [Журнал](#J-1)\n")},
		"sdd/changes/x/context.md":            {Data: []byte("# Данные!\n# Данные!\n[Исходник](../../../a%20b.go#L1-L2)\n")},
		"sdd/changes/x/tasks.md":              {Data: []byte("[Критерий](./spec.md#AC-export-3)\n[Решение](#DEC-file)\n")},
		"sdd/changes/x/review/notes.markdown": {Data: []byte("[См.](../context.md#данные)\n")},
		"sdd/changes/y/spec.md":               {Data: []byte("[Другое изменение](missing.md)")},
		"a b.go":                              {Data: []byte("one\ntwo")},
	}
	const change = "sdd/changes/x"
	if err := checkLinks(project, change, report, nil); err != nil {
		t.Fatal(err)
	}
	project[change+"/design.md"] = &fstest.MapFile{Data: []byte(
		"## Title\n\n[File][ref]\n[Section](context.md#нет)\n![Image](absent.png)\n\n[ref]: missing.md\n" +
			"`[Inline](ignore)`\n\n```markdown\n[Example](ignore)\n```\n")}
	project[change+"/review/notes.markdown"].Data = []byte(
		"# Review\n[Lines](../../../../a%20b.go#L2-L3)\n[Event](../state/journal.jsonl#J-2)\n")
	project[change+"/context.md"].Data = append(project[change+"/context.md"].Data, []byte("[Escape](../../../../secret)\n")...)
	project[change+"/tasks.md"].Data = []byte("[Wrong owner](tasks.md#AC-export-1)\n[Removed](#AC-export-2)\n")
	err := checkLinks(project, change, report, nil)
	if err == nil || strings.Contains(err.Error(), "ignore") {
		t.Fatalf("expected broken links outside code: %v", err)
	}
	for _, part := range []string{
		"design.md:3: \"missing.md\"", "design.md:4: \"context.md#нет\": missing section",
		"design.md:5: \"absent.png\"", "review/notes.markdown:2:", "invalid line range #L2-L3 (2 lines)",
		"review/notes.markdown:3:", "missing journal event", "context.md:4:", "link leaves the project",
		"tasks.md:1:", "tasks.md:2:",
	} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("missing %q in %v", part, err)
		}
	}
}

func TestExampleLinksUseTheirOwnFileEvenWhenIDsCoincide(t *testing.T) {
	const change = "sdd/changes/x"
	const other = "src/skills/sdd-spec/templates/compact/spec.md"
	content := example()
	content["spec.md"] = append(content["spec.md"], []byte(
		"\n> **Иллюстративный пример из скилла sdd-spec**\n>\n> [`TASK-file`](../../../"+other+"#TASK-file)\n")...)
	report := mustCheck(t, content, "plan")
	project := fstest.MapFS{
		change + "/spec.md": {Data: content["spec.md"]},
		other:               {Data: []byte("## TASK-file. Sample\n\nDemo.\n")},
	}
	if err := checkLinks(project, change, report, nil); err != nil {
		t.Fatal(err)
	}
	project[other].Data = []byte("## TASK-other. Sample\n")
	if err := checkLinks(project, change, report, nil); err == nil || !strings.Contains(err.Error(), "missing section #TASK-file") {
		t.Fatalf("local task masked the missing external destination: %v", err)
	}
}

func TestTraceSourcesOnlyFollowExplicitLinks(t *testing.T) {
	data := []byte("## DEC-file. Decision\n\n```yaml trace\n" +
		"sources:\n  - 'writer.go:Export'\n  - ./notes.md#data\n  - https://example.org/sources\n```\n\n" +
		"```yaml\nsources: [https://example.org/example]\n```\n")
	want := []markdownLink{{"design.md", 6, "./notes.md#data"}, {"design.md", 7, "https://example.org/sources"}}
	if links := markdownLinks("design.md", data); !slices.Equal(links, want) {
		t.Fatalf("sources: %+v", links)
	}
	if links := markdownLinks("context.md", data); len(links) != 0 {
		t.Fatalf("followed a code example: %+v", links)
	}
}

func TestLinkPreview(t *testing.T) {
	const origin = "sdd/changes/x/spec.md"
	project := fstest.MapFS{
		origin:          {Data: []byte("a\nb\nc\n")},
		"lib/source.go": {Data: []byte("package lib\n\nfunc F() {}\n")},
		"doc.md":        {Data: []byte("# One\n## Текст\nBody\n### More\n## End\n")},
		"image":         {Data: []byte{0, 1}},
	}
	for link, want := range map[string]LinkPreview{
		"#L2":                          {origin, 2, 2, "b"},
		"../../../lib/source.go#L2-L3": {"lib/source.go", 2, 3, "\nfunc F() {}"},
		"../../../doc.md#" + url.PathEscape("текст"): {"doc.md", 2, 4, "## Текст\nBody\n### More"},
		"../../../lib/source.go":                     {"lib/source.go", 1, 3, "package lib\n\nfunc F() {}"},
	} {
		got, err := preview(project, origin, link)
		if err != nil || *got != want {
			t.Errorf("%s: got %+v, %v", link, got, err)
		}
	}
	for _, link := range []string{"#L0", "#L3-L1", "#L4", "#L1-L", "../../../image", "../../../lib",
		"../../../doc.md#two", "../../../../secret", "../../../%2e%2e/secret", "/etc/passwd", "file:///tmp/a",
		"javascript:alert(1)", "//example.org/", "https://example.org/", "%zz", ""} {
		if _, err := preview(project, origin, link); err == nil {
			t.Errorf("unexpected preview for %q", link)
		}
	}
}

type webTransport func(*http.Request) (*http.Response, error)

func (f webTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestWebLinks(t *testing.T) {
	const blob = "https://github.com/team/app/blob/0123456789012345678901234567890123456789/file.go"
	project := fstest.MapFS{"spec.md": {Data: []byte(
		"[One](" + blob + "#L1)\n[Two](" + blob + "#L2-L3)\n" +
			"<https://example.org/missing>\n[Rate limited](https://example.org/busy)\n[OK](https://example.org/ok)\n")}}
	var calls []string
	client := &http.Client{Transport: webTransport(func(req *http.Request) (*http.Response, error) {
		calls = append(calls, req.Method+" "+req.URL.String())
		code := 200
		switch req.URL.Path {
		case "/missing":
			code = 404
		case "/busy":
			code = 429
		case "/ok":
			if req.Method == "HEAD" {
				code = 405
			}
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader("first\nsecond\n"))}, nil
	})}
	probe := func(urls []webTarget) map[webTarget]webResult {
		results := map[webTarget]webResult{}
		for _, target := range urls {
			results[target] = probeWeb(context.Background(), client, target)
		}
		return results
	}
	report := &Report{}
	err := checkLinks(project, ".", report, probe)
	if err == nil || !strings.Contains(err.Error(), "spec.md:2:") || !strings.Contains(err.Error(), "invalid line range") ||
		!strings.Contains(err.Error(), "spec.md:3:") || !strings.Contains(err.Error(), "HTTP 404") || strings.Contains(err.Error(), "spec.md:1:") {
		t.Fatalf("unexpected failures: %v", err)
	}
	if len(report.LinkWarnings) != 1 || !strings.Contains(report.LinkWarnings[0], "spec.md:4:") || !strings.Contains(report.LinkWarnings[0], "HTTP 429") {
		t.Fatalf("unexpected warnings: %v", report.LinkWarnings)
	}
	want := []string{"HEAD " + blob, "GET https://raw.githubusercontent.com/team/app/0123456789012345678901234567890123456789/file.go",
		"HEAD https://example.org/missing", "HEAD https://example.org/busy", "HEAD https://example.org/ok", "GET https://example.org/ok"}
	if !slices.Equal(calls, want) {
		t.Fatalf("requests: %v", calls)
	}
}

func TestWebDestinations(t *testing.T) {
	for _, address := range []string{"127.0.0.1:80", "10.0.0.2:443", "169.254.169.254:80", "100.64.12.1:80", "[::1]:80", "[::ffff:192.168.1.1]:443"} {
		if publicAddress(address) {
			t.Errorf("unexpected public address: %s", address)
		}
	}
	if !publicAddress("1.1.1.1:443") {
		t.Fatal("expected public address")
	}
	for _, raw := range []string{"https:///no-host", "https://user:password@example.org", "file:///tmp/file", "javascript:alert(1)"} {
		if _, err := parseLink(raw); err == nil {
			t.Errorf("unexpected valid link %q", raw)
		}
	}
}

func TestWebFragmentsCheckedPerSection(t *testing.T) {
	const blob = "https://github.com/team/app/blob/0123456789012345678901234567890123456789/plan.md"
	project := fstest.MapFS{"spec.md": {Data: []byte(
		"[Task](" + blob + "#task-export-выгрузка)\n[Wrong](" + blob + "#task-email)\n" +
			"[Page](https://example.org/doc)\n[Section](https://example.org/doc#export)\n")}}
	client := &http.Client{Transport: webTransport(func(req *http.Request) (*http.Response, error) {
		data := ""
		if req.URL.Host == "raw.githubusercontent.com" {
			data = "## TASK-export. Выгрузка\n\n> ## TASK-email\n"
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
	})}
	report := &Report{}
	err := checkLinks(project, ".", report, func(targets []webTarget) map[webTarget]webResult {
		results := map[webTarget]webResult{}
		for _, target := range targets {
			results[target] = probeWeb(context.Background(), client, target)
		}
		return results
	})
	if err == nil || !strings.Contains(err.Error(), "missing Markdown heading #task-email") ||
		strings.Contains(err.Error(), "spec.md:1:") {
		t.Fatalf("unexpected heading check: %v", err)
	}
	if len(report.LinkWarnings) != 1 || !strings.Contains(report.LinkWarnings[0], "spec.md:4:") ||
		!strings.Contains(report.LinkWarnings[0], "verify fragment #export") {
		t.Fatalf("unverified fragment not reported: %v", report.LinkWarnings)
	}
}
