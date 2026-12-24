# go-ext

[![Go Reference](https://pkg.go.dev/badge/github.com/zhunkoff/go-ext/ringbuffer.svg)](https://pkg.go.dev/github.com/zhunkoff/go-ext/ringbuffer)

A collection of reusable Go utilities and generic data structures that
complement the standard library.

## Overview

`go-ext` aims to provide small, independent packages with clear APIs and
minimal dependencies for use in Go applications and libraries.

## Installation

Run the following command from your Go module to install the latest released
version of `ringbuffer` or `syncx`.

```sh
go get github.com/zhunkoff/go-ext/ringbuffer
go get github.com/zhunkoff/go-ext/syncx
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

## License

Released under the [MIT License](LICENSE).
