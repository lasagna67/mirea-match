import { UserRound } from 'lucide-react'
import { Link } from 'react-router'

import { SessionLogout } from './SessionLogout'

export function SessionAccountMenu({
  email,
  profileReady = false,
}: {
  email: string
  profileReady?: boolean
}) {
  return (
    <details className="relative">
      <summary
        aria-label="Меню аккаунта"
        className="flex size-11 cursor-pointer list-none items-center justify-center rounded-full text-secondary hover:bg-selected focus-visible:ring-2 focus-visible:ring-primary [&::-webkit-details-marker]:hidden"
      >
        <UserRound size={22} aria-hidden="true" />
      </summary>
      <div className="absolute top-full right-0 z-30 w-64 max-w-[calc(100vw-2rem)] space-y-3 rounded-card border border-border bg-background p-4 shadow-lg">
        <p className="text-sm wrap-anywhere text-secondary">{email}</p>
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
  )
}
