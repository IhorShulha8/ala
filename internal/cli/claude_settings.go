package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

const stopHookTimeout = 60

const stopHookScriptRef = ".claude/hooks/ala-stop.sh"

var stopHookExecutable = os.Executable

func (a *app) installStopHook(project bool) (settingsPath string, changed bool, err error) {
	settingsPath, err = a.claudeSettingsPath(project)
	if err != nil {
		return "", false, err
	}
	if err := a.writeStopHookScript(project); err != nil {
		return settingsPath, false, err
	}
	command, err := a.stopHookCommand(project)
	if err != nil {
		return settingsPath, false, err
	}
	root, original, existed, err := readClaudeSettings(settingsPath)
	if err != nil {
		return settingsPath, false, err
	}

	stop := hooksStop(root)
	if exact, ala := countStopHook(stop, command); exact == 1 && ala == 1 {
		return settingsPath, false, nil
	}

	stop, _ = removeStopHook(stop)
	stop = append(stop, map[string]any{
		"hooks": []any{
			map[string]any{
				"type":    "command",
				"command": command,
				"timeout": float64(stopHookTimeout),
			},
		},
	})
	setHooksStop(root, stop)

	if err := writeClaudeSettings(settingsPath, root, original, existed); err != nil {
		return settingsPath, false, err
	}
	return settingsPath, true, nil
}

func (a *app) uninstallStopHook(project bool) (settingsPath string, changed bool, err error) {
	settingsPath, err = a.claudeSettingsPath(project)
	if err != nil {
		return "", false, err
	}
	scriptRemoved, err := a.removeStopHookScript(project)
	if err != nil {
		return settingsPath, false, err
	}
	root, original, existed, err := readClaudeSettings(settingsPath)
	if err != nil {
		return settingsPath, false, err
	}
	if !existed {
		return settingsPath, scriptRemoved, nil
	}

	stop := hooksStop(root)
	if len(stop) == 0 {
		return settingsPath, scriptRemoved, nil
	}

	stop, removed := removeStopHook(stop)
	if removed == 0 {
		return settingsPath, scriptRemoved, nil
	}
	setHooksStop(root, stop)

	if err := writeClaudeSettings(settingsPath, root, original, true); err != nil {
		return settingsPath, false, err
	}
	return settingsPath, true, nil
}

func (a *app) claudeBaseDir(project bool) (string, error) {
	if project {
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("resolve current directory: %w", err)
		}
		return filepath.Join(cwd, ".claude"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".claude"), nil
}

func (a *app) claudeSettingsPath(project bool) (string, error) {
	base, err := a.claudeBaseDir(project)
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "settings.json"), nil
}

func (a *app) stopHookScriptPath(project bool) (string, error) {
	base, err := a.claudeBaseDir(project)
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "hooks", "ala-stop.sh"), nil
}

func (a *app) stopHookCommand(project bool) (string, error) {
	if project {
		return "${CLAUDE_PROJECT_DIR}/" + stopHookScriptRef, nil
	}
	scriptPath, err := a.stopHookScriptPath(false)
	if err != nil {
		return "", err
	}
	return shellCommandPath(filepath.ToSlash(scriptPath)), nil
}

func (a *app) writeStopHookScript(project bool) error {
	scriptPath, err := a.stopHookScriptPath(project)
	if err != nil {
		return err
	}
	exe, err := stopHookExecutable()
	if err != nil || !filepath.IsAbs(exe) {
		exe = "ala"
	}
	content := "#!/usr/bin/env bash\nexec " + shellCommandPath(exe) + " hook stop\n"
	if err := os.MkdirAll(filepath.Dir(scriptPath), 0o755); err != nil {
		return fmt.Errorf("create hooks directory: %w", err)
	}
	if err := os.WriteFile(scriptPath, []byte(content), 0o755); err != nil {
		return fmt.Errorf("write %s: %w", scriptPath, err)
	}
	if err := os.Chmod(scriptPath, 0o755); err != nil {
		return fmt.Errorf("chmod %s: %w", scriptPath, err)
	}
	return nil
}

