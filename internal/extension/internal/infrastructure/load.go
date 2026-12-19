package infrastructure

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/meltus-bwire/openet/internal/extension/internal/domain"
)

// Load reads and validates the adapter definitions file.
// @param file the absolute path of a JSON array of adapter definitions
// @returns the adapters by ID, and an error when the path is relative, the file is
// unreadable or malformed, or a definition is invalid or duplicated.
func Load(file string) (domain.Registry, error) {
	if !filepath.IsAbs(file) {
		return nil, errors.New("provide an absolute path to your trusted adapters file")
	}
	otherFile, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer otherFile.Close()
	var defs []domain.Extension
	dec := json.NewDecoder(io.LimitReader(otherFile, maximumAdaptersKibibytes<<kibibyteShift))
	dec.DisallowUnknownFields()
	if dec.Decode(&defs) != nil || dec.Decode(new(any)) != io.EOF {
		return nil, errors.New("expected a JSON array of adapter definitions")
	}
	result := domain.Registry{}
	for _, extension := range defs {
		if !domain.IDPattern.MatchString(extension.ID) || result[extension.ID].ID != "" || !slices.Contains([]string{argumentProvider, argumentRuntime, argumentReview, argumentForge, argumentDeploy}, extension.Kind) || !filepath.IsAbs(extension.Executable) {
			return nil, fmt.Errorf("invalid or duplicate adapter %q", extension.ID)
		}
		info, err := os.Stat(extension.Executable)
		if err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("missing adapter executable for %s", extension.ID)
		}
		result[extension.ID] = extension
	}

	return result, nil
}
