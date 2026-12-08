// Phase 2: Type Sets & Custom Constraints
// Union (|), underlying (~), ordering, and hybrid constraints.

package phase2_constraints

import "fmt"

// ---------------------------------------------------------------------------
// Union constraints: exact list of allowed concrete types
// ---------------------------------------------------------------------------

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// AddNumbers works with any numeric type (including custom defined types
// whose underlying type is one of the above, thanks to ~).
func AddNumbers[T Number](a, b T) T {
	return a + b
}

// ---------------------------------------------------------------------------
// Underlying types (~): match a type AND custom types defined on top of it
// ---------------------------------------------------------------------------

type Text interface {
	~string
}

// PrintText accepts plain string AND any type whose underlying type is string.
func PrintText[T Text](t T) {
	fmt.Println(t)
}

type UserID string
type MyInt int

// ---------------------------------------------------------------------------
// Ordering: <, <=, >, >= via a custom Ordered constraint
// ---------------------------------------------------------------------------

// (In real code you can use golang.org/x/exp/cmp's cmp.Ordered.
//  Here we define one locally so the example has zero dependencies.)
type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64 |
		~string
}

func Min[T Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

// ---------------------------------------------------------------------------
// Hybrid constraints: underlying type AND methods in one interface
// ---------------------------------------------------------------------------

type NumberStringer interface {
	~int | ~float64
	String() string
}

type LabeledInt int

func (l LabeledInt) String() string {
	return fmt.Sprintf("LabeledInt(%d)", l)
}

func PrintNumberStringer[T NumberStringer](n T) {
	fmt.Println(n.String())
}

// ---------------------------------------------------------------------------
// Demo
// ---------------------------------------------------------------------------

func Run() {
	fmt.Print("\n\033[1;36m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 2: Custom Constraints                                          │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")

	fmt.Println("\n--- Union constraints (|) ---")
	fmt.Println("AddNumbers(10, 20) =", AddNumbers(10, 20))              // int
	fmt.Println("AddNumbers(1.5, 2.5) =", AddNumbers(1.5, 2.5))        // float64
	fmt.Println("AddNumbers(MyInt(5), MyInt(7)) =", AddNumbers(MyInt(5), MyInt(7))) // custom type, ~int

	fmt.Println("\n--- Underlying types (~) ---")
	PrintText("plain string")
	PrintText(UserID("user-123")) // custom type, underlying is string

	fmt.Println("\n--- Ordering (<, >) ---")
	fmt.Println("Min(3, 7) =", Min(3, 7))
	fmt.Println("Min(\"a\", \"z\") =", Min("a", "z"))

	fmt.Println("\n--- Hybrid (type set + method) ---")
	li := LabeledInt(42)
	PrintNumberStringer(li)
}

// ---------------------------------------------------------------------------
// Exercises (Phase 2)
// ---------------------------------------------------------------------------

// Max returns the larger of two ordered values using the local Ordered constraint.
func Max[T Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Signed restricts T to signed integer types only (unsigned types excluded).
type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// Negate works on any signed integer type, including custom defined types
// whose underlying type is a signed integer (thanks to ~).
func Negate[T Signed](v T) T {
	return -v
}

// Exercises runs hands-on practice for Phase 2 concepts.
func Exercises() {
	fmt.Print("\n\033[1;33m┌──────────────────────────────────────────────────────────────────────┐\n│ Phase 2 Exercises                                                    │\n└──────────────────────────────────────────────────────────────────────┘\033[0m\n")

	fmt.Println("\n--- Max (ordering constraint) ---")
	fmt.Println("Max(3, 7) =", Max(3, 7))
	fmt.Println("Max(\"m\", \"a\") =", Max("m", "a"))

	fmt.Println("\n--- Negate (signed-only constraint) ---")
	fmt.Println("Negate(MyInt(5)) =", Negate(MyInt(5)))
	// Negate(uint(5)) would not compile: unsigned types are not in Signed.

	fmt.Println("\n--- Hybrid (~int + String()) ---")
	li := LabeledInt(99)
	PrintNumberStringer(li)
}
