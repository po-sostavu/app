package command

import (
	"maps"
	"slices"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	"github.com/po-sostavu/app/apps/api/internal/catalog/application/query"
)

type PackagingNote struct {
	Claim       string `json:"claim"`
	Explanation string `json:"explanation"`
}

// Only known claims can reach a receipt. The OCR response never supplies prose.
var claims = map[string]string{
	"Без отдушки":          "Эта надпись не означает, что у шампуня совсем нет запаха.",
	"Без сульфатов":        "По одной этой надписи нельзя судить о мягкости моющей основы.",
	"Без SLS":              "Речь только о лаурилсульфате натрия. В шампуне могут быть другие сульфаты.",
	"Без SLES":             "Речь только о лауретсульфате натрия. Это не то же самое, что отсутствие всех сульфатов.",
	"Без парабенов":        "Это обещание касается одной группы консервантов. Оно не означает, что консервантов нет.",
	"Без силиконов":        "По отсутствию силиконов нельзя определить, подойдёт ли средство вашим волосам.",
	"С кератином":          "Упоминание кератина на упаковке не говорит о его количестве и эффекте в готовом шампуне.",
	"Восстановление волос": "По списку ингредиентов нельзя проверить, насколько заметным будет эффект и как долго он продлится.",
	"100% натуральный":     "Список ингредиентов не позволяет проверить происхождение всего сырья.",
	"Сбалансированный pH":  "По названиям ингредиентов нельзя определить pH готового шампуня.",
}

func PackagingClaims() []string {
	return slices.Sorted(maps.Keys(claims))
}

func packagingNotes(label domain.Label) []PackagingNote {
	var notes []PackagingNote
	seen := map[string]bool{}
	for _, claim := range label.Claims {
		explanation, ok := claims[claim]
		if !ok || seen[claim] {
			continue
		}
		seen[claim] = true
		if ingredient := query.Conflict(label.Ingredients, claim); ingredient != "" {
			explanation = "В составе указан " + ingredient + ". Это противоречит надписи на упаковке."
		}
		notes = append(notes, PackagingNote{Claim: claim, Explanation: explanation})
		if len(notes) == 3 {
			break
		}
	}
	return notes
}
