package domain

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

type eligible struct {
	Card
	placement
}

type Selection struct {
	original []string
	allowed  map[int]eligible
}

// An explicit list may name both SLS and SLES without excluding every sulfate.
const without = `без\s+(?:(?:sls|sles|сульфатов|отдушек|отдушки)(?:\s*[,/+]\s*|\s+и\s+))*`

var (
	noFragrance = regexp.MustCompile(`(?i)(?:^|[^\pL])(?:` + without + `(?:отдуш(?:ек|ки)|ароматизатор(?:ов|а)|парфюмерной\s+композиции|parfum|fragrance)|fragrance[ -]free)(?:$|[^\pL])`)
	noSLES      = regexp.MustCompile(`(?i)(?:^|[^\pL])` + without + `(?:sles|sodium laureth sul(?:f|ph)ate|лауретсульфата натрия)(?:$|[^\pL])`)
	noSLS       = regexp.MustCompile(`(?i)(?:^|[^\pL])` + without + `(?:sls|sodium lauryl sul(?:f|ph)ate|лаурилсульфата натрия)(?:$|[^\pL])`)
	// A mention inside a negated preference does not establish a restriction.
	negatedExclusion = regexp.MustCompile(`(?i)(?:^|[^\pL])не\s+(?:избегаю\s+сульфатов|` +
		`(?:нуж\pL*|хочу|ищу|обязательно)\s+(?:шампунь\s+)?(?:бессульфатн\pL*|без\s+сульфатов|исключить\s+сульфаты))`)
	noSulfates = regexp.MustCompile(`(?i)(?:^|[^\pL])(?:` +
		without + `(?:сульфатов|сульфатных\s+(?:пав|моющих\s+(?:компонентов|веществ)))|` +
		`бессульфатн\pL*|sul(?:f|ph)ate[ -]free|` +
		`(?:избегаю|исключить|исключаю|не\s+хочу|не\s+должно\s+быть|не\s+должен\s+содержать)\s+сульфат(?:ы|ов))(?:$|[^\pL])`)
)

func sulfateDetergent(key string) bool {
	switch key {
	case "sls", "sles", "sodiumcocosulfate", "sodiumcoco-sulfate", "sodiumcocethsulfate",
		"ammoniumlaurylsulfate", "ammoniumlaurethsulfate":
		return true
	}
	return false
}

// Exclusion ties one stated preference to the spelling on this label.
type Exclusion struct {
	Ingredient string
	Reason     string
}

// FindExclusion only establishes a counterexample, never a promise of tolerability.
func FindExclusion(names []string, preferences string) Exclusion {
	preferences = negatedExclusion.ReplaceAllString(preferences, " ")
	group := noSulfates.MatchString(preferences)
	fragrance := noFragrance.MatchString(preferences)
	sles, sls := noSLES.MatchString(preferences), noSLS.MatchString(preferences)
	for _, name := range names {
		k := labelKey(name)
		switch {
		case fragrance && k == "fragrance":
			return Exclusion{name, "Вы ищете шампунь без отдушки, а в составе указана парфюмерная композиция."}
		case sles && k == "sles":
			return Exclusion{name, "Вы хотите исключить SLES. Он входит в моющую основу этого шампуня."}
		case sls && k == "sls":
			return Exclusion{name, "Вы хотите исключить SLS. Он входит в моющую основу этого шампуня."}
		case group && sulfateDetergent(k):
			return Exclusion{name, "Вы ищете шампунь без сульфатов. Один из моющих компонентов в составе — сульфат."}
		}
	}
	return Exclusion{}
}

func Conflict(names []string, preferences string) string {
	return FindExclusion(names, preferences).Ingredient
}

// Absence only concerns these explicit label entries and their known variants.
func Absence(names []string, fact string) bool {
	switch fact {
	case "Parfum", "Sodium Lauryl Sulfate", "Sodium Laureth Sulfate":
		return !contains(names, labelKey(fact))
	default:
		return false
	}
}

func listed(c Card) bool {
	return (c.Stock == InStock || c.Stock == Unknown) && len(c.Components) > 0 && c.URL != ""
}

// Select limits the set the evaluator may refer to.
func Select(cards []Card, original []string, preferences string, budget Budget) Selection {
	set := Selection{original: slices.Clone(original), allowed: make(map[int]eligible)}
	if len(original) == 0 {
		return set
	}
	bands := priceCategories(cards)
	for _, card := range cards {
		if !listed(card) {
			continue
		}
		place, ok := budget.place(card, bands[card.ID])
		if !ok {
			continue
		}
		if slices.EqualFunc(original, card.Components, func(a, b string) bool { return labelKey(a) == labelKey(b) }) {
			continue
		}
		if Conflict(card.Components, preferences) != "" {
			continue
		}
		set.allowed[card.ID] = eligible{card, place}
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
	raw = strings.ReplaceAll(raw, "sulphate", "sulfate")
	switch raw {
	case "water", "aqua", "вода", "aquawater", "wateraqua", "aqua/water", "water/aqua":
		return "water"
	case "parfum", "fragrance", "parfumfragrance", "perfume", "парфюмернаяотдушка", "fragranceparfum", "parfum/fragrance", "fragrance/parfum", "отдушка", "парфюмернаякомпозиция":
		return "fragrance"
	case "sodiumlaurethsulfate", "лауретсульфатнатрия", "лауретсульфатнатрияsles", "sodiumlaurethsulfatesles", "slessodiumlaurethsulfate":
		return "sles"
	case "sodiumlaurylsulfate", "лаурилсульфатнатрия", "лаурилсульфатнатрияsls", "sodiumlaurylsulfatesls", "slssodiumlaurylsulfate":
		return "sls"
	default:
		return raw
	}
}
