# Repository guidance

`go-ext` is an independent Go library maintained at
`github.com/zhunkoff/go-ext`. It aims to provide reusable utilities and generic
data structures that complement the Go standard library. The module path is
`github.com/zhunkoff/go-ext`. The first package is `ringbuffer`, with its
public contract and verification requirements defined in
[`ringbuffer/DESIGN.md`](ringbuffer/DESIGN.md).

Read `AGENTS.local.md` at the repository root if it exists. Keep
machine-specific instructions there. Git ignores that file.

## Design and implementation

- Treat planned capabilities in the README as goals until their contracts are
  agreed. Distinguish design proposals and unresolved questions from supported
  behavior.
- Prefer small, independent packages, a small public API, and the Go standard
  library. Avoid unnecessary dependencies and abstractions.
- Document exported types and functions in English. Keep public behavior,
  examples, and the README consistent with the implementation.
- Define the semantics of buffer capacity, insertion, retrieval, empty and full
  states, and concurrency guarantees explicitly before relying on them.
  Consider zero values, invalid capacities, and releasing references to removed
  elements.
- Keep changes focused and preserve documented public API contracts. Document
  changes affecting compatibility, including changes to the minimum Go version.

## Issues and pull requests

- Write issue and PR titles, descriptions, and public repository documentation
  in English by default. Use another language when the user requests it.
- Read and follow the relevant [task form](.github/ISSUE_TEMPLATE/task.yml),
  [bug report form](.github/ISSUE_TEMPLATE/bug_report.yml), or
  [pull request template](.github/pull_request_template.md), including when
  creating an issue or PR through a CLI or API.
- Check existing issues for duplicates. Describe the goal, agreed scope,
  verifiable acceptance criteria, and any open design questions.
- Prefer the official `gh` CLI for GitHub operations. Verify the repository from
  its remote and use `--repo zhunkoff/go-ext` where supported.
- Describe the resulting behavior and validation in pull requests. Use
  `Closes #N` when the PR completes an issue or `Refs #N` for partial work.
- Read back newly created or updated GitHub issues and PRs to verify the result.

## Verification

Run `gofmt` on changed Go files. Use the standard Go development commands from
the repository root with a current Go toolchain.

```sh
go test ./...
go test -race ./...
go vet ./...
go mod tidy -diff
```

- Use focused tests for exported behavior, boundary conditions, errors, and
  concurrent access. Cover transitions between empty and full buffer states
  and operations that wrap around the end of the buffer.
- Use benchmarks when evaluating overhead or performance-sensitive changes,
  including allocations and concurrent access where applicable.
- Check documentation links, examples, and correspondence with the public API.
- Report checks actually performed and their results. Identify environment
  failures and checks that remain pending.

## Repository hygiene and license

- Keep credentials, private configuration, local agent notes, editor files,
  generated binaries, coverage outputs, profiles, and scratch files out of Git.
  Use the ignored `.local/` directory for local scratch work.
- Preserve attribution to Sergey Zhunkov and the [MIT License](LICENSE).
