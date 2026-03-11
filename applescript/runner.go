package applescript

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const defaultTimeout = 30 * time.Second

// Sanitize escapes a string for safe interpolation into AppleScript.
// It escapes backslashes and double quotes to prevent injection.
func Sanitize(input string) string {
	// Escape backslashes first, then quotes
	s := strings.ReplaceAll(input, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}

// Run executes an AppleScript string via osascript and returns stdout.
func Run(ctx context.Context, script string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "osascript", "-e", script)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("osascript error: %w\noutput: %s", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// RunMulti executes a multi-line AppleScript (passed as separate -e arguments per line).
// This is useful for scripts that exceed the single-argument limit.
func RunMulti(ctx context.Context, scriptLines []string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	args := make([]string, 0, len(scriptLines)*2)
	for _, line := range scriptLines {
		args = append(args, "-e", line)
	}

	cmd := exec.CommandContext(ctx, "osascript", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("osascript error: %w\noutput: %s", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}
