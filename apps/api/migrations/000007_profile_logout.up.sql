BEGIN;

ALTER TABLE analysis_profile ADD COLUMN signed_out boolean NOT NULL DEFAULT false;
GRANT UPDATE (signed_out) ON analysis_profile TO posostavu_app;

COMMIT;
