// dfs.go implements depth-first search using the graph from graph.go.
// The recursion uses the call stack the way linear/stack.go uses an explicit stack.
package main

import "fmt"

/*
Depth-first search explores as far as possible along each branch before
backtracking. Starting from a source vertex, it visits the vertex, marks it
as visited and immediately recurses into the first unvisited neighbor. It
keeps going deeper until it reaches a vertex with no unvisited neighbors, then
backtracks to the most recent vertex that still has unvisited neighbors and
continues from there.

DFS uses the call stack implicitly. Each recursive call is a step deeper into
the graph. When a call returns, you backtrack one level. You can also implement
DFS with an explicit stack, which mirrors the structure of BFS with a queue.

DFS is the foundation for several important algorithms. Topological sorting,
which determines an order for a set of tasks where some tasks depend on others,
relies on DFS post-order traversal. Cycle detection in directed graphs works by
tracking which vertices are in the current recursion stack: if you reach a
vertex already in the stack, you have found a cycle. Finding connected
components, generating mazes and solving puzzles all use DFS.

DFS generally uses less memory than BFS because the call stack only grows as
deep as the current path, not as wide as the entire frontier. For very deep
graphs DFS can overflow the call stack, while BFS would handle them fine but
use more memory. Choosing between them depends on the structure of your graph
and what you are looking for.
*/

func dfs(g *graph, vertex int, visited map[int]bool, depth int) {
	visited[vertex] = true
	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  "
	}
	fmt.Printf("%sVisit %d (depth %d)\n", indent, vertex, depth)

	for _, e := range g.adjacency[vertex] {
		if !visited[e.to] {
			fmt.Printf("%s  Go deeper: %d -> %d\n", indent, vertex, e.to)
			dfs(g, e.to, visited, depth+1)
			fmt.Printf("%s  Backtrack to %d\n", indent, vertex)
		} else {
			fmt.Printf("%s  Skip %d (already visited)\n", indent, e.to)
		}
	}
}

func DemoDFS() {
	fmt.Println("Depth-First Search")

	g := newGraph(false)
	for _, v := range []int{1, 2, 3, 4, 5, 6} {
		g.addVertex(v)
	}
	g.addEdge(1, 2, 1)
	g.addEdge(1, 3, 1)
	g.addEdge(2, 4, 1)
	g.addEdge(2, 5, 1)
	g.addEdge(3, 6, 1)

	fmt.Println("\nGraph adjacency list:")
	g.printGraph()

	fmt.Println("\nDFS from vertex 1 (depth shown by indent):")
	visited := make(map[int]bool)
	dfs(g, 1, visited, 0)

	fmt.Println("\033[32mBest for: cycle detection, topological sort, maze generation\033[0m")
	fmt.Println("\033[32mUses less memory than BFS but may not find the shortest path\033[0m")
}
