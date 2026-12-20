//go:build integration

package postgres

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
)

func sampleCommon(t *testing.T, db Ledger) (Common, domain.Label, domain.Common) {
	t.Helper()
	cache := Common(db)
	label, err := domain.ReadLabel(fmt.Sprintf("Aqua, Glycerin, Parfum, CI %d", time.Now().UnixNano()))
	if err != nil {
		t.Fatal(err)
	}
	key := domain.CommonKey(label.Ingredients)
	t.Cleanup(func() {
		if _, err := cache.DB.Exec("DELETE FROM analysis_common_claim WHERE common_key=$1", key[:]); err != nil {
			t.Error(err)
		}
		if _, err := cache.DB.Exec("DELETE FROM analysis_common WHERE common_key=$1", key[:]); err != nil {
			t.Error(err)
		}
	})
	c := domain.Common{
		Summary:     "В составе увлажняющий компонент и отдушка.",
		Reasons:     []domain.Evidence{{Reason: "В составе есть компонент для удержания влаги.", Fact: "Glycerin"}},
		Cautions:    []domain.Evidence{},
		Limitations: []string{"Концентрации не указаны."},
	}
	roles := []string{"Растворяет компоненты.", "Удерживает влагу.", "Придаёт запах.", "Назначение неизвестно."}
	for i, n := range label.Ingredients {
		c.Ingredients = append(c.Ingredients, domain.Ingredient{Name: n, Role: roles[i]})
	}
	return cache, label, c
}

type explainFunc func(context.Context, []string) (domain.Common, error)

func (f explainFunc) Explain(ctx context.Context, names []string) (domain.Common, error) {
	return f(ctx, names)
}

func TestSingleExplanationAcrossTwoAPIs(t *testing.T) {
	a, b := testStore(t), testStore(t)
	cache, label, doc := sampleCommon(t, a)
	var calls atomic.Int32
	model := explainFunc(func(_ context.Context, names []string) (domain.Common, error) {
		calls.Add(1)
		if !slices.Equal(names, label.Ingredients) {
			return domain.Common{}, errors.New("changed input")
		}
		time.Sleep(90 * time.Millisecond)
		if a.DB.Stats().InUse+b.DB.Stats().InUse != 0 {
			return domain.Common{}, errors.New("held a connection during model call")
		}
		return doc, nil
	})
	services := [2]command.Shared{{Store: cache, Model: model}, {Store: Common(b), Model: model}}
	errs := simultaneous(func(i int) error {
		result, err := services[i].Resolve(t.Context(), label)
		if err != nil {
			return err
		}
		if !result.ValidFor(label.Ingredients) {
			return errors.New("bad result")
		}
		return nil
	})
	if errs[0] != nil || errs[1] != nil || calls.Load() != 1 {
		t.Fatalf("double call or failure: %d %v", calls.Load(), errs)
	}
	label.Text = "AQUA" + label.Text[4:]
	label.Ingredients[0] = "AQUA"
	for _, service := range services {
		result, err := service.Resolve(t.Context(), label)
		if err != nil || result.Ingredients[0].Name != "AQUA" || calls.Load() != 1 {
			t.Fatal("did not reuse", err)
		}
		if _, err = service.Existing(t.Context(), label.Ingredients); err != nil || calls.Load() != 1 {
			t.Fatal("existing", err)
		}
	}
}

func TestInterruptedOwnerLosesPublicationRights(t *testing.T) {
	db := testStore(t)
	cache, label, c := sampleCommon(t, db)
	key := domain.CommonKey(label.Ingredients)
	ctx := t.Context()
	token, err := cache.TryClaim(ctx, key)
	if err != nil || token == "" {
		t.Fatal(err)
	}
	if other, err := cache.TryClaim(ctx, key); err != nil || other != "" {
		t.Fatal("two owners")
	}
	timeout, cancel := context.WithTimeout(ctx, 80*time.Millisecond)
	defer cancel()
	service := command.Shared{Store: cache}
	if _, err = service.Resolve(timeout, label); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("wait: %v", err)
	}
	if _, err = db.DB.Exec("UPDATE analysis_common_claim SET started_at=now()-interval '1 minute' WHERE common_key=$1", key[:]); err != nil {
		t.Fatal(err)
	}
	if _, err = service.Resolve(ctx, label); !errors.Is(err, command.ErrInterrupted) {
		t.Fatalf("unknown result: %v", err)
	}
	if _, err = db.DB.Exec("UPDATE analysis_common_claim SET started_at=now()-interval '6 minutes' WHERE common_key=$1", key[:]); err != nil {
		t.Fatal(err)
	}
	next, err := cache.TryClaim(ctx, key)
	if err != nil || next == "" || next == token {
		t.Fatal("stale claim", err)
	}
	if !errors.Is(cache.Publish(ctx, key, token, c), command.ErrInterrupted) {
		t.Fatal("old owner wrote result")
	}
	if err = cache.Publish(ctx, key, next, c); err != nil {
		t.Fatal(err)
	}
}

func TestFailedPublicationAndUnknownModelOutcome(t *testing.T) {
	db := testStore(t)
	cache, label, c := sampleCommon(t, db)
	key := domain.CommonKey(label.Ingredients)
	ctx := t.Context()
	service := command.Shared{Store: cache, Model: explainFunc(func(context.Context, []string) (domain.Common, error) {
		_, err := db.DB.Exec("DELETE FROM analysis_common_claim WHERE common_key=$1", key[:])
		return c, err
	})}
	if result, err := service.Resolve(ctx, label); err == nil || result.Summary != "" {
		t.Fatal("unconfirmed write reported success")
	}
	for _, cause := range []error{command.ErrRefused, command.ErrInvalidOutput, command.ErrInterrupted} {
		service.Model = explainFunc(func(context.Context, []string) (domain.Common, error) { return domain.Common{}, cause })
		if _, err := service.Resolve(ctx, label); !errors.Is(err, cause) {
			t.Fatal(err)
		}
		if doc, pending, err := cache.ReadCommon(ctx, key); err != nil || doc != nil || pending != (cause == command.ErrInterrupted) {
			t.Error("wrong claim after failure", err)
		}
	}
}

func TestRejectMismatchedDocumentAndCleanUp(t *testing.T) {
	db := testStore(t)
	cache, label, c := sampleCommon(t, db)
	key := domain.CommonKey(label.Ingredients)
	c.Ingredients[0].Name = "Water"
	body, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = cache.DB.Exec(`INSERT INTO analysis_common(common_key,normalization_version,schema_version,rules_version,document,created_at)
 VALUES ($1,$2,$3,$4,$5,now()-interval '91 days')`, key[:], domain.NormalizationVersion, domain.SchemaVersion, domain.RulesVersion, body); err != nil {
		t.Fatal(err)
	}
	if _, _, err = cache.ReadCommon(t.Context(), key); !errors.Is(err, command.ErrInvalidCache) {
		t.Fatalf("read a different analysis: %v", err)
	}
	if err = cache.Sweep(t.Context()); err != nil {
		t.Fatal(err)
	}
	if doc, _, err := cache.ReadCommon(t.Context(), key); err != nil || doc != nil {
		t.Fatal("expired document", err)
	}
}
