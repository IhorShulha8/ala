package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallWritesSkillAndMarker(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ala")
	if err := Install(dir, "1.2.3"); err != nil {
		t.Fatalf("Install: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		t.Fatalf("read SKILL.md: %v", err)
	}
	if string(got) != Markdown {
		t.Fatalf("SKILL.md content = %q, want embedded markdown", string(got))
	}

	marker, err := os.ReadFile(filepath.Join(dir, ".ala_version"))
	if err != nil {
		t.Fatalf("read .ala_version: %v", err)
	}
	if strings.TrimSpace(string(marker)) != "1.2.3" {
		t.Fatalf(".ala_version = %q, want 1.2.3", string(marker))
	}
}

func TestUninstallRemovesInstalledSkill(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ala")
	if err := Install(dir, "1.2.3"); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if err := Uninstall(dir); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("dir still exists after Uninstall (err=%v)", err)
	}
}

func TestUninstallRefusesNonAlaDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "important")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	keep := filepath.Join(dir, "keep.txt")
	if err := os.WriteFile(keep, []byte("do not delete"), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	err := Uninstall(dir)
	if err == nil {
		t.Fatal("Uninstall of non-ALA dir = nil, want error")
	}
	if !strings.Contains(err.Error(), ".ala_version") {
		t.Fatalf("error = %v, want it to mention the missing marker", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("Uninstall deleted foreign content: %v", err)
	}
}

func TestUninstallMissingDirectoryReturnsError(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "never-installed")
	if err := Uninstall(dir); err == nil {
		t.Fatal("Uninstall of missing dir = nil, want error")
	}
}

func TestSkillMarkdownUsesFailClosedInjection(t *testing.T) {
	const injection = "!`ala optimize --skill-mode --fail-closed -- \"$ARGUMENTS\"`"
	for _, want := range []string{injection, "disable-model-invocation: true"} {
		if !strings.Contains(Markdown, want) {
			t.Errorf("SKILL.md missing %q", want)
		}
	}

	inject := strings.Index(Markdown, injection)
	heading := strings.Index(Markdown, "\n## ")
	if inject < 0 || heading < 0 || inject > heading {
		t.Errorf("injection line must run as preprocessing before the first ## section (inject=%d, heading=%d)", inject, heading)
	}
}
