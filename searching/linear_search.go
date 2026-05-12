// linear_search.go shows the baseline O(n) search and when it is appropriate
// compared to the binary search in binary_search.go.
package main

import "fmt"

/*
Linear search scans every element in a collection from start to finish until it
finds the target or exhausts the collection. It requires no preconditions: the
data does not need to be sorted and the collection can be any sequence you can
iterate. This simplicity is its main advantage.

The time complexity is O(n) in both the average and worst case. If the target
is at the first position you find it immediately. If it is at the last position
or not present at all, you scan every element. On average you scan half the
collection. For a list of ten elements this is trivial. For a list of ten
million elements this is 5 million comparisons on average, which may be
unacceptable depending on how often the search runs.

Linear search is the right choice when the collection is small, when the data
is unsorted and sorting it would cost more than the repeated searches, when you
are searching by a condition rather than a specific value, or when you search
rarely and the overhead of maintaining a sorted structure is not worth it.
Every search in a linked list is a linear search because linked lists have no
random access. If you need fast repeated lookups in a large static dataset,
use binary search on a sorted array or a hash table instead.
*/

func linearSearch(arr []int, target int) int {
	fmt.Printf("  Searching for %d in %v\n", target, arr)
	for i, v := range arr {
		fmt.Printf("  Check index %d: value %d", i, v)
		if v == target {
			fmt.Printf(" -> found!\n")
			return i
		}
		fmt.Printf(" -> not a match\n")
	}
	fmt.Printf("  %d not found after checking all %d elements\n", target, len(arr))
	return -1
}

func DemoLinearSearch() {
	fmt.Println("Linear Search")
	arr := []int{4, 2, 7, 1, 9, 3, 6}

	fmt.Println("\nSearch for 9 (near end):")
	index := linearSearch(arr, 9)
	if index != -1 {
		fmt.Printf("  Result: found at index %d\n", index)
	}

	fmt.Println("\nSearch for 5 (not present):")
	index = linearSearch(arr, 5)
	if index == -1 {
		fmt.Println("  Result: not found")
	}

	fmt.Println("\033[32mBest for: small or unsorted collections, infrequent lookups\033[0m")
	fmt.Println("\033[32mAvoid when: large sorted data exists - binary search is O(log n)\033[0m")
}
