package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IhorShulha8/ala/internal/config"
)

func fakeOllamaWithModels(t *testing.T, models []string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			list := make([]map[string]string, len(models))
			for i, m := range models {
				list[i] = map[string]string{"name": m}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"models": list})
		case "/api/generate":
			var req struct {
				Prompt string `json:"prompt"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			_ = json.NewEncoder(w).Encode(map[string]string{"response": req.Prompt})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func fakeOllama(t *testing.T) *httptest.Server {
	t.Helper()
	return fakeOllamaWithModels(t, []string{config.Defaults().ActiveModel()})
}

func writeConfig(t *testing.T, endpoint string) string {
	t.Helper()
	return writeConfigWith(t, endpoint, func(cfg *config.Config) {
		cfg.Logging.Enabled = false
	})
}

func writeConfigWith(t *testing.T, endpoint string, mutate func(*config.Config)) string {
	t.Helper()
	cfg := config.Defaults()
	cfg.OllamaEndpoint = endpoint
	if mutate != nil {
		mutate(cfg)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func runApp(t *testing.T, cfgPath, stdin string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	a := &app{
		stdin:   strings.NewReader(stdin),
		stdout:  &out,
		stderr:  &errBuf,
		cfgPath: cfgPath,
	}
	code = a.run(args)
	return code, out.String(), errBuf.String()
}

func TestOptimize_StdoutOnlyInvariant(t *testing.T) {
	const optimized = "Fix login bug"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"response": optimized})
	}))
	t.Cleanup(srv.Close)
	cfgPath := writeConfig(t, srv.URL)

	raw := "будь ласка виправ помилку логіну дуже дякую заздалегідь"
	code, stdout, stderr := runApp(t, cfgPath, "", "optimize", raw)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr:\n%s", code, stderr)
	}

	if strings.Contains(stderr, "original input unchanged") {
		t.Fatalf("expected the optimizer happy path, but it fell back; stderr:\n%s", stderr)
	}
	if stdout != optimized+"\n" {
		t.Errorf("stdout must be exactly the optimized prompt plus a newline, got %q", stdout)
	}
	if strings.Contains(stdout, "ALA Optimization Metrics") {
		t.Errorf("metrics leaked into stdout:\n%s", stdout)
	}
	if strings.Contains(stderr, "ALA Optimization Metrics") {
		t.Errorf("old metrics block leaked into stderr:\n%s", stderr)
	}
	if !strings.Contains(stderr, "ALA optimized prompt") {
		t.Errorf("short metrics summary missing from stderr:\n%s", stderr)
	}
}

func TestOptimize_InputFromArgument(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	_, stdout, _ := runApp(t, cfgPath, "", "optimize", "implement", "a", "cache")
	if !strings.Contains(stdout, "implement a cache") {
		t.Errorf("positional args should join with spaces; stdout = %q", stdout)
	}
}

func TestOptimize_InputFromStdin(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	_, stdout, _ := runApp(t, cfgPath, "add a health endpoint", "optimize")
	if !strings.Contains(stdout, "add a health endpoint") {
		t.Errorf("stdin input not optimized; stdout = %q", stdout)
	}
}

func TestOptimize_InputFromFile(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	promptFile := filepath.Join(t.TempDir(), "prompt.txt")
	if err := os.WriteFile(promptFile, []byte("refactor the parser"), 0o644); err != nil {
		t.Fatalf("write prompt file: %v", err)
	}

	_, stdout, _ := runApp(t, cfgPath, "", "optimize", "--file", promptFile)
	if !strings.Contains(stdout, "refactor the parser") {
		t.Errorf("file input not optimized; stdout = %q", stdout)
	}
}

func TestOptimize_ConflictingSourcesIsError(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	promptFile := filepath.Join(t.TempDir(), "prompt.txt")
	if err := os.WriteFile(promptFile, []byte("x"), 0o644); err != nil {
		t.Fatalf("write prompt file: %v", err)
	}

	code, stdout, stderr := runApp(t, cfgPath, "", "optimize", "--file", promptFile, "also an arg")
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout != "" {
		t.Errorf("nothing should reach stdout on input error, got %q", stdout)
	}
	if !strings.Contains(stderr, "not both") {
		t.Errorf("missing conflict message; stderr = %q", stderr)
	}
}

func TestOptimize_EmptyInputIsError(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "   \n  ", "optimize")
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout != "" {
		t.Errorf("stdout should be empty on empty input, got %q", stdout)
	}
	if !strings.Contains(stderr, "no input") {
		t.Errorf("missing empty-input message; stderr = %q", stderr)
	}
}

func TestOptimize_UnknownIntentIsError(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "", "optimize", "--intent", "nonsense", "do a thing")
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout != "" {
		t.Errorf("stdout should be empty on bad intent, got %q", stdout)
	}
	if !strings.Contains(stderr, "unknown --intent") {
		t.Errorf("missing bad-intent message; stderr = %q", stderr)
	}
}

func TestOptimize_OllamaDownFallsBackExitZero(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	cfgPath := writeConfig(t, srv.URL)

	raw := "полагодь логін"
	code, stdout, stderr := runApp(t, cfgPath, "", "optimize", raw)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (fallback), stderr:\n%s", code, stderr)
	}
	if strings.TrimSpace(stdout) != raw {
		t.Errorf("fallback should emit raw input on stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "ALA returned original prompt") {
		t.Errorf("missing fallback summary on stderr; stderr = %q", stderr)
	}
}

func TestOptimize_FailClosedEmitsNothingOnFallback(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()

	logFile := filepath.Join(t.TempDir(), "ala.log")
	cfgPath := writeConfigWith(t, srv.URL, func(cfg *config.Config) {
		cfg.Logging.Enabled = true
		cfg.Logging.LogFile = logFile
	})

	code, stdout, stderr := runApp(t, cfgPath, "", "optimize", "--fail-closed", "полагодь логін")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1 (fail-closed on fallback); stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Errorf("fail-closed must emit nothing to stdout on fallback, got %q", stdout)
	}
	if !strings.Contains(stderr, "optimization unavailable") {
		t.Errorf("missing fail-closed message on stderr; stderr = %q", stderr)
	}

	data, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	var rec map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(data), &rec); err != nil {
		t.Fatalf("decode log JSON: %v\nlog:\n%s", err, data)
	}
	if rec["fail_closed"] != true {
		t.Errorf("fail_closed = %v, want true", rec["fail_closed"])
	}
	if rec["fell_back"] != true {
		t.Errorf("fell_back = %v, want true", rec["fell_back"])
	}
}

func TestOptimize_FailClosedStillEmitsOnSuccess(t *testing.T) {
	const optimized = "Fix login bug"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"response": optimized})
	}))
	t.Cleanup(srv.Close)
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "", "optimize", "--fail-closed", "виправ помилку логіну будь ласка дякую")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 on success; stderr:\n%s", code, stderr)
	}
	if strings.TrimSpace(stdout) != optimized {
		t.Errorf("fail-closed must still emit the optimized prompt on success, got %q", stdout)
	}
}

func TestOptimize_PreservesSpecialCharacters(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"command substitution", "виправ це: $(docker ps) будь ласка", "$(docker ps)"},
		{"backtick command", "поясни команду `id` будь ласка", "`id`"},
		{"env var", "перевір змінну $HOME будь ласка", "$HOME"},
		{"shell metacharacters", "запусти make && go test ; echo done | tee out", "make && go test ; echo done | tee out"},
		{"quotes", `додай прапор --name "my app" будь ласка`, `"my app"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := runApp(t, cfgPath, "", "optimize", tc.input)
			if code != 0 {
				t.Fatalf("exit code = %d, want 0; stderr:\n%s", code, stderr)
			}
			if !strings.Contains(stdout, tc.want) {
				t.Errorf("stdout must preserve %q, got %q", tc.want, stdout)
			}
		})
	}
}

