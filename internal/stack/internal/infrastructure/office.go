package infrastructure

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/stack/internal/domain"
)

// LoadOffice reads and validates the office-wide stack stored in a state directory.
// @param dir the state directory that holds the office stack file
// @returns the stored stack, the zero value when the file does not exist, and an error when
// the file is unreadable or invalid.
func LoadOffice(dir string) (domain.OfficeStack, error) {
	var stack domain.OfficeStack
	data, err := os.ReadFile(filepath.Join(dir, officeStackFile))
	if os.IsNotExist(err) {
		return stack, nil
	}
	if err != nil {
		return stack, err
	}
	if err = json.Unmarshal(data, &stack); err != nil {
		return domain.OfficeStack{}, err
	}
	if err = stack.Validate(); err != nil {
		return domain.OfficeStack{}, err
	}
	return stack, nil
}

// SaveOffice writes the office-wide stack to a state directory, replacing the file
// atomically.
// @param dir the state directory
// @param stack the entries and revision to store
// @returns an error when encoding or writing fails.
func SaveOffice(dir string, stack domain.OfficeStack) error {
	data, err := json.Marshal(stack)
	if err != nil {
		return err
	}
	return shared.SaveFile(dir, officeStackFile, data)
}
