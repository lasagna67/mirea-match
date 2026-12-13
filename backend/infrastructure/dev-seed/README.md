# Dev seed Auth и Profile

Только для локального development. Нужны backend `.env` на основе примеров,
`AUTH_ENVIRONMENT=development`, `PROFILE_ENVIRONMENT=development` и запущенный
Profile с загруженными штатными справочниками. Порядок запуска локального
стека описан в [frontend README](../../../frontend/README.md#локальная-интеграция-с-backend).

Из `backend/`:

```bash
make seed-dev DEV_SEED=1
```

Команда поднимает локальную инфраструктуру, применяет основные миграции только
Auth/Profile, затем отдельные dev-миграции через существующий Compose Goose.
Фото загружаются в MinIO до создания заполненных профилей. Notification,
presence и остальные сервисы команда не мигрирует и не пересобирает.

Dev SQL находится вне `services/*/migrations`, история ведётся отдельно в
`dev_seed_version` каждой БД. `make up`, `migrate-all` и production-деплой эти
миграции не запускают. Без `DEV_SEED=1` или с окружением вне development команда
завершается ошибкой. Не используйте dev credentials в production.

## Аккаунты

Общий тестовый пароль: **`DevMatch2026!`**.
Хеши имеют формат Auth: `pbkdf2-sha256$600000$<salt hex>$<key hex>`,
PBKDF2-HMAC-SHA256, 600000 итераций, соль 16 байт, ключ 32 байта.
Для каждого аккаунта зафиксирован отдельный хеш с отдельной солью.

| Email | Роль | UUID (`users.id` = `profiles.user_id`) | Состояние |
| --- | --- | --- | --- |
| student1@dev.mirea.test | STUDENT | de000000-0000-4000-8000-000000000001 | COMPLETE |
| student2@dev.mirea.test | STUDENT | de000000-0000-4000-8000-000000000002 | COMPLETE |
| student3@dev.mirea.test | STUDENT | de000000-0000-4000-8000-000000000003 | COMPLETE |
| student4@dev.mirea.test | STUDENT | de000000-0000-4000-8000-000000000004 | COMPLETE |
| student5@dev.mirea.test | STUDENT | de000000-0000-4000-8000-000000000005 | INCOMPLETE (onboarding) |
| teacher@dev.mirea.test | TEACHER | de000000-0000-4000-8000-000000000006 | COMPLETE |
| admin@dev.mirea.test | ADMIN | de000000-0000-4000-8000-000000000007 | COMPLETE |

У заполненных профилей есть имя, фамилия, институт, группа, курс, описание,
одна фотография, разные глобальные INTEREST/SKILL и цели из штатного каталога.
Фактические условия COMPLETE: 1–3 фотографии, непустое описание и оба типа
глобальных тегов. У student5 пустые имя/фамилия, нет описания, тегов, целей и
фотографий, поэтому он проходит onboarding.

Фото — существующая dev-картинка из `frontend/public/Scream.jpg`, её копия
хранится в `assets/photo.jpg` для независимого запуска backend. Для каждого
заполненного профиля создаётся приватный объект
`avatars/user-<UUID>/photo-dev-seed.jpg` в bucket `MINIO_BUCKET_NAME`.
Доступ осуществляется штатными подписанными URL Profile; публичный bucket не нужен.

Повторный запуск не обновляет аккаунты, пароли, профили или существующие
MinIO-объекты. Связи с каталогом и фотографии создаются только для новых
профилей. Несовпадение UUID/email/роли останавливает транзакцию Auth; существующий
профиль не дополняется и не перезаписывается. Down намеренно запрещён,
чтобы не удалить пользовательские данные. Уже применённый seed не восстанавливает
профили после ручного удаления и не сбрасывает изменённые пароли.

## Проверка входа

Откройте frontend в Real Mode на http://localhost:5173 и используйте аккаунты
из таблицы. student5 должен перейти в onboarding, остальные — в свои разделы.
Для проверки непосредственно Gateway можно использовать curl (локальный cookie jar
содержит токены, удалите его после проверки):

```bash
jar=$(mktemp)
curl --fail --cookie-jar "$jar" \
  -H 'Origin: http://localhost:5173' -H 'Content-Type: application/json' \
  --data '{"email":"student1@dev.mirea.test","password":"DevMatch2026!"}' \
  http://localhost:8080/api/v1/auth/login
curl --fail --cookie "$jar" http://localhost:8080/api/v1/me
curl --fail --cookie "$jar" http://localhost:8080/api/v1/me/profile
rm -- "$jar"
```

Ожидаются 200, фиксированный UUID, STUDENT и COMPLETE. Для student5 ожидается
INCOMPLETE; для teacher/admin — соответствующая роль и COMPLETE. Проверяйте
через `localhost`: cookies Gateway остаются Secure, HttpOnly, SameSite=Lax.
