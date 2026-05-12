// bfs.go implements breadth-first search using the graph from graph.go
// and the queue concept from linear/queue.go.
package main

import "fmt"

/*
Breadth-first search explores a graph level by level, visiting all neighbors
of the current node before moving deeper. It starts at a source vertex, marks
it as visited and adds it to a queue. Then it repeatedly dequeues a vertex,
visits each of its unvisited neighbors, marks them visited and enqueues them.
Because nodes are enqueued in the order they are discovered and dequeued in
the same order, BFS always explores the closest nodes first.

This level-by-level property gives BFS a superpower: it finds the shortest
path in an unweighted graph. The first time BFS reaches any vertex, it has
found the minimum number of edges needed to get there from the source. No
other path can be shorter because BFS would have found it first. This is why
BFS is used for finding the shortest route in an unweighted map, finding
connections of a given degree in a social network and crawling web pages
starting from a given URL.

BFS uses more memory than DFS in practice because at any moment the queue can
hold all vertices at the current frontier. In a wide graph with many neighbors
per vertex, this can be a lot of vertices. If memory is tight and the graph
is deep but narrow, DFS in dfs.go may be more appropriate.
*/

func bfs(g *graph, start int) {
	visited := make(map[int]bool)
	queue := []int{start}
	visited[start] = true
	level := 0

	fmt.Printf("  Starting BFS from vertex %d\n", start)

	for len(queue) > 0 {
		levelSize := len(queue)
		fmt.Printf("  Level %d: ", level)
		for i := 0; i < levelSize; i++ {
			current := queue[0]
			queue = queue[1:]
			fmt.Printf("%d ", current)
			for _, e := range g.adjacency[current] {
				if !visited[e.to] {
					visited[e.to] = true
					queue = append(queue, e.to)
					fmt.Printf("(enqueue %d) ", e.to)
				}
			}
		}
		fmt.Println()
		level++
	}
}

func DemoBFS() {
	fmt.Println("Breadth-First Search")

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

	fmt.Println()
	bfs(g, 1)

	fmt.Println("\033[32mBest for: shortest path in unweighted graphs, social network degrees\033[0m")
	fmt.Println("\033[32mTrade-off: uses more memory than DFS because it holds an entire frontier\033[0m")
}
