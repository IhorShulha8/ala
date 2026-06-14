//go:build integration

package pipeline

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IhorShulha8/ala/internal/config"
	"github.com/IhorShulha8/ala/internal/ollama"
	"github.com/IhorShulha8/ala/internal/protect"
)

func integrationConfig() *config.Config {
	cfg := config.Defaults()
	cfg.ModelProfile = "balanced"
	return cfg
}

var (
	ollamaCheckOnce sync.Once
	ollamaSkipMsg   string
)

// requireOllama checks Ollama connectivity and model availability once, on the
// first integration test that runs, and caches the result so later tests reuse
// it instead of each re-dialing the endpoint.
func requireOllama(t *testing.T, cfg *config.Config) {
	t.Helper()
	ollamaCheckOnce.Do(func() { ollamaSkipMsg = checkOllama(cfg) })
	if ollamaSkipMsg != "" {
		t.Skip(ollamaSkipMsg)
	}
}

func checkOllama(cfg *config.Config) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := ollama.New(cfg.OllamaEndpoint, cfg.Temperature, cfg.TopP)
	models, err := client.ListModels(ctx)
	if err != nil {
		return fmt.Sprintf("skipping integration test: ollama %s unreachable: %v", cfg.OllamaEndpoint, err)
	}
	model := cfg.ActiveModel()
	if !slices.Contains(models, model) {
		return fmt.Sprintf("skipping integration test: model %s not installed (run `ollama pull %s`)", model, model)
	}
	return ""
}

func fixture(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", rel))
	if err != nil {
		t.Fatalf("read fixture %s: %v", rel, err)
	}
	return strings.TrimSpace(string(data))
}

func listFixtures(t *testing.T, sub string) []string {
	t.Helper()
	dir := filepath.Join("..", "..", "testdata", sub)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read fixtures dir %s: %v", sub, err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".txt") {
			names = append(names, filepath.Join(sub, e.Name()))
		}
	}
	return names
}

func TestIntegrationOptimizeCorpus(t *testing.T) {
	cfg := integrationConfig()
	requireOllama(t, cfg)

	fixtures := listFixtures(t, "inputs")
	reduced := 0
	for _, rel := range fixtures {
		raw := fixture(t, rel)
		res, err := Optimize(context.Background(), cfg, raw, "")
		if err != nil {
			t.Fatalf("%s: Optimize returned setup error: %v", rel, err)
		}
		if res.Output == "" {
			t.Errorf("%s: empty output", rel)
		}
		if strings.Contains(res.Output, cfg.ProtectedSpanPolicy.PlaceholderPrefix) {
			t.Errorf("%s: placeholder leaked into output: %q", rel, res.Output)
		}
		if res.FellBack {
			t.Logf("%s: fell back (%s)", rel, res.Reason)
			continue
		}
		if res.Metrics.OutputTokens >= res.Metrics.InputTokens {
			t.Errorf("%s: not fellback but output not smaller (in=%d out=%d)",
				rel, res.Metrics.InputTokens, res.Metrics.OutputTokens)
		}
		reduced++
		t.Logf("%s: %d -> %d tokens (%.1f%%)",
			rel, res.Metrics.InputTokens, res.Metrics.OutputTokens, res.Metrics.ReductionPercent)
	}

	if reduced*2 < len(fixtures) {
		t.Errorf("only %d of %d inputs were reduced; the model integration appears degraded", reduced, len(fixtures))
	}
}

func TestIntegrationPlaceholderSurvival(t *testing.T) {
	cfg := integrationConfig()
	requireOllama(t, cfg)

	fixtures := listFixtures(t, "protected")
	survived := 0
	for _, rel := range fixtures {
		raw := fixture(t, rel)
		_, spans := protect.Extract(raw, cfg.ProtectedSpanPolicy.PlaceholderPrefix)
		if len(spans) == 0 {
			t.Fatalf("%s: fixture has no protected spans to test", rel)
		}

		res, err := Optimize(context.Background(), cfg, raw, "")
		if err != nil {
			t.Fatalf("%s: Optimize returned setup error: %v", rel, err)
		}
		if strings.Contains(res.Output, cfg.ProtectedSpanPolicy.PlaceholderPrefix) {
			t.Errorf("%s: raw placeholder leaked into output: %q", rel, res.Output)
		}
		if res.FellBack {
			t.Logf("%s: fell back (%s)", rel, res.Reason)
			continue
		}
		ok := true
		for _, s := range spans {
			if !strings.Contains(res.Output, s.Original) {
				ok = false
				t.Errorf("%s: protected span %q missing from non-fallback output: %q", rel, s.Original, res.Output)
			}
		}
		if ok {
			survived++
			t.Logf("%s: %d span(s) survived verbatim", rel, len(spans))
		}
	}

	if survived*2 < len(fixtures) {
		t.Errorf("only %d of %d protected inputs survived without fallback; placeholder round-trip appears degraded", survived, len(fixtures))
	}
}

func TestIntegrationNetReduction(t *testing.T) {
	cfg := integrationConfig()
	requireOllama(t, cfg)

	raw := fixture(t, "inputs/bugfix.txt")
	res, err := Optimize(context.Background(), cfg, raw, "")
	if err != nil {
		t.Fatalf("Optimize returned setup error: %v", err)
	}
	if res.FellBack {
		t.Fatalf("expected a real reduction on a verbose prompt, but fell back: %s", res.Reason)
	}
	if res.Metrics.Reduction <= 0 {
		t.Fatalf("expected positive token reduction, got %d (in=%d out=%d)",
			res.Metrics.Reduction, res.Metrics.InputTokens, res.Metrics.OutputTokens)
	}
	t.Logf("net reduction: %d -> %d tokens (%.1f%%)",
		res.Metrics.InputTokens, res.Metrics.OutputTokens, res.Metrics.ReductionPercent)
}

func TestIntegrationFallbackOllamaStopped(t *testing.T) {
	cfg := integrationConfig()
	cfg.OllamaEndpoint = "http://127.0.0.1:1"

	raw := fixture(t, "inputs/bugfix.txt")
	res, err := Optimize(context.Background(), cfg, raw, "")
	if err != nil {
		t.Fatalf("Optimize returned error, want safe fallback: %v", err)
	}
	if !res.FellBack || res.Output != raw {
		t.Fatalf("expected fallback to raw when Ollama is down, got FellBack=%v Output=%q", res.FellBack, res.Output)
	}
	if !strings.Contains(res.Reason, "ollama") {
		t.Fatalf("Reason = %q, want it to mention the ollama failure", res.Reason)
	}
}
