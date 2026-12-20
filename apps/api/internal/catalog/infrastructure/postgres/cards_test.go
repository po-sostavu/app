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

func TestAvailability(t *testing.T) {
	for _, test := range []struct {
		source        string
		age           int
		before, after query.Stock
		verified      bool
	}{
		{"direct", 7, query.InStock, query.InStock, true},
		{"direct", 8, query.InStock, query.Unknown, false},
		{"direct", -1, query.InStock, query.Unknown, false},
		{"indexed", 0, query.InStock, query.Unknown, false},
		{"indexed", 20, query.Unavailable, query.Unavailable, false},
	} {
		price := 350
		c := query.Card{Stock: test.before, PriceRUB: &price}
		applyFreshness(&c, test.source, test.age)
		if c.Stock != test.after || c.PriceVerified != test.verified || *c.PriceRUB != price {
			t.Errorf("wrong offer for %v", test)
		}
	}
	var c query.Card
	applyFreshness(&c, "direct", 0)
	if c.PriceVerified || c.PriceRUB != nil {
		t.Fatal("missing price")
	}
}

func TestShopLinks(t *testing.T) {
	for _, input := range [][2]string{{"www.letu.ru.other.test", "/product/x"}, {"aravia.ru", "//other.test"}, {"aravia.ru", "/catalog/../other"}, {"aravia.ru", "/catalog/a?url=other"}} {
		if shopURL(input[0], input[1]) != "" {
			t.Error("unexpected link")
		}
	}
}

func TestCatalogPostgres(t *testing.T) {
	if os.Getenv("POSOSTAVU_TEST_DB") != "1" {
		t.Skip("requires migrated test database")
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
	cards, err = catalog.Cards(ctx, date.Add(time.Minute))
	if err != nil || len(cards) != 10 || cards[2].Stock != query.Unknown || cards[2].PriceVerified {
		t.Fatal("old observation after midnight")
	}
	cancel()
	if items, err := catalog.Cards(ctx, date); !errors.Is(err, context.Canceled) || len(items) != 0 {
		t.Fatal("partial catalog on abort")
	}
}
