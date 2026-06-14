package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/IhorShulha8/ala/internal/config"
	"github.com/IhorShulha8/ala/internal/ollama"
)

const diagnosticTimeout = 15 * time.Second

func (a *app) config(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(a.stderr, "ala config: expected a subcommand: init | validate")
		return 1
	}
	switch args[0] {
	case "init":
		return a.configInit()
	case "validate":
		return a.configValidate()
	default:
		fmt.Fprintf(a.stderr, "ala config: unknown subcommand %q (expected init | validate)\n", args[0])
		return 1
	}
}

func (a *app) configInit() int {
	path, err := a.resolveConfigPath()
	if err != nil {
		fmt.Fprintf(a.stderr, "ala config init: %v\n", err)
		return 1
	}
	if _, err := os.Stat(path); err == nil {
		fmt.Fprintf(a.stderr, "ala config init: config already exists at %s; not overwriting\n", path)
		return 1
	} else if !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(a.stderr, "ala config init: %v\n", err)
		return 1
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fmt.Fprintf(a.stderr, "ala config init: create config dir: %v\n", err)
		return 1
	}
	data, err := json.MarshalIndent(config.Defaults(), "", "  ")
	if err != nil {
		fmt.Fprintf(a.stderr, "ala config init: encode defaults: %v\n", err)
		return 1
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		fmt.Fprintf(a.stderr, "ala config init: write %s: %v\n", path, err)
		return 1
	}
	fmt.Fprintf(a.stderr, "wrote default config to %s\n", path)
	return 0
}

func (a *app) configValidate() int {
	path, err := a.resolveConfigPath()
	if err != nil {
		fmt.Fprintf(a.stderr, "ala config validate: %v\n", err)
		return 1
	}
	cfg, err := config.Load(path)
	if err != nil {
		fmt.Fprintf(a.stderr, "config invalid: %v\n", err)
		return 1
	}
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(a.stderr, "config invalid (%s): %v\n", path, err)
		return 1
	}
	fmt.Fprintf(a.stderr, "config OK: %s\n", path)
	return 0
}

func (a *app) doctor() int {
	ok := true
	report := func(pass bool, format string, args ...any) {
		mark := "FAIL"
		if pass {
			mark = "OK"
		} else {
			ok = false
		}
		fmt.Fprintf(a.stderr, "[%s] %s\n", mark, fmt.Sprintf(format, args...))
	}

	path, err := a.resolveConfigPath()
	if err != nil {
		report(false, "config path: %v", err)
		return 1
	}
	cfg, err := config.Load(path)
	if err != nil {
		report(false, "config: %v", err)
		return 1
	}
	if err := cfg.Validate(); err != nil {
		report(false, "config invalid: %v", err)
	} else {
		report(true, "config valid: %s", path)
	}

	model := cfg.ActiveModel()
	ctx, cancel := context.WithTimeout(context.Background(), diagnosticTimeout)
	defer cancel()
	client := ollama.New(cfg.OllamaEndpoint, cfg.Temperature, cfg.TopP)
	models, err := client.ListModels(ctx)
	if err != nil {
		report(false, "ollama %s unreachable: %v", cfg.OllamaEndpoint, err)
	} else {
		report(true, "ollama reachable at %s (%d models)", cfg.OllamaEndpoint, len(models))
		if slices.Contains(models, model) {
			report(true, "configured model present: %s", model)
		} else {
			report(false, "configured model missing: %s (run `ollama pull %s`)", model, model)
		}
	}

	if err := checkLogDirWritable(cfg); err != nil {
		report(false, "log directory: %v", err)
	} else {
		report(true, "log directory writable")
	}

	if !ok {
		return 1
	}
	return 0
}

func (a *app) models(args []string) int {
	if len(args) == 0 || args[0] != "test" {
		fmt.Fprintln(a.stderr, "ala models: expected a subcommand: test")
		return 1
	}
	return a.modelsTest()
}

func (a *app) modelsTest() int {
	cfg, _, err := a.loadConfig()
	if err != nil {
		fmt.Fprintf(a.stderr, "ala models test: %v\n", err)
		return 1
	}
	model := cfg.ActiveModel()

	ctx, cancel := context.WithTimeout(context.Background(), diagnosticTimeout)
	defer cancel()
	client := ollama.New(cfg.OllamaEndpoint, cfg.Temperature, cfg.TopP)

	models, err := client.ListModels(ctx)
	if err != nil {
		fmt.Fprintf(a.stderr, "ala models test: ollama %s unreachable: %v\n", cfg.OllamaEndpoint, err)
		return 1
	}
	fmt.Fprintf(a.stderr, "available models: %d\n", len(models))
	if !slices.Contains(models, model) {
		fmt.Fprintf(a.stderr, "ala models test: configured model %s not installed (run `ollama pull %s`)\n", model, model)
		return 1
	}

	if _, err := client.Generate(ctx, model, "", "ping"); err != nil {
		fmt.Fprintf(a.stderr, "ala models test: model %s failed to generate: %v\n", model, err)
		return 1
	}
	fmt.Fprintf(a.stderr, "model OK: %s responded to a test prompt\n", model)
	return 0
}

func checkLogDirWritable(cfg *config.Config) error {
	if !cfg.Logging.Enabled {
		return nil
	}
	path, err := expandHome(cfg.Logging.LogFile)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}
	probe := filepath.Join(dir, ".ala-write-probe")
	if err := os.WriteFile(probe, []byte{}, 0o644); err != nil {
		return fmt.Errorf("write to %s: %w", dir, err)
	}
	_ = os.Remove(probe)
	return nil
}
