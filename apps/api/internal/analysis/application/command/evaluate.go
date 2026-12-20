package command

import (
	"context"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	"github.com/po-sostavu/app/apps/api/internal/catalog/application/query"
)

type Evaluation struct {
	Preferences string
	Ingredients []domain.Ingredient
	Candidates  []query.Candidate
}

type Opinion struct {
	Assessment domain.Assessment
	Matches    []query.Match
}

type Evaluator interface {
	Evaluate(context.Context, Evaluation) (Opinion, error)
}

func (o Opinion) ValidFor(in Evaluation) bool {
	names := make([]string, len(in.Ingredients))
	for i, value := range in.Ingredients {
		names[i] = value.Name
	}
	if !o.Assessment.ValidFor(names, query.Absence) || o.Matches == nil || len(o.Matches) > 3 {
		return false
	}
	if query.Conflict(names, in.Preferences) == "" {
		return true
	}
	if o.Assessment.Verdict != domain.Unsuitable {
		return false
	}
	for _, r := range o.Assessment.Reasons {
		if r.Basis == domain.Listed && query.Conflict([]string{r.Fact}, in.Preferences) != "" {
			return true
		}
	}
	return false
}
