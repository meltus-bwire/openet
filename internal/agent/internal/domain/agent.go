package domain

import (
	"errors"
	"regexp"
	"strings"

	environmentapi "github.com/meltus-bwire/openet/internal/environment/api"

	providerapi "github.com/meltus-bwire/openet/internal/provider/api"

	extensionapi "github.com/meltus-bwire/openet/internal/extension/api"
	"github.com/meltus-bwire/openet/internal/shared"
	stackapi "github.com/meltus-bwire/openet/internal/stack/api"
)

type Agent struct {
	DeskRoot     string                `json:"-"`
	Project      string                `json:"-"`
	OfficeRules  string                `json:"-"`
	Interactive  bool                  `json:"interactive,omitempty"`
	Conversation bool                  `json:"-"`
	Tools        []stackapi.Technology `json:"-"`
	Sandbox      Sandbox               `json:"sandbox"`
	Desk         int                   `json:"desk"`
	Outfit       string                `json:"outfit,omitempty"`
	Fabric       string                `json:"fabric,omitempty"`
	ID           int                   `json:"id"`
	Name         string                `json:"name"`
	Role         string                `json:"role"`
	Lead         bool                  `json:"lead"`
	Provider     string                `json:"provider"`
	Model        string                `json:"model"`
	Instructions string                `json:"instructions"`
	Avatar       int                   `json:"avatar"`
	Gender       string                `json:"gender"`
	Tone         int                   `json:"tone"`
	Access       string                `json:"access"`
	Effort       string                `json:"effort"`
	Timeout      int                   `json:"timeout"`
}

var models = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_./:+-]{0,99}$`)
var looks = map[string][4]int{"woman": {3, 0, 5, 6}, "man": {4, 1, 7, 2}}

// SetAppearance sets Gender and Tone to the values that match Avatar. An unknown Avatar
// leaves the profile unchanged.
func (agent *Agent) SetAppearance() {
	for gender, ids := range looks {
		for tone, id := range ids {
			if agent.Avatar == id {
				agent.Gender = gender
				agent.Tone = tone
				return
			}
		}
	}
}

// Prepare validates the profile of an agent on any provider and fills the default
// permission mode when the provider offers modes for the agent's access and environment.
// @returns an error naming the first invalid field, or nil when the profile is valid.
func (agent *Agent) Prepare() error {
	if err := agent.Sandbox.Check(); err != nil {
		return err
	}
	if agent.Sandbox.Reuse && agent.Access != AccessEdit {
		return errors.New("dedicated SBX is for edit agents only")
	}
	definition, builtIn := providerapi.Lookup(agent.Provider)
	permission, allowed := definition.CheckPermission(agent.ExecutionMode(), agent.Access == AccessEdit, agent.Sandbox.Permissions)
	if !allowed {
		return errors.New("this permissions mode is not available for the chosen provider, access and environment")
	}
	agent.Sandbox.Permissions = permission
	if agent.Interactive && (!definition.SupportsInteractive() || agent.Access != AccessEdit) {
		return errors.New("interactive runs need an edit agent on a provider with a terminal interface Openet can follow")
	}
	if agent.Desk < 1 || int64(agent.Desk) > 1<<exactIntegerBits-1 {
		return errors.New("choose a desk")
	}
	switch agent.Outfit {
	case "", outfitOriginal, outfitHoodie, outfitBranded:
	default:
		return errors.New("choose an outfit")
	}
	if agent.Fabric != "" && !regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`).MatchString(agent.Fabric) {
		return errors.New("invalid fabric color")
	}
	if !shared.Valid(agent.Name, maximumNameCharacters) || !shared.Valid(agent.Role, maximumRoleCharacters) {
		return errors.New("enter a name and role")
	}
	if extensionapi.IDPattern.MatchString(agent.Provider) && agent.Sandbox.Isolated() {
		return errors.New("choose Native or a trusted runtime adapter for a custom provider")
	}
	if !builtIn && !extensionapi.IDPattern.MatchString(agent.Provider) {
		return errors.New("choose a provider")
	}
	if agent.Model != "" && !models.MatchString(agent.Model) {
		return errors.New("invalid model ID")
	}
	if agent.Timeout < 1 || agent.Timeout > maximumTimeout {
		return errors.New("timeout must be 1–180 minutes")
	}
	if agent.Access != AccessEdit && agent.Access != AccessRead {
		return errors.New("choose task permissions")
	}
	if agent.Effort != "" && agent.Effort != effortLow && agent.Effort != effortMedium && agent.Effort != effortHigh {
		return errors.New("choose a supported reasoning level")
	}
	if len([]rune(agent.Instructions)) > maximumInstructionsLength || strings.ContainsRune(agent.Instructions, 0) {
		return errors.New("invalid instructions")
	}
	ids, ok := looks[agent.Gender]
	if !ok || agent.Tone < 0 || agent.Tone > maximumTone || ids[agent.Tone] != agent.Avatar {
		return errors.New("choose a valid appearance")
	}
	return nil
}

// DeskName builds the name of the agent's dedicated SBX machine.
// @returns the machine name, or an empty string when the agent has no dedicated machine.
func (agent Agent) DeskName() string {
	if !agent.Sandbox.Reuse || !shared.KeyPattern.MatchString(agent.Sandbox.Machine) {
		return ""
	}
	return deskNamePrefix + agent.Sandbox.Machine[:deskNameIDLength]
}

// MayGrant reports whether service grants are allowed for the agent.
// @returns true for an edit agent in an environment that supports grants, without
// retention or a dedicated machine.
func (agent Agent) MayGrant() bool {
	definition, _ := environmentapi.Lookup(agent.Sandbox.Mode)
	return definition.Grants && agent.Access == AccessEdit && !agent.Sandbox.Keep && !agent.Sandbox.Reuse
}

// ExecutionMode names the runtime the agent runs in.
// @returns the mode, with an unset mode reported as the default environment.
func (agent Agent) ExecutionMode() string {
	if agent.Sandbox.Mode == "" {
		return environmentapi.DefaultID
	}
	return agent.Sandbox.Mode
}
