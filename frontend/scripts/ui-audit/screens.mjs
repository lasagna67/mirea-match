const event = '692eb923-518b-4b6a-9c44-71ac6727497e'
const report = '19e58f43-ff91-4e80-a166-ff22aeb8df54'
const edit = '/profile/edit'
const settings = '/profile/settings'
const eventRoute = '/events/:eventId'
const reportRoute = '/reports/:reportId'
const placeholder = 'Этот раздел ещё не подключён к серверу.'

async function focus(page, locator) {
  await locator.scrollIntoViewIfNeeded()
  await page.evaluate(
    (element) => element.scrollIntoView({ block: 'center' }),
    await locator.elementHandle(),
  )
}

export const screens = [
  [
    'login',
    'Login',
    '/login',
    'GUEST',
    { ready: (p) => p.getByRole('button', { name: 'Войти через МИРЭА' }) },
  ],
  [
    'onboarding',
    'Onboarding',
    '/onboarding',
    'ONBOARDING',
    {
      ready: (p) =>
        p.getByRole('button', {
          name: /^(Завершить заполнение|Сохранить анкету)$/,
        }),
    },
  ],
  [
    'profile',
    'Profile',
    '/profile',
    'STUDENT',
    {
      ready: (p, mode) =>
        mode === 'mock'
          ? p.getByRole('heading', { name: 'Алексей Смирнов' })
          : p.getByRole('link', { name: 'Редактировать анкету' }),
    },
  ],
  [
    'profile-edit',
    'Profile Edit',
    edit,
    'STUDENT',
    {
      ready: (p) => p.getByRole('textbox', { name: 'О себе' }),
      measure: async (p) => ({
        bioLength: [...(await p.getByRole('textbox', { name: 'О себе' }).inputValue())].length,
      }),
    },
  ],
  [
    'settings',
    'Settings',
    settings,
    'STUDENT',
    { ready: (p) => p.getByRole('heading', { name: 'Приватность' }) },
  ],
  [
    'public-profile',
    'Public Profile',
    '/search/:userId',
    'STUDENT',
    {
      ids: ['267c3894-75c8-5bb3-bda8-3b6f4d519f1b', 'PUBLIC_USER_ID'],
      ready: (p) => p.getByRole('button', { name: 'Пожаловаться на пользователя' }),
    },
  ],
  [
    'events',
    'Events',
    '/events',
    'STUDENT',
    {
      ready: (p, mode) =>
        mode === 'mock'
          ? p.getByRole('link', { name: /Хакатон МИРЭА/ })
          : p
              .locator('a[href^="/events/"]')
              .first()
              .or(p.getByRole('heading', { name: 'Мероприятий пока нет' })),
      measure: async (p) => ({ listedEvents: await p.locator('a[href^="/events/"]').count() }),
    },
  ],
  [
    'event-calendar',
    'Event Calendar',
    '/events?view=calendar',
    'STUDENT',
    {
      ready: (p, mode) =>
        mode === 'mock'
          ? p.getByText('Хакатон МИРЭА', { exact: true }).first()
          : p.getByRole('button', { name: 'Следующий месяц' }),
    },
  ],
  [
    'event-details',
    'Event Details',
    eventRoute,
    'STUDENT',
    {
      ids: [event, 'EVENT_ID'],
      ready: (p) => p.getByRole('heading', { name: 'О мероприятии' }),
    },
  ],
  [
    'event-create',
    'Event Create',
    '/events/create',
    'TEACHER',
    {
      mockRole: 'ADMIN',
      limitation: 'Создание мероприятия в Mock доступно ADMIN. Снимок Real сделан под TEACHER.',
      ready: (p) => p.getByRole('textbox', { name: 'Название мероприятия' }),
    },
  ],
  [
    'event-edit',
    'Event Edit',
    eventRoute + '/edit',
    'ADMIN',
    {
      ids: [event, 'ADMIN_EVENT_ID'],
      ready: (p) => p.getByRole('textbox', { name: 'Название мероприятия' }),
    },
  ],
  [
    'event-members',
    'Event Members',
    eventRoute,
    'STUDENT',
    {
      ids: [event, 'EVENT_ID'],
      action: (p) => focus(p, p.getByRole('heading', { name: 'Участники в Matcher' })),
      limitation:
        'Участники встроены в страницу мероприятия. В Mock показан предпросмотр участников, в Real список зависит от прав и данных Gateway.',
    },
  ],
  [
    'moderation',
    'Moderation Dashboard',
    '/reports',
    'ADMIN',
    {
      ready: (p) => p.getByLabel('Фильтр по статусу'),
      measure: async (p) => ({ listedReports: await p.locator('a[href^="/reports/"]').count() }),
    },
  ],
  [
    'report-details',
    'Report Details',
    reportRoute,
    'ADMIN',
    {
      ids: [report, 'REPORT_ID'],
      ready: (p) =>
        p
          .getByRole('region', { name: 'Информация о жалобе' })
          .getByText('ID жалобы', { exact: true }),
      async measure(p) {
        const region = p.getByRole('region', { name: 'Информация о жалобе' })
        const statuses = [
          ['Новая', 'OPEN'],
          ['На рассмотрении', 'IN_REVIEW'],
          ['Рассмотрена', 'RESOLVED'],
          ['Отклонена', 'DISMISSED'],
        ]
        for (const [label, status] of statuses) {
          if (await region.getByText(label, { exact: true }).isVisible())
            return { reportStatus: status }
        }
        return {}
      },
    },
  ],
  [
    'discovery',
    'Discovery',
    '/search',
    'STUDENT',
    { ready: (p) => p.getByRole('group', { name: 'Режим поиска' }), placeholder },
  ],
  [
    'discovery-filters',
    'Discovery Filters',
    '/search/filters',
    'STUDENT',
    { ready: (p) => p.getByRole('button', { name: 'Применить' }), placeholder },
  ],
  [
    'matches',
    'Matches',
    '/matches',
    'STUDENT',
    { ready: (p) => p.getByRole('heading', { name: 'Подтверждённые мэтчи' }), placeholder },
  ],
  [
    'chat-list',
    'Chat List',
    '/chats',
    'STUDENT',
    { ready: (p) => p.getByRole('link', { name: /Александр Иванов/ }), placeholder },
  ],
  [
    'chat-details',
    'Chat Details',
    '/chats/:chatId',
    'STUDENT',
    {
      ids: ['88266dd2-db4f-5e07-9d29-1ecfaf5500fa'],
      ready: (p) =>
        p
          .getByRole('main')
          .getByText('Привет! Собираешься на хакатон?')
          .filter({ visible: true })
          .last(),
      placeholder,
    },
  ],
  [
    'notifications',
    'Notifications',
    settings,
    'STUDENT',
    {
      action: (p) => focus(p, p.getByRole('heading', { name: 'Уведомления' })),
      unavailable: { real: 'В Real настройках нет раздела уведомлений.' },
    },
  ],
  [
    'tags',
    'Выбор тегов',
    edit,
    'STUDENT',
    {
      action: (p, mode) =>
        focus(
          p,
          mode === 'mock'
            ? p.getByRole('group', { name: 'Интересы' })
            : p.getByLabel('Поиск · Теги'),
        ),
    },
  ],
  [
    'goals',
    'Выбор целей',
    edit,
    'STUDENT',
    {
      action: (p, mode) =>
        focus(
          p,
          mode === 'mock' ? p.getByRole('group', { name: 'Цели' }) : p.getByLabel('Поиск · Цели'),
        ),
    },
  ],
  [
    'avatar-upload',
    'Загрузка аватара',
    edit,
    'STUDENT',
    {
      async action(p, mode) {
        const field =
          mode === 'mock' ? p.getByLabel('Добавить фотографии') : p.locator('input[type=file]')
        await field.setInputFiles('public/Scream.jpg')
        await focus(
          p,
          p.getByRole('img', { name: mode === 'mock' ? 'Фото 2' : 'Предпросмотр фотографии' }),
        )
      },
      limitation:
        'Mock показывает добавление фото в черновик анкеты. Real показывает предпросмотр аватара перед загрузкой.',
    },
  ],
  [
    'report-user',
    'Отправка жалобы',
    '/search/:userId',
    'STUDENT',
    {
      ids: ['267c3894-75c8-5bb3-bda8-3b6f4d519f1b', 'PUBLIC_USER_ID'],
      async action(p) {
        await p.getByRole('button', { name: 'Пожаловаться на пользователя' }).click()
        await p.getByRole('dialog', { name: 'Жалоба на пользователя' }).waitFor()
      },
    },
  ],
  [
    'avatar-delete',
    'Подтверждение удаления аватара',
    edit,
    'STUDENT',
    {
      unavailable: { mock: 'Mock удаляет фото из черновика анкеты без подтверждения.' },
      async action(p) {
        await p.getByRole('button', { name: 'Удалить фотографию' }).click()
        await p.getByText('Удалить фотографию профиля?').waitFor()
      },
    },
  ],
  [
    'report-status',
    'Подтверждение изменения статуса жалобы',
    reportRoute,
    'ADMIN',
    {
      ids: [report, 'REPORT_ID'],
      unavailable: {
        mock: 'Нативный window.confirm находится за пределами страницы и не попадает в PNG Playwright.',
        real: 'Нативный window.confirm находится за пределами страницы и не попадает в PNG Playwright.',
      },
    },
  ],
  [
    'match-success',
    'Match Success',
    '/matches/:matchId/success',
    'STUDENT',
    {
      ids: ['3fbb0a72-0a4d-5d1a-8c8e-4bdad34cb4ef'],
      ready: (p) => p.getByRole('heading', { name: 'У вас мэтч!' }),
      action: (p) =>
        p.waitForFunction(() => {
          const heading = [...document.querySelectorAll('h1')].find(
            (item) => item.textContent === 'У вас мэтч!',
          )
          const section = heading?.closest('section')
          return section && getComputedStyle(section).opacity === '1'
        }),
      placeholder,
    },
  ],
  [
    'not-found',
    'Not Found',
    '/ui-audit-not-found',
    'GUEST',
    { ready: (p) => p.getByRole('heading', { name: 'Страница не найдена' }) },
  ],
].map(([slug, name, route, role, options], index) => ({
  directory: `${String(index + 1).padStart(2, '0')}-${slug}`,
  slug,
  name,
  route,
  role,
  ...options,
}))

