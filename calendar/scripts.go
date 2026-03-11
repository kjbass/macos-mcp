package calendar

import (
	"fmt"
	"time"

	"github.com/kjbass/macos-mcp/applescript"
)

// asDate generates AppleScript to construct a date from a Go time.Time,
// avoiding locale-dependent date string parsing.
func asDate(varName string, t time.Time) string {
	return fmt.Sprintf(`set %s to current date
set year of %s to %d
set month of %s to %d
set day of %s to %d
set time of %s to %d`,
		varName,
		varName, t.Year(),
		varName, int(t.Month()),
		varName, t.Day(),
		varName, t.Hour()*3600+t.Minute()*60+t.Second())
}

func formatEventOutput() string {
	return `set timeStr to ""
if allday event of e then
	set timeStr to "all-day"
else
	set sDate to start date of e
	set eDate to end date of e
	set sH to text -2 thru -1 of ("0" & (hours of sDate as text))
	set sM to text -2 thru -1 of ("0" & (minutes of sDate as text))
	set eH to text -2 thru -1 of ("0" & (hours of eDate as text))
	set eM to text -2 thru -1 of ("0" & (minutes of eDate as text))
	set timeStr to sH & ":" & sM & "-" & eH & ":" & eM
end if
set evtDate to start date of e
set dateStr to (year of evtDate as text) & "-" & text -2 thru -1 of ("0" & ((month of evtDate) as integer as text)) & "-" & text -2 thru -1 of ("0" & (day of evtDate as text))
set locStr to ""
try
	set locStr to location of e
end try
if locStr is missing value then set locStr to ""
set descStr to ""
try
	set descStr to description of e
end try
if descStr is missing value then set descStr to ""
set output to output & summary of e & "	" & dateStr & "	" & timeStr & "	" & locStr & "	" & descStr & linefeed`
}

func scriptListCalendars() string {
	return `tell application "Calendar"
	set output to ""
	repeat with c in calendars
		set output to output & name of c & linefeed
	end repeat
	return output
end tell`
}

func scriptEventsToday(calName string) string {
	calFilter := ""
	if calName != "" {
		calFilter = fmt.Sprintf(` of calendar "%s"`, applescript.Sanitize(calName))
	}

	return fmt.Sprintf(`tell application "Calendar"
	set today to current date
	set time of today to 0
	set tomorrow to today + (1 * days)
	set output to ""
	set allEvents to (every event%s whose start date ≥ today and start date < tomorrow)
	repeat with e in allEvents
		%s
	end repeat
	return output
end tell`, calFilter, formatEventOutput())
}

func scriptEventsRange(startDate, endDate time.Time, calName string) string {
	calFilter := ""
	if calName != "" {
		calFilter = fmt.Sprintf(` of calendar "%s"`, applescript.Sanitize(calName))
	}

	return fmt.Sprintf(`tell application "Calendar"
	%s
	%s
	set output to ""
	set allEvents to (every event%s whose start date ≥ rangeStart and start date < rangeEnd)
	repeat with e in allEvents
		%s
	end repeat
	return output
end tell`,
		asDate("rangeStart", startDate),
		asDate("rangeEnd", endDate),
		calFilter,
		formatEventOutput())
}

func scriptCreateEvent(summary string, startDate, endDate time.Time, calName, location, description string) string {
	safeSummary := applescript.Sanitize(summary)

	calTarget := `first calendar whose name is not ""`
	if calName != "" {
		calTarget = fmt.Sprintf(`calendar "%s"`, applescript.Sanitize(calName))
	}

	props := fmt.Sprintf(`{summary:"%s", start date:eventStart, end date:eventEnd`, safeSummary)
	if location != "" {
		props += fmt.Sprintf(`, location:"%s"`, applescript.Sanitize(location))
	}
	if description != "" {
		props += fmt.Sprintf(`, description:"%s"`, applescript.Sanitize(description))
	}
	props += "}"

	return fmt.Sprintf(`tell application "Calendar"
	%s
	%s
	tell %s
		set newEvent to make new event with properties %s
		return summary of newEvent
	end tell
end tell`,
		asDate("eventStart", startDate),
		asDate("eventEnd", endDate),
		calTarget,
		props)
}

func scriptUpdateEvent(summary string, date time.Time, calName string, updates map[string]string) string {
	safeSummary := applescript.Sanitize(summary)

	calFilter := ""
	if calName != "" {
		calFilter = fmt.Sprintf(` of calendar "%s"`, applescript.Sanitize(calName))
	}

	var updateLines []string
	if v, ok := updates["newSummary"]; ok {
		updateLines = append(updateLines, fmt.Sprintf(`set summary of matchedEvent to "%s"`, applescript.Sanitize(v)))
	}
	if v, ok := updates["newLocation"]; ok {
		updateLines = append(updateLines, fmt.Sprintf(`set location of matchedEvent to "%s"`, applescript.Sanitize(v)))
	}
	if v, ok := updates["newDescription"]; ok {
		updateLines = append(updateLines, fmt.Sprintf(`set description of matchedEvent to "%s"`, applescript.Sanitize(v)))
	}

	updateBlock := ""
	for _, line := range updateLines {
		updateBlock += "\t\t" + line + "\n"
	}

	return fmt.Sprintf(`tell application "Calendar"
	%s
	set dayEnd to dayStart + (1 * days)
	set matchedEvents to (every event%s whose summary is "%s" and start date ≥ dayStart and start date < dayEnd)
	if (count of matchedEvents) is 0 then
		return "error: no matching event found"
	end if
	set matchedEvent to item 1 of matchedEvents
%s	return "updated: " & summary of matchedEvent
end tell`,
		asDate("dayStart", time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())),
		calFilter,
		safeSummary,
		updateBlock)
}

func scriptDeleteEvent(summary string, date time.Time, calName string) string {
	safeSummary := applescript.Sanitize(summary)

	calFilter := ""
	if calName != "" {
		calFilter = fmt.Sprintf(` of calendar "%s"`, applescript.Sanitize(calName))
	}

	return fmt.Sprintf(`tell application "Calendar"
	%s
	set dayEnd to dayStart + (1 * days)
	set matchedEvents to (every event%s whose summary is "%s" and start date ≥ dayStart and start date < dayEnd)
	if (count of matchedEvents) is 0 then
		return "error: no matching event found"
	end if
	delete item 1 of matchedEvents
	return "deleted"
end tell`,
		asDate("dayStart", time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())),
		calFilter,
		safeSummary)
}

func scriptSearchEvents(query string, startDate, endDate time.Time, calName string) string {
	safeQuery := applescript.Sanitize(query)

	calFilter := ""
	if calName != "" {
		calFilter = fmt.Sprintf(` of calendar "%s"`, applescript.Sanitize(calName))
	}

	return fmt.Sprintf(`tell application "Calendar"
	%s
	%s
	set output to ""
	set allEvents to (every event%s whose start date ≥ searchStart and start date < searchEnd)
	repeat with e in allEvents
		if summary of e contains "%s" then
			%s
		end if
	end repeat
	return output
end tell`,
		asDate("searchStart", startDate),
		asDate("searchEnd", endDate),
		calFilter,
		safeQuery,
		formatEventOutput())
}
