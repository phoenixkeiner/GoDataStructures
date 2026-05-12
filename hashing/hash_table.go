// hash_table.go implements a hash table with separate chaining for collision
// handling, showing how map literals in Go work under the hood.
package main

import "fmt"

/*
A hash table maps keys to values in O(1) average time. The core idea is a hash
function: a function that takes a key and returns an integer index into an
underlying array. If the hash function spreads keys evenly, each bucket holds
very few entries and lookups are nearly instant.

The problem is collisions: two different keys can hash to the same index. There
are two main strategies for handling this. Open addressing stores all entries
in the array itself and probes for the next empty slot on collision. Separate
chaining, used here, keeps a linked list at each bucket and appends collisions
to the list. Separate chaining is simpler to implement and handles high load
factors better. Go's built-in map uses a more sophisticated variant of hash
table internally.

The hash function in this file sums the byte values of the key string and takes
the modulo of the table size. This is simple to understand but not suitable for
production because it clusters anagrams into the same bucket. Production hash
functions like FNV or MurmurHash distribute keys more uniformly.

Insert hashes the key, walks the chain at that bucket to check for an existing
entry with the same key and either updates it or prepends a new node. Get does
the same walk and returns the value if found. Delete finds the entry and unlinks
it from the chain. The output shows which bucket each key maps to, making the
collision behavior visible.
*/

type hashEntry struct {
	key   string
	value int
	next  *hashEntry
}

type hashTable struct {
	buckets []*hashEntry
	size    int
}

func newHashTable(size int) *hashTable {
	return &hashTable{
		buckets: make([]*hashEntry, size),
		size:    size,
	}
}

func (h *hashTable) hash(key string) int {
	total := 0
	for _, ch := range key {
		total += int(ch)
	}
	return total % h.size
}

func (h *hashTable) insert(key string, value int) {
	bucket := h.hash(key)
	fmt.Printf("  Insert \"%s\"=%d -> bucket %d\n", key, value, bucket)

	current := h.buckets[bucket]
	for current != nil {
		if current.key == key {
			fmt.Printf("  Key exists, updating value to %d\n", value)
			current.value = value
			return
		}
		current = current.next
	}

	entry := &hashEntry{key: key, value: value, next: h.buckets[bucket]}
	h.buckets[bucket] = entry
	fmt.Printf("  Prepended to chain at bucket %d\n", bucket)
}

func (h *hashTable) get(key string) (int, bool) {
	bucket := h.hash(key)
	fmt.Printf("  Get \"%s\" -> bucket %d: ", key, bucket)

	current := h.buckets[bucket]
	for current != nil {
		if current.key == key {
			fmt.Printf("found (value=%d)\n", current.value)
			return current.value, true
		}
		fmt.Printf("skip \"%s\", ", current.key)
		current = current.next
	}
	fmt.Println("not found")
	return 0, false
}

func (h *hashTable) delete(key string) {
	bucket := h.hash(key)
	fmt.Printf("  Delete \"%s\" -> bucket %d\n", key, bucket)

	if h.buckets[bucket] == nil {
		fmt.Println("  Bucket empty, nothing to delete")
		return
	}
	if h.buckets[bucket].key == key {
		h.buckets[bucket] = h.buckets[bucket].next
		fmt.Printf("  Removed head of chain at bucket %d\n", bucket)
		return
	}
	current := h.buckets[bucket]
	for current.next != nil {
		if current.next.key == key {
			fmt.Printf("  Found \"%s\", unlinking\n", key)
			current.next = current.next.next
			return
		}
		current = current.next
	}
	fmt.Printf("  Key \"%s\" not found\n", key)
}

func DemoHashTable() {
	fmt.Println("Hash Table (Separate Chaining)")
	h := newHashTable(7)

	fmt.Println("\nInserting key-value pairs:")
	h.insert("name", 1)
	h.insert("age", 2)
	h.insert("city", 3)
	h.insert("mane", 4)

	fmt.Println("\nLooking up keys (\"mane\" is an anagram of \"name\" - same bucket):")
	h.get("name")
	h.get("mane")
	h.get("email")

	fmt.Println("\nDeleting a key:")
	h.delete("age")
	h.get("age")

	fmt.Println("\033[32mBest for: caches, lookup tables, deduplication, frequency counting\033[0m")
	fmt.Println("\033[32mGo's built-in map is a hash table - this shows what happens inside it\033[0m")
}
