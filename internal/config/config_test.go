package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultsAreValid(t *testing.T) {
	cfg := Defaults()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Defaults() must pass Validate, got: %v", err)
	}
	want := cfg.ModelProfiles[cfg.ModelProfile].OllamaModel
	if got := cfg.ActiveModel(); got != want {
		t.Errorf("ActiveModel() = %q, want %q (from profile %q)", got, want, cfg.ModelProfile)
	}
	if len(cfg.Intents) != 7 {
		t.Errorf("Defaults() intents = %d, want 7", len(cfg.Intents))
	}
	if _, ok := cfg.Intents["generic"]; !ok {
		t.Error("Defaults() missing required \"generic\" intent")
	}
	if cfg.CoreTranslationInstruction == "" {
		t.Error("Defaults() core_translation_instruction is empty")
	}
}

func TestValidate(t *testing.T) {
	base := func() *Config { return Defaults() }

	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr string
	}{
		{"valid defaults", func(*Config) {}, ""},
		{
			"valid cli-preview mode",
			func(c *Config) { c.ExecutionMode = "cli-preview" },
			"",
		},
		{
			"explicit model without profile",
			func(c *Config) { c.ModelProfile = ""; c.OllamaModel = "llama3" },
			"",
		},
		{
			"post-MVP mcp mode",
			func(c *Config) { c.ExecutionMode = "mcp" },
			"post-MVP",
		},
		{
			"post-MVP hook-observability mode",
			func(c *Config) { c.ExecutionMode = "hook-observability" },
			"post-MVP",
		},
		{
			"unknown execution mode",
			func(c *Config) { c.ExecutionMode = "telepathy" },
			"unknown execution_mode",
		},
		{
			"unsupported tokenizer",
			func(c *Config) { c.TokenizerProfile = "p50k_base" },
			"tokenizer_profile",
		},
		{
			"unsupported metrics mode",
			func(c *Config) { c.MetricsMode = "exact" },
			"metrics_mode",
		},
		{
			"missing profile when model empty",
			func(c *Config) { c.OllamaModel = ""; c.ModelProfile = "" },
			"model_profile is required",
		},
		{
			"profile not in model_profiles",
			func(c *Config) { c.OllamaModel = ""; c.ModelProfile = "ghost" },
			"not found in model_profiles",
		},
		{
			"unknown validation failure policy",
			func(c *Config) { c.ProtectedSpanPolicy.OnValidationFailure = "explode" },
			"on_validation_failure",
		},
		{
			"zero temperature rejected (omitted field)",
			func(c *Config) { c.Temperature = 0 },
			"temperature must be",
		},
		{
			"temperature above range",
			func(c *Config) { c.Temperature = 3 },
			"temperature must be",
		},
		{
			"zero top_p rejected",
			func(c *Config) { c.TopP = 0 },
			"top_p must be",
		},
		{
			"top_p above range",
			func(c *Config) { c.TopP = 1.5 },
			"top_p must be",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := base()
			tt.mutate(cfg)
			err := cfg.Validate()
			switch {
			case tt.wantErr == "" && err != nil:
				t.Fatalf("Validate() = %v, want nil", err)
			case tt.wantErr != "" && err == nil:
				t.Fatalf("Validate() = nil, want error containing %q", tt.wantErr)
			case tt.wantErr != "" && !strings.Contains(err.Error(), tt.wantErr):
				t.Fatalf("Validate() = %v, want error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestResponseTranslationValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr string
	}{
		{"disabled ignores language and profile", func(c *Config) {
			c.ResponseTranslation = false
			c.ResponseTranslationLanguage = ""
			c.ResponseTranslationModelProfile = "nope"
		}, ""},
		{"enabled requires a valid language", func(c *Config) {
			c.ResponseTranslation = true
			c.ResponseTranslationLanguage = "en"
		}, "response_translation_language"},
		{"enabled with uk is valid", func(c *Config) {
			c.ResponseTranslation = true
			c.ResponseTranslationLanguage = "uk"
		}, ""},
		{"enabled normalizes ua alias", func(c *Config) {
			c.ResponseTranslation = true
			c.ResponseTranslationLanguage = "ua"
		}, ""},
		{"enabled accepts existing European languages", func(c *Config) {
			c.ResponseTranslation = true
			c.ResponseTranslationLanguage = "pl"
		}, ""},
		{"enabled accepts Portuguese", func(c *Config) {
			c.ResponseTranslation = true
			c.ResponseTranslationLanguage = "pt"
		}, ""},
		{"enabled accepts Japanese", func(c *Config) {
			c.ResponseTranslation = true
			c.ResponseTranslationLanguage = "ja"
		}, ""},
		{"enabled accepts Simplified Chinese", func(c *Config) {
			c.ResponseTranslation = true
			c.ResponseTranslationLanguage = "zh"
		}, ""},
		{"enabled accepts Hindi", func(c *Config) {
			c.ResponseTranslation = true
			c.ResponseTranslationLanguage = "hi"
		}, ""},
		{"enabled accepts Hinglish", func(c *Config) {
			c.ResponseTranslation = true
			c.ResponseTranslationLanguage = "hinglish"
		}, ""},
		{"enabled accepts Indonesian", func(c *Config) {
			c.ResponseTranslation = true
			c.ResponseTranslationLanguage = "id"
		}, ""},
		{"enabled rejects unknown profile", func(c *Config) {
			c.ResponseTranslation = true
			c.ResponseTranslationLanguage = "ru"
			c.ResponseTranslationModelProfile = "missing"
		}, "response_translation_model_profile"},
		{"enabled accepts a known profile", func(c *Config) {
			c.ResponseTranslation = true
			c.ResponseTranslationLanguage = "ru"
			c.ResponseTranslationModelProfile = "balanced"
		}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Defaults()
			tt.mutate(cfg)
			err := cfg.Validate()
			switch {
			case tt.wantErr == "" && err != nil:
				t.Fatalf("Validate() = %v, want nil", err)
			case tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)):
				t.Fatalf("Validate() = %v, want error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestNormalizeTranslationLanguage(t *testing.T) {
	tests := map[string]string{
		"ua":       "uk",
		"UA":       "uk",
		"uk":       "uk",
		"DE":       "de",
		"ZH":       "zh",
		"HiNgLiSh": "hinglish",
	}
	for input, want := range tests {
		if got := NormalizeTranslationLanguage(input); got != want {
			t.Errorf("NormalizeTranslationLanguage(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestTranslationModel(t *testing.T) {
	cfg := &Config{
		ModelProfile: "active",
		ModelProfiles: map[string]ModelProfile{
			"active":    {OllamaModel: "model-active"},
			"balanced":  {OllamaModel: "model-balanced"},
			"dedicated": {OllamaModel: "model-dedicated"},
		},
	}

	cfg.ResponseTranslationModelProfile = "dedicated"
	if model, dedicated := cfg.TranslationModel(); model != "model-dedicated" || !dedicated {
		t.Fatalf("dedicated profile: got (%q, %v), want (model-dedicated, true)", model, dedicated)
	}

	cfg.ResponseTranslationModelProfile = ""
	if model, dedicated := cfg.TranslationModel(); model != "model-balanced" || dedicated {
		t.Fatalf("no dedicated profile must fall back to the balanced profile: got (%q, %v), want (model-balanced, false)", model, dedicated)
	}

	delete(cfg.ModelProfiles, "balanced")
	if model, dedicated := cfg.TranslationModel(); model != "model-active" || dedicated {
		t.Fatalf("no balanced profile must fall back to ActiveModel(): got (%q, %v), want (model-active, false)", model, dedicated)
	}
}

func TestActiveModel(t *testing.T) {
	tests := []struct {
		name    string
		profile string
		model   string
		want    string
	}{
		{"explicit model wins", "known", "model-explicit", "model-explicit"},
		{"resolves from profile", "known", "", "model-known"},
		{"unknown profile, empty model", "ghost", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				ModelProfile:  tt.profile,
				OllamaModel:   tt.model,
				ModelProfiles: map[string]ModelProfile{"known": {OllamaModel: "model-known"}},
			}
			if got := cfg.ActiveModel(); got != tt.want {
				t.Errorf("ActiveModel() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()

	t.Run("round-trips defaults", func(t *testing.T) {
		path := filepath.Join(dir, "config.json")
		data, err := json.MarshalIndent(Defaults(), "", "  ")
		if err != nil {
			t.Fatalf("marshal defaults: %v", err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatalf("write config: %v", err)
		}
		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("Load() = %v, want nil", err)
		}
		if err := cfg.Validate(); err != nil {
			t.Errorf("loaded config failed Validate: %v", err)
		}
		if want := Defaults().OllamaEndpoint; cfg.OllamaEndpoint != want {
			t.Errorf("ollama_endpoint = %q, want %q", cfg.OllamaEndpoint, want)
		}
	})

	t.Run("migrates old default prompt in memory", func(t *testing.T) {
		path := filepath.Join(dir, "old-prompt.json")
		cfg := Defaults()
		cfg.CoreTranslationInstruction = oldCoreTranslationInstruction
		data, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			t.Fatalf("marshal config: %v", err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatalf("write config: %v", err)
		}
		loaded, err := Load(path)
		if err != nil {
			t.Fatalf("Load() = %v, want nil", err)
		}
		if loaded.CoreTranslationInstruction != coreTranslationInstruction {
			t.Fatalf("CoreTranslationInstruction was not migrated")
		}
	})

	t.Run("preserves custom prompt", func(t *testing.T) {
		path := filepath.Join(dir, "custom-prompt.json")
		cfg := Defaults()
		cfg.CoreTranslationInstruction = "custom prompt"
		data, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			t.Fatalf("marshal config: %v", err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatalf("write config: %v", err)
		}
		loaded, err := Load(path)
		if err != nil {
			t.Fatalf("Load() = %v, want nil", err)
		}
		if loaded.CoreTranslationInstruction != "custom prompt" {
			t.Fatalf("CoreTranslationInstruction = %q, want custom prompt", loaded.CoreTranslationInstruction)
		}
	})

	t.Run("does not default response translation language on load", func(t *testing.T) {
		path := filepath.Join(dir, "empty-response-language.json")
		cfg := Defaults()
		cfg.ResponseTranslationLanguage = ""
		data, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			t.Fatalf("marshal config: %v", err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatalf("write config: %v", err)
		}
		loaded, err := Load(path)
		if err != nil {
			t.Fatalf("Load() = %v, want nil", err)
		}
		if loaded.ResponseTranslationLanguage != "" {
			t.Fatalf("ResponseTranslationLanguage = %q, want empty", loaded.ResponseTranslationLanguage)
		}
		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read config: %v", err)
		}
		if string(after) != string(data) {
			t.Fatalf("Load() mutated the config file on disk:\nbefore:\n%s\nafter:\n%s", data, after)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		_, err := Load(filepath.Join(dir, "does-not-exist.json"))
		if err == nil {
			t.Fatal("Load() of missing file = nil, want error")
		}
		if !strings.Contains(err.Error(), "read config") {
			t.Errorf("Load() error = %v, want \"read config\" context", err)
		}
	})

	t.Run("malformed json", func(t *testing.T) {
		path := filepath.Join(dir, "bad.json")
		if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
			t.Fatalf("write bad config: %v", err)
		}
		_, err := Load(path)
		if err == nil {
			t.Fatal("Load() of malformed json = nil, want error")
		}
		if !strings.Contains(err.Error(), "parse config") {
			t.Errorf("Load() error = %v, want \"parse config\" context", err)
		}
	})
}

func TestLoadFixtures(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "config")

	tests := []struct {
		file        string
		wantLoadErr string
		wantValErr  string
	}{
		{"valid.json", "", ""},
		{"invalid_execution_mode.json", "", "unknown execution_mode"},
		{"invalid_temperature.json", "", "temperature must be"},
		{"invalid_missing_profile.json", "", "not found in model_profiles"},
		{"incomplete.json", "", "execution_mode"},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			cfg, err := Load(filepath.Join(dir, tt.file))
			if tt.wantLoadErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantLoadErr) {
					t.Fatalf("Load(%s) = %v, want error containing %q", tt.file, err, tt.wantLoadErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load(%s) = %v, want nil", tt.file, err)
			}
			err = cfg.Validate()
			switch {
			case tt.wantValErr == "" && err != nil:
				t.Fatalf("Validate(%s) = %v, want nil", tt.file, err)
			case tt.wantValErr != "" && err == nil:
				t.Fatalf("Validate(%s) = nil, want error containing %q", tt.file, tt.wantValErr)
			case tt.wantValErr != "" && !strings.Contains(err.Error(), tt.wantValErr):
				t.Fatalf("Validate(%s) = %v, want error containing %q", tt.file, err, tt.wantValErr)
			}
		})
	}
}

func TestExampleConfigMatchesDefaults(t *testing.T) {
	path := filepath.Join("..", "..", "config.example.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("config.example.json not found: %v", err)
	}
	want, err := json.MarshalIndent(Defaults(), "", "  ")
	if err != nil {
		t.Fatalf("marshal defaults: %v", err)
	}
	got := strings.TrimRight(string(data), "\n")
	if got != string(want) {
		t.Errorf("config.example.json is out of sync with Defaults(); regenerate it")
	}
}
