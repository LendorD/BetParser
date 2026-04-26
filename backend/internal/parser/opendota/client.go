package opendota

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/lendor/betparser/backend/internal/domain"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewClient(baseURL, apiKey string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: httpClient,
	}
}

func (c *Client) FetchTeams(ctx context.Context) ([]domain.Team, error) {
	var response []teamResponse
	if err := c.get(ctx, "/teams", &response); err != nil {
		return nil, err
	}

	teams := make([]domain.Team, 0, len(response))
	for _, item := range response {
		if item.TeamID == 0 {
			continue
		}
		var lastMatch *time.Time
		if item.LastMatchTime > 0 {
			t := time.Unix(item.LastMatchTime, 0).UTC()
			lastMatch = &t
		}
		teams = append(teams, domain.Team{
			ID:            item.TeamID,
			Name:          fallbackName(item.Name, item.Tag, item.TeamID),
			Tag:           item.Tag,
			LogoURL:       item.LogoURL,
			Rating:        item.Rating,
			Wins:          item.Wins,
			Losses:        item.Losses,
			LastMatchTime: lastMatch,
		})
	}
	return teams, nil
}

func (c *Client) FetchHeroes(ctx context.Context) ([]domain.Hero, error) {
	var response []heroResponse
	if err := c.get(ctx, "/heroes", &response); err != nil {
		return nil, err
	}
	return convertHeroes(response), nil
}

func (c *Client) FetchHeroStats(ctx context.Context) ([]domain.Hero, error) {
	var response []heroStatsResponse
	if err := c.get(ctx, "/heroStats", &response); err != nil {
		return nil, err
	}

	heroes := make([]domain.Hero, 0, len(response))
	for _, item := range response {
		if item.ID == 0 {
			continue
		}
		heroes = append(heroes, domain.Hero{
			ID:            int64(item.ID),
			Name:          item.Name,
			LocalizedName: item.LocalizedName,
			PrimaryAttr:   item.PrimaryAttr,
			AttackType:    item.AttackType,
			Roles:         item.Roles,
			ImageURL:      item.Img,
			IconURL:       item.Icon,
			ProPick:       item.ProPick,
			ProWin:        item.ProWin,
			ProBan:        item.ProBan,
		})
	}
	return heroes, nil
}

func (c *Client) FetchProMatches(ctx context.Context) ([]domain.Match, []domain.Tournament, error) {
	var response []proMatchResponse
	if err := c.get(ctx, "/proMatches", &response); err != nil {
		return nil, nil, err
	}

	matches := make([]domain.Match, 0, len(response))
	tournamentByID := make(map[int64]domain.Tournament)
	for _, item := range response {
		if item.MatchID == 0 || item.RadiantTeamID == 0 || item.DireTeamID == 0 {
			continue
		}

		var tournamentID *int64
		if item.LeagueID > 0 {
			id := item.LeagueID
			tournamentID = &id
			if _, ok := tournamentByID[id]; !ok {
				tournamentByID[id] = domain.Tournament{
					ID:   id,
					Name: fallbackTournamentName(item.LeagueName, id),
				}
			}
		}

		var seriesID *int64
		if item.SeriesID > 0 {
			id := item.SeriesID
			seriesID = &id
		}

		var winnerTeamID *int64
		if item.RadiantWin != nil {
			winner := item.DireTeamID
			if *item.RadiantWin {
				winner = item.RadiantTeamID
			}
			winnerTeamID = &winner
		}

		status := domain.MatchStatusFinished
		if item.RadiantWin == nil {
			status = domain.MatchStatusUnknown
		}

		matches = append(matches, domain.Match{
			ID:              item.MatchID,
			RadiantTeamID:   item.RadiantTeamID,
			DireTeamID:      item.DireTeamID,
			RadiantName:     item.RadiantName,
			DireName:        item.DireName,
			TournamentID:    tournamentID,
			SeriesID:        seriesID,
			SeriesType:      item.SeriesType,
			BestOf:          bestOfFromSeriesType(item.SeriesType),
			DurationSeconds: item.Duration,
			StartTime:       time.Unix(item.StartTime, 0).UTC(),
			RadiantScore:    item.RadiantScore,
			DireScore:       item.DireScore,
			RadiantWin:      item.RadiantWin,
			WinnerTeamID:    winnerTeamID,
			Status:          status,
		})
	}

	tournaments := make([]domain.Tournament, 0, len(tournamentByID))
	for _, tournament := range tournamentByID {
		tournaments = append(tournaments, tournament)
	}
	return matches, tournaments, nil
}

