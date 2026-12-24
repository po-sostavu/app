package command

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	tracking "github.com/po-sostavu/app/apps/api/internal/tracking/application"
)

const (
	CommonWait     = 35 * time.Second
	ClaimLifetime  = 5 * time.Minute
	CommonLifetime = 90 * 24 * time.Hour
)

var (
	ErrCommonMissing = errors.New("common explanation not available")
	ErrInvalidCache  = errors.New("common explanation incompatible")
)

type CommonStore interface {
	ReadCommon(context.Context, [32]byte) (*domain.Common, bool, error)
	TryClaim(context.Context, [32]byte) (string, error)
	Publish(context.Context, [32]byte, string, domain.Common) error
	Release(context.Context, [32]byte, string) error
}

type Shared struct {
	Store CommonStore
	Model Explainer
}

// Existing can be used after checking ownership of a receipt. It never calls a model.
func (s Shared) Existing(ctx context.Context, names []string) (domain.Common, error) {
	return s.existing(ctx, domain.Label{Ingredients: names})
}

func (s Shared) existing(ctx context.Context, label domain.Label) (domain.Common, error) {
	c, _, err := s.Store.ReadCommon(ctx, label.CommonKey())
	if err != nil {
		return domain.Common{}, err
	}
	if c == nil {
		return domain.Common{}, ErrCommonMissing
	}
	return reuse(ctx, c, label.Ingredients)
}

func reuse(ctx context.Context, c *domain.Common, names []string) (domain.Common, error) {
	out, ok := c.ForLabel(names)
	if !ok {
		return domain.Common{}, ErrInvalidCache
	}
	tracking.Record(ctx, tracking.Cache{Hit: true})
	return out, nil
}

func (s Shared) Resolve(ctx context.Context, label domain.Label) (domain.Common, error) {
	verified, err := domain.ReadTranscription(label.Text, label.Partial)
	if err != nil || verified.Partial != label.Partial || !slices.Equal(verified.Ingredients, label.Ingredients) {
		return domain.Common{}, domain.ErrUnreadable
	}
	names := verified.Ingredients
	key := verified.CommonKey()
	current, pending, err := s.Store.ReadCommon(ctx, key)
	if err != nil {
		return domain.Common{}, err
	}
	if current != nil {
		return reuse(ctx, current, names)
	}
	if pending {
		return s.wait(ctx, key, names)
	}

	claim, err := s.Store.TryClaim(ctx, key)
	if err != nil {
		return domain.Common{}, err
	}
	if claim == "" {
		return s.wait(ctx, key, names)
	}

	// The previous writer could have committed between our first read and claim.
	current, _, err = s.Store.ReadCommon(ctx, key)
	if err != nil {
		return domain.Common{}, err
	}
	if current != nil {
		if err := s.Store.Release(ctx, key, claim); err != nil {
			return domain.Common{}, err
		}
		return reuse(ctx, current, names)
	}
	tracking.Record(ctx, tracking.Cache{Hit: false})
	c, err := s.Model.Explain(ctx, slices.Clone(names))
	c.Partial = verified.Partial
	if err == nil && !c.ValidFor(names) {
		err = ErrInvalidOutput
	}
	if err != nil {
		if !Uncertain(err) {
			if releaseErr := s.Store.Release(ctx, key, claim); releaseErr != nil {
				return domain.Common{}, releaseErr
			}
		}
		return domain.Common{}, err
	}
	if err = s.Store.Publish(ctx, key, claim, c); err != nil {
		return domain.Common{}, err
	}
	return c, nil
}

func Uncertain(err error) bool {
	return errors.Is(err, ErrInterrupted) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// A waiter can only read the original result, never initiate a second call.
func (s Shared) wait(ctx context.Context, key [32]byte, names []string) (domain.Common, error) {
	ctx, cancel := context.WithTimeout(ctx, CommonWait)
	defer cancel()
	tick := time.NewTicker(350 * time.Millisecond)
	defer tick.Stop()
	for {
		c, pending, err := s.Store.ReadCommon(ctx, key)
		if err != nil {
			return domain.Common{}, err
		}
		if c != nil {
			return reuse(ctx, c, names)
		}
		if !pending {
			return domain.Common{}, ErrCommonMissing
		}
		select {
		case <-ctx.Done():
			return domain.Common{}, ctx.Err()
		case <-tick.C:
		}
	}
}
