package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lendor/betparser/backend/internal/domain"
)

type DraftRepo struct {
	db *pgxpool.Pool
}

func NewDraftRepo(db *pgxpool.Pool) *DraftRepo {
	return &DraftRepo{db: db}
}

func (r *DraftRepo) UpsertDraftItems(ctx context.Context, items []domain.DraftItem) error {
	if len(items) == 0 {
		return nil
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	batch := &pgx.Batch{}
	for _, item := range items {
		batch.Queue(`
			INSERT INTO draft_items (match_id, team_id, hero_id, is_pick, order_index, side)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (match_id, order_index) DO UPDATE SET
				team_id = EXCLUDED.team_id,
				hero_id = EXCLUDED.hero_id,
				is_pick = EXCLUDED.is_pick,
				side = EXCLUDED.side
		`, item.MatchID, item.TeamID, item.HeroID, item.IsPick, item.Order, string(item.Side))
	}

	results := tx.SendBatch(ctx, batch)
	for range items {
		if _, err := results.Exec(); err != nil {
			results.Close()
			return err
		}
	}
	if err := results.Close(); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *DraftRepo) UpsertMatchStats(ctx context.Context, stats []domain.MatchStat) error {
	if len(stats) == 0 {
		return nil
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	batch := &pgx.Batch{}
	for _, stat := range stats {
		batch.Queue(`
			INSERT INTO match_stats (
				match_id, team_id, side, kills, deaths, towers_destroyed, roshan_kills, gold_per_minute, xp_per_minute
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (match_id, team_id) DO UPDATE SET
				side = EXCLUDED.side,
				kills = EXCLUDED.kills,
				deaths = EXCLUDED.deaths,
				towers_destroyed = EXCLUDED.towers_destroyed,
				roshan_kills = EXCLUDED.roshan_kills,
				gold_per_minute = EXCLUDED.gold_per_minute,
				xp_per_minute = EXCLUDED.xp_per_minute
		`, stat.MatchID, stat.TeamID, string(stat.Side), stat.Kills, stat.Deaths, stat.TowersDestroyed, stat.RoshanKills, stat.GoldPerMinute, stat.XPPerMinute)
	}

	results := tx.SendBatch(ctx, batch)
	for range stats {
		if _, err := results.Exec(); err != nil {
			results.Close()
			return err
		}
	}
	if err := results.Close(); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *DraftRepo) HeroDraftStats(ctx context.Context, teamIDs []int64, limit int) ([]domain.HeroDraftStat, error) {
	if limit <= 0 {
		limit = 50
	}

	rows, err := r.db.Query(ctx, `
		WITH pick_stats AS (
			SELECT
				di.hero_id,
				COUNT(*) FILTER (WHERE di.is_pick)::int AS picks,
				COALESCE(SUM(CASE WHEN di.is_pick AND m.winner_team_id = di.team_id THEN 1 ELSE 0 END), 0)::int AS wins,
				COUNT(*) FILTER (WHERE NOT di.is_pick)::int AS bans
			FROM draft_items di
			JOIN matches m ON m.id = di.match_id
			WHERE cardinality($1::bigint[]) = 0 OR di.team_id = ANY($1)
			GROUP BY di.hero_id
		)
		SELECT
			h.id, h.name, h.localized_name, h.primary_attr, h.attack_type, h.roles, h.image_url, h.icon_url,
			h.pro_pick, h.pro_win, h.pro_ban, h.created_at, h.updated_at,
			ps.picks, ps.wins, ps.bans
		FROM pick_stats ps
		JOIN heroes h ON h.id = ps.hero_id
		ORDER BY ps.picks DESC, ps.bans DESC, h.localized_name ASC
		LIMIT $2
	`, teamIDs, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make([]domain.HeroDraftStat, 0)
	for rows.Next() {
		var stat domain.HeroDraftStat
		hero, err := scanHeroWithExtra(rows, &stat.Picks, &stat.Wins, &stat.Bans)
		if err != nil {
			return nil, err
		}
		stat.Hero = hero
		stat.Winrate = domain.NewWinrateStat(stat.Picks, stat.Wins).Winrate
		stats = append(stats, stat)
	}
	return stats, rows.Err()
}
