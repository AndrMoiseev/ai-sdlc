//go:build !windows

package modules

import (
	"context"
	"os/exec"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/childprocess"
)

const launcher = "gradlew"

func gradleCommand(ctx context.Context, wrapper, script string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, wrapper, "--console=plain", "--no-configure-on-demand", "--init-script", script, ":sddCollectModuleDependencies")
	childprocess.Configure(cmd)
	return cmd
}
