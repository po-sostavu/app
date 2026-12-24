package postgres

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
)

func readProfile(ctx context.Context, db reader, id command.Owner) (command.SavedProfile, error) {
	var p command.SavedProfile
	var categories string
	err := db.QueryRowContext(ctx, `SELECT coalesce(p.demo_provider,'guest'), coalesce(p.preferences,''),
   coalesce(array_to_string(p.categories,','),''),coalesce(p.revision::text,'')
   FROM analysis_guest g LEFT JOIN analysis_profile p USING(guest_hash)
   WHERE g.guest_hash=$1 AND g.created_at>clock_timestamp()-$2::interval`, id[:], command.GuestLifetime).
		Scan(&p.Provider, &p.Preferences, &categories, &p.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		return p, command.ErrSession
	}
	if categories != "" {
		p.Categories = strings.Split(categories, ",")
	}
	return p, err
}

func (l Ledger) ReadProfile(ctx context.Context, id command.Owner) (command.SavedProfile, error) {
	ctx, cancel := context.WithTimeout(ctx, l.Timeout)
	defer cancel()
	return readProfile(ctx, l.DB, id)
}

func (l Ledger) WriteProfile(ctx context.Context, w command.ProfileWrite) (command.ProfileReply, error) {
	ctx, cancel := context.WithTimeout(ctx, l.Timeout)
	defer cancel()
	var reply command.ProfileReply
	tx, err := l.DB.BeginTxx(ctx, nil)
	if err != nil {
		return reply, err
	}
	defer func() { _ = tx.Rollback() }()
	var exists bool
	err = tx.QueryRowContext(ctx, `SELECT true FROM analysis_guest WHERE guest_hash=$1 FOR UPDATE`, w.Owner[:]).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return reply, command.ErrSession
	}
	if err != nil {
		return reply, err
	}
	current, err := readProfile(ctx, tx, w.Owner)
	if err != nil {
		return reply, err
	}
	reply.Profile = current
	var fingerprint []byte
	var revision string
	err = tx.QueryRowContext(ctx, `SELECT fingerprint,coalesce(revision::text,'') FROM analysis_profile_command
   WHERE guest_hash=$1 AND request_key=$2`, w.Owner[:], w.Key).Scan(&fingerprint, &revision)
	if err == nil {
		if !bytes.Equal(fingerprint, w.Fingerprint[:]) {
			return reply, command.ErrKeyConflict
		}
		if current.Revision != revision {
			return reply, command.ProfileConflict
		}
		if w.Action == "share" {
			err = tx.QueryRowContext(ctx, `SELECT share_expires FROM analysis_profile
     WHERE guest_hash=$1 AND share_hash=$2 AND share_expires>clock_timestamp()`, w.Owner[:], w.ShareHash[:]).Scan(&reply.Expires)
			if errors.Is(err, sql.ErrNoRows) {
				return reply, command.LinkExpired
			}
		}
		return reply, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return reply, err
	}
	if w.Revision != current.Revision {
		return reply, command.ProfileConflict
	}
	// A signed-out profile exposes only its revision until the next login.
	signedOut := current.Provider == "guest" && current.Revision != "" && current.Preferences == ""
	if signedOut && w.Action != "login" || current.Provider == "guest" && w.Action == "logout" {
		return reply, command.ProfileConflict
	}
	switch w.Action {
	case "share":
		if current.Preferences == "" {
			return reply, command.ProfileConflict
		}
		err = tx.QueryRowContext(ctx, `UPDATE analysis_profile SET share_hash=$2, share_expires=clock_timestamp()+$3::interval
    WHERE guest_hash=$1 RETURNING share_expires`, w.Owner[:], w.ShareHash[:], command.LinkLifetime).Scan(&reply.Expires)
	case "logout":
		if current.Preferences != "" {
			reply.Profile = command.SavedProfile{Provider: "guest"}
			err = tx.QueryRowContext(ctx, `UPDATE analysis_profile SET demo_provider='guest',signed_out=true,
    revision=gen_random_uuid(),share_hash=NULL,share_expires=NULL WHERE guest_hash=$1
    RETURNING revision::text`, w.Owner[:]).Scan(&reply.Profile.Revision)
			break
		}
		// An empty login has no settings to keep and cannot be a guest profile.
		fallthrough
	case "delete":
		_, err = tx.ExecContext(ctx, "DELETE FROM analysis_profile WHERE guest_hash=$1", w.Owner[:])
		reply.Profile = command.SavedProfile{Provider: "guest"}
	default:
		if w.Action == "import" {
			current.Settings, err = consume(ctx, tx, w)
			if err != nil {
				return reply, err
			}
		} else if w.Values != nil {
			current.Settings = *w.Values
		}
		if w.Action == "login" {
			current.Provider = w.Provider
		}
		err = tx.QueryRowContext(ctx, `INSERT INTO analysis_profile(guest_hash,demo_provider,preferences,categories)
   VALUES ($1,$2,$3,string_to_array($4,','))
   ON CONFLICT(guest_hash) DO UPDATE SET demo_provider=excluded.demo_provider,preferences=excluded.preferences,
   categories=excluded.categories,revision=gen_random_uuid(),share_hash=NULL,share_expires=NULL,signed_out=false
   RETURNING revision::text`, w.Owner[:], current.Provider, current.Preferences, strings.Join(current.Categories, ",")).Scan(&current.Revision)
		reply.Profile = current
		if err == nil && signedOut {
			// The database restores the saved settings for both supported API versions.
			reply.Profile, err = readProfile(ctx, tx, w.Owner)
		}
	}
	if err != nil {
		return reply, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO analysis_profile_command(guest_hash,request_key,fingerprint,revision)
   VALUES($1,$2,$3,nullif($4,'')::uuid)`, w.Owner[:], w.Key, w.Fingerprint[:], reply.Profile.Revision)
	if err != nil {
		return reply, err
	}
	return reply, tx.Commit()
}

func consume(ctx context.Context, tx *sqlx.Tx, w command.ProfileWrite) (command.Settings, error) {
	var out command.Settings
	// Lock both profiles in stable order for simultaneous transfers in opposite directions.
	if _, err := tx.ExecContext(ctx, `SELECT 1 FROM analysis_profile WHERE guest_hash=$1 OR share_hash=$2
   ORDER BY guest_hash FOR UPDATE`, w.Owner[:], w.ShareHash[:]); err != nil {
		return out, err
	}
	var codes string
	err := tx.QueryRowContext(ctx, `UPDATE analysis_profile p SET share_hash=NULL,share_expires=NULL
   FROM analysis_guest g WHERE p.guest_hash=g.guest_hash AND p.guest_hash<>$1 AND p.share_hash=$2
   AND p.share_expires>clock_timestamp() AND g.created_at>clock_timestamp()-$3::interval
   RETURNING p.preferences,array_to_string(p.categories,',')`, w.Owner[:], w.ShareHash[:], command.GuestLifetime).Scan(&out.Preferences, &codes)
	if errors.Is(err, sql.ErrNoRows) {
		return out, command.LinkExpired
	}
	if codes != "" {
		out.Categories = strings.Split(codes, ",")
	}
	return out, err
}
