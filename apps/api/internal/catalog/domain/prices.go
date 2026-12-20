package domain

import (
	"cmp"
	"slices"
)

// Categories run from the lowest to highest relative cost. Ceiling is used
// only by older clients that supplied a hard limit for the whole bottle.
type Budget struct {
	Ceiling    int
	Categories [4]bool
}

type placement struct {
	category int // 1..4, or 0 when a unit price cannot be established
	adjacent bool
}

func (b Budget) place(c Card, category int) (placement, bool) {
	p := placement{category: category}
	if b.Ceiling > 0 {
		return p, c.PriceRUB != nil && *c.PriceRUB <= b.Ceiling
	}
	if !slices.Contains(b.Categories[:], true) || !slices.Contains(b.Categories[:], false) {
		return p, true
	}
	if category == 0 {
		return p, false
	}
	if b.Categories[category-1] {
		return p, true
	}
	p.adjacent = category > 1 && b.Categories[category-2] || category < len(b.Categories) && b.Categories[category]
	return p, p.adjacent
}

// Compare integer ratios without rounding. Catalogue prices and volumes are
// positive PostgreSQL integers, so their cross-products fit in int64.
func unitPrice(a, b Card) int {
	return cmp.Compare(int64(*a.PriceRUB)*int64(b.VolumeML), int64(*b.PriceRUB)*int64(a.VolumeML))
}

// Determine bands before excluding products for a particular profile. A
// preference or an identical ingredient list must not move the other cards.
func priceCategories(cards []Card) map[int]int {
	priced := make([]Card, 0, len(cards))
	for _, c := range cards {
		if listed(c) && c.PriceRUB != nil && *c.PriceRUB > 0 && c.VolumeML > 0 {
			priced = append(priced, c)
		}
	}
	slices.SortFunc(priced, unitPrice)
	result := make(map[int]int, len(priced))
	levels := 0
	for i, c := range priced {
		if i == 0 || unitPrice(c, priced[i-1]) != 0 {
			levels++
		}
		result[c.ID] = levels - 1
	}
	for id, index := range result {
		result[id] = 1 + index*4/levels
	}
	return result
}
