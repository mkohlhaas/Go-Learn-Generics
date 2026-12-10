# Learn Go Generics — Complete Project

A hands-on, runnable Go module covering every aspect of Go generics, organized as 7 phases.

## Project Structure

```
go-learn-generics/
├── go.mod                              # go 1.27
├── main.go                             # Entry point: runs every phase
├── phase1/                        # Phase 1: Core Mechanics & Syntax
├── phase2/                        # Phase 2: Type Sets & Custom Constraints
├── phase3/                        # Phase 3: Standard Library & Idiomatic Patterns
├── phase4/                        # Phase 4: Generic Type Aliases (Go 1.24+)
├── phase5/                        # Phase 5: Edge Cases, Limitations & Best Practices
├── phase6/                        # Phase 6: Functional Helpers & Result[T, E]
└── phase7/                        # Phase 7: Generic Concurrency Helpers
```

## What Each Phase Covers

### Phase 1 — Core Mechanics & Syntax
- Generic functions: `func Add[T int | float64](a, b T) T`
- Generic structs: `Box[T any]`, `Pair[K, V any]`
- Type inference from arguments
- Explicit type arguments when inference fails (return-only type parameters)
- `any` vs `comparable`

### Phase 2 — Type Sets & Custom Constraints
- Union constraints: `|` (e.g. `int | float64`)
- Underlying types: `~` (e.g. `~string` accepts `string` and `type UserID string`)
- Ordering: a local `Ordered` constraint for `<`, `>` (in production use `golang.org/x/exp/cmp`)
- Hybrid constraints: underlying type + methods in one interface

### Phase 3 — Standard Library & Idiomatic Patterns
- `slices.Sort`, `slices.Contains`, `slices.Compact`
- `maps.Clone`
- Generic `Set[T comparable]` backed by `map[T]struct{}`
- Generic `Stack[T any]` backed by `[]T`
- Generic thread-safe `Cache[K comparable, V any]` with `sync.RWMutex`

### Phase 4 — Generic Type Aliases (Go 1.24+)
- `type Set[T comparable] = map[T]struct{}` — alias for built-in composite type
- `type Store[K, V] = Cache[K, V]` — alias for an existing generic struct
- `type StringMap[V any] = map[string]V` — partial instantiation / fixing key type
- `type OrderedSet[T ~int | ~string] = Set[T]` — narrowed constraint
- Type identity rules: aliases are identical to the underlying type (no conversion needed); definitions create distinct types.

### Phase 5 — Edge Cases, Limitations & Best Practices
- Idiomatic zero-value pattern: `var zero V`
- Interface vs. generic: when to use each
- Pointer receiver constraint gotcha (`*User` satisfies an interface, `User` does not)
- What Go generics cannot express (generic methods on non-generic structs, specialization, non-type params, variadic type params)

### Phase 6 — Functional Helpers & Result[T, E]
- `Map[T, U]`, `Filter[T]`, `Reduce[T, U]` — generic slice transformations
- `Result[T, E]` — value-or-error wrapper (Ok / Err constructors, IsOk, IsErr, Unwrap, UnwrapOr)
- Standalone `MapResult` / `AndThenResult` for chaining (Go does not allow methods to introduce new type parameters, even on generic structs)

### Phase 7 — Generic Concurrency Helpers
- `Merge[T](channels ...chan T) chan T` — fan-in multiple channels into one
- `FanOut[T](input chan T, workerCount int, process func(int, T))` — round-robin distribution to N workers
- `WaitForAll[T]` — wait for all workers to finish

### Phase 8 — Generic Methods (Go 1.27)
- `List[T]` with `Map[U]` method that introduces its own type parameter (chaining transforms)
- Package-level `Map[T, U]` vs method `Map[U]` — pre-1.27 nested calls vs chained method calls
- Interface methods cannot declare type parameters (documented limitation)
- Generalized function type inference: `[]func(int, int) int{ascending, descending}` without `[int]`

## How to Run

```bash
cd go-learn-generics
go mod tidy
go run main.go
```

## License

Educational — free to copy and modify.