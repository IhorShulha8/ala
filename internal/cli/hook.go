package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/IhorShulha8/ala/internal/pipeline"
)

const translationInstruction = `A translated copy of your previous answer, produced by the ALA local translator, follows below. Post it as a brief follow-up message, verbatim and exactly as written. Do not translate anything yourself — the text is already translated. Do not change, repeat, or retract your previous answer; this only adds a translation after it. Your follow-up message should contain only the text below.`

type stopHookInput struct {
	TranscriptPath string `json:"transcript_path"`
	StopHookActive bool   `json:"stop_hook_active"`
}

type stopHookOutput struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

func (a *app) hook(args []string) int {
	if len(args) == 0 || args[0] != "stop" {
		fmt.Fprintln(a.stderr, "ala hook: expected a subcommand: stop")
		return 1
	}
	return a.hookStop()
}

func (a *app) hookStop() int {
	var in stopHookInput
	if err := json.NewDecoder(a.stdin).Decode(&in); err != nil {
		fmt.Fprintf(a.stderr, "ala hook stop: decode input: %v\n", err)
		return 0
	}

	if in.StopHookActive {
		return 0
	}

	cfg, _, err := a.loadConfig()
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(a.stderr, "ala hook stop: %v\n", err)
		}
		return 0
	}
	if !cfg.ResponseTranslation {
		return 0
	}

	answer, err := lastAssistantText(in.TranscriptPath)
	if err != nil {
		fmt.Fprintf(a.stderr, "ala hook stop: read transcript: %v\n", err)
		return 0
	}
	if strings.TrimSpace(answer) == "" {
		return 0
	}

	ctx, cancel := context.WithTimeout(context.Background(), translateBudget)
	defer cancel()

	res, err := translateConfiguredResponse(ctx, cfg, answer)
	if err != nil {
		if errors.Is(err, pipeline.ErrNoProse) {
			fmt.Fprintln(a.stderr, "ala hook stop: ollama could not translate the answer")
			return 0
		}
		fmt.Fprintf(a.stderr, "ala hook stop: %v\n", err)
		return 0
	}
	reportTranslationStatus(a.stderr, "ala hook stop", res, cfg.ResponseTranslationLanguage)

	out := stopHookOutput{
		Decision: "block",
		Reason:   translationInstruction + "\n\n---\n**Translation:**\n" + res.Output,
	}
	if err := json.NewEncoder(a.stdout).Encode(out); err != nil {
		fmt.Fprintf(a.stderr, "ala hook stop: encode output: %v\n", err)
		return 0
	}
	return 0
}

type transcriptEntry struct {
	Type    string `json:"type"`
	Message struct {
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func lastAssistantText(transcriptPath string) (string, error) {
	path, err := expandHome(transcriptPath)
	if err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)

	last := ""
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var entry transcriptEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}
		if entry.Type != "assistant" && entry.Message.Role != "assistant" {
			continue
		}
		if text := assistantText(entry.Message.Content); text != "" {
			last = text
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return last, nil
}

func assistantText(content json.RawMessage) string {
	if len(content) == 0 {
		return ""
	}
	var blocks []contentBlock
	if err := json.Unmarshal(content, &blocks); err == nil {
		var b strings.Builder
		for _, blk := range blocks {
			if blk.Type == "text" && blk.Text != "" {
				if b.Len() > 0 {
					b.WriteString("\n\n")
				}
				b.WriteString(blk.Text)
			}
		}
		return b.String()
	}
	var s string
	if err := json.Unmarshal(content, &s); err == nil {
		return s
	}
	return ""
}
