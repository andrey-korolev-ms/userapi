# userapi

Минимальный HTTP API на Go со слоистой архитектурой.
Стиль: **конструкторы + интерфейсы + wiring в `main`**.

Проект задуман как учебный шаблон: маленький, но с настоящими границами слоёв,
graceful shutdown и тестами бизнес-логики без базы данных.

![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![Deps](https://img.shields.io/badge/external%20deps-1%20(pgx)-success)

## Особенности

- Слои `handler → service → repository`, зависимости направлены только внутрь.
- Интерфейсы объявлены **у потребителя**, а не в общем пакете `contracts`.
- Конструкторы `NewXxx(deps...)`: принимают интерфейсы, возвращают конкретные типы.
- Весь граф объектов собирается руками в `cmd/api/main.go` — единственное место, знающее обо всех слоях.
- Доменные ошибки (`ErrUserNotFound`, `ErrInvalidInput`) и маппинг в HTTP-коды на границе.
- Graceful shutdown по `SIGINT`/`SIGTERM` с таймаутом.
- Структурированные логи через стандартный `log/slog`.
- Табличные тесты сервиса на рукописном фейке — БД не нужна.
- Роутер — стандартный `net/http` (Go 1.22+), единственная внешняя зависимость — `pgx`.

## Стек

| Компонент | Выбор |
|---|---|
| Язык | Go 1.22+ |
| HTTP | `net/http` + `ServeMux` с паттернами (`GET /users/{id}`) |
| БД | PostgreSQL 17, `pgx/v5` (`pgxpool`) |
| Логи | `log/slog` (JSON) |
| Тесты | стандартный `testing`, table-driven, фейки |

## Архитектура

```
userapi/
├── cmd/api/main.go            # composition root: конфиг, пул, wiring, сервер, shutdown
├── internal/
│   ├── config/config.go       # чтение env
│   ├── domain/user.go         # модели + доменные ошибки (не зависит ни от чего)
│   ├── repository/user.go     # SQL, маппинг ошибок драйвера в доменные
│   ├── service/user.go        # бизнес-логика + интерфейс UserRepo
│   └── handler/user.go        # HTTP + интерфейс UserService
├── migrations/0001_init.sql
└── go.mod
```

Направление зависимостей:

```
main ──► handler ──► service ──► repository ──► domain
                     (интерфейс)  (реализация)
```

Правила, которые соблюдаются в коде:

1. `domain` не импортит ничего из проекта.
2. Репозиторий не знает про HTTP, хендлер не знает про `pgx`.
3. Интерфейс описывает только те методы, которые нужны его потребителю.
4. `context.Context` — первый аргумент метода, а не поле структуры.
5. Ошибки оборачиваются через `%w`, наверх отдаётся доменный тип ошибки.
6. Никаких глобальных переменных и инициализации в `init()`.

## Быстрый старт

```bash
git clone https://github.com/andrey-korolev-ms/userapi.git
cd userapi

go mod tidy

# поднимаем PostgreSQL
docker run -d --name userapi-pg \
  -e POSTGRES_PASSWORD=pass \
  -e POSTGRES_DB=userapi \
  -p 5432:5432 postgres:17

# ждём готовности и накатываем схему
sleep 3
docker exec -i userapi-pg psql -U postgres -d userapi < migrations/0001_init.sql

export DATABASE_URL='postgres://postgres:pass@localhost:5432/userapi?sslmode=disable'
go run ./cmd/api
```

Сервер поднимется на `:8080`. Миграция добавляет тестового пользователя с `id = 1`.

## Конфигурация

| Переменная | Обязательная | По умолчанию | Описание |
|---|---|---|---|
| `DATABASE_URL` | да | — | DSN PostgreSQL |
| `HTTP_ADDR` | нет | `:8080` | адрес HTTP-сервера |

Таймаут graceful shutdown (10s) и `ReadHeaderTimeout` (5s) заданы в `internal/config` и `main`.

## API

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/users/{id}` | пользователь по идентификатору |
| `GET` | `/healthz` | проверка живости процесса |

### Примеры

```bash
curl -i localhost:8080/users/1
```
```json
{"id":1,"email":"ann@example.com","name":"Ann"}
```

```bash
curl -i localhost:8080/users/999   # 404
curl -i localhost:8080/users/abc   # 400
curl -i localhost:8080/healthz     # 200
```

Формат ошибки统一的:

```json
{"error":"user not found"}
```

| Код | Когда |
|---|---|
| `400` | нечисловой или неположительный `id` |
| `404` | пользователь не найден |
| `500` | любая внутренняя ошибка (детали только в логе) |

## Graceful shutdown

Логика в `cmd/api/main.go`:

1. `signal.NotifyContext` отменяет корневой `ctx` по `SIGINT`/`SIGTERM`.
2. `main` выходит из `select` и вызывает `srv.Shutdown` **со свежим контекстом**
   (родительский уже отменён) с таймаутом 10 секунд — активные запросы дорабатывают.
3. Если таймаут истёк — `srv.Close()` и выход с ошибкой.
4. `defer pool.Close()` закрывает пул БД **после** остановки сервера.
5. Повторный `Ctrl+C` завершает процесс немедленно: обработчик сигнала снят через `stop()`.

Логика запуска вынесена в `run() error`, чтобы `defer` действительно выполнялись —
`os.Exit` внутри `main` их бы пропустил.

## Тесты

```bash
go test ./... -race -cover
go vet ./...
```

Сервис тестируется без БД: в `internal/service/user_test.go` объявлен `fakeUserRepo`,
реализующий интерфейс `UserRepo`. Проверяются:

- успешный путь;
- отсутствие пользователя → `domain.ErrUserNotFound`;
- невалидный `id` → `domain.ErrInvalidInput` **и ноль обращений к репозиторию**;
- ошибка репозитория пробрасывается наверх сквозь `%w`.

Счётчик вызовов фейка позволяет утверждать не только результат, но и поведение слоя.

## Как добавить новый эндпоинт

Порядок на примере `POST /users`:

1. `repository`: метод `Create(ctx, user) (int64, error)`.
2. `service`: добавить метод в интерфейс `UserRepo`, реализовать `Create` в `UserService`.
3. `service/user_test.go`: дополнить фейк и добавить кейс в таблицу.
4. `handler`: метод `Create`, разбор тела, маппинг ошибок.
5. `main`: одна строка `mux.HandleFunc("POST /users", userH.Create)`.

Если при добавлении фичи пришлось править `main` больше, чем на строку регистрации роута, —
где-то протекла граница слоя.

## Без DI-фреймворка

Граф зависимостей этого сервиса — около десятка строк в `main`. Он читается сверху вниз,
проверяется компилятором и не требует рефлексии, тегов или генерации.
Внедрение зависимостей как приём никуда не делось: отказались только от контейнера
(`fx`, `dig`, `wire`), а не от инверсии зависимостей.

## Roadmap

- [ ] `POST /users` и валидация входа
- [ ] Транзакции на уровне сервиса
- [ ] Middleware: `request_id`, recovery, access log
- [ ] Инструмент миграций (`goose`) вместо ручного `psql`
- [ ] Интеграционные тесты репозитория на `testcontainers`
- [ ] `Makefile`, `golangci-lint`, GitHub Actions
- [ ] OpenAPI-спецификация
- [ ] Dockerfile и docker-compose для локального окружения

## Лицензия

MIT — см. [LICENSE](LICENSE).
