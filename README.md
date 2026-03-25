[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/xR-tWBKa)

# Room Booking Service

Сервис бронирования переговорок на Go + PostgreSQL.  
Поддерживает роли `admin` и `user`, создание переговорок и расписаний, просмотр доступных слотов, создание и отмену бронирований, `dummyLogin`, `register` / `login`, Swagger и нагрузочное тестирование через `vegeta`.

## Стек

- Go 1.25
- Gin
- PostgreSQL 17
- Docker Compose
- golang-migrate
- Swagger (`swaggo`)
- Vegeta

## Структура проекта

- `cmd/server` — точка входа
- `internal/adapters/input/http` — HTTP handlers
- `internal/adapters/output/database` — репозитории
- `internal/adapters/output/conference` — mock conference service
- `internal/core` — доменная логика и сервисы
- `internal/infrastructure` — сборка приложения и роутинг
- `migrations` — SQL-миграции
- `test/seed.sql` — сид тестовых данных
- `test/e2e` — e2e-тесты
- `test/load` — Go-нагрузочный runner на `vegeta`

## Возможности

- `admin`:
  - создание переговорок
  - создание расписания для переговорки
  - просмотр всех бронирований с пагинацией
- `user`:
  - просмотр списка переговорок
  - просмотр доступных слотов по переговорке и дате
  - создание брони
  - отмена своей брони
  - просмотр своих будущих броней
- сервисные возможности:
  - `GET /_info`
  - `POST /dummyLogin`
  - `POST /register`
  - `POST /login`
  - Swagger UI

## Эндпоинты

### Health

- `GET /` — простой healthcheck
- `GET /_info` — обязательный healthcheck-эндпоинт из задания

### Auth

- `POST /dummyLogin` — получить тестовый JWT для роли `admin` или `user`
- `POST /register` — зарегистрировать пользователя
- `POST /login` — войти по email и password и получить JWT

### Rooms

- `GET /rooms/list` — получить список переговорок
- `POST /rooms/create` — создать переговорку, доступно только `admin`

### Schedules

- `POST /rooms/{roomId}/schedule/create` — создать расписание переговорки, доступно только `admin`

### Slots

- `GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD` — получить доступные для бронирования слоты по переговорке и дате

### Bookings

- `POST /bookings/create` — создать бронь на слот, доступно только `user`
- `GET /bookings/list?page=&pageSize=` — получить список всех бронирований с пагинацией, доступно только `admin`
- `GET /bookings/my` — получить будущие бронирования текущего пользователя
- `POST /bookings/{bookingId}/cancel` — отменить свою бронь, операция идемпотентна

## Запуск сервиса

### Клонирование репозитория

```bash
git clone <repo-url>
cd test-backend-1-Kevlon-pixel
```

При необходимости можно создать локальный файл окружения на основе шаблона:

```bash
cp .env.example .env
```

### Через Docker Compose

```bash
docker compose up --build
```

После запуска:

- API: `http://localhost:8080`
- healthcheck: `http://localhost:8080/_info`
- Swagger UI: `http://localhost:8080/swagger/index.html`

### Через Makefile

Если `make` установлен:

```bash
make up
make seed
```

Кратко по основным целям:

- `make up` — собрать и поднять сервис и зависимости
- `make down` — остановить и удалить контейнеры
- `make restart` — перезапустить стек
- `make logs` — смотреть логи контейнеров
- `make ps` — показать статус сервисов
- `make migrate` — применить миграции
- `make seed` — очистить и заполнить БД тестовыми данными
- `make test` — запустить unit / integration тесты
- `make test-e2e` — запустить e2e-тесты против поднятого сервиса
- `make load-test` — запустить baseline + stress нагрузочный тест на `vegeta`
- `make lint` — запустить `golangci-lint`
- `make swagger` — пересобрать Swagger

### Если `make` не установлен

```powershell
docker compose up --build -d
docker compose --profile manual run --rm seed
go test ./...
$env:BASE_URL="http://localhost:8080"
go test -tags=e2e ./test/e2e/...
go run ./test/load
```

## Конфигурация

Основные переменные окружения:

