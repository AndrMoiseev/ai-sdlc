package herdr

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/childprocess"
)

// A terminal address can be reused, including by a new agent in the same
// shell. Bind the tab to the process that opened it.
type openingAgent struct {
	Address string `json:"address"`
	Space   string `json:"space"`
	App     string `json:"app"`
	Created int64  `json:"created_ms"`
	PID     int    `json:"pid"`
}

func specTab(file, address string, info []byte) map[string]any {
	props := map[string]any{"file": file}
	tab := map[string]any{
		"mod": "sdd-spec2", "name": filepath.Base(filepath.Dir(file)), "props": props,
	}
	var terminal struct {
		Address    string
		State      string
		Created    int64 `json:"created_ms"`
		PID        int
		Foreground *struct{ PID int }
		Labels     map[string]string
		Status     struct{ App string }
	}
	if address != "" && json.Unmarshal(info, &terminal) == nil && terminal.Address == address && terminal.State == "live" {
		space := terminal.Labels["herdr.space"]
		if space != "" {
			tab["space"] = space
		}
		pid := terminal.PID
		if terminal.Foreground != nil {
			pid = terminal.Foreground.PID
		}
		if space != "" && terminal.Status.App != "" && terminal.Created > 0 && pid > 0 {
			props["agent"] = openingAgent{address, space, terminal.Status.App, terminal.Created, pid}
		}
	}
	return tab
}

// OpenSpec accepts a future spec.md. The tab reads drafts independently
// so a missing file or an unfinished edit cannot prevent it from opening.
func OpenSpec(file string, stdout, stderr io.Writer) error {
	address := os.Getenv("HC_TERMINAL_ID")
	var info []byte
	if address != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "hc", "--json", "get", "--", address)
		childprocess.Configure(cmd)
		var err error
		if info, err = cmd.Output(); err != nil {
			info = nil
			fmt.Fprintln(stderr, "Не удалось определить сессию Herdr. Вкладка откроется без чата.")
		}
	}
	params, err := json.Marshal(specTab(file, address, info))
	if err != nil {
		return err
	}
	cmd := exec.Command("herdr-app", "do", "tab.new", string(params))
	cmd.Stdout, cmd.Stderr = stdout, stderr
	return cmd.Run()
}
