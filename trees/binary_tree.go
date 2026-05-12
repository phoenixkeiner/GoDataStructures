// binary_tree.go implements a general binary tree with all four traversal
// orders. bst.go builds on this by adding the ordering invariant.
package main

import "fmt"

/*
A binary tree is a hierarchical structure where each node has at most two
children, referred to as the left child and the right child. Unlike linear
structures, trees branch, allowing you to represent hierarchical relationships
naturally. A file system, an HTML DOM and an organization chart are all trees.

The key insight of trees is that many operations that take O(n) in a list can
take O(log n) in a balanced tree, because at each node you can eliminate half
the remaining tree. A balanced binary tree with one million nodes has only
about twenty levels, so any path from root to leaf is at most twenty steps.

This file covers a plain binary tree with no ordering rules. Elements are
inserted level by level using a queue so the tree stays as full as possible.
The four traversal patterns each visit every node in a different order and
each order is useful in different situations.

In-order traversal visits left, then current, then right. For a binary search
tree this produces sorted output. Pre-order visits current first, making it
useful for copying or serializing a tree. Post-order visits children before
the parent, useful for deletion because you free children before the parent.
Level-order traversal visits all nodes at depth 0, then depth 1 and so on,
which is useful for finding the shortest path and is the foundation of BFS.
*/

type btNode struct {
	value int
	left  *btNode
	right *btNode
}

type binaryTree struct {
	root *btNode
}

func (t *binaryTree) insert(value int) {
	node := &btNode{value: value}
	if t.root == nil {
		t.root = node
		fmt.Printf("  Insert %d as root\n", value)
		return
	}
	queue := []*btNode{t.root}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		fmt.Printf("  Visiting node %d\n", current.value)
		if current.left == nil {
			current.left = node
			fmt.Printf("  Insert %d as left child of %d\n", value, current.value)
			return
		}
		queue = append(queue, current.left)
		if current.right == nil {
			current.right = node
			fmt.Printf("  Insert %d as right child of %d\n", value, current.value)
			return
		}
		queue = append(queue, current.right)
	}
}

func (t *binaryTree) inOrder(node *btNode) {
	if node == nil {
		return
	}
	t.inOrder(node.left)
	fmt.Printf("%d ", node.value)
	t.inOrder(node.right)
}

func (t *binaryTree) preOrder(node *btNode) {
	if node == nil {
		return
	}
	fmt.Printf("%d ", node.value)
	t.preOrder(node.left)
	t.preOrder(node.right)
}

func (t *binaryTree) postOrder(node *btNode) {
	if node == nil {
		return
	}
	t.postOrder(node.left)
	t.postOrder(node.right)
	fmt.Printf("%d ", node.value)
}

func (t *binaryTree) levelOrder() {
	if t.root == nil {
		return
	}
	queue := []*btNode{t.root}
	level := 0
	for len(queue) > 0 {
		levelSize := len(queue)
		fmt.Printf("  Level %d: ", level)
		for i := 0; i < levelSize; i++ {
			node := queue[0]
			queue = queue[1:]
			fmt.Printf("%d ", node.value)
			if node.left != nil {
				queue = append(queue, node.left)
			}
			if node.right != nil {
				queue = append(queue, node.right)
			}
		}
		fmt.Println()
		level++
	}
}

func DemoBinaryTree() {
	fmt.Println("Binary Tree")
	t := &binaryTree{}

	fmt.Println("\nInserting level by level:")
	for _, v := range []int{1, 2, 3, 4, 5, 6, 7} {
		t.insert(v)
	}

	fmt.Print("\nIn-order   (left -> root -> right): ")
	t.inOrder(t.root)
	fmt.Println()

	fmt.Print("Pre-order  (root -> left -> right): ")
	t.preOrder(t.root)
	fmt.Println()

	fmt.Print("Post-order (left -> right -> root): ")
	t.postOrder(t.root)
	fmt.Println()

	fmt.Println("\nLevel-order traversal:")
	t.levelOrder()

	fmt.Println("\033[32mBest for: hierarchical data, DOM trees, file systems\033[0m")
	fmt.Println("\033[32mAdd ordering rules and you get a BST (see bst.go)\033[0m")
}
