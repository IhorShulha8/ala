package pipeline

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/IhorShulha8/ala/internal/config"
	"github.com/IhorShulha8/ala/internal/intent"
	"github.com/IhorShulha8/ala/internal/metrics"
	"github.com/IhorShulha8/ala/internal/ollama"
	"github.com/IhorShulha8/ala/internal/protect"
)

const skillCommandMode = "skill-command"

const generateTimeout = 60 * time.Second

const debugRawInputHeader = "\n\n=== ALA DEBUG: ORIGINAL INPUT ===\n"

const structuredPromptTokenThreshold = 45

type Result struct {
	Output             string
	Metrics            metrics.Metrics
	FellBack           bool
	Reason             string
	Outcome            string
	Intent             string
	Model              string
	RawInput           string
	OllamaPrompt       string
	OllamaSystem       string
	OllamaResponse     string
	OptimizedOutput    string
	ProtectedSpanCount int
	SoftPathCount      int
	DurationMS         int64
	OllamaDurationMS   int64
}

func Optimize(ctx context.Context, cfg *config.Config, raw, intentOverride string) (Result, error) {
	return optimize(ctx, cfg, raw, intentOverride, false, "")
}

func OptimizeForSkillCommand(ctx context.Context, cfg *config.Config, raw, intentOverride, projectRoot string) (Result, error) {
	cfgCopy := *cfg
	cfgCopy.ExecutionMode = skillCommandMode
	return optimize(ctx, &cfgCopy, raw, intentOverride, true, projectRoot)
}

func optimize(ctx context.Context, cfg *config.Config, raw, intentOverride string, skillMode bool, projectRoot string) (Result, error) {
	start := time.Now()
	counter, err := metrics.NewCounter(cfg.TokenizerProfile)
	if err != nil {
		return Result{}, fmt.Errorf("init token counter: %w", err)
	}

	res := Result{RawInput: raw}

	normalized := raw
	var spans []protect.Span
	var softPaths []string
	if cfg.ProtectedSpanPolicy.Enabled {
		if skillMode {
			normalized, spans, softPaths = protect.ExtractForSkillCommand(raw, cfg.ProtectedSpanPolicy.PlaceholderPrefix, projectRoot)
		} else {
			normalized, spans = protect.Extract(raw, cfg.ProtectedSpanPolicy.PlaceholderPrefix)
		}
	}
	res.OllamaPrompt = normalized
	res.ProtectedSpanCount = len(spans)
	res.SoftPathCount = len(softPaths)

	intentName := intentOverride
	if intentName == "" {
		intentName = intent.Detect(normalized, cfg.Intents)
	}
	res.Intent = intentName

	inputTokens := counter.Count(raw)
	headings := ""
	if shouldUseHeadings(raw, spans, intentName, inputTokens) {
		headings = intent.Headings(intentName, cfg.Intents)
	}

	system := buildSystem(cfg.CoreTranslationInstruction, intentName, headings)
	model := cfg.ActiveModel()
	res.OllamaSystem = system
	res.Model = model

	client := ollama.New(cfg.OllamaEndpoint, cfg.Temperature, cfg.TopP)
	genCtx, cancel := context.WithTimeout(ctx, generateTimeout)
	defer cancel()

	ollamaStart := time.Now()
	response, err := client.Generate(genCtx, model, system, normalized)
	res.OllamaDurationMS = time.Since(ollamaStart).Milliseconds()
	if err != nil {
		return fallback(counter, cfg, res, fmt.Sprintf("ollama generate failed: %v", err), start), nil
	}
	response = strings.TrimSpace(response)
	res.OllamaResponse = response

	if response == "" {
		return fallback(counter, cfg, res, "ollama returned an empty response", start), nil
	}
	if err := protect.Validate(response, spans, cfg.ProtectedSpanPolicy.PlaceholderPrefix); err != nil {
		return fallback(counter, cfg, res, fmt.Sprintf("protected-span validation failed: %v", err), start), nil
	}
	if err := protect.ValidateSoftPaths(response, softPaths); err != nil {
		return fallback(counter, cfg, res, fmt.Sprintf("soft path validation failed: %v", err), start), nil
	}

	optimized := protect.Restore(response, spans)
	res.OptimizedOutput = optimized

	m := metrics.Compute(counter, raw, optimized)
	m.Mode = cfg.MetricsMode
	res.Metrics = m

	res.Outcome = "optimized"
	if m.OutputTokens >= m.InputTokens {
		res.Outcome = "translated"
	}

	output := optimized
	// Metrics are measured on the optimized prompt only; the debug block below is a
	// preview-mode diagnostic and is intentionally excluded from the token counts.
	if cfg.DebugForwardRawInput && cfg.ExecutionMode != skillCommandMode {
		output += debugRawInputHeader + raw
	}
	res.Output = output
	res.DurationMS = time.Since(start).Milliseconds()
	return res, nil
}

func shouldUseHeadings(raw string, spans []protect.Span, intentName string, inputTokens int) bool {
	if intentName == "generic" {
		return false
	}
	if inputTokens >= structuredPromptTokenThreshold {
		return true
	}
	if strings.Contains(raw, "\n") {
		return true
	}
	return len(spans) >= 2
}

func buildSystem(coreInstruction, intentName, headings string) string {
	var b strings.Builder
	b.WriteString(coreInstruction)
	if intentName != "" && intentName != "generic" {
		b.WriteString("\n\nOptimize this as a ")
		b.WriteString(intentName)
		b.WriteString(" request.")
	}
	if headings == "" {
		return b.String()
	}
	b.WriteString("\n\nUse these section headings only when the translated content naturally fits them. ")
	b.WriteString("Omit headings that would be empty:\n")
	b.WriteString(headings)
	return b.String()
}

// fallback finalizes a partially-built result as a safe fallback to the raw
// input. All fields populated on res before the failure (model, intent, prompt,
// span counts, durations) are preserved.
func fallback(counter *metrics.Counter, cfg *config.Config, res Result, reason string, start time.Time) Result {
	m := metrics.Compute(counter, res.RawInput, res.RawInput)
	m.Mode = cfg.MetricsMode
	res.Metrics = m
	res.Output = res.RawInput
	res.FellBack = true
	res.Reason = reason
	res.Outcome = "fallback"
	res.DurationMS = time.Since(start).Milliseconds()
	return res
}
