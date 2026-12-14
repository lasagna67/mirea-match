import { env } from '@/shared/config/env'

import { Moon, Sun } from 'lucide-react'
import { Link, NavLink } from 'react-router'

import { useDemoSessionStore } from '@/entities/session'

import type { Role } from '@/entities/session'
import { cn } from '@/shared/lib/cn'

import { useEffect } from 'react'
import type { ReactNode } from 'react'
import { useLocation } from 'react-router'

import { getSearchPath, readSearchParams, useSearchNavigationStore } from '@/entities/discovery'

import { navigationItems } from '../config/navigation'

import { useQuery } from '@tanstack/react-query'

import { matchQueries } from '@/entities/match'

import { chatQueries } from '@/entities/chat'

import { useThemeStore } from '@/shared/model/theme.store'
import { Brand } from '@/shared/ui/brand'

type NavigationProps = {
  role: Role
  unread?: string[]
  accountAction?: ReactNode
  profileReady?: boolean
  fullScreenChat?: boolean
}

export function Navigation({
  role,
  unread = [],
  accountAction,
  profileReady = true,
  fullScreenChat = false,
}: NavigationProps) {
  const items = navigationItems.filter(
    (item) =>
      item.roles.includes(role) &&
      (profileReady ||
        item.id === 'profile' ||
        item.id === 'reports' ||
        (item.id === 'events' && role !== 'student')),
  )
  const theme = useThemeStore((state) => state.theme)
  const toggleTheme = useThemeStore((state) => state.toggleTheme)

  const isStudent = role === 'student'

  const { pathname, search } = useLocation()

  const { data: incomingLikes } = useQuery({
    ...matchQueries.incoming(),

    enabled: profileReady && role === 'student',
  })

  const hasIncomingLikes = Boolean(incomingLikes?.items.length)

  const demo = useDemoSessionStore((state) => Boolean(state.role))
  const { data: chats } = useQuery({
    ...chatQueries.list(role),

    enabled: profileReady && (!env.enableMocks || demo),
  })

  const unreadMessagesCount =
    chats?.items.reduce((total, chat) => total + (chat.unreadCount ?? 0), 0) ?? 0

  const lastSearchPath = useSearchNavigationStore((state) => state.lastSearchPath)

  const rememberSearch = useSearchNavigationStore((state) => state.rememberSearch)

  const isSearchRoute = pathname === '/search' || pathname.startsWith('/search/')

  const searchPath =
    isSearchRoute && (pathname === '/search' || pathname === '/search/filters' || Boolean(search))
      ? getSearchPath(readSearchParams(new URLSearchParams(search)))
      : lastSearchPath

  useEffect(() => {
    if (isSearchRoute) {
      rememberSearch(searchPath)
    }
  }, [isSearchRoute, searchPath, rememberSearch])

  return (
    <header
      data-desktop-header
      className="contents md:relative md:z-20 md:grid md:shrink-0 md:grid-cols-[1fr_auto_1fr] md:items-center md:gap-3 md:border-b md:border-border md:bg-background md:px-5 md:pt-[env(safe-area-inset-top)] lg:gap-6 lg:px-8"
    >
      <Link
        to={profileReady ? (isStudent ? '/search' : '/events') : '/onboarding'}
        className="hidden w-fit md:inline-flex"
      >
        <Brand />
      </Link>
      <nav
        aria-label="Основная навигация"
        className={cn(
          'order-last shrink-0 border-t border-border bg-background pb-[env(safe-area-inset-bottom)] md:order-none md:border-0 md:p-0',
          (fullScreenChat || !items.length) && 'max-md:hidden',
        )}
      >
        <div className="flex h-[62px] gap-1 px-1.5 md:h-[var(--app-header-height)] md:items-center md:px-0 lg:gap-2">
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
                    'md:h-11 md:flex-none md:flex-row md:gap-2',
                    'md:rounded-button md:px-3 md:pt-0 md:text-sm lg:px-4',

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
                      <Icon
                        size={20}
                        strokeWidth={1.8}
                        aria-hidden="true"
                        className="lg:size-[22px]"
                      />

                      {hasUnread && (
                        <span
                          className="absolute -top-0.5 -right-2 size-1.5 rounded-full bg-primary"
                          aria-hidden="true"
                        />
                      )}
                    </span>

                    <span className="max-w-full truncate md:max-lg:sr-only">{label}</span>
                  </>
                )}
              </NavLink>
            )
          })}
        </div>
      </nav>
      <div
        className={cn(
          'relative z-20 order-first flex shrink-0 items-center justify-end gap-1 bg-background pt-[env(safe-area-inset-top)] pr-3 md:order-none md:p-0',
          !accountAction && 'max-md:hidden',
        )}
      >
        <button
          type="button"
          aria-label="Тёмная тема"
          aria-pressed={theme === 'dark'}
          onClick={toggleTheme}
          className="hidden size-11 items-center justify-center rounded-full text-secondary hover:bg-selected focus-visible:ring-2 focus-visible:ring-primary md:flex"
        >
          {theme === 'dark' ? <Sun size={22} /> : <Moon size={22} />}
        </button>
        {accountAction}
      </div>
    </header>
  )
}
