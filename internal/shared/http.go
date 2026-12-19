package shared

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

// Reply writes a JSON response.
// @param writer the response
// @param status the HTTP status
// @param data the body, sent as an error object when it is an error and omitted when nil
func Reply(writer http.ResponseWriter, status int, data any) {
	if err, ok := data.(error); ok {
		data = map[string]string{keyError: err.Error()}
	}
	writer.Header().Set(headerContentType, MediaTypeJSON)
	writer.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(writer).Encode(data)
	}
}

// AllowSlowReply extends the write deadline of one response beyond the server's write
// timeout.
// @param writer the response
// @param limit how long from now the response may still be written
func AllowSlowReply(writer http.ResponseWriter, limit time.Duration) {
	_ = http.NewResponseController(writer).SetWriteDeadline(time.Now().Add(limit))
}

const MediaTypeJSON = "application/json"

type Route struct {
	Method, Path, Name string
	Handler            http.HandlerFunc
}

type Router struct{ routes []Route }

// Handle registers a handler for a method and path.
// @param method the HTTP method
// @param path exact, or a prefix when it ends with a slash
// @param name labels the route
// @param handler serves it
func (router *Router) Handle(method, path, name string, handler http.HandlerFunc) {
	router.routes = append(router.routes, Route{method, path, name, handler})
}

// Table lists the registered routes.
// @returns one "METHOD path name" line per route, in registration order.
func (router *Router) Table() []string {
	var rows []string
	for _, route := range router.routes {
		rows = append(rows, route.Method+" "+route.Path+" "+route.Name)
	}
	return rows
}

// ServeHTTP dispatches a request to the first matching route. It writes a JSON 405 for an
// unmatched non-GET request and a JSON 404 for an unmatched GET.
// @param writer the response
// @param req the request
func (router *Router) ServeHTTP(writer http.ResponseWriter, req *http.Request) {
	for _, route := range router.routes {
		if route.Method != req.Method {
			continue
		}
		if route.Path == req.URL.Path || strings.HasSuffix(route.Path, "/") && strings.HasPrefix(req.URL.Path, route.Path) {
			route.Handler(writer, req)
			return
		}
	}
	if req.Method != http.MethodGet {
		Reply(writer, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}
	Reply(writer, http.StatusNotFound, errors.New("unknown resource"))
}
