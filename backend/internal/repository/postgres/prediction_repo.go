package postgres

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lendor/betparser/backend/internal/domain"
)

type PredictionRepo struct {
	db *pgxpool.Pool
}

func NewPredictionRepo(db *pgxpool.Pool) *PredictionRepo {
	return &PredictionRepo{db: db}
}

func (r *PredictionRepo) Save(ctx context.Context, prediction domain.Prediction) (domain.Prediction, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.Prediction{}, err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx, `
		INSERT INTO predictions (
			match_id, team_a_id, team_b_id, team_a_name, team_b_name,
			team_a_win_probability, team_b_win_probability, confidence, summary
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (match_id) DO UPDATE SET
			team_a_id = EXCLUDED.team_a_id,
			team_b_id = EXCLUDED.team_b_id,
			team_a_name = EXCLUDED.team_a_name,
			team_b_name = EXCLUDED.team_b_name,
			team_a_win_probability = EXCLUDED.team_a_win_probability,
			team_b_win_probability = EXCLUDED.team_b_win_probability,
			confidence = EXCLUDED.confidence,
			summary = EXCLUDED.summary,
			created_at = now()
		RETURNING id, created_at
	`,
		nullInt64(prediction.MatchID),
		prediction.TeamAID,
		prediction.TeamBID,
		prediction.TeamAName,
		prediction.TeamBName,
		prediction.TeamAWinProbability,
		prediction.TeamBWinProbability,
		prediction.Confidence,
		prediction.Summary,
	).Scan(&prediction.ID, &prediction.CreatedAt)
	if err != nil {
		return domain.Prediction{}, err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM prediction_factors WHERE prediction_id = $1`, prediction.ID); err != nil {
		return domain.Prediction{}, err
	}

	batch := &pgx.Batch{}
	for _, factor := range prediction.Factors {
		batch.Queue(`
			INSERT INTO prediction_factors (
				prediction_id, key, name, weight, team_a_score, team_b_score, impact, explanation
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id
		`, prediction.ID, factor.Key, factor.Name, factor.Weight, factor.TeamAScore, factor.TeamBScore, factor.Impact, factor.Explanation)
	}

	results := tx.SendBatch(ctx, batch)
	for i := range prediction.Factors {
		var id int64
		if err := results.QueryRow().Scan(&id); err != nil {
			results.Close()
			return domain.Prediction{}, err
		}
		prediction.Factors[i].ID = id
		prediction.Factors[i].PredictionID = prediction.ID
	}
	if err := results.Close(); err != nil {
		return domain.Prediction{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Prediction{}, err
	}
	return prediction, nil
}

func (r *PredictionRepo) GetByMatchID(ctx context.Context, matchID int64) (domain.Prediction, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, match_id, team_a_id, team_b_id, team_a_name, team_b_name,
			team_a_win_probability, team_b_win_probability, confidence, summary, created_at
		FROM predictions
		WHERE match_id = $1
	`, matchID)

	prediction, err := scanPrediction(row)
	if err != nil {
		return domain.Prediction{}, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, prediction_id, key, name, weight, team_a_score, team_b_score, impact, explanation
		FROM prediction_factors
		WHERE prediction_id = $1
		ORDER BY id ASC
	`, prediction.ID)
	if err != nil {
		return domain.Prediction{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var factor domain.PredictionFactor
		if err := rows.Scan(
			&factor.ID,
			&factor.PredictionID,
			&factor.Key,
			&factor.Name,
			&factor.Weight,
			&factor.TeamAScore,
			&factor.TeamBScore,
			&factor.Impact,
			&factor.Explanation,
		); err != nil {
			return domain.Prediction{}, err
		}
		prediction.Factors = append(prediction.Factors, factor)
	}
	if err := rows.Err(); err != nil {
		return domain.Prediction{}, err
	}

	return prediction, nil
}

func scanPrediction(row rowScanner) (domain.Prediction, error) {
	var prediction domain.Prediction
	var matchID sql.NullInt64

	err := row.Scan(
		&prediction.ID,
		&matchID,
		&prediction.TeamAID,
		&prediction.TeamBID,
		&prediction.TeamAName,
		&prediction.TeamBName,
		&prediction.TeamAWinProbability,
		&prediction.TeamBWinProbability,
		&prediction.Confidence,
		&prediction.Summary,
		&prediction.CreatedAt,
	)
	if err != nil {
		return domain.Prediction{}, err
	}
	prediction.MatchID = ptrInt64(matchID)
	return prediction, nil
}
