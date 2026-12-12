import { useDemoSessionStore } from '@/entities/session'

import { AppShell } from './AppShell'

export function AppLayout() {
  const role = useDemoSessionStore((state) => state.role)
  return role ? <AppShell role={role} /> : null
}
