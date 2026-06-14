package protect

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type Span struct {
	ID          int
	Original    string
	Placeholder string
}

type spanPattern struct {
	re   *regexp.Regexp
	trim bool
}

var hardTier1 = []spanPattern{
	{regexp.MustCompile("(?s)```.*?```"), false},                                         // fenced code blocks
	{regexp.MustCompile(`(?m)^.*(?:Exception|Error)\b.*(?:\n[ \t]+at .*)+`), false},      // java-style stack traces
	{regexp.MustCompile("`[^`\n]+`"), false},                                             // inline code
	{regexp.MustCompile(`https?://[^\s)]+`), true},                                       // URLs
	{regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.-]+`), true},                               // emails
	{regexp.MustCompile(`\b[A-Z][A-Z0-9_]{2,}=[^\s]+`), true},                            // FOO=value env assignments
	{regexp.MustCompile(`\$\{[A-Za-z_][A-Za-z0-9_]*\}|\$[A-Za-z_][A-Za-z0-9_]*`), false}, // ${VAR} / $VAR
	{regexp.MustCompile(`@[A-Z][A-Za-z0-9_]+`), false},                                   // annotations (@Bean)
}

var pathTier1 = []spanPattern{
	{regexp.MustCompile(`(?:\.{1,2}|~)/[\w.~-]+(?:/[\w.~-]+)*`), true}, // ./ ../ ~/ anchored paths
	{regexp.MustCompile(`/?[\w.~-]+(?:/[\w.~-]+){2,}`), true},          // 3+ segment paths, optional leading /
}

var dottedTier1 = []spanPattern{
	{regexp.MustCompile(`\b[A-Za-z_]\w*(?:\.[A-Za-z_]\w*){2,}\b`), false}, // dotted FQNs / config keys (a.b.c)
}

var sqlRe = regexp.MustCompile(`(?is)\bSELECT\b.+?\bFROM\b.+?;`) // SELECT ... FROM ... ;
var jsonKeyRe = regexp.MustCompile(`"[^"]*"\s*:`)                // a quoted key, to confirm a {...} is JSON
var pathTokenRe = regexp.MustCompile(`[^\s"'(){}\[\]<>]+`)

// trailing punctuation stripped from loose matches.
const trimSet = ".,;:!?"

type candidate struct{ start, end int }

func Extract(text, prefix string) (string, []Span) {
	kept := selectCandidates(text, append(append(hardTier1, pathTier1...), dottedTier1...), true)
	return replaceCandidates(text, prefix, kept)
}

func ExtractForSkillCommand(text, prefix, projectRoot string) (string, []Span, []string) {
	hard := selectCandidates(text, hardTier1, true)
	paths := withoutOverlaps(existingPathCandidates(text, projectRoot), hard)
	dotted := withoutOverlaps(selectCandidates(text, dottedTier1, false), append(hard, paths...))
	placeholderCands := selectNonOverlapping(append(hard, dotted...))
	normalized, spans := replaceCandidates(text, prefix, placeholderCands)
	return normalized, spans, candidateText(text, paths)
}

func replaceCandidates(text, prefix string, kept []candidate) (string, []Span) {
	spans := make([]Span, len(kept))
	var b strings.Builder
	prev := 0
	for i, c := range kept {
		ph := fmt.Sprintf("%s%03d__", prefix, i)
		spans[i] = Span{ID: i, Original: text[c.start:c.end], Placeholder: ph}
		b.WriteString(text[prev:c.start])
		b.WriteString(ph)
		prev = c.end
	}
	b.WriteString(text[prev:])
	return b.String(), spans
}

func selectCandidates(text string, patterns []spanPattern, includeStructured bool) []candidate {
	var cands []candidate

	for _, p := range patterns {
		for _, loc := range p.re.FindAllStringIndex(text, -1) {
			start, end := loc[0], loc[1]
			if p.trim {
				end = trimEnd(text, start, end)
			}
			if end > start {
				cands = append(cands, candidate{start, end})
			}
		}
	}
	if includeStructured {
		for _, loc := range sqlRe.FindAllStringIndex(text, -1) {
			cands = append(cands, candidate{loc[0], loc[1]})
		}
		cands = append(cands, jsonCandidates(text)...)
	}

	return selectNonOverlapping(cands)
}

func selectNonOverlapping(cands []candidate) []candidate {
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].start != cands[j].start {
			return cands[i].start < cands[j].start
		}
		return cands[i].end > cands[j].end
	})

	var kept []candidate
	lastEnd := 0
	for _, c := range cands {
		if c.start >= lastEnd {
			kept = append(kept, c)
			lastEnd = c.end
		}
	}
	return kept
}

func withoutOverlaps(cands, blockers []candidate) []candidate {
	var filtered []candidate
	for _, c := range cands {
		if !overlapsAny(c, blockers) {
			filtered = append(filtered, c)
		}
	}
	return filtered
}

func overlapsAny(c candidate, blockers []candidate) bool {
	for _, b := range blockers {
		if c.start < b.end && b.start < c.end {
			return true
		}
	}
	return false
}

