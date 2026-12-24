package command

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	"github.com/po-sostavu/app/apps/api/internal/catalog/application/query"
)

type Catalog interface {
	Select(context.Context, time.Time, query.Criteria) (query.Selection, error)
}

type Personal struct {
	Shared  Shared
	Catalog Catalog
	Model   Evaluator
}

type Comparison struct {
	Common       domain.Common
	Assessment   domain.Assessment
	Alternatives []query.Alternative
	Incomplete   bool
}

// A visible exclusion is decisive. A missing name on a cropped label is not.
// Reuse ingredient roles without making claims about the whole formula.
func assessFragment(profile domain.Profile, common domain.Common) Comparison {
	const limitation = "На фото видна только часть состава. Мы разобрали то, что удалось прочитать. За пределами кадра могут быть другие ингредиенты."
	a := domain.Assessment{Verdict: domain.Unclear, Reasons: []domain.Argument{}, Limitations: []string{limitation}}
	if conflict := query.FindExclusion(common.Names(), profile.Preferences); conflict.Ingredient != "" {
		a.Verdict = domain.Unsuitable
		a.Reasons = []domain.Argument{{Basis: domain.Listed, Fact: conflict.Ingredient, Reason: conflict.Reason}}
	}
	common.Summary = "Назначение ингредиентов, которые видны на фото."
	common.Limitations = []string{limitation}
	common.Reasons = []domain.Evidence{{Fact: common.Ingredients[0].Name, Reason: common.Ingredients[0].Role}}
	return Comparison{Common: common, Assessment: a}
}

// Reassess is only called with names from the guest's own verified receipt.
func (p Personal) Reassess(ctx context.Context, profile domain.Profile, names []string) (Comparison, error) {
	common, err := p.Shared.Existing(ctx, names)
	if err != nil {
		return Comparison{}, err
	}
	return p.Assess(ctx, profile, common)
}

func (p Personal) Assess(ctx context.Context, profile domain.Profile, common domain.Common) (Comparison, error) {
	profile, err := profile.Validated()
	if err != nil {
		return Comparison{}, err
	}
	names := common.Names()
	if !common.ValidFor(names) {
		return Comparison{}, ErrInvalidOutput
	}
	lookup, cancel := context.WithTimeout(ctx, 2*time.Second)
	selection, catalogErr := p.Catalog.Select(lookup, time.Now(), query.Criteria{
		Original: names, Preferences: profile.Preferences,
		Budget: query.Budget{Ceiling: profile.Budget, Categories: profile.Categories},
	})
	cancel()
	if err := ctx.Err(); err != nil {
		return Comparison{}, err
	}
	if catalogErr != nil {
		selection = query.Selection{Missing: true}
	}
	in := Evaluation{Preferences: profile.Preferences, Ingredients: slices.Clone(common.Ingredients), Candidates: selection.Candidates()}
	opinion, err := p.Model.Evaluate(ctx, in)
	if err != nil {
		return Comparison{}, err
	}
	opinion, err = opinion.CheckedFor(in)
	if err != nil {
		return Comparison{}, err
	}

	// Do not retain a verbatim copy of free-form personal input in a receipt.
	copied := func(s string) bool {
		return utf8.RuneCountInString(profile.Preferences) >= 40 && strings.Contains(strings.ToLower(s), strings.ToLower(profile.Preferences))
	}
	for _, reason := range opinion.Assessment.Reasons {
		if copied(reason.Reason) {
			return Comparison{}, ErrInvalidOutput
		}
	}
	if slices.ContainsFunc(opinion.Assessment.Limitations, copied) {
		return Comparison{}, ErrInvalidOutput
	}

	matches := make([]query.Match, 0, len(opinion.Matches))
	for _, m := range opinion.Matches {
		if domain.PersonalText(m.Reason) && !copied(m.Reason) {
			matches = append(matches, m)
		}
	}
	alternatives, incomplete := selection.Rank(matches)
	return Comparison{
		Common: common, Assessment: opinion.Assessment, Alternatives: alternatives,
		Incomplete: incomplete || len(matches) != len(opinion.Matches) || selection.Missing,
	}, nil
}
