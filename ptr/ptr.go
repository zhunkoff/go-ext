// Package ptr provides helpers for obtaining pointers to Go values, including
// constants, literals, and expressions, and for reading and comparing values
// through pointers.
package ptr

// To returns a non-nil pointer to a copy of value of type T.
// All values of T are supported, including zero and nil values where valid.
// Each call produces its own value. Pointers to distinct zero-sized values
// may compare equal according to Go's pointer comparison rules.
//
// The value is copied using ordinary Go assignment semantics. References
// within the value retain their normal aliasing behavior. Callers must
// respect the copying restrictions of T.
//
// The compiler's escape analysis determines whether the value is allocated
// on the stack or heap.
func To[T any](value T) *T {
	return &value
}

// From returns a copy of the value pointed to by pointer.
// If pointer is nil, From returns the zero value of T.
// A non-nil pointer is dereferenced exactly once, so the resulting value
// may itself be a nil pointer or another nil-capable value.
//
// The value is copied using ordinary Go assignment semantics. References
// within the value retain their normal aliasing behavior. Callers must
// respect the copying restrictions of T.
func From[T any](pointer *T) T {
	if pointer == nil {
		var zero T
		return zero
	}
	return *pointer
}

// FromOr returns a copy of the value pointed to by pointer.
// If pointer is nil, FromOr returns defaultValue.
// A non-nil pointer is dereferenced exactly once, even if the pointed-to
// value is zero or nil. The defaultValue argument is evaluated before the
// call according to ordinary Go argument evaluation rules.
//
// Both return paths use ordinary Go assignment semantics. References
// within the returned value retain their normal aliasing behavior. Callers
// must respect the copying restrictions of T.
func FromOr[T any](pointer *T, defaultValue T) T {
	if pointer == nil {
		return defaultValue
	}
	return *pointer
}

// FromOrFunc returns a copy of the value pointed to by pointer.
// If pointer is nil, FromOrFunc calls defaultFunc exactly once and returns
// its result. A non-nil pointer is dereferenced exactly once, even if the
// pointed-to value is zero or nil, and defaultFunc is never called.
// A nil defaultFunc panics if pointer is nil and is valid otherwise.
// Panics from an invoked defaultFunc propagate to the caller.
//
// The callback body is evaluated lazily. Arguments to FromOrFunc follow
// ordinary Go argument evaluation rules.
// Both return paths use ordinary Go assignment semantics. References
// within the returned value retain their normal aliasing behavior. Callers
// must respect the copying restrictions of T.
func FromOrFunc[T any](pointer *T, defaultFunc func() T) T {
	if pointer == nil {
		return defaultFunc()
	}
	return *pointer
}