func TestOptimize_DoubleDashForcesPositional(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	flagLike := "--intent nonsense полагодь логін будь ласка"

	code, _, stderr := runApp(t, cfgPath, "", "optimize", "--intent", "nonsense", "полагодь логін")
	if code != 1 {
		t.Fatalf("sanity: without `--`, bad intent should exit 1, got %d; stderr:\n%s", code, stderr)
	}

	code, stdout, stderr := runApp(t, cfgPath, "", "optimize", "--", flagLike)
	if code != 0 {
		t.Fatalf("with `--`, flag-looking prompt should exit 0, got %d; stderr:\n%s", code, stderr)
	}
	if !strings.Contains(stdout, "--intent") {
		t.Errorf("`--` must keep the flag-looking token as content, got %q", stdout)
	}
}

func TestOptimize_DefaultCommandHardProtectsFilePath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Prompt string `json:"prompt"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if strings.Contains(req.Prompt, "docs/translations/README.uk.md") {
			t.Fatalf("standalone optimize must hard-protect file paths, got prompt %q", req.Prompt)
		}
		if !strings.Contains(req.Prompt, "__ALA_PROTECTED_000__") {
			t.Fatalf("standalone optimize prompt missing file path placeholder: %q", req.Prompt)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"response": "Use __ALA_PROTECTED_000__ as the source sample."})
	}))
	t.Cleanup(srv.Close)
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "", "optimize", "Використай docs/translations/README.uk.md як зразок.")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr:\n%s", code, stderr)
	}
	if strings.TrimSpace(stdout) != "Use docs/translations/README.uk.md as the source sample." {
		t.Fatalf("stdout = %q, want restored file path", stdout)
	}
}

func TestOptimize_SkillModeKeepsExistingFilePathVisible(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Prompt string `json:"prompt"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if !strings.Contains(req.Prompt, "docs/translations/README.uk.md") {
			t.Fatalf("skill-mode optimize must keep existing file paths visible, got prompt %q", req.Prompt)
		}
		if strings.Contains(req.Prompt, "__ALA_PROTECTED_") {
			t.Fatalf("skill-mode optimize must not placeholder the visible file path, got prompt %q", req.Prompt)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"response": "Use docs/translations/README.uk.md as the source sample."})
	}))
	t.Cleanup(srv.Close)
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "", "optimize", "--skill-mode", "--fail-closed", "Використай docs/translations/README.uk.md як зразок.")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr:\n%s", code, stderr)
	}
	if strings.TrimSpace(stdout) != "Use docs/translations/README.uk.md as the source sample." {
		t.Fatalf("stdout = %q, want visible file path preserved", stdout)
	}
}

