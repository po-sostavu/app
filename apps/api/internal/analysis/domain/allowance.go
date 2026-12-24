package domain

import (
	"errors"
	"time"
	_ "time/tzdata"
)

const MonthlyChecks = 10

var ErrEmpty = errors.New("allowance exhausted")

var moscow = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		panic(err)
	} // The zone is included in the executable.
	return loc
}()

// Month is a PostgreSQL DATE represented as midnight UTC, not the reset instant.
type Balance struct {
	Guest bool // Hide the stored balance until a login is bound to this session.
	Month time.Time
	Free  int
	Paid  int
}

func (b Balance) At(now time.Time) Balance {
	local := now.In(moscow)
	first := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, time.UTC)
	if b.Month.Before(first) {
		b.Month = first
		b.Free = MonthlyChecks
	}
	return b
}

func (b Balance) NextReset() time.Time {
	return time.Date(b.Month.Year(), b.Month.Month()+1, 1, 0, 0, 0, 0, moscow)
}

func (b Balance) Empty() bool { return b.Free == 0 && b.Paid == 0 }

type Debit string

const (
	Free      Debit = "free"
	PackDebit Debit = "demo" // Existing storage code for a simulated pack.
)

func (b Balance) Spend() (Balance, Debit, error) {
	if b.Free > 0 {
		b.Free--
		return b, Free, nil
	}
	if b.Paid > 0 {
		b.Paid--
		return b, PackDebit, nil
	}
	return b, "", ErrEmpty
}
