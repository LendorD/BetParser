package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lendor/betparser/backend/internal/domain"
)

type TournamentRepo struct {
	db *pgxpool.Pool
}

func NewTournamentRepo(db *pgxpool.Pool) *TournamentRepo {
	return &TournamentRepo{db: db}
}

func (r *TournamentRepo) UpsertMany(ctx context.Context, tournaments []domain.Tournament) error {
	if len(tournaments) == 0 {
		return nil
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	batch := &pgx.Batch{}
	queued := 0
	for _, tournament := range tournaments {
		if tournament.Name == "" {
			continue
		}
		batch.Queue(`
			INSERT INTO tournaments (id, name, tier, region, start_date, end_date)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (id) DO UPDATE SET
				name = EXCLUDED.name,
				tier = COALESCE(EXCLUDED.tier, tournaments.tier),
				region = COALESCE(EXCLUDED.region, tournaments.region),
				start_date = COALESCE(EXCLUDED.start_date, tournaments.start_date),
				end_date = COALESCE(EXCLUDED.end_date, tournaments.end_date),
				updated_at = now()
		`, tournament.ID, tournament.Name, nullString(tournament.Tier), nullString(tournament.Region), nullTime(tournament.StartDate), nullTime(tournament.EndDate))
		queued++
	}
	if queued == 0 {
		return nil
	}

	results := tx.SendBatch(ctx, batch)
	for range queued {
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
