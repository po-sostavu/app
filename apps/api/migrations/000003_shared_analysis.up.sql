BEGIN;

CREATE TABLE analysis_common (
    common_key bytea PRIMARY KEY CHECK (octet_length(common_key) = 32),
    normalization_version smallint NOT NULL CHECK (normalization_version > 0),
    schema_version smallint NOT NULL CHECK (schema_version > 0),
    rules_version smallint NOT NULL CHECK (rules_version > 0),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    document jsonb NOT NULL CHECK (jsonb_typeof(document) = 'object'
        AND octet_length(document::text) BETWEEN 3 AND 150000)
);
CREATE INDEX analysis_common_created ON analysis_common (created_at);

CREATE TABLE analysis_common_claim (
    common_key bytea PRIMARY KEY CHECK (octet_length(common_key) = 32),
    claim_id uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    started_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX analysis_claim_started ON analysis_common_claim (started_at);

ALTER TABLE analysis_receipt ADD CONSTRAINT analysis_receipt_common_fk
    FOREIGN KEY (common_key) REFERENCES analysis_common (common_key);
CREATE INDEX analysis_receipt_common ON analysis_receipt (common_key);

GRANT SELECT, INSERT, DELETE ON analysis_common, analysis_common_claim TO posostavu_app;
GRANT UPDATE (claim_id, started_at) ON analysis_common_claim TO posostavu_app;

COMMIT;
