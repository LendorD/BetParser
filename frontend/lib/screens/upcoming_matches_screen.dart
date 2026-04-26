import 'package:flutter/material.dart';

import '../models/dota_match.dart';
import '../models/team.dart';
import '../services/api_client.dart';
import '../widgets/app_chrome.dart';
import '../widgets/state_views.dart';
import '../widgets/team_badge.dart';
import 'match_screen.dart';

class UpcomingMatchesScreen extends StatefulWidget {
  const UpcomingMatchesScreen({super.key});

  static const routeName = '/upcoming';

  @override
  State<UpcomingMatchesScreen> createState() => _UpcomingMatchesScreenState();
}

class _UpcomingMatchesScreenState extends State<UpcomingMatchesScreen> {
  final _api = ApiClient();
  final _searchController = TextEditingController();
  late Future<({List<Team> teams, List<DotaMatch> matches})> _future;
  bool _syncing = false;
  String? _syncMessage;

  @override
  void initState() {
    super.initState();
    _future = _load();
  }

  @override
  void dispose() {
    _searchController.dispose();
    super.dispose();
  }

  Future<({List<Team> teams, List<DotaMatch> matches})> _load() async {
    final teams = await _api.fetchTier1Teams();
    final matches = await _api.fetchUpcomingMatches(
      teamIds: teams.map((team) => team.id).toList(),
      query: _searchController.text,
      limit: 100,
    );
    return (teams: teams, matches: matches);
  }

  void _reload() {
    setState(() => _future = _load());
  }

  void _clearSearch() {
    setState(() {
      _searchController.clear();
      _future = _load();
    });
  }

  Future<void> _syncUpcoming() async {
    setState(() {
      _syncing = true;
      _syncMessage = null;
    });

    try {
      final result = await _api.syncUpcoming();
      final matches = result['matches'] as int? ?? 0;
      final teams = result['teams'] as int? ?? 0;
      setState(() {
        _syncMessage = 'Расписание обновлено: $matches матчей, $teams команд';
        _future = _load();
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
      title: 'Будущие матчи',
      currentRoute: UpcomingMatchesScreen.routeName,
      actions: [
        TextButton(
          onPressed: _syncing ? null : _syncUpcoming,
          child: _syncing
              ? const SizedBox.square(
                  dimension: 18,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              : const Text('Синхронизировать расписание'),
        ),
        TextButton(onPressed: _reload, child: const Text('Обновить')),
      ],
      child: FutureBuilder<({List<Team> teams, List<DotaMatch> matches})>(
        future: _future,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const LoadingView();
          }
          if (snapshot.hasError) {
            return ErrorView(message: '${snapshot.error}', onRetry: _reload);
          }

          final matches = snapshot.data?.matches ?? const [];
          return Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 1180),
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  _SearchBar(
                    controller: _searchController,
                    onSearch: _reload,
                    onClear: _clearSearch,
                  ),
                  if (_syncMessage != null) ...[
                    const SizedBox(height: 12),
                    _SyncMessage(message: _syncMessage!),
                  ],
                  const SizedBox(height: 12),
                  _UpcomingHeader(count: matches.length),
                  const SizedBox(height: 12),
                  if (matches.isEmpty)
                    _EmptyUpcoming(onSync: _syncUpcoming, syncing: _syncing)
                  else
                    ...matches.map(
                      (match) => Padding(
                        padding: const EdgeInsets.only(bottom: 12),
                        child: _UpcomingTile(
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

class _SearchBar extends StatelessWidget {
  const _SearchBar({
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
                hintText: 'Tundra, Liquid, NAVI...',
                prefixIcon: Icon(Icons.search),
              ),
            );
            final actions = Wrap(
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
                children: [input, const SizedBox(height: 12), actions],
              );
            }
            return Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(child: input),
                const SizedBox(width: 12),
                actions,
              ],
            );
          },
        ),
      ),
    );
  }
}

class _UpcomingHeader extends StatelessWidget {
  const _UpcomingHeader({required this.count});

  final int count;

  @override
  Widget build(BuildContext context) {
    return Wrap(
      spacing: 12,
      runSpacing: 12,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        SizedBox(
          width: 190,
          child: Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Row(
                children: [
                  Icon(
                    Icons.schedule,
                    color: Theme.of(context).colorScheme.primary,
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          '$count',
                          style: Theme.of(context).textTheme.titleLarge,
                        ),
                        const Text('Найдено матчей'),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
        SizedBox(
          width: 420,
          child: Text(
            'Расписание матчей Tier 1 команд',
            style: Theme.of(context).textTheme.titleMedium,
          ),
        ),
      ],
    );
  }
}

class _UpcomingTile extends StatelessWidget {
  const _UpcomingTile({required this.match, required this.onTap});

  final DotaMatch match;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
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
                    SizedBox(
                      width: 220,
                      child: Column(
                        children: [
                          Text(
                            'BO${match.bestOf}',
                            style: Theme.of(context).textTheme.titleMedium,
                          ),
                          Text(_date(match.startTime)),
                        ],
                      ),
                    ),
                    Expanded(
                      child: TeamBadge(name: match.direLabel, alignEnd: true),
                    ),
                  ],
                )
              : Column(
                  children: [
                    TeamBadge(name: match.radiantLabel),
                    const SizedBox(height: 10),
                    Text('BO${match.bestOf} - ${_date(match.startTime)}'),
                    const SizedBox(height: 10),
                    TeamBadge(name: match.direLabel, alignEnd: true),
                  ],
                ),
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

class _EmptyUpcoming extends StatelessWidget {
  const _EmptyUpcoming({required this.onSync, required this.syncing});

  final VoidCallback onSync;
  final bool syncing;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(28),
        child: Column(
          children: [
            Icon(
              Icons.event_busy,
              size: 46,
              color: Theme.of(context).colorScheme.primary,
            ),
            const SizedBox(height: 12),
            Text(
              'Будущие матчи пока не загружены',
              style: Theme.of(context).textTheme.titleLarge,
            ),
            const SizedBox(height: 8),
            const Text(
              'Обнови расписание, чтобы подтянуть ближайшие матчи из Liquipedia.',
              textAlign: TextAlign.center,
            ),
            const SizedBox(height: 18),
            FilledButton.icon(
              onPressed: syncing ? null : onSync,
              icon: syncing
                  ? const SizedBox.square(
                      dimension: 18,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Icon(Icons.event_available_outlined),
              label: const Text('Синхронизировать расписание'),
            ),
          ],
        ),
      ),
    );
  }
}

String _date(DateTime value) {
  String two(int n) => n.toString().padLeft(2, '0');
  return '${two(value.day)}.${two(value.month)}.${value.year} ${two(value.hour)}:${two(value.minute)}';
}
