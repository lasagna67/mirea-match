import { execFile } from 'node:child_process'
import { promisify } from 'node:util'
import { randomUUID } from 'node:crypto'
import type { Page } from '@playwright/test'
import { test as matchTest, expect } from './match.fixture.ts'
import type { EventActor } from './events.fixture.ts'
import type { components } from '../src/shared/api/generated/schema.d.ts'

type SendFrame = {
  type: 'message.send'
  request_id: string
  payload: { chatId: string; client_message_id: string; text: string; replyToId?: string }
}
type ChatCommand =
  | SendFrame
  | {
      type: 'message.read' | 'typing.start' | 'typing.stop'
      request_id: string
      payload: { chatId: string; lastReadMessageId?: string }
    }
type WireMessage = Omit<components['schemas']['ChatMessage'], 'clientMessageId'> & {
  client_message_id: string
}
type ChatEvent =
  | { type: 'message.ack'; request_id: string; payload: WireMessage }
  | {
      type:
        'message.new' | 'message.read' | 'typing.start' | 'typing.stop' | 'chat.created' | 'error'
      payload: { chatId?: string }
    }

const run = promisify(execFile)
const uuid = (id: string) => {
  if (!/^[\da-f]{8}-(?:[\da-f]{4}-){3}[\da-f]{12}$/i.test(id))
    throw new Error('Invalid cleanup UUID')
  return `'${id}'::uuid`
}

export type Traffic = {
  sent: ChatCommand[]
  received: ChatEvent[]
  upgrades: number[]
  closes: number
  errors: string[]
}

// A second native socket exercises retries and bulk history without replacing the app's socket.
export async function commands(page: Page, frames: ChatCommand[]) {
  return page.evaluate(async (frames) => {
    const url = new URL('/api/v1/ws/chat', location.origin)
    url.protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
    const socket = new WebSocket(url)
    return new Promise<unknown[]>((resolve, reject) => {
      const replies: unknown[] = []
      const timer = setTimeout(() => {
        socket.close()
        reject(new Error('Real WebSocket did not acknowledge commands'))
      }, 5000)
      socket.onopen = () => frames.forEach((frame) => socket.send(JSON.stringify(frame)))
      socket.onmessage = ({ data }) => {
        const frame = JSON.parse(data)
        if (frame.type === 'error') {
          clearTimeout(timer)
          socket.close()
          reject(new Error(JSON.stringify(frame)))
        } else if (frame.type === 'message.ack') {
          replies.push(frame)
          if (replies.length === frames.length) {
            clearTimeout(timer)
            socket.close()
            resolve(replies)
          }
        }
      }
      socket.onerror = () => {
        clearTimeout(timer)
        socket.close()
        reject(new Error('Real WebSocket connection failed'))
      }
    })
  }, frames)
}

