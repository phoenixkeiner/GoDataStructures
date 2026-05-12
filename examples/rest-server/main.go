// main.go builds a simple JSON REST API server using only Go's standard
// library, showing routing, request decoding and response encoding.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

/*
Go's net/http package is powerful enough to build a production-grade HTTP
server without any third-party router. The http.ServeMux routes incoming
requests to handler functions based on the URL path. Each handler receives
an http.ResponseWriter to write the response and an *http.Request to read
the incoming data.

A handler function in Go follows a simple contract: write headers and body
to the ResponseWriter. The ResponseWriter is an interface, so you can set
headers before writing the body using w.Header().Set(). Once you call
w.Write() or w.WriteHeader(), headers are sent and can no longer be changed.

JSON encoding and decoding work the same as in the API client example.
json.NewDecoder(r.Body).Decode(&target) reads the request body and maps
it to a struct. json.NewEncoder(w).Encode(data) writes a struct as JSON
to the response writer. The Content-Type header tells clients the response
is JSON.

This server stores Pokemon in memory using a map protected by a sync.RWMutex.
The mutex allows multiple concurrent reads but only one write at a time. This
is the standard Go pattern for shared state accessed by concurrent goroutines,
which is what happens when multiple HTTP requests arrive simultaneously.

Start the server and test it with curl:
  curl http://localhost:8080/pokemon
  curl -X POST http://localhost:8080/pokemon -d '{"name":"pikachu","type":"electric"}'
  curl http://localhost:8080/pokemon/pikachu
*/

type pokemonEntry struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type store struct {
	mu   sync.RWMutex
	data map[string]pokemonEntry
}

func newStore() *store {
	return &store{
		data: map[string]pokemonEntry{
			"bulbasaur": {Name: "bulbasaur", Type: "grass"},
			"squirtle":  {Name: "squirtle", Type: "water"},
		},
	}
}

func (s *store) getAll() []pokemonEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]pokemonEntry, 0, len(s.data))
	for _, p := range s.data {
		result = append(result, p)
	}
	return result
}

func (s *store) get(name string) (pokemonEntry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.data[name]
	return p, ok
}

func (s *store) add(p pokemonEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[p.Name] = p
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func main() {
	s := newStore()
	mux := http.NewServeMux()

	mux.HandleFunc("/pokemon", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("  %s /pokemon\n", r.Method)

		switch r.Method {
		case http.MethodGet:
			all := s.getAll()
			fmt.Printf("  Returning %d pokemon\n", len(all))
			writeJSON(w, http.StatusOK, all)

		case http.MethodPost:
			var p pokemonEntry
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				fmt.Printf("  Bad request body: %v\n", err)
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
				return
			}
			if p.Name == "" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
				return
			}
			s.add(p)
			fmt.Printf("  Added: %s (%s)\n", p.Name, p.Type)
			writeJSON(w, http.StatusCreated, p)

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/pokemon/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/pokemon/")
		fmt.Printf("  %s /pokemon/%s\n", r.Method, name)

		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		p, ok := s.get(name)
		if !ok {
			fmt.Printf("  Not found: %s\n", name)
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}

		fmt.Printf("  Found: %s (%s)\n", p.Name, p.Type)
		writeJSON(w, http.StatusOK, p)
	})

	addr := "localhost:8080"
	fmt.Println("REST Server")
	fmt.Printf("\nListening on http://%s\n", addr)
	fmt.Println("\nTry these commands in another terminal:")
	fmt.Println("  curl http://localhost:8080/pokemon")
	fmt.Println("  curl http://localhost:8080/pokemon/bulbasaur")
	fmt.Println(`  curl -X POST http://localhost:8080/pokemon -d '{"name":"pikachu","type":"electric"}'`)
	fmt.Println("\033[32mBest for: JSON APIs, microservices, internal tooling - no framework needed for simple servers\033[0m")
	fmt.Println("\033[32mScale up: add gorilla/mux or chi for path parameters, middleware and grouping\033[0m")
	fmt.Println()

	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
