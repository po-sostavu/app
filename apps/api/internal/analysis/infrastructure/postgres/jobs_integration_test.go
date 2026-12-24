//go:build integration

package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"sync/atomic"
	"testing"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	"github.com/po-sostavu/app/apps/api/internal/catalog/application/query"
	tracking "github.com/po-sostavu/app/apps/api/internal/tracking/application"
)

type testReader func(context.Context) (domain.Label, error)

func (f testReader) Recognize(ctx context.Context, _ command.Photo) (domain.Label, error) {
	return f(ctx)
}

type testServices struct {
	calls, debits, started, finished, slots atomic.Int32
}

func (s *testServices) Acquire(context.Context, command.Kind) (string, error) {
	s.slots.Add(1)
	return "ticket", nil
}
func (s *testServices) Return(context.Context, string) error                   { s.slots.Add(-1); return nil }
func (s *testServices) Cards(context.Context, time.Time) ([]query.Card, error) { return nil, nil }
func (s *testServices) Observe(_ context.Context, e tracking.Event) {
	switch e.Detail.(type) {
	case tracking.Started:
		s.started.Add(1)
	case tracking.Finished:
		s.finished.Add(1)
	case tracking.Debit:
		s.debits.Add(1)
	}
}
func (s *testServices) Evaluate(_ context.Context, in command.Evaluation) (command.Opinion, error) {
	s.calls.Add(1)
	a := domain.Assessment{Verdict: domain.Unsuitable, Limitations: []string{}, Reasons: []domain.Argument{
		{Reason: "Отдушка не соответствует вашему запросу.", Basis: domain.Listed, Fact: "Parfum"},
	}}
	if in.Preferences == "Нужен глицерин" {
		a.Verdict = domain.Suitable
		a.Reasons[0] = domain.Argument{Reason: "В составе есть нужный вам глицерин.", Basis: domain.Listed, Fact: "Glycerin"}
	}
	return command.Opinion{Assessment: a, Matches: []query.Match{}}, nil
}

func upload(t *testing.T, s command.Session) command.Submission {
	t.Helper()
	var b bytes.Buffer
	img := image.NewGray(image.Rect(0, 0, 500, 240))
	for y := range 150 {
		img.SetGray(0, y, color.Gray{Y: 255})
	}
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	photo, err := new(command.PhotoReader).Read("image/jpeg", b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return command.Submission{Session: s, Key: request(s, 0).Key, Photo: photo, Digest: sha256.Sum256(b.Bytes()), Profile: domain.Profile{Preferences: "Без отдушек"}}
}

// Lose the acknowledgement only after the actual deposit of the receipt.
type lostCommit struct{ Ledger }

func (l lostCommit) Update(ctx context.Context, o command.Owner, k string, w command.Write) (command.Commit, error) {
	commit, err := l.Ledger.Update(ctx, o, k, w)
	if err == nil && commit.Operation.State == domain.Completed {
		return command.Commit{}, context.DeadlineExceeded
	}
	return commit, err
}

func TestSubmitRecoverAndReassess(t *testing.T) {
	a, b := testStore(t), testStore(t)
	cache, label, doc := sampleCommon(t, a)
	guest := createMember(t, a, 1)
	other := createMember(t, b, 1)
	services := new(testServices)
	entered, resume := make(chan struct{}), make(chan struct{})
	reader := testReader(func(ctx context.Context) (domain.Label, error) {
		close(entered)
		select {
		case <-resume:
			return label, nil
		case <-ctx.Done():
			return domain.Label{}, ctx.Err()
		}
	})
	personal := command.Personal{Catalog: query.Catalog{Source: services}, Model: services, Shared: command.Shared{Store: cache, Model: explainFunc(func(context.Context, []string) (domain.Common, error) { return doc, nil })}}
	first := command.NewJobs(command.Ledger{Store: lostCommit{a}, Events: services}, reader, personal, services)
	peer := command.NewJobs(command.Ledger{Store: b, Events: services}, nil, command.Personal{Catalog: query.Catalog{Source: services}, Model: services, Shared: command.Shared{Store: Common(b)}}, services)
	t.Cleanup(func() { _ = first.Shutdown(0); _ = peer.Shutdown(0) })
	input := upload(t, guest)
	ctx, disconnect := context.WithCancel(t.Context())
	replay, err := first.Submit(ctx, input)
	disconnect()
	if err != nil || replay != nil {
		t.Fatal("admission", err)
	}
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("OCR never started")
	}
	ctx = t.Context()
	if _, err = peer.Submit(ctx, upload(t, guest)); !errors.Is(err, command.ErrRunning) {
		t.Fatal("duplicate", err)
	}
	if _, err = peer.Get(ctx, other, input.Key); !errors.Is(err, command.ErrNotFound) {
		t.Fatal("isolation", err)
	}
	close(resume)
	if err = first.Shutdown(4 * time.Second); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(input.Photo.JPEG(), make([]byte, len(input.Photo.JPEG()))) {
		t.Error("pixels retained")
	}
	result, err := peer.Submit(ctx, upload(t, guest))
	if err != nil || result == nil || result.Verdict != domain.Unsuitable || result.Label != label.Text {
		t.Fatal("lost response", err)
	}
	updated := command.Submission{Session: guest, Key: request(guest, 1).Key, Profile: domain.Profile{Preferences: "Нужен глицерин"}, Source: input.Key}
	if _, err = peer.Submit(ctx, updated); err != nil {
		t.Fatal(err)
	}
	if err = peer.Shutdown(4 * time.Second); err != nil {
		t.Fatal(err)
	}
	result, err = first.Get(ctx, guest, updated.Key)
	if err != nil || result.Verdict != domain.Suitable || result.Label != label.Text {
		t.Fatal("reassessment", err)
	}
	balance, err := b.Balance(ctx, guest.Owner())
	if err != nil || balance.Free != 0 || services.debits.Load() != 1 || services.calls.Load() != 2 || services.slots.Load() != 0 || services.started.Load() != 2 || services.finished.Load() != 2 {
		t.Fatal("extra effect", err)
	}
}