export const test = matchTest.extend<{
  chat: {
    prefix: string
    watch: (actor: EventActor) => Promise<Traffic>
    disconnect: (actor: EventActor) => Promise<void>
    track: (actor: EventActor, chatId: string) => Promise<void>
    frame: (chatId: string, text: string) => Extract<ChatCommand, { type: 'message.send' }>
  }
}>({
  chat: async ({ match }, provide) => {
    const participants = new Set(match.actors.map((a) => a.userId))
    const watched = new Map<EventActor, Traffic>()
    const created = new Set<string>()
    const prefix = `Real Chat ${randomUUID().slice(0, 8)}`
    const watch = async (actor: EventActor) => {
      const existing = watched.get(actor)
      if (existing) return existing
      const traffic: Traffic = { sent: [], received: [], upgrades: [], closes: 0, errors: [] }
      watched.set(actor, traffic)
      const cdp = await actor.context.newCDPSession(actor.page)
      await cdp.send('Network.enable')
      const sockets = new Set<string>()
      cdp.on('Network.webSocketCreated', ({ requestId, url }) => {
        if (new URL(url).pathname === '/api/v1/ws/chat') sockets.add(requestId)
      })
      cdp.on('Network.webSocketHandshakeResponseReceived', ({ requestId, response }) => {
        if (sockets.has(requestId)) traffic.upgrades.push(response.status)
      })
      actor.page.on('pageerror', (error) => traffic.errors.push(error.message))
      actor.page.on('websocket', (socket) => {
        if (new URL(socket.url()).pathname !== '/api/v1/ws/chat') return
        socket.on('close', () => traffic.closes++)
        socket.on('framesent', ({ payload }) => traffic.sent.push(JSON.parse(String(payload))))
        socket.on('framereceived', ({ payload }) =>
          traffic.received.push(JSON.parse(String(payload))),
        )
      })
      return traffic
    }
    try {
      await provide({
        prefix,
        watch,
        disconnect: async (actor) => {
          const traffic = watched.get(actor)!
          const closed = traffic.closes
          // Chromium's offline emulation leaves existing sockets open. Close the native
          // instance through DevTools; do not replace WebSocket or intercept traffic.
          const cdp = await actor.context.newCDPSession(actor.page)
          try {
            const { result: prototype } = await cdp.send('Runtime.evaluate', {
              expression: 'WebSocket.prototype',
            })
            const { objects } = await cdp.send('Runtime.queryObjects', {
              prototypeObjectId: prototype.objectId!,
            })
            const { result } = await cdp.send('Runtime.callFunctionOn', {
              objectId: objects.objectId!,
              functionDeclaration: `function () {
                let closed = 0;
                for (const socket of this) {
                  if (new URL(socket.url).pathname === '/api/v1/ws/chat' && socket.readyState === 1) {
                    socket.close();
                    closed++;
                  }
                }
                return closed;
              }`,
              returnByValue: true,
            })
            expect(result.value).toBeGreaterThan(0)
            await expect.poll(() => traffic.closes).toBeGreaterThan(closed)
            await actor.context.setOffline(true)
          } finally {
            await cdp.detach()
          }
        },
        track: async (actor, chatId) => {
          // Only new empty chats belonging to this run may contain test messages.
          const detail = await actor.send('GET', `/chats/${chatId}`)
          expect(detail.status()).toBe(200)
          const info = await detail.json()
          expect(actor.initialPeers.has(info.participant.userId)).toBe(false)
          expect(Boolean(info.matchId || info.eventId)).toBe(true)
          expect(participants.has(actor.userId) || participants.has(info.participant.userId)).toBe(
            true,
          )
          const response = await actor.send('GET', `/chats/${chatId}/messages`)
          expect(response.status()).toBe(200)
          expect((await response.json()).items).toEqual([])
          created.add(chatId)
        },
        frame: (chatId, text) => ({
          type: 'message.send',
          request_id: randomUUID(),
          payload: { chatId, client_message_id: randomUUID(), text: `${prefix} ${text}` },
        }),
      })
    } finally {
      // Stop writers before cleanup. Never delete existing chats or untracked messages.
      for (const actor of watched.keys()) {
        await actor.context.setOffline(false)
        await actor.page.goto('about:blank')
      }
      for (const chatId of created) {
        const sends = [...watched.values()]
          .flatMap((t) => t.sent)
          .filter(
            (f): f is Extract<ChatCommand, { type: 'message.send' }> =>
              f.type === 'message.send' &&
              f.payload.chatId === chatId &&
              f.payload.text.startsWith(`${prefix} `),
          )
        const ids = [...new Set(sends.map((f) => f.payload.client_message_id))]
        const query = `BEGIN; DELETE FROM messages WHERE chat_id=${uuid(chatId)} AND client_message_id IN (${ids.map(uuid).join(',') || 'NULL'}) AND sender_id IN (${[...watched.keys()].map((a) => uuid(a.userId)).join(',')}) AND left(text,${prefix.length})='${prefix}'; SELECT count(*) FROM messages WHERE chat_id=${uuid(chatId)}; COMMIT;`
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
            query,
          ],
          { cwd: '../backend' },
        )
        expect(result.stdout.trim().split('\n').at(-2)).toBe('0')
      }
      for (const traffic of watched.values()) expect(traffic.errors).toEqual([])
    }
  },
})
export { expect } from '@playwright/test'
