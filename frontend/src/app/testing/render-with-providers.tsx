import { ChatProvider } from '@/entities/chat'

import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { createMemoryRouter, RouterProvider } from 'react-router'
import type { RouteObject } from 'react-router'
import { afterEach } from 'vitest'

const testResources = new Set<() => void>()

afterEach(() => {
  testResources.forEach((dispose) => dispose())
  testResources.clear()
})

export function renderWithProviders(
  ui: ReactNode,
  {
    path = '/',
    routes = [{ path: '*', element: ui }],
    queryClient: providedClient,
  }: { path?: string; routes?: RouteObject[]; queryClient?: QueryClient } = {},
) {
  const queryClient =
    providedClient ??
    new QueryClient({
      defaultOptions: {
        queries: { retry: false, gcTime: Infinity },
        mutations: { retry: false },
      },
    })
  const router = createMemoryRouter(routes, { initialEntries: [path] })
  const view = render(
    <QueryClientProvider client={queryClient}>
      <ChatProvider>
        <RouterProvider router={router} />
      </ChatProvider>
    </QueryClientProvider>,
  )
  testResources.add(() => {
    view.unmount()
    router.dispose()
    queryClient.clear()
  })

  return { ...view, queryClient, router, user: userEvent.setup() }
}
