package usecase

import (
	"context"
	"errors"

	"github.com/lendor/betparser/backend/internal/domain"
	"github.com/lendor/betparser/backend/internal/predictor"
	"github.com/lendor/betparser/backend/internal/repository"
)

type PredictionRequest struct {
	MatchID      *int64      `json:"match_id,omitempty"`
	TeamAID      int64       `json:"team_a_id,omitempty"`
	TeamBID      int64       `json:"team_b_id,omitempty"`
	TournamentID *int64      `json:"tournament_id,omitempty"`
	PatchID      *int64      `json:"patch_id,omitempty"`
	BestOf       int         `json:"best_of,omitempty"`
	Stage        string      `json:"stage,omitempty"`
	TeamASide    domain.Side `json:"team_a_side,omitempty"`
	TeamBSide    domain.Side `json:"team_b_side,omitempty"`
	TeamAPicks   []int64     `json:"team_a_picks,omitempty"`
	TeamBPicks   []int64     `json:"team_b_picks,omitempty"`
}

type PredictionUseCase struct {
	teams       repository.TeamRepository
	matches     repository.MatchRepository
	stats       repository.PredictionStatsRepository
	predictions repository.PredictionRepository
	predictor   predictor.Service
}

func NewPredictionUseCase(
	teams repository.TeamRepository,
	matches repository.MatchRepository,
	stats repository.PredictionStatsRepository,
	predictions repository.PredictionRepository,
	predictor predictor.Service,
) *PredictionUseCase {
	return &PredictionUseCase{
		teams:       teams,
		matches:     matches,
		stats:       stats,
		predictions: predictions,
		predictor:   predictor,
	}
}

