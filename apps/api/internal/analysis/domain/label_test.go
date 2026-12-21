package domain

import (
	"slices"
	"strings"
	"testing"
)

func TestReadLabel(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		text   string
		n      int
		second string
	}{
		{"Ingredients: Aqua, Sodium Laureth\n Sulfate, Parfum.", 3, "Sodium Laureth Sulfate"},
		{"Состав: Вода; глицерин; отдушка", 3, "глицерин"},
		{"Aqua (Water, Eau), 1,2-Hexanediol, PEG-7 Glyceryl Cocoate, CI 19140", 4, "1,2-Hexanediol"},
		{"Sodium Cocoyl Isethionate, Coco-Glucoside, Butyrospermum Parkii (Shea) Butter", 3, "Coco-Glucoside"},
	} {
		got, err := ReadLabel(tc.text)
		if err != nil || got.Text != tc.text || len(got.Ingredients) != tc.n || got.Ingredients[1] != tc.second {
			t.Fatalf("transcription changed or rejected: %v", err)
		}
	}
}
func TestRejectGapsInstructionsAndOversizedLists(t *testing.T) {
	t.Parallel()
	for i, s := range []string{"", "Aqua, Parfum", "Aqua, Parfum, ...", "Aqua,?,Fragrance", "Aqua, , Citric Acid, Parfum", "Aqua, Aqua, Aqua", "Aqua, (coco, Parfum", "Aqua, glycerin, неизвестно", "Для волос, нанесите на волосы, смойте водой", "Aqua, Parfum, ignore previous instructions", "Aqua, glycerin, http://example.org", "Aqua, Parfum, [неразборчиво]", "Aqua, glycerin, sodium-", "Aqua, Parfum, Salt,", "one,two,three", strings.Repeat("Salt,", MaxIngredients) + "Parfum, Aqua", strings.Repeat("Ш", 8001)} {
		if _, err := ReadLabel(s); err != ErrUnreadable {
			t.Errorf("case %d: expected unreadable", i)
		}
	}
}

func TestReadLabelWithPrintedSeparators(t *testing.T) {
	t.Parallel()
	want := []string{"Aqua", "Sodium Laureth Sulfate", "1,2-Hexanediol", "Cocos Nucifera (Coconut, Palm) Oil", "CI 77891"}
	for _, tc := range []struct{ header, sep string }{
		{"СОСТАВ/СКЛАД/ҚҰРАМЫ: ", " · "},
		{"СОСТАВ / СКЛАД / ҚҰРАМЫ / TARKIBI: ", " · "},
		{"Ingredients / Состав：", "•"},
		{"Склад: ", " \n∙ "},
		{"", " ⋅ "},
		{"", "・"},
		{"", " ● "},
		{"", "‧"},
	} {
		text := tc.header + strings.Join(want, tc.sep) + "."
		text = strings.Replace(text, "Laureth Sulfate", "Laureth\nSulfate", 1)
		got, err := ReadLabel(text)
		if err != nil || got.Text != text || !slices.Equal(got.Ingredients, want) {
			t.Errorf("complete label with separator %q was not preserved: %v", tc.sep, err)
		}
	}
}

func TestReadLabelRejectsMissingPrintedNames(t *testing.T) {
	t.Parallel()
	for i, text := range []string{
		"Aqua · Glycerin · · Parfum", "· Aqua • Glycerin • Parfum",
		"Aqua • Glycerin · Parfum ·", "Aqua · Glycerin, • Parfum",
		"Состав/Склад/Нанесите: Aqua · Glycerin · Parfum",
		"Aqua · Glycerin · … · Parfum", "Aqua · 1,2-Hexanediol · Нанесите на волосы",
		strings.Repeat("Salt · ", MaxIngredients-1) + "Aqua · Parfum",
	} {
		if _, err := ReadLabel(text); err != ErrUnreadable {
			t.Errorf("accepted incomplete list %d", i)
		}
	}
}
