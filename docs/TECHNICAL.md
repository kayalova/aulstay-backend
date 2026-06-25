# Aulstay Backend — Техническая документация

Бэкенд платформы бронирования жилья в Дагестане. Go + Chi + PostgreSQL.
Стадия — MVP: без авторизации пользователей, без онлайн-оплаты, без CI/CD.

---

## 1. Стек

| Слой | Технология |
|---|---|
| Язык | Go 1.25 |
| HTTP-роутер | go-chi/chi v5 |
| База данных | PostgreSQL 17 |
| Драйвер БД | pgx/v5 (+ pgxpool) |
| Миграции | pressly/goose v3 (из кода при старте) |
| Email | Resend API (HTTP) |
| Уведомления / алерты | Telegram Bot API (HTTP) |
| Конфиг | godotenv (.env) |
| Логирование | `log/slog`, JSON в stdout |
| Хранилище фото | Yandex S3 *(запланировано, в коде нет)* |
| Веб-сервер (прод) | Nginx (TLS, таймауты) |

---

## 2. Архитектура

Многослойная архитектура с зависимостями, направленными внутрь. Каждый слой принимает интерфейсы, объявленные на стороне потребителя.

```
HTTP-запрос
   │
   ▼
┌─────────────┐   роутинг, парсинг, валидация DTO, маппинг ошибок → HTTP-коды
│  handler    │   internal/handler/{home,booking}
└─────────────┘
   │ domain-структуры
   ▼
┌─────────────┐   бизнес-логика, транзакции, оркестрация уведомлений
│  service    │   internal/service/{home,booking}
└─────────────┘
   │ интерфейсы repository
   ▼
┌─────────────┐   SQL-запросы, маппинг строк в domain
│ repository  │   internal/repository/{home,booking}
└─────────────┘
   │
   ▼
PostgreSQL (pgxpool)

Сквозные:  domain (сущности, ошибки, константы статусов)
           client (telegram, email — внешние HTTP)
           middleware (admin auth, request logger)
           logger (slog-хендлеры: контекст + алерты)
           config, pagination
```

### Принципы

- **Интерфейсы у потребителя.** `service` объявляет интерфейсы `repository`, `notifier`, `emailClient` — слабая связанность, простота моков в тестах.
- **`domain` ни от чего не зависит.** Сущности и доменные ошибки (`ErrHomeNotFound`, `ErrDatesUnavailable`, `ErrInvalidBookingStatusTransition`, `ErrInvalidDates` и др.) живут отдельно; слои выше сопоставляют их с HTTP-кодами.
- **Транзакции пробрасываются через интерфейс.** `repository.DB` абстрагирует и пул, и транзакцию (`Query/QueryRow/Exec`), `repository.Pool` добавляет `Begin`. Сервис открывает транзакцию и передаёт её в repo-методы — repo не знает, пул это или tx.

---

## 3. Поток запуска (`cmd/api/main.go`)

1. Загрузить `.env` (`godotenv.Load`).
2. Загрузить и провалидировать конфиг (`config.Load`) — падение при отсутствии обязательной переменной.
3. Создать клиентов Telegram и Email.
4. Настроить логгер: цепочка `ContextHandler → AlertHandler → JSONHandler(stdout)`.
5. Подключиться к Postgres через `pgxpool` (MaxConns=10, MinConns=2, HealthCheckPeriod=5m), сделать `Ping`.
6. Прогнать миграции через goose (отдельным `database/sql`-соединением поверх пула), закрыть его.
7. Собрать репозитории → сервисы → хендлеры (ручная DI).
8. Поднять Chi-роутер с middleware и маршрутами.
9. Запустить `http.Server` в горутине; ждать `SIGINT`/`SIGTERM` или ошибки сервера.
10. **Graceful shutdown** (см. раздел 8.3).

### Таймауты HTTP-сервера

| Параметр | Значение |
|---|---|
| `ReadHeaderTimeout` | 5s |
| `ReadTimeout` | 15s |
| `WriteTimeout` | 30s |
| `IdleTimeout` | 60s |
| Chi `Timeout` middleware | 40s |

---

## 4. Конфигурация (.env)

Обязательные переменные (валидируются при старте):

| Переменная | Назначение |
|---|---|
| `PORT` | Порт HTTP-сервера |
| `DATABASE_URL` | Строка подключения к Postgres |
| `ADMIN_API_KEY` | Секрет для админских ручек |
| `TELEGRAM_BOT_TOKEN` | Токен бота для уведомлений/алертов |
| `TELEGRAM_CHAT_ID` | Чат для уведомлений |
| `RESEND_API_KEY` | Ключ Resend для писем |
| `EMAIL_FROM` | Адрес отправителя писем |
| `LOG_LEVEL` | `debug`/`info`/`warn`/`error` (по умолчанию debug) |

