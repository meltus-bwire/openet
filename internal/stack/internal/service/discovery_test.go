package service

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStackDetection(test *testing.T) {
	var discovery Discovery
	discovery.Manifest("frontend/package.json", `{"dependencies":{"mystack":"~2.0","private":"https://token@host/path"}}`)
	discovery.Manifest("backend/go.mod", "module test\ngo 1.23\nrequire example.org/client v1.4.0")
	discovery.Manifest("mix.exs", `{:phoenix, "~> 1.7.0"}`)
	discovery.Manifest(".openet/stack.json", `{"format":1,"stack":[{"name":"Rare","category":"Storage","grants":[1]}]}`)
	encoded, _ := json.Marshal(discovery)
	for _, piece := range []string{"mystack", "~2.0", "1.23", "example.org/client", "v1.4.0", "phoenix", "Rare"} {
		if !strings.Contains(string(encoded), piece) {
			test.Fatal(piece, string(encoded))
		}
	}
	if strings.Contains(string(encoded), "token@") || strings.Contains(string(encoded), "grants") {
		test.Fatal("sensitive URI or external grant")
	}
}
