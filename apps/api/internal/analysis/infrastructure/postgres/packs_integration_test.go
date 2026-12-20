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
	s := createGuest(t, a, 0)
	packs := domain.Packs()
	if _, err := services[0].Purchase(ctx, s, request(s, 0).Key, "unsupported"); !errors.Is(err, domain.ErrPack) {
		t.Fatal("unknown offer")
	}
	errs := simultaneous(func(i int) error {
		_, err := services[i].Purchase(ctx, s, request(s, i).Key, packs[i].ID)
		return err
	})
	winner := 0
	if errs[0] != nil {
		winner = 1
	}
	if errs[winner] != nil || !errors.Is(errs[1-winner], command.ErrRemaining) {
		t.Fatalf("double pack: %v", errs)
	}
	other := services[1-winner]
	key := request(s, winner).Key
	if _, err := other.Purchase(ctx, s, key, packs[1-winner].ID); !errors.Is(err, command.ErrKeyConflict) {
		t.Fatal("offer switched on retry")
	}
	if _, err := other.Activate(ctx, s, key); !errors.Is(err, command.ErrKeyConflict) {
		t.Fatal("legacy endpoint must check the same key")
	}
	if got, err := other.Purchase(ctx, s, key, packs[winner].ID); err != nil || got.Paid != packs[winner].Checks {
		t.Fatal("replay failed")
	}
	if got, err := other.Limits(ctx, s); err != nil || got.Paid != packs[winner].Checks || got.Free != 0 {
		t.Fatal("wrong paid amount")
	}
	if credits.count.Load() != 1 || int(credits.checks.Load()) != packs[winner].Checks {
		t.Fatal("unexpected events")
	}
}

func TestLegacyPackReplay(t *testing.T) {
	ctx := t.Context()
	a, b := testStore(t), testStore(t)
	s := createGuest(t, a, 0)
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