func (c *Client) FetchTeamMatches(ctx context.Context, teamID int64) ([]domain.Match, []domain.Team, []domain.Tournament, error) {
	var response []teamMatchResponse
	if err := c.get(ctx, fmt.Sprintf("/teams/%d/matches", teamID), &response); err != nil {
		return nil, nil, nil, err
	}

	matches := make([]domain.Match, 0, len(response))
	teamByID := make(map[int64]domain.Team)
	tournamentByID := make(map[int64]domain.Tournament)

	for _, item := range response {
		if item.MatchID == 0 || item.OpposingTeamID == 0 {
			continue
		}

		teamByID[item.OpposingTeamID] = domain.Team{
			ID:      item.OpposingTeamID,
			Name:    fallbackName(item.OpposingTeamName, "", item.OpposingTeamID),
			LogoURL: item.OpposingTeamLogo,
		}

		var tournamentID *int64
		if item.LeagueID > 0 {
			id := item.LeagueID
			tournamentID = &id
			tournamentByID[id] = domain.Tournament{
				ID:   id,
				Name: fallbackTournamentName(item.LeagueName, id),
			}
		}

		radiantTeamID := item.OpposingTeamID
		direTeamID := teamID
		radiantName := item.OpposingTeamName
		direName := fallbackName("", "", teamID)
		if item.Radiant {
			radiantTeamID = teamID
			direTeamID = item.OpposingTeamID
			radiantName = fallbackName("", "", teamID)
			direName = item.OpposingTeamName
		}

		radiantWin := item.RadiantWin
		winnerTeamID := direTeamID
		if radiantWin {
			winnerTeamID = radiantTeamID
		}

		matches = append(matches, domain.Match{
			ID:              item.MatchID,
			RadiantTeamID:   radiantTeamID,
			DireTeamID:      direTeamID,
			RadiantName:     radiantName,
			DireName:        direName,
			TournamentID:    tournamentID,
			BestOf:          1,
			DurationSeconds: item.Duration,
			StartTime:       time.Unix(item.StartTime, 0).UTC(),
			RadiantScore:    item.RadiantScore,
			DireScore:       item.DireScore,
			RadiantWin:      &radiantWin,
			WinnerTeamID:    &winnerTeamID,
			Status:          domain.MatchStatusFinished,
		})
	}

	teams := make([]domain.Team, 0, len(teamByID))
	for _, team := range teamByID {
		teams = append(teams, team)
	}

	tournaments := make([]domain.Tournament, 0, len(tournamentByID))
	for _, tournament := range tournamentByID {
		tournaments = append(tournaments, tournament)
	}

	return matches, teams, tournaments, nil
}

func (c *Client) FetchMatchDetails(ctx context.Context, match domain.Match) ([]domain.DraftItem, []domain.MatchStat, error) {
	var response matchDetailsResponse
	if err := c.get(ctx, fmt.Sprintf("/matches/%d", match.ID), &response); err != nil {
		return nil, nil, err
	}

	radiantTeamID := firstPositive(response.RadiantTeamID, match.RadiantTeamID)
	direTeamID := firstPositive(response.DireTeamID, match.DireTeamID)

	draftItems := make([]domain.DraftItem, 0, len(response.PicksBans))
	for _, item := range response.PicksBans {
		if item.HeroID == 0 {
			continue
		}

		teamID := radiantTeamID
		side := domain.SideRadiant
		if item.Team == 1 {
			teamID = direTeamID
			side = domain.SideDire
		}

		if teamID == 0 {
			continue
		}

		draftItems = append(draftItems, domain.DraftItem{
			MatchID: match.ID,
			TeamID:  teamID,
			HeroID:  item.HeroID,
			IsPick:  item.IsPick,
			Order:   item.Order,
			Side:    side,
		})
	}

	statsByTeam := map[int64]*domain.MatchStat{}
	for _, player := range response.Players {
		teamID := radiantTeamID
		side := domain.SideRadiant
		if player.PlayerSlot >= 128 {
			teamID = direTeamID
			side = domain.SideDire
		}
		if teamID == 0 {
			continue
		}

		stat, ok := statsByTeam[teamID]
		if !ok {
			stat = &domain.MatchStat{
				MatchID: match.ID,
				TeamID:  teamID,
				Side:    side,
			}
			statsByTeam[teamID] = stat
		}

		stat.Kills += player.Kills
		stat.Deaths += player.Deaths
		stat.GoldPerMinute += float64(player.GoldPerMinute)
		stat.XPPerMinute += float64(player.XPPerMinute)
	}

	matchStats := make([]domain.MatchStat, 0, len(statsByTeam))
	for _, stat := range statsByTeam {
		stat.GoldPerMinute = stat.GoldPerMinute / 5
		stat.XPPerMinute = stat.XPPerMinute / 5
		matchStats = append(matchStats, *stat)
	}

	return draftItems, matchStats, nil
}

