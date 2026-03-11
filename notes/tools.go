package notes

import (
	"context"
	"fmt"
	"strings"

	"github.com/kjbass/macos-mcp/applescript"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Input types

type ListFoldersInput struct{}

type ListNotesInput struct {
	Folder string `json:"folder,omitempty" jsonschema:"Folder name to list notes from (default: all notes)"`
	Limit  int    `json:"limit,omitempty"  jsonschema:"Maximum number of notes to return (default: 50)"`
}

type ReadNoteInput struct {
	Name string `json:"name,omitempty" jsonschema:"Name of the note to read"`
	ID   string `json:"id,omitempty"   jsonschema:"ID of the note to read"`
}

type SearchNotesInput struct {
	Query      string `json:"query"                jsonschema:"Search query string"`
	SearchBody bool   `json:"searchBody,omitempty" jsonschema:"Also search note body text (slower)"`
}

type CreateNoteInput struct {
	Title  string `json:"title"            jsonschema:"Title of the new note"`
	Body   string `json:"body"             jsonschema:"Body content of the note"`
	Folder string `json:"folder,omitempty" jsonschema:"Folder to create the note in (default: Notes)"`
	HTML   bool   `json:"html,omitempty"   jsonschema:"If true body is treated as raw HTML"`
}

type UpdateNoteInput struct {
	Name   string `json:"name"             jsonschema:"Name of the note to update"`
	Body   string `json:"body"             jsonschema:"New body content"`
	Append bool   `json:"append,omitempty" jsonschema:"Append to existing content instead of replacing"`
	HTML   bool   `json:"html,omitempty"   jsonschema:"If true body is treated as raw HTML"`
}

type DeleteNoteInput struct {
	Name   string `json:"name"             jsonschema:"Name of the note to delete"`
	Folder string `json:"folder,omitempty" jsonschema:"Folder containing the note"`
}

type MoveNoteInput struct {
	Name         string `json:"name"         jsonschema:"Name of the note to move"`
	TargetFolder string `json:"targetFolder" jsonschema:"Destination folder name"`
}

// Tool result helper
func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}
}

func errResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: msg},
		},
		IsError: true,
	}
}

// Handlers

func HandleListFolders(ctx context.Context, req *mcp.CallToolRequest, input ListFoldersInput) (*mcp.CallToolResult, any, error) {
	out, err := applescript.Run(ctx, scriptListFolders())
	if err != nil {
		return errResult(fmt.Sprintf("Failed to list folders: %v", err)), nil, nil
	}
	if out == "" {
		return textResult("No folders found."), nil, nil
	}
	return textResult(out), nil, nil
}

func HandleListNotes(ctx context.Context, req *mcp.CallToolRequest, input ListNotesInput) (*mcp.CallToolResult, any, error) {
	out, err := applescript.Run(ctx, scriptListNotes(input.Folder, input.Limit))
	if err != nil {
		return errResult(fmt.Sprintf("Failed to list notes: %v", err)), nil, nil
	}
	if out == "" {
		return textResult("No notes found."), nil, nil
	}

	// Format tab-separated output into readable form
	lines := strings.Split(out, "\n")
	var result strings.Builder
	for _, line := range lines {
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) == 3 {
			fmt.Fprintf(&result, "- %s (modified: %s)\n  id: %s\n", parts[0], parts[2], parts[1])
		}
	}
	return textResult(result.String()), nil, nil
}

func HandleReadNote(ctx context.Context, req *mcp.CallToolRequest, input ReadNoteInput) (*mcp.CallToolResult, any, error) {
	if input.Name == "" && input.ID == "" {
		return errResult("Either 'name' or 'id' must be provided"), nil, nil
	}
	out, err := applescript.Run(ctx, scriptReadNote(input.Name, input.ID))
	if err != nil {
		return errResult(fmt.Sprintf("Failed to read note: %v", err)), nil, nil
	}
	return textResult(out), nil, nil
}