func candidateText(text string, cands []candidate) []string {
	out := make([]string, len(cands))
	for i, c := range cands {
		out[i] = text[c.start:c.end]
	}
	return out
}

func existingPathCandidates(text, projectRoot string) []candidate {
	var cands []candidate
	for _, loc := range pathTokenRe.FindAllStringIndex(text, -1) {
		start, end := trimToken(text, loc[0], loc[1])
		if end <= start {
			continue
		}
		path := text[start:end]
		if existingFilePath(path, projectRoot) {
			cands = append(cands, candidate{start, end})
		}
	}
	return selectNonOverlapping(cands)
}

func trimToken(text string, start, end int) (int, int) {
	for start < end && strings.IndexByte("`'\".,;:!?", text[start]) >= 0 {
		start++
	}
	for end > start && strings.IndexByte("`'\".,;:!?", text[end-1]) >= 0 {
		end--
	}
	return start, end
}

func existingFilePath(path, projectRoot string) bool {
	if path == "" {
		return false
	}
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			path = filepath.Join(home, path[2:])
		}
	}
	if filepath.IsAbs(path) {
		return pathExists(path)
	}
	if projectRoot == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return false
		}
		projectRoot = cwd
	}
	return pathExists(filepath.Join(projectRoot, filepath.FromSlash(path)))
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func trimEnd(text string, start, end int) int {
	for end > start && strings.IndexByte(trimSet, text[end-1]) >= 0 {
		end--
	}
	return end
}

func jsonCandidates(text string) []candidate {
	var cands []candidate
	for i := 0; i < len(text); {
		if text[i] != '{' {
			i++
			continue
		}
		end := matchBrace(text, i)
		if end < 0 {
			break
		}
		if jsonKeyRe.MatchString(text[i:end]) {
			cands = append(cands, candidate{i, end})
		}
		i = end
	}
	return cands
}

func matchBrace(text string, start int) int {
	depth := 0
	inStr := false
	esc := false
	for j := start; j < len(text); j++ {
		c := text[j]
		if inStr {
			switch {
			case esc:
				esc = false
			case c == '\\':
				esc = true
			case c == '"':
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return j + 1
			}
		}
	}
	return -1
}

func Restore(text string, spans []Span) string {
	if len(spans) == 0 {
		return text
	}
	byPlaceholder := make(map[string]string, len(spans))
	for _, s := range spans {
		byPlaceholder[s.Placeholder] = s.Original
	}
	re := placeholderLikeRe(spans[0].Placeholder)
	return re.ReplaceAllStringFunc(text, func(ph string) string {
		if orig, ok := byPlaceholder[ph]; ok {
			return orig
		}
		return ph
	})
}

func ValidateSoftPaths(modelOutput string, paths []string) error {
	for _, p := range paths {
		if !strings.Contains(modelOutput, p) {
			return fmt.Errorf("file path %q was lost or changed by the model", p)
		}
	}
	return nil
}

func Validate(modelOutput string, spans []Span, prefix string) error {
	return validate(modelOutput, spans, prefix, true)
}

func ValidateUnordered(modelOutput string, spans []Span, prefix string) error {
	return validate(modelOutput, spans, prefix, false)
}

func validate(modelOutput string, spans []Span, prefix string, ordered bool) error {
	if len(spans) == 0 {
		if tok := placeholderLikeRe(prefix + "000__").FindString(modelOutput); tok != "" {
			return fmt.Errorf("unexpected placeholder %q in model output", tok)
		}
		return nil
	}

	known := make(map[string]int, len(spans))
	for _, s := range spans {
		known[s.Placeholder] = s.ID
	}

	re := placeholderLikeRe(spans[0].Placeholder)
	locs := re.FindAllStringIndex(modelOutput, -1)

	counts := make(map[int]int, len(spans))
	order := make([]int, 0, len(locs))
	for _, l := range locs {
		tok := modelOutput[l[0]:l[1]]
		id, ok := known[tok]
		if !ok {
			return fmt.Errorf("unknown placeholder %q in model output (renumbered or hallucinated)", tok)
		}
		counts[id]++
		order = append(order, id)
	}

	for _, s := range spans {
		switch counts[s.ID] {
		case 1:
		case 0:
			return fmt.Errorf("placeholder %s was lost by the model", s.Placeholder)
		default:
			return fmt.Errorf("placeholder %s appears %d times (duplicated)", s.Placeholder, counts[s.ID])
		}
	}

	if ordered {
		for i, id := range order {
			if id != i {
				return fmt.Errorf("placeholder order changed: expected id %d at position %d, found id %d", i, i, id)
			}
		}
	}
	return nil
}

func placeholderLikeRe(placeholder string) *regexp.Regexp {
	prefix := strings.TrimRight(strings.TrimSuffix(placeholder, "__"), "0123456789")
	return regexp.MustCompile(regexp.QuoteMeta(prefix) + `[A-Za-z0-9]+__`)
}
