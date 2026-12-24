BEGIN;

CREATE TABLE analysis_profile (
    profile_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    guest_hash bytea NOT NULL UNIQUE REFERENCES analysis_guest (guest_hash) ON DELETE CASCADE,
    demo_provider text NOT NULL CHECK (demo_provider IN ('guest','vk','yandex')),
    preferences text NOT NULL CHECK (char_length(preferences) <= 500),
    categories text[] NOT NULL CHECK (cardinality(categories) <= 4 AND
        categories <@ ARRAY['affordable','midrange','premium','luxury']),
    revision uuid NOT NULL DEFAULT gen_random_uuid(),
    share_hash bytea UNIQUE CHECK (octet_length(share_hash) = 32),
    share_expires timestamptz,
    CHECK ((share_hash IS NULL) = (share_expires IS NULL)),
    CHECK (preferences <> '' OR (demo_provider <> 'guest' AND cardinality(categories) = 0 AND share_hash IS NULL))
);

CREATE TABLE analysis_profile_command (
    guest_hash bytea NOT NULL REFERENCES analysis_guest (guest_hash) ON DELETE CASCADE,
    request_key uuid NOT NULL,
    fingerprint bytea NOT NULL CHECK (octet_length(fingerprint) = 32),
    revision uuid,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (guest_hash,request_key)
);
CREATE INDEX analysis_profile_command_created ON analysis_profile_command (created_at);

GRANT SELECT, INSERT, DELETE ON analysis_profile, analysis_profile_command TO posostavu_app;
GRANT UPDATE (demo_provider,preferences,categories,revision,share_hash,share_expires)
    ON analysis_profile TO posostavu_app;

COMMIT;
