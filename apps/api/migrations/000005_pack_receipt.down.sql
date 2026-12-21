BEGIN;
SET LOCAL lock_timeout = '5s';

-- Only for a drained installation. Never truncate balances or discard live receipts.
ALTER TABLE analysis_guest
    DROP CONSTRAINT analysis_guest_demo_remaining_check,
    ADD CONSTRAINT analysis_guest_demo_remaining_check CHECK (demo_remaining BETWEEN 0 AND 20);

DO $$
BEGIN
    IF EXISTS (SELECT FROM analysis_pack_receipt) THEN
        RAISE EXCEPTION 'pack receipts must expire and be swept before downgrade';
    END IF;
END $$;

DROP TABLE analysis_pack_receipt;
COMMIT;
