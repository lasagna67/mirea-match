import { useMutation, useQueryClient } from '@tanstack/react-query'

import { discoveryKeys } from '@/entities/discovery'
import { eventApi, eventKeys } from '@/entities/event'
import type { EventCreate, EventPatch } from '@/entities/event'

type SaveInput = { create: EventCreate; key: string } | { patch: EventPatch; eventId: string }

export function useSaveEvent(role?: string, accountId?: string) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({ input, signal }: { input: SaveInput; signal?: AbortSignal }) =>
      'patch' in input
        ? eventApi.update(input.eventId, input.patch, role, signal)
        : eventApi.create(input.create, role, input.key, signal),

    retry: false,

    onSuccess: async (event, { signal }) => {
      const queryKey = eventKeys.detail(event.eventId, accountId)
      await queryClient.cancelQueries({ queryKey })
      if (signal?.aborted) return

      queryClient.setQueryData(queryKey, event)
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: eventKeys.lists(accountId) }),
        queryClient.invalidateQueries({ queryKey: eventKeys.lists() }),
        ...(role
          ? [
              queryClient.invalidateQueries({
                queryKey: discoveryKeys.lists(),
                refetchType: 'none',
              }),
            ]
          : []),
      ])
    },
  })
}
