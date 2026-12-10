// Phase 8: Generic Methods (Go 1.27)
// A method can now declare its own type parameter, independent of the receiver.
// Previously (Go 1.18-1.26) type parameters could only live on functions or
// types, not on methods, so chaining transforms required standalone functions.
//
// This phase mirrors the "Generic methods" example from the
// "What's New in Go 1.27" post (levelupgo.dev/blog/whats-new-in-go-1-27).

package phase8

import (
	"cmp"
	"fmt"
)

// Metric is a sensor reading, matching the blog post's example.
type Metric struct {
	Sensor  string
	Celsius int
}

// List is a generic slice type.
type List[T any] []T

// Map is a package-level helper: the pre-1.27 way to transform a slice when the
// element type changes. Type parameters live on the function itself.
func Map[T, U any](l List[T], f func(T) U) List[U] {
	out := make(List[U], len(l))
	for i, v := range l {
		out[i] = f(v)
	}
	return out
}

// Map is a method that introduces its own type parameter U, new in Go 1.27.
// U is inferred from f's return type; T is pinned by the receiver List[T].
// This lets transforms chain with method calls instead of nested functions.
func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := make(List[U], len(l))
	for i, v := range l {
		out[i] = f(v)
	}
	return out
}

// Interface methods cannot declare type parameters, and a generic method cannot
// implement an interface method. This does not compile:
//
//	type Transformer interface {
//		// Compile error: interface methods can't declare type parameters.
//		Map[U any](f func(Metric) U) any
//	}

// Ascending and descending compare two ordered values. Their type parameter T
// is inferred from the target function type thanks to generalized function
// type inference (also a Go 1.27 improvement).
func ascending[T cmp.Ordered](a, b T) int  { return cmp.Compare(a, b) }
func descending[T cmp.Ordered](a, b T) int { return cmp.Compare(b, a) }

func Run() {
	fmt.Print("\n\033[1;36m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 8: Generic Methods (Go 1.27)                                   │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")

	metrics := List[Metric]{
		{Sensor: "cpu0", Celsius: 61},
		{Sensor: "cpu1", Celsius: 58},
	}

	fmt.Println("\n--- Package-level Map (pre-1.27 style): nested calls ---")
	temps := Map(metrics, func(m Metric) int { return m.Celsius })            // [61 58]
	labels := Map(temps, func(c int) string { return fmt.Sprintf("%dC", c) }) // [61C 58C]
	fmt.Println("labels:", labels)                                            // [61C 58C]

	fmt.Println("\n--- Method Map (Go 1.27+): chaining ---")
	chained := metrics.
		Map(func(m Metric) int { return m.Celsius }).            // [61 58]
		Map(func(c int) string { return fmt.Sprintf("%dC", c) }) // [61C 58C]
	fmt.Println("labels:", chained) // [61C 58C]

	fmt.Println("\n--- Generalized function type inference ---")
	// Go 1.26: explicit type arguments required in this context.
	// orders := []func(int, int) int{ascending[int], descending[int]}
	// Go 1.27: T is inferred from the target func type.
	orders := []func(int, int) int{ascending, descending}
	fmt.Println("ascending(3, 5):", orders[0](3, 5))  // -1
	fmt.Println("descending(3, 5):", orders[1](3, 5)) // 1

	// Naming benefit: one Map per type instead of MapSlice/MapBox/MapList.
	fmt.Println("\n--- Same Map name works for any List[T] ---")
	numbers := List[int]{1, 2, 3}
	doubled := numbers.Map(func(n int) int { return n * 2 })
	fmt.Println("List[int].Map(*2):", doubled) // [2 4 6]

	words := List[string]{"go", "generics"}
	lengths := words.Map(func(s string) int { return len(s) })
	fmt.Println("List[string].Map(len):", lengths) // [2 9]
}
