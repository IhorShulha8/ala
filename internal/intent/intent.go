package intent

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/IhorShulha8/ala/internal/config"
)

const genericIntent = "generic"

func Detect(text string, intents map[string]config.Intent) string {
	lower := strings.ToLower(text)

	best := ""
	bestScore := 0
	tied := false

	for name, in := range intents {
		if name == genericIntent {
			continue
		}
		score := 0
		for _, p := range in.TriggerPatterns {
			if matchesWord(lower, strings.ToLower(p)) {
				score++
			}
		}
		switch {
		case score == 0:
		case score > bestScore:
			best, bestScore, tied = name, score, false
		case score == bestScore:
			tied = true
		}
	}

	if bestScore == 0 || tied {
		return genericIntent
	}
	return best
}

func Headings(name string, intents map[string]config.Intent) string {
	in, ok := intents[name]
	if !ok {
		return ""
	}
	return strings.Join(in.Headings, "\n")
}

func Valid(name string, intents map[string]config.Intent) bool {
	_, ok := intents[name]
	return ok
}

func matchesWord(text, pattern string) bool {
	if pattern == "" {
		return false
	}
	for from := 0; from <= len(text)-len(pattern); {
		idx := strings.Index(text[from:], pattern)
		if idx < 0 {
			return false
		}
		start := from + idx
		end := start + len(pattern)
		if !letterBefore(text, start) && !letterAfter(text, end) {
			return true
		}
		from = start + 1
	}
	return false
}

func letterBefore(text string, start int) bool {
	if start == 0 {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(text[:start])
	return unicode.IsLetter(r)
}

func letterAfter(text string, end int) bool {
	if end >= len(text) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(text[end:])
	return unicode.IsLetter(r)
}
