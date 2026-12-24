package herdr

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"io"
	"io/fs"
	"slices"
	"strings"
	"testing"
)

func TestFeedbackInputs(t *testing.T) {
	inputs := map[string]string{
		"modules.yaml": "broken: [",
		"spec.md":      "[source](../code.go)", "design.md": "design", "tasks.md": "tasks", "context.md": "context",
		"presentation.json": `{"slides":["one","two","../outside","one","sources"],"sources":"sources.json"}`,
		"one.json":          `{"body":{"kind":"cover","image":"cover.png"}}`,
		"two.json":          `{"body":{"kind":"cover","image":"../secret.png"}}`,
		"sources.json":      `[{"origin":"/project/data"}]`, "assets/cover.png": "\x89PNG\x00",
	}
	for _, tc := range []struct {
		file string
		want []string
	}{
		{"", nil},
		{"spec.md", []string{"spec.md", "design.md", "tasks.md", "context.md"}},
		{"modules.yaml", []string{"modules.yaml"}},
		{"presentation.json", []string{"presentation.json", "one.json", "two.json", "sources.json", "assets/cover.png"}},
	} {
		var read, saved []string
		snapshot, err := collectFeedback(tc.file, func(name string, limit int) ([]byte, error) {
			read = append(read, name)
			if limit <= 0 {
				t.Fatal("unexpected limit")
			}
			return []byte(inputs[name]), nil
		}, func(name string, data []byte) error {
			saved = append(saved, name)
			if string(data) != inputs[name] {
				t.Fatal("changed the file")
			}
			return nil
		})
		if err != nil || !slices.Equal(read, tc.want) || !slices.Equal(saved, tc.want) || len(snapshot.Files) != len(tc.want) {
			t.Fatalf("%q: read %v, saved %v, snapshot %+v, %v", tc.file, read, saved, snapshot, err)
		}
	}
}

func TestFeedbackDiagramCrop(t *testing.T) {
	const marker = "#12b5c8"
	ink := image.NewUniform(color.RGBA{0x12, 0xb5, 0xc8, 0xff})
	window := image.NewNRGBA(image.Rect(0, 0, 240, 150))
	canvas := image.Rect(36, 29, 195, 132)
	for _, border := range []int{3, 6} {
		draw.Draw(window, window.Bounds(), image.Black, image.Point{}, draw.Src)
		draw.Draw(window, canvas, ink, image.Point{}, draw.Src)
		inside := canvas.Inset(border)
		draw.Draw(window, inside, image.White, image.Point{}, draw.Src)
		picture, err := cropDiagram(window, marker)
		if err != nil || !picture.Bounds().In(inside) || !inside.Inset(3).In(picture.Bounds()) {
			t.Fatalf("expected only the diagram at border width %d, got %v", border, err)
		}
		if _, err := cropDiagram(window, "#124567"); err == nil {
			t.Fatal("accepted a frame from another request")
		}
		draw.Draw(window, image.Rect(95, 0, 130, 44), image.Black, image.Point{}, draw.Src)
		if _, err := cropDiagram(window, marker); err == nil {
			t.Fatal("accepted an obscured frame")
		}
		draw.Draw(window, image.Rect(4, 7, 18, 19), ink, image.Point{}, draw.Src)
		if _, err := cropDiagram(window, marker); err == nil {
			t.Fatal("accepted an ambiguous frame")
		}
	}
}

