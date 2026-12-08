// Phase 4: Generic Type Aliases (Go 1.24+)
// Aliases forward type parameters without creating a distinct new type.

package phase4

import "fmt"

// ---------------------------------------------------------------------------
// Generic type alias: type Name[T ...] = underlying
// ---------------------------------------------------------------------------

// Set is an alias for a built-in generic composite type.
// It is identical to map[T]struct{} — same type identity, no conversion needed.
type Set[T comparable] = map[T]struct{}

// Cache is an existing generic struct.
// It is useful for refactoring across packages.
type Cache[K comparable, V any] struct {
	Items map[K]V
}
type Store[K comparable, V any] = Cache[K, V]

// StringMap fixes the key type to string, leaving only the value type parameterized.
type StringMap[V any] = map[string]V

// OrderedSet narrows the constraint to only ordered types.
type OrderedSet[T ~int | ~string] = Set[T]

// ---------------------------------------------------------------------------
// Demo
// ---------------------------------------------------------------------------

func Run() {
	fmt.Print("\n\033[1;36m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 4: Generic Type Aliases (Go 1.24+)                             │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")

	fmt.Println("\n--- Set[T comparable] = map[T]struct{} ---")
	ints := Set[int]{1: {}, 2: {}, 3: {}}
	fmt.Println("Has 2:", ints[2])
	fmt.Println("Has 5:", ints[5])

	// Because it's an alias, we can pass it directly to a func expecting map[int]struct{}.
	printSet(ints)

	fmt.Println("\n--- Store[K, V] = Cache[K, V] ---")
	store := Store[string, int]{Items: map[string]int{"a": 1}}
	store.Items["b"] = 2
	fmt.Println("store.Items:", store.Items)

	fmt.Println("\n--- StringMap[V any] = map[string]V ---")
	sm := StringMap[int]{"x": 42, "y": 7}
	fmt.Println("sm[\"x\"]:", sm["x"])

	fmt.Println("\n--- OrderedSet[T ~int | ~string] ---")
	os := OrderedSet[int]{1: {}, 2: {}}
	fmt.Println("os Has 1:", os[1])

	// Custom defined type whose underlying type is int — allowed via ~.
	type MyInt int
	os2 := OrderedSet[MyInt]{MyInt(5): {}}
	fmt.Println("os2 Has MyInt(5):", os2[MyInt(5)])

	fmt.Println("\n--- Alias vs. Definition (type identity) ---")
	// An alias IS the underlying type:
	var m = ints // OK: same identity, no conversion
	_ = m

	fmt.Println("(See comments in source for rules: must be instantiated on use,")
	fmt.Println("constraint compatibility, no new methods on aliases.)")
}

// ---------------------------------------------------------------------------
// Exercises (Phase 4)
// ---------------------------------------------------------------------------

// IntMap fixes the key type to int, leaving only the value type parameterized.
// It is identical to map[int]V — same type identity, no conversion needed.
type IntMap[V any] = map[int]V

// Exercises runs hands-on practice for Phase 4 concepts.
func Exercises() {
	fmt.Print("\n\033[1;33m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 4 Exercises                                                    │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")

	fmt.Println("\n--- IntMap[V any] = map[int]V ---")
	im := IntMap[string]{1: "one", 2: "two"}
	fmt.Println("im[1]:", im[1])

	// Because IntMap is an alias, it can be assigned directly to map[int]string
	// with no conversion — they are the same type.
	var m = im
	fmt.Println("Direct assignment to map[int]string OK:", m[1])
}

func printSet[K comparable](s map[K]struct{}) {
	fmt.Println("printSet keys:", len(s))
}
