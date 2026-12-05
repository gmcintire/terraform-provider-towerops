package provider

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// echoServer is an in-memory stand-in for the TowerOps REST API. Each write
// merges the request's fields into a stored record and returns the record in
// the `{"data": ...}` envelope, as the Phoenix controllers do. Fields named in
// writeOnly are accepted but never returned, like the API's redacted secrets.
type echoServer struct {
	t         *testing.T
	mu        sync.Mutex
	server    *httptest.Server
	records   map[string]map[string]any
	defaults  map[string]map[string]any
	writeOnly map[string]bool
	bodies    map[string][]map[string]any
}

// newEchoServer starts an echo server. defaults maps a collection name
// (e.g. "sites") to the fields the server fills in on create.
func newEchoServer(t *testing.T, defaults map[string]map[string]any, writeOnly ...string) *echoServer {
	t.Helper()
	e := &echoServer{
		t:         t,
		records:   map[string]map[string]any{},
		defaults:  defaults,
		writeOnly: map[string]bool{},
		bodies:    map[string][]map[string]any{},
	}
	for _, k := range writeOnly {
		e.writeOnly[k] = true
	}
	e.server = httptest.NewServer(http.HandlerFunc(e.handle))
	t.Cleanup(e.server.Close)
	return e
}

func (e *echoServer) URL() string { return e.server.URL }

// lastBody returns the fields of the most recent write to a collection.
func (e *echoServer) lastBody(collection string) map[string]any {
	e.mu.Lock()
	defer e.mu.Unlock()
	bodies := e.bodies[collection]
	if len(bodies) == 0 {
		return nil
	}
	return bodies[len(bodies)-1]
}

func (e *echoServer) handle(w http.ResponseWriter, r *http.Request) {
	e.mu.Lock()
	defer e.mu.Unlock()

	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/"), "/")
	collection := parts[0]
	key := collection
	if len(parts) > 1 {
		key = collection + "/" + parts[1]
	}

	switch r.Method {
	case http.MethodPost:
		if len(parts) != 1 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		fields := e.decode(r, collection)
		id := collection + "-1"
		record := map[string]any{"id": id, "inserted_at": "2026-01-01T00:00:00Z"}
		for k, v := range e.defaults[collection] {
			record[k] = v
		}
		e.merge(record, fields)
		e.records[collection+"/"+id] = record
		e.respond(w, http.StatusCreated, record)
	case http.MethodPatch:
		record, ok := e.records[key]
		if !ok && len(parts) == 1 {
			// Singleton resources such as /organization.
			record = map[string]any{"id": collection + "-1"}
			for k, v := range e.defaults[collection] {
				record[k] = v
			}
			e.records[key] = record
			ok = true
		}
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		e.merge(record, e.decode(r, collection))
		e.respond(w, http.StatusOK, record)
	case http.MethodGet:
		record, ok := e.records[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		e.respond(w, http.StatusOK, record)
	case http.MethodDelete:
		delete(e.records, key)
		e.respond(w, http.StatusOK, map[string]any{"deleted": true})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (e *echoServer) decode(r *http.Request, collection string) map[string]any {
	var body map[string]map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		e.t.Errorf("decode %s body: %v", collection, err)
		return nil
	}
	if len(body) != 1 {
		e.t.Errorf("%s body has %d top-level keys, want 1", collection, len(body))
	}
	for _, fields := range body {
		e.bodies[collection] = append(e.bodies[collection], fields)
		return fields
	}
	return nil
}

func (e *echoServer) merge(record, fields map[string]any) {
	for k, v := range fields {
		if !e.writeOnly[k] {
			record[k] = v
		}
	}
}

func (e *echoServer) respond(w http.ResponseWriter, status int, data map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(map[string]any{"data": data}); err != nil {
		e.t.Errorf("encode response: %v", err)
	}
}
