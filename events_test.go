package main

import (
	"slices"
	"testing"
	"time"
)

func utc(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestDemoEventsTotals(t *testing.T) {
	events := demoEvents()
	tests := []struct {
		eventType string
		want      int
	}{
		{"page_view", 687},
		{"signup", 90},
		{"purchase", 45},
	}
	for _, tt := range tests {
		t.Run(tt.eventType, func(t *testing.T) {
			got := 0
			for _, e := range events {
				if e.Type == tt.eventType {
					got++
				}
			}
			if got != tt.want {
				t.Errorf("total %s events = %d, want %d", tt.eventType, got, tt.want)
			}
		})
	}
	if want := 687 + 90 + 45; len(events) != want {
		t.Errorf("len(demoEvents()) = %d, want %d (unexpected event types?)", len(events), want)
	}
}

func TestDemoEventsWindow(t *testing.T) {
	start := utc("2026-11-01T00:00:00Z")
	end := utc("2026-12-01T00:00:00Z")
	for _, e := range demoEvents() {
		if e.At.Before(start) || !e.At.Before(end) {
			t.Errorf("event %s at %s is outside 2026-11-01..2026-11-30 UTC", e.Type, e.At.Format(time.RFC3339))
		}
		if e.At.Location() != time.UTC {
			t.Errorf("event %s at %s is not in UTC", e.Type, e.At)
		}
	}
}

func TestDemoEventsEveryTypeEveryDay(t *testing.T) {
	seen := map[string]map[int]bool{}
	for _, e := range demoEvents() {
		if seen[e.Type] == nil {
			seen[e.Type] = map[int]bool{}
		}
		seen[e.Type][e.At.Day()] = true
	}
	for _, eventType := range []string{"page_view", "signup", "purchase"} {
		for day := 1; day <= 30; day++ {
			if !seen[eventType][day] {
				t.Errorf("no %s event on 2026-11-%02d", eventType, day)
			}
		}
	}
}

func TestDemoEventsDeterministic(t *testing.T) {
	a, b := demoEvents(), demoEvents()
	if !slices.EqualFunc(a, b, func(x, y Event) bool { return x.Type == y.Type && x.At.Equal(y.At) }) {
		t.Error("demoEvents() returned different events on two calls")
	}
}

func TestCountEvents(t *testing.T) {
	fixture := []Event{
		{"signup", utc("2026-11-02T00:00:00Z")},
		{"signup", utc("2026-11-05T23:59:59Z")},
		{"signup", utc("2026-11-06T00:00:00Z")},
		{"page_view", utc("2026-11-03T12:00:00Z")},
		{"purchase", utc("2026-11-10T08:00:00Z")},
		{"purchase", utc("2026-11-11T08:00:00Z")},
	}
	tests := []struct {
		name       string
		eventType  string
		start, end string
		want       int
	}{
		{"both boundary days included", "signup", "2026-11-02T00:00:00Z", "2026-11-06T00:00:00Z", 2},
		{"single day", "purchase", "2026-11-10T00:00:00Z", "2026-11-11T00:00:00Z", 1},
		{"other types not counted", "page_view", "2026-11-01T00:00:00Z", "2026-12-01T00:00:00Z", 1},
		{"type differing only in case", "Signup", "2026-11-01T00:00:00Z", "2026-12-01T00:00:00Z", 0},
		{"unknown type", "no_such_event", "2026-11-01T00:00:00Z", "2026-12-01T00:00:00Z", 0},
		{"no events in range", "signup", "2026-10-01T00:00:00Z", "2026-11-01T00:00:00Z", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countEvents(fixture, tt.eventType, utc(tt.start), utc(tt.end))
			if got != tt.want {
				t.Errorf("countEvents(%q, %s, %s) = %d, want %d", tt.eventType, tt.start, tt.end, got, tt.want)
			}
		})
	}
}
