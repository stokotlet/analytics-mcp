# Proposal

## Why

`count_events` currently accepts a date range of any length. Capping it at 31 days keeps every query to at most a month, and gives agents a clear, documented limit instead of an open-ended one.

## What Changes

- **BREAKING**: `count_events` returns a tool error when the range from `from` through `to` covers more than 31 days. Before this change, such calls returned a count.
- The error message states that the maximum is 31 days.
- A range of exactly 31 days, such as `2026-10-01` through `2026-10-31`, is still allowed.
- Days are counted the same way the tool already counts events: `from` and `to` are both included, so `2026-11-01` through `2026-11-01` is 1 day.
- The limit is checked after the existing checks. A reversed range still gets the existing "`from` must not be after `to`" error, not the length error.
- The tool description also mentions the 31-day maximum, so agents can split longer questions before calling.

Assumption (the request did not say how to count): "31 days" counts both end dates, which is how the tool already treats a range. Under that reading, `2026-10-01` through `2026-11-01` is 32 days and is rejected.

### Out of scope

- Making the maximum configurable.
- Splitting long ranges automatically, or returning partial counts.
- Any change to how events are counted within an allowed range.
- New tools or capabilities.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `event-counting`: the "Reject invalid input with a clear error" requirement adds a 31-day maximum on the range length, with an error that states the maximum.

## Impact

- **Code**: input validation and the tool description in `tool.go`, plus their tests in `tool_test.go`. Counting and the demo data are unchanged.
- **Docs**: `README.md` lists the new error.
- **Clients**: calls with ranges over 31 days now fail with a tool error. The demo data spans 30 days, so every demo question still fits in one call.
