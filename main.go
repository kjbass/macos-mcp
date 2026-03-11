package main

import (
	"context"
	"log"

	"github.com/kjbass/macos-mcp/calendar"
	"github.com/kjbass/macos-mcp/notes"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "macos-mcp",
			Version: "1.0.0",
		},
		nil,
	)

	notes.RegisterTools(server)
	calendar.RegisterTools(server)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
