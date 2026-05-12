// heap.go implements a min-heap using a slice and shows how it underpins
// priority queues and Dijkstra's algorithm in graphs/dijkstra.go.
package main

import "fmt"

/*
A heap is a complete binary tree stored in an array where the parent is always
smaller than its children (min-heap) or always larger (max-heap). Complete
means every level is full except possibly the last, which is filled from left
to right. Storing the tree in an array works because the parent of a node at
index i is at index (i-1)/2 and its children are at 2*i+1 and 2*i+2. No
pointers needed.

The defining property of a min-heap is that the smallest element is always at
index 0. This makes reading the minimum a constant-time O(1) operation and
removing it a logarithmic O(log n) operation. To extract the minimum you swap
the root with the last element, shrink the slice by one and then push the new
root down (heapify-down) until it reaches a position where it is smaller than
both children. This costs O(log n) because the height of the heap is log n.

Insert works in reverse: append the new element at the end and push it up
(heapify-up) until it reaches a position where its parent is smaller. Also
O(log n). Both operations maintain the heap property throughout.

Heaps are the foundation of priority queues, where you always want the
highest-priority item next. Operating system schedulers, Dijkstra's shortest
path algorithm and Huffman encoding all rely on this behavior. When you need
a sorted queue where the minimum is always at hand and inserts happen
frequently, a heap beats a sorted array because insert is O(log n) rather
than O(n).
*/

type minHeap struct {
	items []int
}

func (h *minHeap) heapParent(i int) int { return (i - 1) / 2 }
func (h *minHeap) heapLeft(i int) int   { return 2*i + 1 }
func (h *minHeap) heapRight(i int) int  { return 2*i + 2 }

func (h *minHeap) insert(value int) {
	h.items = append(h.items, value)
	fmt.Printf("  Insert %d -> heap: %v\n", value, h.items)
	h.heapifyUp(len(h.items) - 1)
}

func (h *minHeap) heapifyUp(i int) {
	for i > 0 {
		p := h.heapParent(i)
		fmt.Printf("  Bubble up: %d at index %d, parent %d at index %d\n", h.items[i], i, h.items[p], p)
		if h.items[i] < h.items[p] {
			fmt.Printf("  %d < %d, swap\n", h.items[i], h.items[p])
			h.items[i], h.items[p] = h.items[p], h.items[i]
			i = p
		} else {
			fmt.Printf("  %d >= %d, heap property satisfied\n", h.items[i], h.items[p])
			break
		}
	}
	fmt.Printf("  Heap after bubble up: %v\n", h.items)
}

func (h *minHeap) extractMin() (int, bool) {
	if len(h.items) == 0 {
		return 0, false
	}
	min := h.items[0]
	last := len(h.items) - 1
	h.items[0] = h.items[last]
	h.items = h.items[:last]
	fmt.Printf("  ExtractMin: removed %d, moved last element to root -> %v\n", min, h.items)
	h.heapifyDown(0)
	return min, true
}

func (h *minHeap) heapifyDown(i int) {
	n := len(h.items)
	for {
		smallest := i
		l := h.heapLeft(i)
		r := h.heapRight(i)
		if l < n && h.items[l] < h.items[smallest] {
			smallest = l
		}
		if r < n && h.items[r] < h.items[smallest] {
			smallest = r
		}
		if smallest == i {
			break
		}
		fmt.Printf("  Bubble down: swap %d with child %d\n", h.items[i], h.items[smallest])
		h.items[i], h.items[smallest] = h.items[smallest], h.items[i]
		i = smallest
	}
	fmt.Printf("  Heap after bubble down: %v\n", h.items)
}

func DemoHeap() {
	fmt.Println("Min-Heap")
	h := &minHeap{}

	fmt.Println("\nInserting elements:")
	for _, v := range []int{40, 10, 30, 20, 50} {
		h.insert(v)
		fmt.Println()
	}

	fmt.Println("\nExtracting minimums (always gets smallest first):")
	for len(h.items) > 0 {
		min, _ := h.extractMin()
		fmt.Printf("  Extracted: %d\n\n", min)
	}

	fmt.Println("\033[32mBest for: priority queues, scheduling, Dijkstra's algorithm\033[0m")
	fmt.Println("\033[32mGives you the min (or max) in O(1), insert/extract in O(log n)\033[0m")
}
