//go:build integration

package postgres

import (
	"errors"
	"testing"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
)

// Only run against the disposable integration database. No real provider is used.
func TestGlobalCapacity(t *testing.T) {
	a, b := Capacity(testStore(t)), Capacity(testStore(t))
	ctx := t.Context()
	reset := func() {
		if _, err := a.DB.Exec("UPDATE analysis_provider_budget SET reserved=0,window_start=date_trunc(period,now(),'UTC')"); err != nil {
			t.Error(err)
		}
		if _, err := a.DB.Exec("UPDATE analysis_provider_slot SET ticket=NULL,held_until=NULL"); err != nil {
			t.Error(err)
		}
	}
	reset()
	t.Cleanup(reset)
	if _, err := a.DB.Exec("UPDATE analysis_provider_budget SET window_start=now()+interval '1 day' WHERE period='day'"); err != nil {
		t.Fatal(err)
	}
	var tickets [2]string
	errs := simultaneous(func(i int) error {
		id, err := [2]Capacity{a, b}[i].Acquire(ctx, command.Check)
		tickets[i] = id
		return err
	})
	if errs[0] != nil || errs[1] != nil || tickets[0] == tickets[1] {
		t.Fatal("tickets", errs)
	}
	if _, err := b.Acquire(ctx, command.Recalculate); !errors.Is(err, command.ErrCapacity) {
		t.Fatalf("concurrency: %v", err)
	}
	if _, err := a.DB.Exec("UPDATE analysis_provider_slot SET held_until=now()-interval '1 second' WHERE ticket=$1", tickets[0]); err != nil {
		t.Fatal(err)
	}
	replacement, err := b.Acquire(ctx, command.Recalculate)
	if err != nil {
		t.Fatal(err)
	}
	if err = a.Return(ctx, tickets[0]); err != nil {
		t.Fatal(err)
	}
	if _, err = a.Acquire(ctx, command.Check); !errors.Is(err, command.ErrCapacity) {
		t.Fatal("stale worker returned new ticket")
	}
	if err = a.Return(ctx, tickets[1]); err != nil {
		t.Fatal(err)
	}
	if err = b.Return(ctx, replacement); err != nil {
		t.Fatal(err)
	}

	// Set a future boundary to remove dependence on the instant a minute changes.
	if _, err = a.DB.Exec("UPDATE analysis_provider_budget SET reserved=$1-1,window_start=now()+interval '1 minute' WHERE period='minute'", command.MinuteBudget); err != nil {
		t.Fatal(err)
	}
	if _, err = b.Acquire(ctx, command.Check); !errors.Is(err, command.ErrCapacity) {
		t.Fatal("minute limit")
	}
	var day int
	if err = b.DB.Get(&day, "SELECT reserved FROM analysis_provider_budget WHERE period='day'"); err != nil || day != 7 {
		t.Fatalf("partial budget change %d: %v", day, err)
	}
	if _, err = b.Acquire(ctx, command.Recalculate); err != nil {
		t.Fatal("last unit", err)
	}
	if _, err = a.DB.Exec("UPDATE analysis_provider_budget SET reserved=$1,window_start=now()+interval '1 minute' WHERE period='day'", command.DayBudget); err != nil {
		t.Fatal(err)
	}
	if _, err = a.DB.Exec("UPDATE analysis_provider_budget SET window_start=now()-interval '2 minutes' WHERE period='minute'"); err != nil {
		t.Fatal(err)
	}
	if _, err = b.Acquire(ctx, command.Check); !errors.Is(err, command.ErrCapacity) {
		t.Fatal("day limit")
	}
	if _, err = a.DB.Exec("UPDATE analysis_provider_budget SET window_start=now()-interval '2 days' WHERE period='day'"); err != nil {
		t.Fatal(err)
	}
	if _, err = b.Acquire(ctx, command.Check); err != nil {
		t.Fatal("window reset", err)
	}
}
