BEGIN;
SET LOCAL lock_timeout = '5s';

CREATE TABLE analysis_pack_receipt (
    guest_hash bytea NOT NULL,
    request_key uuid NOT NULL,
    free_month date NOT NULL CHECK (extract(day FROM free_month) = 1),
    free_remaining smallint NOT NULL CHECK (free_remaining BETWEEN 0 AND 10),
    paid_remaining smallint NOT NULL CHECK (paid_remaining > 0),
    PRIMARY KEY (guest_hash, request_key),
    FOREIGN KEY (guest_hash, request_key) REFERENCES analysis_operation ON DELETE CASCADE
);

GRANT SELECT, INSERT ON analysis_pack_receipt TO posostavu_app;

-- Keep the column type and name for replicas still on the previous schema.
ALTER TABLE analysis_guest
    DROP CONSTRAINT analysis_guest_demo_remaining_check,
    ADD CONSTRAINT analysis_guest_demo_remaining_check CHECK (demo_remaining >= 0);

COMMIT;
