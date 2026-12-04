package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestStdioServer builds the real binary and talks to it over stdio, as an
// MCP client would.
func TestStdioServer(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs the binary")
	}
	bin := filepath.Join(t.TempDir(), "analytics-mcp")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0"}, nil)
	cs, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.Command(bin)}, nil)
	if err != nil {
		t.Fatalf("connect to %s: %v", bin, err)
	}

	tests := []struct {
		eventType, from, to string
		want                int
	}{
		{"purchase", "2026-11-01", "2026-11-30", 45},
		{"signup", "2026-10-01", "2026-10-31", 0},
	}
	for _, tt := range tests {
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{
			Name:      "count_events",
			Arguments: map[string]any{"event_type": tt.eventType, "from": tt.from, "to": tt.to},
		})
		if err != nil {
			t.Fatalf("count_events %s %s..%s: %v", tt.eventType, tt.from, tt.to, err)
		}
		if res.IsError {
			t.Fatalf("count_events %s %s..%s: tool error %q", tt.eventType, tt.from, tt.to, resultText(res))
		}
		if got := resultCount(t, res); got != tt.want {
			t.Errorf("count_events %s %s..%s = %d, want %d", tt.eventType, tt.from, tt.to, got, tt.want)
		}
	}

	// Closing the session closes the server's stdin; it must exit cleanly.
	if err := cs.Close(); err != nil {
		t.Errorf("server did not exit cleanly after the client disconnected: %v", err)
	}
}
