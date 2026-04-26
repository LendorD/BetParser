package postgres

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lendor/betparser/backend/internal/domain"
	"github.com/lendor/betparser/backend/internal/repository"
)

type TeamRepo struct {
	db *pgxpool.Pool
}

func NewTeamRepo(db *pgxpool.Pool) *TeamRepo {
	return &TeamRepo{db: db}
}

func (r *TeamRepo) List(ctx context.Context, opts repository.ListOptions) ([]domain.Team, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, tag, logo_url, country, rating, wins, losses, last_match_time, created_at, updated_at
		FROM teams
		WHERE ($3::text = '' OR lower(name) LIKE '%' || lower($3) || '%' OR lower(coalesce(tag, '')) LIKE '%' || lower($3) || '%')
		ORDER BY rating DESC NULLS LAST, name ASC
		LIMIT $1 OFFSET $2
	`, opts.Limit, opts.Offset, opts.Query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teams := make([]domain.Team, 0)
	for rows.Next() {
		team, err := scanTeam(rows)
		if err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}
	return teams, rows.Err()
}

func (r *TeamRepo) ListTier1(ctx context.Context, opts repository.ListOptions) ([]domain.Team, error) {
	rows, err := r.db.Query(ctx, `
		SELECT t.id, t.name, t.tag, t.logo_url, t.country, t.rating, t.wins, t.losses, t.last_match_time, t.created_at, t.updated_at
		FROM tracked_teams tt
		JOIN teams t ON t.id = tt.team_id
		WHERE tt.is_active = true AND tt.tier = 'tier1'
			AND ($3::text = '' OR lower(t.name) LIKE '%' || lower($3) || '%' OR lower(coalesce(t.tag, '')) LIKE '%' || lower($3) || '%')
		ORDER BY tt.rank ASC, t.rating DESC NULLS LAST, t.name ASC
		LIMIT $1 OFFSET $2
	`, opts.Limit, opts.Offset, opts.Query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teams := make([]domain.Team, 0)
	for rows.Next() {
		team, err := scanTeam(rows)
		if err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}
	return teams, rows.Err()
}

func (r *TeamRepo) GetByID(ctx context.Context, id int64) (domain.Team, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, name, tag, logo_url, country, rating, wins, losses, last_match_time, created_at, updated_at
		FROM teams
		WHERE id = $1
	`, id)
	return scanTeam(row)
}

func (r *TeamRepo) UpsertMany(ctx context.Context, teams []domain.Team) error {
	if len(teams) == 0 {
		return nil
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	batch := &pgx.Batch{}
	for _, team := range teams {
		batch.Queue(`
			INSERT INTO teams (id, name, tag, logo_url, country, rating, wins, losses, last_match_time)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (id) DO UPDATE SET
				name = EXCLUDED.name,
				tag = COALESCE(EXCLUDED.tag, teams.tag),
				logo_url = COALESCE(EXCLUDED.logo_url, teams.logo_url),
				country = COALESCE(EXCLUDED.country, teams.country),
				rating = CASE WHEN EXCLUDED.rating <> 0 THEN EXCLUDED.rating ELSE teams.rating END,
				wins = CASE WHEN EXCLUDED.wins <> 0 THEN EXCLUDED.wins ELSE teams.wins END,
				losses = CASE WHEN EXCLUDED.losses <> 0 THEN EXCLUDED.losses ELSE teams.losses END,
				last_match_time = COALESCE(EXCLUDED.last_match_time, teams.last_match_time),
				updated_at = now()
		`, team.ID, team.Name, nullString(team.Tag), nullString(team.LogoURL), nullString(team.Country), team.Rating, team.Wins, team.Losses, nullTime(team.LastMatchTime))
	}

	results := tx.SendBatch(ctx, batch)
	for range teams {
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

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTeam(row rowScanner) (domain.Team, error) {
	var team domain.Team
	var tag, logoURL, country sql.NullString
	var rating sql.NullFloat64
	var lastMatch sql.NullTime

	err := row.Scan(
		&team.ID,
		&team.Name,
		&tag,
		&logoURL,
		&country,
		&rating,
		&team.Wins,
		&team.Losses,
		&lastMatch,
		&team.CreatedAt,
		&team.UpdatedAt,
	)
	if err != nil {
		return domain.Team{}, err
	}

	team.Tag = stringValue(tag)
	team.LogoURL = stringValue(logoURL)
	team.Country = stringValue(country)
	team.Rating = floatValue(rating)
	team.LastMatchTime = ptrTime(lastMatch)
	return team, nil
}
