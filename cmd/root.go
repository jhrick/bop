package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jhrick/bop/internal/api"
	"github.com/jhrick/bop/internal/container"
)

type ProjectOptions struct {
	ProjectName string
	WorkDir     string
	ConfigDir   string
}

const (
	appName       = "bop"
	containerName = "harness"
)

func RootCommand() *cobra.Command {
	opts := ProjectOptions{}

	var version bool

	c := &cobra.Command{
		Use:   "bop [project-name]",
		Short: "Run OpenCode in isolated container.",
		Long:  "Launch OpenCode in a container using the current working directory as its workspace.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if version {
				fmt.Println(appName, "dev")
				return nil
			}

			if len(args) == 0 {
				return cmd.Help()
			}

			opts.buildProjectOptions(args)

			backend, err := container.NewContainerService()
			if err != nil {
				return err
			}

			project, err := opts.toProject(backend)
			if err != nil {
				return err
			}

			if err = backend.Up(&project); err != nil {
				return err
			}

			if err = backend.Open(&project); err != nil {
				return err
			}

			return nil
		},
	}

	c.Flags().BoolVarP(&version, "version", "v", false, "Show the Bop version information")

	return c
}

func (o *ProjectOptions) buildProjectOptions(args []string) error {
	if valid := container.IsValidProjectName(args[0]); !valid {
		return fmt.Errorf("invalid project name")
	}
	o.ProjectName = args[0]

	pwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}
	o.WorkDir = pwd

	configDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("the user configuration directory cannot be loaded: %w", err)
	}
	o.ConfigDir = configDir

	return nil
}

func (o *ProjectOptions) toProject(backend api.ProjectLoader) (api.Project, error) {
	loadOpts := api.ProjectLoadOptions{
		ProjectName: o.ProjectName,
		WorkingDir:  o.WorkDir,
		ConfigDir:   o.ConfigDir,
	}

	envs := os.Environ()
	envs = append(envs, o.envs()...)

	return backend.LoadOpts(loadOpts, envs)
}

func (o *ProjectOptions) envs() []string {
	return []string{
		fmt.Sprintf("%s=%s", api.ConfigDir, o.ConfigDir),
		fmt.Sprintf("%s=%d", api.UID, os.Geteuid()),
		fmt.Sprintf("%s=%d", api.GID, os.Getgid()),
	}
}
