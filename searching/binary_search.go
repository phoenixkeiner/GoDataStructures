// binary_search.go implements binary search on a sorted slice and shows
// why sorted data is worth maintaining when lookups are frequent.
package main

import "fmt"

/*
Binary search finds a target in a sorted collection by repeatedly halving the
search space. It starts with the full array and checks the middle element. If
the middle is the target, the search is done. If the target is smaller, the
right half is discarded. If the target is larger, the left half is discarded.
The remaining half is then searched the same way. Each comparison eliminates
half the remaining elements.

This gives binary search O(log n) time complexity. A sorted list of one
million elements requires at most twenty comparisons to find any value or
confirm its absence. Linear search on the same list would require up to one
million comparisons. This difference becomes significant in systems that search
large datasets frequently, like database index lookups.

The requirement is that the data must already be sorted. If the data changes
frequently, maintaining sorted order has a cost. Each insertion into a sorted
array costs O(n) to shift elements. If searches heavily outnumber inserts, the
sorting cost is amortized over many fast lookups and is worth it. If inserts
and searches are roughly equal, a BST or hash table may be a better structure.

Binary search has a subtle implementation detail: the midpoint calculation.
Using (low + high) / 2 can overflow for very large indices in languages with
fixed-size integers. The safe version is low + (high - low) / 2, which this
implementation uses.
*/

func binarySearch(arr []int, target int) int {
	low := 0
	high := len(arr) - 1

	fmt.Printf("  Searching for %d in %v\n", target, arr)

	for low <= high {
		mid := low + (high-low)/2
		fmt.Printf("  low=%d high=%d mid=%d value=%d", low, high, mid, arr[mid])

		if arr[mid] == target {
			fmt.Printf(" -> found!\n")
			return mid
		} else if arr[mid] < target {
			fmt.Printf(" -> %d < %d, discard left half\n", arr[mid], target)
			low = mid + 1
		} else {
			fmt.Printf(" -> %d > %d, discard right half\n", arr[mid], target)
			high = mid - 1
		}
	}

	fmt.Printf("  %d not found\n", target)
	return -1
}

func DemoBinarySearch() {
	fmt.Println("Binary Search")
	arr := []int{1, 3, 5, 7, 9, 11, 13, 15, 17, 19}

	fmt.Println("\nSearch for 7:")
	index := binarySearch(arr, 7)
	if index != -1 {
		fmt.Printf("  Result: found at index %d\n", index)
	}

	fmt.Println("\nSearch for 10 (not present):")
	index = binarySearch(arr, 10)
	if index == -1 {
		fmt.Println("  Result: not found")
	}

	fmt.Println("\033[32mBest for: large sorted datasets, database-style lookups\033[0m")
	fmt.Println("\033[32mRequires sorted data - O(n log n) sort cost is worth it when lookups are frequent\033[0m")
}
