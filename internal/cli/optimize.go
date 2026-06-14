package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/IhorShulha8/ala/internal/intent"
	"github.com/IhorShulha8/ala/internal/metrics"
	"github.com/IhorShulha8/ala/internal/pipeline"
)

func (a *app) optimize(args []string) int {
	fs := flag.NewFlagSet("optimize", flag.ContinueOnError)
	fs.SetOutput(a.stderr)
	file := fs.String("file", "", "read the raw prompt from a file instead of an argument or stdin")
	intentFlag := fs.String("intent", "", "force an intent instead of auto-detecting it")
	failClosed := fs.Bool("fail-closed", false, "internal: used by the /ala skill; on fallback, emit nothing and exit 1 instead of the raw input")
	skillMode := fs.Bool("skill-mode", false, "internal: used by the /ala skill; keep ordinary file paths visible and soft-validated")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}

	raw, err := a.resolveInput(*file, fs.Args())
	if err != nil {
		fmt.Fprintf(a.stderr, "ala optimize: %v\n", err)
		return 1
	}

	cfg, _, err := a.loadConfig()
	if err != nil {
		fmt.Fprintf(a.stderr, "ala optimize: %v\nrun `ala config init` to create a default config\n", err)
		return 1
	}

	if *intentFlag != "" && !intent.Valid(*intentFlag, cfg.Intents) {
		fmt.Fprintf(a.stderr, "ala optimize: unknown --intent %q; valid intents: %s\n",
			*intentFlag, strings.Join(intentNames(cfg.Intents), ", "))
		return 1
	}

	log := a.newLogger(cfg)
	defer log.Close()

	var result pipeline.Result
	if *skillMode {
		result, err = pipeline.OptimizeForSkillCommand(context.Background(), cfg, raw, *intentFlag, projectRoot())
	} else {
		result, err = pipeline.Optimize(context.Background(), cfg, raw, *intentFlag)
	}
	if err != nil {
		fmt.Fprintf(a.stderr, "ala optimize: %v\n", err)
		log.error("optimize setup failed", "error", err.Error())
		return 1
	}

	failedClosed := *failClosed && result.FellBack
	if failedClosed {
		fmt.Fprintf(a.stderr, "ala optimize: optimization unavailable (%s); no output emitted\n", result.Reason)
	} else {
		metrics.Report(a.stderr, result.Metrics, result.FellBack, result.Reason, result.Outcome)
		a.emit(result.Output)
	}

	log.info("optimize complete",
		"event", "optimize_complete",
		"execution_mode", cfg.ExecutionMode,
		"model", result.Model,
		"intent", result.Intent,
		"outcome", result.Outcome,
		"fell_back", result.FellBack,
		"fail_closed", failedClosed,
		"fallback_reason", result.Reason,
		"raw_input", result.RawInput,
		"ollama_prompt", result.OllamaPrompt,
		"ollama_system", result.OllamaSystem,
		"ollama_response", result.OllamaResponse,
		"optimized_output", result.OptimizedOutput,
		"final_output", result.Output,
		"input_tokens", result.Metrics.InputTokens,
		"output_tokens", result.Metrics.OutputTokens,
		"reduction", result.Metrics.Reduction,
		"reduction_percent", result.Metrics.ReductionPercent,
		"tokenizer_profile", result.Metrics.Profile,
		"metrics_mode", result.Metrics.Mode,
		"protected_spans_count", result.ProtectedSpanCount,
		"soft_paths_count", result.SoftPathCount,
		"duration_ms", result.DurationMS,
		"ollama_duration_ms", result.OllamaDurationMS,
	)
	if failedClosed {
		return 1
	}
	return 0
}

func (a *app) resolveInput(file string, positional []string) (string, error) {
	sources := 0
	if file != "" {
		sources++
	}
	if len(positional) > 0 {
		sources++
	}
	if sources > 1 {
		return "", errors.New("provide the prompt as either an argument or --file, not both")
	}

	var raw string
	switch {
	case file != "":
		b, err := os.ReadFile(file)
		if err != nil {
			return "", fmt.Errorf("read --file %s: %w", file, err)
		}
		raw = string(b)
	case len(positional) > 0:
		raw = strings.Join(positional, " ")
	default:
		b, err := io.ReadAll(a.stdin)
		if err != nil {
			return "", fmt.Errorf("read stdin: %w", err)
		}
		raw = string(b)
	}

	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("no input provided (pass a prompt argument, --file, or pipe text on stdin)")
	}
	return raw, nil
}

func projectRoot() string {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err == nil {
		if root := strings.TrimSpace(string(out)); root != "" {
			return root
		}
	}
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	if root := findGitRoot(cwd); root != "" {
		return root
	}
	return cwd
}

func findGitRoot(dir string) string {
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}
