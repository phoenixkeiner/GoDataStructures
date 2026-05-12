// quick_sort.go implements quicksort in-place, which is typically faster
// than merge sort in practice due to better cache performance.
package main

import "fmt"

/*
Quicksort picks a pivot element and partitions the array into two parts:
elements smaller than the pivot go left, elements larger go right. The pivot
ends up in its final sorted position. Quicksort then recursively sorts the
left and right parts. Unlike merge sort, quicksort sorts in place and requires
no extra memory beyond the recursion stack.

The partition step is the core of the algorithm. This implementation uses the
last element as the pivot. It maintains a pointer to the boundary between
elements known to be smaller than the pivot and elements not yet compared.
For each element, if it is smaller than the pivot it is swapped to the left
side and the boundary advances. At the end the pivot is swapped into the
boundary position, which is its final sorted location.

Quicksort averages O(n log n) time across random input, but its worst case is
O(n squared) when the pivot is always the smallest or largest element. This
happens on sorted or nearly-sorted input when using the first or last element
as pivot. Production quicksort implementations use median-of-three pivot
selection or randomly chosen pivots to avoid this. Go's sort.Slice uses a
combination of quicksort, heapsort and insertion sort called
pattern-defeating quicksort to get guaranteed O(n log n) performance.

In practice, quicksort is often faster than merge sort on random data because
it accesses memory in a more cache-friendly pattern and avoids allocating the
extra arrays that merge sort needs.
*/

func quickSort(arr []int, low, high int, depth int) {
	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  "
	}
	if low < high {
		fmt.Printf("%sQuicksort arr[%d..%d]: %v, pivot=%d\n", indent, low, high, arr[low:high+1], arr[high])
		pivotIndex := partition(arr, low, high, indent)
		fmt.Printf("%sPivot %d settled at index %d\n", indent, arr[pivotIndex], pivotIndex)
		fmt.Printf("%sArray now: %v\n", indent, arr)
		quickSort(arr, low, pivotIndex-1, depth+1)
		quickSort(arr, pivotIndex+1, high, depth+1)
	}
}

func partition(arr []int, low, high int, indent string) int {
	pivot := arr[high]
	boundary := low - 1

	for i := low; i < high; i++ {
		if arr[i] <= pivot {
			boundary++
			fmt.Printf("%s  %d <= pivot %d: swap arr[%d]=%d with arr[%d]=%d\n",
				indent, arr[i], pivot, i, arr[i], boundary, arr[boundary])
			arr[boundary], arr[i] = arr[i], arr[boundary]
		} else {
			fmt.Printf("%s  %d > pivot %d: leave in place\n", indent, arr[i], pivot)
		}
	}
	arr[boundary+1], arr[high] = arr[high], arr[boundary+1]
	return boundary + 1
}

func DemoQuickSort() {
	fmt.Println("Quicksort")
	input := []int{10, 7, 8, 9, 1, 5}
	fmt.Printf("Input: %v\n\n", input)
	quickSort(input, 0, len(input)-1, 0)
	fmt.Printf("\nSorted: %v\n", input)

	fmt.Println("\033[32mBest for: general-purpose in-memory sorting, cache-friendly access\033[0m")
	fmt.Println("\033[32mRisk: O(n^2) worst case on sorted data - mitigated by random pivot selection\033[0m")
}
