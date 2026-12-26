package herdr

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unicode/utf8"
)

const feedbackUsage = "Usage: sdd herdr feedback prepare [FILE] [--diagram COLOR] | publish DIRECTORY"
const feedbackLimit = 25 << 20

var (
	feedbackDirectory = regexp.MustCompile(`^sdd-feedback-[0-9]+$`)
	frameColor        = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	slideFile         = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*\.json$`)
	assetFile         = regexp.MustCompile(`^assets/[a-z][a-z0-9-]*\.(svg|png|jpg)$`)
)

type feedbackFile struct {
	Name string `json:"name"`
	Size int    `json:"size"`
	Hash string `json:"hash"`
}

type feedbackSnapshot struct {
	Directory    string         `json:"directory"`
	Files        []feedbackFile `json:"files"`
	Skipped      []string       `json:"skipped,omitempty"`
	DiagramError string         `json:"diagramError,omitempty"`
}

// Feedback is the local bridge used by the three viewers. Herdr's exec has
// no stdin. The request body and file contents never travel in argv.
func Feedback(_ string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, feedbackUsage)
		return 0
	}
	prepare := len(args) == 1 && args[0] == "prepare"
	var arg, marker string
	if len(args) == 2 {
		arg = args[1]
		prepare = args[0] == "prepare" && filepath.IsAbs(arg) && isFeedbackSource(filepath.Base(arg))
	} else if len(args) == 4 {
		arg, marker = args[1], args[3]
		prepare = args[0] == "prepare" && filepath.IsAbs(arg) && filepath.Base(arg) == "modules.yaml" &&
			args[2] == "--diagram" && frameColor.MatchString(marker)
	}
	if !prepare && !(len(args) == 2 && args[0] == "publish" && feedbackDirectory.MatchString(arg)) {
		fmt.Fprintln(stderr, feedbackUsage)
		return 2
	}
	home, err := appHome()
	var result any
	if err == nil {
		cache := filepath.Join(home, "cache")
		if prepare {
			result, err = prepareFeedback(cache, arg, marker)
		} else {
			result, err = publishFeedback(filepath.Join(cache, arg))
		}
	}
	if err == nil {
		err = json.NewEncoder(stdout).Encode(result)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func isFeedbackSource(name string) bool {
	return name == "modules.yaml" || name == "spec.md" || name == "presentation.json"
}

func feedbackDocument(name string) bool {
	return isFeedbackSource(name) || name == "design.md" || name == "tasks.md" || name == "context.md" ||
		slideFile.MatchString(name) || assetFile.MatchString(name)
}

// Only the viewer's inputs are eligible. In particular, do not walk the
// project, follow links from Markdown, or include journals or saved questions.
func collectFeedback(source string, read func(string, int) ([]byte, error), save func(string, []byte) error) (feedbackSnapshot, error) {
	result := feedbackSnapshot{Files: []feedbackFile{}}
	if source == "" {
		return result, nil
	}
	queue := []string{source}
	if source == "spec.md" {
		queue = append(queue, "design.md", "tasks.md", "context.md")
	}
	remaining := feedbackLimit
	seen := map[string]bool{}
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		if seen[name] {
			continue
		}
		seen[name] = true
		if len(seen) > 1000 {
			return result, errors.New("Слишком много файлов для одного обращения.")
		}
		data, err := read(name, remaining)
		if source == "spec.md" && name != source && errors.Is(err, fs.ErrNotExist) {
			continue
		}
		image := strings.HasSuffix(name, ".png") || strings.HasSuffix(name, ".jpg")
		if err != nil || !image && (!utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0) {
			result.Skipped = append(result.Skipped, name)
			continue
		}
		if err := save(name, data); err != nil {
			return result, err
		}
		result.Files = append(result.Files, feedbackFile{name, len(data), digest(data)})
		remaining -= len(data)
		if source == "presentation.json" {
			queue = append(queue, presentationFiles(name, data)...)
		}
	}
	return result, nil
}

// Follow only the filename fields in the presentation schema. A malformed
// file can itself be attached when the viewer fails to open the presentation.
func presentationFiles(name string, data []byte) []string {
	if name == "presentation.json" {
		var manifest struct {
			Slides  []string `json:"slides"`
			Sources string   `json:"sources"`
		}
		if json.Unmarshal(data, &manifest) != nil {
			return nil
		}
		var files []string
		for _, id := range manifest.Slides {
			if slideFile.MatchString(id+".json") && !strings.EqualFold(id, "sources") && !strings.EqualFold(id, "presentation") {
				files = append(files, id+".json")
			}
		}
		if manifest.Sources == "sources.json" {
			files = append(files, manifest.Sources)
		}
		return files
	}
	if slideFile.MatchString(name) && name != "sources.json" {
		var slide struct {
			Body struct{ Kind, Image string } `json:"body"`
		}
		if json.Unmarshal(data, &slide) == nil && slide.Body.Kind == "cover" && assetFile.MatchString("assets/"+slide.Body.Image) {
			return []string{"assets/" + slide.Body.Image}
		}
	}
	return nil
}

func readFeedbackFile(dir, name string, limit int) ([]byte, error) {
	if strings.HasPrefix(name, "assets/") {
		info, err := os.Lstat(filepath.Join(dir, "assets"))
		if err != nil || !info.IsDir() {
			return nil, errors.New("Недоступен каталог иллюстраций.")
		}
	}
	path := filepath.Join(dir, name)
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > int64(limit) {
		return nil, errors.New("Нужен обычный файл в пределах лимита.")
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if len(data) > limit {
		return nil, errors.New("Превышен размер файлов.")
	}
	return data, err
}

func prepareFeedback(cache, file, marker string) (feedbackSnapshot, error) {
	if err := os.MkdirAll(cache, 0700); err != nil {
		return feedbackSnapshot{}, err
	}
	dir, err := os.MkdirTemp(cache, "sdd-feedback-")
	if err != nil {
		return feedbackSnapshot{}, err
	}
	source := ""
	if file != "" {
		source = filepath.Base(file)
	}
	snapshot, err := collectFeedback(source, func(name string, limit int) ([]byte, error) {
		return readFeedbackFile(filepath.Dir(file), name, limit)
	}, func(name string, data []byte) error {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		return os.WriteFile(path, data, 0600)
	})
	if err != nil {
		os.RemoveAll(dir)
		return feedbackSnapshot{}, err
	}
	snapshot.Directory = filepath.Base(dir)
	if marker != "" {
		picture, err := captureDiagram(dir, marker)
		if err != nil {
			snapshot.DiagramError = err.Error()
		} else {
			snapshot.Files = append([]feedbackFile{picture}, snapshot.Files...)
		}
	}
	return snapshot, nil
}
