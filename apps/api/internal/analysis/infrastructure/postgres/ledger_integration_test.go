//go:build integration

package postgres

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	"github.com/po-sostavu/app/apps/api/internal/platform/config"
	"github.com/po-sostavu/app/apps/api/internal/platform/postgres"
)

func testStore(t *testing.T) Ledger {
	t.Helper()
	if os.Getenv("POSOSTAVU_TEST_DB") != "1" {
		t.Fatal("use isolated database")
	}
	cfg, err := config.LoadDatabase(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	db, err := postgres.Open(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return Ledger{DB: db, Timeout: 3 * time.Second}
}

func createMember(t *testing.T, l Ledger, free int) command.Session {
	t.Helper()
	api := command.Ledger{Store: l}
	s, b, err := api.Open(t.Context(), command.Session{})
	if err != nil || !b.Guest || b.Free != 10 || b.Paid != 0 {
		t.Fatalf("open: %v", err)
	}
	id := s.Owner()
	t.Cleanup(func() { _, _ = l.DB.Exec("DELETE FROM analysis_guest WHERE guest_hash=$1", id[:]) })
	profiles := command.Profiles{Store: l, Identity: command.DemoIdentity{}}
	login, err := profiles.Change(t.Context(), s, request(s, 200).Key, command.ProfileChange{Action: "login", Provider: "vk"})
	if err != nil {
		t.Fatal(err)
	}
	s = login.Session
	member := s.Owner()
	t.Cleanup(func() { _, _ = l.DB.Exec("DELETE FROM analysis_guest WHERE guest_hash=$1", member[:]) })
	if _, err = l.DB.Exec("UPDATE analysis_guest SET free_remaining=$2 WHERE guest_hash=$1", member[:], free); err != nil {
		t.Fatal(err)
	}
	if same, b, err := api.Open(t.Context(), s); err != nil || same != s || b.Guest || b.Free != free {
		t.Fatalf("existing guest: %v", err)
	}
	return s
}

func request(s command.Session, n int) command.Request {
	return command.Request{Session: s, Key: fmt.Sprintf("00000000-0000-4000-8000-%012d", n), Kind: command.Check, Fingerprint: s.Fingerprint([]byte{byte(n)})}
}

func simultaneous(fn func(int) error) [2]error {
	var done sync.WaitGroup
	var errs [2]error
	gate := make(chan struct{})
	for i := range 2 {
		done.Go(func() { <-gate; errs[i] = fn(i) })
	}
	close(gate)
	done.Wait()
	return errs
}

func receiptFixture(t *testing.T, db Ledger) command.Document {
	t.Helper()
	cache, label, doc := sampleCommon(t, db)
	key := domain.CommonKey(label.Ingredients)
	id, err := cache.TryClaim(t.Context(), key)
	if err != nil {
		t.Fatal(err)
	}
	if err = cache.Publish(t.Context(), key, id, doc); err != nil {
		t.Fatal(err)
	}
	return command.Document{Version: 1, CommonKey: key, Body: []byte(`{"test":true}`)}
}

func TestLastUnitAndReplayAcrossPools(t *testing.T) {
	ctx := t.Context()
	a, b := testStore(t), testStore(t)
	fixture := receiptFixture(t, a)
	s := createMember(t, a, 1)
	services := [2]command.Ledger{{Store: a}, {Store: b}}
	var permits [2]command.Permit
	errs := simultaneous(func(i int) error {
		permit, _, err := services[i].Begin(ctx, request(s, i))
		permits[i] = permit
		return err
	})
	winner := 0
	if errs[0] != nil {
		winner = 1
	}
	if errs[winner] != nil || !errors.Is(errs[1-winner], command.ErrBusy) {
		t.Fatalf("last unit: %v", errs)
	}
	peer := services[1-winner]
	req := request(s, winner)
	if _, _, err := peer.Begin(ctx, req); !errors.Is(err, command.ErrRunning) {
		t.Fatalf("duplicate: %v", err)
	}
	if a.DB.Stats().InUse+b.DB.Stats().InUse != 0 {
		t.Error("connection held by worker")
	}
	errs = simultaneous(func(i int) error { return services[i].Complete(ctx, permits[winner], fixture) })
	if (errs[0] == nil) == (errs[1] == nil) {
		t.Fatalf("double completion: %v", errs)
	}
	entry, err := b.Lookup(ctx, s.Owner(), req.Key)
	if err != nil || entry.Sealed == nil || bytes.Contains(entry.Sealed.Body, fixture.Body) || entry.Debit != domain.Free {
		t.Fatal("invalid protected receipt")
	}
	if _, doc, err := peer.Begin(ctx, req); err != nil || doc == nil || string(doc.Body) != string(fixture.Body) {
		t.Fatalf("replay: %v", err)
	}
	req.Fingerprint = s.Fingerprint([]byte("different"))
	if _, _, err := peer.Begin(ctx, req); !errors.Is(err, command.ErrKeyConflict) {
		t.Errorf("changed input: %v", err)
	}
	if _, err := peer.Result(ctx, createMember(t, a, 10), req.Key); !errors.Is(err, command.ErrNotFound) {
		t.Errorf("other owner: %v", err)
	}
	if _, _, err := peer.Begin(ctx, request(s, 7)); !errors.Is(err, command.ErrNoChecks) {
		t.Errorf("negative limit: %v", err)
	}
	if balance, err := peer.Limits(ctx, s); err != nil || !balance.Empty() {
		t.Fatalf("unexpected balance: %v", err)
	}
	recalc := request(s, 9)
	recalc.Kind = command.Recalculate
	p, _, err := peer.Begin(ctx, recalc)
	if err != nil {
		t.Fatal(err)
	}
	if err = peer.Complete(ctx, p, fixture); err != nil {
		t.Fatal(err)
	}
	if balance, err := peer.Limits(ctx, s); err != nil || !balance.Empty() {
		t.Fatal("recalculation charged")
	}
}

func TestDemoAcrossPools(t *testing.T) {
	ctx := t.Context()
	a, b := testStore(t), testStore(t)
	fixture := receiptFixture(t, a)
	services := [2]command.Ledger{{Store: a}, {Store: b}}
	s := createMember(t, a, 0)
	errs := simultaneous(func(i int) error {
		_, err := services[i].Activate(ctx, s, request(s, i).Key)
		return err
	})
	winner := 0
	if errs[0] != nil {
		winner = 1
	}
	if errs[winner] != nil || !errors.Is(errs[1-winner], command.ErrRemaining) {
		t.Fatalf("double activation: %v", errs)
	}
	p, _, err := services[0].Begin(ctx, request(s, 7))
	if err != nil {
		t.Fatal(err)
	}
	if err = services[0].Complete(ctx, p, fixture); err != nil {
		t.Fatal(err)
	}
	if snap, err := services[1-winner].Activate(ctx, s, request(s, winner).Key); err != nil || snap.Paid != 20 {
		t.Fatalf("activation replay: %v", err)
	}
	if remaining, err := services[1].Limits(ctx, s); err != nil || remaining.Paid != 19 {
		t.Fatal("balance reset on replay")
	}
	owner := s.Owner()
	if _, err = a.DB.Exec("UPDATE analysis_guest SET free_month=free_month-interval '1 month' WHERE guest_hash=$1", owner[:]); err != nil {
		t.Fatal(err)
	}
	if next, err := services[1].Limits(ctx, s); err != nil || next.Free != domain.MonthlyChecks || next.Paid != 19 {
		t.Fatal("demo not carried over")
	}
}

type invalidWrite struct{ Ledger }

func (l invalidWrite) Update(ctx context.Context, id command.Owner, key string, w command.Write) (command.Commit, error) {
	if w.Sealed != nil {
		corrupted := *w.Sealed
		corrupted.Version = 0
		w.Sealed = &corrupted
	}
	return l.Ledger.Update(ctx, id, key, w)
}

func TestReceiptFailureRollsBackDebit(t *testing.T) {
	ctx := t.Context()
	db := testStore(t)
	fixture := receiptFixture(t, db)
	api := command.Ledger{Store: db}
	s := createMember(t, db, 1)
	req := request(s, 5)
	p, _, err := api.Begin(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	broken := command.Ledger{Store: invalidWrite{db}}
	if err = broken.Complete(ctx, p, fixture); err == nil {
		t.Fatal("expected receipt constraint failure")
	}
	if _, err = api.Result(ctx, s, req.Key); !errors.Is(err, command.ErrRunning) {
		t.Fatalf("false success: %v", err)
	}
	if err = api.Fail(ctx, p, "provider_failed", true); err != nil {
		t.Fatal(err)
	}
	if _, _, err = api.Begin(ctx, req); !errors.Is(err, command.ErrUnknown) {
		t.Fatalf("blind retry: %v", err)
	}
	if balance, err := api.Limits(ctx, s); err != nil || balance.Free != 1 {
		t.Fatal("charged on failure")
	}
}

func TestInterruptedAttempt(t *testing.T) {
	ctx := t.Context()
	db := testStore(t)
	api := command.Ledger{Store: db}
	s := createMember(t, db, 1)
	owner := s.Owner()
	req := request(s, 1)
	_, err := db.DB.ExecContext(ctx, `INSERT INTO analysis_operation (guest_hash,request_key,kind,input_hash,started_at,state)
 VALUES ($1,$2,'check',$3,now()-interval '3 minutes','running')`, owner[:], req.Key, req.Fingerprint[:])
	if err != nil {
		t.Fatal(err)
	}
	if _, err = api.Result(ctx, s, req.Key); !errors.Is(err, command.ErrUnknown) {
		t.Fatalf("stale claim: %v", err)
	}
	if _, _, err = api.Begin(ctx, req); !errors.Is(err, command.ErrUnknown) {
		t.Fatalf("replayed after crash: %v", err)
	}
	p, _, err := api.Begin(ctx, request(s, 2))
	if err != nil {
		t.Fatal(err)
	}
	if err = api.Fail(ctx, p, "image_unreadable", false); err != nil {
		t.Fatal(err)
	}
	if _, _, err = api.Begin(ctx, request(s, 2)); !errors.Is(err, command.Problem("image_unreadable")) {
		t.Fatal("failed replay")
	}
	if err = db.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	if b, err := api.Limits(ctx, s); err != nil || b.Free != 1 {
		t.Fatal("crash charged")
	}
}

func TestOperationUsesOneDatabaseInstant(t *testing.T) {
	ctx := t.Context()
	db := testStore(t)
	s := createMember(t, db, 1)
	req := request(s, 2)
	id := s.Owner()
	var start time.Time
	err := db.DB.QueryRowContext(ctx, `INSERT INTO analysis_operation (guest_hash,request_key,kind,input_hash,started_at,state)
        VALUES ($1,$2,'check',$3,clock_timestamp(),'running') RETURNING started_at`, id[:], req.Key, req.Fingerprint[:]).Scan(&start)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		age     time.Duration
		want    domain.State
		problem error
	}{
		{domain.ReservationLifetime - time.Microsecond, domain.Running, nil},
		{domain.ReservationLifetime, domain.Unknown, nil},
		{command.ReceiptLifetime - time.Microsecond, domain.Unknown, nil},
		{command.ReceiptLifetime, "", command.ErrNotFound},
	} {
		now := start.Add(test.age)
		op, err := lookup(ctx, db.DB, id, req.Key, &now)
		if !errors.Is(err, test.problem) || op.State != test.want {
			t.Errorf("at %v: state %q, err %v", test.age, op.State, err)
		}
	}
}

func TestReceiptExpiry(t *testing.T) {
	ctx := t.Context()
	db := testStore(t)
	api := command.Ledger{Store: db}
	s := createMember(t, db, 0)
	owner := s.Owner()
	req := request(s, 7)
	_, err := db.DB.ExecContext(ctx, `INSERT INTO analysis_operation (guest_hash,request_key,kind,input_hash,started_at,state,failure)
 VALUES ($1,$2,'check',$3,now()-interval '25 hours','failed','image_unreadable')`, owner[:], req.Key, req.Fingerprint[:])
	if err != nil {
		t.Fatal(err)
	}
	if _, err = api.Result(ctx, s, req.Key); !errors.Is(err, command.ErrNotFound) {
		t.Fatalf("expired result available: %v", err)
	}
	if err = db.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = db.DB.Get(&count, "SELECT count(*) FROM analysis_operation WHERE guest_hash=$1", owner[:]); err != nil || count != 0 {
		t.Fatal("did not remove expired result")
	}
	errs := simultaneous(func(int) error {
		result, err := api.Activate(ctx, s, req.Key)
		if err == nil && result.Paid != 20 {
			return errors.New("wrong snapshot")
		}
		return err
	})
	if errs[0] != nil || errs[1] != nil {
		t.Fatal("same key activation failed")
	}
	if err = db.DB.Get(&count, "SELECT count(*) FROM analysis_operation WHERE guest_hash=$1", owner[:]); err != nil || count != 1 {
		t.Fatal("activation was not idempotent")
	}
}

func TestConcurrentLoginAndSessionRevocation(t *testing.T) {
	a, b := testStore(t), testStore(t)
	ctx := t.Context()
	s, _, err := (command.Ledger{Store: a}).Open(ctx, command.Session{})
	if err != nil {
		t.Fatal(err)
	}
	cleanup := func(session command.Session) {
		id := session.Owner()
		t.Cleanup(func() { _, _ = a.DB.Exec("DELETE FROM analysis_guest WHERE guest_hash=$1", id[:]) })
	}
	cleanup(s)
	type outcome struct {
		reply command.ProfileReply
		err   error
	}
	done := make(chan outcome, 2)
	start := make(chan struct{})
	input := command.ProfileChange{Action: "login", Provider: "vk"}
	key := request(s, 10).Key
	for _, db := range []Ledger{a, b} {
		go func() {
			<-start
			p := command.Profiles{Store: db, Identity: command.DemoIdentity{}}
			reply, err := p.Change(ctx, s, key, input)
			done <- outcome{reply, err}
		}()
	}
	close(start)
	first, second := <-done, <-done
	if first.err != nil || second.err != nil || first.reply.Session == (command.Session{}) || first.reply.Session != second.reply.Session || first.reply.Profile.Revision != second.reply.Profile.Revision {
		t.Fatalf("concurrent retry failed: %v, %v", first.err, second.err)
	}
	user := first.reply.Session
	cleanup(user)
	p := command.Profiles{Store: b, Identity: command.DemoIdentity{}}
	if _, err := p.Change(ctx, s, request(s, 11).Key, input); err != command.ErrSession {
		t.Fatalf("other login accepted on retired session: %v", err)
	}
	guest, err := p.Change(ctx, user, request(user, 12).Key, command.ProfileChange{Action: "logout", Revision: first.reply.Profile.Revision})
	if err != nil {
		t.Fatal(err)
	}
	cleanup(guest.Session)
	if _, err := p.Change(ctx, s, key, input); err != command.ErrSession {
		t.Fatalf("replay restored signed out user: %v", err)
	}
	if _, err := a.Balance(ctx, user.Owner()); err != command.ErrSession {
		t.Fatalf("old user still active: %v", err)
	}
	if _, err := p.Read(ctx, user); err != command.ErrSession {
		t.Fatalf("retired profile still visible: %v", err)
	}
}
