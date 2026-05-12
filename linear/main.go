// main.go is the entry point for the linear data structures category.
// Run with: go run ./linear
package main

import "fmt"

func main() {
	fmt.Println("Linear Data Structures")

	DemoArray()
	DemoLinkedList()
	DemoDoublyLinkedList()
	DemoStack()
	DemoQueue()

	fmt.Println("\033[32mDone. Try: go run ./trees\033[0m")
}
