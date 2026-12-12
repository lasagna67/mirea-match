import { Blend } from 'lucide-react'
import { NavLink } from 'react-router'

import type { Role } from '@/entities/session'
import { cn } from '@/shared/lib/cn'

import { useEffect } from 'react'
import { useLocation } from 'react-router'

import { getSearchPath, readSearchParams, useSearchNavigationStore } from '@/entities/discovery'

import { navigationItems } from '../config/navigation'

import { useQuery } from '@tanstack/react-query'

import { matchQueries } from '@/entities/match'

import { chatQueries } from '@/entities/chat'

import { env } from '@/shared/config/env'

type NavigationProps = {
  role: Role
  unread?: string[]
}

export function Navigation({ role, unread = [] }: NavigationProps) {
  const items = navigationItems.filter((item) => item.roles.includes(role))

  const isStudent = role === 'student'

  const { pathname, search } = useLocation()

  const { data: incomingLikes } = useQuery({
    ...matchQueries.incoming(),

    enabled: env.enableMocks && role === 'student',
  })

  const hasIncomingLikes = Boolean(incomingLikes?.items.length)

  const { data: chats } = useQuery({
    ...chatQueries.list(role),

    enabled: env.enableMocks && (role === 'student' || role === 'teacher'),
  })

  const unreadMessagesCount =
    chats?.items.reduce((total, chat) => total + (chat.unreadCount ?? 0), 0) ?? 0

  const lastSearchPath = useSearchNavigationStore((state) => state.lastSearchPath)

  const rememberSearch = useSearchNavigationStore((state) => state.rememberSearch)

  const isSearchRoute = pathname === '/search' || pathname.startsWith('/search/')

  const searchPath = !env.enableMocks
    ? '/search'
    : isSearchRoute
      ? getSearchPath(readSearchParams(new URLSearchParams(search)))
      : lastSearchPath

  useEffect(() => {
    if (env.enableMocks && isSearchRoute) {
      rememberSearch(searchPath)
    }
  }, [isSearchRoute, searchPath, rememberSearch])

  return (
    <nav
      aria-label="Основная навигация"
      className={cn(
        'shrink-0 border-t border-border bg-background',
        'pb-[env(safe-area-inset-bottom)]',
        'md:order-first md:w-60 md:border-t-0 md:border-r md:p-4',
      )}
    >
      <div className="mb-8 hidden items-center gap-2 px-3 py-2 md:flex">
        <Blend size={28} className="text-primary" strokeWidth={2.5} />

        <span className="text-xl font-extrabold text-foreground">Matcher</span>
      </div>

      <div className="flex h-[62px] gap-1 px-1.5 md:h-auto md:flex-col md:gap-1.5 md:px-0">
        {items.map(({ id, label, path, icon: Icon }) => {
          const hasUnread =
            id === 'matches'
              ? hasIncomingLikes
              : id === 'chats'
                ? unreadMessagesCount > 0
                : unread.includes(id)

          return (
            <NavLink
              key={id}
              to={id === 'search' ? searchPath : path}
              aria-label={hasUnread ? `${label}, есть новые уведомления` : label}
              className={({ isActive }) =>
                cn(
                  'relative flex min-w-0 flex-1 flex-col items-center',
                  'gap-[5px] pt-[9px] text-[11px] leading-4',
                  'transition-colors',
                  'focus-visible:ring-2 focus-visible:ring-primary focus-visible:outline-none',
                  'md:h-11 md:flex-none md:flex-row md:gap-3',
                  'md:rounded-button md:px-3 md:pt-0 md:text-sm',

                  !isStudent && 'my-1 rounded-md pt-[5px] md:my-0',

                  isActive
                    ? 'font-bold text-primary md:bg-selected'
                    : 'font-medium text-secondary md:hover:bg-surface',

                  isActive && !isStudent && 'bg-selected',
                )
              }
            >
              {({ isActive }) => (
                <>
                  {isActive && isStudent && (
                    <span
                      className="absolute -top-px h-[3px] w-7 rounded-full bg-primary md:hidden"
                      aria-hidden="true"
                    />
                  )}

                  <span className="relative">
                    <Icon size={20} strokeWidth={1.8} aria-hidden="true" />

                    {hasUnread && (
                      <span
                        className="absolute -top-0.5 -right-2 size-1.5 rounded-full bg-primary"
                        aria-hidden="true"
                      />
                    )}
                  </span>

                  <span>{label}</span>
                </>
              )}
            </NavLink>
          )
        })}
      </div>
    </nav>
  )
}
