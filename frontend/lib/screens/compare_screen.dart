import 'package:flutter/material.dart';

import '../models/prediction.dart';
import '../models/team.dart';
import '../services/api_client.dart';
import '../widgets/app_chrome.dart';
import '../widgets/probability_bar.dart';
import '../widgets/state_views.dart';

class CompareScreen extends StatefulWidget {
  const CompareScreen({super.key});

  static const routeName = '/compare';

  @override
  State<CompareScreen> createState() => _CompareScreenState();
}

class _CompareScreenState extends State<CompareScreen> {
  final _api = ApiClient();
  late Future<List<Team>> _teams;
  Team? _left;
  Team? _right;
  Future<Prediction>? _prediction;

  @override
  void initState() {
    super.initState();
    _teams = _api.fetchTeams(limit: 150);
  }

  void _predict() {
    final left = _left;
    final right = _right;
    if (left == null || right == null || left.id == right.id) return;
    setState(() {
      _prediction = _api.createPrediction(teamAId: left.id, teamBId: right.id);
    });
  }

  @override
  Widget build(BuildContext context) {
    return AppChrome(
      title: 'Сравнение',
      currentRoute: CompareScreen.routeName,
      child: FutureBuilder<List<Team>>(
        future: _teams,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const LoadingView();
          }
          if (snapshot.hasError) {
            return ErrorView(
              message: '${snapshot.error}',
              onRetry: () =>
                  setState(() => _teams = _api.fetchTeams(limit: 150)),
            );
          }
          final teams = snapshot.data ?? const [];
          return Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 960),
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  Card(
                    child: Padding(
                      padding: const EdgeInsets.all(16),
                      child: LayoutBuilder(
                        builder: (context, constraints) {
                          final wide = constraints.maxWidth > 680;
                          final left = _TeamDropdown(
                            label: 'Команда A',
                            value: _left,
                            teams: teams,
                            onChanged: (team) => setState(() => _left = team),
                          );
                          final right = _TeamDropdown(
                            label: 'Команда B',
                            value: _right,
                            teams: teams,
                            onChanged: (team) => setState(() => _right = team),
                          );
                          return Column(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              wide
                                  ? Row(
                                      children: [
                                        Expanded(child: left),
                                        const SizedBox(width: 12),
                                        Expanded(child: right),
                                      ],
                                    )
                                  : Column(
                                      children: [
                                        left,
                                        const SizedBox(height: 12),
                                        right,
                                      ],
                                    ),
                              const SizedBox(height: 12),
                              FilledButton.icon(
                                onPressed:
                                    _left == null ||
                                        _right == null ||
                                        _left?.id == _right?.id
                                    ? null
                                    : _predict,
                                icon: const Icon(Icons.insights),
                                label: const Text('Рассчитать'),
                              ),
                            ],
                          );
                        },
                      ),
                    ),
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
                        final prediction = predictionSnapshot.data!;
                        return Card(
                          child: Padding(
                            padding: const EdgeInsets.all(18),
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.stretch,
                              children: [
                                ProbabilityBar(
                                  leftProbability:
                                      prediction.teamAWinProbability,
                                  leftLabel: prediction.teamAName,
                                  rightLabel: prediction.teamBName,
                                ),
                                const SizedBox(height: 14),
                                Text(prediction.summary),
                                const SizedBox(height: 12),
                                ...prediction.factors
                                    .take(4)
                                    .map(
                                      (factor) => ListTile(
                                        contentPadding: EdgeInsets.zero,
                                        leading: const Icon(
                                          Icons.analytics_outlined,
                                        ),
                                        title: Text(factor.name),
                                        subtitle: Text(factor.explanation),
                                        trailing: Text(
                                          '${(factor.impact * 100).toStringAsFixed(1)} п.п.',
                                        ),
                                      ),
                                    ),
                              ],
                            ),
                          ),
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

class _TeamDropdown extends StatelessWidget {
  const _TeamDropdown({
    required this.label,
    required this.value,
    required this.teams,
    required this.onChanged,
  });

  final String label;
  final Team? value;
  final List<Team> teams;
  final ValueChanged<Team?> onChanged;

  @override
  Widget build(BuildContext context) {
    return DropdownButtonFormField<Team>(
      initialValue: value,
      decoration: InputDecoration(
        labelText: label,
        border: const OutlineInputBorder(),
      ),
      items: teams
          .map(
            (team) => DropdownMenuItem<Team>(
              value: team,
              child: Text(
                team.name,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
            ),
          )
          .toList(),
      onChanged: onChanged,
    );
  }
}
