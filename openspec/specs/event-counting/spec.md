# event-counting Specification

## Purpose

Lets an MCP client ask how many analytics events of one type happened over a range of days, through a single `count_events` tool.

## Requirements

### Requirement: Advertise the count_events tool
The server SHALL advertise exactly one tool, `count_events`, with required string inputs `event_type`, `from` and `to`. The tool description SHALL list the available event types and the demo date window, and SHALL state that dates use `YYYY-MM-DD`.

#### Scenario: Client lists tools
- **WHEN** an MCP client lists the server's tools
- **THEN** the list contains exactly one tool, `count_events`, with `event_type`, `from` and `to` as required inputs
- **AND** its description names `page_view`, `signup` and `purchase`, the dates `2026-11-01` and `2026-11-30`, and the format `YYYY-MM-DD`

### Requirement: Serve fixed demo events
The server SHALL count over a fixed set of demo events of types `page_view`, `signup` and `purchase`, all dated within 2026-11-01 through 2026-11-30 (UTC), with at least one event of each type on every day in that window. The set SHALL be identical on every start.

#### Scenario: Each type has events on every demo day
- **WHEN** the client calls `count_events` for `page_view`, `signup` or `purchase` with `from` and `to` both set to any single day in November 2026
- **THEN** the result is a success with a `count` greater than 0

#### Scenario: No events outside the demo window
- **WHEN** the client calls `count_events` with `event_type` `signup`, `from` `2026-10-01` and `to` `2026-10-31`
- **THEN** the result is a success with `count` 0

### Requirement: Count events of one type over an inclusive date range
The `count_events` tool SHALL return, in a field named `count`, the number of events whose type equals `event_type` exactly (case-sensitive) and whose UTC day falls from `from` through `to`, including both days. An event type with no events SHALL give `count` 0, not an error.

#### Scenario: Both boundary days are included
- **GIVEN** `signup` events at 2026-11-02T00:00:00Z, 2026-11-05T23:59:59Z and 2026-11-06T00:00:00Z
- **WHEN** the client calls `count_events` with `event_type` `signup`, `from` `2026-11-02` and `to` `2026-11-05`
- **THEN** the result is a success with `count` 2

#### Scenario: Unknown event type
- **WHEN** the client calls `count_events` with `event_type` `no_such_event`, `from` `2026-11-01` and `to` `2026-11-30`
- **THEN** the result is a success with `count` 0

#### Scenario: Type differing only in case
- **WHEN** the client calls `count_events` with `event_type` `Signup`, `from` `2026-11-01` and `to` `2026-11-30`
- **THEN** the result is a success with `count` 0

### Requirement: Reject invalid input with a clear error
The `count_events` tool SHALL return a tool error result, and no count, when an input is missing or empty, when `from` or `to` is not a real calendar date in `YYYY-MM-DD` form, when `from` is after `to`, or when the range covers more than 31 days, counting both `from` and `to`. The message SHALL name the offending input, both dates for a reversed range, or the 31-day maximum for a range that is too long. The server SHALL keep serving later calls.

#### Scenario: Missing input
- **WHEN** the client calls `count_events` with `event_type` `signup` and `to` `2026-11-30`, but no `from`
- **THEN** the call returns a tool error result whose message names `from`

#### Scenario: Invalid date
- **WHEN** the client calls `count_events` with `event_type` `signup`, `from` `2026-11-01` and `to` `2026-02-30`
- **THEN** the call returns a tool error result whose message names `to` and `YYYY-MM-DD`

#### Scenario: From after to
- **WHEN** the client calls `count_events` with `event_type` `signup`, `from` `2026-11-10` and `to` `2026-11-01`
- **THEN** the call returns a tool error result saying `from` must not be after `to`, including both dates

#### Scenario: Range longer than 31 days
- **WHEN** the client calls `count_events` with `event_type` `signup`, `from` `2026-10-01` and `to` `2026-11-01`, a range of 32 days
- **THEN** the call returns a tool error result whose message says the maximum is 31 days

#### Scenario: Range of exactly 31 days
- **WHEN** the client calls `count_events` with `event_type` `signup`, `from` `2026-10-01` and `to` `2026-10-31`, a range of 31 days
- **THEN** the result is a success with a `count`
