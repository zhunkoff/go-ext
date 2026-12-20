# Ring buffer design

## 1. Scope and status

This document defines the public contract, internal architecture, and
verification requirements for the `ringbuffer` package in
`github.com/zhunkoff/go-ext`.

The package provides two generic, fixed-capacity circular buffers:

- `Buffer[T]` for use by a single goroutine or with external synchronization.
- `SyncBuffer[T]` for safe concurrent use by multiple producers and consumers.

Both types provide the same public operations and behavioral semantics.
Typical use cases include bounded FIFO queues and retaining the most recent
events in a fixed-size history.

Both types are implemented and validated against the requirements in Section 7.
The minimum supported Go version is 1.18. The package uses the Go standard
library exclusively.

## 2. Buffer model

A buffer stores values of an arbitrary Go type `T` constrained by `any`.
Values are retained in first-in, first-out (FIFO) order. The oldest retained
element is at the front of the buffer, and the newest is at the back.

An initialized buffer has a fixed positive capacity, specified when it is
created. Any positive capacity is supported, including one and capacities
that are not powers of two. Capacity remains constant throughout the lifetime
of the buffer, including after clearing or draining it. The length is the
number of currently retained values and is always between zero and capacity.

The package provides two insertion methods so that the caller can select the
overflow behavior for each operation:

- `TryPush` inserts a value when space is available. If the buffer is full,
  it rejects the value and leaves the buffer unchanged.
- `Push` inserts a value even when the buffer is full. In that case, it
  replaces the oldest value and returns it to the caller.

For example, consider a buffer of capacity three containing `[A, B, C]`,
listed from oldest to newest.

| Operation | Return value | Resulting contents |
| --- | --- | --- |
| `TryPush(D)` | `false` | `[A, B, C]` |
| `Push(D)` | `A, true` | `[B, C, D]` |
| `Peek()` | `A, true` | `[A, B, C]` |
| `At(1)` | `B, true` | `[A, B, C]` |
| `Pop()` | `A, true` | `[B, C]` |

Each row starts with the original buffer state.

## 3. Public API

The package import path is `github.com/zhunkoff/go-ext/ringbuffer`.
The public API consists of two concrete types, two constructors, and their
matching method sets. All methods use pointer receivers. Consumers may define
their own interfaces containing the operations they need.

### Constructors

```go
func New[T any](capacity int) *Buffer[T]
func NewSync[T any](capacity int) *SyncBuffer[T]
```

Each constructor creates an empty buffer with the requested capacity.
Both constructors panic if `capacity <= 0`.

### Buffer

```go
func (b *Buffer[T]) TryPush(value T) bool
func (b *Buffer[T]) Push(value T) (evicted T, overwritten bool)
func (b *Buffer[T]) Pop() (value T, ok bool)
func (b *Buffer[T]) Peek() (value T, ok bool)
func (b *Buffer[T]) At(index int) (value T, ok bool)
func (b *Buffer[T]) Len() int
func (b *Buffer[T]) Cap() int
func (b *Buffer[T]) IsEmpty() bool
func (b *Buffer[T]) IsFull() bool
func (b *Buffer[T]) Clear()
func (b *Buffer[T]) Snapshot() []T
func (b *Buffer[T]) Drain() []T
```

### SyncBuffer

```go
func (b *SyncBuffer[T]) TryPush(value T) bool
func (b *SyncBuffer[T]) Push(value T) (evicted T, overwritten bool)
func (b *SyncBuffer[T]) Pop() (value T, ok bool)
func (b *SyncBuffer[T]) Peek() (value T, ok bool)
func (b *SyncBuffer[T]) At(index int) (value T, ok bool)
func (b *SyncBuffer[T]) Len() int
func (b *SyncBuffer[T]) Cap() int
func (b *SyncBuffer[T]) IsEmpty() bool
func (b *SyncBuffer[T]) IsFull() bool
func (b *SyncBuffer[T]) Clear()
func (b *SyncBuffer[T]) Snapshot() []T
func (b *SyncBuffer[T]) Drain() []T
```

### Method contracts

The following contracts apply to both types. The zero value of `T` is used
when a method must return a value of `T` but has no element to return.

