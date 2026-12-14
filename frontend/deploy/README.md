# Mirea Match: CD и демонстрационный VPS

Один Ubuntu VPS **amd64, 2 vCPU / 4 ГБ RAM**, Docker Engine, современный
Compose v2 (`--wait`, `pull --policy`), Bash, curl, Python 3 и flock.
Production Compose отдельный: не объединять с локальным Compose/Makefile.
На VPS ничего не собирается. Нужны DNS A/AAAA двух разных доменов на VPS,
TCP 80/443 (UDP 443 необязателен), исходящие HTTPS к GitHub/GHCR/ACME.
Не публикуются PostgreSQL, Redis, Kafka, gRPC, MinIO console и Caddy admin.

## Pipeline и настройки GitHub

`push master → существующий CI Gate → publish.yml → deploy.yml`.
Gate и Rulesets сохранены. Publish запускается только после успешного Gate,
PR/merge queue/manual CI не публикуют. Matrix собирает frontend и 8 Go-сервисов
Buildx для linux/amd64, ровно checkout `${github.sha}` проверенного push.
GHCR: `ghcr.io/<owner>/<repository>/<service>:<полный SHA>`, owner/repo lowercase,
OCI source/revision, отдельный GHA build cache на сервис. `latest` не используется.
Publish имеет только contents:read и packages:write через GITHUB_TOKEN;
SSH job имеет contents:read. Отдельный write PAT не нужен.

Создайте GitHub Environment **production**, ограничьте deployment веткой master,
при необходимости включите required reviewers. Существующие Rulesets не менять.
Настройки:

| Где                 | Имя               | Значение                                                                                         |
| ------------------- | ----------------- | ------------------------------------------------------------------------------------------------ |
| Repository variable | `DEPLOY_ENABLED`  | `true` включает SSH; отсутствие/любое другое значение пропускает deployment, публикация работает |
| production variable | `VPS_HOST`        | DNS или IPv4 VPS                                                                                 |
| production variable | `VPS_USER`        | отдельный deploy-пользователь                                                                    |
| production variable | `VPS_PORT`        | SSH port, по умолчанию 22                                                                        |
| production secret   | `VPS_SSH_KEY`     | выделенный приватный SSH-ключ                                                                    |
| production secret   | `VPS_KNOWN_HOSTS` | проверенная запись known_hosts, для нестандартного порта `[host]:port`                           |

Публичный ключ добавьте в authorized_keys deploy-пользователя. Получите
fingerprint сервера из доверенной консоли провайдера и сверьте known_hosts.
Не доверяйте результату `ssh-keyscan` без независимой сверки.
StrictHostKeyChecking=yes; workflow не отключает проверку ключа.
Secrets наследуются вызываемым workflow, Environment secrets имеют приоритет.

В настройках GHCR packages проверьте доступ workflow к публикации и
read-доступ VPS-аккаунта ко **всем девяти** пакетам. Для private packages
используйте отдельный PAT classic с **read:packages**, без write/delete,
с доступом к организации/SSO при необходимости. Этот токен хранится только
в Docker credentials VPS; GITHUB_TOKEN для deploy не используется как registry login.

## Подготовка VPS и первый запуск

Команды администратора (замените `deploy` на VPS_USER):

```sh
sudo usermod -aG docker deploy
sudo install -d -o deploy -g deploy -m 700 /srv/mirea-match
# Перезайти в SSH для применения группы docker.
```

Группа docker даёт root-equivalent доступ; выделите ключ только для этого VPS.
Рекомендуется подготовить 2 ГБ swap (если его ещё нет; не перезаписывать существующий файл):

```sh
sudo fallocate -l 2G /swapfile-mirea
sudo chmod 600 /swapfile-mirea
sudo mkswap /swapfile-mirea
sudo swapon /swapfile-mirea
# Добавить одну запись в /etc/fstab после проверки:
# /swapfile-mirea none swap sw 0 0
```

