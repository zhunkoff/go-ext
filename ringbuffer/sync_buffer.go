package ringbuffer

import "sync"

// SyncBuffer is a generic, fixed-capacity FIFO circular buffer for concurrent
// use by multiple producers and consumers. Its zero value is an empty buffer
// of zero capacity. Use NewSync to create a buffer with positive capacity.
//
// Each method is atomic relative to other methods on the same buffer. The
// state may change between calls. Methods may wait for internal synchronization,
// but never wait for an element or free space to become available.
// A SyncBuffer must not be copied after construction or first use.
//
// Elements are stored and returned using ordinary Go assignment semantics.
// Callers must synchronize access to mutable objects referenced by elements
// and respect their copying restrictions. The zero value of T, including nil
// for types that admit it, is a valid element.
//
// Once synchronization is acquired, individual element operations and state
// queries take O(1) time without allocating. Clear, Snapshot, and Drain take
// O(n) time in the number of retained elements. Only nonempty Snapshot and
// Drain allocate result storage.
type SyncBuffer[T any] struct {
	mu     sync.RWMutex
	buffer Buffer[T]
}

// NewSync creates an empty, concurrent buffer with the given fixed capacity.
// It panics if capacity is zero or negative.
func NewSync[T any](capacity int) *SyncBuffer[T] {
	return &SyncBuffer[T]{buffer: newBuffer[T](capacity)}
}

// TryPush atomically appends value when space is available. It returns false
// without changing the state when the buffer is full, including zero capacity.
func (b *SyncBuffer[T]) TryPush(value T) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.TryPush(value)
}

// Push atomically appends value. If the buffer is full, it replaces the oldest
// element and returns it and true. Otherwise it returns the zero value of T
// and false. Push panics if the buffer has zero capacity, leaving it usable.
func (b *SyncBuffer[T]) Push(value T) (evicted T, overwritten bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Push(value)
}

// Pop atomically removes and returns the oldest element and true, releasing
// the buffer's reference to it. If empty, it returns the zero value of T and
// false.
func (b *SyncBuffer[T]) Pop() (value T, ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Pop()
}

// Peek returns the oldest element and true without removing it, or the zero
// value of T and false if the buffer is empty.
func (b *SyncBuffer[T]) Peek() (value T, ok bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.buffer.Peek()
}

// At returns the element at the given zero-based FIFO index and true without
// removing it. Index zero identifies the oldest element. If index is negative
// or greater than or equal to the number of retained elements at the time of
// the observation, At returns the zero value of T and false.
func (b *SyncBuffer[T]) At(index int) (value T, ok bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.buffer.At(index)
}

// Len returns the number of retained elements at the time of the observation.
func (b *SyncBuffer[T]) Len() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.buffer.Len()
}

// Cap returns the fixed capacity of the buffer.
func (b *SyncBuffer[T]) Cap() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.buffer.Cap()
}

// IsEmpty reports whether the buffer contains no elements at the time of the
// observation.
func (b *SyncBuffer[T]) IsEmpty() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.buffer.IsEmpty()
}

// IsFull reports whether the length equals capacity at the time of the
// observation. A zero-capacity buffer is both empty and full.
func (b *SyncBuffer[T]) IsFull() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.buffer.IsFull()
}

// Clear atomically removes all retained elements, releases their references
// from buffer storage, and preserves capacity.
func (b *SyncBuffer[T]) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buffer.Clear()
}

// Snapshot returns a consistent FIFO snapshot of the buffer in a new slice,
// or nil if it is empty. The buffer is unchanged. The returned slice has its
// own storage, and its elements are copied by ordinary Go assignment.
func (b *SyncBuffer[T]) Snapshot() []T {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.buffer.Snapshot()
}

// Drain atomically retrieves and removes all retained elements in FIFO order
// in a new slice, or returns nil if the buffer is empty. It preserves capacity.
// The returned slice has its own storage, and its elements are copied by
// ordinary Go assignment.
func (b *SyncBuffer[T]) Drain() []T {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Drain()
}
