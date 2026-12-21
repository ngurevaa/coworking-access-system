# База данных

PostgreSQL 18. SQL-схема — [schema.sql](../backend/internal/auth/schema.sql), она применяется при запуске backend.
PK — первичный ключ, FK — внешний ключ.

## Схема связей

```mermaid
erDiagram
    USERS ||--o{ SESSIONS : "имеет"
    USERS ||--o| EMPLOYEE_REQUESTS : "подаёт"
    USERS o|--o{ EMPLOYEE_REQUESTS : "рассматривает"
    USERS ||--o{ USER_ROOM_ACCESS : "получает"
    ROOMS ||--o{ USER_ROOM_ACCESS : "назначается"
    ROOMS ||--o{ ROOM_ACCESS_RULES : "разрешает доступ"
    USERS ||--o{ QR_PASSES : "получает"
    ROOMS ||--o{ QR_PASSES : "выдаёт для"
    USERS ||--o{ ROOM_VISITS : "посещает"
    ROOMS ||--o{ ROOM_VISITS : "принимает"
    USERS o|--o{ ACCESS_EVENTS : "участвует"
    ROOMS o|--o{ ACCESS_EVENTS : "фиксирует"
```

## Таблицы

### users

| Поле | Тип | Описание |
|---|---|---|
| `id` | bigint | PK, идентификатор пользователя |
| `email` | text | Уникальный email |
| `name` | text | Имя |
| `password_hash` | text | Хеш пароля (bcrypt), формат проверяется ограничением CHECK |
| `role` | text | guest, employee или admin |
| `active` | boolean | Активность учётной записи |

### sessions

| Поле | Тип | Описание |
|---|---|---|
| `token_hash` | bytea | PK, SHA-256 от токена сессии |
| `user_id` | bigint | FK → `users.id`, владелец сессии |
| `expires_at` | timestamptz | Окончание 8-часовой сессии |

### employee_requests

| Поле | Тип | Описание |
|---|---|---|
| `id` | bigint | PK, идентификатор заявки |
| `user_id` | bigint | Уникальный FK → `users.id`, заявитель |
| `status` | text | pending, approved или rejected |
| `created_at` | timestamptz | Время подачи |
| `decided_at` | timestamptz / NULL | Время решения |
| `decided_by` | bigint / NULL | FK → `users.id`, администратор |

### rooms

| Поле | Тип | Описание |
|---|---|---|
| `id` | bigint | PK, идентификатор помещения |
| `name` | text | Уникальное название |
| `capacity` | integer | Вместимость |
| `employee_reserved_seats` | integer | Постоянный резерв для сотрудников (от 0 до capacity) |
| `active` | boolean | Доступность помещения |

При первоначальном запуске создаются демонстрационные помещения «Общая рабочая зона» (20 мест, резерв 8) и «Тихая зона» (6 мест, резерв 2).

### room_access_rules

| Поле | Тип | Описание |
|---|---|---|
| `room_id` | bigint | FK → `rooms.id` |
| `role` | text | guest или employee |

Составной PK (`room_id`, `role`). Право доступа по роли.

### user_room_access

| Поле | Тип | Описание |
|---|---|---|
| `user_id` | bigint | FK → `users.id` |
| `room_id` | bigint | FK → `rooms.id` |

Составной PK (`user_id`, `room_id`). Индивидуальное право доступа.

### qr_passes

| Поле | Тип | Описание |
|---|---|---|
| `id` | uuid | PK, ID пропуска из токена |
| `user_id` | bigint | FK → `users.id`, владелец |
| `room_id` | bigint | FK → `rooms.id`, помещение |
| `issued_at` | timestamptz | Время выпуска |
| `expires_at` | timestamptz | Время выпуска + 30 секунд |
| `used_at` | timestamptz / NULL | Время использования |
| `revoked_at` | timestamptz / NULL | Время отзыва |

Пропуск резервирует место, пока действует и обе последние даты равны NULL, при активном владельце. Истёкшие записи остаются в таблице; автоматическая очистка пока отсутствует.

### room_visits

| Поле | Тип | Описание |
|---|---|---|
| `id` | bigint | PK, идентификатор посещения |
| `room_id` | bigint | FK → `rooms.id` |
| `user_id` | bigint | FK → `users.id` |
| `role_at_entry` | text | Роль на момент входа |
| `entered_at` | timestamptz | Время входа |
| `exited_at` | timestamptz / NULL | Время выхода |

Посещение активно при `exited_at IS NULL`. У пользователя может быть одно активное посещение.

### access_events

| Поле | Тип | Описание |
|---|---|---|
| `id` | bigint | PK, идентификатор события |
| `user_id` | bigint / NULL | FK → `users.id` |
| `room_id` | bigint / NULL | FK → `rooms.id` |
| `role_at_event` | text / NULL | Роль пользователя на момент события |
| `event_type` | text | entry или exit |
| `success` | boolean | Результат прохода |
| `reason` | text / NULL | Причина отказа |
| `created_at` | timestamptz | Время события |

## Расчёт свободных мест

```text
available = max(0, capacity - occupied - held)
guestLimit = capacity - employee_reserved_seats
guestAvailable = min(available, max(0, guestLimit - guestOccupied - guestHeld))
```

`occupied` и `guestOccupied` считаются по активным посещениям, `held` и `guestHeld` — по действующим пропускам. Проверка мест и выдача пропуска выполняются в одной транзакции с блокировкой помещения.