Передайте шаблон из локального checkout по SSH с заранее проверенным known_hosts
(замените `VPS_HOST` и пользователя):

```sh
scp -o StrictHostKeyChecking=yes frontend/deploy/.env.example deploy@VPS_HOST:/srv/mirea-match/.env.example
```

На VPS от deploy-пользователя:

```bash
umask 077
mkdir -p /srv/mirea-match/{incoming,releases,backups}
cd /srv/mirea-match
test -e .env || cp .env.example .env
chmod 600 .env
${EDITOR:-vi} .env
read -r -p 'GHCR user: ' GHCR_USER
read -r -s -p 'GHCR read-only token: ' GHCR_READ_TOKEN; printf '\n'
printf '%s' "$GHCR_READ_TOKEN" | docker login ghcr.io -u "$GHCR_USER" --password-stdin
unset GHCR_READ_TOKEN
```

Обязательны в серверном `.env`: `APP_DOMAIN`, `MEDIA_DOMAIN` (DNS-имена без
схемы/пути), `ACME_EMAIL`, `POSTGRES_PASSWORD`, семь `*_DB_PASSWORD`,
`MINIO_ROOT_USER`, `MINIO_ROOT_PASSWORD`. Генерируйте уникальные пароли,
например `openssl rand -hex 32`. Не используйте dev credentials.
`MINIO_BUCKET_NAME=profile-media` по умолчанию. VAPID-поля опциональны и
задаются все вместе; без них отключена доставка Web Push, не обычные уведомления.

Значения RELEASE/IMAGE_PREFIX из `.release.env` принудительно имеют приоритет
над экспортированными переменными shell. Скрипты фиксируют имя Compose-проекта
`mirea-match-production`, независимо от COMPOSE_PROJECT_NAME.

`RELEASE` и `IMAGE_PREFIX` в шаблоне — для ручного запуска. CD записывает
актуальные значения в `.release.env` релиза; они имеют приоритет над `.env`.
**Серверный `.env` никогда не передаётся из CI и не перезаписывается.**

После успешной публикации настройте Environment и `DEPLOY_ENABLED=true`,
затем выполните новый push master или повторите CI run актуального master SHA.
Для повторного запуска используйте `gh run rerun <ID_успешного_push_run>`
или Re-run all jobs в GitHub; `gh workflow run` создаёт workflow_dispatch,
который намеренно не публикует и не развёртывает образы.
Старый SHA, который уже не HEAD master, deploy пропустит. Первый CD переносит
конфигурацию, migrations, init SQL и seed fixtures в `releases/<SHA>/`, затем
выполняет pull, init, миграции и запуск. Dev/demo seed автоматически не запускаются.
Для ручного запуска уже подготовленного релиза:

```sh
cd /srv/mirea-match/current/frontend/deploy
ENV_FILE=/srv/mirea-match/.env \
PRODUCTION_LOCK_FILE=/srv/mirea-match/.production.lock ./production.sh
```

## Порядок deployment и проверки

Группы CI concurrency разделены по типу события: ручной workflow_dispatch
не отменяет push-run. GitHub concurrency не отменяет начатый deployment; pushes также не отменяют
CI run посреди SSH/миграций. Серверный flock дополнительно сериализует CD,
ручной запуск, backup и demo seed. После получения lock сервер через GitHub
API повторно проверяет HEAD master; токен contents:read передаётся по SSH stdin,
не хранится и не выводится. `last-attempt` запрещает более старый run после нового.
Это не позволяет применить ожидающий старый SHA после более нового релиза.
Продвижение master после проверки не прерывает уже начатую миграцию.

`production.sh`: config → pull **до остановки работающего приложения** → остановка
писателей → здоровая инфраструктура → topics/bucket → последовательные Goose up
всех семи БД, включая Notification → запуск без build → healthchecks и `/ready`, затем HTTPS-запрос SPA через Caddy.
Goose jobs запускаются последовательно, при первой ошибке приложение остаётся
остановленным. При ручном запуске используйте этот скрипт, а не bare compose up.
В `current` записывается только успешный релиз, прежний сохраняется в `previous`.
Не удаляйте старые release dirs, registry tags и образы до истечения срока rollback.

