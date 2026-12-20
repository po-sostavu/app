package domain

import (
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
