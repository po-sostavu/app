package domain

import (
	"crypto/sha256"
	"encoding/binary"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	NormalizationVersion = 1
	SchemaVersion        = 1
	RulesVersion         = 4
)

// The label gives a relative order, not a formula. This applies to every
// label regardless of the model's interpretation of individual ingredients.
const (
	IngredientOrder = "В начале списка обычно стоят компоненты, которых в шампуне больше. Точный процент по порядку не узнать."
	OrderExceptions = "Ингредиенты с долей меньше 1% могут идти в любом порядке после основных. Красители можно перечислить в конце."
)

func CommonKey(names []string) [32]byte {
	return versionedKey(names, NormalizationVersion, SchemaVersion, RulesVersion)
}

// An older API can display a partial receipt, but must never reassess it as a
// complete formula. Fragments have their own cache namespace.
func (l Label) CommonKey() [32]byte {
	key := CommonKey(l.Ingredients)
	if !l.Partial {
		return key
	}
	return sha256.Sum256(append([]byte("partial-label-v1:"), key[:]...))
}

func versionedKey(names []string, normalization, schema, rules uint16) [32]byte {
	b := []byte("shampoo-ingredients")
	for _, v := range []uint16{normalization, schema, rules} {
		b = binary.BigEndian.AppendUint16(b, v)
	}
	for _, name := range names {
		normalized := strings.ToLower(strings.Join(strings.Fields(name), " "))
		b = binary.BigEndian.AppendUint32(b, uint32(len(normalized)))
		b = append(b, normalized...)
	}
	return sha256.Sum256(b)
}

type Ingredient struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

// Fact is a verbatim name. The display layer can show its exact source.
type Evidence struct {
	Reason string `json:"reason"`
	Fact   string `json:"fact"`
}

type Common struct {
	Partial     bool         `json:"partial,omitzero"`
	Summary     string       `json:"summary"`
	Reasons     []Evidence   `json:"reasons"`
	Ingredients []Ingredient `json:"ingredients"`
	Cautions    []Evidence   `json:"cautions"`
	Limitations []string     `json:"limitations"`
}

func (c Common) Key() [32]byte {
	return Label{Partial: c.Partial, Ingredients: c.Names()}.CommonKey()
}

func (c Common) Names() []string {
	names := make([]string, len(c.Ingredients))
	for i, value := range c.Ingredients {
		names[i] = value.Name
	}
	return names
}

var (
	cyrillic   = regexp.MustCompile(`[а-яА-ЯёЁ]`)
	prohibited = regexp.MustCompile(`(?i)(?:https?:|www\.|[<>@\x60#₽]|эколог|этичн|веган|животн|cruelty|vegan|биоразлаг|гипоаллерген|безопасен|безопасн[аоы]|гарантир|точно подходит|лечит|вылеч|исцел|диагноз|нет риска|нет аллергии|не вызыва[ею]т|покупайте|инструкци[ию]|промпт|system prompt)`)
	personal   = regexp.MustCompile(`(?i)(?:^|[^а-яё])(?:вам|ваш[а-яё]*|вы|профил[а-яё]*|предпочтени[а-яё]*|бюджет[а-яё]*)(?:$|[^а-яё])`)
)

func validProse(s string, limit int) bool {
	count := utf8.RuneCountInString(s)
	return count >= 6 && count <= limit && s == strings.TrimSpace(s) && utf8.ValidString(s) &&
		strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) < 0 &&
		cyrillic.MatchString(s) && !prohibited.MatchString(s)
}

func general(s string) bool { return validProse(s, 260) && !personal.MatchString(s) }

func validEvidence(items []Evidence, names []string, minCount, maxCount int, perIngredient bool) bool {
	if items == nil || len(items) < minCount || len(items) > maxCount {
		return false
	}
	seen := map[[2]string]bool{}
	for _, e := range items {
		key := [2]string{strings.ToLower(strings.TrimRight(e.Reason, ". !"))}
		// Different ingredients can warrant the same caution.
		if perIngredient {
			key[1] = strings.ToLower(e.Fact)
		}
		if !slices.Contains(names, e.Fact) || !general(e.Reason) || seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}

func (c Common) ValidFor(names []string) bool {
	if !general(c.Summary) || len(names) < 3 || len(names) > MaxIngredients || len(names) != len(c.Ingredients) ||
		len(c.Limitations) < 1 || len(c.Limitations) > 3 || !validEvidence(c.Reasons, names, 1, 3, false) || !validEvidence(c.Cautions, names, 0, 4, true) {
		return false
	}
	for i, item := range c.Ingredients {
		if item.Name != names[i] || !validName(item.Name) || !general(item.Role) {
			return false
		}
	}
	for i, s := range c.Limitations {
		if !general(s) || slices.Contains(c.Limitations[:i], s) {
			return false
		}
	}
	return true
}

// Restore the current spelling on a cache hit without mutating the shared answer.
func (c Common) ForLabel(names []string) (Common, bool) {
	source := c.Names()
	if !c.ValidFor(source) || CommonKey(names) != CommonKey(source) || len(names) != len(source) {
		return Common{}, false
	}
	out := c
	out.Ingredients = slices.Clone(c.Ingredients)
	out.Cautions = slices.Clone(c.Cautions)
	out.Reasons = slices.Clone(c.Reasons)
	out.Limitations = slices.Clone(c.Limitations)
	replacements := map[string]string{}
	for i, name := range names {
		replacements[source[i]] = name
		out.Ingredients[i].Name = name
	}
	for _, group := range [][]Evidence{out.Reasons, out.Cautions} {
		for i, item := range group {
			group[i].Fact = replacements[item.Fact]
		}
	}
	return out, out.ValidFor(names)
}
