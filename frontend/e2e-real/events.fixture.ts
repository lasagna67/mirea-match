import { execFile } from 'node:child_process'
import { promisify } from 'node:util'
import { randomUUID } from 'node:crypto'
import { expect, test as base } from '@playwright/test'
import type { BrowserContext, Page } from '@playwright/test'
import type { components } from '../src/shared/api/generated/schema.d.ts'

type Event = components['schemas']['EventDetail']
const origin = 'http://localhost:5173'
const run = promisify(execFile)
const uuid = (value: string) => {
  if (!/^[\da-f]{8}-(?:[\da-f]{4}-){3}[\da-f]{12}$/i.test(value))
    throw new Error('Invalid fixture UUID')
  return value
}

export class EventActor {
  readonly context: BrowserContext
  readonly page: Page
  readonly userId: string
  readonly initialPeers = new Set<string>()
  private csrf: string
  constructor(context: BrowserContext, page: Page, userId: string, csrf: string) {
    this.context = context
    this.page = page
    this.userId = userId
    this.csrf = csrf
  }
  async send(method: string, path: string, data?: unknown) {
    return this.context.request.fetch(`/api/v1${path}`, {
      method,
      data,
      headers: { Origin: origin, 'X-CSRF-Token': this.csrf },
    })
  }
}

export const test = base.extend<{
  events: {
    actor: (name: string) => Promise<EventActor>
    create: (actor: EventActor, title?: string, extra?: Record<string, unknown>) => Promise<Event>
    track: (actor: EventActor, event: Event) => Event
    prefix: string
    date: string
  }
}>({
  events: async ({ browser }, runFixture) => {
    const actors = new Map<string, EventActor>()
    const snapshots = new Map<string, unknown>()
    const tracked = new Map<string, EventActor>()
    const baselineChats = new Map<string, { eventId?: string }>()
    const createdChats = new Map<string, string>()
    const prefix = `Real Events ${randomUUID().slice(0, 8)}`
    const future = new Date(Date.now() + 2 * 86400000)
    const date = new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Moscow' }).format(future)
    const actor = async (name: string) => {
      const existing = actors.get(name)
      if (existing) return existing
      const context = await browser.newContext({ baseURL: origin })
      const response = await context.request.post('/api/v1/auth/login', {
        data: { email: `${name}@dev.mirea.test`, password: 'DevMatch2026!' },
        headers: { Origin: origin },
      })
      expect(response.status()).toBe(200)
      const info = await response.json()
      const current = new EventActor(
        context,
        await context.newPage(),
        info.account.userId,
        info.csrfToken,
      )
      actors.set(name, current)
      const own = await current.send('GET', '/me/profile')
      expect(own.status()).toBe(200)
      snapshots.set(name, await own.json())
      let cursor: string | null = null
      do {
        const response = await current.send(
          'GET',
          `/chats?limit=100${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ''}`,
        )
        expect(response.status()).toBe(200)
        const page = await response.json()
        for (const chat of page.items) {
          baselineChats.set(chat.chatId, { eventId: chat.eventId })
          current.initialPeers.add(chat.participant.userId)
        }
        cursor = page.nextCursor
      } while (cursor)
      current.page.on('response', (r) => {
        if (
          r.request().method() === 'POST' &&
          /\/api\/v1\/events\/[^/]+\/members\/[^/]+\/chat$/.test(new URL(r.url()).pathname) &&
          r.status() === 201
        ) {
          void r.json().then((chat) => createdChats.set(chat.chatId, chat.eventId))
        }
      })
      return current
    }
    const track = (owner: EventActor, event: Event) => {
      tracked.set(event.eventId, owner)
      return event
    }
    try {
      await runFixture({
        actor,
        prefix,
        date,
        track,
        create: async (owner, title = 'API fixture', extra = {}) => {
          const response = await owner.send('POST', '/events', {
            title: `${prefix} ${title}`,
            description: 'Real backend integration fixture',
            date,
            ...extra,
          })
          expect(response.status()).toBe(201)
          return track(owner, await response.json())
        },
      })
    } finally {
      // Stop browser requests before cleanup. Only UUIDs returned for this run are eligible.
      for (const current of actors.values()) await current.page.goto('about:blank')
      try {
        for (const [id, owner] of tracked) {
          const response = await owner.send('GET', `/events/${id}`)
          if (response.status() === 200)
            expect((await owner.send('DELETE', `/events/${id}`)).status()).toBe(204)
          else expect(response.status()).toBe(404)
        }
        // No chat-delete API exists. Remove only new, empty event chats created by this run.
        for (const [chatId, eventId] of createdChats) {
          expect(baselineChats.has(chatId)).toBe(false)
          expect(tracked.has(eventId)).toBe(true)
          const sql = `BEGIN; CREATE TEMP TABLE cleanup_chat AS SELECT id FROM chats WHERE id='${uuid(chatId)}'::uuid AND event_id='${uuid(eventId)}'::uuid AND match_id IS NULL AND NOT EXISTS(SELECT 1 FROM messages WHERE chat_id=chats.id) FOR UPDATE; DELETE FROM chat_members WHERE chat_id IN(SELECT id FROM cleanup_chat); DELETE FROM chats WHERE id IN(SELECT id FROM cleanup_chat) RETURNING id; COMMIT;`
          const result = await run(
            'docker',
            [
              'compose',
              'exec',
              '-T',
              'postgres',
              'psql',
              '-v',
              'ON_ERROR_STOP=1',
              '-U',
              'postgres',
              '-d',
              'chat_db',
              '-Atc',
              sql,
            ],
            { cwd: '../backend' },
          )
          expect(result.stdout).toContain(chatId)
        }
        // API deletes events softly; remove only this run's confirmed tombstones and idempotency records.
        for (const [id, owner] of tracked) {
          const sql = `BEGIN; DELETE FROM event_create_requests WHERE author_id='${uuid(owner.userId)}'::uuid AND coalesce(response->>'eventId',response->>'ID')='${uuid(id)}'; DELETE FROM events WHERE id='${uuid(id)}'::uuid AND author_id='${uuid(owner.userId)}'::uuid AND deleted_at IS NOT NULL AND left(title,${prefix.length})='${prefix}' RETURNING id; COMMIT;`
          const result = await run(
            'docker',
            [
              'compose',
              'exec',
              '-T',
              'postgres',
              'psql',
              '-v',
              'ON_ERROR_STOP=1',
              '-U',
              'postgres',
              '-d',
              'event_db',
              '-Atc',
              sql,
            ],
            { cwd: '../backend' },
          )
          expect(result.stdout).toContain(id)
        }
        for (const [name, current] of actors) {
          const after = await current.send('GET', '/me/profile')
          expect(after.status()).toBe(200)
          const normalize = (p: Record<string, unknown>) => ({
            ...p,
            avatarUrl: typeof p.avatarUrl === 'string' ? new URL(p.avatarUrl).pathname : null,
            resumeUrl: typeof p.resumeUrl === 'string' ? new URL(p.resumeUrl).pathname : null,
            photos: (p.photos as { position: number; url: string }[]).map((photo) => ({
              ...photo,
              url: new URL(photo.url).pathname,
            })),
          })
          expect(normalize(await after.json())).toEqual(
            normalize(snapshots.get(name) as Record<string, unknown>),
          )
        }
      } finally {
        for (const current of actors.values()) {
          await current.send('POST', '/auth/logout')
          await current.context.close()
        }
      }
    }
  },
})
export { expect } from '@playwright/test'
