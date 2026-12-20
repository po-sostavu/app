package command

import (
	"context"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
)

// Explainer receives the ordered names only. It has no access to the profile,
// photo, catalog or identifiers.
type Explainer interface {
	Explain(ctx context.Context, names []string) (domain.Common, error)
}
