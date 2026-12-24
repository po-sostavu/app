package command

import (
	"encoding/json/v2"
	"slices"
	"strings"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	"github.com/po-sostavu/app/apps/api/internal/catalog/application/query"
)

const resultVersion = 1

// Result is the versioned snapshot delivered to the owner. It contains neither
// the submitted profile nor account state, both of which may have changed.
type Result struct {
	Verdict       domain.Verdict      `json:"verdict"`
	Conclusion    string              `json:"conclusion"`
	Reasons       []domain.Argument   `json:"reasons"`
	Summary       string              `json:"summary"`
	CommonReasons []domain.Evidence   `json:"common_reasons"`
	Ingredients   []domain.Ingredient `json:"ingredients"`
	Label         string              `json:"label"`
	Cautions      []domain.Evidence   `json:"cautions"`
	Limitations   []string            `json:"limitations"`
	Alternatives  []Alternative       `json:"alternatives"`
	Incomplete    bool                `json:"incomplete"`
	PartialLabel  bool                `json:"partial_label,omitzero"`
	Packaging     []PackagingNote     `json:"packaging_notes,omitempty"`
}

type Alternative struct {
	ID            int         `json:"id"`
	Title         string      `json:"title"`
	Volume        int         `json:"volume_ml"`
	Shop          string      `json:"shop"`
	URL           string      `json:"url"`
	CheckedOn     string      `json:"checked_on"`
	Price         *int        `json:"price_rub"`
	PriceVerified bool        `json:"price_verified"`
	Category      string      `json:"price_category,omitempty"`
	Adjacent      bool        `json:"adjacent_category,omitzero"`
	Indexed       bool        `json:"indexed"`
	Stock         query.Stock `json:"stock"`
	Components    []string    `json:"components"`
	Fit           query.Fit   `json:"fit"`
	Reason        string      `json:"reason"`
	Fact          string      `json:"fact"`
}

func snapshot(label domain.Label, report Comparison) (Document, error) {
	a, c := report.Assessment, report.Common
	if !c.ValidFor(label.Ingredients) || !a.ValidFor(label.Ingredients, query.Absence) {
		return Document{}, ErrInvalidOutput
	}
	limits := slices.Clone(a.Limitations)
	for _, s := range c.Limitations {
		if !slices.Contains(limits, s) {
			limits = append(limits, s)
		}
	}
	result := Result{
		PartialLabel: label.Partial, Packaging: packagingNotes(label),
		Verdict: a.Verdict, Conclusion: a.Verdict.Conclusion(), Reasons: a.Reasons,
		Label: label.Text, Summary: c.Summary, CommonReasons: c.Reasons, Ingredients: c.Ingredients,
		Cautions: c.Cautions, Limitations: limits, Alternatives: make([]Alternative, 0, len(report.Alternatives)), Incomplete: report.Incomplete,
	}
	for _, item := range report.Alternatives {
		x := item.Card
		result.Alternatives = append(result.Alternatives, Alternative{
			ID: x.ID, Title: x.Title, Volume: x.VolumeML, Shop: x.Shop, URL: x.URL, CheckedOn: x.CheckedOn,
			Price: x.PriceRUB, PriceVerified: x.PriceVerified, Indexed: x.Indexed, Stock: x.Stock, Components: x.Components,
			Fit: item.Fit, Reason: item.Reason, Fact: item.Fact,
			Category: domain.PriceCategory(item.Category), Adjacent: item.Adjacent,
		})
	}
	b, err := json.Marshal(result)
	if err != nil || len(b) > 250000 {
		return Document{}, ErrInvalidOutput
	}
	return Document{Version: resultVersion, CommonKey: label.CommonKey(), Body: b}, nil
}

// A receipt is authenticated by Ledger.Result before decoding. A later rules
// version must not stop guests from opening a previously issued v1 response.
func decodeResult(doc *Document) (Result, error) {
	var result Result
	if doc == nil || doc.Version != resultVersion || json.Unmarshal(doc.Body, &result) != nil ||
		result.Conclusion == "" || result.Conclusion != result.Verdict.Conclusion() || len(result.Ingredients) < 3 || strings.TrimSpace(result.Label) == "" {
		return Result{}, ErrNotFound
	}
	return result, nil
}