// Equal reports whether a and b are both nil or point to equal values of T.
// A nil pointer differs from a non-nil pointer, even to a zero value.
// For two non-nil pointers, Equal uses ordinary Go equality (*a == *b).
// NaN compares unequal even through the same pointer. On Go language versions
// permitting interface-containing types to satisfy comparable, any panic from
// the comparison of dynamic values propagates to the caller.
func Equal[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// EqualFunc reports whether a and b are both nil or point to values that
// equalFunc considers equal. A nil pointer differs from any non-nil pointer.
// If either pointer is nil, EqualFunc does not call equalFunc. Otherwise it
// calls equalFunc(*a, *b) exactly once, in argument order, even when a == b.
// A nil equalFunc panics only when both pointers are non-nil. Panics from
// the invoked callback propagate to the caller.
//
// Callback arguments follow ordinary Go assignment semantics. References
// within the copied values retain their normal aliasing behavior. Callers
// must respect the copying restrictions of T.
func EqualFunc[T any](a, b *T, equalFunc func(T, T) bool) bool {
	if a == nil || b == nil {
		return a == b
	}
	return equalFunc(*a, *b)
}

// Clone returns nil if pointer is nil, or a non-nil pointer to a copy of
// the pointed-to value, including zero and nil values of T where valid.
// It dereferences exactly one level. For non-zero-sized values, the copy
// has independent storage. Pointers to distinct zero-sized values may
// compare equal according to Go's pointer comparison rules.
//
// The value is copied using ordinary Go assignment semantics. References
// within the value retain their normal aliasing behavior. Callers must
// respect the copying restrictions of T.
// The compiler's escape analysis determines whether the copy is allocated
// on the stack or heap.
func Clone[T any](pointer *T) *T {
	if pointer == nil {
		return nil
	}
	return To(*pointer)
}

// CloneFunc returns nil if pointer is nil, without invoking cloneFunc.
// Otherwise it calls cloneFunc(*pointer) exactly once and returns a non-nil
// pointer to a copy of the result, even if the input or result is zero or nil.
// A nil cloneFunc panics for a non-nil pointer. Panics from the invoked
// callback propagate to the caller.
//
// Callback input and result follow ordinary Go assignment semantics. The
// callback determines the depth of copying and aliasing of referenced objects.
// Callers must respect the copying restrictions of T. For non-zero-sized
// values, the result has independent storage. Pointers to distinct zero-sized
// values may compare equal according to Go's pointer comparison rules.
func CloneFunc[T any](pointer *T, cloneFunc func(T) T) *T {
	if pointer == nil {
		return nil
	}
	return To(cloneFunc(*pointer))
}

// Map returns nil if pointer is nil, without invoking mapFunc. Otherwise it
// calls mapFunc(*pointer) exactly once and returns a non-nil pointer to a copy
// of the result, even if the input or result is zero or nil.
// A nil mapFunc panics for a non-nil pointer. Panics from the invoked callback
// propagate to the caller.
//
// Input and result types may differ. Both follow ordinary Go assignment
// semantics, including aliasing of referenced objects. Callers must respect
// the copying restrictions of T and R. Non-zero-sized results have independent
// storage. Pointers to distinct zero-sized results may compare equal according
// to Go's pointer comparison rules.
func Map[T, R any](pointer *T, mapFunc func(T) R) *R {
	if pointer == nil {
		return nil
	}
	return To(mapFunc(*pointer))
}

// FlatMap returns nil if pointer is nil, without invoking mapFunc. Otherwise
// it calls mapFunc(*pointer) exactly once and returns the resulting pointer
// directly, preserving its identity and aliasing behavior, including when
// the result is nil or points to a zero or nil value.
// A nil mapFunc panics for a non-nil pointer. Panics from the invoked callback
// propagate to the caller.
//
// Input and result types may differ. The input value follows ordinary Go
// assignment semantics. Callers must respect the copying restrictions of T.
func FlatMap[T, R any](pointer *T, mapFunc func(T) *R) *R {
	if pointer == nil {
		return nil
	}
	return mapFunc(*pointer)
}

// Filter returns nil if pointer is nil, without invoking predicate. Otherwise
// it calls predicate(*pointer) exactly once, including for zero or nil values.
// If predicate returns true, Filter returns the original pointer, preserving its
// identity and aliasing behavior. If predicate returns false, Filter returns nil.
// A nil predicate panics for a non-nil pointer. Panics from the invoked
// predicate propagate to the caller.
//
// The predicate input follows ordinary Go assignment semantics. Callers must
// respect the copying restrictions of T and coordinate access to mutable
// referenced objects.
func Filter[T any](pointer *T, predicate func(T) bool) *T {
	if pointer == nil || !predicate(*pointer) {
		return nil
	}
	return pointer
}

// Coalesce returns the first non-nil pointer in argument order, or nil if all
// pointers are nil or the argument list is empty. Selection depends only on
// pointer nilness, including for non-nil pointers to zero or nil values of T.
// The selected pointer retains its identity and aliasing behavior.
//
// All arguments follow ordinary Go argument evaluation rules. Coalesce stops
// traversal at the first non-nil pointer without dereferencing or modifying
// any supplied pointer or value. It requires O(n) time in the worst case and
// O(1) auxiliary space for n pointers.
func Coalesce[T any](pointers ...*T) *T {
	for _, pointer := range pointers {
		if pointer != nil {
			return pointer
		}
	}
	return nil
}

// CoalesceFunc invokes pointerFuncs in argument order, once per reached
// position, and returns the first non-nil pointer produced. It returns nil if
// the argument list is empty or every callback returns nil. The selected
// pointer retains its identity and aliasing behavior, including when it points
// to a zero or nil value of T.
// A reached nil callback panics, and panics from invoked callbacks propagate.
// Callbacks after the first non-nil result or a panic are never invoked.
//
// Function arguments follow ordinary Go argument evaluation rules; callback
// bodies are evaluated lazily. Traversal requires O(n) time in the worst case
// and O(1) auxiliary space for n callbacks, excluding their own costs.
func CoalesceFunc[T any](pointerFuncs ...func() *T) *T {
	for _, pointerFunc := range pointerFuncs {
		if pointer := pointerFunc(); pointer != nil {
			return pointer
		}
	}
	return nil
}

// Ordered is the constraint for integer, floating-point, and string types,
// including named types with those underlying types.
type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 | ~string
}

// Compare returns -1, 0, or +1 according to whether a is smaller than,
// equivalent to, or greater than b in the ordering of pointed-to values.
// A nil pointer is smaller than every non-nil pointer, and two nil pointers
// are equivalent.
//
// For non-nil pointers, integers and strings follow ordinary Go ordering.
// Each NaN is smaller than every non-NaN, including negative infinity. All
// NaNs are equivalent to one another, and negative and positive zero are
// equivalent. Equal uses ordinary Go equality, so two NaNs compare unequal
// with Equal even though Compare returns 0.
func Compare[T Ordered](a, b *T) int {
	if a == nil {
		if b == nil {
			return 0
		}
		return -1
	}
	if b == nil {
		return 1
	}

	x, y := *a, *b
	// Only NaN is unequal to itself among the supported ordered values.
	if x < y || (x != x && y == y) {
		return -1
	}
	if x > y || (x == x && y != y) {
		return 1
	}
	return 0
}

// CompareFunc orders a nil pointer before every non-nil pointer and returns 0
// for two nil pointers. It returns -1 if only a is nil and +1 if only b is nil,
// without invoking compareFunc in any of these cases.
// For two non-nil pointers, CompareFunc calls compareFunc(*a, *b) exactly once
// in argument order, even when a == b. Its integer result is returned unchanged:
// negative, zero, and positive indicate smaller, equivalent, and greater values.
// A nil compareFunc panics only when both pointers are non-nil. Panics from
// the invoked callback propagate to the caller.
//
// Callback arguments follow ordinary Go assignment semantics. References
// within the copied values retain their normal aliasing behavior. Callers must
// respect the copying restrictions of T.
func CompareFunc[T any](a, b *T, compareFunc func(T, T) int) int {
	if a == nil {
		if b == nil {
			return 0
		}
		return -1
	}
	if b == nil {
		return 1
	}
	return compareFunc(*a, *b)
}
