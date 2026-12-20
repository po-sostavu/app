package domain

import (
	"maps"
	"slices"
	"testing"
)

func TestPriceCategoriesUseEqualVolumesAndCatalogPrices(t *testing.T) {
	cards := []Card{
		sample(1, 1200, Unknown, "Aqua", "Glycerin"),
		sample(2, 700, InStock, "Aqua", "Betaine"),
		sample(3, 1800, Unknown, "Aqua", "Glycerin"),
		sample(4, 2400, InStock, "Aqua", "Glycerin"),
		sample(5, 600, InStock, "Aqua", "Glycerin"),
		sample(6, 0, Unknown, "Aqua", "Glycerin"),
		sample(7, 150, Unavailable, "Aqua", "Glycerin"),
	}
	for i := range cards {
		cards[i].VolumeML = 200
	}
	cards[0].VolumeML = 400
	for range 2 {
		if !maps.Equal(priceCategories(cards), map[int]int{1: 1, 5: 1, 2: 2, 3: 3, 4: 4}) {
			t.Fatal("wrong bands")
		}
		for i, c := range cards {
			if c.PriceRUB != nil {
				*cards[i].PriceRUB *= 2
			}
		}
		slices.Reverse(cards)
	}
}

func TestCategoriesPreferSelectedPriceAtEqualFit(t *testing.T) {
	cards := []Card{
		sample(1, 800, Unknown, "Aqua", "Glycerin"),
		sample(2, 1500, InStock, "Aqua", "Glycerin"),
		sample(3, 2000, Unknown, "Aqua", "Glycerin"),
		sample(4, 5000, InStock, "Aqua", "Glycerin"),
		sample(5, 0, Unknown, "Aqua", "Glycerin"),
	}
	for i := range cards {
		cards[i].VolumeML = 250
	}
	choose := func(groups [4]bool) Selection {
		return Select(cards, []string{"Water", "Parfum"}, "Нужен глицерин", Budget{Categories: groups})
	}
	affordable := choose([4]bool{true})
	if c := affordable.Candidates(); len(c) != 2 || c[0].ID != 1 || c[1].ID != 2 {
		t.Fatalf("distant or missing price: %v", c)
	}
	if len(choose([4]bool{}).Candidates()) != 5 || len(choose([4]bool{true, true, true, true}).Candidates()) != 5 {
		t.Fatal("unrestricted price")
	}
	var matches []Match
	for _, id := range []int{4, 3, 2, 1} {
		matches = append(matches, Match{id, Strong, "Есть нужный вам глицерин.", With, "Glycerin"})
	}
	set := choose([4]bool{true, false, true})
	items, partial := set.Rank(matches)
	if partial || len(items) != 3 || items[0].Card.ID != 1 || items[1].Card.ID != 3 || items[0].Adjacent || items[1].Adjacent || !items[2].Adjacent || items[2].Card.ID != 2 {
		t.Fatalf("category ordering or more than one exception: %v", items)
	}
	matches[2].Fit = Partial
	items, partial = affordable.Rank(matches[2:])
	if partial || len(items) != 1 || items[0].Category != 1 {
		t.Fatal("weak exception")
	}
	matches[2].Fit, matches[3].Fit = Strong, Partial
	items, partial = affordable.Rank(matches[2:])
	if partial || len(items) != 2 || !items[0].Adjacent || items[0].Category != 2 || items[0].Fact == "" {
		t.Fatal("evidence-based fit should come first")
	}
}