// Use the same MSW modules the application loaded. Each browser context owns its fixture state.
export async function seedMock(page, role) {
  await page.evaluate(
    async ({ role, event, report }) => {
      const { mockProfiles } = await import('/src/app/mocks/data/profiles.ts')
      if (role === 'ONBOARDING') {
        Object.assign(mockProfiles.student, {
          bio: '',
          photos: [],
          interests: [],
          skills: [],
          goals: [],
        })
      }
      const { mockEvents } = await import('/src/app/mocks/data/events.ts')
      Object.assign(
        mockEvents.items.find((item) => item.eventId === event),
        {
          organizer: {
            userId: mockProfiles.admin.userId,
            displayName: 'Мария Орлова',
            avatarUrl: null,
          },
          memberPreviews: [
            {
              userId: mockProfiles.student.userId,
              displayName: 'Алексей Смирнов',
              avatarUrl: null,
            },
            { userId: mockProfiles.teacher.userId, displayName: 'Андрей Волков', avatarUrl: null },
          ],
        },
      )
      const { mockReports } = await import('/src/app/mocks/data/reports.ts')
      mockReports.set(report, {
        reportId: report,
        reporterUserId: mockProfiles.student.userId,
        targetUserId: mockProfiles.teacher.userId,
        reasonCode: 'spam',
        description: 'Синтетическая жалоба для визуального аудита.',
        status: 'IN_REVIEW',
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString(),
      })
    },
    { role, event, report },
  )
}

