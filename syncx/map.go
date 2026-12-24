package syncx

import "sync"

// Map holds key-value pairs for concurrent access. Its zero value is an empty,
// ready-to-use map whose storage is allocated on the first insertion. A Map
// must not be copied after first use.
//
// Each method is atomic relative to the other methods on the same instance.
// Calls may wait for internal synchronization, and other goroutines may modify
// the map between separate calls.
//
// Key equality, hashing, and validity follow ordinary Go map semantics. Panics
// from invalid keys propagate and release the lock. The Map remains usable
// after the caller recovers from such a panic or a callback panic.
//
// Keys and values are stored, copied, passed to callbacks, and returned using
// ordinary Go assignment semantics. Callers must respect the copying
// restrictions of K and V and synchronize access to mutable objects referenced
// by keys or values. Zero and nil values, including typed nils, are valid
// stored values wherever permitted by V.
//
// Read-only operations other than Snapshot, and mutations of existing storage
// that do not require new map storage, require no additional allocations with
// pre-existing keys and values and allocation-free callbacks. Some Go versions
// allocate native map iterator bookkeeping lazily on the first Range or after
// map growth.
type Map[K comparable, V any] struct {
	mu      sync.RWMutex
	entries map[K]V
}

// NewMap returns a ready-to-use Map containing a shallow copy of initial.
// The two maps have independent storage. A nil input produces an empty Map.
// The caller must coordinate concurrent access to initial during the copy.
func NewMap[K comparable, V any](initial map[K]V) *Map[K, V] {
	m := NewMapWithCapacity[K, V](len(initial))
	for key, value := range initial {
		m.entries[key] = value
	}
	return m
}

// NewMapWithCapacity returns an empty Map that may grow as needed. A positive
// capacity is an allocation hint as for make(map[K]V, capacity). Zero preserves
// lazy initialization. Negative capacity panics.
func NewMapWithCapacity[K comparable, V any](capacity int) *Map[K, V] {
	if capacity < 0 {
		panic("syncx: negative map capacity")
	}
	m := &Map[K, V]{}
	if capacity > 0 {
		m.entries = make(map[K]V, capacity)
	}
	return m
}

// Get returns the stored value and true, or the zero value of V and false if
// the key is absent.
func (m *Map[K, V]) Get(key K) (value V, ok bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok = m.entries[key]
	return
}

// Set inserts or replaces the value for key.
func (m *Map[K, V]) Set(key K, value V) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.set(key, value)
}

// set writes an entry with lazy initialization. The caller holds the write lock.
func (m *Map[K, V]) set(key K, value V) {
	if m.entries == nil {
		entries := make(map[K]V)
		entries[key] = value
		m.entries = entries
		return
	}
	m.entries[key] = value
}

// Delete atomically removes key and returns its previous value and true, or
// the zero value of V and false if the key is absent.
func (m *Map[K, V]) Delete(key K) (value V, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok = m.entries[key]
	if ok {
		delete(m.entries, key)
	}
	return
}

// Len returns the exact number of entries observed during the call, in O(1)
// time once the lock has been acquired.
func (m *Map[K, V]) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.entries)
}

// Clear atomically removes all entries and releases the reference to the
// backing map storage in O(1) time. The next insertion initializes new storage.
func (m *Map[K, V]) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries = nil
}

// Snapshot returns an independent, writable map containing a consistent view
// of all entries. The result is initialized even when the Map is empty.
// Copying n entries takes O(n) copy work under a shared read lock. Total
// traversal time also depends on the native map's allocated storage, which
// may exceed the current entry count after a capacity hint or deletions.
func (m *Map[K, V]) Snapshot() map[K]V {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make(map[K]V, len(m.entries))
	for key, value := range m.entries {
		result[key] = value
	}
	return result
}

// Range visits entries in unspecified order, stopping when fn returns false.
// A shared read lock keeps the map structure stable for the entire traversal,
// which does not allocate a snapshot. Traversal time depends on the entries
// visited and the native map's allocated storage, including retained storage
// after deletions.
//
// The callback must not call any method on the same Map, directly or indirectly,
// including through work it waits for, because doing so can deadlock. A nil
// callback panics even on an empty Map. Callback panics propagate, release the
// lock, and retain changes already made to referenced objects.
func (m *Map[K, V]) Range(fn func(key K, value V) bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if fn == nil {
		panic("syncx: nil Range callback")
	}
	for key, value := range m.entries {
		if !fn(key, value) {
			return
		}
	}
}

// Swap atomically stores value for key and returns its previous value and true,
// or the zero value of V and false if the key was absent.
func (m *Map[K, V]) Swap(key K, value V) (previous V, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	previous, ok = m.entries[key]
	m.set(key, value)
	return
}

// GetOrSet atomically returns the stored value and true for an existing key.
// For an absent key it inserts and returns value and false.
func (m *Map[K, V]) GetOrSet(key K, value V) (actual V, loaded bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if actual, loaded = m.entries[key]; loaded {
		return actual, true
	}
	m.set(key, value)
	return value, false
}

// Update calls fn exactly once with the current value and its presence flag
// (the zero value of V and false for an absent key), stores its result, and
// returns the new value as a single atomic read-modify-write operation.
//
// The callback runs under the exclusive lock. It must not call any method on
// the same Map, including methods operating on other keys, directly or
// indirectly through work it waits for, because doing so can deadlock.
//
// A panicking callback, including a nil callback, propagates the panic and
// releases the lock, retaining the previous entry or leaving the key absent.
// Changes made to referenced objects before the panic are retained.
func (m *Map[K, V]) Update(key K, fn func(value V, ok bool) V) V {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok := m.entries[key]
	result := fn(value, ok)
	m.set(key, result)
	return result
}
