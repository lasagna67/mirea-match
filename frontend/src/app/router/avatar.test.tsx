import { act, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'

import { testSession } from '@/app/mocks/handlers/auth'
import { profileFailure, testOwnProfileHandlers } from '@/app/mocks/handlers/own-profile'
import { AvatarEditor, ProfileMediaEditor } from '@/features/edit-avatar'
import { useOwnProfile } from '@/entities/profile'
import {
  logoutSession,
  realSessionRecovery,
  syncSessionAccount,
  useSessionStore,
} from '@/entities/session'
import { setCsrfToken } from '@/shared/api'

import { renderWithProviders } from '../testing/render-with-providers'
import { server } from '../testing/server'

const endpoint = '/api/v1/me/profile/avatar'
const storage = 'http://storage.example.test/profile-media/avatars/:owner/:token'
const { userId } = testSession.account
const currentUrl = 'http://storage.example.test/old.png'

beforeEach(() => {
  useSessionStore.setState({ status: 'authenticated', account: testSession.account })
  setCsrfToken('avatar-csrf')
  vi.stubGlobal(
    'URL',
    class extends URL {
      static createObjectURL = vi.fn(() => 'blob:http://localhost/avatar-preview')
      static revokeObjectURL = vi.fn()
    },
  )
})

afterEach(() => {
  useSessionStore.setState(useSessionStore.getInitialState(), true)
  vi.unstubAllGlobals()
})

function Screen() {
  const profile = useOwnProfile()
  return (
    profile.data && (
      <AvatarEditor
        key={profile.data.userId}
        userId={profile.data.userId}
        name="Тестовая анкета"
        avatarUrl={profile.data.avatarUrl}
      />
    )
  )
}

async function setup(avatarUrl: string | null = currentUrl) {
  const fixture = testOwnProfileHandlers(userId, {
    userId,
    state: 'COMPLETE',
    avatarUrl,
    privacy: { discoveryEnabled: true, showAcademicGroup: false, profileAccess: 'MATCHES_ONLY' },
  })
  server.use(...fixture.handlers)
  const view = renderWithProviders(<Screen />)
  const input = await screen.findByLabelText(avatarUrl ? 'Заменить фотографию' : 'Загрузить фото')
  const file = new File(['abc'], 'avatar.png', { type: 'image/png' })
  expect(input).toBeEnabled()
  await view.user.upload(input, file)
  const preview = screen.getByRole('img', { name: 'Предпросмотр фотографии' })
  expect(preview).toBeVisible()
  expect(
    within(preview.parentElement!).getByRole('button', { name: 'Загрузить фотографию' }),
  ).toBeVisible()
  return { ...view, fixture, file }
}

const start = () => fireEvent.click(screen.getByRole('button', { name: 'Загрузить фотографию' }))

it('issues the typed request, sends raw bytes through credential-free fetch and retries confirmation only', async () => {
  const { fixture, file } = await setup()
  const request = vi.fn()
  const confirm = vi.fn()
  const direct = vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response())
  server.use(
    http.post(`${endpoint}/upload-url`, async ({ request: req }) => {
      request(await req.json(), req.headers.get('x-csrf-token'))
      return HttpResponse.json({
        objectKey: 'signed/key',
        uploadUrl: 'http://storage.example.test/path?a=1&b=%2F',
      })
    }),
    http.put(endpoint, async ({ request }) => {
      confirm(await request.json(), request.headers.get('x-csrf-token'))
      if (confirm.mock.calls.length === 1) return profileFailure(503)
      fixture.profile.avatarUrl = 'http://storage.example.test/new.png'
      return new HttpResponse(null, { status: 204 })
    }),
  )
  start()
  expect(await screen.findByRole('alert')).toHaveTextContent('Не удалось подтвердить')
  expect(screen.getByRole('img', { name: 'Тестовая анкета' })).toHaveAttribute('src', currentUrl)
  expect(request).toHaveBeenCalledExactlyOnceWith({ sizeBytes: file.size }, 'avatar-csrf')
  expect(direct).toHaveBeenCalledExactlyOnceWith('http://storage.example.test/path?a=1&b=%2F', {
    method: 'PUT',
    body: expect.objectContaining({ size: file.size, type: '' }),
    credentials: 'omit',
    redirect: 'error',
    referrerPolicy: 'no-referrer',
    signal: expect.any(AbortSignal),
  })
  expect(confirm).toHaveBeenCalledExactlyOnceWith({ objectKey: 'signed/key' }, 'avatar-csrf')
  fireEvent.click(screen.getByRole('button', { name: 'Повторить подтверждение' }))
  await waitFor(() =>
    expect(screen.getByRole('img', { name: 'Тестовая анкета' })).toHaveAttribute(
      'src',
      fixture.profile.avatarUrl,
    ),
  )
  expect(confirm).toHaveBeenCalledTimes(2)
  expect(direct).toHaveBeenCalledTimes(1)
  await waitFor(() =>
    expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:http://localhost/avatar-preview'),
  )
})

