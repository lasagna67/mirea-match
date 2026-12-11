import { Link } from 'react-router'

import { Avatar } from '@/shared/ui/avatar'
import { cn } from '@/shared/lib/cn'

import type { Chat } from '../model/types'

import { formatMessageTime } from '../lib/format-message-time'

type ChatListItemProps = {
  chat: Chat
  active?: boolean
}

export function ChatListItem({ chat, active = false }: ChatListItemProps) {
  const { participant, lastMessage } = chat

  const unreadCount = chat.unreadCount ?? 0

  const isMine = lastMessage && lastMessage.senderUserId !== participant.userId

  const preview = lastMessage ? `${isMine ? 'Ты: ' : ''}${lastMessage.text}` : 'Новый диалог'

  return (
    <Link
      to={`/chats/${encodeURIComponent(chat.chatId)}`}
      aria-current={active ? 'page' : undefined}
      className={cn(
        'flex items-center gap-3 rounded-xl p-3 transition-colors focus-visible:ring-2 focus-visible:ring-primary focus-visible:outline-none',

        active ? 'bg-selected' : 'hover:bg-surface',
      )}
    >
      <Avatar name={participant.displayName} src={participant.avatarUrl ?? undefined} size="lg" />

      <div className="min-w-0 flex-1 space-y-1">
        <h3 className="truncate text-sm font-extrabold text-foreground">
          {participant.displayName}
        </h3>

        <p
          className={cn(
            'truncate text-xs',

            unreadCount > 0 ? 'font-semibold text-foreground' : 'text-muted',
          )}
        >
          {preview}
        </p>
      </div>

      <div className="flex shrink-0 flex-col items-end gap-1.5">
        {lastMessage && (
          <time dateTime={lastMessage.sentAt} className="text-xs text-muted">
            {formatMessageTime(lastMessage.sentAt)}
          </time>
        )}

        {unreadCount > 0 && (
          <span
            aria-label={`Непрочитанных сообщений: ${unreadCount}`}
            className="flex h-5 min-w-5 items-center justify-center rounded-full bg-primary px-1.5 text-[10px] font-bold text-on-primary"
          >
            {unreadCount > 99 ? '99+' : unreadCount}
          </span>
        )}
      </div>
    </Link>
  )
}
