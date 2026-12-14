import { execFile } from 'node:child_process'
import { promisify } from 'node:util'
import { test as eventTest, expect, EventActor } from './events.fixture.ts'
import type { components } from '../src/shared/api/generated/schema.d.ts'

type Own = components['schemas']['OwnProfile']
const run = promisify(execFile)
async function sql(db: 'match_db' | 'chat_db', query: string) {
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
      db,
      '-Atc',
      query,
    ],
    { cwd: '../backend' },
  )
  return result.stdout.trim()
}
const writable = (p: Own) => ({
  bio: p.bio ?? '',
  telegram: p.telegram,
  portfolioUrl: p.portfolioUrl,
  tagIds: p.tagIds ?? [],
  goalIds: p.goalIds ?? [],
  interestedEventIds: p.interestedEventIds ?? [],
})

export const test = eventTest.extend<{
  match: {
    actors: EventActor[]
    originals: Own[]
    own: (actor: EventActor) => Promise<Own>
    patch: (index: number, patch: unknown) => Promise<void>
    discovery: (
      actor: EventActor,
      query?: string,
    ) => Promise<{ items: components['schemas']['ProfileCard'][]; nextCursor: string | null }>
    swipe: (
      from: number,
      to: number,
      decision: 'LIKE' | 'DISLIKE',
    ) => Promise<components['schemas']['SwipeResult']>
  }
}>({
  match: async ({ events }, runFixture) => {
    const actors = await Promise.all(
      ['student1', 'student2', 'student3', 'student4'].map(events.actor),
    )
    const own = async (actor: EventActor): Promise<Own> => {
      const response = await actor.send('GET', '/me/profile')
      expect(response.status()).toBe(200)
      return response.json()
    }
    const originals = await Promise.all(actors.map(own))
    const attempted = new Set<string>()
    for (const actor of actors)
      actor.page.on('request', (request) => {
        const target = new URL(request.url()).pathname.match(
          /^\/api\/v1\/me\/swipes\/([\da-f-]{36})$/,
        )?.[1]
        if (request.method() === 'PUT' && target && actors.some((a) => a.userId === target))
          attempted.add(`${actor.userId}/${target}`)
      })
    const ids = actors.map((a) => a.userId)
    expect(ids.every((id) => /^de000000-0000-4000-8000-00000000000[1-4]$/.test(id))).toBe(true)
    const list = ids.map((id) => `'${id}'::uuid`).join(',')
    const pairs = `sender_id IN (${list}) AND receiver_id IN (${list})`
    // Never delete or overwrite a pre-existing swipe, match, or conversation.
    expect(
      await sql(
        'match_db',
        `SELECT (SELECT count(*) FROM swipes WHERE ${pairs})+(SELECT count(*) FROM matches WHERE ${pairs})`,
      ),
    ).toBe('0')
    expect(
      await sql(
        'chat_db',
        `SELECT count(*) FROM chats c WHERE EXISTS(SELECT 1 FROM chat_members m WHERE m.chat_id=c.id AND m.user_id IN (${list})) AND NOT EXISTS(SELECT 1 FROM chat_members m WHERE m.chat_id=c.id AND m.user_id NOT IN (${list}))`,
      ),
    ).toBe('0')
    try {
      await runFixture({
        actors,
        originals,
        own,
        patch: async (index, patch) => {
          expect((await actors[index].send('PATCH', '/me/profile', patch)).status()).toBe(200)
        },
        discovery: async (actor, query = 'mode=FRIENDS') => {
          const response = await actor.send('GET', `/discovery?${query}`)
          expect(response.status()).toBe(200)
          return response.json()
        },
        swipe: async (from, to, decision) => {
          attempted.add(`${actors[from].userId}/${actors[to].userId}`)
          const response = await actors[from].send('PUT', `/me/swipes/${actors[to].userId}`, {
            decision,
          })
          expect(response.status()).toBe(200)
          return response.json()
        },
      })
    } finally {
      for (const actor of actors) await actor.page.goto('about:blank')
      try {
        const written =
          [...attempted]
            .map((pair) => {
              const [from, to] = pair.split('/')
              return `(sender_id='${from}'::uuid AND receiver_id='${to}'::uuid)`
            })
            .join(' OR ') || 'false'
        const matched =
          [...attempted]
            .map((pair) => {
              const [from, to] = pair.split('/').sort()
              return `(sender_id='${from}'::uuid AND receiver_id='${to}'::uuid)`
            })
            .join(' OR ') || 'false'
        const matches: { id: string }[] = JSON.parse(
          await sql(
            'match_db',
            `SELECT coalesce(json_agg(t),'[]') FROM (SELECT id FROM matches WHERE ${matched}) t`,
          ),
        )
        if (matches.length) {
          // Wait for real delivery and committed offsets before removing this run's chats.
          await expect
            .poll(async () => {
              const result = await run(
                'docker',
                [
                  'compose',
                  'exec',
                  '-T',
                  'kafka',
                  '/opt/kafka/bin/kafka-consumer-groups.sh',
                  '--bootstrap-server',
                  'kafka:19092',
                  '--describe',
                  '--group',
                  'chat-matches',
                ],
                { cwd: '../backend' },
              )
              const rows = result.stdout
                .split('\n')
                .map((line) => line.trim().split(/\s+/))
                .filter((row) => row[1] === 'matches')
              return (
                rows.length > 0 &&
                rows.every(
                  (row) => row[5] === '0' || (row[3] === '-' && row[4] === '0' && row[5] === '-'),
                )
              )
            })
            .toBe(true)
          for (const row of matches) {
            expect(/^[\da-f-]{36}$/.test(row.id)).toBe(true)
            const chat = `SELECT c.id FROM chats c WHERE c.match_id='${row.id}'::uuid AND c.event_id IS NULL AND NOT EXISTS(SELECT 1 FROM messages WHERE chat_id=c.id) AND NOT EXISTS(SELECT 1 FROM chat_members m WHERE m.chat_id=c.id AND m.user_id NOT IN (${list})) FOR UPDATE`
            await sql(
              'chat_db',
              `BEGIN; CREATE TEMP TABLE own_chats AS ${chat}; DELETE FROM chat_members WHERE chat_id IN(SELECT id FROM own_chats); DELETE FROM chats WHERE id IN(SELECT id FROM own_chats); COMMIT;`,
            )
            expect(
              await sql('chat_db', `SELECT count(*) FROM chats WHERE match_id='${row.id}'::uuid`),
            ).toBe('0')
            await sql(
              'match_db',
              `BEGIN; DELETE FROM outbox WHERE match_id='${row.id}'::uuid; DELETE FROM matches WHERE id='${row.id}'::uuid AND ${pairs}; COMMIT;`,
            )
          }
        }
        await sql('match_db', `DELETE FROM swipes WHERE ${written}`)
        expect(
          await sql(
            'match_db',
            `SELECT (SELECT count(*) FROM swipes WHERE ${pairs})+(SELECT count(*) FROM matches WHERE ${pairs})`,
          ),
        ).toBe('0')
      } finally {
        for (const [index, actor] of actors.entries()) {
          const before = originals[index],
            after = await own(actor)
          if (JSON.stringify(writable(before)) !== JSON.stringify(writable(after)))
            expect((await actor.send('PATCH', '/me/profile', writable(before))).status()).toBe(200)
          if (JSON.stringify(before.privacy) !== JSON.stringify(after.privacy))
            expect(
              (await actor.send('PATCH', '/me/profile/privacy', before.privacy)).status(),
            ).toBe(200)
          const restored = await own(actor)
          expect(writable(restored)).toEqual(writable(before))
          expect(restored.privacy).toEqual(before.privacy)
          expect(restored.state).toBe(before.state)
        }
      }
    }
  },
})
export { expect } from '@playwright/test'
