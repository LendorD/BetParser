class DotaMatch {
  const DotaMatch({
    required this.id,
    required this.radiantTeamId,
    required this.direTeamId,
    required this.startTime,
    this.radiantName = '',
    this.direName = '',
    this.tournamentId,
    this.patchId,
    this.bestOf = 1,
    this.stage = '',
    this.durationSeconds = 0,
    this.radiantScore = 0,
    this.direScore = 0,
    this.radiantWin,
    this.status = 'unknown',
  });

  final int id;
  final int radiantTeamId;
  final int direTeamId;
  final String radiantName;
  final String direName;
  final int? tournamentId;
  final int? patchId;
  final int bestOf;
  final String stage;
  final int durationSeconds;
  final DateTime startTime;
  final int radiantScore;
  final int direScore;
  final bool? radiantWin;
  final String status;

  String get radiantLabel =>
      radiantName.isEmpty ? 'Team $radiantTeamId' : radiantName;

  String get direLabel => direName.isEmpty ? 'Team $direTeamId' : direName;

  String get resultLabel {
    if (radiantWin == null) return 'vs';
    return radiantWin!
        ? '$radiantScore : $direScore'
        : '$radiantScore : $direScore';
  }

  factory DotaMatch.fromJson(Map<String, dynamic> json) {
    return DotaMatch(
      id: json['id'] as int,
      radiantTeamId: json['radiant_team_id'] as int,
      direTeamId: json['dire_team_id'] as int,
      radiantName: (json['radiant_name'] as String?) ?? '',
      direName: (json['dire_name'] as String?) ?? '',
      tournamentId: (json['tournament_id'] as num?)?.toInt(),
      patchId: (json['patch_id'] as num?)?.toInt(),
      bestOf: (json['best_of'] as num?)?.toInt() ?? 1,
      stage: (json['stage'] as String?) ?? '',
      durationSeconds: (json['duration_seconds'] as num?)?.toInt() ?? 0,
      startTime: DateTime.parse(json['start_time'] as String).toLocal(),
      radiantScore: (json['radiant_score'] as num?)?.toInt() ?? 0,
      direScore: (json['dire_score'] as num?)?.toInt() ?? 0,
      radiantWin: json['radiant_win'] as bool?,
      status: (json['status'] as String?) ?? 'unknown',
    );
  }
}
