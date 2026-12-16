import type { Role } from '@/entities/session'

import { useEffect, useLayoutEffect, useRef, useState } from 'react'

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { MessageCircle } from 'lucide-react'

import {
  chatApi,
  chatKeys,
  chatQueries,
  mergeMessages,
  MessageBubble,
  useChatConnection,
  useChatSession,
} from '@/entities/chat'

import type { Chat, ChatMessage, MessagePage } from '@/entities/chat'

import { MessageComposer } from '@/features/send-message'

import { Button } from '@/shared/ui/button'

type ChatThreadProps = {
  role: Role
  chat: Pick<Chat, 'chatId' | 'participant' | 'unreadCount' | 'peerLastReadMessageId' | 'readOnly'>
}

const dateFormat = new Intl.DateTimeFormat('ru-RU', {
  day: 'numeric',
  month: 'long',
  year: 'numeric',
})

export function ChatThread({ role, chat }: ChatThreadProps) {
  const queryClient = useQueryClient()

  const scrollRef = useRef<HTMLDivElement>(null)
  const followLatest = useRef(true)

  const { transport, userId } = useChatSession()
  const connected = useChatConnection((state) => state.connected)
  const isTyping = useChatConnection((state) => state.typing.has(chat.chatId))

  const [replyTo, setReplyTo] = useState<ChatMessage | null>(null)

  const history = useQuery(chatQueries.messages(role, chat.chatId))

  const messages = history.data?.items ?? []

  const lastMessageId = messages.at(-1)?.messageId

  const unreadCount = chat.unreadCount ?? 0

  const earlier = useMutation({
    mutationFn: (before: string) => chatApi.getMessages(role, chat.chatId, undefined, { before }),
  })

  function mergeEarlierPage(page: MessagePage) {
    const container = scrollRef.current
    const oldHeight = container?.scrollHeight ?? 0
    const oldTop = container?.scrollTop ?? 0
    queryClient.setQueryData<MessagePage>(
      chatKeys.messages(chat.chatId),
      (current) =>
        current && {
          ...current,
          items: mergeMessages(current.items, page.items),
          nextCursor: page.nextCursor,
        },
    )
    requestAnimationFrame(() => {
      if (container?.isConnected) container.scrollTop = oldTop + container.scrollHeight - oldHeight
    })
  }

  useLayoutEffect(() => {
    const container = scrollRef.current
    if (container && followLatest.current) container.scrollTop = container.scrollHeight
  }, [lastMessageId])

  useEffect(() => {
    if (lastMessageId && unreadCount && !history.isError && connected) {
      transport.read(chat.chatId, lastMessageId)
    }
  }, [chat.chatId, connected, history.isError, lastMessageId, transport, unreadCount])

  const peerReadIndex = messages.findIndex(
    (message) => message.messageId === chat.peerLastReadMessageId,
  )
  const messagesById = new Map(messages.map((message) => [message.messageId, message]))
  const today = new Date().toDateString()

  function isOwnMessage(message: ChatMessage) {
    return message.senderUserId === userId
  }

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
      {/* История сообщений */}
      <div
        ref={scrollRef}
        onScroll={({ currentTarget: { scrollHeight, scrollTop, clientHeight } }) => {
          followLatest.current = scrollHeight - scrollTop - clientHeight <= 32
        }}
        role="region"
        aria-label="История сообщений"
        className="min-h-0 min-w-0 flex-1 overflow-x-hidden overflow-y-auto overscroll-y-contain bg-surface"
      >
        <div className="mx-auto flex min-h-full w-full max-w-[900px] min-w-0 flex-col gap-3 p-4 md:p-6">
          {history.data?.nextCursor && (
            <Button
              size="sm"
              variant="secondary"
              className="self-center"
              loading={earlier.isPending}
              onClick={() => {
                if (history.data.nextCursor) {
                  earlier.mutate(history.data.nextCursor, { onSuccess: mergeEarlierPage })
                }
              }}
            >
              {earlier.isError ? 'Повторить загрузку' : 'Загрузить предыдущие сообщения'}
            </Button>
          )}
          {history.isPending ? (
            <div role="status" aria-label="Загрузка сообщений" className="space-y-4">
              <div className="h-16 w-3/4 animate-pulse rounded-2xl bg-tag" />

              <div className="ml-auto h-12 w-2/3 animate-pulse rounded-2xl bg-tag" />

              <div className="h-20 w-3/4 animate-pulse rounded-2xl bg-tag" />
            </div>
          ) : history.isError && !history.data ? (
            <div className="my-auto space-y-4 py-8 text-center">
              <p className="text-sm text-error">{history.error.message}</p>

              <Button onClick={() => void history.refetch()}>Повторить</Button>
            </div>
          ) : messages.length ? (
            messages.map((message, index) => {
              const reply = message.replyToId ? messagesById.get(message.replyToId) : undefined

              const date = new Date(message.sentAt)

              const previous = messages[index - 1]

              const showDate =
                !previous || date.toDateString() !== new Date(previous.sentAt).toDateString()

              const mine = isOwnMessage(message)

              return (
                <div key={message.messageId} className="min-w-0 space-y-3">
                  {showDate && (
                    <p className="py-2 text-center text-xs text-muted">
                      {date.toDateString() === today ? 'Сегодня' : dateFormat.format(date)}
                    </p>
                  )}

                  <MessageBubble
                    message={message}
                    isMine={mine}
                    read={mine && index <= peerReadIndex}
                    replyTo={reply}
                    replyAuthor={
                      reply
                        ? isOwnMessage(reply)
                          ? 'Ты'
                          : chat.participant.displayName
                        : undefined
                    }
                    onReply={chat.readOnly ? undefined : setReplyTo}
                  />
                </div>
              )
            })
          ) : (
            <div className="my-auto space-y-3 py-12 text-center">
              <MessageCircle size={40} className="mx-auto text-primary" />

              <h2 className="font-extrabold">Начни разговор</h2>

              <p className="text-sm text-muted">Поздоровайся и познакомься поближе.</p>
            </div>
          )}
        </div>
      </div>

      {isTyping && (
        <p role="status" className="bg-background px-4 py-1 text-xs text-muted">
          Собеседник печатает…
        </p>
      )}

      {/* Отправка сообщения */}
      {history.data && (
        <div className="min-w-0 shrink-0">
          <MessageComposer
            chatId={chat.chatId}
            replyTo={replyTo}
            disabled={Boolean(chat.readOnly) || (history.isError && !history.data)}
            onCancelReply={() => setReplyTo(null)}
          />
        </div>
      )}
    </div>
  )
}
