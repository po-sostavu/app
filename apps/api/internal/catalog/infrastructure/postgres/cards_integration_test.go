//go:build integration

package postgres

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/catalog/application/query"
	"github.com/po-sostavu/app/apps/api/internal/platform/config"
	"github.com/po-sostavu/app/apps/api/internal/platform/postgres"
)

func TestCatalogPostgres(t *testing.T) {
	if os.Getenv("POSOSTAVU_TEST_DB") != "1" {
		t.Fatal("set POSOSTAVU_TEST_DB=1 for an isolated, migrated database")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cfg, err := config.LoadDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	db, err := postgres.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	catalog := Catalog{DB: db}
	date := time.Date(2026, 12, 27, 20, 59, 0, 0, time.UTC)
	cards, err := catalog.Cards(ctx, date)
	if err != nil || len(cards) != 10 {
		t.Fatalf("got %d products, error %v", len(cards), err)
	}
	for i, c := range cards {
		if c.ID != i+1 || len(c.Components) == 0 || c.URL == "" || c.Title == "" || c.VolumeML == 0 {
			t.Errorf("incomplete card %d", i+1)
		}
	}
	if !cards[0].Indexed || cards[2].Indexed || len(cards[0].Components) != 22 || cards[0].PriceRUB != nil || cards[0].Components[0] != "Aqua" || cards[0].Components[21] != "Linalool" ||
		cards[5].Stock != query.Unavailable || cards[3].PriceVerified || !cards[2].PriceVerified || cards[2].Stock != query.InStock {
		t.Fatal("catalog order or evidence")
	}
	original := []string{"Aqua", "Sodium Laureth Sulfate", "Parfum"}
	search := query.Catalog{Source: catalog}
	noPerfume, err := search.Select(ctx, date, query.Criteria{Original: original, Preferences: "Мне нужен шампунь без отдушек"})
	if err != nil || noPerfume.Missing || len(noPerfume.Candidates()) != 0 {
		t.Fatal("all demo products declare perfume")
	}
	if query.Conflict(cards[6].Components, "без сульфатов") != "Sodium Coceth Sulfate" || query.Conflict(cards[6].Components, "без SLS и SLES") != "" {
		t.Fatal("coceth sulfate in the seventh card")
	}
	selection, err := search.Select(ctx, date, query.Criteria{Original: original, Preferences: "Без SLES", Budget: query.Budget{Ceiling: 1000}})
	if err != nil || selection.Missing {
		t.Fatalf("no selection: %v", err)
	}
	candidates := selection.Candidates()
	if len(candidates) != 2 || candidates[0].ID != 4 || candidates[1].ID != 9 {
		t.Fatal("budget and missing price")
	}
	items, incomplete := selection.Rank([]query.Match{{CardID: 4, Fit: query.Strong, Difference: query.Without, Ingredient: "SLES", Reason: "В составе нет указанного вами сульфата."}})
	if incomplete || len(items) != 1 || items[0].Card.PriceVerified || items[0].Card.Stock != query.Unknown {
		t.Fatal("evidence changed")
	}
	cards, err = catalog.Cards(ctx, date.Add(time.Minute))
	if err != nil || len(cards) != 10 || cards[2].Stock != query.Unknown || cards[2].PriceVerified {
		t.Fatal("old observation after midnight")
	}
	cancel()
	if items, err := catalog.Cards(ctx, date); !errors.Is(err, context.Canceled) || len(items) != 0 {
		t.Fatal("partial catalog on abort")
	}
}
