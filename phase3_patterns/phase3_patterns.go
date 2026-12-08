// Phase 3: Standard Library & Idiomatic Patterns
// slices / maps packages, generic data structures, thread-safe cache.

package phase3_patterns

import (
	"fmt"
	"maps"
	"slices"
	"sync"
)

// ---------------------------------------------------------------------------
// Standard library generics
// ---------------------------------------------------------------------------

func RunStdlib() {
	fmt.Println("\n--- slices package ---")
	nums := []int{3, 1, 4, 1, 5}
	slices.Sort(nums)
	fmt.Println("Sorted:", nums)

	fmt.Println("Contains 4:", slices.Contains(nums, 4))

	dups := []int{1, 2, 2, 3, 3, 3}
	fmt.Println("Compacted:", slices.Compact(dups))

	fmt.Println("\n--- maps package ---")
	m := map[string]int{"a": 1, "b": 2}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	fmt.Println("Keys:", keys)

	clone := maps.Clone(m)
	clone["c"] = 3 // modifying clone does not affect original
	fmt.Println("Original unchanged:", m)
}

// ---------------------------------------------------------------------------
// Generic data structure: Set[T comparable]
// ---------------------------------------------------------------------------

type Set[T comparable] struct {
	items map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
	return &Set[T]{items: make(map[T]struct{})}
}

func (s *Set[T]) Add(v T) {
	s.items[v] = struct{}{}
}

func (s *Set[T]) Has(v T) bool {
	_, ok := s.items[v]
	return ok
}

func (s *Set[T]) Delete(v T) {
	delete(s.items, v)
}

func (s *Set[T]) Len() int {
	return len(s.items)
}

func (s *Set[T]) Values() []T {
	vals := make([]T, 0, len(s.items))
	for v := range s.items {
		vals = append(vals, v)
	}
	return vals
}

// ---------------------------------------------------------------------------
// Generic data structure: Stack[T any]
// ---------------------------------------------------------------------------

type Stack[T any] struct {
	items []T
}

func NewStack[T any]() *Stack[T] {
	return &Stack[T]{}
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return last, true
}

func (s *Stack[T]) Peek() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

// ---------------------------------------------------------------------------
// Generic data structure: Cache[K comparable, V any] (thread-safe)
// ---------------------------------------------------------------------------

type Cache[K comparable, V any] struct {
	mu    sync.RWMutex
	items map[K]V
}

func NewCache[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{items: make(map[K]V)}
}

func (c *Cache[K, V]) Get(k K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.items[k]
	return v, ok
}

func (c *Cache[K, V]) Set(k K, v V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[k] = v
}

// ---------------------------------------------------------------------------
// Demo
// ---------------------------------------------------------------------------

func Run() {
	fmt.Print("\n\033[1;36m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 3: Patterns & Stdlib                                           │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")
	RunStdlib()

	fmt.Println("\n--- Generic Set[T comparable] ---")
	strSet := NewSet[string]()
	strSet.Add("apple")
	strSet.Add("banana")
	strSet.Add("apple") // duplicate, no effect
	fmt.Println("Has apple:", strSet.Has("apple"))
	fmt.Println("Has cherry:", strSet.Has("cherry"))
	fmt.Println("Len:", strSet.Len())
	fmt.Println("Values:", strSet.Values())

	fmt.Println("\n--- Generic Stack[T any] ---")
	stack := NewStack[int]()
	stack.Push(1)
	stack.Push(2)
	stack.Push(3)
	for {
		v, ok := stack.Pop()
		if !ok {
			break
		}
		fmt.Println("Popped:", v)
	}

	fmt.Println("\n--- Generic Cache[K comparable, V any] ---")
	cache := NewCache[string, int]()
	cache.Set("count", 42)
	cache.Set("page", 7)
	v, ok := cache.Get("count")
	fmt.Println("count:", v, ok)
	v, ok = cache.Get("missing")
	fmt.Println("missing (zero value):", v, ok)
}

// ---------------------------------------------------------------------------
// Exercises (Phase 3)
// ---------------------------------------------------------------------------

// Unique removes duplicate values from a slice while preserving first-occurrence order.
func Unique[T comparable](items []T) []T {
	seen := make(map[T]struct{}, len(items))
	result := make([]T, 0, len(items))
	for _, v := range items {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}
	return result
}

// Reverse returns a new slice with elements in reverse order, built with a Stack.
func Reverse[T any](items []T) []T {
	stack := NewStack[T]()
	for _, v := range items {
		stack.Push(v)
	}
	out := make([]T, 0, len(items))
	for {
		v, ok := stack.Pop()
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}

// Exercises runs hands-on practice for Phase 3 concepts.
func Exercises() {
	fmt.Print("\n\033[1;33m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 3 Exercises                                                    │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")

	fmt.Println("\n--- Unique (dedupe using a map-backed Set) ---")
	dup := []int{1, 2, 2, 3, 1, 4, 3}
	fmt.Println("Unique:", Unique(dup))

	fmt.Println("\n--- Reverse (built using Stack) ---")
	nums := []int{1, 2, 3, 4, 5}
	fmt.Println("Reverse:", Reverse(nums))
}
