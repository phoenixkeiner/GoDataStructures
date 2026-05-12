// merge_sort.go implements merge sort, the standard stable O(n log n)
// sorting algorithm used in Go's sort.SliceStable and many languages' built-ins.
package main

import "fmt"

/*
Merge sort divides the list in half, recursively sorts each half and then
merges the two sorted halves into a single sorted list. This divide-and-conquer
approach runs in O(n log n) time regardless of the input. Unlike quicksort,
there is no bad case: merge sort performs the same number of operations on a
sorted list, a reversed list and a random list.

The key operation is the merge step. Given two sorted lists, you can produce a
single sorted list in O(n) time by walking both lists simultaneously and always
taking the smaller front element. This works because both lists are already
sorted, so the smallest remaining element is always at the front of one of them.

Merge sort is a stable sort, meaning elements with equal values appear in the
same relative order in the output as in the input. This matters when you are
sorting objects by one field and want a previous sort by another field to be
preserved. Go's sort.SliceStable uses merge sort for this reason. Many
database ORDER BY implementations are also merge sort based.

The cost of merge sort is memory. Unlike in-place sorting algorithms, merge
sort requires O(n) additional memory for the temporary arrays used during
merging. For most applications this is acceptable, but for very
memory-constrained environments an in-place algorithm like heapsort may be
preferred.
*/

func mergeSort(arr []int, depth int) []int {
	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  "
	}

	if len(arr) <= 1 {
		fmt.Printf("%sBase case: %v\n", indent, arr)
		return arr
	}

	mid := len(arr) / 2
	fmt.Printf("%sDivide %v into %v and %v\n", indent, arr, arr[:mid], arr[mid:])

	left := mergeSort(arr[:mid], depth+1)
	right := mergeSort(arr[mid:], depth+1)

	fmt.Printf("%sMerge %v and %v\n", indent, left, right)
	result := mergeSorted(left, right, indent)
	fmt.Printf("%sMerged: %v\n", indent, result)
	return result
}

func mergeSorted(left, right []int, indent string) []int {
	result := make([]int, 0, len(left)+len(right))
	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			fmt.Printf("%s  Take %d from left\n", indent, left[i])
			result = append(result, left[i])
			i++
		} else {
			fmt.Printf("%s  Take %d from right\n", indent, right[j])
			result = append(result, right[j])
			j++
		}
	}
	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result
}

func DemoMergeSort() {
	fmt.Println("Merge Sort")
	input := []int{38, 27, 43, 3, 9, 82, 10}
	fmt.Printf("Input: %v\n\n", input)
	sorted := mergeSort(input, 0)
	fmt.Printf("\nSorted: %v\n", sorted)

	fmt.Println("\033[32mBest for: stable sorting, linked lists, external sorting of large files\033[0m")
	fmt.Println("\033[32mTrade-off: O(n) extra memory, but guaranteed O(n log n) always\033[0m")
}
