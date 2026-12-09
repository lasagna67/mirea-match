import { Outlet } from 'react-router'

import type { Role } from '@/entities/session'
import { Navigation } from '@/widgets/navigation'

type AppLayoutProps = {
  role: Role
}

export function AppLayout({ role }: AppLayoutProps) {
  return (
    <div className="flex h-dvh flex-col overflow-hidden bg-background md:flex-row">
      <main id="main-content" className="min-h-0 min-w-0 flex-1 overflow-y-auto">
        <Outlet />
      </main>

      <Navigation role={role} unread={['matches', 'chats']} />
    </div>
  )
}
