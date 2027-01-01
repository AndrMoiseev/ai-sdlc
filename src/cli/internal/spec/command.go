package spec

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/herdr"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
)

func directory(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("expected a directory, not a symlink or file: %s", path)
	}
	return nil
}
func regularFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("expected regular file: %s", path)
	}
	return nil
}

func checkRoot(key processlog.Key, create bool) error {
	root := key.Project
	for _, part := range []string{"sdd", "changes", key.Change} {
		root = filepath.Join(root, part)
		if create {
			if err := os.Mkdir(root, 0755); err != nil && !os.IsExist(err) {
				return err
			}
		}
		if err := directory(root); err != nil {
			if !create && os.IsNotExist(err) {
				return nil
			}
			return err
		}
	}
	return nil
}

// Reject nulls and empty text even for optional fields. Omitting a field is
// distinct from supplying a value that cannot identify a question or stage.
func decode(raw []byte, out any) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '{' || !utf8.Valid(raw) {
		return invalid("expected one UTF-8 JSON object on stdin")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return invalid("%v", err)
	}
	if dec.Decode(new(any)) != io.EOF {
		return invalid("expected one JSON object")
	}
	dec = json.NewDecoder(bytes.NewReader(raw))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return invalid("%v", err)
		}
		if s, ok := tok.(string); tok == nil || ok && blank(s) {
			return invalid("omit absent fields, values cannot be null or blank")
		}
	}
	return nil
}

type command struct {
	op, version                                  string
	key                                          processlog.Key
	file, event, link, review, assignment, stage string
	events, links                                bool
	after                                        int64
	input                                        any
	caller                                       caller
}

var assignmentID = regexp.MustCompile(`^A-[1-9][0-9]*$`)
var reviewID = regexp.MustCompile(`^R-[1-9][0-9]*$`)

