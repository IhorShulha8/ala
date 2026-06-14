package protect

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const prefix = "__ALA_PROTECTED_"

func extractedOriginals(spans []Span) []string {
	out := make([]string, len(spans))
	for i, s := range spans {
		out[i] = s.Original
	}
	return out
}

func TestExtractSpanTypes(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{
			name: "fenced code block",
			in:   "before\n```\ncode line\n```\nafter",
			want: []string{"```\ncode line\n```"},
		},
		{
			name: "java stack trace",
			in:   "boom\nException in thread \"main\" java.lang.NullPointerException\n    at com.example.A.b(A.java:42)\n    at com.example.Main.main(Main.java:10)\nend",
			want: []string{"Exception in thread \"main\" java.lang.NullPointerException\n    at com.example.A.b(A.java:42)\n    at com.example.Main.main(Main.java:10)"},
		},
		{
			name: "inline code",
			in:   "call `fetchUsers()` please",
			want: []string{"`fetchUsers()`"},
		},
		{
			name: "url",
			in:   "see https://api.example.com/v1/users now",
			want: []string{"https://api.example.com/v1/users"},
		},
		{
			name: "email",
			in:   "user mail@example.org complained",
			want: []string{"mail@example.org"},
		},
		{
			name: "env assignment",
			in:   "set DATABASE_URL=postgres://localhost:5432/db here",
			want: []string{"DATABASE_URL=postgres://localhost:5432/db"},
		},
		{
			name: "dollar var braces",
			in:   "use ${API_TOKEN} value",
			want: []string{"${API_TOKEN}"},
		},
		{
			name: "dollar var bare",
			in:   "use $API_TOKEN value",
			want: []string{"$API_TOKEN"},
		},
		{
			name: "annotation",
			in:   "added @Bean annotation",
			want: []string{"@Bean"},
		},
		{
			name: "file path",
			in:   "file at src/utils/math.py here",
			want: []string{"src/utils/math.py"},
		},
		{
			name: "absolute path",
			in:   "config at /etc/k8s/config exists",
			want: []string{"/etc/k8s/config"},
		},
		{
			name: "home anchored path",
			in:   "see ~/.config/ala/config.json file",
			want: []string{"~/.config/ala/config.json"},
		},
		{
			name: "prose slash pair is not a path",
			in:   "choose either/or, use read/write mode over TCP/IP at ratio 1/2",
			want: nil,
		},
		{
			name: "dotted fqn",
			in:   "mock com.shop.OrderProcessor.process now",
			want: []string{"com.shop.OrderProcessor.process"},
		},
		{
			name: "config key two dots",
			in:   "key eureka.client.serviceUrl looks ok",
			want: []string{"eureka.client.serviceUrl"},
		},
		{
			name: "tier2 json object",
			in:   `payload {"name": "Alice", "age": 30} sent`,
			want: []string{`{"name": "Alice", "age": 30}`},
		},
		{
			name: "tier2 nested json",
			in:   `body {"user": {"id": 1}} ok`,
			want: []string{`{"user": {"id": 1}}`},
		},
		{
			name: "tier2 sql select",
			in:   "run SELECT id, name FROM users WHERE active = true; then",
			want: []string{"SELECT id, name FROM users WHERE active = true;"},
		},
		{
			name: "prose braces are not json",
			in:   "this {is just prose} text",
			want: nil,
		},
		{
			name: "single dot not fqn",
			in:   "the server.port stays",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			normalized, spans := Extract(tt.in, prefix)
			got := extractedOriginals(spans)
			if len(got) != len(tt.want) {
				t.Fatalf("span count = %d %q, want %d %q", len(got), got, len(tt.want), tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("span[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
			for _, s := range spans {
				if strings.Contains(normalized, s.Original) {
					t.Errorf("normalized still contains original %q", s.Original)
				}
				if !strings.Contains(normalized, s.Placeholder) {
					t.Errorf("normalized missing placeholder %q", s.Placeholder)
				}
			}
		})
	}
}

func TestExtractForSkillCommandKeepsFilePathsSoft(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, root, "docs/translations/README.uk.md")
	in := "Use docs/translations/README.uk.md as the sample and keep `AuthService` unchanged."

	normalized, spans, paths := ExtractForSkillCommand(in, prefix, root)
	if !strings.Contains(normalized, "docs/translations/README.uk.md") {
		t.Fatalf("skill normalized prompt must keep the file path visible, got %q", normalized)
	}
	if strings.Contains(normalized, "`AuthService`") {
		t.Fatalf("skill normalized prompt must still hard-protect inline code, got %q", normalized)
	}
	if len(spans) != 1 || spans[0].Original != "`AuthService`" {
		t.Fatalf("hard spans = %#v, want only inline code", spans)
	}
	if len(paths) != 1 || paths[0] != "docs/translations/README.uk.md" {
		t.Fatalf("soft paths = %#v, want docs/translations/README.uk.md", paths)
	}
}

