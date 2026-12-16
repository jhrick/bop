package container

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	composego "github.com/compose-spec/compose-go/v2/cli"
	composeapi "github.com/docker/compose/v5/pkg/api"
	"github.com/moby/moby/client"

	"github.com/jhrick/bop/internal/api"
)

func (c *compose) create(ctx context.Context, project api.Project) (api.Container, error) {
	tmpl, err := LoadTemplates(project.ConfigDir)
	if err != nil {
		return api.Container{}, fmt.Errorf("load docker templates: %w", err)
	}

	if project.ContainerName == "" {
		project.ContainerName = project.Name
	}

	project.Templates = tmpl

	composeFile, err := stageTemplates(project)
	if err != nil {
		return api.Container{}, err
	}

	opts, err := composego.NewProjectOptions(
		[]string{composeFile},
		composego.WithName(project.Name),
		composego.WithWorkingDirectory(project.WorkDir),
		composego.WithOsEnv,
		composego.WithEnv(project.Env()),
	)
	if err != nil {
		return api.Container{}, fmt.Errorf("compose project options: %w", err)
	}

	proj, err := opts.LoadProject(ctx)
	if err != nil {
		return api.Container{}, fmt.Errorf("load compose project: %w", err)
	}

	service, ok := proj.Services["harness"]
	if !ok {
		return api.Container{}, fmt.Errorf("compose service %q not found", "harness")
	}

	if service.CustomLabels == nil {
		service.CustomLabels = make(map[string]string)
	}

	service.CustomLabels[composeapi.ProjectLabel] = proj.Name
	service.CustomLabels[composeapi.ServiceLabel] = service.Name
	service.CustomLabels[composeapi.VersionLabel] = composeapi.ComposeVersion

	proj.Services["harness"] = service

	upOptions := composeapi.UpOptions{
		Create: composeapi.CreateOptions{
			Build: &composeapi.BuildOptions{},
		},
	}

	if err := c.gateway.Up(ctx, proj, upOptions); err != nil {
		return api.Container{}, fmt.Errorf("compose up: %w", err)
	}

	containerID, err := c.lookupContainerID(ctx, project)
	if err != nil {
		return api.Container{}, err
	}

	return api.Container{
		ID:          containerID,
		Name:        service.ContainerName,
		ProjectName: proj.Name,
		WorkDir:     project.WorkDir,
	}, nil
}

func (c *compose) lookupContainerID(ctx context.Context, project api.Project) (string, error) {
	name := project.ContainerName

	summary, err := c.dockerCli.Client().ContainerInspect(ctx, name, client.ContainerInspectOptions{})
	if err != nil {
		return "", fmt.Errorf("inspect container %q: %w", name, err)
	}

	return summary.Container.ID, nil
}

func stageTemplates(project api.Project) (string, error) {
	dir := filepath.Join(project.ConfigDir, api.DefaultAppDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	if len(project.Templates.Dockerfile) > 0 {
		if err := os.WriteFile(filepath.Join(dir, "Dockerfile"), project.Templates.Dockerfile, 0o644); err != nil {
			return "", err
		}
	}

	composeFile := filepath.Join(dir, "compose.yml")
	if err := os.WriteFile(composeFile, project.Templates.ComposeYML, 0o644); err != nil {
		return "", err
	}

	return composeFile, nil
}
