package applescript

import (
	"context"
	"testing"
)

func TestSanitize(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"empty string", "", ""},
		{"no special chars", "hello world", "hello world"},
		{"double quotes", `say "hello"`, `say \"hello\"`},
		{"backslash", `path\to\file`, `path\\to\\file`},
		{"both quotes and backslash", `"C:\Users"`, `\"C:\\Users\"`},
		{"unicode", "café ☕", "café ☕"},
		{"newlines preserved", "line1\nline2", "line1\nline2"},
		{"nested quotes", `he said "she said \"hi\""`, `he said \"she said \\\"hi\\\"\"`},
		{"only backslashes", `\\\\`, `\\\\\\\\`},
		{"only quotes", `""""`, `\"\"\"\"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Sanitize(tt.input)
			if got != tt.want {
				t.Errorf("Sanitize(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	ctx := context.Background()

	t.Run("simple expression", func(t *testing.T) {
		out, err := Run(ctx, `return "hello"`)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out != "hello" {
			t.Errorf("got %q, want %q", out, "hello")
		}
	})

	t.Run("arithmetic", func(t *testing.T) {
		out, err := Run(ctx, `return (2 + 3) as text`)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out != "5" {
			t.Errorf("got %q, want %q", out, "5")
		}
	})

	t.Run("invalid script", func(t *testing.T) {
		_, err := Run(ctx, `this is not valid applescript at all`)
		if err == nil {
			t.Fatal("expected error for invalid script")
		}
	})
}
