package domain

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Fit string

const (
	Strong  Fit = "strong"
	Partial Fit = "partial"
)

type Difference string

const (
	Without Difference = "without"
	With    Difference = "with"
)

// Match is untrusted. Neither product attributes nor a URL come from the evaluator.
type Match struct {
	CardID     int
	Fit        Fit
	Reason     string
	Difference Difference
	Ingredient string
}

type Alternative struct {
	Category int
	Adjacent bool
	Card     Card
	Fit      Fit
	Reason   string
	Fact     string
}

// Rank discards unsupported suggestions independently of the primary assessment.
func (s Selection) Rank(matches []Match) (items []Alternative, incomplete bool) {
	items = make([]Alternative, 0, 3)
	seen := map[int]bool{}
	for _, m := range matches {
		card, ok := s.allowed[m.CardID]
		reason := strings.TrimSpace(m.Reason)
		fact := evidence(s.original, card.Components, m)
		if !ok || seen[m.CardID] || m.Fit != Strong && m.Fit != Partial || fact == "" || !validReason(reason) {
			incomplete = true
			continue
		}
		seen[m.CardID] = true
		if card.adjacent && m.Fit != Strong {
			continue
		}
		items = append(items, Alternative{
			Category: card.category, Adjacent: card.adjacent,
			Card: card.Card, Fit: m.Fit, Reason: reason, Fact: fact,
		})
	}
	slices.SortFunc(items, compare)
	neighbor := false
	items = slices.DeleteFunc(items, func(item Alternative) bool {
		if !item.Adjacent {
			return false
		}
		if neighbor {
			return true
		}
		neighbor = true
		return false
	})
	return items[:min(len(items), 3)], incomplete
}

func evidence(original, candidate []string, m Match) string {
	key := labelKey(m.Ingredient)
	if key == "" || key == "water" {
		return ""
	}
	from, other := original, candidate
	if m.Difference == With {
		from, other = candidate, original
	} else if m.Difference != Without {
		return ""
	}
	if contains(other, key) {
		return ""
	}
	for _, name := range from {
		if labelKey(name) != key {
			continue
		}
		if m.Difference == Without {
			return fmt.Sprintf("На фото есть %s. В составе альтернативы этот компонент не указан.", name)
		}
		return fmt.Sprintf("В альтернативе указан %s. На этикетке с фото его нет в списке.", name)
	}
	return ""
}

func validReason(reason string) bool {
	if utf8.RuneCountInString(reason) < 8 || utf8.RuneCountInString(reason) > 220 || strings.IndexFunc(reason, unicode.IsControl) >= 0 {
		return false
	}
	lower := strings.ToLower(reason)
	for _, term := range []string{"http:", "https:", "www.", "₽", "рубл", "в наличии", "эколог", "этичн", "веган", "животн", "тестирова", "cruelty", "vegan", "сертифицир", "переработ", "биоразлаг", "экосерти", "безопасн", "гарант", "гипоаллерг"} {
		if strings.Contains(lower, term) {
			return false
		}
	}
	return !strings.ContainsAny(reason, "<>")
}

func priority(yes bool) int {
	if yes {
		return 0
	}
	return 1
}

func compare(a, b Alternative) int {
	return cmp.Or(
		cmp.Compare(priority(a.Fit == Strong), priority(b.Fit == Strong)),
		cmp.Compare(priority(!a.Adjacent), priority(!b.Adjacent)),
		cmp.Compare(priority(a.Card.Stock == InStock), priority(b.Card.Stock == InStock)),
		cmp.Compare(priority(a.Card.PriceVerified), priority(b.Card.PriceVerified)),
		cmp.Compare(price(a.Card), price(b.Card)),
		cmp.Compare(a.Card.ID, b.Card.ID),
	)
}

func price(card Card) int {
	if card.PriceRUB == nil {
		return 1<<31 - 1
	}
	return *card.PriceRUB
}
