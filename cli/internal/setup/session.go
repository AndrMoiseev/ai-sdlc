package setup

import (
	"errors"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/cli/internal/session"
)

func configureSession(args arguments) (object, error) {
	return configureSessionWith(".", args, session.Probe)
}

func configureSessionWith(root string, args arguments, probe func() (map[string]string, error)) (object, error) {
	project, err := projectDirectory(root, "expected project directory")
	if err != nil {
		return nil, err
	}
	_, _, settings, _, err := settingsFile(project)
	if err != nil {
		return nil, err
	}
	if settings == nil || jsonText(settings["schema_version"], false, nil) != "1" {
		return nil, errors.New("expected settings schema_version 1")
	}
	// Return the stored selection verbatim for compare-and-set. Validate the
	// requested replacement even when the stored adapter is no longer available.
	result := object{"project_root": project, "agent_session": settings["agent_session"]}
	if args.has("probe") {
		result["runtime"], err = probe()
		return result, err
	}
	if !args.has("request") {
		return result, nil
	}
	req, err := readJSON(args.value("request"))
	if err != nil {
		return nil, err
	}
	input := asObject(req)
	if !objectFields(input, "previous", "selection") {
		return nil, errors.New("session request requires previous and selection")
	}
	next := input["selection"]
	if next != nil {
		if _, err = agent.ParseSessionProfile(next); err != nil {
			return nil, err
		}
		if _, err = probe(); err != nil {
			return nil, err
		}
	}
	err = withLock(project, "configure agent session", func() error {
		path, _, settings, order, err := settingsFile(project)
		if err != nil {
			return err
		}
		if settings == nil || jsonText(settings["schema_version"], false, nil) != "1" {
			return errors.New("expected settings schema_version 1")
		}
		if !equal(input["previous"], settings["agent_session"]) {
			return errors.New("agent session settings changed; inspect again")
		}
		if equal(next, settings["agent_session"]) {
			return nil
		}
		if next == nil {
			delete(settings, "agent_session")
		} else {
			settings["agent_session"] = next
		}
		return replaceFile(path, []byte(jsonText(settings, true, order)+"\n"))
	})
	result["agent_session"] = next
	return result, err
}