- `APP_PORT` — порт HTTP-сервиса, по умолчанию `8080`
- `GIN_MODE` — режим Gin, по умолчанию `debug` локально / `release` в compose
- `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`, `DB_SSLMODE`
- `JWT_SECRET` — секрет для JWT
- `SLOT_HORIZON_DAYS` — горизонт генерации слотов, по умолчанию `14`
- `SLOT_MAINTENANCE_INTERVAL` — интервал фоновой догенерации слотов на краю горизонта, по умолчанию `24h`
- `CONFERENCE_MOCK_MODE` — режим мока внешнего conference service:
  - `success`
  - `create_fail`
  - `delete_fail`

Шаблон файла окружения: [`.env.example`](.env.example)

## Тестовые данные

Команда `make seed` или

```bash
docker compose --profile manual run --rm seed
```

очищает и заново заполняет все основные таблицы:

- `users`
- `rooms`
- `schedules`
- `slots`
- `bookings`

Файл с данными: [test/seed.sql](test/seed.sql)

Сид создаёт:

- 2 пользователей: `admin@example.com`, `user@example.com`
- 3 переговорки
- 2 расписания
- набор будущих и прошедших слотов
- активные и отменённые бронирования

Это позволяет быстро проверить:

- список переговорок
- наличие комнаты без расписания
- доступные слоты
- активные и отменённые брони
- `bookings/my`

## Авторизация

Для обязательной части задания основной способ получить токен:

```http
POST /dummyLogin
```

Поддерживаемые роли:

- `admin`
- `user`

`dummyLogin` выдаёт JWT с фиксированным `user_id` для каждой роли. Это используется и в e2e-тестах, и в нагрузочном сценарии.

Дополнительно реализованы:

- `POST /register`
- `POST /login`

## Ключевые решения

### Генерация слотов

Слоты хранятся в базе с UUID, потому что бронирование идёт по `slotId`.

Выбран гибридный подход:

- при создании расписания слоты сразу генерируются на горизонт `SLOT_HORIZON_DAYS`
- endpoint `/rooms/{roomId}/slots/list?date=...` работает как read-only и возвращает уже подготовленные данные
- отдельная maintenance-задача с интервалом `SLOT_MAINTENANCE_INTERVAL` догенерирует слоты на новом краю горизонта
- повторная генерация безопасна, потому что в БД есть уникальность по `(room_id, start_at)`

Почему так:

- у слотов есть стабильные идентификаторы
- горячий эндпоинт остаётся чистым read-path и не смешивает чтение с записью
- генерация слотов не попадает в latency критичного `slots/list`
- поддержание горизонта отделено в background-процесс, который проще контролировать и масштабировать отдельно
- при этом данные внутри горизонта всегда остаются подготовленными заранее

### Временные зоны

Все даты и время внутри сервиса и БД обрабатываются в `UTC`, как требует задание.

### Конференц-ссылка

Опциональная конференц-ссылка создаётся через mock внешнего сервиса.  
Поддержаны сценарии успешного ответа, ошибки при создании и ошибки при компенсационном удалении.

Почему так:

- в ТЗ интеграция внешнего conference provider не зафиксирована, поэтому выделен отдельный порт и mock-адаптер
- бизнес-логика бронирования тестируется независимо от конкретного провайдера
- сценарии отказа можно воспроизводить детерминированно в unit и e2e тестах

## Тестирование

### Unit / integration

```bash
go test ./...
```

или

```bash
make test
```

### E2E

E2E-тесты лежат в [test/e2e/e2e_test.go](test/e2e/e2e_test.go) и покрывают два обязательных сценария из задания:

1. создание переговорки → создание расписания → создание брони пользователем
2. отмена брони пользователем

Запуск после старта сервиса:

```bash
go test -tags=e2e ./test/e2e/...
```

или

```bash
make test-e2e
```

При необходимости:

```bash
BASE_URL=http://localhost:8080 go test -tags=e2e ./test/e2e/...
```

Для PowerShell:

```powershell
$env:BASE_URL="http://localhost:8080"
go test -tags=e2e ./test/e2e/...
```

## Нагрузочное тестирование

Нагрузочный сценарий: [test/load/main.go](test/load/main.go)

