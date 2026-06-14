package metrics

import (
	"bytes"
	"testing"
)

func TestNewCounterRejectsUnsupportedProfile(t *testing.T) {
	if _, err := NewCounter("p50k_base"); err == nil {
		t.Fatal("expected error for unsupported profile, got nil")
	}
}

func TestCount(t *testing.T) {
	c, err := NewCounter("cl100k_base")
	if err != nil {
		t.Fatalf("NewCounter: %v", err)
	}

	tests := []struct {
		name string
		text string
		want int
	}{
		{"empty", "", 0},
		{"two tokens", "hello world", 2},
		{"sentence", "Fix the login bug please", 5},
		{"ukrainian", "виправити баг у логіні", 13},
		{"russian", "Исправь ошибку в коде", 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.Count(tt.text); got != tt.want {
				t.Errorf("Count(%q) = %d, want %d", tt.text, got, tt.want)
			}
		})
	}
}

func TestCompute(t *testing.T) {
	c, err := NewCounter("cl100k_base")
	if err != nil {
		t.Fatalf("NewCounter: %v", err)
	}

	m := Compute(c, "Fix the login bug please", "hello world")

	if m.InputTokens != 5 {
		t.Errorf("InputTokens = %d, want 5", m.InputTokens)
	}
	if m.OutputTokens != 2 {
		t.Errorf("OutputTokens = %d, want 2", m.OutputTokens)
	}
	if m.Reduction != 3 {
		t.Errorf("Reduction = %d, want 3", m.Reduction)
	}
	if m.ReductionPercent != 60 {
		t.Errorf("ReductionPercent = %v, want 60", m.ReductionPercent)
	}
	if m.Profile != "cl100k_base" {
		t.Errorf("Profile = %q, want cl100k_base", m.Profile)
	}
}

func TestComputeEmptyInputNoDivideByZero(t *testing.T) {
	c, err := NewCounter("cl100k_base")
	if err != nil {
		t.Fatalf("NewCounter: %v", err)
	}
	m := Compute(c, "", "hello world")
	if m.ReductionPercent != 0 {
		t.Errorf("ReductionPercent = %v, want 0 for empty input", m.ReductionPercent)
	}
}

func TestReportFormat(t *testing.T) {
	m := Metrics{
		InputTokens:      148,
		OutputTokens:     42,
		Reduction:        106,
		ReductionPercent: 71.6,
		Profile:          "cl100k_base",
		Mode:             "estimate",
	}

	var buf bytes.Buffer
	Report(&buf, m, false, "", "optimized")

	want := "ALA optimized prompt (-71.6%, 148→42 tokens)\n"
	if got := buf.String(); got != want {
		t.Errorf("Report mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestReportFallbackFormat(t *testing.T) {
	var buf bytes.Buffer
	Report(&buf, Metrics{InputTokens: 80, OutputTokens: 80, Profile: "cl100k_base"}, true, "ollama unavailable", "fallback")

	want := "ALA returned original prompt (0.0%, 80→80 tokens): ollama unavailable\n"
	if got := buf.String(); got != want {
		t.Errorf("Report mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestReportTranslatedFormat(t *testing.T) {
	m := Metrics{
		InputTokens:      13,
		OutputTokens:     15,
		Reduction:        -2,
		ReductionPercent: -15.4,
		Profile:          "cl100k_base",
		Mode:             "estimate",
	}

	var buf bytes.Buffer
	Report(&buf, m, false, "", "translated")

	want := "ALA translated prompt (+15.4%, 13→15 tokens)\n"
	if got := buf.String(); got != want {
		t.Errorf("Report mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}
