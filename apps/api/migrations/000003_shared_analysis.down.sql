BEGIN;

DROP INDEX analysis_receipt_common;
ALTER TABLE analysis_receipt DROP CONSTRAINT analysis_receipt_common_fk;
DROP TABLE analysis_common_claim;
DROP TABLE analysis_common;

COMMIT;
