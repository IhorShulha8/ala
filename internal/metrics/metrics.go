package metrics

import (
	"fmt"
	"io"
	"math"

	"github.com/pkoukk/tiktoken-go"
)

type Metrics struct {
	InputTokens      int
	OutputTokens     int
	Reduction        int
	ReductionPercent float64
	Profile          string
	Mode             string
}

type Counter struct {
	profile string
	enc     *tiktoken.Tiktoken
}

func NewCounter(profile string) (*Counter, error) {
	if profile != "cl100k_base" {
		return nil, fmt.Errorf("unsupported tokenizer profile %q; only \"cl100k_base\" is supported", profile)
	}
	enc, err := tiktoken.GetEncoding(profile)
	if err != nil {
		return nil, fmt.Errorf("load tokenizer profile %q: %w", profile, err)
	}
	return &Counter{profile: profile, enc: enc}, nil
}

func (c *Counter) Count(text string) int {
	return len(c.enc.EncodeOrdinary(text))
}

func Compute(c *Counter, rawInput, finalOutput string) Metrics {
	in := c.Count(rawInput)
	out := c.Count(finalOutput)
	m := Metrics{
		InputTokens:  in,
		OutputTokens: out,
		Reduction:    in - out,
		Profile:      c.profile,
	}
	if in > 0 {
		m.ReductionPercent = float64(in-out) / float64(in) * 100
	}
	return m
}

func Report(w io.Writer, m Metrics, fellBack bool, reason, outcome string) {
	if fellBack {
		if reason == "" {
			fmt.Fprintf(w, "ALA returned original prompt (%.1f%%, %d→%d tokens)\n", m.ReductionPercent, m.InputTokens, m.OutputTokens)
			return
		}
		fmt.Fprintf(w, "ALA returned original prompt (%.1f%%, %d→%d tokens): %s\n", m.ReductionPercent, m.InputTokens, m.OutputTokens, reason)
		return
	}
	if outcome == "translated" {
		fmt.Fprintf(w, "ALA translated prompt (%s, %d→%d tokens)\n", tokenChange(m.ReductionPercent), m.InputTokens, m.OutputTokens)
		return
	}
	fmt.Fprintf(w, "ALA optimized prompt (%s, %d→%d tokens)\n", tokenChange(m.ReductionPercent), m.InputTokens, m.OutputTokens)
}

func tokenChange(reductionPercent float64) string {
	if reductionPercent > 0 {
		return fmt.Sprintf("-%.1f%%", reductionPercent)
	}
	if reductionPercent < 0 {
		return fmt.Sprintf("+%.1f%%", math.Abs(reductionPercent))
	}
	return "0.0%"
}
