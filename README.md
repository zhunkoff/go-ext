# go-ext

[![Go Reference](https://pkg.go.dev/badge/github.com/zhunkoff/go-ext/ringbuffer.svg)](https://pkg.go.dev/github.com/zhunkoff/go-ext/ringbuffer)

A collection of reusable Go utilities and generic data structures that
complement the standard library.

## Overview

`go-ext` aims to provide small, independent packages with clear APIs and
minimal dependencies for use in Go applications and libraries.

## Installation

Run the corresponding command from your Go module to install the latest
released version of `ringbuffer`, `syncx`, `ptr`, or `reflectx`.

```sh
go get github.com/zhunkoff/go-ext/ringbuffer
go get github.com/zhunkoff/go-ext/syncx
go get github.com/zhunkoff/go-ext/ptr
go get github.com/zhunkoff/go-ext/reflectx
```

## Ring buffer

The [`ringbuffer`](ringbuffer) package provides two generic, fixed-capacity
FIFO circular buffers for bounded queues and retaining the most recent events.
Both support any positive capacity, including capacities that are not powers
of two.

- `Buffer[T]`, created with `New[T]`, is suitable for single-goroutine use or
  external synchronization.
- `SyncBuffer[T]`, created with `NewSync[T]`, supports multiple concurrent
  producers and consumers (MPMC).

```go
package main

import (
    "fmt"

    "github.com/zhunkoff/go-ext/ringbuffer"
)

func main() {
    b := ringbuffer.New[int](2)
    fmt.Println(b.TryPush(10)) // true
    fmt.Println(b.TryPush(20)) // true
    fmt.Println(b.TryPush(30)) // false
    fmt.Println(b.Push(30))    // 10 true
    fmt.Println(b.At(1))       // 30 true
    fmt.Println(b.Pop())       // 20 true
    fmt.Println(b.Drain())     // [30]
}
```

Both types expose the same operations and semantics.

- `TryPush` rejects an insertion when the buffer is full. `Push` overwrites and
  returns the oldest element when full.
- `Pop` removes the oldest element, and `Peek` observes it. Both report whether
  an element was present.
- `At(index)` observes an element at a zero-based FIFO index without removing
  it. Index zero identifies the oldest element, and `Len()-1` identifies the
  newest element in a nonempty buffer. It returns the zero value of `T` and
  `false` if `index < 0` or `index >= Len()`, including for empty and zero-value
  buffers. Successful observations return the element by value and `true`.
- `Len`, `Cap`, `IsEmpty`, and `IsFull` describe the current buffer state.
- `Clear` removes all elements while preserving capacity. `Snapshot` and
  `Drain` return independent FIFO slices, with `Drain` also removing the
  elements. Both return `nil` when empty. Element values are copied using Go
  assignment semantics.

`New` and `NewSync` panic for non-positive capacity. A zero-value buffer is
empty and full with zero capacity. It rejects `TryPush` and panics on `Push`.
A recovered `Push` panic leaves the buffer usable according to its zero-value
contract.

Use pointers to buffers, and avoid copying the struct after construction or
first use. Individual element operations and state queries are O(1), and
`Clear`, `Snapshot`, and `Drain` are O(n) in the number of retained elements.
Buffer storage is allocated at construction and reused. Individual element
operations, state queries, and `Clear` require no additional allocations.
Nonempty `Snapshot` and `Drain` allocate storage for the returned slice.

### Concurrent use

Each `SyncBuffer[T]` method is atomic relative to other calls on the same
instance. Observations return the state at a single point during their call,
and `Snapshot`, `Clear`, and `Drain` act on the complete sequence atomically.
Other goroutines may modify the buffer between successive calls. Use `TryPush`
for an atomic capacity check and insertion. Logical indexes observed by `At`
may shift between calls. Use `Snapshot` to obtain a consistent FIFO sequence.

```go
package main

import (
    "fmt"

    "github.com/zhunkoff/go-ext/ringbuffer"
)

func main() {
    b := ringbuffer.NewSync[int](2)
    done := make(chan struct{})
    go func() {
        defer close(done)
        b.Push(10)
        b.Push(20)
    }()
    <-done
    fmt.Println(b.At(1))   // 20 true
    fmt.Println(b.Drain()) // [10 20]
}
```

Methods may wait for internal synchronization. Empty and full buffers follow
the operation contracts without waiting for elements or free space. The time
complexities above apply once internal synchronization is acquired. Callers
must coordinate access to mutable objects referenced by stored or returned
values.

See the [`ringbuffer` design](ringbuffer/DESIGN.md) for the full contract and
guarantees.

## Synchronized value

The [`syncx`](syncx) package provides `Value[T]`, a generic container for
concurrent access to a single value of any type. Its zero value is ready to
use and initially holds the zero value of `T`. Use `NewValue` to supply an
explicit initial value.

- `Get` returns the current value, and `Set` replaces it.
- `Swap` replaces the current value atomically and returns the previous value.
- `Update` calls a function exactly once with the current value, stores its
  result, and returns the new value as one atomic read-modify-write operation.

```go
package main

import (
    "fmt"
    "sync"

    "github.com/zhunkoff/go-ext/syncx"
)

func main() {
    var counter syncx.Value[int]
    var wg sync.WaitGroup
    for i := 0; i < 4; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            counter.Update(func(current int) int { return current + 1 })
        }()
    }
    wg.Wait()
    fmt.Println(counter.Get()) // 4
}
```

Each method is atomic relative to other methods on the same instance. Calls
may wait for internal synchronization, and other goroutines may modify the
value between calls. `Update` runs its callback under an exclusive lock. The
callback must not call methods on the same instance, directly or indirectly,
including through work it waits for, because that can deadlock. A panicking
callback, including a nil callback, propagates the panic and releases the lock
without replacing the stored value. The container remains usable after recovery.

Values are stored, passed to callbacks, and returned by ordinary Go assignment.
Callers must respect the copying restrictions of `T` and synchronize access
to referenced mutable objects. Mutations of those objects persist even if an
update callback panics. Use pointers to `Value[T]` and avoid copying it after
first use. Instance methods require no additional allocations for pre-existing
values and allocation-free callbacks.

## Synchronized map

The [`syncx`](syncx) package also provides `Map[K, V]`, a generic map for
concurrent access. Its zero value is an empty, ready-to-use map with lazy
storage initialization. `NewMap` copies a supplied native map (nil is valid),
and `NewMapWithCapacity` accepts a nonnegative capacity hint. The map can
outgrow that hint, and a negative hint panics. Coordinate access to the input
map while the constructor copies it.

- `Get` observes an entry, and `Set` inserts or replaces it.
- `Delete` removes an entry and returns its previous value and presence flag.
  `Swap` inserts or replaces an entry and returns the previous value and flag.
- `GetOrSet` returns the existing value and `true`, or stores the supplied
  value and returns it and `false`. `Update` calls a function exactly once
  with the current value and presence flag, stores its result, and returns it.
- `Len` observes the exact entry count, and `Clear` atomically drops all
  entries and releases the backing storage. Both are O(1).
- `Snapshot` returns a consistent, independent, writable map, even when
  empty. `Range` visits entries in unspecified order and stops when the
  callback returns `false`. The map structure is stable during the traversal.
  Snapshot performs O(n) copy work for n entries. The traversal time of both
  operations also depends on the native map's allocated storage, which may be
  large after capacity hints or deletions. Range does not allocate a snapshot.

For example, increment a per-key counter atomically, starting with an empty map.

```go
package main

import (
    "fmt"
    "sync"

    "github.com/zhunkoff/go-ext/syncx"
)

func main() {
    var counts syncx.Map[string, int]
    var wg sync.WaitGroup
    for i := 0; i < 4; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            counts.Update("requests", func(current int, _ bool) int { return current + 1 })
        }()
    }
    wg.Wait()
    fmt.Println(counts.Get("requests")) // 4 true
}
```

Each method is atomic relative to other methods on the same instance and may
wait for synchronization. Other goroutines may modify the map between calls.
A missing key returns the zero value and `false` from `Get`, `Delete`, and
`Swap` (which also inserts the new value). Stored zero, nil, and typed-nil
values retain their presence. Key equality, hashing, and validity follow
native Go map semantics.

The `Update` callback runs under an exclusive lock, and the `Range` callback
runs under a shared read lock. Callbacks must not call any method on the same
map, directly or indirectly, including through work they wait for, because
that can deadlock. Panics from invalid keys and callbacks propagate and release
the lock. Nil callbacks panic even for empty maps. A panicking `Update` leaves
the previous entry intact or the missing key absent. The map remains usable
once the caller recovers.

Keys and values follow ordinary Go assignment semantics, including constructor
copies and snapshots. Respect their copying restrictions and synchronize
access to mutable referenced objects. Changes to referenced objects persist
even if a callback panics. Use pointers to `Map[K, V]` and avoid copying it
after first use. Read-only operations other than `Snapshot` and operations on
existing storage require no additional allocations when no map growth or
caller allocations are needed. Some Go versions allocate native map iterator
bookkeeping lazily on the first Range or after map growth.

## Pointer helpers

The [`ptr`](ptr) package provides `To[T any](value T) *T`, which returns a
non-nil pointer to a copy of a value. It works with constants, literals, and
expressions, and supports all types, including zero and nil values where valid.
The type can be inferred or specified explicitly.

`From[T any](pointer *T) T` reads a value from a pointer, returning the zero
value of `T` if the pointer is nil. A non-nil pointer is dereferenced exactly
once, so `ptr.From(ptr.To[*int](nil))` returns a nil `*int`.

`FromOr[T any](pointer *T, defaultValue T) T` reads a value from a pointer,
returning the supplied fallback if the pointer is nil. A non-nil pointer is
always dereferenced exactly once, including when it points to a zero or nil
value. The fallback argument is evaluated before the call.

`FromOrFunc[T any](pointer *T, defaultFunc func() T) T` reads a value from a
pointer with a lazy fallback. If the pointer is nil, it calls the callback
exactly once and returns its result, including zero and nil values. For a
non-nil pointer, it dereferences the pointer exactly once and skips the
callback, even when the pointed-to value is zero or nil. A nil callback is
valid for a non-nil pointer and panics for a nil pointer. Panics from an
invoked callback propagate to the caller. Function arguments themselves
follow ordinary Go argument evaluation rules.

`Equal[T comparable](a, b *T) bool` reports whether both pointers are nil
or both point to equal values. A nil pointer differs from a non-nil pointer
to the zero value. Two non-nil pointers are compared using `*a == *b`,
including ordinary pointer identity for nested pointers and unequal NaN
values even through the same pointer. On Go language versions permitting
interface-containing types to satisfy `comparable`, any panic from the
ordinary comparison of dynamic values propagates.

`EqualFunc[T any](a, b *T, equalFunc func(T, T) bool) bool` uses the same
nil-pointer semantics as `Equal` and supports any element type. If either
pointer is nil, the callback is skipped. Otherwise it is called exactly once
with `*a` and `*b` in argument order, even for the same non-nil pointer.
A nil callback is valid when either pointer is nil and panics otherwise.
Panics from an invoked callback propagate. Callback inputs are copied by
ordinary Go assignment and retain their normal reference aliasing behavior.
Callers must respect the copying restrictions of `T`.

`Clone[T any](pointer *T) *T` returns nil for a nil pointer, or a non-nil
pointer to a copy of the value. It dereferences exactly one level, including
when the inner value is nil. For non-zero-sized values, the clone has
independent storage. Pointers to distinct zero-sized values may compare
equal under Go's pointer comparison rules. The copy is shallow, so references
within the value retain their normal aliasing behavior.

`CloneFunc[T any](pointer *T, cloneFunc func(T) T) *T` uses a caller-defined
copying strategy. A nil input pointer returns nil without invoking the callback.
For a non-nil pointer, the callback is called exactly once with the pointed-to
value and a non-nil pointer to its result is returned, even for zero or nil
input or result values. A nil callback panics for a non-nil pointer, and
panics from an invoked callback propagate. The callback input and result are
copied using ordinary Go assignment semantics. The callback determines the
copy depth and whether referenced objects remain shared. Result storage and
zero-sized pointer identity follow the same rules as `Clone`.

`Map[T, R any](pointer *T, mapFunc func(T) R) *R` transforms an optional
value, potentially changing its type. A nil input pointer returns nil without
calling the callback. For a non-nil pointer, it calls the callback exactly
once and returns a non-nil pointer to its result, including zero and nil
results. A nil callback panics for a non-nil pointer, and panics from the
invoked callback propagate. Input and result values follow ordinary Go
assignment semantics, including reference aliasing, independent result
storage, and the same zero-sized pointer identity rules as `CloneFunc`.

`FlatMap[T, R any](pointer *T, mapFunc func(T) *R) *R` transforms an optional
value into an optional result. A nil input pointer returns nil without
calling the callback. Otherwise the callback is called exactly once, including
for zero or nil input values, and its result pointer is returned directly.
This preserves pointer identity and aliasing, including a nil result or a
non-nil pointer to a zero or nil value. A nil callback panics for a non-nil
pointer, and panics from the invoked callback propagate. Callback inputs
follow ordinary Go assignment semantics.

`Filter[T any](pointer *T, predicate func(T) bool) *T` retains an optional
value if its predicate returns true. A nil input pointer returns nil without
calling the predicate. Otherwise the predicate is called exactly once with
the pointed-to value, including zero and nil values. A successful filter
returns the original pointer with its identity and aliasing preserved; a
rejected value returns nil. A nil predicate panics for a non-nil pointer,
and panics from the invoked predicate propagate. The predicate input follows
ordinary Go assignment semantics.

`Coalesce[T any](pointers ...*T) *T` returns the first non-nil pointer in
argument order, or nil if the list is empty or all pointers are nil. A non-nil
pointer to a zero or nil value is eligible. The selected pointer retains its
identity and aliasing behavior. All arguments follow ordinary Go evaluation
rules; traversal stops at the first eligible pointer without dereferencing
or modifying the supplied pointers or their values. Worst-case time is O(n)
and auxiliary space is O(1) for n pointers.

`CoalesceFunc[T any](pointerFuncs ...func() *T) *T` invokes sources in
argument order, once per reached position, returning the exact first non-nil
pointer produced, including a pointer to a zero or nil value. An empty list
or all-nil results return nil. Subsequent callbacks are skipped after a
successful result or a panic. A reached nil callback panics, and panics from
invoked callbacks propagate. Callback bodies are evaluated lazily, while the
arguments themselves follow ordinary Go evaluation rules. Traversal takes
O(n) worst-case time and O(1) auxiliary space excluding callback costs.

`Compare[T Ordered](a, b *T) int` returns exactly -1, 0, or +1 depending
on whether the first pointed-to value is smaller, equivalent, or greater.
Two nil pointers are equivalent, and nil is smaller than every non-nil
pointer. `Ordered` admits all signed and unsigned integer types (including
`uintptr`), floating-point types, strings, and named types with those
underlying types. Integers and strings follow ordinary Go ordering. All NaNs
are equivalent to each other and smaller than every non-NaN, including
negative infinity. Negative and positive zero are equivalent. `Equal` uses
ordinary Go equality, under which NaN is unequal even to itself. `Compare`
returns 0 for two NaNs. The constraint and implementation support Go 1.18.

`CompareFunc[T any](a, b *T, compareFunc func(T, T) int) int` applies custom
ordering to arbitrary element types. Nil-pointer ordering follows `Compare`,
returning 0 for two nil pointers, -1 if only `a` is nil, and +1 if only `b`
is nil. The comparator is skipped whenever either pointer is nil. For two
non-nil pointers, it is invoked exactly once in argument order, even for
identical pointers. Its integer result is returned unchanged; negative, zero,
and positive results indicate smaller, equivalent, and greater values. A nil
comparator panics for two non-nil pointers, and panics from the invoked
comparator propagate. Comparator inputs follow ordinary Go assignment
semantics, including reference aliasing.

```go
package main

import (
    "bytes"
    "fmt"
    "strconv"

    "github.com/zhunkoff/go-ext/ptr"
)

func main() {
    type options struct {
        Name    *string
        Limit   *int64
        Enabled *bool
    }

    config := options{
        Name:    ptr.To("example"),
        Limit:   ptr.To[int64](10 * 2),
        Enabled: ptr.To(true),
    }
    fmt.Println(ptr.From(config.Name), ptr.From(config.Limit), ptr.From(config.Enabled)) // example 20 true
    fmt.Println(ptr.From[int](nil)) // 0
    var name *string
    fmt.Printf("%q\n", ptr.From(name)) // ""
    fmt.Println(ptr.FromOr(name, "default")) // default
    fmt.Println(ptr.FromOr(ptr.To(10), 42))  // 10
    fmt.Println(ptr.FromOr(ptr.To(0), 42))   // 0

    fallback := func() int {
        fmt.Println("computing fallback")
        return 42
    }
    fmt.Println(ptr.FromOrFunc(ptr.To(10), fallback)) // 10
    fmt.Println(ptr.FromOrFunc(ptr.To(0), fallback))  // 0
    fmt.Println(ptr.FromOrFunc[int](nil, fallback))   // computing fallback, then 42
    fmt.Println(ptr.FromOrFunc(ptr.To(10), nil))      // 10
    fmt.Println(ptr.Equal[int](nil, nil))            // true
    fmt.Println(ptr.Equal(nil, ptr.To(0)))           // false
    fmt.Println(ptr.Equal(ptr.To(1), ptr.To(1)))      // true
    fmt.Println(ptr.Equal(ptr.To(1), ptr.To(2)))      // false
    fmt.Println(ptr.EqualFunc(ptr.To([]byte{1, 2}), ptr.To([]byte{1, 2}), bytes.Equal)) // true
    fmt.Println(ptr.EqualFunc[int](nil, nil, nil))    // true
    fmt.Println(ptr.EqualFunc(nil, ptr.To(0), nil))   // false

    original := ptr.To(42)
    clone := ptr.Clone(original)
    *clone = 100
    fmt.Println(*original, *clone) // 42 100
    fmt.Println(ptr.Clone[int](nil) == nil) // true

    data := ptr.To([]int{1, 2, 3})
    copiedData := ptr.CloneFunc(data, func(v []int) []int {
        return append([]int(nil), v...)
    })
    (*copiedData)[0] = 100
    fmt.Println(*data, *copiedData) // [1 2 3] [100 2 3]
    fmt.Println(ptr.CloneFunc[int](nil, nil) == nil) // true

    fmt.Println(*ptr.Map(ptr.To(42), strconv.Itoa)) // 42
    var missing *int
    fmt.Println(ptr.Map(missing, strconv.Itoa) == nil) // true

    parse := func(s string) *int {
        n, err := strconv.Atoi(s)
        if err != nil {
            return nil
        }
        return ptr.To(n)
    }
    fmt.Println(*ptr.FlatMap(ptr.To("42"), parse)) // 42
    fmt.Println(ptr.FlatMap(ptr.To("invalid"), parse) == nil) // true
    fmt.Println(ptr.FlatMap[string, int](nil, parse) == nil) // true

    positive := func(n int) bool { return n > 0 }
    count := ptr.To(10)
    fmt.Println(ptr.Filter(count, positive) == count) // true
    fmt.Println(ptr.Filter(ptr.To(-1), positive) == nil) // true
    fmt.Println(ptr.Filter[int](nil, nil) == nil) // true

    fmt.Println(*ptr.Coalesce(nil, ptr.To(10), ptr.To(20))) // 10
    fmt.Println(*ptr.Coalesce(nil, ptr.To(0), ptr.To(20))) // 0
    fmt.Println(ptr.Coalesce[int](nil, nil) == nil) // true
    fmt.Println(ptr.Coalesce[int]() == nil) // true

    selected := ptr.CoalesceFunc(
        func() *int { return nil },
        func() *int { return ptr.To(42) },
        func() *int { return ptr.To(99) },
    )
    fmt.Println(*selected) // 42
    fmt.Println(ptr.CoalesceFunc[int]() == nil) // true

    fmt.Println(ptr.Compare[int](nil, nil)) // 0
    fmt.Println(ptr.Compare(nil, ptr.To(0))) // -1
    fmt.Println(ptr.Compare(ptr.To(0), nil)) // 1
    fmt.Println(ptr.Compare(ptr.To(1), ptr.To(2))) // -1
    fmt.Println(ptr.Compare(ptr.To(2), ptr.To(2))) // 0
    fmt.Println(ptr.Compare(ptr.To("b"), ptr.To("a"))) // 1

    byLength := func(a, b string) int { return len(a) - len(b) }
    fmt.Println(ptr.CompareFunc(nil, ptr.To(""), byLength)) // -1
    fmt.Println(ptr.CompareFunc(ptr.To("long"), ptr.To("a"), byLength)) // 3
    fmt.Println(ptr.CompareFunc[string](nil, nil, nil)) // 0
}
```

For example, `ptr.To[*int](nil)` returns a non-nil `**int` pointing to a nil
`*int`. Each call produces its own value, with pointer identity for zero-sized
values governed by Go's pointer comparison rules.

The pointer creation, extraction, and cloning helpers copy values using ordinary
Go assignment semantics. Changing the value pointed to by `To` leaves the
original variable unchanged. Changing the value returned by `From`, `FromOr`,
or `FromOrFunc` leaves the pointed-to value or fallback variable unchanged.
Replacing the value through a cloned pointer leaves the original value unchanged. References within a copied value retain
their normal aliasing behavior. Callers must respect the copying restrictions
of the type.
The compiler's escape analysis determines whether the value addressed by
`To`, `Clone`, or `CloneFunc` is allocated on the stack or heap.

## Nil detection

The [`reflectx`](reflectx) package provides `IsNil(value any) bool` for
detecting a nil interface or a typed nil held in an interface. It supports
pointers, channels, functions, maps, slices, and unsafe pointers, including
named types.

```go
package main

import (
    "fmt"

    "github.com/zhunkoff/go-ext/reflectx"
)

func main() {
    var value any = (*int)(nil)
    fmt.Println(value == nil)               // false
    fmt.Println(reflectx.IsNil(value))      // true
    fmt.Println(reflectx.IsNil(nil))        // true
    fmt.Println(reflectx.IsNil([]int(nil))) // true
    fmt.Println(reflectx.IsNil([]int{}))    // false
    fmt.Println(reflectx.IsNil(0))          // false
}
```

`IsNil` checks the immediate dynamic value of its argument. A non-nil pointer
to a nil pointer returns false. Non-nil maps and slices, including empty ones,
and all values of types that cannot be nil also return false. The function
accepts values of any type without panicking or invoking their methods.

## Generic type reflection

The [`reflectx`](reflectx) package also provides `TypeFor[T any]() reflect.Type`.
It returns the exact, non-nil reflection type of `T`, including interface
types, without requiring a value of `T`. It has the same semantics as
`reflect.TypeFor`, introduced in Go 1.22, and supports Go 1.18.

```go
package main

import (
    "fmt"
    "io"

    "github.com/zhunkoff/go-ext/reflectx"
)

func main() {
    fmt.Println(reflectx.TypeFor[int]())       // int
    fmt.Println(reflectx.TypeFor[*int]())      // *int
    fmt.Println(reflectx.TypeFor[[]string]())  // []string
    fmt.Println(reflectx.TypeFor[io.Reader]()) // io.Reader
}
```

## Type containment and traversal

The [`reflectx`](reflectx) package provides `Contains(root, target reflect.Type,
children ChildrenFunc) bool` and `ContainsType[T any](root reflect.Type,
children ChildrenFunc) bool` for finding an exact type in a static type graph.
`ChildrenFunc` is a function of type `func(reflect.Type) []reflect.Type` that
defines the immediate child types. Use `StructuralChildren` for general
structural traversal or supply a custom policy to select specific edges.

```go
package main

import (
    "fmt"
    "reflect"

    "github.com/zhunkoff/go-ext/reflectx"
)

type Model struct {
    Data map[string][]*int
}

func main() {
    root := reflect.TypeOf(Model{})
    fmt.Println(reflectx.ContainsType[int](root, reflectx.StructuralChildren))    // true
    fmt.Println(reflectx.ContainsType[string](root, reflectx.StructuralChildren)) // true
    fmt.Println(reflectx.ContainsType[bool](root, reflectx.StructuralChildren))   // false

    // Restrict traversal to the element of each pointer.
    pointersOnly := func(t reflect.Type) []reflect.Type {
        if t.Kind() == reflect.Ptr {
            return []reflect.Type{t.Elem()}
        }
        return nil
    }
    fmt.Println(reflectx.ContainsType[int](reflectx.TypeFor[**int](), pointersOnly)) // true
    fmt.Println(reflectx.ContainsType[int](root, pointersOnly))                     // false
}
```

Both searches compare exact `reflect.Type` identity, including the root. Aliases
match the original type, while separately defined named types have distinct
identities. A nil root or target returns false. A nil policy limits the search
to the root, and nil child entries are skipped.

Searches perform deterministic left-to-right depth-first traversal, visiting
each type at most once and handling cycles. The callback runs synchronously
for each distinct non-matching type. A match ends the search immediately,
without a callback for the matching type. Callback panics propagate to the
caller and terminate that search.

`StructuralChildren` returns the immediate child types in the following order.

| Kind | Children |
| --- | --- |
| Pointer, array, slice, channel | Element type, including zero-length arrays and all channel directions |
| Map | Key, then value |
| Struct | All declared fields in declaration order, including unexported and embedded fields |
| Function | Parameters, then results, in declaration order; variadic parameters yield their slice type |
| Interface | Method signature types in `reflect.Type.Method` order |
| Other kinds | None |

Nil input and types without children yield nil. Duplicate child types are
preserved. Each non-empty result is an independent slice owned by the caller.
A search treats callback-owned slices as read-only and allows the callback to
reuse its backing array on the next invocation within the search.

Concurrent and nested searches have independent traversal state. When
independent searches share a custom callback, the caller is responsible for
synchronizing its shared state and preventing mutation of returned slice memory
while a search reads it.

Structural traversal reflects the declared components of a type. It excludes
concrete method sets and synthetic underlying types. Generic type arguments
are discoverable when they appear in the exposed structure of an instantiated
type. Interface traversal exposes the combined method set, so an embedded
interface's identity may be unavailable. Concrete implementations, dynamic
values, and constraint-only interfaces are outside the static type graph.

## Compatibility

The module path is `github.com/zhunkoff/go-ext`, and the minimum supported Go
version is 1.18. The implementation uses only the Go standard library.

## Development

Run the following checks from the repository root with a current Go toolchain.

```sh
go test ./...
go test -race ./...
go vet ./...
go mod tidy -diff
```

Run the synchronized value method benchmarks and the comparison of Mutex,
RWMutex, and atomic.Value on the same machine and Go toolchain.

```sh
go test ./syncx -run='^$' -bench='^BenchmarkValueOperations$' -benchmem -benchtime=200000x -count=3 -cpu=1
go test ./syncx -run='^$' -bench='^BenchmarkValueComparison$' -benchmem -benchtime=200000x -count=3 -cpu=1,8
```

The comparison uses one and eight workers with read-only, write-only, and
90% read / 10% write workloads.

Run the synchronized map method benchmarks and comparison with one and eight
workers on the same machine and toolchain. The comparison covers reads,
overwrites, mixed access, and delete/reinsert pairs across the same keys,
values, and initial states for Mutex, RWMutex, and sync.Map.
The method benchmarks include traversal of maps with one live entry in compact
storage and in storage retained after inserting and deleting many entries.
First traversal costs are also measured against native map iteration.

```sh
go test ./syncx -run='^$' -bench='^BenchmarkMapOperations$' -benchmem -benchtime=1000x -count=2 -cpu=1
go test ./syncx -run='^$' -bench='^BenchmarkMapComparison$' -benchmem -benchtime=200000x -count=2 -cpu=1,8
```

## License

Released under the [MIT License](LICENSE).
