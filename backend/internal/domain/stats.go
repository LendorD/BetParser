package domain

type WinrateStat struct {
	Matches int     `json:"matches"`
	Wins    int     `json:"wins"`
	Winrate float64 `json:"winrate"`
}

func NewWinrateStat(matches, wins int) WinrateStat {
	if matches <= 0 {
		return WinrateStat{Matches: 0, Wins: 0, Winrate: 0.5}
	}
	return WinrateStat{
		Matches: matches,
		Wins:    wins,
		Winrate: float64(wins) / float64(matches),
	}
}

type HeadToHeadStat struct {
	Matches   int     `json:"matches"`
	TeamAWins int     `json:"team_a_wins"`
	TeamBWins int     `json:"team_b_wins"`
	TeamARate float64 `json:"team_a_rate"`
	TeamBRate float64 `json:"team_b_rate"`
}

func NewHeadToHeadStat(matches, teamAWins, teamBWins int) HeadToHeadStat {
	if matches <= 0 {
		return HeadToHeadStat{
			Matches:   0,
			TeamAWins: 0,
			TeamBWins: 0,
			TeamARate: 0.5,
			TeamBRate: 0.5,
		}
	}
	return HeadToHeadStat{
		Matches:   matches,
		TeamAWins: teamAWins,
		TeamBWins: teamBWins,
		TeamARate: float64(teamAWins) / float64(matches),
		TeamBRate: float64(teamBWins) / float64(matches),
	}
}

type HeroAggregateStat struct {
	HeroID  int64   `json:"hero_id"`
	Matches int     `json:"matches"`
	Wins    int     `json:"wins"`
	Winrate float64 `json:"winrate"`
}

type DurationStat struct {
	Matches        int     `json:"matches"`
	AverageSeconds float64 `json:"average_seconds"`
}

type HeroDraftStat struct {
	Hero    Hero    `json:"hero"`
	Picks   int     `json:"picks"`
	Wins    int     `json:"wins"`
	Bans    int     `json:"bans"`
	Winrate float64 `json:"winrate"`
}
