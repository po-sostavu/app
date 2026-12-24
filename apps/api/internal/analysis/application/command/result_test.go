package command

import (
	"slices"
	"strings"
	"testing"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
)

func TestFragmentKeepsOnlyVisibleEvidenceAndPrintedClaims(t *testing.T) {
	t.Parallel()
	label, err := domain.ReadTranscription("Aqua, Glycerin, Parfum", true)
	if err != nil {
		t.Fatal(err)
	}
	label.Claims = []string{"Без отдушки", "Без отдушки", "untrusted", "С кератином"}
	for _, test := range []struct {
		request string
		want    domain.Verdict
	}{
		{"Без отдушек", domain.Unsuitable},
		{"Без сульфатов", domain.Unclear},
		{"Хочу глицерин", domain.Unclear},
	} {
		report := assessFragment(domain.Profile{Preferences: test.request}, sampleReport())
		doc, err := snapshot(label, report)
		if err != nil || doc.CommonKey == domain.CommonKey(label.Ingredients) {
			t.Fatal("old server could treat a fragment as complete", err)
		}
		got, err := decodeResult(&doc)
		if err != nil || !got.PartialLabel || got.Verdict != test.want || len(got.Alternatives) != 0 ||
			len(got.Limitations) != 1 || !strings.Contains(got.Limitations[0], "часть состава") {
			t.Fatal("fragment verdict or warning", err)
		}
		if len(got.Packaging) != 2 || !strings.Contains(got.Packaging[0].Explanation, "Parfum") {
			t.Fatal("claim not matched to label or untrusted text retained")
		}
		for _, r := range got.Reasons {
			if r.Basis != domain.Listed || r.Fact != "Parfum" {
				t.Fatal("unverified evidence")
			}
		}
	}
	label.Claims = nil
	if len(packagingNotes(label)) != 0 {
		t.Fatal("claims invented from ingredients")
	}
}

func TestIngredientOrderAppearsOnceAndPreviousReceiptStillOpens(t *testing.T) {
	t.Parallel()
	label, err := domain.ReadLabel("Aqua, Glycerin, Parfum")
	if err != nil {
		t.Fatal(err)
	}
	c := sampleReport()
	c.Limitations = []string{domain.IngredientOrder, domain.OrderExceptions}
	report := Comparison{Common: c, Assessment: domain.Assessment{
		Verdict: domain.Unclear, Reasons: []domain.Argument{}, Limitations: []string{domain.IngredientOrder},
	}}
	doc, err := snapshot(label, report)
	if err != nil {
		t.Fatal(err)
	}
	result, err := decodeResult(&doc)
	if err != nil || !slices.Equal(result.Limitations, c.Limitations) {
		t.Fatal("missing or repeated hint", err)
	}

	// Older v1 receipts retain the original text and an earlier cache key.
	previous := Document{Version: 1, CommonKey: [32]byte{1}, Body: []byte(`{
  "verdict":"unclear","conclusion":"Недостаточно данных, чтобы понять, подходит ли вам шампунь.",
  "reasons":[],"label":"Aqua, Glycerin, Parfum","summary":"В составе есть отдушка.",
  "ingredients":[{"name":"Aqua","role":"Основа."},{"name":"Glycerin","role":"Удерживает влагу."},{"name":"Parfum","role":"Придаёт запах."}],
  "common_reasons":[{"reason":"Придаёт запах.","fact":"Parfum"}],"cautions":[],"alternatives":[],"incomplete":false,
  "limitations":["Концентрации не указаны."]
 }`)}
	original, err := decodeResult(&previous)
	if err != nil || !slices.Equal(original.Limitations, []string{"Концентрации не указаны."}) {
		t.Fatal("existing receipt changed", err)
	}
}
