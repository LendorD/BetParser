import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/dota_hero.dart';
import '../models/dota_match.dart';
import '../models/hero_draft_stat.dart';
import '../models/prediction.dart';
import '../models/team.dart';

class ApiClient {
  ApiClient({http.Client? client, String? baseUrl})
    : _client = client ?? http.Client(),
      _baseUrl =
          baseUrl ??
          const String.fromEnvironment(
            'API_BASE_URL',
            defaultValue: 'http://localhost:8080/api/v1',
          );

  final http.Client _client;
  final String _baseUrl;

  Future<List<Team>> fetchTeams({int limit = 100}) async {
    final json = await _getList('/teams?limit=$limit');
    return json.map((item) => Team.fromJson(item)).toList();
  }

  Future<List<Team>> fetchTier1Teams({int limit = 20}) async {
    final json = await _getList('/teams/tier1?limit=$limit');
    return json.map((item) => Team.fromJson(item)).toList();
  }

  Future<Team> fetchTeam(int id) async {
    final json = await _getMap('/teams/$id');
    return Team.fromJson(json);
  }

  Future<List<DotaMatch>> fetchMatches({
    int limit = 50,
    List<int> teamIds = const [],
    String query = '',
    String status = '',
    bool upcoming = false,
  }) async {
    final uri = Uri.parse('$_baseUrl/matches').replace(
      queryParameters: {
        'limit': '$limit',
        if (teamIds.isNotEmpty) 'team_ids': teamIds.join(','),
        if (query.trim().isNotEmpty) 'q': query.trim(),
        if (status.isNotEmpty) 'status': status,
        if (upcoming) 'upcoming': 'true',
      },
    );
    final json = await _getListUri(uri);
    return json.map((item) => DotaMatch.fromJson(item)).toList();
  }

  Future<List<DotaMatch>> fetchUpcomingMatches({
    int limit = 100,
    List<int> teamIds = const [],
    String query = '',
  }) {
    return fetchMatches(
      limit: limit,
      teamIds: teamIds,
      query: query,
      status: 'upcoming',
      upcoming: true,
    );
  }

  Future<List<DotaMatch>> fetchTeamMatches(int teamId, {int limit = 30}) async {
    final json = await _getList('/teams/$teamId/matches?limit=$limit');
    return json.map((item) => DotaMatch.fromJson(item)).toList();
  }

  Future<DotaMatch> fetchMatch(int id) async {
    final json = await _getMap('/matches/$id');
    return DotaMatch.fromJson(json);
  }

  Future<List<DotaHero>> fetchHeroes({int limit = 150}) async {
    final json = await _getList('/heroes?limit=$limit');
    return json.map((item) => DotaHero.fromJson(item)).toList();
  }

  Future<DotaHero> fetchHeroStats(int id) async {
    final json = await _getMap('/heroes/$id/stats');
    return DotaHero.fromJson(json);
  }

  Future<List<HeroDraftStat>> fetchHeroDraftStats({
    List<int> teamIds = const [],
    int limit = 50,
  }) async {
    final uri = Uri.parse('$_baseUrl/heroes/stats').replace(
      queryParameters: {
        'limit': '$limit',
        if (teamIds.isNotEmpty) 'team_ids': teamIds.join(','),
      },
    );
    final json = await _getListUri(uri);
    return json.map((item) => HeroDraftStat.fromJson(item)).toList();
  }

  Future<Prediction> createPrediction({
    int? matchId,
    int? teamAId,
    int? teamBId,
    int bestOf = 3,
    List<int> teamAPicks = const [],
    List<int> teamBPicks = const [],
  }) async {
    final response = await _client.post(
      Uri.parse('$_baseUrl/predictions'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'match_id': ?matchId,
        'team_a_id': ?teamAId,
        'team_b_id': ?teamBId,
        'best_of': bestOf,
        if (teamAPicks.isNotEmpty) 'team_a_picks': teamAPicks,
        if (teamBPicks.isNotEmpty) 'team_b_picks': teamBPicks,
      }),
    );
    return Prediction.fromJson(_decodeMap(response));
  }

  Future<Map<String, dynamic>> syncOpenDota({
    List<int> teamIds = const [],
    bool includeOpponents = true,
    int matchLimitPerTeam = 60,
    int detailsLimitPerTeam = 20,
  }) async {
    final response = await _client.post(
      Uri.parse('$_baseUrl/sync/opendota'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        if (teamIds.isNotEmpty) 'team_ids': teamIds,
        'include_opponents': includeOpponents,
        'match_limit_per_team': matchLimitPerTeam,
        'details_limit_per_team': detailsLimitPerTeam,
      }),
    );
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ApiException(_errorMessage(response));
    }
    return _decodeMap(response);
  }

  Future<Map<String, dynamic>> syncTier1({
    int matchLimitPerTeam = 60,
    int detailsLimitPerTeam = 20,
  }) async {
    final response = await _client.post(
      Uri.parse('$_baseUrl/sync/opendota/tier1'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'include_opponents': true,
        'match_limit_per_team': matchLimitPerTeam,
        'details_limit_per_team': detailsLimitPerTeam,
      }),
    );
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ApiException(_errorMessage(response));
    }
    return _decodeMap(response);
  }

  Future<Map<String, dynamic>> syncUpcoming() async {
    final response = await _client.post(Uri.parse('$_baseUrl/sync/upcoming'));
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ApiException(_errorMessage(response));
    }
    return _decodeMap(response);
  }

  Future<List<Map<String, dynamic>>> _getList(String path) async {
    return _getListUri(Uri.parse('$_baseUrl$path'));
  }

  Future<List<Map<String, dynamic>>> _getListUri(Uri uri) async {
    final response = await _client.get(uri);
    final decoded = _decode(response);
    return (decoded as List).cast<Map<String, dynamic>>();
  }

  Future<Map<String, dynamic>> _getMap(String path) async {
    final response = await _client.get(Uri.parse('$_baseUrl$path'));
    return _decodeMap(response);
  }

  dynamic _decode(http.Response response) {
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ApiException(_errorMessage(response));
    }
    return jsonDecode(utf8.decode(response.bodyBytes));
  }

  Map<String, dynamic> _decodeMap(http.Response response) {
    return (_decode(response) as Map).cast<String, dynamic>();
  }

  String _errorMessage(http.Response response) {
    try {
      final json = jsonDecode(utf8.decode(response.bodyBytes)) as Map;
      return (json['error'] as String?) ?? 'HTTP ${response.statusCode}';
    } catch (_) {
      return 'HTTP ${response.statusCode}';
    }
  }
}

class ApiException implements Exception {
  ApiException(this.message);

  final String message;

  @override
  String toString() => message;
}