func (a *app) removeStopHookScript(project bool) (bool, error) {
	scriptPath, err := a.stopHookScriptPath(project)
	if err != nil {
		return false, err
	}
	if err := os.Remove(scriptPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func shellCommandPath(path string) string {
	if path == "" || !needsShellQuoting(path) {
		return path
	}
	return "'" + strings.ReplaceAll(path, "'", "'\\''") + "'"
}

func needsShellQuoting(path string) bool {
	return strings.IndexFunc(path, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("/._-:", r))
	}) >= 0
}

func readClaudeSettings(path string) (map[string]any, []byte, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]any{}, nil, false, nil
	}
	if err != nil {
		return nil, nil, false, err
	}
	if strings.TrimSpace(string(data)) == "" {
		return map[string]any{}, data, true, nil
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return map[string]any{}, data, true, nil
	}
	if root == nil {
		root = map[string]any{}
	}
	return root, data, true, nil
}

func hooksStop(root map[string]any) []any {
	hooks, ok := root["hooks"].(map[string]any)
	if !ok {
		return nil
	}
	stop, ok := hooks["Stop"].([]any)
	if !ok {
		return nil
	}
	return stop
}

func setHooksStop(root map[string]any, stop []any) {
	hooks, ok := root["hooks"].(map[string]any)
	if !ok {
		hooks = map[string]any{}
		root["hooks"] = hooks
	}
	if len(stop) == 0 {
		delete(hooks, "Stop")
		return
	}
	hooks["Stop"] = stop
}

func countStopHook(stop []any, command string) (exact, ala int) {
	for _, group := range stop {
		hooks, ok := groupHooks(group)
		if !ok {
			continue
		}
		for _, hook := range hooks {
			cmd, ok := hookCommand(hook)
			if !ok || !isALAStopHookCommand(cmd) {
				continue
			}
			ala++
			if cmd == command {
				exact++
			}
		}
	}
	return exact, ala
}

func removeStopHook(stop []any) ([]any, int) {
	removed := 0
	filteredStop := make([]any, 0, len(stop))
	for _, group := range stop {
		groupMap, ok := group.(map[string]any)
		if !ok {
			filteredStop = append(filteredStop, group)
			continue
		}
		hooks, ok := groupHooks(groupMap)
		if !ok {
			filteredStop = append(filteredStop, group)
			continue
		}
		filteredHooks := make([]any, 0, len(hooks))
		for _, hook := range hooks {
			cmd, ok := hookCommand(hook)
			if ok && isALAStopHookCommand(cmd) {
				removed++
				continue
			}
			filteredHooks = append(filteredHooks, hook)
		}
		if len(filteredHooks) == 0 {
			continue
		}
		groupMap["hooks"] = filteredHooks
		filteredStop = append(filteredStop, groupMap)
	}
	return filteredStop, removed
}

func groupHooks(group any) ([]any, bool) {
	groupMap, ok := group.(map[string]any)
	if !ok {
		return nil, false
	}
	hooks, ok := groupMap["hooks"].([]any)
	return hooks, ok
}

func hookCommand(hook any) (string, bool) {
	hookMap, ok := hook.(map[string]any)
	if !ok {
		return "", false
	}
	if hookMap["type"] != "command" {
		return "", false
	}
	command, ok := hookMap["command"].(string)
	return command, ok
}

func isALAStopHookCommand(command string) bool {
	command = strings.TrimSpace(command)
	if strings.Contains(command, stopHookScriptRef) {
		return true
	}
	return command == "ala hook stop" ||
		strings.HasSuffix(command, "/ala hook stop") ||
		strings.HasSuffix(command, " ala hook stop") ||
		strings.HasSuffix(command, "/ala' hook stop")
}

func writeClaudeSettings(path string, root map[string]any, original []byte, existed bool) error {
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	if existed && string(out) == string(original) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".ala-claude-settings-*.tmp")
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
