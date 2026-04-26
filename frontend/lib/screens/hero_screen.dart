import 'package:flutter/material.dart';

import '../models/dota_hero.dart';
import '../services/api_client.dart';
import '../widgets/app_chrome.dart';
import '../widgets/state_views.dart';
import 'hero_list_screen.dart';

class HeroScreen extends StatefulWidget {
  const HeroScreen({required this.heroId, this.initial, super.key});

  final int heroId;
  final DotaHero? initial;

  @override
  State<HeroScreen> createState() => _HeroScreenState();
}

class _HeroScreenState extends State<HeroScreen> {
  final _api = ApiClient();
  late Future<DotaHero> _future;

  @override
  void initState() {
    super.initState();
    _future = _api.fetchHeroStats(widget.heroId);
  }

  @override
  Widget build(BuildContext context) {
    return AppChrome(
      title: widget.initial?.localizedName ?? 'Герой',
      child: FutureBuilder<DotaHero>(
        future: _future,
        initialData: widget.initial,
        builder: (context, snapshot) {
          if (!snapshot.hasData &&
              snapshot.connectionState != ConnectionState.done) {
            return const LoadingView();
          }
          if (snapshot.hasError && !snapshot.hasData) {
            return ErrorView(
              message: '${snapshot.error}',
              onRetry: () =>
                  setState(() => _future = _api.fetchHeroStats(widget.heroId)),
            );
          }

          final hero = snapshot.data!;
          final image = heroImageUrl(
            hero.imageUrl.isEmpty ? hero.iconUrl : hero.imageUrl,
          );
          return Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 920),
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  Card(
                    child: Padding(
                      padding: const EdgeInsets.all(18),
                      child: Row(
                        children: [
                          ClipRRect(
                            borderRadius: BorderRadius.circular(8),
                            child: SizedBox(
                              width: 116,
                              height: 76,
                              child: image.isEmpty
                                  ? ColoredBox(
                                      color: Theme.of(
                                        context,
                                      ).colorScheme.secondaryContainer,
                                      child: const Icon(
                                        Icons.shield_outlined,
                                        size: 40,
                                      ),
                                    )
                                  : Image.network(image, fit: BoxFit.cover),
                            ),
                          ),
                          const SizedBox(width: 16),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(
                                  hero.localizedName,
                                  style: Theme.of(
                                    context,
                                  ).textTheme.headlineSmall,
                                ),
                                Text(
                                  '${hero.attackType} · ${hero.primaryAttr}'
                                      .trim(),
                                ),
                                const SizedBox(height: 8),
                                Wrap(
                                  spacing: 6,
                                  runSpacing: 6,
                                  children: hero.roles
                                      .map((role) => Chip(label: Text(role)))
                                      .toList(),
                                ),
                              ],
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(height: 12),
                  Wrap(
                    spacing: 12,
                    runSpacing: 12,
                    children: [
                      _HeroMetric(label: 'Pro picks', value: '${hero.proPick}'),
                      _HeroMetric(label: 'Pro wins', value: '${hero.proWin}'),
                      _HeroMetric(label: 'Pro bans', value: '${hero.proBan}'),
                      _HeroMetric(
                        label: 'Winrate',
                        value: '${(hero.proWinrate * 100).round()}%',
                      ),
                    ],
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

class _HeroMetric extends StatelessWidget {
  const _HeroMetric({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 160,
      child: Card(
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(value, style: Theme.of(context).textTheme.headlineSmall),
              Text(label, maxLines: 1, overflow: TextOverflow.ellipsis),
            ],
          ),
        ),
      ),
    );
  }
}
