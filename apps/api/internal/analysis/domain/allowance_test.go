package domain

import (
	"errors"
	"testing"
	"time"
)

func TestResetAtMoscowMidnight(t *testing.T) {
	for _, reset := range []string{"2027-01-01T00:00:00+03:00", "2028-03-01T00:00:00+03:00"} {
		midnight, err := time.Parse(time.RFC3339, reset)
		if err != nil {
			t.Fatal(err)
		}
		b := Balance{}.At(midnight.Add(-time.Hour))
		b.Free, b.Demo = 1, 7
		if !b.NextReset().Equal(midnight) {
			t.Fatal("wrong reset")
		}
		if before := b.At(midnight.Add(-time.Nanosecond)); before.Free != 1 {
			t.Error("early reset")
		}
		after := b.At(midnight.UTC())
		if after.Free != 10 || after.Demo != 7 {
			t.Fatalf("bad reset: %+v", after)
		}
		after, source, err := after.Spend()
		if err != nil || source != Free || after.At(midnight.Add(time.Hour)).Free != 9 || after.Demo != 7 {
			t.Error("free first")
		}
	}
}

func TestRepeatedDemo(t *testing.T) {
	b := Balance{}.At(time.Unix(1800000000, 0))
	if _, err := b.Activate(); !errors.Is(err, ErrRemaining) {
		t.Fatal("early demo")
	}
	for range 10 {
		next, source, err := b.Spend()
		if err != nil || source != Free {
			t.Error("free debit")
		}
		b = next
	}
	for range 3 {
		if _, _, err := b.Spend(); !errors.Is(err, ErrEmpty) {
			t.Error("negative allowance")
		}
		next, err := b.Activate()
		if err != nil || next.Demo != 20 || next.Free != 0 {
			t.Fatal("demo")
		}
		b = next
		if _, err := b.Activate(); !errors.Is(err, ErrRemaining) {
			t.Fatal("overlapping packs")
		}
		for range 20 {
			next, source, err := b.Spend()
			if err != nil || source != Demo {
				t.Fatal("demo debit")
			}
			b = next
		}
	}
}
