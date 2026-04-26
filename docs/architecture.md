# Dota 2 Match Predictor

## Цель MVP

MVP собирает профессиональные матчи, команды и героев Dota 2, сохраняет их в PostgreSQL и строит объяснимый прогноз без ML. Вероятность считается из набора факторов с явными весами: форма команды, патч, личные встречи, турнир, draft, сторона, длительность матчей и формат серии.

## Архитектура

```text
backend/
  cmd/api/                         # запуск HTTP API
  internal/config/                 # env config
  internal/domain/                 # чистые сущности и value objects
  internal/usecase/                # сценарии приложения
  internal/repository/             # интерфейсы хранилищ
  internal/repository/postgres/    # PostgreSQL реализации
  internal/delivery/http/          # REST handlers/router
  internal/service/                # scheduler и общие сервисы
  internal/parser/                 # внешние источники данных
  internal/parser/opendota/        # OpenDota client
  internal/predictor/              # объяснимый predictor без ML
  migrations/                      # PostgreSQL migrations
frontend/
  lib/
    models/
    services/
    screens/
```

Clean Architecture границы:

- `domain` не знает про HTTP, PostgreSQL и внешние API.
- `usecase` оркестрирует сценарии и зависит только от интерфейсов репозиториев и predictor.
- `predictor` получает подготовленный контекст и возвращает probability + factors.
- `repository/postgres` и `parser/opendota` являются заменяемыми адаптерами.
- Будущая ML-модель добавляется как новый predictor, совместимый с тем же usecase-контрактом.

## Основные сущности

- `Team`: id, name, tag, logo, country, rating, wins/losses.
- `Player`: id, account id, nickname, team id, role.
- `Tournament`: id/league id, name, tier, region, start/end dates.
- `Patch`: version, date range, current flag.
- `Hero`: id, localized name, roles, attributes, pro pick/win/ban stats.
- `Match`: teams, tournament, patch, series, start time, score, winner, status.
- `Draft`: ordered picks/bans by team and side.
- `MatchStat`: team-level aggregate for a match.
- `Prediction`: probabilities, confidence, text summary.
- `PredictionFactor`: name, weight, team scores, probability impact, explanation.

## PostgreSQL схема

Ключевые таблицы:

- `teams`
- `players`
- `tournaments`
- `patches`
- `heroes`
- `matches`
- `draft_items`
- `match_stats`
- `predictions`
- `prediction_factors`

Индексы MVP:

- `matches(start_time)`
- `matches(radiant_team_id, start_time)`
- `matches(dire_team_id, start_time)`
- `matches(tournament_id)`
- `matches(patch_id)`
- `draft_items(match_id, team_id)`
- `prediction_factors(prediction_id)`

## REST API

- `GET /api/v1/teams`
- `GET /api/v1/teams/{id}`
- `GET /api/v1/teams/{id}/matches`
- `GET /api/v1/matches`
- `GET /api/v1/matches/{id}`
- `GET /api/v1/heroes`
- `GET /api/v1/heroes/{id}/stats`
- `POST /api/v1/predictions`
- `GET /api/v1/predictions/{match_id}`

`POST /api/v1/predictions` принимает `match_id` или пару `team_a_id/team_b_id`; draft можно передать вручную:

```json
{
  "match_id": 123,
  "team_a_picks": [1, 2, 3],
  "team_b_picks": [4, 5, 6],
  "best_of": 3
}
```

## Первый алгоритм прогноза

База: `50% / 50%`.

Каждый фактор считает нормализованные scores команд от `0` до `1`. Вклад фактора:

```text
impact = (team_a_score - team_b_score) * weight * 0.5
team_a_probability = clamp(0.50 + sum(impact), 0.05, 0.95)
team_b_probability = 1 - team_a_probability
```

Стартовые веса:

- recent form: `0.26`
- current patch: `0.16`
- head-to-head: `0.14`
- tournament form: `0.10`
- draft strength: `0.16`
- side Radiant/Dire: `0.06`
- average duration: `0.06`
- BO/stage context: `0.06`

Если данных по фактору нет, он остается нейтральным и не двигает вероятность.

## MVP этапы

1. Каркас backend, PostgreSQL migrations, REST API.
2. OpenDota sync: teams, heroes, hero stats, pro matches.
3. Объяснимый predictor без ML.
4. Flutter UI: матчи, команды, герои, прогноз, сравнение.
5. Scheduler для регулярного обновления.
6. Расширение источников: STRATZ GraphQL, Liquipedia tournaments.
7. Улучшение факторов: player form, похожие соперники, draft synergy/counters.
8. ML слой как отдельный predictor рядом с explainable baseline.

## Tier 1 Watchlist

Стартовый watchlist хранится в `tracked_teams` и сидируется миграцией `000002_tier1_watchlist`.

Seed основан на текущих публичных рейтингах:

- Liquipedia Rankings, last updated 2026-04-19.
- CyberScore Dota 2 team ranking, updated 2026-04-17.

Топ-20 seed:

1. Tundra Esports
2. Team Falcons
3. Team Spirit
4. PARIVISION
5. Team Liquid
6. Team Yandex
7. Aurora Gaming
8. BetBoom Team
9. Natus Vincere
10. MOUZ
11. Xtreme Gaming
12. HEROIC
13. 1WIN Team
14. GamerLegion
15. Nigma Galaxy
16. Power Rangers
17. OG
18. Vici Gaming
19. Virtus.pro
20. Breeki Cheeki

Targeted sync limits:

- `match_limit_per_team`, default `60`, max `250`.
- `details_limit_per_team`, default `20`, max `80`.

Match details sync fills:

- `draft_items`
- `match_stats`

Prediction Lab uses manually supplied picks and the same explainable predictor. When enough team-specific draft history exists, hero draft strength uses team-specific hero winrate first and falls back to OpenDota global pro hero stats.
