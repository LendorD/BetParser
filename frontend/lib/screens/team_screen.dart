import 'package:flutter/material.dart';

import '../models/dota_match.dart';
import '../models/team.dart';
import '../services/api_client.dart';
import '../widgets/app_chrome.dart';
import '../widgets/state_views.dart';
import '../widgets/team_badge.dart';
import 'match_screen.dart';

class TeamScreen extends StatefulWidget {
  const TeamScreen({required this.team, super.key});

  final Team team;

  @override
  State<TeamScreen> createState() => _TeamScreenState();
}

class _TeamScreenState extends State<TeamScreen> {
  final _api = ApiClient();
  late Future<List<DotaMatch>> _matches;

  @override
  void initState() {
    super.initState();
    _matches = _api.fetchTeamMatches(widget.team.id);
  }

  @override
  Widget build(BuildContext context) {
    return AppChrome(
      title: widget.team.name,
      child: FutureBuilder<List<DotaMatch>>(
        future: _matches,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const LoadingView();
          }
          if (snapshot.hasError) {
            return ErrorView(
              message: '${snapshot.error}',
              onRetry: () => setState(
                () => _matches = _api.fetchTeamMatches(widget.team.id),
              ),
            );
          }

          final matches = snapshot.data ?? const [];
          return Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 980),
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  Card(
                    child: Padding(
                      padding: const EdgeInsets.all(18),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          TeamBadge(
                            name: widget.team.name,
                            logoUrl: widget.team.logoUrl,
                          ),
                          const SizedBox(height: 18),
                          Wrap(
                            spacing: 12,
                            runSpacing: 12,
                            children: [
                              _Stat(
                                label: 'Победы',
                                value: '${widget.team.wins}',
                              ),
                              _Stat(
                                label: 'Поражения',
                                value: '${widget.team.losses}',
                              ),
                              _Stat(
                                label: 'Winrate',
                                value:
                                    '${(widget.team.winrate * 100).round()}%',
                              ),
                              _Stat(
                                label: 'Rating',
                                value: widget.team.rating.toStringAsFixed(0),
                              ),
                            ],
                          ),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(height: 16),
                  Text(
                    'История матчей',
                    style: Theme.of(context).textTheme.titleLarge,
                  ),
                  const SizedBox(height: 8),
                  if (matches.isEmpty)
                    const Card(
                      child: Padding(
                        padding: EdgeInsets.all(16),
                        child: Text('Матчи команды пока не загружены'),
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

class _Stat extends StatelessWidget {
  const _Stat({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 130,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(value, style: Theme.of(context).textTheme.headlineSmall),
          Text(label, maxLines: 1, overflow: TextOverflow.ellipsis),
        ],
      ),
    );
  }
}
