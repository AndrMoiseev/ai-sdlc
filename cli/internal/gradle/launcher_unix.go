//go:build !windows

package gradle

import (
	"context"
	"os/exec"
	"path/filepath"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/childprocess"
)

const Wrapper = "gradlew"

func Command(ctx context.Context, root, script, task string) *exec.Cmd {
	args := []string{"--console=plain", "--no-configure-on-demand", "--init-script", script, task}
	if task == ":sddCollectMetrics" {
		args = append([]string{"--no-configuration-cache"}, args...)
	}
	cmd := exec.CommandContext(ctx, filepath.Join(root, Wrapper), args...)
	cmd.Dir = root
	childprocess.Configure(cmd)
	return cmd
}
