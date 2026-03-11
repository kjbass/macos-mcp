package calendar

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/kjbass/macos-mcp/applescript"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Input types

type ListCalendarsInput struct{}

type EventsTodayInput struct {
	Calendar string `json:"calendar,omitempty" jsonschema:"Calendar name to filter by"`
}

type EventsRangeInput struct {
	StartDate string `json:"startDate"          jsonschema:"Start date in ISO 8601 format (e.g. 2026-03-09 or 2026-03-09T14:00:00)"`
	EndDate   string `json:"endDate"            jsonschema:"End date in ISO 8601 format"`
	Calendar  string `json:"calendar,omitempty" jsonschema:"Calendar name to filter by"`
}

type EventCreateInput struct {
	Summary     string `json:"summary"              jsonschema:"Event title/summary"`
	StartDate   string `json:"startDate"            jsonschema:"Start date/time in ISO 8601 format (e.g. 2026-03-09T14:00:00)"`
	EndDate     string `json:"endDate"              jsonschema:"End date/time in ISO 8601 format"`
	Calendar    string `json:"calendar,omitempty"   jsonschema:"Calendar to create event in"`
	Location    string `json:"location,omitempty"   jsonschema:"Event location"`
	Description string `json:"description,omitempty" jsonschema:"Event description/notes"`
}

type EventUpdateInput struct {
	Summary        string `json:"summary"                jsonschema:"Current event summary to find"`
	Date           string `json:"date"                   jsonschema:"Date of the event (ISO 8601) to narrow search"`
	Calendar       string `json:"calendar,omitempty"     jsonschema:"Calendar name to search in"`
	NewSummary     string `json:"newSummary,omitempty"   jsonschema:"New event summary"`
	NewStartDate   string `json:"newStartDate,omitempty" jsonschema:"New start date/time"`
	NewEndDate     string `json:"newEndDate,omitempty"   jsonschema:"New end date/time"`
	NewLocation    string `json:"newLocation,omitempty"  jsonschema:"New location"`
	NewDescription string `json:"newDescription,omitempty" jsonschema:"New description"`
}

type EventDeleteInput struct {
	Summary  string `json:"summary"            jsonschema:"Event summary to delete"`
	Date     string `json:"date"               jsonschema:"Date of the event (ISO 8601)"`
	Calendar string `json:"calendar,omitempty" jsonschema:"Calendar name to search in"`
}

type EventSearchInput struct {
	Query     string `json:"query"                jsonschema:"Text to search for in event summaries"`
	StartDate string `json:"startDate,omitempty"  jsonschema:"Search range start (ISO 8601; default: today)"`
	EndDate   string `json:"endDate,omitempty"    jsonschema:"Search range end (ISO 8601; default: 30 days from start)"`
	Calendar  string `json:"calendar,omitempty"   jsonschema:"Calendar name to filter by"`
}

// Date parsing helpers

var dateFormats = []string{
	"2006-01-02T15:04:05",
	"2006-01-02T15:04",
	"2006-01-02",
}

