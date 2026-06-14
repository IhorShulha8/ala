package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/IhorShulha8/ala/internal/config"
)

type logger struct {
	w io.Writer
}

func (a *app) newLogger(cfg *config.Config) *logger {
	if !cfg.Logging.Enabled {
		return &logger{}
	}
	path, err := expandHome(cfg.Logging.LogFile)
	if err != nil {
		fmt.Fprintf(a.stderr, "ala: logging disabled: %v\n", err)
		return &logger{}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fmt.Fprintf(a.stderr, "ala: logging disabled: %v\n", err)
		return &logger{}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		fmt.Fprintf(a.stderr, "ala: logging disabled: %v\n", err)
		return &logger{}
	}
	return &logger{w: f}
}

func (l *logger) info(msg string, kv ...any)  { l.log("info", msg, kv...) }
func (l *logger) error(msg string, kv ...any) { l.log("error", msg, kv...) }

func (l *logger) Close() {
	if l == nil || l.w == nil {
		return
	}
	if c, ok := l.w.(io.Closer); ok {
		_ = c.Close()
	}
}

func (l *logger) log(level, msg string, kv ...any) {
	if l == nil || l.w == nil {
		return
	}
	rec := map[string]any{
		"time":  time.Now().UTC().Format(time.RFC3339),
		"level": level,
		"msg":   msg,
	}
	for i := 0; i+1 < len(kv); i += 2 {
		if key, ok := kv[i].(string); ok {
			rec[key] = kv[i+1]
		}
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return
	}
	fmt.Fprintln(l.w, string(b))
}
