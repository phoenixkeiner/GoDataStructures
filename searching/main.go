// main.go is the entry point for the searching category.
// Run with: go run ./searching
package main

import "fmt"

func main() {
	fmt.Println("Searching Algorithms")

	DemoLinearSearch()
	DemoBinarySearch()

	fmt.Println("\033[32mAll categories complete!\033[0m")
}
