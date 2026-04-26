package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lendor/betparser/backend/internal/domain"
)

type StatsRepo struct {
	db *pgxpool.Pool
}

func NewStatsRepo(db *pgxpool.Pool) *StatsRepo {
	return &StatsRepo{db: db}
}

func (r *StatsRepo) TeamRecentWinrate(ctx context.Context, teamID int64, limit int) (domain.WinrateStat, error) {
	var matches, wins int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)::int, COALESCE(SUM(CASE WHEN winner_team_id = $1 THEN 1 ELSE 0 END), 0)::int
		FROM (
			SELECT winner_team_id
			FROM matches
			WHERE (radiant_team_id = $1 OR dire_team_id = $1) AND winner_team_id IS NOT NULL
			ORDER BY start_time DESC
			LIMIT $2
		) recent
	`, teamID, limit).Scan(&matches, &wins)
	if err != nil {
		return domain.WinrateStat{}, err
	}
	return domain.NewWinrateStat(matches, wins), nil
}

func (r *StatsRepo) TeamPatchWinrate(ctx context.Context, teamID int64, patchID int64, limit int) (domain.WinrateStat, error) {
	var matches, wins int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)::int, COALESCE(SUM(CASE WHEN winner_team_id = $1 THEN 1 ELSE 0 END), 0)::int
		FROM (
			SELECT winner_team_id
			FROM matches
			WHERE (radiant_team_id = $1 OR dire_team_id = $1)
				AND patch_id = $2
				AND winner_team_id IS NOT NULL
			ORDER BY start_time DESC
			LIMIT $3
		) recent
	`, teamID, patchID, limit).Scan(&matches, &wins)
	if err != nil {
		return domain.WinrateStat{}, err
	}
	return domain.NewWinrateStat(matches, wins), nil
}

func (r *StatsRepo) TeamTournamentWinrate(ctx context.Context, teamID int64, tournamentID int64, limit int) (domain.WinrateStat, error) {
	var matches, wins int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)::int, COALESCE(SUM(CASE WHEN winner_team_id = $1 THEN 1 ELSE 0 END), 0)::int
		FROM (
			SELECT winner_team_id
			FROM matches
			WHERE (radiant_team_id = $1 OR dire_team_id = $1)
				AND tournament_id = $2
				AND winner_team_id IS NOT NULL
			ORDER BY start_time DESC
			LIMIT $3
		) recent
	`, teamID, tournamentID, limit).Scan(&matches, &wins)
	if err != nil {
		return domain.WinrateStat{}, err
	}
	return domain.NewWinrateStat(matches, wins), nil
}

func (r *StatsRepo) TeamSideWinrate(ctx context.Context, teamID int64, side domain.Side, limit int) (domain.WinrateStat, error) {
	var condition string
	switch side {
	case domain.SideRadiant:
		condition = "radiant_team_id = $1"
	case domain.SideDire:
		condition = "dire_team_id = $1"
	default:
		return domain.NewWinrateStat(0, 0), nil
	}

	query := `
		SELECT COUNT(*)::int, COALESCE(SUM(CASE WHEN winner_team_id = $1 THEN 1 ELSE 0 END), 0)::int
		FROM (
			SELECT winner_team_id
			FROM matches
			WHERE ` + condition + ` AND winner_team_id IS NOT NULL
			ORDER BY start_time DESC
			LIMIT $2
		) recent
	`
	var matches, wins int
	err := r.db.QueryRow(ctx, query, teamID, limit).Scan(&matches, &wins)
	if err != nil {
		return domain.WinrateStat{}, err
	}
	return domain.NewWinrateStat(matches, wins), nil
}

func (r *StatsRepo) HeadToHeadWinrate(ctx context.Context, teamAID, teamBID int64, limit int) (domain.HeadToHeadStat, error) {
	var matches, teamAWins, teamBWins int
	err := r.db.QueryRow(ctx, `
		SELECT
			COUNT(*)::int,
			COALESCE(SUM(CASE WHEN winner_team_id = $1 THEN 1 ELSE 0 END), 0)::int,
			COALESCE(SUM(CASE WHEN winner_team_id = $2 THEN 1 ELSE 0 END), 0)::int
		FROM (
			SELECT winner_team_id
			FROM matches
			WHERE (
				(radiant_team_id = $1 AND dire_team_id = $2)
				OR (radiant_team_id = $2 AND dire_team_id = $1)
			)
			AND winner_team_id IS NOT NULL
			ORDER BY start_time DESC
			LIMIT $3
		) recent
	`, teamAID, teamBID, limit).Scan(&matches, &teamAWins, &teamBWins)
	if err != nil {
		return domain.HeadToHeadStat{}, err
	}
	return domain.NewHeadToHeadStat(matches, teamAWins, teamBWins), nil
}

func (r *StatsRepo) HeroProWinrates(ctx context.Context, heroIDs []int64) (map[int64]domain.HeroAggregateStat, error) {
	result := make(map[int64]domain.HeroAggregateStat, len(heroIDs))
	if len(heroIDs) == 0 {
		return result, nil
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, pro_pick, pro_win
		FROM heroes
		WHERE id = ANY($1)
	`, heroIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var heroID int64
		var matches, wins int
		if err := rows.Scan(&heroID, &matches, &wins); err != nil {
			return nil, err
		}
		result[heroID] = domain.HeroAggregateStat{
			HeroID:  heroID,
			Matches: matches,
			Wins:    wins,
			Winrate: domain.NewWinrateStat(matches, wins).Winrate,
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *StatsRepo) TeamHeroWinrates(ctx context.Context, teamID int64, heroIDs []int64) (map[int64]domain.HeroAggregateStat, error) {
	result := make(map[int64]domain.HeroAggregateStat, len(heroIDs))
	if len(heroIDs) == 0 {
		return result, nil
	}

	rows, err := r.db.Query(ctx, `
		SELECT
			di.hero_id,
			COUNT(*)::int AS matches,
			COALESCE(SUM(CASE WHEN m.winner_team_id = di.team_id THEN 1 ELSE 0 END), 0)::int AS wins
		FROM draft_items di
		JOIN matches m ON m.id = di.match_id
		WHERE di.team_id = $1
			AND di.is_pick = true
			AND di.hero_id = ANY($2)
		GROUP BY di.hero_id
	`, teamID, heroIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var heroID int64
		var matches, wins int
		if err := rows.Scan(&heroID, &matches, &wins); err != nil {
			return nil, err
		}
		result[heroID] = domain.HeroAggregateStat{
			HeroID:  heroID,
			Matches: matches,
			Wins:    wins,
			Winrate: domain.NewWinrateStat(matches, wins).Winrate,
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *StatsRepo) TeamAverageDuration(ctx context.Context, teamID int64, limit int) (domain.DurationStat, error) {
	var stat domain.DurationStat
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)::int, COALESCE(AVG(duration_seconds)::float8, 0)
		FROM (
			SELECT duration_seconds
			FROM matches
			WHERE (radiant_team_id = $1 OR dire_team_id = $1)
				AND duration_seconds > 0
				AND winner_team_id IS NOT NULL
			ORDER BY start_time DESC
			LIMIT $2
		) recent
	`, teamID, limit).Scan(&stat.Matches, &stat.AverageSeconds)
	if err != nil {
		return domain.DurationStat{}, err
	}
	return stat, nil
}
