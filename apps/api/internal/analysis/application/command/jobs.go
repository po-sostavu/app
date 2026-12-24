package command

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	tracking "github.com/po-sostavu/app/apps/api/internal/tracking/application"
)

const (
	ErrLabel       Problem = "unreadable_label"
	ErrAnalysis    Problem = "analysis_invalid"
	ErrProvider    Problem = "provider_unavailable"
	ErrProcessing  Problem = "processing_failed"
	ErrUnsupported Problem = "common_unavailable"
)

// Submission transfers ownership of Photo to Submit, including on failure.
// A recalculation takes a receipt key instead of a photo.
type Submission struct {
	Session Session
	Key     string
	Profile domain.Profile
	Photo   Photo
	Digest  [32]byte
	Source  string
}

type Jobs struct {
	ledger   Ledger
	reader   Recognizer
	personal Personal
	capacity Capacity

	root     context.Context
	cancel   context.CancelFunc
	mu       sync.Mutex
	stopping bool
	active   int
	drained  chan struct{}
}

func NewJobs(ledger Ledger, reader Recognizer, personal Personal, capacity Capacity) *Jobs {
	ctx, cancel := context.WithCancel(context.Background())
	return &Jobs{ledger: ledger, reader: reader, personal: personal, capacity: capacity, root: ctx, cancel: cancel, drained: make(chan struct{})}
}

// Submit returns a replay, an error, or (nil,nil) for a newly admitted job.
// A replay is available even when both local workers are occupied.
func (j *Jobs) Submit(ctx context.Context, in Submission) (*Result, error) {
	handedOff := false
	defer func() {
		if !handedOff {
			in.Photo.Clear()
		}
	}()
	profile, err := in.Profile.Validated()
	if err != nil {
		return nil, err
	}
	kind, op := Check, tracking.Check
	if in.Source != "" {
		if !ValidKey(in.Source) || in.Key == in.Source {
			return nil, ErrInvalidKey
		}
		if len(in.Photo.JPEG()) != 0 || in.Digest != [32]byte{} {
			return nil, ErrPhoto
		}
		kind, op = Recalculate, tracking.Recalculate
	} else if len(in.Photo.JPEG()) == 0 || in.Digest == [32]byte{} {
		return nil, ErrPhoto
	}
	// No strings or buffers owned by the HTTP request outlive its handler.
	in.Key, in.Source = strings.Clone(in.Key), strings.Clone(in.Source)
	profile.Preferences = strings.Clone(profile.Preferences)
	in.Profile = profile
	fingerprint := in.Session.Fingerprint([]byte(kind), []byte(profile.Preferences), []byte(profile.PriceKey()), in.Digest[:], []byte(in.Source))
	permit, replay, err := j.ledger.Begin(ctx, Request{Session: in.Session, Key: in.Key, Kind: kind, Fingerprint: fingerprint})
	if err != nil {
		return nil, err
	}
	if replay != nil {
		return resultOf(replay)
	}
	work := tracking.StartFor(j.root, j.ledger.Events, op, in.Session.AnalyticsID())
	tracking.Record(work, tracking.Started{})
	if !j.admit() {
		return nil, j.reject(work, permit, ErrCapacity)
	}
	handedOff = true
	go j.run(work, permit, in)
	return nil, nil
}

func (j *Jobs) Get(ctx context.Context, s Session, key string) (*Result, error) {
	doc, err := j.ledger.Result(ctx, s, key)
	if err != nil {
		return nil, err
	}
	return resultOf(doc)
}

func resultOf(doc *Document) (*Result, error) {
	r, err := decodeResult(doc)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (j *Jobs) admit() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.stopping || j.active >= 2 {
		return false
	}
	j.active++
	return true
}

func (j *Jobs) leave() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.active--
	if j.stopping && j.active == 0 {
		close(j.drained)
	}
}

// Shutdown runs after closing the HTTP listener. Cancel paid work only after
// the grace period, then allow time for a final short database write.
func (j *Jobs) Shutdown(grace time.Duration) error {
	j.mu.Lock()
	if !j.stopping {
		j.stopping = true
		if j.active == 0 {
			close(j.drained)
		}
	}
	j.mu.Unlock()
	select {
	case <-j.drained:
		j.cancel()
		return nil
	case <-time.After(grace):
		j.cancel()
	}
	select {
	case <-j.drained:
		return nil
	case <-time.After(5 * time.Second):
		return context.DeadlineExceeded
	}
}

