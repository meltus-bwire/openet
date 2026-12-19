package domain

import (
	"regexp"
)

var IDPattern = regexp.MustCompile(`^ext-[a-z0-9][a-z0-9-]{0,39}$`)

type Extension struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Executable string   `json:"executable"`
	Args       []string `json:"args"`
}

type Registry map[string]Extension

// Kinds maps every adapter ID to its kind.
// @returns a new map of adapter ID to kind, empty when no adapters are registered.
func (registry Registry) Kinds() map[string]string {
	out := map[string]string{}
	for key, extension := range registry {
		out[key] = extension.Kind
	}
	return out
}
