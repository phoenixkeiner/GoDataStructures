// main.go demonstrates how to call an external REST API in Go using only
// the standard library, decoding JSON responses into typed structs.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

/*
Making HTTP requests in Go requires three things: an HTTP client, a request
and a way to decode the response. Go's standard library provides all of this
through the net/http and encoding/json packages. No third-party dependencies
are needed for basic API consumption.

The pattern always follows the same shape. You define Go structs that match
the shape of the JSON response. The json package uses struct field tags like
json:"name" to map JSON keys to Go fields. Any JSON key not mapped to a
struct field is silently ignored, which means you only need to define the
fields you actually care about.

Error handling at API boundaries is important. Network requests can fail,
the server can return non-200 status codes and the response body can
contain unexpected data. Each of these is a separate failure mode and
should be checked explicitly. Go makes this visible by returning errors
as values rather than throwing exceptions, so you can see every place
where something might go wrong.

Using a custom http.Client with a timeout is essential in production. The
default Go HTTP client has no timeout, meaning a slow or unresponsive server
will hang your program indefinitely. Setting a timeout ensures your program
fails fast and recovers gracefully.

This example fetches three Pokemon from https://pokeapi.co, prints their
stats and then fetches a move to show how the same pattern applies to any
endpoint on any API.
*/

type pokemon struct {
	Name   string `json:"name"`
	ID     int    `json:"id"`
	Height int    `json:"height"`
	Weight int    `json:"weight"`
	Types  []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
}

type move struct {
	Name   string `json:"name"`
	PP     int    `json:"pp"`
	Power  int    `json:"power"`
	Effect []struct {
		Effect string `json:"effect"`
	} `json:"effect_entries"`
}

var client = &http.Client{Timeout: 10 * time.Second}

func fetchPokemon(name string) (*pokemon, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + name
	fmt.Printf("  GET %s\n", url)

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	fmt.Printf("  Status: %s\n", resp.Status)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var p pokemon
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil, fmt.Errorf("decode failed: %w", err)
	}

	return &p, nil
}

func fetchMove(name string) (*move, error) {
	url := "https://pokeapi.co/api/v2/move/" + name
	fmt.Printf("  GET %s\n", url)

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	fmt.Printf("  Status: %s\n", resp.Status)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var m move
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return nil, fmt.Errorf("decode failed: %w", err)
	}

	return &m, nil
}

func printPokemon(p *pokemon) {
	fmt.Printf("\n  Name:   %s (ID #%d)\n", p.Name, p.ID)
	fmt.Printf("  Height: %d dm  Weight: %d hg\n", p.Height, p.Weight)

	fmt.Printf("  Types:  ")
	for i, t := range p.Types {
		if i > 0 {
			fmt.Printf(", ")
		}
		fmt.Printf("%s", t.Type.Name)
	}
	fmt.Println()

	fmt.Printf("  Stats:\n")
	for _, s := range p.Stats {
		fmt.Printf("    %-20s %d\n", s.Stat.Name, s.BaseStat)
	}
}

func main() {
	fmt.Println("API Client: PokeAPI")

	fmt.Println("\nFetching Pokemon:")
	for _, name := range []string{"pikachu", "charizard", "snorlax"} {
		fmt.Printf("\n-> %s\n", name)
		p, err := fetchPokemon(name)
		if err != nil {
			fmt.Printf("  error: %v\n", err)
			continue
		}
		printPokemon(p)
	}

	fmt.Println("\nFetching a move (same pattern, different endpoint):")
	fmt.Println("\n-> thunderbolt")
	m, err := fetchMove("thunderbolt")
	if err != nil {
		fmt.Printf("  error: %v\n", err)
	} else {
		fmt.Printf("\n  Name:  %s\n", m.Name)
		fmt.Printf("  PP:    %d\n", m.PP)
		fmt.Printf("  Power: %d\n", m.Power)
		if len(m.Effect) > 0 {
			fmt.Printf("  Effect: %s\n", m.Effect[0].Effect)
		}
	}

	fmt.Println("\033[32mBest for: consuming any JSON REST API: same pattern works for any endpoint\033[0m")
	fmt.Println("\033[32mKey rules: always set a client timeout, always check status codes, always close resp.Body\033[0m")
}
