package domain

import (
	"errors"
	"fmt"
	"strings"

	"github.com/meltus-bwire/openet/internal/shared"
)

type OfficeEntry struct {
	Technology
	ID    string `json:"id"`
	Grant bool   `json:"grant,omitempty"`
}

type OfficeStack struct {
	Revision string        `json:"revision"`
	Entries  []OfficeEntry `json:"entries"`
}

// Check validates a technology that applies to every project in the office.
// @returns an error when the technology is invalid, refers to project files that other
// projects may not have, or grants services it does not define.
func (entry OfficeEntry) Check() error {
	if err := entry.Technology.Check(); err != nil {
		return err
	}
	if Markdown(entry.Documentation) || len(entry.Skills) > 0 {
		return errors.New("an office entry applies to every project, so use an HTTPS documentation URL and no skill files")
	}
	if entry.Grant && !entry.External() {
		return errors.New("add a domain, MCP server or credential reference before allowing services")
	}
	return nil
}

// Validate checks a stored office stack.
// @returns an error when the revision or an entry is invalid, an ID repeats or there are
// too many entries.
func (stack OfficeStack) Validate() error {
	if len(stack.Entries) == 0 && stack.Revision == "" {
		return nil
	}
	if !shared.KeyPattern.MatchString(stack.Revision) || len(stack.Entries) > maximumOfficeEntries {
		return errors.New("invalid office stack")
	}
	seen := map[string]bool{}
	for _, entry := range stack.Entries {
		if !shared.KeyPattern.MatchString(entry.ID) || seen[entry.ID] {
			return errors.New("invalid office stack entry")
		}
		seen[entry.ID] = true
		if err := entry.Check(); err != nil {
			return fmt.Errorf("office stack entry %s: %w", entry.Name, err)
		}
	}
	return nil
}

// Same reports whether two technologies are the same product at the same version.
// @param other the technology to compare with
// @returns true when name and category match without regard to case and the versions are
// equal.
func (technology Technology) Same(other Technology) bool {
	return strings.EqualFold(technology.Name, other.Name) && strings.EqualFold(technology.Category, other.Category) && technology.Version == other.Version
}
