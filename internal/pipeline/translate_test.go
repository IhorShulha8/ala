package pipeline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type recordingOllama struct {
	server *httptest.Server
	mu     sync.Mutex
	calls  []string
}

func newRecordingOllama(t *testing.T, reply func(prompt string) string) *recordingOllama {
	t.Helper()
	r := &recordingOllama{}
	r.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			System string `json:"system"`
			Prompt string `json:"prompt"`
		}
		_ = json.NewDecoder(req.Body).Decode(&body)
		r.mu.Lock()
		r.calls = append(r.calls, body.Prompt)
		r.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]string{"response": reply(body.Prompt)})
	}))
	t.Cleanup(r.server.Close)
	return r
}

func (r *recordingOllama) sentPrompts() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, len(r.calls))
	copy(out, r.calls)
	return out
}

func sentAny(prompts []string, substr string) bool {
	for _, p := range prompts {
		if strings.Contains(p, substr) {
			return true
		}
	}
	return false
}

func TestTranslateResponseKeepsCodeVerbatimTranslatesProse(t *testing.T) {
	r := newRecordingOllama(t, func(prompt string) string { return "T:" + prompt })
	input := "Hello world.\n\n```\ncode here\n```\n\nDone."

	res, err := TranslateResponse(context.Background(), testConfig(r.server.URL), input, "uk")
	if err != nil {
		t.Fatalf("TranslateResponse: %v", err)
	}
	if !strings.Contains(res.Output, "```\ncode here\n```") {
		t.Fatalf("code block not preserved byte-for-byte: %q", res.Output)
	}
	if !strings.Contains(res.Output, "T:Hello world.") || !strings.Contains(res.Output, "T:Done.") {
		t.Fatalf("prose was not translated: %q", res.Output)
	}
	if sentAny(r.sentPrompts(), "code here") {
		t.Fatalf("code content was sent to the model: %v", r.sentPrompts())
	}
	if res.ProseChunks != 2 || res.TranslatedChunks != 2 {
		t.Fatalf("ProseChunks=%d TranslatedChunks=%d, want 2/2", res.ProseChunks, res.TranslatedChunks)
	}
}

func TestTranslateResponseProtectedSpansSurviveReorder(t *testing.T) {
	r := newRecordingOllama(t, func(string) string {
		return placeholder1 + " <- " + placeholder
	})
	input := "see `foo()` at https://x.io/a"

	res, err := TranslateResponse(context.Background(), testConfig(r.server.URL), input, "uk")
	if err != nil {
		t.Fatalf("TranslateResponse: %v", err)
	}
	if !strings.Contains(res.Output, "https://x.io/a") || !strings.Contains(res.Output, "`foo()`") {
		t.Fatalf("protected spans not restored after reorder: %q", res.Output)
	}
	if strings.Contains(res.Output, "__ALA_PROTECTED_") {
		t.Fatalf("placeholder left unrestored: %q", res.Output)
	}
	if res.TranslatedChunks != 1 {
		t.Fatalf("TranslatedChunks=%d, want 1", res.TranslatedChunks)
	}
}

func TestTranslateResponseChunkFallsBackOthersTranslate(t *testing.T) {
	r := newRecordingOllama(t, func(prompt string) string {
		if strings.Contains(prompt, "__ALA_PROTECTED_") {
			return "totally dropped the placeholder"
		}
		return "T:" + prompt
	})
	input := "broken `x()` here\n\nfine line"

	res, err := TranslateResponse(context.Background(), testConfig(r.server.URL), input, "uk")
	if err != nil {
		t.Fatalf("TranslateResponse: %v", err)
	}
	if !strings.Contains(res.Output, "broken `x()` here") {
		t.Fatalf("chunk that dropped a placeholder should fall back to English: %q", res.Output)
	}
	if !strings.Contains(res.Output, "T:fine line") {
		t.Fatalf("the other chunk should still translate: %q", res.Output)
	}
	if res.ProseChunks != 2 || res.TranslatedChunks != 1 {
		t.Fatalf("ProseChunks=%d TranslatedChunks=%d, want 2/1", res.ProseChunks, res.TranslatedChunks)
	}
}

func TestTranslateResponseAllChunksFailIsError(t *testing.T) {
	r := newRecordingOllama(t, func(string) string { return "no placeholder at all" })
	input := "only `code()` here"

	_, err := TranslateResponse(context.Background(), testConfig(r.server.URL), input, "uk")
	if err == nil {
		t.Fatal("expected error when every chunk falls back, got nil")
	}
}

func TestTranslateResponseOllamaDownIsError(t *testing.T) {
	r := newRecordingOllama(t, func(string) string { return "T:x" })
	endpoint := r.server.URL
	r.server.Close()

	_, err := TranslateResponse(context.Background(), testConfig(endpoint), "translate this please", "uk")
	if err == nil {
		t.Fatal("expected error when Ollama is unreachable, got nil")
	}
}

func TestTranslateResponseUnbalancedFenceCopiedVerbatim(t *testing.T) {
	r := newRecordingOllama(t, func(prompt string) string { return "T:" + prompt })
	input := "intro\n\n```\nunclosed code"

	res, err := TranslateResponse(context.Background(), testConfig(r.server.URL), input, "uk")
	if err != nil {
		t.Fatalf("TranslateResponse: %v", err)
	}
	if !strings.Contains(res.Output, "```\nunclosed code") {
		t.Fatalf("unbalanced fence tail not preserved verbatim: %q", res.Output)
	}
	if sentAny(r.sentPrompts(), "unclosed code") {
		t.Fatalf("half-open fence content was sent to the model: %v", r.sentPrompts())
	}
	if res.TranslatedChunks != 1 {
		t.Fatalf("TranslatedChunks=%d, want 1 (only the intro)", res.TranslatedChunks)
	}
}

