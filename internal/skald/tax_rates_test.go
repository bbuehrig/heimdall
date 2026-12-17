package skald

import (
	"reflect"
	"testing"
)

func TestNormalizeTaxRates(t *testing.T) {
	rates, def := NormalizeTaxRates(nil, "")
	if !reflect.DeepEqual(rates, DefaultDETaxRates) {
		t.Fatalf("defaults %#v", rates)
	}
	if def != "19" {
		t.Fatalf("def %#v", def)
	}

	rates, def = NormalizeTaxRates([]string{"0, 7, 19"}, "7")
	if !reflect.DeepEqual(rates, []string{"0", "7", "19"}) {
		t.Fatalf("list %#v", rates)
	}
	if def != "7" {
		t.Fatalf("def 7 %#v", def)
	}

	rates, def = NormalizeTaxRates([]string{"19", "7", "0", "19"}, "5")
	if !reflect.DeepEqual(rates, []string{"0", "7", "19"}) {
		t.Fatalf("dedupe %#v", rates)
	}
	if def != "19" {
		t.Fatalf("missing def falls back %#v", def)
	}

	rates, def = NormalizeTaxRates([]string{"0", "7", "19", "5"}, "5")
	if !reflect.DeepEqual(rates, []string{"0", "5", "7", "19"}) {
		t.Fatalf("extra %#v", rates)
	}
	if def != "5" {
		t.Fatalf("extra def %#v", def)
	}
}
