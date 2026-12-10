import {
  useMutation,
  useQueryClient,
} from '@tanstack/react-query'

import { discoveryKeys } from '@/entities/discovery'

import {
  eventApi,
  eventKeys,
} from '@/entities/event'

export function useEventMembership(
  eventId: string,
) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (joined: boolean) => {
      if (joined) {
        await eventApi.join(eventId)
      } else {
        await eventApi.leave(eventId)
      }
    },

    retry: false,

    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({
          queryKey: eventKeys.detail(eventId),
        }),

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