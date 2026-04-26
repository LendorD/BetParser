class Prediction {
  const Prediction({
    required this.id,
    required this.teamAId,
    required this.teamBId,
    required this.teamAName,
    required this.teamBName,
    required this.teamAWinProbability,
    required this.teamBWinProbability,
    required this.confidence,
    required this.summary,
    required this.factors,
    this.matchId,
  });

  final int id;
  final int? matchId;
  final int teamAId;
  final int teamBId;
  final String teamAName;
  final String teamBName;
  final double teamAWinProbability;
  final double teamBWinProbability;
  final double confidence;
  final String summary;
  final List<PredictionFactor> factors;

  factory Prediction.fromJson(Map<String, dynamic> json) {
    return Prediction(
      id: json['id'] as int,
      matchId: (json['match_id'] as num?)?.toInt(),
      teamAId: json['team_a_id'] as int,
      teamBId: json['team_b_id'] as int,
      teamAName: json['team_a_name'] as String,
      teamBName: json['team_b_name'] as String,
      teamAWinProbability: ((json['team_a_win_probability'] as num?) ?? 0)
          .toDouble(),
      teamBWinProbability: ((json['team_b_win_probability'] as num?) ?? 0)
          .toDouble(),
      confidence: ((json['confidence'] as num?) ?? 0).toDouble(),
      summary: (json['summary'] as String?) ?? '',
      factors: ((json['factors'] as List?) ?? const [])
          .map(
            (item) => PredictionFactor.fromJson(item as Map<String, dynamic>),
          )
          .toList(),
    );
  }
}

class PredictionFactor {
  const PredictionFactor({
    required this.key,
    required this.name,
    required this.weight,
    required this.teamAScore,
    required this.teamBScore,
    required this.impact,
    required this.explanation,
  });

  final String key;
  final String name;
  final double weight;
  final double teamAScore;
  final double teamBScore;
  final double impact;
  final String explanation;

  factory PredictionFactor.fromJson(Map<String, dynamic> json) {
    return PredictionFactor(
      key: json['key'] as String,
      name: json['name'] as String,
      weight: ((json['weight'] as num?) ?? 0).toDouble(),
      teamAScore: ((json['team_a_score'] as num?) ?? 0).toDouble(),
      teamBScore: ((json['team_b_score'] as num?) ?? 0).toDouble(),
      impact: ((json['impact'] as num?) ?? 0).toDouble(),
      explanation: (json['explanation'] as String?) ?? '',
    );
  }
}
