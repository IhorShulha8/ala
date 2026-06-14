package intent

import (
	"testing"

	"github.com/IhorShulha8/ala/internal/config"
)

var intents = config.Defaults().Intents

func TestDetect(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "bugfix english multiple signals",
			in:   "I get a NullPointerException, the stack trace shows it failed",
			want: "bugfix",
		},
		{
			name: "bugfix case-insensitive single signal",
			in:   "Got an ERROR right after deploy",
			want: "bugfix",
		},
		{
			name: "bugfix multi-word phrase",
			in:   "the stack trace appears every request",
			want: "bugfix",
		},
		{
			name: "bugfix cyrillic",
			in:   "застосунок не працює, помилка при старті",
			want: "bugfix",
		},
		{
			name: "feature multiple signals",
			in:   "implement a new endpoint and create a service",
			want: "feature",
		},
		{
			name: "architecture_review intent",
			in:   "review the API structure and module boundaries",
			want: "architecture_review",
		},
		{
			name: "refactoring intent",
			in:   "refactor and simplify this module",
			want: "refactoring",
		},
		{
			name: "repeated pattern counts once, not enough to win",
			in:   "error after error, please create a fix",
			want: "generic",
		},
		{
			name: "testing intent",
			in:   "write unit test coverage with a mock",
			want: "testing",
		},
		{
			name: "documentation intent",
			in:   "update the README and the changelog",
			want: "documentation",
		},
		{
			name: "no signal falls back to generic",
			in:   "let us think about this together",
			want: "generic",
		},
		{
			name: "tie between two intents falls back to generic",
			in:   "the test shows an error",
			want: "generic",
		},
		{
			name: "word boundary rejects substrings -> generic",
			in:   "the address is in the latest report",
			want: "generic",
		},
		{
			name: "cyrillic word boundary rejects inflected substring",
			in:   "падає через помилкою",
			want: "bugfix",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Detect(tt.in, intents); got != tt.want {
				t.Errorf("Detect(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestHeadings(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{
			name: "bugfix",
			want: "### Problem:\n### Error / Logs:\n### Context:\n### Expected Help:",
		},
		{
			name: "generic",
			want: "",
		},
		{
			name: "unknown",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Headings(tt.name, intents); got != tt.want {
				t.Errorf("Headings(%q) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestValid(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"bugfix", true},
		{"generic", true},
		{"architecture_review", true},
		{"nonsense", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Valid(tt.name, intents); got != tt.want {
				t.Errorf("Valid(%q) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}