Caddy выдаёт HTTPS, REST и WebSocket идут через `/api` без изменения Origin.
Gateway сохраняет HttpOnly/Secure/SameSite=Lax cookies, CSRF и allowlist только
`https://APP_DOMAIN`. MinIO CORS разрешает тот же origin. Profile использует
MEDIA_DOMAIN через внутренний alias Caddy с TLS, подписи S3 сохраняют Host/path/query.
Первый выпуск сертификата может задержать readiness — проверьте DNS/ACME и
повторите запуск. Внутренние PostgreSQL/Redis/Kafka/gRPC изолированы private-сетью;
исходящий доступ есть у Caddy и Notification (Web Push).

После запуска:

```sh
cd /srv/mirea-match/current/frontend/deploy
dc() { docker compose --project-name mirea-match-production --env-file /srv/mirea-match/.env --env-file .release.env -f compose.yaml "$@"; }
dc ps
dc exec -T api-gateway wget -q -O - http://127.0.0.1:8080/ready
curl --fail https://match.example.org/login
curl -i https://match.example.org/api/v1/me # ожидается 401 без сессии
```

Browser smoke: login/refresh/logout, cookies/CSRF, WebSocket 101, MinIO upload/GET
через HTTPS и CORS, прямой SPA URL, обновление PWA. HTML/worker revalidate,
хешированные assets кешируются на год; `/api` не кешируется PWA, MSW отсутствует.
TCP healthchecks Go дополняются gRPC readiness шлюза. Kafka healthcheck — TCP,
Kafka init проверяет протокол созданием topics без второго JVM в broker-контейнере. Unhealthy сам по себе
не перезапускает контейнер: restart policy срабатывает на выход процесса.

## Backup, обновление и rollback

Перед обновлением нужен согласованный backup и проверка совместимости SQL.
Автоматический CD не делает backup больших volumes: для хакатона резервируйте
данные вручную до push master, вызывающего deployment. Без backup несовместимый
rollback невозможен. В одном shell из текущего deploy-каталога:

```sh
umask 077
exec 9>/srv/mirea-match/.production.lock
flock -w 900 9
dc() { docker compose --project-name mirea-match-production --env-file /srv/mirea-match/.env --env-file .release.env -f compose.yaml "$@"; }
backup="/srv/mirea-match/backups/$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$backup"
dc stop caddy frontend api-gateway auth match chat profile event notification moderation
dc exec -T postgres pg_dumpall -U postgres > "$backup/postgres.sql"
test -s "$backup/postgres.sql"
dc stop postgres auth-redis kafka minio
for spec in postgres:/var/lib/postgresql/data auth-redis:/data kafka:/var/lib/kafka/data minio:/data caddy:/data; do
  service=${spec%%:*}; path=${spec#*:}
  mkdir -p "$backup/$service"
  sudo docker cp -a "$(dc ps -aq "$service"):$path/." "$backup/$service/"
done
cp /srv/mirea-match/.env "$backup/environment"
cp .release.env "$backup/release.env"
# Сохранить release dir, docker image IDs и по необходимости docker image save.
# После backup можно запустить текущий релиз без повторных миграций:
ENV_FILE=/srv/mirea-match/.env PRODUCTION_LOCK_HELD=1 \
ROLLBACK_SCHEMA_COMPATIBLE=1 ./production.sh rollback
flock -u 9
```

Проверяйте exit codes, шифруйте backup и копируйте за пределы VPS.
Raw dirs копируются только после остановки хранилищ, с сохранением владельцев
(`sudo docker cp -a`); при восстановлении также сохранять UID/GID и права.
PostgreSQL raw backup требует совместимой версии. SQL dump позволяет логическое
восстановление в чистый PostgreSQL без init-ролей. Backup содержит PII и секреты.

