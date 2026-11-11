# Записная книжка отеля

Учебный проект: REST API на Go + PostgreSQL + простой UI (React/TypeScript).
Регистрация/вход (JWT + bcrypt), CRUD записей гостей, поиск.

## Стек

- Backend: Go 1.26 (`net/http`), слои `handler` → `service` → `repository` → `model`, pgx, golang-migrate, bcrypt, JWT
- Frontend: Vite + React + TypeScript (nginx в Docker)
- DB: PostgreSQL 16
- Infra: Docker Compose (db + migrate + api + web)

## Быстрый старт (всё через Docker)

### Требования

- Docker + Docker Compose

Локальные Go/Node нужны только для разработки без контейнеров.

### 1. Переменные окружения

```bash
cp .env.example .env
```

PowerShell:

```powershell
Copy-Item .env.example .env
```

### 2. Поднять стек

```bash
docker compose up -d --build
```

| Сервис   | URL / порт              | Назначение                      |
|----------|-------------------------|---------------------------------|
| postgres | `localhost:5432`        | PostgreSQL                      |
| migrate  | one-shot                | SQL из `migrations/`            |
| api      | http://localhost:8080   | REST API                        |
| web      | http://localhost:3000   | UI                              |

**Индекс:** `(user_id, created_at DESC)` — выборки по владельцу + список от новых к старым.

### 3. Проверка

- UI: http://localhost:3000 — регистрация / вход, CRUD гостей, поиск
- `GET /health` — без токена
- `GET /me`, `/guests` без токена → `401`
- пароль в БД — bcrypt-хеш (`password_hash`)

Guests API (нужен `Authorization: Bearer <token>`):

- `GET /guests?q=` — список / поиск (ФИО, телефон, номер)
- `POST /guests`, `GET|PUT|DELETE /guests/{id}`

```bash
curl -s -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"a@b.c\",\"password\":\"secret1\"}"

curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"a@b.c\",\"password\":\"secret1\"}"

curl -s http://localhost:8080/me
# 401

curl -s http://localhost:8080/me -H "Authorization: Bearer <token>"
```

Проверка хеша:

```powershell
docker compose exec postgres psql -U hotel -d hotel_notebook -c "SELECT id, email, password_hash FROM users;"
```

Остановка:

```bash
docker compose down
```

## Локальная разработка (без контейнеров api/web)

```bash
docker compose up -d postgres migrate
go run ./cmd/api
cd web && npm install && npm run dev
```

### Тесты

Через Docker (Go на хосте не нужен):

```bash
docker compose run --rm test
```

Локально, если Go установлен:

```bash
go test ./...
```

Покрыто без БД: bcrypt hash/check, JWT issue/parse, middleware `401` без/с битым токеном.  
Сервис `test` в profile `test` — не поднимается вместе с `docker compose up`.

## Что сделано / что не успели

- Сделано: Compose (db/migrate/api/web), миграции + индекс `(user_id, created_at DESC)`, auth (bcrypt+JWT), CRUD guests + поиск `?q=`, UI, unit-тесты, слоистая архитектура бэкенда.
- Не успели / упрощения: нет e2e/интеграционных тестов с Postgres, нет пагинации, поиск через `ILIKE %q%` без trigram.
- Иначе сделал бы: `pg_trgm` под поиск, reverse-proxy `/api` через nginx, refresh-токены / logout, отдельный `cmd/migrate` без Docker-only сценария.
