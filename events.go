package main

import "time"

// Event is a single analytics event.
type Event struct {
	Type string
	At   time.Time
}

// The demo window: every day of November 2026, in UTC.
var (
	demoFirstDay = time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)
	demoLastDay  = time.Date(2026, time.November, 30, 0, 0, 0, 0, time.UTC)
)

// demoEvents returns the fixed demo event set. It uses no randomness and no
// clock, so it is identical on every call. For each day d of the window it
// creates 20+d%7 page_view, 2+d%3 signup and 1+d%2 purchase events.
func demoEvents() []Event {
	var events []Event
	for day := demoFirstDay; !day.After(demoLastDay); day = day.AddDate(0, 0, 1) {
		d := day.Day()
		events = appendDay(events, day, "page_view", 20+d%7)
		events = appendDay(events, day, "signup", 2+d%3)
		events = appendDay(events, day, "purchase", 1+d%2)
	}
	return events
}

// appendDay appends n events of one type, spaced evenly across day starting
// at 00:00:00.
func appendDay(events []Event, day time.Time, eventType string, n int) []Event {
	const secondsPerDay = 24 * 60 * 60
	for i := range n {
		at := day.Add(time.Duration(i*secondsPerDay/n) * time.Second)
		events = append(events, Event{Type: eventType, At: at})
	}
	return events
}

// countEvents returns how many events have exactly the given type and
// happened in the half-open interval [start, end).
func countEvents(events []Event, eventType string, start, end time.Time) int {
	n := 0
	for _, e := range events {
		if e.Type == eventType && !e.At.Before(start) && e.At.Before(end) {
			n++
		}
	}
	return n
}
