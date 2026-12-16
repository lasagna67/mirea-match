import { memo } from 'react'

import { Check, CheckCheck, Reply } from 'lucide-react'

import { cn } from '@/shared/lib/cn'

import type { ChatMessage } from '../model/types'

type MessageBubbleProps = {
  message: ChatMessage
  isMine: boolean
  read?: boolean

  replyTo?: ChatMessage
  replyAuthor?: string

  onReply?: (message: ChatMessage) => void
}

export const MessageBubble = memo(function MessageBubble({
  message,
  isMine,
  read,
  replyTo,
  replyAuthor,
  onReply,
}: MessageBubbleProps) {
  const time = new Intl.DateTimeFormat('ru-RU', {
    hour: '2-digit',
    minute: '2-digit',
  }).format(new Date(message.sentAt))

  return (
    <div
      className={cn(
        'group flex items-center gap-2',

        isMine ? 'flex-row-reverse' : 'flex-row',
      )}
    >
      <div
        className={cn(
          'max-w-[85%] min-w-0 space-y-2 rounded-2xl px-3.5 py-2.5 md:max-w-[75%]',

          isMine
            ? 'rounded-br-sm bg-primary text-on-primary'
            : 'rounded-bl-sm border border-border bg-background text-foreground',
        )}
      >
        {message.replyToId && (
          <div
            className={cn(
              'rounded-lg border-l-2 px-2.5 py-2',

              isMine ? 'border-on-primary/70 bg-on-primary/10' : 'border-primary bg-selected',
            )}
          >
            {replyAuthor && (
              <p
                className={cn(
                  'text-xs font-bold',

                  isMine ? 'text-on-primary' : 'text-primary',
                )}
              >
                {replyAuthor}
              </p>
            )}

            <p className="line-clamp-2 text-xs">
              {replyTo?.text ?? 'Исходное сообщение недоступно'}
            </p>
          </div>
        )}

        <p className="text-sm leading-relaxed wrap-break-word whitespace-pre-wrap">
          {message.text}
        </p>

        <div
          className={cn(
            'flex items-center justify-end gap-1 text-[10px]',

            isMine ? 'text-on-primary/75' : 'text-muted',
          )}
        >
          <time dateTime={message.sentAt}>{time}</time>

          {isMine &&
            (read ? (
              <CheckCheck size={13} aria-label="Прочитано" />
            ) : (
              <Check size={13} aria-label="Отправлено" />
            ))}
        </div>
      </div>

      {onReply && (
        <button
          type="button"
          aria-label="Ответить на сообщение"
          onClick={() => onReply(message)}
          className="flex size-8 shrink-0 items-center justify-center rounded-full text-muted hover:text-primary focus-visible:ring-2 focus-visible:ring-primary"
        >
          <Reply size={17} />
        </button>
      )}
    </div>
  )
})