func TestExtractForSkillCommandStillProtectsDangerousSpans(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, root, "docs/translations/README.uk.md")
	in := `Update docs/translations/README.uk.md with {"response_translation": true} and ${API_TOKEN}.`

	normalized, spans, paths := ExtractForSkillCommand(in, prefix, root)
	if !strings.Contains(normalized, "docs/translations/README.uk.md") {
		t.Fatalf("skill normalized prompt must keep the file path visible, got %q", normalized)
	}
	for _, dangerous := range []string{`{"response_translation": true}`, "${API_TOKEN}"} {
		if strings.Contains(normalized, dangerous) {
			t.Fatalf("skill normalized prompt did not hard-protect %q: %q", dangerous, normalized)
		}
	}
	if len(spans) != 2 {
		t.Fatalf("hard span count = %d (%#v), want 2", len(spans), spans)
	}
	if len(paths) != 1 || paths[0] != "docs/translations/README.uk.md" {
		t.Fatalf("soft paths = %#v, want docs/translations/README.uk.md", paths)
	}
}

func TestExtractForSkillCommandSoftPathsRequireExistingFiles(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, root, "internal/protect.go")
	mustWrite(t, root, "README.md")
	absolute := filepath.Join(root, "Makefile")
	if err := os.WriteFile(absolute, []byte("all:\n"), 0o644); err != nil {
		t.Fatalf("write absolute file: %v", err)
	}

	in := "Check internal/protect.go, README.md, " + absolute + ", and missing/file.md."
	normalized, spans, paths := ExtractForSkillCommand(in, prefix, root)
	if strings.Contains(normalized, "__ALA_PROTECTED_") {
		t.Fatalf("existing file paths should stay visible in skill mode, got %q", normalized)
	}
	if len(spans) != 0 {
		t.Fatalf("hard spans = %#v, want none", spans)
	}
	want := []string{"internal/protect.go", "README.md", absolute}
	if strings.Join(paths, "\n") != strings.Join(want, "\n") {
		t.Fatalf("soft paths = %#v, want %#v", paths, want)
	}
}

func TestValidateSoftPaths(t *testing.T) {
	paths := []string{"docs/translations/README.uk.md"}
	if err := ValidateSoftPaths("Use docs/translations/README.uk.md as the sample.", paths); err != nil {
		t.Fatalf("ValidateSoftPaths returned unexpected error: %v", err)
	}
	if err := ValidateSoftPaths("Use the Ukrainian README as the sample.", paths); err == nil {
		t.Fatal("ValidateSoftPaths must reject a lost file path")
	}
	if err := ValidateSoftPaths("Use docs/translations/README.md as the sample.", paths); err == nil {
		t.Fatal("ValidateSoftPaths must reject a changed file path")
	}
}

func mustWrite(t *testing.T, root, rel string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte("test\n"), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func TestExtractTrimsTrailingPunctuation(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"url trailing dot", "go to https://api.example.com/v1/users.", "https://api.example.com/v1/users"},
		{"path trailing dot", "in ./src/utils/math.py.", "./src/utils/math.py"},
		{"email trailing comma", "ping mail@example.org, ok", "mail@example.org"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, spans := Extract(tt.in, prefix)
			if len(spans) != 1 {
				t.Fatalf("got %d spans %q, want 1", len(spans), extractedOriginals(spans))
			}
			if spans[0].Original != tt.want {
				t.Errorf("original = %q, want %q", spans[0].Original, tt.want)
			}
		})
	}
}

func TestExtractNonOverlapping(t *testing.T) {
	in := "look:\n```\ncurl https://api.example.com/v1/users\n```\ndone"
	_, spans := Extract(in, prefix)
	if len(spans) != 1 {
		t.Fatalf("got %d spans %q, want 1 (the fenced block only)", len(spans), extractedOriginals(spans))
	}
	if !strings.HasPrefix(spans[0].Original, "```") {
		t.Errorf("expected fenced block, got %q", spans[0].Original)
	}
	if !strings.Contains(spans[0].Original, "https://api.example.com/v1/users") {
		t.Errorf("fenced block should contain the nested URL, got %q", spans[0].Original)
	}
}

func TestExtractIDsAndPlaceholdersOrdered(t *testing.T) {
	in := "first `a` then `b` then `c`"
	_, spans := Extract(in, prefix)
	if len(spans) != 3 {
		t.Fatalf("got %d spans, want 3", len(spans))
	}
	wantPH := []string{"__ALA_PROTECTED_000__", "__ALA_PROTECTED_001__", "__ALA_PROTECTED_002__"}
	for i, s := range spans {
		if s.ID != i {
			t.Errorf("span[%d].ID = %d, want %d", i, s.ID, i)
		}
		if s.Placeholder != wantPH[i] {
			t.Errorf("span[%d].Placeholder = %q, want %q", i, s.Placeholder, wantPH[i])
		}
	}
}

