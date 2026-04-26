import 'package:flutter/material.dart';

import '../models/dota_hero.dart';
import '../models/prediction.dart';
import '../models/team.dart';
import '../services/api_client.dart';
import '../widgets/app_chrome.dart';
import '../widgets/probability_bar.dart';
import '../widgets/state_views.dart';

class PredictionLabScreen extends StatefulWidget {
  const PredictionLabScreen({super.key});

  static const routeName = '/prediction-lab';

  @override
  State<PredictionLabScreen> createState() => _PredictionLabScreenState();
}

class _PredictionLabScreenState extends State<PredictionLabScreen> {
  final _api = ApiClient();
  late Future<({List<Team> teams, List<DotaHero> heroes})> _data;
  Team? _teamA;
  Team? _teamB;
  int _bestOf = 3;
  final _teamAPicks = List<int?>.filled(5, null);
  final _teamBPicks = List<int?>.filled(5, null);
  Future<Prediction>? _prediction;

  @override
  void initState() {
    super.initState();
    _data = _load();
  }

  Future<({List<Team> teams, List<DotaHero> heroes})> _load() async {
    final teams = await _api.fetchTier1Teams();
    final heroes = await _api.fetchHeroes();
    if (mounted && teams.length >= 2) {
      setState(() {
        _teamA ??= teams[0];
        _teamB ??= teams[1];
      });
    }
    return (teams: teams, heroes: heroes);
  }

  void _analyze() {
    final teamA = _teamA;
    final teamB = _teamB;
    if (teamA == null || teamB == null || teamA.id == teamB.id) {
      return;
    }

    setState(() {
      _prediction = _api.createPrediction(
        teamAId: teamA.id,
        teamBId: teamB.id,
        bestOf: _bestOf,
        teamAPicks: _teamAPicks.whereType<int>().toList(),
        teamBPicks: _teamBPicks.whereType<int>().toList(),
      );
    });
  }

  @override
  Widget build(BuildContext context) {
    return AppChrome(
      title: 'Prediction Lab',
      currentRoute: PredictionLabScreen.routeName,
      child: FutureBuilder<({List<Team> teams, List<DotaHero> heroes})>(
        future: _data,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const LoadingView();
          }
          if (snapshot.hasError) {
            return ErrorView(
              message: '${snapshot.error}',
              onRetry: () => setState(() => _data = _load()),
            );
          }

          final data = snapshot.data!;
          return Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 1180),
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  _LabControls(
                    teams: data.teams,
                    heroes: data.heroes,
                    teamA: _teamA,
                    teamB: _teamB,
                    bestOf: _bestOf,
                    teamAPicks: _teamAPicks,
                    teamBPicks: _teamBPicks,
                    onTeamAChanged: (team) => setState(() => _teamA = team),
                    onTeamBChanged: (team) => setState(() => _teamB = team),
                    onBestOfChanged: (value) => setState(() => _bestOf = value),
                    onPickChanged: (side, index, heroID) {
                      setState(() {
                        if (side == _DraftSide.teamA) {
                          _teamAPicks[index] = heroID;
                        } else {
                          _teamBPicks[index] = heroID;
                        }
                      });
                    },
                    onAnalyze: _analyze,
                  ),
                  const SizedBox(height: 12),
                  if (_prediction != null)
                    FutureBuilder<Prediction>(
                      future: _prediction,
                      builder: (context, predictionSnapshot) {
                        if (predictionSnapshot.connectionState !=
                            ConnectionState.done) {
                          return const Card(
                            child: Padding(
                              padding: EdgeInsets.all(24),
                              child: Center(child: CircularProgressIndicator()),
                            ),
                          );
                        }
                        if (predictionSnapshot.hasError) {
                          return Card(
                            child: Padding(
                              padding: const EdgeInsets.all(16),
                              child: Text('${predictionSnapshot.error}'),
                            ),
                          );
                        }
                        return _PredictionResult(
                          prediction: predictionSnapshot.data!,
                        );
                      },
                    ),
                ],
              ),
            ),
          );
        },
      ),
    );
  }
}

enum _DraftSide { teamA, teamB }

class _LabControls extends StatelessWidget {
  const _LabControls({
    required this.teams,
    required this.heroes,
    required this.teamA,
    required this.teamB,
    required this.bestOf,
    required this.teamAPicks,
    required this.teamBPicks,
    required this.onTeamAChanged,
    required this.onTeamBChanged,
    required this.onBestOfChanged,
    required this.onPickChanged,
    required this.onAnalyze,
  });

