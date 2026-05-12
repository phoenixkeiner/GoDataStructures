// array.go demonstrates Go slices as dynamic arrays, showing how memory
// is managed under the hood and connects to linked_list.go for comparison.
package main

import "fmt"

/*
An array is the most fundamental data structure: a contiguous block of memory
where each element sits right next to the one before it. In Go, we work with
slices rather than raw arrays. A slice is a three-field struct containing a
pointer to an underlying array, a length and a capacity. When you append to a
slice and it runs out of capacity, Go allocates a new array roughly twice the
size and copies all elements over. Because of this doubling strategy, the
average cost of an append across many operations is O(1), even though
individual appends that trigger a resize are O(n).

The core strength of arrays is random access. If you know the index of the
element you want, you reach it in constant time O(1) because the memory
address is just: base address + index * element size. No traversal needed.
This makes arrays ideal for lookup tables, ring buffers and any workload
where you read by position frequently.

The weakness is middle insertions and deletions. To insert at index i, every
element from i onward must shift one position right, costing O(n) time. To
delete, every element after the removed one must shift left. If your workload
is dominated by insertions and deletions in the middle of the collection, a
linked list is a better fit, though you give up the O(1) random access.

DemoArray walks through creating a slice, accessing by index, appending,
inserting in the middle, deleting and iterating, printing the state at each
step so you can see exactly what is happening in memory.
*/

func DemoArray() {
	fmt.Println("Array / Slice")

	nums := []int{10, 20, 30, 40, 50}
	fmt.Printf("Created slice: %v\n", nums)
	fmt.Printf("Length: %d  Capacity: %d\n", len(nums), cap(nums))

	fmt.Printf("\nAccessing index 2 -> %d  (O(1): base + 2 * size)\n", nums[2])

	fmt.Println("\nAppending 60...")
	nums = append(nums, 60)
	fmt.Printf("After append: %v\n", nums)
	fmt.Printf("Length: %d  Capacity: %d  (capacity doubled to fit new element)\n", len(nums), cap(nums))

	fmt.Println("\nInserting 25 at index 2 (O(n): must shift elements right)...")
	nums = append(nums, 0)
	copy(nums[3:], nums[2:])
	nums[2] = 25
	fmt.Printf("After insert: %v\n", nums)

	fmt.Println("\nDeleting element at index 2 (O(n): must shift elements left)...")
	nums = append(nums[:2], nums[3:]...)
	fmt.Printf("After delete: %v\n", nums)

	fmt.Println("\nIterating (O(n)):")
	for i, v := range nums {
		fmt.Printf("  index %d -> %d\n", i, v)
	}

	fmt.Println("\033[32mBest for: random access by index, ordered iteration, small collections\033[0m")
	fmt.Println("\033[32mAvoid when: many middle insertions or deletions (use linked list instead)\033[0m")
}