func TestTranslateResponseTildeFenceCopiedVerbatim(t *testing.T) {
	r := newRecordingOllama(t, func(prompt string) string { return "T:" + prompt })
	input := "intro\n\n~~~go\nfmt.Println(\"hi\")\n~~~\n\nDone."

	res, err := TranslateResponse(context.Background(), testConfig(r.server.URL), input, "uk")
	if err != nil {
		t.Fatalf("TranslateResponse: %v", err)
	}
	if !strings.Contains(res.Output, "~~~go\nfmt.Println(\"hi\")\n~~~") {
		t.Fatalf("tilde fence not preserved verbatim: %q", res.Output)
	}
	if sentAny(r.sentPrompts(), "fmt.Println") {
		t.Fatalf("tilde fence content was sent to the model: %v", r.sentPrompts())
	}
	if res.ProseChunks != 2 || res.TranslatedChunks != 2 {
		t.Fatalf("ProseChunks=%d TranslatedChunks=%d, want 2/2", res.ProseChunks, res.TranslatedChunks)
	}
}

func TestTranslateResponseListLinesTranslatedTableLinesKeptVerbatim(t *testing.T) {
	r := newRecordingOllama(t, func(prompt string) string { return "T:" + prompt })
	input := "intro line\n\n- first item\n- second item\n\n| a | b |\n| - | - |"

	res, err := TranslateResponse(context.Background(), testConfig(r.server.URL), input, "uk")
	if err != nil {
		t.Fatalf("TranslateResponse: %v", err)
	}
	if !strings.Contains(res.Output, "T:- first item\n- second item") {
		t.Fatalf("list items should be translated together: %q", res.Output)
	}
	if !strings.Contains(res.Output, "| a | b |") {
		t.Fatalf("table rows should be kept verbatim: %q", res.Output)
	}
	if !strings.Contains(res.Output, "T:intro line") {
		t.Fatalf("prose intro should be translated: %q", res.Output)
	}
	if !sentAny(r.sentPrompts(), "first item") {
		t.Fatalf("list content should be sent to the model: %v", r.sentPrompts())
	}
	if res.ProseChunks != 2 {
		t.Fatalf("ProseChunks=%d, want 2 (intro and list)", res.ProseChunks)
	}
}

func TestTranslateResponsePipeTableWithoutLeadingPipeKeptVerbatim(t *testing.T) {
	r := newRecordingOllama(t, func(prompt string) string { return "T:" + prompt })
	input := "intro line\n\nName | Value\n--- | ---\nTimeout | 30s\n\nDone."

	res, err := TranslateResponse(context.Background(), testConfig(r.server.URL), input, "uk")
	if err != nil {
		t.Fatalf("TranslateResponse: %v", err)
	}
	if !strings.Contains(res.Output, "Name | Value\n--- | ---\nTimeout | 30s") {
		t.Fatalf("pipe table without leading pipe should be kept verbatim: %q", res.Output)
	}
	if sentAny(r.sentPrompts(), "Timeout | 30s") {
		t.Fatalf("pipe table content should not be sent to the model: %v", r.sentPrompts())
	}
	if res.ProseChunks != 2 || res.TranslatedChunks != 2 {
		t.Fatalf("ProseChunks=%d TranslatedChunks=%d, want 2/2", res.ProseChunks, res.TranslatedChunks)
	}
}

func TestTranslateResponseListInlineCodeProtected(t *testing.T) {
	r := newRecordingOllama(t, func(prompt string) string { return "T:" + prompt })
	input := "- Keep `AuthService` unchanged"

	res, err := TranslateResponse(context.Background(), testConfig(r.server.URL), input, "uk")
	if err != nil {
		t.Fatalf("TranslateResponse: %v", err)
	}
	if !strings.Contains(res.Output, "`AuthService`") {
		t.Fatalf("inline code in list item was not restored: %q", res.Output)
	}
	if sentAny(r.sentPrompts(), "AuthService") {
		t.Fatalf("inline code should be protected before list translation: %v", r.sentPrompts())
	}
}

func TestTranslateResponseEmptyInputIsError(t *testing.T) {
	r := newRecordingOllama(t, func(string) string { return "T:x" })
	if _, err := TranslateResponse(context.Background(), testConfig(r.server.URL), "   \n\n  ", "uk"); err == nil {
		t.Fatal("expected error for whitespace-only input, got nil")
	}
}

func TestBuildTranslateSystemUsesTargetLanguageNames(t *testing.T) {
	tests := map[string]string{
		"uk":       "Target language: Ukrainian.",
		"ru":       "Target language: Russian.",
		"de":       "Target language: German.",
		"fr":       "Target language: French.",
		"es":       "Target language: Spanish.",
		"ro":       "Target language: Romanian.",
		"pl":       "Target language: Polish.",
		"pt":       "Target language: Portuguese.",
		"ja":       "Target language: Japanese.",
		"zh":       "Target language: Simplified Chinese.",
		"hi":       "Target language: Hindi.",
		"hinglish": "Target language: Hinglish written in Latin script, not plain English; mix Hindi grammar with English technical terms.",
		"id":       "Target language: Indonesian.",
	}

	for lang, want := range tests {
		t.Run(lang, func(t *testing.T) {
			got := buildTranslateSystem("translate", lang)
			if !strings.Contains(got, want) {
				t.Fatalf("buildTranslateSystem() = %q, want it to contain %q", got, want)
			}
		})
	}
}
