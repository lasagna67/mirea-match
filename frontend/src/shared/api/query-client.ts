import { QueryClient } from '@tanstack/react-query'

import { ApiRequestError } from './errors'

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      gcTime: 5 * 60_000,

      retry: (failureCount, error) => {
        if (error instanceof ApiRequestError) {
          const status = error.status

          if (status && status >= 400 && status < 500) {
            return false
          }
        }

        return failureCount < 1
      },

      refetchOnWindowFocus: true,
      refetchOnReconnect: true,
    },

    mutations: {
      retry: false,
    },
  },
})
