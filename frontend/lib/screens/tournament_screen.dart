import 'package:flutter/material.dart';

import '../models/dota_match.dart';
import '../services/api_client.dart';
import '../widgets/app_chrome.dart';
import '../widgets/state_views.dart';
import 'match_screen.dart';

class TournamentScreen extends StatefulWidget {
  const TournamentScreen({required this.tournamentId, super.key});

  final int tournamentId;

  @override
  State<TournamentScreen> createState() => _TournamentScreenState();
}

class _TournamentScreenState extends State<TournamentScreen> {
  final _api = ApiClient();
  late Future<List<DotaMatch>> _future;

  @override
  void initState() {
    super.initState();
    _future = _api.fetchMatches(limit: 200);
  }

  @override
  Widget build(BuildContext context) {
    return AppChrome(
      title: 'Турнир ${widget.tournamentId}',
      child: FutureBuilder<List<DotaMatch>>(
        future: _future,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const LoadingView();
          }
          if (snapshot.hasError) {
            return ErrorView(
              message: '${snapshot.error}',
              onRetry: () =>
                  setState(() => _future = _api.fetchMatches(limit: 200)),
            );
          }

          final matches = (snapshot.data ?? const [])
              .where((match) => match.tournamentId == widget.tournamentId)
              .toList();

          return Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 940),
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  Card(
                    child: Padding(
                      padding: const EdgeInsets.all(18),
                      child: Row(
                        children: [
                          Icon(
                            Icons.emoji_events_outlined,
                            color: Theme.of(context).colorScheme.secondary,
                          ),
                          const SizedBox(width: 12),
                          Expanded(
                            child: Text(
                              'League ID ${widget.tournamentId}',
                              style: Theme.of(context).textTheme.headlineSmall,
                            ),
                          ),
                          Text('${matches.length} матчей'),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(height: 12),
                  if (matches.isEmpty)
                    const Card(
                      child: Padding(
                        padding: EdgeInsets.all(16),
                        child: Text(
                          'Матчи турнира пока не найдены в текущей выборке',
                        ),
                      ),
                    )
                  else
                    ...matches.map(
                      (match) => Padding(
                        padding: const EdgeInsets.only(bottom: 8),
                        child: ListTile(
                          tileColor: Theme.of(context).colorScheme.surface,
                          shape: RoundedRectangleBorder(
                            borderRadius: BorderRadius.circular(8),
                          ),
                          leading: const Icon(Icons.sports_esports),
                          title: Text(
                            '${match.radiantLabel} vs ${match.direLabel}',
                          ),
                          subtitle: Text(
                            'BO${match.bestOf} · ${match.resultLabel}',
                          ),
                          trailing: const Icon(Icons.chevron_right),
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