func (cmd *command) parse(args []string, stdin io.Reader) error {
	if cmd.op == "review" && len(args) > 0 && (args[0] == "start" || args[0] == "finish") {
		cmd.op += " " + args[0]
		args = args[1:]
	}
	flags := flag.NewFlagSet("sdd skill spec "+cmd.op, flag.ContinueOnError)
	if cmd.op != "open" {
		flags.StringVar(&cmd.key.Change, "change", "", "ID under sdd/changes")
	}
	if cmd.op == "read" || cmd.op == "open" {
		flags.StringVar(&cmd.file, "file", "", "path to spec.md")
	}
	switch cmd.op {
	case "read":
		flags.StringVar(&cmd.event, "event", "", "decision history J-N")
		flags.StringVar(&cmd.link, "link", "", "preview a project link with --file")
		flags.BoolVar(&cmd.links, "links", false, "list sections and their decision event IDs")
		flags.StringVar(&cmd.review, "review", "", "review R-N")
		flags.StringVar(&cmd.assignment, "assignment", "", "assignment A-N")
		flags.BoolVar(&cmd.events, "events", false, "all events in ascending order")
		flags.Int64Var(&cmd.after, "after", 0, "exclusive event cursor with --events")
	case "check":
		flags.StringVar(&cmd.stage, "stage", "", "completeness level: "+strings.Join(stages, "|"))
	case "start":
		cmd.input = &startRequest{}
	case "ask":
		cmd.input = &askRequest{}
	case "decide":
		cmd.input = &decideRequest{}
	case "progress":
		cmd.input = &progressRequest{}
	case "review start":
		cmd.input = &reviewRequest{}
	case "review finish":
		cmd.input = &reviewFinish{}
	case "report":
		flags.StringVar(&cmd.assignment, "assignment", "", "current assignment A-N")
		cmd.input = &agentReport{}
	case "finish":
		cmd.input = &finishRequest{}
	case "open", "review":
	default:
		return invalid("unknown operation")
	}
	var usage bytes.Buffer
	flags.SetOutput(&usage)
	flags.Usage = func() {
		args := "--change ID"
		switch cmd.op {
		case "open":
			args = "--file PATH"
		case "read":
			args = "(--change ID | --file PATH) [--links | --event J-N | --review R-N | --assignment A-N | --events [--after N] | --link TARGET]"
		case "check":
			args += " [--stage STAGE]"
		case "report":
			args += " --assignment A-N"
		case "review":
			args = "<start|finish> " + args
		}
		if cmd.input != nil || cmd.op == "review" {
			args += " < request.json"
		}
		fmt.Fprintln(&usage, "Usage: "+flags.Name()+" "+args)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return &failure{"help", usage.String()}
		}
		return invalid("%v", err)
	}
	if flags.NArg() != 0 || cmd.op == "review" || (cmd.file == "") == (cmd.key.Change == "") {
		return invalid("expected one change ID or a path to spec.md")
	}
	var empty, after bool
	flags.Visit(func(f *flag.Flag) { empty = empty || blank(f.Value.String()); after = after || f.Name == "after" })
	if empty || cmd.after < 0 || after && !cmd.events {
		return invalid("expected nonempty flags and --after N only with --events")
	}
	if cmd.stage != "" && !slices.Contains(stages, cmd.stage) {
		return invalid("unknown stage %q", cmd.stage)
	}
	if cmd.link != "" && cmd.file == "" {
		return invalid("--link needs --file")
	}
	if cmd.event != "" && !eventID.MatchString(cmd.event) || cmd.review != "" && !reviewID.MatchString(cmd.review) ||
		(cmd.assignment != "" || cmd.op == "report") && !assignmentID.MatchString(cmd.assignment) {
		return invalid("expected J-N, R-N or A-N")
	}
	selectors := 0
	for _, v := range []bool{cmd.event != "", cmd.link != "", cmd.review != "", cmd.assignment != "", cmd.events, cmd.links} {
		if v {
			selectors++
		}
	}
	if selectors > 1 {
		return invalid("choose only one selector")
	}
	cmd.key.Skill = skill
	var err error
	if cmd.file != "" {
		if filepath.Base(cmd.file) != "spec.md" {
			return invalid("expected a path to spec.md")
		}
		cmd.file, err = filepath.Abs(cmd.file)
		if err != nil {
			return err
		}
		root := filepath.Dir(cmd.file)
		parent := filepath.Dir(root)
		if filepath.Base(parent) == "changes" && filepath.Base(filepath.Dir(parent)) == "sdd" {
			cmd.key.Project, err = filepath.EvalSymlinks(filepath.Dir(filepath.Dir(parent)))
			cmd.key.Change = filepath.Base(root)
		}
	} else {
		if !changeID.MatchString(cmd.key.Change) || len(cmd.key.Change) > 64 {
			return invalid("expected lowercase-kebab-case change ID, at most 64 characters")
		}
		cmd.key.Project, err = filepath.Abs(".")
		if err == nil {
			cmd.key.Project, err = filepath.EvalSymlinks(cmd.key.Project)
		}
	}
	if err != nil {
		return err
	}
	if cmd.input != nil {
		raw, err := io.ReadAll(stdin)
		if err != nil {
			return invalid("%v", err)
		}
		return decode(raw, cmd.input)
	}
	return nil
}

func Run(op, version string, args []string, stdin io.Reader, stdout, stderr io.Writer, workerAt func(string) (string, error)) int {
	cmd := command{op: op, version: version, caller: currentCaller()}
	var result any
	var ids []int64
	err := cmd.parse(args, stdin)
	if err == nil {
		result, ids, err = cmd.execute(stderr, workerAt)
	}
	code := 0
	reply := object{"ok": err == nil}
	if result != nil {
		reply["result"] = result
	}
	if ids != nil {
		reply["event_ids"] = ids
	}
	if err != nil {
		var f *failure
		if !errors.As(err, &f) {
			f = &failure{"storage_failed", err.Error()}
		}
		if f.Code == "help" {
			fmt.Fprint(stdout, f.Message)
			return 0
		}
		code = 1
		if f.Code == "invalid_request" {
			code = 2
		}
		reply["error"] = f
	}
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(reply); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return code
}

