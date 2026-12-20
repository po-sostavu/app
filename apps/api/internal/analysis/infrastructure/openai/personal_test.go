package openai

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	"github.com/po-sostavu/app/apps/api/internal/catalog/application/query"
)

func TestPersonalContract(t *testing.T) {
	t.Parallel()
	in := command.Evaluation{
		Preferences: "Ищу средство без SLES.",
		Ingredients: []domain.Ingredient{{Name: "Aqua", Role: "Растворитель"}, {Name: "Sodium Laureth Sulfate", Role: "Очищает"}, {Name: "Glycerin", Role: "Увлажняет"}},
		Candidates:  []query.Candidate{{ID: 7, Components: []string{"Aqua", "Coco-Glucoside", "Parfum"}}},
	}
	const reply = `{"verdict":"unsuitable","reasons":[{"reason":"Вы исключили SLES; он есть в моющей основе.","basis":"listed","fact":"Sodium Laureth Sulfate"}],"limitations":[],"alternatives":[{"id":7,"fit":"strong","reason":"Вы хотите шампунь без SLES; здесь другой моющий компонент.","difference":"without","ingredient":"Sodium Laureth Sulfate"}]}`
	for _, answer := range []string{reply, strings.Replace(reply, "unsuitable", "suitable", 1), strings.Replace(reply, `"fact":"Sodium Laureth Sulfate"`, `"fact":"Other"`, 1), strings.Replace(reply, `"limitations":[]`, `"limitations":null`, 1)} {
		c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			for _, required := range []string{`"model":"text-v2"`, "Минто", "другой шампунь", in.Preferences, "Coco-Glucoside", "Очищает", "input_text", "not_listed"} {
				if !strings.Contains(string(b), required) {
					t.Errorf("missing %s", required)
				}
			}
			for _, private := range []string{"budget", "image_url", "cookie", "session", "revision", "price", "store_url"} {
				if strings.Contains(string(b), private) {
					t.Error("excess data at evaluator boundary")
				}
			}
			_, _ = io.WriteString(w, message(answer))
		})
		opinion, err := c.Evaluate(t.Context(), in)
		if answer != reply {
			if err != command.ErrInvalidOutput || opinion.Assessment.Verdict != "" {
				t.Error("accepted unsupported assessment")
			}
		} else if err != nil || len(opinion.Matches) != 1 || opinion.Matches[0].CardID != 7 || opinion.Assessment.Verdict != domain.Unsuitable {
			t.Fatal("valid assessment", err)
		} else if opinion.Assessment.Reasons[0].Reason != "Вы исключили SLES. Он есть в моющей основе." ||
			opinion.Matches[0].Reason != "Вы хотите шампунь без SLES. Здесь другой моющий компонент." {
			t.Fatal("sentences not separated")
		}
	}
}
