package domain

import (
	"errors"
	"testing"
)

func TestTrialOffers(t *testing.T) {
	var b Balance
	for _, p := range []Pack{{"checks-5-v1", 5, 69}, {"checks-10-v1", 10, 119}, {LegacyPackID, 20, 199}} {
		next, err := b.Purchase(p)
		if err != nil || next.Paid != p.Checks || next.Free != 0 {
			t.Fatal("wrong number of checks")
		}
		if _, err = next.Purchase(p); !errors.Is(err, ErrRemaining) {
			t.Fatal("overlapping packs")
		}
		for range p.Checks {
			var debit Debit
			next, debit, err = next.Spend()
			if err != nil || debit != PackDebit {
				t.Fatal("wrong debit")
			}
		}
		if !next.Empty() {
			t.Fatal("unspent checks")
		}
		b = next
	}
	for _, p := range []Pack{{}, {"checks-5-v1", 20, 69}, {"checks-5-v1", 5, 1}} {
		if next, err := b.Purchase(p); !errors.Is(err, ErrPack) || next != b {
			t.Fatal("unknown offer")
		}
	}
}
