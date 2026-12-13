import { useEffect } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { notificationKeys } from '@/entities/notification'
import { useDemoSessionStore } from '@/entities/session'

import { AppShell } from './AppShell'

export function AppLayout() {
  const role = useDemoSessionStore((state) => state.role)
  const cache = useQueryClient()
  useEffect(() => {
    if (!import.meta.env.DEV || !role) return
    let dispose: (() => void) | undefined
    let active = true
    void import('@/app/mocks/data/notifications').then(async ({ listenMockNotifications }) => {
      const { mockProfiles } = await import('@/app/mocks/data/profiles')
      if (!active) return
      dispose = listenMockNotifications((userId) => {
        if (userId !== mockProfiles[role].userId) return
        void cache.invalidateQueries({
          queryKey: notificationKeys.list(undefined, role),
          exact: true,
        })
        void cache.invalidateQueries({
          queryKey: notificationKeys.unreadCount(undefined, role),
          exact: true,
        })
      })
      void cache.invalidateQueries({
        queryKey: notificationKeys.list(undefined, role),
        exact: true,
      })
      void cache.invalidateQueries({
        queryKey: notificationKeys.unreadCount(undefined, role),
        exact: true,
      })
    })
    return () => {
      active = false
      dispose?.()
    }
  }, [cache, role])
  return role ? <AppShell role={role} /> : null
}
