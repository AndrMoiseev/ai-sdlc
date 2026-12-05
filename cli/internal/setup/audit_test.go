package setup

import (
	"errors"
	"slices"
	"testing"
)

func TestToolUpdatesRespectInstallationAndScope(t *testing.T) {
	global := object{"scope": "global", "status": "satisfied", "version": "0.13.10", "evidence": object{"provider": "uv"}}
	current := object{"scope": "global", "status": "satisfied", "version": "4.1.0", "evidence": object{"provider": "github:boyter/scc"}}
	missing := object{"scope": "global", "status": "failed", "evidence": object{"provider": "ripgrep-all"}}
	project := object{"scope": "project", "status": "satisfied", "version": "24.0.0", "evidence": object{"provider": "node"}}
	var calls int
	checkToolUpdates([]object{global, current, missing, project}, func(args []string) (string, error) {
		calls++
		switch {
		case slices.Equal(args, []string{"mise", "outdated", "--global", "--bump", "--json", "uv", "github:boyter/scc"}):
			return `{"uv":{"current":"0.13.10","latest":"0.13.12","requested":"0.13.10","bump":"0.13.12"}}`, nil
		case slices.Equal(args, []string{"mise", "outdated", "--no-global", "--bump", "--json", "node"}):
			return "", errors.New("source unavailable")
		default:
			t.Fatalf("unexpected lookup: %v", args)
			return "", nil
		}
	})
	if calls != 2 || global["suggested_version"] != "0.13.12" || global["suggested_request"] != "0.13.12" || current["suggested_version"] != nil ||
		missing["suggested_version"] != nil || project["release_error"] == nil || project["status"] != "satisfied" {
		t.Fatal(global, current, missing, project)
	}
}

func TestWSLOutputEncoding(t *testing.T) {
	for _, data := range [][]byte{[]byte("Я WSL"), {0x2f, 0x04, ' ', 0, 'W', 0, 'S', 0, 'L', 0}} {
		if got := decodeWSLOutput(data); got != "Я WSL" {
			t.Fatalf("decoded %q", got)
		}
	}
}

func TestWSL2Prerequisite(t *testing.T) {
	const ready = "Версия WSL: 2.1.5.0\r\r\nВерсия ядра: 5.15.146.1-2\r\r\n"
	for _, tc := range []struct {
		name, version, virtualization, status string
		checkPlatform                         bool
	}{
		{"ready without distro", ready, "enabled", "satisfied", true},
		{"virtualization disabled", ready, "Windows hypervisor is not running", "failed", true},
		{"platform query denied", ready, "", "unverified", true},
		{"old package", "WSL version: 2.1.4.0\nKernel version: 5.15.0", "", "failed", false},
		{"missing kernel", "WSL version: 2.3.0", "", "failed", false},
		{"launcher only", "", "", "failed", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkedPlatform := false
			row := checkDockerPrerequisite("wsl2", object{"scope": "system"}, func(args ...string) (string, error) {
				if slices.Equal(args, []string{"wsl.exe", "--version"}) && tc.version != "" {
					return tc.version, nil
				}
				if args[0] == "powershell.exe" {
					checkedPlatform = true
					if tc.virtualization != "" {
						return tc.virtualization, nil
					}
				}
				return "", errors.New("probe unavailable")
			}, nil)
			if row["status"] != tc.status || checkedPlatform != tc.checkPlatform {
				t.Fatal(row, checkedPlatform)
			}
		})
	}
}

func TestDockerDesktopRequiresInstalledPackageAndCLI(t *testing.T) {
	const pkg = "Docker.DockerDesktop"
	for _, tc := range []struct{ listing, cli, status string }{
		{"Docker Desktop  " + pkg + "  4.98.0", "Docker version 29.0.0", "satisfied"},
		{"Docker Desktop  " + pkg + "  4.98.0", "", "failed"},
		{pkg + "Beta", "Docker version 29.0.0", "failed"},
	} {
		row := checkDockerPrerequisite("docker-desktop", object{"scope": "bootstrap", "request": "winget:" + pkg}, func(args ...string) (string, error) {
			if !slices.Equal(args, []string{"winget.exe", "list", "--id", pkg, "--exact", "--source", "winget", "--disable-interactivity"}) {
				t.Fatalf("unexpected command %v", args)
			}
			return tc.listing, nil
		}, func(args []string) (string, error) {
			if !slices.Equal(args, []string{"mise", "exec", "--", "docker", "--version"}) {
				t.Fatalf("unexpected mise command %v", args)
			}
			if tc.cli == "" {
				return "", errors.New("docker missing")
			}
			return tc.cli, nil
		})
		if row["status"] != tc.status {
			t.Fatal(row)
		}
	}
}