func TestFeedbackDiagramAttachment(t *testing.T) {
	png := []byte("local PNG content")
	yaml := []byte("basePackage: com.acme.shop")
	inputs := map[string][]byte{diagramImage: png, "modules.yaml": yaml}
	read := func(name string, limit int) ([]byte, error) { return inputs[name], nil }
	request := feedbackRequest{Title: "Проблема", Body: "Стрелки", Archive: true,
		Files: []feedbackFile{{diagramImage, len(png), digest(png)}}}
	var archive, picture bytes.Buffer
	check := func() {
		t.Helper()
		picture.Reset()
		out, err := request.build(read, &archive, &picture)
		var issue map[string]string
		if err != nil || !bytes.Equal(picture.Bytes(), png) || json.Unmarshal(out, &issue) != nil ||
			len(issue) != 2 || issue["body"] != request.Body {
			t.Fatalf("unexpected attachment or public payload: %s %v", out, err)
		}
	}
	check()
	if archive.Len() != 0 {
		t.Fatal("a PNG alone must not create an empty ZIP")
	}
	request.Files = append(request.Files, feedbackFile{"modules.yaml", len(yaml), digest(yaml)})
	check()
	z, err := zip.NewReader(bytes.NewReader(archive.Bytes()), int64(archive.Len()))
	if err != nil || len(z.File) != 1 || z.File[0].Name != "modules.yaml" {
		t.Fatalf("expected only modules.yaml in ZIP: %v", err)
	}
	inputs[diagramImage] = []byte("other PNG content")
	if _, err := request.build(read, io.Discard, io.Discard); err == nil {
		t.Fatal("accepted a different picture after preview")
	}
}

func TestFeedbackDraft(t *testing.T) {
	snapshot, err := collectFeedback("spec.md", func(name string, limit int) ([]byte, error) {
		switch name {
		case "spec.md":
			return []byte("черновик"), nil
		case "context.md":
			return nil, fs.ErrPermission
		default:
			return nil, fs.ErrNotExist
		}
	}, func(string, []byte) error { return nil })
	if err != nil || len(snapshot.Files) != 1 || snapshot.Files[0].Name != "spec.md" ||
		!slices.Equal(snapshot.Skipped, []string{"context.md"}) {
		t.Fatalf("draft: %+v, %v", snapshot, err)
	}
}

func TestFeedbackPublication(t *testing.T) {
	const document = "Документ\n~~~\n</details>\n@mention\n~~~"
	data := []byte(document)
	request := feedbackRequest{Title: "Проблема", Body: "Сообщение",
		Files: []feedbackFile{{"spec.md", len(data), digest(data)}}}
	read := func(name string, limit int) ([]byte, error) {
		if name != "spec.md" {
			t.Fatalf("unselected file %s", name)
		}
		return data, nil
	}
	var archive bytes.Buffer
	out, err := request.build(read, &archive, io.Discard)
	var issue map[string]string
	if err != nil || archive.Len() != 0 || json.Unmarshal(out, &issue) != nil || len(issue) != 2 ||
		issue["title"] != request.Title || !strings.Contains(issue["body"], "~~~~~~\n"+document+"\n~~~~~~") {
		t.Fatalf("inline: %s %v", out, err)
	}
	request.Archive = true
	out, err = request.build(read, &archive, io.Discard)
	if err != nil || json.Unmarshal(out, &issue) != nil || len(issue) != 2 || issue["body"] != request.Body {
		t.Fatalf("archive content leaked: %s %v", out, err)
	}
	z, err := zip.NewReader(bytes.NewReader(archive.Bytes()), int64(archive.Len()))
	if err != nil || len(z.File) != 1 || z.File[0].Name != "spec.md" {
		t.Fatalf("invalid ZIP: %v", err)
	}
	got, err := fs.ReadFile(z, "spec.md")
	if err != nil || string(got) != document {
		t.Fatalf("archive file: %s, %v", got, err)
	}
	data[0] = '!'
	if _, err := request.build(read, io.Discard, io.Discard); err == nil {
		t.Fatal("published a modified snapshot")
	}
	for _, name := range []string{"../spec.md", "state/journal.jsonl", "assets/../file.jpg", ".issue.json", "/tmp/foo.json"} {
		request.Files[0].Name = name
		if _, err := request.build(read, io.Discard, io.Discard); err == nil {
			t.Fatalf("accepted %s", name)
		}
	}
}
