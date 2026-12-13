import { ChatProvider } from '@/entities/chat'

import { lazy, Suspense } from 'react'
import type { PropsWithChildren } from 'react'

import { QueryClientProvider } from '@tanstack/react-query'

import { OfflineIndicator } from '@/app/pwa/OfflineIndicator'
import { PWAUpdatePrompt } from '@/app/pwa/PWAUpdatePrompt'

import { queryClient } from '@/shared/api/query-client'

const ReactQueryDevtools =
  import.meta.env.DEV && import.meta.env.VITE_ENABLE_QUERY_DEVTOOLS === 'true'
    ? lazy(() =>
        import('@tanstack/react-query-devtools').then((module) => ({
          default: module.ReactQueryDevtools,
        })),
      )
    : null

export function AppProviders({ children }: PropsWithChildren) {
  return (
    <QueryClientProvider client={queryClient}>
      <ChatProvider>{children}</ChatProvider>

      <OfflineIndicator />

      {import.meta.env.PROD && <PWAUpdatePrompt />}

      {ReactQueryDevtools && (
        <Suspense fallback={null}>
          <ReactQueryDevtools initialIsOpen={false} />
        </Suspense>
      )}
    </QueryClientProvider>
  )
}
