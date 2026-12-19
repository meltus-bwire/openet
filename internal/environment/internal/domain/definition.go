package domain

type Network struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Help  string `json:"help"`
}

type Definition struct {
	ID          string    `json:"id"`
	Label       string    `json:"label"`
	Summary     string    `json:"summary"`
	Help        string    `json:"help"`
	Executable  string    `json:"executable"`
	Networks    []Network `json:"networks"`
	Isolated    bool      `json:"isolated"`
	Reuse       bool      `json:"reuse"`
	Grants      bool      `json:"grants"`
	SlowStart   bool      `json:"slowStart"`
	Corrections bool      `json:"corrections"`
}

// Offers reports whether the environment supports a network mode.
// @param network the network mode stored in the sandbox settings
// @returns true when the environment lists that mode.
func (definition Definition) Offers(network string) bool {
	for _, offered := range definition.Networks {
		if offered.ID == network {
			return true
		}
	}
	return false
}
