package container

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jhrick/bop/internal/api"
)

//go:embed templates/Dockerfile templates/compose.yml
var embeddedTemplates embed.FS

// LoadTemplates returns user-customized templates from configDir when present,
// falling back to the embedded defaults in the binary.
func LoadTemplates(configDir string) (api.Templates, error) {
	dockerfile, err := loadTemplateFile(configDir, "Dockerfile", "templates/Dockerfile")
	if err != nil {
		return api.Templates{}, err
	}

	composeYML, err := loadTemplateFile(configDir, "compose.yml", "templates/compose.yml")
	if err != nil {
		return api.Templates{}, err
	}

	return api.Templates{
		Dockerfile: dockerfile,
		ComposeYML: composeYML,
	}, nil
}

func loadTemplateFile(configDir, fileName, embeddedPath string) ([]byte, error) {
	if configDir != "" {
		customPath := filepath.Join(configDir, fileName)
		data, err := os.ReadFile(customPath)
		if err == nil {
			return data, nil
		}
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("read config template %s: %w", customPath, err)
		}
	}

	data, err := embeddedTemplates.ReadFile(embeddedPath)
	if err != nil {
		return nil, fmt.Errorf("read embedded template %s: %w", embeddedPath, err)
	}

	return data, nil
}
