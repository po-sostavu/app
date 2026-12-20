package command

import (
	"context"
	"encoding/binary"
	"errors"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	tracking "github.com/po-sostavu/app/apps/api/internal/tracking/application"
)

type Request struct {
	Session     Session
	Key         string
	Kind        Kind
	Fingerprint [32]byte
}

// A Permit belongs to a single execution, including the attempt's start time.
type Permit struct {
	request Request
	started time.Time
}

// Begin returns either an exclusive permit or the completed response to replay.
func (l Ledger) Begin(ctx context.Context, r Request) (Permit, *Document, error) {
	var permit Permit
	var replay *Document
	if r.Session == (Session{}) {
		return permit, nil, ErrSession
	}
	if !ValidKey(r.Key) {
		return permit, nil, ErrInvalidKey
	}
	if r.Kind != Check && r.Kind != Recalculate {
		return permit, nil, ErrKeyConflict
	}
	var rejected bool
	err := l.Store.Update(ctx, r.Session.Owner(), r.Key, func(g Locked) (*Change, error) {
		permit, replay, rejected = Permit{}, nil, false
		if e := g.Prior; e != nil {
			if e.Kind != r.Kind || e.Fingerprint != r.Fingerprint {
				return nil, ErrKeyConflict
			}
			var err error
			replay, err = openResult(r.Session, r.Key, *e)
			return nil, err
		}
		if g.Busy {
			return nil, ErrBusy
		}
		e := Entry{Kind: r.Kind, Fingerprint: r.Fingerprint, State: Running, Started: g.Now}
		if r.Kind == Check && g.Balance.Empty() {
			e.State, e.Failure, rejected = Failed, ErrNoChecks, true
		} else {
			permit = Permit{request: r, started: g.Now}
		}
		return &Change{Operation: e, Balance: g.Balance}, nil
	})
	if err != nil {
		return Permit{}, nil, err
	}
	if rejected {
		tracking.Record(tracking.Start(ctx, l.Events, tracking.Check), tracking.Finished{Outcome: tracking.LimitReached})
		return Permit{}, nil, ErrNoChecks
	}
	return permit, replay, nil
}

func (l Ledger) Result(ctx context.Context, s Session, key string) (*Document, error) {
	if s == (Session{}) {
		return nil, ErrSession
	}
	if !ValidKey(key) {
		return nil, ErrInvalidKey
	}
	e, err := l.Store.Lookup(ctx, s.Owner(), key)
	if err != nil {
		return nil, err
	}
	return openResult(s, key, e)
}

func associatedData(key string, doc Document) []byte {
	data := binary.BigEndian.AppendUint32([]byte(key), uint32(doc.Version))
	return append(data, doc.CommonKey[:]...)
}

func openResult(s Session, key string, e Entry) (*Document, error) {
	if e.Kind == Activate {
		return nil, ErrNotFound
	}
	switch e.State {
	case Running:
		return nil, ErrRunning
	case Unknown:
		return nil, ErrUnknown
	case Failed:
		return nil, e.Failure
	case Completed:
		if e.Sealed == nil {
			return nil, errors.New("missing receipt")
		}
		box, err := s.receiptCipher()
		if err != nil {
			return nil, err
		}
		doc := *e.Sealed
		doc.Body, err = box.Open(nil, nil, doc.Body, associatedData(key, doc))
		if err != nil {
			return nil, errors.New("invalid receipt")
		}
		return &doc, nil
	default:
		return nil, ErrUnknown
	}
}

func (l Ledger) Complete(ctx context.Context, p Permit, result Document) error {
	if result.Version < 1 || result.Version > 32767 || len(result.Body) == 0 || len(result.Body) > 250000 || result.CommonKey == [32]byte{} {
		return errors.New("invalid result document")
	}
	box, err := p.request.Session.receiptCipher()
	if err != nil {
		return err
	}
	result.Body = box.Seal(nil, nil, result.Body, associatedData(p.request.Key, result))
	return l.finish(ctx, p, Completed, "", &result)
}

func (l Ledger) Fail(ctx context.Context, p Permit, reason Problem, uncertain bool) error {
	if reason == "" {
		return errors.New("missing failure code")
	}
	if uncertain {
		return l.finish(ctx, p, Unknown, ErrUnknown, nil)
	}
	return l.finish(ctx, p, Failed, reason, nil)
}

func (l Ledger) finish(ctx context.Context, p Permit, state State, reason Problem, doc *Document) error {
	r := p.request
	if p.started.IsZero() {
		return ErrUnknown
	}
	var debit domain.Debit
	err := l.Store.Update(ctx, r.Session.Owner(), r.Key, func(g Locked) (*Change, error) {
		e := g.Prior
		if e == nil || e.State != Running || !e.Started.Equal(p.started) || e.Kind != r.Kind || e.Fingerprint != r.Fingerprint {
			return nil, ErrUnknown
		}
		b := g.Balance
		if state == Completed && r.Kind == Check {
			var err error
			b, debit, err = b.Spend()
			if err != nil {
				return nil, err
			}
		}
		next := *e
		next.State, next.Failure, next.Debit, next.Sealed = state, reason, debit, doc
		return &Change{Operation: next, Balance: b}, nil
	})
	if err == nil && debit != "" {
		tracking.Record(ctx, tracking.Debit{Demo: debit == domain.PackDebit})
	}
	return err
}
