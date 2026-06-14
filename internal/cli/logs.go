package cli

import (
	"bytes"
	"flag"
	"fmt"
	"os"

	"github.com/IhorShulha8/ala/internal/config"
)

func (a *app) logs(args []string) int {
	fs := flag.NewFlagSet("logs", flag.ContinueOnError)
	fs.SetOutput(a.stderr)
	lines := fs.Int("lines", 50, "number of latest log lines to show")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *lines <= 0 {
		fmt.Fprintln(a.stderr, "ala logs: --lines must be positive")
		return 1
	}

	path, err := a.resolveLogPath()
	if err != nil {
		fmt.Fprintf(a.stderr, "ala logs: %v\n", err)
		return 1
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintf(a.stderr, "No ala log file found at %s\n", path)
			return 0
		}
		fmt.Fprintf(a.stderr, "ala logs: read %s: %v\n", path, err)
		return 1
	}

	for _, line := range lastLines(data, *lines) {
		fmt.Fprintln(a.stdout, line)
	}
	return 0
}

func (a *app) resolveLogPath() (string, error) {
	logFile := config.Defaults().Logging.LogFile
	if cfgPath, err := a.resolveConfigPath(); err == nil {
		if cfg, err := config.Load(cfgPath); err == nil && cfg.Logging.LogFile != "" {
			logFile = cfg.Logging.LogFile
		}
	}
	return expandHome(logFile)
}

func lastLines(data []byte, n int) []string {
	data = bytes.TrimRight(data, "\n")
	if len(data) == 0 {
		return nil
	}
	parts := bytes.Split(data, []byte{'\n'})
	if len(parts) > n {
		parts = parts[len(parts)-n:]
	}
	lines := make([]string, len(parts))
	for i, p := range parts {
		lines[i] = string(p)
	}
	return lines
}
