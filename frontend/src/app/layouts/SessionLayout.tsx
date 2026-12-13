import { useSessionStore } from '@/entities/session'

import type { Role } from '@/entities/session'
import type { components } from '@/shared/api'

import { AppShell } from './AppShell'
import { SessionAccountMenu } from './SessionAccountMenu'

const shellRoles = {
  ADMIN: 'admin',
  TEACHER: 'teacher',
  STUDENT: 'student',
} satisfies Record<components['schemas']['Role'], Role>

export function SessionLayout() {
  const account = useSessionStore((state) => state.account)

  if (!account) return null

  const role = shellRoles[account.role]
  const profileReady = account.profileState === 'COMPLETE'

  return (
    <AppShell
      accountId={account.userId}
      role={role}
      profileReady={profileReady}
      accountAction={<SessionAccountMenu email={account.email} profileReady={profileReady} />}
    />
  )
}
