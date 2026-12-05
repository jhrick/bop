package api

import _ "embed"

type ProjectLoadOptions struct {
	ProjectName string
	WorkingDir  string
	ConfigDir   string
}

type Project struct {
	Name          string
	ContainerName string
	WorkingDir    string
	ConfigDir     string

	Environment []string
}

type Container interface {
	Lifecycle
	ProjectLoader
}

type Lifecycle interface {
	Up(*Project) error
	Open(*Project) error
}

type ProjectLoader interface {
	LoadOpts(ProjectLoadOptions, []string) (Project, error)
}

//go:embed templates/Dockerfile
var DockerfileTemplate string

//go:embed templates/compose.yml
var ComposeTemplate string

const (
	ComposeFile = "compose.yml"
	Dockerfile  = "Dockerfile"
)
