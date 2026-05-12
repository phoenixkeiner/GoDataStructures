// main.go is the entry point for the graphs category.
// Run with: go run ./graphs
package main

import "fmt"

func main() {
	fmt.Println("Graph Algorithms")

	DemoGraph()
	DemoBFS()
	DemoDFS()
	DemoDijkstra()

	fmt.Println("\033[32mDone. Try: go run ./hashing\033[0m")
}
