$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$rootDir = Resolve-Path (Join-Path $scriptDir "..")
$migrationsDir = Join-Path $rootDir "backend\migrations"

if (-not (Test-Path $migrationsDir)) {
    throw "Migrations directory not found: $migrationsDir"
}

docker compose --project-directory $rootDir exec -T postgres psql -U postgres -d betparser -v ON_ERROR_STOP=1 -c "CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now());" | Out-Null

$hasTeams = docker compose --project-directory $rootDir exec -T postgres psql -U postgres -d betparser -Atqc "select count(*) from information_schema.tables where table_schema='public' and table_name='teams';"
if ($hasTeams.Trim() -eq "1") {
    docker compose --project-directory $rootDir exec -T postgres psql -U postgres -d betparser -v ON_ERROR_STOP=1 -c "INSERT INTO schema_migrations (version) VALUES ('000001_init') ON CONFLICT DO NOTHING;" | Out-Null
}

$files = Get-ChildItem $migrationsDir -Filter "*.up.sql" | Sort-Object Name
foreach ($file in $files) {
    $version = $file.Name -replace "\.up\.sql$", ""
    $isApplied = docker compose --project-directory $rootDir exec -T postgres psql -U postgres -d betparser -Atqc "select count(*) from schema_migrations where version = '$version';"

    if ($isApplied.Trim() -eq "1") {
        Write-Host "Skipping $version"
        continue
    }

    Write-Host "Applying $version"
    Get-Content $file.FullName | docker compose --project-directory $rootDir exec -T postgres psql -U postgres -d betparser -v ON_ERROR_STOP=1
    docker compose --project-directory $rootDir exec -T postgres psql -U postgres -d betparser -v ON_ERROR_STOP=1 -c "INSERT INTO schema_migrations (version) VALUES ('$version');" | Out-Null
}
