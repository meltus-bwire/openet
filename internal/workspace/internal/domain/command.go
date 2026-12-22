package domain

import (
	"encoding/json"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	brandapi "github.com/meltus-bwire/openet/internal/brand/api"
	forgeapi "github.com/meltus-bwire/openet/internal/forge/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	stackapi "github.com/meltus-bwire/openet/internal/stack/api"
)

type Command struct {
	Scene        string            `json:"scene"`
	Turns        int               `json:"turns"`
	Automatic    bool              `json:"automatic"`
	Targets      []string          `json:"targets"`
	Binding      stackapi.Binding  `json:"binding"`
	Revision     string            `json:"revision"`
	AutoAssign   bool              `json:"autoAssign"`
	AutoResume   bool              `json:"autoResume"`
	Destination  string            `json:"destination"`
	ContextFiles []string          `json:"contextFiles"`
	Workflow     forgeapi.Workflow `json:"workflow"`
	Scope        string            `json:"scope"`
	Grant        bool              `json:"grant"`
	Brand        *brandapi.Brand   `json:"brand"`
	Action       string            `json:"action"`
	Key          json.RawMessage   `json:"id"`
	projectapi.Assignment
	Profile     agentapi.Agent `json:"profile"`
	Body        string         `json:"body"`
	Assignments []int          `json:"assignments"`
}
