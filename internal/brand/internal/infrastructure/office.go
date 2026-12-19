package infrastructure

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/meltus-bwire/openet/internal/brand/internal/domain"
	"github.com/meltus-bwire/openet/internal/shared"
)

// LoadOffice reads and validates the office branding stored in a state directory.
// @param dir the state directory that holds office.json
// @returns the stored branding, the zero value when the file does not exist, and an error
// when the file is unreadable or invalid.
func LoadOffice(dir string) (domain.OfficeBrand, error) {
	var officeBrand domain.OfficeBrand
	data, err := os.ReadFile(filepath.Join(dir, fileOfficeJson))
	if os.IsNotExist(err) {
		return officeBrand, nil
	}
	if err != nil {
		return officeBrand, err
	}
	if err = json.Unmarshal(data, &officeBrand); err != nil {
		return domain.OfficeBrand{}, err
	}
	if !shared.KeyPattern.MatchString(officeBrand.Revision) {
		return domain.OfficeBrand{}, errors.New("invalid office revision")
	}
	if err = officeBrand.Brand.Validate(); err != nil {
		return domain.OfficeBrand{}, err
	}
	return officeBrand, nil
}

// SaveOffice writes the office branding to a state directory, replacing the file
// atomically.
// @param dir the state directory
// @param officeBrand the branding and revision to store
// @returns an error when encoding or writing fails.
func SaveOffice(dir string, officeBrand domain.OfficeBrand) error {
	data, err := json.Marshal(officeBrand)
	if err != nil {
		return err
	}
	return shared.SaveFile(dir, officeFile, data)
}
