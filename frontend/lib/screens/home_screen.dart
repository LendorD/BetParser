import 'package:flutter/material.dart';

import '../models/dota_match.dart';
import '../models/team.dart';
import '../services/api_client.dart';
import '../widgets/app_chrome.dart';
import '../widgets/state_views.dart';
import '../widgets/team_badge.dart';
import 'match_screen.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});

  static const routeName = '/';

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  final _api = ApiClient();
  final _searchController = TextEditingController();
  late Future<List<DotaMatch>> _future;
  List<Team> _tier1Teams = const [];
  bool _syncing = false;
  String? _syncMessage;

  @override
  void initState() {
    super.initState();
    _future = _loadMatches();
  }

  @override
  void dispose() {
    _searchController.dispose();
    super.dispose();
  }

  Future<List<DotaMatch>> _loadMatches() async {
    final teams = _tier1Teams.isEmpty
        ? await _api.fetchTier1Teams()
        : _tier1Teams;
    if (mounted && _tier1Teams.isEmpty) {
      setState(() => _tier1Teams = teams);
    }
    return _api.fetchMatches(
      teamIds: teams.map((team) => team.id).toList(),
      query: _searchController.text,
      limit: 100,
    );
  }

  void _reload() {
    setState(() => _future = _loadMatches());
  }

  void _clearSearch() {
    setState(() {
      _searchController.clear();
      _syncMessage = null;
      _future = _loadMatches();
    });
  }

  Future<void> _syncTier1() async {
    setState(() {
      _syncing = true;
      _syncMessage = null;
    });

    try {
      final result = await _api.syncTier1();
      final matches = result['matches'] as int? ?? 0;
      final teams = result['teams'] as int? ?? 0;
      setState(() {
        _syncMessage = 'Загружено матчей: $matches, команд: $teams';
        _future = _loadMatches();
      });
    } finally {
      if (mounted) {
        setState(() => _syncing = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return AppChrome(
      title: 'BetParser',
      currentRoute: HomeScreen.routeName,
      actions: [
        TextButton(
          onPressed: _syncing ? null : _syncTier1,
          child: _syncing
              ? const SizedBox.square(
                  dimension: 18,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              : const Text('Синхронизировать Tier 1'),
        ),
        TextButton(onPressed: _reload, child: const Text('Обновить')),
      ],
      child: FutureBuilder<List<DotaMatch>>(
        future: _future,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const LoadingView();
          }
          if (snapshot.hasError) {
            return ErrorView(message: '${snapshot.error}', onRetry: _reload);
          }

          final matches = snapshot.data ?? const [];
          return Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 1180),
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  _Header(matches: matches, tier1Teams: _tier1Teams),
                  const SizedBox(height: 12),
                  _TeamSearchPanel(
                    controller: _searchController,
                    onSearch: _reload,
                    onClear: _clearSearch,
                  ),
                  const SizedBox(height: 12),
                  _Tier1Watchlist(
                    teams: _tier1Teams,
                    syncing: _syncing,
                    onSync: _syncTier1,
                  ),
                  if (_syncMessage != null) ...[
                    const SizedBox(height: 12),
                    _SyncMessage(message: _syncMessage!),
                  ],
                  const SizedBox(height: 12),
                  if (matches.isEmpty)
                    _EmptyMatches(onSync: _syncTier1, syncing: _syncing)
                  else
                    ...matches.map(
                      (match) => Padding(
                        padding: const EdgeInsets.only(bottom: 12),
                        child: _MatchTile(
                          match: match,
                          onTap: () => Navigator.of(context).push(
                            MaterialPageRoute(
                              builder: (_) => MatchScreen(match: match),
                            ),
                          ),
                        ),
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

class _Header extends StatelessWidget {
  const _Header({required this.matches, required this.tier1Teams});

  final List<DotaMatch> matches;
  final List<Team> tier1Teams;

  @override
  Widget build(BuildContext context) {
    final finished = matches.where((m) => m.radiantWin != null).length;
    final upcoming = matches.length - finished;

    return Padding(
      padding: const EdgeInsets.only(bottom: 4),
      child: Wrap(
        spacing: 12,
        runSpacing: 12,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          _Metric(
            label: 'Матчи',
            value: '${matches.length}',
            icon: Icons.sports_esports,
          ),
          _Metric(label: 'Сыграно', value: '$finished', icon: Icons.done_all),
          _Metric(label: 'Будущие', value: '$upcoming', icon: Icons.schedule),
          _Metric(
            label: 'Tier 1 команды',
            value: '${tier1Teams.length}',
            icon: Icons.workspace_premium_outlined,
          ),
          SizedBox(
            width: 360,
            child: Text(
              'Аналитика матчей Tier 1 и объяснимые прогнозы по драфту',
              style: Theme.of(context).textTheme.titleLarge,
            ),
          ),
        ],
      ),
    );
  }
}

class _TeamSearchPanel extends StatelessWidget {
  const _TeamSearchPanel({
    required this.controller,
    required this.onSearch,
    required this.onClear,
  });

  final TextEditingController controller;
  final VoidCallback onSearch;
  final VoidCallback onClear;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: LayoutBuilder(
          builder: (context, constraints) {
            final input = TextField(
              controller: controller,
              textInputAction: TextInputAction.search,
              onSubmitted: (_) => onSearch(),
              decoration: const InputDecoration(
                border: OutlineInputBorder(),
                labelText: 'Поиск по имени команды',
                hintText: 'Liquid, Falcons, BetBoom...',
                prefixIcon: Icon(Icons.search),
              ),
            );
            final buttons = Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                FilledButton(onPressed: onSearch, child: const Text('Найти')),
                OutlinedButton(
                  onPressed: onClear,
                  child: const Text('Сбросить'),
                ),
              ],
            );

            if (constraints.maxWidth < 760) {
              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [input, const SizedBox(height: 12), buttons],
              );
            }
            return Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(child: input),
                const SizedBox(width: 12),
                buttons,
              ],
            );
          },
        ),
      ),
    );
  }
}

