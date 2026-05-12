// main.go is the entry point for the sorting category.
// Run with: go run ./sorting
package main

import "fmt"

func main() {
	fmt.Println("Sorting Algorithms")

	DemoBubbleSort()
	DemoMergeSort()
	DemoQuickSort()

	fmt.Println("\033[32mDone. Try: go run ./searching\033[0m")
}