func parseDate(s string) (time.Time, error) {
	for _, fmt := range dateFormats {
		if t, err := time.ParseInLocation(fmt, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse date %q (expected ISO 8601 format like 2026-03-09 or 2026-03-09T14:00:00)", s)
}

// Tool result helpers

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

func formatEvents(raw string) string {
	if raw == "" {
		return "No events found."
	}
	lines := strings.Split(raw, "\n")
	var result strings.Builder
	for _, line := range lines {
		parts := strings.SplitN(line, "\t", 5)
		if len(parts) >= 3 {
			fmt.Fprintf(&result, "- %s | %s | %s", parts[0], parts[1], parts[2])
			if len(parts) >= 4 && parts[3] != "" {
				fmt.Fprintf(&result, " | loc: %s", parts[3])
			}
			if len(parts) >= 5 && parts[4] != "" {
				fmt.Fprintf(&result, " | %s", parts[4])
			}
			result.WriteString("\n")
		}
	}
	return result.String()
}

// Handlers

func HandleListCalendars(ctx context.Context, req *mcp.CallToolRequest, input ListCalendarsInput) (*mcp.CallToolResult, any, error) {
	out, err := applescript.Run(ctx, scriptListCalendars())
	if err != nil {
		return errResult(fmt.Sprintf("Failed to list calendars: %v", err)), nil, nil
	}
	if out == "" {
		return textResult("No calendars found."), nil, nil
	}
	return textResult(out), nil, nil
}

func HandleEventsToday(ctx context.Context, req *mcp.CallToolRequest, input EventsTodayInput) (*mcp.CallToolResult, any, error) {
	out, err := applescript.Run(ctx, scriptEventsToday(input.Calendar))
	if err != nil {
		return errResult(fmt.Sprintf("Failed to get today's events: %v", err)), nil, nil
	}
	return textResult(formatEvents(out)), nil, nil
}

func HandleEventsRange(ctx context.Context, req *mcp.CallToolRequest, input EventsRangeInput) (*mcp.CallToolResult, any, error) {
	start, err := parseDate(input.StartDate)
	if err != nil {
		return errResult(fmt.Sprintf("Invalid startDate: %v", err)), nil, nil
	}
	end, err := parseDate(input.EndDate)
	if err != nil {
		return errResult(fmt.Sprintf("Invalid endDate: %v", err)), nil, nil
	}

	// Cap at 30 days for performance
	if end.Sub(start) > 30*24*time.Hour {
		end = start.Add(30 * 24 * time.Hour)
	}

	out, asErr := applescript.Run(ctx, scriptEventsRange(start, end, input.Calendar))
	if asErr != nil {
		return errResult(fmt.Sprintf("Failed to get events: %v", asErr)), nil, nil
	}
	return textResult(formatEvents(out)), nil, nil
}

func HandleEventCreate(ctx context.Context, req *mcp.CallToolRequest, input EventCreateInput) (*mcp.CallToolResult, any, error) {
	if input.Summary == "" {
		return errResult("'summary' is required"), nil, nil
	}
	start, err := parseDate(input.StartDate)
	if err != nil {
		return errResult(fmt.Sprintf("Invalid startDate: %v", err)), nil, nil
	}
	end, err := parseDate(input.EndDate)
	if err != nil {
		return errResult(fmt.Sprintf("Invalid endDate: %v", err)), nil, nil
	}

	out, asErr := applescript.Run(ctx, scriptCreateEvent(input.Summary, start, end, input.Calendar, input.Location, input.Description))
	if asErr != nil {
		return errResult(fmt.Sprintf("Failed to create event: %v", asErr)), nil, nil
	}
	return textResult(fmt.Sprintf("Created event: %s", out)), nil, nil
}

func HandleEventUpdate(ctx context.Context, req *mcp.CallToolRequest, input EventUpdateInput) (*mcp.CallToolResult, any, error) {
	if input.Summary == "" || input.Date == "" {
		return errResult("'summary' and 'date' are required"), nil, nil
	}
	date, err := parseDate(input.Date)
	if err != nil {
		return errResult(fmt.Sprintf("Invalid date: %v", err)), nil, nil
	}

	updates := make(map[string]string)
	if input.NewSummary != "" {
		updates["newSummary"] = input.NewSummary
	}
	if input.NewLocation != "" {
		updates["newLocation"] = input.NewLocation
	}
	if input.NewDescription != "" {
		updates["newDescription"] = input.NewDescription
	}

	// Handle date updates by adding them as special script modifications
	script := scriptUpdateEvent(input.Summary, date, input.Calendar, updates)

	// If new dates are specified, we need to add set commands for them
	if input.NewStartDate != "" {
		newStart, err := parseDate(input.NewStartDate)
		if err != nil {
			return errResult(fmt.Sprintf("Invalid newStartDate: %v", err)), nil, nil
		}
		dateScript := asDate("newStartDate", newStart)
		setLine := "\tset start date of matchedEvent to newStartDate"
		script = strings.Replace(script, "\treturn \"updated:", dateScript+"\n"+setLine+"\n\treturn \"updated:", 1)
	}
	if input.NewEndDate != "" {
		newEnd, err := parseDate(input.NewEndDate)
		if err != nil {
			return errResult(fmt.Sprintf("Invalid newEndDate: %v", err)), nil, nil
		}
		dateScript := asDate("newEndDate", newEnd)
		setLine := "\tset end date of matchedEvent to newEndDate"
		script = strings.Replace(script, "\treturn \"updated:", dateScript+"\n"+setLine+"\n\treturn \"updated:", 1)
	}

	out, asErr := applescript.Run(ctx, script)
	if asErr != nil {
		return errResult(fmt.Sprintf("Failed to update event: %v", asErr)), nil, nil
	}
	if strings.HasPrefix(out, "error:") {
		return errResult(out), nil, nil
	}
	return textResult(out), nil, nil
}

func HandleEventDelete(ctx context.Context, req *mcp.CallToolRequest, input EventDeleteInput) (*mcp.CallToolResult, any, error) {
	if input.Summary == "" || input.Date == "" {
		return errResult("'summary' and 'date' are required"), nil, nil
	}
	date, err := parseDate(input.Date)
	if err != nil {
		return errResult(fmt.Sprintf("Invalid date: %v", err)), nil, nil
	}

	out, asErr := applescript.Run(ctx, scriptDeleteEvent(input.Summary, date, input.Calendar))
	if asErr != nil {
		return errResult(fmt.Sprintf("Failed to delete event: %v", asErr)), nil, nil
	}
	if strings.HasPrefix(out, "error:") {
		return errResult(out), nil, nil
	}
	return textResult(fmt.Sprintf("Deleted event: %s", input.Summary)), nil, nil
}

func HandleEventSearch(ctx context.Context, req *mcp.CallToolRequest, input EventSearchInput) (*mcp.CallToolResult, any, error) {
	if input.Query == "" {
		return errResult("'query' is required"), nil, nil
	}

	start := time.Now()
	if input.StartDate != "" {
		var err error
		start, err = parseDate(input.StartDate)
		if err != nil {
			return errResult(fmt.Sprintf("Invalid startDate: %v", err)), nil, nil
		}
	}
	// Default start to beginning of today
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())

	end := start.Add(30 * 24 * time.Hour) // default 30 days
	if input.EndDate != "" {
		var err error
		end, err = parseDate(input.EndDate)
		if err != nil {
			return errResult(fmt.Sprintf("Invalid endDate: %v", err)), nil, nil
		}
	}

	out, asErr := applescript.Run(ctx, scriptSearchEvents(input.Query, start, end, input.Calendar))
	if asErr != nil {
		return errResult(fmt.Sprintf("Failed to search events: %v", asErr)), nil, nil
	}
	return textResult(formatEvents(out)), nil, nil
}

// RegisterTools registers all Calendar tools on the given MCP server.
func RegisterTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "calendar_list",
		Description: "List all calendars on this Mac",
	}, HandleListCalendars)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "calendar_events_today",
		Description: "List today's calendar events",
	}, HandleEventsToday)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "calendar_events_range",
		Description: "List calendar events within a date range (max 30 days)",
	}, HandleEventsRange)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "calendar_event_create",
		Description: "Create a new calendar event",
	}, HandleEventCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "calendar_event_update",
		Description: "Update an existing calendar event found by summary and date",
	}, HandleEventUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "calendar_event_delete",
		Description: "Delete a calendar event found by summary and date",
	}, HandleEventDelete)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "calendar_event_search",
		Description: "Search calendar events by text within a date range",
	}, HandleEventSearch)
}
