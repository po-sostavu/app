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

func (o Opinion) CheckedFor(in Evaluation) (Opinion, error) {
	names := make([]string, len(in.Ingredients))
	for i, value := range in.Ingredients {
		names[i] = value.Name
	}
	if !o.Assessment.ValidFor(names, query.Absence) || o.Matches == nil || len(o.Matches) > 3 {
		return Opinion{}, ErrInvalidOutput
	}
	conflict := query.FindExclusion(names, in.Preferences)
	if conflict.Ingredient == "" {
		return o, nil
	}

	// A verified counterexample settles an otherwise inconclusive assessment.
	// Keep neither a conflicting explanation nor suggestions based on that uncertainty.
	if o.Assessment.Verdict == domain.Unclear {
		return Opinion{Assessment: domain.Assessment{
			Verdict:     domain.Unsuitable,
			Reasons:     []domain.Argument{{Reason: conflict.Reason, Basis: domain.Listed, Fact: conflict.Ingredient}},
			Limitations: []string{},
		}, Matches: []query.Match{}}, nil
	}
	if o.Assessment.Verdict == domain.Unsuitable {
		for _, r := range o.Assessment.Reasons {
			if r.Basis == domain.Listed && query.Conflict([]string{r.Fact}, in.Preferences) != "" {
				return o, nil
			}
		}
	}
	return Opinion{}, ErrInvalidOutput
}
