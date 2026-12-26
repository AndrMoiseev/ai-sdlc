package herdr

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/childprocess"
)

const diagramImage = "diagram.png"
const diagramLimit = 10 << 20

var errDiagramFrame = errors.New("Не удалось выделить область схемы. Снимок не приложен. Откройте форму заново и оставьте вкладку активной.")

// Herdr captures a window, not an element. Keep that frame outside the set of
// selectable files, in a private directory, and discard it before returning.
func captureDiagram(dir, marker string) (feedbackFile, error) {
	tmp, err := os.MkdirTemp("", "sdd-frame-")
	if err != nil {
		return feedbackFile{}, errDiagramFrame
	}
	defer os.RemoveAll(tmp)
	path := filepath.Join(tmp, "frame.png")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "herdr-app", "shot", path)
	childprocess.Configure(cmd)
	if cmd.Run() != nil {
		return feedbackFile{}, errDiagramFrame
	}
	file, err := os.Open(path)
	if err != nil {
		return feedbackFile{}, errDiagramFrame
	}
	frame, err := png.Decode(file)
	file.Close()
	if err != nil {
		return feedbackFile{}, errDiagramFrame
	}
	picture, err := cropDiagram(frame, marker)
	if err != nil {
		return feedbackFile{}, err
	}
	var data bytes.Buffer
	if png.Encode(&data, picture) != nil || data.Len() > diagramLimit {
		return feedbackFile{}, errors.New("Не удалось подготовить PNG до 10 МБ. Уменьшите окно и откройте форму заново.")
	}
	dest := filepath.Join(dir, diagramImage)
	if err := os.WriteFile(dest, data.Bytes(), 0600); err != nil {
		os.Remove(dest)
		return feedbackFile{}, errors.New("Не удалось сохранить снимок схемы.")
	}
	return feedbackFile{diagramImage, data.Len(), digest(data.Bytes())}, nil
}

// Find the one solid frame painted for this request. A missing, obscured or
// ambiguous border must never result in a screenshot of a different view.
func cropDiagram(frame image.Image, marker string) (image.Image, error) {
	if !frameColor.MatchString(marker) {
		return nil, errDiagramFrame
	}
	rgb, _ := hex.DecodeString(marker[1:])
	var pixels []byte
	var stride int
	var crop func(image.Rectangle) image.Image
	switch img := frame.(type) {
	case *image.RGBA:
		pixels, stride, crop = img.Pix, img.Stride, img.SubImage
	case *image.NRGBA:
		pixels, stride, crop = img.Pix, img.Stride, img.SubImage
	default:
		return nil, errDiagramFrame
	}
	match := func(x, y int) bool {
		p := pixels[y*stride+x*4:]
		return p[0] == rgb[0] && p[1] == rgb[1] && p[2] == rgb[2] && p[3] == 255
	}
	var box image.Rectangle
	bounds := frame.Bounds()
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			if match(x, y) {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	closed := func(r image.Rectangle) bool {
		for x := r.Min.X; x < r.Max.X; x++ {
			if !match(x, r.Min.Y) || !match(x, r.Max.Y-1) {
				return false
			}
		}
		for y := r.Min.Y; y < r.Max.Y; y++ {
			if !match(r.Min.X, y) || !match(r.Max.X-1, y) {
				return false
			}
		}
		return true
	}
	// Allow for antialiasing and differences of one pixel between the sides.
	if box.Dx() < 32 || box.Dy() < 32 || !closed(box.Inset(1)) {
		return nil, errDiagramFrame
	}
	for box = box.Inset(2); box.Dx() >= 24 && box.Dy() >= 24; box = box.Inset(1) {
		if !closed(box) {
			return crop(box.Inset(2).Add(bounds.Min)), nil
		}
	}
	return nil, errDiagramFrame
}
