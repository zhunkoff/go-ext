package ringbuffer

// Buffer is a generic, fixed-capacity FIFO circular buffer.
// Its zero value is an empty buffer of zero capacity. Use New to create a
// buffer with positive capacity.
//
// A Buffer is intended for use by a single goroutine or with external
// synchronization. A Buffer must not be copied after construction or first use.
// Elements are stored and returned using ordinary Go assignment semantics.
// Callers must respect the copying restrictions of their element types.
// The zero value of T, including nil for types that admit it, is a valid element.
//
// Individual element operations and state queries take O(1) time without
// allocating. Clear, Snapshot, and Drain take O(n) time in the number of
// retained elements. Only nonempty Snapshot and Drain allocate result storage.
type Buffer[T any] struct {
	data []T
	head int
	size int
}

// New creates an empty buffer with the given fixed capacity.
// It panics if capacity is zero or negative.
func New[T any](capacity int) *Buffer[T] {
	b := newBuffer[T](capacity)
	return &b
}

func newBuffer[T any](capacity int) Buffer[T] {
	if capacity <= 0 {
		panic("ringbuffer: capacity must be positive")
	}
	return Buffer[T]{data: make([]T, capacity)}
}

// TryPush appends value and reports success. If the buffer is full, including
// a zero-capacity buffer, it returns false and leaves the buffer unchanged.
func (b *Buffer[T]) TryPush(value T) bool {
	if b.IsFull() {
		return false
	}
	index := advance(b.head, b.size, len(b.data))
	b.data[index] = value
	b.size++
	return true
}

// Push appends value. If the buffer is full, it replaces the oldest element
// and returns that element and true. Otherwise it returns the zero value of T
// and false. Push panics if the buffer has zero capacity.
func (b *Buffer[T]) Push(value T) (evicted T, overwritten bool) {
	if len(b.data) == 0 {
		panic("ringbuffer: cannot push into a zero-capacity buffer")
	}
	if b.TryPush(value) {
		return evicted, false
	}
	evicted = b.data[b.head]
	b.data[b.head] = value
	b.head = advance(b.head, 1, len(b.data))
	return evicted, true
}

// Pop removes and returns the oldest element and true, releasing the buffer's
// reference to that element. If the buffer is empty, it returns the zero value
// of T and false.
func (b *Buffer[T]) Pop() (value T, ok bool) {
	if b.IsEmpty() {
		return value, false
	}
	value = b.data[b.head]
	var zero T
	b.data[b.head] = zero
	b.head = advance(b.head, 1, len(b.data))
	b.size--
	return value, true
}

// Peek returns the oldest element and true without removing it. If the buffer
// is empty, it returns the zero value of T and false.
func (b *Buffer[T]) Peek() (value T, ok bool) {
	if b.IsEmpty() {
		return value, false
	}
	return b.data[b.head], true
}

// At returns the element at the given zero-based FIFO index and true without
// removing it. Index zero identifies the oldest element. If index is negative
// or greater than or equal to Len(), At returns the zero value of T and false.
func (b *Buffer[T]) At(index int) (value T, ok bool) {
	if index < 0 || index >= b.size {
		return value, false
	}
	return b.data[advance(b.head, index, len(b.data))], true
}

// Len returns the number of retained elements.
func (b *Buffer[T]) Len() int {
	return b.size
}

// Cap returns the fixed capacity of the buffer.
func (b *Buffer[T]) Cap() int {
	return len(b.data)
}

// IsEmpty reports whether the buffer contains no elements.
func (b *Buffer[T]) IsEmpty() bool {
	return b.size == 0
}

// IsFull reports whether the length equals the capacity. A zero-capacity
// buffer is both empty and full.
func (b *Buffer[T]) IsFull() bool {
	return b.size == len(b.data)
}

// Clear removes all retained elements, releases their references from the
// buffer storage, and preserves capacity.
func (b *Buffer[T]) Clear() {
	first, second := b.segments()
	var zero T
	for i := range first {
		first[i] = zero
	}
	for i := range second {
		second[i] = zero
	}
	b.head = 0
	b.size = 0
}

// Snapshot returns all retained elements in FIFO order in a new slice, or nil
// if the buffer is empty. The buffer is unchanged. The returned slice has its
// own storage, and its elements are copied by ordinary Go assignment.
func (b *Buffer[T]) Snapshot() []T {
	if b.IsEmpty() {
		return nil
	}
	result := make([]T, b.size)
	first, second := b.segments()
	copy(result, first)
	copy(result[len(first):], second)
	return result
}

// Drain returns all retained elements in FIFO order in a new slice, or nil if
// the buffer is empty. It removes those elements and preserves capacity.
// The returned slice has its own storage, and its elements are copied by
// ordinary Go assignment.
func (b *Buffer[T]) Drain() []T {
	result := b.Snapshot()
	b.Clear()
	return result
}

// advance wraps an index by an offset up to capacity without overflowing int.
func advance(index, offset, capacity int) int {
	if remaining := capacity - index; offset >= remaining {
		return offset - remaining
	}
	return index + offset
}

// segments returns the retained elements in up to two contiguous FIFO ranges.
func (b *Buffer[T]) segments() (first, second []T) {
	count := len(b.data) - b.head
	if count > b.size {
		count = b.size
	}
	return b.data[b.head : b.head+count], b.data[:b.size-count]
}
