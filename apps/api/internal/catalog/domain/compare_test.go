package domain

import (
	"strings"
	"testing"
)

func TestRankByFitAndEvidence(t *testing.T) {
	original := []string{"Aqua", "Sodium Laureth Sulfate", "Parfum"}
	cards := []Card{
		sample(1, 500, Unknown, "Aqua", "Betaine"),
		sample(2, 700, InStock, "Aqua", "Glycerin"),
		sample(3, 200, InStock, "Aqua", "Glycerin"),
		sample(4, 100, InStock, "Aqua", "Betaine"),
	}
	set := Select(cards, original, "хочу глицерин и без SLES", Budget{Ceiling: 1000})
	matches := []Match{
		{1, Strong, "Не указан нежелательный сульфат.", Without, "sles"},
		{4, Partial, "Частично соответствует запросу.", Without, "Sodium Laureth Sulfate"},
		{2, Strong, "Содержит нужный вам глицерин.", With, "glycerin"},
		{3, Strong, "Содержит нужный вам глицерин.", With, "Glycerin"},
	}
	items, partial := set.Rank(matches)
	if partial || len(items) != 3 || items[0].Card.ID != 3 || items[1].Card.ID != 2 || items[2].Card.ID != 1 {
		t.Fatalf("bad ranking %v", items)
	}
	if items[0].Reason != matches[3].Reason || !strings.Contains(items[0].Fact, "Glycerin") || !strings.Contains(items[2].Fact, "Sodium Laureth Sulfate") {
		t.Fatal("evidence lost")
	}
	if items[0].Card.PriceVerified || items[2].Card.Stock != Unknown {
		t.Fatal("source lost")
	}
}

func TestRejectFalseComparisons(t *testing.T) {
	set := Select([]Card{sample(1, 100, Unknown, "Water", "Fragrance", "Keratin")}, []string{"Aqua", "Parfum", "Sodium Lauryl Sulfate"}, "хочу кератин", Budget{Ceiling: 500})
	ok := Match{1, Strong, "Есть нужный вам кератин.", With, "Keratin"}
	for _, m := range []Match{
		{77, Strong, ok.Reason, With, "Keratin"},
		{1, Strong, ok.Reason, With, "Glycerin"},
		{1, Strong, ok.Reason, Without, "Parfum"},
		{1, Strong, ok.Reason, Without, "Keratin"},
		{1, Strong, "Экологичный продукт.", With, "Keratin"},
		{1, Strong, "Купить на https://shop.example", With, "Keratin"},
		{1, "best", ok.Reason, With, "Keratin"},
	} {
		if items, excluded := set.Rank([]Match{m}); !excluded || len(items) != 0 {
			t.Errorf("unverified claim %v", m)
		}
	}
	items, excluded := set.Rank([]Match{ok, ok})
	if len(items) != 1 || !excluded {
		t.Error("duplicate recommendation")
	}
	if items, excluded := set.Rank(nil); len(items) != 0 || excluded {
		t.Error("empty is valid")
	}
}
