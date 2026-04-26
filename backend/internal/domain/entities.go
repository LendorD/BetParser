package domain

import "time"

type Side string

const (
	SideUnknown Side = "unknown"
	SideRadiant Side = "radiant"
	SideDire    Side = "dire"
)

type MatchStatus string

const (
	MatchStatusUnknown  MatchStatus = "unknown"
	MatchStatusUpcoming MatchStatus = "upcoming"
	MatchStatusFinished MatchStatus = "finished"
)

type Team struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	Tag           string     `json:"tag,omitempty"`
	LogoURL       string     `json:"logo_url,omitempty"`
	Country       string     `json:"country,omitempty"`
	Rating        float64    `json:"rating,omitempty"`
	Wins          int        `json:"wins,omitempty"`
	Losses        int        `json:"losses,omitempty"`
	LastMatchTime *time.Time `json:"last_match_time,omitempty"`
	CreatedAt     time.Time  `json:"created_at,omitempty"`
	UpdatedAt     time.Time  `json:"updated_at,omitempty"`
}

type Player struct {
	ID        int64     `json:"id"`
	AccountID int64     `json:"account_id"`
	TeamID    *int64    `json:"team_id,omitempty"`
	Nickname  string    `json:"nickname"`
	FullName  string    `json:"full_name,omitempty"`
	Role      string    `json:"role,omitempty"`
	Country   string    `json:"country,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

type Tournament struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Tier      string     `json:"tier,omitempty"`
	Region    string     `json:"region,omitempty"`
	StartDate *time.Time `json:"start_date,omitempty"`
	EndDate   *time.Time `json:"end_date,omitempty"`
	CreatedAt time.Time  `json:"created_at,omitempty"`
	UpdatedAt time.Time  `json:"updated_at,omitempty"`
}

type Patch struct {
	ID        int64      `json:"id"`
	Version   string     `json:"version"`
	Name      string     `json:"name,omitempty"`
	StartDate *time.Time `json:"start_date,omitempty"`
	EndDate   *time.Time `json:"end_date,omitempty"`
	IsCurrent bool       `json:"is_current"`
	CreatedAt time.Time  `json:"created_at,omitempty"`
	UpdatedAt time.Time  `json:"updated_at,omitempty"`
}

type Hero struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	LocalizedName string    `json:"localized_name"`
	PrimaryAttr   string    `json:"primary_attr,omitempty"`
	AttackType    string    `json:"attack_type,omitempty"`
	Roles         []string  `json:"roles,omitempty"`
	ImageURL      string    `json:"image_url,omitempty"`
	IconURL       string    `json:"icon_url,omitempty"`
	ProPick       int       `json:"pro_pick,omitempty"`
	ProWin        int       `json:"pro_win,omitempty"`
	ProBan        int       `json:"pro_ban,omitempty"`
	CreatedAt     time.Time `json:"created_at,omitempty"`
	UpdatedAt     time.Time `json:"updated_at,omitempty"`
}

func (h Hero) ProWinrate() float64 {
	if h.ProPick == 0 {
		return 0.5
	}
	return float64(h.ProWin) / float64(h.ProPick)
}

type Match struct {
	ID              int64       `json:"id"`
	RadiantTeamID   int64       `json:"radiant_team_id"`
	DireTeamID      int64       `json:"dire_team_id"`
	RadiantName     string      `json:"radiant_name,omitempty"`
	DireName        string      `json:"dire_name,omitempty"`
	TournamentID    *int64      `json:"tournament_id,omitempty"`
	PatchID         *int64      `json:"patch_id,omitempty"`
	SeriesID        *int64      `json:"series_id,omitempty"`
	SeriesType      int         `json:"series_type,omitempty"`
	BestOf          int         `json:"best_of,omitempty"`
	Stage           string      `json:"stage,omitempty"`
	DurationSeconds int         `json:"duration_seconds,omitempty"`
	StartTime       time.Time   `json:"start_time"`
	RadiantScore    int         `json:"radiant_score,omitempty"`
	DireScore       int         `json:"dire_score,omitempty"`
	RadiantWin      *bool       `json:"radiant_win,omitempty"`
	WinnerTeamID    *int64      `json:"winner_team_id,omitempty"`
	Status          MatchStatus `json:"status"`
	CreatedAt       time.Time   `json:"created_at,omitempty"`
	UpdatedAt       time.Time   `json:"updated_at,omitempty"`
}

type Draft struct {
	MatchID     *int64    `json:"match_id,omitempty"`
	TeamAID     int64     `json:"team_a_id"`
	TeamBID     int64     `json:"team_b_id"`
	TeamAPicks  []int64   `json:"team_a_picks,omitempty"`
	TeamABans   []int64   `json:"team_a_bans,omitempty"`
	TeamBPicks  []int64   `json:"team_b_picks,omitempty"`
	TeamBBans   []int64   `json:"team_b_bans,omitempty"`
	TeamASide   Side      `json:"team_a_side,omitempty"`
	TeamBSide   Side      `json:"team_b_side,omitempty"`
	RawProvider string    `json:"raw_provider,omitempty"`
	RawPayload  []byte    `json:"-"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
}

type DraftItem struct {
	ID        int64     `json:"id"`
	MatchID   int64     `json:"match_id"`
	TeamID    int64     `json:"team_id"`
	HeroID    int64     `json:"hero_id"`
	IsPick    bool      `json:"is_pick"`
	Order     int       `json:"order"`
	Side      Side      `json:"side"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type MatchStat struct {
	ID              int64     `json:"id"`
	MatchID         int64     `json:"match_id"`
	TeamID          int64     `json:"team_id"`
	Side            Side      `json:"side"`
	Kills           int       `json:"kills,omitempty"`
	Deaths          int       `json:"deaths,omitempty"`
	TowersDestroyed int       `json:"towers_destroyed,omitempty"`
	RoshanKills     int       `json:"roshan_kills,omitempty"`
	GoldPerMinute   float64   `json:"gold_per_minute,omitempty"`
	XPPerMinute     float64   `json:"xp_per_minute,omitempty"`
	CreatedAt       time.Time `json:"created_at,omitempty"`
}

type Prediction struct {
	ID                  int64              `json:"id"`
	MatchID             *int64             `json:"match_id,omitempty"`
	TeamAID             int64              `json:"team_a_id"`
	TeamBID             int64              `json:"team_b_id"`
	TeamAName           string             `json:"team_a_name"`
	TeamBName           string             `json:"team_b_name"`
	TeamAWinProbability float64            `json:"team_a_win_probability"`
	TeamBWinProbability float64            `json:"team_b_win_probability"`
	Confidence          float64            `json:"confidence"`
	Summary             string             `json:"summary"`
	Factors             []PredictionFactor `json:"factors"`
	CreatedAt           time.Time          `json:"created_at,omitempty"`
}

type PredictionFactor struct {
	ID           int64   `json:"id,omitempty"`
	PredictionID int64   `json:"prediction_id,omitempty"`
	Key          string  `json:"key"`
	Name         string  `json:"name"`
	Weight       float64 `json:"weight"`
	TeamAScore   float64 `json:"team_a_score"`
	TeamBScore   float64 `json:"team_b_score"`
	Impact       float64 `json:"impact"`
	Explanation  string  `json:"explanation"`
}