func TestOptimize_WritesDetailedLog(t *testing.T) {
	const optimized = "Fix login bug"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"response": optimized})
	}))
	t.Cleanup(srv.Close)

	logFile := filepath.Join(t.TempDir(), "ala.log")
	cfgPath := writeConfigWith(t, srv.URL, func(cfg *config.Config) {
		cfg.Logging.Enabled = true
		cfg.Logging.LogFile = logFile
	})

	raw := "будь ласка виправ помилка логіну дуже дякую заздалегідь"
	code, stdout, stderr := runApp(t, cfgPath, "", "optimize", raw)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr:\n%s", code, stderr)
	}
	if stdout != optimized+"\n" {
		t.Fatalf("stdout = %q, want optimized prompt", stdout)
	}

	data, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	var rec map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(data), &rec); err != nil {
		t.Fatalf("decode log JSON: %v\nlog:\n%s", err, data)
	}

	if rec["event"] != "optimize_complete" {
		t.Errorf("event = %v, want optimize_complete", rec["event"])
	}
	if rec["raw_input"] != raw {
		t.Errorf("raw_input = %v, want %q", rec["raw_input"], raw)
	}
	if rec["ollama_prompt"] != raw {
		t.Errorf("ollama_prompt = %v, want %q", rec["ollama_prompt"], raw)
	}
	if rec["ollama_system"] == "" {
		t.Errorf("ollama_system missing from log")
	}
	if rec["optimized_output"] != optimized {
		t.Errorf("optimized_output = %v, want %q", rec["optimized_output"], optimized)
	}
	if rec["final_output"] != optimized {
		t.Errorf("final_output = %v, want %q", rec["final_output"], optimized)
	}
	if rec["ollama_response"] != optimized {
		t.Errorf("ollama_response = %v, want %q", rec["ollama_response"], optimized)
	}
	if rec["model"] != config.Defaults().ActiveModel() {
		t.Errorf("model = %v, want default active model", rec["model"])
	}
	if rec["fell_back"] != false {
		t.Errorf("fell_back = %v, want false", rec["fell_back"])
	}
	if rec["outcome"] != "optimized" {
		t.Errorf("outcome = %v, want optimized", rec["outcome"])
	}
	if rec["input_tokens"] == nil || rec["output_tokens"] == nil || rec["reduction_percent"] == nil {
		t.Errorf("missing token metrics in log: %#v", rec)
	}
}

func TestOptimize_ValidLongerOutputIsTranslated(t *testing.T) {
	const translated = "Sure, please apply those fixes now."
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"response": translated})
	}))
	t.Cleanup(srv.Close)
	cfgPath := writeConfig(t, srv.URL)

	raw := "так зроби"
	code, stdout, stderr := runApp(t, cfgPath, "", "optimize", raw)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr:\n%s", code, stderr)
	}
	if strings.TrimSpace(stdout) != translated {
		t.Fatalf("stdout = %q, want translated output", stdout)
	}
	if !strings.Contains(stderr, "ALA translated prompt") {
		t.Fatalf("stderr = %q, want translated summary", stderr)
	}
}

