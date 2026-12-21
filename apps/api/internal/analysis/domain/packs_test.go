package domain

import (
	"errors"
	"testing"
	"time"
)

func TestTrialOffers(t *testing.T) {
	var b Balance
	for _, p := range []Pack{{"checks-5-v1", 5, 69}, {"checks-10-v1", 10, 119}, {LegacyPackID, 20, 199}} {
		next, err := b.Purchase(p)
		if err != nil || next.Paid != p.Checks || next.Free != 0 {
			t.Fatal("wrong number of checks")
		}
		next, err = next.Purchase(p)
		if err != nil || next.Paid != 2*p.Checks {
			t.Fatal("second pack was not added")
		}
		for range 2 * p.Checks {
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

func TestEarlyCheckoutAndReplayAcrossReset(t *testing.T) {
	now := time.Date(2026, 12, 31, 20, 59, 59, 0, time.UTC)
	b := Balance{}.At(now)
	b.Free, b.Paid = 4, 17
	pack, _ := FindPack(LegacyPackID)
	id := [32]byte{5}
	guest := RestoreAccount(now, b, nil, true)
	old, err := guest.Buy(pack, id, LegacyActivation)
	if err != nil || old.Operation.Failure != ChecksRemaining || old.Balance != b {
		t.Fatal("legacy activation changed a nonempty balance")
	}
	first, err := guest.Buy(pack, id, TopUp)
	if err != nil || first.Operation.State != Completed || first.Balance.Free != 4 || first.Balance.Paid != 37 {
		t.Fatal("an active check should not prevent a purchase")
	}
	next := now.Add(time.Second)
	live, debit, err := first.Balance.At(next).Spend()
	if err != nil || live.Free != 9 || live.Paid != 37 || debit != Free {
		t.Fatal("reset or spending lost the purchase")
	}
	again, err := RestoreAccount(next, live, &first.Operation, false).Buy(pack, id, TopUp)
	if err != nil || !again.Replay || again.Balance != first.Balance {
		t.Fatal("the replay must return the receipt at checkout")
	}
	previous := first.Operation
	previous.AfterPurchase = Balance{}
	legacy, err := RestoreAccount(next, live, &previous, false).Buy(pack, id, TopUp)
	if err != nil || !legacy.Replay || legacy.Balance != (Balance{Month: b.Month, Paid: 20}) {
		t.Fatal("unreadable v1 checkout")
	}
}

func TestNoPartialCredit(t *testing.T) {
	p := Packs()[0]
	b := Balance{Paid: MaxPaidChecks - p.Checks}
	full, err := b.Purchase(p)
	if err != nil || full.Paid != MaxPaidChecks {
		t.Fatal("last complete pack")
	}
	b.Paid++
	if got, err := b.Purchase(p); !errors.Is(err, BalanceFull) || got != b {
		t.Fatal("partially credited pack")
	}
}
