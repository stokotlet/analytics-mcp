# Spec Delta

## MODIFIED Requirements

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
