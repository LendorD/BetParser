class DotaHero {
  const DotaHero({
    required this.id,
    required this.name,
    required this.localizedName,
    this.primaryAttr = '',
    this.attackType = '',
    this.roles = const [],
    this.imageUrl = '',
    this.iconUrl = '',
    this.proPick = 0,
    this.proWin = 0,
    this.proBan = 0,
  });

  final int id;
  final String name;
  final String localizedName;
  final String primaryAttr;
  final String attackType;
  final List<String> roles;
  final String imageUrl;
  final String iconUrl;
  final int proPick;
  final int proWin;
  final int proBan;

  double get proWinrate => proPick == 0 ? 0.5 : proWin / proPick;

  factory DotaHero.fromJson(Map<String, dynamic> json) {
    return DotaHero(
      id: json['id'] as int,
      name: (json['name'] as String?) ?? '',
      localizedName:
          (json['localized_name'] as String?) ?? 'Hero ${json['id']}',
      primaryAttr: (json['primary_attr'] as String?) ?? '',
      attackType: (json['attack_type'] as String?) ?? '',
      roles: ((json['roles'] as List?) ?? const []).map((e) => '$e').toList(),
      imageUrl: (json['image_url'] as String?) ?? '',
      iconUrl: (json['icon_url'] as String?) ?? '',
      proPick: (json['pro_pick'] as num?)?.toInt() ?? 0,
      proWin: (json['pro_win'] as num?)?.toInt() ?? 0,
      proBan: (json['pro_ban'] as num?)?.toInt() ?? 0,
    );
  }
}
