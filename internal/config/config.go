package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const DefaultTranslationLanguage = "zh"

type Config struct {
	OllamaEndpoint             string                  `json:"ollama_endpoint"`
	ModelProfile               string                  `json:"model_profile"`
	OllamaModel                string                  `json:"ollama_model"`
	Temperature                float64                 `json:"temperature"`
	TopP                       float64                 `json:"top_p"`
	TokenizerProfile           string                  `json:"tokenizer_profile"`
	MetricsMode                string                  `json:"metrics_mode"`
	ProtectedSpanPolicy        ProtectedSpanPolicy     `json:"protected_span_policy"`
	ModelProfiles              map[string]ModelProfile `json:"model_profiles"`
	ExecutionMode              string                  `json:"execution_mode"`
	DebugForwardRawInput       bool                    `json:"debug_forward_raw_input"`
	Logging                    Logging                 `json:"logging"`
	CoreTranslationInstruction string                  `json:"core_translation_instruction"`

	ResponseTranslation             bool   `json:"response_translation"`
	ResponseTranslationLanguage     string `json:"response_translation_language"`
	ResponseTranslationModelProfile string `json:"response_translation_model_profile"`
	ResponseTranslationInstruction  string `json:"response_translation_instruction"`

	Intents map[string]Intent `json:"intents"`
}

type ProtectedSpanPolicy struct {
	Enabled             bool   `json:"enabled"`
	PlaceholderPrefix   string `json:"placeholder_prefix"`
	OnValidationFailure string `json:"on_validation_failure"`
}

type ModelProfile struct {
	OllamaModel string `json:"ollama_model"`
	UseCase     string `json:"use_case"`
}

type Logging struct {
	Enabled        bool   `json:"enabled"`
	Level          string `json:"level"`
	StructuredLogs bool   `json:"structured_logs"`
	LogFile        string `json:"log_file"`
}

type Intent struct {
	TriggerPatterns []string `json:"trigger_patterns"`
	Headings        []string `json:"headings,omitempty"`
}

var (
	supportedExecutionModes   = map[string]bool{"skill-command": true, "cli-preview": true}
	postMVPExecutionModes     = map[string]bool{"mcp": true, "hook-observability": true}
	supportedTokenizers       = map[string]bool{"cl100k_base": true}
	supportedMetricsModes     = map[string]bool{"estimate": true}
	supportedValidationPolicy = map[string]bool{"fallback_to_original": true}
	translationLanguages      = []struct {
		code string
		name string
	}{
		{"uk", "Ukrainian"},
		{"ru", "Russian"},
		{"de", "German"},
		{"fr", "French"},
		{"es", "Spanish"},
		{"ro", "Romanian"},
		{"pl", "Polish"},
		{"pt", "Portuguese"},
		{"ja", "Japanese"},
		{"zh", "Simplified Chinese"},
		{"hi", "Hindi"},
		{"hinglish", "Hinglish written in Latin script, not plain English; mix Hindi grammar with English technical terms"},
		{"id", "Indonesian"},
	}
)

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	if cfg.CoreTranslationInstruction == "" || cfg.CoreTranslationInstruction == oldCoreTranslationInstruction {
		cfg.CoreTranslationInstruction = coreTranslationInstruction
	}
	if cfg.ResponseTranslationInstruction == "" {
		cfg.ResponseTranslationInstruction = responseTranslationInstruction
	}
	cfg.ResponseTranslationLanguage = NormalizeTranslationLanguage(cfg.ResponseTranslationLanguage)
	return &cfg, nil
}

func (c *Config) Validate() error {
	if !supportedExecutionModes[c.ExecutionMode] {
		if postMVPExecutionModes[c.ExecutionMode] {
			return fmt.Errorf("execution_mode %q is post-MVP and not supported; use \"skill-command\" or \"cli-preview\"", c.ExecutionMode)
		}
		return fmt.Errorf("unknown execution_mode %q; use \"skill-command\" or \"cli-preview\"", c.ExecutionMode)
	}

	if !supportedTokenizers[c.TokenizerProfile] {
		return fmt.Errorf("unsupported tokenizer_profile %q; only \"cl100k_base\" is supported", c.TokenizerProfile)
	}

	if !supportedMetricsModes[c.MetricsMode] {
		return fmt.Errorf("unsupported metrics_mode %q; only \"estimate\" is supported", c.MetricsMode)
	}

	if c.Temperature <= 0 || c.Temperature > 2 {
		return fmt.Errorf("temperature must be in (0, 2], got %v (set it explicitly; a missing or zero value is rejected to avoid unintended greedy decoding)", c.Temperature)
	}
	if c.TopP <= 0 || c.TopP > 1 {
		return fmt.Errorf("top_p must be in (0, 1], got %v", c.TopP)
	}

	if c.OllamaModel == "" {
		if c.ModelProfile == "" {
			return fmt.Errorf("model_profile is required when ollama_model is empty")
		}
		if _, ok := c.ModelProfiles[c.ModelProfile]; !ok {
			return fmt.Errorf("model_profile %q not found in model_profiles", c.ModelProfile)
		}
	}

	if !supportedValidationPolicy[c.ProtectedSpanPolicy.OnValidationFailure] {
		return fmt.Errorf("unknown protected_span_policy.on_validation_failure %q; only \"fallback_to_original\" is supported", c.ProtectedSpanPolicy.OnValidationFailure)
	}

	if c.ResponseTranslation {
		if !SupportedTranslationLanguage(c.ResponseTranslationLanguage) {
			return fmt.Errorf("response_translation_language %q is not supported; use one of: %s", c.ResponseTranslationLanguage, SupportedTranslationLanguages())
		}
		if c.ResponseTranslationModelProfile != "" {
			if _, ok := c.ModelProfiles[c.ResponseTranslationModelProfile]; !ok {
				return fmt.Errorf("response_translation_model_profile %q not found in model_profiles", c.ResponseTranslationModelProfile)
			}
		}
	}

	return nil
}

func SupportedTranslationLanguage(lang string) bool {
	lang = NormalizeTranslationLanguage(lang)
	for _, l := range translationLanguages {
		if l.code == lang {
			return true
		}
	}
	return false
}

func NormalizeTranslationLanguage(lang string) string {
	lang = strings.ToLower(lang)
	if lang == "ua" {
		return "uk"
	}
	return lang
}

func LanguageName(lang string) string {
	lang = NormalizeTranslationLanguage(lang)
	for _, l := range translationLanguages {
		if l.code == lang {
			return l.name
		}
	}
	return lang
}

func SupportedTranslationLanguages() string {
	parts := make([]string, 0, len(translationLanguages))
	for _, l := range translationLanguages {
		if l.code == "uk" {
			parts = append(parts, "uk (or ua)")
		} else {
			parts = append(parts, l.code)
		}
	}
	return strings.Join(parts, ", ")
}

func (c *Config) ActiveModel() string {
	if c.OllamaModel != "" {
		return c.OllamaModel
	}
	if p, ok := c.ModelProfiles[c.ModelProfile]; ok {
		return p.OllamaModel
	}
	return ""
}

func (c *Config) TranslationModel() (model string, dedicated bool) {
	if c.ResponseTranslationModelProfile != "" {
		if p, ok := c.ModelProfiles[c.ResponseTranslationModelProfile]; ok {
			return p.OllamaModel, true
		}
	}
	if p, ok := c.ModelProfiles["balanced"]; ok {
		return p.OllamaModel, false
	}
	return c.ActiveModel(), false
}
