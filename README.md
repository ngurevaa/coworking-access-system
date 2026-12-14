# Система доступа в коворкинг

`backend/` содержит HTTP-сервер на Go, `frontend/` — веб-интерфейс на Vue 3 и TypeScript. PostgreSQL запускается через Docker Compose и хранит пользователей и сессии.

## Локальный запуск

Понадобятся Go 1.26+, Node.js 22.13+ (ветка 22) или 24+ и Docker с Compose.

1. В корне проекта запустите PostgreSQL.

   ```sh
   cp .env.example .env
   docker compose up -d --wait
   ```

   Если `.env` уже есть, добавьте в него `DATABASE_URL` и `COOKIE_SECURE` из `.env.example`.

2. Запустите бэкенд.

   ```sh
   set -a
   . ./.env
   set +a
   cd backend
   read -rs 'EMPLOYEE_PASSWORD?Пароль тестового сотрудника: '
   EMPLOYEE_PASSWORD="$EMPLOYEE_PASSWORD" go run . create-employee employee@example.test 'Тестовый сотрудник'
   unset EMPLOYEE_PASSWORD
   printf '\n'
   go run .
   ```

   `curl -fsS http://127.0.0.1:8080/health` должен вернуть `{"status":"ok"}`.

   Команда создания сотрудника (пример для zsh) нужна один раз на базу. Пароль должен содержать от 12 до 72 байт. Если меняете настройки PostgreSQL, обновите и `DATABASE_URL`.

3. Из корня проекта в отдельном терминале запустите фронтенд.

   ```sh
   cd frontend
   npm ci
   npm run dev
   ```

   Откройте адрес из вывода Vite (обычно http://localhost:5173).

Войдите под `employee@example.test` с паролем, который задали. После обновления страницы вход должен сохраниться. Нажмите «Выйти», чтобы завершить сессию. `COOKIE_SECURE=false` предназначен для локального запуска по HTTP. При развёртывании используйте HTTPS, проксируйте `/api` на том же домене и оставьте защищённые cookie включёнными.

## Ветки и коммиты

Для задач ответвляемся от `develop` и открываем туда pull request.

- `feat/<название>` для новой функциональности, например `feat/login`
- `fix/<название>` для исправлений
- `docs/<название>` для документации и `chore/<название>` для настроек проекта

Сообщение коммита начинается с того же префикса, например `feat: add login endpoint`.
