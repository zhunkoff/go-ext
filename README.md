# go-ext

A collection of reusable Go utilities and generic data structures that
complement the standard library.

## Overview

`go-ext` aims to provide small, independent packages with clear APIs and
minimal dependencies for use in Go applications and libraries.

## Ring buffer

The [`ringbuffer`](ringbuffer) package provides a generic, fixed-capacity
`Buffer[T]` for bounded FIFO queues and retaining the most recent events.
It supports any positive capacity, including capacities that are not powers
of two.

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
    fmt.Println(b.Pop())       // 20 true
    fmt.Println(b.Drain())     // [30]
}
```

- `TryPush` rejects an insertion when the buffer is full. `Push` overwrites and
  returns the oldest element when full.
- `Pop` removes the oldest element, and `Peek` observes it. Both report whether
  an element was present.
- `Len`, `Cap`, `IsEmpty`, and `IsFull` describe the current buffer state.
- `Clear` removes all elements while preserving capacity. `Snapshot` and
  `Drain` return independent FIFO slices, with `Drain` also removing the
  elements. Both return `nil` when empty. Element values are copied using Go
  assignment semantics.

`New` panics for non-positive capacity. A zero-value `Buffer[T]` is empty and
full with zero capacity. It rejects `TryPush` and panics on `Push`.

Use `Buffer[T]` from a single goroutine or with external synchronization.
Use pointers to buffers, and avoid copying the struct after construction or
first use. Individual element operations and state queries are O(1), and
`Clear`, `Snapshot`, and `Drain` are O(n) in the number of retained elements.
Buffer storage is allocated at construction and reused. Individual element
operations, state queries, and `Clear` require no additional allocations.
Nonempty `Snapshot` and `Drain` allocate storage for the returned slice.

## Project status

The concurrent `SyncBuffer[T]` is planned as the next implementation in the
[`ringbuffer` design](DESIGN.md).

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
