package skald

import (
	"sort"
	"strings"

	"github.com/shopspring/decimal"
)

// DefaultDETaxRates are the usual German VAT rates seeded into seller settings.
var DefaultDETaxRates = []string{"0", "7", "19"}

// NormalizeTaxRates cleans, dedupes and sorts rates. Empty input becomes DE defaults.
// defaultRate is forced into the list when missing and returned (falls back to 19).
func NormalizeTaxRates(rates []string, defaultRate string) (normalized []string, def string) {
	seen := map[string]bool{}
	var nums []decimal.Decimal
	add := func(raw string) {
		raw = strings.TrimSpace(strings.ReplaceAll(raw, "%", ""))
		raw = strings.TrimSpace(strings.ReplaceAll(raw, ",", "."))
		if raw == "" {
			return
		}
		d, err := parseDec(raw)
		if err != nil || d.IsNegative() {
			return
		}
		key := taxRateKey(d)
		if seen[key] {
			return
		}
		seen[key] = true
		nums = append(nums, d)
	}

	for _, r := range rates {
		for _, p := range splitTaxRateList(r) {
			add(p)
		}
	}
	if len(nums) == 0 {
		for _, r := range DefaultDETaxRates {
			add(r)
		}
	}

	sort.Slice(nums, func(i, j int) bool { return nums[i].LessThan(nums[j]) })
	normalized = make([]string, 0, len(nums))
	for _, d := range nums {
		normalized = append(normalized, taxRateKey(d))
	}

	defRaw := strings.TrimSpace(strings.ReplaceAll(defaultRate, "%", ""))
	defRaw = strings.ReplaceAll(defRaw, ",", ".")
	if defRaw != "" {
		if d, err := parseDec(defRaw); err == nil {
			def = taxRateKey(d)
		}
	}
	if def == "" || !containsString(normalized, def) {
		if containsString(normalized, "19") {
			def = "19"
		} else {
			def = normalized[len(normalized)-1]
		}
	}
	return normalized, def
}

func splitTaxRateList(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if strings.ContainsAny(s, ";/|") {
		return strings.FieldsFunc(s, func(r rune) bool {
			return r == ';' || r == '/' || r == '|' || r == ',' || r == ' '
		})
	}
	// "0, 7, 19" (list) vs "2,5" (decimal)
	if strings.Contains(s, ", ") || strings.Contains(s, ",\t") {
		parts := strings.Split(s, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				out = append(out, p)
			}
		}
		return out
	}
	return []string{s}
}

func taxRateKey(d decimal.Decimal) string {
	if d.Equal(d.Truncate(0)) {
		return d.StringFixed(0)
	}
	return strings.TrimRight(strings.TrimRight(d.StringFixed(2), "0"), ".")
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
