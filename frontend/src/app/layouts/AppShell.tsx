import { useEffect, useRef } from 'react'
import type { ReactNode } from 'react'
import { Outlet, useMatch } from 'react-router'

import type { Role } from '@/entities/session'
import { cn } from '@/shared/lib/cn'
import { Navigation } from '@/widgets/navigation'

type AppShellProps = {
  role: Role
  profileReady?: boolean
  accountAction?: ReactNode
  accountId?: string
}

export function AppShell({ role, profileReady = true, accountAction, accountId }: AppShellProps) {
  const fullScreenChat = Boolean(useMatch('/chats/:chatId')) && !accountId
  const shell = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const element = shell.current
    const viewport = window.visualViewport
    if (!fullScreenChat || !element || !viewport) return

    // Safari can resize only the visual viewport while the software keyboard is open.
    function updateViewport() {
      if (!element || !viewport) return
      if (viewport.scale !== 1) {
        element.style.removeProperty('--chat-viewport-height')
        element.style.removeProperty('--chat-viewport-top')
        return
      }
      element.style.setProperty('--chat-viewport-height', `${viewport.height}px`)
      element.style.setProperty('--chat-viewport-top', `${viewport.offsetTop}px`)
    }

    updateViewport()
    viewport.addEventListener('resize', updateViewport)
    viewport.addEventListener('scroll', updateViewport)
    return () => {
      viewport.removeEventListener('resize', updateViewport)
      viewport.removeEventListener('scroll', updateViewport)
      element.style.removeProperty('--chat-viewport-height')
      element.style.removeProperty('--chat-viewport-top')
    }
  }, [fullScreenChat])

  return (
    <div
      ref={shell}
      className={cn(
        'flex h-dvh w-full min-w-0 flex-col overflow-hidden bg-background',
        fullScreenChat &&
          'max-md:fixed max-md:inset-x-0 max-md:top-[var(--chat-viewport-top,0px)] max-md:h-[var(--chat-viewport-height,100dvh)]',
      )}
    >
      <Navigation
        role={role}
        profileReady={profileReady}
        accountAction={accountAction}
        fullScreenChat={fullScreenChat}
      />
      <main
        id="main-content"
        className={cn(
          'min-h-0 min-w-0 flex-1',
          fullScreenChat
            ? 'overflow-hidden max-md:pt-[env(safe-area-inset-top)]'
            : 'overflow-x-hidden overflow-y-auto overscroll-y-contain',
        )}
      >
        <Outlet key={accountId} />
      </main>
    </div>
  )
}