func TestFragmentRecalculationPreservesWarningAndClaims(t *testing.T) {
	db := testStore(t)
	cache, label, common := sampleCommon(t, db)
	label.Partial = true
	label.Claims = []string{"Без отдушки"}
	guest := createMember(t, db, 1)
	services := new(testServices)
	ledger := command.Ledger{Store: db, Events: services}
	reader := testReader(func(context.Context) (domain.Label, error) { return label, nil })
	personal := command.Personal{Shared: command.Shared{Store: cache, Model: explainFunc(func(context.Context, []string) (domain.Common, error) {
		return common, nil
	})}}
	ctx := t.Context()
	first := command.NewJobs(ledger, reader, personal, services)
	input := upload(t, guest)
	if _, err := first.Submit(ctx, input); err != nil {
		t.Fatal(err)
	}
	if err := first.Shutdown(4 * time.Second); err != nil {
		t.Fatal(err)
	}
	result, err := first.Get(ctx, guest, input.Key)
	if err != nil || result.Verdict != domain.Unsuitable || !result.PartialLabel {
		t.Fatal("missing visible conflict", err)
	}
	peer := command.NewJobs(ledger, nil, command.Personal{Shared: command.Shared{Store: cache}}, services)
	next := command.Submission{Session: guest, Key: request(guest, 1).Key, Profile: domain.Profile{Preferences: "Без SLS"}, Source: input.Key}
	if _, err = peer.Submit(ctx, next); err != nil {
		t.Fatal(err)
	}
	if err = peer.Shutdown(4 * time.Second); err != nil {
		t.Fatal(err)
	}
	got, err := peer.Get(ctx, guest, next.Key)
	if err != nil || got.Verdict != domain.Unclear || !got.PartialLabel || len(got.Packaging) != 1 ||
		got.Packaging[0] != result.Packaging[0] || services.debits.Load() != 1 {
		t.Fatal("lost fragment context or duplicate debit", err)
	}
}

func TestRejectedJobCannotRestart(t *testing.T) {
	db := testStore(t)
	for _, tc := range []struct {
		name  string
		cause error
		want  command.Problem
	}{
		{"unreadable", domain.ErrUnreadable, command.ErrLabel},
		{"failure", command.ErrUnavailable, command.ErrProvider},
		{"internal", errors.New("test dependency"), command.Problem("processing_failed")},
		{"timeout", context.DeadlineExceeded, command.ErrUnknown},
		{"shutdown", nil, command.ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			guest := createMember(t, db, 1)
			services := new(testServices)
			entered := make(chan struct{})
			reader := testReader(func(ctx context.Context) (domain.Label, error) {
				close(entered)
				if tc.cause == nil {
					<-ctx.Done()
					return domain.Label{}, ctx.Err()
				}
				return domain.Label{}, tc.cause
			})
			jobs := command.NewJobs(command.Ledger{Store: db, Events: services}, reader, command.Personal{}, services)
			ctx := t.Context()
			if _, err := jobs.Submit(ctx, upload(t, guest)); err != nil {
				t.Fatal(err)
			}
			select {
			case <-entered:
			case <-time.After(5 * time.Second):
				t.Fatal("OCR never started")
			}
			if err := jobs.Shutdown(0); err != nil {
				t.Fatal(err)
			}
			if _, err := jobs.Get(ctx, guest, request(guest, 0).Key); !errors.Is(err, tc.want) {
				t.Fatal("wrong status", err)
			}
			if _, err := jobs.Submit(ctx, upload(t, guest)); !errors.Is(err, tc.want) {
				t.Fatal("unconfirmed replay", err)
			}
			b, err := db.Balance(ctx, guest.Owner())
			if err != nil || b.Free != 1 || services.slots.Load() != 0 || services.debits.Load() != 0 || services.started.Load() != 1 || services.finished.Load() != 1 {
				t.Fatal("charged failure", err)
			}
		})
	}
}
