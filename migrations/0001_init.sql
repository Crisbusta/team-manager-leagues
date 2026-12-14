-- Baseline schema of the leagues service: leagues, their series and the
-- teams registered in them. Idempotent, so databases created earlier by
-- init.sql are adopted as they are.
--
-- Each service owns its tables: user and team ids are kept as plain values,
-- without foreign keys to other services' tables.

CREATE TABLE IF NOT EXISTS leagues (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    slug TEXT NOT NULL UNIQUE,
    region TEXT NOT NULL,
    created_by TEXT NOT NULL, -- user id (auth service)
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS series (
    id TEXT PRIMARY KEY,
    league_id TEXT NOT NULL REFERENCES leagues(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    format TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(league_id, name)
);

CREATE UNIQUE INDEX IF NOT EXISTS series_league_name_lower_uidx ON series (league_id, lower(name));

CREATE TABLE IF NOT EXISTS team_registrations (
    id TEXT PRIMARY KEY,
    team_id TEXT NOT NULL, -- team id (clubs service)
    series_id TEXT NOT NULL REFERENCES series(id) ON DELETE CASCADE,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(team_id, series_id)
);

-- Databases created by the old init.sql: drop its foreign keys into other
-- services' tables.
ALTER TABLE leagues DROP CONSTRAINT IF EXISTS leagues_created_by_fkey;
ALTER TABLE team_registrations DROP CONSTRAINT IF EXISTS team_registrations_team_id_fkey;