func TestOptimize_WritesDetailedFallbackLog(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()

	logFile := filepath.Join(t.TempDir(), "ala.log")
	cfgPath := writeConfigWith(t, srv.URL, func(cfg *config.Config) {
		cfg.Logging.Enabled = true
		cfg.Logging.LogFile = logFile
	})

	raw := "полагодь логін"
	code, stdout, stderr := runApp(t, cfgPath, "", "optimize", raw)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr:\n%s", code, stderr)
	}
	if strings.TrimSpace(stdout) != raw {
		t.Fatalf("stdout = %q, want raw fallback", stdout)
	}

	data, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	var rec map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(data), &rec); err != nil {
		t.Fatalf("decode log JSON: %v\nlog:\n%s", err, data)
	}

	if rec["fell_back"] != true {
		t.Errorf("fell_back = %v, want true", rec["fell_back"])
	}
	if rec["outcome"] != "fallback" {
		t.Errorf("outcome = %v, want fallback", rec["outcome"])
	}
	if rec["raw_input"] != raw {
		t.Errorf("raw_input = %v, want %q", rec["raw_input"], raw)
	}
	if rec["final_output"] != raw {
		t.Errorf("final_output = %v, want %q", rec["final_output"], raw)
	}
	if reason, _ := rec["fallback_reason"].(string); !strings.Contains(reason, "ollama generate failed") {
		t.Errorf("fallback_reason = %v, want ollama generate failed", rec["fallback_reason"])
	}
	if !strings.Contains(stderr, "ALA returned original prompt") {
		t.Errorf("stderr = %q, want fallback summary", stderr)
	}
}

func TestLogsReadsConfiguredLogFile(t *testing.T) {
	logFile := filepath.Join(t.TempDir(), "custom.log")
	if err := os.WriteFile(logFile, []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatalf("write log file: %v", err)
	}
	cfgPath := writeConfigWith(t, config.Defaults().OllamaEndpoint, func(cfg *config.Config) {
		cfg.Logging.LogFile = logFile
	})

	code, stdout, stderr := runApp(t, cfgPath, "", "logs", "--lines", "2")
	if code != 0 {
		t.Fatalf("logs exit = %d, stderr:\n%s", code, stderr)
	}
	if stderr != "" {
		t.Fatalf("logs should not write stderr on success, got %q", stderr)
	}
	if stdout != "two\nthree\n" {
		t.Fatalf("logs stdout = %q, want last two lines", stdout)
	}
}

func TestLogsMissingFileIsFriendly(t *testing.T) {
	cfgPath := writeConfigWith(t, config.Defaults().OllamaEndpoint, func(cfg *config.Config) {
		cfg.Logging.LogFile = filepath.Join(t.TempDir(), "missing.log")
	})

	code, stdout, stderr := runApp(t, cfgPath, "", "logs")
	if code != 0 {
		t.Fatalf("logs exit = %d, want 0", code)
	}
	if stdout != "" {
		t.Fatalf("logs stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "No ala log file found") {
		t.Fatalf("logs stderr = %q, want friendly missing message", stderr)
	}
}

func TestVersion_GoesToStdout(t *testing.T) {
	code, stdout, _ := runApp(t, "", "", "version")
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if strings.TrimSpace(stdout) != Version {
		t.Errorf("version stdout = %q, want %q", strings.TrimSpace(stdout), Version)
	}
}

func TestConfigInitThenValidate(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")

	code, stdout, stderr := runApp(t, cfgPath, "", "config", "init")
	if code != 0 {
		t.Fatalf("config init exit = %d, stderr: %s", code, stderr)
	}
	if stdout != "" {
		t.Errorf("config init must not write to stdout, got %q", stdout)
	}
	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("config init did not create file: %v", err)
	}

	if code, _, _ := runApp(t, cfgPath, "", "config", "init"); code != 1 {
		t.Errorf("second config init exit = %d, want 1 (no overwrite)", code)
	}

	if code, _, stderr := runApp(t, cfgPath, "", "config", "validate"); code != 0 {
		t.Errorf("config validate exit = %d, want 0; stderr: %s", code, stderr)
	}
}

func TestConfigValidate_MissingFileIsError(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "does-not-exist.json")
	code, stdout, stderr := runApp(t, cfgPath, "", "config", "validate")
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout != "" {
		t.Errorf("stdout should be empty, got %q", stdout)
	}
	if !strings.Contains(stderr, "invalid") {
		t.Errorf("expected invalid-config message; stderr = %q", stderr)
	}
}

