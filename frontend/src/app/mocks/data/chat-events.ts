import { decodeChatEvent } from '@/entities/chat/model/protocol'
import type { ChatEvent } from '@/entities/chat/model/protocol'

type Notification = { event: ChatEvent; users: readonly string[]; exclude?: string }

const listeners = new Set<(notice: Notification) => void>()

export function publishMockChat(notice: Notification) {
  for (const listener of listeners) listener(notice)
  if (import.meta.env.MODE !== 'test' && typeof BroadcastChannel !== 'undefined') {
    const channel = new BroadcastChannel('mirea-mock-chat')
    channel.postMessage({ ...notice, event: JSON.stringify(notice.event) })
    channel.close()
  }
}

export function listenMockChat(listener: (notice: Notification) => void) {
  listeners.add(listener)
  const channel =
    import.meta.env.MODE !== 'test' && typeof BroadcastChannel !== 'undefined'
      ? new BroadcastChannel('mirea-mock-chat')
      : undefined
  channel?.addEventListener('message', ({ data }: MessageEvent<unknown>) => {
    if (
      !data ||
      typeof data !== 'object' ||
      !('event' in data) ||
      !('users' in data) ||
      !Array.isArray(data.users) ||
      !data.users.every((id: unknown): id is string => typeof id === 'string')
    )
      return
    const event = decodeChatEvent(data.event)
    if (event)
      listener({
        event,
        users: data.users,
        exclude: 'exclude' in data && typeof data.exclude === 'string' ? data.exclude : undefined,
      })
  })
  return () => {
    listeners.delete(listener)
    channel?.close()
  }
}
