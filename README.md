# go-ext

A collection of reusable Go utilities and generic data structures that
complement the standard library.

## Overview

`go-ext` aims to provide small, independent packages with clear APIs and
minimal dependencies for use in Go applications and libraries.

The first planned package is `ringbuffer`, which will provide:

- A generic, fixed-capacity circular buffer.
- A generic circular buffer safe for concurrent use by multiple goroutines.

Typical use cases include bounded queues and retaining a fixed number of
recent events.

## Project status

The project is in the initial design stage. The public API, behavior at
capacity, and concurrency guarantees will be specified before implementation.

The module path is `github.com/zhunkoff/go-ext`. The initial Go version in
`go.mod` is 1.18, the first version with generics. The minimum supported
version will be confirmed during implementation and compatibility testing.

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
