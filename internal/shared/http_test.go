package shared

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func slowServer(test *testing.T, prepare func(http.ResponseWriter)) *httptest.Server {
	test.Helper()
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		prepare(writer)
		time.Sleep(600 * time.Millisecond)
		Reply(writer, 200, map[string]string{"result": "finished"})
	}))
	server.Config.WriteTimeout = 200 * time.Millisecond
	server.Start()
	test.Cleanup(server.Close)
	return server
}

func TestAReplyAfterTheWriteTimeoutIsLost(test *testing.T) {
	server := slowServer(test, func(http.ResponseWriter) {})
	response, err := http.Get(server.URL)
	if err == nil {
		response.Body.Close()
		test.Fatal("expected the late reply to be dropped, which is what AllowSlowReply prevents")
	}
}

func TestAllowSlowReplyDeliversALateReply(test *testing.T) {
	server := slowServer(test, func(writer http.ResponseWriter) { AllowSlowReply(writer, 5*time.Second) })
	response, err := http.Get(server.URL)
	if err != nil {
		test.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != 200 || string(body) != "{\"result\":\"finished\"}\n" {
		test.Fatalf("status %d body %q error %v", response.StatusCode, body, err)
	}
}
