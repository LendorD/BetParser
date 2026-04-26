import 'package:flutter/material.dart';

import '../models/dota_hero.dart';
import '../services/api_client.dart';
import '../widgets/app_chrome.dart';
import '../widgets/state_views.dart';
import 'hero_screen.dart';

class HeroListScreen extends StatefulWidget {
  const HeroListScreen({super.key});

  static const routeName = '/heroes';

  @override
  State<HeroListScreen> createState() => _HeroListScreenState();
}

class _HeroListScreenState extends State<HeroListScreen> {
  final _api = ApiClient();
  late Future<List<DotaHero>> _future;

  @override
  void initState() {
    super.initState();
    _future = _api.fetchHeroes();
  }

  @override
  Widget build(BuildContext context) {
    return AppChrome(
      title: 'Герои',
      currentRoute: HeroListScreen.routeName,
      child: FutureBuilder<List<DotaHero>>(
        future: _future,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const LoadingView();
          }
          if (snapshot.hasError) {
            return ErrorView(
              message: '${snapshot.error}',
              onRetry: () => setState(() => _future = _api.fetchHeroes()),
            );
          }
          final heroes = snapshot.data ?? const [];
          return Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 1180),
              child: GridView.builder(
                padding: const EdgeInsets.all(16),
                gridDelegate: const SliverGridDelegateWithMaxCrossAxisExtent(
                  maxCrossAxisExtent: 230,
                  mainAxisExtent: 124,
                  crossAxisSpacing: 12,
                  mainAxisSpacing: 12,
                ),
                itemCount: heroes.length,
                itemBuilder: (context, index) {
                  final hero = heroes[index];
                  return _HeroCard(
                    hero: hero,
                    onTap: () => Navigator.of(context).push(
                      MaterialPageRoute(
                        builder: (_) =>
                            HeroScreen(heroId: hero.id, initial: hero),
                      ),
                    ),
                  );
                },
              ),
            ),
          );
        },
      ),
    );
  }
}

class _HeroCard extends StatelessWidget {
  const _HeroCard({required this.hero, required this.onTap});

  final DotaHero hero;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final image = heroImageUrl(hero.iconUrl);
    return Card(
      child: InkWell(
        borderRadius: BorderRadius.circular(8),
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  CircleAvatar(
                    backgroundColor: Theme.of(
                      context,
                    ).colorScheme.secondaryContainer,
                    foregroundImage: image.isEmpty ? null : NetworkImage(image),
                    child: image.isEmpty
                        ? const Icon(Icons.shield_outlined)
                        : null,
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: Text(
                      hero.localizedName,
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.titleMedium,
                    ),
                  ),
                ],
              ),
              const Spacer(),
              Text('Pro winrate ${(hero.proWinrate * 100).round()}%'),
              Text(
                '${hero.proPick} picks · ${hero.proBan} bans',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ],
          ),
        ),
      ),
    );
  }
}

String heroImageUrl(String path) {
  if (path.isEmpty) return '';
  if (path.startsWith('http')) return path;
  return 'https://cdn.cloudflare.steamstatic.com$path';
}
