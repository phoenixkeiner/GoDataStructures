// main.go demonstrates Go's concurrency primitives: goroutines, channels,
// WaitGroups and a worker pool pattern using real HTTP requests.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

/*
Go's concurrency model is built on goroutines and channels. A goroutine is a
lightweight thread managed by the Go runtime. You can run thousands of them
simultaneously because they start with a tiny stack (a few kilobytes) that
grows as needed. Starting a goroutine is as simple as writing "go" before a
function call.

A channel is a typed pipe that goroutines use to communicate. Sending a value
into a channel blocks until something receives it and receiving blocks until
something sends. This synchronization by communication replaces the need for
most explicit locking. The rule of thumb in Go is: do not communicate by
sharing memory, share memory by communicating.

sync.WaitGroup solves the problem of waiting for a group of goroutines to
finish. Add(n) registers n goroutines to wait for. Each goroutine calls
Done() when it finishes. Wait() blocks until the count reaches zero. This is
the standard pattern for fan-out work where you launch multiple goroutines
and want to know when all of them have completed.

A worker pool limits how many goroutines run at the same time. Instead of
launching one goroutine per task (which can overwhelm the system if there are
thousands of tasks), you launch a fixed number of workers that each pull
tasks off a shared channel. This is the Go equivalent of a thread pool.

This example fetches multiple Pokemon concurrently using three approaches:
sequentially (for comparison), with raw goroutines and a WaitGroup and
with a worker pool. Watch the timing differences in the output.
*/

type result struct {
	name string
	id   int
	err  error
}

var httpClient = &http.Client{Timeout: 10 * time.Second}

func fetchID(name string) (int, error) {
	resp, err := httpClient.Get("https://pokeapi.co/api/v2/pokemon/" + name)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var data struct {
		ID int `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, err
	}
	return data.ID, nil
}

func demoSequential(names []string) {
	fmt.Println("\nSequential (one at a time)")
	start := time.Now()

	for _, name := range names {
		fmt.Printf("  Fetching %s...\n", name)
		id, err := fetchID(name)
		if err != nil {
			fmt.Printf("  error: %v\n", err)
			continue
		}
		fmt.Printf("  %s -> ID #%d\n", name, id)
	}

	fmt.Printf("  Time: %s\n", time.Since(start).Round(time.Millisecond))
}

func demoGoroutines(names []string) {
	fmt.Println("\nGoroutines + WaitGroup (all at once)")
	start := time.Now()

	results := make(chan result, len(names))
	var wg sync.WaitGroup

	for _, name := range names {
		wg.Add(1)
		go func(n string) {
			defer wg.Done()
			fmt.Printf("  Goroutine started for %s\n", n)
			id, err := fetchID(n)
			results <- result{name: n, id: id, err: err}
		}(name)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		if r.err != nil {
			fmt.Printf("  %s -> error: %v\n", r.name, r.err)
		} else {
			fmt.Printf("  %s -> ID #%d\n", r.name, r.id)
		}
	}

	fmt.Printf("  Time: %s\n", time.Since(start).Round(time.Millisecond))
}

func demoWorkerPool(names []string, workers int) {
	fmt.Printf("\nWorker Pool (%d workers for %d tasks)\n", workers, len(names))
	start := time.Now()

	jobs := make(chan string, len(names))
	results := make(chan result, len(names))

	for i := 0; i < workers; i++ {
		go func(workerID int) {
			for name := range jobs {
				fmt.Printf("  Worker %d fetching %s\n", workerID, name)
				id, err := fetchID(name)
				results <- result{name: name, id: id, err: err}
			}
		}(i + 1)
	}

	for _, name := range names {
		jobs <- name
	}
	close(jobs)

	for range names {
		r := <-results
		if r.err != nil {
			fmt.Printf("  %s -> error: %v\n", r.name, r.err)
		} else {
			fmt.Printf("  %s -> ID #%d\n", r.name, r.id)
		}
	}

	fmt.Printf("  Time: %s\n", time.Since(start).Round(time.Millisecond))
}

func main() {
	fmt.Println("Concurrency")

	names := []string{"pikachu", "bulbasaur", "charmander", "squirtle", "mewtwo"}

	demoSequential(names)
	demoGoroutines(names)
	demoWorkerPool(names, 3)

	fmt.Println("\033[32mBest for: parallel API calls, batch processing, pipelines, any I/O-bound work\033[0m")
	fmt.Println("\033[32mRule: goroutines for parallelism, channels for communication, WaitGroup for coordination\033[0m")
}
