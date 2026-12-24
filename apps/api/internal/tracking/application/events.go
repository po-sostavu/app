// Package tracking defines the optional API event port.
package tracking

import (
	"context"
	"crypto/rand"
)

const Version = 1

type Operation uint8

const (
	Check Operation = iota + 1
	Recalculate
	Activate
)

type Stage uint8

const (
	OCR Stage = iota + 1
	Common
	Personal
)

type Outcome uint8

const (
	Success Outcome = iota + 1
	InvalidInput
	Unreadable
	LimitReached
	Busy
	ProviderUnavailable
	Refused
	InvalidOutput
	TimedOut
	DatabaseUnavailable
	UnknownOutcome
)

// Detail is a closed set. There is deliberately no field for free-form text.
type Detail interface{ valid(Operation) bool }

type Started struct{}
type Finished struct{ Outcome Outcome }
type Cache struct{ Hit bool }
type Debit struct{ Demo bool }

// Activated reports a simulated credit, never revenue.
type Activated struct{ Checks int }

type Resources struct {
	Stage             Stage
	Outcome           Outcome
	Milliseconds      int64
	TokensKnown       bool
	InputTokens       int
	CachedInputTokens int
	OutputTokens      int
}

func (Started) valid(op Operation) bool { return op != Activate }
func (f Finished) valid(op Operation) bool {
	return f.Outcome >= Success && f.Outcome <= UnknownOutcome && (op != Activate || f.Outcome != Success)
}
func (Cache) valid(op Operation) bool { return op != Activate }
func (Debit) valid(op Operation) bool { return op == Check }
func (a Activated) valid(op Operation) bool {
	return op == Activate && (a.Checks == 5 || a.Checks == 10 || a.Checks == 20)
}
func (r Resources) valid(op Operation) bool {
	if op == Activate || r.Stage < OCR || r.Stage > Personal || op == Recalculate && r.Stage != Personal {
		return false
	}
	if r.Outcome < Success || r.Outcome > UnknownOutcome || r.Milliseconds < 0 {
		return false
	}
	if !r.TokensKnown {
		return r.InputTokens == 0 && r.CachedInputTokens == 0 && r.OutputTokens == 0
	}
	return r.CachedInputTokens >= 0 && r.InputTokens >= r.CachedInputTokens && r.OutputTokens >= 0
}

// Ref identifies one logical execution, never a guest, access key or receipt.
type Event struct {
	Actor     [16]byte
	Version   uint8
	Ref       [16]byte
	Operation Operation
	Detail    Detail
}

type Port interface {
	Observe(context.Context, Event)
}

type trace struct {
	actor     [16]byte
	port      Port
	operation Operation
	ref       [16]byte
}
type traceKey struct{}

// Start attaches a fresh, opaque reference after admission of a new operation.
// Replays return the original result without starting another execution.
func Start(ctx context.Context, port Port, op Operation) context.Context {
	return StartFor(ctx, port, op, [16]byte{})
}

func StartFor(ctx context.Context, port Port, op Operation, actor [16]byte) context.Context {
	if port == nil || op < Check || op > Activate {
		return ctx
	}
	t := trace{port: port, operation: op, actor: actor}
	rand.Read(t.ref[:])
	return context.WithValue(ctx, traceKey{}, t)
}

// Record must be called outside transactions. With no receiver it does nothing.
func Record(ctx context.Context, d Detail) {
	t, ok := ctx.Value(traceKey{}).(trace)
	switch d.(type) {
	case Started, Finished, Cache, Debit, Activated, Resources:
	default:
		return
	}
	if !ok || !d.valid(t.operation) {
		return
	}
	t.port.Observe(ctx, Event{Version: Version, Actor: t.actor, Ref: t.ref, Operation: t.operation, Detail: d})
}
