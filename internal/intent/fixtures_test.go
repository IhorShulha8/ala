package intent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectFixtures(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "inputs")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read fixtures dir: %v", err)
	}

	count := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".txt") {
			continue
		}
		count++
		want := strings.TrimSuffix(e.Name(), ".txt")
		t.Run(want, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				t.Fatalf("read %s: %v", e.Name(), err)
			}
			if got := Detect(string(data), intents); got != want {
				t.Errorf("Detect(%s) = %q, want %q", e.Name(), got, want)
			}
		})
	}

	if count == 0 {
		t.Fatal("no intent fixtures found in testdata/inputs")
	}
}
