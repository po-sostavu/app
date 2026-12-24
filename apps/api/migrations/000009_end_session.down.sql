BEGIN;
SET LOCAL lock_timeout = '5s';
ALTER TABLE analysis_guest DROP COLUMN ended;
COMMIT;
