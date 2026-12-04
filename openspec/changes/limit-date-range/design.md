# Design

## Context

Input checks live in `validateInput` in `tool.go`. It checks for empty inputs, then parses both dates, then rejects `from` after `to`, and returns the half-open range `[from, to + 1 day)`. Both parsed dates are UTC midnights. No existing test, README example or spec scenario uses a range longer than 31 days, and the existing October scenario (`2026-10-01` through `2026-10-31`) is exactly 31 days.

## Goals / Non-Goals

**Goals:** add the limit as one more step at the end of the existing checks, and keep every current message unchanged.
**Non-Goals:** a configurable limit, or any change to counting.

## Decisions

- **Counting days.** `days := int(to.Sub(from)/(24*time.Hour)) + 1`. Both dates are UTC midnights, so the difference is a whole number of days. The `+ 1` counts both ends, so `2026-10-01` through `2026-10-31` is 31 days. A named constant, `maxRangeDays = 31`, holds the limit. *Alternative:* `to.After(from.AddDate(0, 0, maxRangeDays-1))` would avoid the division, but the message needs the actual length anyway.
- **Order.** The length check runs after the `from`-after-`to` check, so a reversed range keeps its existing error and never reports a negative length.
- **Message.** `date range 2026-10-01 to 2026-11-01 covers 32 days; the maximum is 31 days`. It shows the length the client asked for and the limit, so an agent can split the question without guessing. Like the other validation errors, the handler prefixes it with `invalid count_events input: `.
- **Description.** `countEventsDescription` appends `A range may cover at most 31 days.`, built from `maxRangeDays`, so the text can't drift from the check.

## Risks / Trade-offs

- [A client that relied on long ranges now gets an error] → The demo data spans 30 days, so no demo question needs more than one call. The error says how to fix the call.
