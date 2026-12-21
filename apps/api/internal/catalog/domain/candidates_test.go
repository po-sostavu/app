package domain

import (
	"slices"
	"testing"
)

func sample(id, price int, stock Stock, names ...string) Card {
	c := Card{ID: id, Stock: stock, Components: names, URL: "https://shop.example/item"}
	if price > 0 {
		c.PriceRUB = &price
	}
	return c
}

func TestCandidates(t *testing.T) {
	original := []string{"Aqua (Water)", "SLES", "Parfum"}
	catalog := []Card{
		sample(1, 500, InStock, "Aqua", "Glycerin"),
		sample(2, 501, InStock, "Aqua", "Glycerin", "Fragrance"),
		sample(3, 0, Unknown, "Aqua", "Salicylic Acid"),
		sample(4, 100, Unavailable, "Aqua", "Betaine"),
		sample(5, 150, InStock, "Вода", "Sodium Laureth Sulphate", "PARFUM (FRAGRANCE)"),
		sample(6, 250, Unknown, "Aqua", "Parfum", "Sodium Laureth Sulfate"),
		sample(7, 100, InStock),
	}
	for _, test := range []struct {
		budget int
		text   string
		want   []int
	}{
		{500, "с глицерином", []int{1, 6}},
		{500, "Шампунь БЕЗ ОТДУШЕК.", []int{1}},
		{0, "без отдушки", []int{1, 3}},
		{0, "fragrance-free", []int{1, 3}},
		{0, "с глицерином", []int{1, 2, 3, 6}},
	} {
		c := Select(catalog, original, test.text, Budget{Ceiling: test.budget}).Candidates()
		ids := make([]int, len(c))
		for i, item := range c {
			ids[i] = item.ID
		}
		if !slices.Equal(ids, test.want) {
			t.Errorf("%v: %v", test, ids)
		}
	}
}
