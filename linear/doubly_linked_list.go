// doubly_linked_list.go extends the singly linked list from linked_list.go
// by adding a prev pointer, enabling O(1) tail operations and backward traversal.
package main

import "fmt"

/*
A doubly linked list extends the singly linked list by giving each node two
pointers: next pointing forward and prev pointing backward. This costs an extra
pointer worth of memory per node, but it buys you several capabilities that
the singly linked list cannot provide cheaply.

By tracking both a head and a tail pointer, inserting at the tail becomes O(1)
instead of O(n). You no longer need to walk the entire list to find the end.
Deletion also improves in one important case: if you have a reference to a
node you want to remove, you can unlink it in O(1) because you can update both
its predecessor's next pointer and its successor's prev pointer directly.
In a singly linked list you would need to traverse from the head to find the
predecessor first.

Backward traversal is the other key gain. Starting from the tail, you can walk
the list in reverse by following prev pointers. This is how LRU caches work
under the hood: the most recently used item is at the head, the least recently
used is at the tail and when the cache fills you evict the tail in O(1).

InsertHead and InsertTail both run in O(1) by updating the head and tail
pointers along with the neighboring nodes' prev and next pointers. Delete
searches by value and unlinks the matching node, updating all surrounding
pointers in constant time once the node is found. TraverseForward and
TraverseBackward both print the list so you can see the chain in both
directions.
*/

type dNode struct {
	value int
	prev  *dNode
	next  *dNode
}

type doublyLinkedList struct {
	head *dNode
	tail *dNode
	size int
}

func (l *doublyLinkedList) insertHead(value int) {
	node := &dNode{value: value}
	if l.head == nil {
		l.head = node
		l.tail = node
	} else {
		node.next = l.head
		l.head.prev = node
		l.head = node
	}
	l.size++
	fmt.Printf("  InsertHead %d -> ", value)
	l.traverseForward()
}

func (l *doublyLinkedList) insertTail(value int) {
	node := &dNode{value: value}
	if l.tail == nil {
		l.head = node
		l.tail = node
	} else {
		node.prev = l.tail
		l.tail.next = node
		l.tail = node
	}
	l.size++
	fmt.Printf("  InsertTail %d (O(1) - tail pointer) -> ", value)
	l.traverseForward()
}

func (l *doublyLinkedList) delete(value int) {
	current := l.head
	for current != nil {
		fmt.Printf("  Checking node %d\n", current.value)
		if current.value == value {
			fmt.Printf("  Found %d, unlinking (updating prev and next pointers)\n", value)
			if current.prev != nil {
				current.prev.next = current.next
			} else {
				l.head = current.next
			}
			if current.next != nil {
				current.next.prev = current.prev
			} else {
				l.tail = current.prev
			}
			l.size--
			return
		}
		current = current.next
	}
}

func (l *doublyLinkedList) traverseForward() {
	current := l.head
	for current != nil {
		fmt.Printf("[%d]", current.value)
		if current.next != nil {
			fmt.Printf(" <-> ")
		}
		current = current.next
	}
	fmt.Println(" -> nil")
}

func (l *doublyLinkedList) traverseBackward() {
	current := l.tail
	fmt.Print("nil <- ")
	for current != nil {
		fmt.Printf("[%d]", current.value)
		if current.prev != nil {
			fmt.Printf(" <-> ")
		}
		current = current.prev
	}
	fmt.Println()
}

func DemoDoublyLinkedList() {
	fmt.Println("Doubly Linked List")
	list := &doublyLinkedList{}

	fmt.Println("\nInserting at head and tail:")
	list.insertHead(20)
	list.insertHead(10)
	list.insertTail(30)
	list.insertTail(40)

	fmt.Println("\nTraverse backward from tail:")
	list.traverseBackward()

	fmt.Println("\nDeleting value 20:")
	list.delete(20)
	fmt.Printf("After delete forward:  ")
	list.traverseForward()
	fmt.Printf("After delete backward: ")
	list.traverseBackward()

	fmt.Println("\033[32mBest for: LRU caches, browser history, undo/redo systems\033[0m")
	fmt.Println("\033[32mAvoid when: memory is tight (two pointers per node vs one)\033[0m")
}
