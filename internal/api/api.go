package api

import (
	"context"
	_ "embed"
	"os"
	"path/filepath"
	"strconv"
)

const (
	DefaultAppDirName      = "bop"
	DefaultContainerSuffix = "harness"
)

type Templates struct {
	Dockerfile []byte
	ComposeYML []byte
}

type Project struct {
	Name          string
	WorkDir       string
	ConfigDir     string
	ContainerName string
	Templates     Templates
}

func (p Project) Env() []string {
	uid, gid := currentUserIDs()
	appDir := filepath.Join(p.ConfigDir, DefaultAppDirName)

	return []string{
		ProjectDir + "=" + p.WorkDir,
		ConfigDir + "=" + appDir,
		ContainerName + "=" + p.ContainerName,
		UID + "=" + strconv.Itoa(uid),
		GID + "=" + strconv.Itoa(gid),
	}
}

type Container struct {
	ID          string
	Name        string
	ProjectName string
	WorkDir     string
}

type Lifecycle interface {
	Compose
}

type Compose interface {
	Create(ctx context.Context, project Project) (Container, error)
	Exec(ctx context.Context, project Project, target Container) (int, error)
}

func currentUserIDs() (int, int) {
	return os.Getuid(), os.Getgid()
}
