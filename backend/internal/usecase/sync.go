package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"

	"github.com/lendor/betparser/backend/internal/domain"
	"github.com/lendor/betparser/backend/internal/repository"
)

type SyncUseCase struct {
	source         repository.DotaDataSource
	scheduleSource repository.ScheduleDataSource
	teams          repository.TeamRepository
	tournaments    repository.TournamentRepository
	matches        repository.MatchRepository
	heroes         repository.HeroRepository
	drafts         repository.DraftRepository
	logger         *slog.Logger
}

type SyncOpenDotaRequest struct {
	TeamIDs             []int64 `json:"team_ids"`
	IncludeOpponents    *bool   `json:"include_opponents,omitempty"`
	MatchLimitPerTeam   int     `json:"match_limit_per_team,omitempty"`
	DetailsLimitPerTeam int     `json:"details_limit_per_team,omitempty"`
}

type SyncOpenDotaResult struct {
	Mode            string  `json:"mode"`
	SelectedTeamIDs []int64 `json:"selected_team_ids,omitempty"`
	Heroes          int     `json:"heroes"`
	Teams           int     `json:"teams"`
	Tournaments     int     `json:"tournaments"`
	Matches         int     `json:"matches"`
}

type SyncUpcomingResult struct {
	Source      string `json:"source"`
	Teams       int    `json:"teams"`
	Tournaments int    `json:"tournaments"`
	Matches     int    `json:"matches"`
}

func NewSyncUseCase(
	source repository.DotaDataSource,
	scheduleSource repository.ScheduleDataSource,
	teams repository.TeamRepository,
	tournaments repository.TournamentRepository,
	matches repository.MatchRepository,
	heroes repository.HeroRepository,
	drafts repository.DraftRepository,
	logger *slog.Logger,
) *SyncUseCase {
	return &SyncUseCase{
		source:         source,
		scheduleSource: scheduleSource,
		teams:          teams,
		tournaments:    tournaments,
		matches:        matches,
		heroes:         heroes,
		drafts:         drafts,
		logger:         logger,
	}
}

func (uc *SyncUseCase) SyncOpenDota(ctx context.Context, req SyncOpenDotaRequest) (SyncOpenDotaResult, error) {
	heroes, err := uc.source.FetchHeroStats(ctx)
	if err != nil {
		return SyncOpenDotaResult{}, err
	}
	if err := uc.heroes.UpsertMany(ctx, heroes); err != nil {
		return SyncOpenDotaResult{}, err
	}
	uc.logger.Info("synced heroes", "count", len(heroes))

	teams, err := uc.source.FetchTeams(ctx)
	if err != nil {
		return SyncOpenDotaResult{}, err
	}

	selectedTeamIDs := uniquePositiveIDs(req.TeamIDs)
	if len(selectedTeamIDs) == 0 {
		return uc.syncProMatches(ctx, teams, len(heroes))
	}

	return uc.syncSelectedTeams(ctx, teams, selectedTeamIDs, includeOpponents(req), matchLimit(req), detailsLimit(req), len(heroes))
}

func (uc *SyncUseCase) SyncUpcoming(ctx context.Context) (SyncUpcomingResult, error) {
	if uc.scheduleSource == nil {
		return SyncUpcomingResult{}, errors.New("schedule source is not configured")
	}

	matches, teams, tournaments, err := uc.scheduleSource.FetchUpcomingMatches(ctx)
	if err != nil {
		return SyncUpcomingResult{}, err
	}
	if err := uc.teams.UpsertMany(ctx, teams); err != nil {
		return SyncUpcomingResult{}, err
	}
	if err := uc.tournaments.UpsertMany(ctx, tournaments); err != nil {
		return SyncUpcomingResult{}, err
	}
	if err := uc.matches.UpsertMany(ctx, matches); err != nil {
		return SyncUpcomingResult{}, err
	}

	uc.logger.Info("synced upcoming matches", "source", "liquipedia", "matches", len(matches), "teams", len(teams))
	return SyncUpcomingResult{
		Source:      "liquipedia",
		Teams:       len(teams),
		Tournaments: len(tournaments),
		Matches:     len(matches),
	}, nil
}

