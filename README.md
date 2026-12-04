# analytics-mcp

A small [MCP](https://modelcontextprotocol.io) server in Go that lets AI agents count analytics events. It speaks MCP over stdio and exposes one tool, `count_events`, over a fixed set of demo events held in memory.

## Build and run

Requires Go 1.26 or later.

```sh
go build -o analytics-mcp .
```

MCP clients start the binary themselves and talk to it over stdin and stdout. It takes no flags or arguments. Running it by hand just waits for MCP messages on stdin. Stop it with Ctrl-C.

## Connect a client

Most MCP clients take a config entry like this. Use the absolute path to the binary you built:

```json
{
  "mcpServers": {
    "analytics": {
      "command": "/absolute/path/to/analytics-mcp"
    }
  }
}
```

For Claude Code:

```sh
claude mcp add analytics -- /absolute/path/to/analytics-mcp
```

## The `count_events` tool

Returns how many events of one type happened between two dates, including both dates. A range may cover at most 31 days.

| Input | Required | Format |
|---|---|---|
| `event_type` | yes | Event type, matched exactly and case-sensitive |
| `from` | yes | First day, `YYYY-MM-DD` (UTC) |
| `to` | yes | Last day, `YYYY-MM-DD` (UTC) |

The result is `{"count": N}`. For example, `{"event_type": "signup", "from": "2026-11-01", "to": "2026-11-30"}` returns `{"count": 90}`.

These cases return `count` 0, not an error:

- an event type that has no events, such as `no_such_event` or `Signup`
- a date range outside the demo window

These cases return a tool error that names the problem:

- a missing or empty input
- a date that is not a real `YYYY-MM-DD` calendar date, such as `2026/11/01` or `2026-02-30`
- `from` later than `to`
- a range longer than 31 days, counting both `from` and `to`. For example, `2026-10-01` to `2026-11-01` returns `date range 2026-10-01 to 2026-11-01 covers 32 days; the maximum is 31 days`, while `2026-10-01` to `2026-10-31` (exactly 31 days) is allowed

## Demo data

The events are generated from a fixed formula, so they are identical on every start and nothing is persisted. Every type has events on every day from 2026-11-01 to 2026-11-30 (UTC), and there are none outside that window.

| Event type | Events in November 2026 |
|---|---|
| `page_view` | 687 |
| `signup` | 90 |
| `purchase` | 45 |

## Tests

```sh
go test ./...
```

`go test -short ./...` skips the test that builds the binary and drives it over stdio.

## Development

This project is developed spec-first with [OpenSpec](https://github.com/Fission-AI/OpenSpec).

- `openspec/specs/` describes how the server behaves now.
- `openspec/changes/archive/` holds every completed change: its proposal, design, tasks and spec delta.
- `openspec/config.yaml` holds the project context and rules for the AI agent.

To make a change: `/openspec-propose`, review the plan, `/openspec-apply-change`, then `/openspec-archive-change`.
Validate specs with `openspec validate --all --strict`.
