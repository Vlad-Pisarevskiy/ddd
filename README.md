# FinFlow

Небольшой **ledger** (двухзаписная бухгалтерия) на Go, построенный по принципам **Domain-Driven Design** и чистой архитектуры. Деньги хранятся в минимальных единицах (`int64`, никаких `float`), каждая операция — сбалансированная проводка (сумма постингов = 0), поддержаны идемпотентность и оптимистичная блокировка.

## Архитектура

```
internal/
  ledger/
    domain/                 # ядро: агрегаты, value objects, доменные события, ошибки, порты
      account.go            #   агрегат Account (баланс, статус, версия, овердрафт)
      transaction.go        #   агрегат Transaction (иммутабельная проводка)
      money.go / currency.go / posting.go   # value objects
      registry.go           #   реестр валют (USD, RUB, JPY)
      events.go / errors.go / ports.go
    app/                    # сценарии (use cases)
      service.go            #   Transfer / Deposit / Withdraw
      account_service.go    #   Open{User,System}Account, Freeze/Unfreeze/Close, запросы
      unitofwork.go         #   абстракция UnitOfWork + Repositories
    infra/                  # адаптеры (реализации портов)
      memory/               #   in-memory репозитории + UnitOfWork со snapshot-откатом
      pgx/                  #   PostgreSQL (pgx v5), оптимистичная блокировка по version
      idgen/                #   генератор UUID
    transport/
      rest/                 #   HTTP API (gin): DTO, роутер, маппинг ошибок → статусы
  config/                   # конфигурация из окружения
  platform/postgres/        # подключение к БД + запуск миграций (goose)
migrations/                 # SQL-миграции (goose-формат)
main.go                     # composition root: конфиг → хранилище → HTTP-сервер
```

**Правило зависимостей:** `domain` ни от чего не зависит; `app` зависит только от `domain`; `infra` и `transport` реализуют порты `domain`/`app`. Направление зависимостей всегда внутрь.

## Ключевые доменные инварианты

- **Баланс в минимальных единицах** (`int64`) — никогда не float.
- **Проводка сбалансирована**: Σ постингов внутри транзакции = 0, минимум 2 постинга, одна валюта.
- **Овердрафт** пользовательского счёта ограничен (`overdraft = 5000` мин. единиц).
- **Идемпотентность**: повтор операции с тем же `key` возвращает исходную транзакцию, не меняя балансы.
- **Оптимистичная блокировка**: у `Account` есть `version`; конкурентная запись в pgx-репозитории отклоняется (`ErrVersionConflict`).
- **Один системный счёт на валюту** (контр-счёт для deposit/withdraw).

## Запуск

### Локально (in-memory, без БД)

```bash
STORAGE=memory go run .
# сервер на :8080
```

### Локально с Postgres

```bash
cp .env.example .env
docker compose up -d postgres      # поднять только БД
export DATABASE_URL='postgres://finflow:finflow@localhost:5432/finflow?sslmode=disable'
STORAGE=postgres go run .          # миграции применятся автоматически (AUTO_MIGRATE=true)
```

### Всё в Docker

```bash
cp .env.example .env
docker compose up --build          # postgres + app, миграции на старте
```

## Конфигурация (переменные окружения)

| Переменная      | По умолчанию | Описание                                  |
|-----------------|--------------|-------------------------------------------|
| `STORAGE`       | `memory`     | `memory` или `postgres`                   |
| `HTTP_ADDR`     | `:8080`      | адрес прослушивания HTTP                   |
| `DATABASE_URL`  | —            | DSN pgx (обязателен для `postgres`)        |
| `AUTO_MIGRATE`  | `true`       | применять миграции на старте (postgres)    |

## HTTP API

| Метод + путь                     | Тело                                             | Ответ            |
|----------------------------------|--------------------------------------------------|------------------|
| `GET  /healthz`                  | —                                                | `200`            |
| `POST /accounts/user`            | `{"user_id","currency"}`                          | `201` account    |
| `POST /accounts/system`          | `{"currency"}`                                    | `201` account    |
| `GET  /accounts/{id}`            | —                                                | `200` account    |
| `POST /accounts/{id}/freeze`     | —                                                | `200` account    |
| `POST /accounts/{id}/unfreeze`   | —                                                | `200` account    |
| `POST /accounts/{id}/close`      | —                                                | `200` account    |
| `POST /deposit`                  | `{"to","amount","key","description"}`             | `201` transaction|
| `POST /withdraw`                 | `{"from","amount","key","description"}`           | `201` transaction|
| `POST /transfer`                 | `{"from","to","amount","key","description"}`      | `201` transaction|
| `GET  /transactions/{id}`        | —                                                | `200` transaction|

`amount` — целое в минимальных единицах (например, `5000` = `$50.00` для USD).

### Коды ошибок

- `400` — некорректный JSON;
- `404` — счёт/транзакция не найдены;
- `409` — конфликт версий, дубликат системного счёта;
- `422` — нарушение доменного инварианта (овердрафт, неизвестная валюта, неактивный счёт, ...).

### Пример сценария

```bash
BASE=http://localhost:8080

# системный счёт-эмитент для USD
curl -s -XPOST $BASE/accounts/system -d '{"currency":"USD"}'

# два пользовательских счёта
curl -s -XPOST $BASE/accounts/user -d '{"user_id":"u-1","currency":"USD"}'
curl -s -XPOST $BASE/accounts/user -d '{"user_id":"u-2","currency":"USD"}'

# пополнение, перевод, снятие (подставьте id из ответов выше)
curl -s -XPOST $BASE/deposit  -d '{"to":"<u1>","amount":5000,"key":"d1"}'
curl -s -XPOST $BASE/transfer -d '{"from":"<u1>","to":"<u2>","amount":2000,"key":"t1"}'
curl -s -XPOST $BASE/withdraw -d '{"from":"<u2>","amount":1000,"key":"w1"}'

curl -s $BASE/accounts/<u1>   # balance: 3000
```

## Тесты

```bash
go test ./...                 # доменные, app и HTTP-тесты (in-memory, без внешних зависимостей)

# интеграционный pgx-тест (иначе пропускается):
export DATABASE_URL='postgres://finflow:finflow@localhost:5432/finflow?sslmode=disable'
go test ./internal/ledger/infra/pgx/...
```

## Что дальше (за рамками MVP)

- Эмиссия семантических событий (`MoneyTransferred/Deposited/Withdrawn`) и их публикация через outbox.
- Список транзакций по счёту, пагинация, выписки.
- Аутентификация/авторизация, rate limiting.
- Метрики и трейсинг (OpenTelemetry).
