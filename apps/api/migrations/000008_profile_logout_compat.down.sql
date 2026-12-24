BEGIN;
SET LOCAL lock_timeout = '5s';

DROP TRIGGER analysis_switch_profile_settings ON analysis_profile;
DROP FUNCTION analysis_switch_profile_settings();
ALTER TABLE analysis_profile DROP CONSTRAINT analysis_profile_settings_check;
UPDATE analysis_profile
SET preferences = saved_preferences, categories = saved_categories
WHERE signed_out;
ALTER TABLE analysis_profile
    DROP COLUMN saved_preferences,
    DROP COLUMN saved_categories,
    ADD CONSTRAINT analysis_profile_check1 CHECK (
        preferences <> '' OR (demo_provider <> 'guest' AND cardinality(categories) = 0 AND share_hash IS NULL)
    );
COMMIT;
