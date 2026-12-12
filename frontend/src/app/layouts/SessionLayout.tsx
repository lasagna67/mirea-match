import { useSessionStore } from '@/entities/session'

import { AppShell } from './AppShell'
import { SessionAccountMenu } from './SessionAccountMenu'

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
      accountAction={<SessionAccountMenu email={account.email} profileReady={profileReady} />}
    />
  )
}
