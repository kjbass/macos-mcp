# macos-mcp

An MCP server that gives AI assistants native access to macOS **Notes** and **Calendar**. No cloud services, no syncing — it talks directly to your local apps through AppleScript.

Use it with [Claude Code](https://docs.anthropic.com/en/docs/claude-code), [Claude Desktop](https://claude.ai/download), or any [MCP-compatible client](https://modelcontextprotocol.io) to manage your notes and calendar events through natural language.

## Example

Once configured, you can ask your AI assistant things like:

> "What's on my calendar today?"

The assistant calls `calendar_events_today` and returns your schedule. Or:

> "Create a note called 'Meeting Notes' with the key takeaways from our conversation"

The assistant calls `notes_create` and the note appears in your Notes app instantly.

It works for any combination — searching old notes, moving events, bulk-creating reminders — anything you can do in Notes or Calendar, the assistant can do for you.

## Tools

### Notes

| Tool | Description |
|---|---|
| `notes_list_folders` | List all folders |
| `notes_list` | List notes with name, ID, and modification date |
| `notes_read` | Read full content of a note (plaintext and HTML) |
| `notes_search` | Search notes by title or body text |
| `notes_create` | Create a new note (plain text or HTML) |
| `notes_update` | Update or append to an existing note |
| `notes_delete` | Delete a note |
| `notes_move` | Move a note to a different folder |

### Calendar

| Tool | Description |
|---|---|
| `calendar_list` | List all calendars |
| `calendar_events_today` | List today's events |
| `calendar_events_range` | List events in a date range (max 30 days) |
| `calendar_event_create` | Create a new event |
| `calendar_event_update` | Update an existing event |
| `calendar_event_delete` | Delete an event |
| `calendar_event_search` | Search events by text within a date range |

## Requirements

- macOS (uses AppleScript via `osascript`)
- Go 1.26+

## Install

```bash
go install github.com/kjbass/macos-mcp@latest
```

Or build from source:

```bash
git clone https://github.com/kjbass/macos-mcp.git
cd macos-mcp
go build -o macos-mcp
```

## Setup

### Claude Code

```bash
claude mcp add macos -- go run github.com/kjbass/macos-mcp@latest
```

Or if you built from source:

```bash
claude mcp add macos /path/to/macos-mcp
```

### Claude Desktop

Add to your `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "macos": {
      "command": "go",
      "args": ["run", "github.com/kjbass/macos-mcp@latest"]
    }
  }
}
```

### Other MCP Clients

The server communicates over **stdio** using the standard MCP protocol. Point any MCP-compatible client at the binary or `go run` command.

## Permissions

On first use, macOS will prompt you to grant access to Notes and Calendar. You'll need to allow this in **System Settings > Privacy & Security > Automation** for the server to work.

## How It Works

The server generates AppleScript dynamically based on tool inputs and executes it via `osascript`. All user inputs are sanitized to prevent injection. Each script execution has a 30-second timeout.

```
MCP Client  ←stdio→  macos-mcp  →  osascript  →  Notes.app / Calendar.app
```

## Development

```bash
# Run tests
go test ./...

# Build
go build -o macos-mcp

# Run directly
go run .
```

## Project Structure

```
├── main.go              # Server entry point
├── applescript/
│   ├── runner.go        # AppleScript execution and sanitization
│   └── runner_test.go   # Tests
├── calendar/
│   ├── tools.go         # Calendar tool handlers
│   └── scripts.go       # Calendar AppleScript generators
└── notes/
    ├── tools.go         # Notes tool handlers
    └── scripts.go       # Notes AppleScript generators
```

## License

MIT
