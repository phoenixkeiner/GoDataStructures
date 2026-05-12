// stack.go implements a LIFO stack using a Go slice and shows real-world
// use cases like call stacks and undo history.
package main

import "fmt"

/*
A stack enforces a Last In, First Out access pattern. The last item pushed
onto the stack is always the first one you can remove. Think of a stack of
plates: you can only take from the top and you can only add to the top.
There is no reaching into the middle.

This constraint turns out to be extremely useful. The call stack in every
program you write is a stack: when a function is called, its frame is pushed;
when it returns, its frame is popped. Undo history in text editors works the
same way. Parsing and evaluating arithmetic expressions with parentheses uses
a stack to track which opening bracket is waiting for its closing match.
Depth-first search, which you will see in the graphs section, uses a stack
either explicitly or via recursion.

Under the hood, this implementation uses a Go slice. Push appends to the
end of the slice, which is O(1) amortized. Pop removes the last element and
returns it, also O(1). Peek looks at the top element without removing it.
The end of the slice is the top of the stack, so there is no shifting of
elements on any operation. Everything is constant time.
*/

type stack struct {
	items []int
}

func (s *stack) push(value int) {
	s.items = append(s.items, value)
	fmt.Printf("  Push %d -> stack (top to bottom): %v\n", value, reverseSlice(s.items))
}

func (s *stack) pop() (int, bool) {
	if len(s.items) == 0 {
		fmt.Println("  Pop -> stack is empty")
		return 0, false
	}
	top := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	fmt.Printf("  Pop -> removed %d, stack now: %v\n", top, reverseSlice(s.items))
	return top, true
}

func (s *stack) peek() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	top := s.items[len(s.items)-1]
	fmt.Printf("  Peek -> top is %d (not removed)\n", top)
	return top, true
}

func reverseSlice(items []int) []int {
	result := make([]int, len(items))
	for i, v := range items {
		result[len(items)-1-i] = v
	}
	return result
}

func DemoStack() {
	fmt.Println("Stack (LIFO)")
	s := &stack{}

	fmt.Println("\nPushing elements:")
	s.push(10)
	s.push(20)
	s.push(30)

	fmt.Println("\nPeeking at top:")
	s.peek()

	fmt.Println("\nPopping all elements (last in, first out):")
	s.pop()
	s.pop()
	s.pop()
	s.pop()

	fmt.Println("\033[32mBest for: undo systems, call stacks, expression parsing, DFS\033[0m")
	fmt.Println("\033[32mAvoid when: you need FIFO order (use queue instead)\033[0m")
}
