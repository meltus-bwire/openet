package interfaces

import (
	"encoding/json"
	"errors"
	"net/http"
	"runtime"
	"strings"
	"sync"

	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/speech/internal/service"
)

type speechHandler struct {
	enabled bool
	busy    sync.Mutex
}

func (speechHandler *speechHandler) speak(writer http.ResponseWriter, request *http.Request) {
	if !speechHandler.enabled || runtime.GOOS != goosLinux {
		shared.Reply(writer, http.StatusNotFound, errors.New("local Linux office required"))
		return
	}
	var line service.Line
	request.Body = http.MaxBytesReader(writer, request.Body, maximumRequestBytes)
	if !strings.HasPrefix(request.Header.Get(headerContentType), prefixApplicationJson) || json.NewDecoder(request.Body).Decode(&line) != nil {
		shared.Reply(writer, http.StatusBadRequest, errors.New("invalid speech request"))
		return
	}
	if _, _, err := line.Command(); err != nil {
		shared.Reply(writer, http.StatusBadRequest, err)
		return
	}
	if !speechHandler.busy.TryLock() {
		shared.Reply(writer, http.StatusTooManyRequests, errors.New("speech busy"))
		return
	}
	defer speechHandler.busy.Unlock()
	wave, err := service.Synthesize(request.Context(), line)
	if err != nil {
		shared.Reply(writer, http.StatusServiceUnavailable, err)
		return
	}
	writer.Header().Set(headerContentType, mediaTypeWAV)
	writer.Write(wave)
}

// Endpoints registers the speech route on a router.
// @param router receives the route
// @param enabled false to make the route answer 404
func Endpoints(router *shared.Router, enabled bool) {
	currentSpeechHandler := &speechHandler{enabled: enabled}
	router.Handle(http.MethodPost, "/api/speech", speakRoute, currentSpeechHandler.speak)
}
