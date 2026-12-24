package syncx

import "sync"

// Value holds a value of type T for concurrent access. Its zero value is ready
// to use and initially holds the zero value of T. A Value must not be copied
// after first use.
//
// Each method is atomic relative to the other methods on the same instance.
// Calls may wait for internal synchronization, and other goroutines may modify
// the value between separate calls.
//
// Values are stored, passed to callbacks, and returned using ordinary Go
// assignment semantics. Callers must respect the copying restrictions of T
// and synchronize access to mutable objects referenced by the values. All
// values of T are supported, including nil where valid.
//
// Instance methods require no additional allocations for pre-existing values
// and allocation-free callbacks.
type Value[T any] struct {
	mu    sync.RWMutex
	value T
}

// NewValue returns a ready-to-use Value holding the supplied value.
func NewValue[T any](value T) *Value[T] {
	return &Value[T]{value: value}
}

// Get returns the current value.
func (v *Value[T]) Get() T {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.value
}

// Set replaces the current value with value.
func (v *Value[T]) Set(value T) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.value = value
}

// Swap atomically replaces the current value with value and returns the
// previous value.
func (v *Value[T]) Swap(value T) T {
	v.mu.Lock()
	defer v.mu.Unlock()
	previous := v.value
	v.value = value
	return previous
}

// Update calls fn exactly once with the current value, stores its result, and
// returns the new value as a single atomic read-modify-write operation.
//
// The callback runs under the exclusive lock. It must not call methods on the
// same Value, directly or indirectly, including through work it waits for,
// because doing so can deadlock.
//
// If fn panics (including a nil callback), the panic propagates, the lock is
// released, and the previous stored value is retained. The Value remains usable
// after recovery. Changes the callback made to objects referenced by the value
// before panicking are retained.
func (v *Value[T]) Update(fn func(T) T) T {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.value = fn(v.value)
	return v.value
}
