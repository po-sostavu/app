package domain

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var ErrProfile = errors.New("profile invalid")

// Profile is input for this call only and is never part of a result.
type Profile struct {
	Preferences string `json:"-"`
	Budget      int    `json:"-"`
}

func NewProfile(text string, budget int) (Profile, error) {
	text = strings.TrimSpace(text)
	if !utf8.ValidString(text) || text == "" || utf8.RuneCountInString(text) > 500 ||
		strings.IndexFunc(text, func(r rune) bool { return unicode.IsControl(r) && r != '\t' && r != '\r' && r != '\n' }) >= 0 {
		return Profile{}, ErrProfile
	}
	switch budget {
	case 0, 500, 1000, 2000, 5000:
		return Profile{Preferences: text, Budget: budget}, nil
	default:
		return Profile{}, ErrProfile
	}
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