it.each([
  { status: 500, body: '', error: 'Не удалось загрузить' },
  {
    status: 403,
    body: '<Code>AccessDenied</Code><Message>Request has expired</Message>',
    error: 'Срок ссылки истёк',
  },
])('handles storage failure $status without confirmation', async ({ status, body, error }) => {
  await setup()
  const confirm = vi.fn()
  server.use(
    http.put(endpoint, () => {
      confirm()
      return profileFailure(503)
    }),
  )
  vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(body, { status }))
  start()
  expect(await screen.findByRole('alert')).toHaveTextContent(error)
  expect(confirm).not.toHaveBeenCalled()
})

it('handles an already expired signature without calling storage', async () => {
  await setup()
  const direct = vi.spyOn(globalThis, 'fetch')
  server.use(
    http.post(`${endpoint}/upload-url`, () =>
      HttpResponse.json({
        objectKey: 'expired',
        uploadUrl: 'http://storage.example.test/key?X-Amz-Date=20200101T010000Z&X-Amz-Expires=900',
      }),
    ),
  )
  start()
  expect(await screen.findByRole('alert')).toHaveTextContent('Срок ссылки истёк')
  expect(direct).not.toHaveBeenCalled()
})

it('handles a failed link request without contacting storage', async () => {
  await setup()
  const direct = vi.spyOn(globalThis, 'fetch')
  server.use(http.post(`${endpoint}/upload-url`, () => profileFailure(503)))
  start()
  expect(await screen.findByRole('alert')).toHaveTextContent('Не удалось получить ссылку')
  expect(direct).not.toHaveBeenCalled()
})

it('shows a saved mutation when profile refresh fails and retries only the read', async () => {
  const { fixture } = await setup()
  vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response())
  const write = vi.fn()
  const read = vi.fn()
  server.use(
    http.put(endpoint, () => {
      write()
      fixture.profile.avatarUrl = 'http://storage.example.test/new.png'
      return new HttpResponse(null, { status: 204 })
    }),
    http.get('/api/v1/me/profile', () => {
      read()
      return read.mock.calls.length === 1 ? profileFailure(503) : HttpResponse.json(fixture.profile)
    }),
  )
  start()
  expect(await screen.findByRole('alert')).toHaveTextContent('Изменение сохранено')
  expect(screen.getByRole('img', { name: 'Тестовая анкета' })).toHaveAttribute('src', currentUrl)
  fireEvent.click(screen.getByRole('button', { name: 'Обновить профиль' }))
  await waitFor(() =>
    expect(screen.getByRole('img', { name: 'Тестовая анкета' })).toHaveAttribute(
      'src',
      fixture.profile.avatarUrl,
    ),
  )
  expect(write).toHaveBeenCalledTimes(1)
  expect(read).toHaveBeenCalledTimes(2)
})

