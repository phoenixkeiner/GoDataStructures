// avl.go implements a self-balancing AVL tree that guarantees O(log n)
// operations by performing rotations after every insert.
package main

import "fmt"

/*
An AVL tree is a binary search tree that automatically keeps itself balanced.
Every node tracks a balance factor: the height of its right subtree minus the
height of its left subtree. If that factor ever goes outside the range of -1
to 1, the tree performs a rotation to restore balance. This guarantee means
the height of an AVL tree with n nodes is always O(log n), so search, insert,
and delete are always O(log n) even in the worst case.

The BST in bst.go has no such guarantee. Insert sorted data into it and the
height becomes O(n), destroying the performance benefit entirely. The AVL
tree solves this by detecting and fixing imbalance immediately after every
insert.

There are four rotation cases. A right rotation is used when a node becomes
left-heavy and the left child is also left-heavy. A left rotation mirrors
this for right-heavy nodes. A left-right rotation handles the case where a
node is left-heavy but its left child is right-heavy: first rotate the left
child left, then rotate the current node right. A right-left rotation is the
mirror of that case.

Each rotation is a local restructuring of three nodes and their pointers. No
values are changed, only the shape of the tree. After a rotation the ordering
invariant of the BST is preserved and the balance factor returns to an
acceptable range. The Printf statements show which rotation fires and why, so
you can trace the rebalancing as it happens.
*/

type avlNode struct {
	value  int
	left   *avlNode
	right  *avlNode
	height int
}

func avlHeight(n *avlNode) int {
	if n == nil {
		return 0
	}
	return n.height
}

func avlMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func avlUpdateHeight(n *avlNode) {
	n.height = 1 + avlMax(avlHeight(n.left), avlHeight(n.right))
}

func avlBalance(n *avlNode) int {
	if n == nil {
		return 0
	}
	return avlHeight(n.right) - avlHeight(n.left)
}

func rotateRight(y *avlNode) *avlNode {
	fmt.Printf("  Right rotation at node %d\n", y.value)
	x := y.left
	t := x.right
	x.right = y
	y.left = t
	avlUpdateHeight(y)
	avlUpdateHeight(x)
	return x
}

func rotateLeft(x *avlNode) *avlNode {
	fmt.Printf("  Left rotation at node %d\n", x.value)
	y := x.right
	t := y.left
	y.left = x
	x.right = t
	avlUpdateHeight(x)
	avlUpdateHeight(y)
	return y
}

func avlInsert(node *avlNode, value int) *avlNode {
	if node == nil {
		fmt.Printf("  Placed %d\n", value)
		return &avlNode{value: value, height: 1}
	}
	if value < node.value {
		fmt.Printf("  %d < %d go left\n", value, node.value)
		node.left = avlInsert(node.left, value)
	} else if value > node.value {
		fmt.Printf("  %d > %d go right\n", value, node.value)
		node.right = avlInsert(node.right, value)
	} else {
		fmt.Println("  Duplicate, skipping")
		return node
	}

	avlUpdateHeight(node)
	balance := avlBalance(node)
	fmt.Printf("  Node %d: balance factor = %d\n", node.value, balance)

	if balance < -1 && value < node.left.value {
		fmt.Printf("  Left-left case at %d\n", node.value)
		return rotateRight(node)
	}
	if balance > 1 && value > node.right.value {
		fmt.Printf("  Right-right case at %d\n", node.value)
		return rotateLeft(node)
	}
	if balance < -1 && value > node.left.value {
		fmt.Printf("  Left-right case at %d: rotate left child left, then rotate right\n", node.value)
		node.left = rotateLeft(node.left)
		return rotateRight(node)
	}
	if balance > 1 && value < node.right.value {
		fmt.Printf("  Right-left case at %d: rotate right child right, then rotate left\n", node.value)
		node.right = rotateRight(node.right)
		return rotateLeft(node)
	}

	return node
}

func avlInOrder(node *avlNode) {
	if node == nil {
		return
	}
	avlInOrder(node.left)
	fmt.Printf("%d(h%d) ", node.value, node.height)
	avlInOrder(node.right)
}

type avlTree struct {
	root *avlNode
}

func (t *avlTree) insert(value int) {
	fmt.Printf("\nInserting %d:\n", value)
	t.root = avlInsert(t.root, value)
}

func DemoAVL() {
	fmt.Println("AVL Tree (Self-Balancing BST)")
	fmt.Println("Inserting in sorted order (would break a plain BST):")

	t := &avlTree{}
	for _, v := range []int{10, 20, 30, 40, 50} {
		t.insert(v)
	}

	fmt.Print("\nIn-order (sorted, each node shows height): ")
	avlInOrder(t.root)
	fmt.Println()
	fmt.Printf("Root: %d (tree stayed balanced despite sorted inserts)\n", t.root.value)

	fmt.Println("\033[32mBest for: sorted data with frequent inserts and deletes, ordered maps\033[0m")
	fmt.Println("\033[32mTrade-off: rotations add overhead vs plain BST, but guarantee O(log n)\033[0m")
}
