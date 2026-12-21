package command

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	"github.com/po-sostavu/app/apps/api/internal/catalog/application/query"
)

type onlyRead struct {
	CommonStore
	common *domain.Common
}

func (s onlyRead) ReadCommon(context.Context, [32]byte) (*domain.Common, bool, error) {
	return s.common, false, nil
}

type offerings struct{ fail bool }

func (o offerings) Cards(context.Context, time.Time) ([]query.Card, error) {
	if o.fail {
		return nil, errors.New("store not available")
	}
	price := 699
	return []query.Card{{ID: 7, URL: "https://shop.example/item", Components: []string{"Aqua", "Coco-Glucoside", "Glycerin"}, PriceRUB: &price, Stock: query.InStock}}, nil
}

type evalFunc func(Evaluation) (Opinion, error)

func (f evalFunc) Evaluate(_ context.Context, in Evaluation) (Opinion, error) { return f(in) }

func sampleReport() domain.Common {
	return domain.Common{Summary: "В основе есть увлажняющий компонент.",
		Reasons:     []domain.Evidence{{Reason: "В составе есть компонент для удержания влаги.", Fact: "Glycerin"}},
		Ingredients: []domain.Ingredient{{Name: "Aqua", Role: "Растворитель."}, {Name: "Glycerin", Role: "Удерживает влагу."}, {Name: "Parfum", Role: "Придаёт запах."}},
		Cautions:    []domain.Evidence{}, Limitations: []string{"Концентрации не указаны."}}
}

func TestPersonalReassessesWithoutAnotherExplanation(t *testing.T) {
	c := sampleReport()
	names := c.Names()
	evalCount := 0
	p := Personal{Shared: Shared{Store: onlyRead{common: &c}}, Catalog: query.Catalog{Source: offerings{}}}
	p.Model = evalFunc(func(in Evaluation) (Opinion, error) {
		evalCount++
		a := domain.Assessment{Limitations: []string{}, Reasons: []domain.Argument{}}
		o := Opinion{Matches: []query.Match{}}
		if !slices.Equal(in.Ingredients, c.Ingredients) {
			t.Fatal("different composition")
		}
		switch in.Preferences {
		case "Без отдушек":
			if len(in.Candidates) != 1 {
				t.Fatal("alternative missing")
			}
			a.Verdict = domain.Unsuitable
			a.Reasons = []domain.Argument{{Reason: "Вы исключили отдушки, но на этикетке указана парфюмерная композиция.", Basis: domain.Listed, Fact: "Parfum"}}
			o.Matches = append(o.Matches, query.Match{CardID: 7, Fit: query.Strong, Reason: "В списке этого варианта нет обозначения отдушки.", Difference: query.Without, Ingredient: "Parfum"})
		case "Ищу глицерин":
			if len(in.Candidates) != 0 {
				t.Fatal("ignored budget")
			}
			a.Verdict = domain.Suitable
			a.Reasons = []domain.Argument{{Reason: "В составе есть нужный вам увлажняющий компонент.", Basis: domain.Listed, Fact: "Glycerin"}}
		case "Какой у шампуня pH?":
			a.Verdict = domain.Unclear
			a.Limitations = []string{"По списку ингредиентов нельзя определить pH."}
		default:
			t.Fatal("unexpected preference")
		}
		o.Assessment = a
		return o, nil
	})
	first, err := p.Assess(t.Context(), domain.Profile{Preferences: "Без отдушек", Budget: 1000}, c)
	if err != nil || first.Assessment.Verdict.Conclusion() != "Этот шампунь вам не подходит." || len(first.Alternatives) != 1 || first.Incomplete {
		t.Fatal("negative", err)
	}
	next, err := p.Reassess(t.Context(), domain.Profile{Preferences: "Ищу глицерин", Budget: 500}, names)
	if err != nil || next.Assessment.Verdict.Conclusion() != "По составу этот шампунь вам подходит." || len(next.Alternatives) > 0 || next.Incomplete {
		t.Fatal("positive", err)
	}
	p.Catalog = query.Catalog{Source: offerings{fail: true}}
	last, err := p.Reassess(t.Context(), domain.Profile{Preferences: "Какой у шампуня pH?"}, names)
	if err != nil || last.Assessment.Verdict.Conclusion() != "Недостаточно данных, чтобы понять, подходит ли вам шампунь." || !last.Incomplete {
		t.Fatal("unclear", err)
	}
	p.Shared.Store = onlyRead{}
	if _, err = p.Reassess(t.Context(), domain.Profile{Preferences: "Без отдушек"}, names); !errors.Is(err, ErrCommonMissing) || evalCount != 3 {
		t.Error("redid work after cache eviction")
	}
}

func TestNoVerbatimProfileOrUnverifiedRecommendation(t *testing.T) {
	profile := domain.Profile{Preferences: "Пожалуйста, подберите мне шампунь с глицерином для моих волос."}
	c := sampleReport()
	p := Personal{Catalog: query.Catalog{Source: offerings{}}}
	for _, copied := range []bool{false, true} {
		p.Model = evalFunc(func(in Evaluation) (Opinion, error) {
			reason := "Указан компонент, который удерживает влагу."
			if copied {
				reason = in.Preferences
			}
			a := domain.Assessment{Verdict: domain.Suitable, Reasons: []domain.Argument{{Reason: reason, Basis: domain.Listed, Fact: "Glycerin"}}, Limitations: []string{}}
			return Opinion{Assessment: a, Matches: []query.Match{{CardID: 123, Fit: query.Strong, Reason: "В списке есть подходящий компонент.", Ingredient: "Other", Difference: query.With}}}, nil
		})
		result, err := p.Assess(t.Context(), profile, c)
		if copied && !errors.Is(err, ErrInvalidOutput) {
			t.Fatal("profile echoed")
		}
		if !copied && (err != nil || !result.Incomplete || len(result.Alternatives) != 0) {
			t.Fatal("unexpected suggestion")
		}
	}
}

func TestExplicitExclusionResolvesUncertainAnswer(t *testing.T) {
	t.Parallel()
	c := sampleReport()
	c.Ingredients[1] = domain.Ingredient{Name: "Sodium Laureth Sulfate", Role: "Моющий компонент."}
	c.Reasons[0] = domain.Evidence{Reason: "Моющий компонент помогает удалить загрязнения.", Fact: c.Ingredients[1].Name}
	p := Personal{Catalog: query.Catalog{Source: offerings{}}}
	p.Model = evalFunc(func(in Evaluation) (Opinion, error) {
		return Opinion{Assessment: domain.Assessment{Verdict: domain.Unclear, Reasons: []domain.Argument{}, Limitations: []string{"Список исходных ингредиентов не содержит названий на этикетке."}}, Matches: []query.Match{}}, nil
	})
	answer, err := p.Assess(t.Context(), domain.Profile{Preferences: "Ищу шампунь без сульфатных моющих компонентов"}, c)
	if err != nil {
		t.Fatal(err)
	}
	a := answer.Assessment
	if a.Verdict != domain.Unsuitable || len(a.Reasons) != 1 || len(a.Limitations) != 0 || a.Reasons[0].Basis != domain.Listed || a.Reasons[0].Fact != c.Ingredients[1].Name || !strings.Contains(a.Reasons[0].Reason, "сульфат") {
		t.Fatal("missing verified sulfate or conflicting statement")
	}
}
