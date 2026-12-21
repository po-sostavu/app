package query

import (
	"context"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/catalog/domain"
)

// Only the data contracts used for matching are shared outside catalog.
type (
	Card        = domain.Card
	Exclusion   = domain.Exclusion
	Budget      = domain.Budget
	Match       = domain.Match
	Candidate   = domain.Candidate
	Alternative = domain.Alternative
	Stock       = domain.Stock
	Fit         = domain.Fit
	Difference  = domain.Difference
)

const (
	InStock     = domain.InStock
	Unavailable = domain.Unavailable
	Unknown     = domain.Unknown
	Strong      = domain.Strong
	With        = domain.With
	Without     = domain.Without
)

type Reader interface {
	Cards(context.Context, time.Time) ([]Card, error)
}

type Catalog struct{ Source Reader }

type Criteria struct {
	Original    []string
	Preferences string
	Budget      Budget
}

type Selection struct {
	domain.Selection
	// An empty catalogue is different from a search with no matching items.
	Missing bool
}

// Select and Rank must refer to the same observation, even if an offer
// changes while the evaluator is busy.
func (c Catalog) Select(ctx context.Context, at time.Time, criteria Criteria) (Selection, error) {
	cards, err := c.Source.Cards(ctx, at)
	if err != nil {
		return Selection{}, err
	}
	return Selection{
		Selection: domain.Select(cards, criteria.Original, criteria.Preferences, criteria.Budget),
		Missing:   len(cards) == 0,
	}, nil
}

func FindExclusion(ingredients []string, preferences string) Exclusion {
	return domain.FindExclusion(ingredients, preferences)
}

func Conflict(ingredients []string, preferences string) string {
	return domain.Conflict(ingredients, preferences)
}

func Absence(ingredients []string, fact string) bool {
	return domain.Absence(ingredients, fact)
}
