import { fireEvent, screen, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { afterEach, expect, it, vi } from 'vitest'

import { authFailure, testAuthHandlers, testSession } from '@/app/mocks/handlers/auth'
import { useSessionStore } from '@/entities/session'

import { renderWithProviders } from '../testing/render-with-providers'
import { server } from '../testing/server'
import { realRoutes } from './real-routes'

import type { components } from '@/shared/api'

vi.mock('@/shared/config/env', async (importOriginal) => {
  const { resolveApiMode } = await importOriginal<typeof import('@/shared/config/env')>()
  const apiMode = resolveApiMode(false, 'mock')
  return { env: { apiUrl: '/api/v1', apiMode, enableMocks: false } }
})

afterEach(() => {
  useSessionStore.setState(useSessionStore.getInitialState(), true)
})

function open(path: string) {
  return renderWithProviders(null, { routes: realRoutes, path })
}

it('hides private pages during bootstrap and redirects anonymous users to the real form', async () => {
  server.use(...testAuthHandlers())
  const { router } = open('/profile')
  expect(screen.queryByRole('heading', { name: 'Профиль' })).not.toBeInTheDocument()
  expect(await screen.findByLabelText('Email')).toHaveAttribute('autocomplete', 'email')
  expect(screen.getByLabelText('Пароль')).toHaveAttribute('autocomplete', 'current-password')
  expect(router.state.location.pathname).toBe('/login')
  expect(screen.queryByLabelText('Демоаккаунт')).not.toBeInTheDocument()
})

it('validates, reveals the password and handles invalid credentials and rate limits', async () => {
  server.use(...testAuthHandlers())
  const { user } = open('/login')
  const email = await screen.findByLabelText('Email')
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
  await user.type(await screen.findByLabelText('Email'), testSession.account.email)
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
    expect(screen.queryByLabelText('Email')).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Повторить' }))
    expect(await screen.findByRole('heading', { name: 'Поиск' })).toBeVisible()
    expect(refresh).not.toHaveBeenCalled()
  },
)

it('takes incomplete profiles to onboarding without mounting demo forms', async () => {
  server.use(
    ...testAuthHandlers({
      ...testSession,
      account: { ...testSession.account, profileState: 'INCOMPLETE' },
    }),
  )
  const { router } = open('/search')
  expect(await screen.findByRole('heading', { name: 'Заполнение анкеты' })).toBeVisible()
  expect(router.state.location.pathname).toBe('/onboarding')
  expect(screen.queryByRole('button', { name: /сохранить/i })).not.toBeInTheDocument()
})

const roleCases: [components['schemas']['Role'], string, string][] = [
  ['STUDENT', '/reports', 'Доступ запрещён'],
  ['STUDENT', '/events/create', 'Доступ запрещён'],
  ['TEACHER', '/reports', 'Доступ запрещён'],
  ['TEACHER', '/events/create', 'Управление мероприятиями'],
  ['ADMIN', '/reports', 'Модерация жалоб'],
  ['ADMIN', '/events/synthetic/edit', 'Управление мероприятием'],
]

it.each(roleCases)('applies %s permissions on %s', async (role, path, heading) => {
  server.use(
    ...testAuthHandlers({
      ...testSession,
      account: { ...testSession.account, roles: [role], profileState: 'INCOMPLETE' },
    }),
  )
  open(path)
  expect(await screen.findByRole('heading', { name: heading })).toBeVisible()
})

it('reports failed logout, then returns to login after the server confirms the retry', async () => {
  server.use(
    http.post('/api/v1/auth/logout', () => authFailure(503)),
    ...testAuthHandlers(testSession),
  )
  const { user, router } = open('/profile')
  await user.click(await screen.findByRole('button', { name: 'Выйти из аккаунта' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Сервер не подтвердил выход')
  expect(router.state.location.pathname).toBe('/profile')
  server.use(http.post('/api/v1/auth/logout', () => new HttpResponse(null, { status: 204 })))
  await user.click(screen.getByRole('button', { name: 'Выйти из аккаунта' }))
  expect(await screen.findByLabelText('Email')).toBeVisible()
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
  await user.type(await screen.findByLabelText('Email'), testSession.account.email)
  await user.type(screen.getByLabelText('Пароль'), 'test-only')
  await user.click(screen.getByRole('button', { name: 'Войти через МИРЭА' }))
  expect(await screen.findByRole('heading', { name: 'Сервис временно недоступен' })).toBeVisible()

  meStatus = 200
  await user.click(screen.getByRole('button', { name: 'Повторить' }))
  expect(await screen.findByRole('heading', { name: 'Поиск' })).toBeVisible()
  expect(refresh).toHaveBeenCalledTimes(1)
})