Если deployment неуспешен, `failed-release`/`deploying` указывают попытку;
`current` остаётся последним успешным. Автоматического rollback нет:
успешные/частичные миграции могли сделать старый код несовместимым.
После проверки всех семи схем оператор явно подтверждает совместимость:

```sh
# После неудачного deploy по умолчанию восстанавливается current;
# после успешного обновления — previous.
ROLLBACK_SCHEMA_COMPATIBLE=1 \
  bash /srv/mirea-match/current/frontend/deploy/rollback.sh
# При необходимости указать конкретный сохранённый release:
# ROLLBACK_TARGET=releases/<full-SHA> ROLLBACK_SCHEMA_COMPATIBLE=1 bash .../rollback.sh
```

Rollback подтягивает старые образы/config, сохраняет текущие контейнеры хранилищ
без downgrade, проверяет readiness и HTTPS, **не запускает
Goose up/down**. При отсутствии первого успешного релиза укажите ROLLBACK_TARGET
вручную только если есть проверенный совместимый релиз. Не редактируйте `.env`
и не пытайтесь «откатить» пароль сменой переменной. Для несовместимых схем
остановите весь стек и восстановите согласованный backup БД, Redis, Kafka и
MinIO в отдельные пустые volumes, сначала проверьте восстановление в изоляции.
Никогда не удаляйте production volumes для исправления deployment.

## Ручной demo seed для хакатона

Не включён в CD/production.sh. Переиспользует неизменённые dev SQL и фото из
`backend/infrastructure/dev-seed`, но namespace **da000000/da100000**, email
`student1..5@demo.mirea.test`, `teacher@demo.mirea.test`, `admin@demo.mirea.test`.
Четыре COMPLETE студента, teacher и admin имеют фото, описание, интерес,
навык и цель; пятый студент INCOMPLETE для onboarding. Фото — существующий
fixture `photo.jpg`, а не реальные пользовательские фотографии.

После успешного запуска и backup от оператора (пароли не попадут в history):

```bash
cd /srv/mirea-match/current/frontend/deploy
read -r -s -p 'Demo password (12–128 chars): ' DEMO_PASSWORD; printf '\n'
read -r -s -p 'Separate ADMIN password: ' DEMO_ADMIN_PASSWORD; printf '\n'
export DEMO_PASSWORD DEMO_ADMIN_PASSWORD
DEMO_SEED=1 ENV_FILE=/srv/mirea-match/.env python3 demo-seed.py
unset DEMO_PASSWORD DEMO_ADMIN_PASSWORD
```

Общий пароль только для студентов/преподавателя, ADMIN обязан иметь другой.
Пароли хешируются PBKDF2-SHA256 как в Auth с новой солью на пользователя;
plaintext не попадает в SQL/argv/container env. Повторный запуск не обновляет
пароли/профили/связи/фото. Коллизия UUID/email/роли останавливает Auth-транзакцию;
существующие данные не перезаписываются. Фото загружаются только при подтверждённом отсутствии объекта,
ошибки соединения/доступа останавливают seed. Auth/Profile — отдельные транзакции:
при частичном сбое повторите команду, существующие записи сохраняются.
Во время запуска seed разделяет lock с deployment; не редактируйте зарезервированные
seed object keys параллельно. Смена demo env-пароля не меняет уже созданные аккаунты.

Обязательные справочники проверены: обычные миграции Profile заполняют полный
SYSTEM-каталог из существующих bundled lists (новая миграция, без demo данных);
Notification миграциями получает 5 категорий; Moderation — reason/status enum.
В Event/Chat/Match/Auth нет отдельных обязательных таблиц-каталогов с seed rows:
перечисления/constraints и схемы создаются их обычными миграциями.
Startup-seed Profile остаётся идемпотентным и не меняет API.

## Лимиты и локальная проверка CD