func TestRoundTrip(t *testing.T) {
	inputs := []string{
		"Допоможи, сервіс падає. Ось:\n```\njava.lang.NullPointerException\n```\nЯк виправити?",
		"endpoint https://api.example.com/v1/users з $API_TOKEN і `fetchUsers()`",
		"мок com.shop.OrderProcessor.process, файл src/main/App.java, ключ a.b.c",
		`payload {"id": 1, "name": "x"} і запит SELECT id FROM t;`,
		"no protected spans here at all",
	}
	for _, in := range inputs {
		normalized, spans := Extract(in, prefix)
		if err := Validate(normalized, spans, prefix); err != nil {
			t.Errorf("Validate(normalized) unexpected error for %q: %v", in, err)
		}
		restored := Restore(normalized, spans)
		if restored != in {
			t.Errorf("round trip mismatch\n in:       %q\n restored: %q", in, restored)
		}
	}
}

func TestRestoreHandlesOriginalContainingPlaceholderText(t *testing.T) {
	spans := []Span{
		{ID: 0, Original: "__ALA_PROTECTED_001__", Placeholder: "__ALA_PROTECTED_000__"},
		{ID: 1, Original: "real", Placeholder: "__ALA_PROTECTED_001__"},
	}
	got := Restore("a __ALA_PROTECTED_000__ b __ALA_PROTECTED_001__ c", spans)
	want := "a __ALA_PROTECTED_001__ b real c"
	if got != want {
		t.Fatalf("Restore = %q, want %q", got, want)
	}
}

func TestValidate(t *testing.T) {
	_, spans := Extract("call `a()` and `b()`", prefix)
	if len(spans) != 2 {
		t.Fatalf("setup: got %d spans, want 2", len(spans))
	}
	p0, p1 := spans[0].Placeholder, spans[1].Placeholder

	tests := []struct {
		name    string
		output  string
		wantErr bool
	}{
		{"valid in order", "use " + p0 + " then " + p1, false},
		{"valid with prose around", "Do X with " + p0 + ", then Y with " + p1 + ".", false},
		{"missing placeholder", "only " + p0 + " here", true},
		{"duplicated placeholder", p0 + " " + p0 + " " + p1, true},
		{"reordered", p1 + " before " + p0, true},
		{"unknown renumbered placeholder", p0 + " " + p1 + " __ALA_PROTECTED_9__", true},
		{"malformed placeholder", p0 + " " + p1 + " __ALA_PROTECTED_NNN__", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.output, spans, prefix)
			if tt.wantErr && err == nil {
				t.Errorf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestValidateUnordered(t *testing.T) {
	_, spans := Extract("call `a()` and `b()`", prefix)
	if len(spans) != 2 {
		t.Fatalf("setup: got %d spans, want 2", len(spans))
	}
	p0, p1 := spans[0].Placeholder, spans[1].Placeholder

	tests := []struct {
		name    string
		output  string
		wantErr bool
	}{
		{"in order", "use " + p0 + " then " + p1, false},
		{"reordered is allowed", p1 + " before " + p0, false},
		{"missing placeholder", "only " + p0 + " here", true},
		{"duplicated placeholder", p0 + " " + p0 + " " + p1, true},
		{"unknown renumbered placeholder", p0 + " " + p1 + " __ALA_PROTECTED_9__", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUnordered(tt.output, spans, prefix)
			if tt.wantErr && err == nil {
				t.Errorf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestValidateUnorderedNoSpansRejectsHallucinatedPlaceholder(t *testing.T) {
	if err := ValidateUnordered("plain text", nil, prefix); err != nil {
		t.Errorf("expected nil for no spans, got %v", err)
	}
	if err := ValidateUnordered("model invented __ALA_PROTECTED_NNN__", nil, prefix); err == nil {
		t.Fatal("expected error for hallucinated placeholder with no protected spans")
	}
}

func TestValidateNoSpans(t *testing.T) {
	if err := Validate("plain model output, nothing protected", nil, prefix); err != nil {
		t.Errorf("expected nil for no spans, got %v", err)
	}
}

func TestValidateNoSpansRejectsHallucinatedPlaceholder(t *testing.T) {
	if err := Validate("model invented __ALA_PROTECTED_NNN__", nil, prefix); err == nil {
		t.Fatal("expected error for hallucinated placeholder with no protected spans")
	}
}

func TestValidateNoSpansUsesConfiguredPrefix(t *testing.T) {
	const custom = "__CUSTOM_SPAN_"
	if err := Validate("model invented __CUSTOM_SPAN_007__", nil, custom); err == nil {
		t.Fatal("expected error for hallucinated placeholder matching the configured prefix")
	}
	if err := Validate("model invented __ALA_PROTECTED_007__", nil, custom); err != nil {
		t.Errorf("default-prefix token must not trip a custom-prefix validation: %v", err)
	}
}
