import { UserRound } from 'lucide-react'
import { Link } from 'react-router'

import { useSessionStore } from '@/entities/session'

import { AppShell } from './AppShell'
import { SessionLogout } from './SessionLogout'

export function SessionLayout() {
  const account = useSessionStore((state) => state.account)

  if (!account) return null

  const role = account.roles.includes('ADMIN')
    ? 'admin'
    : account.roles.includes('TEACHER')
      ? 'teacher'
      : 'student'
  const profileReady = account.profileState === 'COMPLETE'

  return (
    <AppShell
      accountId={account.userId}
      role={role}
      profileReady={profileReady}
      accountAction={
        <details className="relative">
          <summary
            aria-label="Меню аккаунта"
            className="flex size-11 cursor-pointer list-none items-center justify-center rounded-full text-secondary hover:bg-selected focus-visible:ring-2 focus-visible:ring-primary [&::-webkit-details-marker]:hidden"
          >
            <UserRound size={22} aria-hidden="true" />
          </summary>
          <div className="absolute top-full right-0 z-30 w-64 max-w-[calc(100vw-2rem)] space-y-3 rounded-card border border-border bg-background p-4 shadow-lg">
            <p className="text-sm wrap-anywhere text-secondary">{account.email}</p>
            {profileReady && (
              <Link
                to="/profile/settings"
                className="block rounded-button py-2 font-semibold text-primary"
                onClick={(event) => event.currentTarget.closest('details')?.removeAttribute('open')}
              >
                Настройки аккаунта
              </Link>
            )}
            <SessionLogout />
          </div>
        </details>
      }
    />
  )
}
