package postgres

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lendor/betparser/backend/internal/domain"
	"github.com/lendor/betparser/backend/internal/repository"
)

type MatchRepo struct {
	db *pgxpool.Pool
}

func NewMatchRepo(db *pgxpool.Pool) *MatchRepo {
	return &MatchRepo{db: db}
}

func (r *MatchRepo) List(ctx context.Context, opts repository.ListOptions) ([]domain.Match, error) {
	rows, err := r.db.Query(ctx, `
		SELECT m.id, m.radiant_team_id, m.dire_team_id, m.radiant_name, m.dire_name, m.tournament_id, m.patch_id, m.series_id,
			m.series_type, m.best_of, m.stage, m.duration_seconds, m.start_time, m.radiant_score, m.dire_score, m.radiant_win,
			m.winner_team_id, m.status, m.created_at, m.updated_at
		FROM matches m
		LEFT JOIN teams rt ON rt.id = m.radiant_team_id
		LEFT JOIN teams dt ON dt.id = m.dire_team_id
		WHERE (cardinality($3::bigint[]) = 0 OR m.radiant_team_id = ANY($3) OR m.dire_team_id = ANY($3))
			AND ($4::text = '' OR lower(coalesce(rt.name, m.radiant_name, '')) LIKE '%' || lower($4) || '%'
				OR lower(coalesce(dt.name, m.dire_name, '')) LIKE '%' || lower($4) || '%'
				OR m.radiant_team_id::text = $4 OR m.dire_team_id::text = $4)
			AND ($5::text = '' OR m.status = $5)
			AND ($6::boolean = false OR m.start_time >= now() - interval '6 hours')
		ORDER BY CASE WHEN $6::boolean THEN m.start_time END ASC, m.start_time DESC
		LIMIT $1 OFFSET $2
	`, opts.Limit, opts.Offset, opts.TeamIDs, opts.Query, string(opts.Status), opts.UpcomingOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := make([]domain.Match, 0)
	for rows.Next() {
		match, err := scanMatch(rows)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}
	return matches, rows.Err()
}

func (r *MatchRepo) GetByID(ctx context.Context, id int64) (domain.Match, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, radiant_team_id, dire_team_id, radiant_name, dire_name, tournament_id, patch_id, series_id,
			series_type, best_of, stage, duration_seconds, start_time, radiant_score, dire_score, radiant_win,
			winner_team_id, status, created_at, updated_at
		FROM matches
		WHERE id = $1
	`, id)
	return scanMatch(row)
}

func (r *MatchRepo) ListByTeam(ctx context.Context, teamID int64, opts repository.ListOptions) ([]domain.Match, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, radiant_team_id, dire_team_id, radiant_name, dire_name, tournament_id, patch_id, series_id,
			series_type, best_of, stage, duration_seconds, start_time, radiant_score, dire_score, radiant_win,
			winner_team_id, status, created_at, updated_at
		FROM matches
		WHERE radiant_team_id = $1 OR dire_team_id = $1
		ORDER BY start_time DESC
		LIMIT $2 OFFSET $3
	`, teamID, opts.Limit, opts.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := make([]domain.Match, 0)
	for rows.Next() {
		match, err := scanMatch(rows)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}
	return matches, rows.Err()
}

func (r *MatchRepo) UpsertMany(ctx context.Context, matches []domain.Match) error {
	if len(matches) == 0 {
		return nil
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	batch := &pgx.Batch{}
	for _, match := range matches {
		batch.Queue(`
			INSERT INTO matches (
				id, radiant_team_id, dire_team_id, radiant_name, dire_name, tournament_id, patch_id, series_id,
				series_type, best_of, stage, duration_seconds, start_time, radiant_score, dire_score, radiant_win,
				winner_team_id, status
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
			ON CONFLICT (id) DO UPDATE SET
				radiant_team_id = EXCLUDED.radiant_team_id,
				dire_team_id = EXCLUDED.dire_team_id,
				radiant_name = COALESCE(EXCLUDED.radiant_name, matches.radiant_name),
				dire_name = COALESCE(EXCLUDED.dire_name, matches.dire_name),
				tournament_id = COALESCE(EXCLUDED.tournament_id, matches.tournament_id),
				patch_id = COALESCE(EXCLUDED.patch_id, matches.patch_id),
				series_id = COALESCE(EXCLUDED.series_id, matches.series_id),
				series_type = EXCLUDED.series_type,
				best_of = EXCLUDED.best_of,
				stage = COALESCE(EXCLUDED.stage, matches.stage),
				duration_seconds = EXCLUDED.duration_seconds,
				start_time = EXCLUDED.start_time,
				radiant_score = EXCLUDED.radiant_score,
				dire_score = EXCLUDED.dire_score,
				radiant_win = EXCLUDED.radiant_win,
				winner_team_id = EXCLUDED.winner_team_id,
				status = EXCLUDED.status,
				updated_at = now()
		`,
			match.ID,
			match.RadiantTeamID,
			match.DireTeamID,
			nullString(match.RadiantName),
			nullString(match.DireName),
			nullInt64(match.TournamentID),
			nullInt64(match.PatchID),
			nullInt64(match.SeriesID),
			match.SeriesType,
			match.BestOf,
			nullString(match.Stage),
			match.DurationSeconds,
			match.StartTime,
			match.RadiantScore,
			match.DireScore,
			nullBool(match.RadiantWin),
			nullInt64(match.WinnerTeamID),
			string(match.Status),
		)
	}

	results := tx.SendBatch(ctx, batch)
	for range matches {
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

func scanMatch(row rowScanner) (domain.Match, error) {
	var match domain.Match
	var radiantName, direName, stage, status sql.NullString
	var tournamentID, patchID, seriesID, winnerTeamID sql.NullInt64
	var radiantWin sql.NullBool

	err := row.Scan(
		&match.ID,
		&match.RadiantTeamID,
		&match.DireTeamID,
		&radiantName,
		&direName,
		&tournamentID,
		&patchID,
		&seriesID,
		&match.SeriesType,
		&match.BestOf,
		&stage,
		&match.DurationSeconds,
		&match.StartTime,
		&match.RadiantScore,
		&match.DireScore,
		&radiantWin,
		&winnerTeamID,
		&status,
		&match.CreatedAt,
		&match.UpdatedAt,
	)
	if err != nil {
		return domain.Match{}, err
	}

	match.RadiantName = stringValue(radiantName)
	match.DireName = stringValue(direName)
	match.TournamentID = ptrInt64(tournamentID)
	match.PatchID = ptrInt64(patchID)
	match.SeriesID = ptrInt64(seriesID)
	match.Stage = stringValue(stage)
	match.RadiantWin = ptrBool(radiantWin)
	match.WinnerTeamID = ptrInt64(winnerTeamID)
	match.Status = domain.MatchStatus(stringValue(status))
	if match.Status == "" {
		match.Status = domain.MatchStatusUnknown
	}
	return match, nil
}
