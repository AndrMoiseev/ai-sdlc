package herdr

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/childprocess"
)

type feedbackRequest struct {
	Title   string         `json:"title"`
	Body    string         `json:"body"`
	Files   []feedbackFile `json:"files"`
	Archive bool           `json:"archive"`
}

type feedbackResult struct {
	URL     string `json:"url"`
	Archive string `json:"archive,omitempty"`
	Diagram string `json:"diagram,omitempty"`
}

// Only the returned payload goes to GitHub. Neither local attachment, nor
// its path, is ever embedded in the issue.
func (r feedbackRequest) build(read func(string, int) ([]byte, error), archive, diagram io.Writer) ([]byte, error) {
	if strings.TrimSpace(r.Title) == "" || strings.TrimSpace(r.Body) == "" {
		return nil, errors.New("Заполните текст обращения.")
	}
	var bundle *zip.Writer
	var body strings.Builder
	body.WriteString(r.Body)
	remaining := feedbackLimit
	for _, f := range r.Files {
		limit := remaining
		if f.Name == diagramImage {
			limit = diagramLimit
		} else if !feedbackDocument(f.Name) {
			return nil, errors.New("Недопустимое имя файла в обращении.")
		}
		data, err := read(f.Name, limit)
		if err != nil || len(data) != f.Size || digest(data) != f.Hash {
			return nil, fmt.Errorf("Копия %s изменилась. Откройте форму заново.", f.Name)
		}
		if f.Name == diagramImage {
			if _, err := diagram.Write(data); err != nil {
				return nil, err
			}
			continue
		}
		remaining -= len(data)
		if r.Archive {
			if bundle == nil {
				bundle = zip.NewWriter(archive)
			}
			entry, err := bundle.Create(f.Name)
			if err != nil {
				return nil, err
			}
			if _, err := entry.Write(data); err != nil {
				return nil, err
			}
			continue
		}
		if assetFile.MatchString(f.Name) {
			return nil, errors.New("Для иллюстраций выберите ZIP.")
		}
		// Keep even Markdown documents with fenced code and HTML literal.
		fence := "~~~"
		for bytes.Contains(data, []byte(fence)) {
			fence += fence
		}
		fmt.Fprintf(&body, "\n\n<details><summary>%s</summary>\n\n%s\n%s\n%s\n\n</details>", f.Name, fence, data, fence)
	}
	if bundle != nil {
		if err := bundle.Close(); err != nil {
			return nil, err
		}
	}
	if body.Len() > 65000 {
		return nil, errors.New("Слишком длинное обращение. Сократите текст или выберите ZIP.")
	}
	return json.Marshal(map[string]string{"title": r.Title, "body": body.String()})
}

func publishFeedback(dir string) (feedbackResult, error) {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return feedbackResult{}, errors.New("Каталог обращения недоступен.")
	}
	raw, err := readFeedbackFile(dir, ".issue.json", 1<<20)
	var request feedbackRequest
	if err != nil || json.Unmarshal(raw, &request) != nil {
		return feedbackResult{}, errors.New("Не удалось прочитать обращение.")
	}
	var archive, diagram bytes.Buffer
	payload, err := request.build(func(name string, limit int) ([]byte, error) {
		return readFeedbackFile(dir, name, limit)
	}, &archive, &diagram)
	if err != nil {
		return feedbackResult{}, err
	}
	var result feedbackResult
	if archive.Len() > feedbackLimit {
		return result, errors.New("ZIP больше 25 МБ. Исключите часть файлов.")
	}
	result.Archive, err = saveAttachment(&archive, "zip")
	if err == nil {
		result.Diagram, err = saveAttachment(&diagram, "png")
	}
	if err == nil {
		result.URL, err = createIssue(payload)
	}
	if err != nil {
		for _, path := range []string{result.Archive, result.Diagram} {
			if path != "" {
				os.Remove(path)
			}
		}
		return feedbackResult{}, err
	}
	return result, nil
}

func saveAttachment(data *bytes.Buffer, ext string) (string, error) {
	if data.Len() == 0 {
		return "", nil
	}
	file, err := os.CreateTemp("", "sdd-feedback-*."+ext)
	if err != nil {
		return "", err
	}
	_, writeErr := data.WriteTo(file)
	if err := file.Close(); writeErr != nil || err != nil {
		os.Remove(file.Name())
		return "", errors.New("Не удалось сохранить " + strings.ToUpper(ext) + ".")
	}
	return file.Name(), nil
}

const feedbackRepo = "AndrMoiseev/ai-sdlc"

var feedbackURL = regexp.MustCompile(`^https://github\.com/` + feedbackRepo + `/issues/[0-9]+$`)

func createIssue(payload []byte) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gh", "api", "--hostname", "github.com",
		"repos/"+feedbackRepo+"/issues", "--method", "POST", "--input", "-", "--jq", ".html_url")
	childprocess.Configure(cmd)
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1")
	out, err := cmd.Output()
	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New("Установите GitHub CLI и выполните gh auth login.")
	}
	url := strings.TrimSpace(string(out))
	if err != nil || !feedbackURL.MatchString(url) {
		return "", errors.New("Нет подтверждения от GitHub. Проверьте список Issues и авторизацию gh перед повтором.")
	}
	return url, nil
}
