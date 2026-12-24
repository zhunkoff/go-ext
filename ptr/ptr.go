// Package ptr provides helpers for obtaining pointers to Go values, including
// constants, literals, and expressions.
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
