import 'package:flutter/material.dart';

import '../models/dota_match.dart';
import '../models/prediction.dart';
import '../services/api_client.dart';
import '../widgets/app_chrome.dart';
import '../widgets/probability_bar.dart';
import '../widgets/state_views.dart';

class PredictionScreen extends StatefulWidget {
  const PredictionScreen({
    this.match,
    this.teamAId,
    this.teamBId,
    this.bestOf = 3,
    super.key,
  });

  final DotaMatch? match;
  final int? teamAId;
  final int? teamBId;
  final int bestOf;

  @override
  State<PredictionScreen> createState() => _PredictionScreenState();
}

class _PredictionScreenState extends State<PredictionScreen> {
  final _api = ApiClient();
  late Future<Prediction> _future;

  @override
  void initState() {
    super.initState();
    _future = _load();
  }

  Future<Prediction> _load() {
    return _api.createPrediction(
      matchId: widget.match?.id,
      teamAId: widget.teamAId,
      teamBId: widget.teamBId,
      bestOf: widget.match?.bestOf ?? widget.bestOf,
    );
  }

  @override
  Widget build(BuildContext context) {
    return AppChrome(
      title: 'Прогноз',
      child: FutureBuilder<Prediction>(
        future: _future,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const LoadingView();
          }
          if (snapshot.hasError) {
            return ErrorView(
              message: '${snapshot.error}',
              onRetry: () => setState(() => _future = _load()),
            );
          }

          final prediction = snapshot.data!;
          final positivesA = prediction.factors
              .where((f) => f.impact > 0.005)
              .toList();
          final positivesB = prediction.factors
              .where((f) => f.impact < -0.005)
              .toList();

          return Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 1040),
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  Card(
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
                          const SizedBox(height: 18),
                          Text(
                            prediction.summary,
                            style: Theme.of(context).textTheme.titleMedium,
                          ),
                          const SizedBox(height: 10),
                          LinearProgressIndicator(value: prediction.confidence),
                          const SizedBox(height: 6),
                          Text(
                            'Уверенность ${(prediction.confidence * 100).round()}%',
                          ),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(height: 12),
                  LayoutBuilder(
                    builder: (context, constraints) {
                      final wide = constraints.maxWidth > 760;
                      final left = _FactorColumn(
                        title: 'Плюсы ${prediction.teamAName}',
                        factors: positivesA,
                        empty: 'Явных перевесов нет',
                      );
                      final right = _FactorColumn(
                        title: 'Плюсы ${prediction.teamBName}',
                        factors: positivesB,
                        empty: 'Явных перевесов нет',
                        invertImpact: true,
                      );
                      if (!wide) {
                        return Column(
                          children: [left, const SizedBox(height: 12), right],
                        );
                      }
                      return Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Expanded(child: left),
                          const SizedBox(width: 12),
                          Expanded(child: right),
                        ],
                      );
                    },
                  ),
                  const SizedBox(height: 12),
                  Text(
                    'Факторы',
                    style: Theme.of(context).textTheme.titleLarge,
                  ),
                  const SizedBox(height: 8),
                  ...prediction.factors.map(
                    (factor) => Padding(
                      padding: const EdgeInsets.only(bottom: 8),
                      child: _FactorTile(factor: factor),
                    ),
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

class _FactorColumn extends StatelessWidget {
  const _FactorColumn({
    required this.title,
    required this.factors,
    required this.empty,
    this.invertImpact = false,
  });

  final String title;
  final List<PredictionFactor> factors;
  final String empty;
  final bool invertImpact;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(title, style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 10),
            if (factors.isEmpty)
              Text(empty)
            else
              ...factors.map(
                (factor) => Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: Row(
                    children: [
                      Icon(
                        Icons.add_circle_outline,
                        color: Theme.of(context).colorScheme.primary,
                        size: 18,
                      ),
                      const SizedBox(width: 8),
                      Expanded(
                        child: Text(
                          '${factor.name} · ${((invertImpact ? -factor.impact : factor.impact) * 100).toStringAsFixed(1)} п.п.',
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

class _FactorTile extends StatelessWidget {
  const _FactorTile({required this.factor});

  final PredictionFactor factor;

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    final impactColor = factor.impact >= 0 ? colors.primary : colors.tertiary;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    factor.name,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                ),
                const SizedBox(width: 8),
                Text(
                  '${(factor.impact * 100).toStringAsFixed(1)} п.п.',
                  style: TextStyle(
                    color: impactColor,
                    fontWeight: FontWeight.w700,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 8),
            ClipRRect(
              borderRadius: BorderRadius.circular(8),
              child: LinearProgressIndicator(
                minHeight: 8,
                value: factor.teamAScore.clamp(0, 1),
                backgroundColor: colors.tertiaryContainer,
              ),
            ),
            const SizedBox(height: 8),
            Text(factor.explanation),
          ],
        ),
      ),
    );
  }
}
