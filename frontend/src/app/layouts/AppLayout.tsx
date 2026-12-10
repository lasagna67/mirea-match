import { Outlet } from 'react-router'

import { useDemoSessionStore } from '@/entities/session'
import { Navigation } from '@/widgets/navigation'

export function AppLayout() {
  const role = useDemoSessionStore((state) => state.role)

  if (!role) {
    return null
  }

  return (
    <div className="flex h-dvh w-full min-w-0 flex-col overflow-hidden bg-background md:flex-row">
      <main
        id="main-content"
        className="min-h-0 min-w-0 flex-1 overflow-x-hidden overflow-y-auto overscroll-y-contain"
      >
        <Outlet />
      </main>

      <Navigation role={role} />
    </div>
  )
}
