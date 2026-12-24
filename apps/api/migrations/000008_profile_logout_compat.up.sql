BEGIN;
SET LOCAL lock_timeout = '5s';

-- API 0.5.0 reads preferences and categories even for a guest. Keep both
-- columns empty after logout, including when traffic returns to that API.
ALTER TABLE analysis_profile
    ADD COLUMN saved_preferences text,
    ADD COLUMN saved_categories text[],
    DROP CONSTRAINT analysis_profile_check1;

UPDATE analysis_profile
SET saved_preferences = preferences, saved_categories = categories,
    preferences = '', categories = '{}'
WHERE signed_out AND demo_provider = 'guest';

ALTER TABLE analysis_profile ADD CONSTRAINT analysis_profile_settings_check CHECK (
    CASE WHEN signed_out THEN
        demo_provider = 'guest' AND share_hash IS NULL AND preferences = '' AND cardinality(categories) = 0
        AND saved_preferences IS NOT NULL AND saved_preferences <> '' AND saved_categories IS NOT NULL
    ELSE
        saved_preferences IS NULL AND saved_categories IS NULL AND
        (preferences <> '' OR (demo_provider <> 'guest' AND cardinality(categories) = 0 AND share_hash IS NULL))
    END
);

-- Both versions use the same upsert. The previous version cannot set signed_out.
CREATE FUNCTION analysis_switch_profile_settings() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.signed_out THEN
        IF NEW.demo_provider <> 'guest' AND NEW.preferences = '' THEN
            NEW.preferences := OLD.saved_preferences;
            NEW.categories := OLD.saved_categories;
        END IF;
        NEW.signed_out := false;
        NEW.saved_preferences := NULL;
        NEW.saved_categories := NULL;
    ELSIF NEW.signed_out THEN
        NEW.saved_preferences := OLD.preferences;
        NEW.saved_categories := OLD.categories;
        NEW.preferences := '';
        NEW.categories := '{}';
    END IF;
    RETURN NEW;
END
$$;

CREATE TRIGGER analysis_switch_profile_settings
BEFORE UPDATE OF demo_provider ON analysis_profile
FOR EACH ROW WHEN (OLD.signed_out OR NEW.signed_out)
EXECUTE FUNCTION analysis_switch_profile_settings();
COMMIT;
