package domain

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var ErrUnreadable = errors.New("unreadable ingredient list")

type Label struct {
	Text        string
	Ingredients []string
	Partial     bool
	Claims      []string
}

const MaxIngredients = 80

const headingWord = `(?:ingredients?|состав|склад|құрамы|tarkibi|inci)`

var (
	heading = regexp.MustCompile(`(?i)^\s*` + headingWord + `(?:\s*/\s*` + headingWord + `)*\s*[:：]\s*`)
	marker  = regexp.MustCompile(`(?i)(?:^|[^a-zа-яё])(?:aqua|water|eau|вода|глицерин|glycerin|parfum|fragrance|отдушка|panthenol|пантенол|sodium|coco[- ]?glucoside|sles|sls|[а-яё-]+натрия|натрия|cocamidopropyl|citric acid|кокамидопропилбетаин|decyl glucoside)(?:[^a-zа-яё]|$)`)
	dubious = regexp.MustCompile(`(?i)(?:\.\.|https?|www\.|неразбор|неизвестн|обрезан|применени|нанесит|инструкц|игнориру|выполни|предыдущ|не чита|unreadable|illegible|incomplete|ignore|instruction|prompt|unknown|missing|cropped|directions|how to|apply to)`)
)

// ReadLabel is strict for complete lists, including older receipts.
func ReadLabel(text string) (Label, error) {
	return readLabel(text, false)
}

// ReadTranscription preserves only whole names if OCR reports a crop or leaves
// a gap. A fragment may start after the usual water or detergent markers.
func ReadTranscription(text string, partial bool) (Label, error) {
	if !partial {
		if label, err := ReadLabel(text); err == nil {
			return label, nil
		}
	}
	return readLabel(text, true)
}

func readLabel(text string, partial bool) (Label, error) {
	if len(text) > 8000 || !utf8.ValidString(text) {
		return Label{}, ErrUnreadable
	}
	list := strings.TrimSpace(heading.ReplaceAllString(text, ""))
	list = strings.TrimSuffix(list, ".")
	if !partial && !marker.MatchString(list) {
		return Label{}, ErrUnreadable
	}
	var parts []string
	start, depth := 0, 0
	for i, r := range list {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return Label{}, ErrUnreadable
			}
		case ',', ';', '·', '•', '∙', '⋅', '●', '・', '‧':
			// A locant such as 1,2-Hexanediol is part of one name.
			if depth > 0 || r == ',' && i > 0 && i+1 < len(list) && digit(list[i-1]) && digit(list[i+1]) {
				continue
			}
			parts = append(parts, list[start:i])
			start = i + utf8.RuneLen(r)
		}
	}
	parts = append(parts, list[start:])
	if depth != 0 || len(parts) < 3 || len(parts) > MaxIngredients {
		return Label{}, ErrUnreadable
	}
	unique := map[string]bool{}
	names := make([]string, 0, len(parts))
	for _, part := range parts {
		name := strings.Join(strings.Fields(part), " ")
		if partial && (name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, "…?") || strings.HasSuffix(name, "-")) {
			continue
		}
		if dubious.MatchString(name) || !validName(name) {
			return Label{}, ErrUnreadable
		}
		names = append(names, name)
		unique[strings.ToLower(name)] = true
	}
	if len(unique) < 3 {
		return Label{}, ErrUnreadable
	}
	if partial {
		text = strings.Join(names, ", ")
	}
	return Label{Text: text, Ingredients: names, Partial: partial}, nil
}

func digit(c byte) bool { return c >= '0' && c <= '9' }

func validName(s string) bool {
	if utf8.RuneCountInString(s) > 150 || strings.HasSuffix(s, "-") || strings.HasSuffix(s, "/") {
		return false
	}
	letters := 0
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) && unicode.In(r, unicode.Latin, unicode.Cyrillic, unicode.Greek):
			letters++
		case unicode.IsDigit(r), strings.ContainsRune(" -–‑/()+.,'’[]*&%±", r):
		default:
			return false
		}
	}
	return letters >= 2
}
