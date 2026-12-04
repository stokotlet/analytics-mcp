# Design

## Context

Greenfield: the repository has only `go.mod` (Go 1.26.5). The official MCP Go SDK, `github.com/modelcontextprotocol/go-sdk` v1.6.0, is already in the local module cache. Its typed `mcp.AddTool` derives the input schema from a struct, where fields without `omitempty` are required. It rejects arguments missing those fields before the handler runs, with a tool error that names them, and it turns errors the handler returns into tool error results.

## Goals / Non-Goals

**Goals:** a single `package main` small enough to read in one sitting, with every spec scenario covered by a test.
**Non-Goals:** reusable packages, a storage interface, or configuration flags.

## Decisions

- **Layout.** `main.go` holds the server and stdio wiring, `events.go` holds the demo data and counting, and `tool.go` holds the input and output types, validation and handler. A single package keeps the change small. Split it into packages when a second tool arrives.
- **Demo data.** `demoEvents()` builds the set from a fixed formula with no randomness and no clock. For each day `d` in November 2026 it creates `20 + d%7` `page_view`, `2 + d%3` `signup` and `1 + d%2` `purchase` events, at evenly spaced UTC times starting 00:00:00Z. That gives totals of 687, 90 and 45, which the tests pin. A literal list was rejected because it would be long, hard to review, and would need its totals computed by hand.
- **Counting.** `countEvents(events, type, start, end)` scans the slice and counts matches with `start <= at < end`, where `start` is `from` 00:00Z and `end` is `to` + 1 day at 00:00Z. A half-open range makes "inclusive" exact at the edges. A linear scan of under a thousand events needs no index.
- **Description from data.** The tool description is built from `demoEvents()`: the sorted distinct types and the first and last dates. It therefore can't fall out of step with the data.
- **Validation.** The SDK rejects absent fields. The handler then collects empty-string inputs, checks dates with `time.Parse("2006-01-02", …)` (which rejects `2026-02-30`), and checks that `from` is not after `to`, in that order and before counting. Messages name the field, as in `to must be a date in YYYY-MM-DD format, got "2026-02-30"`.
- **Errors.** The handler returns `fmt.Errorf`-wrapped errors, which the SDK reports as tool errors. Nothing panics, and nothing but the SDK writes to stdout.
- **Tests.** Table-driven tests call `countEvents` directly with fixture events. Tool tests use an `mcp.Client` connected through `mcp.NewInMemoryTransports`. One integration test builds the binary and calls it through `mcp.CommandTransport`, to prove stdio works.

## Risks / Trade-offs

- [The fixed November 2026 window ages, so "this week" questions return 0] → The description states the window so agents know it.
- [The SDK words the message for absent fields] → Tests assert only that it contains the field name.