func TestConfigValidate_InvalidContentIsError(t *testing.T) {
	cfg := config.Defaults()
	cfg.Temperature = 0
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(cfgPath, data, 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	code, stdout, stderr := runApp(t, cfgPath, "", "config", "validate")
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout != "" {
		t.Errorf("stdout should be empty, got %q", stdout)
	}
	if !strings.Contains(stderr, "invalid") {
		t.Errorf("expected invalid-config message; stderr = %q", stderr)
	}
}

func TestDoctor_AllChecksPass(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "", "doctor")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Errorf("doctor must not write to stdout, got %q", stdout)
	}
	if strings.Contains(stderr, "[FAIL]") {
		t.Errorf("expected all checks to pass; stderr:\n%s", stderr)
	}
}

func TestDoctor_OllamaDownExitsOne(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "", "doctor")
	if code != 1 {
		t.Errorf("exit code = %d, want 1 (Ollama unreachable is a hard fail in doctor)", code)
	}
	if stdout != "" {
		t.Errorf("doctor must not write to stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "[FAIL]") {
		t.Errorf("expected a failing check; stderr:\n%s", stderr)
	}
}

func TestModelsTest_OK(t *testing.T) {
	srv := fakeOllama(t)
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "", "models", "test")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Errorf("models test must not write to stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "model OK") {
		t.Errorf("expected success message; stderr:\n%s", stderr)
	}
}

func TestModelsTest_ModelMissingExitsOne(t *testing.T) {
	srv := fakeOllamaWithModels(t, []string{"some-other-model:latest"})
	cfgPath := writeConfig(t, srv.URL)

	code, stdout, stderr := runApp(t, cfgPath, "", "models", "test")
	if code != 1 {
		t.Errorf("exit code = %d, want 1 (missing model is a hard fail here)", code)
	}
	if stdout != "" {
		t.Errorf("models test must not write to stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "not installed") {
		t.Errorf("expected missing-model message; stderr:\n%s", stderr)
	}
}

func TestUnknownCommandExitsOne(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run([]string{"frobnicate"}, strings.NewReader(""), &out, &errBuf)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if out.String() != "" {
		t.Errorf("unknown command must not write stdout, got %q", out.String())
	}
}

func TestUpdate_ReplacesBinaryAndUpdatesExistingSkills(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(project)

	globalSkill := filepath.Join(home, ".claude", "skills", "ala")
	projectSkill := filepath.Join(project, ".claude", "skills", "ala")
	for _, dir := range []string{globalSkill, projectSkill} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
		if err := os.WriteFile(filepath.Join(dir, ".ala_version"), []byte("old\n"), 0o644); err != nil {
			t.Fatalf("write marker: %v", err)
		}
	}

	currentBinary := filepath.Join(t.TempDir(), "current-ala")
	goBin := filepath.Join(t.TempDir(), "bin")
	installedBinary := filepath.Join(goBin, "ala")

	var commands []string
	oldCommandOutput := updateCommandOutput
	oldExecutable := updateExecutable
	oldReplace := updateReplaceProgram
	t.Cleanup(func() {
		updateCommandOutput = oldCommandOutput
		updateExecutable = oldExecutable
		updateReplaceProgram = oldReplace
	})

	updateExecutable = func() (string, error) {
		return currentBinary, nil
	}
	updateCommandOutput = func(name string, args ...string) ([]byte, error) {
		commands = append(commands, strings.Join(append([]string{name}, args...), " "))
		switch {
		case name == "go" && len(args) == 2 && args[0] == "install" && args[1] == goInstallTarget:
			return nil, nil
		case name == "go" && len(args) == 2 && args[0] == "env" && args[1] == "GOBIN":
			return []byte(goBin + "\n"), nil
		case name == installedBinary && len(args) == 1 && args[0] == "install":
			return nil, nil
		case name == installedBinary && len(args) == 2 && args[0] == "install" && args[1] == "--project":
			return nil, nil
		default:
			return nil, fmt.Errorf("unexpected command: %s %v", name, args)
		}
	}

	var replaceSrc, replaceDst string
	updateReplaceProgram = func(src, dst string) error {
		replaceSrc = src
		replaceDst = dst
		return nil
	}

	code, stdout, stderr := runApp(t, "", "", "update")
	if code != 0 {
		t.Fatalf("update exit = %d, stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("update must not write stdout, got %q", stdout)
	}
	if replaceSrc != installedBinary || replaceDst != currentBinary {
		t.Fatalf("replace = %q -> %q, want %q -> %q", replaceSrc, replaceDst, installedBinary, currentBinary)
	}

	wantCommands := []string{
		"go install " + goInstallTarget,
		"go env GOBIN",
		installedBinary + " install",
		installedBinary + " install --project",
	}
	if strings.Join(commands, "\n") != strings.Join(wantCommands, "\n") {
		t.Fatalf("commands:\n%s\nwant:\n%s", strings.Join(commands, "\n"), strings.Join(wantCommands, "\n"))
	}
	for _, want := range []string{
		"ALA updated",
		"current binary: replaced",
		"global skill: updated",
		"project skill: updated",
		"logs: preserved",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr missing %q:\n%s", want, stderr)
		}
	}
}

