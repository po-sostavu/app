package command

import (
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	"github.com/po-sostavu/app/apps/api/internal/catalog/application/query"
	"testing"
)

func TestExplicitPreferenceNeedsMatchingEvidence(t *testing.T) {
	in := Evaluation{Preferences: "Хочу без отдушки", Ingredients: []domain.Ingredient{{Name: "Aqua"}, {Name: "Glycerin"}, {Name: "Parfum"}}}
	opinion := Opinion{Assessment: domain.Assessment{
		Verdict:     domain.Suitable,
		Reasons:     []domain.Argument{{Reason: "Глицерин помогает удерживать влагу.", Basis: domain.Listed, Fact: "Glycerin"}},
		Limitations: []string{},
	}, Matches: []query.Match{}}
	if _, err := opinion.CheckedFor(in); err != ErrInvalidOutput {
		t.Fatal("missed explicit exclusion")
	}
	opinion.Assessment.Verdict = domain.Unsuitable
	if _, err := opinion.CheckedFor(in); err != ErrInvalidOutput {
		t.Fatal("missing link to exclusion")
	}
	opinion.Assessment.Reasons[0] = domain.Argument{Reason: "Вы ищете шампунь без отдушек, а в составе есть парфюмерная композиция.", Basis: domain.Listed, Fact: "Parfum"}
	if _, err := opinion.CheckedFor(in); err != nil {
		t.Fatal("rejected supported verdict")
	}
}
