// Phase 1: Core Mechanics & Syntax
// Type parameters, instantiation, type inference, any vs comparable.

package phase1

import "fmt"

// ---------------------------------------------------------------------------
// Generic functions
// ---------------------------------------------------------------------------

// PrintAny works with any type at all.
func PrintAny[T any](v T) {
	fmt.Println(v)
}

// Add accepts ints or floats via a union constraint.
// T must be exactly int or float64 (mixing them is a compile error).
func Add[T int | float64](a, b T) T {
	return a + b
}

// ---------------------------------------------------------------------------
// Generic structs
// ---------------------------------------------------------------------------

// Box holds a value of any caller-defined type, safely, without casting.
type Box[T any] struct {
	Value T
}

// Pair is a generic key/value container.
type Pair[K, V any] struct {
	Key   K
	Value V
}

// ---------------------------------------------------------------------------
// Demo
// ---------------------------------------------------------------------------

func Run() {
	fmt.Print("\n\033[1;36m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 1: Core Mechanics                                              │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")

	fmt.Println("\n--- Generic functions ---")
	// Type T is inferred from the argument.
	PrintAny(42)
	PrintAny("hello")
	PrintAny(3.14)

	// Union constraint: int or float64.
	fmt.Println("Add(10, 20) =", Add(10, 20))         // T inferred as int
	fmt.Println("Add(1.5, 2.5) =", Add(1.5, 2.5))   // T inferred as float64
	// fmt.Println(Add(10, 2.5))                    // compile error: mixed types

	// Explicit type arguments can be used when inference can't figure it out,
	// though here they're unnecessary since Go infers T=int from the arguments.
	fmt.Println("Add(100, 200) =", Add(100, 200))

	fmt.Println("\n--- Generic structs ---")
	intBox := Box[int]{Value: 42}
	strBox := Box[string]{Value: "generics"}
	fmt.Printf("Box[int]:    %d\n", intBox.Value)
	fmt.Printf("Box[string]: %s\n", strBox.Value)

	p := Pair[string, int]{Key: "pi", Value: 3}
	fmt.Printf("Pair: %s=%d\n", p.Key, p.Value)

	fmt.Println("\n--- Type inference ---")
	// Inferred from regular arguments:
	result := Add(5, 7)
	fmt.Println("Add(5, 7) inferred T=int ->", result)

	// When a type parameter appears ONLY in the return value,
	// Go cannot infer it — you must supply it explicitly:
	//   func Create[T any]() T { var zero T; return zero }
	//   _ = Create[int]() // explicit required; Create() alone won't compile
	fmt.Println("(See comment above: return-only type params need explicit args.)")
}

// ---------------------------------------------------------------------------
// Exercises (Phase 1)
// ---------------------------------------------------------------------------

// Swap exchanges the values stored at two pointers of any type.
func Swap[T any](a, b *T) {
	*a, *b = *b, *a
}

// First returns the first element of a slice, or the zero value of T and
// false if the slice is empty. Demonstrates the idiomatic zero-value pattern
// (var zero T) for unconstrained type parameters.
func First[T any](items []T) (T, bool) {
	if len(items) == 0 {
		var zero T
		return zero, false
	}
	return items[0], true
}

// NewPair constructs a Pair[K, V], showing that type arguments are inferred
// from the function's regular arguments at the call site.
func NewPair[K, V any](key K, value V) Pair[K, V] {
	return Pair[K, V]{Key: key, Value: value}
}

// Exercises runs hands-on practice for Phase 1 concepts.
func Exercises() {
	fmt.Print("\n\033[1;33m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 1 Exercises                                                    │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")

	fmt.Println("\n--- Swap ---")
	x, y := 10, 20
	Swap(&x, &y)
	fmt.Printf("After swap: x=%d, y=%d\n", x, y)

	fmt.Println("\n--- First ---")
	nums := []int{1, 2, 3}
	v, ok := First(nums)
	fmt.Println("First of [1 2 3]:", v, ok)
	empty := []string{}
	v2, ok2 := First(empty)
	fmt.Printf("First of []: %q, ok=%v (zero value)\n", v2, ok2)

	fmt.Println("\n--- NewPair ---")
	p := NewPair("answer", 42)
	fmt.Printf("Pair: %s=%d\n", p.Key, p.Value)
}
