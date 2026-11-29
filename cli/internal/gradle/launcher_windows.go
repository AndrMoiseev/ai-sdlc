package gradle

import (
	"context"
	"os"
	"os/exec"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/childprocess"
)

const Wrapper = "gradlew.bat"

func Command(ctx context.Context, root, script, task string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "cmd.exe")
	childprocess.Configure(cmd)
	// cmd.exe parses quotes differently from CommandLineToArgvW. Keep shell
	// text constant; the init script path is quoted and the project is cmd.Dir.
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "SDD_GRADLE_INIT="+script, "SDD_GRADLE_TASK="+task)
	flags := ""
	if task == ":sddCollectMetrics" {
		flags = "--no-configuration-cache "
	}
	cmd.SysProcAttr.CmdLine = `cmd.exe /d /v:off /s /c "".\gradlew.bat" ` + flags + `--console=plain --no-configure-on-demand --init-script "%SDD_GRADLE_INIT%" "%SDD_GRADLE_TASK%""`
	return cmd
}
