package postgres

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/analysis/domain"
)

type Common struct {
	DB      *sqlx.DB
	Timeout time.Duration
}

var _ command.CommonStore = Common{}

func (s Common) ReadCommon(ctx context.Context, key [32]byte) (*domain.Common, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	var raw []byte
	var normalization, schema, rules int
	var pending, unknown bool
	err := s.DB.QueryRowContext(ctx, `SELECT c.document,coalesce(c.normalization_version,0),
 coalesce(c.schema_version,0),coalesce(c.rules_version,0),p.claim_id IS NOT NULL,
 coalesce(p.started_at<=statement_timestamp()-$3::interval,false)
 FROM (VALUES ($1::bytea)) AS wanted(common_key)
 LEFT JOIN analysis_common c USING(common_key)
 LEFT JOIN analysis_common_claim p ON p.common_key=wanted.common_key
    AND p.started_at>statement_timestamp()-$2::interval`, key[:], command.ClaimLifetime, command.CommonWait).
		Scan(&raw, &normalization, &schema, &rules, &pending, &unknown)
	if err != nil {
		return nil, false, err
	}
	if raw == nil {
		if unknown {
			return nil, false, command.ErrInterrupted
		}
		return nil, pending, nil
	}
	var c domain.Common
	if normalization != domain.NormalizationVersion || schema != domain.SchemaVersion || rules != domain.RulesVersion ||
		json.Unmarshal(raw, &c, json.RejectUnknownMembers(true)) != nil || !c.ValidFor(c.Names()) || domain.CommonKey(c.Names()) != key {
		return nil, false, command.ErrInvalidCache
	}
	return &c, false, nil
}

func (s Common) TryClaim(ctx context.Context, key [32]byte) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	var token string
	err := s.DB.QueryRowContext(ctx, `INSERT INTO analysis_common_claim (common_key) VALUES ($1)
 ON CONFLICT(common_key) DO UPDATE SET claim_id=EXCLUDED.claim_id,started_at=EXCLUDED.started_at
 WHERE analysis_common_claim.started_at<=statement_timestamp()-$2::interval
 RETURNING claim_id::text`, key[:], command.ClaimLifetime).Scan(&token)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return token, err
}

func (s Common) Publish(ctx context.Context, key [32]byte, token string, c domain.Common) error {
	if !c.ValidFor(c.Names()) || domain.CommonKey(c.Names()) != key {
		return command.ErrInvalidOutput
	}
	doc, err := json.Marshal(c)
	if err != nil {
		return command.ErrInvalidOutput
	}
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	res, err := s.DB.ExecContext(ctx, `WITH owned AS (
 DELETE FROM analysis_common_claim WHERE common_key=$1 AND claim_id=$2
 AND started_at>statement_timestamp()-$3::interval RETURNING common_key
 )
 INSERT INTO analysis_common(common_key,normalization_version,schema_version,rules_version,document)
 SELECT common_key,$4,$5,$6,$7::jsonb FROM owned`,
		key[:], token, command.ClaimLifetime, domain.NormalizationVersion, domain.SchemaVersion, domain.RulesVersion, doc)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return command.ErrInterrupted
	}
	return nil
}

func (s Common) Release(ctx context.Context, key [32]byte, token string) error {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	_, err := s.DB.ExecContext(ctx, `DELETE FROM analysis_common_claim WHERE common_key=$1 AND claim_id=$2`, key[:], token)
	return err
}

func (s Common) Sweep(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	_, err := s.DB.ExecContext(ctx, `DELETE FROM analysis_common_claim WHERE claim_id IN (
 SELECT claim_id FROM analysis_common_claim WHERE started_at<=statement_timestamp()-$1::interval
 ORDER BY started_at LIMIT 100 FOR UPDATE SKIP LOCKED)`, command.ClaimLifetime)
	if err != nil {
		return err
	}
	// Completed documents are immutable. FK protection also handles a concurrent receipt.
	_, err = s.DB.ExecContext(ctx, `DELETE FROM analysis_common WHERE common_key IN (
 SELECT c.common_key FROM analysis_common c WHERE created_at<=statement_timestamp()-$1::interval
 AND NOT EXISTS (SELECT 1 FROM analysis_receipt r WHERE r.common_key=c.common_key)
 ORDER BY c.created_at LIMIT 100)`, command.CommonLifetime)
	return err
}