it('keeps the previous avatar until deletion is confirmed and clears the query cache entry', async () => {
  const { queryClient, user, fixture } = await setup()
  await user.click(screen.getByRole('button', { name: 'Убрать предпросмотр' }))
  const remove = vi.fn()
  server.use(
    http.delete(endpoint, ({ request }) => {
      remove(request.headers.get('x-csrf-token'))
      fixture.profile.avatarUrl = null
      return new HttpResponse(null, { status: 204 })
    }),
  )
  await user.click(screen.getByRole('button', { name: 'Удалить фотографию' }))
  const dialog = await screen.findByRole('dialog', { name: 'Удалить фотографию?' })
  expect(dialog).toBeVisible()
  expect(remove).not.toHaveBeenCalled()
  await user.click(within(dialog).getByRole('button', { name: 'Отмена' }))
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  expect(remove).not.toHaveBeenCalled()
  await user.click(screen.getByRole('button', { name: 'Удалить фотографию' }))
  expect(screen.getByRole('img', { name: 'Тестовая анкета' })).toHaveAttribute('src', currentUrl)
  await user.click(
    within(screen.getByRole('dialog', { name: 'Удалить фотографию?' })).getByRole('button', {
      name: 'Удалить',
    }),
  )
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  await screen.findByText('Фотография удалена.')
  expect(remove).toHaveBeenCalledExactlyOnceWith('avatar-csrf')
  expect(queryClient.getQueryData(['profile', 'real', userId])).toMatchObject({ avatarUrl: null })
})

it.each(['user', 'logout', 'switch'] as const)(
  'aborts in-flight storage PUT on %s and ignores its late success',
  async (reason) => {
    const { queryClient } = await setup()
    let release!: (response: Response) => void
    const late = new Promise<Response>((resolve) => (release = resolve))
    const direct = vi.spyOn(globalThis, 'fetch').mockReturnValue(late)
    const confirm = vi.fn()
    const another = { ...testSession.account, userId: '16af0bc2-c807-4ffb-a609-f86c056fa002' }
    server.use(
      http.put(endpoint, () => {
        confirm()
        return new HttpResponse(null, { status: 204 })
      }),
      http.post('/api/v1/auth/logout', () => new HttpResponse(null, { status: 204 })),
      http.get('/api/v1/me', () => HttpResponse.json({ ...testSession, account: another })),
      http.put(storage, () => new HttpResponse(null)),
    )
    start()
    await waitFor(() => expect(direct).toHaveBeenCalledTimes(1))
    const signal = direct.mock.calls[0][1]?.signal
    await act(async () => {
      if (reason === 'user')
        fireEvent.click(screen.getByRole('button', { name: 'Отменить загрузку' }))
      if (reason === 'logout') await logoutSession()
      if (reason === 'switch') {
        server.use(...testOwnProfileHandlers(another.userId).handlers)
        await syncSessionAccount(realSessionRecovery.current()!.signal).catch(() => undefined)
      }
      expect(signal?.aborted).toBe(true)
      release(new Response())
    })
    expect(confirm).not.toHaveBeenCalled()
    if (reason === 'switch') {
      await waitFor(() =>
        expect(queryClient.getQueryData(['profile', 'real', another.userId])).toMatchObject({
          avatarUrl: null,
        }),
      )
    }
  },
)

it('places the upload box in the photo grid', () => {
  const profile = {
    ...testOwnProfileHandlers(userId).profile,
    userId,
    state: 'INCOMPLETE' as const,
    photos: [{ id: userId, position: 1, url: currentUrl }],
    privacy: {
      discoveryEnabled: true,
      showAcademicGroup: false,
      profileAccess: 'MATCHES_ONLY' as const,
    },
  }
  renderWithProviders(<ProfileMediaEditor profile={profile} />)
  const photos = screen.getByRole('region', { name: 'Фотографии' })
  const input = within(photos).getByLabelText('Загрузить фото')
  expect(input.closest('section')?.parentElement).toHaveClass('grid-cols-3')
})

it('does not offer a fourth photo upload', async () => {
  const fixture = testOwnProfileHandlers(userId)
  renderWithProviders(
    <ProfileMediaEditor
      profile={{
        ...fixture.profile,
        photos: [1, 2, 3].map((position) => ({ id: userId, position, url: currentUrl })),
      }}
    />,
  )
  const photos = within(screen.getByRole('region', { name: 'Фотографии' }))
  expect(photos.getAllByRole('img')).toHaveLength(3)
  expect(photos.queryByLabelText('Загрузить фото')).not.toBeInTheDocument()
})
