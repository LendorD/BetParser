package liquipedia

import (
	"context"
	"fmt"
	"hash/crc32"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/lendor/betparser/backend/internal/domain"
)

const defaultMatchesURL = "https://liquipedia.net/dota2/Liquipedia:Matches"

type Client struct {
	matchesURL string
	httpClient *http.Client
}

func NewClient(matchesURL string, httpClient *http.Client) *Client {
	if strings.TrimSpace(matchesURL) == "" {
		matchesURL = defaultMatchesURL
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{
		matchesURL: matchesURL,
		httpClient: httpClient,
	}
}

func (c *Client) FetchUpcomingMatches(ctx context.Context) ([]domain.Match, []domain.Team, []domain.Tournament, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.matchesURL, nil)
	if err != nil {
		return nil, nil, nil, err
	}
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("User-Agent", "BetParser/0.1 local-dev schedule sync")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, nil, fmt.Errorf("liquipedia matches returned status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, nil, nil, err
	}

	root := doc.Find(`[data-toggle-area-content="1"]`).First()
	if root.Length() == 0 {
		root = doc.Find("body").First()
	}

	teamLookup := newTeamLookup()
	teamsByID := make(map[int64]domain.Team)
	tournamentsByID := make(map[int64]domain.Tournament)
	matchesByID := make(map[int64]domain.Match)

	root.Find(".match-info").Each(func(_ int, item *goquery.Selection) {
		timer := item.Find(".match-info-countdown .timer-object").First()
		if timer.Length() == 0 {
			return
		}
		if strings.EqualFold(timer.AttrOr("data-finished", ""), "finished") {
			return
		}

		timestamp, err := strconv.ParseInt(strings.TrimSpace(timer.AttrOr("data-timestamp", "")), 10, 64)
		if err != nil || timestamp <= 0 {
			return
		}
		startTime := time.Unix(timestamp, 0).UTC()

		opponents := item.Find(".match-info-header-opponent")
		if opponents.Length() < 2 {
			return
		}

		left, ok := lookupKnownTeam(teamLookup, teamCandidates(opponents.Eq(0)))
		if !ok {
			return
		}
		right, ok := lookupKnownTeam(teamLookup, teamCandidates(opponents.Eq(1)))
		if !ok || left.ID == right.ID {
			return
		}

		bestOf := parseBestOf(item.Find(".match-info-header-scoreholder-lower").First().Text())
		tournamentName := cleanName(item.Find(".match-info-tournament-name span").First().Text())
		var tournamentID *int64
		if tournamentName != "" {
			id := syntheticID("tournament", tournamentName)
			tournamentID = &id
			tournamentsByID[id] = domain.Tournament{
				ID:   id,
				Name: tournamentName,
			}
		}

		teamsByID[left.ID] = left.Team()
		teamsByID[right.ID] = right.Team()

		matchID := syntheticID(
			"match",
			strconv.FormatInt(timestamp, 10),
			strconv.FormatInt(left.ID, 10),
			strconv.FormatInt(right.ID, 10),
			tournamentName,
			strconv.Itoa(bestOf),
		)
		matchesByID[matchID] = domain.Match{
			ID:            matchID,
			RadiantTeamID: left.ID,
			DireTeamID:    right.ID,
			RadiantName:   left.Name,
			DireName:      right.Name,
			TournamentID:  tournamentID,
			BestOf:        bestOf,
			StartTime:     startTime,
			Status:        domain.MatchStatusUpcoming,
		}
	})

	matches := make([]domain.Match, 0, len(matchesByID))
	for _, match := range matchesByID {
		matches = append(matches, match)
	}
	teams := make([]domain.Team, 0, len(teamsByID))
	for _, team := range teamsByID {
		teams = append(teams, team)
	}
	tournaments := make([]domain.Tournament, 0, len(tournamentsByID))
	for _, tournament := range tournamentsByID {
		tournaments = append(tournaments, tournament)
	}

	return matches, teams, tournaments, nil
}

type knownTeam struct {
	ID      int64
	Name    string
	Tag     string
	Aliases []string
}

func (t knownTeam) Team() domain.Team {
	return domain.Team{
		ID:   t.ID,
		Name: t.Name,
		Tag:  t.Tag,
	}
}