> Секреты хранятся только в `.env` на сервере. В репозиторий идёт только `.env.example` с плейсхолдерами. `.env` исключён через `.gitignore` и при упаковке архива (`zip ... -x '.env'`).

---

## 5. API

Базовые префиксы: публичный `/api/v1`, админский `/admin/v1`.

### Публичные ручки

| Метод | Путь | Назначение |
|---|---|---|
| `GET` | `/api/v1/homes` | Список активных домиков (`page`, `limit`) |
| `GET` | `/api/v1/homes/{id}` | Карточка; `?withCalendar=true` добавит занятые периоды текущего месяца |
| `GET` | `/api/v1/homes/{id}/calendar` | Занятые периоды; `?from=&to=` (YYYY-MM-DD), максимум 3 месяца |
| `POST` | `/api/v1/bookings` | Создать бронь |

### Админские ручки (заголовок `X-Admin-Api-Key`)

| Метод | Путь | Назначение |
|---|---|---|
| `POST` | `/admin/v1/homes` | Добавить домик |
| `GET` | `/admin/v1/bookings` | Список броней (`page`, `limit`) |
| `POST` | `/admin/v1/bookings/{id}/confirm` | Подтвердить (pending → confirmed, письмо гостю) |
| `POST` | `/admin/v1/bookings/{id}/cancel` | Отменить (pending → cancelled) |
| `POST` | `/admin/v1/bookings/{id}/complete` | Завершить (confirmed → completed) |

> `GET /health` — health check (без авторизации).

### Пагинация

`page` (≥1, по умолчанию 1) и `limit` (1–100, по умолчанию 30). Реализация — `LIMIT/OFFSET`.

### Пример: создание брони

`POST /api/v1/bookings`
```json
{
  "home_id": "uuid",
  "check_in": "2026-07-10",
  "check_out": "2026-07-14",
  "guest_name": "Имя Гостя",
  "guest_phone": "+79280000000",
  "guest_email": "guest@example.com",
  "guest_count": 3,
  "comment": "Приедем вечером"
}
```

Коды ответов:

| Код | Когда |
|---|---|
| `201 Created` | Бронь создана |
| `400 Bad Request` | Ошибка валидации (формат, обязательные поля, даты) |
| `404 Not Found` | Домик не найден |
| `409 Conflict` | Даты заняты |
| `500` | Внутренняя ошибка |

Ошибки — единым форматом: `{ "error": "сообщение" }`.

---

## 6. Модель данных

### Таблица `homes`

`id` (uuid, PK), `host_name`, `host_phone`, `title`, `description`,
`district`, `village`, `price_per_night` (decimal), `max_guests` (smallint, CHECK > 0),
`amenities` (text[]), `photos` (text[]), `is_active` (bool, default true),
`created_at`, `updated_at`.

### Таблица `bookings`

`id` (uuid, PK), `home_id` (FK → homes, ON DELETE RESTRICT),
`guest_name`, `guest_phone`, `guest_email`, `guest_count` (smallint, CHECK > 0),
`check_in` (date), `check_out` (date, CHECK > check_in),
`total_price` (decimal, снимок суммы), `status` (varchar, default `pending`),
`comment`, `admin_notes`, `created_at`, `updated_at`.

Индекс: `idx_bookings_home_id` на `home_id`.

> ⚠️ На колонке `status` пока **нет CHECK-констрейнта** — БД примет любое значение. Разрешённое множество (`pending`, `confirmed`, `cancelled`, `completed`) контролируется только на уровне Go-кода. Закрепление констрейнтом — пункт техдолга.

---

## 7. Статусы бронирования

Канонический источник истины — константы в `internal/domain/booking.go`:

```go
const StatusPending   = "pending"
const StatusConfirmed = "confirmed"
const StatusCompleted = "completed"
const StatusCancelled = "cancelled"
```

Все сравнения и переходы в коде используют эти константы. При работе с БД важно, чтобы хранимые значения совпадали с ними посимвольно (написание `cancelled` — с двумя `l`).

---

## 8. Ключевые механизмы

### 8.1. Защита от двойного бронирования

В `service/booking.Create` критичная часть обёрнута в одну транзакцию:

1. `LockHome` — `pg_advisory_xact_lock(hashtext(home_id))`. Транзакционная advisory-блокировка: сериализует одновременные брони по одному домику, не блокируя другие.
2. `HasOverlapDates` — проверка пересечения с бронями в статусах `pending`/`confirmed` по условию полуоткрытых интервалов (`check_in < to AND check_out > from`); выезд одного = заезд другого допускается.
3. `Create` — вставка.
4. `Commit`.

