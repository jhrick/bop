package container

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/jhrick/bop/internal/api"
)

func (s *containerService) Open(project *api.Project) error {
	return s.open(*project)
}

func (s *containerService) open(project api.Project) error {
	cmd := exec.Command(
		"docker",
		"compose",
		"-f", filepath.Join(project.ConfigDir, "compose.yml"),
		"-p", project.Name,
		"exec", "-it", project.ContainerName, "opencode",
	)

	cmd.Env = project.Environment
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if exitError, ok := errors.AsType[*exec.ExitError](err); ok {
			return fmt.Errorf("OpenCode exited with status %d", exitError.ExitCode())
		}

		return fmt.Errorf("execute OpenCode: %w", err)
	}

	return nil
}
