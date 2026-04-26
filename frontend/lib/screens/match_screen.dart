import 'package:flutter/material.dart';

import '../models/dota_match.dart';
import '../models/team.dart';
import '../services/api_client.dart';
import '../widgets/app_chrome.dart';
import '../widgets/state_views.dart';
import '../widgets/team_badge.dart';
import 'prediction_screen.dart';
import 'team_screen.dart';
import 'tournament_screen.dart';

class MatchScreen extends StatefulWidget {
  const MatchScreen({required this.match, super.key});

  final DotaMatch match;

  @override
  State<MatchScreen> createState() => _MatchScreenState();
}

class _MatchScreenState extends State<MatchScreen> {
  final _api = ApiClient();
  late Future<({Team radiant, Team dire})> _teams;

  @override
  void initState() {
    super.initState();
    _teams = _loadTeams();
  }

  Future<({Team radiant, Team dire})> _loadTeams() async {
    final radiant = await _api.fetchTeam(widget.match.radiantTeamId);
    final dire = await _api.fetchTeam(widget.match.direTeamId);
    return (radiant: radiant, dire: dire);
  }

  @override
  Widget build(BuildContext context) {
    return AppChrome(
      title: 'Матч ${widget.match.id}',
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).push(
            MaterialPageRoute(
              builder: (_) => PredictionScreen(match: widget.match),
            ),
          ),
          child: const Text('Прогноз'),
        ),
      ],
      child: FutureBuilder<({Team radiant, Team dire})>(
        future: _teams,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const LoadingView();
          }
          if (snapshot.hasError) {
            return ErrorView(
              message: '${snapshot.error}',
              onRetry: () => setState(() => _teams = _loadTeams()),
            );
          }

          final teams = snapshot.data!;
          return Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 1040),
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  _Scoreboard(
                    match: widget.match,
                    radiant: teams.radiant,
                    dire: teams.dire,
                  ),
                  const SizedBox(height: 12),
                  Wrap(
                    spacing: 12,
                    runSpacing: 12,
                    children: [
                      _InfoTile(
                        icon: Icons.calendar_month,
                        label: 'Дата',
                        value: _date(widget.match.startTime),
                      ),
                      _InfoTile(
                        icon: Icons.view_week,
                        label: 'Формат',
                        value: 'BO${widget.match.bestOf}',
                      ),
                      _InfoTile(
                        icon: Icons.timer_outlined,
                        label: 'Длительность',
                        value: _duration(widget.match.durationSeconds),
                      ),
                      _InfoTile(
                        icon: Icons.emoji_events_outlined,
                        label: 'Турнир',
                        value: widget.match.tournamentId?.toString() ?? '—',
                      ),
                    ],
                  ),
                  const SizedBox(height: 12),
                  Row(
                    children: [
                      Expanded(
                        child: OutlinedButton.icon(
                          icon: const Icon(Icons.groups_2_outlined),
                          label: Text(
                            teams.radiant.name,
                            overflow: TextOverflow.ellipsis,
                          ),
                          onPressed: () => Navigator.of(context).push(
                            MaterialPageRoute(
                              builder: (_) => TeamScreen(team: teams.radiant),
                            ),
                          ),
                        ),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: OutlinedButton.icon(
                          icon: const Icon(Icons.groups_2_outlined),
                          label: Text(
                            teams.dire.name,
                            overflow: TextOverflow.ellipsis,
                          ),
                          onPressed: () => Navigator.of(context).push(
                            MaterialPageRoute(
                              builder: (_) => TeamScreen(team: teams.dire),
                            ),
                          ),
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 12),
                  FilledButton.icon(
                    icon: const Icon(Icons.insights),
                    label: const Text('Открыть прогноз'),
                    onPressed: () => Navigator.of(context).push(
                      MaterialPageRoute(
                        builder: (_) => PredictionScreen(match: widget.match),
                      ),
                    ),
                  ),
                  if (widget.match.tournamentId != null) ...[
                    const SizedBox(height: 12),
                    OutlinedButton.icon(
                      icon: const Icon(Icons.emoji_events_outlined),
                      label: const Text('Страница турнира'),
                      onPressed: () => Navigator.of(context).push(
                        MaterialPageRoute(
                          builder: (_) => TournamentScreen(
                            tournamentId: widget.match.tournamentId!,
                          ),
                        ),
                      ),
                    ),
                  ],
                ],
              ),
            ),
          );
        },
      ),
    );
  }
}

class _Scoreboard extends StatelessWidget {
  const _Scoreboard({
    required this.match,
    required this.radiant,
    required this.dire,
  });

  final DotaMatch match;
  final Team radiant;
  final Team dire;

  @override
  Widget build(BuildContext context) {
    final isWide = MediaQuery.sizeOf(context).width > 720;
    final center = Column(
      children: [
        Text(
          match.resultLabel,
          style: Theme.of(context).textTheme.displaySmall,
        ),
        Text('Radiant · Dire', style: Theme.of(context).textTheme.bodySmall),
      ],
    );

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: isWide
            ? Row(
                children: [
                  Expanded(
                    child: TeamBadge(
                      name: radiant.name,
                      logoUrl: radiant.logoUrl,
                    ),
                  ),
                  SizedBox(width: 180, child: center),
                  Expanded(
                    child: TeamBadge(
                      name: dire.name,
                      logoUrl: dire.logoUrl,
                      alignEnd: true,
                    ),
                  ),
                ],
              )
            : Column(
                children: [
                  TeamBadge(name: radiant.name, logoUrl: radiant.logoUrl),
                  const SizedBox(height: 16),
                  center,
                  const SizedBox(height: 16),
                  TeamBadge(
                    name: dire.name,
                    logoUrl: dire.logoUrl,
                    alignEnd: true,
                  ),
                ],
              ),
      ),
    );
  }
}

class _InfoTile extends StatelessWidget {
  const _InfoTile({
    required this.icon,
    required this.label,
    required this.value,
  });

  final IconData icon;
  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 240,
      child: Card(
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Row(
            children: [
              Icon(icon, color: Theme.of(context).colorScheme.primary),
              const SizedBox(width: 10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(label, style: Theme.of(context).textTheme.bodySmall),
                    Text(value, maxLines: 1, overflow: TextOverflow.ellipsis),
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

String _date(DateTime value) {
  String two(int n) => n.toString().padLeft(2, '0');
  return '${two(value.day)}.${two(value.month)}.${value.year} ${two(value.hour)}:${two(value.minute)}';
}

String _duration(int seconds) {
  if (seconds <= 0) return '—';
  final minutes = seconds ~/ 60;
  final rest = seconds % 60;
  return '$minutes:${rest.toString().padLeft(2, '0')}';
}
