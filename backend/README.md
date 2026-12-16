# MIREA Match Backend

Публичный HTTP-контракт API Gateway для всех сервисов хранится в [api/openapi.yaml](api/openapi.yaml). Внутренние gRPC-контракты находятся в [api/proto](api/proto).

Служебные маршруты шлюза находятся вне `/api/v1`. `GET /health` проверяет, отвечает ли процесс. `GET /ready` отвечает `503`, пока обязательные зависимости шлюза не подключены или не прошли проверку готовности.

Для `POST /api/v1/auth/login`, `/refresh`, `/logout` и WebSocket `GET /api/v1/ws/chat` задайте список разрешённых origin веб-клиента через `API_GATEWAY_AUTH_ALLOWED_ORIGINS`. Используйте значения со схемой и хостом, без пути, через запятую. Пустой список запрещает эти запросы.

## Что установить

- Для запуска стека нужны Docker с Compose v2 и GNU Make. PostgreSQL, Redis, Goose и сборка Go-сервисов работают в Docker.
- Для локальной сборки и `go test ./...` нужен Go 1.27.1 или новее.
- Для команд `make proto-*` нужен Buf CLI. Для `make proto-gen` также нужны `protoc-gen-go` и `protoc-gen-go-grpc` в `PATH`.

## Настройка окружения

Из корня репозитория перейдите в `backend` и создайте недостающие `.env` из шаблонов.

```bash
cd backend
test -e .env || cp .env.example .env
for example in services/*/.env.example; do
  env_file="${example%.example}"
  test -e "$env_file" || cp "$example" "$env_file"
done
```

- В `backend/.env` заполните `POSTGRES_PASSWORD` для администратора и семь переменных `*_DB_PASSWORD` для сервисных ролей. `POSTGRES_HOST` и `POSTGRES_PORT` управляют публикацией PostgreSQL на компьютере. Если порт занят, выберите свободный.
- В `services/<сервис>/.env` для запуска через Compose оставьте настройки из шаблона. Сервисы с БД подключаются к `postgres:5432` и получают пароль из `backend/.env`. Для `api-gateway` в шаблоне заданы HTTP-порт `8080` и адрес Event по gRPC `API_GATEWAY_EVENT_GRPC_ADDR=event:50051`. При запуске шлюза вне Compose укажите адрес, доступный с хоста.

Auth хранит аккаунты в PostgreSQL, а сессии в Redis. Compose поднимает `auth-redis` во внутренней сети Auth. Для запуска Auth вне Compose укажите адрес доступного Redis в `AUTH_REDIS_URL`.

Локальные `.env` игнорируются Git. PostgreSQL создаёт базы и роли при первом запуске с пустым томом. Пароли в существующей базе меняются отдельно.

## Команды

Запускайте команды из `backend`. После `make up` команда `docker compose ps` должна показать PostgreSQL и Redis со статусом `healthy` и восемь работающих Go-сервисов.

| Команда | Что делает |
| --- | --- |
| `make` или `make help` | Показывает основные команды. |
| `make pull` | Загружает образы, указанные в Compose. |
| `make infra-up` | Запускает PostgreSQL, Redis, Kafka и MinIO, ждёт готовности и инициализирует topics и bucket. |
| `make up` | Поднимает инфраструктуру, применяет миграции и собирает и запускает Go-сервисы. |
| `make down` | Останавливает стек и сохраняет тома PostgreSQL и Redis. |
| `make logs` | Показывает логи контейнеров в реальном времени. |
| `make migrate-create SERVICE=auth NAME=create_users` | Создаёт SQL-миграцию в `services/auth/migrations`. |
| `make migrate-up SERVICE=auth` | Применяет ожидающие миграции одной базы. |
| `make migrate-down SERVICE=auth` | Откатывает последнюю применённую миграцию одной базы. |
| `make migrate-status SERVICE=auth` | Показывает состояние миграций одной базы. |
| `make migrate-all` | Применяет ожидающие миграции всех семи баз. |
| `make proto-gen` | Генерирует Go-код и gRPC-обвязку в `api/proto`. |
| `make proto-lint` | Проверяет правила Protobuf. |
| `make proto-format` | Форматирует `.proto` на месте. |
| `make proto-build` | Проверяет, что Protobuf-схемы собираются. |
| `make proto-deps` | Обновляет зависимости Buf. |

Для интеграционных тестов Auth задайте `AUTH_TEST_POSTGRES_DSN` и `AUTH_TEST_REDIS_URL` для временных PostgreSQL и Redis. Перед тестами примените миграции Auth к тестовой базе.

Для миграций доступны `auth`, `match`, `chat`, `profile`, `event`, `notification` и `moderation`. Goose хранит историю миграций в каждой базе.

## Наполнение Matcher

Из `backend/` выполните одну и ту же команду локально и на сервере после
запуска Compose-стека и применения миграций.

```bash
make seed
```

Скрипт интерактивно запрашивает пароли STUDENT, TEACHER и ADMIN со скрытым
вводом и использует PostgreSQL и MinIO запущенного стека. За один запуск
создаёт до 52 согласованных аккаунтов с профилями, фотографиями, тегами и
целями. При повторном запуске существующие аккаунты, пароли, профили и фото
сохраняются. Требуются Python 3 и доступ к Docker.

## Локальные тестовые аккаунты

Явный запуск: `make seed-dev DEV_SEED=1`. Требуются development env и работающий
Profile со штатным каталогом. Dev-миграции не входят в обычный запуск стека.
Аккаунты, UUID, пароль и проверка Gateway: [dev seed](infrastructure/dev-seed/README.md).
