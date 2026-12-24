BEGIN;
SET LOCAL lock_timeout = '5s';
ALTER TABLE analysis_guest ADD COLUMN ended boolean NOT NULL DEFAULT false;
GRANT UPDATE (ended) ON analysis_guest TO posostavu_app;
COMMIT;
