package notes

import (
	"fmt"

	"github.com/kjbass/macos-mcp/applescript"
)

func scriptListFolders() string {
	return `tell application "Notes"
	set output to ""
	repeat with f in folders
		set output to output & name of f & linefeed
	end repeat
	return output
end tell`
}

func scriptListNotes(folder string, limit int) string {
	if limit <= 0 {
		limit = 50
	}

	target := `default account`
	if folder != "" {
		target = fmt.Sprintf(`folder "%s"`, applescript.Sanitize(folder))
	}

	return fmt.Sprintf(`tell application "Notes"
	set output to ""
	set noteList to notes of %s
	set maxCount to %d
	if (count of noteList) < maxCount then set maxCount to (count of noteList)
	repeat with i from 1 to maxCount
		set n to item i of noteList
		set modDate to modification date of n
		set dateStr to (year of modDate as text) & "-" & text -2 thru -1 of ("0" & ((month of modDate) as integer as text)) & "-" & text -2 thru -1 of ("0" & (day of modDate as text))
		set output to output & name of n & "	" & id of n & "	" & dateStr & linefeed
	end repeat
	return output
end tell`, target, limit)
}

func scriptReadNote(name, id string) string {
	var identifier string
	if id != "" {
		identifier = fmt.Sprintf(`note id "%s"`, applescript.Sanitize(id))
	} else {
		identifier = fmt.Sprintf(`note "%s"`, applescript.Sanitize(name))
	}

	return fmt.Sprintf(`tell application "Notes"
	set n to %s
	set noteName to name of n
	set noteBody to body of n
	set noteText to plaintext of n
	set noteId to id of n
	set modDate to modification date of n
	set dateStr to (year of modDate as text) & "-" & text -2 thru -1 of ("0" & ((month of modDate) as integer as text)) & "-" & text -2 thru -1 of ("0" & (day of modDate as text))
	return "NAME:" & noteName & linefeed & "ID:" & noteId & linefeed & "MODIFIED:" & dateStr & linefeed & "PLAINTEXT:" & linefeed & noteText & linefeed & "HTML:" & linefeed & noteBody
end tell`, identifier)
}

func scriptSearchNotes(query string, searchBody bool) string {
	safeQuery := applescript.Sanitize(query)
	bodyCheck := ""
	if searchBody {
		bodyCheck = fmt.Sprintf(` or plaintext of n contains "%s"`, safeQuery)
	}

	return fmt.Sprintf(`tell application "Notes"
	set output to ""
	repeat with n in notes
		if name of n contains "%s"%s then
			set modDate to modification date of n
			set dateStr to (year of modDate as text) & "-" & text -2 thru -1 of ("0" & ((month of modDate) as integer as text)) & "-" & text -2 thru -1 of ("0" & (day of modDate as text))
			set output to output & name of n & "	" & id of n & "	" & dateStr & linefeed
		end if
	end repeat
	return output
end tell`, safeQuery, bodyCheck)
}

func scriptCreateNote(title, body, folder string, html bool) string {
	safeTitle := applescript.Sanitize(title)
	safeBody := applescript.Sanitize(body)

	bodyContent := safeBody
	if !html {
		bodyContent = fmt.Sprintf("<html><body>%s</body></html>", safeBody)
	}

	target := `default account`
	if folder != "" {
		target = fmt.Sprintf(`folder "%s"`, applescript.Sanitize(folder))
	}

	return fmt.Sprintf(`tell application "Notes"
	set newNote to make new note at %s with properties {name:"%s", body:"%s"}
	return name of newNote & "	" & id of newNote
end tell`, target, safeTitle, bodyContent)
}

func scriptUpdateNote(name, body string, appendMode, html bool) string {
	safeName := applescript.Sanitize(name)
	safeBody := applescript.Sanitize(body)

	bodyContent := safeBody
	if !html {
		bodyContent = fmt.Sprintf("<html><body>%s</body></html>", safeBody)
	}

	if appendMode {
		return fmt.Sprintf(`tell application "Notes"
	set n to note "%s"
	set body of n to (body of n) & "%s"
	return name of n & "	" & id of n
end tell`, safeName, bodyContent)
	}

	return fmt.Sprintf(`tell application "Notes"
	set n to note "%s"
	set body of n to "%s"
	return name of n & "	" & id of n
end tell`, safeName, bodyContent)
}

func scriptDeleteNote(name, folder string) string {
	safeName := applescript.Sanitize(name)

	if folder != "" {
		safeFolder := applescript.Sanitize(folder)
		return fmt.Sprintf(`tell application "Notes"
	delete note "%s" of folder "%s"
	return "deleted"
end tell`, safeName, safeFolder)
	}

	return fmt.Sprintf(`tell application "Notes"
	delete note "%s"
	return "deleted"
end tell`, safeName)
}

func scriptMoveNote(name, targetFolder string) string {
	safeName := applescript.Sanitize(name)
	safeFolder := applescript.Sanitize(targetFolder)

	return fmt.Sprintf(`tell application "Notes"
	set n to note "%s"
	move n to folder "%s"
	return "moved"
end tell`, safeName, safeFolder)
}