func TestInstallProjectDoesNotEnableTranslation(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(project)
	oldStopHookExecutable := stopHookExecutable
	stopHookExecutable = func() (string, error) { return "/usr/local/bin/ala", nil }
	t.Cleanup(func() { stopHookExecutable = oldStopHookExecutable })

	code, stdout, stderr := runApp(t, "", "", "install", "--project")
	if code != 0 {
		t.Fatalf("install exit = %d, stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("install must not write stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "Installed the /ala skill") {
		t.Errorf("install stderr missing skill message:\n%s", stderr)
	}
	if strings.Contains(stderr, "Stop hook") {
		t.Errorf("install must not mention the Stop hook:\n%s", stderr)
	}
	if !strings.Contains(stderr, "ala tr hook install") {
		t.Errorf("install stderr missing opt-in hint for response translation:\n%s", stderr)
	}
	if strings.Contains(stderr, "Enabled response translation") {
		t.Errorf("install must not enable translation:\n%s", stderr)
	}

	if _, err := os.Stat(filepath.Join(project, ".claude", "settings.json")); !os.IsNotExist(err) {
		t.Fatalf("install must not register the Stop hook in settings.json; stat err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".claude", "hooks", "ala-stop.sh")); !os.IsNotExist(err) {
		t.Fatalf("install must not create the Stop hook script; stat err=%v", err)
	}

	if _, err := os.Stat(filepath.Join(home, ".config", "ala", "config.json")); !os.IsNotExist(err) {
		t.Fatalf("install must not write ala config; stat err=%v", err)
	}
}

func TestUninstallProjectRemovesProjectSkillAndStopHook(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(project)
	oldStopHookExecutable := stopHookExecutable
	stopHookExecutable = func() (string, error) { return "/usr/local/bin/ala", nil }
	t.Cleanup(func() { stopHookExecutable = oldStopHookExecutable })

	code, stdout, stderr := runApp(t, "", "", "install", "--project")
	if code != 0 {
		t.Fatalf("install exit = %d, stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("install must not write stdout, got %q", stdout)
	}

	code, _, stderr = runApp(t, "", "", "tr", "hook", "install", "--project")
	if code != 0 {
		t.Fatalf("tr hook install --project exit = %d, stderr:\n%s", code, stderr)
	}

	code, stdout, stderr = runApp(t, "", "", "uninstall", "--project")
	if code != 0 {
		t.Fatalf("uninstall --project exit = %d, stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("uninstall --project must not write stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "Removed the /ala skill from "+filepath.Join(project, ".claude", "skills", "ala")) {
		t.Fatalf("stderr missing project skill removal message:\n%s", stderr)
	}
	if !strings.Contains(stderr, "Removed response translation Stop hook from "+filepath.Join(project, ".claude", "settings.json")) {
		t.Fatalf("stderr missing project Stop hook removal message:\n%s", stderr)
	}
	if _, err := os.Stat(filepath.Join(project, ".claude", "skills", "ala")); !os.IsNotExist(err) {
		t.Fatalf("uninstall --project must remove the project skill; stat err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".claude", "hooks", "ala-stop.sh")); !os.IsNotExist(err) {
		t.Fatalf("uninstall --project must remove the project Stop hook script; stat err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "skills", "ala")); !os.IsNotExist(err) {
		t.Fatalf("uninstall --project must not touch the global skill; stat err=%v", err)
	}
}

func TestTrHookInstallMergesSettings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	oldStopHookExecutable := stopHookExecutable
	stopHookExecutable = func() (string, error) { return "/usr/local/bin/ala", nil }
	t.Cleanup(func() { stopHookExecutable = oldStopHookExecutable })
	settingsPath := filepath.Join(home, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatalf("mkdir settings dir: %v", err)
	}
	existing := `{"theme":"dark","hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo keep","timeout":10}]}]}}`
	if err := os.WriteFile(settingsPath, []byte(existing), 0o644); err != nil {
		t.Fatalf("write settings: %v", err)
	}

	code, stdout, stderr := runApp(t, "", "", "tr", "hook", "install")
	if code != 0 {
		t.Fatalf("tr hook install exit = %d, stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("tr hook install must not write stdout, got %q", stdout)
	}
	for _, want := range []string{
		"Installed response translation Stop hook in " + settingsPath,
		"Enabled response translation (zh)",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr missing %q:\n%s", want, stderr)
		}
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if !strings.Contains(string(data), "echo keep") {
		t.Fatalf("existing hook was not preserved:\n%s", data)
	}
	if count := strings.Count(string(data), "ala-stop.sh"); count != 1 {
		t.Fatalf("ALA hook count = %d, want 1:\n%s", count, data)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "hooks", "ala-stop.sh")); err != nil {
		t.Fatalf("tr hook install must create the Stop hook script: %v", err)
	}
	code, _, stderr = runApp(t, "", "", "tr", "hook", "install")
	if code != 0 {
		t.Fatalf("second tr hook install exit = %d, stderr:\n%s", code, stderr)
	}
	data, err = os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("read settings after second install: %v", err)
	}
	if count := strings.Count(string(data), "ala-stop.sh"); count != 1 {
		t.Fatalf("second install duplicated ALA hook, count=%d:\n%s", count, data)
	}
	if !strings.Contains(stderr, "already installed") {
		t.Fatalf("second install missing idempotent message:\n%s", stderr)
	}
}

func TestTrHookInstallReplacesMalformedSettingsLikeGraphify(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	oldStopHookExecutable := stopHookExecutable
	stopHookExecutable = func() (string, error) { return "/usr/local/bin/ala", nil }
	t.Cleanup(func() { stopHookExecutable = oldStopHookExecutable })
	settingsPath := filepath.Join(home, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatalf("mkdir settings dir: %v", err)
	}
	if err := os.WriteFile(settingsPath, []byte("{not json"), 0o644); err != nil {
		t.Fatalf("write settings: %v", err)
	}

	code, stdout, stderr := runApp(t, "", "", "tr", "hook", "install")
	if code != 0 {
		t.Fatalf("tr hook install exit = %d, stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("tr hook install must not write stdout, got %q", stdout)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if !json.Valid(data) || !strings.Contains(string(data), "ala-stop.sh") {
		t.Fatalf("settings were not replaced with valid hook config:\n%s", data)
	}
}

func TestTrHookUninstallProjectRemovesOnlyAlaStopHook(t *testing.T) {
	project := t.TempDir()
	t.Chdir(project)
	oldStopHookExecutable := stopHookExecutable
	stopHookExecutable = func() (string, error) { return "/usr/local/bin/ala", nil }
	t.Cleanup(func() { stopHookExecutable = oldStopHookExecutable })
	settingsPath := filepath.Join(project, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatalf("mkdir settings dir: %v", err)
	}
	alaCommand, err := (&app{}).stopHookCommand(true)
	if err != nil {
		t.Fatalf("stopHookCommand: %v", err)
	}
	decoy := "/Users/natalia/tools/run hook stop"
	settings := fmt.Sprintf(`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo keep","timeout":10},{"type":"command","command":%q,"timeout":60},{"type":"command","command":%q,"timeout":30}]}]}}`, alaCommand, decoy)
	if err := os.WriteFile(settingsPath, []byte(settings), 0o644); err != nil {
		t.Fatalf("write settings: %v", err)
	}
	scriptPath := filepath.Join(project, ".claude", "hooks", "ala-stop.sh")
	if err := os.MkdirAll(filepath.Dir(scriptPath), 0o755); err != nil {
		t.Fatalf("mkdir hooks dir: %v", err)
	}
	if err := os.WriteFile(scriptPath, []byte("#!/usr/bin/env bash\n"), 0o755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	code, stdout, stderr := runApp(t, "", "", "tr", "hook", "uninstall", "--project")
	if code != 0 {
		t.Fatalf("tr hook uninstall exit = %d, stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("tr hook uninstall must not write stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "Removed response translation Stop hook from "+settingsPath) {
		t.Fatalf("uninstall stderr missing hook removal message:\n%s", stderr)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if strings.Contains(string(data), alaCommand) {
		t.Fatalf("ALA hook was not removed:\n%s", data)
	}
	if !strings.Contains(string(data), "echo keep") {
		t.Fatalf("existing hook was not preserved:\n%s", data)
	}
	if !strings.Contains(string(data), decoy) {
		t.Fatalf("unrelated hook containing %q was wrongly removed:\n%s", decoy, data)
	}
	if _, err := os.Stat(scriptPath); !os.IsNotExist(err) {
		t.Fatalf("uninstall must delete the Stop hook script; stat err=%v", err)
	}
}

func TestTrHookUninstallPrunesGroupWithExtraKeys(t *testing.T) {
	project := t.TempDir()
	t.Chdir(project)
	oldStopHookExecutable := stopHookExecutable
	stopHookExecutable = func() (string, error) { return "/usr/local/bin/ala", nil }
	t.Cleanup(func() { stopHookExecutable = oldStopHookExecutable })
	settingsPath := filepath.Join(project, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatalf("mkdir settings dir: %v", err)
	}
	alaCommand, err := (&app{}).stopHookCommand(true)
	if err != nil {
		t.Fatalf("stopHookCommand: %v", err)
	}
	settings := fmt.Sprintf(`{"hooks":{"Stop":[{"matcher":"*","hooks":[{"type":"command","command":%q,"timeout":60}]}]}}`, alaCommand)
	if err := os.WriteFile(settingsPath, []byte(settings), 0o644); err != nil {
		t.Fatalf("write settings: %v", err)
	}
	scriptPath := filepath.Join(project, ".claude", "hooks", "ala-stop.sh")
	if err := os.MkdirAll(filepath.Dir(scriptPath), 0o755); err != nil {
		t.Fatalf("mkdir hooks dir: %v", err)
	}
	if err := os.WriteFile(scriptPath, []byte("#!/usr/bin/env bash\n"), 0o755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	code, _, stderr := runApp(t, "", "", "tr", "hook", "uninstall", "--project")
	if code != 0 {
		t.Fatalf("tr hook uninstall exit = %d, stderr:\n%s", code, stderr)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if strings.Contains(string(data), alaCommand) {
		t.Fatalf("ALA hook was not removed:\n%s", data)
	}
	if strings.Contains(string(data), "\"hooks\":[]") {
		t.Fatalf("group with only the ALA hook must be pruned, not left with empty hooks:\n%s", data)
	}
	if strings.Contains(string(data), "matcher") {
		t.Fatalf("empty group's leftover keys must be pruned:\n%s", data)
	}
}

func TestUpdate_SkipsMissingSkills(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(project)

	goBin := filepath.Join(t.TempDir(), "bin")
	installedBinary := filepath.Join(goBin, "ala")

	var commands []string
	oldCommandOutput := updateCommandOutput
	oldExecutable := updateExecutable
	oldReplace := updateReplaceProgram
	t.Cleanup(func() {
		updateCommandOutput = oldCommandOutput
		updateExecutable = oldExecutable
		updateReplaceProgram = oldReplace
	})

	updateExecutable = func() (string, error) {
		return installedBinary, nil
	}
	updateCommandOutput = func(name string, args ...string) ([]byte, error) {
		commands = append(commands, strings.Join(append([]string{name}, args...), " "))
		switch {
		case name == "go" && len(args) == 2 && args[0] == "install" && args[1] == goInstallTarget:
			return nil, nil
		case name == "go" && len(args) == 2 && args[0] == "env" && args[1] == "GOBIN":
			return []byte(goBin + "\n"), nil
		default:
			return nil, fmt.Errorf("unexpected command: %s %v", name, args)
		}
	}
	updateReplaceProgram = func(src, dst string) error {
		t.Fatalf("replace should not run when current binary is already %q", installedBinary)
		return nil
	}

	code, stdout, stderr := runApp(t, "", "", "update")
	if code != 0 {
		t.Fatalf("update exit = %d, stderr:\n%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("update must not write stdout, got %q", stdout)
	}

	wantCommands := []string{
		"go install " + goInstallTarget,
		"go env GOBIN",
	}
	if strings.Join(commands, "\n") != strings.Join(wantCommands, "\n") {
		t.Fatalf("commands:\n%s\nwant:\n%s", strings.Join(commands, "\n"), strings.Join(wantCommands, "\n"))
	}
	if !strings.Contains(stderr, "global skill: not installed, skipped") {
		t.Errorf("stderr missing global skip:\n%s", stderr)
	}
	if !strings.Contains(stderr, "project skill: not installed, skipped") {
		t.Errorf("stderr missing project skip:\n%s", stderr)
	}
}

func TestUpdateRejectsArguments(t *testing.T) {
	code, stdout, stderr := runApp(t, "", "", "update", "--project")
	if code != 1 {
		t.Fatalf("update exit = %d, want 1", code)
	}
	if stdout != "" {
		t.Fatalf("update must not write stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, "does not take arguments") {
		t.Fatalf("stderr = %q, want argument error", stderr)
	}
}
