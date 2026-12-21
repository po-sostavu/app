BEGIN;

CREATE TABLE analysis_guest (
    guest_hash bytea PRIMARY KEY CHECK (octet_length(guest_hash) = 32),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    free_month date NOT NULL CHECK (extract(day FROM free_month) = 1),
    free_remaining smallint NOT NULL CHECK (free_remaining BETWEEN 0 AND 10),
    demo_remaining smallint NOT NULL CHECK (demo_remaining BETWEEN 0 AND 20)
);
CREATE INDEX analysis_guest_created ON analysis_guest (created_at);

CREATE TABLE analysis_operation (
    guest_hash bytea NOT NULL REFERENCES analysis_guest (guest_hash) ON DELETE CASCADE,
    request_key uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('check', 'recalculate', 'activate')),
    input_hash bytea NOT NULL CHECK (octet_length(input_hash) = 32),
    started_at timestamptz NOT NULL,
    state text NOT NULL CHECK (state IN ('running', 'completed', 'failed', 'unknown')),
    failure text CHECK (failure ~ '^[a-z_]{1,48}$'),
    debit text CHECK (debit IN ('free', 'demo')),
    PRIMARY KEY (guest_hash, request_key),
    CHECK ((state IN ('failed', 'unknown')) = (failure IS NOT NULL)),
    CHECK ((kind = 'check' AND state = 'completed') = (debit IS NOT NULL)),
    CHECK (kind <> 'activate' OR state IN ('completed', 'failed'))
);
CREATE UNIQUE INDEX analysis_one_running ON analysis_operation (guest_hash) WHERE state = 'running';
CREATE INDEX analysis_operation_started ON analysis_operation (started_at);

CREATE TABLE analysis_receipt (
    guest_hash bytea NOT NULL,
    request_key uuid NOT NULL,
    common_key bytea NOT NULL CHECK (octet_length(common_key) = 32),
    schema_version smallint NOT NULL CHECK (schema_version > 0),
    sealed_document bytea NOT NULL CHECK (octet_length(sealed_document) BETWEEN 29 AND 262144),
    PRIMARY KEY (guest_hash, request_key),
    FOREIGN KEY (guest_hash, request_key) REFERENCES analysis_operation ON DELETE CASCADE
);

GRANT SELECT, INSERT, DELETE ON analysis_guest, analysis_operation TO posostavu_app;
GRANT UPDATE (free_month, free_remaining, demo_remaining) ON analysis_guest TO posostavu_app;
GRANT UPDATE (state, failure, debit) ON analysis_operation TO posostavu_app;
GRANT SELECT, INSERT ON analysis_receipt TO posostavu_app;

COMMIT;
