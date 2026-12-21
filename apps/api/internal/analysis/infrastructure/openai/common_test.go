package openai

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
)

func TestProfileFreeComposition(t *testing.T) {
	t.Parallel()
	names := []string{"Aqua", "Glycerin", "Parfum"}
	response := `{
  "summary":"В составе есть увлажняющий компонент; он связывает воду.",
  "reasons":[{"reason":"Увлажняющий компонент связывает воду.","fact":"Glycerin"}],
  "ingredients":[{"name":"Aqua","role":"Растворяет другие вещества; служит основой."},{"name":"Glycerin","role":"Помогает удерживать влагу."},{"name":"Parfum","role":"Придаёт запах."}],
  "cautions":[]}`
	for _, valid := range []bool{true, false} {
		c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			b, err := io.ReadAll(r.Body)
			encoded, _ := json.Marshal(names)
			data, _ := json.Marshal(string(encoded))
			if err != nil || bytes.Contains(b, []byte(`"limitations"`)) || !bytes.Contains(b, data) || !bytes.Contains(b, []byte(`"model":"text-v2"`)) || bytes.Contains(b, []byte("image_url")) || !bytes.Contains(b, []byte("Минто")) || !bytes.Contains(b, []byte("моющий компонент")) {
				t.Error("expected a text-only request for ordered ingredients")
			}
			raw := response
			if !valid {
				raw = strings.Replace(raw, `"fact":"Glycerin"`, `"fact":"Other"`, 1)
			}
			_, _ = io.WriteString(w, message(raw))
		})
		common, err := c.Explain(t.Context(), names)
		if valid && (err != nil || !slices.Equal(names, common.Names())) {
			t.Errorf("valid answer: %v", err)
		}
		if valid && !slices.Equal(common.Limitations, []string{domain.IngredientOrder, domain.OrderExceptions}) {
			t.Error("missing explanation of relative order")
		}
		if valid && (common.Summary != "В составе есть увлажняющий компонент. Он связывает воду." ||
			common.Ingredients[0].Role != "Растворяет другие вещества. Служит основой.") {
			t.Error("explanations should use short sentences")
		}
		if !valid && (err != command.ErrInvalidOutput || common.Summary != "") {
			t.Errorf("invalid answer escaped: %v", err)
		}
	}
}
