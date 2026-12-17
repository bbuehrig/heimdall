package skald

import (
	"testing"
	"time"
)

func TestQuarterHourRounding(t *testing.T) {
	loc := time.Local
	mk := func(h, m, s int) time.Time {
		return time.Date(2026, 3, 15, h, m, s, 0, loc)
	}
	cases := []struct {
		in     time.Time
		floor  time.Time
		ceil   time.Time
	}{
		{mk(8, 3, 0), mk(8, 0, 0), mk(8, 15, 0)},
		{mk(8, 0, 0), mk(8, 0, 0), mk(8, 0, 0)},
		{mk(17, 48, 0), mk(17, 45, 0), mk(18, 0, 0)},
		{mk(17, 45, 0), mk(17, 45, 0), mk(17, 45, 0)},
		{mk(17, 45, 1), mk(17, 45, 0), mk(18, 0, 0)},
		{mk(9, 14, 59), mk(9, 0, 0), mk(9, 15, 0)},
	}
	for _, c := range cases {
		if got := FloorQuarterHour(c.in); !got.Equal(c.floor) {
			t.Errorf("floor %v: got %v want %v", c.in, got, c.floor)
		}
		if got := CeilQuarterHour(c.in); !got.Equal(c.ceil) {
			t.Errorf("ceil %v: got %v want %v", c.in, got, c.ceil)
		}
	}
}

func TestApplyTimeRoundingDuration(t *testing.T) {
	start := time.Date(2026, 3, 15, 8, 3, 0, 0, time.Local)
	stop := time.Date(2026, 3, 15, 17, 48, 0, 0, time.Local)
	e := TimeEntry{StartedAt: start, StoppedAt: &stop}
	ApplyTimeRounding(&e)
	wantStart := time.Date(2026, 3, 15, 8, 0, 0, 0, time.Local)
	wantStop := time.Date(2026, 3, 15, 18, 0, 0, 0, time.Local)
	if !e.StartedAt.Equal(wantStart) {
		t.Fatalf("start got %v", e.StartedAt)
	}
	if e.StoppedAt == nil || !e.StoppedAt.Equal(wantStop) {
		t.Fatalf("stop got %v", e.StoppedAt)
	}
	if e.Minutes != 600 {
		t.Fatalf("minutes got %d want 600", e.Minutes)
	}
}

func TestNormalizeArticleKind(t *testing.T) {
	if NormalizeArticleKind("") != ArticleKindProduct {
		t.Fatal("empty → product")
	}
	if NormalizeArticleKind("service") != ArticleKindService {
		t.Fatal("service")
	}
}

func TestRoundMinutesUp(t *testing.T) {
	cases := []struct{ in, want int }{
		{0, 0}, {1, 15}, {15, 15}, {16, 30}, {47, 60}, {60, 60},
	}
	for _, c := range cases {
		if got := RoundMinutesUp(c.in); got != c.want {
			t.Errorf("RoundMinutesUp(%d)=%d want %d", c.in, got, c.want)
		}
	}
}

func TestBuildRoundedEntryFromSegments(t *testing.T) {
	loc := time.Local
	start1 := time.Date(2026, 3, 15, 8, 3, 0, 0, loc)
	stop1 := time.Date(2026, 3, 15, 8, 20, 0, 0, loc) // 17 exact min
	start2 := time.Date(2026, 3, 15, 10, 0, 0, 0, loc)
	stop2 := time.Date(2026, 3, 15, 10, 10, 0, 0, loc) // 10 exact → total 27 → 30 rounded
	task := Task{
		ID: "t1", ProjectID: "p1", CustomerID: "c1",
		Segments: []TaskSegment{
			{StartedAt: start1, StoppedAt: &stop1},
			{StartedAt: start2, StoppedAt: &stop2},
		},
	}
	e, err := BuildRoundedEntryFromSegments(task, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if e.Minutes != 30 {
		t.Fatalf("minutes %d want 30", e.Minutes)
	}
	wantStart := time.Date(2026, 3, 15, 8, 0, 0, 0, loc)
	if !e.StartedAt.Equal(wantStart) {
		t.Fatalf("start %v want %v", e.StartedAt, wantStart)
	}
	wantStop := wantStart.Add(30 * time.Minute)
	if e.StoppedAt == nil || !e.StoppedAt.Equal(wantStop) {
		t.Fatalf("stop %v want %v", e.StoppedAt, wantStop)
	}
}

func TestInvoiceLineDescription(t *testing.T) {
	cases := []struct{ title, service, want string }{
		{"Sprint Planung", "Beratung", "Sprint Planung"},
		{"Beratung", "Beratung", "Beratung"},
		{"", "Beratung", "Beratung"},
		{"Titel", "", "Titel"},
	}
	for _, c := range cases {
		if got := invoiceLineDescription(c.title, c.service); got != c.want {
			t.Errorf("invoiceLineDescription(%q,%q)=%q want %q", c.title, c.service, got, c.want)
		}
	}
}
