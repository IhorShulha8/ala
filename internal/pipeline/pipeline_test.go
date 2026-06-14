package pipeline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IhorShulha8/ala/internal/config"
	"github.com/IhorShulha8/ala/internal/metrics"
)

const (
	placeholder  = "__ALA_PROTECTED_000__"
	placeholder1 = "__ALA_PROTECTED_001__"
)

type fakeOllama struct {
	server     *httptest.Server
	lastSystem string
	lastPrompt string
}

func newFakeOllama(t *testing.T, respFn func(prompt string) string) *fakeOllama {
	t.Helper()
	f := &fakeOllama{}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			System string `json:"system"`
			Prompt string `json:"prompt"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		f.lastSystem = req.System
		f.lastPrompt = req.Prompt
		_ = json.NewEncoder(w).Encode(map[string]string{"response": respFn(req.Prompt)})
	}))
	t.Cleanup(f.server.Close)
	return f
}

func testConfig(endpoint string) *config.Config {
	cfg := config.Defaults()
	cfg.OllamaEndpoint = endpoint
	return cfg
}

func tokens(t *testing.T, text string) int {
	t.Helper()
	c, err := metrics.NewCounter("cl100k_base")
	if err != nil {
		t.Fatalf("NewCounter: %v", err)
	}
	return c.Count(text)
}

func testProjectRoot(t *testing.T, rels ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, rel := range rels {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir for %s: %v", rel, err)
		}
		if err := os.WriteFile(path, []byte("test\n"), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	return root
}

func TestOptimizeHappyPath(t *testing.T) {
	f := newFakeOllama(t, func(string) string {
		return "Fix the error at " + placeholder
	})
	raw := "Привіт! Будь ласка, дуже прошу, виправ помилку на сторінці https://example.com/api , дякую заздалегідь"

	res, err := Optimize(context.Background(), testConfig(f.server.URL), raw, "")
	if err != nil {
		t.Fatalf("Optimize returned error: %v", err)
	}
	if res.FellBack {
		t.Fatalf("unexpected fallback: %s", res.Reason)
	}
	want := "Fix the error at https://example.com/api"
	if res.Output != want {
		t.Fatalf("Output = %q, want %q", res.Output, want)
	}
	if res.Metrics.Reduction <= 0 {
		t.Fatalf("expected positive reduction, got %d (in=%d out=%d)",
			res.Metrics.Reduction, res.Metrics.InputTokens, res.Metrics.OutputTokens)
	}
}

func TestOptimizeRawVsFinalTokenMeasurement(t *testing.T) {
	f := newFakeOllama(t, func(string) string {
		return "Fix the error at " + placeholder
	})
	raw := "Привіт, виправ помилку на https://example.com/api будь ласка дякую дуже"
	finalOutput := "Fix the error at https://example.com/api"

	res, err := Optimize(context.Background(), testConfig(f.server.URL), raw, "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if got, want := res.Metrics.InputTokens, tokens(t, raw); got != want {
		t.Errorf("InputTokens = %d, want %d (measured on raw)", got, want)
	}
	if got, want := res.Metrics.OutputTokens, tokens(t, finalOutput); got != want {
		t.Errorf("OutputTokens = %d, want %d (measured on restored final)", got, want)
	}
	if res.Metrics.Mode != "estimate" {
		t.Errorf("Metrics.Mode = %q, want %q", res.Metrics.Mode, "estimate")
	}
}

func TestOptimizeFallbackOllamaUnreachable(t *testing.T) {
	f := newFakeOllama(t, func(string) string { return "" })
	endpoint := f.server.URL
	f.server.Close()

	raw := "fix the bug please"
	res, err := Optimize(context.Background(), testConfig(endpoint), raw, "")
	if err != nil {
		t.Fatalf("Optimize returned error, want fallback: %v", err)
	}
	if !res.FellBack {
		t.Fatal("expected fallback when Ollama is unreachable")
	}
	if res.Output != raw {
		t.Fatalf("fallback Output = %q, want raw %q", res.Output, raw)
	}
	if !strings.Contains(res.Reason, "ollama generate failed") {
		t.Fatalf("Reason = %q, want it to mention the generate failure", res.Reason)
	}
}

func TestOptimizeFallbackModelNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "model 'qwen2.5-coder:7b' not found, try pulling it first",
		})
	}))
	defer srv.Close()

	raw := "fix the bug please"
	res, err := Optimize(context.Background(), testConfig(srv.URL), raw, "")
	if err != nil {
		t.Fatalf("Optimize returned error, want fallback: %v", err)
	}
	if !res.FellBack || res.Output != raw {
		t.Fatalf("expected fallback to raw on missing model, got FellBack=%v Output=%q", res.FellBack, res.Output)
	}
}

func TestOptimizeFallbackValidationFailure(t *testing.T) {
	f := newFakeOllama(t, func(string) string {
		return "Fix the error on the page"
	})
	raw := "виправ помилку на https://example.com/api будь ласка"

	res, err := Optimize(context.Background(), testConfig(f.server.URL), raw, "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if !res.FellBack || res.Output != raw {
		t.Fatalf("expected fallback to raw on validation failure, got FellBack=%v Output=%q", res.FellBack, res.Output)
	}
	if !strings.Contains(res.Reason, "validation failed") {
		t.Fatalf("Reason = %q, want it to mention validation failure", res.Reason)
	}
}

func TestOptimizeFallbackEmptyResponse(t *testing.T) {
	f := newFakeOllama(t, func(string) string { return "   \n  " })
	raw := "fix the bug please"

	res, err := Optimize(context.Background(), testConfig(f.server.URL), raw, "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if !res.FellBack || res.Output != raw {
		t.Fatalf("expected fallback to raw on empty response, got FellBack=%v Output=%q", res.FellBack, res.Output)
	}
	if !strings.Contains(res.Reason, "empty response") {
		t.Fatalf("Reason = %q, want it to mention the empty response", res.Reason)
	}
}

func TestOptimizeLongerValidOutputReturnsTranslation(t *testing.T) {
	verbose := strings.TrimSpace(strings.Repeat("This is a very long and verbose elaboration of the request. ", 20))
	f := newFakeOllama(t, func(string) string { return verbose })
	raw := "fix bug"

	res, err := Optimize(context.Background(), testConfig(f.server.URL), raw, "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if res.FellBack {
		t.Fatalf("valid longer output should be returned as translation, got fallback: %s", res.Reason)
	}
	if res.Output != verbose {
		t.Fatalf("Output = %q, want longer valid model output", res.Output)
	}
	if res.Outcome != "translated" {
		t.Fatalf("Outcome = %q, want translated", res.Outcome)
	}
	if res.Metrics.Reduction >= 0 {
		t.Fatalf("Reduction = %d, want negative for longer translation", res.Metrics.Reduction)
	}
}

func TestOptimizeDebugBlockSuppressedInSkillMode(t *testing.T) {
	f := newFakeOllama(t, func(string) string { return "Fix the bug" })
	raw := "виправ баг будь ласка дуже дякую"

	cfg := testConfig(f.server.URL)
	cfg.ExecutionMode = "skill-command"
	cfg.DebugForwardRawInput = true

	res, err := Optimize(context.Background(), cfg, raw, "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if res.FellBack {
		t.Fatalf("unexpected fallback: %s", res.Reason)
	}
	if strings.Contains(res.Output, debugRawInputHeader) || strings.Contains(res.Output, raw) {
		t.Fatalf("raw input leaked into skill-mode output: %q", res.Output)
	}
}

func TestOptimizeDebugBlockInPreviewMode(t *testing.T) {
	f := newFakeOllama(t, func(string) string { return "Fix the bug" })
	raw := "виправ баг будь ласка дуже дякую"

	cfg := testConfig(f.server.URL)
	cfg.ExecutionMode = "cli-preview"
	cfg.DebugForwardRawInput = true

	res, err := Optimize(context.Background(), cfg, raw, "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if !strings.Contains(res.Output, debugRawInputHeader) || !strings.HasSuffix(res.Output, raw) {
		t.Fatalf("expected debug block with raw input in preview mode, got %q", res.Output)
	}
}

func TestOptimizeIntentOverrideWins(t *testing.T) {
	f := newFakeOllama(t, func(string) string { return "Fix the bug" })
	raw := "привіт будь ласка дуже прошу зроби щось із цим завданням дякую заздалегідь"

	res, err := Optimize(context.Background(), testConfig(f.server.URL), raw, "bugfix")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if res.FellBack {
		t.Fatalf("unexpected fallback: %s", res.Reason)
	}
	if !strings.Contains(f.lastSystem, "Optimize this as a bugfix request.") {
		t.Fatalf("system prompt missing bugfix hint: %q", f.lastSystem)
	}
	if strings.Contains(f.lastSystem, "### Problem:") {
		t.Fatalf("short prompt should not use bugfix headings: %q", f.lastSystem)
	}
}

func TestOptimizeLongIntentUsesHeadings(t *testing.T) {
	f := newFakeOllama(t, func(string) string { return "Add endpoint" })
	raw := "implement a new endpoint. " + strings.Repeat("include validation tests docs constraints examples. ", 10)

	res, err := Optimize(context.Background(), testConfig(f.server.URL), raw, "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if res.FellBack {
		t.Fatalf("unexpected fallback: %s", res.Reason)
	}
	if !strings.Contains(f.lastSystem, "### Goal:") {
		t.Fatalf("system prompt missing feature headings: %q", f.lastSystem)
	}
}

func TestOptimizeMultiSpanRestored(t *testing.T) {
	f := newFakeOllama(t, func(string) string {
		return "Fix " + placeholder + " error at " + placeholder1
	})
	raw := "виправ помилку у функції `foo()` на ендпоінті https://example.com/api будь ласка дякую"

	res, err := Optimize(context.Background(), testConfig(f.server.URL), raw, "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if res.FellBack {
		t.Fatalf("unexpected fallback: %s", res.Reason)
	}
	want := "Fix `foo()` error at https://example.com/api"
	if res.Output != want {
		t.Fatalf("Output = %q, want %q", res.Output, want)
	}
	if strings.Contains(res.Output, "__ALA_PROTECTED_") {
		t.Fatalf("placeholders left unrestored in output: %q", res.Output)
	}
}

func TestOptimizeMultiSpanReorderFallsBack(t *testing.T) {
	f := newFakeOllama(t, func(string) string {
		return "Fix at " + placeholder1 + " then " + placeholder
	})
	raw := "виправ помилку у функції `foo()` на ендпоінті https://example.com/api будь ласка"

	res, err := Optimize(context.Background(), testConfig(f.server.URL), raw, "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if !res.FellBack || res.Output != raw {
		t.Fatalf("expected fallback to raw on reordered placeholders, got FellBack=%v Output=%q", res.FellBack, res.Output)
	}
	if !strings.Contains(res.Reason, "validation failed") {
		t.Fatalf("Reason = %q, want it to mention validation failure", res.Reason)
	}
}

func TestOptimizeProtectedSpansDisabled(t *testing.T) {
	f := newFakeOllama(t, func(string) string { return "Fix the error at the API" })
	raw := "виправ помилку на https://example.com/api будь ласка дуже дякую заздалегідь"

	cfg := testConfig(f.server.URL)
	cfg.ProtectedSpanPolicy.Enabled = false

	res, err := Optimize(context.Background(), cfg, raw, "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if res.FellBack {
		t.Fatalf("unexpected fallback: %s", res.Reason)
	}
	if strings.Contains(f.lastPrompt, "__ALA_PROTECTED_") {
		t.Fatalf("prompt was placeholdered despite disabled policy: %q", f.lastPrompt)
	}
	if !strings.Contains(f.lastPrompt, "https://example.com/api") {
		t.Fatalf("raw URL not passed through to the model: %q", f.lastPrompt)
	}
	if res.Output != "Fix the error at the API" {
		t.Fatalf("Output = %q, want the model response used directly", res.Output)
	}
}

func TestOptimizeSkillCommandKeepsFilePathVisible(t *testing.T) {
	root := testProjectRoot(t, "docs/translations/README.uk.md")
	f := newFakeOllama(t, func(prompt string) string {
		if !strings.Contains(prompt, "docs/translations/README.uk.md") {
			t.Fatalf("model prompt missing visible file path: %q", prompt)
		}
		if strings.Contains(prompt, "__ALA_PROTECTED_") {
			t.Fatalf("model prompt should not placeholder a soft file path: %q", prompt)
		}
		return "Use docs/translations/README.uk.md as the source sample."
	})
	raw := "Використай docs/translations/README.uk.md як зразок для перекладу інших README."

	cfg := testConfig(f.server.URL)
	cfg.ExecutionMode = "skill-command"

	res, err := OptimizeForSkillCommand(context.Background(), cfg, raw, "", root)
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if res.FellBack {
		t.Fatalf("unexpected fallback: %s", res.Reason)
	}
	if res.Output != "Use docs/translations/README.uk.md as the source sample." {
		t.Fatalf("Output = %q, want visible file path preserved", res.Output)
	}
	if res.ProtectedSpanCount != 0 || res.SoftPathCount != 1 {
		t.Fatalf("span counts = hard %d soft %d, want hard 0 soft 1", res.ProtectedSpanCount, res.SoftPathCount)
	}
}

func TestOptimizeSkillCommandFallsBackWhenSoftPathIsLost(t *testing.T) {
	root := testProjectRoot(t, "docs/translations/README.uk.md")
	f := newFakeOllama(t, func(string) string {
		return "Use the Ukrainian README as the source sample."
	})
	raw := "Використай docs/translations/README.uk.md як зразок для перекладу інших README."

	cfg := testConfig(f.server.URL)
	cfg.ExecutionMode = "skill-command"

	res, err := OptimizeForSkillCommand(context.Background(), cfg, raw, "", root)
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if !res.FellBack || res.Output != raw {
		t.Fatalf("expected fallback to raw when soft path is lost, got FellBack=%v Output=%q", res.FellBack, res.Output)
	}
	if !strings.Contains(res.Reason, "soft path validation failed") {
		t.Fatalf("Reason = %q, want soft path validation failure", res.Reason)
	}
}

func TestOptimizeDefaultConfigStillHardProtectsFilePaths(t *testing.T) {
	f := newFakeOllama(t, func(prompt string) string {
		if strings.Contains(prompt, "docs/translations/README.uk.md") {
			t.Fatalf("default Optimize prompt should not expose hard-protected file path: %q", prompt)
		}
		if !strings.Contains(prompt, placeholder) {
			t.Fatalf("default Optimize prompt missing path placeholder: %q", prompt)
		}
		return "Use " + placeholder + " as the source sample."
	})
	raw := "Використай docs/translations/README.uk.md як зразок."

	cfg := testConfig(f.server.URL)
	if cfg.ExecutionMode != "skill-command" {
		t.Fatalf("test setup expected default execution_mode skill-command, got %q", cfg.ExecutionMode)
	}

	res, err := Optimize(context.Background(), cfg, raw, "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if res.FellBack {
		t.Fatalf("unexpected fallback: %s", res.Reason)
	}
	if res.Output != "Use docs/translations/README.uk.md as the source sample." {
		t.Fatalf("Output = %q, want restored file path", res.Output)
	}
	if res.ProtectedSpanCount != 1 || res.SoftPathCount != 0 {
		t.Fatalf("span counts = hard %d soft %d, want hard 1 soft 0", res.ProtectedSpanCount, res.SoftPathCount)
	}
}

func TestOptimizeCliPreviewStillHardProtectsFilePaths(t *testing.T) {
	f := newFakeOllama(t, func(prompt string) string {
		if strings.Contains(prompt, "docs/translations/README.uk.md") {
			t.Fatalf("cli-preview prompt should not expose hard-protected file path: %q", prompt)
		}
		if !strings.Contains(prompt, placeholder) {
			t.Fatalf("cli-preview prompt missing path placeholder: %q", prompt)
		}
		return "Use " + placeholder + " as the source sample."
	})
	raw := "Використай docs/translations/README.uk.md як зразок."

	cfg := testConfig(f.server.URL)
	cfg.ExecutionMode = "cli-preview"

	res, err := Optimize(context.Background(), cfg, raw, "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if res.FellBack {
		t.Fatalf("unexpected fallback: %s", res.Reason)
	}
	if res.Output != "Use docs/translations/README.uk.md as the source sample." {
		t.Fatalf("Output = %q, want restored file path", res.Output)
	}
	if res.ProtectedSpanCount != 1 || res.SoftPathCount != 0 {
		t.Fatalf("span counts = hard %d soft %d, want hard 1 soft 0", res.ProtectedSpanCount, res.SoftPathCount)
	}
}

func TestOptimizeFallbackContextCancelled(t *testing.T) {
	f := newFakeOllama(t, func(string) string { return "Fix the bug" })
	raw := "виправ баг будь ласка дякую"

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	res, err := Optimize(ctx, testConfig(f.server.URL), raw, "")
	if err != nil {
		t.Fatalf("Optimize returned error, want fallback: %v", err)
	}
	if !res.FellBack || res.Output != raw {
		t.Fatalf("expected fallback to raw on cancelled context, got FellBack=%v Output=%q", res.FellBack, res.Output)
	}
	if !strings.Contains(res.Reason, "ollama generate failed") {
		t.Fatalf("Reason = %q, want it to mention the generate failure", res.Reason)
	}
}

func TestOptimizeIntentDetectedFromRaw(t *testing.T) {
	f := newFakeOllama(t, func(string) string { return "Add endpoint" })

	_, err := Optimize(context.Background(), testConfig(f.server.URL), "implement a new endpoint for users", "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if !strings.Contains(f.lastSystem, "Optimize this as a feature request.") {
		t.Fatalf("expected feature-intent hint in system prompt, got %q", f.lastSystem)
	}
	if strings.Contains(f.lastSystem, "### Goal:") {
		t.Fatalf("short prompt should not use feature headings, got %q", f.lastSystem)
	}
}

func TestOptimizeIntentDetectionIgnoresProtectedSpans(t *testing.T) {
	f := newFakeOllama(t, func(string) string { return "Fix " + placeholder })
	raw := "got an exception\n```\nimplement create endpoint for users\n```"

	res, err := Optimize(context.Background(), testConfig(f.server.URL), raw, "")
	if err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	if res.FellBack {
		t.Fatalf("unexpected fallback: %s", res.Reason)
	}
	if !strings.Contains(f.lastSystem, "Optimize this as a bugfix request.") {
		t.Fatalf("expected bugfix intent from the prose, got %q", f.lastSystem)
	}
	if strings.Contains(f.lastSystem, "feature request") {
		t.Fatalf("feature keywords inside a protected span must not drive intent, got %q", f.lastSystem)
	}
}
