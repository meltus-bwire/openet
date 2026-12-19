package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	environmentapi "github.com/meltus-bwire/openet/internal/environment/api"

	extensionapi "github.com/meltus-bwire/openet/internal/extension/api"
)

const (
	maximumCPUs      = 64
	minimumMemoryMiB = 512
	maximumMemoryMiB = 65536
)

var errLimits = fmt.Errorf("use 1–%d CPUs and %d–%d MiB, or zero for runtime defaults", maximumCPUs, minimumMemoryMiB, maximumMemoryMiB)

type Sandbox struct {
	Reuse       bool   `json:"reuse,omitempty"`
	Machine     string `json:"machine,omitempty"`
	Mode        string `json:"mode"`
	Network     string `json:"network"`
	CPU         int    `json:"cpus"`
	Memory      int    `json:"memory"`
	Keep        bool   `json:"keep"`
	Permissions string `json:"permissions,omitempty"`
}

// UnmarshalJSON decodes sandbox settings, reading the permission mode from the key used
// by saved state written before providers were described by a catalog.
// @param data the JSON object
// @returns an error when the JSON is malformed.
func (sandbox *Sandbox) UnmarshalJSON(data []byte) error {
	type plain Sandbox
	var decoded struct {
		plain
		Earlier string `json:"claudePermissions"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*sandbox = Sandbox(decoded.plain)
	if sandbox.Permissions == "" {
		sandbox.Permissions = decoded.Earlier
	}
	return nil
}

// Check validates the sandbox settings on their own.
// @returns an error describing the first invalid combination, or nil when the settings
// are valid.
func (sandbox Sandbox) Check() error {
	definition, known := environmentapi.Lookup(sandbox.Mode)
	if sandbox.Reuse && (!definition.Reuse || sandbox.Keep) {
		return errors.New("dedicated machines need an environment that supports them, in edit mode without retention")
	}
	configured := sandbox.Network != "" || sandbox.CPU != 0 || sandbox.Memory != 0 || sandbox.Keep
	if !known {
		if extensionapi.IDPattern.MatchString(sandbox.Mode) && !configured {
			return nil
		}
		return errors.New("unknown execution mode")
	}
	if !definition.Isolated {
		if configured {
			return errors.New(definition.Label + " execution cannot enforce sandbox options")
		}
		return nil
	}
	if !definition.Offers(sandbox.Network) {
		return errors.New("choose a network mode that " + definition.Label + " supports")
	}
	if sandbox.CPU < 0 || sandbox.CPU > maximumCPUs || sandbox.Memory < 0 || sandbox.Memory > maximumMemoryMiB || sandbox.Memory > 0 && sandbox.Memory < minimumMemoryMiB {
		return errLimits
	}
	return nil
}

// Isolated reports whether a built-in isolated environment is selected.
// @returns true when the selected environment runs agents on a snapshot outside the host
// checkout.
func (sandbox Sandbox) Isolated() bool {
	definition, _ := environmentapi.Lookup(sandbox.Mode)
	return definition.Isolated
}

// Limits builds the CPU and memory flags for a docker run or sbx create command.
// @returns the flags in order, or nil when both use runtime defaults.
func (sandbox Sandbox) Limits() []string {
	var items []string
	if sandbox.CPU != 0 {
		items = append(items, flagCpus, strconv.Itoa(sandbox.CPU))
	}
	if sandbox.Memory != 0 {
		items = append(items, flagMemory, strconv.Itoa(sandbox.Memory)+mebibyteSuffix)
	}
	return items
}
