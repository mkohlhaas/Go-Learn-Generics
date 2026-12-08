// Phase 7: Generic Concurrency Helpers
// Merge (fan-in) and FanOut (round-robin distribution) for channels of any type.

package phase7_concurrency

import (
	"fmt"
	"sync"
)

// ---------------------------------------------------------------------------
// Merge: fan-in multiple channels of type T into one
// ---------------------------------------------------------------------------

// Merge reads from all input channels and forwards every value to the returned
// channel. The output channel is closed once all inputs are exhausted.
func Merge[T any](channels ...chan T) chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	wg.Add(len(channels))

	for _, c := range channels {
		go func(c chan T) {
			defer wg.Done()
			for v := range c {
				out <- v
			}
		}(c)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

// ---------------------------------------------------------------------------
// FanOut: distribute values from one input channel across N workers
// ---------------------------------------------------------------------------

// Worker represents a single concurrent worker with its own input channel.
type Worker[T any] struct {
	ID    int
	Input chan T
	Done  chan struct{}
}

// FanOut spawns workerCount workers. Values from input are distributed
// round-robin to each worker's Input channel. process(id, v) is called for
// every value. Returns the workers so the caller can wait on their Done channels.
func FanOut[T any](input chan T, workerCount int, process func(int, T)) []*Worker[T] {
	workers := make([]*Worker[T], workerCount)

	for i := 0; i < workerCount; i++ {
		w := &Worker[T]{
			ID:    i,
			Input: make(chan T),
			Done:  make(chan struct{}),
		}
		workers[i] = w

		go func(w *Worker[T]) {
			defer close(w.Done)
			for v := range w.Input {
				process(w.ID, v)
			}
		}(w)
	}

	// Distributor goroutine: round-robin values to workers, then close all inputs.
	go func() {
		idx := 0
		for v := range input {
			workers[idx].Input <- v
			idx = (idx + 1) % workerCount
		}
		for _, w := range workers {
			close(w.Input)
		}
	}()

	return workers
}

// WaitForAll blocks until every worker's Done channel is closed.
func WaitForAll[T any](workers []*Worker[T]) {
	for _, w := range workers {
		<-w.Done
	}
}

// ---------------------------------------------------------------------------
// Demo
// ---------------------------------------------------------------------------

func Run() {
	fmt.Print("\n\033[1;36m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 7: Generic Concurrency Helpers                                 │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")

	fmt.Println("\n--- Merge (fan-in) ---")
	ch1 := make(chan int, 3)
	ch2 := make(chan int, 3)
	ch1 <- 1
	ch1 <- 3
	ch1 <- 5
	close(ch1)
	ch2 <- 2
	ch2 <- 4
	ch2 <- 6
	close(ch2)

	merged := Merge(ch1, ch2)
	for v := range merged {
		fmt.Println("merged:", v)
	}

	fmt.Println("\n--- FanOut (round-robin distribution) ---")
	input := make(chan int, 10)
	for i := 1; i <= 10; i++ {
		input <- i
	}
	close(input)

	workers := FanOut(input, 3, func(id int, v int) {
		fmt.Printf("worker %d processed %d\n", id, v)
	})
	WaitForAll(workers)
	fmt.Println("All workers done.")
}

// ---------------------------------------------------------------------------
// Exercises (Phase 7)
// ---------------------------------------------------------------------------

// Exercises runs hands-on practice for Phase 7 concepts.
func Exercises() {
	fmt.Print("\n\033[1;33m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 7 Exercises                                                    │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")

	fmt.Println("\n--- Merge with three channels ---")
	chA := make(chan int, 2)
	chB := make(chan int, 2)
	chC := make(chan int, 2)
	chA <- 10
	chB <- 20
	chC <- 30
	close(chA)
	close(chB)
	close(chC)

	count := 0
	for range Merge(chA, chB, chC) {
		count++
	}
	fmt.Println("Merged", count, "values")

	fmt.Println("\n--- FanOut with string processing ---")
	input := make(chan string, 1)
	workers := FanOut(input, 2, func(id int, v string) {
		fmt.Printf("worker %d handled %q\n", id, v)
	})
	for _, s := range []string{"a", "b", "c", "d", "e"} {
		input <- s
	}
	close(input)
	WaitForAll(workers)
	fmt.Println("All workers done.")
}
