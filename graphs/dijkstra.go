// dijkstra.go implements Dijkstra's shortest-path algorithm using a min-heap
// priority queue, building on the heap concept from trees/heap.go.
package main

import (
	"container/heap"
	"fmt"
	"math"
)

/*
Dijkstra's algorithm finds the shortest path from a source vertex to every
other vertex in a weighted graph with non-negative edge weights. BFS finds
shortest paths in unweighted graphs by counting edges. Dijkstra generalizes
this to weighted graphs by always expanding the vertex with the smallest known
distance from the source.

The algorithm maintains a set of distances, initialized to infinity for every
vertex except the source, which is zero. It uses a priority queue (min-heap)
to always pick the unvisited vertex with the smallest current distance. For
that vertex, it checks each neighbor: if going through the current vertex
produces a shorter path than the neighbor's current best distance, it updates
the neighbor's distance and adds it to the priority queue. This is called
relaxing an edge.

The key insight is that once a vertex is extracted from the priority queue,
its distance is final. Because all edge weights are non-negative, no future
path can be shorter than the one already found. This greedy argument is why
Dijkstra does not work with negative edge weights: a later negative edge could
create a shorter path after a vertex has already been finalized.

With a binary heap the algorithm runs in O((V + E) log V) time, which is
practical for large road networks and network routing. GPS navigation, network
routers finding best paths and airline routing systems all use variations of
Dijkstra's algorithm.
*/

type pqItem struct {
	vertex   int
	distance int
	index    int
}

type priorityQueue []*pqItem

func (pq priorityQueue) Len() int           { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool { return pq[i].distance < pq[j].distance }
func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}
func (pq *priorityQueue) Push(x interface{}) {
	item := x.(*pqItem)
	item.index = len(*pq)
	*pq = append(*pq, item)
}
func (pq *priorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func dijkstra(g *graph, source int) map[int]int {
	dist := make(map[int]int)
	for v := range g.adjacency {
		dist[v] = math.MaxInt64
	}
	dist[source] = 0

	pq := &priorityQueue{}
	heap.Push(pq, &pqItem{vertex: source, distance: 0})
	fmt.Printf("  Start at vertex %d, distance 0\n", source)

	for pq.Len() > 0 {
		item := heap.Pop(pq).(*pqItem)
		current := item.vertex
		currentDist := item.distance

		if currentDist > dist[current] {
			fmt.Printf("  Skip vertex %d (stale entry in queue)\n", current)
			continue
		}

		fmt.Printf("  Process vertex %d (distance %d)\n", current, currentDist)

		for _, e := range g.adjacency[current] {
			newDist := dist[current] + e.weight
			fmt.Printf("    Relax edge %d -> %d: dist[%d]=%d, via %d costs %d",
				current, e.to, e.to, dist[e.to], current, newDist)
			if newDist < dist[e.to] {
				dist[e.to] = newDist
				heap.Push(pq, &pqItem{vertex: e.to, distance: newDist})
				fmt.Printf(" -> updated to %d\n", newDist)
			} else {
				fmt.Println(" -> no improvement")
			}
		}
	}
	return dist
}

func DemoDijkstra() {
	fmt.Println("Dijkstra's Shortest Path")

	g := newGraph(true)
	for _, v := range []int{1, 2, 3, 4, 5} {
		g.addVertex(v)
	}
	g.addEdge(1, 2, 4)
	g.addEdge(1, 3, 1)
	g.addEdge(3, 2, 2)
	g.addEdge(2, 4, 1)
	g.addEdge(3, 4, 5)
	g.addEdge(4, 5, 3)

	fmt.Println("\nGraph:")
	g.printGraph()

	fmt.Println("\nRunning Dijkstra from vertex 1:")
	dist := dijkstra(g, 1)

	fmt.Println("\nShortest distances from vertex 1:")
	for v := 1; v <= 5; v++ {
		fmt.Printf("  To vertex %d: %d\n", v, dist[v])
	}

	fmt.Println("\033[32mBest for: GPS routing, network routing, any weighted shortest path\033[0m")
	fmt.Println("\033[32mLimitation: does not work with negative edge weights (use Bellman-Ford)\033[0m")
}
