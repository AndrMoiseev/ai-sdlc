package session

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

func Run(op string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("sdd agent "+op, flag.ContinueOnError)
	flags.SetOutput(stderr)
	var profile, parentModel, parentEffort string
	var call spec.AgentAction
	cwd := "."
	timeout := 30 * time.Second
	syntax := " ADDRESS"
	switch op {
	case "open-session":
		syntax = " --profile NAME [--role ROLE [--review R-N] [--lens LENS]] [--cwd DIR] [--parent-model ID] [--parent-effort LEVEL]"
		flags.StringVar(&call.Role, "role", "", "bind a specification worker to the active process")
		flags.StringVar(&call.Review, "review", "", "review ID for a reviewer or judge")
		flags.StringVar(&call.Lens, "lens", "", "consistency or simplicity")
		flags.StringVar(&profile, "profile", "", "Agent launch profile")
		flags.StringVar(&cwd, "cwd", cwd, "Agent working directory")
		flags.StringVar(&parentModel, "parent-model", "", "Observed parent model for inheritance")
		flags.StringVar(&parentEffort, "parent-effort", "", "Observed parent effort for the same model")
	case "send-assignment", "wait-session":
		syntax = " [--timeout DURATION] ADDRESS"
		if op == "send-assignment" {
			syntax = " [--previous A-N]" + syntax + " TEXT"
			flags.StringVar(&call.Previous, "previous", "", "supplement a previous report")
		}
		flags.DurationVar(&timeout, "timeout", timeout, "Herdr wait interval")
	case "inspect-session", "interrupt-session", "read-session-result", "close-session":
	default:
		return 2
	}
	flags.Usage = func() { fmt.Fprintln(flags.Output(), "Usage: sdd agent "+op+syntax) }
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	var result any
	var err error
	host := hcAdapter{runHC}
	if op == "open-session" {
		if profile == "" || flags.NArg() != 0 || call.Role == "" && (call.Review != "" || call.Lens != "") {
			flags.Usage()
			return 2
		}
		var project string
		project, err = agent.ProjectRoot(".")
		if err == nil {
			result, err = openSession(host, project, cwd, profile, parentModel, parentEffort, &call)
		}
	} else {
		n := 1
		if op == "send-assignment" {
			n = 2
		}
		if flags.NArg() != n || strings.TrimSpace(flags.Arg(0)) == "" || (n == 2 && strings.TrimSpace(flags.Arg(1)) == "") ||
			timeout < time.Millisecond || timeout > 24*time.Hour {
			flags.Usage()
			return 2
		}
		result, err = host.operate(op, flags.Arg(0), flags.Arg(1), timeout, &call)
	}
	msg := map[string]any{"ok": err == nil, "result": result}
	if ids := call.EventIDs(); len(ids) > 0 {
		msg["event_ids"] = ids
	}
	if op == "send-assignment" && call.Assignment != "" && len(call.EventIDs()) > 0 {
		delivery := map[string]any{"assignment_id": call.Assignment, "delivered": call.Delivered}
		if w, ok := result.(waitResult); ok {
			delivery["reason"], delivery["terminal"], delivery["ended"], delivery["status"] = w.Reason, w.Terminal, w.Ended, w.Status
		}
		msg["result"] = delivery
	}
	if err != nil {
		msg["message"] = err.Error()
	}
	if err := json.NewEncoder(stdout).Encode(msg); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err != nil {
		return 1
	}
	return 0
}
