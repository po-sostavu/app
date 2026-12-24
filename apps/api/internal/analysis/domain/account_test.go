package domain

import (
	"errors"
	"testing"
	"time"
)

func TestReservationIsNotADebit(t *testing.T) {
	now := time.Date(2026, 12, 31, 20, 59, 50, 0, time.UTC)
	original := Balance{}.At(now)
	original.Free, original.Paid = 0, 3
	id := [32]byte{5}
	start, err := RestoreAccount(now, original, nil, false).Reserve(Check, id)
	if err != nil || start.Operation.State != Running || start.Balance != original {
		t.Fatal("reservation changed balance")
	}
	after := now.Add(10 * time.Second)
	account := RestoreAccount(after, original, &start.Operation, true)
	done, err := account.Settle(start.Operation, "")
	if err != nil || done.Operation.Debit != Free || done.Balance.Free != 9 || done.Balance.Paid != 3 {
		t.Fatal("a new month must be applied at completion")
	}
	same := RestoreAccount(after, done.Balance, &done.Operation, true)
	replay, err := same.Reserve(Check, id)
	if err != nil || !replay.Replay || replay.Operation != done.Operation || replay.Balance != done.Balance {
		t.Fatal("did not replay completed entry")
	}
	if _, err := same.Reserve(Recalculate, id); !errors.Is(err, KeyConflict) {
		t.Fatal("changed kind must conflict")
	}
	if _, err := same.Reserve(Check, [32]byte{6}); !errors.Is(err, KeyConflict) {
		t.Fatal("changed payload must conflict")
	}
	if _, err := same.Settle(start.Operation, ""); !errors.Is(err, Uncertain) {
		t.Fatal("double settlement")
	}
}

func TestOnlyLiveAttemptCanSpend(t *testing.T) {
	now := time.Now()
	b := Balance{}.At(now)
	b.Free = 1
	if _, err := RestoreAccount(now, b, nil, true).Reserve(Check, [32]byte{}); !errors.Is(err, Busy) {
		t.Fatal("two reservations")
	}
	start, err := RestoreAccount(now, b, nil, false).Reserve(Check, [32]byte{1})
	if err != nil {
		t.Fatal(err)
	}
	live := RestoreAccount(now, b, &start.Operation, false)
	for _, change := range []func(*Operation){
		func(op *Operation) { op.Started = now.Add(-time.Millisecond) },
		func(op *Operation) { op.Fingerprint[0]++ },
		func(op *Operation) { op.Kind = Recalculate },
	} {
		another := start.Operation
		change(&another)
		if _, err := live.Settle(another, ""); !errors.Is(err, Uncertain) {
			t.Fatal("another attempt spent the balance")
		}
	}
	for reason, want := range map[Problem]State{Uncertain: Unknown, Problem("unreadable_label"): Failed} {
		got, e := live.Settle(start.Operation, reason)
		if e != nil || got.Operation.State != want || got.Operation.Failure != reason || got.Operation.Debit != "" || got.Balance != b {
			t.Fatalf("failure charged: %+v", got)
		}
	}
	late := RestoreAccount(now.Add(ReservationLifetime), b, &start.Operation, false)
	if _, err := late.Settle(start.Operation, ""); !errors.Is(err, Uncertain) {
		t.Fatal("expired reservation accepted")
	}
	old, err := late.Reserve(Check, start.Operation.Fingerprint)
	if err != nil || !old.Replay || old.Operation.State != Unknown {
		t.Fatal("expired work must not restart")
	}
}

func TestEmptyAccountCanRecalculate(t *testing.T) {
	now := time.Now()
	b := Balance{}.At(now)
	b.Free = 0
	account := RestoreAccount(now, b, nil, false)
	full, err := account.Reserve(Check, [32]byte{1})
	if err != nil || full.Operation.Failure != NoChecks || full.Operation.State != Failed {
		t.Fatal("empty account admitted")
	}
	started, err := account.Reserve(Recalculate, [32]byte{2})
	if err != nil {
		t.Fatal(err)
	}
	result, err := RestoreAccount(now, b, &started.Operation, false).Settle(started.Operation, "")
	if err != nil || result.Operation.State != Completed || result.Operation.Debit != "" || result.Balance != b {
		t.Fatal("reassessment charged")
	}
}

func TestGuestCannotUseStoredAllowance(t *testing.T) {
	a := RestoreAccount(time.Now(), Balance{Guest: true, Free: 10, Paid: 20}, nil, false)
	for _, kind := range []Kind{Check, Recalculate} {
		if _, err := a.Reserve(kind, [32]byte{}); !errors.Is(err, LoginRequired) {
			t.Fatalf("%s without login: %v", kind, err)
		}
	}
	for _, mode := range []PurchaseMode{TopUp, LegacyActivation} {
		if _, err := a.Buy(Packs()[0], [32]byte{}, mode); !errors.Is(err, LoginRequired) {
			t.Fatalf("purchase without login: %v", err)
		}
	}
}
