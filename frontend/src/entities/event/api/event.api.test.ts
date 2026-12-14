import { afterEach, expect, it, vi } from 'vitest'
import { apiClient } from '@/shared/api'
import { eventApi } from './event.api'
import { env } from '@/shared/config/env'

const initialMode = env.apiMode
afterEach(() => {
  Reflect.set(env, 'apiMode', initialMode)
})

it.each(['real', 'mock', 'hybrid'] as const)(
  'keeps the correct Events write payload in %s mode',
  async (mode) => {
    Reflect.set(env, 'apiMode', mode)
    const create = {
      title: 'Event',
      description: 'Description',
      date: '2099-01-01',
      isTag: true,
      tagIds: ['tag-id'],
    }
    const patch = { ...create, title: 'Edited', isTag: false }
    const post = vi.spyOn(apiClient, 'post').mockResolvedValue({ data: {} })
    const update = vi.spyOn(apiClient, 'patch').mockResolvedValue({ data: {} })
    await eventApi.create(create)
    await eventApi.update('event-id', patch)
    const expectedCreate =
      mode === 'real'
        ? {
            title: create.title,
            description: create.description,
            date: create.date,
            tagIds: create.tagIds,
          }
        : create
    const expectedPatch = mode === 'real' ? { ...expectedCreate, title: patch.title } : patch
    expect(post).toHaveBeenCalledWith('/events', expectedCreate, expect.any(Object))
    expect(update).toHaveBeenCalledWith('/events/event-id', expectedPatch, expect.any(Object))
  },
)
