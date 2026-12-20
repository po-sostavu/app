package command

import "context"

const ErrCapacity Problem = "capacity_full"

const (
	MinuteBudget = 30
	DayBudget    = 300
)

// Capacity bounds concurrent work and reserves worst-case calls before any
// external request. These reservations are unrelated to the guest's balance.
type Capacity interface {
	Acquire(context.Context, Kind) (string, error)
	Return(context.Context, string) error
}
