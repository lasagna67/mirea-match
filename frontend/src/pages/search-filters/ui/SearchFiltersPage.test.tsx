import { screen, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { expect, it, vi } from 'vitest'
import { renderWithProviders } from '@/app/testing/render-with-providers'
import { server } from '@/app/testing/server'
import { SearchFiltersPage } from './SearchFiltersPage'

it.each([
  ['FRIENDS', 'INTEREST'],
  ['TEAM', 'SKILL'],
  ['EVENTS', 'INTEREST'],
])('requests the appropriate tag catalog for %s', async (mode, type) => {
  const request = vi.fn()
  server.use(
    http.get('/api/v1/tags', ({ request: input }) => {
      request(new URL(input.url).searchParams.get('type'))
      return HttpResponse.json({ items: [], nextCursor: null })
    }),
    http.get('/api/v1/goals', () => HttpResponse.json({ items: [], nextCursor: null })),
  )
  renderWithProviders(<SearchFiltersPage />, { path: `/search/filters?mode=${mode}` })
  expect(await screen.findByRole('heading', { name: 'Фильтры' })).toBeVisible()
  await waitFor(() => expect(request).toHaveBeenCalledWith(type))
})
