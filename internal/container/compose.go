package container

import (
	"context"
	"fmt"
	"os"

	"github.com/docker/cli/cli/command"
	"github.com/docker/cli/cli/flags"
	composeapi "github.com/docker/compose/v5/pkg/api"
	composegw "github.com/docker/compose/v5/pkg/compose"

	"github.com/jhrick/bop/internal/api"
)

type compose struct {
	dockerCli command.Cli
	gateway   composeapi.Compose
}

var _ api.Lifecycle = (*compose)(nil)

func NewContainerService() (*compose, error) {
	dockerCli, err := command.NewDockerCli()
	if err != nil {
		return nil, fmt.Errorf("create docker cli: %w", err)
	}
	if err := dockerCli.Initialize(flags.NewClientOptions()); err != nil {
		return nil, fmt.Errorf("initialize docker cli: %w", err)
	}

	gateway, err := composegw.NewComposeService(
		dockerCli,
		composegw.WithOutputStream(os.Stdout),
		composegw.WithErrorStream(os.Stderr),
	)
	if err != nil {
		return nil, fmt.Errorf("create compose service: %w", err)
	}

	return &compose{
		dockerCli: dockerCli,
		gateway:   gateway,
	}, nil
}

func (l *compose) Create(ctx context.Context, project api.Project) (api.Container, error) {
	return l.create(ctx, project)
}

func (l *compose) Exec(ctx context.Context, project api.Project, target api.Container) (int, error) {
	return l.exec(ctx, project, target)
}
