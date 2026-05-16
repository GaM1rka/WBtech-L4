# task3: микросервис "Календарь событий"

Это небольшой HTTP-сервис календаря. Данные хранятся в памяти, зато структура уже похожа на нормальный сервис: отдельно бизнес-логика, HTTP-слой, логгер и фоновые воркеры.

## Что есть

- CRUD для событий:
  - `POST /create_event`
  - `POST /update_event`
  - `POST /delete_event`
- выборки:
  - `GET /events_for_day`
  - `GET /events_for_week`
  - `GET /events_for_month`
- JSON и `application/x-www-form-urlencoded` для POST-запросов;
- асинхронный логгер: handler кладет строку в канал, отдельная goroutine пишет лог;
- reminder worker: если при создании/обновлении есть `reminder_at`, событие кладется в канал задач;
- archiver worker: отдельная goroutine периодически переносит старые события в архив;
- unit-тесты бизнес-логики, HTTP и воркеров.

## Запуск

```bash
go run ./task3/cmd/server -addr :8080
```

Адрес можно задать флагом или переменной окружения:

```bash
CALENDAR_ADDR=:9000 go run ./task3/cmd/server
```

Параметры архиватора:

```bash
go run ./task3/cmd/server \
  -addr :8080 \
  -archive-every 1m \
  -archive-older-than 24h
```

Через env тоже работает:

```bash
ARCHIVE_EVERY=5m ARCHIVE_OLDER_THAN=168h go run ./task3/cmd/server
```

## Формат события

Минимально нужны:

- `user_id` — id пользователя;
- `date` — дата события в формате `YYYY-MM-DD`;
- `event` — текст события.

Опционально:

- `id` — нужен для update/delete;
- `reminder_at` — время напоминания в формате RFC3339, например `2026-05-16T12:30:00Z`.

## Примеры запросов

Создать событие JSON-запросом:

```bash
curl -X POST http://localhost:8080/create_event \
  -H 'Content-Type: application/json' \
  -d '{"user_id":1,"date":"2026-05-16","event":"созвон по проекту","reminder_at":"2026-05-16T12:30:00Z"}'
```

Создать событие формой:

```bash
curl -X POST http://localhost:8080/create_event \
  -H 'Content-Type: application/x-www-form-urlencoded' \
  -d 'user_id=1&date=2026-05-17&event=почитать задачу'
```

Обновить событие:

```bash
curl -X POST http://localhost:8080/update_event \
  -H 'Content-Type: application/json' \
  -d '{"id":1,"user_id":1,"date":"2026-05-18","event":"перенесенный созвон"}'
```

Удалить событие:

```bash
curl -X POST http://localhost:8080/delete_event \
  -H 'Content-Type: application/json' \
  -d '{"id":1,"user_id":1}'
```

Получить события на день:

```bash
curl 'http://localhost:8080/events_for_day?user_id=1&date=2026-05-16'
```

Получить события на неделю:

```bash
curl 'http://localhost:8080/events_for_week?user_id=1&date=2026-05-16'
```

Получить события на месяц:

```bash
curl 'http://localhost:8080/events_for_month?user_id=1&date=2026-05-16'
```

## Ответы

Успех:

```json
{"result":{"message":"event created","event":{"id":1,"user_id":1,"date":"2026-05-16","event":"созвон по проекту","reminder_at":"2026-05-16T12:30:00Z","created_at":"2026-05-16T12:00:00Z","updated_at":"2026-05-16T12:00:00Z"}}}
```

Ошибка:

```json
{"error":"event not found"}
```

Статусы:

- `200` — успешно;
- `400` — ошибка ввода, например плохая дата;
- `503` — бизнес-ошибка, например удаление несуществующего события;
- `500` — неожиданная ошибка.

## Как это устроено

`internal/calendar` не знает ничего про HTTP. Там только события, in-memory store и методы `CreateEvent`, `UpdateEvent`, `DeleteEvent`, `EventsForDay/Week/Month`.

`internal/httpapi` разбирает запросы, валидирует формат даты и вызывает сервис. Напрямую в stdout handler не пишет: middleware отправляет строку в async logger.

`internal/worker` содержит две фоновые штуки. Reminder worker получает задачи через канал и ждет `reminder_at`, после чего пишет напоминание в лог. Archiver worker просыпается по ticker и переносит события старше заданного периода в архив.

## Проверка

```bash
GOCACHE=/tmp/wbtech-l4-go-cache go test ./...
GOCACHE=/tmp/wbtech-l4-go-cache go vet ./...
```
