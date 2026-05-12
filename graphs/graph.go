// graph.go defines the adjacency list graph used by bfs.go, dfs.go and dijkstra.go.
package main

import (
	"fmt"
	"sort"
)

/*
A graph is a collection of nodes, called vertices, connected by edges. Unlike
trees, graphs can have cycles and multiple paths between any two vertices.
Social networks, road maps, the internet and dependency graphs are all graphs.
Every tree is a graph, but not every graph is a tree.

The two most common ways to represent a graph in memory are the adjacency
matrix and the adjacency list. An adjacency matrix is a two-dimensional array
where matrix[i][j] is 1 if there is an edge from vertex i to vertex j. It
answers the question "is there an edge between u and v?" in O(1) but uses
O(V squared) memory. For a graph with a thousand vertices and only a few edges
per vertex, almost all of that matrix is zeros.

An adjacency list stores, for each vertex, only the list of vertices it is
connected to. Memory use is O(V + E) where E is the number of edges. For
sparse graphs, which most real graphs are, this is far more efficient. Checking
whether an edge exists requires scanning the neighbor list, which is O(degree),
but iteration over all neighbors is O(degree) rather than O(V). This file uses
an adjacency list with support for weighted edges for use in dijkstra.go.
*/

type edge struct {
	to     int
	weight int
}

type graph struct {
	adjacency map[int][]edge
	directed  bool
}

func newGraph(directed bool) *graph {
	return &graph{
		adjacency: make(map[int][]edge),
		directed:  directed,
	}
}

func (g *graph) addVertex(v int) {
	if _, exists := g.adjacency[v]; !exists {
		g.adjacency[v] = []edge{}
		fmt.Printf("  Added vertex %d\n", v)
	}
}

func (g *graph) addEdge(from, to, weight int) {
	g.adjacency[from] = append(g.adjacency[from], edge{to: to, weight: weight})
	fmt.Printf("  Edge %d -> %d (weight %d)\n", from, to, weight)
	if !g.directed {
		g.adjacency[to] = append(g.adjacency[to], edge{to: from, weight: weight})
	}
}

func (g *graph) printGraph() {
	vertices := make([]int, 0, len(g.adjacency))
	for v := range g.adjacency {
		vertices = append(vertices, v)
	}
	sort.Ints(vertices)
	for _, v := range vertices {
		fmt.Printf("  %d -> ", v)
		for i, e := range g.adjacency[v] {
			if i > 0 {
				fmt.Printf(", ")
			}
			fmt.Printf("%d(w%d)", e.to, e.weight)
		}
		fmt.Println()
	}
}

func DemoGraph() {
	fmt.Println("Graph (Adjacency List)")

	fmt.Println("\nBuilding undirected graph:")
	g := newGraph(false)
	for _, v := range []int{1, 2, 3, 4, 5} {
		g.addVertex(v)
	}
	g.addEdge(1, 2, 1)
	g.addEdge(1, 3, 1)
	g.addEdge(2, 4, 1)
	g.addEdge(3, 4, 1)
	g.addEdge(4, 5, 1)

	fmt.Println("\nAdjacency list:")
	g.printGraph()

	fmt.Println("\033[32mBest for: networks, maps, dependency resolution, social graphs\033[0m")
	fmt.Println("\033[32mTraversal strategies are in bfs.go and dfs.go\033[0m")
}