Runtime limits суммарно **3104 MiB**; на VPS с 4 ГБ остаётся около 1 ГБ
для ОС/Docker/page cache. Рекомендуется 2 ГБ swap как запас при пиках.
Kafka 768 MiB, heap 192–384 MiB, SerialGC, cleaner dedupe buffer 16 MiB,
ограничены metaspace/code/direct memory, 1 partition на новый topic,
retention 72 часа/256 MiB на partition. PostgreSQL 512 MiB,
shared_buffers 128 MiB, max_connections 80, по 6 на Go-сервис; Redis 128 MiB,
maxmemory 80 MiB/noeviction. Go 128 MiB (Profile/Notification 192 MiB),
GOMEMLIMIT 96/144 MiB, GOMAXPROCS=1. MinIO 384 MiB, proxy 96, frontend 64.
Goose 128 MiB выполняется последовательно. Сборка остаётся в GitHub Actions.
Это жёсткие caps: контролировать OOM/restarts, swap, consumer lag и свободный
диск; при нагрузке увеличить RAM. У уже существующих Kafka topics число
partitions не уменьшается автоматически. Один узел не даёт HA.
Логи ограничены 3×10 MiB на контейнер; следите за диском образов и backups.

Проверки без внешнего deployment и полного CI:

```sh
python3 -m unittest discover -s frontend/deploy/tests -v
node frontend/deploy/tests/check-config.mjs
# Опционально: временные локальные PostgreSQL/Redis/Kafka/MinIO и отдельные volumes,
# миграции всех сервисов, demo seed дважды, collisions и сохранение данных:
python3 frontend/deploy/tests/integration_seed.py
# YAML/Actions validation: actionlint .github/workflows/{ci,publish,deploy}.yml
# Compose config требует заполненный временный env или серверный .env.
```

Справка: [reusable workflows](https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows),
[GHCR publishing permissions](https://docs.docker.com/build/ci/github-actions/push-multi-registries/).

### Web Push (frontend)

`VITE_VAPID_PUBLIC_KEY` — публичный URL-safe Base64 P-256 key, совпадающий с
Notification Service. Приватный ключ хранится только на backend.
Frontend собирается заранее в GHCR. В GitHub repository Settings → Secrets and
variables → Actions → Variables задайте repository variable `VITE_VAPID_PUBLIC_KEY`.
Существующий workflow `.github/workflows/publish.yml` передаёт её в Docker ARG
`VITE_VAPID_PUBLIC_KEY` только при сборке frontend; остальные образы её не получают.
Если variable не задана, передаётся пустая строка: сборка работает, включение Push
недоступно до сборки с ключом. Для локальной сборки используйте
`docker build --build-arg VITE_VAPID_PUBLIC_KEY=... -t mirea-frontend frontend`
из корня репозитория; аргумент можно опустить для сборки без Push.
После изменения ключа пересоберите и опубликуйте образ; runtime env в
Caddy-контейнере недостаточно.
Нужны HTTPS, разрешение браузера и включённый Push worker Notification Service.
В dev Service Worker PWA отключён, MSW не является Push Service Worker.

SW кеширует только статическую сборку; API не кешируется, offline navigation
открывает оболочку приложения. Обновление применяется через существующий prompt.
Push показывает нейтральный текст и открывает `/notifications`, не доверяет URL
и содержимому payload и не отмечает записи прочитанными.

ID и владелец подписки сохраняются в localStorage. При выходе сначала отзывается
браузерная подписка и вызывается DELETE; ошибка DELETE позволяет повторить выход.
При истечении сессии, смене аккаунта или потере локального receipt браузерная
подписка отзывается без переноса endpoint другому аккаунту. Без действующей
сессии прежнего владельца API не позволяет удалить его запись. API также не
предоставляет список подписок: потерянный receipt нельзя восстановить по GET.
Такие записи остаются до очистки backend по ответу push provider (404/410).
Несколько вкладок не координируют разные аккаунты; cookies общие для origin,
используйте отдельные браузерные профили для одновременных аккаунтов.
