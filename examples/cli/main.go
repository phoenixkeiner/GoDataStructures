// main.go builds a command line tool using Go's flag package, showing how
// to handle subcommands, flags and arguments the way Go CLIs are structured.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"
)

/*
Go's flag package provides everything needed to build a command line tool.
You define flags with flag.String(), flag.Int(), flag.Bool() and similar
functions, then call flag.Parse() to populate them from os.Args. Flags use
the -name=value or -name value syntax by default.

For tools with subcommands (like git commit, git push, or docker run), the
standard pattern is to check os.Args[1] for the subcommand name, then create
a new flag.FlagSet for that subcommand. A FlagSet is an isolated set of flags
that can be parsed from a specific slice of arguments, so each subcommand gets
its own flags without interference.

Reading from os.Args directly gives you full control over argument parsing.
os.Args[0] is always the program name. os.Args[1] onward are the arguments
the user typed. Checking len(os.Args) before indexing prevents panics when
the user provides no arguments.

os.Exit(1) signals failure to the shell. Any non-zero exit code means the
program failed, which allows other programs and shell scripts to detect errors.
Printing to os.Stderr (rather than os.Stdout) is the convention for error
messages and usage text, keeping them separate from normal output that might
be piped to another command.

Usage:
  go run ./examples/cli help
  go run ./examples/cli get pikachu
  go run ./examples/cli get 25
  go run ./examples/cli list --limit 5
*/

var apiClient = &http.Client{Timeout: 10 * time.Second}

func fetchAndPrint(nameOrID string) {
	url := "https://pokeapi.co/api/v2/pokemon/" + nameOrID
	fmt.Printf("  GET %s\n", url)

	resp, err := apiClient.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: request failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		fmt.Fprintf(os.Stderr, "error: pokemon %q not found\n", nameOrID)
		os.Exit(1)
	}
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "error: unexpected status %s\n", resp.Status)
		os.Exit(1)
	}

	var p struct {
		Name   string `json:"name"`
		ID     int    `json:"id"`
		Height int    `json:"height"`
		Weight int    `json:"weight"`
		Types  []struct {
			Type struct {
				Name string `json:"name"`
			} `json:"type"`
		} `json:"types"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		fmt.Fprintf(os.Stderr, "error: decode failed: %v\n", err)
		os.Exit(1)
	}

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
}

func fetchList(limit int) {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon?limit=%d", limit)
	fmt.Printf("  GET %s\n", url)

	resp, err := apiClient.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var data struct {
		Count   int `json:"count"`
		Results []struct {
			Name string `json:"name"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		fmt.Fprintf(os.Stderr, "error: decode failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n  Total in API: %d\n", data.Count)
	fmt.Printf("  Showing first %d:\n", limit)
	for i, r := range data.Results {
		fmt.Printf("    %d. %s\n", i+1, r.Name)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  go run ./examples/cli <command> [arguments]")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Commands:")
	fmt.Fprintln(os.Stderr, "  get <name|id>     Fetch a Pokemon by name or ID number")
	fmt.Fprintln(os.Stderr, "  list              List Pokemon (use --limit to control count)")
	fmt.Fprintln(os.Stderr, "  help              Show this help message")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Examples:")
	fmt.Fprintln(os.Stderr, "  go run ./examples/cli get pikachu")
	fmt.Fprintln(os.Stderr, "  go run ./examples/cli get 25")
	fmt.Fprintln(os.Stderr, "  go run ./examples/cli list --limit 10")
}

func main() {
	fmt.Println("CLI Tool")

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	subcommand := os.Args[1]
	fmt.Printf("\nSubcommand: %s\n", subcommand)

	switch subcommand {
	case "get":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "error: get requires a name or ID")
			fmt.Fprintln(os.Stderr, "  usage: go run ./examples/cli get <name|id>")
			os.Exit(1)
		}
		nameOrID := os.Args[2]
		fmt.Printf("Argument: %q\n", nameOrID)
		if _, err := strconv.Atoi(nameOrID); err == nil {
			fmt.Println("Detected numeric ID: fetching by ID")
		} else {
			fmt.Println("Detected string name: fetching by name")
		}
		fetchAndPrint(nameOrID)

	case "list":
		limit := 5
		for i, arg := range os.Args[2:] {
			if arg == "--limit" && i+3 < len(os.Args) {
				n, err := strconv.Atoi(os.Args[i+3])
				if err != nil {
					fmt.Fprintln(os.Stderr, "error::-limit must be a number")
					os.Exit(1)
				}
				limit = n
			}
		}
		fmt.Printf("Limit: %d\n", limit)
		fetchList(limit)

	case "help":
		printUsage()

	default:
		fmt.Fprintf(os.Stderr, "error: unknown command %q\n", subcommand)
		printUsage()
		os.Exit(1)
	}

	fmt.Println("\n\033[32mBest for: developer tools, automation scripts, build tools, anything run from a terminal\033[0m")
	fmt.Println("\033[32mScale up: use cobra or urfave/cli for complex CLIs with nested subcommands and auto-generated help\033[0m")
}
