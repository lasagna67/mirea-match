import { eventHandlers } from './events'
import { profileHandlers } from './profile'
import { discoveryHandlers } from './discovery'
import { matchHandlers } from './matches'
import { chatHandlers } from './chats'
import { settingsHandlers } from './settings'
import { reportHandlers } from './reports'

export const handlers = [
  ...eventHandlers,
  ...profileHandlers,
  ...discoveryHandlers,
  ...matchHandlers,
  ...chatHandlers,
  ...settingsHandlers,
  ...reportHandlers,
]
