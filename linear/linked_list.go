// linked_list.go implements a singly linked list and connects to
// doubly_linked_list.go which extends this with a backward pointer.
package main

import "fmt"

/*
A singly linked list is a chain of nodes where each node holds a value and a
pointer to the next node in the chain. Unlike an array, the nodes do not sit
in contiguous memory. Each node can be anywhere in the heap, connected only
by the next pointer. This means you cannot jump to a node by index. To reach
the fifth element, you must follow the chain from the head, one node at a
time, making random access O(n).

The payoff for giving up random access is cheap insertions and deletions. To
insert a new node at the head, you just point the new node at the current head
and update the head pointer. That is O(1) regardless of list size. To delete a
node, you update the predecessor's next pointer to skip over it. No shifting of
other elements is required. This makes linked lists ideal when your workload
involves frequent insertions at either end or deletions by reference, like
implementing a stack, a queue, or a music playlist.

The functions in this file cover the three most common operations. InsertHead
adds a node to the front of the list in O(1). InsertTail walks to the last
node and attaches the new node there, costing O(n) because we do not track a
tail pointer. Delete searches for the first node with a matching value and
unlinks it by updating the predecessor's next pointer. Traverse walks the
entire list and prints each value so you can see the chain.
*/

type listNode struct {
	value int
	next  *listNode
}

type linkedList struct {
	head *listNode
	size int
}

func (l *linkedList) insertHead(value int) {
	node := &listNode{value: value}
	node.next = l.head
	l.head = node
	l.size++
	fmt.Printf("  InsertHead %d -> list is now: ", value)
	l.traverse()
}

func (l *linkedList) insertTail(value int) {
	node := &listNode{value: value}
	if l.head == nil {
		l.head = node
		l.size++
		fmt.Printf("  InsertTail %d (empty list, becomes head) -> ", value)
		l.traverse()
		return
	}
	current := l.head
	for current.next != nil {
		fmt.Printf("  Walking node %d...\n", current.value)
		current = current.next
	}
	current.next = node
	l.size++
	fmt.Printf("  InsertTail %d attached -> ", value)
	l.traverse()
}

func (l *linkedList) delete(value int) {
	if l.head == nil {
		fmt.Println("  List is empty, nothing to delete")
		return
	}
	if l.head.value == value {
		fmt.Printf("  Deleting head node %d\n", value)
		l.head = l.head.next
		l.size--
		return
	}
	current := l.head
	for current.next != nil {
		fmt.Printf("  Checking node %d -> next is %d\n", current.value, current.next.value)
		if current.next.value == value {
			fmt.Printf("  Found %d, unlinking it\n", value)
			current.next = current.next.next
			l.size--
			return
		}
		current = current.next
	}
	fmt.Printf("  Value %d not found\n", value)
}

func (l *linkedList) traverse() {
	current := l.head
	for current != nil {
		fmt.Printf("[%d]", current.value)
		if current.next != nil {
			fmt.Printf(" -> ")
		}
		current = current.next
	}
	fmt.Println(" -> nil")
}

func DemoLinkedList() {
	fmt.Println("Singly Linked List")
	list := &linkedList{}

	fmt.Println("\nInserting at head (O(1)):")
	list.insertHead(10)
	list.insertHead(20)
	list.insertHead(30)

	fmt.Println("\nInserting at tail (O(n) - must walk to end):")
	list.insertTail(5)

	fmt.Println("\nDeleting value 20:")
	list.delete(20)
	fmt.Printf("After delete: ")
	list.traverse()

	fmt.Println("\033[32mBest for: frequent head insertions, implementing stacks and queues\033[0m")
	fmt.Println("\033[32mAvoid when: you need random access by index (use array instead)\033[0m")
}
