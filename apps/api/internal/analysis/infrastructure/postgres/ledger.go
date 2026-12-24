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

const guestStatus = `NOT EXISTS (
 SELECT 1 FROM analysis_profile WHERE guest_hash=$1 AND demo_provider IN ('vk','yandex')
)`

func (l Ledger) Create(ctx context.Context, id command.Owner) (domain.Balance, error) {
	ctx, cancel := context.WithTimeout(ctx, l.Timeout)
	defer cancel()
	return createGuest(ctx, l.DB, id)
}

func createGuest(ctx context.Context, db reader, id command.Owner) (domain.Balance, error) {
	b := domain.Balance{Guest: true}
	err := db.QueryRowContext(ctx, `INSERT INTO analysis_guest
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
	err := l.DB.QueryRowContext(ctx, `SELECT free_month, free_remaining, demo_remaining, statement_timestamp(), `+guestStatus+`
  FROM analysis_guest WHERE guest_hash=$1 AND NOT ended AND created_at>statement_timestamp()-$2::interval`,
		id[:], command.GuestLifetime).Scan(&b.Month, &b.Free, &b.Paid, &now, &b.Guest)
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

// A writer uses the instant taken after locking the guest for every expiry check.
// A read outside the transaction uses the start of its own statement.
func lookup(ctx context.Context, q reader, id command.Owner, key string, at *time.Time) (command.Entry, error) {
	var e command.Entry
	var fingerprint, common, body []byte
	var version int
	var month *time.Time
	var credit domain.Balance
	var now time.Time
	err := q.QueryRowContext(ctx, `SELECT o.kind,o.input_hash,o.state,o.started_at,
  coalesce(o.failure,''),coalesce(o.debit,''),r.common_key,coalesce(r.schema_version,0),r.sealed_document,instant.as_of,
  p.free_month,coalesce(p.free_remaining,0),coalesce(p.paid_remaining,0)
  FROM analysis_operation o
  JOIN analysis_guest g USING (guest_hash)
  LEFT JOIN analysis_receipt r USING (guest_hash,request_key)
  LEFT JOIN analysis_pack_receipt p USING (guest_hash,request_key)
  CROSS JOIN (SELECT coalesce($5::timestamptz,statement_timestamp()) AS as_of) instant
  WHERE o.guest_hash=$1 AND o.request_key=$2 AND o.started_at>instant.as_of-$3::interval
   AND NOT g.ended AND g.created_at>instant.as_of-$4::interval`,
		id[:], key, command.ReceiptLifetime, command.GuestLifetime, at).
		Scan(&e.Kind, &fingerprint, &e.State, &e.Started, &e.Failure, &e.Debit, &common, &version, &body, &now,
			&month, &credit.Free, &credit.Paid)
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
	if month != nil {
		credit.Month = *month
		e.AfterPurchase = credit
	}
	e.Operation = e.At(now)
	return e, nil
}

func (l Ledger) Lookup(ctx context.Context, id command.Owner, key string) (command.Entry, error) {
	ctx, cancel := context.WithTimeout(ctx, l.Timeout)
	defer cancel()
	return lookup(ctx, l.DB, id, key, nil)
}

func (l Ledger) Update(ctx context.Context, id command.Owner, key string, write command.Write) (command.Commit, error) {
	ctx, cancel := context.WithTimeout(ctx, l.Timeout)
	defer cancel()
	for attempt := 0; ; attempt++ {
		saved, err := l.updateOnce(ctx, id, key, write)
		if err == nil {
			return saved, nil
		}
		var pg *pgconn.PgError
		if attempt >= 1 || !errors.As(err, &pg) || (pg.Code != "40001" && pg.Code != "40P01") {
			return command.Commit{}, err
		}
		select {
		case <-ctx.Done():
			return command.Commit{}, ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// All writers lock the guest first. A claim never retains the lock across an AI call.
func (l Ledger) updateOnce(ctx context.Context, id command.Owner, key string, write command.Write) (command.Commit, error) {
	tx, err := l.DB.BeginTxx(ctx, nil)
	if err != nil {
		return command.Commit{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var saved command.Commit
	var stored domain.Balance
	var now time.Time
	var busy bool
	var previous *domain.Operation
	var created time.Time
	err = tx.QueryRowContext(ctx, `SELECT free_month,free_remaining,demo_remaining,created_at
   FROM analysis_guest WHERE guest_hash=$1 AND NOT ended FOR UPDATE`, id[:]).
		Scan(&stored.Month, &stored.Free, &stored.Paid, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return command.Commit{}, command.ErrSession
	}
	if err != nil {
		return command.Commit{}, err
	}
	if err = tx.QueryRowContext(ctx, "SELECT clock_timestamp(), "+guestStatus, id[:]).Scan(&now, &stored.Guest); err != nil {
		return command.Commit{}, err
	}
	if !now.Before(created.Add(command.GuestLifetime)) {
		return command.Commit{}, command.ErrSession
	}
	_, err = tx.ExecContext(ctx, `UPDATE analysis_operation SET state='unknown',failure='unknown_outcome'
   WHERE guest_hash=$1 AND state='running' AND started_at<=$2`, id[:], now.Add(-domain.ReservationLifetime))
	if err != nil {
		return command.Commit{}, err
	}
	prior, err := lookup(ctx, tx, id, key, &now)
	switch {
	case err == nil:
		previous = &prior.Operation
	case errors.Is(err, command.ErrNotFound):
		if _, err = tx.ExecContext(ctx, `DELETE FROM analysis_operation WHERE guest_hash=$1 AND request_key=$2 AND started_at<=$3`,
			id[:], key, now.Add(-command.ReceiptLifetime)); err != nil {
			return command.Commit{}, err
		}
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM analysis_operation WHERE guest_hash=$1 AND state='running')`, id[:]).Scan(&busy); err != nil {
			return command.Commit{}, err
		}
	default:
		return command.Commit{}, err
	}
	account := domain.RestoreAccount(now, stored, previous, busy)
	posting, err := write.Decide(account)
	if err != nil {
		return command.Commit{}, err
	}
	saved.Posting = posting
	if posting.Replay {
		saved.Sealed = prior.Sealed
	} else {
		if b := posting.Balance; !stored.Month.Equal(b.Month) || stored.Free != b.Free || stored.Paid != b.Paid {
			_, err = tx.ExecContext(ctx, `UPDATE analysis_guest SET free_month=$2,free_remaining=$3,demo_remaining=$4 WHERE guest_hash=$1`,
				id[:], b.Month, b.Free, b.Paid)
			if err != nil {
				return command.Commit{}, err
			}
		}
		entry := command.Entry{Operation: posting.Operation, Sealed: write.Sealed}
		if err = writeEntry(ctx, tx, id, key, entry, previous != nil); err != nil {
			return command.Commit{}, err
		}
		saved.Sealed = entry.Sealed
	}
	if err = tx.Commit(); err != nil {
		return command.Commit{}, err
	}
	return saved, nil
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
	if b := e.AfterPurchase; !b.Month.IsZero() {
		_, err := tx.ExecContext(ctx, `INSERT INTO analysis_pack_receipt
    (guest_hash,request_key,free_month,free_remaining,paid_remaining) VALUES ($1,$2,$3,$4,$5)`,
			id[:], key, b.Month, b.Free, b.Paid)
		return err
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
	_, err = l.DB.ExecContext(ctx, `DELETE FROM analysis_profile_command WHERE (guest_hash,request_key) IN (
 SELECT guest_hash,request_key FROM analysis_profile_command WHERE created_at<=statement_timestamp()-$1::interval
 ORDER BY created_at LIMIT 500)`, command.ReceiptLifetime)
	if err != nil {
		return err
	}
	_, err = l.DB.ExecContext(ctx, `DELETE FROM analysis_guest WHERE guest_hash IN (
 SELECT guest_hash FROM analysis_guest WHERE created_at<=statement_timestamp()-$1::interval
 ORDER BY created_at LIMIT 100 FOR UPDATE SKIP LOCKED)`, command.GuestLifetime)
	return err
}
