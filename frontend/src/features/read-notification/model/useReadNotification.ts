import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'

import { notificationApi, notificationKeys } from '@/entities/notification'
import { getProfileSession } from '@/entities/profile'
import type { Role } from '@/entities/session'

export function useReadNotification(accountId?: string, demoRole?: Role) {
  const cache = useQueryClient()
  const mutation = useMutation({
    mutationKey: [...notificationKeys.list(accountId, demoRole), 'read'],
    retry: false,
    mutationFn: async (notificationId: string | undefined) => {
      const session = getProfileSession(accountId ?? '', demoRole)
      if (!session) throw new DOMException('Session changed', 'AbortError')
      await notificationApi.markRead(notificationId, session.signal, demoRole)
      session.signal.throwIfAborted()
      if (getProfileSession(accountId ?? '', demoRole)?.signal !== session.signal) {
        throw new DOMException('Session changed', 'AbortError')
      }
    },
    onSuccess: () =>
      Promise.all([
        cache.invalidateQueries({
          queryKey: notificationKeys.list(accountId, demoRole),
          exact: true,
          refetchType: 'all',
        }),
        cache.invalidateQueries({
          queryKey: notificationKeys.unreadCount(accountId, demoRole),
          exact: true,
          refetchType: 'all',
        }),
      ]),
  })
  const { reset } = mutation
  useEffect(() => reset(), [accountId, demoRole, reset])
  return mutation
}
