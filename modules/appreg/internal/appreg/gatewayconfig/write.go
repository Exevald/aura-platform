package gatewayconfig

import (
	"os"
	"path/filepath"
)

func Write(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".modules-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := file.Chmod(0o644); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
