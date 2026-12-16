import { act, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'

import { authFailure, testAuthHandlers, testSession } from '@/app/mocks/handlers/auth'
import {
  profileFailure,
  testGoal,
  testOwnProfileHandlers,
  testInterest,
  testTag,
} from '@/app/mocks/handlers/own-profile'
import { reportKeys } from '@/entities/report'
import { queryClient, registerSessionRecovery } from '@/shared/api'
import * as routing from '@/shared/api/routing'
import { realSessionRecovery, syncSessionAccount, useSessionStore } from '@/entities/session'

import { renderWithProviders } from '../testing/render-with-providers'
import { server } from '../testing/server'
import { realRoutes } from './real-routes'

import type { components } from '@/shared/api'

vi.mock('@/shared/config/env', async (importOriginal) => {
  const { resolveApiMode } = await importOriginal<typeof import('@/shared/config/env')>()
  const apiMode = resolveApiMode(false, 'mock')
  return { env: { apiUrl: '/api/v1', apiMode, enableMocks: false } }
})

let unregister: () => void

beforeEach(() => {
  vi.spyOn(routing, 'usesMockApi').mockReturnValue(false)
  unregister = registerSessionRecovery(realSessionRecovery)
  server.use(
    http.get('/api/v1/chats', () => HttpResponse.json({ items: [], nextCursor: null })),
    http.get('/api/v1/notifications', () =>
      HttpResponse.json({ items: [], nextCursor: null, unreadCount: 0 }),
    ),
  )
})

afterEach(() => {
  unregister()
  useSessionStore.setState(useSessionStore.getInitialState(), true)
})

function open(path: string) {
  return renderWithProviders(null, { routes: realRoutes, path })
}

it('hides private pages during bootstrap and redirects anonymous users to the real form', async () => {
  server.use(...testAuthHandlers())
  const { router } = open('/profile')
  expect(screen.queryByRole('heading', { name: 'Профиль' })).not.toBeInTheDocument()
  expect(await screen.findByLabelText('Университетская почта')).toHaveAttribute(
    'autocomplete',
    'email',
  )
  expect(screen.getByLabelText('Пароль')).toHaveAttribute('autocomplete', 'current-password')
  expect(router.state.location.pathname).toBe('/login')
  expect(screen.queryByLabelText('Демоаккаунт')).not.toBeInTheDocument()
})

it('validates, reveals the password and handles invalid credentials and rate limits', async () => {
  server.use(...testAuthHandlers())
  const { user } = open('/login')
  const email = await screen.findByLabelText('Университетская почта')
  const password = screen.getByLabelText('Пароль')
  await user.click(screen.getByRole('button', { name: 'Войти через МИРЭА' }))
  expect(email).toHaveFocus()
  expect(email).toHaveAttribute('aria-invalid', 'true')
  expect(password).toHaveAttribute('aria-invalid', 'true')

  await user.type(email, testSession.account.email)
  await user.type(password, 'wrong')
  await user.click(screen.getByRole('button', { name: 'Показать пароль' }))
  expect(password).toHaveAttribute('type', 'text')
  await user.click(screen.getByRole('button', { name: 'Скрыть пароль' }))
  expect(password).toHaveAttribute('type', 'password')
  await user.click(screen.getByRole('button', { name: 'Войти через МИРЭА' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Неверный email или пароль.')

  server.use(http.post('/api/v1/auth/login', () => authFailure(429)))
  await user.click(screen.getByRole('button', { name: 'Войти через МИРЭА' }))
  await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('Слишком много попыток'))
})

it('shows loading and prevents duplicate submit, then enters the role returned by the server', async () => {
  let release!: () => void
  const pause = new Promise<void>((resolve) => (release = resolve))
  const login = vi.fn(async () => {
    await pause
    return HttpResponse.json(testSession)
  })
  server.use(http.post('/api/v1/auth/login', login), ...testAuthHandlers())

  const { user, router } = open('/login')
  await user.type(await screen.findByLabelText('Университетская почта'), testSession.account.email)
  await user.type(screen.getByLabelText('Пароль'), 'test-only')
  const submit = screen.getByRole('button', { name: 'Войти через МИРЭА' })
  const form = submit.closest('form')!
  fireEvent.submit(form)
  fireEvent.submit(form)
  expect(submit).toBeDisabled()
  await waitFor(() => expect(login).toHaveBeenCalledTimes(1))
  release()

  expect(await screen.findByRole('heading', { name: 'Поиск' })).toBeVisible()
  expect(router.state.location.pathname).toBe('/search')
})

it.each([503, 'network'] as const)(
  'shows temporary unavailability on %s and retries',
  async (failure) => {
    const first = failure === 'network' ? HttpResponse.error() : authFailure(failure)
    const me = vi
      .fn()
      .mockReturnValueOnce(first)
      .mockImplementation(() => HttpResponse.json(testSession))
    const refresh = vi.fn(() => authFailure(401))
    server.use(http.get('/api/v1/me', me), http.post('/api/v1/auth/refresh', refresh))
    const { user } = open('/login')

    expect(await screen.findByRole('heading', { name: 'Сервис временно недоступен' })).toBeVisible()
    expect(screen.queryByLabelText('Университетская почта')).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Повторить' }))
    expect(await screen.findByRole('heading', { name: 'Поиск' })).toBeVisible()
    expect(refresh).not.toHaveBeenCalled()
  },
)

it('takes incomplete profiles to the real onboarding form', async () => {
  server.use(
    ...testAuthHandlers({
      ...testSession,
      account: { ...testSession.account, profileState: 'INCOMPLETE' },
    }),
  )
  server.use(...testOwnProfileHandlers(testSession.account.userId).handlers)
  const { router } = open('/search')
  expect(await screen.findByRole('heading', { name: 'Расскажи о себе' })).toBeVisible()
  expect(router.state.location.pathname).toBe('/onboarding')
  expect(await screen.findByRole('button', { name: 'Завершить заполнение' })).toBeVisible()
})

it('keeps logout accessible from an incomplete account when the Gateway rejects it', async () => {
  server.use(
    http.post('/api/v1/auth/logout', () => authFailure(503)),
    ...testAuthHandlers({
      ...testSession,
      account: { ...testSession.account, profileState: 'INCOMPLETE' },
    }),
  )
  server.use(...testOwnProfileHandlers(testSession.account.userId).handlers)
  const { router, user } = open('/search')
  await screen.findByRole('heading', { name: 'Расскажи о себе' })
  expect(screen.queryByLabelText('Меню аккаунта')).not.toBeInTheDocument()
  await user.click(screen.getByRole('link', { name: /^Профиль$/ }))
  await user.click(await screen.findByRole('link', { name: 'Настройки' }))
  const logout = await screen.findByRole('button', { name: 'Выйти из аккаунта' })
  await user.click(logout)
  expect(await screen.findByText('Сервер не подтвердил выход. Повторите попытку.')).toBeVisible()
  expect(logout).toBeEnabled()
  expect(router.state.location.pathname).toBe('/profile/settings')
})

it('shows catalog request errors and retries without losing the onboarding draft', async () => {
  const account = { ...testSession.account, profileState: 'INCOMPLETE' } as const
  let failed = false
  server.use(
    ...testAuthHandlers({ ...testSession, account }),
    http.get('/api/v1/tags', ({ request }) => {
      if (new URL(request.url).searchParams.get('type') === 'SKILL' && !failed) {
        failed = true
        return profileFailure(503)
      }
    }),
    ...testOwnProfileHandlers(account.userId).handlers,
  )
  const { user } = open('/onboarding')
  const tags = within(await screen.findByRole('group', { name: /^Hard skills/ }))
  const field = screen.getByLabelText('О себе', { exact: true })
  await user.type(field, 'Ищу команду.')
  expect(await tags.findByRole('alert')).toBeVisible()
  await user.click(tags.getByRole('button', { name: 'Повторить' }))
  expect(await tags.findByRole('button', { name: testTag.title })).toBeVisible()
  expect(field).toHaveValue('Ищу команду.')
  expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '25')
})

const roleCases: [components['schemas']['Role'], string, string][] = [
  ['STUDENT', '/reports', 'Доступ запрещён'],
  ['STUDENT', '/events/create', 'Доступ запрещён'],
  ['TEACHER', '/reports', 'Доступ запрещён'],
  ['TEACHER', '/events/create', 'Новое мероприятие'],
  ['ADMIN', '/reports', 'Модерация жалоб'],
  ['ADMIN', '/events/synthetic/edit', 'Редактирование'],
]

it.each(roleCases)('applies %s permissions on %s', async (role, path, heading) => {
  server.use(
    ...testAuthHandlers({
      ...testSession,
      account: { ...testSession.account, role, profileState: 'INCOMPLETE' },
    }),
  )
  if (role === 'ADMIN' && path === '/reports') {
    server.use(
      http.get('/api/v1/admin/reports', () => HttpResponse.json({ items: [], nextCursor: null })),
    )
  }
  open(path)
  expect(await screen.findByRole('heading', { name: heading })).toBeVisible()
})

it('reports failed logout, then returns to login after the server confirms the retry', async () => {
  server.use(
    http.post('/api/v1/auth/logout', () => authFailure(503)),
    ...testAuthHandlers(testSession),
    ...testOwnProfileHandlers(testSession.account.userId).handlers,
  )
  // Match production: session boundaries cancel queries on the shared client.
  const { user, router } = renderWithProviders(null, {
    routes: realRoutes,
    path: '/profile',
    queryClient,
  })
  await user.click(await screen.findByRole('link', { name: 'Настройки' }))
  await user.click(await screen.findByRole('button', { name: 'Выйти из аккаунта' }))
  expect(await screen.findByText('Сервер не подтвердил выход. Повторите попытку.')).toBeVisible()
  expect(screen.queryByText('canceled')).not.toBeInTheDocument()
  expect(useSessionStore.getState()).toMatchObject({
    status: 'authenticated',
    account: testSession.account,
    loggingOut: false,
  })
  expect(router.state.location.pathname).toBe('/profile/settings')
  server.use(http.post('/api/v1/auth/logout', () => new HttpResponse(null, { status: 204 })))
  await user.click(screen.getByRole('button', { name: 'Выйти из аккаунта' }))
  expect(await screen.findByLabelText('Университетская почта')).toBeVisible()
  expect(router.state.location.pathname).toBe('/login')
})

it('recovers a login that set cookies while Profile was unavailable', async () => {
  let meStatus = 401
  const refresh = vi.fn(() => authFailure(401))
  server.use(
    http.get('/api/v1/me', () =>
      meStatus === 200 ? HttpResponse.json(testSession) : authFailure(meStatus),
    ),
    http.post('/api/v1/auth/refresh', refresh),
    http.post('/api/v1/auth/login', () => {
      meStatus = 503
      return authFailure(503)
    }),
  )
  const { user } = open('/login')
  await user.type(await screen.findByLabelText('Университетская почта'), testSession.account.email)
  await user.type(screen.getByLabelText('Пароль'), 'test-only')
  await user.click(screen.getByRole('button', { name: 'Войти через МИРЭА' }))
  expect(await screen.findByRole('heading', { name: 'Сервис временно недоступен' })).toBeVisible()

  meStatus = 200
  await user.click(screen.getByRole('button', { name: 'Повторить' }))
  expect(await screen.findByRole('heading', { name: 'Поиск' })).toBeVisible()
  expect(refresh).toHaveBeenCalledTimes(1)
})

it('preserves form values after write errors and retries /me without resending the profile', async () => {
  const fixture = testOwnProfileHandlers(testSession.account.userId, undefined, [
    { id: testSession.account.userId, url: '/Scream.jpg', position: 1 },
  ])
  let sessionUnavailable = false
  let putRequests = 0
  server.use(
    http.get('/api/v1/me', () =>
      sessionUnavailable
        ? authFailure(503)
        : HttpResponse.json({
            ...testSession,
            account: { ...testSession.account, profileState: fixture.profile.state },
          }),
    ),
    http.put('/api/v1/me/profile', async ({ request }) => {
      putRequests++
      expect(request.headers.get('x-csrf-token')).toBe(testSession.csrfToken)
      expect(request.headers.has('x-demo-role')).toBe(false)
      if (putRequests === 1)
        return profileFailure(422, [
          { field: 'bio', code: 'INVALID', message: 'Уточните описание.' },
        ])
      expect(await request.clone().json()).toEqual({
        bio: 'Ищу команду.',
        telegram: null,
        portfolioUrl: null,
        tagIds: [testInterest.id, testTag.id],
        goalIds: [testGoal.id],
      })
      sessionUnavailable = true
    }),
    ...fixture.handlers,
  )
  const { user, router } = open('/onboarding')
  const submit = await screen.findByRole('button', { name: 'Завершить заполнение' })
  expect(submit).toBeDisabled()
  expect(screen.getByLabelText('Имя')).toHaveAttribute('readonly')
  expect(screen.getByLabelText('Имя')).toHaveValue('Анна')
  await user.type(screen.getByLabelText('О себе'), 'Ищу команду.')
  expect(screen.queryByLabelText('Пол')).toBeNull()
  await user.click(await screen.findByRole('button', { name: testInterest.title }))
  await user.click(await screen.findByRole('button', { name: testTag.title }))
  await user.click(await screen.findByRole('button', { name: testGoal.title }))
  await user.click(submit)
  expect(await screen.findByText('Уточните описание.')).toBeVisible()
  expect(screen.getByLabelText('О себе')).toHaveValue('Ищу команду.')
  await user.click(submit)
  expect(await screen.findByText(/Анкета сохранена. Не удалось проверить/)).toBeVisible()
  expect(router.state.location.pathname).toBe('/onboarding')
  sessionUnavailable = false
  await user.click(screen.getByRole('button', { name: 'Проверить сессию' }))
  expect(await screen.findByRole('heading', { name: 'Поиск' })).toBeVisible()
  expect(putRequests).toBe(2)
  expect(useSessionStore.getState().account?.profileState).toBe('COMPLETE')
})

it('searches and loads the next catalog page using its opaque cursor', async () => {
  const fixture = testOwnProfileHandlers(testSession.account.userId, {
    userId: testSession.account.userId,
    state: 'COMPLETE',
    firstName: 'Анна',
    lastName: 'Петрова',
    course: 2,
    institute: 'ИИТ',
    academicGroup: 'ИКБО-10-25',
    privacy: { discoveryEnabled: true, showAcademicGroup: false, profileAccess: 'MATCHES_ONLY' },
  })
  const second = { ...testTag, id: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc94', title: 'Go RPC' }
  const firstBatch = Array.from({ length: 11 }, (_, index) => ({
    ...testTag,
    id: `cbd8e3dc-22a3-4f48-a0b5-${String(index).padStart(12, '0')}`,
    title: `Go ${index}`,
  }))
  const cursor = 'a-next-cursor'
  let release: (() => void) | undefined
  const pause = new Promise<void>((resolve) => (release = resolve))
  server.use(
    ...testAuthHandlers(testSession),
    http.get('/api/v1/tags', async ({ request }) => {
      const params = new URL(request.url).searchParams
      if (params.get('type') === 'INTEREST')
        return HttpResponse.json({ items: [testInterest], nextCursor: null })
      if (!params.has('type'))
        return HttpResponse.json({ items: [testInterest, testTag, second], nextCursor: null })
      expect(params.get('type')).toBe('SKILL')
      expect(params.get('limit')).toBe('20')
      if (!params.has('q')) {
        expect(params.has('cursor')).toBe(false)
        return HttpResponse.json({ items: [testTag], nextCursor: null })
      }
      expect(params.get('q')).toBe('Go')
      if (!params.has('cursor')) return HttpResponse.json({ items: firstBatch, nextCursor: cursor })
      expect(params.get('cursor')).toBe(cursor)
      await pause
      return HttpResponse.json({ items: [firstBatch[0], second], nextCursor: null })
    }),
    ...fixture.handlers,
  )
  const { user } = open('/profile/edit')
  await screen.findByRole('button', { name: /^Go$/ })
  await user.type(screen.getByLabelText('Поиск · Hard skills'), 'Go{Enter}')
  const picker = within(screen.getByRole('group', { name: 'Hard skills (0/10)' }))
  await picker.findByRole('button', { name: 'Go 0' })
  const refresh = picker.getByRole('button', { name: 'Следующие варианты' })
  await user.click(refresh)
  try {
    await waitFor(() => expect(refresh).toBeDisabled())
    expect(picker.getByRole('button', { name: 'Go 0' })).toBeVisible()
    expect(picker.queryByRole('button', { name: 'Go 10' })).not.toBeInTheDocument()
  } finally {
    release?.()
  }
  expect(await picker.findByRole('button', { name: 'Go RPC' })).toBeVisible()
  expect(picker.queryByRole('button', { name: 'Go 0' })).not.toBeInTheDocument()
  await user.click(refresh)
  expect(picker.getByRole('button', { name: 'Go 0' })).toBeVisible()
  expect(picker.queryByRole('button', { name: 'Go RPC' })).not.toBeInTheDocument()
  await user.click(refresh)
  await user.click(picker.getByRole('button', { name: 'Go RPC' }))
  expect(screen.getByRole('button', { name: 'Убрать Go RPC' })).toBeVisible()
})

it('replaces the onboarding goal batch and keeps selected goals visible', async () => {
  const account = { ...testSession.account, profileState: 'INCOMPLETE' } as const
  const goals = Array.from({ length: 12 }, (_, index) => ({
    ...testGoal,
    id: `cbd8e3dc-22a3-4f48-a0b5-${String(index).padStart(12, '0')}`,
    title: `Цель ${index}`,
  }))
  server.use(
    ...testAuthHandlers({ ...testSession, account }),
    http.get('/api/v1/goals', () => HttpResponse.json({ items: goals, nextCursor: null })),
    ...testOwnProfileHandlers(account.userId).handlers,
  )

  const { user } = open('/onboarding')
  const group = within(await screen.findByRole('group', { name: /^Цели/ }))
  await user.click(await group.findByRole('button', { name: 'Цель 0' }))
  expect(group.getAllByRole('button', { name: /^Цель / })).toHaveLength(10)
  await user.click(group.getByRole('button', { name: 'Следующие варианты' }))
  expect(group.getAllByRole('button', { name: /^Цель / })).toHaveLength(1)
  expect(group.getByRole('button', { name: 'Цель 11' })).toBeVisible()
  expect(group.getByRole('button', { name: 'Убрать Цель 0' })).toBeVisible()
  await user.click(group.getByRole('button', { name: 'Следующие варианты' }))
  expect(group.getByRole('button', { name: 'Цель 1' })).toBeVisible()
  expect(group.queryByRole('button', { name: 'Цель 11' })).not.toBeInTheDocument()
})

it('preserves partial onboarding after a 401 and uses the rotated CSRF only on manual retry', async () => {
  const session = {
    ...testSession,
    account: { ...testSession.account, profileState: 'INCOMPLETE' as const },
  }
  const fixture = testOwnProfileHandlers(session.account.userId, {
    userId: session.account.userId,
    state: 'INCOMPLETE',
    firstName: 'Анна',
    lastName: 'Петрова',
    course: 2,
    institute: 'ИИТ',
    photos: [{ id: session.account.userId, position: 1, url: '/Scream.jpg' }],
    tagIds: [testTag.id, testInterest.id],
    privacy: { discoveryEnabled: true, showAcademicGroup: false, profileAccess: 'MATCHES_ONLY' },
  })
  let patches = 0
  server.use(
    ...testAuthHandlers(session),
    http.patch('/api/v1/me/profile', async ({ request }) => {
      patches++
      expect(await request.clone().json()).toEqual({ bio: 'Хочу найти команду.' })
      if (patches === 1) return profileFailure(401)
      expect(request.headers.get('x-csrf-token')).toBe('test-csrf-rotated')
    }),
    ...fixture.handlers,
  )
  const { user, router } = open('/onboarding')
  expect(await screen.findByLabelText('Имя')).toHaveValue('Анна')
  await user.type(screen.getByLabelText('О себе'), 'Хочу найти команду.')
  await user.click(screen.getByRole('button', { name: 'Завершить заполнение' }))
  expect(await screen.findByText('Повторите сохранение после обновления сессии.')).toBeVisible()
  expect(patches).toBe(1)
  expect(screen.getByLabelText('О себе')).toHaveValue('Хочу найти команду.')

  await user.click(screen.getByRole('button', { name: 'Завершить заполнение' }))
  expect(await screen.findByText(/Сервер считает её незаполненной/)).toBeVisible()
  expect(patches).toBe(2)
  expect(router.state.location.pathname).toBe('/onboarding')
})

const eventPath = '/events/44dcef0d-4987-4a14-9cbe-74fcf3dc34be'
const eventFixture = {
  eventId: eventPath.slice('/events/'.length),
  title: 'Встреча сообщества',
  description: 'Полное описание',
  isTag: false,
  updatedAt: '2027-01-01T00:00:00Z',
  date: '2099-12-10',
  organizer: { userId: testSession.account.userId, displayName: 'Организатор' },
  memberCount: 0,
  joined: false,
} satisfies components['schemas']['EventDetail']

it('keeps the create key across a lost response and rejects duplicate submits', async () => {
  const keys: (string | null)[] = []
  const bodies: unknown[] = []
  let finish: (() => void) | undefined
  const pause = new Promise<void>((resolve) => (finish = resolve))
  server.use(
    ...testAuthHandlers({
      ...testSession,
      account: { ...testSession.account, role: 'TEACHER' },
    }),
    http.post('/api/v1/events', async ({ request }) => {
      keys.push(request.headers.get('Idempotency-Key'))
      bodies.push(await request.json())
      expect(request.headers.get('X-Demo-Role')).toBeNull()
      expect(request.headers.get('X-CSRF-Token')).toBe(testSession.csrfToken)
      if (keys.length === 1) {
        await pause
        return HttpResponse.error()
      }
      return HttpResponse.json(eventFixture, { status: 201 })
    }),
    http.get('/api/v1/tags', () => HttpResponse.json({ items: [], nextCursor: null })),
    http.get('/api/v1' + eventPath, () => HttpResponse.json(eventFixture)),
    http.get('/api/v1' + eventPath + '/members', () =>
      HttpResponse.json({ items: [], nextCursor: null }),
    ),
  )
  const { user, router, queryClient } = open('/events/create')
  const createdKey = ['events', testSession.account.userId, 'list', { relation: 'created' }]
  const commonKey = ['events', null, 'list', {}]
  queryClient.setQueryData(createdKey, { pages: [] })
  queryClient.setQueryData(commonKey, { pages: [] })
  const submit = await screen.findByRole('button', { name: 'Опубликовать мероприятие' })
  await user.click(submit)
  expect(screen.getByLabelText('Название мероприятия')).toHaveAttribute('aria-invalid', 'true')
  expect(keys).toEqual([])

  fireEvent.change(screen.getByLabelText('Название мероприятия'), {
    target: { value: eventFixture.title },
  })
  fireEvent.change(screen.getByLabelText('Описание'), {
    target: { value: eventFixture.description },
  })
  fireEvent.change(screen.getByLabelText('Дата мероприятия'), {
    target: { value: eventFixture.date },
  })
  const form = submit.closest('form')!
  fireEvent.submit(form)
  fireEvent.submit(form)
  await waitFor(() => expect(bodies).toHaveLength(1))
  expect(submit).toBeDisabled()
  finish?.()
  await screen.findByRole('alert')
  expect(screen.getByLabelText('Название мероприятия')).toHaveValue(eventFixture.title)
  await user.click(screen.getByRole('button', { name: 'Опубликовать мероприятие' }))
  await screen.findByRole('heading', { name: eventFixture.title })

  expect(router.state.location.pathname).toBe(eventPath)
  expect(queryClient.getQueryState(createdKey)?.isInvalidated).toBe(true)
  expect(queryClient.getQueryState(commonKey)?.isInvalidated).toBe(true)
  expect(keys).toEqual([expect.stringMatching(/^[a-f0-9-]{36}$/), keys[0]])
  expect(bodies).toEqual(
    Array(2).fill({
      title: eventFixture.title,
      description: eventFixture.description,
      date: eventFixture.date,
      isTag: false,
      tagIds: [],
    }),
  )
})

it.each(['create', 'edit'] as const)(
  'searches event tags across the catalog and keeps selections visible in %s mode',
  async (mode) => {
    const tags = Array.from({ length: 22 }, (_, index) => ({
      ...testTag,
      id: `cbd8e3dc-22a3-4f48-a0b5-${String(index + 1).padStart(12, '0')}`,
      title: `Тег ${index + 1}`,
    }))
    let release: (() => void) | undefined
    const pause = new Promise<void>((resolve) => (release = resolve))
    server.use(
      ...testAuthHandlers({ ...testSession, account: { ...testSession.account, role: 'ADMIN' } }),
      http.get('/api/v1' + eventPath, () =>
        HttpResponse.json({ ...eventFixture, tags: [tags[21]] }),
      ),
      http.get('/api/v1/tags', async ({ request }) => {
        if (new URL(request.url).searchParams.get('q') === 'Тег 21') {
          await pause
          return HttpResponse.json({ items: [tags[20]], nextCursor: null })
        }
        return HttpResponse.json({ items: tags.slice(0, 20), nextCursor: 'next-page' })
      }),
    )

    const { user } = open(mode === 'create' ? '/events/create' : eventPath + '/edit')
    const picker = within(await screen.findByRole('group', { name: /Связанные теги/ }))
    const first = await picker.findByRole('button', { name: 'Тег 1' })
    expect(picker.getByRole('button', { name: 'Тег 10' })).toBeVisible()
    expect(picker.queryByRole('button', { name: 'Тег 11' })).not.toBeInTheDocument()
    if (mode === 'edit') expect(picker.getByRole('button', { name: 'Убрать Тег 22' })).toBeVisible()

    await user.click(first)
    expect(picker.getByRole('button', { name: 'Тег 11' })).toBeVisible()
    const search = picker.getByRole('textbox', { name: 'Поиск · Связанные теги' })
    await user.type(search, 'Тег 21{Enter}')
    try {
      expect(await picker.findByRole('status')).toHaveTextContent('Загрузка справочника')
      expect(picker.getByRole('button', { name: 'Тег 2' })).toBeVisible()
    } finally {
      release?.()
    }

    const result = await picker.findByRole('button', { name: 'Тег 21' })
    expect(picker.queryByRole('button', { name: 'Следующие варианты' })).not.toBeInTheDocument()
    await user.click(result)
    expect(picker.queryByRole('button', { name: 'Тег 2' })).not.toBeInTheDocument()
    expect(picker.getByRole('button', { name: 'Убрать Тег 21' })).toBeVisible()
    expect(picker.getByRole('button', { name: 'Убрать Тег 1' })).toBeVisible()
    if (mode === 'edit') expect(picker.getByRole('button', { name: 'Убрать Тег 22' })).toBeVisible()
  },
)

it('preserves the draft when the Gateway rejects a patch and shows the field error', async () => {
  const patch = vi.fn(async ({ request }: { request: Request }) => {
    expect(await request.json()).toEqual({ title: 'Новое название' })
    return HttpResponse.json(
      {
        error: {
          code: 'VALIDATION_FAILED',
          message: 'Проверьте поля',
          fields: [{ field: 'title', message: 'Ошибка названия' }],
        },
      },
      { status: 422 },
    )
  })
  server.use(
    ...testAuthHandlers({ ...testSession, account: { ...testSession.account, role: 'ADMIN' } }),
    http.get('/api/v1/tags', () => HttpResponse.json({ items: [], nextCursor: null })),
    http.get('/api/v1' + eventPath, () => HttpResponse.json(eventFixture)),
    http.patch('/api/v1' + eventPath, patch),
  )
  const { user } = open(eventPath + '/edit')
  const title = await screen.findByLabelText('Название мероприятия')
  expect(title).toHaveValue(eventFixture.title)
  expect(screen.getByRole('button', { name: 'Сохранить изменения' })).toBeDisabled()
  fireEvent.change(title, { target: { value: 'Новое название' } })
  await user.click(screen.getByRole('button', { name: 'Сохранить изменения' }))
  expect(await screen.findByText('Ошибка названия')).toBeVisible()
  expect(title).toHaveValue('Новое название')
  expect(patch).toHaveBeenCalledTimes(1)
})

it('requires a manual membership retry after refresh and keeps the server count', async () => {
  let joins = 0
  let details = 0
  let members = 0
  server.use(
    ...testAuthHandlers(testSession),
    http.get('/api/v1' + eventPath, () => {
      details += 1
      return HttpResponse.json({
        ...eventFixture,
        joined: joins > 1,
        memberCount: joins > 1 ? 3 : 0,
      })
    }),
    http.get('/api/v1' + eventPath + '/members', ({ request }) => {
      members += 1
      const cursor = new URL(request.url).searchParams.get('cursor')
      if (joins < 2) return HttpResponse.json({ items: [], nextCursor: null })
      return HttpResponse.json({
        items: cursor ? [] : [{ user: eventFixture.organizer, joinedAt: '2026-12-12T10:00:00Z' }],
        nextCursor: cursor ? null : 'opaque+cursor',
      })
    }),
    http.put('/api/v1' + eventPath + '/members/me', ({ request }) => {
      joins += 1
      if (joins === 1) return authFailure(401)
      expect(request.headers.get('X-CSRF-Token')).toBe('test-csrf-rotated')
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { user, queryClient } = open(eventPath)
  const join = await screen.findByRole('button', { name: /^Участвую$/ })
  await screen.findByText('Нет участников с доступным профилем.')
  const listKey = ['events', testSession.account.userId, 'list', {}]
  queryClient.setQueryData(listKey, { pages: [] })
  await user.click(join)
  expect(await screen.findByRole('alert')).toHaveTextContent('Повторите действие')
  expect(joins).toBe(1)
  expect(screen.getByText('Участников: 0')).toBeVisible()
  await user.click(join)
  expect(await screen.findByText('Участников: 3')).toBeVisible()
  expect(details).toBe(2)
  expect(queryClient.getQueryState(listKey)?.isInvalidated).toBe(true)
  await user.click(await screen.findByRole('button', { name: 'Загрузить ещё участников' }))
  await waitFor(() => expect(members).toBe(3))
  await waitFor(() =>
    expect(
      screen.queryByRole('button', { name: 'Загрузить ещё участников' }),
    ).not.toBeInTheDocument(),
  )
})

it('shows members service failure without hiding event details or fabricating profiles', async () => {
  server.use(
    ...testAuthHandlers(testSession),
    http.get('/api/v1' + eventPath, () => HttpResponse.json({ ...eventFixture, memberCount: 2 })),
    http.get('/api/v1' + eventPath + '/members', () => authFailure(503)),
  )
  open(eventPath)
  expect(await screen.findByRole('alert')).toBeVisible()
  expect(screen.getByRole('heading', { name: eventFixture.title })).toBeVisible()
  expect(screen.getByText('Участников: 2')).toBeVisible()
  expect(screen.queryByRole('listitem')).not.toBeInTheDocument()
  expect(screen.queryByRole('button', { name: /чат/i })).not.toBeInTheDocument()
})

const reportFixture = {
  reportId: '44dcef0d-4987-4a14-9cbe-74fcf3dc34be',
  reporterUserId: testSession.account.userId,
  targetUserId: eventFixture.eventId,
  status: 'OPEN',
  reasonCode: 'spam',
  createdAt: '2026-12-12T10:00:00Z',
} satisfies components['schemas']['AdminReport']

const reportPath = `/reports/${reportFixture.reportId}`
const adminSession = {
  ...testSession,
  account: {
    ...testSession.account,
    userId: '07ea5ec6-11f8-4423-a814-189246fb8561',
    role: 'ADMIN',
  },
} satisfies components['schemas']['SessionInfo']

it('reads report details directly, fetches cursor pages, and resets pagination when filtering', async () => {
  const calls: [string | null, string | null][] = []
  server.use(
    ...testAuthHandlers(adminSession),
    http.get('/api/v1/admin/reports', ({ request }) => {
      expect(request.headers.get('X-Demo-Role')).toBeNull()
      const query = new URL(request.url).searchParams
      const status = query.get('status')
      const cursor = query.get('cursor')
      calls.push([status, cursor])
      return HttpResponse.json({
        items:
          status === 'IN_REVIEW'
            ? []
            : cursor
              ? [{ ...reportFixture, reportId: adminSession.account.userId, reasonCode: 'other' }]
              : [reportFixture],
        nextCursor: cursor || status ? null : 'opaque+cursor=',
      } satisfies components['schemas']['AdminReportPage'])
    }),
    http.get('/api/v1/admin' + reportPath, () => HttpResponse.json(reportFixture)),
  )
  const { user, queryClient: client } = open(reportPath)
  expect(await screen.findByText('Описание отсутствует')).toBeVisible()
  expect(screen.queryByText('Дата обновления')).not.toBeInTheDocument()
  expect(
    client.getQueryData(reportKeys.detail(adminSession.account.userId, reportFixture.reportId)),
  ).toMatchObject(reportFixture)
  await user.click(screen.getByRole('link', { name: 'К списку жалоб' }))
  await user.click(await screen.findByRole('button', { name: 'Загрузить ещё жалобы' }))
  await screen.findByRole('heading', { name: 'Другое' })
  expect(calls).toContainEqual([null, 'opaque+cursor='])
  const filter = screen.getByLabelText('Фильтр по статусу')
  await user.selectOptions(filter, 'IN_REVIEW')
  expect(await screen.findByRole('heading', { name: 'Жалоб нет' })).toBeVisible()
  expect(calls).toContainEqual(['IN_REVIEW', null])
  await user.selectOptions(filter, '')
  await screen.findByRole('button', { name: 'Загрузить ещё жалобы' })
  const list = client.getQueryData<{ pages: unknown[] }>(
    reportKeys.list(adminSession.account.userId),
  )
  expect(list?.pages).toHaveLength(1)
})

it('refetches details and invalidates list data after a concurrent status update', async () => {
  let settled = false
  let details = 0
  server.use(
    ...testAuthHandlers(adminSession),
    http.get('/api/v1/admin/reports', () => HttpResponse.json({ items: [], nextCursor: null })),
    http.get('/api/v1/admin' + reportPath, () => {
      details += 1
      return HttpResponse.json({ ...reportFixture, status: settled ? 'RESOLVED' : 'OPEN' })
    }),
    http.patch('/api/v1/admin' + reportPath, async ({ request }) => {
      expect(request.headers.get('X-Demo-Role')).toBeNull()
      expect(request.headers.get('X-CSRF-Token')).toBe(adminSession.csrfToken)
      expect(await request.json()).toEqual({ status: 'IN_REVIEW' })
      settled = true
      return authFailure(409)
    }),
  )
  const { user, queryClient: client } = open(reportPath)
  const filteredKey = reportKeys.list(adminSession.account.userId, 'OPEN')
  const otherKey = reportKeys.list(testSession.account.userId)
  client.setQueryData(filteredKey, { pages: [] })
  client.setQueryData(otherKey, { pages: [] })
  await user.click(await screen.findByRole('button', { name: 'Взять в работу' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Статус жалобы изменился')
  expect(await screen.findByText('Рассмотрение завершено.')).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Отклонить жалобу' })).not.toBeInTheDocument()
  expect(details).toBe(2)
  expect(client.getQueryState(filteredKey)?.isInvalidated).toBe(true)
  expect(client.getQueryState(otherKey)?.isInvalidated).toBe(false)
})

it('shows a missing report on direct navigation', async () => {
  const get = vi.fn(() => authFailure(404))
  server.use(
    ...testAuthHandlers(adminSession),
    http.get('/api/v1/admin/reports', () => HttpResponse.json({ items: [], nextCursor: null })),
    http.get('/api/v1/admin' + reportPath, get),
  )
  open(reportPath)
  expect(await screen.findByRole('alert')).toHaveTextContent('Жалоба не найдена.')
  expect(get).toHaveBeenCalledTimes(1)
})

it.each(['STUDENT', 'TEACHER'] as const)('never requests admin data under %s', async (role) => {
  const get = vi.fn(() => authFailure(403))
  server.use(
    ...testAuthHandlers({ ...testSession, account: { ...testSession.account, role } }),
    http.get('/api/v1/admin/reports', get),
    http.get('/api/v1/admin' + reportPath, get),
  )
  open(reportPath)
  expect(await screen.findByRole('heading', { name: 'Доступ запрещён' })).toBeVisible()
  expect(screen.queryByRole('link', { name: 'Жалобы' })).not.toBeInTheDocument()
  expect(get).not.toHaveBeenCalled()
})

it('clears admin queries on logout before a student can sign in', async () => {
  server.use(
    ...testAuthHandlers(adminSession),
    http.get('/api/v1/admin/reports', () =>
      HttpResponse.json({ items: [reportFixture], nextCursor: null }),
    ),
    http.get('/api/v1/admin' + reportPath, () => HttpResponse.json(reportFixture)),
  )
  const { user, router } = renderWithProviders(null, {
    routes: realRoutes,
    path: reportPath,
    queryClient,
  })
  await screen.findByText('Описание отсутствует')
  expect(
    queryClient.getQueriesData({ queryKey: reportKeys.account(adminSession.account.userId) })
      .length,
  ).toBeGreaterThan(0)
  await user.click(screen.getByRole('link', { name: /^Профиль$/ }))
  await user.click(await screen.findByRole('link', { name: 'Настройки' }))
  await user.click(await screen.findByRole('button', { name: 'Выйти из аккаунта' }))
  await user.type(await screen.findByLabelText('Университетская почта'), testSession.account.email)
  expect(queryClient.getQueriesData({ queryKey: reportKeys.all })).toEqual([])
  await user.type(screen.getByLabelText('Пароль'), 'test-only')
  await user.click(screen.getByRole('button', { name: 'Войти через МИРЭА' }))
  await screen.findByRole('heading', { name: 'Поиск' })
  await router.navigate(reportPath)
  expect(await screen.findByRole('heading', { name: 'Доступ запрещён' })).toBeVisible()
  expect(queryClient.getQueriesData({ queryKey: reportKeys.all })).toEqual([])
})

it('keeps the report draft after refresh, throttling and uncertain delivery, and submits only manually', async () => {
  let posts = 0
  let finish: (() => void) | undefined
  const pause = new Promise<void>((resolve) => (finish = resolve))
  server.use(
    ...testAuthHandlers(testSession),
    http.get('/api/v1/profiles/:userId', () =>
      HttpResponse.json({
        userId: eventFixture.eventId,
        displayName: 'Пользователь',
        tags: [],
        goals: [],
        photos: [],
      } satisfies components['schemas']['PublicProfile']),
    ),
    http.post('/api/v1/reports', async ({ request }) => {
      posts += 1
      expect(request.headers.get('X-Demo-Role')).toBeNull()
      expect(request.headers.get('X-CSRF-Token')).toBe(
        posts === 1 ? testSession.csrfToken : 'test-csrf-rotated',
      )
      expect(await request.json()).toEqual({
        targetUserId: eventFixture.eventId,
        reasonCode: 'spam',
        description: 'Черновик жалобы',
      })
      if (posts === 1) {
        await pause
        return authFailure(401)
      }
      if (posts === 2) {
        return HttpResponse.json(
          { error: { code: 'RATE_LIMITED', message: 'internal detail' } },
          {
            status: 429,
            headers: { 'Retry-After': '120' },
          },
        )
      }
      if (posts === 3) return HttpResponse.error()
      return HttpResponse.json(
        {
          reportId: reportFixture.reportId,
          status: 'OPEN',
          createdAt: reportFixture.createdAt,
        } satisfies components['schemas']['ReportReceipt'],
        { status: 201 },
      )
    }),
  )
  const { user } = open(`/search/${eventFixture.eventId}`)
  await user.click(await screen.findByRole('button', { name: 'Пожаловаться на пользователя' }))
  await user.click(screen.getByRole('radio', { name: 'Спам' }))
  const description = screen.getByLabelText('Дополнительное описание')
  const submit = screen.getByRole('button', { name: 'Отправить жалобу' })
  const form = submit.closest('form')!
  fireEvent.change(description, { target: { value: '🙂'.repeat(1001) } })
  expect(submit).toBeDisabled()
  fireEvent.submit(form)
  expect(posts).toBe(0)
  fireEvent.change(description, { target: { value: 'Черновик жалобы' } })
  fireEvent.submit(form)
  fireEvent.submit(form)
  await waitFor(() => expect(posts).toBe(1))
  expect(submit).toBeDisabled()
  finish?.()
  expect(await screen.findByRole('alert')).toHaveTextContent('Повторите действие вручную')
  expect(posts).toBe(1)
  await user.click(submit)
  await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('через 2 мин.'))
  expect(description).toHaveValue('Черновик жалобы')
  await user.click(submit)
  await waitFor(() =>
    expect(screen.getByRole('alert')).toHaveTextContent('Жалоба могла быть принята'),
  )
  expect(description).toHaveValue('Черновик жалобы')
  expect(posts).toBe(3)
  await user.click(submit)
  expect(await screen.findByRole('heading', { name: 'Жалоба отправлена' })).toBeVisible()
  expect(posts).toBe(4)
})

it('cancels a pending status update and clears its cache when the account loses ADMIN', async () => {
  let release: (() => void) | undefined
  let responseSent: (() => void) | undefined
  const pause = new Promise<void>((resolve) => (release = resolve))
  const responded = new Promise<void>((resolve) => (responseSent = resolve))
  let session: components['schemas']['SessionInfo'] = adminSession
  const update = vi.fn(async () => {
    await pause
    responseSent?.()
    return HttpResponse.json({ ...reportFixture, status: 'IN_REVIEW' })
  })

  server.use(
    http.get('/api/v1/me', () => HttpResponse.json(session)),
    http.get('/api/v1/admin/reports', () =>
      HttpResponse.json({ items: [reportFixture], nextCursor: null }),
    ),
    http.get('/api/v1/admin' + reportPath, () => HttpResponse.json(reportFixture)),
    http.patch('/api/v1/admin' + reportPath, update),
  )
  const { user } = renderWithProviders(null, { routes: realRoutes, path: reportPath, queryClient })
  await user.click(await screen.findByRole('button', { name: 'Взять в работу' }))
  await waitFor(() => expect(update).toHaveBeenCalledTimes(1))
  const request = realSessionRecovery.current()
  expect(request).toBeDefined()
  if (!request) throw new Error('Missing admin session')
  session = { ...session, account: { ...session.account, role: 'STUDENT' } }
  await act(async () => {
    await expect(syncSessionAccount(request.signal)).rejects.toMatchObject({ name: 'AbortError' })
  })
  expect(request.signal.aborted).toBe(true)
  expect(await screen.findByRole('heading', { name: 'Доступ запрещён' })).toBeVisible()

  await act(async () => {
    release?.()
    await responded
  })
  expect(queryClient.getQueriesData({ queryKey: reportKeys.all })).toEqual([])
})

it('returns from a real public profile with search filters and candidate preserved', async () => {
  const first = 'de000000-0000-4000-8000-000000000002'
  const second = 'de000000-0000-4000-8000-000000000003'
  const candidates = [first, second].map((userId, index) => ({
    userId,
    displayName: `Кандидат ${index + 1}`,
    institute: 'Институт',
    course: 2,
    bio: 'Описание',
    avatarUrl: null,
    tags: [],
    goals: [],
  }))
  let reordered = false
  server.use(...testAuthHandlers(testSession))
  server.use(
    http.get('/api/v1/discovery', () =>
      HttpResponse.json({
        items: reordered ? [...candidates].reverse() : candidates,
        nextCursor: null,
      }),
    ),
    http.get('/api/v1/profiles/:userId', ({ params }) =>
      HttpResponse.json({
        userId: params.userId,
        displayName: 'Кандидат 1',
        tags: [],
        goals: [],
        photos: [],
      }),
    ),
  )
  const { user, router, queryClient: cache } = open('/search?mode=TEAM&course=2')
  expect(screen.queryByLabelText('Меню аккаунта')).not.toBeInTheDocument()
  await user.click(await screen.findByRole('button', { name: /^Анкета Кандидат 1/ }))
  await screen.findByRole('heading', { name: 'Анкета пользователя' })
  reordered = true
  await user.click(screen.getByRole('button', { name: 'Назад' }))
  expect(router.state.location.pathname).toBe('/search')
  expect(router.state.location.search).toBe('?mode=TEAM&course=2')
  expect(await screen.findByRole('button', { name: /^Анкета Кандидат 1/ })).toBeVisible()
  await waitFor(() =>
    expect(cache.getQueryCache().findAll({ queryKey: ['discovery'] })[0]?.state.data).toMatchObject(
      {
        pages: [{ items: [{ userId: second }, { userId: first }] }],
      },
    ),
  )
  expect(screen.getByRole('button', { name: /^Анкета Кандидат 1/ })).toBeVisible()
  expect(
    within(screen.getByRole('navigation', { name: 'Основная навигация' })).getByRole('link', {
      name: 'Поиск',
    }),
  ).toHaveAttribute('href', '/search?mode=TEAM&course=2')
})

it('keeps tag selections visible during requests and limits available results', async () => {
  const interests = Array.from({ length: 22 }, (_, index) => ({
    ...testInterest,
    id: `cbd8e3dc-22a3-4f48-a0b5-${String(index).padStart(12, '0')}`,
    title: `Interest ${index}`,
  }))
  const skills = interests.map((tag, index) => ({
    ...tag,
    id: `cbd8e3dc-22a3-4f48-a0b6-${String(index).padStart(12, '0')}`,
    title: `Skill ${index}`,
    type: 'SKILL' as const,
  }))
  let release: (() => void) | undefined
  const pending = new Promise<void>((resolve) => {
    release = resolve
  })
  server.use(
    ...testAuthHandlers(testSession),
    http.get('/api/v1/tags', async ({ request }) => {
      const params = new URL(request.url).searchParams
      if (!params.has('type')) {
        await pending
        return HttpResponse.json({ items: [...interests, ...skills], nextCursor: null })
      }
      const items = params.get('type') === 'INTEREST' ? interests : skills
      if (params.get('q')) return HttpResponse.json({ items: items.slice(20), nextCursor: null })
      if (params.get('cursor') === 'more')
        return HttpResponse.json({ items: items.slice(20), nextCursor: null })
      return HttpResponse.json({ items: items.slice(0, 20), nextCursor: 'more' })
    }),
    ...testOwnProfileHandlers(testSession.account.userId).handlers,
  )
  const { user } = open('/profile/edit')
  const group = within(await screen.findByRole('group', { name: 'Интересы (0/10)' }))
  await group.findByRole('button', { name: 'Interest 0' })
  expect(group.getAllByRole('button', { name: /^Interest / })).toHaveLength(10)
  expect(group.getByRole('button', { name: 'Следующие варианты' })).toBeVisible()
  for (const label of ['Имя', 'Фамилия', 'Институт', 'Учебная группа', 'Курс']) {
    const field = screen.getByLabelText(label)
    expect(field).toBeDisabled()
    await user.click(field)
    expect(field).not.toHaveFocus()
  }
  await user.click(group.getByRole('button', { name: 'Interest 0' }))
  expect(group.getByRole('button', { name: 'Убрать Interest 0' })).toBeVisible()
  expect(group.getByRole('button', { name: 'Interest 1' })).toBeVisible()
  for (let index = 1; index < 10; index++) {
    await user.click(group.getByRole('button', { name: `Interest ${index}` }))
  }
  const skillGroup = within(screen.getByRole('group', { name: 'Hard skills (0/10)' }))
  for (let index = 0; index < 10; index++) {
    await user.click(skillGroup.getByRole('button', { name: `Skill ${index}` }))
  }
  expect(screen.getByRole('group', { name: 'Интересы (10/10)' })).toBeVisible()
  expect(screen.getByRole('group', { name: 'Hard skills (10/10)' })).toBeVisible()
  expect(group.getByRole('button', { name: 'Interest 10' })).toBeDisabled()
  await user.click(group.getByRole('button', { name: 'Убрать Interest 0' }))
  await user.type(group.getByLabelText('Поиск · Интересы'), 'Interest{Enter}')
  await user.click(await group.findByRole('button', { name: 'Interest 21' }))
  expect(group.getByRole('button', { name: 'Убрать Interest 21' })).toBeVisible()
  release?.()
})

it('opens EVENTS discovery from Find participants with an event beyond the first list page', async () => {
  const candidate = {
    userId: '44dcef0d-4987-4a14-9cbe-74fcf3dc34bf',
    displayName: 'Участник события',
    avatarUrl: null,
    institute: 'ИИТ',
    course: 2,
    bio: 'Участвую',
    tags: [],
    goals: [],
  }
  const requests = vi.fn()
  server.use(
    http.get('/api/v1' + eventPath, () => HttpResponse.json({ ...eventFixture, joined: true })),
    http.get('/api/v1/events', ({ request }) => {
      expect(new URL(request.url).searchParams.get('relation')).toBe('joined')
      return HttpResponse.json({ items: [], nextCursor: 'another-page' })
    }),
    http.get('/api/v1' + eventPath + '/members', () =>
      HttpResponse.json({ items: [], nextCursor: null }),
    ),
    http.get('/api/v1/discovery', ({ request }) => {
      const params = new URL(request.url).searchParams
      requests(params.get('mode'), params.get('eventId'), params.getAll('tagId'))
      return HttpResponse.json({ items: [candidate], nextCursor: null })
    }),
    ...testAuthHandlers(testSession),
  )
  const { user, router } = open(eventPath)
  await user.click(await screen.findByRole('button', { name: 'Найти участников' }))
  expect(await screen.findByRole('button', { name: /^Анкета Участник события/ })).toBeVisible()
  expect(requests).toHaveBeenCalledExactlyOnceWith('EVENTS', eventFixture.eventId, [])
  expect(router.state.location.search).toBe(`?mode=EVENTS&eventId=${eventFixture.eventId}`)
  expect(await screen.findByRole('option', { name: eventFixture.title })).toBeVisible()
  expect(screen.getByLabelText('Мероприятие')).toHaveValue(eventFixture.eventId)
})

it.each([
  ['STUDENT', 'joined'],
  ['TEACHER', 'created'],
  ['ADMIN', 'created'],
] as const)(
  'loads the %s profile events using relation=%s and pagination',
  async (role, relation) => {
    const second = {
      ...eventFixture,
      eventId: '44dcef0d-4987-4a14-9cbe-74fcf3dc34bf',
      title: 'Второе событие',
    }
    server.use(
      ...testAuthHandlers({ ...testSession, account: { ...testSession.account, role } }),
      ...testOwnProfileHandlers(testSession.account.userId).handlers,
      http.get('/api/v1/events', ({ request }) => {
        const params = new URL(request.url).searchParams
        expect(params.get('relation')).toBe(relation)
        return HttpResponse.json(
          params.has('cursor')
            ? { items: [second], nextCursor: null }
            : { items: [eventFixture], nextCursor: 'next' },
        )
      }),
    )
    const { user } = open('/profile')
    expect(await screen.findByRole('link', { name: new RegExp(eventFixture.title) })).toBeVisible()
    await user.click(screen.getByRole('button', { name: 'Ещё мероприятия' }))
    expect(await screen.findByRole('link', { name: new RegExp(second.title) })).toBeVisible()
  },
)

it('refreshes cached profile events after joining and leaving', async () => {
  let joined = false
  server.use(
    ...testAuthHandlers(testSession),
    ...testOwnProfileHandlers(testSession.account.userId).handlers,
    http.get('/api/v1/events', () =>
      HttpResponse.json({ items: joined ? [{ ...eventFixture, joined }] : [], nextCursor: null }),
    ),
    http.get('/api/v1' + eventPath, () => HttpResponse.json({ ...eventFixture, joined })),
    http.get('/api/v1' + eventPath + '/members', () =>
      HttpResponse.json({ items: [], nextCursor: null }),
    ),
    http.put('/api/v1' + eventPath + '/members/me', () => {
      joined = true
      return new HttpResponse(null, { status: 204 })
    }),
    http.delete('/api/v1' + eventPath + '/members/me', () => {
      joined = false
      return new HttpResponse(null, { status: 204 })
    }),
  )
  const { user, router } = open('/profile')
  await screen.findByText('Пока нет мероприятий.')
  await act(() => router.navigate(eventPath))
  await user.click(await screen.findByRole('button', { name: 'Участвую' }))
  await screen.findByRole('button', { name: 'Снять отметку' })
  await act(() => router.navigate('/profile'))
  await user.click(await screen.findByRole('link', { name: new RegExp(eventFixture.title) }))
  await user.click(await screen.findByRole('button', { name: 'Снять отметку' }))
  await screen.findByRole('button', { name: 'Участвую' })
  await act(() => router.navigate('/profile'))
  expect(await screen.findByText('Пока нет мероприятий.')).toBeVisible()
  expect(
    screen.queryByRole('link', { name: new RegExp(eventFixture.title) }),
  ).not.toBeInTheDocument()
})
