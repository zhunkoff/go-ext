# go-ext

[![Go Reference](https://pkg.go.dev/badge/github.com/zhunkoff/go-ext/ringbuffer.svg)](https://pkg.go.dev/github.com/zhunkoff/go-ext/ringbuffer)

A collection of reusable Go utilities and generic data structures that
complement the standard library.

## Overview

`go-ext` aims to provide small, independent packages with clear APIs and
minimal dependencies for use in Go applications and libraries.

## Installation

Run the following command from your Go module to install the latest released
version of `ringbuffer`.

```sh
go get github.com/zhunkoff/go-ext/ringbuffer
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

## License

Released under the [MIT License](LICENSE).