| Method | Behavior |
| --- | --- |
| `TryPush(value)` | Appends `value` and returns `true` when the buffer has free capacity. Returns `false` without changing the state when full. |
| `Push(value)` | Appends `value`. Returns the zero value of `T` and `false` if space was available. If full, evicts the oldest element and returns it with `true`. Panics when capacity is zero. |
| `Pop()` | Returns and removes the oldest element with `true`. Returns the zero value of `T` and `false` when empty. |
| `Peek()` | Returns the oldest element with `true` without removing it. Returns the zero value of `T` and `false` when empty. |
| `At(index)` | Returns the element at the given zero-based FIFO index with `true` without removing it. Index zero identifies the oldest element. Returns the zero value of `T` and `false` if `index < 0` or `index >= Len()`. |
| `Len()` | Returns the current number of retained elements. |
| `Cap()` | Returns the fixed capacity. |
| `IsEmpty()` | Reports whether `Len() == 0`. |
| `IsFull()` | Reports whether `Len() == Cap()`. |
| `Clear()` | Removes all retained elements and preserves capacity. |
| `Snapshot()` | Returns a new slice containing the retained elements in FIFO order and preserves the buffer state. Returns `nil` when empty. |
| `Drain()` | Returns a new slice containing all retained elements in FIFO order, removes those elements, and preserves capacity. Returns `nil` when empty. |

The zero value of `T` and `nil` for types that admit it are valid elements.
The boolean results of `TryPush`, `Push`, `Pop`, `Peek`, and `At` represent
operation outcomes independently of the values involved.

`At(0)` is equivalent to `Peek()`. In a nonempty buffer, `At(Len()-1)`
identifies the newest element. Indexed observations preserve the buffer state
and return elements with ordinary Go assignment semantics.

### Ownership of returned slices and values

Elements are stored and returned by value according to the normal Go
assignment semantics of `T`. The caller is responsible for respecting any
copying restrictions of the element type. For objects requiring a stable
identity, such as a `sync.Mutex` after its first use, store pointers to those
objects.

The slices returned by `Snapshot` and `Drain` have storage independent of the
buffer. Callers may retain and modify the returned slices. Subsequent buffer
operations leave previously returned slices unchanged. References contained
in copied elements retain their normal Go sharing semantics.

The buffer releases its references to removed elements by zeroing the storage
slots made vacant by `Pop`, `Clear`, and `Drain`. A full-buffer `Push` replaces
the evicted value in its slot. References retained through returned values or
copies remain under the control of their owners.

### Zero-value behavior

The zero values of `Buffer[T]` and `SyncBuffer[T]` represent empty buffers with
zero capacity. They have the following behavior:

| Method | Zero-value buffer result |
| --- | --- |
| `Len()`, `Cap()` | `0` |
| `IsEmpty()`, `IsFull()` | `true` |
| `TryPush(value)` | `false` |
| `Push(value)` | Panics and leaves the state unchanged. |
| `Pop()`, `Peek()`, `At(index)` | The zero value of `T` and `false`. |
| `Clear()` | Leaves the state unchanged. |
| `Snapshot()`, `Drain()` | `nil` |

The same capacity and state rules apply to zero values as to constructed
buffers. A caller that needs positive capacity uses a constructor.

### Copying

Both types are intended to be used through pointers. Once a buffer has been
constructed or used, callers must avoid copying its struct value. `Buffer`
contains backing storage and mutable index state, and `SyncBuffer` additionally
contains synchronization state.

Copying a pointer to a buffer is permitted and refers to the same buffer.
`Snapshot` provides an independent copy of the sequence of retained values.

## 4. Concurrency guarantees

### Buffer

`Buffer[T]` relies on single-goroutine use or synchronization by the caller.
Callers sharing a buffer across goroutines must coordinate access to its mutable
state.

### SyncBuffer

`SyncBuffer[T]` supports concurrent use by multiple producers and multiple
consumers (MPMC). Every public method is atomic relative to other operations on
the same instance. Concurrent operations have the semantics of a sequential
ordering that respects the observed order of calls which do not overlap.

- FIFO order is determined by the order in which successful insertions take
  effect. Each successful `Pop` removes the oldest element present at its
  effective execution point. A full-buffer `Push` evicts the oldest element at
  that point.
- Each observation (`Peek`, `At`, `Len`, `Cap`, `IsEmpty`, and `IsFull`) reports
  the state at a single point during its call.
- `Snapshot` returns a consistent FIFO snapshot of the buffer at a single
  point during the call.
- `Drain` retrieves and removes the same complete set of elements as one
  atomic operation, including when producers or consumers operate concurrently.
- `Clear` removes all elements present at its effective execution point as one
  atomic operation.

The atomicity guarantee applies to individual method calls. Other goroutines
may change the state between successive calls, even when those calls are made
by the same goroutine. When a producer needs to insert only if space is
available, it uses `TryPush`, which performs the capacity check and insertion
atomically.

An `At` call checks the index against the number of retained elements and
returns the element from the same atomic observation. Logical indexes may
shift between calls to `At` or between a call to `Len` and a call to `At`.
Use `Snapshot` to obtain a consistent complete sequence.

Methods may wait to acquire internal synchronization. Empty and full buffers
are handled immediately once a method obtains that access, according to the
method contracts. The methods never wait for an element to arrive or a slot
to become available. A zero-capacity `Push` must release any acquired
synchronization when it panics so that the instance remains usable.

