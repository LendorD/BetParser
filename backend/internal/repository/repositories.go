package repository

import (
	"context"

	"github.com/lendor/betparser/backend/internal/domain"
)

type ListOptions struct {
	Limit        int
	Offset       int
	TeamIDs      []int64
	Query        string
	Status       domain.MatchStatus
	UpcomingOnly bool
}

func (o ListOptions) WithDefaults(defaultLimit, maxLimit int) ListOptions {
	if o.Limit <= 0 {
		o.Limit = defaultLimit
	}
	if maxLimit > 0 && o.Limit > maxLimit {
		o.Limit = maxLimit
	}
	if o.Offset < 0 {
		o.Offset = 0
	}
	return o
}

type TeamRepository interface {
	List(ctx context.Context, opts ListOptions) ([]domain.Team, error)
	ListTier1(ctx context.Context, opts ListOptions) ([]domain.Team, error)
	GetByID(ctx context.Context, id int64) (domain.Team, error)
	UpsertMany(ctx context.Context, teams []domain.Team) error
}

type TournamentRepository interface {
	UpsertMany(ctx context.Context, tournaments []domain.Tournament) error
}

type MatchRepository interface {
	List(ctx context.Context, opts ListOptions) ([]domain.Match, error)
	GetByID(ctx context.Context, id int64) (domain.Match, error)
	ListByTeam(ctx context.Context, teamID int64, opts ListOptions) ([]domain.Match, error)
	UpsertMany(ctx context.Context, matches []domain.Match) error
}

type HeroRepository interface {
	List(ctx context.Context, opts ListOptions) ([]domain.Hero, error)
	GetByID(ctx context.Context, id int64) (domain.Hero, error)
	UpsertMany(ctx context.Context, heroes []domain.Hero) error
}

type DraftRepository interface {
	UpsertDraftItems(ctx context.Context, items []domain.DraftItem) error
	UpsertMatchStats(ctx context.Context, stats []domain.MatchStat) error
	HeroDraftStats(ctx context.Context, teamIDs []int64, limit int) ([]domain.HeroDraftStat, error)
}

type PredictionRepository interface {
	Save(ctx context.Context, prediction domain.Prediction) (domain.Prediction, error)
	GetByMatchID(ctx context.Context, matchID int64) (domain.Prediction, error)
}

type PredictionStatsRepository interface {
	TeamRecentWinrate(ctx context.Context, teamID int64, limit int) (domain.WinrateStat, error)
	TeamPatchWinrate(ctx context.Context, teamID int64, patchID int64, limit int) (domain.WinrateStat, error)
	TeamTournamentWinrate(ctx context.Context, teamID int64, tournamentID int64, limit int) (domain.WinrateStat, error)
	TeamSideWinrate(ctx context.Context, teamID int64, side domain.Side, limit int) (domain.WinrateStat, error)
	HeadToHeadWinrate(ctx context.Context, teamAID, teamBID int64, limit int) (domain.HeadToHeadStat, error)
	HeroProWinrates(ctx context.Context, heroIDs []int64) (map[int64]domain.HeroAggregateStat, error)
	TeamHeroWinrates(ctx context.Context, teamID int64, heroIDs []int64) (map[int64]domain.HeroAggregateStat, error)
	TeamAverageDuration(ctx context.Context, teamID int64, limit int) (domain.DurationStat, error)
}

type DotaDataSource interface {
	FetchTeams(ctx context.Context) ([]domain.Team, error)
	FetchHeroes(ctx context.Context) ([]domain.Hero, error)
	FetchHeroStats(ctx context.Context) ([]domain.Hero, error)
	FetchProMatches(ctx context.Context) ([]domain.Match, []domain.Tournament, error)
	FetchTeamMatches(ctx context.Context, teamID int64) ([]domain.Match, []domain.Team, []domain.Tournament, error)
	FetchMatchDetails(ctx context.Context, match domain.Match) ([]domain.DraftItem, []domain.MatchStat, error)
}

type ScheduleDataSource interface {
	FetchUpcomingMatches(ctx context.Context) ([]domain.Match, []domain.Team, []domain.Tournament, error)
}
