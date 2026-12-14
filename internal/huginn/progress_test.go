package huginn

import "testing"

func TestProgressAgainstBatch(t *testing.T) {
	a := &Analyzer{}

	done, total := a.progressAgainst(10, 1)
	if done != 0 || total != 10 {
		t.Fatalf("start: done=%d total=%d", done, total)
	}

	a.noteBatchFinished()
	a.noteBatchFinished()
	done, total = a.progressAgainst(8, 1)
	if done != 2 || total != 10 {
		t.Fatalf("mid: done=%d total=%d", done, total)
	}

	// Queue grows by 5 while 2 already done → total becomes 15.
	done, total = a.progressAgainst(13, 1)
	if done != 2 || total != 15 {
		t.Fatalf("grew: done=%d total=%d", done, total)
	}

	done, total = a.progressAgainst(0, 0)
	if done != 0 || total != 0 {
		t.Fatalf("idle reset: done=%d total=%d", done, total)
	}
}
