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

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/childprocess"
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

func fileTab(mod, name, file, stack, address string, info []byte) map[string]any {
	props := map[string]any{"file": file}
	if stack != "" {
		props["stack"] = stack
	}
	tab := map[string]any{"mod": mod, "name": name, "props": props}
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
	return openTab("sdd-spec", filepath.Base(filepath.Dir(file)), file, "", stdout, stderr)
}

func OpenModules(stack, file string, stdout, stderr io.Writer) error {
	return openTab("sdd-modules", "Модули · "+filepath.Base(filepath.Dir(file)), file, stack, stdout, stderr)
}

func openTab(mod, name, file, stack string, stdout, stderr io.Writer) error {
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
			fmt.Fprintln(stderr, "Не удалось определить сессию Herdr. Вкладка откроется в текущем пространстве.")
		}
	}
	params, err := json.Marshal(fileTab(mod, name, file, stack, address, info))
	if err != nil {
		return err
	}
	cmd := exec.Command("herdr-app", "do", "tab.new", string(params))
	cmd.Stdout, cmd.Stderr = stdout, stderr
	return cmd.Run()
}
