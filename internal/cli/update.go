package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const goInstallTarget = "github.com/IhorShulha8/ala/cmd/ala@latest"

var (
	updateCommandOutput = func(name string, args ...string) ([]byte, error) {
		cmd := exec.Command(name, args...)
		return cmd.CombinedOutput()
	}
	updateExecutable     = os.Executable
	updateReplaceProgram = replaceProgram
)

type updateResult struct {
	CurrentBinary       string
	InstalledBinary     string
	ReplacedCurrent     bool
	GlobalSkillUpdated  bool
	ProjectSkillUpdated bool
	LogFile             string
}

func (a *app) update(args []string) int {
	if len(args) != 0 {
		fmt.Fprintln(a.stderr, "ala update: this command does not take arguments")
		return 1
	}

	result, err := a.runUpdate()
	if err != nil {
		fmt.Fprintf(a.stderr, "ala update: %v\n", err)
		return 1
	}

	fmt.Fprintln(a.stderr, "ALA updated")
	fmt.Fprintf(a.stderr, "binary: %s\n", result.CurrentBinary)
	if result.InstalledBinary != "" && result.InstalledBinary != result.CurrentBinary {
		fmt.Fprintf(a.stderr, "go install binary: %s\n", result.InstalledBinary)
	}
	if result.ReplacedCurrent {
		fmt.Fprintln(a.stderr, "current binary: replaced")
	} else {
		fmt.Fprintln(a.stderr, "current binary: already current")
	}
	reportSkillUpdate(a.stderr, "global skill", result.GlobalSkillUpdated)
	reportSkillUpdate(a.stderr, "project skill", result.ProjectSkillUpdated)
	fmt.Fprintf(a.stderr, "logs: preserved at %s\n", result.LogFile)
	return 0
}

func reportSkillUpdate(w io.Writer, label string, updated bool) {
	if updated {
		fmt.Fprintf(w, "%s: updated\n", label)
		return
	}
	fmt.Fprintf(w, "%s: not installed, skipped\n", label)
}

func (a *app) runUpdate() (updateResult, error) {
	currentBinary, err := updateExecutable()
	if err != nil {
		return updateResult{}, fmt.Errorf("resolve current executable: %w", err)
	}

	globalSkillDir, err := a.skillDir(false)
	if err != nil {
		return updateResult{}, err
	}
	projectSkillDir, err := a.skillDir(true)
	if err != nil {
		return updateResult{}, err
	}
	globalInstalled := alaSkillInstalled(globalSkillDir)
	projectInstalled := alaSkillInstalled(projectSkillDir)

	if out, err := updateCommandOutput("go", "install", goInstallTarget); err != nil {
		return updateResult{}, commandError("go install "+goInstallTarget, out, err)
	}

	installedBinary, err := goInstalledAlaPath()
	if err != nil {
		return updateResult{}, err
	}

	replaced := false
	if !samePath(currentBinary, installedBinary) {
		if err := updateReplaceProgram(installedBinary, currentBinary); err != nil {
			return updateResult{}, fmt.Errorf("replace current binary %s from %s: %w", currentBinary, installedBinary, err)
		}
		replaced = true
	}

	if globalInstalled {
		if out, err := updateCommandOutput(installedBinary, "install"); err != nil {
			return updateResult{}, commandError(installedBinary+" install", out, err)
		}
	}
	if projectInstalled {
		if out, err := updateCommandOutput(installedBinary, "install", "--project"); err != nil {
			return updateResult{}, commandError(installedBinary+" install --project", out, err)
		}
	}

	logFile := filepath.Join("~", ".local", "state", "ala", "ala.log")
	if expanded, err := expandHome(logFile); err == nil {
		logFile = expanded
	}

	return updateResult{
		CurrentBinary:       currentBinary,
		InstalledBinary:     installedBinary,
		ReplacedCurrent:     replaced,
		GlobalSkillUpdated:  globalInstalled,
		ProjectSkillUpdated: projectInstalled,
		LogFile:             logFile,
	}, nil
}

func alaSkillInstalled(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".ala_version"))
	return err == nil
}

func goInstalledAlaPath() (string, error) {
	gobinOut, err := updateCommandOutput("go", "env", "GOBIN")
	if err != nil {
		return "", commandError("go env GOBIN", gobinOut, err)
	}
	gobin := strings.TrimSpace(string(gobinOut))
	if gobin == "" {
		gopathOut, err := updateCommandOutput("go", "env", "GOPATH")
		if err != nil {
			return "", commandError("go env GOPATH", gopathOut, err)
		}
		gopath := strings.TrimSpace(string(gopathOut))
		if gopath == "" {
			return "", errors.New("go env returned empty GOBIN and GOPATH")
		}
		gobin = filepath.Join(firstPath(gopath), "bin")
	}

	name := "ala"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(gobin, name), nil
}

func firstPath(paths string) string {
	if i := strings.IndexRune(paths, os.PathListSeparator); i >= 0 {
		return paths[:i]
	}
	return paths
}

func commandError(command string, output []byte, err error) error {
	output = bytes.TrimSpace(output)
	if len(output) == 0 {
		return fmt.Errorf("%s failed: %w", command, err)
	}
	return fmt.Errorf("%s failed: %w\n%s", command, err, output)
}

func samePath(a, b string) bool {
	aa, errA := filepath.Abs(a)
	bb, errB := filepath.Abs(b)
	if errA == nil {
		a = aa
	}
	if errB == nil {
		b = bb
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func replaceProgram(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return err
	}

	tmp := dst + ".new"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Chmod(tmp, info.Mode().Perm()); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if runtime.GOOS == "windows" {
		_ = os.Remove(dst)
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		if runtime.GOOS == "windows" {
			return fmt.Errorf("%w (Windows may not allow replacing a running executable; run update from a new shell or reinstall with go install)", err)
		}
		return err
	}
	return nil
}
