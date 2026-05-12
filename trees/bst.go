// bst.go implements a binary search tree where all left descendants are
// smaller and all right descendants are larger than any given node.
package main

import "fmt"

/*
A binary search tree is a binary tree with one additional rule: for every
node, all values in its left subtree are smaller and all values in its right
subtree are larger. This ordering invariant is what gives the BST its power.
When you search for a value, you do not need to check every node. At each
node you ask: is the target smaller, equal, or larger? If smaller, go left
and ignore the entire right subtree. If larger, go right. Each comparison
eliminates roughly half the remaining tree.

In a balanced BST, this means search, insert and delete all run in O(log n)
time, where n is the number of nodes. A million-node tree requires at most
about twenty comparisons to find any value. This is the same reason binary
search on a sorted array is fast, but the BST supports dynamic inserts and
deletes without the O(n) shifting cost of an array.

The danger of a BST is that balance is not guaranteed. If you insert values
in sorted order (1, 2, 3, 4, 5...), every new node becomes the right child of
the previous one. The tree degenerates into a linked list with O(n)
performance. This is why AVL trees exist, which you can see in avl.go.

Delete is the most complex operation because there are three cases. If the
node has no children you simply remove it. If it has one child you replace the
node with that child. If it has two children you find the in-order successor,
the smallest value in the right subtree, copy its value into the node being
deleted and then delete the successor from its original position.
*/

type bstNode struct {
	value int
	left  *bstNode
	right *bstNode
}

type bst struct {
	root *bstNode
}

func (t *bst) insert(value int) {
	fmt.Printf("  Insert %d: ", value)
	t.root = bstInsert(t.root, value)
}

func bstInsert(node *bstNode, value int) *bstNode {
	if node == nil {
		fmt.Printf("placed here\n")
		return &bstNode{value: value}
	}
	if value < node.value {
		fmt.Printf("%d < %d go left, ", value, node.value)
		node.left = bstInsert(node.left, value)
	} else if value > node.value {
		fmt.Printf("%d > %d go right, ", value, node.value)
		node.right = bstInsert(node.right, value)
	} else {
		fmt.Printf("duplicate, skipping\n")
	}
	return node
}

func (t *bst) search(value int) bool {
	fmt.Printf("  Search %d: ", value)
	return bstSearch(t.root, value)
}

func bstSearch(node *bstNode, value int) bool {
	if node == nil {
		fmt.Println("not found")
		return false
	}
	if value == node.value {
		fmt.Printf("found at node %d\n", node.value)
		return true
	}
	if value < node.value {
		fmt.Printf("%d < %d go left, ", value, node.value)
		return bstSearch(node.left, value)
	}
	fmt.Printf("%d > %d go right, ", value, node.value)
	return bstSearch(node.right, value)
}

func (t *bst) delete(value int) {
	fmt.Printf("  Delete %d\n", value)
	t.root = bstDelete(t.root, value)
}

func bstDelete(node *bstNode, value int) *bstNode {
	if node == nil {
		return nil
	}
	if value < node.value {
		fmt.Printf("  %d < %d go left\n", value, node.value)
		node.left = bstDelete(node.left, value)
	} else if value > node.value {
		fmt.Printf("  %d > %d go right\n", value, node.value)
		node.right = bstDelete(node.right, value)
	} else {
		fmt.Printf("  Found %d\n", value)
		if node.left == nil {
			fmt.Println("  No left child: replace with right child")
			return node.right
		}
		if node.right == nil {
			fmt.Println("  No right child: replace with left child")
			return node.left
		}
		successor := bstMinNode(node.right)
		fmt.Printf("  Two children: replace value with in-order successor %d\n", successor.value)
		node.value = successor.value
		node.right = bstDelete(node.right, successor.value)
	}
	return node
}

func bstMinNode(node *bstNode) *bstNode {
	for node.left != nil {
		node = node.left
	}
	return node
}

func (t *bst) inOrder(node *bstNode) {
	if node == nil {
		return
	}
	t.inOrder(node.left)
	fmt.Printf("%d ", node.value)
	t.inOrder(node.right)
}

func DemoBST() {
	fmt.Println("Binary Search Tree")
	t := &bst{}

	fmt.Println("\nInserting (each step shows the comparison path):")
	for _, v := range []int{50, 30, 70, 20, 40, 60, 80} {
		t.insert(v)
	}

	fmt.Print("\nIn-order (always produces sorted output in a BST): ")
	t.inOrder(t.root)
	fmt.Println()

	fmt.Println("\nSearching:")
	t.search(40)
	t.search(99)

	fmt.Println("\nDeleting 30 (node with two children):")
	t.delete(30)
	fmt.Print("After delete in-order: ")
	t.inOrder(t.root)
	fmt.Println()

	fmt.Println("\033[32mBest for: sorted dynamic data, range queries, ordered maps\033[0m")
	fmt.Println("\033[32mRisk: degrades to O(n) if data is inserted in order (see avl.go)\033[0m")
}
