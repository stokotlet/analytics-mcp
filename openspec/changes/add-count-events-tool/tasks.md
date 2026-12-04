# Tasks

## 1. Setup

- [x] 1.1 Add `github.com/modelcontextprotocol/go-sdk@v1.6.0` with `go get`, add a stub `main.go`, and verify `go build ./...` and `go vet ./...` succeed

## 2. Demo events and counting

- [x] 2.1 Implement `demoEvents()` in `events.go` from the formula in design.md, and verify with a test that pins the November totals (`page_view` 687, `signup` 90, `purchase` 45), finds no event outside 2026-11-01..2026-11-30 UTC, and finds every type on every day
- [x] 2.2 Implement `countEvents` over the half-open range, and verify with a table-driven test on fixture events: the boundary seconds from the spec give 2, a single-day range works, `Signup` and an unknown type give 0, and other types are not counted

## 3. count_events tool

- [x] 3.1 Define the input struct (three required strings) and the output struct (`count`), build the description from the demo data, and register the tool. Verify with an in-memory client test that the tool list has only `count_events` with the three required inputs, and that its description contains the three types, `2026-11-01`, `2026-11-30` and `YYYY-MM-DD`
- [x] 3.2 Implement validation and the handler as described in design.md. Verify with table-driven in-memory client tests: a missing `from` and an empty `event_type` give errors naming the field, `2026-02-30` and `2026/11/01` give errors naming the field and `YYYY-MM-DD`, a reversed range gives an error with both dates, the next call after an error succeeds, and `signup` over November returns `{"count": 90}`

## 4. Server and docs

- [x] 4.1 Wire `main.go` to run the server named `analytics-mcp` over stdio, with a signal-cancelled context and errors to stderr. Verify that an integration test which builds the binary and calls it through `mcp.CommandTransport` gets `count` 45 for `purchase` over November and 0 for `signup` over October
- [x] 4.2 Write `README.md` covering how to build and run, an example MCP client config, and the tool's inputs, errors and demo data. Verify that the documented build command produces a binary that the example config can launch

## 5. Final checks

- [x] 5.1 Run `go vet ./...`, `go test ./...` and `openspec validate add-count-events-tool --strict`, and verify all pass and every spec scenario maps to a passing test

## Workflow follow-up

- Archive the change with `openspec-archive-change` once it is implemented and reviewed.
