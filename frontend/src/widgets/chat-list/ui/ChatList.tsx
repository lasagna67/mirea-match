import type { Role } from '@/entities/session'

import { useEffect, useState } from 'react'

import { useInfiniteQuery } from '@tanstack/react-query'

import { MessageCircle, Search, SearchX } from 'lucide-react'

import { Link } from 'react-router'

import { ChatListItem, chatQueries } from '@/entities/chat'

import { Button } from '@/shared/ui/button'

type ChatListProps = {
  role: Role
  activeChatId?: string
}

export function ChatList({ role, activeChatId }: ChatListProps) {
  const [search, setSearch] = useState('')

  const [debouncedSearch, setDebouncedSearch] = useState('')

  useEffect(() => {
    const timeout = window.setTimeout(() => {
      setDebouncedSearch(search.trim())
    }, 300)

    return () => window.clearTimeout(timeout)
  }, [search])

  const chats = useInfiniteQuery(chatQueries.pages(role, debouncedSearch))
  const items = chats.data?.pages.flatMap((page) => page.items) ?? []

  return (
    <section
      aria-label="Список переписок"
      className="flex h-full min-h-0 min-w-0 flex-col overflow-hidden bg-background"
    >
      {/* Search */}
      <div className="min-w-0 shrink-0 p-4">
        <div className="flex items-center gap-2 rounded-xl border border-border bg-surface px-3 py-3">
          <Search size={18} className="shrink-0 text-muted" />

          <input
            type="search"
            aria-label="Поиск по чатам"
            placeholder="Поиск по имени"
            value={search}
            maxLength={80}
            onChange={(event) => setSearch(event.target.value)}
            className="w-full min-w-0 flex-1 bg-transparent text-sm text-foreground outline-none placeholder:text-muted"
          />
        </div>
      </div>

      {/* List */}
      <div className="min-h-0 min-w-0 flex-1 overflow-x-hidden overflow-y-auto overscroll-y-contain px-2 pb-4">
        {chats.isPending ? (
          <div role="status" aria-label="Загрузка чатов" className="space-y-2 px-2">
            {Array.from({ length: 5 }, (_, index) => (
              <div key={index} className="h-20 animate-pulse rounded-xl bg-tag" />
            ))}
          </div>
        ) : chats.isError && !chats.data ? (
          <div className="space-y-4 p-6 text-center">
            <p className="text-sm text-error">{chats.error.message}</p>

            <Button className="w-full" onClick={() => void chats.refetch()}>
              Повторить
            </Button>
          </div>
        ) : items.length ? (
          <div className="space-y-1">
            {items.map((chat) => (
              <ChatListItem key={chat.chatId} chat={chat} active={chat.chatId === activeChatId} />
            ))}
          </div>
        ) : (
          <div className="space-y-3 px-5 py-12 text-center">
            {debouncedSearch ? (
              <SearchX size={36} className="mx-auto text-muted" />
            ) : (
              <MessageCircle size={36} className="mx-auto text-primary" />
            )}

            <h2 className="font-extrabold">
              {debouncedSearch ? 'Ничего не найдено' : 'Сообщений пока нет'}
            </h2>

            <p className="text-sm leading-relaxed text-muted">
              {debouncedSearch
                ? 'Попробуй другое имя.'
                : 'Здесь будут отображаться твои личные диалоги.'}
            </p>

            {!debouncedSearch && role === 'student' && (
              <Link to="/matches" className="inline-block text-sm font-bold text-primary">
                Перейти к мэтчам
              </Link>
            )}
          </div>
        )}
        {chats.hasNextPage && (
          <Button
            size="sm"
            variant="secondary"
            className="mt-2 w-full"
            loading={chats.isFetchingNextPage}
            onClick={() => void chats.fetchNextPage()}
          >
            {chats.isFetchNextPageError ? 'Повторить загрузку' : 'Загрузить ещё чаты'}
          </Button>
        )}
      </div>
    </section>
  )
}
