package domain

import "time"

type Problem string

func (p Problem) Error() string { return string(p) }

const (
	KeyConflict         Problem = "key_conflict"
	Busy                Problem = "operation_busy"
	Uncertain           Problem = "unknown_outcome"
	NoChecks            Problem = "limit_exhausted"
	ChecksRemaining     Problem = "balance_remaining"
	ReservationLifetime         = 2 * time.Minute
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

// Operation identifies one attempt within the guest's request key.
// The time distinguishes an expired attempt from a later reuse of that key.
type Operation struct {
	Kind        Kind
	Fingerprint [32]byte
	Started     time.Time
	State       State
	Failure     Problem
	Debit       Debit
}

func (op Operation) At(now time.Time) Operation {
	if op.State == Running && !now.Before(op.Started.Add(ReservationLifetime)) {
		op.State, op.Failure = Unknown, Uncertain
	}
	return op
}

// Account covers the balance and the requested operation of one guest.
// Other operations only matter when one of them is still running.
type Account struct {
	now     time.Time
	balance Balance
	prior   Operation
	exists  bool
	busy    bool
}

func RestoreAccount(now time.Time, balance Balance, prior *Operation, busy bool) Account {
	a := Account{now: now, balance: balance.At(now), busy: busy}
	if prior != nil {
		a.prior, a.exists = prior.At(now), true
	}
	return a
}

// A replay never replaces the live balance or creates another receipt.
type Posting struct {
	Operation Operation
	Balance   Balance
	Replay    bool
}

func (a Account) replay(kind Kind, fingerprint [32]byte) (Posting, error) {
	if a.prior.Kind != kind || a.prior.Fingerprint != fingerprint {
		return Posting{}, KeyConflict
	}
	return Posting{Operation: a.prior, Balance: a.balance, Replay: true}, nil
}

func (a Account) Reserve(kind Kind, fingerprint [32]byte) (Posting, error) {
	if kind != Check && kind != Recalculate {
		return Posting{}, KeyConflict
	}
	if a.exists {
		return a.replay(kind, fingerprint)
	}
	if a.busy {
		return Posting{}, Busy
	}
	op := Operation{Kind: kind, Fingerprint: fingerprint, State: Running, Started: a.now}
	if kind == Check && a.balance.Empty() {
		op.State, op.Failure = Failed, NoChecks
	}
	return Posting{Operation: op, Balance: a.balance}, nil
}

// Settle accepts only the attempt that was admitted for this key.
func (a Account) Settle(permit Operation, failure Problem) (Posting, error) {
	op := a.prior
	if !a.exists || op.State != Running || permit.State != Running ||
		(op.Kind != Check && op.Kind != Recalculate) || op.Kind != permit.Kind ||
		!op.Started.Equal(permit.Started) || op.Fingerprint != permit.Fingerprint {
		return Posting{}, Uncertain
	}
	next := a.balance
	op.State, op.Failure = Completed, failure
	switch {
	case failure == Uncertain:
		op.State = Unknown
	case failure != "":
		op.State = Failed
	case op.Kind == Check:
		var err error
		next, op.Debit, err = next.Spend()
		if err != nil {
			return Posting{}, err
		}
	}
	return Posting{Operation: op, Balance: next}, nil
}

func (a Account) Buy(offer Pack, fingerprint [32]byte) (Posting, error) {
	if a.exists {
		return a.replay(Activate, fingerprint)
	}
	op := Operation{Kind: Activate, Fingerprint: fingerprint, Started: a.now, State: Completed}
	b, err := a.balance.Purchase(offer)
	if err == ErrRemaining {
		op.State, op.Failure = Failed, ChecksRemaining
	} else if err != nil {
		return Posting{}, err
	}
	return Posting{Operation: op, Balance: b}, nil
}
