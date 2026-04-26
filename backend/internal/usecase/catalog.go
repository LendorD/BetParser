package usecase

import (
	"context"

	"github.com/lendor/betparser/backend/internal/domain"
	"github.com/lendor/betparser/backend/internal/repository"
)

type CatalogUseCase struct {
	teams   repository.TeamRepository
	matches repository.MatchRepository
	heroes  repository.HeroRepository
}

func NewCatalogUseCase(teams repository.TeamRepository, matches repository.MatchRepository, heroes repository.HeroRepository) *CatalogUseCase {
	return &CatalogUseCase{
		teams:   teams,
		matches: matches,
		heroes:  heroes,
	}
}

func (uc *CatalogUseCase) ListTeams(ctx context.Context, opts repository.ListOptions) ([]domain.Team, error) {
	return uc.teams.List(ctx, opts.WithDefaults(50, 200))
}

func (uc *CatalogUseCase) ListTier1Teams(ctx context.Context, opts repository.ListOptions) ([]domain.Team, error) {
	return uc.teams.ListTier1(ctx, opts.WithDefaults(20, 50))
}

func (uc *CatalogUseCase) GetTeam(ctx context.Context, id int64) (domain.Team, error) {
	return uc.teams.GetByID(ctx, id)
}

func (uc *CatalogUseCase) ListTeamMatches(ctx context.Context, teamID int64, opts repository.ListOptions) ([]domain.Match, error) {
	return uc.matches.ListByTeam(ctx, teamID, opts.WithDefaults(25, 100))
}

func (uc *CatalogUseCase) ListMatches(ctx context.Context, opts repository.ListOptions) ([]domain.Match, error) {
	return uc.matches.List(ctx, opts.WithDefaults(50, 200))
}

func (uc *CatalogUseCase) GetMatch(ctx context.Context, id int64) (domain.Match, error) {
	return uc.matches.GetByID(ctx, id)
}

func (uc *CatalogUseCase) ListHeroes(ctx context.Context, opts repository.ListOptions) ([]domain.Hero, error) {
	return uc.heroes.List(ctx, opts.WithDefaults(150, 200))
}

func (uc *CatalogUseCase) GetHeroStats(ctx context.Context, id int64) (domain.Hero, error) {
	return uc.heroes.GetByID(ctx, id)
}
