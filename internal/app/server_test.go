package app

import (
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/testkit"
)

func TestPrivateAPI(otherTest *testing.T) {
	otherProject := projectapi.Simulator(nil, false)
	currentServer := &server{project: otherProject, host: "127.0.0.1:7330", token: shared.Nonce()}
	for _, test := range []struct {
		key, origin string
		status      int
	}{{"", "", 403}, {currentServer.token, "https://example.org", 403}, {currentServer.token, "", 200}} {
		req := httptest.NewRequest("GET", "http://"+currentServer.host+"/api/state", nil)
		req.Header.Set("X-Openet", test.key)
		req.Header.Set("Origin", test.origin)
		responseRecorder := httptest.NewRecorder()
		currentServer.handler().ServeHTTP(responseRecorder, req)
		if responseRecorder.Code != test.status {
			otherTest.Fatalf("status %d", responseRecorder.Code)
		}
	}
}

func TestSpeechAccess(test *testing.T) {
	text, repo := testkit.Repo(test)
	otherProject, err := projectapi.OpenProject(nil, repo, filepath.Join(text, "state"), 1)
	testkit.Check(test, err)
	defer otherProject.Close()
	currentServer := &server{host: "127.0.0.1:7440", token: shared.Nonce(), project: otherProject}
	for _, tc := range []struct {
		token, origin string
		expected      int
	}{{"", "", 403}, {currentServer.token, "https://unrelated.invalid", 403}, {currentServer.token, "", 400}} {
		req := httptest.NewRequest("POST", "http://"+currentServer.host+"/api/speech", strings.NewReader("{}"))
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("X-Openet", tc.token)
		req.Header.Set("Content-Type", "application/json")
		responseRecorder := httptest.NewRecorder()
		currentServer.handler().ServeHTTP(responseRecorder, req)
		if responseRecorder.Code != tc.expected && !(runtime.GOOS != "linux" && tc.expected == 400 && responseRecorder.Code == 404) {
			test.Fatalf("unexpected status %d", responseRecorder.Code)
		}
	}
	hosted := &server{sessions: map[string]*projectapi.Project{}}
	req := httptest.NewRequest("POST", "http://example.org/api/speech", strings.NewReader(`{"engine":"festival","gender":"man","text":"hello"}`))
	req.Header.Set("X-Openet", shared.Nonce())
	req.Header.Set("Content-Type", "application/json")
	otherResponseRecorder := httptest.NewRecorder()
	hosted.handler().ServeHTTP(otherResponseRecorder, req)
	if otherResponseRecorder.Code != 404 {
		test.Fatal("simulator must not invoke host speech tools")
	}
}
