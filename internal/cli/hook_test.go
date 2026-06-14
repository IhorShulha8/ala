package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IhorShulha8/ala/internal/config"
)

func writeTranscript(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "transcript.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatalf("write transcript: %v", err)
	}
	return path
}

func stopInput(t *testing.T, transcriptPath string, active bool) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{
		"transcript_path":  transcriptPath,
		"stop_hook_active": active,
		"hook_event_name":  "Stop",
	})
	if err != nil {
		t.Fatalf("marshal stop input: %v", err)
	}
	return string(b)
}

func translationConfig(t *testing.T, endpoint string) string {
	t.Helper()
	return writeConfigWith(t, endpoint, func(cfg *config.Config) {
		cfg.Logging.Enabled = false
		cfg.ResponseTranslation = true
		cfg.ResponseTranslationLanguage = "uk"
	})
}

const assistantLine = `{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"This is the final answer."}]}}`

func TestHookStop_SuccessEmitsBlockDecision(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := translationConfig(t, srv.URL)
	transcript := writeTranscript(t,
		`{"type":"user","message":{"role":"user","content":"привіт"}}`,
		assistantLine,
	)

	code, stdout, stderr := runApp(t, cfgPath, stopInput(t, transcript, false), "hook", "stop")
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stderr:\n%s", code, stderr)
	}

	var out struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &out); err != nil {
		t.Fatalf("stdout is not a single JSON object: %v\nstdout:\n%s", err, stdout)
	}
	if out.Decision != "block" {
		t.Errorf("decision = %q, want block", out.Decision)
	}
	if !strings.Contains(out.Reason, "**Translation:**") {
		t.Errorf("reason missing translation tail header: %q", out.Reason)
	}
	if !strings.Contains(out.Reason, "This is the final answer.") {
		t.Errorf("reason missing the translated text: %q", out.Reason)
	}
	if !strings.Contains(out.Reason, "verbatim") {
		t.Errorf("reason missing the print-only instruction: %q", out.Reason)
	}
}

func TestHookStop_LoopGuardEmitsNothing(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := translationConfig(t, srv.URL)
	transcript := writeTranscript(t, assistantLine)

	code, stdout, _ := runApp(t, cfgPath, stopInput(t, transcript, true), "hook", "stop")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if stdout != "" {
		t.Fatalf("stop_hook_active must short-circuit with empty stdout, got %q", stdout)
	}
}

func TestHookStop_DisabledEmitsNothing(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)
	transcript := writeTranscript(t, assistantLine)

	code, stdout, _ := runApp(t, cfgPath, stopInput(t, transcript, false), "hook", "stop")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if stdout != "" {
		t.Fatalf("disabled feature must emit nothing, got %q", stdout)
	}
}

func TestHookStop_NoAssistantMessageEmitsNothing(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := translationConfig(t, srv.URL)
	transcript := writeTranscript(t, `{"type":"user","message":{"role":"user","content":"привіт"}}`)

	code, stdout, _ := runApp(t, cfgPath, stopInput(t, transcript, false), "hook", "stop")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if stdout != "" {
		t.Fatalf("no assistant message must emit nothing, got %q", stdout)
	}
}

func TestHookStop_OllamaDownEmitsNothing(t *testing.T) {
	srv := fakeOllama(t)
	endpoint := srv.URL
	srv.Close()
	cfgPath := writeConfigWith(t, endpoint, func(cfg *config.Config) {
		cfg.Logging.Enabled = false
		cfg.ResponseTranslation = true
		cfg.ResponseTranslationLanguage = "uk"
	})
	transcript := writeTranscript(t, assistantLine)

	code, stdout, _ := runApp(t, cfgPath, stopInput(t, transcript, false), "hook", "stop")
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (silent no-op on failure)", code)
	}
	if stdout != "" {
		t.Fatalf("Ollama down must emit nothing, got %q", stdout)
	}
}

func TestLastAssistantTextFromFixture(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "transcripts", "claude_stop.jsonl")
	got, err := lastAssistantText(path)
	if err != nil {
		t.Fatalf("lastAssistantText: %v", err)
	}
	want := "First paragraph.\n\nSecond paragraph."
	if got != want {
		t.Fatalf("lastAssistantText = %q, want %q", got, want)
	}
}

func TestLastAssistantTextPicksLatestOverEarlier(t *testing.T) {
	transcript := writeTranscript(t,
		`{"type":"user","message":{"role":"user","content":"привіт"}}`,
		`{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"Earlier turn answer."},{"type":"tool_use","id":"toolu_1","name":"Read","input":{}}]}}`,
		`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1","content":"ok"}]}}`,
		`{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"Latest turn answer."}]}}`,
	)

	got, err := lastAssistantText(transcript)
	if err != nil {
		t.Fatalf("lastAssistantText: %v", err)
	}
	if got != "Latest turn answer." {
		t.Fatalf("lastAssistantText = %q, want the latest assistant turn", got)
	}
}

func TestTr_RunsRegardlessOfGate(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL) // response_translation disabled; manual command ignores the gate

	code, stdout, stderr := runApp(t, cfgPath, "please translate this answer", "tr")
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stderr:\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "please translate this answer") {
		t.Fatalf("translated output missing on stdout: %q", stdout)
	}
	if !strings.Contains(stderr, "ALA translated response") {
		t.Fatalf("stderr missing the dedicated translation status line: %q", stderr)
	}
	if !strings.Contains(stderr, "ALA translated response to zh") {
		t.Fatalf("stderr missing default zh language: %q", stderr)
	}
}

