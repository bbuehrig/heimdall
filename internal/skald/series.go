package skald

import (
	"fmt"
	"strconv"
	"strings"
)

// formatNumber expands pattern tokens: {prefix}, {yyyy}, {yy}, {####} (width from # count).
// If the pattern omits {prefix} but a prefix is configured (e.g. pattern "{#####}"),
// the prefix is prepended as "PREFIX-…".
func formatNumber(series Series, year, n int) string {
	pattern := series.Pattern
	if pattern == "" {
		pattern = "{prefix}-{yyyy}-{####}"
	}
	prefix := strings.TrimSpace(series.Prefix)
	out := pattern
	out = strings.ReplaceAll(out, "{prefix}", prefix)
	out = strings.ReplaceAll(out, "{yyyy}", fmt.Sprintf("%04d", year))
	out = strings.ReplaceAll(out, "{yy}", fmt.Sprintf("%02d", year%100))
	// Replace longest ####… first
	for width := 8; width >= 1; width-- {
		token := strings.Repeat("#", width)
		placeholder := "{" + token + "}"
		if strings.Contains(out, placeholder) {
			out = strings.ReplaceAll(out, placeholder, fmt.Sprintf("%0*d", width, n))
		}
	}
	if !strings.Contains(pattern, "{") {
		// plain prefix + padded number
		return fmt.Sprintf("%s-%04d-%04d", prefix, year, n)
	}
	if prefix != "" && !strings.Contains(pattern, "{prefix}") {
		if !strings.HasPrefix(out, prefix+"-") && out != prefix && !strings.HasPrefix(out, prefix) {
			out = prefix + "-" + out
		}
	}
	return out
}

func parseYear(dateYYYYMMDD string, fallback int) int {
	if len(dateYYYYMMDD) >= 4 {
		if y, err := strconv.Atoi(dateYYYYMMDD[:4]); err == nil {
			return y
		}
	}
	return fallback
}
