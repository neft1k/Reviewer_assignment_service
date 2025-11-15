## Запуск

1. Отредактируйте `.env`, если требуется
2. Выполните `docker-compose up --build`
3. API будет доступен на `http://localhost:8080`

Если нужно управлять миграциями вручную, запустите контейнер `migrate` отдельно (`docker-compose run migrate`) или отключите автоматический запуск, установив `APPLY_MIGRATIONS=false` и `MIGRATE_ONLY=false` для сервиса, после чего поднять его можно отдельной командой `docker-compose up app`. На лекции в Авито говорили, что прогон миграций при каждом запуске — плохая практика, но по тз сервис должен запускаться одной командой, поэтому используется отдельный миграционный контейнер

## Переменные окружения

- `PORT` — HTTP-порт сервиса (по умолчанию 8080)
- `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` — параметры соединения с БД
- `MIGRATIONS_DIR` — путь до каталога миграций (по умолчанию `internal/db/migrations`)
- `APPLY_MIGRATIONS` — включение автоматического запуска миграций (по умолчанию true)
- `MIGRATE_ONLY` — если true, приложение только применит миграции и завершится


## Основные эндпоинты

- `POST /team/add`
- `GET /team/get?team_name=...`
- `POST /users/setIsActive`
- `GET /users/getReview?user_id=...`
- `POST /pullRequest/create`
- `POST /pullRequest/merge`
- `POST /pullRequest/reassign`
- `GET /stats/reviewers` — дополнительный эндпоинт статистики (топ ревьюеров)
