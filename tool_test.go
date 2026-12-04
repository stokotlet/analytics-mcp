package main

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// connect starts a server over events and returns a client session to it,
// connected through in-memory transports.
func connect(t *testing.T, events []Event) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ss, err := newServer(events).Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0"}, nil)
	cs, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func callCountEvents(t *testing.T, cs *mcp.ClientSession, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "count_events", Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%v) returned a protocol error: %v", args, err)
	}
	return res
}

func resultText(res *mcp.CallToolResult) string {
	var parts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func resultCount(t *testing.T, res *mcp.CallToolResult) int {
	t.Helper()
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	var out countEventsOutput
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("structured content %s is not {\"count\": N}: %v", raw, err)
	}
	return out.Count
}

func TestListTools(t *testing.T) {
	cs := connect(t, demoEvents())
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(res.Tools) != 1 || res.Tools[0].Name != "count_events" {
		var names []string
		for _, tool := range res.Tools {
			names = append(names, tool.Name)
		}
		t.Fatalf("tools = %v, want exactly [count_events]", names)
	}
	tool := res.Tools[0]

	raw, err := json.Marshal(tool.InputSchema)
	if err != nil {
		t.Fatalf("marshal input schema: %v", err)
	}
	var schema struct {
		Properties map[string]struct {
			Type string `json:"type"`
		} `json:"properties"`
		Required []string `json:"required"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("unmarshal input schema %s: %v", raw, err)
	}
	required := slices.Sorted(slices.Values(schema.Required))
	if want := []string{"event_type", "from", "to"}; !slices.Equal(required, want) {
		t.Errorf("required inputs = %v, want %v", required, want)
	}
	for _, name := range []string{"event_type", "from", "to"} {
		if got := schema.Properties[name].Type; got != "string" {
			t.Errorf("input %s has type %q, want string", name, got)
		}
	}

	for _, want := range []string{"page_view", "signup", "purchase", "2026-11-01", "2026-11-30", "YYYY-MM-DD", "31 days"} {
		if !strings.Contains(tool.Description, want) {
			t.Errorf("description %q does not mention %q", tool.Description, want)
		}
	}
}

func TestCallCountEvents(t *testing.T) {
	cs := connect(t, demoEvents())
	tests := []struct {
		name      string
		args      map[string]any
		wantCount int
		wantErr   []string // substrings the error message must contain; nil means success
	}{
		{
			name:      "signup over November",
			args:      map[string]any{"event_type": "signup", "from": "2026-11-01", "to": "2026-11-30"},
			wantCount: 90,
		},
		{
			name:      "single day, from equals to",
			args:      map[string]any{"event_type": "page_view", "from": "2026-11-15", "to": "2026-11-15"},
			wantCount: 21, // 20 + 15%7
		},
		{
			name:      "no events outside the demo window",
			args:      map[string]any{"event_type": "signup", "from": "2026-10-01", "to": "2026-10-31"},
			wantCount: 0,
		},
		{
			name:      "unknown event type",
			args:      map[string]any{"event_type": "no_such_event", "from": "2026-11-01", "to": "2026-11-30"},
			wantCount: 0,
		},
		{
			name:      "type differing only in case",
			args:      map[string]any{"event_type": "Signup", "from": "2026-11-01", "to": "2026-11-30"},
			wantCount: 0,
		},
		{
			name:      "leap day is a valid date",
			args:      map[string]any{"event_type": "signup", "from": "2024-02-29", "to": "2024-02-29"},
			wantCount: 0,
		},
		{
			name:    "missing from",
			args:    map[string]any{"event_type": "signup", "to": "2026-11-30"},
			wantErr: []string{"from"},
		},
		{
			name:    "empty event_type",
			args:    map[string]any{"event_type": "", "from": "2026-11-01", "to": "2026-11-30"},
			wantErr: []string{"event_type"},
		},
		{
			name:    "day that does not exist",
			args:    map[string]any{"event_type": "signup", "from": "2026-11-01", "to": "2026-02-30"},
			wantErr: []string{"to", "YYYY-MM-DD", "2026-02-30"},
		},
		{
			name:    "wrong separator",
			args:    map[string]any{"event_type": "signup", "from": "2026/11/01", "to": "2026-11-30"},
			wantErr: []string{"from", "YYYY-MM-DD", "2026/11/01"},
		},
		{
			name:    "from after to",
			args:    map[string]any{"event_type": "signup", "from": "2026-11-10", "to": "2026-11-01"},
			wantErr: []string{"must not be after", "2026-11-10", "2026-11-01"},
		},
		{
			name:    "unknown event type with from after to is still an error",
			args:    map[string]any{"event_type": "no_such_event", "from": "2026-11-30", "to": "2026-11-01"},
			wantErr: []string{"must not be after"},
		},
		{
			name:      "range of exactly 31 days",
			args:      map[string]any{"event_type": "signup", "from": "2026-10-01", "to": "2026-10-31"},
			wantCount: 0,
		},
		{
			name:      "31-day range covering the whole demo window",
			args:      map[string]any{"event_type": "signup", "from": "2026-11-01", "to": "2026-12-01"},
			wantCount: 90,
		},
		{
			name:    "range longer than 31 days",
			args:    map[string]any{"event_type": "signup", "from": "2026-10-01", "to": "2026-11-01"},
			wantErr: []string{"32 days", "the maximum is 31 days"},
		},
		{
			name:    "very wide range reports its true length",
			args:    map[string]any{"event_type": "signup", "from": "0001-01-01", "to": "9999-12-31"},
			wantErr: []string{"3652059 days", "the maximum is 31 days"},
		},
		{
			name:    "long reversed range gets the reversed-range error",
			args:    map[string]any{"event_type": "signup", "from": "2026-12-31", "to": "2026-01-01"},
			wantErr: []string{"must not be after", "2026-12-31", "2026-01-01"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := callCountEvents(t, cs, tt.args)
			text := resultText(res)
			if tt.wantErr != nil {
				if !res.IsError {
					t.Fatalf("got success %q, want a tool error", text)
				}
				t.Logf("error message: %s", text)
				for _, want := range tt.wantErr {
					if !strings.Contains(text, want) {
						t.Errorf("error %q does not contain %q", text, want)
					}
				}
				return
			}
			if res.IsError {
				t.Fatalf("got tool error %q, want success", text)
			}
			if got := resultCount(t, res); got != tt.wantCount {
				t.Errorf("count = %d, want %d", got, tt.wantCount)
			}
		})
	}
}

// TestBothBoundaryDaysIncluded is the spec scenario of the same name, run
// through the tool so the handler's from/to-to-range conversion is covered.
func TestBothBoundaryDaysIncluded(t *testing.T) {
	cs := connect(t, []Event{
		{"signup", utc("2026-11-02T00:00:00Z")},
		{"signup", utc("2026-11-05T23:59:59Z")},
		{"signup", utc("2026-11-06T00:00:00Z")},
	})
	res := callCountEvents(t, cs, map[string]any{"event_type": "signup", "from": "2026-11-02", "to": "2026-11-05"})
	if res.IsError {
		t.Fatalf("got tool error %q, want success", resultText(res))
	}
	if got := resultCount(t, res); got != 2 {
		t.Errorf("count = %d, want 2", got)
	}
}

func TestErrorDoesNotBreakSession(t *testing.T) {
	cs := connect(t, demoEvents())
	bad := callCountEvents(t, cs, map[string]any{"event_type": "signup", "from": "2026-11-10", "to": "2026-11-01"})
	if !bad.IsError {
		t.Fatalf("reversed range: got success %q, want a tool error", resultText(bad))
	}
	good := callCountEvents(t, cs, map[string]any{"event_type": "purchase", "from": "2026-11-01", "to": "2026-11-30"})
	if good.IsError {
		t.Fatalf("call after an error failed: %q", resultText(good))
	}
	if got := resultCount(t, good); got != 45 {
		t.Errorf("purchase over November = %d, want 45", got)
	}
}

func TestEveryDemoDayHasEventsOfEveryType(t *testing.T) {
	cs := connect(t, demoEvents())
	for _, eventType := range []string{"page_view", "signup", "purchase"} {
		for day := 1; day <= 30; day++ {
			date := fmt.Sprintf("2026-11-%02d", day)
			res := callCountEvents(t, cs, map[string]any{"event_type": eventType, "from": date, "to": date})
			if res.IsError {
				t.Fatalf("%s on %s: tool error %q", eventType, date, resultText(res))
			}
			if got := resultCount(t, res); got <= 0 {
				t.Errorf("%s on %s: count = %d, want > 0", eventType, date, got)
			}
		}
	}
}
