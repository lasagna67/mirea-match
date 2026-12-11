import { screen, waitFor, within } from '@testing-library/react'
import { http } from 'msw'
import { expect, it, vi } from 'vitest'

import { routes } from '@/app/router/routes'
import { renderWithProviders } from '@/app/testing/render-with-providers'
import { server } from '@/app/testing/server'
import { useDemoSessionStore } from '@/entities/session'

it('sends a trimmed message and displays it in the thread', async () => {
  const capture = vi.fn()
  server.use(
    http.post('/api/v1/chats/:chatId/messages', async ({ request, params }) => {
      capture(params.chatId, request.headers.get('X-Demo-Role'), await request.clone().json())
    }),
  )
  useDemoSessionStore.getState().login('student')
  const { user } = renderWithProviders(null, { routes, path: '/chats/demo-chat-alexander' })
  const thread = within(await screen.findByRole('main'))
  expect(await thread.findByText('Привет! Собираешься на хакатон?')).toBeVisible()

  const composer = await screen.findByRole('textbox', { name: 'Сообщение' })
  const send = screen.getByRole('button', { name: 'Отправить сообщение' })
  expect(send).toBeDisabled()
  await user.type(composer, '  Да, увидимся там!  ')
  await user.click(send)

  expect(await screen.findByText('Да, увидимся там!')).toBeVisible()
  await waitFor(() => expect(composer).toHaveValue(''))
  expect(capture).toHaveBeenCalledExactlyOnceWith('demo-chat-alexander', 'student', {
    text: 'Да, увидимся там!',
    clientMessageId: expect.any(String),
  })
})
