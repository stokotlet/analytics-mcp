package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	dateLayout = "2006-01-02"

	// maxRangeDays is the longest range count_events accepts, counting both
	// from and to.
	maxRangeDays = 31
)

// countEventsInput is the input of count_events. No field has omitempty, so
// the SDK advertises all three as required and rejects calls that omit one.
type countEventsInput struct {
	EventType string `json:"event_type" jsonschema:"the event type to count, matched exactly (case-sensitive)"`
	From      string `json:"from" jsonschema:"first day of the range as YYYY-MM-DD (UTC, inclusive)"`
	To        string `json:"to" jsonschema:"last day of the range as YYYY-MM-DD (UTC, inclusive)"`
}

type countEventsOutput struct {
	Count int `json:"count" jsonschema:"number of matching events"`
}

// addCountEventsTool registers count_events on server, counting over events.
func addCountEventsTool(server *mcp.Server, events []Event) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "count_events",
		Description: countEventsDescription(events),
	}, countEventsHandler(events))
}

// countEventsDescription describes the tool, listing the event types and date
// window found in events so the description cannot drift from the data.
func countEventsDescription(events []Event) string {
	desc := fmt.Sprintf("Count how many analytics events of one type happened between two dates, "+
		"including both dates. Dates are YYYY-MM-DD, in UTC. A range may cover at most %d days. "+
		"An unknown event type returns 0.", maxRangeDays)
	if len(events) == 0 {
		return desc + " There are no events."
	}
	var types []string
	first, last := events[0].At, events[0].At
	for _, e := range events {
		if !slices.Contains(types, e.Type) {
			types = append(types, e.Type)
		}
		if e.At.Before(first) {
			first = e.At
		}
		if e.At.After(last) {
			last = e.At
		}
	}
	slices.Sort(types)
	return fmt.Sprintf("%s Available event types: %s. Demo data covers %s to %s; dates outside that window return 0.",
		desc, strings.Join(types, ", "), first.Format(dateLayout), last.Format(dateLayout))
}

func countEventsHandler(events []Event) mcp.ToolHandlerFor[countEventsInput, countEventsOutput] {
	return func(_ context.Context, _ *mcp.CallToolRequest, in countEventsInput) (*mcp.CallToolResult, countEventsOutput, error) {
		start, end, err := validateInput(in)
		if err != nil {
			return nil, countEventsOutput{}, fmt.Errorf("invalid count_events input: %w", err)
		}
		return nil, countEventsOutput{Count: countEvents(events, in.EventType, start, end)}, nil
	}
}

// validateInput checks, in order, that no input is empty, that both dates are
// YYYY-MM-DD calendar dates, that from is not after to, and that the range
// covers at most maxRangeDays days. It returns the half-open interval
// [start, end) covering from through to.
func validateInput(in countEventsInput) (start, end time.Time, err error) {
	var empty []string
	for _, f := range []struct{ name, value string }{
		{"event_type", in.EventType},
		{"from", in.From},
		{"to", in.To},
	} {
		if f.value == "" {
			empty = append(empty, f.name)
		}
	}
	if len(empty) > 0 {
		return time.Time{}, time.Time{}, fmt.Errorf("missing required input: %s", strings.Join(empty, ", "))
	}

	from, errFrom := parseDate("from", in.From)
	to, errTo := parseDate("to", in.To)
	if err := errors.Join(errFrom, errTo); err != nil {
		return time.Time{}, time.Time{}, err
	}
	if from.After(to) {
		return time.Time{}, time.Time{}, fmt.Errorf("from (%s) must not be after to (%s)", in.From, in.To)
	}
	// Both dates are UTC midnights, so the difference is a whole number of
	// days; + 1 counts both ends. Unix seconds are used rather than to.Sub,
	// whose Duration saturates after about 292 years and would misreport the
	// length of a very wide range.
	if days := int((to.Unix()-from.Unix())/(24*60*60)) + 1; days > maxRangeDays {
		return time.Time{}, time.Time{}, fmt.Errorf("date range %s to %s covers %d days; the maximum is %d days",
			in.From, in.To, days, maxRangeDays)
	}
	return from, to.AddDate(0, 0, 1), nil
}

// parseDate parses a YYYY-MM-DD calendar date. Its error is meant for the
// client, so it deliberately leaves out time.Parse's detail, which quotes Go's
// reference layout and reads as noise to an agent.
func parseDate(name, value string) (time.Time, error) {
	t, err := time.Parse(dateLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s must be a real calendar date in YYYY-MM-DD format, got %q", name, value)
	}
	return t, nil
}