func (j *Jobs) run(ctx context.Context, p Permit, in Submission) {
	defer j.leave()
	defer in.Photo.Clear()
	ctx, cancel := context.WithTimeout(ctx, 105*time.Second)
	defer cancel()
	defer func() {
		if recover() != nil {
			// No stack trace or error value can include customer or provider data.
			_ = j.reject(ctx, p, ErrInterrupted)
		}
	}()
	doc, err := j.process(ctx, p.request.Kind, &in)
	if err != nil {
		_ = j.reject(ctx, p, err)
		return
	}
	if err = j.ledger.Complete(ctx, p, doc); err != nil && !j.confirmed(ctx, p) {
		// Commit may have succeeded despite a lost acknowledgement. The guarded
		// transition cannot overwrite a committed receipt or spend the balance again.
		_ = j.reject(ctx, p, ErrInterrupted)
		return
	}
	tracking.Record(ctx, tracking.Finished{Outcome: tracking.Success})
}

// A failed Commit can mean that the transaction succeeded but its response
// was lost. Read the matching execution once. Never rerun the model.
func (j *Jobs) confirmed(ctx context.Context, p Permit) bool {
	read, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r := p.request
	e, err := j.ledger.Store.Lookup(read, r.Session.Owner(), r.Key)
	if err != nil || e.State != domain.Completed || e.Fingerprint != r.Fingerprint || !e.Started.Equal(p.operation.Started) {
		return false
	}
	if _, err = openResult(r.Session, r.Key, e); err != nil {
		return false
	}
	if e.Debit != "" {
		tracking.Record(ctx, tracking.Debit{Demo: e.Debit == domain.PackDebit})
	}
	return true
}

func (j *Jobs) process(ctx context.Context, kind Kind, in *Submission) (Document, error) {
	var label domain.Label
	if kind == Recalculate {
		doc, err := j.ledger.Result(ctx, in.Session, in.Source)
		if err != nil {
			var failure Problem
			if errors.As(err, &failure) {
				return Document{}, ErrNotFound
			}
			return Document{}, err
		}
		prev, err := decodeResult(doc)
		if err != nil {
			return Document{}, err
		}
		label, err = domain.ReadTranscription(prev.Label, prev.PartialLabel)
		for _, note := range prev.Packaging {
			label.Claims = append(label.Claims, note.Claim)
		}
		if err != nil || doc.CommonKey != label.CommonKey() {
			return Document{}, ErrCommonMissing
		}
		if label.Partial {
			common, err := j.personal.Shared.existing(ctx, label)
			if err != nil {
				return Document{}, err
			}
			return snapshot(label, assessFragment(in.Profile, common))
		}
	}
	ticket, err := j.capacity.Acquire(ctx, kind)
	if err != nil {
		return Document{}, err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = j.capacity.Return(cleanup, ticket) // An unreturned lease expires in PostgreSQL.
	}()

	var report Comparison
	if kind == Recalculate {
		report, err = j.personal.Reassess(ctx, in.Profile, label.Ingredients)
	} else {
		label, err = j.reader.Recognize(ctx, in.Photo)
		in.Photo.Clear()
		if err != nil {
			return Document{}, err
		}
		common, e := j.personal.Shared.Resolve(ctx, label)
		if e != nil {
			return Document{}, e
		}
		if label.Partial {
			return snapshot(label, assessFragment(in.Profile, common))
		}
		report, err = j.personal.Assess(ctx, in.Profile, common)
	}
	if err != nil {
		return Document{}, err
	}
	return snapshot(label, report)
}

func (j *Jobs) reject(ctx context.Context, p Permit, err error) error {
	code, outcome := failureOf(err)
	cleanup, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if saveErr := j.ledger.Fail(cleanup, p, code, code == ErrUnknown); saveErr != nil {
		code, outcome = ErrUnknown, tracking.UnknownOutcome
	}
	tracking.Record(ctx, tracking.Finished{Outcome: outcome})
	return code
}

func failureOf(err error) (Problem, tracking.Outcome) {
	switch {
	case Uncertain(err):
		return ErrUnknown, ProviderOutcome(err)
	case errors.Is(err, domain.ErrUnreadable):
		return ErrLabel, tracking.Unreadable
	case errors.Is(err, ErrInvalidOutput), errors.Is(err, ErrIncomplete):
		return ErrAnalysis, tracking.InvalidOutput
	case errors.Is(err, ErrThrottled), errors.Is(err, ErrCapacity):
		return ErrCapacity, tracking.Busy
	case errors.Is(err, ErrUnavailable), errors.Is(err, ErrRefused):
		return ErrProvider, ProviderOutcome(err)
	case errors.Is(err, ErrNotFound):
		return ErrNotFound, tracking.InvalidInput
	case errors.Is(err, ErrCommonMissing), errors.Is(err, ErrInvalidCache):
		return ErrUnsupported, tracking.InvalidInput
	default:
		return ErrProcessing, tracking.DatabaseUnavailable
	}
}