const catalogStates = [
  ['empty', 'Справочник: пустой выбор', async () => {}],
  [
    'multiple',
    'Справочник: несколько значений',
    async (_page, group) => {
      for (let count = 0; count < 2; count++) {
        await group.locator('[data-catalog-results] button').first().click()
      }
      await group.locator('[data-catalog-selected] button').nth(1).waitFor()
    },
  ],
  [
    'search',
    'Справочник: поиск',
    async (page, group) => {
      const title = await group.locator('[data-catalog-results] button').first().innerText()
      await group.getByRole('textbox').fill(title)
      await Promise.all([
        page.waitForResponse(
          (response) =>
            new URL(response.url()).searchParams.get('q') === title &&
            new URL(response.url()).pathname === '/api/v1/goals' &&
            response.ok(),
        ),
        group.getByRole('button', { name: 'Найти', exact: true }).click(),
      ])
      await group
        .locator('[data-catalog-results]')
        .getByRole('button', { name: title, exact: true })
        .waitFor()
    },
  ],
  [
    'create',
    'Справочник: подготовка создания',
    async (_page, group) => {
      await group.getByRole('textbox').fill('Найти команду для учебного проекта')
    },
  ],
  [
    'limit',
    'Справочник: достигнутый лимит',
    async (_page, group) => {
      for (let count = 0; count < 3; count++) {
        const first = group.locator('[data-catalog-results] button').first()
        if (!(await first.count())) await group.getByRole('button', { name: 'Ещё' }).click()
        await first.click()
      }
      await group.getByText('Достигнут лимит выбора').waitFor()
    },
  ],
]

export const authCatalogScreens = catalogStates.map(([id, name, setState]) => ({
  directory: `catalog-${id}`,
  slug: `catalog-${id}`,
  name,
  route: '/onboarding',
  role: 'ONBOARDING',
  unavailable: { mock: 'Снимок состояния серверного CatalogPicker.' },
  ready: (page) => page.locator('[data-catalog="goals"]').getByRole('textbox'),
  async action(page) {
    const group = page.locator('[data-catalog="goals"]')
    await group.locator('[data-catalog-results] button').first().waitFor()
    await setState(page, group)
    await focus(page, group.getByRole('textbox'))
  },
}))