func (uc *SyncUseCase) syncProMatches(ctx context.Context, teams []domain.Team, heroCount int) (SyncOpenDotaResult, error) {
	if err := uc.teams.UpsertMany(ctx, teams); err != nil {
		return SyncOpenDotaResult{}, err
	}
	uc.logger.Info("synced teams", "count", len(teams))

	matches, tournaments, err := uc.source.FetchProMatches(ctx)
	if err != nil {
		return SyncOpenDotaResult{}, err
	}
	if err := uc.teams.UpsertMany(ctx, teamsFromMatches(matches)); err != nil {
		return SyncOpenDotaResult{}, err
	}
	if err := uc.tournaments.UpsertMany(ctx, tournaments); err != nil {
		return SyncOpenDotaResult{}, err
	}
	if err := uc.matches.UpsertMany(ctx, matches); err != nil {
		return SyncOpenDotaResult{}, err
	}
	uc.logger.Info("synced pro matches", "matches", len(matches), "tournaments", len(tournaments))

	return SyncOpenDotaResult{
		Mode:        "pro_matches",
		Heroes:      heroCount,
		Teams:       len(teams),
		Tournaments: len(tournaments),
		Matches:     len(matches),
	}, nil
}

func (uc *SyncUseCase) syncSelectedTeams(ctx context.Context, teams []domain.Team, teamIDs []int64, includeOpponents bool, matchLimitPerTeam int, detailsLimitPerTeam int, heroCount int) (SyncOpenDotaResult, error) {
	fullTeamByID := teamsByID(teams)
	selectedSet := idSet(teamIDs)
	syncedTeamByID := make(map[int64]domain.Team)
	matchByID := make(map[int64]domain.Match)
	tournamentByID := make(map[int64]domain.Tournament)
	detailsLeftByTeam := make(map[int64]int, len(teamIDs))

	for _, id := range teamIDs {
		if team, ok := fullTeamByID[id]; ok {
			syncedTeamByID[id] = team
		} else {
			syncedTeamByID[id] = domain.Team{ID: id, Name: fallbackTeamName("", id)}
		}

		matches, opponentTeams, tournaments, err := uc.source.FetchTeamMatches(ctx, id)
		if err != nil {
			return SyncOpenDotaResult{}, err
		}
		matches = limitMatches(matches, matchLimitPerTeam)
		neededTeamIDs := teamsFromLimitedMatches(matches)
		neededTournamentIDs := tournamentsFromLimitedMatches(matches)
		detailsLeftByTeam[id] = detailsLimitPerTeam

		for _, team := range opponentTeams {
			if _, needed := neededTeamIDs[team.ID]; !needed {
				continue
			}
			if !includeOpponents {
				if _, selected := selectedSet[team.ID]; !selected {
					continue
				}
			}
			if fullTeam, ok := fullTeamByID[team.ID]; ok {
				syncedTeamByID[team.ID] = fullTeam
			} else {
				syncedTeamByID[team.ID] = team
			}
		}

		for _, tournament := range tournaments {
			if _, needed := neededTournamentIDs[tournament.ID]; !needed {
				continue
			}
			tournamentByID[tournament.ID] = tournament
		}

		for _, match := range matches {
			if !includeOpponents {
				if _, ok := selectedSet[match.RadiantTeamID]; !ok {
					continue
				}
				if _, ok := selectedSet[match.DireTeamID]; !ok {
					continue
				}
			}
			match.RadiantName = teamName(match.RadiantTeamID, fullTeamByID, match.RadiantName)
			match.DireName = teamName(match.DireTeamID, fullTeamByID, match.DireName)
			matchByID[match.ID] = match
		}
	}

	syncedTeams := values(syncedTeamByID)
	syncedTournaments := values(tournamentByID)
	syncedMatches := values(matchByID)
	sort.Slice(syncedMatches, func(i, j int) bool {
		return syncedMatches[i].StartTime.After(syncedMatches[j].StartTime)
	})

	if err := uc.teams.UpsertMany(ctx, syncedTeams); err != nil {
		return SyncOpenDotaResult{}, err
	}
	if err := uc.tournaments.UpsertMany(ctx, syncedTournaments); err != nil {
		return SyncOpenDotaResult{}, err
	}
	if err := uc.matches.UpsertMany(ctx, syncedMatches); err != nil {
		return SyncOpenDotaResult{}, err
	}
	if err := uc.syncMatchDetails(ctx, syncedMatches, teamIDs, detailsLeftByTeam); err != nil {
		uc.logger.Warn("match details sync partially failed", "error", err)
	}

	uc.logger.Info(
		"synced selected teams",
		"selected_teams", len(teamIDs),
		"teams", len(syncedTeams),
		"matches", len(syncedMatches),
		"include_opponents", includeOpponents,
	)

	return SyncOpenDotaResult{
		Mode:            "selected_teams",
		SelectedTeamIDs: teamIDs,
		Heroes:          heroCount,
		Teams:           len(syncedTeams),
		Tournaments:     len(syncedTournaments),
		Matches:         len(syncedMatches),
	}, nil
}

