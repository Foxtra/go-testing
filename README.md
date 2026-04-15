# URL Shortener (Go)

Небольшой сервис для сокращения ссылок с хранением данных в памяти.

## Возможности

- `POST /shorten` — сокращение URL.
- `GET /{short_url}` — редирект (`302 Found`) на оригинальный URL.
- Валидация входящих URL (`http/https`).
- Обработка ошибок: невалидный JSON, невалидный URL, отсутствующий short URL.
- Unit-тесты бизнес-логики (table-driven, `t.Run`).
- Тесты HTTP-обработчиков через `httptest`.

## Структура проекта

- `main.go` — HTTP-сервер и маршруты.
- `shortener.go` — бизнес-логика и хранилище в памяти.
- `shortener_test.go` — unit-тесты бизнес-логики.
- `handlers_test.go` — тесты HTTP-обработчиков.

## Требования

- Go 1.22+ (подойдет и более новая версия).

## Запуск

```bash
go run .
```

Сервер стартует на `:8080`.

## API

### 1) Сокращение URL

**Запрос:**

```http
POST /shorten
Content-Type: application/json

{"url":"https://example.com/very/long/path"}
```

**Ответ (200):**

```json
{
  "short_url": "abc123xy",
  "original_url": "https://example.com/very/long/path"
}
```

**Ошибки:**

- `400 Bad Request` — некорректный JSON.
- `400 Bad Request` — невалидный URL.

### 2) Редирект по short URL

**Запрос:**

```http
GET /abc123xy
```

**Ответ:**

- `302 Found` + заголовок `Location` с оригинальным URL.
- `404 Not Found`, если short URL не существует.

## Примеры с curl

Создать короткую ссылку:

```bash
curl -i -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d "{\"url\":\"https://example.com/very/long/path\"}"
```

Перейти по короткой ссылке:

```bash
curl -i http://localhost:8080/<short_url>
```

## Тесты

Запуск всех тестов:

```bash
go test ./...
```

Покрытие:

```bash
go test -coverprofile coverage.out ./...
go tool cover -func coverage.out
```

Текущее покрытие в проекте: не ниже `80%`.
