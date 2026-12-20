package domain

import "testing"

func TestAvailability(t *testing.T) {
	for _, test := range []struct {
		source        string
		age           int
		before, after Stock
		verified      bool
	}{
		{"direct", 7, InStock, InStock, true},
		{"direct", 8, InStock, Unknown, false},
		{"direct", -1, InStock, Unknown, false},
		{"indexed", 0, InStock, Unknown, false},
		{"indexed", 20, Unavailable, Unavailable, false},
	} {
		price := 350
		c := Card{Stock: test.before, PriceRUB: &price}
		c = c.WithEvidence(test.source, test.age)
		if c.Stock != test.after || c.PriceVerified != test.verified || *c.PriceRUB != price {
			t.Errorf("wrong offer for %v", test)
		}
	}
	var c Card
	c = c.WithEvidence("direct", 0)
	if c.PriceVerified || c.PriceRUB != nil {
		t.Fatal("missing price")
	}
}