  final List<Team> teams;
  final List<DotaHero> heroes;
  final Team? teamA;
  final Team? teamB;
  final int bestOf;
  final List<int?> teamAPicks;
  final List<int?> teamBPicks;
  final ValueChanged<Team?> onTeamAChanged;
  final ValueChanged<Team?> onTeamBChanged;
  final ValueChanged<int> onBestOfChanged;
  final void Function(_DraftSide side, int index, int? heroID) onPickChanged;
  final VoidCallback onAnalyze;

  @override
  Widget build(BuildContext context) {
    final wide = MediaQuery.sizeOf(context).width > 860;
    final left = _DraftColumn(
      title: 'Team A',
      teams: teams,
      heroes: heroes,
      team: teamA,
      picks: teamAPicks,
      onTeamChanged: onTeamAChanged,
      onPickChanged: (index, heroID) =>
          onPickChanged(_DraftSide.teamA, index, heroID),
    );
    final right = _DraftColumn(
      title: 'Team B',
      teams: teams,
      heroes: heroes,
      team: teamB,
      picks: teamBPicks,
      onTeamChanged: onTeamBChanged,
      onPickChanged: (index, heroID) =>
          onPickChanged(_DraftSide.teamB, index, heroID),
    );

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    'Manual draft analysis',
                    style: Theme.of(context).textTheme.titleLarge,
                  ),
                ),
                SegmentedButton<int>(
                  segments: const [
                    ButtonSegment(value: 1, label: Text('BO1')),
                    ButtonSegment(value: 3, label: Text('BO3')),
                    ButtonSegment(value: 5, label: Text('BO5')),
                  ],
                  selected: {bestOf},
                  onSelectionChanged: (values) => onBestOfChanged(values.first),
                ),
              ],
            ),
            const SizedBox(height: 16),
            wide
                ? Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(child: left),
                      const SizedBox(width: 12),
                      Expanded(child: right),
                    ],
                  )
                : Column(children: [left, const SizedBox(height: 12), right]),
            const SizedBox(height: 16),
            FilledButton.icon(
              onPressed:
                  teamA == null || teamB == null || teamA?.id == teamB?.id
                  ? null
                  : onAnalyze,
              icon: const Icon(Icons.insights),
              label: const Text('Analyze draft'),
            ),
          ],
        ),
      ),
    );
  }
}

class _DraftColumn extends StatelessWidget {
  const _DraftColumn({
    required this.title,
    required this.teams,
    required this.heroes,
    required this.team,
    required this.picks,
    required this.onTeamChanged,
    required this.onPickChanged,
  });

  final String title;
  final List<Team> teams;
  final List<DotaHero> heroes;
  final Team? team;
  final List<int?> picks;
  final ValueChanged<Team?> onTeamChanged;
  final void Function(int index, int? heroID) onPickChanged;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(title, style: Theme.of(context).textTheme.titleMedium),
        const SizedBox(height: 8),
        DropdownButtonFormField<Team>(
          initialValue: team,
          isExpanded: true,
          decoration: const InputDecoration(border: OutlineInputBorder()),
          items: teams
              .map(
                (team) => DropdownMenuItem(
                  value: team,
                  child: Text(team.name, overflow: TextOverflow.ellipsis),
                ),
              )
              .toList(),
          onChanged: onTeamChanged,
        ),
        const SizedBox(height: 12),
        for (var i = 0; i < 5; i++) ...[
          DropdownButtonFormField<int?>(
            initialValue: picks[i],
            isExpanded: true,
            decoration: InputDecoration(
              border: const OutlineInputBorder(),
              labelText: 'Pick ${i + 1}',
            ),
            items: [
              const DropdownMenuItem<int?>(value: null, child: Text('No hero')),
              ...heroes.map(
                (hero) => DropdownMenuItem<int?>(
                  value: hero.id,
                  child: Text(
                    hero.localizedName,
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
              ),
            ],
            onChanged: (heroID) => onPickChanged(i, heroID),
          ),
          const SizedBox(height: 8),
        ],
      ],
    );
  }
}

class _PredictionResult extends StatelessWidget {
  const _PredictionResult({required this.prediction});

  final Prediction prediction;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ProbabilityBar(
              leftProbability: prediction.teamAWinProbability,
              leftLabel: prediction.teamAName,
              rightLabel: prediction.teamBName,
            ),
            const SizedBox(height: 16),
            Text(
              prediction.summary,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 12),
            ...prediction.factors.map(
              (factor) => ListTile(
                contentPadding: EdgeInsets.zero,
                leading: const Icon(Icons.analytics_outlined),
                title: Text(factor.name),
                subtitle: Text(factor.explanation),
                trailing: Text(
                  '${(factor.impact * 100).toStringAsFixed(1)} pp',
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
