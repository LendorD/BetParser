package predictor

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/lendor/betparser/backend/internal/domain"
)

type TeamContext struct {
	Team                 domain.Team
	Recent               domain.WinrateStat
	Patch                domain.WinrateStat
	Tournament           domain.WinrateStat
	Side                 domain.WinrateStat
	AverageDuration      domain.DurationStat
	DraftHeroWinrates    []domain.HeroAggregateStat
	SideName             domain.Side
	HasPatchContext      bool
	HasTournamentContext bool
	HasSideContext       bool
}

type Input struct {
	MatchID    *int64
	TeamA      TeamContext
	TeamB      TeamContext
	HeadToHead domain.HeadToHeadStat
	BestOf     int
	Stage      string
}

type Service interface {
	Predict(input Input) domain.Prediction
}

type SimplePredictor struct{}

func NewSimplePredictor() *SimplePredictor {
	return &SimplePredictor{}
}

func (p *SimplePredictor) Predict(input Input) domain.Prediction {
	factors := make([]domain.PredictionFactor, 0, 8)

	factors = append(factors, factor(
		"recent_form",
		"Форма за последние матчи",
		0.26,
		scoreWinrate(input.TeamA.Recent),
		scoreWinrate(input.TeamB.Recent),
		fmt.Sprintf(
			"%s: %d/%d побед, %s: %d/%d побед.",
			input.TeamA.Team.Name,
			input.TeamA.Recent.Wins,
			input.TeamA.Recent.Matches,
			input.TeamB.Team.Name,
			input.TeamB.Recent.Wins,
			input.TeamB.Recent.Matches,
		),
	))

	factors = append(factors, factor(
		"current_patch",
		"Форма на текущем патче",
		0.16,
		optionalWinrateScore(input.TeamA.Patch, input.TeamA.HasPatchContext),
		optionalWinrateScore(input.TeamB.Patch, input.TeamB.HasPatchContext),
		optionalWinrateExplanation(input.TeamA.Team.Name, input.TeamB.Team.Name, input.TeamA.Patch, input.TeamB.Patch, input.TeamA.HasPatchContext && input.TeamB.HasPatchContext, "патче"),
	))

	factors = append(factors, factor(
		"head_to_head",
		"Личные встречи",
		0.14,
		optionalRate(input.HeadToHead.Matches, input.HeadToHead.TeamARate),
		optionalRate(input.HeadToHead.Matches, input.HeadToHead.TeamBRate),
		h2hExplanation(input.TeamA.Team.Name, input.TeamB.Team.Name, input.HeadToHead),
	))

	factors = append(factors, factor(
		"tournament_form",
		"Форма на турнире",
		0.10,
		optionalWinrateScore(input.TeamA.Tournament, input.TeamA.HasTournamentContext),
		optionalWinrateScore(input.TeamB.Tournament, input.TeamB.HasTournamentContext),
		optionalWinrateExplanation(input.TeamA.Team.Name, input.TeamB.Team.Name, input.TeamA.Tournament, input.TeamB.Tournament, input.TeamA.HasTournamentContext && input.TeamB.HasTournamentContext, "турнире"),
	))

	factors = append(factors, factor(
		"draft_strength",
		"Сила драфта",
		0.16,
		draftScore(input.TeamA.DraftHeroWinrates),
		draftScore(input.TeamB.DraftHeroWinrates),
		draftExplanation(input.TeamA.Team.Name, input.TeamB.Team.Name, input.TeamA.DraftHeroWinrates, input.TeamB.DraftHeroWinrates),
	))

	factors = append(factors, factor(
		"side",
		"Сторона Radiant/Dire",
		0.06,
		optionalWinrateScore(input.TeamA.Side, input.TeamA.HasSideContext),
		optionalWinrateScore(input.TeamB.Side, input.TeamB.HasSideContext),
		sideExplanation(input.TeamA, input.TeamB),
	))

	factors = append(factors, factor(
		"average_duration",
		"Темп и длительность матчей",
		0.06,
		durationScore(input.TeamA.AverageDuration),
		durationScore(input.TeamB.AverageDuration),
		durationExplanation(input.TeamA.Team.Name, input.TeamB.Team.Name, input.TeamA.AverageDuration, input.TeamB.AverageDuration),
	))

	factors = append(factors, factor(
		"series_context",
		"Формат серии и стадия",
		0.06,
		seriesScore(input.BestOf, input.TeamA.Recent, input.TeamA.Tournament),
		seriesScore(input.BestOf, input.TeamB.Recent, input.TeamB.Tournament),
		seriesExplanation(input.BestOf, input.Stage),
	))

	probA := 0.5
	usableFactors := 0
	for i := range factors {
		factors[i].Impact = (factors[i].TeamAScore - factors[i].TeamBScore) * factors[i].Weight * 0.5
		probA += factors[i].Impact
		if math.Abs(factors[i].TeamAScore-0.5) > 0.001 || math.Abs(factors[i].TeamBScore-0.5) > 0.001 {
			usableFactors++
		}
	}

	probA = clamp(probA, 0.05, 0.95)
	probB := 1 - probA
	confidence := clamp(0.35+float64(usableFactors)/float64(len(factors))*0.5, 0.35, 0.85)

	return domain.Prediction{
		MatchID:             input.MatchID,
		TeamAID:             input.TeamA.Team.ID,
		TeamBID:             input.TeamB.Team.ID,
		TeamAName:           input.TeamA.Team.Name,
		TeamBName:           input.TeamB.Team.Name,
		TeamAWinProbability: round4(probA),
		TeamBWinProbability: round4(probB),
		Confidence:          round4(confidence),
		Summary:             summary(input.TeamA.Team.Name, input.TeamB.Team.Name, probA, factors),
		Factors:             factors,
	}
}

