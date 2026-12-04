// Command analytics-mcp is an MCP server, spoken over stdio, that lets AI
// agents count analytics events in a fixed in-memory demo dataset.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newServer returns an MCP server exposing count_events over events.
func newServer(events []Event) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "analytics-mcp", Version: "0.1.0"}, nil)
	addCountEventsTool(server, events)
	return server
}

func main() {
	// stdout carries the MCP protocol, so errors go to stderr only.
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "analytics-mcp: %v\n", err)
		os.Exit(1)
	}
}

// run serves MCP over stdio until the client disconnects or the process
// receives SIGINT or SIGTERM.
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := newServer(demoEvents()).Run(ctx, &mcp.StdioTransport{})
	if err != nil && !errors.Is(err, context.Canceled) {
		return fmt.Errorf("serve over stdio: %w", err)
	}
	return nil
}
