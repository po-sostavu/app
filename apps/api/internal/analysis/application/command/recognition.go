package command

import (
	"context"
	"errors"

	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
	tracking "github.com/po-sostavu/app/apps/api/internal/tracking/application"
)

type Recognizer interface {
	Recognize(context.Context, Photo) (domain.Label, error)
}

// These categories carry no request contents, remote messages or credentials.
var (
	ErrUnavailable   = errors.New("provider unavailable")
	ErrThrottled     = errors.New("provider quota")
	ErrRefused       = errors.New("provider refusal")
	ErrIncomplete    = errors.New("incomplete response")
	ErrInvalidOutput = errors.New("invalid analysis output")
	ErrInterrupted   = errors.New("provider outcome unknown")
)

func ProviderOutcome(err error) tracking.Outcome {
	switch {
	case err == nil:
		return tracking.Success
	case errors.Is(err, domain.ErrUnreadable):
		return tracking.Unreadable
	case errors.Is(err, ErrRefused):
		return tracking.Refused
	case errors.Is(err, ErrThrottled):
		return tracking.Busy
	case errors.Is(err, ErrIncomplete), errors.Is(err, ErrInvalidOutput):
		return tracking.InvalidOutput
	case errors.Is(err, context.DeadlineExceeded):
		return tracking.TimedOut
	case errors.Is(err, ErrInterrupted), errors.Is(err, context.Canceled):
		return tracking.UnknownOutcome
	default:
		return tracking.ProviderUnavailable
	}
}
