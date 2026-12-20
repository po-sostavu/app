package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
)

type Ledger struct {
	DB      *sqlx.DB
	Timeout time.Duration
}

func (l Ledger) Create(ctx context.Context, id command.Owner) (domain.Balance, error) {
	ctx, cancel := context.WithTimeout(ctx, l.Timeout)
	defer cancel()
	var b domain.Balance
	err := l.DB.QueryRowContext(ctx, `INSERT INTO analysis_guest
  (guest_hash,free_month,free_remaining,demo_remaining)
  VALUES ($1,date_trunc('month',clock_timestamp() AT TIME ZONE 'Europe/Moscow')::date,$2,0)
  RETURNING free_month, free_remaining, demo_remaining`, id[:], domain.MonthlyChecks).
		Scan(&b.Month, &b.Free, &b.Paid)
	return b, err
}

func (l Ledger) Balance(ctx context.Context, id command.Owner) (domain.Balance, error) {
	ctx, cancel := context.WithTimeout(ctx, l.Timeout)
	defer cancel()
	var b domain.Balance
	var now time.Time
	err := l.DB.QueryRowContext(ctx, `SELECT free_month, free_remaining, demo_remaining, statement_timestamp()
  FROM analysis_guest WHERE guest_hash=$1 AND created_at>statement_timestamp()-$2::interval`,
		id[:], command.GuestLifetime).Scan(&b.Month, &b.Free, &b.Paid, &now)
	if errors.Is(err, sql.ErrNoRows) {
		return b, command.ErrSession
	}
	if err != nil {
		return b, err
	}
	return b.At(now), nil
}

type reader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func lookup(ctx context.Context, q reader, id command.Owner, key string) (command.Entry, error) {
	var e command.Entry
	var fingerprint, common, body []byte
	var version int
	var now time.Time
	err := q.QueryRowContext(ctx, `SELECT o.kind,o.input_hash,o.state,o.started_at,
  coalesce(o.failure,''),coalesce(o.debit,''),r.common_key,coalesce(r.schema_version,0),r.sealed_document,statement_timestamp()
  FROM analysis_operation o
  JOIN analysis_guest g USING (guest_hash)
  LEFT JOIN analysis_receipt r USING (guest_hash,request_key)
  WHERE o.guest_hash=$1 AND o.request_key=$2 AND o.started_at>statement_timestamp()-$3::interval
   AND g.created_at>statement_timestamp()-$4::interval`,
		id[:], key, command.ReceiptLifetime, command.GuestLifetime).
		Scan(&e.Kind, &fingerprint, &e.State, &e.Started, &e.Failure, &e.Debit, &common, &version, &body, &now)
	if errors.Is(err, sql.ErrNoRows) {
		return e, command.ErrNotFound
	}
	if err != nil {
		return e, err
	}
	e.Fingerprint = [32]byte(fingerprint)
	if version > 0 {
		e.Sealed = &command.Document{Version: version, CommonKey: [32]byte(common), Body: body}
	}
	if e.State == command.Running && !now.Before(e.Started.Add(command.ReservationLifetime)) {
		e.State, e.Failure = command.Unknown, command.ErrUnknown
	}
	return e, nil
}

func (l Ledger) Lookup(ctx context.Context, id command.Owner, key string) (command.Entry, error) {
	ctx, cancel := context.WithTimeout(ctx, l.Timeout)
	defer cancel()
	return lookup(ctx, l.DB, id, key)
}

