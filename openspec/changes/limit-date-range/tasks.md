# Tasks

## 1. Range limit

- [ ] 1.1 Add `maxRangeDays = 31` and the length check at the end of `validateInput` in `tool.go`, as described in design.md. Verify with new rows in `TestCallCountEvents`: `2026-10-01` to `2026-11-01` gives a tool error containing `32 days` and `the maximum is 31 days`, `2026-10-01` to `2026-10-31` succeeds, and the existing reversed-range rows still get the "must not be after" error
- [ ] 1.2 Append the 31-day maximum to `countEventsDescription`, built from `maxRangeDays`, and verify that `TestListTools` checks that the description contains `31 days`

## 2. Docs

- [ ] 2.1 Add the over-31-days case to the error list in `README.md`, and verify the wording matches the message the server returns for `2026-10-01` to `2026-11-01`

## 3. Final checks

- [ ] 3.1 Run `go vet ./...`, `go test ./...` and `openspec validate limit-date-range --strict`, and verify all pass and both new spec scenarios map to passing tests

## Workflow follow-up

- Archive the change with `openspec-archive-change` to merge the modified requirement into `openspec/specs/event-counting/spec.md`.
