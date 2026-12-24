//go:build integration

package postgres

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	tracking "github.com/po-sostavu/app/apps/api/internal/tracking/application"
)

type testCredits struct {
	count  atomic.Int32
	checks atomic.Int32
}

func (c *testCredits) Observe(_ context.Context, e tracking.Event) {
	if pack, ok := e.Detail.(tracking.Activated); ok {
		c.count.Add(1)
		c.checks.Add(int32(pack.Checks))
	}
}

func TestCheckoutAcrossPools(t *testing.T) {
	ctx := t.Context()
	a, b := testStore(t), testStore(t)
	credits := new(testCredits)
	services := [2]command.Ledger{{Store: a, Events: credits}, {Store: b, Events: credits}}
	s := createMember(t, a, 7)
	packs := domain.Packs()
	if _, err := services[0].Purchase(ctx, s, request(s, 0).Key, "unsupported"); !errors.Is(err, domain.ErrPack) {
		t.Fatal("unknown offer")
	}

	var receipts [2]domain.Balance
	errs := simultaneous(func(i int) error {
		var err error
		receipts[i], err = services[i].Purchase(ctx, s, request(s, i).Key, packs[i].ID)
		return err
	})
	if errs[0] != nil || errs[1] != nil {
		t.Fatalf("independent purchases: %v", errs)
	}
	first := 0
	if receipts[0].Paid == 15 {
		first = 1
	}
	if receipts[first].Paid != packs[first].Checks || receipts[1-first].Paid != 15 {
		t.Fatalf("inconsistent receipt sequence: %+v", receipts)
	}
	for i, receipt := range receipts {
		key := request(s, i).Key
		peer := services[1-i]
		if _, err := peer.Purchase(ctx, s, key, packs[1-i].ID); !errors.Is(err, command.ErrKeyConflict) {
			t.Fatal("offer switched on retry")
		}
		if _, err := peer.Activate(ctx, s, key); !errors.Is(err, command.ErrKeyConflict) {
			t.Fatal("legacy endpoint must check the same key")
		}
		got, err := peer.Purchase(ctx, s, key, packs[i].ID)
		if err != nil || got != receipt || got.Free != 7 {
			t.Fatalf("different purchase replay: %+v, %v", got, err)
		}
	}
	errs = simultaneous(func(i int) error {
		paid, err := services[i].Purchase(ctx, s, request(s, 2).Key, domain.LegacyPackID)
		if err == nil && (paid.Free != 7 || paid.Paid != 35) {
			t.Errorf("same confirmation: %+v", paid)
		}
		return err
	})
	if errs[0] != nil || errs[1] != nil || credits.count.Load() != 3 || credits.checks.Load() != 35 {
		t.Fatalf("wrong number of checkouts: %v", errs)
	}
	if got, err := services[0].Limits(ctx, s); err != nil || got.Paid != 35 || got.Free != 7 {
		t.Fatal("wrong paid amount")
	}
}

func TestCheckoutDuringSettlement(t *testing.T) {
	ctx := t.Context()
	a, b := testStore(t), testStore(t)
	fixture := receiptFixture(t, a)
	s := createMember(t, a, 1)
	first, peer := command.Ledger{Store: a}, command.Ledger{Store: b}
	original, err := first.Purchase(ctx, s, request(s, 0).Key, domain.LegacyPackID)
	if err != nil || original.Free != 1 || original.Paid != 20 {
		t.Fatal("cannot buy before the free checks run out")
	}
	for i := range 2 {
		permit, _, beginErr := first.Begin(ctx, request(s, i+1))
		if beginErr != nil {
			t.Fatal(beginErr)
		}
		errs := simultaneous(func(j int) error {
			if j == 0 {
				return first.Complete(ctx, permit, fixture)
			}
			_, purchaseErr := peer.Purchase(ctx, s, request(s, i+3).Key, domain.Packs()[0].ID)
			return purchaseErr
		})
		if errs[0] != nil || errs[1] != nil {
			t.Fatalf("purchase and debit: %v", errs)
		}
	}
	if replay, err := peer.Purchase(ctx, s, request(s, 0).Key, domain.LegacyPackID); err != nil || replay != original {
		t.Fatal("original balance not restored for replay")
	}
	if got, err := first.Limits(ctx, s); err != nil || got.Free != 0 || got.Paid != 29 {
		t.Fatalf("lost credit or debit: %+v", got)
	}
}

func TestRejectedPackIsNotRetriedAfterSpend(t *testing.T) {
	ctx := t.Context()
	store := testStore(t)
	s := createMember(t, store, 0)
	owner := s.Owner()
	setPaid := func(paid int) {
		t.Helper()
		if _, err := store.DB.Exec("UPDATE analysis_guest SET demo_remaining=$2 WHERE guest_hash=$1", owner[:], paid); err != nil {
			t.Fatal(err)
		}
	}
	api := command.Ledger{Store: store}
	setPaid(domain.MaxPaidChecks - 1)
	key := request(s, 0).Key
	if _, err := api.Purchase(ctx, s, key, domain.LegacyPackID); !errors.Is(err, command.ErrBalanceFull) {
		t.Fatal("storage overflow")
	}
	setPaid(1)
	if _, err := api.Purchase(ctx, s, key, domain.LegacyPackID); !errors.Is(err, command.ErrBalanceFull) {
		t.Fatal("replayed rejection was changed")
	}
	if got, err := api.Limits(ctx, s); err != nil || got.Paid != 1 {
		t.Fatal("rejection changed the balance")
	}
}

func TestLegacyPackReplay(t *testing.T) {
	ctx := t.Context()
	a, b := testStore(t), testStore(t)
	s := createMember(t, a, 0)
	key := request(s, 0).Key
	credits := new(testCredits)
	first, second := command.Ledger{Store: a, Events: credits}, command.Ledger{Store: b, Events: credits}
	errs := simultaneous(func(i int) error {
		if i == 0 {
			_, err := first.Activate(ctx, s, key)
			return err
		}
		_, err := second.Purchase(ctx, s, key, domain.LegacyPackID)
		return err
	})
	if errs[0] != nil || errs[1] != nil || credits.count.Load() != 1 || credits.checks.Load() != 20 {
		t.Fatalf("legacy replay: %v", errs)
	}
}
