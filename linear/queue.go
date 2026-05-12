// queue.go implements a FIFO queue using a Go slice and demonstrates
// use cases like job queues and BFS, which is explored further in graphs/bfs.go.
package main

import "fmt"

/*
A queue enforces a First In, First Out access pattern. The first item added is
the first item removed. Think of a checkout line at a store: the person who
arrived first is served first. No cutting in front.

Queues appear everywhere in systems programming. A web server uses a queue to
hold incoming requests when all workers are busy. A printer uses a queue to
manage print jobs. Background job processors like Sidekiq or BullMQ are built
on queue semantics. Breadth-first search, covered in graphs/bfs.go, depends
on a queue to explore nodes level by level.

The implementation here uses a slice. Enqueue appends to the back, which is
O(1) amortized. Dequeue removes from the front using slice reslicing, which
is also O(1) but leaves the front of the underlying array unreachable and
eventually wastes memory. For a production queue you would use a circular
buffer or a linked list to reclaim that memory. For learning purposes the
slice approach makes the logic easy to follow without obscuring it with
bookkeeping.
*/

type queue struct {
	items []int
}

func (q *queue) enqueue(value int) {
	q.items = append(q.items, value)
	fmt.Printf("  Enqueue %d -> queue (front to back): %v\n", value, q.items)
}

func (q *queue) dequeue() (int, bool) {
	if len(q.items) == 0 {
		fmt.Println("  Dequeue -> queue is empty")
		return 0, false
	}
	front := q.items[0]
	q.items = q.items[1:]
	fmt.Printf("  Dequeue -> removed %d, queue now: %v\n", front, q.items)
	return front, true
}

func (q *queue) peek() (int, bool) {
	if len(q.items) == 0 {
		return 0, false
	}
	fmt.Printf("  Peek -> front is %d (not removed)\n", q.items[0])
	return q.items[0], true
}

func DemoQueue() {
	fmt.Println("Queue (FIFO)")
	q := &queue{}

	fmt.Println("\nEnqueuing elements:")
	q.enqueue(10)
	q.enqueue(20)
	q.enqueue(30)

	fmt.Println("\nPeeking at front:")
	q.peek()

	fmt.Println("\nDequeuing all elements (first in, first out):")
	q.dequeue()
	q.dequeue()
	q.dequeue()
	q.dequeue()

	fmt.Println("\033[32mBest for: job queues, request handling, BFS, print spoolers\033[0m")
	fmt.Println("\033[32mAvoid when: you need LIFO order (use stack instead)\033[0m")
}