class _Tier1Watchlist extends StatelessWidget {
  const _Tier1Watchlist({
    required this.teams,
    required this.syncing,
    required this.onSync,
  });

  final List<Team> teams;
  final bool syncing;
  final VoidCallback onSync;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    'Tier 1 команды',
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                ),
                FilledButton.tonalIcon(
                  onPressed: syncing ? null : onSync,
                  icon: syncing
                      ? const SizedBox.square(
                          dimension: 18,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        )
                      : const Icon(Icons.cloud_download_outlined),
                  label: const Text('Загрузить статистику'),
                ),
              ],
            ),
            if (teams.isNotEmpty) ...[
              const SizedBox(height: 12),
              Wrap(
                spacing: 6,
                runSpacing: 6,
                children: teams
                    .map((team) => Chip(label: Text(team.name)))
                    .toList(),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _SyncMessage extends StatelessWidget {
  const _SyncMessage({required this.message});

  final String message;

  @override
  Widget build(BuildContext context) {
    return Card(
      color: Theme.of(context).colorScheme.secondaryContainer,
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Row(
          children: [
            Icon(
              Icons.check_circle_outline,
              color: Theme.of(context).colorScheme.primary,
            ),
            const SizedBox(width: 10),
            Expanded(child: Text(message)),
          ],
        ),
      ),
    );
  }
}

class _Metric extends StatelessWidget {
  const _Metric({required this.label, required this.value, required this.icon});

  final String label;
  final String value;
  final IconData icon;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 170,
      child: Card(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Row(
            children: [
              Icon(icon, color: Theme.of(context).colorScheme.primary),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(value, style: Theme.of(context).textTheme.titleLarge),
                    Text(label, maxLines: 1, overflow: TextOverflow.ellipsis),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _MatchTile extends StatelessWidget {
  const _MatchTile({required this.match, required this.onTap});

  final DotaMatch match;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    final isWide = MediaQuery.sizeOf(context).width > 720;

    return Card(
      child: InkWell(
        borderRadius: BorderRadius.circular(8),
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: isWide
              ? Row(
                  children: [
                    Expanded(child: TeamBadge(name: match.radiantLabel)),
                    _MatchCenter(match: match),
                    Expanded(
                      child: TeamBadge(name: match.direLabel, alignEnd: true),
                    ),
                    const SizedBox(width: 8),
                    Icon(Icons.chevron_right, color: colors.primary),
                  ],
                )
              : Column(
                  children: [
                    TeamBadge(name: match.radiantLabel),
                    const SizedBox(height: 12),
                    _MatchCenter(match: match),
                    const SizedBox(height: 12),
                    TeamBadge(name: match.direLabel, alignEnd: true),
                  ],
                ),
        ),
      ),
    );
  }
}

class _MatchCenter extends StatelessWidget {
  const _MatchCenter({required this.match});

  final DotaMatch match;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 190,
      child: Column(
        children: [
          Text(
            match.resultLabel,
            style: Theme.of(context).textTheme.headlineSmall,
          ),
          const SizedBox(height: 4),
          Text(
            'BO${match.bestOf} - ${_date(match.startTime)}',
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ],
      ),
    );
  }
}

class _EmptyMatches extends StatelessWidget {
  const _EmptyMatches({required this.onSync, required this.syncing});

  final VoidCallback onSync;
  final bool syncing;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(28),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(
              Icons.dataset_outlined,
              size: 48,
              color: Theme.of(context).colorScheme.primary,
            ),
            const SizedBox(height: 14),
            Text(
              'Матчи Tier 1 пока не загружены',
              style: Theme.of(context).textTheme.titleLarge,
            ),
            const SizedBox(height: 8),
            Text(
              'Запусти синхронизацию, чтобы загрузить игры, драфты и статистику героев.',
              textAlign: TextAlign.center,
              style: Theme.of(context).textTheme.bodyMedium,
            ),
            const SizedBox(height: 18),
            FilledButton.icon(
              onPressed: syncing ? null : onSync,
              icon: syncing
                  ? const SizedBox.square(
                      dimension: 18,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Icon(Icons.cloud_download_outlined),
              label: const Text('Синхронизировать Tier 1'),
            ),
          ],
        ),
      ),
    );
  }
}

String _date(DateTime value) {
  String two(int n) => n.toString().padLeft(2, '0');
  return '${two(value.day)}.${two(value.month)} ${two(value.hour)}:${two(value.minute)}';
}
