import 'dota_hero.dart';

class HeroDraftStat {
  const HeroDraftStat({
    required this.hero,
    required this.picks,
    required this.wins,
    required this.bans,
    required this.winrate,
  });

  final DotaHero hero;
  final int picks;
  final int wins;
  final int bans;
  final double winrate;

  factory HeroDraftStat.fromJson(Map<String, dynamic> json) {
    return HeroDraftStat(
      hero: DotaHero.fromJson(json['hero'] as Map<String, dynamic>),
      picks: (json['picks'] as num?)?.toInt() ?? 0,
      wins: (json['wins'] as num?)?.toInt() ?? 0,
      bans: (json['bans'] as num?)?.toInt() ?? 0,
      winrate: ((json['winrate'] as num?) ?? 0.5).toDouble(),
    );
  }
}