func HandleSearchNotes(ctx context.Context, req *mcp.CallToolRequest, input SearchNotesInput) (*mcp.CallToolResult, any, error) {
	if input.Query == "" {
		return errResult("'query' is required"), nil, nil
	}
	out, err := applescript.Run(ctx, scriptSearchNotes(input.Query, input.SearchBody))
	if err != nil {
		return errResult(fmt.Sprintf("Failed to search notes: %v", err)), nil, nil
	}
	if out == "" {
		return textResult("No matching notes found."), nil, nil
	}

	lines := strings.Split(out, "\n")
	var result strings.Builder
	for _, line := range lines {
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) == 3 {
			fmt.Fprintf(&result, "- %s (modified: %s)\n  id: %s\n", parts[0], parts[2], parts[1])
		}
	}
	return textResult(result.String()), nil, nil
}

func HandleCreateNote(ctx context.Context, req *mcp.CallToolRequest, input CreateNoteInput) (*mcp.CallToolResult, any, error) {
	if input.Title == "" {
		return errResult("'title' is required"), nil, nil
	}
	out, err := applescript.Run(ctx, scriptCreateNote(input.Title, input.Body, input.Folder, input.HTML))
	if err != nil {
		return errResult(fmt.Sprintf("Failed to create note: %v", err)), nil, nil
	}
	parts := strings.SplitN(out, "\t", 2)
	if len(parts) == 2 {
		return textResult(fmt.Sprintf("Created note: %s\nID: %s", parts[0], parts[1])), nil, nil
	}
	return textResult(fmt.Sprintf("Created note: %s", out)), nil, nil
}

func HandleUpdateNote(ctx context.Context, req *mcp.CallToolRequest, input UpdateNoteInput) (*mcp.CallToolResult, any, error) {
	if input.Name == "" {
		return errResult("'name' is required"), nil, nil
	}
	out, err := applescript.Run(ctx, scriptUpdateNote(input.Name, input.Body, input.Append, input.HTML))
	if err != nil {
		return errResult(fmt.Sprintf("Failed to update note: %v", err)), nil, nil
	}
	parts := strings.SplitN(out, "\t", 2)
	if len(parts) == 2 {
		return textResult(fmt.Sprintf("Updated note: %s\nID: %s", parts[0], parts[1])), nil, nil
	}
	return textResult(fmt.Sprintf("Updated note: %s", out)), nil, nil
}

func HandleDeleteNote(ctx context.Context, req *mcp.CallToolRequest, input DeleteNoteInput) (*mcp.CallToolResult, any, error) {
	if input.Name == "" {
		return errResult("'name' is required"), nil, nil
	}
	_, err := applescript.Run(ctx, scriptDeleteNote(input.Name, input.Folder))
	if err != nil {
		return errResult(fmt.Sprintf("Failed to delete note: %v", err)), nil, nil
	}
	return textResult(fmt.Sprintf("Deleted note: %s", input.Name)), nil, nil
}

func HandleMoveNote(ctx context.Context, req *mcp.CallToolRequest, input MoveNoteInput) (*mcp.CallToolResult, any, error) {
	if input.Name == "" || input.TargetFolder == "" {
		return errResult("'name' and 'targetFolder' are required"), nil, nil
	}
	_, err := applescript.Run(ctx, scriptMoveNote(input.Name, input.TargetFolder))
	if err != nil {
		return errResult(fmt.Sprintf("Failed to move note: %v", err)), nil, nil
	}
	return textResult(fmt.Sprintf("Moved note '%s' to folder '%s'", input.Name, input.TargetFolder)), nil, nil
}

// RegisterTools registers all Notes tools on the given MCP server.
func RegisterTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "notes_list_folders",
		Description: "List all folders in macOS Notes",
	}, HandleListFolders)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "notes_list",
		Description: "List notes with name, ID, and modification date",
	}, HandleListNotes)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "notes_read",
		Description: "Read the full content of a note (plaintext and HTML)",
	}, HandleReadNote)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "notes_search",
		Description: "Search notes by title (optionally search body text too)",
	}, HandleSearchNotes)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "notes_create",
		Description: "Create a new note in macOS Notes",
	}, HandleCreateNote)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "notes_update",
		Description: "Update or append to an existing note",
	}, HandleUpdateNote)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "notes_delete",
		Description: "Delete a note from macOS Notes",
	}, HandleDeleteNote)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "notes_move",
		Description: "Move a note to a different folder",
	}, HandleMoveNote)
}
