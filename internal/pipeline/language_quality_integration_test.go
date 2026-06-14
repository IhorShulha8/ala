//go:build integration

package pipeline

import (
	"context"
	"os"
	"strings"
	"testing"
	"unicode"
)

func requireLanguageQualityTests(t *testing.T) {
	t.Helper()
	if os.Getenv("ALA_OLLAMA_QUALITY_TESTS") != "1" {
		t.Skip("set ALA_OLLAMA_QUALITY_TESTS=1 to run multilingual Ollama quality checks")
	}
}

func TestIntegrationLanguageQualityOptimizeToEnglish(t *testing.T) {
	requireLanguageQualityTests(t)

	cfg := integrationConfig()
	requireOllama(t, cfg)

	tests := []struct {
		name      string
		input     string
		required  []string
		forbidden []string
	}{
		{
			name:      "spanish",
			input:     "Corrige el timeout de login en Redis, pero no cambies la interfaz publica.",
			required:  []string{"login", "redis"},
			forbidden: []string{"corrige", "pero no cambies", "interfaz publica", "interfaz pública"},
		},
		{
			name:      "portuguese",
			input:     "Corrija o timeout de login no Redis, mas nao altere a interface publica.",
			required:  []string{"login", "redis"},
			forbidden: []string{"corrija", "mas nao", "mas não", "interface publica", "interface pública"},
		},
		{
			name:      "japanese",
			input:     "Redis の login timeout を修正してください。ただし public API は変更しないでください。",
			required:  []string{"login", "redis"},
			forbidden: []string{"修正", "変更"},
		},
		{
			name:      "german",
			input:     "Behebe den Login-Timeout in Redis, aber aendere die public API nicht.",
			required:  []string{"login", "redis"},
			forbidden: []string{"behebe", "aber aendere", "aber ändere"},
		},
		{
			name:      "french",
			input:     "Corrige le timeout de login dans Redis, mais ne modifie pas l'API publique.",
			required:  []string{"login", "redis"},
			forbidden: []string{"corrige", "mais ne modifie", "publique"},
		},
		{
			name:      "chinese",
			input:     "修复 Redis 中的 login timeout，但不要更改 public API。",
			required:  []string{"login", "redis"},
			forbidden: []string{"修复", "更改"},
		},
		{
			name:      "hindi",
			input:     "Redis me login timeout theek karo, lekin public API mat badlo.",
			required:  []string{"login", "redis"},
			forbidden: []string{"theek karo", "lekin", "mat badlo"},
		},
		{
			name:      "hinglish",
			input:     "Redis me login timeout fix karo, public API ko bilkul mat badalna.",
			required:  []string{"login", "redis"},
			forbidden: []string{"fix karo", "bilkul", "mat badalna"},
		},
		{
			name:      "indonesian",
			input:     "Perbaiki timeout login di Redis, tetapi jangan ubah public API.",
			required:  []string{"login", "redis"},
			forbidden: []string{"perbaiki", "tetapi jangan", "ubah"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := Optimize(context.Background(), cfg, tt.input, "")
			if err != nil {
				t.Fatalf("Optimize returned setup error: %v", err)
			}
			if res.FellBack {
				t.Fatalf("Optimize fell back: %s", res.Reason)
			}
			output := strings.ToLower(res.Output)
			for _, want := range tt.required {
				if !strings.Contains(output, want) {
					t.Fatalf("output missing required term %q: %q", want, res.Output)
				}
			}
			for _, bad := range tt.forbidden {
				if strings.Contains(output, bad) {
					t.Fatalf("output still contains source-language phrase %q: %q", bad, res.Output)
				}
			}
		})
	}
}

func TestIntegrationLanguageQualityTranslateFromEnglish(t *testing.T) {
	requireLanguageQualityTests(t)

	cfg := integrationConfig()
	requireOllama(t, cfg)

	input := "Fix the login timeout in Redis. Keep `AuthService` unchanged."
	tests := []struct {
		lang  string
		check func(string) bool
	}{
		{"es", containsAny("corrige", "soluciona", "inicio", "sesion", "sesión")},
		{"pt", containsAny("corrija", "corrige", "login", "tempo")},
		{"ja", containsScript(unicode.Hiragana, unicode.Katakana, unicode.Han)},
		{"de", containsAny("behebe", "login", "zeit", "anmeldung")},
		{"fr", containsAny("corrige", "connexion", "delai", "délai")},
		{"zh", containsScript(unicode.Han)},
		{"hi", containsScript(unicode.Devanagari)},
		{"hinglish", containsAny("login", "redis", "ko", "mein", "me")},
		{"id", containsAny("perbaiki", "login", "waktu", "masuk")},
	}

	for _, tt := range tests {
		t.Run(tt.lang, func(t *testing.T) {
			res, err := TranslateResponse(context.Background(), cfg, input, tt.lang)
			if err != nil {
				t.Fatalf("TranslateResponse: %v", err)
			}
			if !strings.Contains(res.Output, "`AuthService`") {
				t.Fatalf("protected inline code was not preserved: %q", res.Output)
			}
			if strings.EqualFold(strings.TrimSpace(res.Output), input) {
				t.Fatalf("output was not translated: %q", res.Output)
			}
			if !tt.check(strings.ToLower(res.Output)) {
				t.Fatalf("output does not look like target language %s: %q", tt.lang, res.Output)
			}
		})
	}
}

func containsAny(needles ...string) func(string) bool {
	return func(text string) bool {
		for _, needle := range needles {
			if strings.Contains(text, needle) {
				return true
			}
		}
		return false
	}
}

func containsScript(tables ...*unicode.RangeTable) func(string) bool {
	return func(text string) bool {
		for _, r := range text {
			for _, table := range tables {
				if unicode.In(r, table) {
					return true
				}
			}
		}
		return false
	}
}
