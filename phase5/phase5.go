// Phase 5: Edge Cases, Limitations & Best Practices
// Zero values, pointer constraint gotcha, interface vs generic, what cannot be expressed.

package phase5

import "fmt"

// ---------------------------------------------------------------------------
// Zero values: the idiomatic way to return a default for unconstrained T
// ---------------------------------------------------------------------------

func GetOrDefault[K comparable, V any](m map[K]V, key K, def V) V {
	if v, ok := m[key]; ok {
		return v
	}
	// Two valid patterns:
	// 1. Return the caller-supplied default (this function's actual contract).
	// 2. Return the idiomatic zero value: var zero V; return zero
	return def
}

// FindIndex returns the index of the first occurrence of target in slice,
// or -1 and false if target is not present.
//
// Returning (int, bool) instead of a bare int with a -1 sentinel is the
// idiomatic Go style: it forces callers to acknowledge the not-found case
// and prevents bugs like slice[FindIndex(...)] panicking with index -1.
func FindIndex[T comparable](slice []T, target T) (int, bool) {
	for i, v := range slice {
		if v == target {
			return i, true
		}
	}
	return -1, false
}

// ---------------------------------------------------------------------------
// Interface vs Generic
// ---------------------------------------------------------------------------

// Reader is polymorphic: use when you only need to call methods.
type Reader interface {
	Read(p []byte) (int, error)
}

func ReadAll(r Reader, n int) []byte {
	buf := make([]byte, n)
	if _, err := r.Read(buf); err != nil {
		return nil
	}
	return buf
}

// MapSlice applies f to every element of ts, returning a new slice of results.
// It is type-safe: no type assertions or interface{} are needed.
func MapSlice[T, U any](ts []T, f func(T) U) []U {
	result := make([]U, len(ts))
	for i, t := range ts {
		result[i] = f(t)
	}
	return result
}

// ---------------------------------------------------------------------------
// Pointer method constraint gotcha
// ---------------------------------------------------------------------------

type Named interface {
	Name() string
}

type User struct {
	NameValue string
}

// Name returns the user's name.
func (u *User) Name() string {
	return u.NameValue
}

// PrintNamed prints the name of v if it implements Named.
// Calling PrintNamed(&u) works because *User satisfies Named.
// Calling PrintNamed(u) would NOT compile because User does not satisfy Named.
func PrintNamed[T Named](v T) {
	fmt.Println("Named:", v.Name())
}

// PrintUserName prints the user's name. Use this when you need *User explicitly.
func PrintUserName(u *User) {
	fmt.Println("User:", u.Name())
}

// ---------------------------------------------------------------------------
// What Go generics CANNOT express (limitations)
// ---------------------------------------------------------------------------

/*
- Generic methods on non-generic structs:
    func (b Box[T]) Do[U any](u U) {}   // INVALID
  Type parameters must live on the struct itself, not the method.
- Type specialization (custom implementation per type): not supported.
- Non-type template parameters (e.g., Matrix[3,3]): not supported.
- Variadic type parameters (e.g., Tuple[T1, T2, ...Tn]): not supported.
- Anonymous functions / closures cannot declare their own type parameters.
- Variables, constants, struct fields, and interface methods cannot
  declare type parameters directly.
*/

// ---------------------------------------------------------------------------
// Demo
// ---------------------------------------------------------------------------

func Run() {
	fmt.Print("\n\033[1;36m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 5: Edge Cases & Limitations                                    │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")

	fmt.Println("\n--- Zero values ---")
	m := map[string]int{"a": 1}
	fmt.Println("GetOrDefault(m, \"a\", 0):", GetOrDefault(m, "a", 0))   // 1
	fmt.Println("GetOrDefault(m, \"z\", 42):", GetOrDefault(m, "z", 42)) // 42 (default/zero)

	idx, ok := FindIndex([]string{"a", "b", "c"}, "b")
	fmt.Println("FindIndex of \"b\":", idx, "found:", ok)

	_, ok = FindIndex([]string{"a", "b", "c"}, "z")
	fmt.Println("FindIndex of \"z\": not found -> ok:", ok)

	fmt.Println("\n--- Interface vs Generic ---")
	// Interface: polymorphic behavior (method dispatch).
	var r Reader = readerFunc(func(p []byte) (int, error) {
		return copy(p, "hello"), nil
	})
	fmt.Println("ReadAll:", string(ReadAll(r, 10)))

	// Generic: type-safe transformation.
	nums := []int{1, 2, 3}
	doubled := MapSlice(nums, func(n int) int { return n * 2 })
	fmt.Println("MapSlice doubled:", doubled)

	fmt.Println("\n--- Pointer constraint gotcha ---")
	u := User{NameValue: "Alice"}
	PrintUserName(&u)
	PrintNamed(&u) // *User satisfies Named
	// PrintNamed(u) // compile error: User does not satisfy Named

	fmt.Println("\n--- Limitations (see comments above) ---")
}

// ---------------------------------------------------------------------------
// Exercises (Phase 5)
// ---------------------------------------------------------------------------

// FirstOrZero returns the first element of a slice, or the zero value of T
// if the slice is empty. Uses the idiomatic zero-value pattern (var zero T)
// for unconstrained type parameters.
func FirstOrZero[T any](slice []T) T {
	var zero T
	if len(slice) == 0 {
		return zero
	}
	return slice[0]
}

// PrintAll prints every element of any slice. A generic function is the
// natural choice here because we only need to print values — an interface
// would add indirection without benefit.
func PrintAll[T any](items []T) {
	for _, v := range items {
		fmt.Println(v)
	}
}

// Exercises runs hands-on practice for Phase 5 concepts.
func Exercises() {
	fmt.Print("\n\033[1;33m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 5 Exercises                                                    │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")

	fmt.Println("\n--- FirstOrZero (zero value pattern) ---")
	fmt.Println("FirstOrZero([]int{5, 6}):", FirstOrZero([]int{5, 6}))
	fmt.Printf("FirstOrZero([]string{}): %q\n", FirstOrZero([]string{}))

	fmt.Println("\n--- PrintAll (generic vs interface) ---")
	PrintAll([]string{"a", "b", "c"})
}

// readerFunc adapts a plain function into the Reader interface (for demo only).
type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }
