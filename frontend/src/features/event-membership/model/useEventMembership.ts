import { useMutation, useQueryClient } from '@tanstack/react-query'

import { discoveryKeys } from '@/entities/discovery'
import { eventApi, eventKeys } from '@/entities/event'
import type { EventDetail } from '@/entities/event'
import { normalizeApiError } from '@/shared/api'

export function useEventMembership(eventId: string, accountId?: string) {
  const queryClient = useQueryClient()
  const detail = eventKeys.detail(eventId, accountId)

  return useMutation({
    mutationFn: ({ joined, signal }: { joined: boolean; signal?: AbortSignal }) =>
      joined ? eventApi.join(eventId, signal) : eventApi.leave(eventId, signal),

    retry: false,

    onError: (error, { joined, signal }) => {
      if (joined && !signal?.aborted && normalizeApiError(error).status === 409) {
        return queryClient.invalidateQueries({ queryKey: detail })
      }
    },

    onSuccess: async (_, { joined, signal }) => {
      await queryClient.cancelQueries({ queryKey: detail })
      if (signal?.aborted) return

      queryClient.setQueryData<EventDetail>(detail, (event) => event && { ...event, joined })
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: detail }),
        queryClient.invalidateQueries({ queryKey: eventKeys.members(eventId, accountId) }),
        queryClient.invalidateQueries({ queryKey: eventKeys.lists(accountId) }),
        queryClient.invalidateQueries({ queryKey: eventKeys.lists() }),
        queryClient.invalidateQueries({ queryKey: discoveryKeys.lists(), refetchType: 'none' }),
      ])
    },
  })
}
