import { eventHandlers } from './events'
import { profileHandlers } from './profile'
import { discoveryHandlers } from './discovery'
import { matchHandlers } from './matches'

export const handlers = [
  ...eventHandlers,
  ...profileHandlers,
  ...discoveryHandlers,
  ...matchHandlers,
]
