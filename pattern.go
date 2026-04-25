package blink1

import (
	"fmt"
	"strconv"
	"strings"
)

// ParsedPattern is a Blink1Control-compatible pattern string.
type ParsedPattern struct {
	Repeats int
	Lines   []PatternLine
}

// ParsePattern parses Blink1Control pattern strings such as
// "10,#ff00ff,0.1,0,#00ff00,0.1,0".
func ParsePattern(s string) (ParsedPattern, error) {
	s = strings.TrimSpace(strings.Trim(s, "{}"))
	if s == "" {
		return ParsedPattern{}, fmt.Errorf("blink1: empty pattern")
	}
	parts := strings.Split(s, ",")
	if len(parts) < 4 || (len(parts)-1)%3 != 0 {
		return ParsedPattern{}, fmt.Errorf("blink1: malformed pattern %q", s)
	}
	repeats, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return ParsedPattern{}, fmt.Errorf("blink1: parse repeats: %w", err)
	}
	out := ParsedPattern{Repeats: repeats}
	for i := 1; i < len(parts); i += 3 {
		color, err := ParseRGB(parts[i])
		if err != nil {
			return ParsedPattern{}, err
		}
		seconds, err := strconv.ParseFloat(strings.TrimSpace(parts[i+1]), 64)
		if err != nil {
			return ParsedPattern{}, fmt.Errorf("blink1: parse pattern seconds %q: %w", parts[i+1], err)
		}
		led, err := strconv.ParseUint(strings.TrimSpace(parts[i+2]), 0, 8)
		if err != nil {
			return ParsedPattern{}, fmt.Errorf("blink1: parse pattern LED %q: %w", parts[i+2], err)
		}
		out.Lines = append(out.Lines, PatternLine{
			R:        color.R,
			G:        color.G,
			B:        color.B,
			FadeMs:   uint(seconds * 1000),
			Position: byte(len(out.Lines)),
			LED:      byte(led),
		})
	}
	return out, nil
}
