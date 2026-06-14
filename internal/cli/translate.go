package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/IhorShulha8/ala/internal/config"
	"github.com/IhorShulha8/ala/internal/pipeline"
)

const translateBudget = 45 * time.Second

func (a *app) translate(args []string) int {
	if len(args) > 0 {
		switch args[0] {
		case "on":
			return a.trSetEnabled(args[1:], true)
		case "off":
			return a.trSetEnabled(args[1:], false)
		case "lang":
			return a.trLang(args[1:])
		case "hook":
			return a.trHook(args[1:])
		}
	}

	fs := flag.NewFlagSet("tr", flag.ContinueOnError)
	fs.SetOutput(a.stderr)
	file := fs.String("file", "", "read the English text from a file instead of an argument or stdin")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}

	text, err := a.resolveInput(*file, fs.Args())
	if err != nil {
		fmt.Fprintf(a.stderr, "ala tr: %v\n", err)
		return 1
	}

	cfg, _, err := a.loadConfig()
	if err != nil {
		fmt.Fprintf(a.stderr, "ala tr: %v\nrun `ala config init` to create a default config\n", err)
		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), translateBudget)
	defer cancel()

	res, err := translateConfiguredResponse(ctx, cfg, text)
	if err != nil {
		if errors.Is(err, pipeline.ErrNoProse) {
			fmt.Fprintln(a.stderr, "ala tr: ollama could not translate the input")
		} else {
			fmt.Fprintf(a.stderr, "ala tr: %v\n", err)
		}
		return 1
	}
	reportTranslationStatus(a.stderr, "ala tr", res, cfg.ResponseTranslationLanguage)
	a.emit(res.Output)
	return 0
}

func translateConfiguredResponse(ctx context.Context, cfg *config.Config, text string) (pipeline.TranslateResult, error) {
	lang := config.NormalizeTranslationLanguage(cfg.ResponseTranslationLanguage)
	if !config.SupportedTranslationLanguage(lang) {
		return pipeline.TranslateResult{}, fmt.Errorf("response_translation_language %q is not supported; use one of: %s", cfg.ResponseTranslationLanguage, config.SupportedTranslationLanguages())
	}
	return pipeline.TranslateResponse(ctx, cfg, text, lang)
}

func reportTranslationStatus(stderr io.Writer, prefix string, res pipeline.TranslateResult, lang string) {
	if !res.DedicatedModel {
		fmt.Fprintf(stderr, "%s: no dedicated prose model configured (response_translation_model_profile); translation quality may be poor\n", prefix)
	}
	if res.SpanValidationFailures > 0 {
		fmt.Fprintf(stderr, "%s: %d chunk(s) fell back to English after protected-span validation failed\n", prefix, res.SpanValidationFailures)
	}
	fmt.Fprintf(stderr, "ALA translated response to %s (%d/%d prose chunks); display only, adds output tokens\n",
		config.NormalizeTranslationLanguage(lang), res.TranslatedChunks, res.ProseChunks)
}
