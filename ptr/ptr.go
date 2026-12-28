// Package ptr provides helpers for obtaining pointers to Go values, including
// constants, literals, and expressions, and for reading values from pointers.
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
