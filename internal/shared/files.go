package shared

import (
	"os"
	"path/filepath"
)

// SaveFile writes a file through a synced temporary file and an atomic rename.
// @param folder the directory
// @param name the file name
// @param data the content
// @returns an error when the temporary file cannot be written, synced or renamed.
func SaveFile(folder, name string, data []byte) error {
	file, err := os.CreateTemp(folder, ".pending-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(data); err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(folder, name))
}
