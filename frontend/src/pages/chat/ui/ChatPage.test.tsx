import { act, screen, waitFor, within } from '@testing-library/react'
import { http } from 'msw'
import { expect, it, vi } from 'vitest'

import { routes } from '@/app/router/routes'
import { renderWithProviders } from '@/app/testing/render-with-providers'
import { server } from '@/app/testing/server'
import { mockMessages } from '@/app/mocks/data/chats'
import { useDemoSessionStore } from '@/entities/session'

it('sends a trimmed message and displays it in the thread', async () => {
  const capture = vi.fn()
  server.use(
    http.post('/api/v1/chats/:chatId/messages', ({ request, params }) => {
      capture(params.chatId, request.method)
    }),
  )
  useDemoSessionStore.getState().login('student')
  const { user } = renderWithProviders(null, {
    routes,
    path: '/chats/88266dd2-db4f-5e07-9d29-1ecfaf5500fa',
  })
  const thread = within(await screen.findByRole('main'))
  expect(await thread.findByText('Привет! Собираешься на хакатон?')).toBeVisible()

  const composer = await screen.findByRole('textbox', { name: 'Сообщение' })
  const send = screen.getByRole('button', { name: 'Отправить сообщение' })
  expect(send).toBeDisabled()
  await user.type(composer, '  Да, увидимся там!  ')
  await user.click(send)

  expect(await screen.findByText('Да, увидимся там!')).toBeVisible()
  await waitFor(() => expect(composer).toHaveValue(''))
  expect(capture).not.toHaveBeenCalled()
  expect(mockMessages.get('88266dd2-db4f-5e07-9d29-1ecfaf5500fa')?.at(-1)).toMatchObject({
    senderUserId: 'd48b72dd-f191-4d2a-abb8-13213955e996',
    text: 'Да, увидимся там!',
    clientMessageId: expect.stringMatching(/^[\da-f-]{36}$/i),
  })
})

it('tracks the visible chat viewport and releases it after navigation', async () => {
  const viewport = Object.assign(new EventTarget(), { height: 812, offsetTop: 0, scale: 1 })
  const removeListener = vi.spyOn(viewport, 'removeEventListener')
  vi.stubGlobal('visualViewport', viewport)
  try {
    useDemoSessionStore.getState().login('student')
    const { router } = renderWithProviders(null, {
      routes,
      path: '/chats/88266dd2-db4f-5e07-9d29-1ecfaf5500fa',
    })
    const shell = (await screen.findByRole('main')).parentElement!
    await waitFor(() => {
      expect(shell.style.getPropertyValue('--chat-viewport-height')).toBe('812px')
    })

    Object.assign(viewport, { height: 440, offsetTop: 18 })
    viewport.dispatchEvent(new Event('resize'))
    expect(shell.style.getPropertyValue('--chat-viewport-height')).toBe('440px')
    expect(shell.style.getPropertyValue('--chat-viewport-top')).toBe('18px')

    viewport.scale = 1.25
    viewport.dispatchEvent(new Event('scroll'))
    expect(shell.style.getPropertyValue('--chat-viewport-height')).toBe('')
    expect(shell.style.getPropertyValue('--chat-viewport-top')).toBe('')

    viewport.scale = 1
    viewport.dispatchEvent(new Event('resize'))
    await act(() => router.navigate('/chats'))
    expect(shell.style.getPropertyValue('--chat-viewport-height')).toBe('')
    expect(removeListener).toHaveBeenCalledWith('resize', expect.any(Function))
    expect(removeListener).toHaveBeenCalledWith('scroll', expect.any(Function))
  } finally {
    vi.unstubAllGlobals()
  }
})
