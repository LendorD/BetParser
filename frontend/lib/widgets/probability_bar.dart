import 'package:flutter/material.dart';

class ProbabilityBar extends StatelessWidget {
  const ProbabilityBar({
    required this.leftProbability,
    required this.leftLabel,
    required this.rightLabel,
    super.key,
  });

  final double leftProbability;
  final String leftLabel;
  final String rightLabel;

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    final left = leftProbability.clamp(0.0, 1.0);
    final right = 1 - left;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Text(
                '$leftLabel ${(left * 100).round()}%',
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.titleMedium,
              ),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: Text(
                '${(right * 100).round()}% $rightLabel',
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                textAlign: TextAlign.end,
                style: Theme.of(context).textTheme.titleMedium,
              ),
            ),
          ],
        ),
        const SizedBox(height: 10),
        ClipRRect(
          borderRadius: BorderRadius.circular(8),
          child: SizedBox(
            height: 18,
            child: Row(
              children: [
                Expanded(
                  flex: (left * 1000).round().clamp(1, 999),
                  child: ColoredBox(color: colors.primary),
                ),
                Expanded(
                  flex: (right * 1000).round().clamp(1, 999),
                  child: ColoredBox(color: colors.tertiary),
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }
}
