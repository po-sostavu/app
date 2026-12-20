package domain

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var ErrProfile = errors.New("profile invalid")

// Profile is input for this call only and is never part of a result.
type Profile struct {
	Preferences string  `json:"-"`
	Budget      int     `json:"-"`
	Categories  [4]bool `json:"-"`
}

var priceCodes = [...]string{"affordable", "midrange", "premium", "luxury"}

func PriceCategory(rank int) string {
	if rank < 1 || rank > len(priceCodes) {
		return ""
	}
	return priceCodes[rank-1]
}

func NewProfile(text string, budget int) (Profile, error) {
	return Profile{Preferences: text, Budget: budget}.Validated()
}

func NewProfileWithCategories(text string, choices []string) (Profile, error) {
	p := Profile{Preferences: text}
	for _, code := range choices {
		i := slices.Index(priceCodes[:], code)
		if i < 0 || p.Categories[i] {
			return Profile{}, ErrProfile
		}
		p.Categories[i] = true
	}
	return p.Validated()
}

// PriceKey is canonical across checkbox order. Keep the original fingerprint
// of numeric budgets for requests already accepted by an earlier release.
func (p Profile) PriceKey() string {
	if p.Categories == [4]bool{} {
		return strconv.Itoa(p.Budget)
	}
	codes := make([]string, 0, len(priceCodes))
	for i, yes := range p.Categories {
		if yes {
			codes = append(codes, priceCodes[i])
		}
	}
	return strings.Join(codes, ",")
}

func (p Profile) Validated() (Profile, error) {
	text := strings.TrimSpace(p.Preferences)
	if !utf8.ValidString(text) || text == "" || utf8.RuneCountInString(text) > 500 ||
		strings.IndexFunc(text, func(r rune) bool { return unicode.IsControl(r) && r != '\t' && r != '\r' && r != '\n' }) >= 0 {
		return Profile{}, ErrProfile
	}
	switch p.Budget {
	case 0:
	case 500, 1000, 2000, 5000:
		if p.Categories != [4]bool{} {
			return Profile{}, ErrProfile
		}
	default:
		return Profile{}, ErrProfile
	}
	p.Preferences = text
	if !slices.Contains(p.Categories[:], false) {
		p.Categories = [4]bool{}
	}
	return p, nil
}

type Verdict string

const (
	Suitable   Verdict = "suitable"
	Unsuitable Verdict = "unsuitable"
	Unclear    Verdict = "unclear"
)

func (v Verdict) Conclusion() string {
	switch v {
	case Suitable:
		return "По составу этот шампунь вам подходит."
	case Unsuitable:
		return "Этот шампунь вам не подходит."
	case Unclear:
		return "Недостаточно данных, чтобы понять, подходит ли вам шампунь."
	default:
		return ""
	}
}

type Basis string

const (
	Listed    Basis = "listed"
	NotListed Basis = "not_listed"
)

type Argument struct {
	Reason string `json:"reason"`
	Basis  Basis  `json:"basis"`
	Fact   string `json:"fact"`
}
type Assessment struct {
	Verdict     Verdict    `json:"verdict"`
	Reasons     []Argument `json:"reasons"`
	Limitations []string   `json:"limitations"`
}

var sensitiveText = regexp.MustCompile(`(?:\+?\d[\s().-]*){8,}|(?:https?://)|(?:\pL+@\pL+)`)

func PersonalText(text string) bool {
	return validProse(text, 260) && !sensitiveText.MatchString(text)
}

// Absence must be checked against the supported spelling variants by the caller.
func (a Assessment) ValidFor(names []string, absent func([]string, string) bool) bool {
	if a.Verdict.Conclusion() == "" || a.Reasons == nil || len(a.Reasons) > 3 || a.Limitations == nil || len(a.Limitations) > 3 {
		return false
	}
	if a.Verdict == Unclear && len(a.Limitations) == 0 || a.Verdict != Unclear && len(a.Reasons) == 0 {
		return false
	}
	seen := map[string]bool{}
	for _, r := range a.Reasons {
		key := strings.ToLower(strings.TrimRight(r.Reason, ". !"))
		if !PersonalText(r.Reason) || seen[key] {
			return false
		}
		seen[key] = true
		switch r.Basis {
		case Listed:
			if !slices.Contains(names, r.Fact) {
				return false
			}
		case NotListed:
			if !absent(names, r.Fact) {
				return false
			}
		default:
			return false
		}
	}
	for i, s := range a.Limitations {
		if !PersonalText(s) || slices.Contains(a.Limitations[:i], s) {
			return false
		}
	}
	return true
}
