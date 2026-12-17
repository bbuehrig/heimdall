package skald

import (
	"path/filepath"
	"testing"
)

func TestAutoArticleSKU(t *testing.T) {
	root := t.TempDir()
	svc, err := New(Config{Enabled: true, OutputDir: "out"}, filepath.Join(root, "meta"), root, nil)
	if err != nil {
		t.Fatal(err)
	}
	a1, err := svc.UpsertArticle(Article{
		Kind: ArticleKindService, Description: "Dev", Unit: "HUR",
		UnitPrice: "95", TaxRate: "19",
	})
	if err != nil {
		t.Fatal(err)
	}
	if a1.SKU != "DL-0001" {
		t.Fatalf("first service sku %#v", a1.SKU)
	}
	a2, err := svc.UpsertArticle(Article{
		Kind: ArticleKindProduct, Description: "Domain", Unit: "C62",
		UnitPrice: "2.50", TaxRate: "19", SKU: "ART-9",
	})
	if err != nil {
		t.Fatal(err)
	}
	if a2.SKU != "ART-9" {
		t.Fatalf("kept sku %#v", a2.SKU)
	}
	a3, err := svc.UpsertArticle(Article{
		Kind: ArticleKindService, Description: "Ops", Unit: "HUR",
		UnitPrice: "80", TaxRate: "19",
	})
	if err != nil {
		t.Fatal(err)
	}
	if a3.SKU != "DL-0002" {
		t.Fatalf("next service want DL-0002 got %#v", a3.SKU)
	}
	a4, err := svc.UpsertArticle(Article{
		Kind: ArticleKindProduct, Description: "Cable", Unit: "C62",
		UnitPrice: "5", TaxRate: "19",
	})
	if err != nil {
		t.Fatal(err)
	}
	if a4.SKU != "ART-0001" {
		t.Fatalf("first product sku %#v", a4.SKU)
	}
	list, err := svc.ListArticles()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range list {
		if a.SKU == "" {
			t.Fatalf("list left empty sku on %s", a.Description)
		}
	}
}
