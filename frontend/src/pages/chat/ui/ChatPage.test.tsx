import { act, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { http } from 'msw'
import { expect, it, vi } from 'vitest'

import { routes } from '@/app/router/routes'
import { renderWithProviders } from '@/app/testing/render-with-providers'
import { server } from '@/app/testing/server'
import { publishMockChat } from '@/app/mocks/data/chat-events'
import { mockMessages } from '@/app/mocks/data/chats'
import { saveMessage } from '@/app/mocks/handlers/chats'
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
  await waitFor(() => expect(send).toBeEnabled())
  await user.keyboard('{Enter}')

  expect(await screen.findByText('Да, увидимся там!')).toBeVisible()
  expect(composer).toHaveFocus()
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

it('keeps the existing message, reply draft, focus and scroll position when a message arrives', async () => {
  const chatId = '88266dd2-db4f-5e07-9d29-1ecfaf5500fa'
  useDemoSessionStore.getState().login('student')
  const { user } = renderWithProviders(null, { routes, path: `/chats/${chatId}` })
  const history = await screen.findByRole('region', { name: 'История сообщений' })
  const original = await within(history).findByText('Привет! Собираешься на хакатон?')
  const composer = screen.getByRole('textbox', { name: 'Сообщение' })
  await user.click(within(history).getByRole('button', { name: 'Ответить на сообщение' }))
  await user.type(composer, 'Мой черновик')
  await waitFor(() =>
    expect(screen.getByRole('button', { name: 'Отправить сообщение' })).toBeEnabled(),
  )
  Object.defineProperties(history, {
    scrollHeight: { value: 1000 },
    clientHeight: { value: 400 },
  })
  history.scrollTop = 100
  fireEvent.scroll(history)

  const [previous] = mockMessages.get(chatId) ?? []
  const message = {
    ...previous,
    messageId: crypto.randomUUID(),
    clientMessageId: crypto.randomUUID(),
    sentAt: new Date(Date.parse(previous.sentAt) + 60_000).toISOString(),
    text: 'Новое входящее сообщение',
  }
  const { clientMessageId, ...payload } = message
  const event = {
    type: 'message.new' as const,
    payload: { ...payload, client_message_id: clientMessageId },
  }
  act(() => {
    saveMessage(message, JSON.stringify(event))
    publishMockChat({ event, users: ['d48b72dd-f191-4d2a-abb8-13213955e996'] })
  })

  expect(await within(history).findByText(message.text)).toBeVisible()
  expect(within(history).getByText(previous.text)).toBe(original)
  expect(screen.getByRole('textbox', { name: 'Сообщение' })).toBe(composer)
  expect(composer).toHaveValue('Мой черновик')
  expect(composer).toHaveFocus()
  expect(screen.getByRole('button', { name: 'Отменить ответ' })).toBeVisible()
  expect(history.scrollTop).toBe(100)
})
