# Proposal

## Why

The repository has no server yet, so AI agents cannot ask it anything. A single `count_events` tool over fixed demo data is the smallest slice that proves the whole MCP path end to end.

## What Changes

- Add a Go MCP server that runs over stdio and exposes one tool, `count_events`.
- `count_events` takes `event_type`, `from` and `to` (dates as `YYYY-MM-DD`). It returns how many events of that type happened from `from` through `to`, counting both days.
- The tool's description lists the available event types (`page_view`, `signup`, `purchase`) and the demo date window (2026-11-01 to 2026-11-30).
- Demo events are fixed and held in memory. They are the same on every start.
- An unknown event type returns a count of 0.
- Missing inputs, invalid dates, or `from` after `to` return a clear tool error.

Assumptions (the request was silent on these):

- Days are UTC calendar days.
- Event types match exactly and are case-sensitive.
- An empty-string input counts as missing.

### Out of scope

- Databases and any persistence; events exist only in memory.
- Authentication and HTTP or any transport other than stdio.
- Other tools, and writing or loading events.

## Capabilities

### New Capabilities

- `event-counting`: the `count_events` tool, meaning its advertised inputs and description, the demo events it counts over, and its counting and error behavior.

### Modified Capabilities

None.

## Impact

- **Code**: the first Go code in the repository, consisting of a server entry point, demo events with counting, and the tool handler, plus tests.
- **Dependencies**: adds `github.com/modelcontextprotocol/go-sdk`.
- **Clients**: MCP clients launch the binary as a stdio server and see `count_events` in their tool list.
