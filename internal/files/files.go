package files

import (
	"errors"
	"fmt"
	"os"
)

const (
	PrivateFilePerm os.FileMode = 0o600
)

func WritePrivate(path, content string) error {
	if err := os.WriteFile(path, []byte(content), PrivateFilePerm); err != nil {
		if errors.Is(err, os.ErrExist) {
			return nil
		}

		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
