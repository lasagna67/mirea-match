# Real Auth E2E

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
неоднозначный набор ролей отклоняется. Backend/OpenAPI не изменяются.
