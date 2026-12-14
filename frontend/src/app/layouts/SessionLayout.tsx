import { useEffect } from 'react'
import { useQuery } from '@tanstack/react-query'
import { notificationQueries } from '@/entities/notification'
import { pushOperation, pushSupported, restorePush } from '@/shared/lib/push/push'
import { useSessionStore } from '@/entities/session'

import type { Role } from '@/entities/session'
import type { components } from '@/shared/api'

import { AppShell } from './AppShell'

const shellRoles = {
  ADMIN: 'admin',
  TEACHER: 'teacher',
  STUDENT: 'student',
} satisfies Record<components['schemas']['Role'], Role>

export function SessionLayout() {
  const account = useSessionStore((state) => state.account)

  useQuery(notificationQueries.unreadCount(account?.userId))
  const accountId = account?.userId
  useEffect(() => {
    if (!accountId || !pushSupported()) return
    void pushOperation(() =>
      restorePush(accountId, () => {
        const state = useSessionStore.getState()
        return (
          state.status === 'authenticated' &&
          !state.loggingOut &&
          state.account?.userId === accountId
        )
      }),
    ).catch(() => undefined)
  }, [accountId])

  if (!account) return null

  const role = shellRoles[account.role]
  const profileReady = account.profileState === 'COMPLETE'

  return <AppShell accountId={account.userId} role={role} profileReady={profileReady} />
}
