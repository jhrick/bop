package container

import (
	"fmt"
	"os/exec"

	"github.com/jhrick/bop/internal/api"
)

type containerService struct{}

func NewContainerService() (api.Container, error) {
	if err := ensureDocker(); err != nil {
		return &containerService{}, err
	}

	return &containerService{}, nil
}

func ensureDocker() error {
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("docker not found: %w", err)
	}

	if err := exec.Command("docker", "compose", "version").Run(); err != nil {
		return fmt.Errorf("compose unavailable: %w", err)
	}

	if err := exec.Command("docker", "info").Run(); err != nil {
		return fmt.Errorf("docker daemon unavailable: %w", err)
	}

	return nil
}

func (s *containerService) LoadOpts(loadOptions api.ProjectLoadOptions, envs []string) (api.Project, error) {
	return api.Project{
		Name:        loadOptions.ProjectName,
		WorkingDir:  loadOptions.WorkingDir,
		ConfigDir:   loadOptions.ConfigDir,
		Environment: envs,
	}, nil
}
