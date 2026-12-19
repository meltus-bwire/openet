package domain

import (
	"encoding/json"
	"testing"
)

func TestSandboxReadsThePermissionKeyOfEarlierSavedState(test *testing.T) {
	var earlier Sandbox
	if err := json.Unmarshal([]byte(`{"mode":"sbx","network":"policy","claudePermissions":"acceptEdits"}`), &earlier); err != nil {
		test.Fatal(err)
	}
	if earlier.Permissions != "acceptEdits" || earlier.Mode != "sbx" || earlier.Network != "policy" {
		test.Fatalf("%+v", earlier)
	}
	var current Sandbox
	if err := json.Unmarshal([]byte(`{"mode":"sbx","network":"policy","permissions":"full","claudePermissions":"acceptEdits"}`), &current); err != nil {
		test.Fatal(err)
	}
	if current.Permissions != "full" {
		test.Fatal("the current key must win over the earlier one")
	}
	encoded, err := json.Marshal(current)
	if err != nil {
		test.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		test.Fatal(err)
	}
	if decoded["permissions"] != "full" || decoded["claudePermissions"] != nil {
		test.Fatalf("saved form is %s", encoded)
	}
}

func TestAnyCatalogProviderIsAccepted(test *testing.T) {
	agent := Agent{Name: "Nora", Role: "Developer", Desk: 1, Timeout: 5, Access: "edit", Avatar: 0, Gender: "woman", Tone: 1}
	for _, provider := range []string{"codex", "claude", "ext-custom"} {
		agent.Provider = provider
		if err := agent.Prepare(); err != nil {
			test.Fatalf("%s: %v", provider, err)
		}
	}
	agent.Provider = "unknown"
	if agent.Prepare() == nil {
		test.Fatal("accepted a provider that is neither in the catalog nor an adapter")
	}
}
