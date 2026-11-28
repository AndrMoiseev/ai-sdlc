package modules

import (
	"context"
	"os/exec"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/childprocess"
)

const launcher = "gradlew.bat"

func gradleCommand(ctx context.Context, _, _ string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "cmd.exe")
	childprocess.Configure(cmd)
	// cmd.exe parses quotes differently from CommandLineToArgvW. Keep shell
	// text constant; the init script path is quoted and the project is cmd.Dir.
	cmd.SysProcAttr.CmdLine = `cmd.exe /d /v:off /s /c "".\gradlew.bat" --console=plain --no-configure-on-demand --init-script "%SDD_MODULES_INIT%" :sddCollectModuleDependencies"`
	return cmd
}
