package skald

import (
	"path/filepath"
	"testing"
	"time"
)

func TestSearchCustomersAndInvoices(t *testing.T) {
	root := t.TempDir()
	meta := filepath.Join(root, ".heimdall")
	svc, err := New(Config{Enabled: true, OutputDir: "Ausgangsrechnungen"}, meta, root, nil)
	if err != nil {
		t.Fatal(err)
	}

	c, err := svc.UpsertCustomer(Customer{
		Name: "Acme GmbH", Number: "K-42", Street: "Testweg 1",
		PostalCode: "10115", City: "Berlin", Email: "a@acme.test",
		CountryCode: "DE",
	})
	if err != nil {
		t.Fatal(err)
	}
	inv, err := svc.CreateInvoice(c.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	inv.Subject = "Beratung Q1"
	inv.Number = "RE-100"
	inv.Status = StatusApproved
	inv.UpdatedAt = time.Now()
	if err := svc.store.SaveInvoice(inv); err != nil {
		t.Fatal(err)
	}

	hits, err := svc.Search("Acme")
	if err != nil {
		t.Fatal(err)
	}
	foundCust := false
	for _, h := range hits {
		if h.Source == "skald" && h.Entity == "customer" && h.EntityID == c.ID {
			foundCust = true
		}
	}
	if !foundCust {
		t.Fatalf("missing customer hit in %#v", hits)
	}

	hits, err = svc.Search("RE-100")
	if err != nil {
		t.Fatal(err)
	}
	foundInv := false
	for _, h := range hits {
		if h.Entity == "invoice" && h.EntityID == inv.ID {
			foundInv = true
		}
	}
	if !foundInv {
		t.Fatalf("missing invoice hit in %#v", hits)
	}

	hits, err = svc.Search("type:customer Acme")
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range hits {
		if h.Entity != "customer" {
			t.Fatalf("type:customer leaked %s", h.Entity)
		}
	}

	hits, err = svc.Search("path:foo Acme")
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Fatalf("path: should skip skald, got %d", len(hits))
	}
}
