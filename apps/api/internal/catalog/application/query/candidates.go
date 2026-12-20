package query

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Only the composition and a local identifier are needed for assessment.
type Candidate struct {
	ID         int
	Components []string
}

type Selection struct {
	original []string
	allowed  map[int]Card
}

var noFragrance = regexp.MustCompile(`(?i)(^|[^\pL])(?:без\s+(?:отдуш(?:ек|ки)|ароматизатор(?:ов|а)|парфюмерной\s+композиции|parfum|fragrance)|fragrance[ -]free)(?:$|[^\pL])`)

// Select limits the set the evaluator may refer to. Zero means no price ceiling.
func Select(cards []Card, original []string, preferences string, budget int) Selection {
	set := Selection{original: slices.Clone(original), allowed: make(map[int]Card)}
	if len(original) == 0 {
		return set
	}
	exclude := noFragrance.MatchString(preferences)
	for _, card := range cards {
		if card.Stock != InStock && card.Stock != Unknown || len(card.Components) == 0 || card.URL == "" {
			continue
		}
		if budget != 0 && (card.PriceRUB == nil || *card.PriceRUB > budget) {
			continue
		}
		if slices.EqualFunc(original, card.Components, func(a, b string) bool { return labelKey(a) == labelKey(b) }) {
			continue
		}
		if exclude && contains(card.Components, "fragrance") {
			continue
		}
		set.allowed[card.ID] = card
	}
	return set
}

func (s Selection) Candidates() []Candidate {
	result := make([]Candidate, 0, len(s.allowed))
	for _, c := range s.allowed {
		result = append(result, Candidate{ID: c.ID, Components: slices.Clone(c.Components)})
	}
	slices.SortFunc(result, func(a, b Candidate) int { return a.ID - b.ID })
	return result
}

func contains(labels []string, key string) bool {
	for _, l := range labels {
		if labelKey(l) == key {
			return true
		}
	}
	return false
}

// These spelling variants are used only for comparing label entries.
func labelKey(raw string) string {
	raw = strings.ToLower(raw)
	raw = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '(' || r == ')' || r == '.' {
			return -1
		}
		return r
	}, raw)
	switch raw {
	case "water", "aqua", "вода", "aquawater", "wateraqua", "aqua/water", "water/aqua":
		return "water"
	case "parfum", "fragrance", "parfumfragrance", "perfume", "парфюмернаяотдушка", "fragranceparfum", "parfum/fragrance", "fragrance/parfum", "отдушка", "парфюмернаякомпозиция":
		return "fragrance"
	case "sodiumlaurethsulfate", "sodiumlaurethsulphate", "лауретсульфатнатрия", "лауретсульфатнатрияsles":
		return "sles"
	case "sodiumlaurylsulfate", "sodiumlaurylsulphate", "лаурилсульфатнатрия":
		return "sls"
	default:
		return raw
	}
}
