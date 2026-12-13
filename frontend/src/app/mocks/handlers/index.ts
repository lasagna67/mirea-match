import { notificationHandlers } from './notifications'
import { eventHandlers } from './events'
import { profileHandlers } from './profile'
import { discoveryHandlers } from './discovery'
import { matchHandlers } from './matches'
import { chatHandlers } from './chats'
import { chatSocketHandler } from './chat-socket'
import { settingsHandlers } from './settings'
import { reportHandlers } from './reports'
import { catalogHandlers } from './catalog'

export const handlers = [
  ...notificationHandlers,
  ...eventHandlers,
  ...profileHandlers,
  ...catalogHandlers,
  ...discoveryHandlers,
  ...matchHandlers,
  ...chatHandlers,
  chatSocketHandler,
  ...settingsHandlers,
  ...reportHandlers,
]
