class Team {
  const Team({
    required this.id,
    required this.name,
    this.tag = '',
    this.logoUrl = '',
    this.country = '',
    this.rating = 0,
    this.wins = 0,
    this.losses = 0,
  });

  final int id;
  final String name;
  final String tag;
  final String logoUrl;
  final String country;
  final double rating;
  final int wins;
  final int losses;

  double get winrate {
    final total = wins + losses;
    if (total == 0) return 0.5;
    return wins / total;
  }

  factory Team.fromJson(Map<String, dynamic> json) {
    return Team(
      id: json['id'] as int,
      name: (json['name'] as String?) ?? 'Team ${json['id']}',
      tag: (json['tag'] as String?) ?? '',
      logoUrl: (json['logo_url'] as String?) ?? '',
      country: (json['country'] as String?) ?? '',
      rating: ((json['rating'] as num?) ?? 0).toDouble(),
      wins: (json['wins'] as num?)?.toInt() ?? 0,
      losses: (json['losses'] as num?)?.toInt() ?? 0,
    );
  }
}
