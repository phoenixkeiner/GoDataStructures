// trie.go implements a prefix tree used for word lookup, autocomplete,
// and spell checking, where prefix queries are O(m) for word length m.
package main

import "fmt"

/*
A trie, pronounced "try", is a tree where each path from root to a marked
node spells out a string. Each node represents a single character and a
node's children represent all the characters that can legally follow it in the
stored words. The root represents the empty string. Tries are sometimes called
prefix trees because every prefix of every stored word has its own node.

The decisive advantage of a trie over a hash map for word storage is prefix
queries. To find all words starting with "app" in a hash map, you must scan
every key, which is O(n) where n is the number of words. In a trie you walk
three nodes deep to reach the "app" prefix node and everything below it is a
word starting with "app". This is how autocomplete works: your input so far
leads you to a node and you collect all words in the subtree below it.

Insert walks the trie character by character, creating new child nodes for
characters that do not exist yet and marks the final node as the end of a
word. Search does the same walk but returns false if any character is missing.
StartsWith is identical to Search except it returns true as long as all
characters are found, even if the final character is not marked as a word end.

The cost is memory: each node holds a map of up to 26 children for lowercase
English letters. A trie with many words sharing few prefixes will use more
memory than a hash map. But for autocomplete, spell checking and IP routing
tables, tries are the standard choice.
*/

type trieNode struct {
	children map[rune]*trieNode
	isEnd    bool
}

func newTrieNode() *trieNode {
	return &trieNode{children: make(map[rune]*trieNode)}
}

type trie struct {
	root *trieNode
}

func newTrie() *trie {
	return &trie{root: newTrieNode()}
}

func (t *trie) insert(word string) {
	fmt.Printf("  Insert \"%s\": ", word)
	current := t.root
	for _, ch := range word {
		if _, exists := current.children[ch]; !exists {
			fmt.Printf("create '%c' -> ", ch)
			current.children[ch] = newTrieNode()
		} else {
			fmt.Printf("reuse '%c' -> ", ch)
		}
		current = current.children[ch]
	}
	current.isEnd = true
	fmt.Println("mark end")
}

func (t *trie) search(word string) bool {
	fmt.Printf("  Search \"%s\": ", word)
	current := t.root
	for _, ch := range word {
		if _, exists := current.children[ch]; !exists {
			fmt.Printf("'%c' not found -> false\n", ch)
			return false
		}
		fmt.Printf("'%c' -> ", ch)
		current = current.children[ch]
	}
	if current.isEnd {
		fmt.Println("end marked -> true")
		return true
	}
	fmt.Println("end not marked (prefix only) -> false")
	return false
}

func (t *trie) startsWith(prefix string) bool {
	fmt.Printf("  StartsWith \"%s\": ", prefix)
	current := t.root
	for _, ch := range prefix {
		if _, exists := current.children[ch]; !exists {
			fmt.Printf("'%c' not found -> false\n", ch)
			return false
		}
		fmt.Printf("'%c' -> ", ch)
		current = current.children[ch]
	}
	fmt.Println("prefix found -> true")
	return true
}

func DemoTrie() {
	fmt.Println("Trie (Prefix Tree)")
	t := newTrie()

	fmt.Println("\nInserting words:")
	for _, word := range []string{"apple", "app", "application", "apply", "banana"} {
		t.insert(word)
	}

	fmt.Println("\nSearching exact words:")
	t.search("app")
	t.search("apple")
	t.search("ap")

	fmt.Println("\nPrefix queries (autocomplete use case):")
	t.startsWith("app")
	t.startsWith("ban")
	t.startsWith("xyz")

	fmt.Println("\033[32mBest for: autocomplete, spell check, IP routing tables\033[0m")
	fmt.Println("\033[32mTrade-off: more memory than a hash map, but prefix queries are O(m)\033[0m")
}
