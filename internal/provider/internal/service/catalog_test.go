package service

import (
	"strings"
	"testing"

	"github.com/meltus-bwire/openet/internal/provider/internal/domain"
)

func TestEveryProviderIsCompletelyDescribed(test *testing.T) {
	seen := map[string]bool{}
	for _, definition := range All() {
		if definition.ID == "" || definition.Label == "" || definition.Executable == "" || seen[definition.ID] {
			test.Fatalf("incomplete or duplicate provider %+v", definition.ID)
		}
		seen[definition.ID] = true
		if definition.Arguments == nil || definition.GatewayEnvironment == nil || definition.GatewayArguments == nil {
			test.Fatalf("%s lacks an argument or gateway builder", definition.ID)
		}
		if len(definition.CredentialVariables) == 0 || definition.Upstream.Host == "" || len(definition.Upstream.Paths) == 0 || definition.Upstream.KeyHeader == "" {
			test.Fatalf("%s lacks credentials or an upstream", definition.ID)
		}
		if len(definition.Arguments(domain.Run{})) == 0 {
			test.Fatalf("%s builds no arguments", definition.ID)
		}
		for _, mode := range definition.PermissionModes {
			if definition.PermissionLabels[mode] == "" {
				test.Fatalf("%s has no label for permission mode %s", definition.ID, mode)
			}
		}
		found, known := Lookup(definition.ID)
		if !known || found.ID != definition.ID {
			test.Fatalf("%s cannot be looked up", definition.ID)
		}
	}
	if _, known := Lookup("not-a-provider"); known {
		test.Fatal("looked up a provider that is not in the catalog")
	}
}

func TestPermissionModesApplyOnlyWhereTheProviderOffersThem(test *testing.T) {
	for _, definition := range All() {
		if len(definition.PermissionModes) == 0 {
			if _, allowed := definition.CheckPermission(permissionRuntime, true, fullPermission); allowed {
				test.Fatalf("%s accepted a mode it does not offer", definition.ID)
			}
			continue
		}
		chosen, allowed := definition.CheckPermission(definition.PermissionRuntime, true, "")
		if !allowed || chosen != definition.DefaultPermission {
			test.Fatalf("%s did not fill its default mode", definition.ID)
		}
		if _, allowed = definition.CheckPermission("elsewhere", true, definition.DefaultPermission); allowed {
			test.Fatalf("%s accepted a mode outside its runtime", definition.ID)
		}
		if _, allowed = definition.CheckPermission(definition.PermissionRuntime, false, definition.DefaultPermission); allowed {
			test.Fatalf("%s accepted a mode for a read-only agent", definition.ID)
		}
		if _, allowed = definition.CheckPermission(definition.PermissionRuntime, true, "--made-up"); allowed {
			test.Fatalf("%s accepted an unknown mode", definition.ID)
		}
	}
}

func TestCredentialUsesTheFirstVariableThatIsSet(test *testing.T) {
	definition := domain.Definition{CredentialVariables: []string{"FIRST", "SECOND"}}
	values := map[string]string{"SECOND": "fallback"}
	if got := definition.Credential(func(name string) string { return values[name] }); got != "fallback" {
		test.Fatal(got)
	}
	values["FIRST"] = "preferred"
	if got := definition.Credential(func(name string) string { return values[name] }); got != "preferred" {
		test.Fatal(got)
	}
	if hint := definition.CredentialHint(); !strings.Contains(hint, "FIRST") || !strings.Contains(hint, "SECOND") {
		test.Fatal(hint)
	}
}