При ошибке проверки пересечения repo возвращает «занято» (fail-safe). `defer tx.Rollback` гарантирует откат на любом раннем выходе.

### 8.2. Расчёт стоимости и числа ночей

```go
const day = 24 * time.Hour
nights := int(booking.CheckOut.Sub(booking.CheckIn) / day)
if nights <= 0 {
    return "", domain.ErrInvalidDates
}
booking.TotalPrice = float64(nights) * home.PricePerNight
```

Деление `Duration / day` — **целочисленное**, без float-погрешности. Проверка `nights <= 0` — страховка инварианта «бронь не бывает на 0 ночей» в самой бизнес-логике (независимо от валидатора на HTTP-входе). Даты парсятся в UTC, поэтому сутки всегда ровно 24 часа.

### 8.3. Переходы статусов (идемпотентность)

Каждый переход — атомарный UPDATE:
```sql
UPDATE bookings SET status = $new, updated_at = now()
WHERE id = $id AND status = $current
```
Если затронуто 0 строк — сервис делает `GetStatus`, чтобы различить:
- брони нет → `ErrBookingNotFound` (404);
- бронь есть, но в другом статусе → `ErrInvalidBookingStatusTransition` (409).

Устойчиво к гонкам: два параллельных `confirm` не приведут к двойной отправке письма — только один UPDATE затронет строку.

### 8.4. Фоновые уведомления + graceful shutdown

Уведомления (telegram при `Create`, email при `Confirm`) отправляются в **отдельных горутинах** с собственным контекстом (таймаут 15s) и пробросом `request_id`. Ошибки логируются, на HTTP-ответ не влияют.

Чтобы при остановке сервиса эти горутины успели завершиться, сервис держит `*sync.WaitGroup`:

```go
s.wg.Add(1)
go func() {
    defer s.wg.Done()
    // ... отправка уведомления
}()
```

В `main.go` после `server.Shutdown` (который дожидается активных HTTP-запросов — они успевают сделать `wg.Add`) идёт ожидание фоновых задач с таймаутом:

```go
done := make(chan struct{})
go func() { bookingServ.Wait(); close(done) }()

select {
case <-done:
    log.Println("background tasks finished")
case <-time.After(20 * time.Second):
    log.Println("background tasks timeout, forcing exit")
}
```

Порядок важен: сначала `Shutdown` (перестаём принимать новое, дожидаемся текущих запросов), затем `wg.Wait` (дожидаемся уже запущенных фоновых горутин).

**Граница механизма:** WaitGroup спасает от штатного рестарта/деплоя, но не от аварийного убийства процесса (`SIGKILL`, OOM). Полную гарантию даёт transactional outbox — пункт техдолга.

### 8.5. Логирование и алерты

`slog` с JSON в stdout. Цепочка хендлеров:
- `ContextHandler` — добавляет `request_id` из контекста в каждую запись;
- `AlertHandler` — на уровне `Error` и выше асинхронно шлёт сообщение в Telegram;
- `JSONHandler` — пишет в stdout.

`RequestLogger` middleware генерирует короткий `request_id`, оборачивает `ResponseWriter` для перехвата статус-кода, логирует метод, путь, статус, длительность.

### 8.6. Аутентификация администратора

`AdminAuth` middleware сверяет заголовок `X-Admin-Api-Key` с `ADMIN_API_KEY`; при несовпадении — `401`. Ключ общий для всех админов.

---

## 9. Внешние интеграции

| Интеграция | Файл | Транспорт |
|---|---|---|
| Telegram | `client/telegram.go` | POST `api.telegram.org/bot<token>/sendMessage` |
| Email (Resend) | `client/email.go` | POST `api.resend.com/emails` |

Оба клиента используют `http.Client` без собственного `Timeout` (полагаются на контекст). Явный таймаут на клиент — пункт техдолга.

---

## 10. Локальный запуск

```bash
docker compose up -d                # Postgres 17
cp .env.example .env                # заполнить секреты
go run ./cmd/api                    # миграции применятся автоматически
# тестировать запросами — коллекция bruno/
```

---

## 11. Технический долг

| Приоритет | Пункт |
|---|---|
| Средний | CHECK-констрейнт на `bookings.status` (отдельная миграция) |
| Низкий | Таймаут на HTTP-клиентах Telegram и Email |
| Низкий | Transactional outbox для уведомлений (надёжность при аварийном падении) |
| Низкий | Keyset-пагинация для `bookings` при росте таблицы |
| Низкий | Синхронизация README со структурой каталогов и статусами |

### Осознанно отложенные решения (не баги)

- Публичный `GetOne` не фильтрует `is_active` — пока нет ручки деактивации домика, неактуально.
- `guest_count` не сверяется с `max_guests` — поле справочное (вместимость для гостя, не лимит).

---
