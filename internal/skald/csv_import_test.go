package skald

import (
	"path/filepath"
	"testing"
)

func TestImportCustomersCSV(t *testing.T) {
	root := t.TempDir()
	svc, err := New(Config{Enabled: true, OutputDir: "out"}, filepath.Join(root, "meta"), root, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = svc.SaveSeller(Seller{
		Name: "Test", Street: "S 1", PostalCode: "30159", City: "Hannover",
		CountryCode: "DE", VATID: "DE1", IBAN: "DE02120300000000202051",
		Email: "a@b.test", DefaultCurrency: "EUR", DefaultTaxRate: "19",
	})

	contacts := []byte("Name;Kontaktart;Kunden-/Lieferantennr.;Strasse (Post);PLZ (Post);Stadt (Post);Land (Post);E-Mail;E-Mail (Standardempfänger);UStID\n" +
		"Autowelt24 GmbH;Kunde;K-00010;Weg 1;06845;Brehna;Deutschland;;Kretzschmar@autoland.de;\n" +
		"LUDO Solutions GmbH;Kunde;K-00035;X 2;30159;Hannover;Deutschland;info@ludo.test;;DE123\n")
	cres, err := svc.ImportCustomersCSV(contacts)
	if err != nil {
		t.Fatal(err)
	}
	if cres.Created != 2 {
		t.Fatalf("customers: %+v", cres)
	}
	list, _ := svc.ListCustomers()
	if len(list) != 2 {
		t.Fatalf("want 2 customers got %d", len(list))
	}
}

func TestImportArticlesCSVPrices(t *testing.T) {
	root := t.TempDir()
	svc, err := New(Config{Enabled: true, OutputDir: "out"}, filepath.Join(root, "meta"), root, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = svc.SaveSeller(Seller{
		Name: "Test", Street: "S 1", PostalCode: "30159", City: "Hannover",
		CountryCode: "DE", VATID: "DE1", IBAN: "DE02120300000000202051",
		Email: "a@b.test", DefaultCurrency: "EUR", DefaultTaxRate: "19",
	})
	// Project stub creates zero-price service first.
	_, _ = svc.UpsertArticle(Article{
		Kind: ArticleKindService, Description: "Holzarbeiten", Unit: "HUR",
		UnitPrice: "0", TaxRate: "19", ExternalID: "papierkram-csv:svc:holzarbeiten",
		ExternalSource: "papierkram-csv",
	})

	csv := []byte("Name;Artikelnummer;Beschreibung;Typ;Netto-Preis;Einheitbezeichnung Einzel;Einheitbezeichnung Mehrfach;USt.-Satz\n" +
		"Holzarbeiten;ART-3;;Dienstleistung;90;Stunde;Stunden;0.19\n" +
		"De-Domain;ART-2;Domain pro Jahr;Ware;2,51;Domain;Domains;0.19\n" +
		"Beratung;;Beratung pauschal;Dienstleistung;120,00;Stunde;Stunden;19\n")
	res, err := svc.ImportArticlesCSV(csv)
	if err != nil {
		t.Fatal(err)
	}
	if res.Created+res.Updated < 3 {
		t.Fatalf("import %+v", res)
	}
	arts, _ := svc.ListArticles()
	var wood, domain, consult Article
	for _, a := range arts {
		switch a.Description {
		case "Holzarbeiten":
			wood = a
		case "De-Domain":
			domain = a
		case "Beratung":
			consult = a
		}
	}
	if wood.UnitPrice != "90.00" {
		t.Fatalf("service price %#v", wood.UnitPrice)
	}
	if wood.TaxRate != "19" {
		t.Fatalf("service tax %#v", wood.TaxRate)
	}
	if wood.SKU != "ART-3" {
		t.Fatalf("service sku %#v", wood.SKU)
	}
	if wood.Kind != ArticleKindService {
		t.Fatalf("kind %#v", wood.Kind)
	}
	if wood.Unit != "HUR" {
		t.Fatalf("unit %#v", wood.Unit)
	}
	if domain.UnitPrice != "2.51" {
		t.Fatalf("product price %#v", domain.UnitPrice)
	}
	if domain.TaxRate != "19" {
		t.Fatalf("product tax %#v", domain.TaxRate)
	}
	if domain.SKU != "ART-2" {
		t.Fatalf("product sku %#v", domain.SKU)
	}
	if domain.Kind != ArticleKindProduct {
		t.Fatalf("product kind %#v", domain.Kind)
	}
	if consult.Kind != ArticleKindService {
		t.Fatalf("consult kind %#v", consult.Kind)
	}
	if consult.UnitPrice != "120.00" {
		t.Fatalf("consult price %#v", consult.UnitPrice)
	}
	if consult.SKU == "" {
		t.Fatalf("consult sku should be auto-assigned")
	}
}
