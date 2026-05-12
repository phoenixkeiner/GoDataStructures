// bubble_sort.go implements bubble sort and explains why it is rarely used
// in production but is a clean introduction to sorting concepts.
package main

import "fmt"

/*
Bubble sort repeatedly steps through the list, compares adjacent elements and
swaps them if they are in the wrong order. Each full pass through the list
guarantees that the largest unsorted element has bubbled to its correct
position at the end. After n passes, the entire list is sorted.

The name comes from how large values bubble toward the end of the list with
each pass. After the first pass the largest element is in its final position.
After the second pass the second-largest is also settled. Each pass does one
fewer comparison because the end of the list is already sorted.

Bubble sort runs in O(n squared) time in the average and worst case, which
makes it impractical for large datasets. Merge sort and quicksort handle
100,000 elements easily; bubble sort on the same dataset would take millions
of comparisons. The one case where bubble sort shines is a nearly sorted list:
with the early-exit optimization that stops if no swaps occurred in a pass,
bubble sort is O(n) on an already-sorted list.

It is worth learning because it is the most intuitive sorting algorithm and
makes the concepts of comparison and swapping concrete. Once you understand
bubble sort, merge sort and quicksort make more sense because you can see what
problem they are solving more cleverly.
*/

func bubbleSort(arr []int) []int {
	result := make([]int, len(arr))
	copy(result, arr)
	n := len(result)

	for pass := 0; pass < n-1; pass++ {
		fmt.Printf("  Pass %d: %v\n", pass+1, result)
		swapped := false
		for i := 0; i < n-1-pass; i++ {
			if result[i] > result[i+1] {
				fmt.Printf("    %d > %d, swap\n", result[i], result[i+1])
				result[i], result[i+1] = result[i+1], result[i]
				swapped = true
			}
		}
		if !swapped {
			fmt.Printf("  No swaps in pass %d, list is sorted early\n", pass+1)
			break
		}
	}
	return result
}

func DemoBubbleSort() {
	fmt.Println("Bubble Sort")
	input := []int{64, 34, 25, 12, 22, 11, 90}
	fmt.Printf("Input:  %v\n", input)
	sorted := bubbleSort(input)
	fmt.Printf("Sorted: %v\n", sorted)

	fmt.Println("\033[32mBest for: nearly sorted data, teaching sorting concepts\033[0m")
	fmt.Println("\033[32mAvoid for: large datasets - O(n^2) is too slow (use merge sort or quicksort)\033[0m")
}
