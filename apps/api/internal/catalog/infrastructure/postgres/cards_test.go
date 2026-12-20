package postgres

import (
	"testing"

	"github.com/po-sostavu/app/apps/api/internal/catalog/application/query"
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
