package service

import "testing"

func TestEveryEnvironmentIsCompletelyDescribed(test *testing.T) {
	seen := map[string]bool{}
	for _, definition := range All() {
		if definition.ID == "" || definition.Label == "" || definition.Help == "" || seen[definition.ID] {
			test.Fatalf("incomplete or duplicate environment %q", definition.ID)
		}
		seen[definition.ID] = true
		if definition.Isolated && (definition.Executable == "" || len(definition.Networks) == 0) {
			test.Fatalf("isolated environment %s needs an executable and a network mode", definition.ID)
		}
		if !definition.Isolated && len(definition.Networks) > 0 {
			test.Fatalf("%s offers network modes without isolation", definition.ID)
		}
		for _, network := range definition.Networks {
			if !definition.Offers(network.ID) || network.Label == "" {
				test.Fatalf("%s network %q is unusable", definition.ID, network.ID)
			}
		}
	}
}

func TestAnUnsetEnvironmentIsTheDefault(test *testing.T) {
	definition, known := Lookup("")
	if !known || definition.ID != DefaultID || definition.Isolated {
		test.Fatalf("%+v", definition)
	}
	if _, known = Lookup("not-an-environment"); known {
		test.Fatal("looked up an environment that is not in the catalog")
	}
}