func factor(key, name string, weight, teamAScore, teamBScore float64, explanation string) domain.PredictionFactor {
	return domain.PredictionFactor{
		Key:         key,
		Name:        name,
		Weight:      weight,
		TeamAScore:  round4(clamp(teamAScore, 0, 1)),
		TeamBScore:  round4(clamp(teamBScore, 0, 1)),
		Explanation: explanation,
	}
}

func scoreWinrate(stat domain.WinrateStat) float64 {
	if stat.Matches == 0 {
		return 0.5
	}
	reliability := clamp(float64(stat.Matches)/10.0, 0.35, 1.0)
	return 0.5 + (stat.Winrate-0.5)*reliability
}

func optionalWinrateScore(stat domain.WinrateStat, ok bool) float64 {
	if !ok || stat.Matches == 0 {
		return 0.5
	}
	return scoreWinrate(stat)
}

func optionalRate(matches int, rate float64) float64 {
	if matches == 0 {
		return 0.5
	}
	reliability := clamp(float64(matches)/8.0, 0.4, 1.0)
	return 0.5 + (rate-0.5)*reliability
}

func draftScore(stats []domain.HeroAggregateStat) float64 {
	if len(stats) == 0 {
		return 0.5
	}

	total := 0.0
	for _, stat := range stats {
		if stat.Matches == 0 {
			total += 0.5
			continue
		}
		reliability := clamp(float64(stat.Matches)/40.0, 0.35, 1.0)
		total += 0.5 + (stat.Winrate-0.5)*reliability
	}
	return clamp(total/float64(len(stats)), 0, 1)
}

func durationScore(stat domain.DurationStat) float64 {
	if stat.Matches == 0 || stat.AverageSeconds <= 0 {
		return 0.5
	}
	// 40 minutes is neutral. Faster average closing time is a small positive signal.
	return clamp(0.5+(2400-stat.AverageSeconds)/3600, 0.25, 0.75)
}

func seriesScore(bestOf int, recent domain.WinrateStat, tournament domain.WinrateStat) float64 {
	if bestOf <= 1 {
		return 0.5
	}
	base := scoreWinrate(recent)
	if tournament.Matches > 0 {
		base = (base + scoreWinrate(tournament)) / 2
	}
	return clamp(0.5+(base-0.5)*0.65, 0, 1)
}

