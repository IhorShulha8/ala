package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/IhorShulha8/ala/internal/config"
)

func (a *app) trSetEnabled(args []string, enabled bool) int {
	name := "ala tr off"
	if enabled {
		name = "ala tr on"
	}
	if len(args) == 0 {
		return a.trSetEnabledValue(enabled)
	}
	fmt.Fprintf(a.stderr, "%s: this command does not take arguments\n", name)
	return 1
}

func (a *app) trLang(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(a.stderr, "ala tr lang: expected a language code")
		return 1
	}
	return a.trSetLanguage(args[0])
}

func (a *app) trHook(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(a.stderr, "ala tr hook: expected a subcommand: install | uninstall")
		return 1
	}
	sub := args[0]
	if sub != "install" && sub != "uninstall" {
		fmt.Fprintf(a.stderr, "ala tr hook: unknown subcommand %q (expected install | uninstall)\n", sub)
		return 1
	}
	project, ok := a.parseSkillScope("tr hook "+sub, args[1:])
	if !ok {
		return 1
	}
	if sub == "install" {
		if !a.installResponseTranslation(project) {
			return 1
		}
		return 0
	}
	if !a.uninstallResponseTranslation(project) {
		return 1
	}
	return 0
}

func (a *app) trSetEnabledValue(enabled bool) int {
	cfg, path, err := a.loadConfigWithoutValidate()
	if err != nil {
		fmt.Fprintf(a.stderr, "ala tr: %v\nrun `ala config init` to create a default config\n", err)
		return 1
	}
	cfg.ResponseTranslation = enabled
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(a.stderr, "ala tr: invalid config after update: %v\n", err)
		return 1
	}
	if err := updateConfigFields(path, map[string]any{"response_translation": enabled}); err != nil {
		fmt.Fprintf(a.stderr, "ala tr: update config: %v\n", err)
		return 1
	}
	if enabled {
		fmt.Fprintf(a.stderr, "response translation enabled (%s)\n", cfg.ResponseTranslationLanguage)
	} else {
		fmt.Fprintln(a.stderr, "response translation disabled")
	}
	return 0
}

func (a *app) trSetLanguage(lang string) int {
	normalized := config.NormalizeTranslationLanguage(lang)
	if !config.SupportedTranslationLanguage(normalized) {
		fmt.Fprintf(a.stderr, "ala tr lang: unsupported language %q; use one of: %s\n", lang, config.SupportedTranslationLanguages())
		return 1
	}

	cfg, path, err := a.loadConfigWithoutValidate()
	if err != nil {
		fmt.Fprintf(a.stderr, "ala tr: %v\nrun `ala config init` to create a default config\n", err)
		return 1
	}
	cfg.ResponseTranslationLanguage = normalized
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(a.stderr, "ala tr: invalid config after update: %v\n", err)
		return 1
	}
	if err := updateConfigFields(path, map[string]any{"response_translation_language": normalized}); err != nil {
		fmt.Fprintf(a.stderr, "ala tr: update config: %v\n", err)
		return 1
	}
	if lang != normalized {
		fmt.Fprintf(a.stderr, "response translation language set to %s (from alias %s)\n", normalized, lang)
	} else {
		fmt.Fprintf(a.stderr, "response translation language set to %s\n", normalized)
	}
	return 0
}

func (a *app) loadConfigWithoutValidate() (*config.Config, string, error) {
	path, err := a.resolveConfigPath()
	if err != nil {
		return nil, "", err
	}
	cfg, err := config.Load(path)
	if err != nil {
		return nil, path, err
	}
	return cfg, path, nil
}

func updateConfigFields(path string, updates map[string]any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	for k, v := range updates {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		raw[k] = b
	}
	out, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(path), ".ala-config-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(out); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
