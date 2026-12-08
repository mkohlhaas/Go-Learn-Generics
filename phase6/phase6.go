// Phase 6: Functional Helpers & Result[T, E]
// Map / Filter / Reduce on slices, plus a Result[T, E] value-or-error wrapper.

package phase6

import "fmt"

// ---------------------------------------------------------------------------
// Functional helpers
// ---------------------------------------------------------------------------

// Map transforms every element of []T into []U using f.
func Map[T, U any](ts []T, f func(T) U) []U {
	result := make([]U, len(ts))
	for i, t := range ts {
		result[i] = f(t)
	}
	return result
}

// Filter keeps elements for which pred returns true.
func Filter[T any](ts []T, pred func(T) bool) []T {
	result := make([]T, 0, len(ts))
	for _, t := range ts {
		if pred(t) {
			result = append(result, t)
		}
	}
	return result
}

// Reduce folds []T into a single value U, starting from zero.
func Reduce[T, U any](ts []T, zero U, f func(U, T) U) U {
	acc := zero
	for _, t := range ts {
		acc = f(acc, t)
	}
	return acc
}

// ReduceZero folds []T into a single value U, starting from U's zero value.
// Useful when the caller doesn't need to supply a custom starting value.
// Note: the zero value is not always the right identity (e.g. use 1, not 0,
// for multiplication), so Reduce with an explicit zero is safer in those cases.
func ReduceZero[T, U any](ts []T, f func(U, T) U) U {
	var zero U
	return Reduce(ts, zero, f)
}

// ---------------------------------------------------------------------------
// Result[T, E]: a value-or-error wrapper (algebraic data type)
// ---------------------------------------------------------------------------

// Result holds either a value of type T or an error of type E, never both.
type Result[T, E any] struct {
	value T
	err   E
	ok    bool
}

// Ok constructs a successful Result.
func Ok[T, E any](v T) Result[T, E] {
	return Result[T, E]{value: v, ok: true}
}

// Err constructs a failed Result.
func Err[T, E any](e E) Result[T, E] {
	return Result[T, E]{err: E(e), ok: false}
}

// IsOk returns true if the Result holds a value.
func (r Result[T, E]) IsOk() bool { return r.ok }

// IsErr returns true if the Result holds an error.
func (r Result[T, E]) IsErr() bool { return !r.ok }

// Unwrap returns the value and whether it is present.
func (r Result[T, E]) Unwrap() (T, bool) {
	return r.value, r.ok
}

// UnwrapOr returns the value, or def if the Result is an error.
func (r Result[T, E]) UnwrapOr(def T) T {
	if r.ok {
		return r.value
	}
	return def
}

// ---------------------------------------------------------------------------
// Methods (Go 1.27+ allows methods to introduce their own
// type parameters).
// ---------------------------------------------------------------------------

// Map applies f to the value inside a Result, preserving the error.
func (r Result[T, E]) Map[U any](f func(T) U) Result[U, E] {
	if !r.ok {
		return Err[U](r.err)
	}
	return Ok[U, E](f(r.value))
}

// AndThen chains a fallible operation on top of a Result.
func (r Result[T, E]) AndThen[U any](f func(T) Result[U, E]) Result[U, E] {
	if !r.ok {
		return Err[U](r.err)
	}
	return f(r.value)
}

// Before Go 1.27, type parameters had to live on the function/type itself,
// not the method, so a standalone generic function was required instead.

// MapResult applies f to the value inside a Result, preserving the error.
func MapResult[T, U, E any](r Result[T, E], f func(T) U) Result[U, E] {
	if !r.ok {
		return Err[U](r.err)
	}
	return Ok[U, E](f(r.value))
}

// AndThenResult chains a fallible operation on top of a Result.
func AndThenResult[T, U, E any](r Result[T, E], f func(T) Result[U, E]) Result[U, E] {
	if !r.ok {
		return Err[U](r.err)
	}
	return f(r.value)
}

func Run() {
	fmt.Print("\n\033[1;36m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 6: Functional Helpers & Result[T, E]                           │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")

	fmt.Println("\n--- Map / Filter / Reduce ---")
	nums := []int{1, 2, 3, 4, 5}

	doubled := Map(nums, func(n int) int { return n * 2 })
	fmt.Println("Map doubled:", doubled)

	evens := Filter(nums, func(n int) bool { return n%2 == 0 })
	fmt.Println("Filter evens:", evens)

	sum := Reduce(nums, 0, func(acc int, n int) int { return acc + n })
	fmt.Println("Reduce sum:", sum)

	concat := Reduce([]string{"a", "b", "c"}, "", func(acc string, s string) string {
		return acc + s
	})
	fmt.Println("Reduce concat:", concat)

	sumZero := ReduceZero(nums, func(acc int, n int) int { return acc + n })
	fmt.Println("ReduceZero sum:", sumZero)

	concatZero := ReduceZero([]string{"a", "b", "c"}, func(acc string, s string) string {
		return acc + s
	})
	fmt.Println("ReduceZero concat:", concatZero)

	divide := func(a, b float64) Result[float64, string] {
		if b == 0 {
			return Err[float64]("division by zero")
		}
		return Ok[float64, string](a / b)
	}

	fmt.Println("\n--- Map / Filter / Reduce chained ---")
	result := ReduceZero(
		Filter(Map(nums, func(n int) int { return n * 2 }), func(n int) bool { return n > 5 }),
		func(acc, n int) int { return acc + n },
	)
	fmt.Println("Map(*2) -> Filter(>5) -> ReduceZero sum:", result)

	fmt.Println("\n--- Result[T, E] with UnwrapOr ---")
	fmt.Println("divide(9,3) unwrapOr:", divide(9, 3).UnwrapOr(-1))
	fmt.Println("divide(9,0) unwrapOr:", divide(9, 0).UnwrapOr(-1))

	r1 := divide(10, 2)
	fmt.Println("divide(10,2): ok=", r1.IsOk(), "value=", r1.UnwrapOr(-1))

	r2 := divide(10, 0)
	fmt.Println("divide(10,0): ok=", r2.IsOk(), "err=", r2.IsErr(), "default=", r2.UnwrapOr(-1))

	// Chaining with methods (Go 1.27+).
	safeSqrt := func(x float64) Result[float64, string] {
		if x < 0 {
			return Err[float64]("negative sqrt")
		}
		return Ok[float64, string](x * x) // placeholder for math.Sqrt
	}
	chainedOk := divide(10, 2).Map(func(v float64) float64 { return v * 2 }).AndThen(safeSqrt)
	fmt.Println("Chained ok (methods): value=", chainedOk.UnwrapOr(-1), "ok=", chainedOk.IsOk())

	chainedStandalone := AndThenResult(MapResult(divide(10, 2), func(v float64) float64 { return v * 2 }), safeSqrt)
	fmt.Println("MapResult+AndThenResult (standalone): value=", chainedStandalone.UnwrapOr(-1), "ok=", chainedStandalone.IsOk())

	// Chaining with standalone functions (still valid).
	mapped := MapResult(divide(10, 2), func(v float64) float64 { return v * 2 })
	fmt.Println("MapResult (standalone): value=", mapped.UnwrapOr(-1), "ok=", mapped.IsOk())
}
