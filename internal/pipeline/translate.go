package pipeline

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/IhorShulha8/ala/internal/config"
	"github.com/IhorShulha8/ala/internal/ollama"
	"github.com/IhorShulha8/ala/internal/protect"
)

var ErrNoProse = errors.New("no prose translated")

var errSpanValidationFailed = errors.New("protected span validation failed")

type TranslateResult struct {
	Output                 string
	Model                  string
	DedicatedModel         bool
	ProseChunks            int
	TranslatedChunks       int
	SpanValidationFailures int
}

var (
	leadingPipeTableLineRe = regexp.MustCompile(`^\s*\|`)
	pipeTableLineRe        = regexp.MustCompile(`\S\s*\|\s*\S`)
)

type block struct {
	text      string
	translate bool
}

func TranslateResponse(ctx context.Context, cfg *config.Config, text, lang string) (TranslateResult, error) {
	model, dedicated := cfg.TranslationModel()
	client := ollama.New(cfg.OllamaEndpoint, cfg.Temperature, cfg.TopP)
	system := buildTranslateSystem(cfg.ResponseTranslationInstruction, lang)

	res := TranslateResult{Model: model, DedicatedModel: dedicated}
	var out strings.Builder
	for i, blk := range splitBlocks(text) {
		if i > 0 {
			out.WriteByte('\n')
		}
		if !blk.translate {
			out.WriteString(blk.text)
			continue
		}
		res.ProseChunks++
		translated, err := translateChunk(ctx, client, cfg, model, system, blk.text)
		if err != nil {
			if errors.Is(err, errSpanValidationFailed) {
				res.SpanValidationFailures++
				out.WriteString(blk.text)
				continue
			}
			return TranslateResult{}, err
		}
		if translated == "" {
			out.WriteString(blk.text)
			continue
		}
		res.TranslatedChunks++
		out.WriteString(translated)
	}

	if res.TranslatedChunks == 0 {
		return TranslateResult{}, fmt.Errorf("%w (empty input, all code, or every chunk fell back)", ErrNoProse)
	}
	res.Output = out.String()
	return res, nil
}

func translateChunk(ctx context.Context, client *ollama.Client, cfg *config.Config, model, system, chunk string) (string, error) {
	normalized := chunk
	var spans []protect.Span
	if cfg.ProtectedSpanPolicy.Enabled {
		normalized, spans = protect.Extract(chunk, cfg.ProtectedSpanPolicy.PlaceholderPrefix)
	}

	response, err := client.Generate(ctx, model, system, normalized)
	if err != nil {
		return "", fmt.Errorf("ollama generate failed: %w", err)
	}
	response = strings.TrimSpace(response)
	if response == "" {
		return "", nil
	}
	if err := protect.ValidateUnordered(response, spans, cfg.ProtectedSpanPolicy.PlaceholderPrefix); err != nil {
		return "", fmt.Errorf("%w: %v", errSpanValidationFailed, err)
	}
	return protect.Restore(response, spans), nil
}

func splitBlocks(text string) []block {
	lines := strings.Split(text, "\n")
	var blocks []block
	var prose, verbatim []string

	flushProse := func() {
		if len(prose) > 0 {
			blocks = append(blocks, block{text: strings.Join(prose, "\n"), translate: true})
			prose = nil
		}
	}
	flushVerbatim := func() {
		if len(verbatim) > 0 {
			blocks = append(blocks, block{text: strings.Join(verbatim, "\n")})
			verbatim = nil
		}
	}

	fence := ""
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case fence != "":
			verbatim = append(verbatim, line)
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
		case fenceMarker(trimmed) != "":
			flushProse()
			fence = fenceMarker(trimmed)
			verbatim = append(verbatim, line)
		case trimmed == "" || isVerbatimLine(line):
			flushProse()
			verbatim = append(verbatim, line)
		default:
			flushVerbatim()
			prose = append(prose, line)
		}
	}
	flushProse()
	flushVerbatim()
	return blocks
}

func fenceMarker(trimmed string) string {
	switch {
	case strings.HasPrefix(trimmed, "```"):
		return "```"
	case strings.HasPrefix(trimmed, "~~~"):
		return "~~~"
	default:
		return ""
	}
}

func isVerbatimLine(line string) bool {
	if strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t") {
		return true
	}
	return leadingPipeTableLineRe.MatchString(line) || pipeTableLineRe.MatchString(line)
}

func buildTranslateSystem(instruction, lang string) string {
	return instruction + "\n\nTarget language: " + config.LanguageName(lang) + "."
}
