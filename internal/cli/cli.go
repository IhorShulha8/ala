package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IhorShulha8/ala/internal/config"
)

const Version = "0.1.0"

type app struct {
	stdin   io.Reader
	stdout  io.Writer
	stderr  io.Writer
	cfgPath string
}

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	a := &app{stdin: stdin, stdout: stdout, stderr: stderr}
	return a.run(args)
}

func (a *app) run(args []string) int {
	if len(args) == 0 {
		a.usage()
		return 1
	}

	switch args[0] {
	case "optimize":
		return a.optimize(args[1:])
	case "tr", "translate":
		return a.translate(args[1:])
	case "install":
		return a.install(args[1:])
	case "uninstall":
		return a.uninstall(args[1:])
	case "update":
		return a.update(args[1:])
	case "logs":
		return a.logs(args[1:])
	case "config":
		return a.config(args[1:])
	case "doctor":
		return a.doctor()
	case "models":
		return a.models(args[1:])
	case "hook":
		return a.hook(args[1:])
	case "version", "--version", "-v":
		a.emit(Version)
		return 0
	case "help", "-h", "--help":
		a.usage()
		return 0
	default:
		fmt.Fprintf(a.stderr, "ala: unknown command %q\n\n", args[0])
		a.usage()
		return 1
	}
}

func (a *app) emit(s string) {
	fmt.Fprintln(a.stdout, s)
}

func (a *app) usage() {
	fmt.Fprint(a.stderr, `
Usage:
  ala install [--project]      set up the /ala skill
  ala uninstall [--project]    remove the /ala skill and translation Stop hook
  ala update                   update the ala binary and existing /ala skills
  ala logs [--lines N]         show the latest ala log entries
  ala tr [--file PATH] ["English text"]   translate English text to response_translation_language (alias: translate)
  ala tr on|off|lang CODE     configure response translation
  ala tr hook install|uninstall [--project]   opt-in response-translation Stop hook
  ala optimize [--file PATH] [--intent NAME] ["raw prompt"]   standalone / backup
  ala config init              write a default config to ~/.config/ala/config.json
  ala config validate          check the config for errors
  ala doctor                   run environment and connectivity diagnostics
  ala models test              verify Ollama connectivity and model availability
  ala hook stop                Stop-hook entry point (invoked by Claude Code, not run by hand)
  ala version                  print the ala version
  ala help                     show this help`)
}

func (a *app) resolveConfigPath() (string, error) {
	if a.cfgPath != "" {
		return a.cfgPath, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home dir: %w", err)
	}
	return filepath.Join(home, ".config", "ala", "config.json"), nil
}

func (a *app) loadConfig() (*config.Config, string, error) {
	path, err := a.resolveConfigPath()
	if err != nil {
		return nil, "", err
	}
	cfg, err := config.Load(path)
	if err != nil {
		return nil, path, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, path, fmt.Errorf("invalid config %s: %w", path, err)
	}
	return cfg, path, nil
}

func intentNames(intents map[string]config.Intent) []string {
	names := make([]string, 0, len(intents))
	for n := range intents {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func expandHome(p string) (string, error) {
	if p != "~" && !strings.HasPrefix(p, "~/") {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home dir: %w", err)
	}
	if p == "~" {
		return home, nil
	}
	return filepath.Join(home, p[2:]), nil
}
