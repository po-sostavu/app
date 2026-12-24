package command

import (
	"context"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	tracking "github.com/po-sostavu/app/apps/api/internal/tracking/application"
)

// These public command names also form the error and kind vocabulary of API v1.
type Problem = domain.Problem
type Kind = domain.Kind

const (
	ErrSession     Problem = "session_required"
	ErrInvalidKey  Problem = "invalid_key"
	ErrRunning     Problem = "in_progress"
	ErrNotFound    Problem = "result_not_found"
	ErrKeyConflict         = domain.KeyConflict
	ErrBusy                = domain.Busy
	ErrUnknown             = domain.Uncertain
	ErrNoChecks            = domain.NoChecks
	ErrRemaining           = domain.ChecksRemaining
	ErrBalanceFull         = domain.BalanceFull

	Check       = domain.Check
	Recalculate = domain.Recalculate

	GuestLifetime   = 180 * 24 * time.Hour
	ReceiptLifetime = 24 * time.Hour
)

// Document is a versioned, validated result, never the incoming photo or profile.
type Document struct {
	Version   int
	CommonKey [32]byte
	Body      []byte
}

type Entry struct {
	domain.Operation
	Sealed *Document
}

// Decide runs under the guest row lock and can be evaluated more than once.
// It never calls an external service or mutates a caller's output variables.
type Write struct {
	Decide func(domain.Account) (domain.Posting, error)
	Sealed *Document
}

type Commit struct {
	domain.Posting
	Sealed *Document
}

type Store interface {
	Create(context.Context, Owner) (domain.Balance, error)
	Balance(context.Context, Owner) (domain.Balance, error)
	Lookup(context.Context, Owner, string) (Entry, error)
	Update(context.Context, Owner, string, Write) (Commit, error)
}

type Ledger struct {
	Store  Store
	Events tracking.Port
}

func (l Ledger) Activate(ctx context.Context, s Session, key string) (domain.Balance, error) {
	return l.checkout(ctx, s, key, domain.LegacyPackID, domain.LegacyActivation)
}

func (l Ledger) Purchase(ctx context.Context, s Session, key, offerID string) (domain.Balance, error) {
	return l.checkout(ctx, s, key, offerID, domain.TopUp)
}

func (l Ledger) checkout(ctx context.Context, s Session, key, offerID string, mode domain.PurchaseMode) (domain.Balance, error) {
	var result domain.Balance
	if s == (Session{}) {
		return result, ErrSession
	}
	if !ValidKey(key) {
		return result, ErrInvalidKey
	}
	offer, ok := domain.FindPack(offerID)
	if !ok {
		return result, domain.ErrPack
	}
	fingerprint := s.Fingerprint([]byte(domain.Activate), []byte(offer.ID))
	if offer.ID == domain.LegacyPackID {
		// The v1 endpoint had no body and always meant the same twenty checks.
		fingerprint = s.Fingerprint([]byte(domain.Activate))
	}
	posted, err := l.Store.Update(ctx, s.Owner(), key, Write{Decide: func(a domain.Account) (domain.Posting, error) {
		return a.Buy(offer, fingerprint, mode)
	}})
	if err != nil {
		return domain.Balance{}, err
	}
	op := posted.Operation
	if !posted.Replay {
		ctx = tracking.StartFor(ctx, l.Events, tracking.Activate, s.AnalyticsID())
		if op.State == domain.Completed {
			tracking.Record(ctx, tracking.Activated{Checks: offer.Checks})
		} else {
			tracking.Record(ctx, tracking.Finished{Outcome: tracking.InvalidInput})
		}
	}
	if op.Failure != "" {
		return domain.Balance{}, op.Failure
	}
	return posted.Balance, nil
}
