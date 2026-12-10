import { useMutation, useQueryClient } from '@tanstack/react-query'

import { discoveryKeys } from '@/entities/discovery'

import { eventApi, eventKeys } from '@/entities/event'

import type { EventCreate } from '@/entities/event'

export function useSaveEvent(role: string, eventId?: string) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (input: EventCreate) =>
      eventId ? eventApi.update(eventId, input, role) : eventApi.create(input, role),

    retry: false,

    onSuccess: async (event) => {
      await queryClient.cancelQueries({
        queryKey: eventKeys.detail(event.eventId),
      })

      queryClient.setQueryData(eventKeys.detail(event.eventId), event)

      await Promise.all([
        queryClient.invalidateQueries({
          queryKey: eventKeys.lists(),
        }),

        queryClient.invalidateQueries({
          queryKey: discoveryKeys.lists(),
          refetchType: 'none',
        }),
      ])
    },
  })
}
