package command

import (
	"context"
	"encoding/binary"
	"errors"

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
	request   Request
	operation domain.Operation
}

// Begin returns either an exclusive permit or the completed response to replay.
func (l Ledger) Begin(ctx context.Context, r Request) (Permit, *Document, error) {
	if r.Session == (Session{}) {
		return Permit{}, nil, ErrSession
	}
	if !ValidKey(r.Key) {
		return Permit{}, nil, ErrInvalidKey
	}
	change, err := l.Store.Update(ctx, r.Session.Owner(), r.Key, Write{Decide: func(a domain.Account) (domain.Posting, error) {
		return a.Reserve(r.Kind, r.Fingerprint)
	}})
	if err != nil {
		return Permit{}, nil, err
	}
	if change.Replay {
		replay, err := openResult(r.Session, r.Key, Entry{Operation: change.Operation, Sealed: change.Sealed})
		return Permit{}, replay, err
	}
	if change.Operation.Failure != "" {
		tracking.Record(tracking.StartFor(ctx, l.Events, tracking.Check, r.Session.AnalyticsID()), tracking.Finished{Outcome: tracking.LimitReached})
		return Permit{}, nil, change.Operation.Failure
	}
	return Permit{request: r, operation: change.Operation}, nil, nil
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
	if e.Kind == domain.Activate {
		return nil, ErrNotFound
	}
	switch e.State {
	case domain.Running:
		return nil, ErrRunning
	case domain.Unknown:
		return nil, ErrUnknown
	case domain.Failed:
		return nil, e.Failure
	case domain.Completed:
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
	return l.finish(ctx, p, "", &result)
}

func (l Ledger) Fail(ctx context.Context, p Permit, reason Problem, uncertain bool) error {
	if reason == "" {
		return errors.New("missing failure code")
	}
	if uncertain {
		reason = ErrUnknown
	}
	return l.finish(ctx, p, reason, nil)
}

func (l Ledger) finish(ctx context.Context, p Permit, reason Problem, doc *Document) error {
	r := p.request
	if p.operation.Started.IsZero() {
		return ErrUnknown
	}
	posted, err := l.Store.Update(ctx, r.Session.Owner(), r.Key, Write{
		Decide: func(a domain.Account) (domain.Posting, error) {
			return a.Settle(p.operation, reason)
		},
		Sealed: doc,
	})
	if err == nil && posted.Operation.Debit != "" {
		tracking.Record(ctx, tracking.Debit{Demo: posted.Operation.Debit == domain.PackDebit})
	}
	return err
}