func optionalWinrateExplanation(teamA, teamB string, a, b domain.WinrateStat, ok bool, scope string) string {
	if !ok || (a.Matches == 0 && b.Matches == 0) {
		return fmt.Sprintf("По %s пока мало сохраненных матчей, фактор нейтрален.", scope)
	}
	return fmt.Sprintf("%s на %s: %d/%d побед, %s: %d/%d побед.", teamA, scope, a.Wins, a.Matches, teamB, b.Wins, b.Matches)
}

func h2hExplanation(teamA, teamB string, stat domain.HeadToHeadStat) string {
	if stat.Matches == 0 {
		return "Личных встреч в сохраненной базе пока нет, фактор нейтрален."
	}
	return fmt.Sprintf("В последних личных встречах %s выиграла %d, %s выиграла %d из %d.", teamA, stat.TeamAWins, teamB, stat.TeamBWins, stat.Matches)
}

func draftExplanation(teamA, teamB string, a, b []domain.HeroAggregateStat) string {
	if len(a) == 0 && len(b) == 0 {
		return "Draft не передан или по героям нет статистики, фактор нейтрален."
	}
	return fmt.Sprintf("Средняя сила выбранных героев: %s %.1f%%, %s %.1f%%.", teamA, draftScore(a)*100, teamB, draftScore(b)*100)
}

func sideExplanation(a, b TeamContext) string {
	if !a.HasSideContext || !b.HasSideContext {
		return "Стороны команд неизвестны или по ним мало данных, фактор нейтрален."
	}
	return fmt.Sprintf("%s на стороне %s: %d/%d побед, %s на стороне %s: %d/%d побед.", a.Team.Name, a.SideName, a.Side.Wins, a.Side.Matches, b.Team.Name, b.SideName, b.Side.Wins, b.Side.Matches)
}

func durationExplanation(teamA, teamB string, a, b domain.DurationStat) string {
	if a.Matches == 0 && b.Matches == 0 {
		return "Недостаточно матчей для оценки среднего темпа."
	}
	return fmt.Sprintf("Средняя длительность последних матчей: %s %.1f мин, %s %.1f мин.", teamA, a.AverageSeconds/60, teamB, b.AverageSeconds/60)
}

func seriesExplanation(bestOf int, stage string) string {
	if bestOf <= 1 {
		return "BO1 сильнее зависит от одного draft и снижает влияние долгосрочной формы."
	}
	if stage == "" {
		return fmt.Sprintf("BO%d дает больше веса стабильной форме команды.", bestOf)
	}
	return fmt.Sprintf("BO%d, стадия %s: стабильная форма важнее одной удачной карты.", bestOf, stage)
}

func summary(teamA, teamB string, probA float64, factors []domain.PredictionFactor) string {
	leader := teamA
	loser := teamB
	prob := probA
	if probA < 0.5 {
		leader = teamB
		loser = teamA
		prob = 1 - probA
	}

	sorted := append([]domain.PredictionFactor(nil), factors...)
	sort.Slice(sorted, func(i, j int) bool {
		return math.Abs(sorted[i].Impact) > math.Abs(sorted[j].Impact)
	})

	reasons := make([]string, 0, 3)
	for _, f := range sorted {
		if len(reasons) == 3 {
			break
		}
		if math.Abs(f.Impact) < 0.005 {
			continue
		}
		favorsA := f.Impact > 0
		if (leader == teamA && favorsA) || (leader == teamB && !favorsA) {
			reasons = append(reasons, strings.ToLower(f.Name))
		}
	}
	if len(reasons) == 0 {
		return fmt.Sprintf("Матч выглядит близким: %s получает %.0f%% против %s за счет нейтральной суммы факторов.", leader, prob*100, loser)
	}

	return fmt.Sprintf("%s имеет %.0f%% шанс победы против %s: ключевые причины - %s.", leader, prob*100, loser, strings.Join(reasons, ", "))
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}
