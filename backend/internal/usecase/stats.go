package usecase

import (
	"context"

	"github.com/lendor/betparser/backend/internal/domain"
	"github.com/lendor/betparser/backend/internal/repository"
)

type StatsUseCase struct {
	drafts repository.DraftRepository
}

func NewStatsUseCase(drafts repository.DraftRepository) *StatsUseCase {
	return &StatsUseCase{drafts: drafts}
}

func (uc *StatsUseCase) HeroDraftStats(ctx context.Context, teamIDs []int64, limit int) ([]domain.HeroDraftStat, error) {
	return uc.drafts.HeroDraftStats(ctx, teamIDs, limit)
}