func (l Ledger) Update(ctx context.Context, id command.Owner, key string, fn command.Decision) error {
	ctx, cancel := context.WithTimeout(ctx, l.Timeout)
	defer cancel()
	for attempt := 0; ; attempt++ {
		err := l.updateOnce(ctx, id, key, fn)
		var pg *pgconn.PgError
		if attempt >= 1 || !errors.As(err, &pg) || (pg.Code != "40001" && pg.Code != "40P01") {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// All writers lock the guest first. A claim never retains the lock across an AI call.
func (l Ledger) updateOnce(ctx context.Context, id command.Owner, key string, fn command.Decision) error {
	tx, err := l.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var g command.Locked
	var created time.Time
	err = tx.QueryRowContext(ctx, `SELECT free_month,free_remaining,demo_remaining,created_at
   FROM analysis_guest WHERE guest_hash=$1 FOR UPDATE`, id[:]).
		Scan(&g.Balance.Month, &g.Balance.Free, &g.Balance.Paid, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return command.ErrSession
	}
	if err != nil {
		return err
	}
	if err = tx.QueryRowContext(ctx, "SELECT clock_timestamp()").Scan(&g.Now); err != nil {
		return err
	}
	if !g.Now.Before(created.Add(command.GuestLifetime)) {
		return command.ErrSession
	}
	stored := g.Balance
	g.Balance = g.Balance.At(g.Now)
	_, err = tx.ExecContext(ctx, `UPDATE analysis_operation SET state='unknown',failure='unknown_outcome'
   WHERE guest_hash=$1 AND state='running' AND started_at<=$2`, id[:], g.Now.Add(-command.ReservationLifetime))
	if err != nil {
		return err
	}
	prior, err := lookup(ctx, tx, id, key)
	switch {
	case err == nil:
		g.Prior = &prior
	case errors.Is(err, command.ErrNotFound):
		if _, err = tx.ExecContext(ctx, `DELETE FROM analysis_operation WHERE guest_hash=$1 AND request_key=$2 AND started_at<=$3`,
			id[:], key, g.Now.Add(-command.ReceiptLifetime)); err != nil {
			return err
		}
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM analysis_operation WHERE guest_hash=$1 AND state='running')`, id[:]).Scan(&g.Busy); err != nil {
			return err
		}
	default:
		return err
	}
	change, err := fn(g)
	if err != nil {
		return err
	}
	if change == nil {
		return tx.Commit()
	}
	if b := change.Balance; !stored.Month.Equal(b.Month) || stored.Free != b.Free || stored.Paid != b.Paid {
		_, err = tx.ExecContext(ctx, `UPDATE analysis_guest SET free_month=$2,free_remaining=$3,demo_remaining=$4 WHERE guest_hash=$1`,
			id[:], b.Month, b.Free, b.Paid)
		if err != nil {
			return err
		}
	}
	if err = writeEntry(ctx, tx, id, key, change.Operation, g.Prior != nil); err != nil {
		return err
	}
	return tx.Commit()
}

func writeEntry(ctx context.Context, tx *sqlx.Tx, id command.Owner, key string, e command.Entry, existing bool) error {
	if existing {
		res, err := tx.ExecContext(ctx, `UPDATE analysis_operation SET state=$3,failure=NULLIF($4,''),debit=NULLIF($5,'')
     WHERE guest_hash=$1 AND request_key=$2 AND state='running' AND started_at=$6`,
			id[:], key, e.State, e.Failure, e.Debit, e.Started)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return command.ErrUnknown
		}
	} else {
		_, err := tx.ExecContext(ctx, `INSERT INTO analysis_operation (guest_hash,request_key,kind,input_hash,started_at,state,failure)
    VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,''))`, id[:], key, e.Kind, e.Fingerprint[:], e.Started, e.State, e.Failure)
		if err != nil {
			return err
		}
	}
	if d := e.Sealed; d != nil {
		_, err := tx.ExecContext(ctx, `INSERT INTO analysis_receipt (guest_hash,request_key,common_key,schema_version,sealed_document)
    VALUES ($1,$2,$3,$4,$5)`, id[:], key, d.CommonKey[:], d.Version, d.Body)
		return err
	}
	return nil
}

// Sweep is bounded and may run on more than one replica. Read paths enforce expiry independently.
func (l Ledger) Sweep(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, l.Timeout)
	defer cancel()
	_, err := l.DB.ExecContext(ctx, `DELETE FROM analysis_operation WHERE (guest_hash,request_key) IN (
 SELECT guest_hash,request_key FROM analysis_operation WHERE started_at<=statement_timestamp()-$1::interval
 ORDER BY started_at LIMIT 500 FOR UPDATE SKIP LOCKED)`, command.ReceiptLifetime)
	if err != nil {
		return err
	}
	_, err = l.DB.ExecContext(ctx, `DELETE FROM analysis_guest WHERE guest_hash IN (
 SELECT guest_hash FROM analysis_guest WHERE created_at<=statement_timestamp()-$1::interval
 ORDER BY created_at LIMIT 100 FOR UPDATE SKIP LOCKED)`, command.GuestLifetime)
	return err
}
