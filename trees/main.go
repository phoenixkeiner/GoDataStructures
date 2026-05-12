// main.go is the entry point for the trees category.
// Run with: go run ./trees
package main

import "fmt"

func main() {
	fmt.Println("Tree Data Structures")

	DemoBinaryTree()
	DemoBST()
	DemoAVL()
	DemoHeap()
	DemoTrie()
	DemoBTree()

	fmt.Println("\033[32mDone. Try: go run ./graphs\033[0m")
}
