import 'package:flutter/material.dart';

import '../screens/compare_screen.dart';
import '../screens/hero_list_screen.dart';
import '../screens/home_screen.dart';
import '../screens/prediction_lab_screen.dart';
import '../screens/upcoming_matches_screen.dart';

class AppChrome extends StatelessWidget {
  const AppChrome({
    required this.title,
    required this.child,
    this.actions = const [],
    this.currentRoute,
    super.key,
  });

  final String title;
  final Widget child;
  final List<Widget> actions;
  final String? currentRoute;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text(title),
        bottom: PreferredSize(
          preferredSize: const Size.fromHeight(52),
          child: _TopNavigation(currentRoute: currentRoute),
        ),
        actions: actions,
      ),
      body: SafeArea(child: child),
    );
  }
}

class _TopNavigation extends StatelessWidget {
  const _TopNavigation({required this.currentRoute});

  final String? currentRoute;

  @override
  Widget build(BuildContext context) {
    final items = [
      _NavItem('Матчи', HomeScreen.routeName),
      _NavItem('Будущие матчи', UpcomingMatchesScreen.routeName),
      _NavItem('Предсказания', PredictionLabScreen.routeName),
      _NavItem('Герои', HeroListScreen.routeName),
      _NavItem('Сравнение', CompareScreen.routeName),
    ];

    return Align(
      alignment: Alignment.centerLeft,
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
        child: Row(
          children: items.map((item) {
            final selected = item.route == currentRoute;
            return Padding(
              padding: const EdgeInsets.only(right: 8),
              child: TextButton(
                style: TextButton.styleFrom(
                  backgroundColor: selected
                      ? Theme.of(context).colorScheme.primaryContainer
                      : null,
                  foregroundColor: selected
                      ? Theme.of(context).colorScheme.onPrimaryContainer
                      : Theme.of(context).colorScheme.onSurface,
                  padding: const EdgeInsets.symmetric(
                    horizontal: 14,
                    vertical: 10,
                  ),
                ),
                onPressed: selected ? null : () => _goTo(context, item.route),
                child: Text(item.label),
              ),
            );
          }).toList(),
        ),
      ),
    );
  }

  void _goTo(BuildContext context, String route) {
    if (route == HomeScreen.routeName) {
      Navigator.of(context).popUntil((r) => r.isFirst);
      return;
    }
    Navigator.of(context).pushNamed(route);
  }
}

class _NavItem {
  const _NavItem(this.label, this.route);

  final String label;
  final String route;
}