func (c *Client) get(ctx context.Context, path string, target any) error {
	endpoint, err := url.Parse(c.baseURL + path)
	if err != nil {
		return err
	}
	if c.apiKey != "" {
		query := endpoint.Query()
		query.Set("api_key", c.apiKey)
		endpoint.RawQuery = query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("opendota %s returned status %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(target)
}

type teamResponse struct {
	TeamID        int64   `json:"team_id"`
	Rating        float64 `json:"rating"`
	Wins          int     `json:"wins"`
	Losses        int     `json:"losses"`
	LastMatchTime int64   `json:"last_match_time"`
	Name          string  `json:"name"`
	Tag           string  `json:"tag"`
	LogoURL       string  `json:"logo_url"`
}

type heroResponse struct {
	ID            int      `json:"id"`
	Name          string   `json:"name"`
	LocalizedName string   `json:"localized_name"`
	PrimaryAttr   string   `json:"primary_attr"`
	AttackType    string   `json:"attack_type"`
	Roles         []string `json:"roles"`
}

type heroStatsResponse struct {
	ID            int      `json:"id"`
	Name          string   `json:"name"`
	LocalizedName string   `json:"localized_name"`
	PrimaryAttr   string   `json:"primary_attr"`
	AttackType    string   `json:"attack_type"`
	Roles         []string `json:"roles"`
	Img           string   `json:"img"`
	Icon          string   `json:"icon"`
	ProPick       int      `json:"pro_pick"`
	ProWin        int      `json:"pro_win"`
	ProBan        int      `json:"pro_ban"`
}

type proMatchResponse struct {
	MatchID       int64  `json:"match_id"`
	Duration      int    `json:"duration"`
	StartTime     int64  `json:"start_time"`
	RadiantTeamID int64  `json:"radiant_team_id"`
	RadiantName   string `json:"radiant_name"`
	DireTeamID    int64  `json:"dire_team_id"`
	DireName      string `json:"dire_name"`
	LeagueID      int64  `json:"leagueid"`
	LeagueName    string `json:"league_name"`
	SeriesID      int64  `json:"series_id"`
	SeriesType    int    `json:"series_type"`
	RadiantScore  int    `json:"radiant_score"`
	DireScore     int    `json:"dire_score"`
	RadiantWin    *bool  `json:"radiant_win"`
}

type teamMatchResponse struct {
	MatchID          int64  `json:"match_id"`
	RadiantWin       bool   `json:"radiant_win"`
	RadiantScore     int    `json:"radiant_score"`
	DireScore        int    `json:"dire_score"`
	Radiant          bool   `json:"radiant"`
	Duration         int    `json:"duration"`
	StartTime        int64  `json:"start_time"`
	LeagueID         int64  `json:"leagueid"`
	LeagueName       string `json:"league_name"`
	OpposingTeamID   int64  `json:"opposing_team_id"`
	OpposingTeamName string `json:"opposing_team_name"`
	OpposingTeamLogo string `json:"opposing_team_logo"`
}

type matchDetailsResponse struct {
	MatchID       int64                `json:"match_id"`
	RadiantTeamID int64                `json:"radiant_team_id"`
	DireTeamID    int64                `json:"dire_team_id"`
	PicksBans     []pickBanResponse    `json:"picks_bans"`
	Players       []matchPlayerDetails `json:"players"`
}

type pickBanResponse struct {
	IsPick bool  `json:"is_pick"`
	HeroID int64 `json:"hero_id"`
	Team   int   `json:"team"`
	Order  int   `json:"order"`
}

type matchPlayerDetails struct {
	PlayerSlot    int `json:"player_slot"`
	HeroID        int `json:"hero_id"`
	Kills         int `json:"kills"`
	Deaths        int `json:"deaths"`
	GoldPerMinute int `json:"gold_per_min"`
	XPPerMinute   int `json:"xp_per_min"`
}

func convertHeroes(response []heroResponse) []domain.Hero {
	heroes := make([]domain.Hero, 0, len(response))
	for _, item := range response {
		if item.ID == 0 {
			continue
		}
		heroes = append(heroes, domain.Hero{
			ID:            int64(item.ID),
			Name:          item.Name,
			LocalizedName: item.LocalizedName,
			PrimaryAttr:   item.PrimaryAttr,
			AttackType:    item.AttackType,
			Roles:         item.Roles,
		})
	}
	return heroes
}

func fallbackName(name, tag string, id int64) string {
	if name != "" {
		return name
	}
	if tag != "" {
		return tag
	}
	return "Team " + strconv.FormatInt(id, 10)
}

func fallbackTournamentName(name string, id int64) string {
	if name != "" {
		return name
	}
	return "League " + strconv.FormatInt(id, 10)
}

func bestOfFromSeriesType(seriesType int) int {
	switch seriesType {
	case 1:
		return 3
	case 2:
		return 5
	default:
		return 1
	}
}

func firstPositive(value, fallback int64) int64 {
	if value > 0 {
		return value
	}
	return fallback
}