Synchronization covers the buffer state and its stored values. Callers are
responsible for coordinating access to mutable objects referenced by those
values, including objects referenced by values returned from the buffer.

## 5. Architecture

### Buffer storage

`Buffer[T]` owns fixed-size contiguous storage and maintains the current head
and size. Its internal representation is shown below.

```go
type Buffer[T any] struct {
    data []T
    head int
    size int
}
```

The length of `data` is the buffer capacity. `head` identifies the slot of the
oldest retained element when `size > 0`, and `size` is the number of retained
elements. With positive capacity, the logical insertion index is derived from
`(head + size) mod capacity`. Index arithmetic must preserve the correct result
at wrap-around, including when intermediate addition could overflow. A
zero-capacity buffer follows its special method contracts before any indexing.
`At` uses the same overflow-safe circular index calculation with the requested
logical offset after validating that it is in the range `[0, size)`.

The ring supports arbitrary capacities by wrapping indexes at the storage
boundary. Its invariants are `0 <= size <= capacity` and, for positive
capacity, `0 <= head < capacity`. The logically retained elements follow
consecutive circular slots beginning at `head`. A successful insertion into
available capacity increases `size`, a full-buffer overwrite advances `head`
without changing `size`, and a successful pop advances `head` and decreases
`size`. Clearing or draining resets the number of retained elements to zero
and makes the storage available for reuse.

### SyncBuffer composition

`SyncBuffer[T]` contains a private `Buffer[T]` instance and a private
`sync.RWMutex`. It delegates buffer operations to the contained instance while
holding the appropriate lock.

The underlying buffer stays private so that callers use the synchronized
public API. Circular indexing, capacity handling, overflow behavior, and
element ownership are implemented in `Buffer` and reused by `SyncBuffer`.

### Synchronization primitive

`SyncBuffer[T]` uses `sync.RWMutex` with the following locking strategy.

- `Peek`, `At`, `Len`, `Cap`, `IsEmpty`, `IsFull`, and `Snapshot` acquire a shared
  read lock.
- `TryPush`, `Push`, `Pop`, `Clear`, and `Drain` acquire an exclusive lock.
  The lock covers the entire delegated buffer operation, and `Push` releases
  it even when a zero-capacity insertion panics.

The primitive was selected by comparing `sync.Mutex` and `sync.RWMutex` in
the [contention benchmarks](sync_buffer_bench_test.go) under mutation-heavy,
mixed, read-heavy, and snapshot-inclusive workloads. Measurements on macOS/arm64
with Go 1.18.10 and Go 1.27.5 showed lower time per operation for `sync.RWMutex`
in the concurrent mixed and read-heavy workloads. `sync.Mutex` had lower
overhead with one worker in most profiles. Results for mutation-heavy workloads
depended on the degree of concurrency.

The selected primitive remains an internal implementation detail. Both
alternatives must satisfy the same public concurrency contract when evaluated
in the future.

## 6. Performance and memory requirements

Backing storage for the elements is allocated when a positive-capacity buffer
is created and reused throughout its lifetime. Individual element insertions,
overwrites, and removals require no additional buffer-storage allocations.
Both buffer types operate without background goroutines or external
dependencies.

The following time and allocation requirements apply to both buffers, with
time complexity expressed in terms of `n`, the number of retained elements.
For `SyncBuffer`, the time complexity refers to the executed operation once
its required synchronization has been acquired.

| Operations | Time complexity | Additional allocations per operation |
| --- | --- | --- |
| `TryPush`, `Push`, `Pop`, `Peek`, `At` | O(1) | 0 |
| `Len`, `Cap`, `IsEmpty`, `IsFull` | O(1) | 0 |
| `Clear` | O(n) | 0 |
| `Snapshot`, `Drain` | O(n) | Storage for the returned slice when non-empty |

Empty snapshots and drains, including those of a zero-value buffer, return
`nil` and require no result allocation.

## 7. Verification requirements

Maintain the following verification coverage for the implemented package.

### Functional tests

Exercise the shared public contract against both implementations.

- Constructors create empty buffers with the requested positive capacity,
  including a capacity of one and non-power-of-two capacities. Both constructors
  panic for zero and negative capacities.
- Values are retained and retrieved in FIFO order across partially filled and
  full buffers, repeated wrap-around, and repeated empty-to-full transitions.
- `TryPush` accepts values when space is available and preserves state when it
  rejects an insertion.
- `Push` appends when there is space and returns the zero value of `T` and
  `false`. When full, it returns the oldest element and `true`, including when
  the evicted element is the zero value of `T` or `nil`. Verify both outcomes
  and the resulting buffer contents.