func (cmd command) execute(stderr io.Writer, workerAt func(string) (string, error)) (any, []int64, error) {
	if cmd.op == "open" {
		var buf bytes.Buffer
		if err := herdr.OpenSpec(cmd.file, &buf, stderr); err != nil {
			return nil, nil, &failure{"external_failed", err.Error()}
		}
		var tab any
		if json.Unmarshal(buf.Bytes(), &tab) != nil {
			tab = strings.TrimSpace(buf.String())
		}
		if obj, ok := tab.(object); ok {
			if obj["tab"] != nil {
				tab = obj["tab"]
			} else if obj["address"] != nil {
				tab = obj["address"]
			}
		}
		return object{"tab": tab}, nil, nil
	}
	if cmd.key.Change != "" {
		if err := checkRoot(cmd.key, false); err != nil {
			return nil, nil, err
		}
	}
	if cmd.op == "read" {
		result, err := cmd.read()
		return result, nil, err
	}
	if cmd.op == "report" {
		if cmd.caller.terminal == "" {
			return nil, nil, conflict("report requires the assigned Herdr terminal")
		}
		name, err := workerAt(cmd.caller.terminal)
		if err != nil {
			return nil, nil, &failure{"external_failed", err.Error()}
		}
		if cmd.caller.worker != "" && cmd.caller.worker != name {
			return nil, nil, conflict("worker identity does not match Herdr")
		}
		cmd.caller.worker = name
	}
	db, err := processlog.Open(cmd.op == "start", true)
	if err != nil {
		return nil, nil, err
	}
	if db == nil {
		return nil, nil, missing("local history")
	}
	defer db.Close()
	if err := cmd.caller.identifyWorker(db, cmd.caller.session); err != nil {
		return nil, nil, err
	}
	var v *verification
	finish, _ := cmd.input.(*finishRequest)
	if cmd.op == "check" || finish != nil {
		p, err := load(db, cmd.key)
		if err != nil {
			return nil, nil, err
		}
		if err = p.authorize(cmd.caller, cmd.op); err != nil {
			return nil, nil, err
		}
		if finish != nil {
			if err = p.validateFinish(*finish); err != nil {
				return nil, nil, err
			}
		}
		if finish == nil || finish.Status == "completed" {
			v = p.verify(cmd.stage, checkWebLinks)
		}
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()
	p, err := load(tx, cmd.key)
	if err != nil {
		return nil, nil, err
	}
	if cmd.op != "report" {
		if err = p.authorize(cmd.caller, cmd.op); err != nil {
			return nil, nil, err
		}
	}
	a := newAction(tx, p, cmd.caller)
	count := len(p.decisions)
	result, err := cmd.write(a, v)
	if a.err != nil {
		return nil, nil, a.err
	}
	var f *failure
	if err != nil && (!errors.As(err, &f) || f.Code != "check_failed") {
		return nil, nil, err
	}
	if cmd.op == "start" {
		if err := checkRoot(cmd.key, true); err != nil {
			return nil, nil, err
		}
	}
	if commitErr := tx.Commit(); commitErr != nil {
		return nil, nil, commitErr
	}
	if cmd.op == "start" || len(p.decisions) > count {
		if err := exportProjection(db, cmd.key); err != nil {
			return result, a.ids, &failure{"projection_failed", err.Error()}
		}
	}
	return result, a.ids, err
}

func (cmd command) write(a *action, v *verification) (object, error) {
	if v != nil {
		result, err := a.recordCheck(v)
		if err != nil || cmd.op == "check" {
			return result, err
		}
		if a.err != nil {
			return nil, a.err
		}
	}
	switch input := cmd.input.(type) {
	case *startRequest:
		return a.start(cmd.caller, *input, cmd.version)
	case *askRequest:
		return a.ask(*input)
	case *decideRequest:
		return a.decide(*input)
	case *progressRequest:
		return a.progressTo(*input)
	case *reviewRequest:
		return a.startReview(*input)
	case *reviewFinish:
		return a.finishReview(*input)
	case *agentReport:
		return a.report(cmd.caller, cmd.assignment, *input)
	case *finishRequest:
		if err := a.validateFinish(*input); err != nil {
			return nil, err
		}
		return a.finish(*input)
	}
	return nil, invalid("unknown operation")
}
