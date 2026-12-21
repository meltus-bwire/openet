package infrastructure

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/meltus-bwire/openet/internal/review/internal/domain"
)

const maximumDefinitionsBytes = 1 << 20

// ReadDefinitions reads the reviewer definitions file.
// @param file the absolute path of a JSON array of reviewer definitions
// @returns the definitions as written, and an error when the path is relative or the file is
// unreadable, too large or not a JSON array of definitions with known fields only.
func ReadDefinitions(file string) ([]domain.Definition, error) {
	if !filepath.IsAbs(file) {
		return nil, errors.New("provide an absolute path to your trusted reviewers file")
	}
	source, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer source.Close()
	var definitions []domain.Definition
	decoder := json.NewDecoder(io.LimitReader(source, maximumDefinitionsBytes))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&definitions) != nil || decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("expected a JSON array of reviewer definitions")
	}
	return definitions, nil
}