var tier1Teams = []knownTeam{
	{ID: 8291895, Name: "Tundra Esports", Tag: "Tundra", Aliases: []string{"tundra"}},
	{ID: 9247354, Name: "Team Falcons", Tag: "FLCN", Aliases: []string{"falcons"}},
	{ID: 7119388, Name: "Team Spirit", Tag: "TSpirit", Aliases: []string{"spirit", "tspirit"}},
	{ID: 9572001, Name: "PARIVISION", Tag: "PV", Aliases: []string{"pari", "pv"}},
	{ID: 2163, Name: "Team Liquid", Tag: "Liquid", Aliases: []string{"liquid"}},
	{ID: 9823272, Name: "Team Yandex", Tag: "TY", Aliases: []string{"yandex", "ty"}},
	{ID: 9467224, Name: "Aurora Gaming", Tag: "Aurora", Aliases: []string{"aurora"}},
	{ID: 8255888, Name: "BetBoom Team", Tag: "BetBoom", Aliases: []string{"betboom", "bbteam"}},
	{ID: 36, Name: "Natus Vincere", Tag: "NAVI", Aliases: []string{"navi"}},
	{ID: 9338413, Name: "MOUZ", Tag: "MOUZ", Aliases: []string{"mouz"}},
	{ID: 8261500, Name: "Xtreme Gaming", Tag: "XG", Aliases: []string{"xtreme", "xg"}},
	{ID: 9303484, Name: "HEROIC", Tag: "HEROIC", Aliases: []string{"heroic"}},
	{ID: 9255039, Name: "1WIN Team", Tag: "1W", Aliases: []string{"1win", "1w", "1w team"}},
	{ID: 9964962, Name: "GamerLegion", Tag: "GL", Aliases: []string{"gamer legion", "gl"}},
	{ID: 7554697, Name: "Nigma Galaxy", Tag: "NGX", Aliases: []string{"nigma", "ngx"}},
	{ID: 55, Name: "Power Rangers", Tag: "PR", Aliases: []string{"pr"}},
	{ID: 2586976, Name: "OG", Tag: "OG", Aliases: []string{"og"}},
	{ID: 726228, Name: "Vici Gaming", Tag: "VG", Aliases: []string{"vici", "vg"}},
	{ID: 9895392, Name: "Virtus.pro", Tag: "VP", Aliases: []string{"virtus pro", "vp"}},
	{ID: 10108713, Name: "Breeki Cheeki", Tag: "BC", Aliases: []string{"bc"}},
}

func newTeamLookup() map[string]knownTeam {
	lookup := make(map[string]knownTeam)
	for _, team := range tier1Teams {
		for _, value := range append([]string{team.Name, team.Tag}, team.Aliases...) {
			key := normalizeName(value)
			if key != "" {
				lookup[key] = team
			}
		}
	}
	return lookup
}

func lookupKnownTeam(lookup map[string]knownTeam, candidates []string) (knownTeam, bool) {
	for _, candidate := range candidates {
		if team, ok := lookup[normalizeName(candidate)]; ok {
			return team, true
		}
	}
	return knownTeam{}, false
}

func teamCandidates(selection *goquery.Selection) []string {
	candidates := make([]string, 0, 4)
	add := func(value string) {
		value = cleanName(value)
		if value != "" {
			candidates = append(candidates, value)
		}
	}

	selection.Find(".team-template-image-icon a").EachWithBreak(func(_ int, link *goquery.Selection) bool {
		add(link.AttrOr("title", ""))
		return false
	})
	selection.Find(".name a").EachWithBreak(func(_ int, link *goquery.Selection) bool {
		add(link.AttrOr("title", ""))
		add(link.Text())
		return false
	})
	add(selection.Find(".name").First().Text())

	return candidates
}

var parenthetical = regexp.MustCompile(`\s*\([^)]*\)`)

func cleanName(value string) string {
	value = html.UnescapeString(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "\u00a0", " ")
	value = parenthetical.ReplaceAllString(value, "")
	value = strings.ReplaceAll(value, " (page does not exist)", "")
	return strings.Join(strings.Fields(value), " ")
}

func normalizeName(value string) string {
	value = strings.ToLower(cleanName(value))
	var builder strings.Builder
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

func parseBestOf(value string) int {
	value = strings.ToLower(value)
	for _, part := range strings.FieldsFunc(value, func(r rune) bool {
		return r < '0' || r > '9'
	}) {
		bestOf, err := strconv.Atoi(part)
		if err == nil && bestOf > 0 {
			return bestOf
		}
	}
	return 1
}

func syntheticID(parts ...string) int64 {
	hash := crc32.NewIEEE()
	for _, part := range parts {
		_, _ = hash.Write([]byte(part))
		_, _ = hash.Write([]byte{0})
	}
	value := int64(hash.Sum32())
	if value == 0 {
		value = 1
	}
	return -value
}