func TestTranslateAliasUsesConfiguredLanguage(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfigWith(t, srv.URL, func(cfg *config.Config) {
		cfg.ResponseTranslationLanguage = "ua"
	})

	code, stdout, stderr := runApp(t, cfgPath, "please translate this answer", "translate")
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stderr:\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "please translate this answer") {
		t.Fatalf("translated output missing on stdout: %q", stdout)
	}
	if !strings.Contains(stderr, "ALA translated response to uk") {
		t.Fatalf("stderr missing normalized language: %q", stderr)
	}
}

func TestTr_AcceptsAllSupportedLanguagesFromConfig(t *testing.T) {
	srv := fakeOllama(t)

	for _, lang := range []string{"uk", "ru", "de", "fr", "es", "ro", "pl", "pt", "ja", "zh", "hi", "hinglish", "id"} {
		t.Run(lang, func(t *testing.T) {
			cfgPath := writeConfigWith(t, srv.URL, func(cfg *config.Config) {
				cfg.ResponseTranslationLanguage = lang
			})
			code, stdout, stderr := runApp(t, cfgPath, "please translate this answer", "tr")
			if code != 0 {
				t.Fatalf("exit = %d, want 0; stderr:\n%s", code, stderr)
			}
			if !strings.Contains(stdout, "please translate this answer") {
				t.Fatalf("translated output missing on stdout: %q", stdout)
			}
			if !strings.Contains(stderr, "ALA translated response to "+lang) {
				t.Fatalf("stderr missing language %q: %q", lang, stderr)
			}
		})
	}
}

func TestTr_OllamaCouldNotTranslateIsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"response": ""})
	}))
	t.Cleanup(srv.Close)
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "please translate this answer", "tr")
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if stdout != "" {
		t.Fatalf("stdout should be empty when translation fails, got %q", stdout)
	}
	if !strings.Contains(stderr, "ollama could not translate") {
		t.Fatalf("stderr missing translation failure: %q", stderr)
	}
}

func TestTr_FileInput(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)
	path := filepath.Join(t.TempDir(), "answer.md")
	if err := os.WriteFile(path, []byte("please translate this answer\n"), 0o644); err != nil {
		t.Fatalf("write answer file: %v", err)
	}

	code, stdout, stderr := runApp(t, cfgPath, "", "tr", "--file", path)
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stderr:\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "please translate this answer") {
		t.Fatalf("translated output missing on stdout: %q", stdout)
	}
}

func TestOptimizeTranslateFlagRemoved(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "please translate this answer", "optimize", "--translate", "uk")
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if stdout != "" {
		t.Fatalf("stdout should be empty for removed flag, got %q", stdout)
	}
	if !strings.Contains(stderr, "flag provided but not defined") {
		t.Fatalf("stderr missing removed flag error: %q", stderr)
	}
}

func TestTransCommandRemoved(t *testing.T) {
	code, stdout, stderr := runApp(t, "", "", "trans", "on")
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if stdout != "" {
		t.Fatalf("stdout should be empty for removed command, got %q", stdout)
	}
	if !strings.Contains(stderr, `unknown command "trans"`) {
		t.Fatalf("stderr missing removed command error: %q", stderr)
	}
}

func TestTrLangSetsCanonicalLanguage(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "", "tr", "lang", "ua")
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("tr lang must not write stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "response translation language set to uk") {
		t.Fatalf("stderr missing language confirmation: %q", stderr)
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.ResponseTranslationLanguage != "uk" {
		t.Fatalf("ResponseTranslationLanguage = %q, want uk", cfg.ResponseTranslationLanguage)
	}
}

func TestTrOnOffUpdatesConfig(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfigWith(t, srv.URL, func(cfg *config.Config) {
		cfg.ResponseTranslationLanguage = "de"
	})

	code, stdout, stderr := runApp(t, cfgPath, "", "tr", "on")
	if code != 0 {
		t.Fatalf("tr on exit = %d, want 0; stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("tr on must not write stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "response translation enabled (de)") {
		t.Fatalf("stderr missing enabled confirmation: %q", stderr)
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if !cfg.ResponseTranslation {
		t.Fatal("ResponseTranslation = false, want true")
	}

	code, stdout, stderr = runApp(t, cfgPath, "", "tr", "off")
	if code != 0 {
		t.Fatalf("tr off exit = %d, want 0; stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("tr off must not write stdout, got %q", stdout)
	}
	cfg, err = config.Load(cfgPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.ResponseTranslation {
		t.Fatal("ResponseTranslation = true, want false")
	}
}

func TestTrOnUsesDefaultLanguage(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "", "tr", "on")
	if code != 0 {
		t.Fatalf("exit = %d, want 0; stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("tr on must not write stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "response translation enabled (zh)") {
		t.Fatalf("stderr missing default zh confirmation: %q", stderr)
	}
}

func TestTrOnRequiresLanguageWhenUnset(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfigWith(t, srv.URL, func(cfg *config.Config) {
		cfg.ResponseTranslationLanguage = ""
	})

	code, stdout, stderr := runApp(t, cfgPath, "", "tr", "on")
	if code != 1 {
		t.Fatalf("tr on exit = %d, want 1; stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("tr on must not write stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "response_translation_language") {
		t.Fatalf("stderr missing validation error for unset language: %q", stderr)
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.ResponseTranslation {
		t.Fatal("ResponseTranslation = true, want false (validation must not enable)")
	}
}

func TestTrLangRejectsUnsupportedLanguage(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "", "tr", "lang", "it")
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if stdout != "" {
		t.Fatalf("bad tr lang must not write stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "unsupported language") || !strings.Contains(stderr, "pl") {
		t.Fatalf("stderr missing supported-language list: %q", stderr)
	}
}
