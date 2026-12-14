package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jhrick/bop/internal/api"
	"github.com/jhrick/bop/internal/container"
)

func RootCommand() *cobra.Command {
	var version bool

	c := &cobra.Command{
		Use:   "bop [project-name]",
		Short: "Run OpenCode in isolated container.",
		Long:  "Launch OpenCode in a container using the current working directory as its workspace.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if version {
				fmt.Println("bop", "dev")
				return nil
			}

			if len(args) == 0 {
				return cmd.Help()
			}

			project, err := buildProject(args[0])
			if err != nil {
				return err
			}

			backend, err := container.NewContainerService()
			if err != nil {
				return err
			}

			ctx := cmd.Context()

			target, err := backend.Create(ctx, project)
			if err != nil {
				return err
			}

			exitCode, err := backend.Exec(ctx, project, target)
			if err != nil {
				return err
			}
			if exitCode != 0 {
				return fmt.Errorf("container command exited with status %d", exitCode)
			}

			return nil
		},
	}

	c.Flags().BoolVarP(&version, "version", "v", false, "Show the Bop version information")

	return c
}

func buildProject(projectName string) (api.Project, error) {
	if !isValidName(projectName) {
		return api.Project{}, fmt.Errorf("invalid project name")
	}

	workDir, err := os.Getwd()
	if err != nil {
		return api.Project{}, fmt.Errorf("failed to get working directory: %w", err)
	}

	workDir, err = filepath.EvalSymlinks(workDir)
	if err != nil {
		return api.Project{}, fmt.Errorf("resolve current directory: %w", err)
	}

	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		return api.Project{}, fmt.Errorf("the user configuration directory cannot be loaded: %w", err)
	}

	return api.Project{
		Name:          projectName,
		WorkDir:       workDir,
		ConfigDir:     userConfigDir,
		ContainerName: projectName + "-" + api.DefaultContainerSuffix,
	}, nil
}

func isValidName(name string) bool {
	if name == "" || strings.ContainsAny(name, " \t\n\r/\\") {
		return false
	}
	return true
}
