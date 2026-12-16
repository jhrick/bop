package container

import (
	"context"
	"fmt"
	"os"

	"github.com/docker/cli/cli/streams"
	composeapi "github.com/docker/compose/v5/pkg/api"

	"github.com/jhrick/bop/internal/api"
)

func (c *compose) exec(ctx context.Context, project api.Project, target api.Container) (int, error) {
	composeProject := target.ProjectName
	if composeProject == "" {
		composeProject = project.Name
	}

	c.dockerCli.SetIn(streams.NewIn(os.Stdin))

	opts := composeapi.RunOptions{
		Service:     "harness",
		Command:     []string{"opencode"},
		Environment: project.Env(),
		Interactive: true,
		Tty:         true,
	}

	exitCode, err := c.gateway.Exec(ctx, composeProject, opts)
	if err != nil {
		return exitCode, fmt.Errorf("compose exec opencode: %w", err)
	}

	return exitCode, nil
}
