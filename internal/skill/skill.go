package skill

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed SKILL.md
var Markdown string

func Install(dir, version string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(Markdown), 0o644); err != nil {
		return fmt.Errorf("write SKILL.md: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".ala_version"), []byte(version+"\n"), 0o644); err != nil {
		return fmt.Errorf("write version marker: %w", err)
	}
	return nil
}

func Uninstall(dir string) error {
	if _, err := os.Stat(dir); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s does not exist; nothing to uninstall", dir)
		}
		return fmt.Errorf("inspect %s: %w", dir, err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".ala_version")); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s is not an ALA skill directory (no .ala_version marker); refusing to delete", dir)
		}
		return fmt.Errorf("inspect %s: %w", dir, err)
	}
	return os.RemoveAll(dir)
}
