# Mirea Match: один Ubuntu VPS

Отдельный стек, запускать из `frontend/deploy`. Не объединять с локальным
`backend/docker-compose.yaml`, не использовать локальные `.env` или Makefile.
Нужны Docker Engine, современный Compose v2 с `--wait`, `flock`, DNS A/AAAA
обоих доменов на VPS и открытые TCP 80/443 (UDP 443 необязателен).
Проверьте firewall с учётом правил Docker. Другие порты не публикуются.

## Первый запуск

```sh
cd frontend/deploy
umask 077
cp .env.example .env
# Заполнить .env, chmod 600 .env; не добавлять его в Git.
docker compose --env-file .env -f compose.yaml config --quiet
# Собирать последовательно: параллельные Go builds могут исчерпать RAM.
COMPOSE_PARALLEL_LIMIT=1 docker compose --env-file .env -f compose.yaml build
./production.sh
docker compose --env-file .env -f compose.yaml ps
```

Обязательны RELEASE (уникальный тег сборки), APP_DOMAIN и MEDIA_DOMAIN
(разные DNS-имена без схемы/пути), ACME_EMAIL, POSTGRES_PASSWORD,
семь `*_DB_PASSWORD`, MINIO_ROOT_USER и MINIO_ROOT_PASSWORD. Для паролей
подойдут уникальные `openssl rand -hex 32`. Не используйте эти значения
как реальные секреты из примера. VAPID-поля необязательны, задаются вместе;
без них доставка Web Push отключена. Регистрация push-клиента должна
использовать тот же публичный ключ. Другие уведомления продолжают работать.

Скрипт сериализует запуск на VPS, ждёт инфраструктуру, создаёт topics/bucket,
последовательно выполняет Goose up для ВСЕХ семи БД (включая Notification)
и останавливается при первой ошибке. Затем запускает приложения и ждёт
healthchecks. Не запускайте несколько операторов/стеков против этих БД.
Миграции и init-задачи имеют restart=no; dev seed нигде не смонтирован.
На первом старте PostgreSQL создаёт роли; смена env не меняет пароли
существующих ролей. Не копируйте production volume из локальной разработки.

Caddy выдаёт сертификаты автоматически. Profile использует TLS и для операций
MinIO, и для presigned URL: MEDIA_DOMAIN внутри private-сети указывает на Caddy,
снаружи — на VPS. Не отключайте проверку TLS. Первый выпуск сертификата
может задержать readiness Profile; после проверки DNS/ACME повторите запуск.
Caddy сохраняет Host, path и query S3; media-домен не должен проходить через
CDN, переписывающий URL. CORS MinIO разрешает только `https://APP_DOMAIN`.
REST и WebSocket идут на тот же origin через `/api`; Origin не переписывается.
Gateway уже выставляет HttpOnly/Secure/SameSite=Lax cookies и проверяет CSRF;
список разрешённых origins содержит только production HTTPS origin.

Проверить после запуска:

```sh
curl --fail https://match.example.org/login
# /ready не открыт наружу, но проверяет все gRPC-зависимости из контейнера:
docker compose --env-file .env -f compose.yaml exec api-gateway \
  wget -q -O - http://127.0.0.1:8080/ready
curl -i https://match.example.org/api/v1/me  # 401 без сессии
```

В браузере: login/refresh/logout, cookie flags, отказ изменяющего запроса
без CSRF, статус 101 для `/api/v1/ws/chat`, загрузка и чтение фотографии
по HTTPS URL (включая CORS preflight), переход напрямую на SPA-маршрут,
обновление PWA. Service Worker не кеширует `/api`; worker и HTML требуют
revalidation, хешированные assets кешируются на год. MSW worker удаляется
из production-образа. Go healthchecks проверяют TCP; Gateway `/ready`
проверяет gRPC health. Unhealthy сам по себе не перезапускает контейнер;
нужен внешний мониторинг и реагирование оператора.

