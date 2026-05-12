# GoDataStructures
## Setup

**1. Clone the repository**

```bash
git clone https://github.com/phoenixkeiner/GoDataStructures.git
cd GoDataStructures
```

**2. Verify Go is installed**

```bash
go version
```

You need Go 1.21 or later. Download it from https://go.dev/dl if needed.

**3. Initialize the Go module**

```bash
go mod init github.com/phoenixkeiner/GoDataStructures
```

**4. Run any category**

```bash
go run ./linear
go run ./trees
go run ./graphs
go run ./hashing
go run ./sorting
go run ./searching
```

Each command compiles all files in that folder and runs the demo. You will see narrated output walking you through each algorithm step by step.

---

## Index

### Linear Data Structures: `go run ./linear`

| File | Topic | When to use |
|------|-------|-------------|
| `linear/array.go` | Slices as dynamic arrays: append, index access, insert, delete, iteration | Fast random access by index, ordered data |
| `linear/linked_list.go` | Singly linked list: insert head/tail, delete by value, traverse | Frequent head insertions, building stacks and queues |
| `linear/doubly_linked_list.go` | Doubly linked list: forward/backward traversal, O(1) tail insert and delete | LRU caches, browser history, undo/redo systems |
| `linear/stack.go` | Stack (LIFO): push, pop, peek | Undo systems, call stack simulation, expression parsing, DFS |
| `linear/queue.go` | Queue (FIFO): enqueue, dequeue, peek | Job queues, request buffers, BFS, print spoolers |

### Trees: `go run ./trees`

| File | Topic | When to use |
|------|-------|-------------|
| `trees/binary_tree.go` | Binary tree: level-order insert, in-order, pre-order, post-order, level-order traversal | Hierarchical data, DOM trees, file systems |
| `trees/bst.go` | Binary search tree: insert, search, delete with all three cases | Sorted dynamic data, range queries |
| `trees/avl.go` | AVL tree: self-balancing BST, four rotation types, balance factor | When BST worst case is unacceptable, ordered maps with frequent updates |
| `trees/heap.go` | Min-heap: insert with bubble-up, extract-min with bubble-down | Priority queues, task scheduling, Dijkstra's algorithm |
| `trees/trie.go` | Trie (prefix tree): insert, exact search, prefix query | Autocomplete, spell check, IP routing tables |
| `trees/btree.go` | B-tree: multi-key nodes, split on insert, level-by-level output | Database indexes, file systems, disk-based storage |

### Graphs: `go run ./graphs`

| File | Topic | When to use |
|------|-------|-------------|
| `graphs/graph.go` | Adjacency list graph: add vertex/edge, directed and undirected, weighted edges | Any network, map, or dependency relationship |
| `graphs/bfs.go` | Breadth-first search: level-by-level traversal with frontier | Shortest path in unweighted graphs, social network degrees of separation |
| `graphs/dfs.go` | Depth-first search: recursive traversal with backtracking | Cycle detection, topological sort, maze generation |
| `graphs/dijkstra.go` | Dijkstra shortest path: edge relaxation with min-heap priority queue | GPS routing, network routing, weighted shortest path |

### Hashing: `go run ./hashing`

| File | Topic | When to use |
|------|-------|-------------|
| `hashing/hash_table.go` | Hash table with separate chaining: hash function, collision handling, insert, get, delete | Caches, lookup tables, deduplication, frequency counting |

### Sorting: `go run ./sorting`

| File | Topic | When to use |
|------|-------|-------------|
| `sorting/bubble_sort.go` | Bubble sort O(n^2): adjacent swaps, early exit optimization | Learning sorting concepts, nearly-sorted small lists |
| `sorting/merge_sort.go` | Merge sort O(n log n): divide and conquer, stable sort | Stable sorting, linked lists, external sorting of large files |
| `sorting/quick_sort.go` | Quicksort O(n log n) avg: in-place pivot partitioning | General-purpose in-memory sorting, cache-friendly performance |

### Searching: `go run ./searching`

| File | Topic | When to use |
|------|-------|-------------|
| `searching/linear_search.go` | Linear search O(n): sequential scan, no preconditions | Small or unsorted collections, infrequent lookups |
| `searching/binary_search.go` | Binary search O(log n): halving with safe midpoint calculation | Large sorted datasets, database-style lookups |

---

## Examples

Real-world Go patterns using the PokeAPI as the data source. No external dependencies.

### API Client: `go run ./examples/api`

Fetches Pokemon and move data from https://pokeapi.co. Shows how to make HTTP GET requests, decode JSON into typed structs, handle errors at API boundaries and use a client with a timeout.

### REST Server: `go run ./examples/rest-server`

Builds an in-memory HTTP server with GET and POST endpoints. Shows routing with `net/http`, JSON encoding/decoding and protecting shared state with `sync.RWMutex`. Test it with curl while it runs.

### Concurrency: `go run ./examples/concurrency`

Fetches multiple Pokemon three ways: sequentially, with goroutines and a WaitGroup and with a fixed worker pool. Shows the timing difference and explains when to use each pattern.

### CLI Tool: `go run ./examples/cli <command>`

A command line tool with subcommands. Try:

```bash
go run ./examples/cli get pikachu
go run ./examples/cli get 25
go run ./examples/cli list:-limit 10
go run ./examples/cli help
```