CREATE TABLE teams (
    id BIGINT PRIMARY KEY,
    name TEXT NOT NULL,
    tag TEXT,
    logo_url TEXT,
    country TEXT,
    rating DOUBLE PRECISION DEFAULT 0,
    wins INTEGER NOT NULL DEFAULT 0,
    losses INTEGER NOT NULL DEFAULT 0,
    last_match_time TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE players (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT NOT NULL UNIQUE,
    team_id BIGINT REFERENCES teams(id) ON DELETE SET NULL,
    nickname TEXT NOT NULL,
    full_name TEXT,
    role TEXT,
    country TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE tournaments (
    id BIGINT PRIMARY KEY,
    name TEXT NOT NULL,
    tier TEXT,
    region TEXT,
    start_date TIMESTAMPTZ,
    end_date TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE patches (
    id BIGSERIAL PRIMARY KEY,
    version TEXT NOT NULL UNIQUE,
    name TEXT,
    start_date TIMESTAMPTZ,
    end_date TIMESTAMPTZ,
    is_current BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX patches_current_unique ON patches (is_current) WHERE is_current = true;

CREATE TABLE heroes (
    id BIGINT PRIMARY KEY,
    name TEXT NOT NULL,
    localized_name TEXT NOT NULL,
    primary_attr TEXT,
    attack_type TEXT,
    roles TEXT[] NOT NULL DEFAULT '{}',
    image_url TEXT,
    icon_url TEXT,
    pro_pick INTEGER NOT NULL DEFAULT 0,
    pro_win INTEGER NOT NULL DEFAULT 0,
    pro_ban INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE matches (
    id BIGINT PRIMARY KEY,
    radiant_team_id BIGINT NOT NULL REFERENCES teams(id),
    dire_team_id BIGINT NOT NULL REFERENCES teams(id),
    radiant_name TEXT,
    dire_name TEXT,
    tournament_id BIGINT REFERENCES tournaments(id) ON DELETE SET NULL,
    patch_id BIGINT REFERENCES patches(id) ON DELETE SET NULL,
    series_id BIGINT,
    series_type INTEGER NOT NULL DEFAULT 0,
    best_of INTEGER NOT NULL DEFAULT 1,
    stage TEXT,
    duration_seconds INTEGER NOT NULL DEFAULT 0,
    start_time TIMESTAMPTZ NOT NULL,
    radiant_score INTEGER NOT NULL DEFAULT 0,
    dire_score INTEGER NOT NULL DEFAULT 0,
    radiant_win BOOLEAN,
    winner_team_id BIGINT REFERENCES teams(id) ON DELETE SET NULL,
    status TEXT NOT NULL DEFAULT 'unknown',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT matches_different_teams CHECK (radiant_team_id <> dire_team_id),
    CONSTRAINT matches_best_of_positive CHECK (best_of > 0)
);

CREATE INDEX matches_start_time_idx ON matches (start_time DESC);
CREATE INDEX matches_radiant_team_time_idx ON matches (radiant_team_id, start_time DESC);
CREATE INDEX matches_dire_team_time_idx ON matches (dire_team_id, start_time DESC);
CREATE INDEX matches_tournament_idx ON matches (tournament_id);
CREATE INDEX matches_patch_idx ON matches (patch_id);
CREATE INDEX matches_winner_idx ON matches (winner_team_id);

CREATE TABLE draft_items (
    id BIGSERIAL PRIMARY KEY,
    match_id BIGINT NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    hero_id BIGINT NOT NULL REFERENCES heroes(id),
    is_pick BOOLEAN NOT NULL,
    order_index INTEGER NOT NULL,
    side TEXT NOT NULL DEFAULT 'unknown',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (match_id, order_index)
);

CREATE INDEX draft_items_match_team_idx ON draft_items (match_id, team_id);
CREATE INDEX draft_items_hero_idx ON draft_items (hero_id);

CREATE TABLE match_stats (
    id BIGSERIAL PRIMARY KEY,
    match_id BIGINT NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    side TEXT NOT NULL,
    kills INTEGER NOT NULL DEFAULT 0,
    deaths INTEGER NOT NULL DEFAULT 0,
    towers_destroyed INTEGER NOT NULL DEFAULT 0,
    roshan_kills INTEGER NOT NULL DEFAULT 0,
    gold_per_minute DOUBLE PRECISION NOT NULL DEFAULT 0,
    xp_per_minute DOUBLE PRECISION NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (match_id, team_id)
);

CREATE INDEX match_stats_team_idx ON match_stats (team_id);

CREATE TABLE predictions (
    id BIGSERIAL PRIMARY KEY,
    match_id BIGINT UNIQUE REFERENCES matches(id) ON DELETE SET NULL,
    team_a_id BIGINT NOT NULL REFERENCES teams(id),
    team_b_id BIGINT NOT NULL REFERENCES teams(id),
    team_a_name TEXT NOT NULL,
    team_b_name TEXT NOT NULL,
    team_a_win_probability DOUBLE PRECISION NOT NULL,
    team_b_win_probability DOUBLE PRECISION NOT NULL,
    confidence DOUBLE PRECISION NOT NULL,
    summary TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT predictions_different_teams CHECK (team_a_id <> team_b_id),
    CONSTRAINT predictions_probability_range CHECK (
        team_a_win_probability >= 0 AND team_a_win_probability <= 1
        AND team_b_win_probability >= 0 AND team_b_win_probability <= 1
    )
);

CREATE INDEX predictions_match_idx ON predictions (match_id);
CREATE INDEX predictions_team_pair_idx ON predictions (team_a_id, team_b_id);

CREATE TABLE prediction_factors (
    id BIGSERIAL PRIMARY KEY,
    prediction_id BIGINT NOT NULL REFERENCES predictions(id) ON DELETE CASCADE,
    key TEXT NOT NULL,
    name TEXT NOT NULL,
    weight DOUBLE PRECISION NOT NULL,
    team_a_score DOUBLE PRECISION NOT NULL,
    team_b_score DOUBLE PRECISION NOT NULL,
    impact DOUBLE PRECISION NOT NULL,
    explanation TEXT NOT NULL
);

CREATE INDEX prediction_factors_prediction_idx ON prediction_factors (prediction_id);
