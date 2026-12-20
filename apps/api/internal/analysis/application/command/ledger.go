package command

import (
	"context"
	"errors"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	tracking "github.com/po-sostavu/app/apps/api/internal/tracking/application"
)

type Problem string

func (e Problem) Error() string { return string(e) }

const (
	ErrSession     Problem = "session_required"
	ErrInvalidKey  Problem = "invalid_key"
	ErrKeyConflict Problem = "key_conflict"
	ErrBusy        Problem = "operation_busy"
	ErrRunning     Problem = "in_progress"
	ErrUnknown     Problem = "unknown_outcome"
	ErrNotFound    Problem = "result_not_found"
	ErrNoChecks    Problem = "limit_exhausted"
	ErrRemaining   Problem = "balance_remaining"
)

const (
	GuestLifetime       = 180 * 24 * time.Hour
	ReceiptLifetime     = 24 * time.Hour
	ReservationLifetime = 2 * time.Minute
)

type Kind string

const (
	Check       Kind = "check"
	Recalculate Kind = "recalculate"
	Activate    Kind = "activate"
)

type State string

const (
	Running   State = "running"
	Completed State = "completed"
	Failed    State = "failed"
	Unknown   State = "unknown"
)

// Document is a versioned, validated result, never the incoming photo or profile.
type Document struct {
	Version   int
	CommonKey [32]byte
	Body      []byte
}

type Entry struct {
	Kind        Kind
	Fingerprint [32]byte
	State       State
	Started     time.Time
	Failure     Problem
	Debit       domain.Debit
	Sealed      *Document
}

type Locked struct {
	Now     time.Time
	Balance domain.Balance
	Prior   *Entry
	Busy    bool
}

type Change struct {
	Operation Entry
	Balance   domain.Balance
}

// The decision runs under the guest row lock. It must not call external services.
type Decision func(Locked) (*Change, error)

type Store interface {
	Create(context.Context, Owner) (domain.Balance, error)
	Balance(context.Context, Owner) (domain.Balance, error)
	Lookup(context.Context, Owner, string) (Entry, error)
	Update(context.Context, Owner, string, Decision) error
}

type Ledger struct {
	Store  Store
	Events tracking.Port
}

func (l Ledger) Activate(ctx context.Context, s Session, key string) (domain.Balance, error) {
	return l.Purchase(ctx, s, key, domain.LegacyPackID)
}

func (l Ledger) Purchase(ctx context.Context, s Session, key, offerID string) (domain.Balance, error) {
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
	fingerprint := s.Fingerprint([]byte(Activate), []byte(offer.ID))
	if offer.ID == domain.LegacyPackID {
		// The v1 endpoint had no body and always meant the same twenty checks.
		fingerprint = s.Fingerprint([]byte(Activate))
	}
	var created bool
	var rejected Problem
	err := l.Store.Update(ctx, s.Owner(), key, func(g Locked) (*Change, error) {
		created = false
		if e := g.Prior; e != nil {
			if e.Kind != Activate || e.Fingerprint != fingerprint {
				return nil, ErrKeyConflict
			}
			if e.State != Completed {
				return nil, e.Failure
			}
			result = domain.Balance{Month: domain.Balance{}.At(e.Started).Month, Paid: offer.Checks}
			return nil, nil
		}
		next, err := g.Balance.Purchase(offer)
		op := Entry{Kind: Activate, Started: g.Now, Fingerprint: fingerprint, State: Completed}
		if errors.Is(err, domain.ErrRemaining) {
			op.State, op.Failure = Failed, ErrRemaining
		} else if err != nil {
			return nil, err
		}
		result, created, rejected = next, true, op.Failure
		return &Change{Operation: op, Balance: next}, nil
	})
	if err != nil {
		return domain.Balance{}, err
	}
	if created {
		ctx = tracking.Start(ctx, l.Events, tracking.Activate)
		if rejected != "" {
			tracking.Record(ctx, tracking.Finished{Outcome: tracking.InvalidInput})
			return domain.Balance{}, rejected
		}
		tracking.Record(ctx, tracking.Activated{Checks: offer.Checks})
	}
	return result, nil
}
