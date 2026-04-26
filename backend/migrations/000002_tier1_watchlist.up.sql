CREATE TABLE IF NOT EXISTS tracked_teams (
    team_id BIGINT PRIMARY KEY REFERENCES teams(id) ON DELETE CASCADE,
    rank INTEGER NOT NULL,
    tier TEXT NOT NULL DEFAULT 'tier1',
    source TEXT NOT NULL,
    notes TEXT,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS tracked_teams_tier_rank_idx ON tracked_teams (tier, is_active, rank);
CREATE INDEX IF NOT EXISTS draft_items_team_hero_pick_idx ON draft_items (team_id, hero_id, is_pick);

INSERT INTO teams (id, name, tag)
VALUES
    (8291895, 'Tundra Esports', 'Tundra'),
    (9247354, 'Team Falcons', 'FLCN'),
    (7119388, 'Team Spirit', 'TSpirit'),
    (9572001, 'PARIVISION', 'PV'),
    (2163, 'Team Liquid', 'Liquid'),
    (9823272, 'Team Yandex', 'TY'),
    (9467224, 'Aurora Gaming', 'Aurora'),
    (8255888, 'BetBoom Team', 'BetBoom'),
    (36, 'Natus Vincere', 'NAVI'),
    (9338413, 'MOUZ', 'MOUZ'),
    (8261500, 'Xtreme Gaming', 'XG'),
    (9303484, 'HEROIC', 'HEROIC'),
    (9255039, '1WIN Team', '1W'),
    (9964962, 'GamerLegion', 'GL'),
    (7554697, 'Nigma Galaxy', 'NGX'),
    (55, 'Power Rangers', 'PR'),
    (2586976, 'OG', 'OG'),
    (726228, 'Vici Gaming', 'VG'),
    (9895392, 'Virtus.pro', 'VP'),
    (10108713, 'Breeki Cheeki', 'BC')
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    tag = EXCLUDED.tag,
    updated_at = now();

INSERT INTO tracked_teams (team_id, rank, tier, source, notes)
VALUES
    (8291895, 1, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (9247354, 2, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (7119388, 3, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (9572001, 4, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (2163, 5, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (9823272, 6, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (9467224, 7, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (8255888, 8, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (36, 9, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (9338413, 10, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (8261500, 11, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (9303484, 12, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (9255039, 13, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (9964962, 14, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (7554697, 15, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (55, 16, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (2586976, 17, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (726228, 18, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed'),
    (9895392, 19, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Current OpenDota VP id chosen by latest 2026 matches'),
    (10108713, 20, 'tier1', 'CyberScore 2026-04-17 + Liquipedia 2026-04-19', 'Tier 1 seed')
ON CONFLICT (team_id) DO UPDATE SET
    rank = EXCLUDED.rank,
    tier = EXCLUDED.tier,
    source = EXCLUDED.source,
    notes = EXCLUDED.notes,
    is_active = true,
    updated_at = now();
