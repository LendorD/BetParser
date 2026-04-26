# BetParser

MVP приложения для анализа и объяснимого прогноза матчей Dota 2.

## Структура

```text
backend/   Go REST API, Clean Architecture, PostgreSQL, OpenDota sync
frontend/  Flutter web UI
docs/      архитектура, схема БД, API, MVP план
```

Подробное проектирование: [docs/architecture.md](docs/architecture.md).

## Быстрый старт

Все команды ниже выполняются из корня проекта `BetParser`.

1. Поднять PostgreSQL:

```powershell
docker compose up -d postgres
```

2. Применить миграцию через PostgreSQL client внутри Docker:

```powershell
.\scripts\migrate-up.ps1
```

То же самое одной командой без скрипта:

```powershell
Get-Content backend/migrations/000001_init.up.sql | docker compose exec -T postgres psql -U postgres -d betparser
```

Если ты находишься в папке `backend`, используй:

```powershell
Get-Content .\migrations\000001_init.up.sql | docker compose --project-directory .. exec -T postgres psql -U postgres -d betparser
```

Локальный `psql` не нужен. Команда ниже работает только если PostgreSQL client установлен в Windows PATH:

```powershell
psql "postgres://postgres:postgres@127.0.0.1:5433/betparser?sslmode=disable" -f backend/migrations/000001_init.up.sql
```

3. Запустить backend:

```powershell
cd backend
go run ./cmd/api
```

4. Загрузить данные:

```powershell
Invoke-RestMethod -Method Post http://localhost:8080/api/v1/sync/opendota
```

Загрузить Tier 1 watchlist: последние матчи, draft и базовую статистику героев:

```powershell
Invoke-RestMethod `
  -Method Post `
  -Uri http://localhost:8080/api/v1/sync/opendota/tier1 `
  -ContentType "application/json" `
  -Body '{"match_limit_per_team":60,"details_limit_per_team":20}'
```

Загрузить историю только выбранных команд:

```powershell
Invoke-RestMethod `
  -Method Post `
  -Uri http://localhost:8080/api/v1/sync/opendota `
  -ContentType "application/json" `
  -Body '{"team_ids":[2163,36],"include_opponents":true,"match_limit_per_team":60,"details_limit_per_team":20}'
```

Показать матчи только по выбранным командам:

```powershell
Invoke-RestMethod "http://localhost:8080/api/v1/matches?team_ids=2163,36"
```

Поиск матчей по имени команды:

```powershell
Invoke-RestMethod "http://localhost:8080/api/v1/matches?q=Liquid"
```

Будущие матчи:

```powershell
Invoke-RestMethod -Method Post http://localhost:8080/api/v1/sync/upcoming
Invoke-RestMethod "http://localhost:8080/api/v1/matches?status=upcoming&upcoming=true"
```

Tier 1 команды:

```powershell
Invoke-RestMethod "http://localhost:8080/api/v1/teams/tier1"
```

Статистика героев по draft выбранных команд:

```powershell
Invoke-RestMethod "http://localhost:8080/api/v1/heroes/stats?team_ids=2163,36&limit=20"
```

5. Запустить Flutter:

```powershell
cd frontend
flutter run -d web-server --web-hostname 127.0.0.1 --web-port 5173
```

UI: http://127.0.0.1:5173

В UI:

- главная страница по умолчанию показывает Tier 1 watchlist;
- поиск на главной работает по имени команды, без ввода team id;
- вкладка `Будущие матчи` загружает расписание Tier 1 команд через `sync/upcoming`;
- `Синхронизировать Tier 1` загружает матчи, драфты и hero stats по топ-командам;
- `Prediction Lab` позволяет вручную выбрать две команды и пики героев для тестового прогноза.

Если порт `5173` уже занят, можно либо открыть уже запущенный UI по ссылке выше, либо остановить старый Flutter/Dart процесс:

```powershell
Get-NetTCPConnection -LocalAddress 127.0.0.1 -LocalPort 5173 | Select-Object OwningProcess
Stop-Process -Id <OwningProcess> -Force
```

Альтернатива - запустить UI на другом порту:

```powershell
flutter run -d web-server --web-hostname 127.0.0.1 --web-port 5174
```

## Env backend

- `HTTP_ADDR` default `:8080`
- `DATABASE_URL` default `postgres://postgres:postgres@127.0.0.1:5433/betparser?sslmode=disable`
- `OPENDOTA_BASE_URL` default `https://api.opendota.com/api`
- `OPENDOTA_API_KEY` optional
- `ENABLE_SCHEDULER` default `false`
- `SYNC_INTERVAL` default `30m`
