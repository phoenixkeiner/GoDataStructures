// btree.go implements an order-2 B-tree where each node holds 1-3 keys
// and 2-4 children. B-trees are the foundation of database indexes.
package main

import "fmt"

/*
A B-tree is a self-balancing search tree designed for systems where reading
data in large blocks is expensive, like a hard disk or an SSD. Unlike a BST
where each node holds one key, a B-tree node holds many keys. An order-t
B-tree requires each node to hold between t-1 and 2t-1 keys. When a node
fills up, it splits into two nodes and pushes the median key up to its parent.
This split-and-push strategy keeps all leaves at the same depth, guaranteeing
that every search path from root to leaf is exactly the same length.

The reason databases use B-trees rather than AVL trees comes down to how
storage works. When a database reads from disk, it reads a full page at a
time, typically 4 to 16 kilobytes. An AVL tree node holds one key and two
pointers. A B-tree node is sized to fill one disk page and holds hundreds of
keys. A million-record B-tree might be only 3 to 4 levels deep, meaning 3 to
4 disk reads to find any record. An AVL tree for the same dataset would be
about 20 levels deep, requiring 20 disk reads. PostgreSQL, MySQL, SQLite and
most other relational databases use B-trees or their variant B+ trees for
their indexes.

This implementation uses order 2, meaning each node holds 1 to 3 keys and 2
to 4 children. When a node exceeds 3 keys on insert, it splits: the median
key moves to the parent and the remaining keys form two new child nodes. The
Printf output shows each comparison, each split and how the median propagates
upward so you can trace the restructuring step by step.
*/

const btreeOrder = 2

type bTreeNode struct {
	keys     []int
	children []*bTreeNode
	isLeaf   bool
}

type bTree struct {
	root *bTreeNode
}

func newBTree() *bTree {
	return &bTree{root: &bTreeNode{isLeaf: true}}
}

func (t *bTree) insert(key int) {
	fmt.Printf("\nInsert %d:\n", key)
	root := t.root
	if len(root.keys) == 2*btreeOrder-1 {
		fmt.Printf("  Root is full (%v), splitting root\n", root.keys)
		newRoot := &bTreeNode{}
		newRoot.children = append(newRoot.children, t.root)
		t.splitChild(newRoot, 0)
		t.root = newRoot
	}
	t.insertNonFull(t.root, key)
	fmt.Printf("  Tree after insert:\n")
	t.printTree(t.root, 0)
}

func (t *bTree) insertNonFull(node *bTreeNode, key int) {
	i := len(node.keys) - 1
	if node.isLeaf {
		node.keys = append(node.keys, 0)
		for i >= 0 && key < node.keys[i] {
			fmt.Printf("  %d < %d, shift right\n", key, node.keys[i])
			node.keys[i+1] = node.keys[i]
			i--
		}
		node.keys[i+1] = key
		fmt.Printf("  Inserted %d into leaf -> keys: %v\n", key, node.keys)
	} else {
		for i >= 0 && key < node.keys[i] {
			i--
		}
		i++
		fmt.Printf("  Navigate to child %d (keys: %v)\n", i, node.children[i].keys)
		if len(node.children[i].keys) == 2*btreeOrder-1 {
			fmt.Printf("  Child %d is full, splitting\n", i)
			t.splitChild(node, i)
			if key > node.keys[i] {
				i++
			}
		}
		t.insertNonFull(node.children[i], key)
	}
}

func (t *bTree) splitChild(parent *bTreeNode, i int) {
	child := parent.children[i]
	mid := btreeOrder - 1
	medianKey := child.keys[mid]
	fmt.Printf("  Split child with keys %v: median=%d moves up\n", child.keys, medianKey)

	newChild := &bTreeNode{isLeaf: child.isLeaf}
	newChild.keys = append(newChild.keys, child.keys[mid+1:]...)
	child.keys = child.keys[:mid]

	if !child.isLeaf {
		newChild.children = append(newChild.children, child.children[mid+1:]...)
		child.children = child.children[:mid+1]
	}

	parent.keys = append(parent.keys, 0)
	copy(parent.keys[i+1:], parent.keys[i:])
	parent.keys[i] = medianKey

	parent.children = append(parent.children, nil)
	copy(parent.children[i+2:], parent.children[i+1:])
	parent.children[i+1] = newChild

	fmt.Printf("  Left keys: %v  Right keys: %v  Parent keys: %v\n",
		child.keys, newChild.keys, parent.keys)
}

func (t *bTree) printTree(node *bTreeNode, level int) {
	if node == nil {
		return
	}
	indent := ""
	for i := 0; i < level; i++ {
		indent += "  "
	}
	fmt.Printf("%sLevel %d keys: %v\n", indent, level, node.keys)
	for _, child := range node.children {
		t.printTree(child, level+1)
	}
}

func DemoBTree() {
	fmt.Println("B-Tree (Order 2)")
	fmt.Println("Each node holds 1-3 keys. Full nodes split on insert.")

	t := newBTree()
	for _, v := range []int{10, 20, 5, 6, 12, 30, 7, 17} {
		t.insert(v)
	}

	fmt.Println("\nFinal tree structure:")
	t.printTree(t.root, 0)

	fmt.Println("\033[32mBest for: database indexes, file systems, any disk-based storage\033[0m")
	fmt.Println("\033[32mNodes are sized to fill one disk page, minimizing expensive disk reads\033[0m")
}
