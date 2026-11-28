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
	if err2 := file.Chmod(0o644); err2 != nil {
		_ = file.Close()
		return err2
	}
	if _, err2 := file.Write(data); err2 != nil {
		_ = file.Close()
		return err2
	}
	if err2 := file.Close(); err2 != nil {
		return err2
	}
	return os.Rename(file.Name(), path)
}
