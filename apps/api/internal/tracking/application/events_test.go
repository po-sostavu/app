package tracking

import (
	"context"
	"testing"
)

type extended struct {
	Started
	Extra string
}

type inspect func(Event)

func (see inspect) Observe(_ context.Context, e Event) { see(e) }

func TestContract(t *testing.T) {
	var seen []Event
	port := inspect(func(e Event) { seen = append(seen, e) })
	ctx := Start(t.Context(), port, Check)
	Record(ctx, Started{})
	Record(ctx, extended{})
	Record(ctx, (*Started)(nil))
	Record(ctx, Resources{Stage: OCR, Outcome: TimedOut, Milliseconds: 500})
	Record(ctx, Finished{ProviderUnavailable})
	Record(ctx, Activated{})
	Record(ctx, Resources{Stage: Common, Outcome: Success, InputTokens: 12})
	Record(ctx, Resources{Stage: OCR, Outcome: Success, TokensKnown: true, CachedInputTokens: 11, InputTokens: 10})
	if len(seen) != 3 {
		t.Fatal("unexpected facts")
	}
	for _, e := range seen {
		if e.Version != 1 || e.Operation != Check || e.Ref == [16]byte{} || e.Ref != seen[0].Ref {
			t.Fatal("wrong correlation")
		}
	}
	if seen[1].Detail.(Resources).TokensKnown {
		t.Fatal("unknown cost")
	}
	ctx = Start(t.Context(), port, Recalculate)
	Record(ctx, Resources{Stage: OCR, Outcome: Success})
	Record(ctx, Cache{Hit: true})
	Record(ctx, Debit{})
	Record(ctx, Resources{Stage: Personal, Outcome: Success, TokensKnown: true, InputTokens: 10, OutputTokens: 5})
	Record(ctx, Finished{Success})
	if len(seen) != 6 || seen[3].Ref == seen[0].Ref {
		t.Fatal("incorrect recalculation")
	}
	ctx = Start(t.Context(), port, Activate)
	Record(ctx, Activated{Checks: 100})
	Record(ctx, Activated{Checks: 5})
	Record(ctx, Debit{Demo: true})
	Record(ctx, Finished{Success})
	if len(seen) != 7 || seen[6].Operation != Activate {
		t.Fatal("incorrect activation")
	}
}

func TestNoReceiver(t *testing.T) {
	ctx := t.Context()
	optional := Start(ctx, nil, Check)
	Record(optional, Started{})
	Record(optional, Debit{})
	if optional != ctx {
		t.Error("empty port allocated a trace")
	}
}
