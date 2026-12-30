package apply

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

type taskBrief struct {
	Goal         string          `json:"goal"`
	Context      string          `json:"context"`
	Scope        string          `json:"scope"`
	Exclusions   string          `json:"exclusions"`
	Impact       string          `json:"impact"`
	Requirements []string        `json:"requirements"`
	Decisions    []string        `json:"decisions"`
	Evidence     []briefEvidence `json:"evidence"`
}

type briefEvidence struct {
	Criterion   string   `json:"criterion"`
	Required    []string `json:"required"`
	Observation string   `json:"observation"`
}

func (c *command) briefSources() (*spec.PlanSources, error) {
	return spec.ReadPlanSources(c.key.Project, c.Change, c.plan.Revision)
}

func (c *command) validateBrief(t *task, b *taskBrief) error {
	index, err := c.briefSources()
	if err != nil {
		return err
	}
	return b.validate(t.Covers, c.plan.Criteria, index, c.hasTestReports(t.Checks))
}

func (b *taskBrief) validate(covers []string, criteria map[string]string, index *spec.PlanSources, reports bool) error {
	if b == nil || blank(b.Goal) || blank(b.Context) || blank(b.Scope) || blank(b.Exclusions) || blank(b.Impact) {
		return invalid("brief requires goal, context, scope, exclusions and impact")
	}
	if len(b.Requirements) == 0 || b.Decisions == nil || len(b.Evidence) == 0 {
		return invalid("brief requires requirements, decisions (possibly []) and evidence")
	}
	requirements := map[string]bool{}
	for _, id := range b.Requirements {
		if requirements[id] || index.Requirements[id] == "" {
			return invalid("unknown or repeated requirement %q in brief", id)
		}
		requirements[id] = true
	}
	decisions := map[string]bool{}
	for _, id := range b.Decisions {
		if decisions[id] || index.Decisions[id] == "" {
			return invalid("unknown or repeated decision %q in brief", id)
		}
		decisions[id] = true
	}
	seen := map[string]bool{}
	for _, e := range b.Evidence {
		if seen[e.Criterion] || criteria[e.Criterion] == "" || len(e.Required) == 0 || blank(e.Observation) {
			return invalid("unknown, repeated or incomplete evidence obligation for %q", e.Criterion)
		}
		if owner := index.CriterionOwners[e.Criterion]; !requirements[owner] {
			return invalid("brief must cite the requirement %s containing %s", owner, e.Criterion)
		}
		modes := map[string]bool{}
		for _, mode := range e.Required {
			if modes[mode] || mode != "observation" && mode != "automated-test" {
				return invalid("unknown or repeated evidence mode %q for %s", mode, e.Criterion)
			}
			if mode != "observation" && !reports {
				return notReady("%s for %s requires a command with a test report", mode, e.Criterion)
			}
			modes[mode] = true
		}
		seen[e.Criterion] = true
	}
	for _, id := range covers {
		if !seen[id] {
			return invalid("brief lacks evidence obligations for %s", id)
		}
	}
	return nil
}

func briefDigest(b *taskBrief) string {
	return fmt.Sprintf("%x", sha256.Sum256(encode(b)))
}

func briefPath(digest string) (string, error) {
	if _, err := hex.DecodeString(digest); err != nil || len(digest) != 2*sha256.Size {
		return "", invalid("expected a SHA-256 brief digest")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(home) {
		return "", fmt.Errorf("expected an absolute home directory for task briefs")
	}
	return filepath.Join(home, ".sdd", "briefs", digest+".json"), nil
}

// Publish the completed document without replacing another version or
// exposing a partial file if the process stops before the journal commit.
func saveBrief(b *taskBrief) (string, error) {
	digest := briefDigest(b)
	path, err := briefPath(digest)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("expected a brief directory at %s", dir)
	}
	tmp, err := os.CreateTemp(dir, ".brief-")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(encode(b))
	if err = errors.Join(err, tmp.Close()); err != nil {
		return "", err
	}
	if err = os.Link(tmp.Name(), path); os.IsExist(err) {
		_, err = loadBrief(digest)
	}
	if err != nil {
		return "", err
	}
	return digest, nil
}

func loadBrief(digest string) (*taskBrief, error) {
	path, err := briefPath(digest)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("expected a regular brief file at %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return verifyBrief(digest, data)
}

func verifyBrief(digest string, data []byte) (*taskBrief, error) {
	if fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
		return nil, conflict("brief %s has changed on disk", digest)
	}
	return decode[*taskBrief](data)
}