func (uc *SyncUseCase) syncMatchDetails(ctx context.Context, matches []domain.Match, teamIDs []int64, detailsLeftByTeam map[int64]int) error {
	if uc.drafts == nil {
		return nil
	}

	selectedSet := idSet(teamIDs)
	for _, match := range matches {
		selectedID := int64(0)
		if _, ok := selectedSet[match.RadiantTeamID]; ok {
			selectedID = match.RadiantTeamID
		} else if _, ok := selectedSet[match.DireTeamID]; ok {
			selectedID = match.DireTeamID
		}
		if selectedID == 0 || detailsLeftByTeam[selectedID] <= 0 {
			continue
		}
		detailsLeftByTeam[selectedID]--

		items, stats, err := uc.source.FetchMatchDetails(ctx, match)
		if err != nil {
			return err
		}
		if err := uc.drafts.UpsertDraftItems(ctx, items); err != nil {
			return err
		}
		if err := uc.drafts.UpsertMatchStats(ctx, stats); err != nil {
			return err
		}
	}
	return nil
}

func teamsFromMatches(matches []domain.Match) []domain.Team {
	byID := make(map[int64]domain.Team)
	for _, match := range matches {
		if match.RadiantTeamID > 0 {
			byID[match.RadiantTeamID] = domain.Team{
				ID:   match.RadiantTeamID,
				Name: fallbackTeamName(match.RadiantName, match.RadiantTeamID),
			}
		}
		if match.DireTeamID > 0 {
			byID[match.DireTeamID] = domain.Team{
				ID:   match.DireTeamID,
				Name: fallbackTeamName(match.DireName, match.DireTeamID),
			}
		}
	}

	teams := make([]domain.Team, 0, len(byID))
	for _, team := range byID {
		teams = append(teams, team)
	}
	return teams
}

func fallbackTeamName(name string, id int64) string {
	if name != "" {
		return name
	}
	return fmt.Sprintf("Team %d", id)
}

func includeOpponents(req SyncOpenDotaRequest) bool {
	if req.IncludeOpponents == nil {
		return true
	}
	return *req.IncludeOpponents
}

func matchLimit(req SyncOpenDotaRequest) int {
	if req.MatchLimitPerTeam <= 0 {
		return 60
	}
	if req.MatchLimitPerTeam > 250 {
		return 250
	}
	return req.MatchLimitPerTeam
}

func detailsLimit(req SyncOpenDotaRequest) int {
	if req.DetailsLimitPerTeam <= 0 {
		return 20
	}
	if req.DetailsLimitPerTeam > 80 {
		return 80
	}
	return req.DetailsLimitPerTeam
}

func limitMatches(matches []domain.Match, limit int) []domain.Match {
	if limit <= 0 || len(matches) <= limit {
		return matches
	}
	return matches[:limit]
}

func teamsFromLimitedMatches(matches []domain.Match) map[int64]struct{} {
	result := make(map[int64]struct{})
	for _, match := range matches {
		if match.RadiantTeamID > 0 {
			result[match.RadiantTeamID] = struct{}{}
		}
		if match.DireTeamID > 0 {
			result[match.DireTeamID] = struct{}{}
		}
	}
	return result
}

func tournamentsFromLimitedMatches(matches []domain.Match) map[int64]struct{} {
	result := make(map[int64]struct{})
	for _, match := range matches {
		if match.TournamentID != nil {
			result[*match.TournamentID] = struct{}{}
		}
	}
	return result
}

func uniquePositiveIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{})
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

func idSet(ids []int64) map[int64]struct{} {
	result := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		result[id] = struct{}{}
	}
	return result
}

func teamsByID(teams []domain.Team) map[int64]domain.Team {
	result := make(map[int64]domain.Team, len(teams))
	for _, team := range teams {
		result[team.ID] = team
	}
	return result
}

func teamName(id int64, teams map[int64]domain.Team, fallback string) string {
	if team, ok := teams[id]; ok && team.Name != "" {
		return team.Name
	}
	return fallbackTeamName(fallback, id)
}

func values[T any](items map[int64]T) []T {
	result := make([]T, 0, len(items))
	for _, item := range items {
		result = append(result, item)
	}
	return result
}
