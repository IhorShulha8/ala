package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/IhorShulha8/ala/internal/config"
	"github.com/IhorShulha8/ala/internal/skill"
)

func (a *app) install(args []string) int {
	project, ok := a.parseSkillScope("install", args)
	if !ok {
		return 1
	}
	dir, err := a.skillDir(project)
	if err != nil {
		fmt.Fprintf(a.stderr, "ala install: %v\n", err)
		return 1
	}
	if err := skill.Install(dir, Version); err != nil {
		fmt.Fprintf(a.stderr, "ala install: %v\n", err)
		return 1
	}
	fmt.Fprintf(a.stderr, "Installed the /ala skill to %s\n", dir)

	fmt.Fprintln(a.stderr, `Use it in Claude Code with:  /ala your prompt`)
	fmt.Fprintln(a.stderr, "Response translation is OFF by default. To turn it on, run:  ala tr hook install")
	fmt.Fprintln(a.stderr, "If Claude Code is already open, start a NEW conversation so the skill loads.")
	return 0
}

func (a *app) uninstall(args []string) int {
	project, ok := a.parseSkillScope("uninstall", args)
	if !ok {
		return 1
	}
	dir, err := a.skillDir(project)
	if err != nil {
		fmt.Fprintf(a.stderr, "ala uninstall: %v\n", err)
		return 1
	}
	if err := skill.Uninstall(dir); err != nil {
		fmt.Fprintf(a.stderr, "ala uninstall: %v\n", err)
		return 1
	}
	fmt.Fprintf(a.stderr, "Removed the /ala skill from %s\n", dir)

	settingsPath, changed, err := a.uninstallStopHook(project)
	if err != nil {
		fmt.Fprintf(a.stderr, "ala uninstall: remove response-translation hook: %v\n", err)
		return 1
	}
	if changed {
		fmt.Fprintf(a.stderr, "Removed response translation Stop hook from %s\n", settingsPath)
	}
	return 0
}

func (a *app) installResponseTranslation(project bool) bool {
	settingsPath, changed, err := a.installStopHook(project)
	if err != nil {
		fmt.Fprintf(a.stderr, "ala install: update Claude Code settings: %v\n", err)
		return false
	}
	if changed {
		fmt.Fprintf(a.stderr, "Installed response translation Stop hook in %s\n", settingsPath)
	} else {
		fmt.Fprintf(a.stderr, "Response translation Stop hook already installed in %s\n", settingsPath)
	}

	cfgPath, cfgChanged, lang, err := a.ensureResponseTranslationEnabled()
	if err != nil {
		fmt.Fprintf(a.stderr, "ala install: enable response translation: %v\n", err)
		return false
	}
	if cfgChanged {
		fmt.Fprintf(a.stderr, "Enabled response translation (%s) in %s\n", lang, cfgPath)
	} else {
		fmt.Fprintf(a.stderr, "Response translation already enabled (%s) in %s\n", lang, cfgPath)
	}
	return true
}

func (a *app) uninstallResponseTranslation(project bool) bool {
	settingsPath, changed, err := a.uninstallStopHook(project)
	if err != nil {
		fmt.Fprintf(a.stderr, "ala uninstall: update Claude Code settings: %v\n", err)
		return false
	}
	if changed {
		fmt.Fprintf(a.stderr, "Removed response translation Stop hook from %s\n", settingsPath)
	} else {
		fmt.Fprintf(a.stderr, "Response translation Stop hook was not installed in %s\n", settingsPath)
	}
	return true
}

func (a *app) ensureResponseTranslationEnabled() (path string, changed bool, lang string, err error) {
	path, err = a.resolveConfigPath()
	if err != nil {
		return "", false, "", err
	}
	cfg, err := config.Load(path)
	if errors.Is(err, os.ErrNotExist) {
		cfg = config.Defaults()
		cfg.ResponseTranslation = true
		if err := cfg.Validate(); err != nil {
			return path, false, "", err
		}
		data, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			return path, false, "", err
		}
		data = append(data, '\n')
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return path, false, "", err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return path, false, "", err
		}
		return path, true, cfg.ResponseTranslationLanguage, nil
	}
	if err != nil {
		return path, false, "", err
	}
	lang = config.NormalizeTranslationLanguage(cfg.ResponseTranslationLanguage)
	if lang == "" {
		lang = config.DefaultTranslationLanguage
	}
	changed = !cfg.ResponseTranslation || cfg.ResponseTranslationLanguage != lang
	cfg.ResponseTranslation = true
	cfg.ResponseTranslationLanguage = lang
	if err := cfg.Validate(); err != nil {
		return path, false, "", err
	}
	if !changed {
		return path, false, lang, nil
	}
	if err := updateConfigFields(path, map[string]any{
		"response_translation":          true,
		"response_translation_language": lang,
	}); err != nil {
		return path, false, "", err
	}
	return path, true, lang, nil
}

func (a *app) parseSkillScope(name string, args []string) (project, ok bool) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(a.stderr)
	p := fs.Bool("project", false, "install into ./.claude/skills/ala in the current directory instead of your home")
	if err := fs.Parse(args); err != nil {
		return false, false
	}
	return *p, true
}

func (a *app) skillDir(project bool) (string, error) {
	var base string
	if project {
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("resolve current directory: %w", err)
		}
		base = cwd
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}
		base = home
	}
	return filepath.Join(base, ".claude", "skills", "ala"), nil
}