- `Pop` and `Peek` have the specified empty-buffer behavior and distinguish a
  stored zero value or `nil` from an absent element.
- `At` returns every retained element in logical FIFO order, including across
  the storage boundary, and preserves the buffer state. Verify index changes
  after insertion, removal, overwrite, clearing, and draining. Test invalid
  indexes, including negative values, `Len()`, larger values, and the extremes
  of `int`, on empty and nonempty buffers. Distinguish a stored zero value or
  `nil` from an absent element, and verify ordinary assignment semantics for
  reference-containing elements.
- `Len`, `Cap`, `IsEmpty`, and `IsFull` report the specified states after
  inserting, removing, overwriting, clearing, or draining elements.
- Every method follows the zero-value contract. A recovered zero-capacity
  `Push` panic leaves the buffer usable according to that contract.
- `Clear` and `Drain` restore an empty state while retaining capacity for
  subsequent insertions. Snapshots and drained contents preserve FIFO order
  across the storage boundary and return `nil` for an empty buffer.
- Modifying the element slots of a snapshot or drained slice leaves the buffer
  unchanged. Subsequent buffer operations leave previously returned slices
  unchanged. Verify ordinary assignment semantics with reference-containing
  elements, including preservation of pointer identity when returning values.
- Removed values cease to be retained in unused backing-storage slots. This
  includes reference-containing element types and operations that wrap around
  the storage boundary.

### Concurrent tests

Exercise `SyncBuffer` under concurrent access in addition to the shared tests.

- Multiple producers and consumers can access the same buffer concurrently.
- When producers use `TryPush`, retry rejected insertions as needed, and
  consumers use `Pop`, all successfully inserted values are received exactly
  once after the producers finish and the buffer is fully consumed.
- Concurrent calls to `Push` and `Pop` preserve the atomic insertion, eviction,
  and removal contracts.
- `Snapshot` provides a consistent FIFO sequence while other goroutines modify
  the buffer. `Drain` atomically transfers the current elements during
  concurrent writes, with no partial extraction or unintended removal of later
  insertions.
- `Clear` is atomic relative to concurrent insertions and removals. In
  coordinated concurrent scenarios, verify that it removes exactly the elements
  present at its effective execution point and preserves elements inserted
  after that point.
- Exercise `Peek`, `At`, `Len`, `Cap`, `IsEmpty`, and `IsFull` while other
  goroutines insert and remove values. Verify that each result is consistent
  with a buffer state observable during that call, including the fixed capacity
  and valid length bounds. Verify indexed observations against the sequential
  FIFO model including concurrent overwrites. Evaluate each observation
  independently of results from other calls.
- The concurrent test suite passes with the Go race detector enabled.

### Benchmarks

- Measure execution time and allocations for both buffer implementations,
  including the O(1) operations, clearing, snapshots, and drains. Use
  representative capacities and element types.
- Benchmark `Clear`, `Snapshot`, and `Drain` with varying retained-element
  counts at a fixed capacity and with the same retained-element count at
  different capacities, including sparse buffers. Validate the O(n) complexity
  requirement against the retained-element count. In particular, increasing
  capacity at a fixed retained-element count must not introduce a scan of all
  backing-storage slots in `Clear`.
- Measure the state-dependent execution paths separately. Benchmark successful
  and rejected `TryPush` calls, `Push` with available capacity and full-buffer
  overwrites, and `Pop` and `Peek` on empty and non-empty buffers. Include empty
  `Snapshot` and `Drain` calls to verify their zero-allocation behavior. Prepare
  and restore the required state outside the timed interval so that each
  measured invocation exercises its intended path and occupancy.
- Benchmark `At` with valid indexes in contiguous and wrapped layouts, invalid
  indexes, and empty buffers at representative capacities and retained-element
  counts. Verify constant-time access and zero additional allocations, including
  when the logical index crosses the storage boundary.
- Measure the synchronization overhead and compare `sync.Mutex` and
  `sync.RWMutex` under equivalent concurrent workloads. Cover workloads
  dominated by mutations, mixed mutations and reads, and workloads dominated
  by reads, including snapshots where appropriate.
- Report `ns/op`, `B/op`, and `allocs/op`. Use the allocation results to verify
  the per-operation requirements and the comparative benchmark results to
  evaluate the choice of synchronization primitive.

### Compatibility and verification

The implementation must be tested with Go 1.18 and the current stable Go
release. Retain the Go 1.18 minimum unless a higher version is justified by
a technical requirement and agreed as a compatibility change.

Use the repository's standard checks with a current Go toolchain:

```sh
go test ./...
go test -race ./...
go vet ./...
go mod tidy -diff
```

The public contract and the functional and performance criteria define the
requirements for future changes to the implemented package.
