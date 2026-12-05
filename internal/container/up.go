package container

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/jhrick/bop/internal/api"
	"github.com/jhrick/bop/internal/files"
)

func (s *containerService) Up(project *api.Project) error {
	normalizeProjectName(project)

	updateEnv(project)

	if err := installTemplates(project.ConfigDir); err != nil {
		return err
	}

	return s.up(*project)
}

func (s *containerService) up(project api.Project) error {
	cmd := exec.Command(
		"docker",
		"compose",
		"-f", filepath.Join(project.ConfigDir, "compose.yml"),
		"-p", project.Name,
		"up", "-d", "--build",
	)

	cmd.Env = project.Environment
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("execute Docker Compose: %w", err)
	}

	return nil
}

func normalizeProjectName(project *api.Project) {
	hash := sha256.Sum256([]byte(project.WorkingDir))
	suffix := fmt.Sprintf("%x", hash[:3])

	slug := strings.ToLower(project.Name)
	slug = strings.Trim(slug, "-_")

	if slug == "" {
		slug = "project"
	}

	project.Name = "bop-" + slug + "-" + suffix
	project.ContainerName = project.Name + "-harness"
}

func installTemplates(configDir string) error {
	if err := os.MkdirAll(configDir, os.ModePerm); err != nil {
		return fmt.Errorf("configuration folder cannot be create: %w", err)
	}

	configFiles := map[string]string{
		api.Dockerfile:  api.DockerfileTemplate,
		api.ComposeFile: api.ComposeTemplate,
	}

	for name, content := range configFiles {
		path := filepath.Join(configDir, name)

		fmt.Println(path)

		if err := files.WritePrivate(path, content); err != nil {
			if errors.Is(err, os.ErrExist) {
				continue
			}

			return fmt.Errorf("failed to write configuration files")
		}
	}

	return nil
}

func updateEnv(project *api.Project) {
	project.Environment = append(
		project.Environment,
		fmt.Sprintf("%s=%s", api.ProjectDir, project.Name),
		fmt.Sprintf("%s=%s", api.ContainerName, project.ContainerName),
	)
}
