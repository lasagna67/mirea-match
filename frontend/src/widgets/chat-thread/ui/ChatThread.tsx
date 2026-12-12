import { useEffect, useRef, useState } from 'react'

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { MessageCircle } from 'lucide-react'

import { chatApi, chatKeys, chatQueries, MessageBubble } from '@/entities/chat'

import type { Chat, ChatMessage } from '@/entities/chat'

import { MessageComposer } from '@/features/send-message'

import { Button } from '@/shared/ui/button'

type ChatThreadProps = {
  role: 'student' | 'teacher'
  chat: Chat
}

export function ChatThread({ role, chat }: ChatThreadProps) {
  const queryClient = useQueryClient()

  const scrollRef = useRef<HTMLDivElement>(null)

  const lastReadAttempt = useRef<string | null>(null)

  const [replyTo, setReplyTo] = useState<ChatMessage | null>(null)

  const history = useQuery(chatQueries.messages(role, chat.chatId))

  const messages = history.data?.items ?? []

  const lastMessageId = messages.at(-1)?.messageId

  const unreadCount = chat.unreadCount ?? 0

  const read = useMutation({
    mutationFn: (messageId: string) => chatApi.markRead(role, chat.chatId, messageId),

    retry: false,

    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({
          queryKey: chatKeys.detail(chat.chatId),
        }),

        queryClient.invalidateQueries({
          queryKey: chatKeys.lists(),
        }),
      ])
    },
  })

  const markRead = read.mutate

  // Прокрутка при открытии истории
  // или появлении нового сообщения.
  useEffect(() => {
    const container = scrollRef.current

    if (container) {
      container.scrollTop = container.scrollHeight
    }
  }, [lastMessageId, history.isPending])

  // Отмечаем сообщения прочитанными
  // после загрузки истории.
  useEffect(() => {
    if (
      !lastMessageId ||
      unreadCount === 0 ||
      history.isError ||
      read.isPending ||
      lastReadAttempt.current === lastMessageId
    ) {
      return
    }

    lastReadAttempt.current = lastMessageId

    markRead(lastMessageId)
  }, [lastMessageId, unreadCount, history.isError, read.isPending, markRead])

  const messagesById = new Map(messages.map((message) => [message.messageId, message]))

  function isOwnMessage(message: ChatMessage) {
    return message.senderUserId !== chat.participant.userId
  }

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
      {/* История сообщений */}
      <div
        ref={scrollRef}
        role="region"
        aria-label="История сообщений"
        className="min-h-0 min-w-0 flex-1 overflow-x-hidden overflow-y-auto overscroll-y-contain bg-surface"
      >
        <div className="mx-auto flex min-h-full w-full max-w-[900px] min-w-0 flex-col gap-3 p-4 md:p-6">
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

              const dateLabel =
                date.toDateString() === new Date().toDateString()
                  ? 'Сегодня'
                  : new Intl.DateTimeFormat('ru-RU', {
                      day: 'numeric',
                      month: 'long',
                      year: 'numeric',
                    }).format(date)

              return (
                <div key={message.messageId} className="min-w-0 space-y-3">
                  {showDate && <p className="py-2 text-center text-xs text-muted">{dateLabel}</p>}

                  <MessageBubble
                    message={message}
                    isMine={isOwnMessage(message)}
                    replyTo={reply}
                    replyAuthor={
                      reply
                        ? isOwnMessage(reply)
                          ? 'Ты'
                          : chat.participant.displayName
                        : undefined
                    }
                    onReply={chat.readOnly ? undefined : () => setReplyTo(message)}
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

      {read.isError && lastMessageId && (
        <div className="flex items-center justify-between gap-2 bg-background px-4 py-2">
          <p className="text-xs text-error">Не удалось отметить прочтение</p>

          <button
            type="button"
            className="text-xs font-bold text-primary"
            onClick={() => markRead(lastMessageId)}
          >
            Повторить
          </button>
        </div>
      )}

      {/* Отправка сообщения */}
      {history.data && (
        <div className="min-w-0 shrink-0">
          <MessageComposer
            role={role}
            chatId={chat.chatId}
            replyTo={replyTo}
            disabled={Boolean(chat.readOnly) || history.isError}
            onCancelReply={() => setReplyTo(null)}
          />
        </div>
      )}
    </div>
  )
}
