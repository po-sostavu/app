package command

import (
	"slices"
	"testing"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
)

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
