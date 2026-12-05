package setup

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf16"
)

// The inbox launcher still writes UTF-16LE when WSL_UTF8 is set.
func decodeWSLOutput(data []byte) string {
	if len(data)%2 == 0 && (bytes.HasPrefix(data, []byte{0xff, 0xfe}) || bytes.IndexByte(data, 0) >= 0) {
		data = bytes.TrimPrefix(data, []byte{0xff, 0xfe})
		units := make([]uint16, len(data)/2)
		for i := range units {
			units[i] = binary.LittleEndian.Uint16(data[2*i:])
		}
		return string(utf16.Decode(units))
	}
	return strings.TrimPrefix(strings.ToValidUTF8(string(data), "\uFFFD"), "\uFEFF")
}

// Host prerequisites are inspected without starting a VM or installing packages.
func hostProbe(argv ...string) (string, error) {
	path, err := exec.LookPath(argv[0])
	if err != nil {
		return "", err
	}
	argv[0] = path
	result, err := runProcess(os.TempDir(), 10*time.Second, append(os.Environ(), "WSL_UTF8=1"), argv)
	if err != nil {
		return "", err
	}
	if result.code != 0 {
		return "", fmt.Errorf("%s (exit %d): %s", path, result.code, strings.TrimSpace(result.stderr+" "+result.stdout))
	}
	output := strings.TrimSpace(result.stdout)
	if output == "" {
		return "", fmt.Errorf("%s returned no output", path)
	}
	return output, nil
}

// WSL prints the package and kernel versions on the first two lines. The
// labels are localized. Ubuntu or another user distribution is optional.
var wslVersionLine = regexp.MustCompile(`[:：]\s*([0-9]+\.[0-9]+\.[0-9]+(?:\.[0-9]+)?)(?:[-+][^\s]+)?\s*$`)

const virtualMachinePlatform = `$ErrorActionPreference='Stop'
$feature = Get-CimInstance Win32_OptionalFeature -Filter "Name='VirtualMachinePlatform'"
$computer = Get-CimInstance Win32_ComputerSystem
if ($feature.InstallState -ne 1) { 'Virtual Machine Platform is disabled' }
elseif (!$computer.HypervisorPresent) { 'Windows hypervisor is not running' }
else { 'enabled' }`

func checkDockerPrerequisite(id string, tool object, probe func(...string) (string, error), execute miseExecute) object {
	evidence := object{}
	row := object{"id": id, "title": id, "scope": tool["scope"], "required": true, "status": "failed", "evidence": evidence}
	var err error
	switch id {
	case "wsl2":
		row["title"] = "WSL 2 for Docker Desktop"
		err = checkWSL2(row, evidence, probe)
	case "docker-desktop":
		request := asString(tool["request"])
		row["title"], row["tool_request"] = "Docker Desktop with the Windows Docker CLI", request
		row["use_command"] = []string{"mise", "bootstrap", "packages", "use", "--global", request}
		pkg := strings.TrimPrefix(request, "winget:")
		var listing string
		listing, err = probe("winget.exe", "list", "--id", pkg, "--exact", "--source", "winget", "--disable-interactivity")
		if err == nil {
			if !slices.Contains(strings.Fields(listing), pkg) {
				err = fmt.Errorf("WinGet did not confirm installed package %s", pkg)
				break
			}
			evidence["package"] = pkg
			delete(row, "use_command")
			checkDockerCLI(row, execute)
			return row
		}
	case "qemu":
		_, arch := platform()
		row["title"] = "QEMU for Colima on Linux"
		evidence["output"], err = probe("qemu-system-"+arch, "--version")
		if err != nil {
			evidence["remedy"] = "Install the QEMU system emulator for the host architecture with the distribution package manager"
		}
	default:
		err = fmt.Errorf("unknown Docker prerequisite %s", id)
	}
	if err != nil {
		evidence["error"] = err.Error()
	} else {
		row["status"] = "satisfied"
	}
	return row
}

func checkDockerCLI(row object, execute miseExecute) {
	evidence := asObject(row["evidence"])
	if execute == nil {
		row["status"], evidence["error"] = "unverified", "Verify mise on PATH first"
		return
	}
	command := []string{"mise", "exec", "--", "docker", "--version"}
	evidence["command"] = command
	output, err := execute(command)
	switch {
	case err != nil:
		row["status"], evidence["error"] = "failed", commandMessage(err)
	case strings.TrimSpace(output) == "":
		row["status"], evidence["error"] = "failed", "mise exec -- docker --version returned no output"
	default:
		row["status"], evidence["docker_cli"] = "satisfied", strings.TrimSpace(output)
	}
}

func checkWSL2(row, evidence object, probe func(...string) (string, error)) error {
	output, err := probe("wsl.exe", "--version")
	if err != nil {
		row["use_command"] = []string{"wsl.exe", "--install", "--no-distribution"}
		return err
	}
	lines := strings.FieldsFunc(output, func(r rune) bool { return r == '\r' || r == '\n' })
	evidence["output"] = output
	if len(lines) < 2 {
		return errors.New("WSL did not report both package and kernel versions")
	}
	version := wslVersionLine.FindStringSubmatch(lines[0])
	kernel := wslVersionLine.FindStringSubmatch(lines[1])
	if len(version) == 0 || len(kernel) == 0 {
		return errors.New("could not verify WSL package and kernel versions")
	}
	row["version"], evidence["kernel_version"] = version[1], kernel[1]
	if compareVersions(version[1], "2.1.5") < 0 {
		row["use_command"] = []string{"wsl.exe", "--update"}
		return errors.New("Docker Desktop requires WSL 2.1.5 or later")
	}
	state, err := probe("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", virtualMachinePlatform)
	if err != nil {
		row["status"] = "unverified"
		return err
	}
	if state != "enabled" {
		return fmt.Errorf("%s: check Virtual Machine Platform and hardware virtualization, restart if needed, then recheck WSL 2", state)
	}
	evidence["virtual_machine_platform"] = state
	return nil
}
