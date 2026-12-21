package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
)

type Capacity struct {
	DB      *sqlx.DB
	Timeout time.Duration
}

func (s Capacity) Acquire(ctx context.Context, kind command.Kind) (string, error) {
	units := 3
	switch kind {
	case command.Check:
	case command.Recalculate:
		units = 1
	default:
		return "", command.ErrCapacity
	}
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	tx, err := s.DB.BeginTxx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	var ticket string
	err = tx.QueryRowContext(ctx, `UPDATE analysis_provider_slot
 SET ticket=gen_random_uuid(),held_until=clock_timestamp()+$1::interval
 WHERE slot = (SELECT slot FROM analysis_provider_slot
  WHERE ticket IS NULL OR held_until<=statement_timestamp()
  ORDER BY slot LIMIT 1 FOR UPDATE SKIP LOCKED)
 RETURNING ticket::text`, domain.ReservationLifetime).Scan(&ticket)
	if errors.Is(err, sql.ErrNoRows) {
		return "", command.ErrCapacity
	}
	if err != nil {
		return "", err
	}

	// All callers take the same lock order. Never wind a window back when a
	// transaction started earlier but reached the counter later.
	for _, limit := range []struct {
		period string
		max    int
	}{{"day", command.DayBudget}, {"minute", command.MinuteBudget}} {
		row, err := tx.ExecContext(ctx, `WITH boundary AS (SELECT date_trunc($1,now(),'UTC') AS start)
   UPDATE analysis_provider_budget SET window_start=greatest(window_start,boundary.start),
     reserved=CASE WHEN window_start<boundary.start THEN $2::integer ELSE reserved+$2 END
   FROM boundary WHERE period=$1 AND (window_start<boundary.start OR reserved+$2<=$3)`,
			limit.period, units, limit.max)
		if err != nil {
			return "", err
		}
		n, err := row.RowsAffected()
		if err != nil {
			return "", err
		}
		if n != 1 {
			return "", command.ErrCapacity
		}
	}
	if err = tx.Commit(); err != nil {
		return "", err
	}
	return ticket, nil
}

func (s Capacity) Return(ctx context.Context, ticket string) error {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	_, err := s.DB.ExecContext(ctx, "UPDATE analysis_provider_slot SET ticket=NULL,held_until=NULL WHERE ticket=$1", ticket)
	return err
}
