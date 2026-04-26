import 'package:flutter/material.dart';

import 'screens/compare_screen.dart';
import 'screens/hero_list_screen.dart';
import 'screens/home_screen.dart';
import 'screens/prediction_lab_screen.dart';
import 'screens/upcoming_matches_screen.dart';

void main() {
  runApp(const BetParserApp());
}

class BetParserApp extends StatelessWidget {
  const BetParserApp({super.key});

  @override
  Widget build(BuildContext context) {
    const primary = Color(0xFF24766A);
    const secondary = Color(0xFFE0A526);

    return MaterialApp(
      title: 'BetParser',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(
          seedColor: primary,
          secondary: secondary,
          tertiary: const Color(0xFFC4513E),
          surface: const Color(0xFFFAFAF7),
        ),
        scaffoldBackgroundColor: const Color(0xFFF3F4EF),
        useMaterial3: true,
        cardTheme: const CardThemeData(
          elevation: 0,
          margin: EdgeInsets.zero,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.all(Radius.circular(8)),
          ),
        ),
      ),
      home: const HomeScreen(),
      routes: {
        UpcomingMatchesScreen.routeName: (_) => const UpcomingMatchesScreen(),
        HeroListScreen.routeName: (_) => const HeroListScreen(),
        CompareScreen.routeName: (_) => const CompareScreen(),
        PredictionLabScreen.routeName: (_) => const PredictionLabScreen(),
      },
    );
  }
}
