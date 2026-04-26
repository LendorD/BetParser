package postgres

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lendor/betparser/backend/internal/domain"
	"github.com/lendor/betparser/backend/internal/repository"
)

type HeroRepo struct {
	db *pgxpool.Pool
}

func NewHeroRepo(db *pgxpool.Pool) *HeroRepo {
	return &HeroRepo{db: db}
}

func (r *HeroRepo) List(ctx context.Context, opts repository.ListOptions) ([]domain.Hero, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, localized_name, primary_attr, attack_type, roles, image_url, icon_url, pro_pick, pro_win, pro_ban, created_at, updated_at
		FROM heroes
		ORDER BY localized_name ASC
		LIMIT $1 OFFSET $2
	`, opts.Limit, opts.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	heroes := make([]domain.Hero, 0)
	for rows.Next() {
		hero, err := scanHero(rows)
		if err != nil {
			return nil, err
		}
		heroes = append(heroes, hero)
	}
	return heroes, rows.Err()
}

func (r *HeroRepo) GetByID(ctx context.Context, id int64) (domain.Hero, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, name, localized_name, primary_attr, attack_type, roles, image_url, icon_url, pro_pick, pro_win, pro_ban, created_at, updated_at
		FROM heroes
		WHERE id = $1
	`, id)
	return scanHero(row)
}

func (r *HeroRepo) UpsertMany(ctx context.Context, heroes []domain.Hero) error {
	if len(heroes) == 0 {
		return nil
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	batch := &pgx.Batch{}
	for _, hero := range heroes {
		batch.Queue(`
			INSERT INTO heroes (id, name, localized_name, primary_attr, attack_type, roles, image_url, icon_url, pro_pick, pro_win, pro_ban)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			ON CONFLICT (id) DO UPDATE SET
				name = EXCLUDED.name,
				localized_name = EXCLUDED.localized_name,
				primary_attr = EXCLUDED.primary_attr,
				attack_type = EXCLUDED.attack_type,
				roles = EXCLUDED.roles,
				image_url = COALESCE(EXCLUDED.image_url, heroes.image_url),
				icon_url = COALESCE(EXCLUDED.icon_url, heroes.icon_url),
				pro_pick = EXCLUDED.pro_pick,
				pro_win = EXCLUDED.pro_win,
				pro_ban = EXCLUDED.pro_ban,
				updated_at = now()
		`, hero.ID, hero.Name, hero.LocalizedName, nullString(hero.PrimaryAttr), nullString(hero.AttackType), hero.Roles, nullString(hero.ImageURL), nullString(hero.IconURL), hero.ProPick, hero.ProWin, hero.ProBan)
	}

	results := tx.SendBatch(ctx, batch)
	for range heroes {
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

func scanHero(row rowScanner) (domain.Hero, error) {
	return scanHeroWithExtra(row)
}

func scanHeroWithExtra(row rowScanner, extra ...any) (domain.Hero, error) {
	var hero domain.Hero
	var primaryAttr, attackType, imageURL, iconURL sql.NullString

	dest := []any{
		&hero.ID,
		&hero.Name,
		&hero.LocalizedName,
		&primaryAttr,
		&attackType,
		&hero.Roles,
		&imageURL,
		&iconURL,
		&hero.ProPick,
		&hero.ProWin,
		&hero.ProBan,
		&hero.CreatedAt,
		&hero.UpdatedAt,
	}
	dest = append(dest, extra...)

	err := row.Scan(dest...)
	if err != nil {
		return domain.Hero{}, err
	}

	hero.PrimaryAttr = stringValue(primaryAttr)
	hero.AttackType = stringValue(attackType)
	hero.ImageURL = stringValue(imageURL)
	hero.IconURL = stringValue(iconURL)
	return hero, nil
}
