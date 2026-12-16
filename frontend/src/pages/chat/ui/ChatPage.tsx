import { useQuery } from '@tanstack/react-query'

import { Navigate, useNavigate, useParams } from 'react-router'

import { chatQueries, useChatConnection, useChatSession } from '@/entities/chat'

import type { Role } from '@/entities/session'

import { ChatList } from '@/widgets/chat-list'
import { ChatThread } from '@/widgets/chat-thread'

import { Avatar } from '@/shared/ui/avatar'
import { Button } from '@/shared/ui/button'
import { PageHeader } from '@/shared/ui/page-header'

import { ReportUserButton } from '@/features/report-user'

type ChatContentProps = {
  role: Role
  chatId: string
}

function ChatContent({ role, chatId }: ChatContentProps) {
  const navigate = useNavigate()

  const chat = useQuery({
    ...chatQueries.detail(role, chatId),
    select: ({ chatId, participant, unreadCount, peerLastReadMessageId, readOnly }) => ({
      chatId,
      participant,
      unreadCount,
      peerLastReadMessageId,
      readOnly,
    }),
  })

  function goBack() {
    navigate('/chats', {
      replace: true,
    })
  }

  return (
    <section className="flex h-full min-h-0 w-full min-w-0 flex-col overflow-hidden bg-background md:grid md:grid-cols-[320px_minmax(0,1fr)] md:grid-rows-[minmax(0,1fr)] xl:grid-cols-[360px_minmax(0,1fr)]">
      {/* Desktop chat list */}
      <aside className="hidden min-h-0 min-w-0 flex-col overflow-hidden border-r border-border md:flex">
        <PageHeader title="Сообщения" className="h-16 min-h-16 border-b border-border px-4 py-0" />

        <div className="min-h-0 min-w-0 flex-1">
          <ChatList role={role} activeChatId={chatId} />
        </div>
      </aside>

      {/* Current conversation */}
      <div className="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
        <PageHeader
          onBack={goBack}
          action={
            chat.data ? (
              <ReportUserButton
                key={chat.data.participant.userId}
                targetUserId={chat.data.participant.userId}
              />
            ) : undefined
          }
          className="h-16 min-h-16 border-b border-border px-4 py-0 [&>button]:size-10 md:[&>button]:hidden"
          title={
            chat.data ? (
              <span className="flex min-w-0 items-center gap-3">
                <Avatar
                  name={chat.data.participant.displayName}
                  src={chat.data.participant.avatarUrl ?? undefined}
                  loading="eager"
                  size="md"
                />

                <span className="min-w-0 flex-1">
                  <span className="block truncate text-sm font-extrabold">
                    {chat.data.participant.displayName}
                  </span>

                  <span className="block text-xs font-normal text-muted">Личный диалог</span>
                </span>
              </span>
            ) : (
              'Диалог'
            )
          }
        />

        {chat.isPending ? (
          <div
            role="status"
            aria-label="Загрузка диалога"
            className="flex flex-1 flex-col gap-4 bg-surface p-4"
          >
            <div className="h-16 w-3/4 animate-pulse rounded-2xl bg-tag" />

            <div className="ml-auto h-12 w-2/3 animate-pulse rounded-2xl bg-tag" />
          </div>
        ) : chat.isError && !chat.data ? (
          <div className="flex flex-1 flex-col items-center justify-center gap-4 p-6 text-center">
            <h2 className="font-extrabold">Диалог недоступен</h2>

            <p className="text-sm text-error">{chat.error.message}</p>

            <Button onClick={() => void chat.refetch()}>Повторить</Button>

            <Button variant="secondary" onClick={goBack}>
              К сообщениям
            </Button>
          </div>
        ) : chat.data ? (
          <ChatThread role={role} chat={chat.data} />
        ) : null}
      </div>
    </section>
  )
}

export function ChatPage() {
  const { chatId = '' } = useParams()

  const { role } = useChatSession()
  const deleted = useChatConnection((state) => state.deleted.has(chatId))

  if (!role) {
    return <Navigate to="/events" replace />
  }

  if (!chatId || deleted) {
    return <Navigate to="/chats" replace />
  }

  return <ChatContent key={chatId} role={role} chatId={chatId} />
}