func (uc *PredictionUseCase) Create(ctx context.Context, req PredictionRequest) (domain.Prediction, error) {
	if req.MatchID != nil && (req.TeamAID == 0 || req.TeamBID == 0) {
		match, err := uc.matches.GetByID(ctx, *req.MatchID)
		if err != nil {
			return domain.Prediction{}, err
		}
		req.TeamAID = match.RadiantTeamID
		req.TeamBID = match.DireTeamID
		req.TournamentID = firstInt64(req.TournamentID, match.TournamentID)
		req.PatchID = firstInt64(req.PatchID, match.PatchID)
		if req.BestOf == 0 {
			req.BestOf = match.BestOf
		}
		if req.Stage == "" {
			req.Stage = match.Stage
		}
		if req.TeamASide == "" || req.TeamASide == domain.SideUnknown {
			req.TeamASide = domain.SideRadiant
		}
		if req.TeamBSide == "" || req.TeamBSide == domain.SideUnknown {
			req.TeamBSide = domain.SideDire
		}
	}

	if req.TeamAID == 0 || req.TeamBID == 0 {
		return domain.Prediction{}, errors.New("team_a_id and team_b_id are required when match_id is not enough")
	}
	if req.TeamAID == req.TeamBID {
		return domain.Prediction{}, errors.New("team_a_id and team_b_id must be different")
	}
	if req.BestOf == 0 {
		req.BestOf = 3
	}

	teamA, err := uc.teams.GetByID(ctx, req.TeamAID)
	if err != nil {
		return domain.Prediction{}, err
	}
	teamB, err := uc.teams.GetByID(ctx, req.TeamBID)
	if err != nil {
		return domain.Prediction{}, err
	}

	recentA, err := uc.stats.TeamRecentWinrate(ctx, req.TeamAID, 10)
	if err != nil {
		return domain.Prediction{}, err
	}
	recentB, err := uc.stats.TeamRecentWinrate(ctx, req.TeamBID, 10)
	if err != nil {
		return domain.Prediction{}, err
	}
	h2h, err := uc.stats.HeadToHeadWinrate(ctx, req.TeamAID, req.TeamBID, 20)
	if err != nil {
		return domain.Prediction{}, err
	}
	durationA, err := uc.stats.TeamAverageDuration(ctx, req.TeamAID, 10)
	if err != nil {
		return domain.Prediction{}, err
	}
	durationB, err := uc.stats.TeamAverageDuration(ctx, req.TeamBID, 10)
	if err != nil {
		return domain.Prediction{}, err
	}

	teamCtxA := predictor.TeamContext{
		Team:            teamA,
		Recent:          recentA,
		AverageDuration: durationA,
		SideName:        normalizeSide(req.TeamASide),
	}
	teamCtxB := predictor.TeamContext{
		Team:            teamB,
		Recent:          recentB,
		AverageDuration: durationB,
		SideName:        normalizeSide(req.TeamBSide),
	}

	if req.PatchID != nil {
		teamCtxA.HasPatchContext = true
		teamCtxB.HasPatchContext = true
		teamCtxA.Patch, err = uc.stats.TeamPatchWinrate(ctx, req.TeamAID, *req.PatchID, 20)
		if err != nil {
			return domain.Prediction{}, err
		}
		teamCtxB.Patch, err = uc.stats.TeamPatchWinrate(ctx, req.TeamBID, *req.PatchID, 20)
		if err != nil {
			return domain.Prediction{}, err
		}
	}

	if req.TournamentID != nil {
		teamCtxA.HasTournamentContext = true
		teamCtxB.HasTournamentContext = true
		teamCtxA.Tournament, err = uc.stats.TeamTournamentWinrate(ctx, req.TeamAID, *req.TournamentID, 20)
		if err != nil {
			return domain.Prediction{}, err
		}
		teamCtxB.Tournament, err = uc.stats.TeamTournamentWinrate(ctx, req.TeamBID, *req.TournamentID, 20)
		if err != nil {
			return domain.Prediction{}, err
		}
	}

	if teamCtxA.SideName != domain.SideUnknown && teamCtxB.SideName != domain.SideUnknown {
		teamCtxA.HasSideContext = true
		teamCtxB.HasSideContext = true
		teamCtxA.Side, err = uc.stats.TeamSideWinrate(ctx, req.TeamAID, teamCtxA.SideName, 20)
		if err != nil {
			return domain.Prediction{}, err
		}
		teamCtxB.Side, err = uc.stats.TeamSideWinrate(ctx, req.TeamBID, teamCtxB.SideName, 20)
		if err != nil {
			return domain.Prediction{}, err
		}
	}

	heroIDs := append([]int64{}, req.TeamAPicks...)
	heroIDs = append(heroIDs, req.TeamBPicks...)
	heroStats, err := uc.stats.HeroProWinrates(ctx, heroIDs)
	if err != nil {
		return domain.Prediction{}, err
	}
	teamHeroStatsA, err := uc.stats.TeamHeroWinrates(ctx, req.TeamAID, req.TeamAPicks)
	if err != nil {
		return domain.Prediction{}, err
	}
	teamHeroStatsB, err := uc.stats.TeamHeroWinrates(ctx, req.TeamBID, req.TeamBPicks)
	if err != nil {
		return domain.Prediction{}, err
	}
	teamCtxA.DraftHeroWinrates = pickHeroStats(req.TeamAPicks, heroStats, teamHeroStatsA)
	teamCtxB.DraftHeroWinrates = pickHeroStats(req.TeamBPicks, heroStats, teamHeroStatsB)

	result := uc.predictor.Predict(predictor.Input{
		MatchID:    req.MatchID,
		TeamA:      teamCtxA,
		TeamB:      teamCtxB,
		HeadToHead: h2h,
		BestOf:     req.BestOf,
		Stage:      req.Stage,
	})

	return uc.predictions.Save(ctx, result)
}

func (uc *PredictionUseCase) GetByMatchID(ctx context.Context, matchID int64) (domain.Prediction, error) {
	return uc.predictions.GetByMatchID(ctx, matchID)
}

func firstInt64(current, fallback *int64) *int64 {
	if current != nil {
		return current
	}
	return fallback
}

func normalizeSide(side domain.Side) domain.Side {
	switch side {
	case domain.SideRadiant, domain.SideDire:
		return side
	default:
		return domain.SideUnknown
	}
}

func pickHeroStats(heroIDs []int64, globalStats, teamStats map[int64]domain.HeroAggregateStat) []domain.HeroAggregateStat {
	result := make([]domain.HeroAggregateStat, 0, len(heroIDs))
	for _, id := range heroIDs {
		stat, ok := teamStats[id]
		if ok && stat.Matches >= 3 {
			result = append(result, stat)
			continue
		}
		stat, ok = globalStats[id]
		if !ok {
			stat = domain.HeroAggregateStat{HeroID: id, Matches: 0, Wins: 0, Winrate: 0.5}
		}
		result = append(result, stat)
	}
	return result
}
