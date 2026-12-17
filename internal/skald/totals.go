package skald

import (
	"fmt"
	"sort"
	"strings"

	"github.com/shopspring/decimal"
)

func parseDec(s string) (decimal.Decimal, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if s == "" {
		return decimal.Zero, nil
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero, fmt.Errorf("invalid decimal %q: %w", s, err)
	}
	return d, nil
}

func decStr(d decimal.Decimal) string {
	return d.StringFixed(2)
}

// ComputeTotals calculates net/tax/gross from lines.
func ComputeTotals(lines []Line) (Totals, error) {
	type key struct {
		rate string
		cat  string
	}
	buckets := map[key]struct {
		net decimal.Decimal
		tax decimal.Decimal
	}{}
	netSum := decimal.Zero
	taxSum := decimal.Zero

	for i, line := range lines {
		qty, err := parseDec(line.Quantity)
		if err != nil {
			return Totals{}, fmt.Errorf("line %d qty: %w", i+1, err)
		}
		price, err := parseDec(line.UnitPrice)
		if err != nil {
			return Totals{}, fmt.Errorf("line %d price: %w", i+1, err)
		}
		disc, err := parseDec(line.DiscountPct)
		if err != nil {
			return Totals{}, fmt.Errorf("line %d discount: %w", i+1, err)
		}
		rate, err := parseDec(line.TaxRate)
		if err != nil {
			return Totals{}, fmt.Errorf("line %d tax: %w", i+1, err)
		}
		lineNet := qty.Mul(price)
		if disc.IsPositive() {
			lineNet = lineNet.Sub(lineNet.Mul(disc).Div(decimal.NewFromInt(100)))
		}
		lineNet = lineNet.Round(2)
		lineTax := lineNet.Mul(rate).Div(decimal.NewFromInt(100)).Round(2)
		cat := line.TaxCategory
		if cat == "" {
			cat = "S"
		}
		k := key{rate: decStr(rate), cat: cat}
		b := buckets[k]
		b.net = b.net.Add(lineNet)
		b.tax = b.tax.Add(lineTax)
		buckets[k] = b
		netSum = netSum.Add(lineNet)
		taxSum = taxSum.Add(lineTax)
	}

	keys := make([]key, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].rate != keys[j].rate {
			return keys[i].rate < keys[j].rate
		}
		return keys[i].cat < keys[j].cat
	})
	outBuckets := make([]TaxBucket, 0, len(keys))
	for _, k := range keys {
		b := buckets[k]
		outBuckets = append(outBuckets, TaxBucket{
			TaxRate:     k.rate,
			TaxCategory: k.cat,
			Net:         decStr(b.net),
			Tax:         decStr(b.tax),
		})
	}
	return Totals{
		Net:        decStr(netSum),
		Tax:        decStr(taxSum),
		Gross:      decStr(netSum.Add(taxSum)),
		TaxBuckets: outBuckets,
	}, nil
}