Сценарий сфокусирован на самом нагруженном эндпоинте из задания:

```http
GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD
```

Сценарий на `vegeta` делает следующее:

- получает `admin` и `user` JWT через `/dummyLogin`
- создаёт `50` переговорок и расписание для каждой из них
- генерирует реалистичные GET-запросы к `GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD`
- случайно выбирает `roomId` из набора из 50 созданных комнат и дату из ближайших `7` дней
- собирает метрики: `success rate`, `mean latency`, `p95`, `p99`, `max latency`, `throughput`, `status codes`
- для baseline автоматически проверяет:
- `success rate >= 99.9%`
- `p95 latency <= 200ms`
- запускает stress profile со ступенями `50`, `100`, `150`, `200`, `300 RPS`

Профиль baseline:

- `100 RPS`
- длительность `1m`
- `50` переговорок
- даты в диапазоне ближайших `7` дней

Пороговые условия для baseline:

- `success rate >= 99.9%`
- `p95 <= 200ms`

Запуск после старта сервиса:

```bash
make load-test
```

Или напрямую:

```bash
BASE_URL=http://localhost:8080 go run ./test/load -steady-duration 1m -stress-duration 1m
```

Пример локальных результатов:

### Baseline

- `100 RPS`, `1m`
- `success rate`: `100.000%`
- `mean latency`: `1.448833ms`
- `p95 latency`: `2.0866ms`
- `p99 latency`: `3.1653ms`
- `max latency`: `9.5287ms`
- `throughput`: `100.00 req/s`
- `requests`: `6000`
- `status codes`: `200=6000`

### Stress Profile

- `50 RPS`
- `success rate`: `100.000%`
- `mean latency`: `1.652524ms`
- `p95 latency`: `2.0405ms`
- `p99 latency`: `3.0819ms`
- `max latency`: `8.8398ms`
- `throughput`: `50.00 req/s`
- `requests`: `3000`
- `status codes`: `200=3000`

- `100 RPS`
- `success rate`: `100.000%`
- `mean latency`: `1.336493ms`
- `p95 latency`: `1.9035ms`
- `p99 latency`: `2.6498ms`
- `max latency`: `8.9834ms`
- `throughput`: `100.00 req/s`
- `requests`: `6000`
- `status codes`: `200=6000`

- `150 RPS`
- `success rate`: `100.000%`
- `mean latency`: `1.182755ms`
- `p95 latency`: `1.7111ms`
- `p99 latency`: `2.7464ms`
- `max latency`: `25.8419ms`
- `throughput`: `150.00 req/s`
- `requests`: `9000`
- `status codes`: `200=9000`

- `200 RPS`
- `success rate`: `100.000%`
- `mean latency`: `1.137181ms`
- `p95 latency`: `1.6106ms`
- `p99 latency`: `2.6423ms`
- `max latency`: `13.1822ms`
- `throughput`: `199.99 req/s`
- `requests`: `12000`
- `status codes`: `200=12000`

- `300 RPS`
- `success rate`: `100.000%`
- `mean latency`: `1.063698ms`
- `p95 latency`: `1.5193ms`
- `p99 latency`: `2.5826ms`
- `max latency`: `13.1382ms`
- `throughput`: `299.99 req/s`
- `requests`: `18000`
- `status codes`: `200=18000`

Тест подтверждает целевой профиль критичного эндпоинта. Он не моделирует одновременно весь верхний предел по пользователям и броням в `10k / 100k`, а проверяет именно то, что в задании выделено как основной performance-path.

Почему выбран такой сценарий:

- в ТЗ отдельно выделен endpoint `GET /rooms/{roomId}/slots/list?date=...` как основной performance-path
- сценарий изолирует именно чтение доступных слотов, а не суммарную нагрузку всех write/read операций сервиса
- это позволяет измерять latency горячего read-endpoint на контролируемом профиле `100 RPS` и сравнивать результат с заданными порогами

## Swagger

Swagger UI доступен после запуска сервиса:

```text
http://localhost:8080/swagger/index.html
```

Перегенерация документации:

```bash
make swagger
```

или

```bash
swag init -g cmd/server/main.go -o docs
```
