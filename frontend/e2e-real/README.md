# Real E2E

Эти тесты используют настоящий локальный Gateway и dev seed accounts.
MSW, fixture backend, HTTP/WebSocket routing и подмена API не используются.
Обычный `npm run test:e2e` не находит этот каталог и не запускает Real-тесты.

Нужны запущенный backend с `/ready` → 200 и аккаунты из
[dev seed](../../backend/infrastructure/dev-seed/README.md). Тесты не создают
seed, не меняют профили или БД напрямую. Через Auth создаются, обновляются
и завершаются настоящие сессии.

Из `frontend/`:

```bash
npm run test:e2e:real
```

Playwright использует Chromium и `http://localhost:5173`. Если порт свободен,
он запускает Vite в Real Mode с proxy на `http://127.0.0.1:8080` и останавливает
после прогона. Уже работающий Vite можно использовать только в Real Mode с
тем же proxy. При `504 Outdated Optimized Dependency` перезапустите Vite.
Origin `http://localhost:5173` должен быть разрешён в Gateway. При отсутствии
браузера установите его отдельно: `npx playwright install chromium`.

Проверяются три роли, cookies Secure/HttpOnly/SameSite, CSRF (403 без токена
и с неверным токеном; валидный токен доходит до валидации payload → 400 без
записи профиля), reload, refresh с ротацией cookies/CSRF, logout, guards,
student5 → onboarding, изоляция кеша при смене аккаунта в том же документе,
неверные credentials и отзыв сессии через настоящий logout.

Для истечения access/refresh задаётся прошедший срок действия браузерных
cookies через Playwright; ответы 401/refresh приходят от настоящего Auth.
Это не проверяет естественное истечение 15-минутного server-side TTL:
Redis и часы backend тесты не изменяют. Отзыв серверной сессии дополнительно
проверяется повторной отправкой старых cookies после logout.

Gateway сейчас возвращает `account.roles: [role]`, а OpenAPI — `account.role`.
Auth API frontend нормализует одноэлементный массив; пустой, неизвестный или
неоднозначный набор ролей отклоняется. Контракт Auth при нормализации не меняется.

## Profile и onboarding

```bash
npm run test:e2e:real -- profile.spec.ts
```

Сценарии используют student3 для редактирования, медиа и privacy, student5 для
onboarding и отдельный browser context student2 для чтения публичной анкеты.
Не используйте эти аккаунты параллельно с прогоном. Runner выполняет тесты
последовательно; отдельные cookie jar изолируют сессии.

Fixture сохраняет анкету, privacy и байты всех исходных медиа до теста.
В `finally` останавливает UI-запросы и восстанавливает данные через настоящие
API, проверяя состояние, университетские поля и байты фотографий/резюме.
После удаления и восстановления медиа их технические ID, ключи и подписанные
URL могут измениться; исходные содержимое и порядок восстанавливаются.
Student5 после теста снова INCOMPLETE. Никаких SQL-сбросов или изменения seed нет.
Если процесс принудительно убит, `finally` выполнить невозможно: такой прерванный
прогон не гарантирует восстановление; обычные assertion failures обрабатываются.

Для `MATCHES_ONLY` нужен backend с внутренним `Match.HasActiveMatch` и
`PROFILE_MATCH_GRPC_ADDR=match:50051` (значение по умолчанию). Без checker
Profile раньше возвращал 503. Проверка не запрашивает профили и не создаёт
циклических вызовов Profile ↔ Match; отказ без мэтча скрывает анкету с 404.
HTTP OpenAPI не менялся. Тесты не создают лайки/мэтчи и не вызывают Notification.
