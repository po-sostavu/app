BEGIN;

CREATE TABLE analysis_provider_slot (
    slot smallint PRIMARY KEY CHECK (slot IN (1, 2)),
    ticket uuid UNIQUE,
    held_until timestamptz,
    CHECK ((ticket IS NULL) = (held_until IS NULL))
);
INSERT INTO analysis_provider_slot (slot) VALUES (1), (2);

CREATE TABLE analysis_provider_budget (
    period text PRIMARY KEY CHECK (period IN ('minute','day')),
    window_start timestamptz NOT NULL,
    reserved integer NOT NULL CHECK (reserved >= 0)
);
INSERT INTO analysis_provider_budget (period, window_start, reserved)
VALUES ('minute', date_trunc('minute', now(), 'UTC'), 0),
       ('day', date_trunc('day', now(), 'UTC'), 0);

GRANT SELECT ON analysis_provider_slot, analysis_provider_budget TO posostavu_app;
GRANT UPDATE (ticket, held_until) ON analysis_provider_slot TO posostavu_app;
GRANT UPDATE (window_start, reserved) ON analysis_provider_budget TO posostavu_app;

COMMIT;