## Backup перед обновлением

Запланируйте простой и остановите ВСЕ приложения-писатели (Caddy тоже,
чтобы не принимать новые presigned uploads). Не останавливайте хранилища
до SQL dump. Ниже команды выполнять в одном shell:

```sh
dc() { docker compose --env-file .env -f compose.yaml "$@"; }
backup="backups/$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$backup"
chmod 700 "$backup"
dc stop caddy frontend api-gateway auth match chat profile event notification moderation
dc exec -T postgres pg_dumpall -U postgres > "$backup/postgres.sql"
# Проверить exit code и непустой dump перед продолжением.
test -s "$backup/postgres.sql"
dc stop postgres auth-redis kafka minio
# Контейнеры остановлены; docker cp копирует данные из именованных volumes.
for spec in postgres:/var/lib/postgresql/data auth-redis:/data kafka:/var/lib/kafka/data minio:/data caddy:/data; do
  service=${spec%%:*}
  path=${spec#*:}
  mkdir -p "$backup/$service"
  docker cp "$(dc ps -aq "$service"):$path/." "$backup/$service/"
done
cp .env "$backup/environment"
```

Сохраните также commit исходников, `docker compose images`, ID образов
и все старые release-образы (при необходимости `docker image save`).
Backups содержат пароли, PII, сессии и TLS-ключи: шифруйте, отправляйте за
пределы VPS, проверяйте восстановление. Не храните единственную копию на VPS.
Raw PostgreSQL backup пригоден только для совместимой версии PostgreSQL;
SQL dump нужен для логического восстановления. Не копируйте живые data dirs.

## Обновление и rollback

1. До простоя соберите новый release с новым RELEASE; сохраните старый env,
   исходники и образы. Проверьте SQL и совместимость rollback.
2. Выполните backup выше. Запустите `./production.sh`: миграции выполняются
   до приложений; при ошибке не поднимайте старый код без проверки схемы.
3. Проверьте readiness и browser smoke. Только затем удаляйте старые образы
   по принятой политике хранения; никогда не используйте `down -v`.
4. Если схема обратно совместима, верните старые исходники/config и RELEASE,
   запустите старые образы через `./production.sh` только после проверки,
   что старый Goose не должен менять уже обновлённую схему.
5. Для несовместимой схемы остановите весь стек и восстановите согласованный
   комплект backup (БД, Redis, Kafka и MinIO) в отдельные пустые volumes
   проекта восстановления с теми же версиями образов. Caddy certs можно
   сохранить. Восстановление raw dirs выполняйте при остановленных сервисах,
   сохраняя владельцев/права; SQL — в чистый PostgreSQL без init-ролей, затем
   запустите старый release. Сначала проверьте восстановление в изоляции.
   Не выполняйте автоматический Goose down: он может удалить данные.

Это single-node deployment без высокой доступности. Общие memory limits
около 6 ГБ плюс ОС/page cache/build; для VPS 6 ГБ ограничьте сборку одним
процессом, предусмотрите swap и следите за OOM, для 8–12 ГБ есть запас.
PostgreSQL: 100 connections и 10 на сервис, Redis 192 MiB/noeviction,
Kafka heap 768 MiB и retention 72 часа/1 GiB на partition, MinIO 512 MiB.
Размеры и retention подбирать по нагрузке; следить за диском, Redis memory,
consumer lag и backup age. Все контейнерные логи ограничены 3×10 MiB.
Private-сеть изолирует PostgreSQL/Redis/Kafka/gRPC, наружу могут выходить
только Caddy и Notification (для Web Push). TLS внутри private-сети,
кроме доступа Profile через Caddy, не используется.

Основание настройки proxy и порядка запуска:
[Caddy reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy),
[Compose startup order](https://docs.docker.com/compose/how-tos/startup-order/).
CI workflows не изменены; полный CI и внешний deployment не требуются.
