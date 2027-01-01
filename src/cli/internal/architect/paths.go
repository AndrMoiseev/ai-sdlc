package architect

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type auditPaths struct {
	Root      string `json:"-"`
	ID        string `json:"id"`
	AuditDir  string `json:"audit_dir"`
	Report    string `json:"report"`
	StatusDir string `json:"status_dir"`
}

var auditDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}-\d{2}-\d{2}(?:\.\d{1,6})?Z$`)

// The checkout path separates different clones and worktrees without tying
// an audit to a particular commit. All commands run in the original checkout.
func projectStorage(root string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return "", fmt.Errorf("expected an absolute home directory for SDD audits")
	}
	home, err = resolve(home)
	if err != nil {
		return "", err
	}
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(root)))
	base := filepath.Join(home, ".sdd", "architect", key)
	if within(base, root) {
		return "", fmt.Errorf("user audit storage must be outside the project")
	}
	return base, nil
}

func resolveAuditPaths(root, id string) (auditPaths, error) {
	root, err := resolve(root)
	if err != nil {
		return auditPaths{}, err
	}
	base, err := projectStorage(root)
	if err != nil {
		return auditPaths{}, err
	}
	if id == "" {
		id = time.Now().UTC().Format("2006-01-02T15-04-05.000000Z")
	}
	if _, err := time.Parse("2006-01-02T15-04-05.999999Z", id); err != nil || !auditDate.MatchString(id) || strings.HasPrefix(id, "0000-") {
		return auditPaths{}, fmt.Errorf("invalid audit ID, expected UTC YYYY-MM-DDTHH-mm-ss[.ffffff]Z")
	}
	paths := auditPaths{
		Root: root, ID: id, StatusDir: base, AuditDir: filepath.Join(base, "audits", id),
		Report: filepath.Join(root, "memory", "tech-debt", "audits", id, "report.md"),
	}
	for _, path := range []string{paths.AuditDir, paths.Report} {
		actual, err := resolve(path)
		if err != nil {
			return auditPaths{}, err
		}
		if actual != path {
			return auditPaths{}, fmt.Errorf("audit path redirected by a symlink: %s", path)
		}
	}
	return paths, nil
}

func auditDirectory(root, path string) (auditPaths, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return auditPaths{}, err
	}
	paths, err := resolveAuditPaths(root, filepath.Base(path))
	if err != nil {
		return auditPaths{}, err
	}
	if path != paths.AuditDir {
		return auditPaths{}, fmt.Errorf("use the user audit directory returned by sdd skill architect audit-paths for this project")
	}
	return paths, nil
}

// Evidence and policy extracts may live in a subdirectory of this audit.
func auditFile(root, path string) (string, error) {
	base, err := projectStorage(root)
	if err != nil {
		return "", err
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(filepath.Join(base, "audits"), path)
	if err != nil || !filepath.IsLocal(relative) {
		return "", fmt.Errorf("write files inside this project's user audit directory")
	}
	id, _, found := strings.Cut(relative, string(filepath.Separator))
	if !found {
		return "", fmt.Errorf("expected a file inside a timestamped audit")
	}
	if _, err := resolveAuditPaths(root, id); err != nil {
		return "", err
	}
	actual, err := resolve(path)
	if err != nil {
		return "", err
	}
	if actual != path {
		return "", fmt.Errorf("audit file redirected by a symlink: %s", path)
	}
	return path, nil
}

func collectionPaths(root, path string) (auditPaths, error) {
	if filepath.Base(path) != "collection.json" {
		return auditPaths{}, fmt.Errorf("select collection.json in its audit directory")
	}
	paths, err := auditDirectory(root, filepath.Dir(path))
	if err != nil {
		return auditPaths{}, err
	}
	actual, err := resolve(path)
	if err != nil {
		return auditPaths{}, err
	}
	if actual != filepath.Join(paths.AuditDir, "collection.json") {
		return auditPaths{}, fmt.Errorf("collection.json must stay in the selected audit")
	}
	return paths, nil
}
