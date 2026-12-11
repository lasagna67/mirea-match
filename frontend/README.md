# React + TypeScript + Vite

This template provides a minimal setup to get React working in Vite with HMR and some ESLint rules.

Currently, two official plugins are available:

- [@vitejs/plugin-react](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react) uses [Oxc](https://oxc.rs)
- [@vitejs/plugin-react-swc](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react-swc) uses [SWC](https://swc.rs/)

## React Compiler

The React Compiler is not enabled on this template because of its impact on dev & build performances. To add it, see [this documentation](https://react.dev/learn/react-compiler/installation).

## Expanding the ESLint configuration

If you are developing a production application, we recommend updating the configuration to enable type-aware lint rules:

```js
export default defineConfig([
  globalIgnores(['dist']),
  {
    files: ['**/*.{ts,tsx}'],
    extends: [
      // Other configs...

      // Remove tseslint.configs.recommended and replace with this
      tseslint.configs.recommendedTypeChecked,
      // Alternatively, use this for stricter rules
      tseslint.configs.strictTypeChecked,
      // Optionally, add this for stylistic rules
      tseslint.configs.stylisticTypeChecked,

      // Other configs...
    ],
    languageOptions: {
      parserOptions: {
        project: ['./tsconfig.node.json', './tsconfig.app.json'],
        tsconfigRootDir: import.meta.dirname,
      },
      // other options...
    },
  },
])
```

You can also install [eslint-plugin-react-x](https://npmx.dev/package/eslint-plugin-react-x) and [eslint-plugin-react-dom](https://npmx.dev/package/eslint-plugin-react-dom) for React-specific lint rules:

```js
// eslint.config.js
import reactX from 'eslint-plugin-react-x'
import reactDom from 'eslint-plugin-react-dom'

export default defineConfig([
  globalIgnores(['dist']),
  {
    files: ['**/*.{ts,tsx}'],
    extends: [
      // Other configs...
      // Enable lint rules for React
      reactX.configs['recommended-typescript'],
      // Enable lint rules for React DOM
      reactDom.configs.recommended,
    ],
    languageOptions: {
      parserOptions: {
        project: ['./tsconfig.node.json', './tsconfig.app.json'],
        tsconfigRootDir: import.meta.dirname,
      },
      // other options...
    },
  },
])
```

## Тестирование

Используйте Node.js 24, указанный в `.nvmrc` и `package.json`.
Запустите `nvm use` и `npm ci`. Оба job в CI используют ту же `.nvmrc`.

React Query Devtools по умолчанию отключены. Для локальной отладки
добавьте `VITE_ENABLE_QUERY_DEVTOOLS=true` в `.env.local` и перезапустите Vite.

| Команда                 | Что запускает                                         |
| ----------------------- | ----------------------------------------------------- |
| `npm run test`          | Однократный запуск unit и integration-тестов в Vitest |
| `npm run test:watch`    | Перезапуск тестов при изменении файлов                |
| `npm run test:coverage` | Тесты и отчёты V8 в консоли и `coverage/`             |
| `npm run test:e2e`      | Playwright на desktop Chromium и в эмуляции iPhone 14 |
| `npm run test:e2e:ui`   | Интерактивный интерфейс Playwright                    |

Размещайте `*.test.ts` и `*.test.tsx` рядом с тестируемым модулем. Для
компонентов используйте React Testing Library, `user-event` и
`jest-dom`. Общий `renderWithProviders` создаёт отдельные QueryClient
и memory router. Передайте ему `routes` приложения, если сценарий
проходит через несколько страниц или проверяет защиту маршрута.

В Vitest `setupServer` подхватывает существующие MSW handlers
из `src/app/mocks/handlers`. Для проверки ошибки или тела HTTP-запроса
переопределите обработчик на один тест через `server.use(...)`.
Общий setup восстанавливает фикстуры, handlers, Zustand и хранилища
между тестами. Запрос без обработчика приводит к ошибке.

Сценарии Playwright находятся в `e2e/`. Один раз выполните
`npx playwright install chromium`. Если в Linux не хватает
системных библиотек, используйте `npx playwright install --with-deps chromium`.
Playwright поднимает локальный Vite с MSW на порту 4173. В этом режиме API
proxy отключён, а production PWA Service Worker не регистрируется.
Даты фиксируются, чтобы фильтр прошедших мероприятий не менял
результаты. HTML-отчёт находится в `playwright-report/`, трассировки
сохраняются в `test-results/` при сбоях.

В Frontend CI основной job запускает установку, аудит, TypeScript, ESLint,
Prettier, Vitest с покрытием и production build. Отдельный job устанавливает
Chromium с системными зависимостями и запускает Playwright. Оба job
публикуют отчёты как artifacts и при падении тестов. Порог покрытия пока не установлен.
